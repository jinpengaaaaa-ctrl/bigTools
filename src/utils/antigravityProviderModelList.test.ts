import assert from 'node:assert/strict';
import test from 'node:test';
import { providerModelRows } from './antigravityProviderModelList';

test('models from either catalog remain searchable without mistaking compatible entries for native models', () => {
  const primary = ['gemini-3-flash', 'gemini-4-test-native', 'custom/private-id', 'gemini-4-test-native'];
  const compatible = ['gemini-3-flash', 'gemini-4-test-native', 'gemini-4-test-relay', 'gemini-4-test-relay'];
  assert.deepEqual(providerModelRows(primary, compatible, [], 'Gemini 4'), {
    primary: ['gemini-4-test-native'], compatible: ['gemini-4-test-relay'],
  });
  assert.deepEqual(providerModelRows(primary, compatible, ['gemini-4-test-native'], 'GEMINI-4'), {
    primary: [], compatible: ['gemini-4-test-relay'],
  });
  assert.deepEqual(providerModelRows(['only-from-this-key'], [], [], 'gemini-4'), { primary: [], compatible: [] });
});

test('numbered Gemini versions appear first within their original slots and never change a selected default', () => {
  const input = ['gemini-3-flash', 'other-7', 'gemini-3.5-pro', 'other-1', 'gemini-3.10-pro',
    'gemini-4-model-b', 'gemini-4-model-a', 'gemini-alias', 'google/gemini-10-preview'];
  const selected = ['gemini-4-model-b'];
  const result = providerModelRows(input, ['gemini-3-relay', 'gemini-4-relay'], selected, '');
  assert.deepEqual(result.primary, ['google/gemini-10-preview', 'other-7', 'gemini-4-model-a', 'other-1',
    'gemini-3.10-pro', 'gemini-3.5-pro', 'gemini-alias', 'gemini-3-flash']);
  assert.deepEqual(result.compatible, ['gemini-4-relay', 'gemini-3-relay']);
  assert.deepEqual(selected, ['gemini-4-model-b']);
  assert.equal(input[0], 'gemini-3-flash');
});
