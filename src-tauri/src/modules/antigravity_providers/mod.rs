pub(crate) mod gateway;
pub(crate) mod models;
#[cfg(test)]
mod tests;

use self::gateway::{checked_key, Config, Fields, Profile, Protocol};
use super::{account, atomic_write, secure_account_storage::LocalVaultCipher};
use serde::{Deserialize, Serialize};
use std::{fs, io::ErrorKind, path::PathBuf, sync::Mutex};
use uuid::Uuid;

const VAULT: &str = "antigravity-providers";
const FILE: &str = "antigravity-providers.json";
const CHANGED: &str = "AG_PROVIDER_CONFIG_CHANGED";
static LOCK: Mutex<()> = Mutex::new(());

#[derive(Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Card {
    pub id: Uuid,
    #[serde(flatten)]
    pub profile: Profile,
    pub created_at: i64,
    pub last_switched_at: Option<i64>,
    #[serde(default)]
    pub tags: Vec<String>,
    #[serde(default)]
    pub refresh: Option<ModelRefresh>,
}

#[derive(Clone, Serialize, Deserialize)]
pub struct ModelRefresh {
    pub at: i64,
    pub count: usize,
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Catalog {
    pub cards: Vec<Card>,
    pub configured_id: Option<Uuid>,
    pub pending_changes: bool,
}

#[derive(Serialize, Deserialize)]
struct Entry {
    card: Card,
    key: String,
}

#[derive(Serialize, Deserialize)]
struct Archived {
    id: Uuid,
    deleted_at: i64,
    entry: Entry,
}

#[derive(Serialize)]
pub struct RecycledProvider {
    id: Uuid,
    account_id: Uuid,
    email: String,
    deleted_at: i64,
}

#[derive(Clone, Serialize, Deserialize)]
struct Binding {
    id: Uuid,
    original: Fields,
    applied: Fields,
    switched_at: i64,
}

#[derive(Serialize, Deserialize)]
struct Transition {
    target: Fields,
    next: Option<Binding>,
}

#[derive(Default, Serialize, Deserialize)]
struct Store {
    entries: Vec<Entry>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    recycled: Vec<Archived>,
    binding: Option<Binding>,
    // Saved before the client file changes. The client file resolves an interrupted commit.
    pending: Option<Transition>,
}

pub(crate) struct Providers {
    root: PathBuf,
    live: PathBuf,
    store: Store,
}

pub(crate) fn with_store<T>(
    run: impl FnOnce(&mut Providers) -> Result<T, String>,
) -> Result<T, String> {
    let _lock = LOCK.lock().map_err(|_| "AG_PROVIDER_STORAGE")?;
    let home = dirs::home_dir().ok_or("AG_PROVIDER_CONFIG_READ")?;
    let live = home.join(".gemini").join("config").join("config.json");
    run(&mut Providers::open(account::get_data_dir()?, live)?)
}

impl Providers {
    fn open(root: PathBuf, live: PathBuf) -> Result<Self, String> {
        let store = match fs::read_to_string(root.join(FILE)) {
            Ok(raw) => LocalVaultCipher::open(&root, false)?.unseal(VAULT, &raw)?,
            Err(e) if e.kind() == ErrorKind::NotFound => Store::default(),
            Err(_) => return Err("AG_PROVIDER_STORAGE".into()),
        };
        let mut providers = Self { root, live, store };
        if providers.store.pending.is_some() {
            let observed = Config::read(&providers.live)?.fields();
            providers.finish(&observed)?;
        }
        Ok(providers)
    }

    fn persist(&self) -> Result<(), String> {
        let encrypted = LocalVaultCipher::open(&self.root, true)?.seal(VAULT, &self.store)?;
        atomic_write::write_secret_string_atomic(&self.root.join(FILE), &encrypted)
    }

    fn entry(&self, id: Uuid) -> Result<&Entry, String> {
        self.store
            .entries
            .iter()
            .find(|entry| entry.card.id == id)
            .ok_or_else(|| "AG_PROVIDER_MISSING".into())
    }

    fn entry_mut(&mut self, id: Uuid) -> Result<&mut Entry, String> {
        self.store
            .entries
            .iter_mut()
            .find(|e| e.card.id == id)
            .ok_or_else(|| "AG_PROVIDER_MISSING".into())
    }

    pub(crate) fn refresh_source(&self, id: Uuid) -> Result<(String, Protocol, String), String> {
        let entry = self.entry(id)?;
        Ok((
            entry.card.profile.base_url.clone(),
            entry.card.profile.protocol,
            entry.key.clone(),
        ))
    }

