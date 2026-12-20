use super::gateway::{google_key_only, valid_model, Protocol};
use serde_json::Value;
use std::{collections::BTreeSet, time::Duration};

const NETWORK: &str = "AG_PROVIDER_NETWORK";
const FORMAT: &str = "AG_PROVIDER_MODELS";

fn parse(page: &Value, protocol: Protocol, ids: &mut BTreeSet<String>) -> Result<(), String> {
    let rows = page["models"]
        .as_array()
        .or_else(|| page["data"].as_array())
        .ok_or(FORMAT)?;
    for item in rows {
        let id = match protocol {
            Protocol::Genai => item["name"].as_str().or_else(|| item["id"].as_str()),
            Protocol::Openai => item["id"].as_str(),
        };
        let Some(id) = id.map(str::trim) else {
            continue;
        };
        let id = match protocol {
            Protocol::Genai => id.strip_prefix("models/").unwrap_or(id),
            Protocol::Openai => id,
        };
        if valid_model(id) {
            ids.insert(id.to_owned());
        }
    }
    Ok(())
}

pub(crate) async fn fetch(
    base: &str,
    protocol: Protocol,
    key: &str,
) -> Result<Vec<String>, String> {
    let version = match protocol {
        Protocol::Genai => "v1beta",
        Protocol::Openai => "v1",
    };
    let url = format!("{base}/{version}/models");
    let client = reqwest::Client::builder()
        .redirect(reqwest::redirect::Policy::none())
        .build()
        .map_err(|_| NETWORK)?;
    let mut ids = BTreeSet::new();
    let mut next = String::new();
    let mut remaining = 8 * 1024 * 1024;
    let started = std::time::Instant::now();
    for _ in 0..10 {
        let mut request = client.get(&url).timeout(
            Duration::from_secs(20)
                .checked_sub(started.elapsed())
                .ok_or(NETWORK)?,
        );
        if !google_key_only(protocol, base) {
            request = request.bearer_auth(key);
        }
        if protocol == Protocol::Genai {
            request = request.header("x-goog-api-key", key);
            if !next.is_empty() {
                request = request.query(&[("pageToken", &next)]);
            }
        }
        let mut response = request.send().await.map_err(|_| NETWORK)?;
        if !response.status().is_success() {
            return Err(format!("AG_PROVIDER_HTTP_{}", response.status().as_u16()));
        }
        let mut bytes = Vec::new();
        while let Some(chunk) = response.chunk().await.map_err(|_| NETWORK)? {
            if chunk.len() > remaining {
                return Err(FORMAT.into());
            }
            remaining -= chunk.len();
            bytes.extend_from_slice(&chunk);
        }
        let page: Value = serde_json::from_slice(&bytes).map_err(|_| FORMAT)?;
        parse(&page, protocol, &mut ids)?;
        let Some(token) = page["nextPageToken"].as_str() else {
            break;
        };
        if protocol != Protocol::Genai || token.is_empty() || token == next {
            break;
        }
        next = token.to_owned();
    }
    if ids.is_empty() {
        return Err(FORMAT.into());
    }
    Ok(ids.into_iter().collect())
}
