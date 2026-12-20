import { invoke } from '@tauri-apps/api/core';
import type { TFunction } from 'i18next';

export type GatewayProtocol = 'genai' | 'openai';

export interface ProviderProfile {
  name: string;
  templateId?: string;
  note?: string;
  website?: string;
  baseUrl: string;
  protocol: GatewayProtocol;
  model: string;
  models: string[];
  contextLengths?: Record<string, number>;
}

export interface ProviderCard extends ProviderProfile {
  id: string;
  createdAt: number;
  lastSwitchedAt: number | null;
  tags?: string[];
  refresh?: { at: number; count: number } | null;
}

export interface ProviderCatalog {
  cards: ProviderCard[];
  configuredId: string | null;
  pendingChanges: boolean;
}

export const listProviders = () => invoke<ProviderCatalog>('antigravity_provider_list');

export function saveProvider(id: string | undefined, profile: ProviderProfile, apiKey?: string) {
  const { name, note, website, templateId, baseUrl, protocol, model, models, contextLengths } = profile;
  return invoke<ProviderCatalog>('antigravity_provider_save', {
    id, profile: { name, note, website, templateId, baseUrl, protocol, model, models, contextLengths },
    apiKey: apiKey?.trim() || undefined,
  });
}

export function fetchProviderModels(id: string | undefined, baseUrl: string, protocol: GatewayProtocol, apiKey: string, compatibleCatalog = false) {
  return invoke<string[]>('antigravity_provider_models', { id, baseUrl, protocol, apiKey: apiKey.trim() || undefined, compatibleCatalog });
}

export const launchProvider = (id: string, enable: boolean) =>
  invoke<ProviderCatalog>('antigravity_provider_launch', { id, enable });

export const recycleProvider = (id: string) => invoke<ProviderCatalog>('antigravity_provider_delete', { id });
export const refreshProvider = (id: string) => invoke<ProviderCatalog>('antigravity_provider_refresh', { id });
export const annotateProvider = (id: string, changes: { tags?: string[]; note?: string }) =>
  invoke<ProviderCatalog>('antigravity_provider_annotate', { id, ...changes });

// Export only the configuration fields chosen for sharing. Keep credentials and private notes local.
export function exportProviderConfiguration(card: ProviderCard) {
  const { name, templateId, website, baseUrl, protocol, model, models, contextLengths } = card;
  return JSON.stringify({ name, templateId, website, baseUrl, protocol, model, models, contextLengths }, null, 2);
}

export function providerError(t: TFunction, cause: unknown) {
  const message = String(cause).replace(/^Error:\s*/, '');
  if (message.startsWith('APP_PATH_NOT_FOUND:')) return t('agProvider.errors.path');
  if (message.startsWith('AG_PROVIDER_LAUNCH_FAILED:')) {
    return t('agProvider.errors.launch', { reason: message.slice(message.indexOf(':') + 1).trim() });
  }
  const status = message.match(/^AG_PROVIDER_HTTP_(\d{3})$/)?.[1];
  if (status) return t('agProvider.errors.http', { status });
  if (/^(AG_PROVIDER_[A-Z_]+|ANTIGRAVITY_SWITCH_BUSY)$/.test(message)) {
    return t(`agProvider.errors.${message}`, { defaultValue: message });
  }
  return message;
}
