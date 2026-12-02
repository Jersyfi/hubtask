// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { actLayout, panToShow, shortOf, viewAfterPut, standing, GRID_GAP, PAGE_FRAME_GAP, PAGE_FRAME_PAD, gridOf, kindOfFile, linesOf, pageFileName, pagesRow, pictureBox } from './place.ts';

test('a file is a picture by the five picture types, a PDF asks, everything else is a card - a HEIC photo too', () => {
  for (const type of ['image/png', 'image/jpeg', 'image/gif', 'image/webp', 'image/svg+xml']) assert.equal(kindOfFile(type), 'picture', type);
  assert.equal(kindOfFile('application/pdf'), 'pdf');
  for (const type of ['image/heic', 'video/mp4', 'text/plain', '']) assert.equal(kindOfFile(type), 'file', type);
});

test('a picture keeps its proportion, its longer side at most 480 and no side under 48; without a size 320 × 200', () => {
  assert.deepEqual(pictureBox({ width: 3000, height: 2000 }), { width: 480, height: 320 });
  assert.deepEqual(pictureBox({ width: 600, height: 800 }), { width: 360, height: 480 });
  assert.deepEqual(pictureBox({ width: 200, height: 100 }), { width: 200, height: 100 });
  assert.deepEqual(pictureBox({ width: 4000, height: 100 }), { width: 480, height: 48 });
  assert.deepEqual(pictureBox(undefined), { width: 320, height: 200 });
  assert.deepEqual(pictureBox({ width: 0, height: 0 }), { width: 320, height: 200 });
});

test('several things put at once stand as a grid of ceil(√n) columns centred at the point, 24 apart, in their order', () => {
  const sizes = [{ width: 100, height: 50 }, { width: 200, height: 100 }, { width: 100, height: 100 }, { width: 50, height: 50 }, { width: 100, height: 100 }];
  const at = { x: 0, y: 0 };
  const centres = gridOf(sizes, at);
  // Three columns (ceil √5), two rows; the first row's tallest is 100.
  assert.equal(new Set(centres.slice(0, 3).map((c) => c.y)).size, 1);
  assert.ok(centres[3]!.y > centres[0]!.y);
  assert.equal(centres[3]!.x, centres[0]!.x);
  // No two boxes overlap and neighbours keep at least the gap.
  const boxes = centres.map((c, i) => ({ left: c.x - sizes[i]!.width / 2, right: c.x + sizes[i]!.width / 2, top: c.y - sizes[i]!.height / 2, bottom: c.y + sizes[i]!.height / 2 }));
  for (let i = 0; i < boxes.length; i += 1) for (let j = i + 1; j < boxes.length; j += 1) {
    const a = boxes[i]!; const b = boxes[j]!;
    assert.ok(a.right + GRID_GAP <= b.left + 0.5 || b.right + GRID_GAP <= a.left + 0.5 || a.bottom + GRID_GAP <= b.top + 0.5 || b.bottom + GRID_GAP <= a.top + 0.5, `${i} and ${j} apart`);
  }
  // Centred: the grid's middle is the point.
  const left = Math.min(...boxes.map((b) => b.left)); const right = Math.max(...boxes.map((b) => b.right));
  assert.ok(Math.abs((left + right) / 2) <= 1);
  assert.deepEqual(gridOf([{ width: 10, height: 10 }], { x: 5, y: 7 }), [{ x: 5, y: 7 }]);
});

test('a PDF\'s pages stand in a row, each picture in a frame 24 larger on every side, 40 apart, frames first', () => {
  let n = 0;
  const laid = pagesRow([{ mediaId: 'a', width: 1200, height: 1697 }, { mediaId: 'b', width: 1200, height: 1697 }], { x: 10, y: 20 }, (k) => `Page ${k}`, () => `id${(n += 1)}`);
  const frames = laid.filter((e) => e.kind === 'FRAME');
  const pictures = laid.filter((e) => e.kind === 'IMAGE');
  assert.deepEqual(laid.slice(0, 2).map((e) => e.kind), ['FRAME', 'FRAME']);
  assert.deepEqual(frames.map((f) => f.text), ['Page 1', 'Page 2']);
  assert.equal(pictures[0]!.height, 480);
  assert.equal(frames[0]!.width, pictures[0]!.width + 2 * PAGE_FRAME_PAD);
  assert.equal(pictures[0]!.x - frames[0]!.x, PAGE_FRAME_PAD);
  assert.equal(frames[1]!.x - (frames[0]!.x + frames[0]!.width), PAGE_FRAME_GAP);
  assert.equal(frames[1]!.y, frames[0]!.y);
  assert.deepEqual(pictures.map((p) => p.media_id), ['a', 'b']);
});

