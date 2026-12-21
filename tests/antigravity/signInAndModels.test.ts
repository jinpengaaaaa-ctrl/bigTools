import assert from 'node:assert/strict';
import test from 'node:test';
import { Children, isValidElement, type ReactElement, type ReactNode } from 'react';
import { deferred, loadHookModule, settlePromises } from '../helpers/reactHookHarness';
import { providerModelRows } from '../../src/utils/antigravityProviderModelList';

type View = ReactElement<{
  children?: ReactNode;
  type?: string;
  value?: string;
  disabled?: boolean;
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

test('the Antigravity browser action stays visible and enables only when a real authorization URL is ready', async () => {
  const noop = () => {};
  const view = loadHookModule(new URL('../../src/components/antigravity/AntigravityOAuthBrowserControls.tsx', import.meta.url), {
    'react-i18next': translations,
    '../authorization/ExternalAuthorizationAction': { ExternalAuthorizationAction: 'oauth-action' },
  });
  const action = loadHookModule(new URL('../../src/components/authorization/ExternalAuthorizationAction.tsx', import.meta.url), {
    'react-i18next': translations,
    './AuthorizationBrowserButton': { AuthorizationBrowserButton: 'browser-button' },
    '../DiagnosticDialog': { OperationErrorDialog: 'error-dialog' },
    '../ModalErrorMessage': { ModalErrorMessage: 'error-message', useModalErrorState: () => ({ clear: noop, report: assert.fail }) },
    '../../hooks/useAuthorizationBrowserPreference': { useAuthorizationBrowserPreference: () => ({ browser: null }) },
    '../../services/authorizationBrowserService': {},
  });
  const button = loadHookModule(new URL('../../src/components/authorization/AuthorizationBrowserButton.tsx', import.meta.url), {
    'react-i18next': translations,
    '../../hooks/useEscClose': { useEscCloseTopmost: noop },
    '../../hooks/useModalFocusTrap': { useModalFocusTrap: noop },
    '../../hooks/useDurableUiSetting': { useDurableUiSetting: noop },
    '../../utils/durableUiSettings': {}, '../../utils/scrollbarContainment': {},
    './CustomBrowserEditor': { parseCustomBrowsers: () => [] },
    '../../services/authorizationBrowserService': {},
  });
  const calls: Array<string | null> = [];
  let retryCount = 0;
  const pending = deferred<void>();
  const render = (error: string, url: string, loading = false) => {
    const tree = view.render(() => view.exports.AntigravityOAuthBrowserControls({
      url, error, copied: false, loading, onOpen: (id: string | null) => { calls.push(id); return pending.promise; },
      onComplete: noop, onCopy: noop, onRetry: () => { retryCount++; },
    }));
    const props = find(tree, el => el.type === 'oauth-action').props;
    const browser = find(action.render(() => action.exports.ExternalAuthorizationAction(props)), el => el.type === 'browser-button');
    const submit = find(button.render(() => button.exports.AuthorizationBrowserButton(browser.props)), el => el.type === 'button' && label(el) === 'accounts.oauth.start');
    return { tree, submit };
  };
  assert.equal(render('', '').submit.props.disabled, true);
  const missing = render('AG_OAUTH_CLIENT_MISSING', '');
  assert.equal(missing.submit.props.disabled, true);
  assert.ok(label(missing.tree).includes('antigravityGuide.publisherClientMissing'));
  assert.equal([...elements(missing.tree)].some(el => el.type === 'input' || el.type === 'details' || label(el) === 'common.retry'), false);
  let installClicks = 0;
  const cliTree = view.render(() => view.exports.AntigravityOAuthBrowserControls({
    url: '', error: 'AG_CLI_REQUIRED', copied: false, loading: false,
    onInstallCli: () => { installClicks++; },
    onOpen: () => pending.promise, onComplete: noop, onCopy: noop, onRetry: () => { retryCount++; },
  }));
  assert.ok(label(cliTree).includes('antigravityGuide.cliOAuthRequired'));
  find(cliTree, el => el.type === 'button' && label(el).includes('accounts.agyQuota.install.installAction')).props.onClick!();
  assert.equal(installClicks, 1);
  const retryable = render('temporary fixture error', '');
  find(retryable.tree, el => el.type === 'button' && label(el) === 'common.retry').props.onClick!();
  assert.equal(retryCount, 1);
  const fixture = 'https://example.invalid/authorize';
  assert.equal(render('', fixture, true).submit.props.disabled, true);
  const ready = render('', fixture);
  assert.equal(find(ready.tree, el => el.type === 'input').props.value, fixture);
  assert.equal(ready.submit.props.disabled, false);
  ready.submit.props.onClick!();
  ready.submit.props.onClick!();
  assert.deepEqual(calls, [null], 'one OAuth session with automatic, Chrome-first browser selection');
  pending.resolve();
  await settlePromises();
  button.unmount(); action.unmount(); view.unmount();
});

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

test('advanced settings store a local Google registration and report when it takes effect', async () => {
  for (const scenario of ['cancel', 'ready', 'restart', 'error', 'closed'] as const) {
    const selection = deferred<string | null>();
    const commands: string[] = [];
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
    const render = () => harness.render(() => harness.exports.AntigravityOAuthClientSetting());
    const choose = find(render(), el => el.type === 'button');
    assert.equal(label(choose), 'antigravityGuide.chooseClient');
    choose.props.onClick!();
    if (scenario === 'closed') harness.unmount();
    selection.resolve(scenario === 'cancel' ? null : 'fixture-desktop.json');
    await settlePromises();
    assert.deepEqual(commands, ['closed', 'cancel'].includes(scenario) ? [] : ['import_bigtools_antigravity_oauth_client']);
    if (scenario === 'ready') assert.ok(label(render()).includes('antigravityGuide.clientReady'));
    if (scenario === 'restart') assert.ok(label(render()).includes('antigravityGuide.clientRestart'));
    if (scenario === 'error') assert.ok(label(render()).includes('invalid desktop file'));
    if (scenario !== 'closed') harness.unmount();
  }
});
