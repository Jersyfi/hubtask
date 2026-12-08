// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { culled, hit, type Element, type Viewport } from '@hubtask/whiteboard';

import { beforeLive, coveredFor, savedCovers } from './cover.ts';
import { LiveScene } from './livescene.ts';

function seeded(seed: number): () => number {
  let s = seed;
  return () => {
    s = (s * 1103515245 + 12345) % 2147483648;
    return s / 2147483648;
  };
}

/** A board of every kind the canvas presses on: notes, shapes, frames, strokes and connectors between them. */
function scattered(random: () => number, count: number): Element[] {
  const out: Element[] = [];
  for (let i = 0; i < count; i++) {
    const x = Math.round(random() * 6000);
    const y = Math.round(random() * 4000);
    const pick = i % 7;
    if (pick === 6 && i > 2) {
      out.push({ id: `e${i}`, kind: 'CONNECTOR', from: `e${i - 1}`, to: `e${i - 3}`, route: (['STRAIGHT', 'ELBOW', 'CURVED'] as const)[i % 3], x: 0, y: 0, width: 0, height: 0 });
    } else if (pick === 5) {
      out.push({ id: `e${i}`, kind: 'STROKE', x, y, width: 120, height: 40, points: [0, 0, 60, 40, 120, 0], pen: i % 2 ? 'PEN' : 'HIGHLIGHTER' });
    } else if (pick === 4) {
      out.push({ id: `e${i}`, kind: 'FRAME', x, y, width: 900, height: 600, text: 'Frame' });
    } else {
      out.push({ id: `e${i}`, kind: pick % 2 ? 'SHAPE' : 'STICKY', x, y, width: 160, height: 120, text: `Idea ${i}` });
    }
  }
  return out;
}

test('a press and the culling answer what a pass over every object answers, after changes taken in one by one', () => {
  const random = seeded(5);
  const scene = new LiveScene([], false);
  scene.arrived();
  scene.model.addAll(scattered(random, 600));
  scene.refresh();
  scene.model.observe((ids) => scene.refresh(ids));
  for (let round = 0; round < 40; round++) {
    const all = scene.model.elements();
    const one = all[Math.floor(random() * all.length)] as Element;
    const what = random();
    if (what < 0.4) scene.model.move([one.id], Math.round(random() * 800 - 400), Math.round(random() * 800 - 400));
    else if (what < 0.6) scene.model.remove([one.id]);
    else if (what < 0.8) {
      const z = scene.zFor(one.id, 'front');
      if (z !== undefined) scene.model.setZ(one.id, z);
    }
    else scene.model.add({ id: `n${round}`, kind: 'STICKY', x: Math.round(random() * 6000), y: Math.round(random() * 4000), width: 160, height: 160 });
    const truth = scene.model.elements();
    assert.deepEqual(scene.elements.map((e) => e.id), truth.map((e) => e.id));
    for (let q = 0; q < 30; q++) {
      const point = { x: random() * 6000, y: random() * 4000 };
      assert.equal(scene.hitAt(point)?.id, hit(truth, point)?.id);
    }
    const view: Viewport = { x: random() * 5000, y: random() * 3000, zoom: 0.5 + random(), width: 1440, height: 900 };
    assert.deepEqual(scene.shown(view, 200).map((e) => e.id), culled(truth, view, 200).map((e) => e.id));
  }
  scene.destroy();
});

test('a reader whose board has no live document yet sees the scene as last saved, then the document once it fills', () => {
  const saved: Element[] = [{ id: 's', kind: 'STICKY', x: 0, y: 0, width: 160, height: 160, text: 'Saved' }];
  const scene = new LiveScene(saved, true);
  scene.refresh();
  assert.deepEqual(scene.elements.map((e) => e.id), ['s']);
  assert.equal(scene.hitAt({ x: 10, y: 10 })?.id, 's');
  scene.model.observe((ids) => scene.refresh(ids));
  scene.model.add({ id: 'live', kind: 'SHAPE', x: 500, y: 0, width: 100, height: 100 });
  assert.deepEqual(scene.elements.map((e) => e.id), ['live']);
  assert.equal(scene.hitAt({ x: 10, y: 10 }), undefined);
  scene.destroy();
});

test('once the live document has arrived, a writer\'s board is the document\'s alone, the saved scene not mixed in', () => {
  const scene = new LiveScene([{ id: 's', kind: 'STICKY', x: 0, y: 0, width: 160, height: 160 }], false);
  scene.arrived();
  scene.refresh();
  assert.deepEqual(scene.elements, []);
  scene.destroy();
});

