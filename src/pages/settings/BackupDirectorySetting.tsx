import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { open } from '@tauri-apps/plugin-dialog';
import { FolderOpen } from 'lucide-react';
import {
  AUTO_BACKUP_STATE_CHANGED_EVENT, BACKUP_DIRECTORY_MIGRATION_PROGRESS_EVENT,
  cancelBackupDirectoryChange, changeBackupDirectory, getAutoBackupSettings, openAutoBackupDir,
  previewBackupDirectoryChange, type BackupDirectoryMigrationPreview, type BackupDirectoryMigrationProgress,
} from '../../services/scheduledBackupService';
import { subscribeTauriEvent } from '../../utils/tauriEventListener';

export function BackupDirectorySetting() {
  const { t } = useTranslation();
  const prefix = 'settings.transfer.backup.';
  const [directory, setDirectory] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [preview, setPreview] = useState<BackupDirectoryMigrationPreview | null>(null);
  const [progress, setProgress] = useState<BackupDirectoryMigrationProgress | null>(null);
  const migration = useRef<string | null>(null);
  useEffect(() => {
    let revision = 0;
    const reload = () => {
      const current = ++revision;
      void getAutoBackupSettings().then(settings => {
        if (current === revision) setDirectory(settings.directory_path);
      }).catch(reason => { if (current === revision) setError(String(reason)); });
    };
    reload();
    window.addEventListener(AUTO_BACKUP_STATE_CHANGED_EVENT, reload);
    const unsubscribe = subscribeTauriEvent<BackupDirectoryMigrationProgress>(
      BACKUP_DIRECTORY_MIGRATION_PROGRESS_EVENT, ({payload}) => {
        if (payload.migration_id === migration.current) setProgress(payload);
      },
    );
    return () => { ++revision; unsubscribe(); window.removeEventListener(AUTO_BACKUP_STATE_CHANGED_EVENT, reload); };
  }, []);

  async function chooseDirectory() {
    setBusy(true);
    setError('');
    setNotice('');
    try {
      const selected = await open({ directory: true, multiple: false, defaultPath: directory || undefined });
      if (selected && selected !== directory) setPreview(await previewBackupDirectoryChange(selected));
    } catch (reason) {
      setError(String(reason));
    } finally {
      setBusy(false);
    }
  }
  async function apply(migrate: boolean) {
    if (!preview || migration.current) return;
    const id = crypto.randomUUID();
    migration.current = id;
    setBusy(true);
    setError('');
    try {
      const result = await changeBackupDirectory(preview.new_directory, migrate, id);
      setDirectory(result.new_directory);
      setPreview(null);
      setNotice(migrate
        ? t(prefix + 'feedback.migrationDone', {count: result.migrated_file_count, path: result.new_directory})
        : t(prefix + 'migrationProgress.switchOnlyCompleted', {path: result.new_directory}));
      if (result.remaining_paths.length > 0) {
        setError(t(prefix + 'migrationProgress.cleanupPartial') + ' ' + result.remaining_paths.join(', '));
      }
    } catch (reason) {
      setError(String(reason) === 'backup_migration_cancelled'
        ? t(prefix + 'migrationProgress.cancelledDesc') : String(reason));
    } finally {
      migration.current = null;
      setProgress(null);
      setBusy(false);
    }
  }
  return <section className="settings-group bigtools-group backup-directory-setting">
    <h3>{t(prefix + 'directoryTitle')}</h3>
    <div className="settings-row">
      <div className="row-label"><div className="row-desc">{t(prefix + 'directoryDesc')}</div>
        <p className="settings-backup-path">{directory || (error ? '—' : t('common.loading'))}</p>
      </div>
      <div className="row-control">
        <button type="button" className="btn btn-secondary" disabled={busy || !directory}
          onClick={() => void openAutoBackupDir().catch(reason => setError(String(reason)))}>
          <FolderOpen size={15} />{t(prefix + 'openFolder')}
        </button>
        <button type="button" className="btn btn-primary" disabled={busy || !!preview}
          onClick={() => void chooseDirectory()}>{t(prefix + 'changeDirectory')}</button>
      </div>
    </div>
    {preview && <div className="backup-directory-review">
      <strong>{t(prefix + 'migrationConfirmTitle')}</strong>
      <dl>
        <dt>{t(prefix + 'migrationOldPath')}</dt><dd>{preview.old_directory}</dd>
        <dt>{t(prefix + 'migrationNewPath')}</dt><dd>{preview.new_directory}</dd>
        <dt>{t(prefix + 'migrationTotalFiles')}</dt><dd>{preview.file_count}</dd>
      </dl>
      <p>{preview.source_error ? t(prefix + 'sourceUnavailable', {error: preview.source_error}) : t(prefix + 'migrationSafetyNote')}</p>
      {progress && <p role="status">{t(prefix + 'migrationProgress.phases.' + progress.phase)} {progress.processed_file_count} / {progress.total_file_count}</p>}
      <div className="row-control">
        {progress?.cancellable && <button type="button" className="btn btn-secondary" onClick={() =>
          void cancelBackupDirectoryChange(progress.migration_id).catch(reason => setError(String(reason)))}>{t(prefix + 'migrationProgress.cancelAction')}</button>}
        <button type="button" className="btn btn-secondary" disabled={busy} onClick={() => setPreview(null)}>{t('common.cancel')}</button>
        <button type="button" className="btn btn-secondary" disabled={busy} onClick={() => void apply(false)}>{t(prefix + 'switchOnly')}</button>
        <button type="button" className="btn btn-primary" disabled={busy || !!preview.source_error || !preview.file_count}
          onClick={() => void apply(true)}>{t(prefix + 'migrateAndSwitch')}</button>
      </div>
    </div>}
    {notice && <p role="status">{notice}</p>}
    {error && <p className="settings-load-error" role="alert">{error}</p>}
  </section>;
}
