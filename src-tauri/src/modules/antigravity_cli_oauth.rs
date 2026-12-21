//! Official Antigravity CLI (`agy`) OAuth login and token renewal in isolated per-session profiles.
//!
//! Uses only unmodified local `agy` binary executions inside isolated temporary directories
//! (`AGY_CLI_FORCE_FILE_TOKEN_STORAGE=1`), without touching shared user credentials or
//! embedding any third-party/first-party Google OAuth client registration.

use std::fs::{self, File};
use std::io::{self, Read};
use std::path::{Path, PathBuf};
use std::sync::{Arc, Mutex, OnceLock};
use std::time::Duration;

use base64::{engine::general_purpose::URL_SAFE_NO_PAD, Engine as _};
use serde_json::Value;
use tauri::{AppHandle, Emitter, Url};
use tokio::io::{AsyncBufReadExt, AsyncReadExt, BufReader};
use tokio::sync::{oneshot, watch};
use tokio::time::timeout;

use crate::commands::account::cli_launch::{antigravity_cli_proxy_pairs, find_cli};
use crate::models::TokenData;
use crate::modules::{
    antigravity_background::{self, Input},
    antigravity_cli_install,
    antigravity_cli_quota::parse_cli_version,
    antigravity_proxy::LaunchProxy,
    oauth::{TokenResponse, UserInfo},
    t3code_provider_bindings::antigravity_identity::{parse_identity, FORCE_PROFILE_TOKEN},
};

pub const CLI_REQUIRED_CODE: &str = "AG_CLI_REQUIRED";
const URL_WAIT_TIMEOUT: Duration = Duration::from_secs(20);
const LOGIN_WAIT_TIMEOUT: Duration = Duration::from_secs(10 * 60);
const REFRESH_TIMEOUT: Duration = Duration::from_secs(25);
const FILE_LIMIT: u64 = 256 * 1024;
const CLI_OAUTH_CLIENT_KEY: &str = "agy_cli";

struct PreparedCliSession {
    auth_url: String,
    redirect_uri: String,
    expected_state: Option<String>,
    cancel_tx: watch::Sender<bool>,
    done_rx: Option<oneshot::Receiver<Result<CliLoginTokens, String>>>,
}

#[derive(Clone, Debug)]
pub(crate) struct CliLoginTokens {
    pub token_res: TokenResponse,
    pub email_hint: Option<String>,
    pub name_hint: Option<String>,
}

static SESSION: OnceLock<Mutex<Option<PreparedCliSession>>> = OnceLock::new();

fn session_store() -> &'static Mutex<Option<PreparedCliSession>> {
    SESSION.get_or_init(|| Mutex::new(None))
}

async fn resolve_ready_cli_binary() -> Result<PathBuf, String> {
    let status = antigravity_cli_install::status(false).await;
    if status.ready {
        if let Some(path) = status.resolved_path {
            return Ok(PathBuf::from(path));
        }
    }
    if let Some(binary) = tokio::task::spawn_blocking(find_cli)
        .await
        .ok()
        .flatten()
    {
        return Ok(binary);
    }
    Err(CLI_REQUIRED_CODE.to_owned())
}

fn create_isolated_home(prefix: &str) -> io::Result<tempfile::TempDir> {
    let mut builder = tempfile::Builder::new();
    builder.prefix(prefix);
    let temp = builder.tempdir()?;
    fs::create_dir_all(temp.path().join(".gemini").join("antigravity-cli"))?;
    Ok(temp)
}

#[cfg(not(windows))]
fn write_noop_browser_script(dir: &Path) -> io::Result<PathBuf> {
    use std::os::unix::fs::PermissionsExt;
    let script = dir.join("noop-browser.sh");
    fs::write(&script, "#!/bin/sh\nexit 0\n")?;
    fs::set_permissions(&script, fs::Permissions::from_mode(0o700))?;
    Ok(script)
}

