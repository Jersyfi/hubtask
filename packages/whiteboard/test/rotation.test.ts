// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { box, cornersOf, ends, hit, normalTurn, toLocal, toSvg, toWorld, turnOf, worldBox, type Element } from '../src/index.ts';

const near = (a: number, b: number) => Math.abs(a - b) < 1e-6;
const note = (rotation?: number): Element => ({ id: 'n', kind: 'STICKY', x: 0, y: 0, width: 200, height: 100, rotation });

test('hits and boxes turned objects: a point in a turned corner, and the world box round the turned corners (§5.1)', () => {
  const turned = note(90);
  // Turned a quarter, the 200 × 100 note stands 100 wide and 200 tall about its centre (100, 50).
  assert.deepEqual(Object.values(worldBox(turned)).map(Math.round), [50, -50, 150, 150]);
  assert.deepEqual(Object.values(box(turned)).map(Math.round), [50, -50, 150, 150], 'box() is not the world box of a turned object');
  // (10, 50) lies on the unturned note, outside the turned one; (100, -40) the other way round.
  assert.equal(hit([note()], { x: 10, y: 50 })?.id, 'n');
  assert.equal(hit([turned], { x: 10, y: 50 }), undefined, 'a point outside the turned note hit it');
  assert.equal(hit([turned], { x: 100, y: -40 })?.id, 'n', 'a point in the turned note\'s corner did not hit it');
  const back = toLocal(turned, toWorld(turned, { x: 5, y: 7 }));
  assert.ok(near(back.x, 5) && near(back.y, 7));
  const [first] = cornersOf(turned);
  assert.ok(near(first.x, 150) && near(first.y, -50), 'the top start corner did not turn clockwise');
});

test('a kind that does not turn stands straight whatever it carries, and an angle is one the server keeps', () => {
  assert.equal(turnOf({ kind: 'FRAME', rotation: 30 }), 0);
  assert.equal(turnOf({ kind: 'IMAGE', rotation: 30 }), 30);
  assert.equal(normalTurn(-15), 345);
  assert.equal(normalTurn(450), 90);
  // Just under a whole turn rounds to 360, which the server refuses: it is 0.
  assert.equal(normalTurn(359.999), 0);
  assert.equal(normalTurn(Number.NaN), 0);
});

test('a connector attached to a turned object ends on its turned outline', () => {
  const turned: Element = { id: 'a', kind: 'SHAPE', x: 0, y: 0, width: 200, height: 40, rotation: 90 };
  const other: Element = { id: 'b', kind: 'STICKY', x: 400, y: 0, width: 100, height: 40 };
  const line: Element = { id: 'c', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0 };
  const [start] = ends(line, new Map([turned, other].map((e) => [e.id, e])));
  // Turned upright the shape is 40 wide about x = 100: the line leaves it at x = 120, not at 200.
  assert.ok(near(start.x, 120) && near(start.y, 20), `the end stands at ${start.x},${start.y}`);
});

test('the export draws a turned object turned about its centre', () => {
  const svg = toSvg([note(30)], { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, title: 't', unavailable: '', colours: { paper: 'paper', surface: 'surface', ink: 'ink', line: 'line', label: () => undefined } });
  assert.match(svg, /<g transform="rotate\(30 100 50\)"><path/);
});
