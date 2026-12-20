use crate::modules::{
    account, antigravity_legacy_instance as desktop,
    antigravity_providers::{
        gateway::{google_key_only, normalize_url, Profile, Protocol},
        models, with_store, Catalog, RecycledProvider,
    },
    process,
};
use uuid::Uuid;

async fn blocking<T: Send + 'static>(
    work: impl FnOnce() -> Result<T, String> + Send + 'static,
) -> Result<T, String> {
    tokio::task::spawn_blocking(work)
        .await
        .map_err(|_| "AG_PROVIDER_STORAGE")?
}

#[tauri::command]
pub async fn antigravity_provider_list() -> Result<Catalog, String> {
    blocking(|| with_store(|providers| providers.list())).await
}

#[tauri::command]
pub async fn antigravity_provider_save(
    id: Option<Uuid>,
    profile: Profile,
    api_key: Option<String>,
) -> Result<Catalog, String> {
    blocking(move || with_store(|providers| providers.save(id, profile, api_key.as_deref()))).await
}

#[tauri::command]
pub async fn antigravity_provider_delete(id: Uuid) -> Result<Catalog, String> {
    blocking(move || with_store(|providers| providers.delete(id))).await
}

#[tauri::command]
pub async fn antigravity_provider_annotate(
    id: Uuid,
    tags: Option<Vec<String>>,
    note: Option<String>,
) -> Result<Catalog, String> {
    blocking(move || with_store(|p| p.annotate(id, tags, note))).await
}

#[tauri::command]
pub async fn antigravity_provider_refresh(id: Uuid) -> Result<Catalog, String> {
    let source = blocking(move || with_store(|p| p.refresh_source(id))).await?;
    let count = models::fetch(&source.0, source.1, &source.2).await?.len();
    blocking(move || with_store(|p| p.record_refresh(id, &source, count))).await
}

#[tauri::command]
pub async fn list_antigravity_provider_recycled_accounts() -> Result<Vec<RecycledProvider>, String>
{
    blocking(|| with_store(|p| Ok(p.recycled()))).await
}

#[tauri::command]
pub async fn restore_antigravity_provider_recycled_account(recycle_id: Uuid) -> Result<(), String> {
    blocking(move || with_store(|p| p.restore_card(recycle_id))).await
}

#[tauri::command]
pub async fn delete_antigravity_provider_recycled_accounts(
    recycle_ids: Vec<Uuid>,
) -> Result<(), String> {
    blocking(move || with_store(|p| p.purge(&recycle_ids))).await
}

#[tauri::command]
pub async fn antigravity_provider_models(
    id: Option<Uuid>,
    base_url: String,
    protocol: Protocol,
    api_key: Option<String>,
    compatible_catalog: Option<bool>,
) -> Result<Vec<String>, String> {
    let base = normalize_url(&base_url)?;
    let listing = if compatible_catalog == Some(true) {
        if protocol != Protocol::Genai || google_key_only(protocol, &base) {
            return Err("AG_PROVIDER_URL".into());
        }
        Protocol::Openai
    } else {
        protocol
    };
    let endpoint = base.clone();
    let key = blocking(move || {
        with_store(|providers| providers.key_for(id, &endpoint, protocol, api_key.as_deref()))
    })
    .await?;
    // Reuse a saved key only after validating its original address AND protocol.
    // The optional catalog is on the same base URL and never changes the card's wire protocol.
    models::fetch(&base, listing, &key).await
}

#[tauri::command]
pub async fn antigravity_provider_launch(id: Uuid, enable: bool) -> Result<Catalog, String> {
    let permit = account::try_begin_antigravity_switch(&account::ANTIGRAVITY_SWITCH_GATE)?;
    blocking(move || {
        let _permit = permit;
        process::ensure_antigravity_legacy_launch_path_configured()?;
        let settings = desktop::load_default_settings()?;
        let args = process::parse_extra_args(&settings.extra_args);
        let dir = desktop::get_default_user_data_dir()?
            .to_string_lossy()
            .into_owned();
        with_store(|providers| {
            providers.switch(
                id,
                enable,
                || {
                    #[cfg(windows)]
                    process::close_antigravity_legacy_for_shared_switch(&dir)?;
                    #[cfg(not(windows))]
                    process::close_antigravity_legacy_instances(
                        std::slice::from_ref(&dir),
                        &dir,
                        20,
                        process::AntigravityCloseMode::Restart,
                    )?;
                    let _ = desktop::update_default_pid(None);
                    Ok(())
                },
                || {
                    let pid = process::start_antigravity_gateway(&args)?;
                    let _ = desktop::update_default_pid(Some(pid));
                    Ok(())
                },
            )?;
            providers.list()
        })
    })
    .await
}