fn build_isolated_cli_command(
    binary: &Path,
    home: &Path,
    proxy_pairs: Option<&[(String, String)]>,
) -> Result<tokio::process::Command, String> {
    let mut cmd = antigravity_background::command(binary)
        .map_err(|e| format!("无法启动官方 Antigravity CLI: {e}"))?;
    cmd.current_dir(home)
        .env("HOME", home)
        .env("USERPROFILE", home)
        .env("TMPDIR", home)
        .env("TMP", home)
        .env("TEMP", home)
        .env("GEMINI_HOME", home.join(".gemini"))
        .env(FORCE_PROFILE_TOKEN, "1")
        .env("AGY_CLI_DISABLE_AUTO_UPDATE", "true")
        .env_remove("GEMINI_API_KEY")
        .env_remove("GOOGLE_API_KEY")
        .env_remove("GOOGLE_APPLICATION_CREDENTIALS")
        .env_remove("AGY_ADC_AUTH")
        .env_remove("JETSKI_OAUTH_TOKEN")
        .env_remove("ANTIGRAVITY_GEMINI_DIR")
        .env_remove("ANTIGRAVITY_APP_DATA_DIR")
        .env_remove("GOOGLE_GEMINI_BASE_URL")
        .env_remove("CLOUD_CODE_URL");

    #[cfg(not(windows))]
    if let Ok(noop) = write_noop_browser_script(home) {
        cmd.env("BROWSER", noop);
        cmd.env_remove("DISPLAY");
        cmd.env_remove("WAYLAND_DISPLAY");
    }

    if let Some(pairs) = proxy_pairs {
        for (k, v) in pairs {
            cmd.env(k, v);
        }
    }
    Ok(cmd)
}

fn extract_auth_url(line: &str) -> Option<String> {
    let trimmed = line.trim();
    let start = trimmed.find("https://accounts.google.com/")?;
    let candidate = trimmed[start..]
        .split_whitespace()
        .next()?
        .trim_end_matches([',', ';', ')', ']']);
    let parsed = Url::parse(candidate).ok()?;
    (parsed.scheme() == "https" && parsed.host_str() == Some("accounts.google.com"))
        .then(|| parsed.to_string())
}

fn extract_redirect_and_state(auth_url: &str) -> Result<(String, Option<String>), String> {
    let parsed = Url::parse(auth_url).map_err(|e| format!("解析官方授权链接失败: {e}"))?;
    let mut redirect_uri = None;
    let mut state = None;
    for (k, v) in parsed.query_pairs() {
        match k.as_ref() {
            "redirect_uri" if redirect_uri.is_none() => redirect_uri = Some(v.into_owned()),
            "state" if state.is_none() => state = Some(v.into_owned()),
            _ => {}
        }
    }
    let redirect = redirect_uri
        .filter(|v| !v.trim().is_empty())
        .ok_or_else(|| "官方授权链接缺少本地回调地址".to_string())?;
    Ok((redirect, state.filter(|v| !v.trim().is_empty())))
}

fn parse_jwt_claims(id_token: &str) -> Option<Value> {
    let mut parts = id_token.split('.');
    let _header = parts.next()?;
    let payload = parts.next()?;
    let padded = match payload.len() % 4 {
        2 => format!("{payload}=="),
        3 => format!("{payload}="),
        0 => payload.to_owned(),
        _ => return None,
    };
    let bytes = URL_SAFE_NO_PAD
        .decode(payload.trim_end_matches('='))
        .or_else(|_| base64::engine::general_purpose::URL_SAFE.decode(padded))
        .ok()?;
    serde_json::from_slice(&bytes).ok()
}

pub(crate) fn user_info_from_id_token(id_token: &str) -> Option<UserInfo> {
    let claims = parse_jwt_claims(id_token)?;
    let email = claims
        .get("email")
        .and_then(Value::as_str)
        .map(str::trim)
        .filter(|e| e.contains('@'))?
        .to_owned();
    let str_field = |key: &str| {
        claims
            .get(key)
            .and_then(Value::as_str)
            .map(str::trim)
            .filter(|v| !v.is_empty())
            .map(str::to_owned)
    };
    Some(UserInfo {
        id: str_field("sub"),
        email,
        name: str_field("name"),
        given_name: str_field("given_name"),
        family_name: str_field("family_name"),
        picture: str_field("picture"),
    })
}