    pub(crate) fn record_refresh(
        &mut self,
        id: Uuid,
        source: &(String, Protocol, String),
        count: usize,
    ) -> Result<Catalog, String> {
        let entry = self.entry_mut(id)?;
        if entry.card.profile.base_url != source.0
            || entry.card.profile.protocol != source.1
            || entry.key != source.2
        {
            return Err(CHANGED.into());
        }
        entry.card.refresh = Some(ModelRefresh {
            at: chrono::Utc::now().timestamp(),
            count,
        });
        self.persist_catalog()
    }

    pub(crate) fn annotate(
        &mut self,
        id: Uuid,
        tags: Option<Vec<String>>,
        note: Option<String>,
    ) -> Result<Catalog, String> {
        let note = note.as_deref().map(gateway::checked_note).transpose()?;
        let entry = self.entry_mut(id)?;
        if let Some(tags) = tags {
            let mut normalized = Vec::new();
            for raw in tags {
                let tag = raw.trim().to_lowercase();
                if tag.is_empty() || normalized.contains(&tag) {
                    continue;
                }
                if tag.chars().count() > 20
                    || tag.chars().any(char::is_control)
                    || normalized.len() >= 10
                {
                    return Err("AG_PROVIDER_TAGS".into());
                }
                normalized.push(tag);
            }
            entry.card.tags = normalized;
        }
        if let Some(note) = note {
            entry.card.profile.note = note;
        }
        self.persist_catalog()
    }

    fn apply_target(
        &mut self,
        config: Config,
        target: Fields,
        next: Option<Binding>,
    ) -> Result<(), String> {
        let expected = config.raw.clone();
        let changed = config.fields() != target;
        let content = config.render(&target)?;
        self.store.pending = Some(Transition {
            target: target.clone(),
            next,
        });
        self.persist()?;
        if changed
            && !atomic_write::replace_private_string_if_matches(
                &self.live,
                expected.as_deref(),
                Some(&content),
            )?
        {
            return Err(CHANGED.into());
        }
        self.finish(&target)
    }

    fn finish(&mut self, observed: &Fields) -> Result<(), String> {
        if let Some(pending) = self.store.pending.take() {
            if &pending.target == observed {
                if let Some(binding) = &pending.next {
                    if let Some(entry) = self
                        .store
                        .entries
                        .iter_mut()
                        .find(|e| e.card.id == binding.id)
                    {
                        entry.card.last_switched_at = Some(binding.switched_at);
                    }
                }
                self.store.binding = pending.next;
            }
            self.persist()?;
        }
        Ok(())
    }

    pub(crate) fn list(&self) -> Result<Catalog, String> {
        let mut catalog = Catalog {
            cards: self.store.entries.iter().map(|e| e.card.clone()).collect(),
            configured_id: None,
            pending_changes: false,
        };
        if let Some(binding) = &self.store.binding {
            let fields = Config::read(&self.live)?.fields();
            if fields.same_gateway(&binding.applied) {
                let entry = self.entry(binding.id)?;
                catalog.configured_id = Some(binding.id);
                catalog.pending_changes =
                    fields != Fields::for_provider(&entry.card.profile, &entry.key);
            }
        }
        Ok(catalog)
    }

    pub(crate) fn key_for(
        &self,
        id: Option<Uuid>,
        url: &str,
        protocol: Protocol,
        key: Option<&str>,
    ) -> Result<String, String> {
        if let Some(key) = key.filter(|s| !s.is_empty()) {
            return checked_key(key);
        }
        let entry = self.entry(id.ok_or("AG_PROVIDER_KEY")?)?;
        if entry.card.profile.base_url != url || entry.card.profile.protocol != protocol {
            return Err("AG_PROVIDER_KEY_CHANGED".into());
        }
        Ok(entry.key.clone())
    }

    pub(crate) fn save(
        &mut self,
        id: Option<Uuid>,
        profile: Profile,
        key: Option<&str>,
    ) -> Result<Catalog, String> {
        let profile = profile.normalize()?;
        let key = self.key_for(id, &profile.base_url, profile.protocol, key)?;
        if let Some(id) = id {
            let entry = self.entry_mut(id)?;
            if entry.card.profile.base_url != profile.base_url
                || entry.card.profile.protocol != profile.protocol
                || entry.key != key
            {
                entry.card.refresh = None;
            }
            entry.card.profile = profile;
            entry.key = key;
        } else {
            self.store.entries.push(Entry {
                card: Card {
                    id: Uuid::new_v4(),
                    profile,
                    created_at: chrono::Utc::now().timestamp(),
                    last_switched_at: None,
                    tags: Vec::new(),
                    refresh: None,
                },
                key,
            });
        }
        self.persist_catalog()
    }

