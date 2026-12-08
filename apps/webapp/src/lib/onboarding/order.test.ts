// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { tourMayStart } from './order.ts';

// The tour never opens beside the starter's dialog (user-experience.md §3.1); a starter offered
// and not opened holds nothing back, since it no longer opens by itself (concept §7.8).
test('the tour never opens beside the starter, and an offered starter holds nothing back', () => {
  assert.equal(tourMayStart({ starterOpen: true }), false);
  assert.equal(tourMayStart({ starterOpen: false }), true);
});
