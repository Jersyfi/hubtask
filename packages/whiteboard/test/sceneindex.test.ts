// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import * as Y from 'yjs';

import { Board, SceneIndex, box, drawingOrder, nestedFrameZ, type Element, type Ranked } from '../src/index.ts';

const note = (id: string, x = 0): Element => ({ id, kind: 'STICKY', x, y: 0, width: 160, height: 160, text: id });
const frame = (id: string): Element => ({ id, kind: 'FRAME', x: 0, y: 0, width: 800, height: 560, text: id });

/** A repeatable sequence of numbers in [0, 1), so a failing order can be run again. */
function seeded(seed: number): () => number {
  let s = seed;
  return () => {
    s = (s * 1103515245 + 12345) % 2147483648;
    return s / 2147483648;
  };
}

// Frames first, then the rest, each by z (§3.3).
const layer = (row: Ranked) => (row.element.kind === 'FRAME' ? 0 : 1);
const fullSort = (rows: Iterable<Ranked>) =>
  [...rows].sort((a, b) => layer(a) - layer(b) || a.z - b.z || (a.element.id < b.element.id ? -1 : a.element.id > b.element.id ? 1 : 0)).map((row) => row.element.id);

test('keeps drawing order incrementally: after random moves, adds, removals and z changes it equals a full sort, frames first', () => {
  const random = seeded(7);
  const live = new Map<string, Ranked>();
  for (let i = 0; i < 300; i++) {
    const id = `o${i}`;
    live.set(id, { element: i % 17 === 0 ? frame(id) : note(id, i), z: Math.floor(random() * 50) });
  }
  const index = new SceneIndex([...live.values()]);
  assert.deepEqual(index.ordered.map((e) => e.id), fullSort(live.values()));
  let next = 300;
  for (let round = 0; round < 200; round++) {
    const changed = new Map<string, Ranked | undefined>();
    for (let k = 0; k < 1 + Math.floor(random() * 5); k++) {
      const ids = [...live.keys()];
      const pick = ids[Math.floor(random() * ids.length)] as string;
      const what = random();
      if (what < 0.25) {
        live.delete(pick);
        changed.set(pick, undefined);
      } else if (what < 0.5) {
        const id = `o${next++}`;
        const row = { element: note(id), z: Math.floor(random() * 50) };
        live.set(id, row);
        changed.set(id, row);
      } else if (what < 0.75) {
        const row = { element: { ...(live.get(pick) as Ranked).element, x: random() * 1000 }, z: (live.get(pick) as Ranked).z };
        live.set(pick, row);
        changed.set(pick, row);
      } else {
        const row = { element: (live.get(pick) as Ranked).element, z: Math.floor(random() * 50) };
        live.set(pick, row);
        changed.set(pick, row);
      }
    }
    const before = index.ordered;
    index.apply(changed);
    assert.notEqual(index.ordered, before, 'a flush answers a new array');
    assert.deepEqual(index.ordered.map((e) => e.id), fullSort(live.values()));
    for (const [id, row] of live) {
      assert.equal(index.get(id), row.element);
      assert.equal(index.ordered[index.rankOf(id)]?.id, id);
    }
  }
});

test('an object changed in place keeps its rank, and the others keep their identity', () => {
  const index = new SceneIndex([{ element: note('a'), z: 1 }, { element: note('b'), z: 2 }]);
  const b = index.get('b');
  index.apply(new Map([['a', { element: note('a', 99), z: 1 }]]));
  assert.equal(index.rankOf('a'), 0);
  assert.equal(index.get('a')?.x, 99);
  assert.equal(index.get('b'), b);
  assert.equal(index.rankOf('gone'), -1);
});

test('knows the connectors attached to an object', () => {
  const index = new SceneIndex([
    { element: note('a'), z: 1 }, { element: note('b'), z: 2 },
    { element: { id: 'l', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0 }, z: 3 },
  ]);
  assert.deepEqual(index.connectorsOf('a'), ['l']);
  assert.deepEqual(index.connectorsOf('b'), ['l']);
  index.apply(new Map([['l', undefined]]));
  assert.deepEqual(index.connectorsOf('a'), []);
});

test('the board reports the objects each change touched, and the index follows it to the same order', () => {
  const board = new Board(new Y.Doc());
  const seen: { ids: string[]; structural: boolean }[] = [];
  const index = new SceneIndex(board.entries());
  board.observe((ids, structural) => {
    seen.push({ ids: [...ids].sort(), structural });
    index.apply(new Map([...ids].map((id) => [id, board.entry(id)])));
  });
  board.add(note('a'));
  board.add(note('b'));
  board.add({ id: 'l', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0 });
  board.move(['a'], 10, 0);
  board.setZ('a', new SceneIndex(board.entries()).zFor('a', 'front') as number);
  assert.deepEqual(seen.slice(0, 3).map((s) => s.structural), [true, true, true]);
  assert.deepEqual(seen[3], { ids: ['a'], structural: false });
  assert.deepEqual(index.ordered.map((e) => e.id), board.elements().map((e) => e.id));
  // A connector whose end goes stands no more, though its own map was not touched.
  board.doc.getMap('elements').delete('b');
  assert.deepEqual(seen.at(-1), { ids: ['b', 'l'], structural: true });
  assert.deepEqual(index.ordered.map((e) => e.id), board.elements().map((e) => e.id));
  assert.deepEqual(board.elements().map((e) => e.id), ['a']);
});

