use super::gateway::normalize_url;
use super::*;
use serde_json::{json, Value};
use std::cell::Cell;

fn setup() -> (tempfile::TempDir, Providers) {
    let dir = tempfile::tempdir().unwrap();
    let providers =
        Providers::open(dir.path().into(), dir.path().join("config/config.json")).unwrap();
    (dir, providers)
}

fn profile(protocol: Protocol) -> Profile {
    Profile {
        name: "Test".into(),
        note: String::new(),
        website: String::new(),
        template_id: String::new(),
        protocol,
        base_url: "https://example.invalid/prefix/v1/".into(),
        model: "second".into(),
        models: vec!["first".into(), "second".into(), "first".into()],
        context_lengths: Default::default(),
    }
}

fn live(path: &std::path::Path) -> Value {
    serde_json::from_str(&fs::read_to_string(path).unwrap()).unwrap()
}

#[test]
fn card_actions_keep_metadata_and_credentials_separate_from_the_live_gateway() {
    let (_dir, mut s) = setup();
    let mut custom = profile(Protocol::Genai);
    custom.models.clear();
    custom.model.clear();
    let id = s
        .save(None, custom.clone(), Some("fixture-private-key"))
        .unwrap()
        .cards[0]
        .id;
    s.switch(id, true, || Ok(()), || Ok(())).unwrap();
    let before = live(&s.live);
    let source = s.refresh_source(id).unwrap();
    s.annotate(
        id,
        Some(vec![" Work ".into(), "work".into()]),
        Some(" notes ".into()),
    )
    .unwrap();
    let result = s.record_refresh(id, &source, 3).unwrap();
    assert!(!result.pending_changes);
    assert_eq!(result.cards[0].tags, ["work"]);
    assert_eq!(result.cards[0].profile.note, "notes");
    assert_eq!(result.cards[0].refresh.as_ref().unwrap().count, 3);
    assert!(result.cards[0].profile.models.is_empty() && result.cards[0].profile.model.is_empty());
    assert_eq!(live(&s.live), before);
    assert_eq!(s.delete(id).err().as_deref(), Some("AG_PROVIDER_IN_USE"));
    assert!(s.recycled().is_empty());
    s.switch(id, false, || Ok(()), || Ok(())).unwrap();
    s.delete(id).unwrap();
    assert!(s.list().unwrap().cards.is_empty());
    let mut s = Providers::open(s.root, s.live).unwrap();
    let archived = s.recycled();
    assert_eq!(archived[0].account_id, id);
    assert!(!serde_json::to_string(&archived)
        .unwrap()
        .contains("fixture-private-key"));
    assert!(!fs::read_to_string(s.root.join(FILE))
        .unwrap()
        .contains("fixture-private-key"));
    s.restore_card(archived[0].id).unwrap();
    assert!(s.recycled().is_empty() && s.list().unwrap().configured_id.is_none());
    assert_eq!(s.entry(id).unwrap().key, "fixture-private-key");
    assert_eq!(s.entry(id).unwrap().card.tags, ["work"]);
    assert_eq!(s.entry(id).unwrap().card.profile.note, "notes");
    s.save(Some(id), custom, Some("replacement-key")).unwrap();
    assert!(s.record_refresh(id, &source, 4).is_err());
    assert!(s.entry(id).unwrap().card.refresh.is_none());
    s.delete(id).unwrap();
    let fresh = s.recycled()[0].id;
    assert_ne!(fresh, archived[0].id);
    s.purge(&[archived[0].id, id]).unwrap();
    assert_eq!(s.recycled()[0].id, fresh);
    s.purge(&[fresh]).unwrap();
    assert!(Providers::open(s.root, s.live)
        .unwrap()
        .recycled()
        .is_empty());
}

