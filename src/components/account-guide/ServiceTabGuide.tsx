import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { GuideBubble } from './GuideBubble';
import type { GuidePlatform } from './model';
import { useServiceGuide } from './useServiceGuide';

interface ServiceStep<Tab extends string> {
  tab: Tab;
  control: string;
  titleKey: string;
  hintKey: string;
}

interface Props<Tab extends string> {
  service: GuidePlatform;
  active: boolean;
  tab: Tab;
  onTabChange: (tab: Tab) => void;
  steps: readonly [ServiceStep<Tab>, ...ServiceStep<Tab>[]];
}

/** Each service declares its own tabs and controls and passes its ID to the header's guidePlatform. */
export function ServiceTabGuide<Tab extends string>(props: Props<Tab>) {
  const { session, end } = useServiceGuide(props.service, props.active);
  return session && <TabWalkthrough key={session.sequence} {...props} end={end} />;
}

function TabWalkthrough<Tab extends string>({ tab, service, steps, onTabChange, end }: Props<Tab> & {
  end: (result: 'complete' | 'skipped') => void;
}) {
  const { t } = useTranslation();
  const [index, setIndex] = useState(0);
  const step = steps[index];
  const root = `[data-guide-page="${service}"]`;
  const onStepTab = tab === step.tab;
  const tabButton = `${root} [data-guide-tab="${step.tab}"]`;
  const last = index === steps.length - 1;
  function move(next: number) {
    setIndex(next);
    onTabChange(steps[next].tab);
  }
  function advance() {
    if (!onStepTab) onTabChange(step.tab);
    else if (last) end('complete');
    else move(index + 1);
  }
  return <GuideBubble step={index + 1} total={steps.length} title={t(step.titleKey)} description={t(step.hintKey)}
    target={onStepTab ? `${root} [data-guide-control="${step.control}"]` : tabButton}
    fallback={tabButton} onCancel={() => end('skipped')}>
    {index > 0 && <button type="button" className="btn btn-secondary btn-sm" onClick={() => move(index - 1)}>
      {t('common.back')}
    </button>}
    <button type="button" className="btn btn-primary btn-sm" onClick={advance}>
      {t(!onStepTab ? 'accountGuide.showAction' : last ? 'accountGuide.finish' : 'accountGuide.next')}
    </button>
  </GuideBubble>;
}