fn read_cli_token_from_home(home: &Path) -> Result<CliLoginTokens, String> {
    let cli_dir = home.join(".gemini").join("antigravity-cli");
    let candidates = [
        cli_dir.join("antigravity-oauth-token"),
        home.join(".gemini").join("jetski-standalone-oauth-token"),
    ];
    let token_path = candidates
        .iter()
        .find(|path| path.is_file())
        .ok_or_else(|| "未在官方 Antigravity CLI 隔离目录中找到授权凭据".to_string())?;

    let mut raw = Vec::new();
    File::open(token_path)
        .and_then(|file| file.take(FILE_LIMIT).read_to_end(&mut raw))
        .map_err(|e| format!("读取官方 Antigravity CLI 凭据失败: {e}"))?;

    let payload: Value =
        serde_json::from_slice(&raw).map_err(|e| format!("解析官方 Antigravity CLI 凭据失败: {e}"))?;
    let token_obj = payload
        .get("token")
        .ok_or_else(|| "官方 Antigravity CLI 凭据缺少 token 字段".to_string())?;

    let access_token = token_obj
        .get("access_token")
        .and_then(Value::as_str)
        .map(str::trim)
        .filter(|s| !s.is_empty())
        .ok_or_else(|| "官方 Antigravity CLI 凭据缺少 access_token".to_string())?
        .to_owned();
    let refresh_token = token_obj
        .get("refresh_token")
        .and_then(Value::as_str)
        .map(str::trim)
        .filter(|s| !s.is_empty())
        .ok_or_else(|| "官方 Antigravity CLI 凭据缺少 refresh_token".to_string())?
        .to_owned();

    let now = chrono::Utc::now().timestamp();
    let expires_in = token_obj
        .get("expiry")
        .and_then(Value::as_str)
        .and_then(|s| chrono::DateTime::parse_from_rfc3339(s).ok())
        .map(|dt| (dt.timestamp() - now).max(60))
        .unwrap_or(3600);

    let id_token = payload
        .get("id_token")
        .and_then(Value::as_str)
        .map(str::trim)
        .filter(|s| !s.is_empty())
        .map(str::to_owned);

    let mut email_hint = payload
        .get("id_token_email")
        .and_then(Value::as_str)
        .map(str::trim)
        .filter(|s| s.contains('@'))
        .map(str::to_owned);
    let mut name_hint = None;

    if let Some(jwt) = id_token.as_deref() {
        if let Some(info) = user_info_from_id_token(jwt) {
            if email_hint.is_none() {
                email_hint = Some(info.email.clone());
            }
            name_hint = info.get_display_name();
        }
    }

    if email_hint.is_none() {
        let log_path = cli_dir.join("cli.log");
        if let Ok(mut file) = File::open(log_path) {
            let mut log_bytes = Vec::new();
            if file.take(FILE_LIMIT).read_to_end(&mut log_bytes).is_ok() {
                if let Some(identity) = parse_identity(&String::from_utf8_lossy(&log_bytes)) {
                    email_hint = Some(identity.email);
                }
            }
        }
    }

    Ok(CliLoginTokens {
        token_res: TokenResponse {
            access_token,
            expires_in,
            token_type: "Bearer".to_owned(),
            refresh_token: Some(refresh_token),
            id_token,
            scope: None,
            oauth_client_key: Some(CLI_OAUTH_CLIENT_KEY.to_owned()),
        },
        email_hint,
        name_hint,
    })
}

