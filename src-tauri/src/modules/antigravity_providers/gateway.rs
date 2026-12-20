use serde::{Deserialize, Serialize};
use serde_json::{json, Map, Value};
use std::{collections::BTreeMap, fs, io::ErrorKind, path::Path};
use url::{Host, Url};

const INVALID_CONFIG: &str = "AG_PROVIDER_CONFIG_INVALID";

#[derive(Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum Protocol {
    Genai,
    Openai,
}

impl Protocol {
    fn model_id(self, value: &str) -> &str {
        let id = value.trim();
        match self {
            Self::Genai => id.strip_prefix("models/").unwrap_or(id),
            Self::Openai => id,
        }
    }
}

#[derive(Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Profile {
    pub name: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub note: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub website: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub template_id: String,
    pub base_url: String,
    pub protocol: Protocol,
    #[serde(default)]
    pub model: String,
    #[serde(default)]
    pub models: Vec<String>,
    #[serde(default, skip_serializing_if = "BTreeMap::is_empty")]
    pub context_lengths: BTreeMap<String, u32>,
}

impl Profile {
    pub fn normalize(mut self) -> Result<Self, String> {
        self.name = self.name.trim().to_owned();
        if self.name.is_empty() || self.name.len() > 160 || self.name.chars().any(char::is_control)
        {
            return Err("AG_PROVIDER_NAME".into());
        }
        self.note = checked_note(&self.note)?;
        self.website = self.website.trim().to_owned();
        if !self.website.is_empty()
            && (self.website.len() > 2048
                || !Url::parse(&self.website).is_ok_and(|url| {
                    matches!(url.scheme(), "https" | "http")
                        && url.has_host()
                        && url.username().is_empty()
                        && url.password().is_none()
                }))
        {
            return Err("AG_PROVIDER_WEBSITE".into());
        }
        if self.models.len() > 1024 {
            return Err("AG_PROVIDER_MODEL".into());
        }
        let default = (!self.model.trim().is_empty()).then_some(self.model.as_str());
        let mut unique = std::collections::HashSet::new();
        let mut models = Vec::new();
        for raw in self.models.iter().map(String::as_str).chain(default) {
            let id = self.protocol.model_id(raw);
            if !valid_model(id) {
                return Err("AG_PROVIDER_MODEL".into());
            }
            if unique.insert(id) {
                models.push(id.to_owned());
            }
        }
        self.context_lengths
            .retain(|id, _| unique.contains(id.as_str()));
        if self
            .context_lengths
            .values()
            .any(|&n| n < 2 || n > i32::MAX as u32)
        {
            return Err("AG_PROVIDER_CONTEXT".into());
        }
        if models.len() > 1024 {
            return Err("AG_PROVIDER_MODEL".into());
        }
        self.model = match default {
            Some(id) => self.protocol.model_id(id).to_owned(),
            None => models.first().cloned().unwrap_or_default(),
        };
        self.models = models;
        self.base_url = normalize_url(&self.base_url)?;
        Ok(self)
    }
}

pub fn valid_model(id: &str) -> bool {
    !id.is_empty() && id.len() <= 256 && !id.chars().any(|c| c.is_whitespace() || c.is_control())
}

pub(super) fn checked_note(raw: &str) -> Result<String, String> {
    let value = raw.trim();
    if value.chars().count() > 500 || value.chars().any(char::is_control) {
        return Err("AG_PROVIDER_NOTE".into());
    }
    Ok(value.to_owned())
}

pub fn normalize_url(raw: &str) -> Result<String, String> {
    let invalid = "AG_PROVIDER_URL";
    let url = Url::parse(raw.trim()).map_err(|_| invalid)?;
    let local = match url.host() {
        Some(Host::Domain(name)) => name.eq_ignore_ascii_case("localhost"),
        Some(Host::Ipv4(ip)) => ip.is_loopback(),
        Some(Host::Ipv6(ip)) => ip.is_loopback(),
        None => return Err(invalid.into()),
    };
    if !(url.scheme() == "https" || url.scheme() == "http" && local)
        || !url.username().is_empty()
        || url.password().is_some()
        || url.query().is_some()
        || url.fragment().is_some()
    {
        return Err(invalid.into());
    }
    let root = url.as_str().trim_end_matches('/');
    Ok(root
        .strip_suffix("/v1beta")
        .or_else(|| root.strip_suffix("/v1"))
        .unwrap_or(root)
        .trim_end_matches('/')
        .to_owned())
}

