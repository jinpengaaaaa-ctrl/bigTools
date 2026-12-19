import { useLayoutEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionHelpIcon } from '../icons/BigToolsIcons';
import { GuideBubble } from './GuideBubble';
import { pageForAccount, replayGuide, subscribeGuide, type AccountRef, type GuidePlatform } from './model';
import { useServiceGuide } from './useServiceGuide';

interface Props {
  active: boolean;
  ready: boolean;
  accounts: readonly AccountRef[];
  items: readonly AccountRef[];
  pagination: { pageSize: number; currentPage: number; setCurrentPage: (page: number) => void };
  open: boolean;
  oauthSelected: boolean;
  browserSelected: boolean;
  proxyEnabled: boolean;
}

export function EmptyGuide({ platform }: { platform: GuidePlatform }) {
  const { t } = useTranslation();
  return <button type="button" className="btn btn-secondary account-guide-replay" onClick={() => replayGuide(platform)}>
    <ActionHelpIcon size={15} />{t('accountGuide.title')}
  </button>;
}

export function AccountGuide(props: Props) {
  const { t } = useTranslation();
  const { session, end } = useServiceGuide('codex', props.active, props.ready);
  return <>
    <button type="button" className="btn btn-secondary icon-only account-guide-help"
      aria-label={t('accountGuide.title')} title={t('accountGuide.title')} onClick={() => replayGuide('codex')}>
      <ActionHelpIcon size={15} />
    </button>
    {session && <CodexWalkthrough key={session.sequence} {...props}
      resumeId={session.resumeAccountId} end={end} />}
  </>;
}

type WalkthroughProps = Props & { resumeId: string | null; end: (result: 'complete' | 'skipped') => void };

function CodexWalkthrough({ accounts, items, pagination, open, oauthSelected, browserSelected, proxyEnabled, resumeId, end }: WalkthroughProps) {
  const { t } = useTranslation();
  const [launch, setLaunch] = useState<{ id: string | null } | null>(() =>
    resumeId && accounts.some(account => account.id === resumeId) ? { id: resumeId } : null);
  const wasOpen = useRef(open);
  const positioned = useRef<string | null>(null);
  useLayoutEffect(() => subscribeGuide(event => {
    if (event.platform !== 'codex') return;
    if (event.action === 'added' && open) setLaunch({ id: event.id });
    if (event.action === 'used' && launch && (!launch.id || launch.id === event.id)) end('complete');
  }), [open, launch, end]);

  useLayoutEffect(() => {
    if (wasOpen.current && !open && !launch) end('skipped');
    wasOpen.current = open;
    if (open || !launch?.id || positioned.current === launch.id) return;
    const page = pageForAccount(items, launch.id, pagination.pageSize);
    if (page === null) return;
    positioned.current = launch.id;
    if (page !== pagination.currentPage) pagination.setCurrentPage(page);
  }, [open, launch, items, pagination, end]);

  const header = '[data-guide-help="codex"]';
  const oauthTab = '.codex-add-modal [data-guide-oauth]';
  let target = '.codex-accounts-page [data-guide-add]';
  let fallback = header;
  let step = 1;
  let title = t('common.shared.addAccount');
  let description = t('accountGuide.addHint');
  let missingDescription: string | undefined;
  if (launch && !open) {
    step = 4;
    title = t('instances.actions.start');
    description = t('accountGuide.codexLaunchHint');
    missingDescription = t('accountGuide.hidden');
    target = launch.id ? `.codex-accounts-page [data-guide-use="${CSS.escape(launch.id)}"]`
      : '.codex-accounts-page [data-guide-use]:not(:disabled)';
  } else if (open && oauthSelected) {
    step = 3;
    title = t(!browserSelected ? 'common.shared.oauth.browserAuth' :
      proxyEnabled ? 'codex.oauthProxy.openWindow' : 'common.shared.oauth.openBrowser');
    target = browserSelected
      ? '.codex-add-modal [data-guide-browser-actions] .authorization-browser-submit, .codex-add-modal [data-guide-browser-window]'
      : '.codex-add-modal [data-guide-browser-method]';
    fallback = oauthTab;
    description = t(proxyEnabled ? 'accountGuide.codexProxyHint' : 'accountGuide.codexBrowserHint');
    missingDescription = t('accountGuide.codexBrowserPending');
  } else if (open) {
    step = 2;
    title = t('common.shared.addModal.oauth');
    target = oauthTab;
    fallback = '.codex-add-modal .modal-header h2';
    description = t('accountGuide.codexOAuthHint');
  }
  return <GuideBubble target={target} fallback={fallback} step={step} total={4} title={title}
    description={description} missingDescription={missingDescription} onCancel={() => end('skipped')}>
    {step === 1 && accounts.length > 0 && <button type="button" className="btn btn-secondary btn-sm"
      onClick={() => setLaunch({ id: null })}>{t('accountGuide.showAction')}</button>}
    {step === 4 && <button type="button" className="btn btn-primary btn-sm" onClick={() => end('complete')}>
      {t('accountGuide.finish')}
    </button>}
  </GuideBubble>;
}