pub async fn prepare_oauth_url(app_handle: AppHandle) -> Result<String, String> {
    if let Ok(guard) = session_store().lock() {
        if let Some(existing) = guard.as_ref() {
            return Ok(existing.auth_url.clone());
        }
    }

    let binary = resolve_ready_cli_binary().await?;
    let proxy_pairs = antigravity_cli_proxy_pairs(&LaunchProxy::Follow);
    let home = tokio::task::spawn_blocking(|| create_isolated_home("bigtools-agy-oauth-"))
        .await
        .map_err(|e| format!("创建隔离登录目录任务失败: {e}"))?
        .map_err(|e| format!("创建隔离登录目录失败: {e}"))?;

    let mut cmd = build_isolated_cli_command(&binary, home.path(), proxy_pairs.as_deref())?;
    cmd.arg("login");

    let mut child = antigravity_background::spawn(cmd, Input::Piped)
        .await
        .map_err(|e| format!("启动官方 agy login 失败: {e}"))?;

    let stdout = child
        .stdout
        .take()
        .ok_or_else(|| "无法读取官方 agy login 输出".to_string())?;
    let stderr = child.stderr.take();

    let (url_tx, url_rx) = oneshot::channel::<Result<String, String>>();
    let (done_tx, done_rx) = oneshot::channel::<Result<CliLoginTokens, String>>();
    let (cancel_tx, mut cancel_rx) = watch::channel(false);

    let app_for_task = app_handle.clone();
    tokio::spawn(async move {
        let _home_guard = home;
        let home_path = _home_guard.path().to_path_buf();
        let mut reader = BufReader::new(stdout).lines();
        let mut url_tx = Some(url_tx);
        let mut captured_url: Option<String> = None;
        let mut recent_output = Vec::new();

        let stderr_task = tokio::spawn(async move {
            let mut buf = Vec::new();
            if let Some(err) = stderr {
                let _ = err.take(64 * 1024).read_to_end(&mut buf).await;
            }
            String::from_utf8_lossy(&buf).into_owned()
        });

        loop {
            tokio::select! {
                _ = cancel_rx.changed() => {
                    let _ = child.kill().await;
                    if let Some(tx) = url_tx.take() {
                        let _ = tx.send(Err("授权已取消".to_owned()));
                    }
                    let _ = done_tx.send(Err("授权已取消".to_owned()));
                    return;
                }
                line_res = reader.next_line() => {
                    match line_res {
                        Ok(Some(line)) => {
                            if captured_url.is_none() {
                                if let Some(url) = extract_auth_url(&line) {
                                    captured_url = Some(url.clone());
                                    if let Some(tx) = url_tx.take() {
                                        let _ = tx.send(Ok(url));
                                    }
                                }
                            }
                            let trimmed = line.trim();
                            if !trimmed.is_empty() && !trimmed.contains("https://accounts.google.com/") {
                                recent_output.push(trimmed.to_owned());
                                if recent_output.len() > 8 {
                                    recent_output.remove(0);
                                }
                            }
                        }
                        Ok(None) => break,
                        Err(e) => {
                            if let Some(tx) = url_tx.take() {
                                let _ = tx.send(Err(format!("读取官方 agy login 输出失败: {e}")));
                            }
                            break;
                        }
                    }
                }
            }
        }

        let status = child.wait().await;
        let stderr_text = stderr_task.await.unwrap_or_default();

        if let Some(tx) = url_tx.take() {
            let detail = stderr_text.trim();
            let msg = if detail.is_empty() {
                "官方 agy login 未返回授权链接".to_owned()
            } else {
                format!("官方 agy login 启动失败: {detail}")
            };
            let _ = tx.send(Err(msg));
            return;
        }

        let outcome = match status {
            Ok(exit) if exit.success() => tokio::task::spawn_blocking({
                let path = home_path.clone();
                move || read_cli_token_from_home(&path)
            })
            .await
            .map_err(|e| format!("读取授权结果失败: {e}"))
            .and_then(|res| res),
            Ok(exit) => {
                let err_msg = stderr_text
                    .lines()
                    .rev()
                    .find(|l| !l.trim().is_empty())
                    .map(str::trim)
                    .or_else(|| recent_output.last().map(String::as_str))
                    .unwrap_or("官方 agy login 未完成");
                Err(format!(
                    "官方 Antigravity CLI 登录失败 (code={:?}): {}",
                    exit.code(),
                    err_msg
                ))
            }
            Err(e) => Err(format!("等待官方 agy login 结束失败: {e}")),
        };

        if let Some(ref url) = captured_url {
            clear_session_if_matches(url);
        }
        let is_ok = outcome.is_ok();
        let _ = done_tx.send(outcome);
        if is_ok {
            let _ = app_for_task.emit("oauth-callback-received", ());
        }
    });

    let auth_url = match timeout(URL_WAIT_TIMEOUT, url_rx).await {
        Ok(Ok(Ok(url))) => url,
        Ok(Ok(Err(err))) => {
            let _ = cancel_tx.send(true);
            return Err(err);
        }
        Ok(Err(_)) => {
            let _ = cancel_tx.send(true);
            return Err("官方 agy login 意外退出".to_owned());
        }
        Err(_) => {
            let _ = cancel_tx.send(true);
            return Err("等待官方 agy 生成授权链接超时".to_owned());
        }
    };

    let (redirect_uri, expected_state) = extract_redirect_and_state(&auth_url)?;

    {
        let mut guard = session_store()
            .lock()
            .map_err(|_| "OAuth 状态锁被污染".to_owned())?;
        if let Some(existing) = guard.as_ref() {
            let _ = cancel_tx.send(true);
            return Ok(existing.auth_url.clone());
        }
        *guard = Some(PreparedCliSession {
            auth_url: auth_url.clone(),
            redirect_uri,
            expected_state,
            cancel_tx,
            done_rx: Some(done_rx),
        });
    }

    let _ = app_handle.emit("oauth-url-generated", &auth_url);
    Ok(auth_url)
}

