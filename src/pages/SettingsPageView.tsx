import { useState, type ReactNode } from 'react';
import { FolderArchive, Image, SlidersHorizontal } from 'lucide-react';
import { NavCodexIcon } from '../components/icons/BigToolsIcons';
import { AntigravityIcon } from '../components/icons/AntigravityIcon';
import type { useSettingsPageController } from './SettingsPage';
import { SettingsAntigravityPanel } from './SettingsAntigravityPanel';
import { SettingsCodexPlatformPanel } from './SettingsCodexPlatformPanel';
import { SettingsGeneralPanel } from './SettingsGeneralPanel';
import { AppBackgroundSettings } from './settings/AppBackgroundSettings';
import { BackupDirectorySetting } from './settings/BackupDirectorySetting';
import './settings/Settings.css';

export type SettingsPageViewProps = ReturnType<typeof useSettingsPageController>;
type Section = 'general' | 'backup' | 'background' | 'codex' | 'antigravity';

export function SettingsPageView(props: SettingsPageViewProps) {
  const { t, generalLoaded, generalLoadFailed, updateSettingsLoadFailed, appVersion,
    handleCheckUpdate, loadGeneralConfig, loadUpdateSettings } = props;
  const [section, setSection] = useState<Section>('general');
  const [backupVisited, setBackupVisited] = useState(false);
  const sections: [Section, string, ReactNode][] = [
    ['general', t('settings.general.commonTitle'), <SlidersHorizontal size={16} />],
    ['backup', t('settings.transfer.backup.directoryTitle'), <FolderArchive size={16} />],
    ['background', t('settings.background.title'), <Image size={16} />],
    ['codex', 'Codex', <NavCodexIcon size={18} />],
    ['antigravity', 'Antigravity', <AntigravityIcon size={19} className="settings-platform-icon" />],
  ];
  return <main className="settings-page bigtools-settings">
    <header><h2>{t('nav.settings')} <small>big Tools {appVersion}</small></h2>
      <button type="button" className="btn btn-secondary" onClick={handleCheckUpdate}>{t('settings.about.checkUpdate', '检查更新')}</button></header>
    <nav className="bigtools-settings-nav" aria-label={t('nav.settings')}>
      {sections.map(([id, title, icon]) => <button key={id} type="button" aria-pressed={section === id}
        onClick={() => { setSection(id); if (id === 'backup') setBackupVisited(true); }}>{icon}{title}</button>)}
    </nav>
    {(generalLoadFailed || updateSettingsLoadFailed) && <div className="settings-load-error" role="alert">
      {t('common.failed')}
      <button type="button" className="btn btn-secondary" onClick={() => {
        if (generalLoadFailed) void loadGeneralConfig();
        if (updateSettingsLoadFailed) void loadUpdateSettings();
      }}>{t('common.retry')}</button>
    </div>}
    {(section === 'general' || section === 'codex' || section === 'antigravity') && <fieldset className="settings-general-fieldset"
      disabled={!generalLoaded} aria-busy={!generalLoaded}>
      {section === 'general' && <SettingsGeneralPanel {...props} />}
      {section === 'codex' && <SettingsCodexPlatformPanel {...props} />}
      {section === 'antigravity' && <SettingsAntigravityPanel {...props} />}
    </fieldset>}
    {backupVisited && <div hidden={section !== 'backup'}><BackupDirectorySetting /></div>}
    {section === 'background' && <AppBackgroundSettings />}
  </main>;
}
