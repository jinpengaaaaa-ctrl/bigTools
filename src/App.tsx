import { NavApiServiceIcon, NavCodexIcon, NavSettingsIcon, NavUpdateIcon } from './components/icons/BigToolsIcons';
import { CLI_PATH_LABELS, isCliPathApp, readCliLaunchPath, saveCliLaunchPath, type CliPathApp } from './utils/cliLaunchPath';
import { AcpRuntimeHelp, checkAcpRuntime } from './components/codex/AcpRuntimeHelp';
import { APP_PATH_LABELS, INSTANCE_START_COMMANDS, LAUNCH_ONLY_COMMANDS, readMissingLaunchPathApp, type LaunchPathApp } from './utils/appLaunchPath';
import { AppBackground } from './components/AppBackground';
import { LinuxWindowTitlebar } from './components/layout/LinuxWindowTitlebar';
import { CodexPathRecoveryDialog } from './components/codex/CodexPathRecoveryDialog';
import { recoverLegacyCodexPath } from './utils/codexPathRecoveryEvents';
import { listenSafely as listen, subscribeTauriEvent } from "./utils/tauriEventListener";
import {
  Suspense,
  lazy,
  useCallback,
  useEffect,
  useRef,
  useState,
  type MouseEvent as ReactMouseEvent,
} from 'react';
import './App.css';
import { getVersion } from '@tauri-apps/api/app';
import { getCurrentWindow } from '@tauri-apps/api/window';
import { UnlistenFn } from "@tauri-apps/api/event";
import { invoke } from '@tauri-apps/api/core';
import { open } from '@tauri-apps/plugin-dialog';
import { useTranslation } from 'react-i18next';
import { ChevronRight, FolderOpen, PanelLeftClose, PanelLeftOpen, RefreshCw, X } from 'lucide-react';
import { BootReadyMarker, VisibleBootPage } from './components/BootReadyMarker';
import { GlobalModal } from './components/GlobalModal';
import { WindowsOperationDialog } from './components/WindowsOperationDialog';
import { CodexSwitchProgressModal } from './components/CodexSwitchProgressModal';
import { CodexCliDaemonNotice } from './components/CodexCliDaemonNotice';
import { CodexInstanceLaunchProgressModal } from './components/CodexInstanceLaunchProgressModal';
import { CodexPelicanHost } from './components/codex/pelican/CodexPelicanHost';
import { useMainWindowNavigation } from './hooks/useMainWindowNavigation';
import { AntigravityIcon } from './components/icons/AntigravityIcon';
import { isAntigravityPage, isMainWindowNavigablePage, type Page } from './types/navigation';
import { useAutoRefresh } from './hooks/useAutoRefresh';
import { useCodexQuotaSync } from './hooks/useCodexQuotaSync';
import { useGlobalModal } from './hooks/useGlobalModal';
import { changeLanguage, getCurrentLanguage, normalizeLanguage, syncLanguage } from './i18n';
import { useCodexAccountStore } from './stores/useCodexAccountStore';
import { antigravityAppPathTarget, normalizeAntigravityRuntimeTarget } from './utils/antigravityRuntimeTarget';
import { useRemoteConfigStore } from './stores/useRemoteConfigStore';
import type { UpdateCheckResult, UpdateInfo } from './components/UpdateNotification';
import type {
  VersionJumpInfo, UpdateRuntimeInfo, UpdateCheckSource,
  LinuxUpdateProgressPayload, UpdateAction,
} from './types/updater';
import type { RemoteUpdatePromptMode } from './types/remoteConfig';
import type { Update as UpdaterUpdate } from '@tauri-apps/plugin-updater';
import {
  parseUpdaterReleaseNotes, resolveUpdaterDownloadUrl,
} from './utils/updaterReleaseNotes';
import { savePendingUpdateNotes } from './services/localUpdateNotes';
import { CodexWakeupConfirmation } from './components/CodexWakeupConfirmation';
import { WakeupFailureAlert } from './components/WakeupFailureAlert';
import { initWakeupNotificationListener } from './utils/wakeupNotificationListener';
import {
  createUpdaterCanceledError,
  isRetryableUpdaterError,
  isUpdaterCanceledError,
  retryWithBackoff,
  sanitizeUpdaterErrorMessage,
  UPDATE_CHECK_RETRY_DELAYS_MS,
  UPDATE_DOWNLOAD_RETRY_DELAYS_MS,
} from './utils/updaterRetry';
import { UpdatePromptPolicy } from './utils/updatePromptPolicy';
import { createUpdaterDownloadProgress } from './utils/updaterDownloadProgress';
import { linuxUpdateProgress } from './utils/linuxUpdateProgress';
import {
  dispatchExternalProviderImportEvent,
  normalizeExternalProviderImportPayload,
  type ExternalProviderImportPayload,
} from './utils/externalProviderImport';
import { prepareCodexLocalAccessForRestart } from './services/codexLocalAccessService';
import { applyReducedMotion } from './utils/reducedMotion';
import { initLocalTimeZone } from './utils/localTimeZone';
import { isCodexInstanceAccountConflict } from './utils/codexInstanceLaunchConflict';
import { resolveUpdateApplyFailureMessage, type UpdateApplyFailureStage } from './utils/updateApplyFailureMessage';
import {
  applyWebviewUiScale,
  isUiScaleResetKey,
  isUiScaleZoomInKey,
  isUiScaleZoomOutKey,
  normalizeUiScale,
  stepUiScale,
  UI_SCALE_DEFAULT,
} from './utils/uiScale';
import {
  ACCOUNTS_CHANGED_EVENT,
  type AccountSyncEventPayload,
  emitActivePlatformFocus,
  resolvePlatformIdFromPage,
} from './utils/accountSyncEvents';

import { ShopBanner } from './components/ShopBanner';
import { useSideNavLayoutStore } from './stores/useSideNavLayoutStore';
import brandIcon from './assets/redesign/brand-icon-bot.png';
import './styles/bigTools.css';
const SettingsPage = lazy(() => import('./pages/SettingsPage').then(({ SettingsPage }) => ({ default: SettingsPage })));
const FloatingCardWindow = lazy(() =>
  import('./pages/FloatingCardWindow').then(({ FloatingCardWindow }) => ({ default: FloatingCardWindow })),
);
const CodexAccountsPage = lazy(() =>
  import('./pages/CodexAccountsPage').then((module) => ({ default: module.CodexAccountsPage })),
);
const CodexApiServicePage = lazy(() =>
  import('./pages/CodexApiServicePage').then((module) => ({ default: module.CodexApiServicePage })),
);
const AccountsPage = lazy(() => import('./pages/AccountsPage').then(m => ({ default: m.AccountsPage })));
const AntigravityTokenUsagePage = lazy(() => import('./pages/AntigravityTokenUsagePage').then(m => ({ default: m.AntigravityTokenUsagePage })));
const InstancesPage = lazy(() => import('./pages/InstancesPage').then(m => ({ default: m.InstancesPage })));
const WakeupTasksPage = lazy(() => import('./pages/WakeupTasksPage').then(m => ({ default: m.WakeupTasksPage })));
const WakeupVerificationPage = lazy(() => import('./pages/WakeupVerificationPage').then(m => ({ default: m.WakeupVerificationPage })));
const ProxyManagementPage = lazy(() => import('./pages/ProxyManagementPage'));
const UpdateNotification = lazy(() =>
  import('./components/UpdateNotification').then((module) => ({ default: module.UpdateNotification })),
);
const VersionJumpNotification = lazy(() =>
  import('./components/VersionJumpNotification').then((module) => ({ default: module.VersionJumpNotification })),
);
const CloseConfirmDialog = lazy(() =>
  import('./components/CloseConfirmDialog').then((module) => ({ default: module.CloseConfirmDialog })),
);
const ACTIVE_PAGE_STORAGE_KEY = 'agtools.active_page';
interface GeneralConfigTheme {
  top_right_ad_visible?: boolean;
  theme: string;
  theme_color?: string;
  reduced_motion_enabled: boolean;
  ui_scale?: number;
}

interface GeneralConfigLanguage {
  language: string;
}

interface GeneralConfig extends GeneralConfigTheme, GeneralConfigLanguage {
  opencode_app_path: string;
  antigravity_app_path: string;
  antigravity_legacy_app_path: string;
  codex_app_path: string;
  codex_launch_on_switch: boolean;
  vscode_app_path: string;
  windsurf_app_path: string;
  kiro_app_path: string;
  cursor_app_path: string;
  claude_app_path: string;
  claude_app_scan_roots: string;
  codebuddy_app_path: string;
  codebuddy_cn_app_path: string;
  qoder_app_path: string;
  qoder_cn_app_path: string;
  trae_app_path: string;
  trae_solo_app_path: string;
  trae_cn_app_path: string;
  trae_solo_cn_app_path: string;
  trae_app_scan_roots: string;
  trae_solo_app_scan_roots: string;
  trae_cn_app_scan_roots: string;
  trae_solo_cn_app_scan_roots: string;
  workbuddy_app_path: string;
  minimax_code_app_path: string;
  workbuddy_ai_app_path: string;
  zcode_app_path: string;
  t3code_app_path: string;
  orca_app_path: string;
  minimax_code_auto_refresh_minutes: number;
  minimax_code_region: string;
  minimax_code_quota_alert_enabled: boolean;
  minimax_code_quota_alert_threshold: number;
  zed_app_path: string;
}

type AppPathMissingDetail = {
  acpRuntime?: 'antigravity' | 'workbuddy';
  pathRuntimeTarget?: string;
  invalidWorkbuddyPath?: string;
  app: LaunchPathApp | CliPathApp;
  resume?: () => Promise<void>;
  cancel?: () => void;
  retry?:
    | { kind: 'configure' | 'cli'; runtimeTarget?: undefined }
    | { kind: 'default'; runtimeTarget?: string }
    | { kind: 'launchOnly'; runtimeTarget?: string; instanceId?: string }
    | { kind: 'instance'; instanceId?: string; runtimeTarget?: string }
    | { kind: 'switchAccount'; accountId?: string; runtimeTarget?: string; launch?: boolean }
    | { kind: 'codexCommand'; command: 'switch_codex_account' | 'codex_local_access_activate'; args: Record<string, unknown>; runtimeTarget?: undefined; instanceId?: undefined; accountId?: undefined };
};

type AppLaunchCandidate = {
  target_type: string;
  label: string;
  target: string;
  source: string;
  supports_multi_instance: boolean;
};

function isClaudeWindowsAppLaunchTarget(value: string): boolean {
  const trimmed = value.trim().toLowerCase();
  return trimmed.startsWith('shell:appsfolder\\') || trimmed.startsWith('shell:appsfolder/');
}


function isTraePlatformApp(app: string): app is 'trae' | 'trae_solo' | 'trae_cn' | 'trae_solo_cn' {
  return app === 'trae' || app === 'trae_solo' || app === 'trae_cn' || app === 'trae_solo_cn';
}

type TraePlatformApp = 'trae' | 'trae_solo' | 'trae_cn' | 'trae_solo_cn';

function getTraeAppPath(config: GeneralConfig, app: TraePlatformApp): string {
  switch (app) {
    case 'trae_solo':
      return config.trae_solo_app_path;
    case 'trae_cn':
      return config.trae_cn_app_path;
    case 'trae_solo_cn':
      return config.trae_solo_cn_app_path;
    case 'trae':
    default:
      return config.trae_app_path;
  }
}

const REMOTE_CONFIG_FALLBACK_REFRESH_INTERVAL_MS = 60 * 60 * 1000;
const EXTERNAL_IMPORT_DEDUPE_WINDOW_MS = 30 * 1000;

type WakeupHistoryRecord = {
  id: string;
  timestamp: number;
  triggerType: string;
  triggerSource: string;
  taskName?: string;
  accountEmail: string;
  modelId: string;
  prompt?: string;
  success: boolean;
  message?: string;
  duration?: number;
};

type WakeupTaskResultPayload = {
  taskId: string;
  lastRunAt: number;
  records: WakeupHistoryRecord[];
};

type QuotaAlertPayload = {
  platform?: string;
  current_account_id: string;
  current_email: string;
  threshold: number;
  threshold_display?: string | null;
  lowest_percentage: number;
  low_models: string[];
  recommended_account_id?: string | null;
  recommended_email?: string | null;
  triggered_at: number;
};

function buildExternalImportDedupeKey(payload: {
  providerId: string;
  page: string;
  token: string;
  importUrl?: string | null;
  apiBaseUrl?: string | null;
  minAppVersion?: string | null;
  rawUrl?: string | null;
}): string {
  return [
    payload.providerId,
    payload.page,
    payload.rawUrl ?? '',
    payload.importUrl ?? '',
    payload.apiBaseUrl ?? '',
    payload.minAppVersion ?? '',
    payload.token,
  ].join('|');
}

function parseVersionParts(value: string | null | undefined): number[] {
  if (!value) return [];
  return value
    .trim()
    .replace(/^v/i, '')
    .split(/[^\d]+/)
    .filter(Boolean)
    .map((part) => Number.parseInt(part, 10))
    .filter((part) => Number.isFinite(part) && part >= 0);
}

function isVersionLowerThan(currentVersion: string, minimumVersion: string): boolean {
  const currentParts = parseVersionParts(currentVersion);
  const minimumParts = parseVersionParts(minimumVersion);
  if (currentParts.length === 0 || minimumParts.length === 0) {
    return false;
  }
  const maxLength = Math.max(currentParts.length, minimumParts.length);
  for (let index = 0; index < maxLength; index += 1) {
    const current = currentParts[index] ?? 0;
    const minimum = minimumParts[index] ?? 0;
    if (current < minimum) return true;
    if (current > minimum) return false;
  }
  return false;
}

