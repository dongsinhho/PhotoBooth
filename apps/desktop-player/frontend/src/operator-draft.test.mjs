import { test } from 'node:test';
import assert from 'node:assert/strict';
import { captureDraft, inspectDraft } from './operator-draft.mjs';

test('restores only edits over a fresh unchanged or independently changed configuration', () => {
  const draft = captureDraft(['3', '60s', false], ['3', '90s', false]);
  assert.deepEqual(inspectDraft(draft, ['4', '60s', true]), { conflicts: [], merged: ['4', '90s', true] });
  assert.equal(captureDraft(['3'], ['3']), null);
});

test('detects conflicting changes and does not mutate freshly loaded values', () => {
  const draft = captureDraft(['60s'], ['90s']);
  const latest = ['120s'];
  const result = inspectDraft(draft, latest);
  assert.equal(result.conflicts.length, 1);
  assert.deepEqual(latest, ['120s']);
  assert.deepEqual(result.merged, ['90s']);
  assert.equal(inspectDraft(draft, ['90s']).conflicts.length, 0);
});

test('supports checkbox edits and rejects an incomplete baseline', () => {
  assert.equal(captureDraft(null, [true]), null);
  assert.equal(captureDraft([false], [false, true]), null);
  const draft = captureDraft([false, '60s'], [true, '60s']);
  assert.deepEqual(inspectDraft(draft, [false, '120s']).merged, [true, '120s']);
});
