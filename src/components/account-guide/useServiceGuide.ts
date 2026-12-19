import { useCallback, useLayoutEffect, useRef, useState } from 'react';
import { autoEnabled, readProgress, subscribeGuide, takeGuideRequest, writeProgress, type GuidePlatform } from './model';

interface GuideSession {
  platform: GuidePlatform;
  sequence: number;
  resumeAccountId: string | null;
}

/** The visible service owns its first visit and any replays from its header. */
export function useServiceGuide(platform: GuidePlatform, active: boolean, ready = true) {
  const [session, setSession] = useState<GuideSession | null>(null);
  const sequence = useRef(0);
  const entered = useRef<GuidePlatform | null>(null);

  useLayoutEffect(() => {
    if (!active) {
      entered.current = null;
      setSession(null);
      return;
    }
    if (entered.current !== null && entered.current !== platform) {
      entered.current = null;
      setSession(null);
    }
    const start = (resumeAccountId: string | null = null) => {
      entered.current = platform;
      writeProgress(platform, { stage: 'started' });
      setSession({ platform, sequence: ++sequence.current, resumeAccountId });
    };
    const replayIfRequested = () => {
      if (!takeGuideRequest(platform)) return false;
      start();
      return true;
    };
    if (!replayIfRequested() && ready && entered.current !== platform) {
      entered.current = platform;
      const saved = readProgress(platform);
      if (autoEnabled() && (saved.stage === 'new' || saved.stage === 'switch')) {
        start(saved.stage === 'switch' ? saved.id : null);
      }
    }
    return subscribeGuide(event => {
      if (event.platform === platform && event.action === 'replay') replayIfRequested();
    });
  }, [active, platform, ready]);

  const end = useCallback((result: 'skipped' | 'complete') => {
    writeProgress(platform, { stage: result });
    setSession(null);
  }, [platform]);

  return { session: active && session?.platform === platform ? session : null, end };
}
