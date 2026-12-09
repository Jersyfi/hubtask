// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { box, type Element, type Point } from '@hubtask/whiteboard';

import { boxed, down, moved, resized, resizeFrom, rotateFrom, rotated, scaledPoints, sizedByKey, takesFrame } from './select.ts';
import { down as placeDown, sized } from './place.ts';
import type { PointerInfo, World } from './types.ts';

const NOTE: Element = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100 };
const NEAR: Element = { id: 'n2', kind: 'STICKY', x: 300, y: 3, width: 100, height: 100 };
const LINE: Element = { id: 'c1', kind: 'CONNECTOR', x: 0, y: 0, width: 0, height: 0, from: 'n1', to: 'n2' };
const FRAME: Element = { id: 'f1', kind: 'FRAME', x: -50, y: -50, width: 800, height: 400 };
const byId = new Map([NOTE, NEAR, LINE, FRAME].map((e) => [e.id, e]));

function world(extra: Partial<World> = {}): World {
  return {
    tool: 'select', isWritable: true, spaceHeld: false, isGridOn: false, view: { x: 0, y: 0, zoom: 1, width: 800, height: 600 }, selected: [], shown: [FRAME, NOTE, NEAR],
    hitAt: () => undefined, get: (id) => byId.get(id), all: () => [...byId.values()], carried: (ids) => ids, ...extra,
  };
}
const pointer = (at: Point, shift = false): PointerInfo => ({ id: 1, type: 'mouse', client: at, screen: at, at, shift, ctrl: false, alt: false, button: 0, buttons: 1, time: 0 });

test('a press on an object chooses it, Shift adds it or takes it out, and the choice is dragged', () => {
  assert.deepEqual(down(pointer({ x: 5, y: 5 }), world(), NOTE).effects, [{ kind: 'command', id: 'select.choose', args: { ids: ['n1'] } }]);
  assert.deepEqual(down(pointer({ x: 5, y: 5 }), world({ selected: ['n1'] }), NOTE).effects, [], 'a chosen object stays chosen with the rest');
  assert.deepEqual(down(pointer({ x: 5, y: 5 }, true), world({ selected: ['n2'] }), NOTE).effects[0], { kind: 'command', id: 'select.choose', args: { ids: ['n2', 'n1'] } });
  assert.deepEqual(down(pointer({ x: 5, y: 5 }, true), world({ selected: ['n1', 'n2'] }), NOTE).effects[0], { kind: 'command', id: 'select.choose', args: { ids: ['n2'] } });
  assert.deepEqual(down(pointer({ x: 5, y: 5 }), world(), NOTE).state, { kind: 'move', startX: 5, startY: 5, anchor: 'n1', originX: 0, originY: 0, guides: [], isStill: true });
});

test('a connector is chosen, not dragged; a reader drags nothing', () => {
  assert.equal(down(pointer({ x: 5, y: 5 }), world(), LINE).state, undefined);
  assert.equal(down(pointer({ x: 5, y: 5 }), world({ isWritable: false }), NOTE).state, undefined);
});

test('a frame is taken by its name or its edge band; its body and the empty board draw the selection box', () => {
  const onBody = down(pointer({ x: 500, y: 300 }), world(), FRAME);
  assert.deepEqual([onBody.state?.kind, onBody.effects], ['box', []]);
  const onEdge = down(pointer({ x: -47, y: 100 }), world(), FRAME);
  assert.deepEqual([onEdge.state?.kind, onEdge.effects], ['move', [{ kind: 'command', id: 'select.choose', args: { ids: ['f1'] } }]]);
  const onName = down(pointer({ x: 10, y: -60 }), world(), undefined);
  assert.deepEqual([onName.state?.kind, onName.effects[0]], ['move', { kind: 'command', id: 'select.choose', args: { ids: ['f1'] } }], 'the name above the frame takes it');
  const empty = down(pointer({ x: 900, y: 900 }), world({ selected: ['n1'] }), undefined);
  assert.deepEqual([empty.state?.kind, empty.effects], ['box', [{ kind: 'command', id: 'select.set', args: { ids: [] } }]]);
  const added = down(pointer({ x: 900, y: 900 }, true), world({ selected: ['n1'] }), undefined);
  assert.deepEqual([added.state, added.effects], [{ kind: 'box', from: { x: 900, y: 900 }, to: { x: 900, y: 900 }, base: ['n1'] }, []], 'Shift keeps the choice to add to');
});