    // A malformed live configuration must not turn a successful save into a failed
    // response, which would leave a duplicate card if the user retried.
    fn persist_catalog(&self) -> Result<Catalog, String> {
        let catalog = self.list()?;
        self.persist()?;
        Ok(catalog)
    }

    pub(crate) fn delete(&mut self, id: Uuid) -> Result<Catalog, String> {
        self.entry(id)?;
        if self.store.binding.as_ref().is_some_and(|b| b.id == id) {
            let current = Config::read(&self.live)?.fields();
            if self
                .store
                .binding
                .as_ref()
                .is_some_and(|b| current.same_gateway(&b.applied))
            {
                return Err("AG_PROVIDER_IN_USE".into());
            }
            self.store.binding = None;
        }
        let index = self
            .store
            .entries
            .iter()
            .position(|e| e.card.id == id)
            .ok_or("AG_PROVIDER_MISSING")?;
        let entry = self.store.entries.remove(index);
        self.store.recycled.push(Archived {
            id: Uuid::new_v4(),
            deleted_at: chrono::Utc::now().timestamp(),
            entry,
        });
        self.persist_catalog()
    }

    pub(crate) fn recycled(&self) -> Vec<RecycledProvider> {
        self.store
            .recycled
            .iter()
            .rev()
            .map(|r| RecycledProvider {
                id: r.id,
                account_id: r.entry.card.id,
                email: r.entry.card.profile.name.clone(),
                deleted_at: r.deleted_at,
            })
            .collect()
    }

    pub(crate) fn restore_card(&mut self, recycle_id: Uuid) -> Result<(), String> {
        let pos = self
            .store
            .recycled
            .iter()
            .position(|r| r.id == recycle_id)
            .ok_or("AG_PROVIDER_MISSING")?;
        let id = self.store.recycled[pos].entry.card.id;
        if self.store.entries.iter().any(|e| e.card.id == id) {
            return Err(CHANGED.into());
        }
        self.store
            .entries
            .push(self.store.recycled.remove(pos).entry);
        self.persist()
    }

    pub(crate) fn purge(&mut self, recycle_ids: &[Uuid]) -> Result<(), String> {
        let ids: std::collections::HashSet<_> = recycle_ids.iter().collect();
        self.store.recycled.retain(|r| !ids.contains(&r.id));
        self.persist()
    }

    pub(crate) fn switch(
        &mut self,
        id: Uuid,
        enable: bool,
        close: impl FnOnce() -> Result<(), String>,
        launch: impl FnOnce() -> Result<(), String>,
    ) -> Result<(), String> {
        let entry = self.entry(id)?;
        let observed = Config::read(&self.live)?.fields();
        let active = self
            .store
            .binding
            .as_ref()
            .filter(|b| observed.same_gateway(&b.applied));
        if !enable && active.map(|b| b.id) != Some(id) {
            return Err(CHANGED.into());
        }
        let original = match active {
            Some(b) => observed.original_after(&b.applied, &b.original),
            None => observed.clone(),
        };
        let applied = Fields::for_provider(&entry.card.profile, &entry.key);
        close()?;
        // The closing desktop may have flushed settings. Merge that last write before launching.
        let configured = (|| {
            let config = Config::read(&self.live)?;
            if config.fields() != observed {
                return Err(CHANGED.into());
            }
            if !enable {
                return self.apply_target(config, original, None);
            }
            let next = Binding {
                id,
                original,
                applied: applied.clone(),
                switched_at: chrono::Utc::now().timestamp(),
            };
            self.apply_target(config, applied, Some(next))
        })();
        let launched = launch();
        match (configured, launched) {
            (Ok(()), Err(e)) => Err(format!("AG_PROVIDER_LAUNCH_FAILED: {e}")),
            (Err(e), Err(restart)) => Err(format!("{e} · {restart}")),
            (result, Ok(())) => result,
        }
    }

    fn restore_login(&mut self) -> Result<(), String> {
        let Some(binding) = &self.store.binding else {
            return Ok(());
        };
        let config = Config::read(&self.live)?;
        let current = config.fields();
        if !current.same_gateway(&binding.applied) {
            // Another app owns the gateway now.
            self.store.binding = None;
            return self.persist();
        }
        let original = current.original_after(&binding.applied, &binding.original);
        self.apply_target(config, original.for_login(), None)
    }
}

pub(crate) fn is_configured() -> Result<bool, String> {
    with_store(|providers| Ok(providers.list()?.configured_id.is_some()))
}

pub(crate) fn restore_for_account() -> Result<(), String> {
    with_store(Providers::restore_login)
}
