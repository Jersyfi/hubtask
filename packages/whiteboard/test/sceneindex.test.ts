// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import * as Y from 'yjs';

import { Board, SceneIndex, type Element, type Ranked } from '../src/index.ts';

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

const fullSort = (rows: Iterable<Ranked>) =>
  [...rows].sort((a, b) => a.z - b.z || (a.element.id < b.element.id ? -1 : a.element.id > b.element.id ? 1 : 0)).map((row) => row.element.id);

test('keeps drawing order incrementally: after random moves, adds, removals and z changes it equals a full sort', () => {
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
  board.front('a');
  assert.deepEqual(seen.slice(0, 3).map((s) => s.structural), [true, true, true]);
  assert.deepEqual(seen[3], { ids: ['a'], structural: false });
  assert.deepEqual(index.ordered.map((e) => e.id), board.elements().map((e) => e.id));
  // A connector whose end goes stands no more, though its own map was not touched.
  board.doc.getMap('elements').delete('b');
  assert.deepEqual(seen.at(-1), { ids: ['b', 'l'], structural: true });
  assert.deepEqual(index.ordered.map((e) => e.id), board.elements().map((e) => e.id));
  assert.deepEqual(board.elements().map((e) => e.id), ['a']);
});
