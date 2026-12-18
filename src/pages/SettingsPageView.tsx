import type { useSettingsPageController } from './SettingsPage';
import { SettingsCodexPlatformPanel } from './SettingsCodexPlatformPanel';
import './settings/Settings.css';
export type SettingsPageViewProps = ReturnType<typeof useSettingsPageController>;

export function SettingsPageView(props: SettingsPageViewProps) {
  const {language, languageOptions, setLanguage, theme, setTheme, generalLoaded, appVersion, handleCheckUpdate, loadGeneralConfig} = props;
  return <main className="settings-page bigtools-settings">
    <header><h2>big Tools <small>v{appVersion}</small></h2>
      <button className="btn btn-secondary" onClick={handleCheckUpdate}>检查更新</button></header>
    {!generalLoaded && <button className="btn btn-secondary" onClick={() => void loadGeneralConfig()}>重新加载设置</button>}
    <fieldset className="settings-general-fieldset" disabled={!generalLoaded}>
      <div className="settings-group bigtools-preferences">
        <label>界面语言<select value={language} onChange={e => setLanguage(e.currentTarget.value)}>
          {languageOptions.map(item => <option key={item.value} value={item.value}>{item.label}</option>)}
        </select></label>
        <label>外观<select value={theme} onChange={e => setTheme(e.currentTarget.value)}>
          <option value="system">跟随系统</option><option value="light">浅色</option><option value="dark">深色</option>
        </select></label>
      </div>
      <SettingsCodexPlatformPanel {...props} />
    </fieldset>
  </main>;
}
