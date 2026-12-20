import { useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { Pencil, Undo2, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { useEscCloseTopmost } from '../../hooks/useEscClose';
import { useModalFocusTrap } from '../../hooks/useModalFocusTrap';
import { ModalErrorMessage } from '../ModalErrorMessage';
import { annotateProvider, launchProvider, providerError, recycleProvider, type ProviderCard, type ProviderCatalog } from '../../services/antigravityProviderService';

export type ProviderDialogMode = 'details' | 'note' | 'recycle';
type Props = {
  card: ProviderCard; mode: ProviderDialogMode; active: boolean; busy: boolean;
  mask: (text: string) => string; formatDate: (at: number) => string;
  onAction: (action: () => Promise<ProviderCatalog>) => Promise<void>;
  onEdit: () => void; onClose: () => void; onMessage: (text: string) => void;
};

export function AntigravityProviderDialog({ card, mode, active, busy, mask, formatDate, onAction, onClose, onEdit, onMessage }: Props) {
  const { t } = useTranslation();
  const title = useId();
  const dialog = useRef<HTMLFormElement>(null);
  const [note, setNote] = useState(card.note ?? '');
  const [error, setError] = useState('');
  useModalFocusTrap(dialog, true);
  useEscCloseTopmost(true, () => { if (!busy) onClose(); }, dialog);
  const name = mask(card.name);
  const restoreFirst = mode === 'recycle' && active;
  const restore = async () => {
    await onAction(() => launchProvider(card.id, false));
    onMessage(t('agProvider.restored'));
  };
  const submit = async () => {
    if (busy) return;
    setError('');
    try {
      if (restoreFirst) { await restore(); return; }
      if (mode === 'recycle') await onAction(() => recycleProvider(card.id));
      if (mode === 'note') await onAction(() => annotateProvider(card.id, { note: note.trim() }));
      onClose();
    } catch (cause) { setError(providerError(t, cause)); }
  };
  const info = [
    [t('agProvider.url'), mask(card.baseUrl)],
    [t('agProvider.protocol'), card.protocol === 'genai' ? t('agProvider.genai') : 'OpenAI Chat Completions'],
    [t('agProvider.defaultModel'), card.model || t('agProvider.autoModels')],
    ...(card.models.length ? [[t('agProvider.models'), card.models.join(' · ')]] : []),
    ...(card.refresh ? [[t('agProvider.refresh'), t('agProvider.checkedModels', { count: card.refresh.count, time: formatDate(card.refresh.at) })]] : []),
    ...(card.website ? [[t('agProvider.website'), mask(card.website)]] : []),
    ...(card.note ? [[t('agProvider.note'), mask(card.note)]] : []),
  ];
  return createPortal(<div className="modal-overlay">
    <form ref={dialog} className="modal ag-surface ag-provider-card-dialog" role="dialog" aria-modal="true" aria-labelledby={title}
      tabIndex={-1} onSubmit={e => { e.preventDefault(); void submit(); }}>
      <div className="modal-header"><h2 id={title}>{mode === 'details' ? t('agProvider.details') : mode === 'note' ? t('agProvider.providerNote') : t('common.recycleBin.move')}</h2>
        <button type="button" className="modal-close" aria-label={t('common.close')} disabled={busy} onClick={onClose}><X size={18} /></button>
      </div>
      <div className="modal-body">
        <strong className="ag-provider-dialog-name">{name}</strong>
        {mode === 'details' && <dl className="ag-provider-info">{info.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}</dl>}
        {mode === 'note' && <label className="ag-provider-note-field">{t('agProvider.note')}
          <input autoFocus type="text" maxLength={500} value={note} onChange={e => setNote(e.target.value)} disabled={busy} />
        </label>}
        {mode === 'recycle' && <p>{t(restoreFirst ? 'agProvider.errors.AG_PROVIDER_IN_USE' : 'agProvider.recycleConfirm')}</p>}
        <ModalErrorMessage message={error} />
      </div>
      <div className="modal-footer">
        {mode === 'details' && <>
          {active && <button type="button" className="btn btn-secondary" disabled={busy}
            onClick={async () => { try { setError(''); await restore(); onClose(); } catch (cause) { setError(providerError(t, cause)); } }}>
            <Undo2 size={15} />{t('agProvider.restore')}</button>}
          <button type="button" className="btn btn-primary" disabled={busy} onClick={() => { onClose(); onEdit(); }}><Pencil size={15} />{t('agProvider.edit')}</button>
        </>}
        {mode !== 'details' && <>
          <button type="button" className="btn btn-secondary" disabled={busy} onClick={onClose}>{t('common.cancel')}</button>
          <button type="submit" className={`btn ${mode === 'recycle' && !restoreFirst ? 'btn-danger' : 'btn-primary'}`} disabled={busy}>
            {t(restoreFirst ? 'agProvider.restore' : mode === 'note' ? 'common.save' : 'common.recycleBin.move')}</button>
        </>}
      </div>
    </form>
  </div>, document.body);
}
