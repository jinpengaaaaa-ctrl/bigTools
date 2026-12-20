import { ArrowRightLeft, FolderOpen, Gauge, MonitorCog, ShieldCheck } from 'lucide-react';
import { AntigravityOAuthClientSetting } from '../components/antigravity/AntigravityOAuthClientSetting';
import { AntigravityCommonSettingsVisibility, AntigravityDesktopSettingsFields } from '../components/antigravity/AntigravityDesktopSettings';
import { AntigravityAutoSwitchFamilySettings } from '../components/AntigravityAutoSwitchFamilySettings';
import { AutoSwitchAccountScopeSelector } from '../components/AutoSwitchAccountScopeSelector';
import { AntigravitySshSyncSettingsControl } from '../components/antigravity/AntigravitySshSyncSettingsControl';
import { GeneralPlatformProxySettings } from '../components/PlatformProxySettings';
import { PlatformLaunchPathField } from '../components/PlatformLaunchPathField';
import { isAntigravityRefreshOptionAllowed } from '../utils/antigravityRefreshInterval';
import { SettingsDropdown } from './settings/SettingsPresetDropdowns';
import type { SettingsPageViewProps } from './SettingsPageView';

export function SettingsAntigravityPanel(props: SettingsPageViewProps) {
  const { t, autoRefresh, hasActiveResetTasks, autoSwitchEnabled, antigravityLaunchOnSwitch } = props;
  const intervals = [...new Set(['-1', '1', '2', '5', '10', '15', '30', '60', autoRefresh])];
  return (
    <div className="antigravity-settings ag-surface">
      <section className="settings-group bigtools-group">
        <h3><MonitorCog size={18} />{t('antigravityGuide.desktop')}</h3>
        <div className="settings-row">
          <div className="row-label">
            <div className="row-title">{t('settings.general.antigravityLaunchOnSwitch')}</div>
            <div className="row-desc">{t('antigravityLaunch.quickSwitchSetting')}</div>
          </div>
          <label className="switch">
            <input type="checkbox" role="switch" checked={antigravityLaunchOnSwitch}
              aria-label={t('settings.general.antigravityLaunchOnSwitch')}
              onChange={event => props.setAntigravityLaunchOnSwitch(event.currentTarget.checked)} />
            <span className="slider" />
          </label>
        </div>
        <AntigravityCommonSettingsVisibility variant="general" />
        <AntigravityDesktopSettingsFields settings={props.antigravityDesktopSettings} variant="general"
          onChange={updates => props.setAntigravityDesktopSettings(current => ({ ...current, ...updates }))} />
        <p className="row-desc">{t('antigravityLaunch.desktopSettingsHint')}</p>
      </section>
      <section className="settings-group bigtools-group">
        <h3><Gauge size={18} />{t('antigravityGuide.quota')}</h3>
        <div className="settings-row">
          <div className="row-label">
            <div className="row-title">{t('quickSettings.refreshInterval')}</div>
            <div className="row-desc">{t('settings.general.antigravityAutoRefreshDesc')}</div>
          </div>
          <div className="row-control">
            <SettingsDropdown ariaLabel={t('quickSettings.refreshInterval')} value={autoRefresh} onChange={props.setAutoRefresh}
              options={intervals.map(value => ({
                value, label: value === '-1' ? t('settings.general.autoRefreshDisabled') : `${value} ${t('settings.general.minutes')}`,
                disabled: !isAntigravityRefreshOptionAllowed(value, hasActiveResetTasks),
              }))} />
          </div>
        </div>
        {props.renderCurrentAccountRefreshRow('antigravity')}
        {props.renderAccountLevelRefreshConfig('antigravity')}
        {props.renderPlatformQuotaAlertRows({
          enabled: props.quotaAlertEnabled, setEnabled: props.setQuotaAlertEnabled,
          threshold: props.quotaAlertThreshold, setThreshold: props.setQuotaAlertThreshold,
          customMode: props.quotaAlertThresholdCustomMode, setCustomMode: props.setQuotaAlertThresholdCustomMode,
          isPreset: props.quotaAlertThresholdIsPreset,
        })}
      </section>
      <section className="settings-group bigtools-group">
        <h3><ArrowRightLeft size={18} />{t('quickSettings.autoSwitch.title')}</h3>
        <div className="settings-row">
          <div className="row-label">
            <div className="row-title">{t('quickSettings.autoSwitch.enable')}</div>
            <div className="row-desc">{t('quickSettings.autoSwitch.hint')}</div>
          </div>
          <label className="switch">
            <input type="checkbox" role="switch" checked={autoSwitchEnabled} aria-label={t('quickSettings.autoSwitch.enable')}
              onChange={event => props.setAutoSwitchEnabled(event.currentTarget.checked)} />
            <span className="slider" />
          </label>
        </div>
        {autoSwitchEnabled && <>
          <label className="settings-row">
            <span className="row-title">{t('quickSettings.autoSwitch.threshold')}</span>
            <span className="settings-inline-input">
              <input className="settings-select settings-select--input-mode settings-select--with-unit" type="number"
                min={0} max={100} step={1} value={props.autoSwitchThreshold}
                onChange={event => props.setAutoSwitchThreshold(event.target.value === '' ? '' : props.normalizeNumberInput(event.target.value, 0, 100))}
                onBlur={() => props.setAutoSwitchThreshold(props.normalizeNumberInput(props.autoSwitchThreshold, 0, 100))} />
              <span className="settings-input-unit">%</span>
            </span>
          </label>
          <div className="settings-row">
            <span className="row-title">{t('settings.general.autoSwitchAccountScope')}</span>
            <AutoSwitchAccountScopeSelector mode={props.autoSwitchAccountScopeMode} useDialog
              onModeChange={mode => {
                props.setAutoSwitchAccountScopeMode(mode);
                if (mode === 'all_accounts') props.setAutoSwitchSelectedAccountIds([]);
              }}
              accounts={props.antigravityScopeAccounts} groups={props.antigravityAccountGroups}
              typeOptions={props.antigravityScopeTypeOptions} selectedAccountIds={props.autoSwitchSelectedAccountIds}
              onSelectedAccountIdsChange={props.setAutoSwitchSelectedAccountIds} />
          </div>
          <AntigravityAutoSwitchFamilySettings variant="general" config={props.agFamilySettings}
            onChange={updates => props.setAgFamilySettings(previous => ({ ...previous, ...updates }))} />
        </>}
      </section>
      <section className="settings-group bigtools-group">
        <h3><ShieldCheck size={18} />{t('antigravityGuide.connection')}</h3>
        <AntigravityOAuthClientSetting />
        <GeneralPlatformProxySettings platform="antigravity" />
        <AntigravitySshSyncSettingsControl />
      </section>
      <section className="settings-group bigtools-group">
        <h3><FolderOpen size={18} />{t('antigravityLaunch.pathLabel')}</h3>
        {(['antigravity_legacy', 'antigravity', 'antigravity_cli'] as const).map(target => (
          <div className="settings-row" key={target}><PlatformLaunchPathField target={target} /></div>
        ))}
      </section>
    </div>
  );
}
