import { useEffect, type ReactNode } from 'react';
import {
  PlatformOverviewTabsHeader,
  PlatformOverviewTab,
} from './platform/PlatformOverviewTabsHeader';
import { CODEX_SUITE_ENSURE_MOUNTED_EVENT } from '../utils/codexAddAccountRequest';

export type CodexTab = PlatformOverviewTab;

interface CodexOverviewTabsHeaderProps {
  pageRegistry?: { id: CodexTab; label: string; icon: ReactNode }[];
  active: CodexTab;
  onTabChange?: (tab: CodexTab) => void;
  tabs?: CodexTab[];
  visibleTabCount: number;
  onVisibleTabCountChange: (count: number) => void;
}

export function CodexOverviewTabsHeader({
  active,
  onTabChange,
  tabs,
  visibleTabCount,
  onVisibleTabCountChange,
  pageRegistry,
}: CodexOverviewTabsHeaderProps) {
  useEffect(() => {
    if (!onTabChange) return;
    const showSharedAccountModal = () => onTabChange('overview');
    window.addEventListener(CODEX_SUITE_ENSURE_MOUNTED_EVENT, showSharedAccountModal);
    return () => {
      window.removeEventListener(CODEX_SUITE_ENSURE_MOUNTED_EVENT, showSharedAccountModal);
    };
  }, [onTabChange]);

  return (
    <PlatformOverviewTabsHeader
      pageRegistry={pageRegistry}
      platform="codex"
      guidePlatform="codex"
      onPrepareGuide={() => onTabChange?.('overview')}
      active={active}
      onTabChange={onTabChange}
      tabs={tabs}
      visibleTabCount={visibleTabCount}
      onVisibleTabCountChange={onVisibleTabCountChange}
    />
  );
}
