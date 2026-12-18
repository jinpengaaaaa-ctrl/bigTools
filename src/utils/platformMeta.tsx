import type { ReactNode } from 'react';
import type { TFunction } from 'i18next';
import type { PlatformId } from '../types/platform';
import { CodexIcon } from '../components/icons/CodexIcon';

export function getPlatformLabel(platformId: PlatformId, t: TFunction): string {
  if (platformId === 'codex_api_service') return t('codex.apiService.navTitle', 'Codex API Service');
  return platformId === 'codex' ? 'Codex' : platformId;
}

export function renderPlatformIcon(platformId: PlatformId, size = 20): ReactNode {
  if (platformId !== 'codex' && platformId !== 'codex_api_service') return null;
  return <CodexIcon size={size} />;
}
