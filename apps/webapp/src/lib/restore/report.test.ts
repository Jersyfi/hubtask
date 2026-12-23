// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

// The reasons a restore's report counts under are the server's codes; one without words here is
// shown to the person as the bare code.
test('every reason a restore leaves something out for has words in every language', () => {
  const root = new URL('../../../../../', import.meta.url);
  const source = readFileSync(new URL('core/domain/model/backup/Restore.go', root), 'utf8');
  const reasons = [...source.matchAll(/\bWithheld\w+ = "(\w+)"/gu)].map((found) => found[1]);
  assert.ok(reasons.length >= 6, `read ${reasons.length} reasons`);
  for (const locale of ['en', 'de']) {
    const words = JSON.parse(readFileSync(new URL(`locales/${locale}.json`, root), 'utf8')) as Record<string, string>;
    assert.deepEqual(reasons.filter((reason) => !(`app.restore.withheld_${reason}` in words)), [], locale);
  }
});