test('orders within a layer: to the front, forward past the next that overlaps, backward, to the back; a frame never over a note (§5.6)', () => {
  const rows: Ranked[] = [
    { element: frame('f'), z: 9 },
    { element: note('a', 0), z: 1 },
    { element: note('far', 5000), z: 2 },
    { element: note('b', 100), z: 3 },
    { element: note('c', 120), z: 4 },
  ];
  const index = new SceneIndex(rows);
  assert.deepEqual(index.ordered.map((e) => e.id), ['f', 'a', 'far', 'b', 'c'], 'a frame of a higher z stands over the notes');
  assert.equal(index.zFor('a', 'front'), 5);
  assert.equal(index.zFor('c', 'front'), undefined, 'the top one moved to the top');
  // `far` overlaps nothing: forward passes it for `b`, which `a` overlaps, and lands between `b` and `c`.
  assert.equal(index.zFor('a', 'forward'), 3.5);
  assert.equal(index.zFor('b', 'forward'), 5, 'past the top one it stands one above it');
  assert.equal(index.zFor('c', 'backward'), 2.5);
  assert.equal(index.zFor('a', 'backward'), undefined, 'nothing under it overlaps it');
  assert.equal(index.zFor('c', 'back'), 0);
  // The one frame is the whole of its layer.
  assert.equal(index.zFor('f', 'back'), undefined);
});

test('names the frames that wholly hold a box, nested ones included', () => {
  const outer: Element = { id: 'outer', kind: 'FRAME', x: 0, y: 0, width: 1000, height: 1000 };
  const inner: Element = { id: 'inner', kind: 'FRAME', x: 100, y: 100, width: 400, height: 400 };
  const index = new SceneIndex([{ element: outer, z: 1 }, { element: inner, z: 2 }, { element: note('n', 120), z: 3 }]);
  assert.deepEqual(index.framesHolding({ left: 120, top: 120, right: 280, bottom: 280 }).map((e) => e.id), ['outer', 'inner']);
  assert.deepEqual(index.framesHolding({ left: 450, top: 120, right: 610, bottom: 280 }).map((e) => e.id), ['outer'], 'a box across the inner frame\'s edge lies in it');
});

test('a frame drawn between an outer and an inner frame lies over the outer and under the inner (§3.3)', () => {
  // Reported: O, then I in it, then M round I took the outer frame's z and fell under it by identifier.
  const board = new Board(new Y.Doc());
  board.add({ id: 'O', kind: 'FRAME', x: 0, y: 0, width: 1000, height: 1000 });
  board.add({ id: 'I', kind: 'FRAME', x: 400, y: 400, width: 100, height: 100 });
  const middle: Element = { id: 'M', kind: 'FRAME', x: 300, y: 300, width: 300, height: 300 };
  board.add(middle);
  const z = nestedFrameZ(box(middle), board.entries().filter((row) => row.element.id !== 'M'));
  assert.equal(z, 1.5);
  board.setZ('M', z as number);
  assert.deepEqual(board.elements().map((e) => e.id), ['O', 'M', 'I']);
  // Round nothing it is put on top, as any new object.
  assert.equal(nestedFrameZ({ left: 2000, top: 0, right: 2100, bottom: 100 }, board.entries()), undefined);
  // Round the outer frame it goes under all.
  assert.equal(nestedFrameZ({ left: -10, top: -10, right: 1100, bottom: 1100 }, board.entries()), 0);
});

test('forward and backward change the drawn order between objects of equal z (§5.6)', () => {
  // Reported: three at the same z, Forward on the first wrote a z that changed nothing.
  const board = new Board(new Y.Doc());
  for (const id of ['a', 'b', 'c']) board.add(note(id));
  for (const id of ['a', 'b', 'c']) board.setZ(id, 5);
  const order = () => board.elements().map((e) => e.id).join('');
  assert.equal(order(), 'abc');
  const up = new SceneIndex(board.entries()).zFor('a', 'forward');
  assert.ok(up !== undefined && up > 5, `forward wrote ${up}`);
  board.setZ('a', up);
  assert.equal(order(), 'bca', 'forward did not move a past its tied neighbours');
  const down = new SceneIndex(board.entries()).zFor('a', 'backward');
  assert.ok(down !== undefined);
  board.setZ('a', down);
  assert.equal(order(), 'abc', 'backward did not move a under its tied neighbours');
  assert.equal(new SceneIndex(board.entries()).zFor('a', 'backward'), undefined, 'the lowest one is given a z');
});

test('a saved scene is drawn as the board draws it: frames first, the rest in their saved order (§3.3)', () => {
  // Reported: the embed and the thumbnails drew a frame saved after its notes over them.
  const saved = [note('b'), note('a'), frame('f'), note('c')];
  assert.deepEqual(drawingOrder(saved).map((e) => e.id), ['f', 'b', 'a', 'c']);
  const board = new Board(new Y.Doc());
  board.seed(saved);
  assert.deepEqual(board.elements().map((e) => e.id), drawingOrder(saved).map((e) => e.id), 'the board and a picture of it draw in different orders');
});
