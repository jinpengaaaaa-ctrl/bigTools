import assert from 'node:assert/strict';
import test, { type TestContext } from 'node:test';
import { loadHookModule } from '../../../tests/helpers/reactHookHarness';
import * as model from './model';
import type { CodexGuideStateProps, useCodexGuideSteps } from './useCodexGuideSteps';

function setup(t: TestContext, initial: Partial<CodexGuideStateProps> = {}) {
  const hook = loadHookModule(new URL('./useCodexGuideSteps.ts', import.meta.url), { './model': model });
  t.after(hook.unmount);
  const results: string[] = [];
  const pages: number[] = [];
  const props: CodexGuideStateProps = {
    open: false, oauthSelected: false, accounts: [], items: [], resumeId: null,
    pagination: { currentPage: 1, pageSize: 1, setCurrentPage: page => pages.push(page) },
    end: result => results.push(result), ...initial,
  };
  const render = (updates?: Partial<CodexGuideStateProps>): ReturnType<typeof useCodexGuideSteps> => {
    Object.assign(props, updates);
    return hook.render(() => hook.exports.useCodexGuideSteps(props));
  };
  return { render, results, pages };
}

test('Next reaches every step and completes the sample without an account or an open login dialog', t => {
  const { render, results, pages } = setup(t);
  for (const step of [1, 2, 3, 4]) {
    const state = render();
    assert.equal(state.step, step);
    assert.equal(state.demo, step === 1 ? null : step);
    assert.equal(state.accountId, null);
    state.advance();
  }
  assert.deepEqual(results, ['complete']);
  assert.deepEqual(pages, []);
});

test('real authorization still points to the exact new account and waits for it to be used', t => {
  const { render, results, pages } = setup(t);
  assert.equal(render({ open: true }).step, 2);
  assert.equal(render({ oauthSelected: true }).step, 3);
  const account = { id: 'new' };
  model.guideAdded('codex', account);
  const state = render({ open: false, accounts: [account], items: [{ id: 'first' }, account] });
  assert.equal(state.step, 4);
  assert.equal(state.demo, null);
  assert.equal(state.accountId, account.id);
  assert.deepEqual(pages, [2]);
  model.guideUsed('codex', 'first');
  assert.deepEqual(results, []);
  model.guideUsed('codex', account.id);
  assert.deepEqual(results, ['complete']);
});

test('Next from an open form continues the demo even if the real dialog later closes', t => {
  const { render, results } = setup(t, { open: true });
  assert.equal(render().step, 2);
  render().advance();
  assert.equal(render().demo, 3);
  model.guideAdded('codex', { id: 'background' });
  const state = render({ open: false });
  assert.equal(state.demo, 3);
  assert.equal(state.accountId, null);
  state.advance();
  assert.equal(render().demo, 4);
  assert.deepEqual(results, []);
});

test('closing the live dialog without adding an account still dismisses its guide', t => {
  const { render, results } = setup(t);
  render({ open: true });
  render({ open: false });
  assert.deepEqual(results, ['skipped']);
});