fn clear_session_if_matches(auth_url: &str) {
    if let Ok(mut guard) = session_store().lock() {
        if guard.as_ref().is_some_and(|s| s.auth_url == auth_url) {
            *guard = None;
        }
    }
}

pub fn cancel_oauth_flow() {
    if let Ok(mut guard) = session_store().lock() {
        if let Some(session) = guard.take() {
            let _ = session.cancel_tx.send(true);
        }
    }
}

pub(crate) async fn start_oauth_flow(
    app_handle: AppHandle,
    browser_id: Option<String>,
) -> Result<CliLoginTokens, String> {
    let auth_url = prepare_oauth_url(app_handle.clone()).await?;
    let done_rx = take_done_receiver(&auth_url)?;

    if let Err(error) =
        super::authorization_browser::open_link(&app_handle, browser_id, &auth_url).await
    {
        restore_done_receiver(&auth_url, done_rx);
        return Err(error);
    }

    await_login_completion(&auth_url, done_rx).await
}

pub(crate) async fn complete_oauth_flow(app_handle: AppHandle) -> Result<CliLoginTokens, String> {
    let auth_url = prepare_oauth_url(app_handle).await?;
    let done_rx = take_done_receiver(&auth_url)?;
    await_login_completion(&auth_url, done_rx).await
}

fn take_done_receiver(
    auth_url: &str,
) -> Result<oneshot::Receiver<Result<CliLoginTokens, String>>, String> {
    let mut guard = session_store()
        .lock()
        .map_err(|_| "OAuth 状态锁被污染".to_owned())?;
    let session = guard
        .as_mut()
        .filter(|s| s.auth_url == auth_url)
        .ok_or_else(|| "OAuth 授权状态不存在，请重试".to_owned())?;
    session
        .done_rx
        .take()
        .ok_or_else(|| "OAuth 授权已在进行中".to_owned())
}

fn restore_done_receiver(
    auth_url: &str,
    rx: oneshot::Receiver<Result<CliLoginTokens, String>>,
) {
    if let Ok(mut guard) = session_store().lock() {
        if let Some(session) = guard.as_mut().filter(|s| s.auth_url == auth_url) {
            session.done_rx = Some(rx);
        }
    }
}

async fn await_login_completion(
    auth_url: &str,
    done_rx: oneshot::Receiver<Result<CliLoginTokens, String>>,
) -> Result<CliLoginTokens, String> {
    let result = timeout(LOGIN_WAIT_TIMEOUT, done_rx).await;
    clear_session_if_matches(auth_url);
    match result {
        Ok(Ok(outcome)) => outcome,
        Ok(Err(_)) => Err("等待官方 Antigravity CLI 授权结果失败".to_owned()),
        Err(_) => {
            cancel_oauth_flow();
            Err("等待浏览器 OAuth 授权超时，请重试".to_owned())
        }
    }
}

