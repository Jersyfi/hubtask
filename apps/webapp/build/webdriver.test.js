// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The shell walks' WebDriver client (UC-SYN-07 check 9), off the runner: a control that is drawn
// but unavailable answers a press with nothing, so the walk waits for it to be available before
// it presses. A press taken while the reader's role was still being decided was lost this way.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { Session } from '../e2e/webview/webdriver.mjs';

test('presses a control only once it is available', async () => {
  let asked = 0;
  const pressed = [];
  const control = {
    available: async () => ++asked > 2,
    click: async () => pressed.push(asked),
  };
  const session = new Session('http://127.0.0.1:0', 'walk');
  session.find = async () => control;
  await session.click('button', 'Mark it as done', { ms: 5_000 });
  assert.deepEqual(pressed, [3]);
});
