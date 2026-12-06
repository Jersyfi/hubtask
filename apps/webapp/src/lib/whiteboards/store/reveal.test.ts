// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { fitInRoom, fitShown, revealed } from './reveal.ts';

const VIEW = { x: 0, y: 0, zoom: 2, width: 1000, height: 800 };
// The room between the top islands (64 px) and the dock (720 px), the full width.
const ROOM = { left: 0, top: 64, right: 1000, bottom: 720 };

test('an object inside the room leaves the view as it stands', () => {
  assert.equal(revealed(VIEW, { left: 100, top: 100, right: 200, bottom: 200 }, ROOM), undefined);
});

test('an object under the dock is moved up the least way into the room; under the top islands, down (2.4.11)', () => {
  // Its bottom at 760 px stands 40 px below the room's: the view moves 20 board units down.
  assert.deepEqual(revealed(VIEW, { left: 100, top: 300, right: 200, bottom: 380 }, ROOM), { ...VIEW, y: 20 });
  assert.deepEqual(revealed(VIEW, { left: 100, top: 0, right: 200, bottom: 50 }, ROOM), { ...VIEW, y: -32 });
  assert.deepEqual(revealed(VIEW, { left: -50, top: 100, right: 0, bottom: 150 }, ROOM), { ...VIEW, x: -50 });
});

test('an object taller than the room shows its top at the room\'s top', () => {
  assert.deepEqual(revealed(VIEW, { left: 100, top: 100, right: 200, bottom: 500 }, ROOM), { ...VIEW, y: 68 });
});

// §9.1, done: what an import brought is fitted beside the pane that holds its report, not under it.
test('a box fitted in the room lies whole inside it, centred there', () => {
  const view = { x: 0, y: 0, zoom: 1, width: 1200, height: 800 };
  const room = { left: 0, top: 64, right: 800, bottom: 720 };
  const area = { left: 0, top: 0, right: 1000, bottom: 500 };
  const fitted = fitInRoom(view, area, room);
  const screen = (x: number, y: number) => ({ x: (x - fitted.x) * fitted.zoom, y: (y - fitted.y) * fitted.zoom });
  const start = screen(area.left, area.top);
  const end = screen(area.right, area.bottom);
  assert.ok(start.x >= room.left && end.x <= room.right, `x ${start.x}…${end.x} inside ${room.left}…${room.right}`);
  assert.ok(start.y >= room.top && end.y <= room.bottom, `y ${start.y}…${end.y} inside ${room.top}…${room.bottom}`);
  assert.ok(Math.abs((start.x + end.x) / 2 - (room.left + room.right) / 2) < 1, 'centred across the room');
  assert.equal(fitted.width, view.width);
  assert.equal(fitted.height, view.height);
});

/** Where a board box stands on the stage under a view, in stage pixels. */
const onStage = (view: { x: number; y: number; zoom: number }, area: { left: number; top: number; right: number; bottom: number }) => ({
  left: (area.left - view.x) * view.zoom, right: (area.right - view.x) * view.zoom,
  top: (area.top - view.y) * view.zoom, bottom: (area.bottom - view.y) * view.zoom,
});
const ONE = { left: 0, top: 0, right: 160, bottom: 120 };
const MANY = { left: 0, top: 0, right: 2400, bottom: 1600 };
// The stage and the room an import's pane leaves, as the board measures them at each width: a
// pane beside the board at 1440 and 820, a sheet from the foot at 390.
const WIDTHS = [
  { name: '1440', view: { x: 0, y: 0, zoom: 1, width: 1440, height: 836 }, room: { left: 0, top: 112, right: 1020, bottom: 760 } },
  { name: '820', view: { x: 0, y: 0, zoom: 1, width: 820, height: 1116 }, room: { left: 0, top: 112, right: 388, bottom: 1040 } },
  { name: '390', view: { x: 0, y: 0, zoom: 1, width: 390, height: 780 }, room: { left: 0, top: 64, right: 390, bottom: 430 } },
];

/**
 * Where many objects must lie: the room, but where they do not fit there at their own size and
 * the room beside a pane is narrower than half the stage, the whole stage.
 */
const placeFor = (view: { width: number; height: number }, room: { left: number; top: number; right: number; bottom: number }) =>
  (room.right - room.left) * 2 >= view.width ? room : { left: 0, top: room.top, right: view.width, bottom: view.height };

