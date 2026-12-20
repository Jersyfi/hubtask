// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { heldByNewer } from './heldbynewer.ts';

const scene = [{ id: 'a', kind: 'STICKY' }, { id: 'b', kind: 'HOLOGRAM' }];
const unknown = (at: number) => ({ detailCode: 'whiteboards.element_kind_unknown', fieldErrors: [{ path: `/elements/${at}/kind`, code: 'whiteboards.element_kind_unknown' }] });

test('a save refused for an object of a newer kind names that object (D-29)', () => {
  assert.deepEqual(heldByNewer(unknown(1), scene), { id: 'b' });
});

test('a kind this client knows refused as unknown is no newer object: a failed save as any', () => {
  assert.equal(heldByNewer(unknown(0), scene), undefined);
  assert.equal(heldByNewer(unknown(5), scene), undefined);
});

test('a newer release refusing scene version 2 names the first object of a newer kind, or none', () => {
  assert.deepEqual(heldByNewer({ detailCode: 'whiteboards.scene_version_old' }, scene), { id: 'b' });
  assert.deepEqual(heldByNewer({ detailCode: 'whiteboards.scene_version_old' }, [{ id: 'a', kind: 'STICKY' }]), {});
});

test('any other refusal is not held by a newer version', () => {
  assert.equal(heldByNewer({ detailCode: 'whiteboards.scene_too_large', fieldErrors: [{ path: '/elements', code: 'whiteboards.scene_too_large' }] }, scene), undefined);
  assert.equal(heldByNewer({}, scene), undefined);
});