pub async fn submit_oauth_callback_url(
    _app_handle: AppHandle,
    raw_callback_url: &str,
) -> Result<(), String> {
    let trimmed = raw_callback_url.trim();
    if trimmed.is_empty() {
        return Err("回调链接不能为空".to_owned());
    }

    let (redirect_uri, expected_state) = {
        let guard = session_store()
            .lock()
            .map_err(|_| "OAuth 状态锁被污染".to_owned())?;
        let session = guard
            .as_ref()
            .ok_or_else(|| "OAuth 状态不存在，请先发起授权".to_owned())?;
        (session.redirect_uri.clone(), session.expected_state.clone())
    };

    let target_url = build_local_callback_replay_url(trimmed, &redirect_uri, expected_state.as_deref())?;

    let client = reqwest::Client::builder()
        .timeout(Duration::from_secs(15))
        .no_proxy()
        .redirect(reqwest::redirect::Policy::none())
        .build()
        .map_err(|e| format!("初始化本地回调客户端失败: {e}"))?;

    let response = client
        .get(target_url)
        .send()
        .await
        .map_err(|e| format!("向官方 agy 本地回调端口转发授权码失败: {e}"))?;

    if !response.status().is_success() && !response.status().is_redirection() {
        return Err(format!(
            "官方 agy 拒绝了该回调地址 (HTTP {})",
            response.status()
        ));
    }
    Ok(())
}

fn build_local_callback_replay_url(
    raw_input: &str,
    redirect_uri: &str,
    expected_state: Option<&str>,
) -> Result<Url, String> {
    let base = Url::parse(redirect_uri).map_err(|e| format!("redirect_uri 无效: {e}"))?;
    let parsed_input = if raw_input.starts_with("http://") || raw_input.starts_with("https://") {
        Some(Url::parse(raw_input).map_err(|e| format!("回调链接格式无效: {e}"))?)
    } else if raw_input.starts_with('/') || raw_input.contains("code=") {
        let query = raw_input
            .split_once('?')
            .map(|(_, q)| q)
            .unwrap_or_else(|| raw_input.trim_start_matches('/'));
        let mut u = base.clone();
        u.set_query(Some(query));
        Some(u)
    } else {
        None
    };

    let mut code = None;
    let mut state = None;
    if let Some(url) = parsed_input {
        for (k, v) in url.query_pairs() {
            match k.as_ref() {
                "code" if code.is_none() => code = Some(v.into_owned()),
                "state" if state.is_none() => state = Some(v.into_owned()),
                _ => {}
            }
        }
    } else {
        code = Some(raw_input.to_owned());
    }

    let code = code
        .filter(|s| !s.trim().is_empty())
        .ok_or_else(|| "未能在输入中提取到有效的 code 参数".to_owned())?;

    if let (Some(expected), Some(actual)) = (expected_state, state.as_deref()) {
        if actual != expected {
            return Err("回调地址中的 state 与当前授权会话不一致，请复制最新授权链接对应的回调地址".to_owned());
        }
    }

    let final_state = state
        .or_else(|| expected_state.map(str::to_owned))
        .unwrap_or_default();

    let mut replay = base;
    {
        let mut qp = replay.query_pairs_mut();
        qp.clear();
        qp.append_pair("code", &code);
        if !final_state.is_empty() {
            qp.append_pair("state", &final_state);
        }
    }
    Ok(replay)
}

