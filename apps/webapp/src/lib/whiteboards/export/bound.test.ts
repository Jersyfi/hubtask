// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { packageLimitsOf, packageRefusal } from './bound.ts';

const limits = packageLimitsOf({ max_package_entries: 501, max_package_bytes: 128 << 20, max_upload_bytes: 64 << 20, max_board_files: 500 });

test('the bounds are the ones the capabilities name; one not named, or not a positive number, bounds nothing', () => {
  assert.deepEqual(limits, { entries: 501, bytes: 128 << 20, upload: 64 << 20 });
  assert.deepEqual(packageLimitsOf(undefined), { entries: undefined, bytes: undefined, upload: undefined });
  assert.deepEqual(packageLimitsOf({ max_package_entries: '501', max_package_bytes: 0, max_upload_bytes: Number.NaN }), { entries: undefined, bytes: undefined, upload: undefined });
  assert.equal(packageRefusal(packageLimitsOf(undefined), { entries: 10_000, unpacked: 2 ** 40 }), undefined);
});

test('a package past the entries the server reads is refused by its count', () => {
  assert.equal(packageRefusal(limits, { entries: 501, unpacked: 1 }), undefined);
  assert.deepEqual(packageRefusal(limits, { entries: 502, unpacked: 1 }), { kind: 'entries', limit: 501, found: 502 });
});

test('a package past the bytes is refused against the smaller bound it passes: the upload it arrives as, or what is read unpacked', () => {
  assert.equal(packageRefusal(limits, { entries: 2, unpacked: 64 << 20 }), undefined);
  assert.deepEqual(packageRefusal(limits, { entries: 2, unpacked: (64 << 20) + 1 }), { kind: 'bytes', limit: 64 << 20, found: (64 << 20) + 1 });
  const wideUpload = packageLimitsOf({ max_package_bytes: 128 << 20, max_upload_bytes: 256 << 20 });
  assert.deepEqual(packageRefusal(wideUpload, { entries: 2, unpacked: (128 << 20) + 1 }), { kind: 'bytes', limit: 128 << 20, found: (128 << 20) + 1 });
  assert.deepEqual(packageRefusal(limits, { entries: 2, unpacked: 60 << 20, packed: (64 << 20) + 10 }), { kind: 'bytes', limit: 64 << 20, found: (64 << 20) + 10 },
    'the file written is judged by its own size');
});
