import { Check, Copy, Download, RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { ExternalAuthorizationAction } from '../authorization/ExternalAuthorizationAction';

interface Props {
  accountId?: string;
  url: string;
  error: string;
  copied: boolean;
  loading: boolean;
  cliInstalling?: boolean;
  cliProgressText?: string;
  onInstallCli?: () => void;
  onOpen: (browserId: string | null) => Promise<void>;
  onComplete: () => void;
  onCopy: () => void;
  onRetry: () => void;
}

export function AntigravityOAuthBrowserControls({
  accountId,
  url,
  error,
  copied,
  loading,
  cliInstalling = false,
  cliProgressText,
  onInstallCli,
  onOpen,
  onComplete,
  onCopy,
  onRetry,
}: Props) {
  const { t } = useTranslation();
  const clientMissing = error === 'AG_OAUTH_CLIENT_MISSING';
  const cliRequired = error === 'AG_CLI_REQUIRED';
  const unavailable = loading || cliInstalling || Boolean(error) || !url;
  return <>
    {error ? <div className="oauth-link" role="status">
      <p>
        {clientMissing
          ? t('antigravityGuide.publisherClientMissing')
          : cliRequired
            ? t(
                'antigravityGuide.cliOAuthRequired',
                '需要安装官方 Antigravity CLI (agy) 以生成 Google 授权链接。点击下方按钮一键安装，安装完成后将自动准备授权。',
              )
            : t('accounts.oauth.failed', { error })}
      </p>
      {cliRequired && onInstallCli && (
        <div style={{ display: 'flex', gap: '8px', alignItems: 'center', flexWrap: 'wrap' }}>
          <button
            type="button"
            className="btn btn-primary"
            onClick={onInstallCli}
            disabled={loading || cliInstalling}
          >
            {cliInstalling ? (
              <RefreshCw size={16} className="loading-spinner" />
            ) : (
              <Download size={16} />
            )}{' '}
            {cliInstalling
              ? cliProgressText || t('accounts.agyQuota.install.installingShort', '安装中...')
              : t('accounts.agyQuota.install.installAction', '一键安装官方 agy')}
          </button>
          <button
            type="button"
            className="btn btn-secondary"
            onClick={onRetry}
            disabled={loading || cliInstalling}
          >
            {t('common.retry')}
          </button>
        </div>
      )}
      {!clientMissing && !cliRequired && <button type="button" className="btn btn-secondary" onClick={onRetry}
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