test('a finger on the empty board moves it; on an object it chooses and waits for the hold', () => {
  const touch = (at: Point): PointerInfo => ({ ...pointer(at), type: 'touch' });
  const empty = down(touch({ x: 900, y: 900 }), world({ selected: ['n1'] }), undefined);
  assert.deepEqual([empty.state?.kind, empty.state?.kind === 'pan' && empty.state.still, empty.effects], ['pan', { at: { x: 900, y: 900 } }, []]);
  const onNote = down(touch({ x: 5, y: 5 }), world(), NOTE);
  assert.deepEqual([onNote.state, onNote.effects], [
    { kind: 'press', target: 'n1', startX: 5, startY: 5, at: { x: 5, y: 5 }, isArmed: false },
    [{ kind: 'command', id: 'select.choose', args: { ids: ['n1'] } }],
  ]);
});

test('the box chooses what lies wholly in it, with Ctrl what it touches; a connector with both its ends or, with Ctrl, its line', () => {
  const box = (from: Point, to: Point, base: readonly string[] = []) => ({ kind: 'box' as const, from, to, base });
  const chosen = (effects: readonly unknown[]) => (effects[0] as { args?: { ids: string[] } } | undefined)?.args?.ids;
  assert.deepEqual(chosen(boxed(box({ x: -10, y: -10 }, { x: 150, y: 150 }), false, world())), ['n1']);
  assert.deepEqual(chosen(boxed(box({ x: -10, y: -10 }, { x: 410, y: 150 }), false, world())), ['n1', 'n2', 'c1'], 'both ends chosen take their connector');
  assert.deepEqual(chosen(boxed(box({ x: 50, y: 50 }, { x: 150, y: 150 }), false, world())), undefined, 'a note only touched is not chosen');
  assert.deepEqual(chosen(boxed(box({ x: 50, y: 50 }, { x: 150, y: 150 }), true, world())), ['n1', 'f1', 'c1'], 'with Ctrl it is, and the frame and the line it touches');
  assert.deepEqual(chosen(boxed(box({ x: 200, y: 40 }, { x: 250, y: 60 }), true, world())), ['f1', 'c1'], 'the line between the notes crosses the box');
  assert.deepEqual(chosen(boxed(box({ x: 290, y: 0 }, { x: 410, y: 110 }, ['n1']), false, world())), ['n1', 'n2', 'c1'], 'Shift adds to what was chosen');
  assert.deepEqual(boxed(box({ x: 5, y: 5 }, { x: 6, y: 6 }), false, world()), [], 'a click without a drag chooses nothing');
  assert.equal(chosen(boxed(box({ x: -10, y: -10 }, { x: 150, y: 150 }), false, world({ all: () => [{ ...NOTE, locked: true }] })))?.[0], 'n1', 'a locked object is chosen');
});

test('a frame\'s name and edge band take it, its inside does not', () => {
  assert.equal(takesFrame(FRAME, { x: 100, y: -60 }, 1), true);
  assert.equal(takesFrame(FRAME, { x: -45, y: 100 }, 1), true);
  assert.equal(takesFrame(FRAME, { x: -40, y: 100 }, 1), false);
  assert.equal(takesFrame(FRAME, { x: -40, y: 100 }, 0.5), true, 'the band is screen pixels wide');
  assert.equal(takesFrame(FRAME, { x: 100, y: -100 }, 1), false);
});

test('a dragged note lines up with a near one and draws its guide; on the grid it lands on the grid', () => {
  const start = { kind: 'move' as const, startX: 5, startY: 5, anchor: 'n1', originX: 0, originY: 0, guides: [] };
  const aligned = moved(start, { x: 15, y: 6 }, world({ selected: ['n1'] }));
  assert.deepEqual(aligned.effects, [{ kind: 'command', id: 'move.by', args: { ids: ['n1'], dx: 10, dy: 3 } }], 'the top edge does not line up with the near note');
  assert.ok(aligned.state.kind === 'move' && aligned.state.guides.length > 0, 'no guide is drawn');
  const gridded = moved(start, { x: 18, y: 16 }, world({ selected: ['n1'], isGridOn: true }));
  assert.deepEqual(gridded.effects, [{ kind: 'command', id: 'move.by', args: { ids: ['n1'], dx: 20, dy: 20 } }]);
  assert.deepEqual(moved(start, { x: 5, y: 5 }, world({ selected: ['n1'], isGridOn: true })).effects, [], 'a move that lands where it stands writes nothing');
});

