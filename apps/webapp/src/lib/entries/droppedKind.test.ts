// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The dialogs that report what a copy or a move left behind build the kind's key in a template
// string (`app.move.dropped_kind.${kind}`), which `make locales` cannot see: every kind the
// contract can answer has its word here, in both languages.

import { test } from 'node:test';
import { readFileSync } from 'node:fs';
import assert from 'node:assert/strict';

import ENGLISH from '../../../../../locales/en.json' with { type: 'json' };
import GERMAN from '../../../../../locales/de.json' with { type: 'json' };

test('every kind of dropped reference the contract names has its word in English and German', () => {
  const contract = readFileSync(new URL('../../../../../api/openapi.yaml', import.meta.url), 'utf8');
  const listed = /DroppedReference:[\s\S]*?kind: \{ type: string, enum: \[([^\]]*)\] \}/u.exec(contract)?.[1] ?? '';
  const kinds = listed.split(',').map((each) => each.trim()).filter(Boolean);
  assert.ok(kinds.length >= 9, `${kinds.length} kinds read from the contract`);
  for (const [language, catalogue] of [['en', ENGLISH], ['de', GERMAN]] as const) {
    const words = catalogue as Record<string, string>;
    for (const kind of kinds) {
      assert.ok(words[`app.move.dropped_kind.${kind}`], `${language} has no word for ${kind}`);
    }
  }
});
