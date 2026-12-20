import { useState } from 'react';
import { FileKey2 } from 'lucide-react';
import { invoke } from '@tauri-apps/api/core';
import { open } from '@tauri-apps/plugin-dialog';
import { useTranslation } from 'react-i18next';

export function AntigravityOAuthClientSetting() {
  const { t } = useTranslation();
  const [message, setMessage] = useState('');
  const [busy, setBusy] = useState(false);
  async function selectClient() {
    setBusy(true);
    setMessage('');
    try {
      const path = await open({ multiple: false, directory: false, filters: [{ name: 'Google OAuth JSON', extensions: ['json'] }] });
      if (typeof path !== 'string') return;
      const restart = await invoke<boolean>('import_bigtools_antigravity_oauth_client', { path });
      setMessage(t(restart ? 'antigravityGuide.clientRestart' : 'antigravityGuide.clientReady'));
    } catch (error) {
      setMessage(String(error));
    } finally {
      setBusy(false);
    }
  }
  return <div className="settings-row">
    <div className="row-label">
      <div className="row-title">{t('antigravityGuide.clientTitle')}</div>
      <div className="row-desc">{t('antigravityGuide.clientHint')}</div>
      {message && <div role="status" className="row-desc">{message}</div>}
    </div>
    <div className="row-control">
      <button type="button" className="btn btn-secondary" disabled={busy} onClick={() => void selectClient()}>
        <FileKey2 size={16} />{t('antigravityGuide.chooseClient')}
      </button>
    </div>
  </div>;
}
