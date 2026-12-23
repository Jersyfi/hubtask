// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Element } from '@hubtask/whiteboard';

import { SHOW_MARGIN } from '../media/place.ts';
import { GRID, PLACE_GAP, boardRoom, clearOf, copiesToName, landAside, landingPoint, placed, steppedAside } from './placing.ts';

const HOW = { shape: 'ELLIPSE' as const, isSnapOn: false, frameName: 'Frame 1' };

test('a placed object stands centred at the press, at its kind\'s size, on the grid\'s step while the grid is on', () => {
  const note = placed('STICKY', { x: 100, y: 100 }, HOW, {}, 'n');
  assert.deepEqual(note, { id: 'n', kind: 'STICKY', x: 20, y: 20, width: 160, height: 160, color_token: 'amber', text: '' });
  const shape = placed('SHAPE', { x: 0, y: 0 }, HOW, { color_token: 'teal' }, 's');
  assert.equal(shape.shape, 'ELLIPSE');
  assert.equal(shape.color_token, 'teal');
  assert.equal(placed('FRAME', { x: 0, y: 0 }, HOW, {}, 'f').text, 'Frame 1');
  const snapped = placed('TEXT', { x: 13, y: 7 }, { ...HOW, isSnapOn: true }, {}, 't');
  assert.ok(snapped.x % GRID === 0 && snapped.y % GRID === 0);
});

test('a thing put without a press lands at the last point in the visible room, else at the room\'s centre (§8.1)', () => {
  const view = { x: 100, y: 50, zoom: 2, width: 800, height: 600 };
  assert.deepEqual(landingPoint(view, { x: 300, y: 200 }), { x: 300, y: 200 });
  assert.deepEqual(landingPoint(view, undefined), { x: 300, y: 200 });
  // 100 + 800 / 2 is the view's far edge: a point beyond it is out of view.
  assert.deepEqual(landingPoint(view, { x: 501, y: 60 }), { x: 300, y: 200 });
  assert.deepEqual(landingPoint(view, { x: 120, y: 40 }), { x: 300, y: 200 });
  // The room the islands and the dock leave: 80 stage px from the top, 520 to the foot.
  const room = { left: 0, top: 80, right: 800, bottom: 520 };
  assert.deepEqual(boardRoom(view, room), { left: 100, top: 90, right: 500, bottom: 310 });
  assert.deepEqual(landingPoint(view, { x: 300, y: 60 }, room), { x: 300, y: 200 }, 'a point under the top islands is no landing');
});

test('a placed box steps aside by its size and the gap until it stands on nothing, nearest first (§5.6)', () => {
  const placing = { left: 0, top: 0, right: 100, bottom: 100 };
  const step = 100 + PLACE_GAP;
  assert.deepEqual(clearOf(placing, []), { dx: 0, dy: 0 });
  assert.deepEqual(clearOf(placing, [{ left: 200, top: 0, right: 300, bottom: 100 }]), { dx: 0, dy: 0 });
  assert.deepEqual(clearOf(placing, [{ left: 50, top: 50, right: 110, bottom: 150 }]), { dx: step, dy: 0 }, 'to the right first');
  // A wall to the right: below.
  assert.deepEqual(clearOf(placing, [{ left: -10, top: 0, right: 1e9, bottom: 100 }]), { dx: 0, dy: step });
});

test('a placed box stays in the visible room: it steps below or to the left where the right is out of view (§8.1)', () => {
  const room = { left: 0, top: 0, right: 400, bottom: 400 };
  const step = 100 + PLACE_GAP;
  // Placed at the room's end, beside what it would stand on: the right is out of view, so below.
  assert.deepEqual(clearOf({ left: 280, top: 0, right: 380, bottom: 100 }, [{ left: 280, top: 0, right: 380, bottom: 100 }], room), { dx: 0, dy: step });
  // Half outside the room, it is first moved inside.
  assert.deepEqual(clearOf({ left: 350, top: -50, right: 450, bottom: 50 }, [], room), { dx: -50, dy: 50 });
  // Every place in the room taken: it stays where it was put, inside the room.
  const full = [{ left: -1e6, top: -1e6, right: 1e6, bottom: 1e6 }];
  const last = clearOf({ left: 380, top: 0, right: 480, bottom: 100 }, full, room);
  assert.deepEqual(last, { dx: -80, dy: 0 });
});

test('a placed box larger than the visible room steps aside as if there were none: it never stays on what it would stand on (§8.1)', () => {
  const room = { left: 0, top: 0, right: 400, bottom: 400 };
  // A PDF's row of pages, wider than the view, put over a picture.
  const row = { left: 0, top: 0, right: 2000, bottom: 300 };
  const moved = clearOf(row, [{ left: 100, top: 100, right: 300, bottom: 250 }], room);
  assert.deepEqual(moved, clearOf(row, [{ left: 100, top: 100, right: 300, bottom: 250 }]));
  assert.notDeepEqual(moved, { dx: 0, dy: 0 });
});

