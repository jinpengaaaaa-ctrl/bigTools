import { invoke } from '@tauri-apps/api/core';
import { normalizeLanguage } from '../i18n';
import { MenuBarLeftClickSetting } from '../components/MenuBarLeftClickSetting';
import { useUiConfigStore } from '../stores/useUiConfigStore';
import type { SideNavLayoutMode } from '../stores/useSideNavLayoutStore';
import { UI_SCALE_OPTION_STRINGS as UI_SCALE_OPTIONS } from '../utils/uiScale';
import { AccountAppearanceSetting } from './settings/AccountAppearanceSetting';
import { DataDirectorySetting } from './settings/DataDirectorySetting';
import { FloatingCardSettings, FloatingCardShowSetting } from './settings/FloatingCardSettings';
import { SettingsDropdown } from './settings/SettingsPresetDropdowns';
import { ThemeColorSetting } from './settings/ThemeColorSetting';
import type { SettingsPageViewProps } from './SettingsPageView';

export function SettingsGeneralPanel(props: SettingsPageViewProps) {
  const {
    appAutoLaunchEnabled, autoImportFromLocalEnabled, autoImportScanBusy, autoImportScanSeqRef,
    autoImportScanStatus, autoInstall, autoInstallLoaded, autoInstallTouchedRef, closeBehavior,
    defaultTerminal, errorReportingEnabled, errorReportingSaving, externalNetworkEnabled,
    floatingCardAlwaysOnTop, floatingCardShowOnStartup, handleErrorReportingEnabledChange, hideDockIcon,
    isMacOS, language, languageOptions, menuBarQuotaEnabled, menuBarLeftClickOpensMainWindow,
    setMenuBarLeftClickOpensMainWindow, reducedMotionEnabled, rememberMainWindowState,
    setAppAutoLaunchEnabled, setAutoImportFromLocalEnabled, setAutoImportScanBusy,
    setAutoImportScanStatus, setAutoInstall, setCloseBehavior, setDefaultTerminal,
    setExternalNetworkEnabled, setFloatingCardAlwaysOnTop, setFloatingCardShowOnStartup, setHideDockIcon,
    setShowTrayIcon, setLanguage, setMenuBarQuotaEnabled, setReducedMotionEnabled,
    setRememberMainWindowState, setSideNavLayoutMode, setStartupMinimized, setStartupPage, setTheme,
    setThemeColor, setTokenKeeperEnabled, setTopRightAdVisible, setTrayIconStyle, setUiScale,
    setUpdateRemindersEnabled, setWebdavAllowedDomains, sideNavLayoutMode, startupMinimized, startupPage,
    t, terminalOptions, theme, themeColor, tokenKeeperEnabled, topRightAdVisible, trayIconStyle,
    showTrayIcon, uiScale, updateRemindersEnabled, updateRemindersLoaded, updateRemindersTouchedRef,
    webdavAllowedDomains,
  } = props;
  const { timeDisplayMode, setTimeDisplayMode } = useUiConfigStore();
  const booleanOptions = [{value: "true", label: t("common.enable")}, {value: "false", label: t("common.disable")}];
  return (
    <div className="settings-group">
      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">{t('settings.general.language')}</div>
          <div className="row-desc">{t('settings.general.languageDesc')}</div>
        </div>
        <div className="row-control">
          <SettingsDropdown
            value={language}
            options={languageOptions.map((option) => ({
              value: option.value,
              label: option.label,
            }))}
            onChange={(nextValue) => setLanguage(normalizeLanguage(nextValue))}
            ariaLabel={t('settings.general.language')}
          />
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">{t('settings.general.theme')}</div>
          <div className="row-desc">{t('settings.general.themeDesc')}</div>
        </div>
        <div className="row-control">
          <SettingsDropdown
            value={theme}
            options={[
              { value: 'light', label: t('settings.general.themeLight') },
              { value: 'dark', label: t('settings.general.themeDark') },
              { value: 'system', label: t('settings.general.themeSystem') },
            ]}
            onChange={setTheme}
            ariaLabel={t('settings.general.theme')}
          />
        </div>
      </div>

      <AccountAppearanceSetting />

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">
            {t('settings.general.reducedMotion', '减少动画')}
          </div>
          <div className="row-desc">
            {t(
              'settings.general.reducedMotionDesc',
              '降低页面淡入、弹层过渡、阴影、模糊和平滑滚动，仅保留必要加载反馈'
            )}
          </div>
        </div>
        <div className="row-control">
          <label className="switch">
            <input
              type="checkbox"
              checked={reducedMotionEnabled}
              onChange={(event) => setReducedMotionEnabled(event.target.checked)}
            />
            <span className="slider"></span>
          </label>
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">{t('settings.general.defaultTerminal', '默认终端')}</div>
          <div className="row-desc">{t('settings.general.defaultTerminalDesc', 'CLI 打开时使用的终端')}</div>
        </div>
        <div className="row-control">
          <SettingsDropdown
            value={defaultTerminal}
            options={terminalOptions.map((option) => ({
              value: option.value,
              label: option.label,
            }))}
            onChange={setDefaultTerminal}
            ariaLabel={t('settings.general.defaultTerminal', '默认终端')}
          />
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">{t('settings.general.sideNavLayout', '侧边栏布局')}</div>
          <div className="row-desc">{t('settings.general.sideNavLayoutDesc', '切换原始布局或经典布局')}</div>
        </div>
        <div className="row-control">
          <SettingsDropdown
            value={sideNavLayoutMode}
            options={[
              { value: 'original', label: t('settings.general.railCompact', '仅图标') },
              { value: 'classic', label: t('settings.general.railExpanded', '图标和文字') },
            ]}
            onChange={(nextValue) => setSideNavLayoutMode(nextValue as SideNavLayoutMode)}
            ariaLabel={t('settings.general.sideNavLayout', '侧边栏布局')}
          />
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">{t('settings.general.uiScale')}</div>
          <div className="row-desc">{t('settings.general.uiScaleDesc')}</div>
        </div>
        <div className="row-control">
          <SettingsDropdown
            value={uiScale}
            options={UI_SCALE_OPTIONS.map((value) => ({
              value,
              label: `${Math.round(Number.parseFloat(value) * 100)}%`,
            }))}
            onChange={setUiScale}
            ariaLabel={t('settings.general.uiScale')}
          />
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">{t('settings.general.closeBehavior')}</div>
          <div className="row-desc">{t('settings.general.closeBehaviorDesc')}</div>
        </div>
        <div className="row-control">
          <SettingsDropdown
            value={closeBehavior}
            options={[
              { value: 'ask', label: t('settings.general.closeBehaviorAsk') },
              {
                value: 'minimize',
                label: t(showTrayIcon ? 'settings.general.closeBehaviorMinimize' : 'closeDialog.minimizeWindow'),
              },
              { value: 'quit', label: t('settings.general.closeBehaviorQuit') },
            ]}
            onChange={(nextValue) => setCloseBehavior(nextValue as 'ask' | 'minimize' | 'quit')}
            ariaLabel={t('settings.general.closeBehavior')}
          />
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">
            {t('settings.general.startupMinimized', '启动后自动最小化')}
          </div>
          <div className="row-desc">
            {t(
              'settings.general.startupMinimizedDesc',
              '应用启动完成后自动最小化主窗口，可从 Dock、任务栏或托盘恢复'
            )}
          </div>
        </div>
        <div className="row-control">
          <SettingsDropdown
            value={startupMinimized ? 'true' : 'false'}
            options={[
              { value: 'false', label: t('common.disable', '停用') },
              { value: 'true', label: t('common.enable', '启用') },
            ]}
            onChange={(nextValue) => setStartupMinimized(nextValue === 'true')}
            ariaLabel={t('settings.general.startupMinimized', '启动后自动最小化')}
          />
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">
            {t('settings.general.rememberMainWindowState', '记住主窗口位置和大小')}
          </div>
          <div className="row-desc">
            {t(
              'settings.general.rememberMainWindowStateDesc',
              '重启或从托盘重新打开时恢复主窗口位置和大小；默认关闭'
            )}
          </div>
        </div>
        <div className="row-control">
          <label className="switch">
            <input
              type="checkbox"
              checked={rememberMainWindowState}
              onChange={(event) => setRememberMainWindowState(event.target.checked)}
            />
            <span className="slider"></span>
          </label>
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">{t('settings.general.timeDisplayMode', '时间显示')}</div>
          <div className="row-desc">{t('settings.general.timeDisplayModeDesc', '账号卡片与列表中的时间区域显示内容（默认切换时间）')}</div>
        </div>
        <div className="row-control">
          <SettingsDropdown
            value={timeDisplayMode}
            options={[
              { value: 'switch', label: t('accounts.lastSwitchTime', '切换时间') },
              { value: 'refresh', label: t('accounts.refreshTime', '刷新时间') },
            ]}
            onChange={(nextValue) => setTimeDisplayMode(nextValue as 'switch' | 'refresh')}
            ariaLabel={t('settings.general.timeDisplayMode', '时间显示')}
          />
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">{t('settings.general.autoUpdate')}</div>
          <div className="row-desc">{t('settings.general.autoUpdateDesc')}</div>
        </div>
        <div className="row-control">
          <SettingsDropdown
            value={autoInstall ? 'true' : 'false'}
            disabled={!autoInstallLoaded}
            options={[
              { value: 'false', label: t('settings.general.autoUpdateOff') },
              { value: 'true', label: t('settings.general.autoUpdateOn') },
            ]}
            onChange={(nextValue) => {
              autoInstallTouchedRef.current = true;
              setAutoInstall(nextValue === 'true');
            }}
            ariaLabel={t('settings.general.autoUpdate')}
          />
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">{t('settings.general.updateReminder')}</div>
          <div className="row-desc">{t('settings.general.updateReminderDesc')}</div>
        </div>
        <div className="row-control">
          <SettingsDropdown
            value={updateRemindersEnabled ? 'true' : 'false'}
            disabled={!updateRemindersLoaded}
            options={[
              { value: 'true', label: t('settings.general.updateReminderOn') },
              { value: 'false', label: t('settings.general.updateReminderOff') },
            ]}
            onChange={(nextValue) => {
              updateRemindersTouchedRef.current = true;
              setUpdateRemindersEnabled(nextValue === 'true');
            }}
            ariaLabel={t('settings.general.updateReminder')}
          />
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">{t('settings.general.showTrayIcon')}</div>
          <div className="row-desc">{t('settings.general.showTrayIconDesc')}</div>
        </div>
        <div className="row-control">
          <label className="switch">
            <input
              type="checkbox"
              aria-label={t('settings.general.showTrayIcon')}
              checked={showTrayIcon}
              onChange={(event) => setShowTrayIcon(event.target.checked)}
            />
            <span className="slider"></span>
          </label>
        </div>
      </div>

      {isMacOS && (
        <>
          <div className="settings-row">
            <div className="row-label">
              <div className="row-title">
                {t('settings.general.hideDockIcon', '是否隐藏Dock图标（仅 macOS）')}
              </div>
              <div className="row-desc">
                {t(
                  'settings.general.hideDockIconDesc',
                  '独立控制程序坞图标显示状态，不受窗口最小化行为影响'
                )}
              </div>
            </div>
            <div className="row-control">
              <SettingsDropdown
                value={hideDockIcon ? 'true' : 'false'}
                options={[
                  { value: 'false', label: t('settings.general.hideDockIconOff', '否（显示Dock图标）') },
                  { value: 'true', label: t('settings.general.hideDockIconOn', '是（隐藏Dock图标）') },
                ]}
                onChange={(nextValue) => setHideDockIcon(nextValue === 'true')}
                ariaLabel={t('settings.general.hideDockIcon', '是否隐藏Dock图标（仅 macOS）')}
              />
            </div>
          </div>

          <div className="settings-row">
            <div className="row-label">
              <div className="row-title">
                {t('settings.general.trayIconStyle', '菜单栏图标样式（仅 macOS）')}
              </div>
              <div className="row-desc">
                {t(
                  'settings.general.trayIconStyleDesc',
                  '选择系统单色图标或原彩色 App 图标'
                )}
              </div>
            </div>
            <div className="row-control">
              <SettingsDropdown
                value={trayIconStyle}
                disabled={!showTrayIcon}
                options={[
                  { value: 'template', label: t('settings.general.trayIconStyleTemplate', '单色图标') },
                  { value: 'color', label: t('settings.general.trayIconStyleColor', '彩色图标') },
                ]}
                onChange={(nextValue) =>
                  setTrayIconStyle(nextValue === 'color' ? 'color' : 'template')
                }
                ariaLabel={t('settings.general.trayIconStyle', '菜单栏图标样式（仅 macOS）')}
              />
            </div>
          </div>

          <MenuBarLeftClickSetting
            opensMainWindow={menuBarLeftClickOpensMainWindow}
            disabled={!showTrayIcon}
            onChange={setMenuBarLeftClickOpensMainWindow}
          />

          <div className="settings-row">
              <div className="row-label"><div className="row-title">{t('settings.general.menuBarQuota')}</div></div>
              <div className="row-control">
                <SettingsDropdown ariaLabel={t('settings.general.menuBarQuota')} disabled={!showTrayIcon}
                  value={menuBarQuotaEnabled ? 'true' : 'false'} options={booleanOptions}
                  onChange={value => setMenuBarQuotaEnabled(value === 'true')} />
              </div>
            </div>
            {menuBarQuotaEnabled && <>
              <div className="settings-row">
                <div className="row-label"><div className="row-title">{t('settings.general.menuBarQuotaLayout')}</div></div>
                <SettingsDropdown ariaLabel={t('settings.general.menuBarQuotaLayout')} value={props.menuBarQuotaLayout}
                  options={[{value: 'horizontal', label: t('settings.general.menuBarQuotaLayoutHorizontal')}, {value:'stacked', label:t('settings.general.menuBarQuotaLayoutStacked')}]}
                  onChange={value => props.setMenuBarQuotaLayout(value === 'stacked' ? 'stacked' : 'horizontal')} />
              </div>
              <div className="settings-row">
                <div className="row-label"><div className="row-title">{t('settings.general.menuBarAccountPrefix')}</div></div>
                <SettingsDropdown ariaLabel={t('settings.general.menuBarAccountPrefix')} value={String(props.menuBarShowAccountPrefix)}
                  options={booleanOptions} onChange={value => props.setMenuBarShowAccountPrefix(value === 'true')} />
              </div>
            </>}
          </>
      )}

      <FloatingCardSettings
        startup={floatingCardShowOnStartup} onTop={floatingCardAlwaysOnTop}
        onStartupChange={setFloatingCardShowOnStartup} onTopChange={setFloatingCardAlwaysOnTop}
      />

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">{t('settings.general.appAutoLaunch')}</div>
          <div className="row-desc">{t('settings.general.appAutoLaunchDesc')}</div>
        </div>
        <div className="row-control">
          <SettingsDropdown
            value={appAutoLaunchEnabled ? 'true' : 'false'}
            options={[
              { value: 'false', label: t('common.disable', '停用') },
              { value: 'true', label: t('common.enable', '启用') },
            ]}
            onChange={(nextValue) => setAppAutoLaunchEnabled(nextValue === 'true')}
            ariaLabel={t('settings.general.appAutoLaunch')}
          />
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">
            {t('settings.general.tokenKeeper', '后台授权保活')}
          </div>
          <div className="row-desc">
            {t(
              'settings.general.tokenKeeperDesc',
              '仅在授权快过期时分批刷新账号 Token，降低大量账号场景下的后台请求压力。',
            )}
          </div>
        </div>
        <div className="row-control">
          <label className="switch">
            <input
              type="checkbox"
              checked={tokenKeeperEnabled}
              onChange={(e) => setTokenKeeperEnabled(e.target.checked)}
            />
            <span className="slider"></span>
          </label>
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">
            {t('settings.general.autoImportFromLocal', '本机账号自动导入')}
          </div>
          <div className="row-desc">
            {t(
              'settings.general.autoImportFromLocalDesc',
              '开启后会立即扫描本机客户端登录状态并导入当前账号；之后当官方客户端更换登录时自动导入。首次可能弹出系统钥匙串授权，请选择「始终允许」。',
            )}
            {autoImportScanStatus ? (
              <div
                className="row-desc-extra"
                style={{
                  marginTop: 6,
                  opacity: autoImportScanBusy ? 0.9 : 1,
                }}
              >
                {autoImportScanStatus}
              </div>
            ) : null}
          </div>
        </div>
        <div className="row-control">
          <label className="switch">
            <input
              type="checkbox"
              checked={autoImportFromLocalEnabled}
              onChange={(e) => {
                const enabled = e.target.checked;
                setAutoImportFromLocalEnabled(enabled);
                if (!enabled) {
                  // 作废进行中的扫描结果，避免关了之后又刷回完成文案
                  autoImportScanSeqRef.current += 1;
                  setAutoImportScanBusy(false);
                  setAutoImportScanStatus(
                    autoImportScanBusy
                      ? t(
                          'settings.general.autoImportFromLocalScanCancelled',
                          '已关闭，后台扫描将忽略结果',
                        )
                      : '',
                  );
                  return;
                }
                const scanSeq = ++autoImportScanSeqRef.current;
                setAutoImportScanBusy(true);
                setAutoImportScanStatus(
                  t(
                    'settings.general.autoImportFromLocalScanning',
                    '正在扫描本机账号，可随时关闭…',
                  ),
                );
                void (async () => {
                  try {
                    // 等 patch 自动保存生效后再扫（debounce 300ms）
                    await new Promise((resolve) => window.setTimeout(resolve, 450));
                    if (autoImportScanSeqRef.current !== scanSeq) {
                      return;
                    }
                    const result = await invoke<{
                      scanned: number;
                      imported: number;
                      failed: number;
                      platforms: string[];
                    }>('scan_auto_local_import');
                    if (autoImportScanSeqRef.current !== scanSeq) {
                      return;
                    }
                    if (result.imported > 0) {
                      setAutoImportScanStatus(
                        t('settings.general.autoImportFromLocalScanDone', {
                          imported: result.imported,
                          scanned: result.scanned,
                          defaultValue:
                            '扫描完成：发现 {{scanned}} 个本机登录，已导入 {{imported}} 个',
                        }),
                      );
                    } else if (result.failed > 0) {
                      setAutoImportScanStatus(
                        t(
                          'settings.general.autoImportFromLocalScanPartial',
                          '扫描完成：未成功导入，部分平台失败，可到账号页手动导入',
                        ),
                      );
                    } else {
                      setAutoImportScanStatus(
                        t(
                          'settings.general.autoImportFromLocalScanEmpty',
                          '扫描完成：未发现可导入的本机登录',
                        ),
                      );
                    }
                  } catch (err) {
                    if (autoImportScanSeqRef.current !== scanSeq) {
                      return;
                    }
                    console.error('本机账号自动导入扫描失败:', err);
                    setAutoImportScanStatus(
                      t('settings.general.autoImportFromLocalScanFailed', {
                        error: String(err),
                        defaultValue: '扫描失败：{{error}}',
                      }),
                    );
                  } finally {
                    if (autoImportScanSeqRef.current === scanSeq) {
                      setAutoImportScanBusy(false);
                    }
                  }
                })();
              }}
            />
            <span className="slider"></span>
          </label>
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">
            {t('settings.general.errorReporting')}
          </div>
          <div className="row-desc">
            {t('settings.general.errorReportingDesc')}
          </div>
        </div>
        <div className="row-control">
          <label className="switch">
            <input
              type="checkbox"
              checked={errorReportingEnabled}
              disabled={errorReportingSaving}
              onChange={(e) => void handleErrorReportingEnabledChange(e.target.checked)}
            />
            <span className="slider"></span>
          </label>
        </div>
      </div>

      <FloatingCardShowSetting />

      <DataDirectorySetting />

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">
            {t('settings.general.topRightAdVisible', '显示顶部推广')}
          </div>
          <div className="row-desc">
            {t(
              'settings.general.topRightAdVisibleDesc',
              '关闭后隐藏应用顶部推广位。'
            )}
          </div>
        </div>
        <div className="row-control">
          <label className="switch">
            <input
              type="checkbox"
              checked={topRightAdVisible}
              onChange={(e) => setTopRightAdVisible(e.target.checked)}
            />
            <span className="slider"></span>
          </label>
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">{t('settings.general.startupPage')}</div>
          <div className="row-desc">{t('settings.general.startupPageDesc')}</div>
        </div>
        <div className="row-control">
          <SettingsDropdown ariaLabel={t('settings.general.startupPage')} value={startupPage} onChange={setStartupPage}
            options={[{value:'last', label:t('settings.general.startupPageLast')}, {value:'codex', label:'Codex'},
              {value:'codex-api-service', label:t('settings.general.startupPageCodexApi')}, {value:'overview', label:'Antigravity'}]} />
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">
            {t('settings.general.themeColor', '主题色套件')}
          </div>
          <div className="row-desc">
            {t(
              'settings.general.themeColorDesc',
              '在浅色/深色之上叠加配色包（Nord、Tokyo Night 等）'
            )}
          </div>
        </div>
        <div className="row-control">
          <ThemeColorSetting value={themeColor} onChange={setThemeColor} />
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">
            {t('settings.general.externalNetwork', '允许外连')}
          </div>
          <div className="row-desc">
            {t(
              'settings.general.externalNetworkDesc',
              '关闭后阻断 WebDAV 同步与 OpenRouter 用量刷新（不影响应用更新等其他网络）'
            )}
          </div>
        </div>
        <div className="row-control">
          <label className="switch">
            <input
              type="checkbox"
              checked={externalNetworkEnabled}
              onChange={(e) => setExternalNetworkEnabled(e.target.checked)}
            />
            <span className="slider"></span>
          </label>
        </div>
      </div>

      <div className="settings-row">
        <div className="row-label">
          <div className="row-title">
            {t('settings.general.webdavAllowedDomains', 'WebDAV 域名白名单')}
          </div>
          <div className="row-desc">
            {t(
              'settings.general.webdavAllowedDomainsDesc',
              '逗号分隔；留空不限制。非空时同步 URL 主机必须匹配'
            )}
          </div>
        </div>
        <div className="row-control">
          <input
            className="settings-input"
            value={webdavAllowedDomains}
            onChange={(e) => setWebdavAllowedDomains(e.target.value)}
            placeholder="example.com, dav.example.org"
          />
        </div>
      </div>
    </div>
  );
}