test('a page\'s file is named after the PDF and its number', () => {
  assert.equal(pageFileName('Brief.PDF', 3, (n) => `Page ${n}`), 'Brief – 3.jpg');
  // A PDF named only ".pdf" names its pages in the reader's words.
  assert.equal(pageFileName('.pdf', 2, (n) => `Seite ${n}`), 'Seite 2.jpg');
});

test('a plain text pasted is one note per line; empty lines are none, and the reading stops past its bound', () => {
  assert.deepEqual(linesOf('one\r\n\n  two  \nthree\n', 10), ['one', 'two', 'three']);
  // A lone carriage return, as an older system ends a line, ends one too.
  assert.deepEqual(linesOf('one\rtwo\r\rthree', 10), ['one', 'two', 'three']);
  assert.equal(linesOf('a\nb\nc\nd', 2).length, 3);
});

test('an act fits by its objects and its files; objects are said first; an unknown limit fits everything', () => {
  const room = { objects: 10, files: 3, mostObjects: '5,000', mostFiles: '200' };
  assert.equal(shortOf(room, { objects: 10, files: 3 }), undefined);
  assert.equal(shortOf(room, { objects: 11, files: 4 }), 'objects');
  assert.equal(shortOf(room, { objects: 2, files: 4 }), 'files');
  // A PDF of 50 pages: a frame and a picture each.
  assert.equal(shortOf({ ...room, objects: 99, files: 50 }, { objects: 100, files: 50 }), 'objects');
  assert.equal(shortOf({ ...room, objects: Infinity, files: Infinity }, { objects: 1e6, files: 1e6 }), undefined);
});

test('an act is laid out where it lands at the board\'s zoom: the view stays where the act shows, and only pans where it cannot (§8.1)', () => {
  const view = { x: 0, y: 0, zoom: 1, width: 1440, height: 900 };
  const room = { left: 0, top: 60, right: 1440, bottom: 820 };
  const least = { width: 220, height: 80 };
  const still = actLayout([{ width: 300, height: 200 }], { x: 700, y: 400 }, { view, room, least, aside: () => ({ dx: 0, dy: 0 }) });
  assert.equal(still.view, undefined);
  assert.deepEqual(still.centres, [{ x: 700, y: 400 }]);
  // Six large pictures at a phone's width: fewer columns, the zoom kept, the view panned only as far as it must.
  const phone = { x: 0, y: 0, zoom: 1, width: 390, height: 760 };
  const narrow = { left: 0, top: 56, right: 390, bottom: 680 };
  const six = Array.from({ length: 6 }, () => ({ width: 480, height: 320 }));
  const laid = actLayout(six, { x: 195, y: 360 }, { view: phone, room: narrow, least, aside: () => ({ dx: 0, dy: 0 }) });
  // ceil(√6) is 3 columns; at 390 px wide not even two pass, so one.
  assert.equal(new Set(laid.centres.map((c) => c.x)).size, 1, 'one column');
  assert.ok(laid.view, 'the view moves');
  assert.equal(laid.view.zoom, 1, 'the zoom is kept');
  // Twelve files far out (20 %): placeholders at least 220 × 80 screen px never stand on each other, the zoom stays.
  const far = { x: 0, y: 0, zoom: 0.2, width: 1440, height: 900 };
  const twelve = Array.from({ length: 12 }, (_, i) => (i % 3 === 0 ? { width: 480, height: 48 } : { width: 240, height: 184 }));
  const out = actLayout(twelve, { x: 3000, y: 2000 }, { view: far, room: boardScreen(far), least, aside: () => ({ dx: 0, dy: 0 }) });
  assert.ok(out.view === undefined || out.view.zoom === 0.2, 'no zoom for a drop');
  const shown = out.centres.map((c) => ({ left: (c.x - far.x) * 0.2 - 110, right: (c.x - far.x) * 0.2 + 110, top: (c.y - far.y) * 0.2 - 40, bottom: (c.y - far.y) * 0.2 + 40 }));
  for (let i = 0; i < shown.length; i += 1) for (let j = i + 1; j < shown.length; j += 1) {
    const a = shown[i]!; const b = shown[j]!;
    assert.ok(a.right <= b.left + 0.5 || b.right <= a.left + 0.5 || a.bottom <= b.top + 0.5 || b.bottom <= a.top + 0.5, `placeholders ${i} and ${j} overlap`);
  }
  // Five wide pictures at 100 % on a desktop: ceil(√5) is 3 columns, 1,488 wide, past the room's
  // 1,440; two columns show all five, so two it is, and the view stays.
  const wide = Array.from({ length: 5 }, () => ({ width: 480, height: 200 }));
  const five = actLayout(wide, { x: 700, y: 440 }, { view, room, least, aside: () => ({ dx: 0, dy: 0 }) });
  assert.equal(new Set(five.centres.map((c) => c.x)).size, 2, 'two columns');
  assert.equal(five.view, undefined);
  for (const [i, c] of five.centres.entries()) {
    assert.ok(c.x - 240 >= room.left && c.x + 240 <= room.right && c.y - 100 >= room.top && c.y + 100 <= room.bottom, `picture ${i + 1} out of view`);
  }
  // An act that shows where it lands keeps the view, however far out the board is.
  assert.equal(out.view, undefined);
  // Stepped aside out of view, the act is shown where it went by a pan alone.
  const moved = actLayout([{ width: 300, height: 200 }], { x: 700, y: 400 }, { view, room, least, aside: () => ({ dx: 5000, dy: 0 }) });
  assert.deepEqual(moved.centres, [{ x: 5700, y: 400 }]);
  assert.ok(moved.view && moved.view.zoom === 1 && (5700 + 150 - moved.view.x) <= room.right && (5700 - 150 - moved.view.x) >= room.left, 'panned to show the act');
});