#[test]
fn older_cards_gain_empty_metadata_and_annotations_have_limits() {
    let (_dir, mut s) = setup();
    let id = s
        .save(None, profile(Protocol::Openai), Some("fixture"))
        .unwrap()
        .cards[0]
        .id;
    let mut old = serde_json::to_value(&s.store).unwrap();
    old.as_object_mut().unwrap().remove("recycled");
    let card = old["entries"][0]["card"].as_object_mut().unwrap();
    card.remove("tags");
    card.remove("refresh");
    s.store = serde_json::from_value(old).unwrap();
    assert!(s.entry(id).unwrap().card.tags.is_empty());
    assert!(s.entry(id).unwrap().card.refresh.is_none());
    assert!(s.annotate(id, Some(vec!["x".repeat(21)]), None).is_err());
    assert!(s.annotate(id, None, Some("x".repeat(501))).is_err());
}

#[test]
fn custom_provider_without_model_ids_discovers_models_and_restores_previous_settings() {
    let (_dir, mut store) = setup();
    let original = json!({"models":{"defaultModelId":"previous"}, "userSettings":{"theme":"dark"}});
    atomic_write::write_secret_string_atomic(&store.live, &original.to_string()).unwrap();
    let mut custom = profile(Protocol::Genai);
    custom.models.clear();
    custom.model.clear();
    custom.note = " Test relay ".into();
    custom.website = "https://docs.example.invalid/".into();
    custom.template_id = "custom".into();
    let id = store.save(None, custom, Some("test-only")).unwrap().cards[0].id;
    let mut store = Providers::open(store.root, store.live).unwrap();
    let saved = &store.entry(id).unwrap().card.profile;
    assert_eq!(saved.note, "Test relay");
    assert_eq!(saved.website, "https://docs.example.invalid/");
    assert_eq!(saved.template_id, "custom");
    store.switch(id, true, || Ok(()), || Ok(())).unwrap();
    let doc = live(&store.live);
    assert_eq!(doc["gateway"]["wireProtocol"], "genai");
    for key in ["models", "note", "website", "templateId"] {
        assert!(doc.get(key).is_none());
    }
    assert!(!store.list().unwrap().pending_changes);
    store.switch(id, false, || Ok(()), || Ok(())).unwrap();
    assert_eq!(live(&store.live), original);
}

#[test]
fn old_profiles_keep_their_protocol_and_explicit_models_still_require_valid_ids() {
    let old: Profile = serde_json::from_value(json!({
        "name":"Saved", "baseUrl":"https://relay.example.invalid", "protocol":"openai", "model":"old-chat"
    })).unwrap();
    let old = old.normalize().unwrap();
    assert!(old.protocol == Protocol::Openai);
    assert_eq!(old.models, ["old-chat"]);
    assert!(old.template_id.is_empty() && old.note.is_empty() && old.website.is_empty());
    let mut custom = profile(Protocol::Genai);
    custom.model.clear();
    custom.models = vec!["models/first".into(), "first".into()];
    assert_eq!(custom.clone().normalize().unwrap().model, "first");
    custom.model = "models/".into();
    assert!(custom.clone().normalize().is_err());
    custom.model.clear();
    custom.website = "file:///not-a-website".into();
    assert!(custom.normalize().is_err());
}