function isElementVisible(element: HTMLElement): boolean {
  return element.getClientRects().length > 0;
}

function triggerPageRefreshButton(): boolean {
  const buttons = Array.from(
    document.querySelectorAll<HTMLButtonElement>('button.btn.btn-secondary.icon-only:not(:disabled)'),
  );

  const target = buttons.find((button) => {
    if (!isElementVisible(button)) {
      return false;
    }
    return !!button.querySelector('svg.lucide-refresh-cw');
  });

  if (!target) {
    return false;
  }

  target.click();
  return true;
}

function isWindowsPlatform(): boolean {
  const navWithUAData = navigator as Navigator & { userAgentData?: { platform?: string } };
  const platform = navWithUAData.userAgentData?.platform || navigator.platform || '';
  return platform.toLowerCase().includes('win');
}

const narrowRailQuery = '(max-width: 1100px)';

function MainApp() {
  const { t } = useTranslation();
  const isLinux = /^linux\b/i.test(navigator.platform);
  const [showShopBanner, setShowShopBanner] = useState(true);
  const railLayout = useSideNavLayoutStore(state => state.mode);
  const setRailLayout = useSideNavLayoutStore(state => state.setMode);
  const [autoCollapseRail, setAutoCollapseRail] = useState(() => window.matchMedia(narrowRailQuery).matches);
  useEffect(() => {
    const media = window.matchMedia(narrowRailQuery);
    const updateRail = () => setAutoCollapseRail(media.matches);
    media.addEventListener('change', updateRail);
    return () => media.removeEventListener('change', updateRail);
  }, []);
  const railCollapsed = autoCollapseRail || railLayout === 'original';
  const railToggleLabel = railCollapsed ? t('nav.expandSidebar') : t('nav.collapseSidebar');
  const toggleRail = () => {
    // Let a manual expansion take precedence until the next width breakpoint.
    setAutoCollapseRail(false);
    setRailLayout(railCollapsed ? 'classic' : 'original');
  };
  const [savedStartupPage] = useState(() => localStorage.getItem(ACTIVE_PAGE_STORAGE_KEY));
  const [page, setCurrentPage] = useState<Page>(savedStartupPage && isMainWindowNavigablePage(savedStartupPage) && (savedStartupPage === 'codex-api-service' || isAntigravityPage(savedStartupPage)) ? savedStartupPage : 'codex');
  const applyStartupPreference = useCallback((preferred?: string) => {
    if (savedStartupPage !== null && preferred && isMainWindowNavigablePage(preferred) && (preferred === 'codex' || preferred === 'codex-api-service' || isAntigravityPage(preferred))) setCurrentPage(preferred);
  }, [savedStartupPage]);
  const setPage = useMainWindowNavigation(setCurrentPage, applyStartupPreference);
  useEffect(() => {
    if (page === 'codex' || page === 'codex-api-service' || isAntigravityPage(page)) localStorage.setItem(ACTIVE_PAGE_STORAGE_KEY, page);
  }, [page]);
  const codexSelected = page === 'codex' || page === 'codex-api-service';
  // 冷启动：根据用户配置自动恢复 Codex 代理接管状态
  useEffect(() => {
    void useCodexAccountStore.getState().restoreActiveTakeoverIfNeeded();
  }, []);
  useEffect(() => {
    const platformId = resolvePlatformIdFromPage(page);
    if (!platformId) {
      return;
    }
    void emitActivePlatformFocus({
      platformId,
      page,
      reason: 'main-window-page',
    });
  }, [page]);
  const [manualCheckNotice, setManualCheckNotice] = useState<UpdateCheckResult | null>(null);
  useEffect(() => {
    if (!manualCheckNotice) return;
    const timer = window.setTimeout(() => setManualCheckNotice(null), 4500);
    return () => window.clearTimeout(timer);
  }, [manualCheckNotice]);
  const [showUpdateNotification, setShowUpdateNotification] = useState(false);
  const [updateNotificationKey, setUpdateNotificationKey] = useState(0);
  const [closeDialogTrayVisible, setCloseDialogTrayVisible] = useState<boolean | null>(null);
  const [appPathMissing, setAppPathMissing] = useState<AppPathMissingDetail | null>(null);
  const appPathRequests = useRef<AppPathMissingDetail[]>([]);
  const advanceAppPathRequest = () => {
    appPathRequests.current.shift();
    setAppPathMissing(appPathRequests.current[0] ?? null);
  };
  const antigravityRecoveryTarget = normalizeAntigravityRuntimeTarget(appPathMissing?.retry?.runtimeTarget);
  const antigravityRecoveryApp = antigravityAppPathTarget(normalizeAntigravityRuntimeTarget(
    appPathMissing?.pathRuntimeTarget ?? antigravityRecoveryTarget,
  ));
  const [appPathSetting, setAppPathSetting] = useState(false);
  const [appPathDetecting, setAppPathDetecting] = useState(false);
  const [appPathDraft, setAppPathDraft] = useState('');
  const [appLaunchCandidates, setAppLaunchCandidates] = useState<AppLaunchCandidate[]>([]);
  const [appPathActionError, setAppPathActionError] = useState('');
  const [appPathScanError, setAppPathScanError] = useState('');
  const [versionJumpInfo, setVersionJumpInfo] = useState<VersionJumpInfo | null>(null);
  const [showVersionJumpNotification, setShowVersionJumpNotification] = useState(false);
  const [updateRuntimeInfo, setUpdateRuntimeInfo] = useState<UpdateRuntimeInfo | null>(null);
  const [updateRuntimeInfoLoaded, setUpdateRuntimeInfoLoaded] = useState(false);
  const [updateNotificationInfo, setUpdateNotificationInfo] = useState<UpdateInfo | null>(null);
  const [updateNotificationChecking, setUpdateNotificationChecking] = useState(false);
  const [updateRemindersEnabled, setUpdateRemindersEnabled] = useState(false);
  const [updateSkipError, setUpdateSkipError] = useState('');
  const [silentUpdateVersion, setSilentUpdateVersion] = useState<string | null>(null);
  const [updateAction, setUpdateAction] = useState<UpdateAction>({
    state: 'hidden',
    version: null,
    progress: 0,
    requiresInstall: true,
  });
  const [updateRetryStatus, setUpdateRetryStatus] = useState('');
  const [updateDownloadError, setUpdateDownloadError] = useState('');
  const [updateErrorDetails, setUpdateErrorDetails] = useState('');
  const pendingSilentUpdateRef = useRef<UpdaterUpdate | null>(null);
  const activeUpdateDownloadRef = useRef<UpdaterUpdate | null>(null);
  const updateCancelRequestedRef = useRef(false);
  const updateDownloadTaskIdRef = useRef(0);
  const updateDownloadOwnerRef = useRef<'none' | 'shared' | 'linux'>('none');
  const updateCheckInFlightRef = useRef(false);
  const updateCheckRequestIdRef = useRef(0);
  const updatePromptPolicyRef = useRef(new UpdatePromptPolicy());
  const externalImportHandledAtRef = useRef<Map<string, number>>(new Map());
  const { showModal, closeModal } = useGlobalModal();
  const fetchRemoteConfigState = useRemoteConfigStore((state) => state.fetchState);
  const trayRefreshInFlightRef = useRef(false);
  const ensureExternalImportVersionCompatible = useCallback(
    async (payload: ExternalProviderImportPayload): Promise<boolean> => {
      const requiredVersion = payload.minAppVersion?.trim().replace(/^v/i, '');
      if (!requiredVersion) return true;

      let currentVersion = '';
      try {
        currentVersion = await getVersion();
      } catch (error) {
        console.warn('[ExternalImport][App] 读取当前应用版本失败，已终止外部导入', error);
      }

      if (currentVersion && !isVersionLowerThan(currentVersion, requiredVersion)) {
        return true;
      }

      showModal({
        title: t('common.shared.externalImport.versionUnsupportedTitle', '应用版本过低'),
        description: t(
          'common.shared.externalImport.versionUnsupportedDesc',
          '暂不支持此方式，请下载最新版。',
        ),
        width: 'sm',
        actions: [
          {
            id: 'check-update',
            label: t('common.shared.externalImport.checkUpdate', '检查更新'),
            variant: 'primary',
            onClick: () => {
              window.dispatchEvent(
                new CustomEvent('update-check-requested', {
                  detail: { source: 'manual' satisfies UpdateCheckSource },
                }),
              );
            },
          },
          {
            id: 'close',
            label: t('common.close', '关闭'),
            variant: 'secondary',
          },
        ],
      });
      console.warn('[ExternalImport][App] 当前版本不支持外部导入方式，已终止导入', {
        currentVersion: currentVersion || null,
        requiredVersion,
        providerId: payload.providerId,
      });
      return false;
    },
    [showModal, t],
  );

  const handleExternalProviderImportRawPayload = useCallback(async (rawPayload: unknown) => {

    const normalized = normalizeExternalProviderImportPayload(rawPayload);
    if (!normalized || normalized.page !== 'codex') {
      console.warn('[ExternalImport][App] payload 归一化失败，已忽略');
      return;
    }
    if (!(await ensureExternalImportVersionCompatible(normalized))) {
      return;
    }
    const now = Date.now();
    for (const [key, handledAt] of externalImportHandledAtRef.current) {
      if (now - handledAt > EXTERNAL_IMPORT_DEDUPE_WINDOW_MS) {
        externalImportHandledAtRef.current.delete(key);
      }
    }
    const dedupeKey = buildExternalImportDedupeKey(normalized);
    if (externalImportHandledAtRef.current.has(dedupeKey)) {
      console.info('[ExternalImport][App] 重复外部导入 payload 已忽略');
      return;
    }
    externalImportHandledAtRef.current.set(dedupeKey, now);
    console.info('[ExternalImport][App] payload 归一化成功:', {
      providerId: normalized.providerId,
      page: normalized.page,
      autoImport: normalized.autoImport,
      tokenLength: normalized.token.length,
      hasImportUrl: Boolean(normalized.importUrl),
      apiBaseUrl: normalized.apiBaseUrl ?? null,
      minAppVersion: normalized.minAppVersion ?? null,
      source: normalized.source ?? null,
    });
    setPage(normalized.page);
    window.setTimeout(() => {
      console.info('[ExternalImport][App] 分发前端外部导入事件');
      dispatchExternalProviderImportEvent(normalized);
    }, 0);
  }, [ensureExternalImportVersionCompatible]);
  useAutoRefresh();
  useCodexQuotaSync();
  // 初始化唤醒通知监听器
  useEffect(() => {
    initWakeupNotificationListener();
  }, []);

  useEffect(() => {
    let disposed = false;

    const syncLanguageFromConfig = async () => {
      try {
        const config = await invoke<GeneralConfigLanguage>('get_general_config');
        const nextLanguage = await syncLanguage(config.language);
        if (disposed) {
          return;
        }
        window.dispatchEvent(
          new CustomEvent('general-language-updated', { detail: { language: nextLanguage } }),
        );
      } catch (error) {
        console.error('Failed to sync language config:', error);
      }
    };

    void syncLanguageFromConfig();
    void initLocalTimeZone();
    window.addEventListener('config-updated', syncLanguageFromConfig);
    return () => {
      disposed = true;
      window.removeEventListener('config-updated', syncLanguageFromConfig);
    };
  }, []);

  useEffect(() => {
    const handleRefreshShortcut = (event: KeyboardEvent) => {
      const isRefreshKey = event.key.toLowerCase() === 'r';
      const isWindowsF5 = isWindowsPlatform() && event.key === 'F5';
      const hasMainModifier = event.metaKey || event.ctrlKey;
      const matchMainRefresh = isRefreshKey && hasMainModifier && !event.altKey && !event.shiftKey;
      const matchWindowsRefresh = isWindowsF5 && !event.metaKey && !event.ctrlKey && !event.altKey && !event.shiftKey;
      if ((!matchMainRefresh && !matchWindowsRefresh) || event.repeat) {
        return;
      }
      event.preventDefault();
      event.stopPropagation();
      triggerPageRefreshButton();
    };

    window.addEventListener('keydown', handleRefreshShortcut, true);
    return () => {
      window.removeEventListener('keydown', handleRefreshShortcut, true);
    };
  }, []);

  // ⌘+/⌘-（Windows/Linux: Ctrl+/Ctrl-）步进界面缩放；⌘0 / Ctrl+0 重置。
  useEffect(() => {
    let disposed = false;
    let currentScale = UI_SCALE_DEFAULT;
    let saveTimer: number | null = null;
    let pendingScale: number | null = null;
    let saveQueue: Promise<void> = Promise.resolve();

    const loadCurrentScale = async () => {
      try {
        const config = await invoke<{ ui_scale?: number }>('get_general_config');
        if (disposed) return;
        currentScale = normalizeUiScale(config.ui_scale);
      } catch (error) {
        console.error('Failed to load UI scale for shortcuts:', error);
      }
    };

    const persistScale = (scale: number) => {
      pendingScale = scale;
      if (saveTimer !== null) {
        window.clearTimeout(saveTimer);
      }
      saveTimer = window.setTimeout(() => {
        saveTimer = null;
        const toSave = pendingScale;
        pendingScale = null;
        if (toSave == null) return;
        saveQueue = saveQueue
          .catch(() => undefined)
          .then(async () => {
            if (disposed) return;
            try {
              await invoke('patch_general_config', {
                updates: { ui_scale: toSave },
              });
              window.dispatchEvent(new Event('config-updated'));
            } catch (error) {
              console.error('Failed to save UI scale:', error);
            }
          });
      }, 250);
    };

    const handleZoomShortcut = (event: KeyboardEvent) => {
      const hasMainModifier = event.metaKey || event.ctrlKey;
      if (!hasMainModifier || event.altKey) {
        return;
      }

      const zoomIn = isUiScaleZoomInKey(event);
      const zoomOut = isUiScaleZoomOutKey(event);
      const reset = isUiScaleResetKey(event);
      if (!zoomIn && !zoomOut && !reset) {
        return;
      }
      // 重置不需要连发；放大缩小允许按住连按。
      if (reset && event.repeat) {
        return;
      }

      event.preventDefault();
      event.stopPropagation();

      const nextScale = reset
        ? UI_SCALE_DEFAULT
        : stepUiScale(currentScale, zoomIn ? 1 : -1);
      if (nextScale === currentScale) {
        return;
      }
      currentScale = nextScale;
      void applyWebviewUiScale(nextScale).catch((error) => {
        console.error('Failed to apply UI scale shortcut:', error);
      });
      persistScale(nextScale);
    };

    void loadCurrentScale();
    window.addEventListener('keydown', handleZoomShortcut, true);
    window.addEventListener('config-updated', loadCurrentScale);
    return () => {
      disposed = true;
      window.removeEventListener('keydown', handleZoomShortcut, true);
      window.removeEventListener('config-updated', loadCurrentScale);
      if (saveTimer !== null) {
        window.clearTimeout(saveTimer);
      }
    };
  }, []);
  useEffect(() => {
    let disposed = false;
    let timer: number | null = null;

    const scheduleNextRefresh = (delayMs: number) => {
      if (disposed) return;
      const normalizedDelay = Number.isFinite(delayMs) && delayMs >= 60_000
        ? delayMs
        : REMOTE_CONFIG_FALLBACK_REFRESH_INTERVAL_MS;
      timer = window.setTimeout(() => {
        void refresh(false);
      }, normalizedDelay);
    };

    const refresh = async (force: boolean) => {
      if (timer !== null) {
        window.clearTimeout(timer);
        timer = null;
      }
      const state = await fetchRemoteConfigState(force);
      scheduleNextRefresh(state.refreshIntervalMs);
    };

    void refresh(true);

    return () => {
      disposed = true;
      if (timer !== null) {
        window.clearTimeout(timer);
      }
    };
  }, [fetchRemoteConfigState]);
  const openUpdateNotificationDetails = useCallback((source: UpdateCheckSource = 'manual') => {
    if (source === 'manual') updatePromptPolicyRef.current.openManual();
    setUpdateSkipError('');
    setUpdateNotificationKey(Date.now());
    setShowUpdateNotification(true);
  }, []);

  const openUpdateNotification = useCallback((source: UpdateCheckSource) => {
    if (source === 'manual') {
      window.dispatchEvent(new CustomEvent('update-check-started', { detail: { source } }));
    }
    openUpdateNotificationDetails();
  }, [openUpdateNotificationDetails]);

  const closeUpdateNotification = useCallback(() => {
    updatePromptPolicyRef.current.close();
    setShowUpdateNotification(false);
    setUpdateSkipError('');
    if (updateAction.state === 'hidden') {
      setUpdateNotificationInfo(null);
      setUpdateRetryStatus('');
      setUpdateDownloadError('');
      setUpdateErrorDetails('');
    }
  }, [updateAction.state]);

  const writeUpdateLog = useCallback((level: 'info' | 'warn' | 'error', message: string) => {
    void invoke('update_log', { level, message }).catch(() => {});
  }, []);

  const openAutomaticUpdatePrompt = useCallback((
    version: string,
    mode: RemoteUpdatePromptMode,
  ) => {
    if (!updatePromptPolicyRef.current.openAutomatic(version, mode)) {
      return false;
    }
    openUpdateNotificationDetails('auto');
    writeUpdateLog('info', `远端更新策略已自动打开更新弹框: version=${version}`);
    return true;
  }, [openUpdateNotificationDetails, writeUpdateLog]);

  const applyUpdateReminderPreference = useCallback((enabled: boolean, revision?: number) => {
    const policy = updatePromptPolicyRef.current;
    if (!policy.applyPreference(enabled, revision)) return;
    setUpdateRemindersEnabled(policy.enabled);
    if (policy.shouldCloseAutomaticPrompt()) {
      policy.close();
      setShowUpdateNotification(false);
    }
  }, []);

  const prepareCodexLocalAccessBeforeRelaunch = useCallback(async () => {
    setUpdateRetryStatus(
      t('update_notification.stoppingApiService', '正在关闭 API 服务...'),
    );
    try {
      const state = await prepareCodexLocalAccessForRestart();
      writeUpdateLog(
        'info',
        `应用重启前已关闭 Codex API 服务监听: enabled=${Boolean(state.collection?.enabled)}, running=${state.running}`,
      );
    } catch (error) {
      const compactError = sanitizeUpdaterErrorMessage(error);
      writeUpdateLog(
        'warn',
        `应用重启前关闭 Codex API 服务监听失败，将继续重启: error=${compactError}`,
      );
      setUpdateRetryStatus(
        t(
          'update_notification.stopApiServiceFailedContinue',
          'API 服务未正常关闭，将继续重启...',
        ),
      );
    }
  }, [t, writeUpdateLog]);

  const restoreCodexLocalAccessAfterRelaunchFailure = useCallback(async () => {
    await invoke('codex_local_access_resume_after_failed_update').catch((error) => {
      writeUpdateLog(
        'warn',
        `应用重启失败后恢复 Codex API 服务状态失败: error=${sanitizeUpdaterErrorMessage(error)}`,
      );
    });
  }, [writeUpdateLog]);

  const prepareUpdateNotificationInfo = useCallback(async (update: UpdaterUpdate): Promise<UpdateInfo> => {
    const { releaseNotes, releaseNotesZh } = parseUpdaterReleaseNotes(update.body);
    const currentVersion = update.currentVersion || (await getVersion());
    return {
      current_version: currentVersion,
      latest_version: update.version,
      download_url: resolveUpdaterDownloadUrl(update.version, update.rawJson),
      release_notes: releaseNotes, release_notes_zh: releaseNotesZh,
    };
  }, []);

  const handleUpdateCheckResult = useCallback((result: UpdateCheckResult) => {
    const latestVersion = result.latestVersion;
    if (result.status === 'has_update' && latestVersion) {
      setUpdateAction((prev) => {
        if (prev.state === 'downloading' && prev.version === latestVersion) {
          return prev;
        }
        if ((prev.state === 'installing' || prev.state === 'authorizing') && prev.version === latestVersion) {
          return prev;
        }
        if (prev.state === 'ready' && prev.version === latestVersion) {
          return prev;
        }
        return {
          state: 'available',
          version: latestVersion,
          progress: 0,
          requiresInstall: true,
        };
      });
      setUpdateRetryStatus('');
    } else if (result.status === 'up_to_date') {
      setUpdateAction((prev) => {
        if (prev.state === 'ready' || prev.state === 'downloading' || prev.state === 'authorizing' || prev.state === 'installing') {
          return prev;
        }
        return {
          state: 'hidden',
          version: null,
          progress: 0,
          requiresInstall: true,
        };
      });
      setUpdateRetryStatus('');
      setUpdateDownloadError('');
      setUpdateErrorDetails('');
    }

    if (result.source === 'manual') {
      setManualCheckNotice(result.status === 'has_update' ? null : result);
      window.dispatchEvent(new CustomEvent('update-check-finished', { detail: result }));
    }
  }, []);

  useEffect(() => {
    let cancelled = false;

    invoke<UpdateRuntimeInfo>('get_update_runtime_info')
      .then((info) => {
        if (cancelled) {
          return;
        }
        setUpdateRuntimeInfo(info);
      })
      .catch((error) => {
        if (cancelled) {
          return;
        }
        console.error('[App] Failed to load update runtime info:', error);
        writeUpdateLog('warn', `加载更新运行时信息失败: error=${sanitizeUpdaterErrorMessage(error)}`);
      })
      .finally(() => {
        if (!cancelled) {
          setUpdateRuntimeInfoLoaded(true);
        }
      });

    return () => {
      cancelled = true;
    };
  }, [writeUpdateLog]);

  useEffect(() => {
    let cancelled = false;
    const preferenceRevision = updatePromptPolicyRef.current.revision;
    invoke<{
      auto_check?: boolean;
      check_interval_hours?: number;
      auto_install?: boolean;
      last_run_version?: string;
      remind_on_update?: boolean;
      skipped_version?: string;
    }>('get_update_settings')
      .then((settings) => {
        if (cancelled) {
          return;
        }
        applyUpdateReminderPreference(settings?.remind_on_update ?? true, preferenceRevision);
      })
      .catch(() => {});
    return () => {
      cancelled = true;
    };
  }, [applyUpdateReminderPreference]);

  useEffect(() => {
    const handleUpdateReminderChanged = (event: Event) => {
      const detail = (event as CustomEvent<{ enabled?: boolean }>).detail;
      if (typeof detail?.enabled === 'boolean') {
        applyUpdateReminderPreference(detail.enabled);
      }
    };
    window.addEventListener('update-reminder-changed', handleUpdateReminderChanged as EventListener);
    return () => {
      window.removeEventListener('update-reminder-changed', handleUpdateReminderChanged as EventListener);
    };
  }, [applyUpdateReminderPreference]);

  const isLinuxManagedUpdate = updateRuntimeInfo?.platform === 'linux'
    && updateRuntimeInfo.linux_managed_install_supported;

  const getUpdaterCheckTarget = useCallback((): string | undefined => {
    if (typeof updateRuntimeInfo?.updater_target !== 'string') {
      return undefined;
    }

    const target = updateRuntimeInfo.updater_target.trim();
    return target.length > 0 ? target : undefined;
  }, [updateRuntimeInfo]);

  const runUpdaterCheck = useCallback(async () => {
    const { check } = await import('@tauri-apps/plugin-updater');
    const target = getUpdaterCheckTarget();
    return target ? check({ target }) : check();
  }, [getUpdaterCheckTarget]);

  const closeUpdaterHandle = useCallback(async (handle: UpdaterUpdate | null | undefined) => {
    if (!handle) {
      return;
    }
    await handle.close().catch(() => {});
  }, []);

  const runModalUpdateCheck = useCallback(async (source: UpdateCheckSource) => {
    if (updateDownloadOwnerRef.current === 'linux') {
      openUpdateNotificationDetails(source);
      return;
    }
    const requestId = Date.now();
    updateCheckRequestIdRef.current = requestId;
    setUpdateNotificationInfo(null);
    setUpdateNotificationChecking(true);
    setUpdateRetryStatus('');
    setUpdateDownloadError('');
    setUpdateErrorDetails('');
    openUpdateNotification(source);

    try {
      const update = await retryWithBackoff(
        async () => runUpdaterCheck(),
        {
          delaysMs: UPDATE_CHECK_RETRY_DELAYS_MS,
          shouldRetry: isRetryableUpdaterError,
          onRetry: ({ retryIndex, totalRetries, delayMs, error }) => {
            if (updateCheckRequestIdRef.current !== requestId) {
              return;
            }
            const compactError = sanitizeUpdaterErrorMessage(error);
            setUpdateRetryStatus(
              t('update_notification.checkRetrying', {
                attempt: retryIndex,
                total: totalRetries,
              }),
            );
            writeUpdateLog(
              'warn',
              `交互式更新检查失败，准备重试(${retryIndex}/${totalRetries})，delay=${delayMs}ms，error=${compactError}`,
            );
          },
        },
      );

      if (updateCheckRequestIdRef.current !== requestId) {
        await closeUpdaterHandle(update);
        return;
      }

      setUpdateRetryStatus('');
      if (update) {
        const info = await prepareUpdateNotificationInfo(update);
        if (updateCheckRequestIdRef.current !== requestId) {
          await closeUpdaterHandle(update);
          return;
        }
        setUpdateNotificationInfo(info);
        handleUpdateCheckResult({
          source,
          status: 'has_update',
          currentVersion: info.current_version,
          latestVersion: info.latest_version,
        });
        await closeUpdaterHandle(update);
        return;
      }

      const currentVersion = await getVersion();
      if (updateCheckRequestIdRef.current !== requestId) {
        return;
      }
      updatePromptPolicyRef.current.close();
      setShowUpdateNotification(false);
      setUpdateNotificationInfo(null);
      handleUpdateCheckResult({
        source,
        status: 'up_to_date',
        currentVersion,
        latestVersion: currentVersion,
      });
    } catch (error) {
      if (updateCheckRequestIdRef.current !== requestId) {
        return;
      }
      console.error('[App] Interactive update check failed:', error);
      writeUpdateLog(
        'warn',
        `交互式更新检查失败，关闭弹窗: error=${sanitizeUpdaterErrorMessage(error)}`,
      );
      updatePromptPolicyRef.current.close();
      setShowUpdateNotification(false);
      setUpdateNotificationInfo(null);
      handleUpdateCheckResult({
        source,
        status: 'failed',
        error: String(error),
      });
    } finally {
      if (updateCheckRequestIdRef.current === requestId) {
        setUpdateNotificationChecking(false);
      }
    }
  }, [
    closeUpdaterHandle,
    handleUpdateCheckResult,
    openUpdateNotification,
    openUpdateNotificationDetails,
    prepareUpdateNotificationInfo,
    runUpdaterCheck,
    t,
    writeUpdateLog,
  ]);

  const handleApplyPendingUpdate = useCallback(async () => {
    const targetVersion = updateAction.version || silentUpdateVersion || '';
    const shouldInstall = updateAction.state === 'ready'
      ? updateAction.requiresInstall
      : Boolean(pendingSilentUpdateRef.current);
    let failureStage: UpdateApplyFailureStage = 'prepare';
    try {
      writeUpdateLog(
        'info',
        `用户点击立即重启应用更新: version=${targetVersion || 'unknown'}, install_before_restart=${shouldInstall}`,
      );
      setUpdateRetryStatus(
        t('update_notification.stoppingApiService', '正在关闭 API 服务...'),
      );
      setUpdateDownloadError('');
      setUpdateErrorDetails('');
      await prepareCodexLocalAccessBeforeRelaunch();
      failureStage = 'install';
      const pendingUpdate = pendingSilentUpdateRef.current;
      if (shouldInstall && pendingUpdate) {
        await pendingUpdate.install();
      }
      if (pendingUpdate) {
        await pendingUpdate.close().catch(() => {});
        pendingSilentUpdateRef.current = null;
      }
      setSilentUpdateVersion(null);
      setUpdateRetryStatus('');
      setUpdateDownloadError('');
      setUpdateErrorDetails('');
      setUpdateAction({
        state: 'ready',
        version: targetVersion || null,
        progress: 100,
        requiresInstall: false,
      });
      failureStage = 'relaunch';
      await invoke('relaunch_after_update');
    } catch (error) {
      console.error('[App] Failed to apply pending update:', error);
      const compactError = sanitizeUpdaterErrorMessage(error);
      const errorMessage = resolveUpdateApplyFailureMessage(
        t,
        failureStage,
        updateRuntimeInfo?.macos_translocated === true,
      );
      setUpdateRetryStatus('');
      setUpdateDownloadError(errorMessage);
      setUpdateErrorDetails(compactError);
      writeUpdateLog(
        'error',
        `用户手动应用更新失败: stage=${failureStage}, error=${compactError}`,
      );
      await restoreCodexLocalAccessAfterRelaunchFailure();
      throw error;
    }
  }, [
    prepareCodexLocalAccessBeforeRelaunch,
    restoreCodexLocalAccessAfterRelaunchFailure,
    silentUpdateVersion,
    updateAction,
    updateRuntimeInfo,
    t,
    writeUpdateLog,
  ]);

  const runLinuxManagedUpdate = useCallback(async (expectedVersion: string) => {
    if (updateDownloadOwnerRef.current !== 'none') return;
    updateDownloadOwnerRef.current = 'linux';
    setUpdateRetryStatus('');
    setUpdateDownloadError('');
    setUpdateErrorDetails('');
    setSilentUpdateVersion(null);
    setUpdateAction({
      state: 'downloading',
      version: expectedVersion,
      progress: 0,
      requiresInstall: false,
    });

    if (pendingSilentUpdateRef.current) {
      await closeUpdaterHandle(pendingSilentUpdateRef.current);
      pendingSilentUpdateRef.current = null;
    }

    writeUpdateLog('info', `Linux 托管更新开始执行: version=${expectedVersion}`);

    try {
      await invoke('install_linux_update', {
        expectedVersion,
      });

      setUpdateAction({
        state: 'ready',
        version: expectedVersion,
        progress: 100,
        requiresInstall: false,
      });
      setUpdateRetryStatus(t('update_notification.installSuccess', '更新已安装，正在重启...'));
      setUpdateDownloadError('');
      setUpdateErrorDetails('');

      let relaunchStage: 'prepare' | 'relaunch' = 'prepare';
      try {
        await prepareCodexLocalAccessBeforeRelaunch();
        relaunchStage = 'relaunch';
        await invoke('relaunch_after_update');
      } catch (error) {
        const compactError = sanitizeUpdaterErrorMessage(error);
        console.error('[App] Linux managed update installed but relaunch failed:', error);
        writeUpdateLog(
          'error',
          `Linux 托管更新安装完成但重启失败: version=${expectedVersion}, error=${compactError}`,
        );
        setUpdateRetryStatus('');
        setUpdateDownloadError(
          relaunchStage === 'prepare'
            ? t('update_notification.stopApiServiceFailed', '无法关闭 API 服务，请先停用后重试。')
            : t('update_notification.restartRequiredAfterInstall', '更新已安装，请手动重启应用完成切换。'),
        );
        setUpdateErrorDetails(compactError);
        await restoreCodexLocalAccessAfterRelaunchFailure();
      }
    } catch (error) {
      const cancelled = isUpdaterCanceledError(error);
      const compactError = sanitizeUpdaterErrorMessage(error);
      writeUpdateLog(cancelled ? 'info' : 'error', `Linux 托管更新未完成: version=${expectedVersion}, error=${compactError}`);
      setUpdateRetryStatus('');
      setUpdateDownloadError(
        cancelled ? t('update_notification.updateCancelled')
          : t('update_notification.installFailed', '系统安装失败，请稍后重试或手动下载安装。'),
      );
      setUpdateErrorDetails(cancelled ? '' : compactError);
      setUpdateAction((prev) => ({
        state: 'available',
        version: expectedVersion,
        progress: 0,
        requiresInstall: true,
        debPackagePath: prev.version === expectedVersion ? prev.debPackagePath : undefined,
      }));
      openUpdateNotificationDetails();
    } finally {
      updateDownloadOwnerRef.current = 'none';
    }
  }, [
    closeUpdaterHandle,
    openUpdateNotificationDetails,
    prepareCodexLocalAccessBeforeRelaunch,
    restoreCodexLocalAccessAfterRelaunchFailure,
    t,
    writeUpdateLog,
  ]);

  const runSharedUpdateDownload = useCallback(async (
    expectedVersion: string,
    initialUpdate?: UpdaterUpdate,
  ) => {
    if (updateDownloadOwnerRef.current !== 'none' || pendingSilentUpdateRef.current) {
      if (initialUpdate !== activeUpdateDownloadRef.current && initialUpdate !== pendingSilentUpdateRef.current) {
        await closeUpdaterHandle(initialUpdate);
      }
      writeUpdateLog('info', `复用已有更新任务，跳过重复下载: version=${expectedVersion}`);
      return;
    }
    const taskId = ++updateDownloadTaskIdRef.current;
    updateCancelRequestedRef.current = false;
    updateDownloadOwnerRef.current = 'shared';
    setUpdateRetryStatus('');
    setUpdateDownloadError('');
    setUpdateErrorDetails('');
    setUpdateAction({
      state: 'downloading',
      version: expectedVersion,
      progress: 0,
      requiresInstall: true,
    });
    writeUpdateLog('info', `统一更新任务开始下载: version=${expectedVersion}`);

    let usedAttempts = 0;
    try {
      const downloadedUpdate = await retryWithBackoff(
        async (attempt) => {
          usedAttempts = attempt;
          if (updateCancelRequestedRef.current || updateDownloadTaskIdRef.current !== taskId) {
            throw createUpdaterCanceledError();
          }

          let candidate: UpdaterUpdate | null = null;
          let acceptingProgress = true;
          try {
            candidate = attempt === 1 && initialUpdate ? initialUpdate : await runUpdaterCheck();
            if (!candidate) {
              throw new Error('No update available from updater plugin');
            }
            if (updateCancelRequestedRef.current || updateDownloadTaskIdRef.current !== taskId) {
              throw createUpdaterCanceledError();
            }
            activeUpdateDownloadRef.current = candidate;

            const candidateVersion = candidate.version;
            savePendingUpdateNotes(candidateVersion, candidate.body);
            const trackProgress = createUpdaterDownloadProgress();
            await candidate.download((event) => {
              if (!acceptingProgress || updateCancelRequestedRef.current
                || updateDownloadTaskIdRef.current !== taskId
                || activeUpdateDownloadRef.current !== candidate) {
                return;
              }
              const progress = trackProgress(event);
              setUpdateAction((prev) => {
                if (!acceptingProgress || prev.state !== 'downloading' || updateDownloadTaskIdRef.current !== taskId) {
                  return prev;
                }
                return {
                  ...prev,
                  version: candidateVersion,
                  progress,
                };
              });
            });

            if (updateCancelRequestedRef.current || updateDownloadTaskIdRef.current !== taskId) {
              throw createUpdaterCanceledError();
            }

            return candidate;
          } catch (error) {
            acceptingProgress = false;
            if (candidate) {
              await closeUpdaterHandle(candidate);
            }
            if (activeUpdateDownloadRef.current === candidate) {
              activeUpdateDownloadRef.current = null;
            }
            throw error;
          }
        },
        {
          delaysMs: UPDATE_DOWNLOAD_RETRY_DELAYS_MS,
          shouldRetry: isRetryableUpdaterError,
          onRetry: ({ retryIndex, totalRetries, delayMs, error }) => {
            if (updateCancelRequestedRef.current || updateDownloadTaskIdRef.current !== taskId) {
              throw createUpdaterCanceledError();
            }
            const compactError = sanitizeUpdaterErrorMessage(error);
            setUpdateRetryStatus(
              t('update_notification.downloadRetrying', {
                attempt: retryIndex,
                total: totalRetries,
              }),
            );
            writeUpdateLog(
              'warn',
              `统一更新下载失败，准备重试(${retryIndex}/${totalRetries})，delay=${delayMs}ms，error=${compactError}`,
            );
            setUpdateAction((prev) => {
              if (prev.state !== 'downloading' || updateDownloadTaskIdRef.current !== taskId) {
                return prev;
              }
              return {
                ...prev,
                progress: 0,
              };
            });
          },
        },
      );

      if (updateCancelRequestedRef.current || updateDownloadTaskIdRef.current !== taskId) {
        await closeUpdaterHandle(downloadedUpdate);
        return;
      }

      if (pendingSilentUpdateRef.current) {
        await closeUpdaterHandle(pendingSilentUpdateRef.current);
      }
      pendingSilentUpdateRef.current = downloadedUpdate;
      activeUpdateDownloadRef.current = null;
      setSilentUpdateVersion(downloadedUpdate.version);
      setUpdateRetryStatus('');
      setUpdateDownloadError('');
      setUpdateErrorDetails('');
      setUpdateAction({
        state: 'ready',
        version: downloadedUpdate.version,
        progress: 100,
        requiresInstall: true,
      });
      writeUpdateLog('info', `统一更新下载完成，等待重启安装: version=${downloadedUpdate.version}`);
      return downloadedUpdate.version;
    } catch (error) {
      if (isUpdaterCanceledError(error) || updateCancelRequestedRef.current || updateDownloadTaskIdRef.current !== taskId) {
        writeUpdateLog('info', `统一更新下载已取消: version=${expectedVersion}`);
        if (updateDownloadTaskIdRef.current !== taskId) return;
        setUpdateRetryStatus(t('update_notification.updateCancelled', '已取消更新'));
        setUpdateDownloadError('');
        setUpdateErrorDetails('');
        return;
      }

      console.error('[App] Shared update download failed:', error);
      writeUpdateLog('error', `统一更新下载失败: error=${sanitizeUpdaterErrorMessage(error)}`);
      setUpdateRetryStatus('');
      setUpdateDownloadError(
        t('update_notification.autoUpdateFailedAfterRetries', {
          count: Math.max(usedAttempts, 1),
        }),
      );
      setUpdateErrorDetails(sanitizeUpdaterErrorMessage(error));
      setUpdateAction({
        state: 'available',
        version: expectedVersion,
        progress: 0,
        requiresInstall: true,
      });
      throw error;
    } finally {
      if (updateDownloadTaskIdRef.current === taskId && updateDownloadOwnerRef.current === 'shared') {
        updateDownloadOwnerRef.current = 'none';
      }
    }
  }, [closeUpdaterHandle, runUpdaterCheck, t, writeUpdateLog]);

  const cancelUpdateDownload = useCallback(async () => {
    if (updateAction.state !== 'downloading') {
      return;
    }
    if (updateDownloadOwnerRef.current !== 'shared') {
      writeUpdateLog('info', '当前下载任务不支持取消（非统一更新任务）');
      return;
    }

    const version = updateAction.version;
    updateCancelRequestedRef.current = true;
    updateDownloadTaskIdRef.current += 1;
    setUpdateRetryStatus('');
    setUpdateDownloadError('');
    setUpdateErrorDetails('');

    const active = activeUpdateDownloadRef.current;
    if (active) {
      await closeUpdaterHandle(active);
      activeUpdateDownloadRef.current = null;
    }

    if (version) {
      setUpdateAction({
        state: 'available',
        version,
        progress: 0,
        requiresInstall: true,
      });
    } else {
      setUpdateAction({
        state: 'hidden',
        version: null,
        progress: 0,
        requiresInstall: true,
      });
    }
    updateDownloadOwnerRef.current = 'none';
    writeUpdateLog('info', `用户取消统一更新下载: version=${version || 'unknown'}`);
  }, [closeUpdaterHandle, updateAction.state, updateAction.version, writeUpdateLog]);

  const handleUpdatePrimaryAction = useCallback(async () => {
    updatePromptPolicyRef.current.openManual();
    if (updateAction.state === 'downloading') {
      openUpdateNotificationDetails();
      return;
    }
    if (updateAction.state === 'authorizing' || updateAction.state === 'installing') {
      return;
    }

    if (updateAction.state === 'ready') {
      try {
        await handleApplyPendingUpdate();
      } catch (error) {
        console.error('[App] Update restart failed:', error);
        writeUpdateLog('error', `更新重启失败: error=${sanitizeUpdaterErrorMessage(error)}`);
        openUpdateNotificationDetails();
      }
      return;
    }

    if (updateAction.state !== 'available' || !updateAction.version) {
      return;
    }

    const expectedVersion = updateAction.version;
    try {
      if (isLinuxManagedUpdate) {
        await runLinuxManagedUpdate(expectedVersion);
      } else {
        const staged = await runSharedUpdateDownload(expectedVersion);
        if (staged && pendingSilentUpdateRef.current && !updateCancelRequestedRef.current) {
          await handleApplyPendingUpdate();
        }
      }
    } catch (error) {
      console.error('[App] Update download failed:', error);
      writeUpdateLog('error', `更新下载失败: error=${sanitizeUpdaterErrorMessage(error)}`);
      openUpdateNotificationDetails();
    }
  }, [
    handleApplyPendingUpdate,
    isLinuxManagedUpdate,
    openUpdateNotificationDetails,
    runLinuxManagedUpdate,
    runSharedUpdateDownload,
    updateAction,
    writeUpdateLog,
  ]);

  const handleQuickUpdateActionClick = useCallback(() => {
    const shouldOpenUpdateDetails = updateAction.state !== 'hidden'
      && (
        updateRemindersEnabled
        || updateAction.state === 'downloading'
        || updateAction.state === 'authorizing'
        || updateAction.state === 'installing'
        || updateAction.state === 'ready'
      );

    if (!shouldOpenUpdateDetails) {
      if (versionJumpInfo) {
        (
          window as Window & {
            __agtoolsVersionJumpModalRequestedAt?: number;
          }
        ).__agtoolsVersionJumpModalRequestedAt = performance.now();
        setShowVersionJumpNotification(true);
      }
      return;
    }

    if (updateAction.state === 'installing') {
      return;
    }

    openUpdateNotificationDetails();
  }, [openUpdateNotificationDetails, updateAction.state, updateRemindersEnabled, versionJumpInfo]);

  const handleSkipUpdateVersion = useCallback(async () => {
    const targetVersion = updateNotificationInfo?.latest_version;
    if (!targetVersion) {
      return;
    }
    setUpdateSkipError('');
    try {
      await invoke('patch_update_settings', { skippedVersion: targetVersion });
      const pendingUpdate = pendingSilentUpdateRef.current;
      if (pendingUpdate && pendingUpdate.version === targetVersion) {
        await closeUpdaterHandle(pendingUpdate);
        pendingSilentUpdateRef.current = null;
      }
      writeUpdateLog('info', `用户跳过更新版本: version=${targetVersion}`);
      setUpdateAction((prev) => {
        if (
          prev.version === targetVersion
          && (prev.state === 'available' || prev.state === 'downloading' || prev.state === 'ready')
        ) {
          return {
            state: 'hidden',
            version: null,
            progress: 0,
            requiresInstall: true,
          };
        }
        return prev;
      });
      updatePromptPolicyRef.current.close();
      setShowUpdateNotification(false);
      setUpdateNotificationInfo(null);
      setUpdateRetryStatus('');
      setUpdateDownloadError('');
      setUpdateErrorDetails('');
      setSilentUpdateVersion(null);
      updateDownloadOwnerRef.current = 'none';
      setUpdateSkipError('');
    } catch (error) {
      console.error('[App] Failed to skip update version:', error);
      setUpdateSkipError(
        t('update_notification.skipFailed', {
          error: sanitizeUpdaterErrorMessage(error),
        }),
      );
      writeUpdateLog('error', `跳过更新版本失败: error=${sanitizeUpdaterErrorMessage(error)}`);
    }
  }, [closeUpdaterHandle, t, updateNotificationInfo, writeUpdateLog]);

  useEffect(() => {
    return () => {
      const pendingUpdate = pendingSilentUpdateRef.current;
      if (pendingUpdate) {
        void pendingUpdate.close();
        pendingSilentUpdateRef.current = null;
      }
      const activeUpdate = activeUpdateDownloadRef.current;
      if (activeUpdate) {
        void activeUpdate.close();
        activeUpdateDownloadRef.current = null;
      }
    };
  }, []);

  const openQuickSettingsForPlatform = useCallback(() => {
    closeModal();
    setPage('settings');
  }, [closeModal, setPage]);
  useEffect(() => {
    let cleanup: (() => void) | null = null;
    let disposed = false;

    const applyTheme = (newTheme: string) => {
      if (newTheme === 'system') {
        const isDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
        document.documentElement.setAttribute('data-theme', isDark ? 'dark' : 'light');
      } else {
        document.documentElement.setAttribute('data-theme', newTheme);
      }
    };

    const applyUiScale = async (rawScale?: number) => {
      try {
        await applyWebviewUiScale(rawScale);
      } catch (error) {
        console.error('Failed to apply UI scale:', error);
      }
    };

    const watchSystemTheme = () => {
      const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
      const handleChange = () => applyTheme('system');

      if (mediaQuery.addEventListener) {
        mediaQuery.addEventListener('change', handleChange);
      } else {
        mediaQuery.addListener(handleChange);
      }

      return () => {
        if (mediaQuery.removeEventListener) {
          mediaQuery.removeEventListener('change', handleChange);
        } else {
          mediaQuery.removeListener(handleChange);
        }
      };
    };

    const syncVisualConfig = async () => {
      try {
        const config = await invoke<GeneralConfigTheme>('get_general_config');
        if (disposed) {
          return;
        }
        setShowShopBanner(config.top_right_ad_visible ?? true);
        applyTheme(config.theme);
        try {
          document.documentElement.setAttribute(
            'data-theme-color',
            (config.theme_color || 'default').trim() || 'default',
          );
        } catch {
          /* ignore */
        }
        applyReducedMotion(config.reduced_motion_enabled);
        void applyUiScale(config.ui_scale);
        cleanup?.();
        cleanup = null;
        if (config.theme === 'system') {
          cleanup = watchSystemTheme();
        }
      } catch (error) {
        console.error('Failed to load theme config:', error);
      }
    };

    void syncVisualConfig();
    window.addEventListener('config-updated', syncVisualConfig);

    return () => {
      disposed = true;
      window.removeEventListener('config-updated', syncVisualConfig);
      cleanup?.();
    };
  }, []);
  // Check for updates on startup
  useEffect(() => {
    if (!updateRuntimeInfoLoaded) {
      return;
    }

    const UPDATE_POLL_INTERVAL_MS = 60 * 60 * 1000;
    let intervalId: number | undefined;

    const checkUpdates = async (trigger: 'startup' | 'hourly') => {
      if (updateCheckInFlightRef.current
        || updateDownloadOwnerRef.current !== 'none'
        || pendingSilentUpdateRef.current) {
        writeUpdateLog('info', `${trigger === 'startup' ? '启动' : '每小时轮询'}更新检查跳过：已有检查、下载或待安装更新`);
        return;
      }
      updateCheckInFlightRef.current = true;
      const triggerLabel = trigger === 'startup' ? '启动' : '每小时轮询';
      const updateFlowStartedAt = performance.now();
      try {
        console.log(`[App] ${triggerLabel} update check triggered.`);
        console.log(`[StartupPerf][UpdateCheck] ${triggerLabel} update check started`);
        writeUpdateLog('info', `${triggerLabel}触发自动更新检查流程`);

        const settingsInvokeStartedAt = performance.now();
        const preferenceRevision = updatePromptPolicyRef.current.revision;
        const settings = await invoke<{
          auto_check?: boolean;
          check_interval_hours?: number;
          auto_install?: boolean;
          remind_on_update?: boolean;
          skipped_version?: string;
        }>('get_update_settings');
        const settingsInvokeElapsed = performance.now() - settingsInvokeStartedAt;
        console.log(
          `[StartupPerf][UpdateCheck] get_update_settings completed in ${settingsInvokeElapsed.toFixed(2)}ms`,
        );
        const autoInstall = settings?.auto_install ?? false;
        applyUpdateReminderPreference(settings?.remind_on_update ?? true, preferenceRevision);
        const skippedVersion = (settings?.skipped_version ?? '').trim();
        const updatePromptMode: RemoteUpdatePromptMode = 'popup';
        writeUpdateLog(
          'info',
          `读取更新设置: auto_install=${autoInstall}, update_prompt_mode=${updatePromptMode}；启动始终执行更新检查`,
        );

        writeUpdateLog('info', '启动检查立即执行');

        if (autoInstall && !isLinuxManagedUpdate) {
          // Silent update: check and download in background, install on restart
          console.log('[App] Auto-install enabled, attempting silent update...');
          writeUpdateLog('info', '后台自动更新已开启，尝试静默检查并下载');
          let preparedUpdateInfo: UpdateInfo | null = null;
          try {
            const silentCheckStartedAt = performance.now();
            const update = await retryWithBackoff(
              async () => runUpdaterCheck(),
              {
                delaysMs: UPDATE_CHECK_RETRY_DELAYS_MS,
                shouldRetry: isRetryableUpdaterError,
                onRetry: ({ retryIndex, totalRetries, delayMs, error }) => {
                  const compactError = sanitizeUpdaterErrorMessage(error);
                  console.warn(
                    `[App] Silent update check failed, retrying (${retryIndex}/${totalRetries}) in ${delayMs}ms:`,
                    error,
                  );
                  writeUpdateLog(
                    'warn',
                    `静默更新检查失败，准备重试(${retryIndex}/${totalRetries})，delay=${delayMs}ms，error=${compactError}`,
                  );
                },
              },
            );
            console.log(
              `[StartupPerf][UpdateCheck] silent runUpdaterCheck completed in ${(performance.now() - silentCheckStartedAt).toFixed(2)}ms; hasUpdate=${Boolean(update)}`,
            );
            if (updateDownloadOwnerRef.current !== 'none' || pendingSilentUpdateRef.current) {
              await closeUpdaterHandle(update);
              return;
            }
            if (update) {
              if (skippedVersion && update.version === skippedVersion) {
                console.log('[App] Update skipped by user, ignoring:', update.version);
                writeUpdateLog('info', `检测到新版本但已跳过: version=${update.version}`);
                await closeUpdaterHandle(update);
                setUpdateAction((prev) => {
                  if (prev.state === 'available' && prev.version === update.version) {
                    return {
                      state: 'hidden',
                      version: null,
                      progress: 0,
                      requiresInstall: true,
                    };
                  }
                  return prev;
                });
              } else {
                preparedUpdateInfo = await prepareUpdateNotificationInfo(update);
                if (updateDownloadOwnerRef.current !== 'none' || pendingSilentUpdateRef.current) {
                  await closeUpdaterHandle(update);
                  return;
                }
                setUpdateNotificationInfo(preparedUpdateInfo);
                handleUpdateCheckResult({
                  source: 'auto',
                  status: 'has_update',
                  currentVersion: preparedUpdateInfo.current_version,
                  latestVersion: preparedUpdateInfo.latest_version,
                });
                console.log('[App] Update found, downloading silently with retry...');
                writeUpdateLog('info', `检测到新版本，开始静默下载: version=${update.version}`);
                const silentDownloadStartedAt = performance.now();
                const stagedVersion = await runSharedUpdateDownload(update.version, update);
                // Cancellation and superseded downloads also resolve. Prompt only for the
                // version actually staged for restart, never while it is downloading.
                if (stagedVersion === update.version) {
                  openAutomaticUpdatePrompt(update.version, updatePromptMode);
                }
                console.log(
                  `[StartupPerf][UpdateCheck] silent update download finished in ${(performance.now() - silentDownloadStartedAt).toFixed(2)}ms; version=${update.version}`,
                );
              }
            } else {
              console.log('[App] No update available.');
              writeUpdateLog('info', '更新检查完成：当前已是最新版本');
              setUpdateRetryStatus('');
              setUpdateDownloadError('');
              setUpdateErrorDetails('');
              setUpdateAction((prev) => {
                if (prev.state === 'ready') {
                  return prev;
                }
                return {
                  state: 'hidden',
                  version: null,
                  progress: 0,
                  requiresInstall: true,
                };
              });
            }
          } catch (err) {
            console.error('[App] Silent update failed:', err);
            if (updateDownloadOwnerRef.current !== 'none' || pendingSilentUpdateRef.current) return;
            writeUpdateLog(
              'error',
              `静默更新失败，保留左上角更新入口: error=${sanitizeUpdaterErrorMessage(err)}`,
            );
            if (!updatePromptPolicyRef.current.enabled) {
              setUpdateRetryStatus('');
              setUpdateDownloadError('');
              setUpdateErrorDetails('');
              setUpdateAction((prev) => {
                if (prev.state === 'downloading' || prev.state === 'available') {
                  return {
                    state: 'hidden',
                    version: null,
                    progress: 0,
                    requiresInstall: true,
                  };
                }
                return prev;
              });
            }
            if (preparedUpdateInfo && updatePromptPolicyRef.current.enabled) {
              setUpdateNotificationInfo(preparedUpdateInfo);
              setUpdateAction({
                state: 'available',
                version: preparedUpdateInfo.latest_version,
                progress: 0,
                requiresInstall: true,
              });
              writeUpdateLog('info', `静默更新失败后已在左上角显示更新入口: version=${preparedUpdateInfo.latest_version}`);
            }
          }
        } else {
          // Auto-check only opens the dialog after a real update is found.
          if (autoInstall && isLinuxManagedUpdate) {
            writeUpdateLog(
              'info',
              `Linux 包管理安装(${updateRuntimeInfo?.linux_install_kind || 'unknown'})跳过静默下载，改为左上角一键安装入口`,
            );
          }
          writeUpdateLog('info', '后台自动更新关闭，先执行无弹窗检查，仅在发现新版本时显示左上角入口');
          try {
            const manualCheckStartedAt = performance.now();
            const update = await retryWithBackoff(
              async () => runUpdaterCheck(),
              {
                delaysMs: UPDATE_CHECK_RETRY_DELAYS_MS,
                shouldRetry: isRetryableUpdaterError,
                onRetry: ({ retryIndex, totalRetries, delayMs, error }) => {
                  const compactError = sanitizeUpdaterErrorMessage(error);
                  console.warn(
                    `[App] Background manual update check failed, retrying (${retryIndex}/${totalRetries}) in ${delayMs}ms:`,
                    error,
                  );
                  writeUpdateLog(
                    'warn',
                    `后台手动更新检查失败，准备重试(${retryIndex}/${totalRetries})，delay=${delayMs}ms，error=${compactError}`,
                  );
                },
              },
            );
            console.log(
              `[StartupPerf][UpdateCheck] manual runUpdaterCheck completed in ${(performance.now() - manualCheckStartedAt).toFixed(2)}ms; hasUpdate=${Boolean(update)}`,
            );
            if (updateDownloadOwnerRef.current !== 'none' || pendingSilentUpdateRef.current) {
              await closeUpdaterHandle(update);
              return;
            }

            if (update) {
              if (skippedVersion && update.version === skippedVersion) {
                console.log('[App] Update skipped by user, ignoring:', update.version);
                writeUpdateLog('info', `检测到新版本但已跳过: version=${update.version}`);
                await closeUpdaterHandle(update);
                setUpdateAction((prev) => {
                  if (prev.state === 'available' && prev.version === update.version) {
                    return {
                      state: 'hidden',
                      version: null,
                      progress: 0,
                      requiresInstall: true,
                    };
                  }
                  return prev;
                });
              } else {
                const info = await prepareUpdateNotificationInfo(update);
                if (updateDownloadOwnerRef.current !== 'none' || pendingSilentUpdateRef.current) {
                  await closeUpdaterHandle(update);
                  return;
                }
                setUpdateNotificationInfo(info);
                handleUpdateCheckResult({
                  source: 'auto',
                  status: 'has_update',
                  currentVersion: info.current_version,
                  latestVersion: info.latest_version,
                });
                const openedPrompt = openAutomaticUpdatePrompt(update.version, updatePromptMode);
                writeUpdateLog(
                  'info',
                  openedPrompt
                    ? `检测到新版本，已按远端策略打开更新弹框: version=${update.version}`
                    : `检测到新版本，已在左上角显示更新入口: version=${update.version}`,
                );
                await closeUpdaterHandle(update);
              }
            } else {
              writeUpdateLog('info', '更新检查完成：当前已是最新版本');
              setUpdateRetryStatus('');
              setUpdateDownloadError('');
              setUpdateErrorDetails('');
              setUpdateAction((prev) => {
                if (prev.state === 'ready') {
                  return prev;
                }
                return {
                  state: 'hidden',
                  version: null,
                  progress: 0,
                  requiresInstall: true,
                };
              });
            }
          } catch (err) {
            console.error('[App] Background update check failed:', err);
            writeUpdateLog(
              'warn',
              `后台手动更新检查失败，跳过弹窗: error=${sanitizeUpdaterErrorMessage(err)}`,
            );
          }
        }

        const updateLastCheckStartedAt = performance.now();
        await invoke('update_last_check_time');
        console.log(
          `[StartupPerf][UpdateCheck] update_last_check_time completed in ${(performance.now() - updateLastCheckStartedAt).toFixed(2)}ms`,
        );
        writeUpdateLog('info', '已更新 last_check_time，结束本次更新检查流程');
        console.log('[App] Update check cycle completed.');
        console.log(
          `[StartupPerf][UpdateCheck] ${triggerLabel} update check completed in ${(performance.now() - updateFlowStartedAt).toFixed(2)}ms`,
        );
      } catch (error) {
        console.error('Failed to check update settings:', error);
        console.error(
          `[StartupPerf][UpdateCheck] ${triggerLabel} update check failed after ${(performance.now() - updateFlowStartedAt).toFixed(2)}ms:`,
          error,
        );
        writeUpdateLog('error', `更新检查流程异常中断: error=${sanitizeUpdaterErrorMessage(error)}`);
      } finally {
        updateCheckInFlightRef.current = false;
      }
    };

    void checkUpdates('startup');
    intervalId = window.setInterval(() => {
      void checkUpdates('hourly');
    }, UPDATE_POLL_INTERVAL_MS);
    return () => {
      if (intervalId !== undefined) {
        window.clearInterval(intervalId);
      }
    };
  }, [
    applyUpdateReminderPreference,
    closeUpdaterHandle,
    fetchRemoteConfigState,
    handleUpdateCheckResult,
    isLinuxManagedUpdate,
    openAutomaticUpdatePrompt,
    prepareUpdateNotificationInfo,
    runSharedUpdateDownload,
    runUpdaterCheck,
    updateRuntimeInfo?.linux_install_kind,
    updateRuntimeInfoLoaded,
    writeUpdateLog,
  ]);

  // Version jump detection (post-update changelog)
  useEffect(() => {
    const detectVersionJump = async () => {
      const versionJumpStartedAt = performance.now();
      try {
        console.log('[StartupPerf][VersionJump] detection started');
        const versionJumpInvokeStartedAt = performance.now();
        const jumpInfo = await invoke<VersionJumpInfo | null>('check_version_jump');
        console.log(
          `[StartupPerf][VersionJump] check_version_jump completed in ${(performance.now() - versionJumpInvokeStartedAt).toFixed(2)}ms; hasJump=${Boolean(jumpInfo)}`,
        );
        if (jumpInfo) {
          console.log('[App] Version jump detected:', jumpInfo.previous_version, '->', jumpInfo.current_version);
          (
            window as Window & {
              __agtoolsVersionJumpModalRequestedAt?: number;
            }
          ).__agtoolsVersionJumpModalRequestedAt = performance.now();
          setVersionJumpInfo(jumpInfo);
          setShowVersionJumpNotification(true);
          requestAnimationFrame(() => {
            console.log(
              `[StartupPerf][VersionJump] first frame after opening version jump modal in ${(performance.now() - versionJumpStartedAt).toFixed(2)}ms`,
            );
          });
        }
        console.log(
          `[StartupPerf][VersionJump] detection finished in ${(performance.now() - versionJumpStartedAt).toFixed(2)}ms`,
        );
      } catch (error) {
        console.error('Failed to check version jump:', error);
        console.error(
          `[StartupPerf][VersionJump] detection failed after ${(performance.now() - versionJumpStartedAt).toFixed(2)}ms:`,
          error,
        );
      }
    };

    const timer = setTimeout(detectVersionJump, 1000);
    return () => clearTimeout(timer);
  }, []);

  useEffect(() => {
    let unlisten: UnlistenFn | undefined;

    listen<string>('settings:language_changed', (event) => {
      const nextLanguage = normalizeLanguage(String(event.payload || ''));
      if (!nextLanguage || nextLanguage === getCurrentLanguage()) {
        return;
      }
      const request = new CustomEvent('general-language-sync-requested', {
        cancelable: true,
        detail: { language: nextLanguage },
      });
      if (!window.dispatchEvent(request)) {
        return;
      }
      void changeLanguage(nextLanguage);
      window.dispatchEvent(new CustomEvent('general-language-updated', { detail: { language: nextLanguage } }));
    }).then((fn) => { unlisten = fn; });

    return () => {
      if (unlisten) {
        unlisten();
      }
    };
  }, []);

  useEffect(() => {
    let unlisten: UnlistenFn | undefined;
    let disposed = false;

    listen<QuotaAlertPayload>('quota:alert', (event) => {
      const payload = event.payload;
      if (!payload || !payload.current_account_id) {
        return;
      }

      if (payload.platform !== 'codex') return;
      const platformLabel = 'Codex';
      const hasRecommendation = Boolean(payload.recommended_account_id && payload.recommended_email);
      const lowQuotaItemsText = payload.low_models.length > 0
        ? payload.low_models.join(', ')
          : t('quotaAlert.modal.unknownModel', '未知模型');

      showModal({
        title: t('quotaAlert.modal.title', '配额预警'),
        description: t(
          'quotaAlert.modal.desc',
          '当前账号配额已达到预警阈值，请尽快处理。'
        ),
        width: 'md',
        content: (
          <div className="quota-alert-modal-content">
            <div className="quota-alert-modal-row">
              <span>{t('quotaAlert.modal.platform', '平台')}</span>
              <strong>{platformLabel}</strong>
            </div>
            <div className="quota-alert-modal-row">
              <span>{t('quotaAlert.modal.account', '当前账号')}</span>
              <strong>{payload.current_email}</strong>
            </div>
            <div className="quota-alert-modal-row">
              <span>{t('quotaAlert.modal.threshold', '预警阈值')}</span>
              <strong>{payload.threshold_display || `${payload.threshold}%`}</strong>
            </div>
            <div className="quota-alert-modal-row">
              <span>{t('quotaAlert.modal.lowest', '当前最低')}</span>
              <strong>{payload.lowest_percentage}%</strong>
            </div>
            <div className="quota-alert-modal-row quota-alert-modal-row--stack">
              <span>
                {t('quotaAlert.modal.models', '触发模型')}
              </span>
              <strong>{lowQuotaItemsText}</strong>
            </div>
            <div className="quota-alert-modal-row">
              <span>{t('quotaAlert.modal.recommended', '建议切换')}</span>
              <strong>
                {payload.recommended_email || t('quotaAlert.modal.noRecommendation', '暂无可切换账号')}
              </strong>
            </div>
          </div>
        ),
        actions: [
          {
            id: 'quota-alert-later',
            label: t('quotaAlert.modal.later', '稍后处理'),
            variant: 'secondary',
          },
          {
            id: 'quota-alert-open-settings',
            label: t('quotaAlert.modal.openSettings', '调整预警设置'),
            variant: 'secondary',
            autoClose: false,
            onClick: () => {
              openQuickSettingsForPlatform();
            },
          },
          ...(hasRecommendation
            ? [{
                id: 'quota-alert-switch',
                label: t('quotaAlert.modal.switchNow', '快捷切号到 {{email}}', {
                  email: payload.recommended_email as string,
                }),
                variant: 'primary' as const,
                autoClose: false,
                onClick: async () => {
                  try {
                    const targetAccountId = payload.recommended_account_id as string;
                      await useCodexAccountStore.getState().switchAccount(targetAccountId);
                      setPage('codex');
                    closeModal();
                  } catch (error) {
                    showModal({
                      title: t('quotaAlert.modal.switchFailedTitle', '切号失败'),
                      description: t('quotaAlert.modal.switchFailedBody', '快捷切号失败：{{error}}', {
                        error: String(error),
                      }),
                      width: 'sm',
                      actions: [
                        {
                          id: 'quota-alert-switch-failed-ok',
                          label: t('common.confirm', '确定'),
                          variant: 'primary',
                        },
                      ],
                    });
                  }
                },
              }]
            : []),
        ],
      });
    }).then((fn) => {
      if (disposed) {
        fn();
        return;
      }
      unlisten = fn;
    });

    return () => {
      disposed = true;
      if (unlisten) {
        unlisten();
      }
    };
  }, [closeModal, openQuickSettingsForPlatform, showModal, t]);

  useEffect(() => {
    let unlisten: UnlistenFn | undefined;

    const handleWakeupResult = (payload: WakeupTaskResultPayload) => {
      if (!payload || typeof payload.taskId !== 'string') return;

      window.dispatchEvent(new CustomEvent('wakeup-task-result', { detail: payload }));
    };

    listen<WakeupTaskResultPayload>('wakeup://task-result', (event) => {
      handleWakeupResult(event.payload);
    }).then((fn) => {
      unlisten = fn;
    });

    return () => {
      if (unlisten) {
        unlisten();
      }
    };
  }, []);

  useEffect(() => {
    const handleUpdateRequest = (event: Event) => {
      const detail = (event as CustomEvent<{ source?: UpdateCheckSource }>).detail;
      // Automatic checks use the background flow and its local-preference gate.
      if (detail?.source !== 'manual') return;
      void runModalUpdateCheck('manual');
    };
    window.addEventListener('update-check-requested', handleUpdateRequest as EventListener);
    return () => {
      window.removeEventListener('update-check-requested', handleUpdateRequest as EventListener);
    };
  }, [runModalUpdateCheck]);

  useEffect(() => {
    let unlisten: UnlistenFn | undefined;

    listen<LinuxUpdateProgressPayload>('update://linux-progress', (event) => {
      setUpdateAction((prev) => linuxUpdateProgress(prev, event.payload));
    }, { target: 'main' }).then((fn) => {
      unlisten = fn;
    });

    return () => {
      if (unlisten) {
        unlisten();
      }
    };
  }, []);

  useEffect(() => subscribeTauriEvent('tray:refresh_quota', async () => {
    if (trayRefreshInFlightRef.current) return;
    trayRefreshInFlightRef.current = true;
    try {
      await invoke('refresh_current_codex_quota');
      await useCodexAccountStore.getState().fetchAccounts();
    } finally { trayRefreshInFlightRef.current = false; }
  }), []);
  useEffect(() => {
    let unlisten: UnlistenFn | undefined;
    const handlePayload = (payload: unknown) => {
      if (!payload || typeof payload !== 'object') return;
      const detail = payload as AppPathMissingDetail;
      if (detail.app === 'codex') {
        const retry = detail.retry;
        if (!retry || retry.kind === 'instance' || retry.kind === 'default'
          || retry.kind === 'switchAccount' || retry.kind === 'codexCommand') {
          recoverLegacyCodexPath(retry);
        }
        return;
      }
      if (detail.app !== 'codex_cli') return;
      const queue = appPathRequests.current;
      if (!detail.resume && queue.some((current) => current.app === detail.app
        && JSON.stringify(current.retry) === JSON.stringify(detail.retry))) return;
      queue.push(detail);
      if (queue.length === 1) setAppPathMissing(detail);
    };

    listen('app:path_missing', (event) => {
      handlePayload(event.payload);
    }).then((fn) => { unlisten = fn; });

    const handleWindowEvent = (event: Event) => {
      const custom = event as CustomEvent<AppPathMissingDetail>;
      if (isCliPathApp(custom.detail?.app) && custom.detail.resume) custom.preventDefault();
      handlePayload(custom.detail);
    };
    window.addEventListener('app-path-missing', handleWindowEvent as EventListener);

    return () => {
      if (unlisten) {
        unlisten();
      }
      window.removeEventListener('app-path-missing', handleWindowEvent as EventListener);
    };
  }, []);

  useEffect(() => {
    let active = true;
    if (!appPathMissing) {
      setAppPathDraft('');
      setAppLaunchCandidates([]);
      setAppPathDetecting(false);
      setAppPathActionError('');
      setAppPathScanError('');
      return () => {
        active = false;
      };
    }
    setAppPathDraft('');
    setAppPathActionError('');
    setAppPathScanError('');
    setAppLaunchCandidates([]);
    (async () => {
      try {
        const app = appPathMissing.app;
        const currentPath = isCliPathApp(app)
          ? await readCliLaunchPath(app)
          : await invoke<GeneralConfig>('get_general_config').then((config) =>
            isTraePlatformApp(app) ? getTraeAppPath(config, app) : config[app === 'antigravity'
              ? antigravityRecoveryApp === 'antigravity_legacy' ? 'antigravity_legacy_app_path' : 'antigravity_app_path'
              : app === 'minimaxcode' ? 'minimax_code_app_path' : `${app}_app_path` as const]);
        if (active) {
          const normalizedPath = currentPath || '';
          const shouldClearClaudeDefaultTarget =
            appPathMissing.app === 'claude' &&
            appPathMissing.retry?.kind === 'instance' &&
            isClaudeWindowsAppLaunchTarget(normalizedPath);
          setAppPathDraft(shouldClearClaudeDefaultTarget ? '' : normalizedPath);
        }
      } catch (error) {
        console.error('Failed to load app path config:', error);
      }
    })();
    return () => {
      active = false;
    };
  }, [appPathMissing, antigravityRecoveryApp]);

  const handlePickMissingAppPath = async () => {
    if (appPathSetting) return;
    try {
      const selected = await open({
        multiple: false,
        directory: false,
      });
      const path = Array.isArray(selected) ? selected[0] : selected;
      if (path) {
        setAppPathActionError('');
        setAppPathScanError('');
        setAppPathDraft(path);
        setAppLaunchCandidates([]);
      }
    } catch (error) {
      console.error('选择应用路径失败:', error);
    }
  };

  const closeMissingAppPath = () => {
    appPathMissing?.cancel?.();
    advanceAppPathRequest();
  };

  const handleSaveMissingAppPath = async () => {
    if (!appPathMissing || appPathSetting || appPathDetecting) return;
    const path = appPathDraft.trim();
    if (!path && appPathMissing.retry?.kind !== 'configure') return;
    setAppPathScanError('');
    if (
      appPathMissing.app === 'claude' &&
      appPathMissing.retry?.kind === 'instance' &&
      isClaudeWindowsAppLaunchTarget(path)
    ) {
      setAppPathActionError(
        t(
          'appPath.missing.claudeMultiInstanceRequiresExe',
          'Claude 应用多开需要真实 Claude.exe 路径；Microsoft Store 启动目标仅适用于默认桌面端。',
        ),
      );
      return;
    }
    setAppPathSetting(true);
    setAppPathActionError('');
    setAppPathScanError('');
    try {
      const app = appPathMissing.app;
      const retry = appPathMissing.retry;
      const notifySavedPath = async () => {
        if (!appPathMissing.acpRuntime) {
          window.dispatchEvent(new Event('config-updated'));
          return;
        }
        const ready = await checkAcpRuntime(appPathMissing.acpRuntime, true)
          .catch(() => { throw new Error(t('appPath.missing.checkFailed')); });
        if (!ready) throw new Error(t(`acpRuntime.${appPathMissing.acpRuntime}`));
        window.dispatchEvent(new CustomEvent('config-updated', { detail: { launchPathTarget: app } }));
      };
      const antigravityInstanceStartCommand =
        antigravityRecoveryTarget === 'antigravity'
          ? 'antigravity_legacy_start_instance'
          : 'start_instance';
      if (isCliPathApp(app)) {
        await saveCliLaunchPath(app, path);
        await appPathMissing.resume?.();
        await notifySavedPath();
        advanceAppPathRequest();
        return;
      }
      await invoke('set_app_path', { app: app === 'antigravity' ? antigravityRecoveryApp : app, path, validate: true });
      await notifySavedPath();
      if (retry?.kind === 'configure') {
        advanceAppPathRequest();
        return;
      }
      if (retry?.kind === 'switchAccount' && retry.accountId) {
        await useCodexAccountStore.getState().switchAccount(retry.accountId);
      } else {
        const instanceId = retry?.kind === 'instance' || retry?.kind === 'launchOnly'
          ? retry.instanceId ?? '__default__' : '__default__';
        const command = LAUNCH_ONLY_COMMANDS[app];
        const instanceCommand = INSTANCE_START_COMMANDS[app];
        if (command && (retry?.kind === 'launchOnly' || !instanceCommand)) {
          await invoke(command);
        } else if (isTraePlatformApp(app)) {
          await invoke(retry?.kind === 'launchOnly' ? 'trae_launch_current' : 'trae_start_instance', {
            platformId: app, instanceId,
          });
        } else if (instanceCommand) {
          await invoke(instanceCommand, { instanceId });
        } else if (app === 'antigravity') {
          if (retry?.kind === 'launchOnly') {
            await invoke('antigravity_launch_current', { runtimeTarget: antigravityRecoveryTarget });
          } else {
            await invoke(antigravityInstanceStartCommand, { instanceId });
          }
        }
      }
      advanceAppPathRequest();
      setAppPathSetting(false);
    } catch (error) {
      if (isCodexInstanceAccountConflict(error)) {
        advanceAppPathRequest();
        setAppPathSetting(false);
        return;
      }
      console.error('设置应用路径失败:', error);
      setAppPathActionError((readMissingLaunchPathApp(error) || /^CLI_PATH_NOT_FOUND:/.test(String(error).replace(/^Error: /, '')))
        ? t('appPath.missing.invalidPath', { app: appPathMissingAppName })
          : String(error));
      setAppPathSetting(false);
    } finally {
      setAppPathSetting(false);
    }
  };

  const handleResetMissingAppPath = async () => {
    if (!appPathMissing || appPathSetting || appPathDetecting) return;
    const scanApp = appPathMissing.app === 'antigravity' ? antigravityRecoveryApp : appPathMissing.app;

    if (isWindowsPlatform() && !isCliPathApp(scanApp)) {
      setAppPathDetecting(true);
      setAppPathActionError('');
      setAppPathScanError('');
      try {
        const candidates = await invoke<AppLaunchCandidate[]>('scan_app_launch_targets', {
          app: scanApp,
        });
        setAppLaunchCandidates(candidates);
        if (appPathMissing.app === 'claude' && appPathMissing.retry?.kind === 'instance') {
          const hasMultiInstanceCandidate = candidates.some(
            (candidate) => candidate.supports_multi_instance,
          );
          if (!hasMultiInstanceCandidate && candidates.length > 0) {
            setAppPathScanError(
              t(
                'appPath.missing.claudeMultiInstanceRequiresExe',
                'Claude 应用多开需要真实 Claude.exe 路径；Microsoft Store 启动目标仅适用于默认桌面端。',
              ),
            );
          }
        }
        if (candidates.length === 0) {
          const detected = await invoke<string | null>('detect_app_path', { app: scanApp, force: true });
          if (detected) {
            setAppPathDraft(detected.trim());
            return;
          }
          setAppPathScanError(
            t('appPath.missing.scanEmptyGeneric', { app: appPathMissingAppName }),
          );
        }
      } catch (error) {
        console.error('Scanning client launch targets failed:', error);
        setAppPathScanError(String(error));
      } finally {
        setAppPathDetecting(false);
      }
      return;
    }
    setAppPathDetecting(true);
    try {
      const detected = isCliPathApp(scanApp) ? await readCliLaunchPath(scanApp, true)
        : await invoke<string | null>('detect_app_path', { app: scanApp, force: true });
      setAppPathActionError('');
      setAppPathScanError('');
      if (detected) setAppPathDraft(detected.trim());
      else setAppPathScanError(t('appPath.missing.scanEmptyGeneric', { app: appPathMissingAppName }));
    } catch (error) {
      console.error('自动探测应用路径失败:', error);
    } finally {
      setAppPathDetecting(false);
    }
  };

  const handleSelectAppLaunchCandidate = (candidate: AppLaunchCandidate) => {
    if (
      appPathMissing?.app === 'claude' &&
      appPathMissing.retry?.kind === 'instance' &&
      !candidate.supports_multi_instance
    ) {
      return;
    }
    setAppPathActionError('');
    setAppPathScanError('');
    setAppPathDraft(candidate.target);
  };

  // 监听窗口关闭请求事件
  useEffect(() => {
    let unlisten: UnlistenFn | undefined;

    listen<boolean>('window:close_requested', ({ payload }) => {
      setCloseDialogTrayVisible(payload);
    }).then((fn) => { unlisten = fn; });

    return () => {
      if (unlisten) {
        unlisten();
      }
    };
  }, []);
  useEffect(() => subscribeTauriEvent<AccountSyncEventPayload>(ACCOUNTS_CHANGED_EVENT, ({ payload }) => {
    if (payload?.platformId === 'codex' && payload.reason === 'model-catalog-refresh') {
      void useCodexAccountStore.getState().fetchAccounts();
    }
  }), []);
  useEffect(() => {
    let unlisten: UnlistenFn | undefined;
    listen('external:provider-import', (event) => {
      console.info('[ExternalImport][App] 收到 Tauri 事件 external:provider-import');
      void handleExternalProviderImportRawPayload(event.payload);
    }).then((fn) => {
      unlisten = fn;
    });

    return () => {
      if (unlisten) {
        unlisten();
      }
    };
  }, [handleExternalProviderImportRawPayload]);

  useEffect(() => {
    let canceled = false;
    void invoke<unknown>('external_import_take_pending')
      .then((payload) => {
        if (canceled) return;
        if (!payload) {
          console.info('[ExternalImport][App] 启动时无待处理导入 payload');
          return;
        }
        console.info('[ExternalImport][App] 启动时读取到待处理导入 payload');
        void handleExternalProviderImportRawPayload(payload);
      })
      .catch((error) => {
        console.warn('[ExternalImport] 读取待处理导入请求失败:', error);
      });
    return () => {
      canceled = true;
    };
  }, [handleExternalProviderImportRawPayload]);

  // 窗口拖拽处理
  const handleDragStart = (event: ReactMouseEvent<HTMLDivElement>) => {
    if (event.button !== 0) {
      return;
    }
    void getCurrentWindow().startDragging().catch((error) => {
      console.warn('[Window] startDragging failed:', error);
    });
  };

  useEffect(() => {
    const handleRequestNavigate = (e: Event) => {
      const custom = e as CustomEvent<Page>;
      if (custom.detail) {
        setPage(custom.detail);
      }
    };
    window.addEventListener('app-request-navigate', handleRequestNavigate as EventListener);
    return () => {
      window.removeEventListener('app-request-navigate', handleRequestNavigate as EventListener);
    };
  }, []);
  const suspenseFallback = (
    <div className="loading-state">
      {t('common.loading', '加载中...')}
    </div>
  );

  const appPathMissingAppName = appPathMissing
    ? appPathMissing.app === 'antigravity' && antigravityRecoveryApp === 'antigravity'
      ? 'Antigravity IDE'
      : isCliPathApp(appPathMissing.app) ? CLI_PATH_LABELS[appPathMissing.app] : APP_PATH_LABELS[appPathMissing.app]
    : '';
  const appPathMissingPathLabel = t('appPath.missing.pathLabel', { app: appPathMissingAppName });
  const appPathMissingBusy = appPathSetting || appPathDetecting;
  const claudeMultiInstanceNeedsExe =
    appPathMissing?.app === 'claude' && appPathMissing.retry?.kind === 'instance';
  const shouldRenderUpdateNotification = showUpdateNotification
    || (updateRemindersEnabled && updateAction.state !== 'hidden');

  return (
    <div
      className={`app-container bigtools-shell${isWindowsPlatform() ? ' app-container-windows' : ''}${isLinux ? ' app-container-linux' : ''}`}
      data-rail-layout={railCollapsed ? 'original' : 'classic'}
    >
      <AppBackground />
      {/* 更新通知：活跃状态时保持挂载，关闭后继续保留当前更新状态 */}
      {shouldRenderUpdateNotification && (
        <div style={showUpdateNotification ? undefined : { display: 'none' }}>
        <Suspense fallback={null}>
          <UpdateNotification
            key={updateNotificationKey}
            updateInfo={updateNotificationInfo}
            visible={showUpdateNotification}
            checking={updateNotificationChecking}
            onRestartUpdate={handleApplyPendingUpdate}
            actionState={updateAction.state}
            actionVersion={updateAction.version}
            actionProgress={updateAction.progress}
            debPackagePath={updateAction.debPackagePath}
            actionRetryStatus={updateRetryStatus}
            actionError={updateDownloadError}
            actionErrorDetails={updateErrorDetails}
            skipError={updateSkipError}
            onPrimaryAction={handleUpdatePrimaryAction}
            onCancelUpdate={isLinuxManagedUpdate ? undefined : cancelUpdateDownload}
            onSkipUpdate={handleSkipUpdateVersion}
            onClose={closeUpdateNotification}
          />
        </Suspense>
        </div>
      )}
      {/* 版本跳跃通知（更新后首次启动） */}
      {versionJumpInfo && (
        <Suspense fallback={null}>
          {showVersionJumpNotification && (
            <VersionJumpNotification
              info={versionJumpInfo}
              onClose={() => {
                setShowVersionJumpNotification(false);
                setVersionJumpInfo(null);
              }}
            />
          )}
        </Suspense>
      )}
      <GlobalModal />
      <CodexSwitchProgressModal />
      <CodexCliDaemonNotice />
      <CodexWakeupConfirmation />
      <WakeupFailureAlert />
      <CodexInstanceLaunchProgressModal />
      <CodexPelicanHost />
      <WindowsOperationDialog />

      {/* 关闭确认对话框 */}
      {closeDialogTrayVisible !== null && (
        <Suspense fallback={null}>
          <CloseConfirmDialog trayVisible={closeDialogTrayVisible} onClose={() => setCloseDialogTrayVisible(null)} />
        </Suspense>
      )}

      {appPathMissing && (
        <div className="modal-overlay" style={{ zIndex: 10100 }}>
          <div className="modal app-path-missing-modal" onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <h2>
                {appPathMissing.retry?.kind === 'configure'
                  ? appPathMissingPathLabel
                  : t('appPath.missing.title')}
              </h2>
              <button
                className="modal-close"
                onClick={closeMissingAppPath}
                aria-label={t('common.close', '关闭')}
                disabled={appPathMissingBusy}
              >
                <X size={16} />
              </button>
            </div>

            <div className="modal-body qs-body">
              <div className="qs-section">
                {appPathMissing.acpRuntime && <AcpRuntimeHelp
                  key={appPathMissing.acpRuntime} platform={appPathMissing.acpRuntime}
                  reported inPathDialog onReady={() => {
                    if (!appPathSetting && appPathRequests.current[0] === appPathMissing) advanceAppPathRequest();
                  }} />}
                <p className="app-path-missing-desc">
                  {appPathMissing.invalidWorkbuddyPath
                    ? t('workbuddy.errors.nodeAppPath', { path: appPathMissing.invalidWorkbuddyPath })
                    : appPathMissing.retry?.kind === 'configure' ? t('appPath.missing.configureHint')
                    : isCliPathApp(appPathMissing.app) ? t('appPath.missing.cliHint', { app: appPathMissingAppName })
                    : t('appPath.missing.desc', { app: appPathMissingAppName })}
                </p>
                {appPathMissing.retry?.kind === 'launchOnly' && (
                  <p className="app-path-missing-hint">{t('appPath.missing.accountAlreadySwitched')}</p>
                )}
                {claudeMultiInstanceNeedsExe ? (
                  <p className="app-path-missing-hint">
                    {t(
                      'appPath.missing.claudeMultiInstanceRequiresExe',
                      'Claude 应用多开需要真实 Claude.exe 路径；Microsoft Store 启动目标仅适用于默认桌面端。',
                    )}
                  </p>
                ) : null}
              </div>

              <div className="qs-section">
                <div className="qs-section-header">
                  <FolderOpen size={15} />
                  <span>{appPathMissingPathLabel}</span>
                </div>
                <div className="qs-path-control">
                  <input
                    type="text"
                    className="qs-path-input"
                    aria-label={appPathMissingPathLabel}
                    autoFocus
                    value={appPathDraft}
                    placeholder={
                      appPathMissing.app === 'claude'
                        ? t(
                            'appPath.missing.claudeTargetPlaceholder',
                            'Claude.exe 路径或 shell:AppsFolder\\...',
                          )
                        : t('settings.general.codexAppPathPlaceholder', '默认路径')
                    }
                    onChange={(e) => {
                      setAppPathActionError('');
                      setAppPathScanError('');
                      setAppLaunchCandidates([]);
                      setAppPathDraft(e.target.value);
                    }}
                    disabled={appPathMissingBusy}
                  />
                  <div className="qs-path-actions">
                    <button
                      className="qs-btn"
                      onClick={handlePickMissingAppPath}
                      disabled={appPathMissingBusy}
                    >
                      {t('settings.general.codexPathSelect', '选择')}
                    </button>
                    <button
                      className="qs-btn"
                      onClick={handleResetMissingAppPath}
                      disabled={appPathMissingBusy}
                      title={
                        appPathDetecting
                          ? t('common.loading', '加载中...')
                          : isWindowsPlatform()
                            ? t('appPath.missing.scanApps', '检测运行中应用')
                            : (
                            appPathMissing.app === 'vscode'
                              ? t('settings.general.vscodePathReset', '重置默认')
                              : appPathMissing.app === 'windsurf'
                                ? t('settings.general.windsurfPathReset', '重置默认')
                                : appPathMissing.app === 'kiro'
                                  ? t('settings.general.kiroPathReset', '重置默认')
                                  : appPathMissing.app === 'cursor'
                                  ? t('settings.general.cursorPathReset', '重置默认')
                                    : appPathMissing.app === 'codebuddy'
                                      ? t('settings.general.codebuddyPathReset', '重置默认')
                                    : appPathMissing.app === 'codebuddy_cn'
                                      ? t('settings.general.codebuddyPathReset', '重置默认')
                                    : appPathMissing.app === 'qoder'
                                      ? t('settings.general.qoderPathReset', '重置默认')
                                    : appPathMissing.app === 'qoder_cn'
                                      ? t('settings.general.qoderCnPathReset', '重置默认')
                                    : isTraePlatformApp(appPathMissing.app)
                                      ? t('settings.general.traePathReset', '重置默认')
                                    : t('settings.general.codexPathReset', '重置默认')
                          )
                      }
                    >
                      {isWindowsPlatform() ? (
                        appPathDetecting
                          ? t('common.loading', '加载中...')
                          : t('appPath.missing.scanApps', '检测运行中应用')
                      ) : (
                        <RefreshCw size={12} className={appPathDetecting ? 'spin' : undefined} />
                      )}
                    </button>
                  </div>
                </div>
                {isWindowsPlatform() ? (
                  <>
                    {appLaunchCandidates.length > 0 ? (
                      <div className="app-path-candidate-list">
                        {appLaunchCandidates.map((candidate) => (
                          <button
                            key={`${candidate.target_type}:${candidate.target}`}
                            type="button"
                            className={`app-path-candidate-item${
                              appPathDraft.trim() === candidate.target ? ' selected' : ''
                            }`}
                            onClick={() => handleSelectAppLaunchCandidate(candidate)}
                            disabled={
                              appPathMissingBusy ||
                              (claudeMultiInstanceNeedsExe && !candidate.supports_multi_instance)
                            }
                          >
                            <div className="app-path-candidate-main">
                              <span>{candidate.label || appPathMissingAppName}</span>
                              <span className="app-path-candidate-badge">
                                {candidate.target_type === 'windows_app'
                                  ? t('appPath.missing.windowsApp', 'Microsoft Store')
                                  : 'EXE'}
                              </span>
                            </div>
                            <div className="app-path-candidate-target">{candidate.target}</div>
                            {!candidate.supports_multi_instance ? (
                              <div className="app-path-candidate-note">
                                {t(
                                  'appPath.missing.defaultOnly',
                                  '仅适用于默认桌面端；应用多开请选择真实 Claude.exe',
                                )}
                              </div>
                            ) : null}
                          </button>
                        ))}
                      </div>
                    ) : null}
                  </>
                ) : null}
                {appPathScanError || appPathActionError ? (
                  <p className="app-path-missing-error">
                    {appPathScanError || appPathActionError}
                  </p>
                ) : null}
              </div>
            </div>

            <div className="modal-footer">
              <button
                className="btn btn-secondary"
                onClick={closeMissingAppPath}
                disabled={appPathMissingBusy}
              >
                {t('common.cancel', '取消')}
              </button>
              <button
                className="btn btn-primary"
                onClick={handleSaveMissingAppPath}
                disabled={appPathMissingBusy || (!appPathDraft.trim() && appPathMissing.retry?.kind !== 'configure')}
              >
                {t(appPathMissing.retry?.kind === 'configure' ? 'common.save' : 'appPath.missing.saveAndRetry')}
              </button>
            </div>
          </div>
        </div>
      )}
      
      {isLinux ? <LinuxWindowTitlebar /> : (
        <div className="drag-region" data-tauri-drag-region onMouseDown={handleDragStart} />
      )}
      {manualCheckNotice && (
        <div role="status" className="bigtools-check-notice">
          {manualCheckNotice.status === 'failed'
            ? t('settings.about.checkFailed')
            : `${t('settings.about.upToDate')} v${manualCheckNotice.currentVersion ?? ''}`}
        </div>
      )}
      <aside className="bigtools-rail">
        <div className="bigtools-brand">
          <img src={brandIcon} alt=""/> <strong>big Tools</strong>
          <button type="button" className="bigtools-rail-toggle" onClick={toggleRail}
            aria-controls="bigtools-navigation" aria-expanded={!railCollapsed}
            aria-label={railToggleLabel} title={railToggleLabel}>
            {railCollapsed ? <PanelLeftOpen size={17} /> : <PanelLeftClose size={17} />}
          </button>
        </div>
        <nav id="bigtools-navigation" aria-label={t('nav.platforms', 'AI 服务')}>
          <ul className="bigtools-platforms">
            <li>
              <button className="bigtools-platform-entry" aria-label="Codex" aria-current={page === 'codex' ? 'page' : undefined}
                aria-expanded={codexSelected} aria-controls="bigtools-codex-children"
                onClick={() => setPage('codex')} title="Codex">
                <NavCodexIcon size={23}/><span>Codex</span>
                <ChevronRight className="bigtools-nav-chevron" size={13} aria-hidden="true" />
              </button>
              <ul id="bigtools-codex-children" className="bigtools-nav-children" aria-label="Codex" hidden={!codexSelected}>
                <li><button aria-label="Codex API 服务" aria-current={page === 'codex-api-service' ? 'page' : undefined}
                  onClick={() => setPage('codex-api-service')} title="Codex API 服务"><NavApiServiceIcon size={18}/><span>Codex API 服务</span></button></li>
              </ul>
            </li>
            <li>
              <button className="bigtools-platform-entry" aria-label="Antigravity" aria-current={isAntigravityPage(page) ? 'page' : undefined}
                onClick={() => setPage('overview')} title="Antigravity">
                <AntigravityIcon className="bigtools-nav-platform-icon" /><span>Antigravity</span>
              </button>
            </li>
          </ul>
        </nav>
        <p className="bigtools-rail-watermark">其他AI功能开发中。。</p>
        <div className="bigtools-actions">
          <button title="检查更新" onClick={() => updateAction.state === 'hidden' ? void runModalUpdateCheck('manual') : handleQuickUpdateActionClick()}>
            <NavUpdateIcon size={18}/><span>{updateAction.state === 'hidden' ? t('common.shared.externalImport.checkUpdate','检查更新') : `更新 ${updateAction.version ?? ''}`}</span>
          </button>
          <button title="设置" aria-current={page === 'settings' ? 'page' : undefined} onClick={() => setPage('settings')}><NavSettingsIcon size={18}/><span>{t('nav.settings','设置')}</span></button>
        </div>
      </aside>
      <div className="main-wrapper">
        {showShopBanner && (page === 'codex' || page === 'codex-api-service' || isAntigravityPage(page)) && <ShopBanner />}
        <Suspense fallback={suspenseFallback}>
            <Suspense fallback={page === 'codex' ? suspenseFallback : null}>
              <div
                className="app-page-keep-alive"
                hidden={page !== 'codex'}
                aria-hidden={page !== 'codex'}
              >
                <CodexAccountsPage active={page === 'codex'} />
                {page === 'codex' ? <BootReadyMarker /> : null}
              </div>
            </Suspense>
            <Suspense fallback={page === 'codex-api-service' ? suspenseFallback : null}>
              <div
                className="app-page-keep-alive"
                hidden={page !== 'codex-api-service'}
                aria-hidden={page !== 'codex-api-service'}
              >
                <CodexApiServicePage active={page === 'codex-api-service'} />
                {page === 'codex-api-service' ? <BootReadyMarker /> : null}
              </div>
            </Suspense>
          <VisibleBootPage when={page === 'overview'}><AccountsPage onNavigate={setPage} /></VisibleBootPage>
          <VisibleBootPage when={page === 'antigravity-usage'}><AntigravityTokenUsagePage onNavigate={setPage} /></VisibleBootPage>
          <VisibleBootPage when={page === 'instances'}><InstancesPage onNavigate={setPage} /></VisibleBootPage>
          <VisibleBootPage when={page === 'wakeup'}><WakeupTasksPage onNavigate={setPage} /></VisibleBootPage>
          <VisibleBootPage when={page === 'verification'}><WakeupVerificationPage onNavigate={setPage} /></VisibleBootPage>
          <VisibleBootPage when={page === 'proxy-management'}><ProxyManagementPage /></VisibleBootPage>
          <VisibleBootPage when={page === 'settings'}>
            <SettingsPage />
          </VisibleBootPage>
        </Suspense>
      </div>
    </div>
  );
}

function App() {
  const windowLabel = getCurrentWindow().label;
  const floating = windowLabel === 'floating-card' || windowLabel.startsWith('instance-floating-card-');
  return <>
    {floating ? <Suspense fallback={null}><FloatingCardWindow /></Suspense> : <MainApp />}
    <CodexPathRecoveryDialog />
  </>;
}

export default App;