test('a resized stroke keeps every point inside its box, as the server asks', () => {
  // Reported: a box rounded to 281 wide while its last point scaled to 281.1.
  assert.deepEqual(scaledPoints([0, 0, 100, 50], { width: 100, height: 50 }, { width: 281, height: 140 }), [0, 0, 281, 140]);
  const stroke: Element = { id: 's1', kind: 'STROKE', x: 0, y: 0, width: 100, height: 50, points: [0, 0, 33.3, 10, 100, 50] };
  const g = resizeFrom('se', [stroke]);
  assert.ok(g && g.kind === 'resize');
  for (const at of [{ x: 281.06, y: 140.4 }, { x: 98.7, y: 47.35 }, { x: 1000.49, y: 3.3 }]) {
    const [effect] = resized(g, at, world());
    assert.ok(effect?.kind === 'command' && effect.id === 'resize.boxes');
    for (const b of effect.args.boxes) {
      (b.points ?? []).forEach((v, i) => assert.ok(v >= 0 && v <= (i % 2 === 0 ? b.width : b.height), `point ${v} lies in ${b.width}×${b.height}`));
    }
  }
});

const commandOf = (effects: readonly { kind: string }[]) => effects.find((e) => e.kind === 'command') as { id: string; args: Record<string, unknown> } | undefined;

test('the turn drags one object round its centre, with Shift in steps of 15°, and writes an angle the server keeps (§5.1)', () => {
  const g = rotateFrom([NOTE], { x: 50, y: -50 });
  assert.ok(g?.kind === 'rotate');
  // From straight above the centre (50, 50) to its end side: a quarter turn.
  let args = commandOf(rotated(g, { x: 150, y: 50 }, false))?.args as { boxes: { id: string; x: number; y: number; rotation: number }[] };
  assert.deepEqual(args.boxes, [{ id: 'n1', x: 0, y: 0, rotation: 90 }]);
  // 20° past the start: free, then with Shift the nearest step, 15°.
  const twenty = { x: 50 + 100 * Math.sin(Math.PI / 9), y: 50 - 100 * Math.cos(Math.PI / 9) };
  args = commandOf(rotated(g, twenty, false))?.args as typeof args;
  assert.equal(args.boxes[0]?.rotation, 20);
  args = commandOf(rotated(g, twenty, true))?.args as typeof args;
  assert.equal(args.boxes[0]?.rotation, 15);
  // Back past the start: a value in [0, 360), never a negative one.
  args = commandOf(rotated(g, { x: -50, y: 50 }, false))?.args as typeof args;
  assert.equal(args.boxes[0]?.rotation, 270);
  assert.equal(rotateFrom([FRAME], { x: 0, y: -100 }), undefined, 'a frame alone turned');
  assert.equal(rotateFrom([{ ...NOTE, locked: true }], { x: 0, y: -100 }), undefined, 'a locked note turned');
});

test('several turn about their common box\'s centre: a frame among them is carried round, not turned', () => {
  const g = rotateFrom([NOTE, { ...FRAME, x: 200, y: 0, width: 100, height: 100 }], { x: 150, y: -100 });
  assert.ok(g?.kind === 'rotate');
  // A half turn about (150, 50): the note goes to x 200, the frame to x 0.
  const args = commandOf(rotated(g, { x: 150, y: 200 }, false))?.args as { boxes: { id: string; x: number; y: number; rotation?: number }[] };
  assert.deepEqual(args.boxes.map((b) => [b.id, Math.round(b.x), Math.round(b.y), b.rotation]), [['n1', 200, 0, 180], ['f1', 0, 0, undefined]]);
});

