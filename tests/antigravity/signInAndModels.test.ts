import assert from 'node:assert/strict';
import test from 'node:test';
import { Children, isValidElement, type ReactElement, type ReactNode } from 'react';
import { deferred, loadHookModule, settlePromises } from '../helpers/reactHookHarness';
import { providerModelRows } from '../../src/utils/antigravityProviderModelList';

type View = ReactElement<{
  children?: ReactNode;
  type?: string;
  className?: string;
  role?: string;
  onClick?: () => void;
  onChange?: (event: { target: { value: string } }) => void;
  onSubmit?: (event: { preventDefault(): void }) => void;
}>;
function* elements(node: ReactNode): Generator<View> {
  if (!isValidElement<View['props']>(node)) return;
  yield node;
  for (const child of Children.toArray(node.props.children)) yield* elements(child);
}
function find(node: ReactNode, matches: (element: View) => boolean) {
  const result = [...elements(node)].find(matches);
  assert.ok(result, 'Expected a matching form control');
  return result;
}
function label(node: ReactNode): string {
  if (typeof node === 'string') return node;
  if (!isValidElement<View['props']>(node)) return '';
  return Children.toArray(node.props.children).map(label).join('');
}
const translations = { useTranslation: () => ({ t: (key: string, options?: { count: number }) =>
  options?.count === undefined ? key : key + '=' + options.count }) };

test('a native catalog shows its full count; a newer Gemini can be found, chosen and saved as native', async () => {
  const ids = [...Array.from({ length: 17 }, (_, i) => 'gemini-3-test-' + i),
    ...['a', 'b', 'c', 'd'].map(id => 'gemini-4-test-' + id)];
  const requests: boolean[] = [];
  const saves: { protocol: string; model: string }[] = [];
  const noop = () => {};
  const harness = loadHookModule(new URL('../../src/components/antigravity/AntigravityProviderEditor.tsx', import.meta.url), {
    'react-dom': { createPortal: (node: ReactNode) => node },
    'react-i18next': translations,
    '../../hooks/useModalFocusTrap': { useModalFocusTrap: noop },
    '../../hooks/useEscClose': { useEscCloseTopmost: noop },
    '../../utils/codexProviderPresets': { CODEX_API_PROVIDER_PRESETS: [] },
    '../../utils/antigravityProviderModelList': { providerModelRows },
    '../../services/antigravityProviderService': {
      fetchProviderModels: async (_id: string, _base: string, protocol: string, _key: string, compatible: boolean) => {
        assert.equal(protocol, 'genai');
        requests.push(compatible);
        if (compatible) throw new Error('AG_PROVIDER_HTTP_403');
        return ids;
      },
      providerError: (_t: unknown, error: Error) => error.message,
    },
  }, { document: { body: {} } });
  const card = { id: 'fixture', name: 'Fixture', baseUrl: 'https://example.invalid', protocol: 'genai',
    model: '', models: [] };
  const render = () => harness.render(() => harness.exports.AntigravityProviderEditor({
    card, onClose: noop, onSave: async (profile: typeof card) => { saves.push(profile); },
  }));
  const button = (text: string) => find(render(), el => el.type === 'button' && label(el) === text);
  const resultButtons = () => {
    const group = find(render(), el => el.props.className === 'ag-provider-results');
    return [...elements(group)].filter(el => el.type === 'button').map(label);
  };
  const search = (value: string) => find(render(), el => el.props.type === 'search').props.onChange!({ target: { value } });

  button('agProvider.fetch').props.onClick!();
  await settlePromises();
  assert.ok(label(render()).includes('agProvider.returnedModels=21'));
  assert.deepEqual(resultButtons().slice(0, 4), ids.slice(-4));
  assert.deepEqual(requests, [false]);
  search('missing-fixture');
  button('agProvider.checkCompatible').props.onClick!();
  await settlePromises();
  assert.equal(label(find(render(), el => el.props.role === 'alert')), 'AG_PROVIDER_HTTP_403');
  search('GEMINI 4');
  assert.deepEqual(resultButtons(), ids.slice(-4));
  button('gemini-4-test-c').props.onClick!();
  assert.equal(resultButtons().includes('gemini-4-test-c'), false);
  find(render(), el => el.type === 'form').props.onSubmit!({ preventDefault: noop });
  await settlePromises();
  assert.deepEqual(requests, [false, true]);
  assert.deepEqual(saves.map(({ protocol, model }) => [protocol, model]), [['genai', 'gemini-4-test-c']]);
  harness.unmount();
});

test('the optional local Google registration continues to sign-in only after a successful import that takes effect now', async () => {
  for (const scenario of ['cancel', 'ready', 'restart', 'error', 'closed'] as const) {
    const selection = deferred<string | null>();
    const commands: string[] = [];
    let continued = 0;
    const harness = loadHookModule(new URL('../../src/components/antigravity/AntigravityOAuthClientSetting.tsx', import.meta.url), {
      'react-i18next': translations,
      '@tauri-apps/plugin-dialog': { open: () => selection.promise },
      '@tauri-apps/api/core': { invoke: async (name: string, args: { path: string }) => {
        commands.push(name);
        assert.equal(args.path, 'fixture-desktop.json');
        if (scenario === 'error') throw new Error('invalid desktop file');
        return scenario === 'restart';
      } },
    });
    const render = () => harness.render(() => harness.exports.AntigravityOAuthClientSetting({ onReady: () => { continued++; } }));
    find(render(), el => el.type === 'button').props.onClick!();
    if (scenario === 'closed') harness.unmount();
    selection.resolve(scenario === 'cancel' ? null : 'fixture-desktop.json');
    await settlePromises();
    assert.deepEqual(commands, ['closed', 'cancel'].includes(scenario) ? [] : ['import_bigtools_antigravity_oauth_client']);
    assert.equal(continued, scenario === 'ready' ? 1 : 0);
    if (scenario === 'restart') assert.ok(label(render()).includes('antigravityGuide.clientRestart'));
    if (scenario === 'error') assert.ok(label(render()).includes('invalid desktop file'));
    if (scenario !== 'closed') harness.unmount();
  }
});