pub fn checked_key(key: &str) -> Result<String, String> {
    let key = key.trim();
    if key.is_empty() || key.len() > 8192 || !key.bytes().all(|b| b.is_ascii_graphic()) {
        return Err("AG_PROVIDER_KEY".into());
    }
    Ok(key.to_owned())
}

pub fn google_key_only(protocol: Protocol, base: &str) -> bool {
    protocol == Protocol::Genai
        && Url::parse(base)
            .is_ok_and(|url| url.host_str() == Some("generativelanguage.googleapis.com"))
}

/// Only these two top-level fields belong to the direct gateway.
#[derive(Clone, Default, PartialEq, Serialize, Deserialize)]
pub(super) struct Fields {
    gateway: Option<Value>,
    models: Option<Value>,
}

impl Fields {
    pub(super) fn for_provider(profile: &Profile, key: &str) -> Self {
        let bearer = if google_key_only(profile.protocol, &profile.base_url) {
            ""
        } else {
            key
        };
        let mut gateway = json!({
            "enabled": true, "url": profile.base_url, "apiKey": bearer, "wireProtocol": profile.protocol
        });
        if profile.protocol == Protocol::Genai {
            gateway["customHeaders"] = json!({ "x-goog-api-key": key });
        }
        let models: Vec<_> = profile
            .models
            .iter()
            .map(|id| {
                let mut row = json!({ "modelId": id });
                if let Some(&context) = profile.context_lengths.get(id) {
                    row["maxTokens"] = json!(context);
                    // agy defaults to 4096 output tokens and needs at least twice that in context.
                    if context < 8192 {
                        row["maxOutputTokens"] = json!(context / 2);
                    }
                }
                row
            })
            .collect();
        Self {
            gateway: Some(gateway),
            // Omitting the whole block lets Antigravity discover the provider's models on launch.
            models: (!models.is_empty())
                .then(|| json!({ "defaultModelId": profile.model, "list": models })),
        }
    }

    pub(super) fn same_gateway(&self, other: &Self) -> bool {
        self.gateway == other.gateway
    }

    pub(super) fn original_after(&self, applied: &Self, original: &Self) -> Self {
        Self {
            gateway: original.gateway.clone(),
            models: if self.models == applied.models {
                original.models.clone()
            } else {
                self.models.clone()
            },
        }
    }

    pub(super) fn for_login(mut self) -> Self {
        if let Some(gateway) = self.gateway.as_mut().and_then(Value::as_object_mut) {
            if gateway.get("enabled") == Some(&Value::Bool(true)) {
                gateway.insert("enabled".into(), Value::Bool(false));
            }
        }
        self
    }
}

pub(super) struct Config {
    pub(super) raw: Option<String>,
    document: Map<String, Value>,
}

impl Config {
    pub(super) fn read(path: &Path) -> Result<Self, String> {
        let raw = match fs::read_to_string(path) {
            Ok(s) => Some(s),
            Err(e) if e.kind() == ErrorKind::NotFound => None,
            Err(_) => return Err("AG_PROVIDER_CONFIG_READ".into()),
        };
        let document = match raw.as_deref() {
            None => Map::new(),
            Some(s) => serde_json::from_str(s.trim_start_matches('\u{feff}'))
                .map_err(|_| INVALID_CONFIG)?,
        };
        Ok(Self { raw, document })
    }

    pub(super) fn fields(&self) -> Fields {
        Fields {
            gateway: self.document.get("gateway").cloned(),
            models: self.document.get("models").cloned(),
        }
    }

    pub(super) fn render(mut self, fields: &Fields) -> Result<String, String> {
        for (name, value) in [("gateway", &fields.gateway), ("models", &fields.models)] {
            if let Some(value) = value {
                self.document.insert(name.to_owned(), value.clone());
            } else {
                self.document.remove(name);
            }
        }
        serde_json::to_string_pretty(&self.document)
            .map(|s| s + "\n")
            .map_err(|_| INVALID_CONFIG.into())
    }
}
