import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { createContext, runInContext, runInNewContext } from 'node:vm';

const source = (name: string) => readFileSync(new URL('../src-tauri/src/modules/' + name, import.meta.url), 'utf8');

// Bind the same static layout and usage helpers as the Rust installer.
function balanceScript() {
  const definition = source('codex_app_injection_balance.js')
    .replace('__COCKPIT_BADGE_LAYOUT__', () => source('codex_app_injection_layout.js'))
    .replace('__COCKPIT_USAGE_METRICS__', () => source('codex_app_injection_usage.js'));
  return `(${definition})({ balance: null }, {})`;
}

function statuslineFactory(acp = false, helpers: { BADGE_LAYOUT?: string; USAGE_METRICS?: string } = {}) {
  const assets = {
    BADGE_LAYOUT: source('codex_app_injection_layout.js'),
    USAGE_METRICS: source('codex_app_injection_usage.js'),
    ANTIGRAVITY_TIER: '(() => null)',
    FOOTER_STYLES: JSON.stringify(source('codex_app_injection_footer.css')),
    DIALOG_STYLES: JSON.stringify(source('codex_app_injection_dialog.css')),
    QUOTA_SELECTION: source('t3code_app_injection_selection.js'),
    FOOTER_ACTIVITY: source('codex_app_injection_activity.js'),
    ACP_ADAPTER: acp ? source('codex_app_injection_acp.js') : 'null',
    CONTEXT_USAGE: acp ? source('composer_context_usage.js') : 'null',
    USAGE_DIALOG: source('codex_app_injection_dialog.js'),
    STATUSLINE: source('codex_app_injection_statusline.js'),
    ...helpers,
  };
  return source('codex_app_injection_statusline_factory.js').replace(
    /__COCKPIT_(\w+)__/g, (_, key: keyof typeof assets) => assets[key],
  );
}

test('one static Codex renderer accepts successive quota payloads and acknowledgement tokens', () => {
  const window = {
    addEventListener() {}, removeEventListener() {},
    setInterval: () => 1, clearInterval() {},
    __cockpitCodexInjection: {} as Record<string, any>,
  };
  const document = {
    querySelectorAll: () => [],
    querySelector: (selector: string) => selector === '[data-cockpit-quota-style]' ? {} : null,
  };
  const context = { window, document, MutationObserver: class { observe() {} disconnect() {} } };
  const update = runInNewContext(statuslineFactory(), context);
  const labels = { usageLabels: {} };
  const state = { providerName: 'fixture-provider', weeklyPercent: 32, acpPools: [],
    usageState: {}, refreshInProgress: false };
  assert.equal(update(state, labels).refreshRequestToken, null);
  const root = window.__cockpitCodexInjection;
  root.refreshRequestToken = 'click-1';
  assert.equal(update(state, labels).refreshRequestToken, 'click-1');
  assert.equal(root.refreshing, true);
  assert.equal(update({ ...state, weeklyPercent: 82, handledRefreshToken: 'click-1' }, labels)
    .refreshRequestToken, null);
  assert.equal(root.weeklyPercent, 82);
  assert.equal(root.refreshing, false);
  const updateAcp = runInNewContext(statuslineFactory(true), context);
  assert.equal(updateAcp({ ...state, usageState: { __acp: {} } }, labels).dialogRequest, null);
});

test('Codex usage and standalone balance dismiss on outside press across reinjection and switching', () => {
  const listeners = new Set<(event: object) => void>();
  const window = {
    addEventListener(type: string, fn: (event: object) => void, capture: boolean) {
      if (type === 'pointerdown' && capture) listeners.add(fn);
    },
    removeEventListener(type: string, fn: (event: object) => void, capture: boolean) {
      if (type === 'pointerdown' && capture) listeners.delete(fn);
    },
    setInterval: () => 1, clearInterval() {},
    __cockpitCodexInjection: {} as Record<string, any>,
    __cockpitDeepSeekBalance: {} as Record<string, any>,
  };
  const footer = { style: {}, isConnected: true, focus: () => assert.fail('outside press should keep its own focus') };
  const document = {
    querySelectorAll: () => [],
    querySelector(selector: string) {
      if (selector === '[data-cockpit-quota-footer]') return footer;
      return selector.endsWith('-style]') ? {} : null;
    },
  };
  const context = {
    window, document, MutationObserver: class { observe() {} disconnect() {} },
    badgeLayout: runInNewContext(source('codex_app_injection_layout.js'), { window }),
    usageMetrics: runInNewContext(source('codex_app_injection_usage.js'), { document }),
    usageDialog: runInNewContext(source('codex_app_injection_dialog.js'), { window }),
    labels: {}, acpPools: [], footerActivity: runInNewContext(source('codex_app_injection_activity.js'), { document }),
    providerName: '', weeklyPercent: null, fiveHourPercent: null, refreshInProgress: false,
    handledRefreshToken: null, refreshError: null, usageState: {}, acpQuota: null, footerStyles: '', dialogStyles: '',
  };
  const press = (selector: string) => {
    const parent = { matches: (selectors: string) => selectors.split(/,\s*/).includes(selector) };
    for (const listener of listeners) listener({ composedPath: () => [{}, parent, document, window] });
  };
  const usage = source('codex_app_injection_statusline.js');
  const balance = balanceScript();
  for (const script of [usage, balance, usage]) {
    runInNewContext(script, context);
    runInNewContext(script, context);
    assert.equal(listeners.size, 1);
    const isUsage = script === usage;
    const root = isUsage ? window.__cockpitCodexInjection : window.__cockpitDeepSeekBalance;
    const open = isUsage ? 'quotaDetailsOpen' : 'detailsOpen';
    let renders = 0;
    root.render = () => { renders++; };
    root[open] = true;
    if (isUsage) root.dialogState = { pending: {}, picker: {} };
    press(isUsage ? '[data-cockpit-quota-details]' : '[data-cockpit-deepseek-balance-details]');
    press(isUsage ? '[data-cockpit-quota-footer]' : '[data-cockpit-deepseek-balance]');
    assert.equal(root[open], true);
    press('body');
    assert.equal(root[open], false);
    if (isUsage) {
      assert.equal(root.dialogState.pending, null);
      assert.equal(root.dialogState.picker, null);
    }
    press('body');
    assert.equal(renders, 1);
  }
});
