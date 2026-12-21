use crate::models;
use crate::modules;
use crate::modules::antigravity_background_quota_refresh::{self, Trigger};
use tauri::AppHandle;

fn oauth_account_token(
    token_res: modules::oauth::TokenResponse,
    refresh_token: String,
    user_info: &modules::oauth::UserInfo,
) -> models::TokenData {
    models::TokenData::new(
        token_res.access_token,
        refresh_token,
        token_res.expires_in,
        Some(user_info.email.clone()),
        None,
        user_info.id.clone(),
    )
    .with_oauth_metadata(token_res.oauth_client_key, token_res.id_token)
    .with_granted_scopes(token_res.scope)
}

async fn resolve_oauth_user_info(
    token_res: &modules::oauth::TokenResponse,
    email_hint: Option<String>,
    name_hint: Option<String>,
) -> Result<modules::oauth::UserInfo, String> {
    if let Some(id_token) = token_res.id_token.as_deref() {
        if let Some(mut info) = modules::antigravity_cli_oauth::user_info_from_id_token(id_token) {
            if info.name.is_none() {
                info.name = name_hint.clone();
            }
            return Ok(info);
        }
    }
    match modules::oauth::get_user_info(&token_res.access_token).await {
        Ok(info) => Ok(info),
        Err(error) => {
            if let Some(email) = email_hint.filter(|e| e.contains('@')) {
                Ok(modules::oauth::UserInfo {
                    id: None,
                    email,
                    name: name_hint,
                    given_name: None,
                    family_name: None,
                    picture: None,
                })
            } else {
                Err(error)
            }
        }
    }
}

async fn save_oauth_account(
    app: &AppHandle,
    mut token_res: modules::oauth::TokenResponse,
    note_update: modules::account::AccountNoteUpdate,
) -> Result<models::Account, String> {
    save_oauth_account_with_hints(app, token_res, None, None, note_update).await
}

async fn save_oauth_account_with_hints(
    app: &AppHandle,
    mut token_res: modules::oauth::TokenResponse,
    email_hint: Option<String>,
    name_hint: Option<String>,
    note_update: modules::account::AccountNoteUpdate,
) -> Result<models::Account, String> {
    modules::logger::log_info("已收到令牌响应，检查 refresh_token...");

    let refresh_token = token_res.refresh_token.take().ok_or_else(|| {
        let msg = "未获取到 Refresh Token。\n\n\
         可能原因：您之前已授权过此应用\n\n\
         解决方案：\n\
         1. 访问 https://myaccount.google.com/permissions\n\
         2. 核对授权页上的应用名称，撤销该应用先前的授权\n\
         3. 重新进行 OAuth 授权"
            .to_string();
        modules::logger::log_error(&msg);
        msg
    })?;

    modules::logger::log_info("获取用户信息...");
    let user_info = resolve_oauth_user_info(&token_res, email_hint, name_hint)
        .await
        .map_err(|e| {
            modules::logger::log_error(&format!("获取用户信息失败: {}", e));
            e
        })?;

    modules::logger::log_info(&format!(
        "用户: {} ({})",
        user_info.email,
        user_info.name.as_deref().unwrap_or("无名称")
    ));

    let token_data = oauth_account_token(token_res, refresh_token, &user_info);

    let account = tauri::async_runtime::spawn_blocking(move || {
        let mut account = modules::upsert_account(
            user_info.email.clone(),
            user_info.get_display_name(),
            token_data,
        )?;
        modules::account::apply_account_note_after_oauth(&mut account, note_update)?;
        Ok::<_, String>(account)
    })
    .await
    .map_err(|e| e.to_string())?
    .map_err(|e| {
        modules::logger::log_error(&format!("保存账号失败: {}", e));
        e
    })?;

    modules::logger::log_info(&format!("账号添加成功: {}", account.email));
    modules::websocket::broadcast_data_changed("oauth_login");
    antigravity_background_quota_refresh::schedule(app, [account.id.clone()], Trigger::OAuth);
    Ok(account)
}

