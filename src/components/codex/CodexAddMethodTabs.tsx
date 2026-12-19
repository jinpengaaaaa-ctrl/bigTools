import { Database, FileText, Globe, KeyRound, Monitor } from 'lucide-react';
import { useTranslation } from 'react-i18next';

const methods = [
  ['tempLogin', Monitor, 'codex.tempLogin.tab'],
  ['oauth', Globe, 'common.shared.addModal.oauth'],
  ['token', FileText, 'common.shared.addModal.token'],
  ['apikey', KeyRound, 'codex.addModal.token'],
  ['import', Database, 'accounts.tabs.import'],
] as const;
type Method = typeof methods[number][0];

interface Props {
  active: string;
  officialUsage: boolean;
  onSelect: (method: Method) => void;
  isDisabled: (method: Method) => boolean;
}

export function CodexAddMethodTabs({ active, officialUsage, onSelect, isDisabled }: Props) {
  const { t } = useTranslation();
  return <div data-guide-methods className="modal-tabs">
    {methods.map(([method, Icon, label]) => <button key={method} type="button"
      className={`modal-tab ${active === method ? 'active' : ''}`}
      data-guide-oauth={method === 'oauth' || undefined}
      disabled={isDisabled(method)} onClick={() => onSelect(method)}>
      <Icon size={14} />
      <span className="modal-tab-label">{t(method === 'apikey' && officialUsage ? 'codex.openaiUsage.callKey' : label)}</span>
    </button>)}
  </div>;
}