test('before the live document arrives, a writer\'s board is the saved scene with the document\'s own entries on top; after, the document alone', () => {
  const saved: Element[] = [
    { id: 's', kind: 'STICKY', x: 0, y: 0, width: 160, height: 160, text: 'Saved' },
    { id: 't', kind: 'SHAPE', x: 400, y: 0, width: 100, height: 100 },
  ];
  const scene = new LiveScene(saved, false);
  scene.model.observe((ids) => scene.refresh(ids));
  scene.refresh();
  assert.deepEqual(scene.elements.map((e) => e.id), ['s', 't'], 'nothing kept: the saved scene alone');
  assert.equal(scene.holdsSaved, true);
  // Unsent changes kept from an earlier visit, applied before the server answers.
  scene.model.add({ id: 'kept', kind: 'STICKY', x: 10, y: 10, width: 160, height: 160 });
  assert.deepEqual(scene.elements.map((e) => e.id), ['s', 't', 'kept'], 'the kept note on top of the saved scene, which stays drawn');
  assert.equal(scene.holdsSaved, false);
  assert.equal(scene.hitAt({ x: 450, y: 50 })?.id, 't', 'a saved object is still hit');
  assert.equal(scene.hitAt({ x: 20, y: 20 })?.id, 'kept', 'the kept note lies on top');
  assert.equal(scene.stored('s')?.text, 'Saved');
  scene.arrived();
  scene.refresh();
  assert.deepEqual(scene.elements.map((e) => e.id), ['kept'], 'arrived: the document alone');
  scene.destroy();
});

test('a writer\'s board reads the server\'s hand-out once, at its arrival, not once per message; kept entries stay drawn on the saved scene meanwhile', () => {
  const saved: Element[] = Array.from({ length: 4999 }, (_, i) => ({ id: `s${i}`, kind: 'STICKY', x: (i % 100) * 200, y: Math.floor(i / 100) * 200, width: 160, height: 160 }));
  const scene = new LiveScene(saved, false);
  let rebuilds = 0;
  let drawn = scene.elements;
  scene.model.observe((ids) => {
    scene.refresh(ids);
    if (scene.elements !== drawn) rebuilds += 1;
    drawn = scene.elements;
  });
  // Unsent changes kept from an earlier visit, applied before the connection opens.
  scene.model.add({ id: 'kept', kind: 'STICKY', x: 10, y: 10, width: 160, height: 160 });
  assert.equal(rebuilds, 1);
  assert.equal(scene.elements.at(-1)?.id, 'kept', 'the kept note on top of the saved scene');
  scene.handingOut();
  // The snapshot, then each logged change as its own message.
  scene.model.addAll(saved);
  for (let i = 0; i < 499; i++) scene.model.move([`s${i}`], 5, 5);
  assert.equal(rebuilds, 1, 'nothing read again during the hand-out');
  assert.equal(scene.elements.length, 5000, 'the saved scene and the kept note stay drawn');
  assert.equal(scene.byId.get('s0')?.x, 0, 'as saved');
  scene.arrived();
  scene.refresh();
  assert.equal(scene.elements === drawn, false, 'read once at the arrival');
  assert.equal(scene.byId.get('s0')?.x, 5, 'the document as handed out');
  assert.equal(scene.elements.length, 5000);
  scene.destroy();
});

test('UC-CNV-05 check 7: a covered note of another person in the hand-out shows none of its words before the arrival, though the saved scene names no cover', () => {
  const saved: Element[] = [{ id: 's', kind: 'STICKY', x: 0, y: 0, width: 160, height: 160, text: 'Saved' }];
  const scene = new LiveScene(saved, false);
  scene.model.observe((ids) => scene.refresh(ids));
  scene.refresh();
  scene.handingOut();
  // Private mode started since the last save: the live document covers Ada's note, the saved scene names no cover.
  scene.model.addAll(saved);
  scene.session.startPrivate(scene.model, 'ada', 0);
  scene.model.add({ id: 'theirs', kind: 'STICKY', x: 300, y: 0, width: 160, height: 160, text: 'Secret' }, 'ada', true);
  const covers = scene.holdsSaved ? savedCovers(saved) : beforeLive(savedCovers(saved), scene.model);
  assert.equal(scene.byId.has('theirs'), false, 'not drawn before the arrival');
  assert.equal(scene.elements.some((e) => e.text === 'Secret'), false);
  assert.equal(coveredFor(scene.elements, covers, 'me').size, 0);
  scene.arrived();
  scene.refresh();
  assert.equal(scene.byId.get('theirs')?.text, 'Secret');
  assert.deepEqual([...coveredFor(scene.elements, scene.model, 'me')], ['theirs'], 'covered once drawn');
  scene.destroy();
});