test('a turned object sized by a grip keeps its opposite corner where it stood (§5.1)', () => {
  const turned: Element = { ...NOTE, width: 200, height: 100, rotation: 90 };
  const g = resizeFrom('se', [turned]);
  assert.ok(g?.kind === 'resize' && g.turn === 90);
  // Turned a quarter, the start corner nw stands at the world point (150, -50); it must stay there.
  const corner = (e: { x: number; y: number; width: number; height: number }) => {
    const c = { x: e.x + e.width / 2, y: e.y + e.height / 2 };
    return { x: Math.round(c.x + e.height / 2), y: Math.round(c.y - e.width / 2) };
  };
  assert.deepEqual(corner(turned), { x: 150, y: -50 });
  // The pointer at the world point the se grip reaches after growing by 50 across and 20 down in the object's frame.
  const args = commandOf(resized(g, { x: 150 - 120, y: -50 + 250 }, world()))?.args as { boxes: { x: number; y: number; width: number; height: number }[] };
  const [after] = args.boxes;
  assert.ok(after);
  // A corner scales the note and its words by one factor (§4.4): the larger, 250 / 200.
  assert.deepEqual([after.width, after.height], [250, 125]);
  assert.equal((after as { text_size?: number }).text_size, 18);
  assert.deepEqual(corner(after), { x: 150, y: -50 }, 'the opposite corner moved');
});

test('a drag carries what moves with the choice, and equal gaps snap and are drawn (§5.5, §5.7)', () => {
  const a: Element = { id: 'a', kind: 'STICKY', x: 0, y: 0, width: 100, height: 80 };
  const b: Element = { id: 'b', kind: 'STICKY', x: 124, y: 0, width: 100, height: 80 };
  const m: Element = { id: 'm', kind: 'STICKY', x: 400, y: 0, width: 100, height: 80 };
  const byKey = new Map([a, b, m].map((e) => [e.id, e]));
  const here = world({ selected: ['m'], shown: [a, b, m], get: (id) => byKey.get(id), carried: (ids) => [...ids, 'held'] });
  const g = { kind: 'move' as const, startX: 450, startY: 40, anchor: 'm', originX: 400, originY: 0, guides: [], ids: here.carried(['m']) };
  // Dropped 3 short of a 24 gap after b (at 251): it snaps to 248 and draws both gaps.
  const step = moved(g, { x: 301, y: 40 }, here);
  assert.deepEqual(commandOf(step.effects)?.args, { ids: ['m', 'held'], dx: -152, dy: 0 });
  assert.ok(step.state.kind === 'move');
  assert.deepEqual(step.state.gaps?.map((each) => each.to - each.from), [24, 24]);
});

test('a frame is drawn by dragging with its tool and keeps the size it was drawn to; a press puts the default (L-6)', () => {
  const g = { kind: 'size' as const, from: { x: 10, y: 20 }, to: { x: 10, y: 20 }, startX: 10, startY: 20 };
  const drawn = commandOf(sized(g, pointer({ x: 410, y: 320 })))?.args;
  assert.deepEqual(drawn, { kind: 'FRAME', at: { x: 10, y: 20 }, box: { x: 10, y: 20, width: 400, height: 300 } });
  assert.deepEqual(commandOf(sized(g, pointer({ x: 12, y: 21 })))?.args, { kind: 'FRAME', at: { x: 10, y: 20 } });
});

test('a table is put by a press at its three by three, or drawn by dragging a rectangle with Insert\'s table (§2.5 place)', () => {
  const press = placeDown(pointer({ x: 10, y: 20 }), world({ tool: 'TABLE' }));
  assert.deepEqual(press?.state, { kind: 'size', from: { x: 10, y: 20 }, to: { x: 10, y: 20 }, startX: 10, startY: 20, isTable: true });
  assert.deepEqual(press?.effects, []);
  const g = press?.state as Extract<NonNullable<typeof press>['state'], { kind: 'size' }>;
  assert.deepEqual(sized(g, pointer({ x: 12, y: 21 })).map((e) => (e.kind === 'command' ? e.id : e.kind)), ['table.put', 'tool.used']);
  assert.deepEqual(commandOf(sized(g, pointer({ x: 12, y: 21 })))?.args, { at: { x: 10, y: 20 } });
  assert.deepEqual(commandOf(sized(g, pointer({ x: -390, y: 320 })))?.args, { at: { x: 10, y: 20 }, box: { x: -390, y: 20, width: 400, height: 300 } });
  assert.equal(placeDown(pointer({ x: 10, y: 20 }), world({ tool: 'TABLE', isWritable: false })), undefined, 'a reader puts nothing');
});