#[test]
fn save_is_private_and_switch_writes_before_launch_then_restores() {
    let (_dir, mut store) = setup();
    store
        .save(None, profile(Protocol::Openai), Some("mock-key-private"))
        .unwrap();
    let list = store.list().unwrap();
    let id = list.cards[0].id;
    assert!(!serde_json::to_string(&list)
        .unwrap()
        .contains("mock-key-private"));
    assert!(!fs::read_to_string(store.root.join(FILE))
        .unwrap()
        .contains("mock-key-private"));
    assert!(!store.live.exists());
    let path = store.live.clone();
    let closed = Cell::new(false);
    store.switch(id, true, || {
        closed.set(true);
        fs::create_dir_all(path.parent().unwrap()).unwrap();
        fs::write(&path, r#"{"plugins":{"keep":true}}"#).unwrap();
        Ok(())
    }, || {
        assert!(closed.get());
        let doc = live(&path);
        assert_eq!(doc["gateway"], json!({"enabled":true,"apiKey":"mock-key-private","url":"https://example.invalid/prefix","wireProtocol":"openai"}));
        assert_eq!(doc["models"], json!({"defaultModelId":"second","list":[{"modelId":"first"},{"modelId":"second"}]}));
        assert_eq!(doc["plugins"]["keep"], true);
        Ok(())
    }).unwrap();
    let mut reopened = Providers::open(store.root, path.clone()).unwrap();
    assert_eq!(reopened.list().unwrap().configured_id, Some(id));
    assert!(reopened.list().unwrap().cards[0].last_switched_at.is_some());
    assert!(reopened.delete(id).is_err());
    reopened.restore_login().unwrap();
    assert_eq!(live(&path), json!({"plugins":{"keep":true}}));
    reopened.delete(id).unwrap();
    assert!(reopened.list().unwrap().cards.is_empty());
}

#[test]
fn google_and_relay_use_correct_headers_and_preserve_original_gateway_across_switches() {
    let (_dir, mut store) = setup();
    let mut google = profile(Protocol::Genai);
    google.base_url = "https://generativelanguage.googleapis.com/v1beta".into();
    google.model = "models/first".into();
    store.save(None, google, Some("google-test")).unwrap();
    store
        .save(None, profile(Protocol::Genai), Some("relay-test"))
        .unwrap();
    let cards = store.list().unwrap().cards;
    let original = json!({"gateway":{"enabled":true,"url":"https://old.invalid"},"models":{"other":true},"userSettings":{"theme":"dark"}});
    atomic_write::write_secret_string_atomic(&store.live, &original.to_string()).unwrap();
    store
        .switch(cards[0].id, true, || Ok(()), || Ok(()))
        .unwrap();
    let doc = live(&store.live);
    assert_eq!(doc["gateway"]["apiKey"], "");
    assert_eq!(
        doc["gateway"]["customHeaders"]["x-goog-api-key"],
        "google-test"
    );
    assert_eq!(doc["models"]["defaultModelId"], "first");
    store
        .switch(cards[1].id, true, || Ok(()), || Ok(()))
        .unwrap();
    assert_eq!(live(&store.live)["gateway"]["apiKey"], "relay-test");
    store
        .switch(cards[1].id, false, || Ok(()), || Ok(()))
        .unwrap();
    assert_eq!(live(&store.live), original);
    assert_eq!(store.list().unwrap().configured_id, None);
}

#[test]
fn failure_and_concurrent_edits_do_not_lose_settings() {
    let (_dir, mut store) = setup();
    store
        .save(None, profile(Protocol::Openai), Some("test-key"))
        .unwrap();
    let id = store.list().unwrap().cards[0].id;
    assert!(store
        .switch(id, true, || Err("close".into()), || panic!())
        .is_err());
    assert!(!store.live.exists());
    let path = store.live.clone();
    assert!(store
        .switch(
            id,
            true,
            || atomic_write::write_secret_string_atomic(&path, r#"{"gateway":{"url":"external"}}"#),
            || Ok(())
        )
        .is_err());
    assert_eq!(live(&path)["gateway"]["url"], "external");
    assert!(store
        .switch(id, true, || Ok(()), || Err("launch".into()))
        .is_err());
    assert_eq!(store.list().unwrap().configured_id, Some(id));
    let mut edited = profile(Protocol::Openai);
    edited.model = "first".into();
    store.save(Some(id), edited, None).unwrap();
    assert!(store.list().unwrap().pending_changes);
    fs::write(&path, r#"{"gateway":{"url":"other"}}"#).unwrap();
    store.restore_login().unwrap();
    assert_eq!(live(&path)["gateway"]["url"], "other");
    fs::write(&path, "invalid").unwrap();
    assert!(store.switch(id, true, || panic!(), || panic!()).is_err());
    assert_eq!(fs::read_to_string(path).unwrap(), "invalid");
}

#[test]
fn custom_context_is_applied_per_model_and_invalid_config_does_not_commit_a_new_card() {
    let (_dir, mut store) = setup();
    let mut custom = profile(Protocol::Openai);
    custom.context_lengths.insert("second".into(), 0);
    assert!(store.save(None, custom.clone(), Some("test-key")).is_err());
    custom.context_lengths.insert("second".into(), 4096);
    custom.context_lengths.insert("first".into(), 32768);
    custom.context_lengths.insert("removed".into(), 65536);
    let catalog = store.save(None, custom, Some("test-key")).unwrap();
    assert_eq!(catalog.cards[0].profile.context_lengths.len(), 2);
    store
        .switch(catalog.cards[0].id, true, || Ok(()), || Ok(()))
        .unwrap();
    assert_eq!(
        live(&store.live)["models"]["list"],
        json!([
            {"modelId":"first", "maxTokens":32768},
            {"modelId":"second", "maxTokens":4096, "maxOutputTokens":2048}
        ])
    );
    let before = fs::read(store.root.join(FILE)).unwrap();
    fs::write(&store.live, "invalid").unwrap();
    assert!(store
        .save(None, profile(Protocol::Openai), Some("test-key"))
        .is_err());
    assert_eq!(fs::read(store.root.join(FILE)).unwrap(), before);
}

#[test]
fn stored_keys_cannot_follow_endpoint_changes() {
    let (_dir, mut store) = setup();
    store
        .save(None, profile(Protocol::Openai), Some("test-key"))
        .unwrap();
    let id = store.list().unwrap().cards[0].id;
    assert!(store
        .key_for(Some(id), "https://other.invalid", Protocol::Openai, None)
        .is_err());
    assert!(store
        .key_for(
            Some(id),
            "https://example.invalid/prefix",
            Protocol::Genai,
            None
        )
        .is_err());
    for url in [
        "file:///x",
        "https://a:b@example.invalid",
        "https://example.invalid?key=1",
        "http://example.invalid",
    ] {
        assert!(normalize_url(url).is_err());
    }
    assert_eq!(
        normalize_url("http://127.0.0.1:5000/v1").unwrap(),
        "http://127.0.0.1:5000"
    );
}

#[tokio::test]
async fn fetches_both_wire_formats_and_handles_pagination_and_http_errors() {
    use tokio::io::{AsyncReadExt, AsyncWriteExt};
    let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
    let base = format!("http://{}/bridge", listener.local_addr().unwrap());
    let server = tokio::spawn(async move {
        for (uri, status, body) in [
            (
                "/v1/models",
                "200 OK",
                r#"{"data":[{"id":"org/chat"},{"id":"org/chat"}]}"#,
            ),
            (
                "/v1beta/models",
                "200 OK",
                r#"{"models":[{"name":"models/flash"}],"nextPageToken":"more"}"#,
            ),
            (
                "/v1beta/models?pageToken=more",
                "200 OK",
                r#"{"models":[{"name":"models/pro"}]}"#,
            ),
            ("/v1/models", "401 Unauthorized", "private failure details"),
        ] {
            let (mut socket, _) = listener.accept().await.unwrap();
            let mut request = Vec::new();
            while !request.ends_with(b"\r\n\r\n") {
                let byte = socket.read_u8().await.unwrap();
                request.push(byte);
            }
            let request = String::from_utf8(request).unwrap();
            assert!(request.starts_with(&format!("GET /bridge{uri} HTTP/1.1")));
            let headers = request.to_ascii_lowercase();
            assert!(headers.contains("authorization: bearer test-only"));
            assert_eq!(
                headers.contains("x-goog-api-key: test-only"),
                uri.starts_with("/v1beta")
            );
            let reply = format!(
                "HTTP/1.1 {status}\r\nConnection: close\r\nContent-Length: {}\r\n\r\n{body}",
                body.len()
            );
            socket.write_all(reply.as_bytes()).await.unwrap();
        }
    });
    let openai = models::fetch(&base, Protocol::Openai, "test-only")
        .await
        .unwrap();
    assert_eq!(openai, ["org/chat"]);
    let gemini = models::fetch(&base, Protocol::Genai, "test-only")
        .await
        .unwrap();
    assert_eq!(gemini, ["flash", "pro"]);
    let error = models::fetch(&base, Protocol::Openai, "test-only")
        .await
        .unwrap_err();
    assert_eq!(error, "AG_PROVIDER_HTTP_401");
    server.await.unwrap();
}
