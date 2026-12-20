//! big Tools' distributable desktop registration, with optional installation-specific overrides.
use std::io::Read;
use std::path::Path;
use std::sync::OnceLock;

use serde::{Deserialize, Serialize};
use base64::{engine::general_purpose::URL_SAFE_NO_PAD, Engine};
use rand::{rngs::OsRng, RngCore};
use sha2::{Digest, Sha256};

const SERVICE: &str = "cn.wzyp.bigtools.antigravity.google-oauth";
const MISSING: &str = "AG_OAUTH_CLIENT_MISSING";
const INVALID: &str = "请选择 Google 桌面应用的 OAuth 客户端 JSON 文件。";
const STORE_ERROR: &str = "无法访问系统凭据库，请检查系统凭据库是否已解锁。";
const LIMIT: usize = 65536;

#[derive(Deserialize, Serialize)]
struct Registration { client_id: String, client_secret: String }
#[derive(Deserialize)]
struct DesktopFile { installed: Registration }

impl Registration {
    fn validate(self) -> Result<Self, String> {
        let id = self.client_id.trim();
        let secret = self.client_secret.trim();
        if !id.ends_with(".apps.googleusercontent.com") || id.len() > 512 ||
            !id.bytes().all(|b| b.is_ascii_alphanumeric() || b"-._".contains(&b)) ||
            secret.is_empty() || secret.len() > 1024 || secret.chars().any(char::is_whitespace) {
            return Err(INVALID.into());
        }
        Ok(Self { client_id: id.to_owned(), client_secret: secret.to_owned() })
    }
}

fn own_entry() -> Result<keyring::Entry, String> {
    keyring::Entry::new(SERVICE, "desktop-client").map_err(|_| STORE_ERROR.to_owned())
}

static ACTIVE: OnceLock<Registration> = OnceLock::new();

pub(super) fn pkce_pair() -> Result<(String, String), String> {
    let mut random = [0u8; 32];
    OsRng.try_fill_bytes(&mut random).map_err(|_| "无法生成 Google 授权请求，请重试。")?;
    let verifier = URL_SAFE_NO_PAD.encode(random);
    let challenge = URL_SAFE_NO_PAD.encode(Sha256::digest(verifier.as_bytes()));
    Ok((verifier, challenge))
}
fn optional_pair(id: Option<&str>, secret: Option<&str>) -> Result<Option<Registration>, String> {
    let (id, secret) = (id.unwrap_or_default(), secret.unwrap_or_default());
    if id.is_empty() && secret.is_empty() { return Ok(None) }
    Registration { client_id: id.into(), client_secret: secret.into() }.validate().map(Some)
}

fn saved_registration() -> Result<Option<Registration>, String> {
    let saved = match own_entry()?.get_password() {
        Ok(raw) => raw,
        Err(keyring::Error::NoEntry) => return Ok(None),
        Err(_) => return Err(STORE_ERROR.into()),
    };
    serde_json::from_str::<Registration>(&saved).map_err(|_| INVALID.to_owned())?.validate().map(Some)
}

fn resolve_client(
    local_env: Option<Registration>,
    saved: impl FnOnce() -> Result<Option<Registration>, String>,
    published: impl FnOnce() -> Result<Option<Registration>, String>,
) -> Result<Registration, String> {
    if let Some(client) = local_env { return Ok(client) }
    if let Some(client) = saved()? { return Ok(client) }
    published()?.ok_or_else(|| MISSING.to_owned())
}

pub(super) fn registered() -> Result<(&'static str, &'static str), String> {
    if ACTIVE.get().is_none() {
        let local_env = optional_pair(
            std::env::var("BIGTOOLS_GOOGLE_CLIENT_ID").ok().as_deref(),
            std::env::var("BIGTOOLS_GOOGLE_CLIENT_SECRET").ok().as_deref(),
        )?;
        let client = resolve_client(local_env, saved_registration, || optional_pair(
            option_env!("BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_ID"),
            option_env!("BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_SECRET"),
        ))?;
        let _ = ACTIVE.set(client);
    }
    let client = ACTIVE.get().ok_or_else(|| MISSING.to_owned())?;
    Ok((&client.client_id, &client.client_secret))
}

/// The UI receives only a restart flag. Neither file contents nor credentials leave the backend.
pub(crate) fn import(path: &Path) -> Result<bool, String> {
    if path.extension().and_then(|ext| ext.to_str()).is_none_or(|ext| !ext.eq_ignore_ascii_case("json")) {
        return Err(INVALID.into());
    }
    let file = std::fs::File::open(path).map_err(|_| INVALID.to_owned())?;
    if !file.metadata().is_ok_and(|m| m.is_file() && m.len() <= LIMIT as u64) {
        return Err(INVALID.into());
    }
    let mut bytes = Vec::new();
    file.take((LIMIT + 1) as u64).read_to_end(&mut bytes).map_err(|_| INVALID.to_owned())?;
    if bytes.len() > LIMIT { return Err(INVALID.into()); }
    let client = serde_json::from_slice::<DesktopFile>(&bytes).map_err(|_| INVALID.to_owned())?.installed.validate()?;
    if std::env::var_os("BIGTOOLS_GOOGLE_CLIENT_ID").is_some() || std::env::var_os("BIGTOOLS_GOOGLE_CLIENT_SECRET").is_some() {
        return Err("此安装已通过环境变量配置客户端，请先移除环境变量再导入。".into());
    }
    own_entry()?.set_password(&serde_json::to_string(&client).map_err(|_| INVALID.to_owned())?)
        .map_err(|_| STORE_ERROR.to_owned())?;
    Ok(ACTIVE.get().is_some_and(|active| active.client_id != client.client_id || active.client_secret != client.client_secret))
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn accepts_only_a_desktop_registration() {
        let empty = br#"{"installed":{"client_id":"test.apps.googleusercontent.com","client_secret":""}}"#;
        assert!(serde_json::from_slice::<DesktopFile>(empty).unwrap().installed.validate().is_err());
        assert!(serde_json::from_str::<DesktopFile>(r#"{"web":{}}"#).is_err());
        assert!(serde_json::from_str::<DesktopFile>(r#"{"type":"service_account"}"#).is_err());
    }

    #[test]
    fn fresh_install_uses_publisher_but_preserves_local_choices_and_keyring_errors() {
        let pair = |name: &str| optional_pair(Some(&format!("{name}.apps.googleusercontent.com")), Some("fixture")).unwrap();
        assert!(resolve_client(None, || Ok(None), || Ok(pair("publisher"))).unwrap().client_id.starts_with("publisher."));
        assert!(resolve_client(None, || Ok(pair("local")), || panic!()).unwrap().client_id.starts_with("local."));
        assert!(resolve_client(pair("env"), || panic!(), || panic!()).unwrap().client_id.starts_with("env."));
        assert_eq!(resolve_client(None, || Err(STORE_ERROR.into()), || panic!()).err().as_deref(), Some(STORE_ERROR));
        assert_eq!(resolve_client(None, || Ok(None), || Ok(None)).err().as_deref(), Some(MISSING));
        assert!(optional_pair(Some("only.apps.googleusercontent.com"), None).is_err());
    }

    #[test]
    fn each_login_has_a_new_rfc7636_s256_challenge() {
        let (verifier, challenge) = pkce_pair().unwrap();
        assert_eq!(verifier.len(), 43);
        assert_eq!(URL_SAFE_NO_PAD.encode(Sha256::digest(verifier.as_bytes())), challenge);
        assert_ne!(pkce_pair().unwrap().0, verifier);
    }
}
