// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// F22 of the owner's first feedback round: *Code* stood on every entry, *Origin* opened onto
// nothing. Each section of the rail stands only where it can hold something.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { railSectionsOf, type RailFacts } from './railsections.ts';

const bare: RailFacts = {
  isDeskEntry: false, triageRows: 0, holdsDetails: false, formGroups: [], emptyFields: 0, modulesOn: [], hasRequester: false, hasOrigin: false,
};
const ids = (facts: Partial<RailFacts>) => railSectionsOf({ ...bare, ...facts }).map((each) => each.id);

test('an entry with nothing to show draws no section, Code and Origin included', () => {
  assert.deepEqual(ids({}), []);
  assert.deepEqual(ids({ code: '0', approvals: '0', goals: '0', modulesOn: ['SERVICE_DESK', 'GOALS'] }), [], 'an empty list read is no section');
  assert.deepEqual(ids({ modulesOn: ['SERVICE_DESK', 'GOALS'] }), [], 'nor one not read yet');
});

test('each section stands where it holds something, in the rail\'s order', () => {
  assert.deepEqual(ids({
    isDeskEntry: true, deadlines: 2, triageRows: 1, holdsDetails: true, formGroups: [{ key: 'acceptance', name: 'Acceptance' }], hasRequester: true,
    modulesOn: ['SERVICE_DESK', 'TIME', 'GOALS'], approvals: '1', goals: '20+', emptyFields: 3, code: '2', hasOrigin: true,
  }), ['deadlines', 'triage', 'details', 'form:acceptance', 'requester', 'approvals', 'time', 'goals', 'more-fields', 'code', 'origin']);
});

test('a ticket\'s deadlines and requester stand only once read with something, and only on a ticket', () => {
  assert.deepEqual(ids({ isDeskEntry: true, deadlines: 0, hasRequester: false }), []);
  assert.deepEqual(ids({ isDeskEntry: false, deadlines: 2, hasRequester: true }), []);
  assert.deepEqual(ids({ isDeskEntry: true, deadlines: 1, hasRequester: true }), ['deadlines', 'requester']);
});

test('a list stands only with its product on; the timer, which holds its own control, wherever Time is on', () => {
  assert.deepEqual(ids({ approvals: '2', goals: '1' }), [], 'products off');
  assert.deepEqual(ids({ modulesOn: ['TIME'] }), ['time']);
  const approvals = railSectionsOf({ ...bare, modulesOn: ['SERVICE_DESK'], approvals: '2' })[0];
  assert.deepEqual(approvals, { id: 'approvals', count: '2', isFolded: true }, 'folded on an entry that is no ticket');
  assert.equal(railSectionsOf({ ...bare, isDeskEntry: true, modulesOn: ['SERVICE_DESK'], approvals: '2' })[0]?.isFolded, false, 'open on a ticket');
});

test('Code stands only with a code link, Origin only with a value AI wrote, More fields only with an empty field', () => {
  assert.deepEqual(railSectionsOf({ ...bare, code: '3' }), [{ id: 'code', count: '3', isFolded: true }]);
  assert.deepEqual(ids({ hasOrigin: true }), ['origin']);
  assert.deepEqual(railSectionsOf({ ...bare, emptyFields: 4 }), [{ id: 'more-fields', count: '4', isFolded: true }]);
});
