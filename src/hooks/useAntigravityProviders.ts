import { useCallback, useEffect, useRef, useState } from 'react';
import { listProviders, type ProviderCatalog } from '../services/antigravityProviderService';

const empty: ProviderCatalog = { cards: [], configuredId: null, pendingChanges: false };

export function useAntigravityProviders() {
  const [catalog, setCatalog] = useState(empty);
  const [loadError, setLoadError] = useState<unknown>(null);
  const [busyId, setBusyId] = useState<string | null>(null);
  const writing = useRef(false);
  const revision = useRef(0);

  const reload = useCallback(async () => {
    if (writing.current) return;
    const request = ++revision.current;
    try {
      const next = await listProviders();
      if (request !== revision.current) return;
      setCatalog(next);
      setLoadError(null);
    } catch (error) {
      if (request === revision.current) setLoadError(error);
    }
  }, []);

  useEffect(() => {
    void reload();
    window.addEventListener('focus', reload);
    return () => {
      revision.current++;
      window.removeEventListener('focus', reload);
    };
  }, [reload]);

  async function run(id: string, action: () => Promise<ProviderCatalog>) {
    if (writing.current) throw new Error('ANTIGRAVITY_SWITCH_BUSY');
    writing.current = true;
    revision.current++;
    setBusyId(id);
    try {
      const next = await action();
      setCatalog(next);
      setLoadError(null);
    } catch (error) {
      // The gateway may already have been written when desktop launch fails.
      writing.current = false;
      void reload();
      throw error;
    } finally {
      writing.current = false;
      setBusyId(null);
    }
  }

  return { ...catalog, busyId, loadError, reload, run };
}