#[tauri::command]
pub async fn start_oauth_login(
    app_handle: AppHandle,
    browser_id: Option<String>,
    note: Option<String>,
    two_factor_secret: Option<String>,
    account_password: Option<String>,
    phone_number: Option<String>,
    mail_url: Option<String>,
    aux_email: Option<String>,
) -> Result<models::Account, String> {
    modules::logger::log_info("开始 OAuth 授权流程...");
    let note_update = modules::account::AccountNoteUpdate {
        note,
        two_factor_secret,
        account_password,
        phone_number,
        mail_url,
        aux_email,
    };

    if !modules::oauth::has_registered_oauth_client() {
        let cli_tokens =
            modules::antigravity_cli_oauth::start_oauth_flow(app_handle.clone(), browser_id)
                .await
                .map_err(|e| {
                    modules::logger::log_error(&format!("官方 Antigravity CLI 登录失败: {}", e));
                    e
                })?;
        return save_oauth_account_with_hints(
            &app_handle,
            cli_tokens.token_res,
            cli_tokens.email_hint,
            cli_tokens.name_hint,
            note_update,
        )
        .await;
    }

    let (callback, redirect_uri) =
        modules::oauth_server::start_oauth_flow(app_handle.clone(), browser_id)
            .await
            .map_err(|e| {
                modules::logger::log_error(&format!("OAuth 流程失败: {}", e));
                e
            })?;

    callback
        .exchange_and_save(&redirect_uri, |token_res| {
            save_oauth_account(&app_handle, token_res, note_update)
        })
        .await
}

#[tauri::command]
pub async fn complete_oauth_login(
    app_handle: AppHandle,
    note: Option<String>,
    two_factor_secret: Option<String>,
    account_password: Option<String>,
    phone_number: Option<String>,
    mail_url: Option<String>,
    aux_email: Option<String>,
) -> Result<models::Account, String> {
    modules::logger::log_info("完成 OAuth 授权流程...");
    let note_update = modules::account::AccountNoteUpdate {
        note,
        two_factor_secret,
        account_password,
        phone_number,
        mail_url,
        aux_email,
    };

    if !modules::oauth::has_registered_oauth_client() {
        let cli_tokens = modules::antigravity_cli_oauth::complete_oauth_flow(app_handle.clone())
            .await
            .map_err(|e| {
                modules::logger::log_error(&format!("官方 Antigravity CLI 登录失败: {}", e));
                e
            })?;
        return save_oauth_account_with_hints(
            &app_handle,
            cli_tokens.token_res,
            cli_tokens.email_hint,
            cli_tokens.name_hint,
            note_update,
        )
        .await;
    }

    let (callback, redirect_uri) = modules::oauth_server::complete_oauth_flow(app_handle.clone())
        .await
        .map_err(|e| {
            modules::logger::log_error(&format!("OAuth 流程失败: {}", e));
            e
        })?;

    callback
        .exchange_and_save(&redirect_uri, |token_res| {
            save_oauth_account(&app_handle, token_res, note_update)
        })
        .await
}

#[tauri::command]
pub async fn prepare_oauth_url(app_handle: AppHandle) -> Result<String, String> {
    if !modules::oauth::has_registered_oauth_client() {
        return modules::antigravity_cli_oauth::prepare_oauth_url(app_handle).await;
    }
    modules::oauth_server::prepare_oauth_url(app_handle).await
}

#[tauri::command]
pub async fn submit_oauth_callback_url(
    app_handle: AppHandle,
    callback_url: String,
) -> Result<(), String> {
    if !modules::oauth::has_registered_oauth_client() {
        return modules::antigravity_cli_oauth::submit_oauth_callback_url(
            app_handle,
            callback_url.as_str(),
        )
        .await;
    }
    modules::oauth_server::submit_oauth_callback_url(app_handle, callback_url.as_str()).await
}

#[tauri::command]
pub async fn cancel_oauth_login() -> Result<(), String> {
    modules::antigravity_cli_oauth::cancel_oauth_flow();
    modules::oauth_server::cancel_oauth_flow();
    Ok(())
}

#[cfg(test)]
mod antigravity_oauth_tests {
    use super::*;

    #[test]
    fn authorization_keeps_actual_scopes_and_unknown_is_not_denied() {
        let user = serde_json::from_value(serde_json::json!({
            "id": "test-id", "email": "fixture@example.test"
        }))
        .unwrap();
        for (scope, missing) in [
            (None, false),
            (Some("openid"), true),
            (Some("openid https://www.googleapis.com/auth/aicode"), false),
            (Some("https://www.googleapis.com/auth/aicode.extra"), true),
        ] {
            let response = serde_json::from_value(serde_json::json!({
                "access_token": "fixture", "expires_in": 3600,
                "scope": scope, "id_token": "test-token"
            }))
            .unwrap();
            let token = oauth_account_token(response, "refresh".into(), &user);
            assert_eq!(token.granted_scopes.as_deref(), scope);
            assert_eq!(token.lacks_aicode_scope(), missing);
            assert_eq!(token.id_token.as_deref(), Some("test-token"));
            assert_eq!(token.session_id.as_deref(), Some("test-id"));
        }
    }
}

#[tauri::command]
pub async fn import_bigtools_antigravity_oauth_client(path: String) -> Result<bool, String> {
    tauri::async_runtime::spawn_blocking(move ||
        crate::modules::antigravity_oauth_registration::import(std::path::Path::new(&path)))
        .await.map_err(|_| "系统凭据库操作未完成".to_owned())?
}
