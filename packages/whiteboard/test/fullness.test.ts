// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import * as Y from 'yjs';

import { Board, MAX_ELEMENTS, type Element } from '../src/index.ts';

/** The saved scene's limit, measured as the server stores it (`whiteboards.scene_too_large`). */
const MAX_SCENE_BYTES = 4 * 1024 * 1024;
/** What a live document's snapshot must stay under, leaving room within its 16 MiB frame. */
const LIVE_BUDGET_BYTES = 12 * 1024 * 1024;
const MOVES = 10_000;

/** The stored form's length: compact JSON, empty members left out, as the server encodes it. */
function storedBytes(elements: readonly Element[]): number {
  return Buffer.byteLength(JSON.stringify(elements));
}

/** A deterministic sequence, so that every run measures the same board. */
function sequence(seed: number): () => number {
  let state = seed;
  return () => {
    state = (state * 1103515245 + 12345) % 2147483648;
    return state / 2147483648;
  };
}

/** A note as people write them: a short sentence and a colour, at coordinates with decimals. */
function note(i: number, random: () => number): Element {
  return {
    id: `n${String(i).padStart(19, '0')}`, kind: 'STICKY',
    x: Math.round(random() * 400_000) / 10, y: Math.round(random() * 400_000) / 10, width: 160, height: 160,
    text: 'Book the train early and ask the team who joins in spring', color_token: 'amber',
  };
}

/** A drawn stroke of so many points at the pen's 0.1 precision, relative to its box. */
function stroke(i: number, points: number, random: () => number): Element {
  const line: number[] = [];
  for (let p = 0; p < points; p++) line.push(Math.round(random() * 8000) / 10, Math.round(random() * 6000) / 10);
  return {
    id: `s${String(i).padStart(19, '0')}`, kind: 'STROKE',
    x: Math.round(random() * 400_000) / 10, y: Math.round(random() * 400_000) / 10, width: 800, height: 600,
    color_token: 'blue', points: line, pen: 'PEN',
  };
}

/** A scene of the board's 5,000 objects whose strokes are long enough to fill the size limit. */
function fullScene(notes: number): Element[] {
  const random = sequence(notes + 1);
  const elements: Element[] = [];
  for (let i = 0; i < notes; i++) elements.push(note(i, random));
  const strokes = MAX_ELEMENTS - notes;
  const room = MAX_SCENE_BYTES - storedBytes(elements) - 2 * strokes;
  const withStrokes = (points: number) => {
    const pick = sequence(7);
    return [...elements, ...Array.from({ length: strokes }, (_, i) => stroke(i, points, pick))];
  };
  // The longest strokes that still fit, found by halving between too short and too long.
  let fits = 2;
  let over = Math.ceil(room / strokes / 4);
  while (over - fits > 1) {
    const middle = Math.floor((fits + over) / 2);
    if (storedBytes(withStrokes(middle)) <= MAX_SCENE_BYTES) fits = middle;
    else over = middle;
  }
  return withStrokes(fits);
}

function measure(notes: number): { stored: number; live: number } {
  const scene = fullScene(notes);
  const stored = storedBytes(scene);
  const doc = new Y.Doc();
  const board = new Board(doc);
  assert.ok(board.seed(scene));
  const ids = scene.map((element) => element.id);
  const random = sequence(42);
  for (let i = 0; i < MOVES; i++) {
    board.move([ids[Math.floor(random() * ids.length)] ?? ''], Math.round(random() * 200 - 100), Math.round(random() * 200 - 100));
  }
  return { stored, live: Y.encodeStateAsUpdate(doc).byteLength };
}

const mib = (bytes: number) => (bytes / 1024 / 1024).toFixed(2);

for (const [name, notes] of [
  ['strokes only', 0],
  ['half notes, half strokes', MAX_ELEMENTS / 2],
] as const) {
  test(`a full scene of 4 MiB, ${name}, moved ${MOVES} times, fits the live document with room to spare (UC-CNV-01 check 24)`, (t) => {
    const { stored, live } = measure(notes);
    t.diagnostic(`stored ${stored} bytes (${mib(stored)} MiB), live document ${live} bytes (${mib(live)} MiB)`);
    assert.ok(stored <= MAX_SCENE_BYTES && stored > MAX_SCENE_BYTES * 0.99, `the scene is ${stored} bytes, want just under the limit`);
    assert.ok(live < LIVE_BUDGET_BYTES, `the live document is ${live} bytes, over ${LIVE_BUDGET_BYTES}`);
  });
}

/** The server's bound of one update (`realtime.update_too_large`). */
const MAX_UPDATE_BYTES = 1024 * 1024;
/** What every update of a seed must stay under: half the server's bound. */
const SEED_UPDATE_BUDGET = MAX_UPDATE_BYTES / 2;

/** 5,000 notes whose words are long enough to fill the size limit. */
function fullOfNotes(): Element[] {
  const random = sequence(3);
  const words = (length: number) => 'Book the train early and ask the team who joins in spring. '.repeat(40).slice(0, length);
  const notes = (length: number) => Array.from({ length: MAX_ELEMENTS }, (_, i) => ({ ...note(i, random), text: words(length) }));
  let fits = 1;
  let over = 2000;
  while (over - fits > 1) {
    const middle = Math.floor((fits + over) / 2);
    if (storedBytes(notes(middle)) <= MAX_SCENE_BYTES) fits = middle;
    else over = middle;
  }
  return notes(fits);
}

for (const [name, scene] of [
  ['notes only', () => fullOfNotes()],
  ['strokes only', () => fullScene(0)],
  ['half notes, half strokes', () => fullScene(MAX_ELEMENTS / 2)],
] as const) {
  test(`a full scene of 4 MiB, ${name}, seeds its live document in updates the server takes, in its order`, (t) => {
    const elements = scene();
    const stored = storedBytes(elements);
    assert.ok(stored <= MAX_SCENE_BYTES && stored > MAX_SCENE_BYTES * 0.99, `the scene is ${stored} bytes, want just under the limit`);
    const doc = new Y.Doc();
    const updates: number[] = [];
    doc.on('update', (update: Uint8Array) => updates.push(update.byteLength));
    const board = new Board(doc);
    assert.ok(board.seed(elements));
    const largest = Math.max(...updates);
    t.diagnostic(`stored ${stored} bytes, ${updates.length} updates, the largest ${largest} bytes`);
    assert.ok(largest < SEED_UPDATE_BUDGET, `an update of ${largest} bytes, over ${SEED_UPDATE_BUDGET}`);

    const peer = new Y.Doc();
    Y.applyUpdate(peer, Y.encodeStateAsUpdate(doc));
    assert.deepEqual(new Board(peer).scene(), elements, 'the seeded document is the scene, in its order');
  });
}
