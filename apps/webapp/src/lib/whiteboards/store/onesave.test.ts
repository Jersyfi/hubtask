// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { OneSave } from './onesave.ts';

/** A save the test answers by hand: `sent` counts the requests, `answer` and `refuse` end the last. */
function server() {
  const pending: { resolve: () => void; reject: (error: Error) => void }[] = [];
  return {
    get sent() { return pending.length; },
    send: () => new Promise<void>((resolve, reject) => { pending.push({ resolve, reject }); }),
    answer: () => pending.at(-1)?.resolve(),
    refuse: (error: Error) => pending.at(-1)?.reject(error),
  };
}

test('the scene asked again while its save is under way is sent once, and both askers have its answer', async () => {
  const saves = new OneSave();
  const s = server();
  const timer = saves.run('scene', s.send);
  const exporting = saves.run('scene', s.send);
  assert.equal(s.sent, 1);
  s.answer();
  await Promise.all([timer, exporting]);
});

test('both askers of a refused save have its refusal', async () => {
  const saves = new OneSave();
  const s = server();
  const first = saves.run('scene', s.send);
  const second = saves.run('scene', s.send);
  s.refuse(new Error('refused'));
  await assert.rejects(first, /refused/);
  await assert.rejects(second, /refused/);
  assert.equal(s.sent, 1);
});

test('another scene is sent though a save is under way; the same scene after its answer is sent again', async () => {
  const saves = new OneSave();
  const s = server();
  const first = saves.run('scene', s.send);
  const changed = saves.run('changed', s.send);
  assert.equal(s.sent, 2);
  s.answer();
  await changed;
  const again = saves.run('changed', s.send);
  assert.equal(s.sent, 3);
  s.answer();
  await again;
  void first;
});
