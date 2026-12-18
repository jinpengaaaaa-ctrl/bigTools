import { NavProxyIcon, TabInstancesIcon, TabOverviewIcon, TabProvidersIcon, TabQuotaHistoryIcon, TabSessionsIcon, TabTopLayoutIcon, TabWakeupIcon } from '../icons/BigToolsIcons';
import type { ReactNode } from 'react';
import type { TFunction } from 'i18next';
import type { CodexTab } from '../CodexOverviewTabsHeader';

export interface CodexRegisteredPage { id: CodexTab; label: string; icon: ReactNode }
/** Header, More, layout and render guard consume this one live page registry. */
export function codexPageRegistry(t: TFunction): CodexRegisteredPage[] {
  return [
    { id: 'overview', label: t('overview.title'), icon: <TabOverviewIcon className="tab-icon" /> },
    { id: 'providers', label: t('codex.modelProviders.tab'), icon: <TabProvidersIcon className="tab-icon" /> },
    { id: 'wakeup', label: t('codex.wakeup.tab'), icon: <TabWakeupIcon className="tab-icon" /> },
    { id: 'instances', label: t('instances.title'), icon: <TabInstancesIcon className="tab-icon" /> },
    { id: 'sessions', label: t('codex.sessionManager.title'), icon: <TabSessionsIcon className="tab-icon" /> },
    { id: 'proxy', label: t('codex.proxy.management'), icon: <NavProxyIcon className="tab-icon" /> },
    { id: 'top-layout', label: t('codex.more.topLayoutTitle'), icon: <TabTopLayoutIcon className="tab-icon" /> },
    { id: 'quota-history', label: t('codex.quotaHistory.title'), icon: <TabQuotaHistoryIcon className="tab-icon" /> },
  ];
}
