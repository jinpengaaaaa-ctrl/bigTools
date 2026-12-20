import assert from 'node:assert/strict';
import test from 'node:test';
import { Children, isValidElement } from 'react';
import { loadHookModule } from '../../../tests/helpers/reactHookHarness';
import { exportProviderConfiguration, type ProviderCard } from '../../services/antigravityProviderService';

test('the seven card actions keep their order and dispatch to the supplied card', () => {
  const harness = loadHookModule(new URL('./AntigravityCardActions.tsx', import.meta.url), {
    'react-i18next': { useTranslation: () => ({ t: (key: string) => key }) },
  });
  const calls: string[] = [];
  const handlers = ['onDetails', 'onTags', 'onNote', 'onLaunch', 'onRefresh', 'onExport', 'onRecycle'];
  const card = harness.exports.AntigravityCardActions({
    ...Object.fromEntries(handlers.map(key => [key, () => calls.push(key)])),
    current: true, hasNote: true, launchTitle: 'launch-provider', refreshTitle: 'refresh-models',
  });
  const buttons = Children.toArray(card.props.children).filter(isValidElement<{ title: string; onClick: () => void }>);
  assert.deepEqual(buttons.map(b => b.props.title), ['accounts.actions.viewDetails', 'accounts.editTags', 'accounts.accountNote.short',
    'launch-provider', 'refresh-models', 'accounts.export', 'common.recycleBin.move']);
  buttons.forEach(b => b.props.onClick());
  assert.deepEqual(calls, handlers);
});

test('exporting an automatic-model provider only includes its shareable configuration', () => {
  const card: ProviderCard & { apiKey: string } = {
    id: 'fixture', name: 'Example', protocol: 'genai', baseUrl: 'https://example.invalid', model: '', models: [],
    note: 'private note', tags: ['private tag'], apiKey: 'fixture only', createdAt: 1, lastSwitchedAt: null,
    refresh: { at: 10, count: 8 },
  };
  assert.deepEqual(JSON.parse(exportProviderConfiguration(card)), {
    name: 'Example', baseUrl: 'https://example.invalid', protocol: 'genai', model: '', models: [],
  });
});