test('a frame carries what lies wholly in it, nested frames and theirs, and a line with a free end there; not what only crosses its edge (§5.5)', () => {
  const scene = new LiveScene([
    { id: 'outer', kind: 'FRAME', x: 0, y: 0, width: 1000, height: 800 },
    { id: 'inner', kind: 'FRAME', x: 600, y: 400, width: 300, height: 300 },
    { id: 'in', kind: 'STICKY', x: 40, y: 40, width: 160, height: 120 },
    { id: 'deep', kind: 'STICKY', x: 650, y: 450, width: 100, height: 100 },
    { id: 'across', kind: 'STICKY', x: 950, y: 40, width: 160, height: 120 },
    { id: 'turned', kind: 'STICKY', x: 40, y: 680, width: 200, height: 100, rotation: 90 },
    { id: 'free', kind: 'CONNECTOR', from: 'in', x: 0, y: 0, width: 300, height: 300 },
    { id: 'joined', kind: 'CONNECTOR', from: 'in', to: 'deep', x: 0, y: 0, width: 0, height: 0 },
    { id: 'away', kind: 'CONNECTOR', from: 'in', x: 0, y: 0, width: 3000, height: 0 },
  ], false);
  // Unturned the note lies in the frame; turned it stands 200 tall about (140, 730) and reaches below its foot.
  assert.deepEqual(scene.carried(['outer']).sort(), ['deep', 'free', 'in', 'inner', 'outer']);
  assert.deepEqual(scene.carried(['in']), ['in'], 'a note carried what it does not hold');
  scene.destroy();
});

test('a locked frame carries nothing: what it holds stays with it (§5.4)', () => {
  const scene = new LiveScene([
    { id: 'frame', kind: 'FRAME', x: 0, y: 0, width: 800, height: 560, locked: true },
    { id: 'in', kind: 'STICKY', x: 100, y: 100, width: 100, height: 100 },
  ], false);
  assert.deepEqual(scene.carried(['frame']), ['frame']);
  scene.destroy();
});

test('an object whose words need more height than it stores is drawn, hit and chosen at that height, and nothing is written', () => {
  const scene = new LiveScene([], false);
  scene.arrived();
  scene.model.add({ id: 'small', kind: 'STICKY', x: 0, y: 0, width: 160, height: 100, text: '- 1\n- 2\n- 3\n- 4\n- 5\n- 6\n- 7\n- 8\n- 9\n- 10\n- 11\n- 12' });
  scene.refresh();
  assert.equal(hit(scene.elements, { x: 80, y: 300 }, scene.byId), undefined);
  assert.equal(scene.fit(new Map([['small', 340]])), true);
  assert.equal(scene.byId.get('small')?.height, 340, 'drawn and chosen at the height its words need');
  assert.equal(scene.hitAt({ x: 80, y: 300 })?.id, 'small', 'a press on its last words hits it');
  assert.equal(scene.model.get('small')?.height, 100, 'nothing written');
  assert.equal(scene.stored('small')?.height, 100);
  assert.equal(scene.fit(new Map([['small', 340]])), false, 'the same answer changes nothing');
  // A move taken in keeps the height the words need.
  scene.model.update('small', { x: 20 });
  scene.refresh(new Set(['small']));
  assert.equal(scene.byId.get('small')?.height, 340);
  assert.equal(scene.fit(new Map([['small', undefined]])), true);
  assert.equal(scene.byId.get('small')?.height, 100);
});

test('a reader\'s saved scene answers an object by its id without a pass over every object', () => {
  const saved = scattered(seeded(9), 2000);
  let reads = 0;
  // The scene as a reactive store hands it over: each index read is counted.
  const counted = new Proxy(saved, { get: (target, key, receiver) => { if (typeof key === 'string' && /^\d+$/u.test(key)) reads += 1; return Reflect.get(target, key, receiver); } });
  const scene = new LiveScene(counted, true);
  reads = 0;
  for (const e of saved.slice(-200)) assert.equal(scene.stored(e.id), e);
  assert.equal(scene.fit(new Map(saved.slice(-200).filter((e) => e.kind === 'STICKY').map((e) => [e.id, 400]))), true);
  assert.ok(reads < 2000, `${reads} reads of the saved scene for 200 objects`);
  assert.equal(scene.stored('missing'), undefined);
});