/// Renews an expired/expiring `refresh_token` by running unmodified official `agy login --status`
/// inside an isolated temporary profile directory when no custom Google OAuth client is registered.
pub(crate) async fn refresh_token_via_official_cli(
    refresh_token: &str,
    egress_proxy_url: Option<&str>,
) -> Result<TokenResponse, String> {
    if refresh_token.trim().is_empty() {
        return Err("refresh_token 为空".to_owned());
    }
    let binary = resolve_ready_cli_binary().await?;
    let refresh_owned = refresh_token.trim().to_owned();
    let home = tokio::task::spawn_blocking(move || -> Result<tempfile::TempDir, String> {
        let dir = create_isolated_home("bigtools-agy-refresh-")
            .map_err(|e| format!("创建隔离刷新目录失败: {e}"))?;
        let expired_account = crate::models::Account::new(
            uuid::Uuid::new_v4().to_string(),
            "refresh@antigravity.local".to_owned(),
            TokenData {
                access_token: "expired".to_owned(),
                refresh_token: refresh_owned,
                expires_in: 0,
                expiry_timestamp: 0,
                token_type: "Bearer".to_owned(),
                email: None,
                project_id: None,
                is_gcp_tos: None,
                oauth_client_key: Some(CLI_OAUTH_CLIENT_KEY.to_owned()),
                id_token: None,
                granted_scopes: None,
                session_id: None,
            },
        );
        let profile = dir.path().join(".gemini").join("antigravity-cli");
        super::antigravity_credential::write_cli_profile_token(&profile, &expired_account)
            .map_err(|e| format!("写入隔离刷新凭据失败: {e}"))?;
        Ok(dir)
    })
    .await
    .map_err(|e| format!("准备隔离刷新任务失败: {e}"))??;

    let proxy_pairs = match egress_proxy_url.map(str::trim).filter(|s| !s.is_empty()) {
        Some(url) => Some(vec![
            ("HTTP_PROXY".to_owned(), url.to_owned()),
            ("HTTPS_PROXY".to_owned(), url.to_owned()),
            ("http_proxy".to_owned(), url.to_owned()),
            ("https_proxy".to_owned(), url.to_owned()),
        ]),
        None => antigravity_cli_proxy_pairs(&LaunchProxy::Follow),
    };

    let mut cmd = build_isolated_cli_command(&binary, home.path(), proxy_pairs.as_deref())?;
    cmd.env("AGY_CLI_NONINTERACTIVE_HEADLESS", "1")
        .args(["usage", "--json"]);

    let child = antigravity_background::spawn(cmd, Input::Null)
        .await
        .map_err(|e| format!("启动官方 agy 刷新失败: {e}"))?;

    let output = timeout(REFRESH_TIMEOUT, child.wait_with_output())
        .await
        .map_err(|_| "官方 agy 刷新令牌超时".to_owned())?
        .map_err(|e| format!("等待官方 agy 刷新结果失败: {e}"))?;

    let home_path = home.path().to_path_buf();
    let refreshed = tokio::task::spawn_blocking(move || read_cli_token_from_home(&home_path))
        .await
        .map_err(|e| format!("读取刷新后凭据任务失败: {e}"))?;

    match refreshed {
        Ok(tokens)
            if tokens.token_res.access_token != "expired"
                && !tokens.token_res.access_token.trim().is_empty() =>
        {
            Ok(tokens.token_res)
        }
        _ => {
            let stderr = String::from_utf8_lossy(&output.stderr);
            let detail = stderr.trim();
            if detail.contains("invalid_grant") {
                Err("刷新失败: status=400 Bad Request, error_code=invalid_grant".to_owned())
            } else if !detail.is_empty() {
                Err(format!("通过官方 Antigravity CLI 刷新令牌失败: {detail}"))
            } else {
                let _ = parse_cli_version(&output.stdout);
                Err("通过官方 Antigravity CLI 刷新令牌未获得新 access_token".to_owned())
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn extracts_google_oauth_url_and_callback_parameters_from_cli_banner() {
        let line = "  https://accounts.google.com/o/oauth2/auth?access_type=offline&client_id=test.apps.googleusercontent.com&redirect_uri=http%3A%2F%2Flocalhost%3A52290%2Fauth%2Fcallback&response_type=code&state=state-123";
        let url = extract_auth_url(line).expect("url extracted");
        let (redirect, state) = extract_redirect_and_state(&url).expect("redirect extracted");
        assert_eq!(redirect, "http://localhost:52290/auth/callback");
        assert_eq!(state.as_deref(), Some("state-123"));
    }

    #[test]
    fn manual_callback_replay_accepts_full_url_or_bare_code_and_checks_state() {
        let redirect = "http://localhost:52290/auth/callback";
        let full = build_local_callback_replay_url(
            "http://localhost:52290/auth/callback?code=abc_123&state=s1",
            redirect,
            Some("s1"),
        )
        .unwrap();
        assert_eq!(
            full.as_str(),
            "http://localhost:52290/auth/callback?code=abc_123&state=s1"
        );

        let bare = build_local_callback_replay_url("bare_code_xyz", redirect, Some("s1")).unwrap();
        assert_eq!(
            bare.as_str(),
            "http://localhost:52290/auth/callback?code=bare_code_xyz&state=s1"
        );

        assert!(build_local_callback_replay_url(
            "http://localhost:52290/auth/callback?code=abc&state=wrong",
            redirect,
            Some("s1"),
        )
        .is_err());
    }
}