test('a box the visible room has no free place for steps aside on the whole board, never onto what it would stand on (§8.1)', () => {
  const room = { left: 0, top: 0, right: 400, bottom: 300 };
  // The room is covered wholly.
  const covered = [{ left: -50, top: -50, right: 450, bottom: 350 }];
  const placing = { left: 100, top: 100, right: 200, bottom: 200 };
  const { dx, dy } = clearOf(placing, covered, room);
  const moved = { left: placing.left + dx, top: placing.top + dy, right: placing.right + dx, bottom: placing.bottom + dy };
  assert.ok(moved.right <= -50 || moved.left >= 450 || moved.bottom <= -50 || moved.top >= 350, `it stands on the cover at ${JSON.stringify(moved)}`);
});

test('a thing put by an act that finds no free place in the room lands beside it, and the view pans - never zooms - to show it (§8.1)', () => {
  const view = { x: 0, y: 0, zoom: 1, width: 400, height: 300 };
  const room = { left: 0, top: 40, right: 400, bottom: 260 };
  const covered = [{ left: -50, top: -50, right: 450, bottom: 350 }];
  const placing = { left: 100, top: 100, right: 200, bottom: 200 };
  const landed = landAside(placing, covered, view, room);
  const moved = { left: placing.left + landed.dx, top: placing.top + landed.dy, right: placing.right + landed.dx, bottom: placing.bottom + landed.dy };
  assert.ok(moved.right <= -50 || moved.left >= 450 || moved.bottom <= -50 || moved.top >= 350, 'it stands on the cover');
  assert.ok(landed.view, 'the view stays where the thing is out of view');
  assert.equal(landed.view.zoom, 1);
  const shown = boardRoom(landed.view, room);
  assert.ok(moved.left >= shown.left && moved.right <= shown.right && moved.top >= shown.top && moved.bottom <= shown.bottom, `not shown: ${JSON.stringify([moved, shown])}`);
  // A free place in the room: it lands there, and the view stays.
  const free = landAside(placing, [], view, room);
  assert.deepEqual([free.dx, free.dy, free.view], [0, 0, undefined]);
});

test('a thing put by an act at the room\'s edge lands the margin the view keeps inside it, so none of it stands at the edge (§8.1)', () => {
  const view = { x: 0, y: 0, zoom: 2, width: 800, height: 600 };
  const room = { left: 0, top: 40, right: 800, bottom: 520 };
  // Centred on a point 10 pixels inside the room's end: half of it past the edge.
  const placing = { left: 395 - 65, top: 100, right: 395 + 65, bottom: 156 };
  const landed = landAside(placing, [], view, room);
  assert.equal(landed.view, undefined, 'the view moved for a thing the room holds');
  const margin = SHOW_MARGIN / view.zoom;
  assert.equal(placing.right + landed.dx, 400 - margin, 'not the margin inside the room\'s end');
  assert.equal(landed.dy, 0);
});

test('a PDF\'s pages put from their placeholder\'s place step aside from an object already there as one row (§8.1, G-07)', () => {
  const view = { x: 0, y: 0, zoom: 1, width: 1600, height: 900 };
  const picture = { left: 300, top: 0, right: 500, bottom: 200 };
  // The placeholder was laid free of the picture, but the row of two pages is wider than it.
  const row = [
    { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 248, height: 330, text: 'Page 1' },
    { id: 'f2', kind: 'FRAME', x: 288, y: 0, width: 248, height: 330, text: 'Page 2' },
    { id: 'p1', kind: 'IMAGE', x: 24, y: 24, width: 200, height: 282 },
    { id: 'p2', kind: 'IMAGE', x: 312, y: 24, width: 200, height: 282 },
  ] as const satisfies readonly Element[];
  const { elements } = steppedAside(row.map((e) => ({ ...e })), [picture], view);
  const moved = elements.map((e) => ({ left: e.x, top: e.y, right: e.x + e.width, bottom: e.y + e.height }));
  assert.ok(moved.every((b) => b.right <= picture.left || b.left >= picture.right || b.bottom <= picture.top || b.top >= picture.bottom), `a page stands on the picture: ${JSON.stringify(moved)}`);
  // One row still: every object moved by the same step.
  const steps = new Set(elements.map((e, i) => `${e.x - (row[i]?.x ?? 0)},${e.y - (row[i]?.y ?? 0)}`));
  assert.equal(steps.size, 1);
  // Nothing in the way: nothing moves, also where the row stands out of view.
  assert.deepEqual(steppedAside(row.map((e) => ({ ...e })), [], view).elements.map((e) => [e.x, e.y]), row.map((e) => [e.x, e.y]));
  const far = row.map((e) => ({ ...e, x: e.x + 5_000 }));
  assert.deepEqual(steppedAside(far, [picture], view).elements.map((e) => [e.x, e.y]), far.map((e) => [e.x, e.y]), 'an act out of view standing on nothing was moved');
});

test('UC-CNV-08 check 2: a paste names the board\'s own copy where the placing answered one, and leaves the rest', () => {
  const held = new Map<string, Pick<Element, 'id' | 'media_id'>>([
    ['copy', { id: 'copy', media_id: 'upload' }],
    ['same', { id: 'same', media_id: 'picture' }],
  ]);
  const placedObjects = [
    { id: 'copy', media_id: 'own-copy' },
    { id: 'same', media_id: 'picture' },
    { id: 'gone', media_id: 'other-copy' },
    { id: 'note' },
  ];
  assert.deepEqual(copiesToName(placedObjects, (id) => held.get(id)), [{ id: 'copy', media_id: 'own-copy' }]);
});
