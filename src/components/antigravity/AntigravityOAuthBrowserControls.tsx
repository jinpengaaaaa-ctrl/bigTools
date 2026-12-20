import { Check, Copy } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { ExternalAuthorizationAction } from '../authorization/ExternalAuthorizationAction';

interface Props {
  accountId?: string;
  url: string;
  error: string;
  copied: boolean;
  loading: boolean;
  onOpen: (browserId: string | null) => Promise<void>;
  onComplete: () => void;
  onCopy: () => void;
  onRetry: () => void;
}

export function AntigravityOAuthBrowserControls({
  accountId, url, error, copied, loading, onOpen, onComplete, onCopy, onRetry,
}: Props) {
  const { t } = useTranslation();
  const clientMissing = error === 'AG_OAUTH_CLIENT_MISSING';
  const unavailable = loading || Boolean(error) || !url;
  return <>
    {error ? <div className="oauth-link" role="status">
      <p>{clientMissing ? t('antigravityGuide.publisherClientMissing') :
        t('accounts.oauth.failed', { error })}</p>
      {!clientMissing && <button type="button" className="btn btn-secondary" onClick={onRetry}
        disabled={loading}>{t('common.retry')}</button>}
    </div> :
    <div className="oauth-link">
      <label>{t('accounts.oauth.linkLabel')}</label>
      <div className="oauth-link-row">
        <input
          type="text"
          aria-label={t('accounts.oauth.linkLabel')}
          value={url}
          placeholder={t('accounts.oauth.generatingLink')}
          title={url || undefined}
          readOnly
        />
        <button
          type="button"
          className="btn btn-secondary icon-only"
          onClick={onCopy}
          disabled={!url}
          title={t('common.copy')}
        >
          {copied ? (
            <Check size={14} />
          ) : (
            <Copy size={14} />
          )}
        </button>
      </div>
    </div>}
    <div className="antigravity-oauth-actions">
      <ExternalAuthorizationAction
        platform="antigravity"
        accountId={accountId}
        label={t('accounts.oauth.start')}
        onOpen={onOpen}
        disabled={unavailable}
      />
      <button
        type="button"
        className="btn btn-secondary"
        onClick={onComplete}
        disabled={unavailable}
      >
        <Check size={16} /> {t('accounts.oauth.continue')}
      </button>
    </div>
  </>;
}
