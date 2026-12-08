// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { PRODUCTS } from '../navigation.ts';
import { isModuleOn, isProductHome, offModuleOf } from './moduleroute.ts';

test('a module page whose module is off says so before it reads anything', () => {
  assert.equal(offModuleOf('service-desk', ['WORKFLOWS']), 'SERVICE_DESK');
  assert.equal(offModuleOf('service-desk', ['SERVICE_DESK', 'WORKFLOWS']), undefined);
  assert.equal(offModuleOf('workflows', []), 'WORKFLOWS');
  assert.equal(offModuleOf('service-desk', undefined), undefined, 'a manifest not read yet withholds nothing');
  assert.equal(offModuleOf('webhooks', []), undefined, 'a page of no module');
  // A board's address says so as the whiteboards' home does, never by a refused read.
  assert.equal(offModuleOf('whiteboard', ['KNOWLEDGE']), 'WHITEBOARD');
  assert.equal(offModuleOf('whiteboard', ['WHITEBOARD']), undefined);
  assert.equal(isProductHome('whiteboard'), true);
  // The approvals waiting for the reader are Workflows'; the notes are the base's, never off
  // (UC-DOC-19 check 1).
  assert.equal(offModuleOf('approvals', []), 'WORKFLOWS');
  assert.equal(offModuleOf('approvals', ['WORKFLOWS']), undefined, 'the approvals need no service desk');
  assert.equal(offModuleOf('notes', []), undefined);
  // A hub's posts are their own module and need nothing but the base's notes (UC-WRK-50 check 5).
  assert.equal(offModuleOf('hub-posts', ['KNOWLEDGE']), 'POSTS');
  assert.equal(offModuleOf('hub-posts', ['POSTS']), undefined);
  assert.equal(offModuleOf('posts-home', ['POSTS']), undefined);
  // UC-WRK-50 check 15: a hub's dashboards are Insight's and need no Goals.
  assert.equal(offModuleOf('hub-insight', ['GOALS']), 'INSIGHT');
  assert.equal(offModuleOf('hub-insight', ['INSIGHT']), undefined);
  assert.equal(offModuleOf('insight', ['INSIGHT']), undefined);
});

test('a module section is drawn only once the module is known to be on', () => {
  assert.equal(isModuleOn('PLANNING', ['PLANNING', 'TIME']), true);
  assert.equal(isModuleOn('PLANNING', ['TIME']), false, 'off: its read would be refused');
  assert.equal(isModuleOn('PLANNING', undefined), false, 'a manifest not read yet asks nothing');
});

// The products band's *Time* and *Goals* open their own pages, not the one home view: reached with
// the module off, Time drew *This screen stopped working* instead of the switch (§2.8).
test('every product\'s home says its module is off, before it reads anything', () => {
  for (const row of PRODUCTS) {
    const home = row.routes[0]!;
    assert.equal(offModuleOf(home, []), row.module, `${row.id} reached with its module off`);
    assert.equal(isProductHome(home), true, `${row.id} is not drawn as a product`);
  }
  assert.equal(isProductHome('service-desk'), false, 'an administration page is not a product home');
});

// A desk is entry types and their workflows: with Workflows off, the desk's pages would ask
// `/entry-types` and be refused, and the home would say no desk takes requests. The page says
// Workflows is off instead, with its switch.
test('a module page whose needed module is off names that one', () => {
  assert.equal(offModuleOf('desk-home', ['SERVICE_DESK']), 'WORKFLOWS');
  assert.equal(offModuleOf('desk-desks', ['SERVICE_DESK']), 'WORKFLOWS');
  assert.equal(offModuleOf('desk-home', ['SERVICE_DESK', 'WORKFLOWS']), undefined);
  assert.equal(offModuleOf('desk-home', ['WORKFLOWS']), 'SERVICE_DESK', 'its own switch first');
});
