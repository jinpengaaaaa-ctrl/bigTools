import assert from 'node:assert/strict';
import test from 'node:test';
import { countVisibleAccountActions, countVisibleItems } from './accountToolbarLayout';

test('shows all eight tabs when they fit, without reserving a More button', () => {
  const tabs = [86, 99, 86, 86, 86, 86, 86, 86];
  assert.equal(countVisibleItems(729, tabs, 4, 79), 8);
  assert.equal(countVisibleItems(728.5, tabs, 4, 79), 7);
  assert.equal(countVisibleItems(718, tabs, 4, 79), 7);
  assert.equal(countVisibleItems(717.5, tabs, 4, 79), 6);
});

test('keeps the longest complete prefix when translated labels have different widths', () => {
  assert.equal(countVisibleItems(240, [65, 140, 34], 4, 76), 1);
  assert.equal(countVisibleItems(240, [65, 34, 140], 4, 76), 2);
  assert.equal(countVisibleItems(100, [96, 64], 4, 76), 0);
  assert.equal(countVisibleItems(100, [], 4, 76), 0);
});

test('account toolbar still wraps fixed controls and measures the final row', () => {
  assert.equal(countVisibleAccountActions(240, [210, 85], [32, 32, 32, 32], 32, 8), 2);
  assert.equal(countVisibleAccountActions(245, [210, 85], [32, 32, 32, 32], 32, 8), 4);
  assert.equal(countVisibleAccountActions(155, [131], [32, 32, 32, 32], 32, 8), 4);
});
