import type { PlatformId } from '../../types/platform';

export type GuidePlatform = PlatformId | 'claude_cli';
export type Progress = { stage: 'new' | 'started' | 'skipped' | 'complete' }
  | { stage: 'switch'; id: string };

const prefix = 'agtools.accountGuide.';
const autoKey = prefix + 'auto';

export function readProgress(platform: GuidePlatform): Progress {
  try {
    const value = JSON.parse(localStorage.getItem(prefix + platform) ?? 'null');
    if (value?.stage === 'switch' && typeof value.id === 'string' && value.id) {
      return { stage: 'switch', id: value.id };
    }
    if (value?.stage === 'started' || value?.stage === 'skipped' || value?.stage === 'complete') {
      return { stage: value.stage };
    }
  } catch (error) {
    console.warn('[AccountGuide] Cannot read progress', error);
  }
  return { stage: 'new' };
}

export function autoEnabled() {
  try {
    return localStorage.getItem(autoKey) !== 'false';
  } catch (error) {
    console.warn('[AccountGuide] Cannot read preference', error);
    return true;
  }
}

function save(key: string, value: string) {
  try {
    localStorage.setItem(key, value);
  } catch (error) {
    console.warn('[AccountGuide] Cannot save preference', error);
  }
}

export function setAutoEnabled(enabled: boolean) {
  save(autoKey, String(enabled));
}

export function writeProgress(platform: GuidePlatform, progress: Progress) {
  save(prefix + platform, JSON.stringify(progress));
}

export type AccountRef = { id: string };

// Manual navigation may lazy-load a page or reactivate the cached Codex view.
let requested: GuidePlatform | null = null;
export function hasGuideRequest(platform: GuidePlatform) {
  return requested === platform;
}
export function takeGuideRequest(platform: GuidePlatform) {
  if (requested !== platform) return false;
  requested = null;
  return true;
}

type GuideEvent = { platform: GuidePlatform; action: 'added'; id: string }
  | { platform: GuidePlatform; action: 'used'; id: string }
  | { platform: GuidePlatform; action: 'replay' };
const listeners = new Set<(event: GuideEvent) => void>();
export function subscribeGuide(listener: (event: GuideEvent) => void) {
  listeners.add(listener);
  return () => { listeners.delete(listener); };
}

export function replayGuide(platform: GuidePlatform) {
  requested = platform;
  listeners.forEach(listener => listener({ platform, action: 'replay' }));
}

// Pass only the returned account ID to the presentation layer, never credentials.
export function guideAdded(platform: GuidePlatform | null, result: unknown) {
  if (!platform) return;
  const account: unknown = Array.isArray(result) ? result[0] : result;
  if (!account || typeof account !== 'object' || !('id' in account)) return;
  const id = account.id;
  if (typeof id !== 'string' || !id) return;
  listeners.forEach(listener => listener({ platform, action: 'added', id }));
}

export function guideUsed(platform: GuidePlatform | null, id: string) {
  if (platform) listeners.forEach(listener => listener({ platform, action: 'used', id }));
}

export function pageForAccount(items: readonly AccountRef[], id: string, size: number) {
  const index = items.findIndex(account => account.id === id);
  return index < 0 ? null : Math.floor(index / size) + 1;
}