test('a drag sends the pointer\'s distance since the press, however the pressed object stands (a peer or a lock holding it still)', () => {
  // Reported: the press on a frame that never moved threw a note 330 for a drag of 60.
  const held: Element = { id: 'F', kind: 'FRAME', x: 0, y: 0, width: 800, height: 560 };
  const note: Element = { id: 'n', kind: 'STICKY', x: 100, y: 100, width: 100, height: 100 };
  const byKey = new Map([held, note].map((e) => [e.id, e]));
  const here = world({ selected: ['F'], shown: [held, note], get: (id) => byKey.get(id), isGridOn: true });
  let g: Extract<ReturnType<typeof moved>['state'], { kind: 'move' }> = { kind: 'move', startX: 10, startY: 10, anchor: 'F', originX: 0, originY: 0, guides: [], ids: ['F', 'n'] };
  const sent: number[] = [];
  for (let i = 1; i <= 5; i += 1) {
    const step = moved(g, { x: 10 + i * 40, y: 10 }, here);
    g = step.state as typeof g;
    sent.push(Number((commandOf(step.effects)?.args as { dx?: number } | undefined)?.dx ?? 0));
  }
  assert.deepEqual(sent, [40, 40, 40, 40, 40]);
  assert.equal(sent.reduce((a, b) => a + b, 0), 200, 'the moves add up to the pointer\'s way');
  assert.deepEqual(moved(g, { x: 210, y: 10 }, here).effects, [], 'a pointer that stays sends nothing more');
});

test('several scaled together: a turned one scales evenly by the smaller factor and stays in the common box (§5.2)', () => {
  // Reported: a note turned 90° among others, pulled across, grew along its own length and out of the box.
  const other: Element = { id: 'o', kind: 'STICKY', x: 300, y: -50, width: 100, height: 200 };
  for (const rotation of [0, 30, 90]) {
    const t: Element = { id: 't', kind: 'STICKY', x: 0, y: 0, width: 200, height: 100, ...(rotation ? { rotation } : {}) };
    const g = resizeFrom('e', [t, other]);
    assert.ok(g?.kind === 'resize' && g.turn === undefined);
    const wide = g.area.right - g.area.left;
    // The end side pulled to twice the width: across doubled, down unchanged.
    const args = commandOf(resized(g, { x: g.area.left + 2 * wide, y: 0 }, world()))?.args as { boxes: { id: string; x: number; y: number; width: number; height: number }[] };
    const after = args.boxes.find((b) => b.id === 't');
    assert.ok(after);
    const drawn = box({ ...t, ...after });
    const room = { left: g.area.left, right: g.area.left + 2 * wide, top: g.area.top, bottom: g.area.bottom };
    if (rotation === 0) assert.deepEqual([after.width, after.height], [400, 100], 'an unturned note is not stretched across');
    else assert.deepEqual([after.width, after.height], [200, 100], `turned ${rotation}°, the note was not scaled evenly by the smaller factor`);
    assert.ok(drawn.left >= room.left - 1 && drawn.right <= room.right + 1 && drawn.top >= room.top - 1 && drawn.bottom <= room.bottom + 1, `turned ${rotation}°, the note left the common box: ${JSON.stringify([drawn, room])}`);
    // Its centre keeps its share of the common box across.
    const share = (t.x + t.width / 2 - g.area.left) / wide;
    assert.ok(Math.abs((after.x + after.width / 2 - g.area.left) / (2 * wide) - share) < 0.01, `turned ${rotation}°, the centre lost its share`);
  }
});

