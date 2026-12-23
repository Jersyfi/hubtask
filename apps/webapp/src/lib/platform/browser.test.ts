// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { platform } from './browser.ts';

test('an account has one store while the page is open, and no other account\'s', (t) => {
  const globals = globalThis as { window?: unknown; indexedDB?: unknown };
  globals.window = { location: { origin: 'https://hubtask.test' } };
  t.after(() => { delete globals.window; delete globals.indexedDB; });

  assert.equal(platform.storageFor('one'), undefined, 'a browser without IndexedDB answers no store');

  globals.indexedDB = {};
  const store = platform.storageFor('one');
  assert.ok(store);
  assert.equal(platform.storageFor('one'), store);
  assert.notEqual(platform.storageFor('two'), store);
});
