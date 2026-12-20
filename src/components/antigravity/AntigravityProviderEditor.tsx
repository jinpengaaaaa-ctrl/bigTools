import { useEffect, useId, useRef, useState, type FormEvent } from 'react';
import { createPortal } from 'react-dom';
import { Check, CirclePlus, Download, Eye, EyeOff, LoaderCircle, ServerCog, SlidersHorizontal, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { useEscCloseTopmost } from '../../hooks/useEscClose';
import { useModalFocusTrap } from '../../hooks/useModalFocusTrap';
import { CODEX_API_PROVIDER_PRESETS } from '../../utils/codexProviderPresets';
import { providerModelRows } from '../../utils/antigravityProviderModelList';
import {
  fetchProviderModels, providerError, type GatewayProtocol, type ProviderCard, type ProviderProfile,
} from '../../services/antigravityProviderService';

const presets = [
  { id: 'google_gemini', name: 'Google Gemini', baseUrl: 'https://generativelanguage.googleapis.com', protocol: 'genai' as const, models: [] as string[] },
  ...CODEX_API_PROVIDER_PRESETS.filter(({ id }) => ['openai_official', 'deepseek', 'openrouter'].includes(id))
    .map(item => ({ id: item.id, name: item.name, baseUrl: item.baseUrls[0].replace(/\/v1\/?$/, ''), protocol: 'openai' as const,
      models: item.modelCatalog ?? [] })),
];

// Antigravity infers the context window only for model IDs in these families.
const needsContext = (id: string) => !/gemini|gpt|claude/i.test(id);
const endpointRoot = (url: string) => url.trim().replace(/\/+$/, '').replace(/\/v1(?:beta)?$/, '');

interface Props {
  card?: ProviderCard;
  onClose: () => void;
  onSave: (profile: ProviderProfile, apiKey: string) => Promise<void>;
}

export function AntigravityProviderEditor({ card, onClose, onSave }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const dialog = useRef<HTMLFormElement>(null);
  const nameField = useRef<HTMLInputElement>(null);
  const modelField = useRef<HTMLInputElement>(null);
  const templateSelector = useRef<HTMLSelectElement>(null);
  const changeTemplateButton = useRef<HTMLButtonElement>(null);
  const [choosingTemplate, setChoosingTemplate] = useState(false);
  const [templateId, setTemplateId] = useState(() => card?.templateId || presets.find(item =>
    card && item.baseUrl === endpointRoot(card.baseUrl) && item.protocol === card.protocol)?.id || 'custom');
  const preset = presets.find(item => item.id === templateId);
  const [name, setName] = useState(card?.name ?? '');
  const [note, setNote] = useState(card?.note ?? '');
  const [website, setWebsite] = useState(card?.website ?? '');
  const [baseUrl, setBaseUrl] = useState(card?.baseUrl ?? '');
  const [protocol, setProtocol] = useState<GatewayProtocol>(card?.protocol ?? 'genai');
  const [apiKey, setApiKey] = useState('');
  const [visible, setVisible] = useState(false);
  const [models, setModels] = useState(card?.models ?? []);
  const [model, setModel] = useState(card?.model ?? '');
  const [contexts, setContexts] = useState(() => new Map(
    Object.entries(card?.contextLengths ?? {}).map(([id, value]) => [id, String(value)]),
  ));
  const [input, setInput] = useState('');
  const [manualModel, setManualModel] = useState(false);
  const [results, setResults] = useState<string[] | null>(null);
  const [compatible, setCompatible] = useState<string[] | null>(null);
  const [offerCompatible, setOfferCompatible] = useState(false);
  const [query, setQuery] = useState('');
  const [busy, setBusy] = useState<'fetch' | 'save' | null>(null);
  const [error, setError] = useState('');
  const root = endpointRoot(baseUrl);
  const canReuseKey = card && root === card.baseUrl && protocol === card.protocol;
  const suggested = preset?.baseUrl === root && preset.protocol === protocol ? preset.models : [];
  const rows = providerModelRows(results ?? suggested, compatible ?? [], models, query);
  const newId = protocol === 'genai' ? input.trim().replace(/^models\//, '') : input.trim();
  const contextFor = (id: string) => contexts.get(id) ?? (root === 'https://api.deepseek.com' && suggested.includes(id) ? '1048576' : '32768');

  useModalFocusTrap(dialog, true);
  useEscCloseTopmost(true, () => {
    if (choosingTemplate) {
      setChoosingTemplate(false);
      changeTemplateButton.current?.focus();
    } else if (busy !== 'save') {
      onClose();
    }
  }, dialog);
  useEffect(() => { nameField.current?.focus(); }, []);
  useEffect(() => { if (choosingTemplate) templateSelector.current?.focus(); }, [choosingTemplate]);
  useEffect(() => { if (manualModel) modelField.current?.focus(); }, [manualModel]);

  function resetDiscovery() {
    setResults(null);
    setCompatible(null);
    setOfferCompatible(false);
    setQuery('');
    setError('');
  }

  function choosePreset(id: string) {
    const next = presets.find(item => item.id === id);
    setTemplateId(id);
    setChoosingTemplate(false);
    setBaseUrl(next?.baseUrl ?? '');
    setProtocol(next?.protocol ?? 'genai');
    setApiKey('');
    setVisible(false);
    if (!name.trim() || name === preset?.name) setName(next?.name ?? '');
    setInput('');
    setManualModel(false);
    setModel('');
    setModels([]);
    setContexts(new Map());
    resetDiscovery();
    nameField.current?.focus();
  }

  function addModel(id: string) {
    if (!id) return;
    if (!models.includes(id)) setModels([...models, id]);
    if (!model) setModel(id);
    setInput('');
    setError('');
  }

  function removeModel(id: string) {
    const next = models.filter(item => item !== id);
    setModels(next);
    if (id === model) setModel(next[0] ?? '');
  }

  async function discover(lookupCompatible = false) {
    setBusy('fetch');
    setError('');
    if (!lookupCompatible) resetDiscovery();
    try {
      const ids = await fetchProviderModels(card?.id, baseUrl, protocol, apiKey, lookupCompatible);
      if (lookupCompatible) setCompatible(ids);
      else {
        setResults(ids);
        setOfferCompatible(true);
      }
    } catch (cause) {
      if (!lookupCompatible && /^AG_PROVIDER_HTTP_(404|405|501)$/.test(String(cause).replace(/^Error:\s*/, ''))) {
        setOfferCompatible(true);
      }
      setError(providerError(t, cause));
    } finally {
      setBusy(null);
    }
  }

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (busy) return;
    const selected = newId && !models.includes(newId) ? [...models, newId] : models;
    const contextLengths = Object.fromEntries(selected.filter(needsContext).map(id => [id, Number(contextFor(id))]));
    setBusy('save');
    setError('');
    try {
      await onSave({
        name: name.trim(), note: note.trim(), website: website.trim(), templateId,
        baseUrl: baseUrl.trim(), protocol, model: model || selected[0] || '', models: selected, contextLengths,
      }, apiKey);
      onClose();
    } catch (cause) {
      setError(providerError(t, cause));
      setBusy(null);
    }
  }

  const ready = !!baseUrl.trim() && !!(apiKey.trim() || canReuseKey);
  return createPortal(
    <div className="modal-overlay">
      <form className="modal ag-surface ag-provider-editor" ref={dialog} role="dialog" aria-modal="true"
        aria-labelledby={titleId} onSubmit={submit} autoComplete="off" tabIndex={-1}>
        <div className="modal-header">
          <h2 id={titleId}><ServerCog size={20} />{t(card ? 'agProvider.edit' : 'agProvider.add')}</h2>
          <button type="button" className="modal-close" onClick={onClose} disabled={busy === 'save'} aria-label={t('common.close')}><X size={18} /></button>
        </div>
        <div className="modal-body">
          <fieldset disabled={busy !== null} className="ag-provider-fields">
            <div className="ag-provider-template">
              <SlidersHorizontal size={16} aria-hidden="true" />
              <strong>{preset?.name ?? t('agProvider.custom')}</strong>
              <button type="button" ref={changeTemplateButton} aria-expanded={choosingTemplate}
                aria-controls={`${titleId}-templates`} onClick={() => setChoosingTemplate(!choosingTemplate)}>
                {t('agProvider.changeTemplate')}
              </button>
            </div>
            {choosingTemplate && <label id={`${titleId}-templates`}>{t('agProvider.preset')}
              <select ref={templateSelector} value={preset?.id ?? 'custom'} onChange={e => choosePreset(e.target.value)}>
                <option value="custom">{t('agProvider.custom')}</option>
                {presets.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
              </select>
            </label>}
            <div className="ag-provider-row">
              <label>{t('agProvider.name')} <span className="ag-required" aria-hidden="true">*</span>
                <input ref={nameField} required maxLength={80} value={name} onChange={e => setName(e.target.value)} placeholder={t('agProvider.namePlaceholder')} />
              </label>
              <label>{t('agProvider.note')}
                <input maxLength={500} value={note} onChange={e => setNote(e.target.value)} placeholder={t('agProvider.notePlaceholder')} />
              </label>
            </div>
            <label>{t('agProvider.website')}
              <input type="url" maxLength={2048} value={website} spellCheck={false}
                onChange={e => setWebsite(e.target.value)} placeholder="https://example.com" />
            </label>
            <div className="ag-provider-key">
              <label>API Key{!canReuseKey && <span className="ag-required" aria-hidden="true"> *</span>}
                <input type={visible ? 'text' : 'password'} autoComplete="new-password" spellCheck={false}
                  required={!canReuseKey} value={apiKey} onChange={e => { setApiKey(e.target.value); resetDiscovery(); }}
                  placeholder={t(canReuseKey ? 'agProvider.keepKey' : 'agProvider.enterKey')} />
              </label>
              <button type="button" onClick={() => setVisible(!visible)} aria-label={t(visible ? 'agProvider.hide' : 'agProvider.show')}
                title={t(visible ? 'agProvider.hide' : 'agProvider.show')}>{visible ? <EyeOff size={17} /> : <Eye size={17} />}</button>
            </div>
            <label>{t('agProvider.url')} <span className="ag-required" aria-hidden="true">*</span>
              <input type="url" required value={baseUrl} spellCheck={false}
                onChange={e => { setBaseUrl(e.target.value); resetDiscovery(); }} placeholder="https://api.example.com" />
            </label>
            <label>{t('agProvider.protocol')}
              <select value={protocol} onChange={e => {
                setProtocol(e.target.value === 'openai' ? 'openai' : 'genai');
                resetDiscovery();
              }}>
                <option value="genai">{t('agProvider.genai')}</option>
                <option value="openai">OpenAI Chat Completions</option>
              </select>
            </label>
            <div className="ag-provider-model-heading">
              <span>{t('agProvider.models')}</span>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => void discover()} disabled={!ready}>
                {busy === 'fetch' ? <LoaderCircle size={15} className="loading-spinner" /> : <Download size={15} />}{t('agProvider.fetch')}
              </button>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => {
                setManualModel(true);
                modelField.current?.focus();
              }}><CirclePlus size={15} />{t('agProvider.manual')}</button>
            </div>
            {manualModel && <div className="ag-provider-input-row">
              <input ref={modelField} value={input} maxLength={256} spellCheck={false}
                aria-label={t('agProvider.enterModel')} placeholder={t('agProvider.enterModel')}
                onChange={e => setInput(e.target.value)} onKeyDown={e => {
                  if (e.key === 'Enter' && !e.nativeEvent.isComposing) { e.preventDefault(); addModel(newId); }
                }} />
              <button type="button" className="btn btn-secondary" disabled={!newId} onClick={() => addModel(newId)}
                aria-label={t('agProvider.addModel')} title={t('agProvider.addModel')}><CirclePlus size={17} /></button>
            </div>}
            {models.length === 0 && <p className="ag-provider-model-hint">{t('agProvider.autoModelsHint')}</p>}
            {results !== null && <p role="status" className="ag-provider-model-hint">
              {t('agProvider.returnedModels', { count: results.length })}
            </p>}
            {(results !== null || compatible !== null || suggested.length > 0) &&
              <input type="search" aria-label={t('agProvider.filterModels')} placeholder={t('agProvider.filterModels')}
                value={query} onChange={e => setQuery(e.target.value)}
                onKeyDown={e => { if (e.key === 'Enter' && !e.nativeEvent.isComposing) e.preventDefault(); }} />}
            {rows.primary.length > 0 && <div className="ag-provider-results">
              {rows.primary.map(id => <button type="button" key={id} onClick={() => addModel(id)}><CirclePlus size={14} />{id}</button>)}
            </div>}
            {compatible !== null && <><p className="ag-provider-model-hint" role="status">
              {t('agProvider.compatibleModels', { count: compatible.length })}
            </p>{rows.compatible.length > 0 && <div className="ag-provider-results">
              {rows.compatible.map(id => <button type="button" key={id} onClick={() => addModel(id)}><CirclePlus size={14} />{id}</button>)}
            </div>}</>}
            {(results !== null || compatible !== null) && !rows.primary.length && !rows.compatible.length &&
              <p className="ag-provider-model-hint" role="status">{t('agProvider.noRemainingModels')}</p>}
            {offerCompatible && protocol === 'genai' && root !== 'https://generativelanguage.googleapis.com' &&
              compatible === null && rows.primary.length === 0 &&
              <button type="button" className="btn btn-secondary btn-sm ag-catalog-lookup" onClick={() => void discover(true)}>
                {t('agProvider.checkCompatible')}
              </button>}
            {models.length > 0 && <div className="ag-provider-selected" role="radiogroup" aria-label={t('agProvider.defaultModel')}>
              {models.map(id => <div key={id}>
                <label><input type="radio" name="defaultModel" checked={model === id} onChange={() => setModel(id)} />
                  <span>{id}</span>{model === id && <small>{t('agProvider.default')}</small>}</label>
                {needsContext(id) && <label className="ag-model-context">{t('agProvider.context')}
                  <input type="number" min={2} max={2147483647} required value={contextFor(id)}
                    aria-label={`${id} ${t('agProvider.context')}`}
                    onChange={e => setContexts(new Map(contexts).set(id, e.target.value))} />
                </label>}
                <button type="button" aria-label={t('agProvider.remove', { id })} title={t('agProvider.remove', { id })} onClick={() => removeModel(id)}><X size={15} /></button>
              </div>)}
            </div>}
          </fieldset>
          {error && <div className="ag-provider-error" role="alert">{error}</div>}
        </div>
        <div className="modal-footer">
          <button className="btn btn-secondary" type="button" disabled={busy === 'save'} onClick={onClose}>{t('common.cancel')}</button>
          <button type="submit" className="btn btn-primary" disabled={!ready || !name.trim() || !!busy}>
            {busy === 'save' ? <LoaderCircle className="loading-spinner" size={16} /> : <Check size={16} />}{t('common.save')}
          </button>
        </div>
      </form>
    </div>, document.body,
  );
}
