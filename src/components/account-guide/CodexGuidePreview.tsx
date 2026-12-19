import { useRef, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { ChevronDown, ExternalLink, Play, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { useModalFocusTrap } from '../../hooks/useModalFocusTrap';
import { useModalScrollLock } from '../../hooks/useModalScrollLock';
import { CodexAddMethodTabs } from '../codex/CodexAddMethodTabs';
import { CodexQuotaMiniRows } from '../codex/CodexQuotaMiniRows';
import { NavCodexIcon } from '../icons/BigToolsIcons';
import { AccountCard } from '../platform/AccountAppearance';

// A presentation-only card. It never receives an account ID or a native command.
export function CodexGuideSample({ onUse }: { onUse: () => void }) {
  const { t } = useTranslation();
  return <AccountCard className="codex-account-card codex-guide-sample" role="group" aria-label={t('accountGuide.sampleAccount')}>
      <div className="card-top"><NavCodexIcon size={22} />
        <strong className="account-email">{t('accountGuide.sampleAccount')}</strong>
        <span className="tier-badge plus">Plus</span>
      </div>
      <div className="bigtools-quota-well codex-guide-identity">
        <span>demo@example.invalid</span><small>Codex · OAuth</small>
        <CodexQuotaMiniRows t={t} items={[
          { key: '5h', label: t('common.codexUsage.fiveHourRemaining'), percentage: 80, valueText: '80%', quotaClass: 'high' },
          { key: '7d', label: t('common.codexUsage.weeklyRemaining'), percentage: 65, valueText: '65%', quotaClass: 'high' },
        ]} />
      </div>
      <div className="card-footer"><div className="card-actions">
        <button type="button" autoFocus data-guide-sample-launch className="card-action-btn success"
          title={t('instances.actions.start')} aria-label={`${t('accountGuide.sampleAccount')} · ${t('instances.actions.start')}`} onClick={onUse}>
          <Play size={14} aria-hidden="true" />
        </button>
      </div></div>
    </AccountCard>;
}

interface PreviewProps {
  step: 2 | 3;
  onAdvance: () => void;
  onCancel: () => void;
  children: ReactNode;
}

export function CodexGuidePreviewDialog({ step, onAdvance, onCancel, children }: PreviewProps) {
  const { t } = useTranslation();
  const overlay = useRef<HTMLDivElement>(null);
  useModalScrollLock(true);
  useModalFocusTrap(overlay, true);
  return createPortal(<div ref={overlay} className="modal-overlay codex-account-dialog-overlay codex-guide-preview"
    role="dialog" aria-modal="true" aria-label={t('accountGuide.title')} tabIndex={-1}>
      <div className="modal-content codex-add-modal codex-account-add-modal codex-provider-modal codex-account-dialog">
        <div className="modal-header">
          <h2>{t('codex.addModal.title')} <small>{t('common.preview')}</small></h2>
          <button type="button" className="modal-close" aria-label={t('common.close')} onClick={onCancel}><X /></button>
        </div>
        <CodexAddMethodTabs active={step === 2 ? 'tempLogin' : 'oauth'} officialUsage
          isDisabled={method => method !== 'oauth'} onSelect={() => { if (step === 2) onAdvance(); }} />
        <div className="modal-body"><div className="add-section">
          {step === 2 ? <p className="section-desc">{t('codex.tempLogin.desc')}</p> : <>
            <p className="section-desc">{t('codex.oauth.desc')}</p>
            <div className="oauth-link"><strong>{t('common.shared.oauth.browserAuth')}</strong></div>
            <div className="authorization-browser-action" data-guide-browser-actions>
              <button type="button" className="btn btn-primary authorization-browser-submit" onClick={onAdvance}>
                <ExternalLink size={17} />{t('common.shared.oauth.openBrowser')}
              </button>
              <button type="button" className="btn btn-secondary authorization-browser-arrow" disabled
                aria-label={t('common.shared.authorizationBrowser.choose')}><ChevronDown size={16} /></button>
            </div>
          </>}
        </div></div>
      </div>
    {children}
  </div>, document.body);
}
