import { useLayoutEffect } from 'react';
import { createPortal } from 'react-dom';
import { useTranslation } from 'react-i18next';
import { ActionHelpIcon } from '../icons/BigToolsIcons';
import { CodexGuidePreviewDialog, CodexGuideSample } from './CodexGuidePreview';
import { GuideBubble } from './GuideBubble';
import { replayGuide, type GuidePlatform } from './model';
import { useCodexGuideSteps, type CodexGuideStateProps } from './useCodexGuideSteps';
import { useServiceGuide } from './useServiceGuide';

interface Props extends Omit<CodexGuideStateProps, 'resumeId' | 'end'> {
  active: boolean;
  ready: boolean;
  browserSelected: boolean;
  proxyEnabled: boolean;
  sampleGrid: HTMLDivElement | null;
  onSampleVisible: (visible: boolean) => void;
}

export function EmptyGuide({ platform }: { platform: GuidePlatform }) {
  const { t } = useTranslation();
  return <button type="button" className="btn btn-secondary account-guide-replay" onClick={() => replayGuide(platform)}>
    <ActionHelpIcon size={15} />{t('accountGuide.title')}
  </button>;
}

export function CodexGuideHelpButton() {
  const { t } = useTranslation();
  return <button type="button" className="btn btn-secondary icon-only account-guide-help"
      aria-label={t('accountGuide.title')} title={t('accountGuide.title')} onClick={() => replayGuide('codex')}>
      <ActionHelpIcon size={15} />
    </button>;
}

export function AccountGuide(props: Props) {
  const { session, end } = useServiceGuide('codex', props.active, props.ready);
  return session && <CodexWalkthrough key={session.sequence} {...props} resumeId={session.resumeAccountId} end={end} />;
}

function CodexWalkthrough(props: Props & Pick<CodexGuideStateProps, 'resumeId' | 'end'>) {
  const { t } = useTranslation();
  const { browserSelected, proxyEnabled, end, sampleGrid, onSampleVisible } = props;
  const { step, demo, accountId, advance } = useCodexGuideSteps(props);
  useLayoutEffect(() => {
    if (demo !== 4) return;
    onSampleVisible(true);
    return () => onSampleVisible(false);
  }, [demo, onSampleVisible]);
  const header = '[data-guide-help="codex"]';
  const form = demo ? '.codex-guide-preview' : '.codex-add-modal';
  const oauthTab = `${form} [data-guide-oauth]`;
  let target = '.codex-accounts-page [data-guide-add]';
  let fallback = header;
  let title = t('common.shared.addAccount');
  let description = t('accountGuide.codexIntroHint');
  let missingDescription: string | undefined;
  if (step === 4) {
    title = t('instances.actions.start');
    description = t(demo ? 'accountGuide.sampleLaunchHint' : 'accountGuide.codexLaunchHint');
    if (accountId && !demo) {
      target = `.codex-accounts-page [data-guide-use="${CSS.escape(accountId)}"]`;
      missingDescription = t('accountGuide.hidden');
    } else {
      target = '[data-guide-sample-launch]';
      fallback = '.codex-guide-sample';
    }
  } else if (step === 3) {
    title = t(!demo && !browserSelected ? 'common.shared.oauth.browserAuth' :
      !demo && proxyEnabled ? 'codex.oauthProxy.openWindow' : 'common.shared.oauth.openBrowser');
    target = demo || browserSelected
      ? `${form} [data-guide-browser-actions] .authorization-browser-submit, ${form} [data-guide-browser-window]`
      : `${form} [data-guide-browser-method]`;
    fallback = oauthTab;
    description = t(demo ? 'accountGuide.demoBrowserHint' : proxyEnabled ? 'accountGuide.codexProxyHint' : 'accountGuide.codexBrowserHint');
    if (!demo) missingDescription = t('accountGuide.codexBrowserPending');
  } else if (step === 2) {
    title = t('common.shared.addModal.oauth');
    target = oauthTab;
    fallback = `${form} .modal-header h2`;
    description = t('accountGuide.codexOAuthHint');
  }
  const cancel = () => end('skipped');
  const inDialog = demo === 2 || demo === 3;
  const bubble = <GuideBubble target={target} fallback={fallback} step={step} total={4} title={title}
    description={description} missingDescription={missingDescription} onCancel={cancel} insideDialog={inDialog}
    beside={demo === 4 ? '.codex-guide-sample' : undefined}>
    <button type="button" className="btn btn-primary btn-sm" onClick={advance}>
      {t(step === 4 ? 'accountGuide.finish' : 'accountGuide.next')}
    </button>
  </GuideBubble>;
  if (inDialog) return <CodexGuidePreviewDialog step={demo} onAdvance={advance} onCancel={cancel}>
    {bubble}
  </CodexGuidePreviewDialog>;
  const sample = demo === 4 && <CodexGuideSample onUse={advance} />;
  return <>{sample && (sampleGrid ? createPortal(sample, sampleGrid) :
    <div className="codex-accounts-grid codex-guide-samples">{sample}</div>)}{bubble}</>;
}
