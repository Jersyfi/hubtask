// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What the merge library's bytes look like where the live protocol compares or counts them: a state
 * and a difference with nothing in it, and the protocol's integers up to the largest one JavaScript
 * holds exactly.
 */

import assert from 'node:assert/strict';
import { test } from 'node:test';

import * as decoding from 'lib0/decoding';
import * as encoding from 'lib0/encoding';
import * as Y from 'yjs';

const NOTHING = new Uint8Array([0, 0]);

/** A document holding what `doc` holds, and the difference `doc` then has to it. */
function differenceToACopy(doc: Y.Doc): Uint8Array {
  const copy = new Y.Doc();
  Y.applyUpdate(copy, Y.encodeStateAsUpdate(doc));
  return Y.encodeStateAsUpdate(doc, Y.encodeStateVector(copy));
}

test('an empty document and the difference of two equal ones are two zero bytes', () => {
  assert.deepEqual(Y.encodeStateAsUpdate(new Y.Doc()), NOTHING);
  assert.deepEqual(Y.encodeStateAsUpdate(new Y.Doc(), Y.encodeStateVector(new Y.Doc())), NOTHING);

  // Naming the type an editor binds to writes nothing.
  const bound = new Y.Doc();
  bound.getXmlFragment('default');
  assert.deepEqual(Y.encodeStateAsUpdate(bound), NOTHING);

  const written = new Y.Doc();
  written.getText('t').insert(0, 'Welcome');
  assert.deepEqual(differenceToACopy(written), NOTHING);
  assert.notDeepEqual(Y.encodeStateAsUpdate(written), NOTHING);

  const applied = new Y.Doc();
  let updates = 0;
  applied.on('update', () => { updates += 1; });
  Y.applyUpdate(applied, NOTHING);
  assert.equal(updates, 0, 'applying nothing is an update');
});

test('once anything was deleted, the difference of two equal documents carries every deletion', () => {
  const doc = new Y.Doc();
  doc.getText('t').insert(0, 'Welcome');
  doc.getText('t').delete(0, 3);
  const difference = differenceToACopy(doc);
  assert.notDeepEqual(difference, NOTHING);
  const { structs, ds } = Y.decodeUpdate(difference);
  assert.equal(structs.length, 0, 'the difference holds an item');
  assert.deepEqual([...ds.clients.values()].flat().map(({ clock, len }) => [clock, len]), [[0, 3]]);
});

test('the protocol\'s integers are read exactly up to 2^53 - 1', () => {
  const largest = Number.MAX_SAFE_INTEGER;
  // presentation/realtime writes these bytes (TestTheFramingCarriesTheLargestIntegerAClientHolds).
  const written = new Uint8Array([0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x0f]);
  assert.equal(decoding.readVarUint(decoding.createDecoder(written)), largest);
  for (const value of [0, 127, 128, 2 ** 31 - 1, 2 ** 31, 2 ** 32, 2 ** 52 + 1, largest - 1, largest]) {
    const encoder = encoding.createEncoder();
    encoding.writeVarUint(encoder, value);
    encoding.writeVarUint(encoder, 3);
    const decoder = decoding.createDecoder(encoding.toUint8Array(encoder));
    assert.equal(decoding.readVarUint(decoder), value);
    assert.equal(decoding.readVarUint(decoder), 3, `the value after ${value}`);
    // The other two ways the number travels: a subprotocol's digits and a save's JSON.
    assert.equal(Number(String(value)), value);
    assert.equal((JSON.parse(`{"n":${String(value)}}`) as { n: number }).n, value);
  }
  assert.throws(() => decoding.readVarUint(decoding.createDecoder(new Uint8Array([0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 1]))));
});
