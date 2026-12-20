import { useEffect, useRef, useState } from 'react';
import { FileKey2 } from 'lucide-react';
import { invoke } from '@tauri-apps/api/core';
import { open } from '@tauri-apps/plugin-dialog';
import { useTranslation } from 'react-i18next';

export function AntigravityOAuthClientSetting({ onReady }: { onReady?: () => void } = {}) {
  const { t } = useTranslation();
  const [message, setMessage] = useState('');
  const [busy, setBusy] = useState(false);
  const mounted = useRef(false);
  useEffect(() => { mounted.current = true; return () => { mounted.current = false; }; }, []);
  async function selectClient() {
    setBusy(true);
    setMessage('');
    try {
      const path = await open({ multiple: false, directory: false, filters: [{ name: 'Google OAuth JSON', extensions: ['json'] }] });
      if (!mounted.current || typeof path !== 'string') return;
      const restart = await invoke<boolean>('import_bigtools_antigravity_oauth_client', { path });
      if (!mounted.current) return;
      setMessage(t(restart ? 'antigravityGuide.clientRestart' : 'antigravityGuide.clientReady'));
      if (!restart) onReady?.();
    } catch (error) {
      if (mounted.current) setMessage(String(error));
    } finally {
      if (mounted.current) setBusy(false);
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
        <FileKey2 size={16} />{t(onReady ? 'antigravityGuide.chooseAndSignIn' : 'antigravityGuide.chooseClient')}
      </button>
    </div>
  </div>;
}