test('Alt and an arrow grow a turned object where the arrow points, its far side staying (§11.4)', () => {
  // Reported: turned a quarter, Alt+→ grew the unturned box from x, y, so it grew downwards and its centre moved.
  const note: Element = { id: 't', kind: 'STICKY', x: 0, y: 0, width: 200, height: 100 };
  for (const rotation of [0, 90, 180, 270, 30]) {
    const t: Element = rotation ? { ...note, rotation } : note;
    const before = box(t);
    const right = box({ ...t, ...sizedByKey(t, 10, 0) });
    assert.ok(Math.abs(right.left - before.left) < 0.2, `turned ${rotation}°, Alt+→ moved the start side`);
    assert.ok(right.right - before.right > 5, `turned ${rotation}°, Alt+→ did not grow to the end: ${JSON.stringify([before, right])}`);
    assert.ok(Math.abs(right.top - before.top) < 0.2 && Math.abs(right.bottom - before.bottom) < 0.2 || rotation === 30, `turned ${rotation}°, Alt+→ grew across`);
    const down = box({ ...t, ...sizedByKey(t, 0, 10) });
    assert.ok(Math.abs(down.top - before.top) < 0.2 && down.bottom - before.bottom > 5, `turned ${rotation}°, Alt+↓ did not grow downwards`);
  }
  assert.deepEqual(sizedByKey(note, 10, 0), { x: 0, y: 0, width: 210, height: 100 }, 'an unturned note grows from its corner, as before');
  assert.deepEqual(sizedByKey(note, -500, 0).width, 24, 'a note shrank under a handle\'s side');
});

test('a side drag stops at the kind\'s least box: a note 80 × 80, a shape 48 × 32, a text 40 wide (§4.4)', () => {
  const boxOf = (effects: readonly unknown[]) => ((effects[0] as { args: { boxes: { width: number; height: number }[] } }).args.boxes[0]);
  const text: Element = { id: 't', kind: 'TEXT', x: 0, y: 0, width: 240, height: 48, text: 'Was lief gut?' };
  const shape: Element = { id: 's', kind: 'SHAPE', shape: 'ROUNDED', x: 0, y: 0, width: 160, height: 100, text: 'Form' };
  for (const [e, width, height] of [[text, 40, undefined], [NOTE, 80, 80], [shape, 48, 32]] as const) {
    const side = resizeFrom('e', [e]);
    assert.ok(side && side.kind === 'resize');
    assert.equal(boxOf(resized(side, { x: -500, y: 0 }, world()))?.width, width, `${e.kind} width`);
    if (height !== undefined) {
      const foot = resizeFrom('s', [e]);
      assert.ok(foot && foot.kind === 'resize');
      assert.equal(boxOf(resized(foot, { x: 0, y: -500 }, world()))?.height, height, `${e.kind} height`);
    }
    const turnedSide = resizeFrom('e', [{ ...e, rotation: 30 }]);
    assert.ok(turnedSide && turnedSide.kind === 'resize');
    assert.equal(boxOf(resized(turnedSide, { x: -500, y: 0 }, world()))?.width, width, `${e.kind} turned width`);
  }
});

test('a picture resized by a corner keeps its proportion, by its side or with Shift it does not (§8.3)', () => {
  const picture: Element = { id: 'p', kind: 'IMAGE', x: 0, y: 0, width: 300, height: 200, media_id: 'm' };
  const g = resizeFrom('se', [picture]);
  assert.ok(g && g.kind === 'resize');
  const boxOfEffect = (effects: ReturnType<typeof resized>) => (commandOf(effects)?.args as { boxes: { width: number; height: number }[] }).boxes[0]!;
  const kept = boxOfEffect(resized(g, { x: 600, y: 250 }, world()));
  assert.equal(kept.width / kept.height, 1.5);
  const free = boxOfEffect(resized(g, { x: 600, y: 250 }, world(), true));
  assert.deepEqual([free.width, free.height], [600, 250]);
  const side = resizeFrom('e', [picture]);
  assert.ok(side && side.kind === 'resize');
  assert.equal(boxOfEffect(resized(side, { x: 450, y: 0 }, world())).height, 200);
  const turned = resizeFrom('se', [{ ...picture, rotation: 90 }]);
  assert.ok(turned && turned.kind === 'resize');
  const t = boxOfEffect(resized(turned, { x: 400, y: 400 }, world()));
  assert.ok(Math.abs(t.width / t.height - 1.5) < 0.02, `${t.width} × ${t.height}`);
});
