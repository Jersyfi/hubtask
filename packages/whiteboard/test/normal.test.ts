// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import * as Y from 'yjs';

import { Board, MAX_SIZE, copy, paste, type Element } from '../src/index.ts';

const shape = (id: string, x: number): Element => ({ id, kind: 'SHAPE', shape: 'RECTANGLE', x, y: 0, width: 160, height: 100 });

/** The objects the review found 152,552 units apart: a vector between them passes the server's bound. */
function far(): Board {
  const board = new Board(new Y.Doc());
  board.add(shape('a', 0));
  board.add(shape('b', 152_552));
  return board;
}

test('a connector\'s vector is written within the server\'s size, whoever writes it', () => {
  const board = far();
  board.add({ id: 'c', kind: 'CONNECTOR', from: 'a', to: 'b', x: 160, y: 50, width: 152_392, height: -250_000 });
  assert.deepEqual([board.get('c')?.width, board.get('c')?.height], [MAX_SIZE, -MAX_SIZE]);
  board.update('c', { width: -152_552 });
  assert.equal(board.get('c')?.width, -MAX_SIZE);
});

test('a locked line whose end object goes keeps a free end within the server\'s size and no side for it', () => {
  const board = far();
  board.add({ id: 'c', kind: 'CONNECTOR', from: 'a', to: 'b', from_side: 'RIGHT', to_side: 'LEFT', route: 'ELBOW', locked: true, x: 0, y: 0, width: 0, height: 0 });
  board.remove(['b']);
  const c = board.get('c');
  assert.equal(c?.to, undefined);
  assert.equal(c?.to_side, undefined);
  assert.equal(c?.from_side, 'RIGHT');
  assert.ok(Math.abs(c?.width ?? Infinity) <= MAX_SIZE);
});

test('a sticky note or a shape turned into a card keeps nothing a card does not carry', () => {
  const board = new Board(new Y.Doc());
  board.add({ ...shape('s', 0), stroke_token: 'red', stroke_width: 'THICK', stroke_style: 'DASHED', fill: 'NONE', rotation: 30, text_size: 24, text_align: 'LEFT', text: 'Angebot' });
  board.toCard('s', 'e1');
  const card = board.get('s') as unknown as Record<string, unknown>;
  for (const member of ['shape', 'stroke_token', 'stroke_width', 'stroke_style', 'fill', 'rotation', 'text_size', 'text_align']) {
    assert.equal(card[member], undefined, member);
  }
});

test('a pasted line whose end was not copied is free at the point it was drawn at, without that end\'s side', () => {
  const elements: Element[] = [
    shape('a', 0), shape('b', 400),
    { id: 'c', kind: 'CONNECTOR', from: 'a', to: 'b', from_side: 'RIGHT', to_side: 'LEFT', route: 'ELBOW', x: 0, y: 0, width: 0, height: 0 },
  ];
  const copied = copy(elements, ['a', 'c']);
  const line = copied.elements.find((e) => e.kind === 'CONNECTOR');
  assert.equal(line?.to, undefined);
  assert.equal(line?.to_side, undefined);
  assert.deepEqual([(line?.x ?? 0) + (line?.width ?? 0), (line?.y ?? 0) + (line?.height ?? 0)], [400, 50]);
  const board = new Board(new Y.Doc());
  let n = 0;
  board.addAll(paste(copied, { x: 0, y: 0 }, () => `p${++n}`));
  const pasted = board.elements().find((e) => e.kind === 'CONNECTOR');
  assert.equal(pasted?.to_side, undefined);
  assert.equal(pasted?.from_side, 'RIGHT');
});
