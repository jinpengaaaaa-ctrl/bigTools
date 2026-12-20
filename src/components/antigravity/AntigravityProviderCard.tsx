import { useEffect, useState } from 'react';
import { createPortal } from 'react-dom';
import { Cpu, Globe, ServerCog } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { AccountLastUsed } from '../AccountLastUsed';
import { AccountCard, useModernAccounts } from '../platform/AccountAppearance';
import { TagEditModal } from '../TagEditModal';
import { AntigravityCardActions } from './AntigravityCardActions';
import { AntigravityProviderDialog, type ProviderDialogMode } from './AntigravityProviderDialog';
import { annotateProvider, launchProvider, providerError, refreshProvider, saveProvider, type ProviderCard, type ProviderCatalog } from '../../services/antigravityProviderService';

interface Props {
  card: ProviderCard;
  active: boolean;
  pending: boolean;
  busyId: string | null;
  mask: (value: string) => string;
  formatDate: (time: number) => string;
  availableTags: string[];
  onEdit: () => void;
  onExport: () => void;
  onMessage: (text: string, error?: boolean) => void;
  onAction: (action: () => Promise<ProviderCatalog>) => Promise<void>;
}

export function AntigravityProviderCard({ card, active, pending, busyId, mask, formatDate, availableTags, onEdit, onExport, onMessage, onAction }: Props) {
  const { t } = useTranslation();
  const modern = useModernAccounts();
  const [dialog, setDialog] = useState<ProviderDialogMode | 'tags' | null>(null);
  const [action, setAction] = useState<'refresh' | 'launch' | null>(null);
  const [result, setResult] = useState<'success' | 'error'>();
  useEffect(() => {
    if (!result) return;
    const timer = window.setTimeout(() => setResult(undefined), 2200);
    return () => window.clearTimeout(timer);
  }, [result]);
  const name = mask(card.name);
  const address = mask(card.baseUrl);
  const modelLabel = card.model || t('agProvider.autoModels');
  const tags = card.tags ?? [];
  const busy = busyId !== null;
  const lastUsed = <AccountLastUsed accountId={card.id} lastSwitchedAt={card.lastSwitchedAt} refreshAt={card.refresh?.at}
    createdAt={card.createdAt} formatDate={formatDate} />;
  const execute = async (which: 'launch' | 'refresh') => {
    setAction(which);
    if (which === 'refresh') setResult(undefined);
    try {
      if (which === 'launch') {
        await onAction(() => launchProvider(card.id, true));
        onMessage(t('agProvider.started', { name }));
      } else {
        let count = 0;
        await onAction(async () => {
          const next = await refreshProvider(card.id);
          count = next.cards.find(row => row.id === card.id)?.refresh?.count ?? 0;
          return next;
        });
        setResult('success');
        onMessage(t('agProvider.refreshed', { count }));
      }
    } catch (cause) {
      if (which === 'refresh') setResult('error');
      onMessage(providerError(t, cause), true);
    } finally { setAction(null); }
  };
  return (<>
    <AccountCard className={`account-card ag-provider-card${active ? ' current' : ''}`}>
      <div className="card-top">
        <ServerCog size={18} className="ag-provider-icon" />
        <span className="account-email" title={name}>{name}</span>
        {active && <span className={pending ? 'status-pill warning' : 'current-tag'}>
          {t(pending ? 'agProvider.pending' : 'agProvider.configured')}
        </span>}
        <span className="ag-provider-badge">API</span>
      </div>
      {modern && <div className="account-sub-line antigravity-account-meta-inline">{lastUsed}</div>}
      {card.note && <div className="card-notes"><span className="notes-text" title={mask(card.note)}>{mask(card.note)}</span></div>}
      <div className="ag-provider-endpoint"><Globe size={15} /><span title={address}>{address}</span></div>
      <div className="ag-provider-model">
        <div><Cpu size={15} />{card.protocol === 'genai' ? 'Gemini · GenAI' : 'OpenAI · Chat Completions'}</div>
        {card.models.length > 1 ? (
          <select aria-label={t('agProvider.defaultModel')} value={card.model} disabled={busy}
            onChange={e => {
              const model = e.target.value;
              void onAction(() => saveProvider(card.id, { ...card, model })).catch(cause => onMessage(providerError(t, cause), true));
            }}>
            {card.models.map(id => <option key={id} value={id}>{id}</option>)}
          </select>
        ) : <strong title={modelLabel}>{modelLabel}</strong>}
      </div>
      {!!tags.length && <div className="card-tags">
        {tags.slice(0, 2).map(tag => <span className="tag-pill" key={tag} title={tag}>{tag}</span>)}
        {tags.length > 2 && <span className="tag-pill more" title={tags.slice(2).join(', ')}>+{tags.length - 2}</span>}
      </div>}
      <div className="card-footer antigravity-card-footer">
        {!modern && lastUsed}
        <AntigravityCardActions current={active} hasNote={!!card.note} disabled={busy} launchTitle={t('agProvider.launch')}
          noteTitle={t('agProvider.providerNote')} refreshTitle={t('agProvider.refresh')}
          launching={action === 'launch'} refreshing={action === 'refresh'} refreshResult={result}
          onDetails={() => setDialog('details')} onTags={() => setDialog('tags')} onNote={() => setDialog('note')}
          onLaunch={() => void execute('launch')} onRefresh={() => void execute('refresh')} onExport={onExport} onRecycle={() => setDialog('recycle')} />
      </div>
    </AccountCard>
    {dialog === 'tags' ? createPortal(<TagEditModal isOpen initialTags={tags} resetKey={card.id} availableTags={availableTags}
      allowGlobalActions={false} onClose={() => setDialog(null)} onSave={async values => {
        try { await onAction(() => annotateProvider(card.id, { tags: values })); }
        catch (cause) { throw new Error(providerError(t, cause)); }
      }} />, document.body) : dialog && <AntigravityProviderDialog mode={dialog} card={card} mask={mask} formatDate={formatDate} active={active} busy={busy}
      onEdit={onEdit} onAction={onAction} onClose={() => setDialog(null)} onMessage={onMessage} />}
  </>);
}
