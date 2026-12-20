import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { GuideBubble } from '../account-guide/GuideBubble';
import { useServiceGuide } from '../account-guide/useServiceGuide';

export function AntigravityGuide({ ready }: { ready: boolean }) {
  const { session, end } = useServiceGuide('antigravity', true, ready);
  return session ? <Steps key={session.sequence} end={end} /> : null;
}

function Steps({ end }: { end: (result: 'skipped' | 'complete') => void }) {
  const { t } = useTranslation();
  const [step, setStep] = useState(0);
  const steps = [
    ['.antigravity-overview [data-guide-add]', t('common.shared.addAccount'), t('antigravityGuide.add')],
    ['[data-antigravity-tab="antigravity-usage"]', t('antigravityTokenUsage.tab'), t('antigravityGuide.usage')],
    ['[data-antigravity-tab="instances"]', t('instances.title'), t('antigravityGuide.instances')],
    ['[data-antigravity-tab="wakeup"]', t('wakeup.title'), t('antigravityGuide.wakeup')],
  ];
  const [target, title, description] = steps[step];
  return <GuideBubble target={target} fallback='[data-guide-help="antigravity"]'
    step={step + 1} total={steps.length} title={title} description={description} onCancel={() => end('skipped')}>
    <button className="btn btn-primary btn-sm" onClick={() => step === steps.length - 1 ? end('complete') : setStep(step + 1)}>
      {t(step === steps.length - 1 ? 'accountGuide.finish' : 'accountGuide.next')}
    </button>
  </GuideBubble>;
}
