//! A desktop OAuth registration supplied by this installation's owner.
use std::io::Read;
use std::path::Path;
use std::sync::OnceLock;

use serde::{Deserialize, Serialize};

const SERVICE: &str = "cn.wzyp.bigtools.antigravity.google-oauth";
const MISSING: &str = "请在「设置 → Antigravity → 授权与连接」选择自己的 Google 桌面 OAuth 客户端 JSON，然后重试授权。";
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

pub(super) fn registered() -> Result<(&'static str, &'static str), String> {
    if ACTIVE.get().is_none() {
        let id = std::env::var("BIGTOOLS_GOOGLE_CLIENT_ID").unwrap_or_default();
        let secret = std::env::var("BIGTOOLS_GOOGLE_CLIENT_SECRET").unwrap_or_default();
        let client = if !id.is_empty() || !secret.is_empty() {
            Registration { client_id: id, client_secret: secret }.validate()?
        } else {
            let saved = own_entry()?.get_password().map_err(|e| match e {
                keyring::Error::NoEntry => MISSING.to_owned(), _ => STORE_ERROR.to_owned(),
            })?;
            serde_json::from_str::<Registration>(&saved).map_err(|_| INVALID.to_owned())?.validate()?
        };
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
}
