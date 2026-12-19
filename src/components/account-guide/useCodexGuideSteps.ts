import { useLayoutEffect, useRef, useState } from 'react';
import { pageForAccount, subscribeGuide, type AccountRef } from './model';

export interface CodexGuideStateProps {
  open: boolean;
  oauthSelected: boolean;
  accounts: readonly AccountRef[];
  items: readonly AccountRef[];
  pagination: { pageSize: number; currentPage: number; setCurrentPage: (page: number) => void };
  resumeId: string | null;
  end: (result: 'complete' | 'skipped') => void;
}

export type DemoStep = 2 | 3 | 4;

export function useCodexGuideSteps({ open, oauthSelected, accounts, items, pagination, resumeId, end }: CodexGuideStateProps) {
  const [demo, setDemo] = useState<DemoStep | null>(null);
  const [accountId, setAccountId] = useState(() =>
    resumeId && accounts.some(account => account.id === resumeId) ? resumeId : null);
  const wasOpen = useRef(open);
  const positioned = useRef<string | null>(null);

  useLayoutEffect(() => {
    if (demo) return;
    return subscribeGuide(event => {
      if (event.platform !== 'codex') return;
      if (event.action === 'added' && open) setAccountId(event.id);
      if (event.action === 'used' && event.id === accountId) end('complete');
    });
  }, [demo, open, accountId, end]);

  useLayoutEffect(() => {
    if (wasOpen.current && !open && !demo && !accountId) end('skipped');
    // Opening the real form from the sample card's page opts back into the live guide.
    if (!wasOpen.current && open && demo === 4) setDemo(null);
    wasOpen.current = open;
    if (demo || open || !accountId || positioned.current === accountId) return;
    const page = pageForAccount(items, accountId, pagination.pageSize);
    if (page === null) return;
    positioned.current = accountId;
    if (page !== pagination.currentPage) pagination.setCurrentPage(page);
  }, [open, demo, accountId, items, pagination, end]);

  const step = demo ?? (open ? oauthSelected ? 3 : 2 : accountId ? 4 : 1);
  function advance() {
    if (step === 4) end('complete');
    else setDemo(step === 1 ? 2 : step === 2 ? 3 : 4);
  }
  return { step, demo, accountId, advance };
}
