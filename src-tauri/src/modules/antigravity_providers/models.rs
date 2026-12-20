use super::gateway::{google_key_only, valid_model, Protocol};
use serde_json::Value;
use std::{collections::BTreeSet, time::Duration};

const NETWORK: &str = "AG_PROVIDER_NETWORK";
const FORMAT: &str = "AG_PROVIDER_MODELS";

fn parse(page: &Value, protocol: Protocol, ids: &mut BTreeSet<String>) -> Result<(), String> {
    let native_rows = page["models"].as_array();
    let rows = native_rows.or_else(|| page["data"].as_array()).ok_or(FORMAT)?;
    for item in rows {
        // Relay catalogs may use an OpenAI envelope even at the native endpoint.
        // In that envelope 'name' can be a display label instead of a model ID.
        let id = item.as_str().or_else(|| match (protocol, native_rows.is_some()) {
            (Protocol::Genai, true) => item["name"].as_str().or_else(|| item["id"].as_str()),
            _ => item["id"].as_str().or_else(|| item["name"].as_str()),
        });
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
    let mut next: Option<(&str, String)> = None;
    let mut seen = BTreeSet::new();
    let mut remaining = 8 * 1024 * 1024;
    let started = std::time::Instant::now();
    loop {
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
        }
        if let Some((param, value)) = &next {
            request = request.query(&[(*param, value)]);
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
        let token = page["nextPageToken"].as_str().or_else(|| page["next_page_token"].as_str())
            .filter(|s| !s.is_empty());
        let cursor = if let Some(token) = token {
            Some(("pageToken", token))
        } else if page["has_more"].as_bool() == Some(true) {
            Some(("after", page["last_id"].as_str().filter(|s| !s.is_empty())
                .ok_or("AG_PROVIDER_PAGINATION")?))
        } else {
            None
        };
        let Some((param, value)) = cursor else { break };
        // Never return a partial catalog as if it were the whole provider response.
        if value.len() > 4096 || seen.len() >= 99 || !seen.insert((param, value.to_owned())) {
            return Err("AG_PROVIDER_PAGINATION".into());
        }
        next = Some((param, value.to_owned()));
    }
    Ok(ids.into_iter().collect())
}

#[cfg(test)]
mod catalog_tests {
    use super::*;
    use serde_json::json;
    use tokio::io::{AsyncReadExt, AsyncWriteExt};

    async fn fixture(pages: Vec<(String, Value)>) -> (String, tokio::task::JoinHandle<()>) {
        let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
        let url = format!("http://{}", listener.local_addr().unwrap());
        let server = tokio::spawn(async move {
            for (path, payload) in pages {
                let (mut stream, _) = listener.accept().await.unwrap();
                let mut request = Vec::new();
                while !request.ends_with(b"\r\n\r\n") { request.push(stream.read_u8().await.unwrap()); }
                let request = String::from_utf8(request).unwrap();
                assert!(request.starts_with(&format!("GET {path} HTTP/1.1")));
                assert!(request.to_lowercase().contains("authorization: bearer fixture"));
                let body = payload.to_string();
                stream.write_all(format!("HTTP/1.1 200 OK\r\nConnection: close\r\nContent-Length: {}\r\n\r\n{body}", body.len()).as_bytes()).await.unwrap();
            }
        });
        (url, server)
    }

    #[tokio::test]
    async fn includes_late_pages_and_prefers_wire_ids_over_display_labels() {
        let mut pages = vec![("/v1beta/models".into(), json!({"models":[{"name":"models/gemini-3-fixture"}],"nextPageToken":"1"}))];
        for i in 1..11 {
            pages.push((format!("/v1beta/models?pageToken={i}"), json!({"models":[], "next_page_token":(i+1).to_string()})));
        }
        pages.push(("/v1beta/models?pageToken=11".into(), json!({"data":[{"id":"gemini-4-fixture","name":"Display name"}, "models/local-alias"]})));
        let (url, server) = fixture(pages).await;
        assert_eq!(fetch(&url, Protocol::Genai, "fixture").await.unwrap(), ["gemini-3-fixture","gemini-4-fixture","local-alias"]);
        server.await.unwrap();
    }

    #[tokio::test]
    async fn follows_compatible_cursor_and_rejects_incomplete_or_looping_catalogs() {
        let (url, server) = fixture(vec![
            ("/v1/models".into(), json!({"data":[{"id":"previous"}], "has_more":true, "last_id":"previous"})),
            ("/v1/models?after=previous".into(), json!({"data":[{"id":"newer"}], "has_more":false})),
        ]).await;
        assert_eq!(fetch(&url, Protocol::Openai,"fixture").await.unwrap(), ["newer","previous"]);
        server.await.unwrap();
        let page = json!({"models":[{"name":"models/partial"}],"nextPageToken":"again"});
        let (url, server) = fixture(vec![("/v1beta/models".into(),page.clone()), ("/v1beta/models?pageToken=again".into(),page)]).await;
        assert_eq!(fetch(&url,Protocol::Genai,"fixture").await.unwrap_err(),"AG_PROVIDER_PAGINATION");
        server.await.unwrap();
    }
}
