import assert from 'node:assert/strict';
import test from 'node:test';
import { loadHookModule } from '../../../tests/helpers/reactHookHarness';
import type { GuidePlatform } from './model';
import type { useServiceGuide } from './useServiceGuide';

function fixture() {
  const entries = new Map<string, string>();
  const localStorage = {
    getItem: (key: string) => entries.get(key) ?? null,
    setItem: (key: string, value: string) => entries.set(key, value),
  };
  const model = loadHookModule(new URL('./model.ts', import.meta.url), {}, { localStorage }).exports as typeof import('./model');
  function mount() {
    const hook = loadHookModule(new URL('./useServiceGuide.ts', import.meta.url), { './model': model });
    function render(id: GuidePlatform, active = true, ready = true): ReturnType<typeof useServiceGuide> {
      return hook.render(() => hook.exports.useServiceGuide(id, active, ready));
    }
    return { render, flush: hook.flush, unmount: hook.unmount };
  }
  return { model, mount };
}

test('first visits wait for the visible service and remember dismissal after remount', () => {
  const { model, mount } = fixture();
  const codex = mount();
  const api = mount();
  assert.equal(codex.render('codex', true, false).session, null);
  assert.equal(api.render('codex_api_service', false).session, null);
  assert.equal(model.readProgress('codex_api_service').stage, 'new');
  const first = codex.render('codex');
  assert.ok(first.session);
  first.end('skipped');
  assert.equal(codex.flush().session, null);
  codex.unmount();
  const apiVisit = api.render('codex_api_service');
  assert.ok(apiVisit.session);
  apiVisit.end('complete');
  api.unmount();
  for (const id of ['codex', 'codex_api_service'] as const) {
    const again = mount();
    assert.equal(again.render(id).session, null);
    again.unmount();
  }
});

test('a help request survives lazy loading, bypasses the auto preference and belongs to one service', () => {
  const { model, mount } = fixture();
  model.setAutoEnabled(false);
  model.replayGuide('codex');
  const api = mount();
  assert.equal(api.render('codex_api_service').session, null);
  const codex = mount();
  assert.equal(codex.render('codex', false).session, null);
  const first = codex.render('codex');
  assert.ok(first.session);
  model.replayGuide('codex');
  assert.ok(codex.flush().session.sequence > first.session.sequence);
  assert.equal(api.flush().session, null);
  assert.equal(model.autoEnabled(), false);
  codex.unmount();
  api.unmount();
});

test('reusing a view for a previously visited service never revives the guide from another service', () => {
  const { model, mount } = fixture();
  model.writeProgress('codex_api_service', { stage: 'complete' });
  const view = mount();
  assert.ok(view.render('codex').session);
  assert.equal(view.render('codex_api_service').session, null);
  assert.equal(view.render('codex').session, null);
  model.replayGuide('codex');
  assert.ok(view.flush().session);
  assert.equal(view.render('codex', false).session, null);
  assert.equal(view.render('codex').session, null);
  view.unmount();
});

test('manual replay starts at the beginning even when older progress pointed to an account', () => {
  const { model, mount } = fixture();
  model.writeProgress('codex', { stage: 'switch', id: 'sample-account' });
  const codex = mount();
  assert.equal(codex.render('codex').session?.resumeAccountId, 'sample-account');
  model.replayGuide('codex');
  assert.equal(codex.flush().session.resumeAccountId, null);
  codex.unmount();
});