test('the view is panned as little as shows an act: not at all where it shows, its start where it is larger than the room', () => {
  const view = { x: 0, y: 0, zoom: 1, width: 1000, height: 800 };
  const room = { left: 0, top: 0, right: 1000, bottom: 800 };
  assert.equal(panToShow({ left: 100, top: 100, right: 400, bottom: 300 }, view, room), undefined);
  // Out to the right by 200: moved 200 and the margin, no more.
  const right = panToShow({ left: 900, top: 100, right: 1200, bottom: 300 }, view, room);
  assert.equal(right?.x, 224);
  assert.equal(right?.y, 0);
  // A row longer than the room whose start shows: the view stays.
  assert.equal(panToShow({ left: 200, top: 100, right: 6000, bottom: 600 }, view, room), undefined);
  // Its start out of view: its start brought in.
  const row = panToShow({ left: 3000, top: 100, right: 9000, bottom: 600 }, view, room);
  assert.equal(row?.x, 3000 - 24);
  assert.equal(row?.zoom, 1);
});

function boardScreen(v: { width: number; height: number }) {
  return { left: 0, top: 60, right: v.width, bottom: v.height - 80 };
}

test('a placeholder stands centred on its box, at least its least size at the zoom, so the next act steps aside from it', () => {
  assert.deepEqual(standing({ x: 0, y: 0, width: 480, height: 320 }, { width: 220, height: 80 }, 1), { left: 0, top: 0, right: 480, bottom: 320 });
  // Far out (25 %), a small box's placeholder takes 880 × 320 board units round its centre.
  assert.deepEqual(standing({ x: 0, y: 0, width: 200, height: 100 }, { width: 220, height: 80 }, 0.25), { left: -340, top: -110, right: 540, bottom: 210 });
});

test('an act put where its placeholders stood: the view pans to show what sticks out while the person looks at it, and stays where they panned away (§8.1)', () => {
  const view = { x: 0, y: 0, zoom: 1, width: 1000, height: 800 };
  const room = { left: 0, top: 60, right: 1000, bottom: 720 };
  // A PDF's row whose first page reaches past the room's foot: panned down as little as shows its start.
  const row = viewAfterPut({ left: 200, top: 400, right: 6000, bottom: 900 }, view, room);
  assert.ok(row && row.y > 0 && row.x === 0 && row.zoom === 1, JSON.stringify(row));
  // Wholly in view: nothing moves.
  assert.equal(viewAfterPut({ left: 200, top: 200, right: 400, bottom: 400 }, view, room), undefined);
  // The person panned away while it uploaded: it lands out of view and the view stays.
  assert.equal(viewAfterPut({ left: 3000, top: 200, right: 3400, bottom: 400 }, view, room), undefined);
});