// §9.1, done: "the board opens or stays, fitted to what came in" - at most at its own size, and
// beside the pane wherever it fits there at that size.
for (const { name, view, room } of WIDTHS) {
  test(`at ${name} one object brought in is shown at its own size, never larger, in the room beside the pane`, () => {
    const fitted = fitShown(view, ONE, room);
    assert.equal(fitted.zoom, 1);
    const at = onStage(fitted, ONE);
    assert.ok(at.left >= room.left && at.right <= room.right && at.top >= room.top && at.bottom <= room.bottom, `${JSON.stringify(at)} inside ${JSON.stringify(room)}`);
  });

  test(`at ${name} many objects brought in are shown whole, as large as the room lets them`, () => {
    const fitted = fitShown(view, MANY, room);
    assert.ok(fitted.zoom <= 1 && fitted.zoom >= 0.1, `zoom ${fitted.zoom}`);
    const within = placeFor(view, room);
    const at = onStage(fitted, MANY);
    assert.ok(at.left >= within.left - 0.5 && at.right <= within.right + 0.5 && at.top >= within.top - 0.5 && at.bottom <= within.bottom + 0.5, `${JSON.stringify(at)} inside ${JSON.stringify(within)}`);
  });
}

test('at 1440 what came in stands beside the pane; at 820 the room beside it is too narrow, and the whole stage is used', () => {
  const [wide, narrow] = WIDTHS as [(typeof WIDTHS)[number], (typeof WIDTHS)[number]];
  assert.ok(onStage(fitShown(wide.view, MANY, wide.room), MANY).right <= wide.room.right + 0.5);
  const fitted = fitShown(narrow.view, MANY, narrow.room);
  // Fitted in the 388 px beside the pane it would be drawn at about a sixth of its size.
  assert.ok(fitted.zoom > fitInRoom(narrow.view, MANY, narrow.room).zoom * 1.5, `zoom ${fitted.zoom}`);
  assert.ok(onStage(fitted, MANY).right > narrow.room.right);
});

test('at 390 what came in stands above the sheet, however little room the sheet leaves', () => {
  const phone = WIDTHS[2] as (typeof WIDTHS)[number];
  for (const area of [ONE, MANY]) {
    const at = onStage(fitShown(phone.view, area, phone.room), area);
    assert.ok(at.bottom <= phone.room.bottom + 0.5 && at.top >= phone.room.top - 0.5, `${JSON.stringify(at)} above the sheet at ${phone.room.bottom}`);
  }
  // A taller sheet leaves less than half the stage: the room is still kept.
  const low = { ...phone.room, bottom: 300 };
  assert.ok(onStage(fitShown(phone.view, MANY, low), MANY).bottom <= low.bottom + 0.5);
});

// A sheet that leaves very little height: the margin shrinks with the room, so one note is not
// drawn at a tenth of its size.
test('a room lower than two margins still shows one object large enough to read, inside the room', () => {
  const view = { x: 0, y: 0, zoom: 1, width: 500, height: 350 };
  const room = { left: 0, top: 64, right: 500, bottom: 140 };
  const fitted = fitShown(view, ONE, room);
  assert.ok(fitted.zoom > 0.3, `zoom ${fitted.zoom}`);
  const at = onStage(fitted, ONE);
  assert.ok(at.top >= room.top - 0.5 && at.bottom <= room.bottom + 0.5 && at.left >= room.left && at.right <= room.right, `${JSON.stringify(at)} inside ${JSON.stringify(room)}`);
});

// D-29: *Show the object* on a phone shows the object whole, with air, in the room below the note,
// where moving the least way left it at the stage's edge.
test('at 390 an object at the stage\'s edge is shown whole and away from it in the room below a note', () => {
  const view = { x: 0, y: 0, zoom: 1, width: 390, height: 796 };
  const room = { left: 0, top: 249, right: 390, bottom: 730 };
  const object = { left: 900, top: 200, right: 1060, bottom: 320 };
  const least = revealed({ ...view, x: 600 }, object, room);
  assert.equal(least && onStage(least, object).right, 390, 'the least move leaves the object at the edge');
  const at = onStage(fitShown({ ...view, x: 600 }, object, room), object);
  assert.ok(at.left > room.left && at.right < room.right && at.top > room.top && at.bottom < room.bottom, `${JSON.stringify(at)} inside ${JSON.stringify(room)}`);
});

// D-29: beside a pane that leaves less than half the stage, the whole width is used, but never the
// height above the room: there stand the islands and the note, and the object would lie under them.
test('at 820 beside the pane an object shown in the whole width stays below the room\'s top, under a note', () => {
  const view = { x: 0, y: 0, zoom: 1, width: 820, height: 800 };
  const room = { left: 0, top: 249, right: 388, bottom: 730 };
  for (const area of [MANY, { left: 3000, top: -400, right: 3900, bottom: 200 }]) {
    const fitted = fitShown(view, area, room);
    const at = onStage(fitted, area);
    assert.ok(at.top >= room.top - 0.5, `${JSON.stringify(at)} reaches above the room's top at ${room.top}`);
    assert.ok(at.right > room.right, 'the whole width was not used');
  }
});
