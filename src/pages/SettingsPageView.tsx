import { useState } from 'react';
import type { useSettingsPageController } from './SettingsPage';
import { SettingsCodexPlatformPanel } from './SettingsCodexPlatformPanel';
import { SettingsGeneralPanel } from './SettingsGeneralPanel';
import { AppBackgroundSettings } from './settings/AppBackgroundSettings';
import { BackupDirectorySetting } from './settings/BackupDirectorySetting';
import './settings/Settings.css';

export type SettingsPageViewProps = ReturnType<typeof useSettingsPageController>;
type Section = 'general' | 'backup' | 'background' | 'codex';

export function SettingsPageView(props: SettingsPageViewProps) {
  const { t, generalLoaded, generalLoadFailed, updateSettingsLoadFailed, appVersion,
    handleCheckUpdate, loadGeneralConfig, loadUpdateSettings } = props;
  const [section, setSection] = useState<Section>('general');
  const [backupVisited, setBackupVisited] = useState(false);
  const sections: [Section, string][] = [
    ['general', t('settings.general.commonTitle')], ['backup', t('settings.transfer.backup.directoryTitle')],
    ['background', t('settings.background.title')], ['codex', 'Codex'],
  ];
  return <main className="settings-page bigtools-settings">
    <header><h2>{t('nav.settings')} <small>big Tools {appVersion}</small></h2>
      <button type="button" className="btn btn-secondary" onClick={handleCheckUpdate}>{t('settings.about.checkUpdate', '检查更新')}</button></header>
    <nav className="bigtools-settings-nav" aria-label={t('nav.settings')}>
      {sections.map(([id, title]) => <button key={id} type="button" aria-pressed={section === id}
        onClick={() => { setSection(id); if (id === 'backup') setBackupVisited(true); }}>{title}</button>)}
    </nav>
    {(generalLoadFailed || updateSettingsLoadFailed) && <div className="settings-load-error" role="alert">
      {t('common.failed')}
      <button type="button" className="btn btn-secondary" onClick={() => {
        if (generalLoadFailed) void loadGeneralConfig();
        if (updateSettingsLoadFailed) void loadUpdateSettings();
      }}>{t('common.retry')}</button>
    </div>}
    {(section === 'general' || section === 'codex') && <fieldset className="settings-general-fieldset"
      disabled={!generalLoaded} aria-busy={!generalLoaded}>
      {section === 'general' ? <SettingsGeneralPanel {...props} /> : <SettingsCodexPlatformPanel {...props} />}
    </fieldset>}
    {backupVisited && <div hidden={section !== 'backup'}><BackupDirectorySetting /></div>}
    {section === 'background' && <AppBackgroundSettings />}
  </main>;
}
