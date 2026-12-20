import type { ReactNode } from 'react';
import type { TFunction } from 'i18next';
import type { PlatformId } from '../types/platform';
import { AntigravityIcon } from '../components/icons/AntigravityIcon';
import { AntigravityIdeIcon } from '../components/icons/AntigravityIdeIcon';
import { CodexIcon } from '../components/icons/CodexIcon';

export function getPlatformLabel(platformId: PlatformId, t: TFunction): string {
  if (platformId === 'codex_api_service') return t('codex.apiService.navTitle', 'Codex API Service');
  if (platformId === 'antigravity') return 'Antigravity';
  if (platformId === 'antigravity_ide') return 'Antigravity IDE';
  return platformId === 'codex' ? 'Codex' : platformId;
}

export function renderPlatformIcon(platformId: PlatformId, size = 20): ReactNode {
  if (platformId === 'antigravity') return <AntigravityIcon size={size} style={{ width: size, height: size }} />;
  if (platformId === 'antigravity_ide') return <AntigravityIdeIcon style={{ width: size, height: size }} />;
  if (platformId !== 'codex' && platformId !== 'codex_api_service') return null;
  return <CodexIcon size={size} />;
}
