// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { ModuleOption } from '@hubtask/sync-engine';

import { SOURCE } from '../i18n/source.ts';
import { HUB_TOOLS, PRODUCTS } from '../navigation.ts';
import { BASE, allowedWrite, inProductOrder, isAllowed, lockOf, markOf, needsOf, productCodes, standardSetBody, standardSetOf, workspaceOptions } from './catalogue.ts';

const option = (key: string, value: ModuleOption['value'], extra: Partial<ModuleOption> = {}): ModuleOption => ({
  module: 'PLANNING', option: key, setting: `module.planning.${key}`, kind: 'CHOICE', collection: false,
  standard: false, needs: [], value, on: false, source: 'WORKSPACE', ...extra,
});

test('the administration does not list an option each hub decides alone (setModuleOption: Drafts)', () => {
  const drafts = option('drafts', false, { module: 'KNOWLEDGE', kind: 'FLAG' });
  const comments = option('comments', 'ON', { module: 'KNOWLEDGE' });
  assert.deepEqual(workspaceOptions([drafts, comments]).map((each) => each.option), ['comments']);
});

test('an option is allowed while it is ON or AVAILABLE, or a flag that is true (UC-WRK-50 check 9)', () => {
  assert.equal(isAllowed(option('a', 'ON')), true);
  assert.equal(isAllowed(option('a', 'AVAILABLE')), true);
  assert.equal(isAllowed(option('a', 'OFF')), false);
  assert.equal(isAllowed(option('a', true, { kind: 'FLAG' })), true);
  assert.equal(isAllowed(option('a', false, { kind: 'FLAG' })), false);
});

test('allowing an option puts it outside the standard set; a flag is switched as itself', () => {
  assert.equal(allowedWrite({ kind: 'CHOICE' }, true), 'AVAILABLE');
  assert.equal(allowedWrite({ kind: 'CHOICE' }, false), 'OFF');
  assert.equal(allowedWrite({ kind: 'FLAG' }, true), 'ON');
});

test('the standard set holds the allowed choices held ON, and saving names every allowed choice (check 10)', () => {
  const options = [option('estimates', 'ON'), option('sprints', 'AVAILABLE'), option('baselines', 'OFF'), option('public', true, { kind: 'FLAG' })];
  assert.deepEqual(standardSetOf(options), ['estimates']);
  assert.deepEqual(standardSetBody(options, ['sprints']), { options: { estimates: 'AVAILABLE', sprints: 'ON' } });
});

test('a lock above the workspace names its level as a tag and a reason; none without a lock', () => {
  assert.deepEqual(lockOf({ locked_by: 'PLAN' }), { tag: 'app.products.locked_plan', reason: 'app.products.locked_plan_reason' });
  assert.equal(lockOf({ locked_by: 'INSTANCE' })?.tag, 'app.products.locked_installation');
  assert.equal(lockOf({}), undefined);
});

test('a need is named as the reader knows it: an option by its name, a product by its own', () => {
  assert.deepEqual(needsOf({ needs: ['planning.estimates', 'SERVICE_DESK'] }, (code) => code), ['app.products.planning.estimates', 'app.products.service_desk.need']);
  assert.equal(SOURCE[productCodes('SERVICE_DESK').need], 'the Service desk', 'a product needed is not named as #s10f names it');
});

// #s10g, the catalogue the three products screens draw from (UC-WRK-50 check 18): the base's marks,
// and each product's core as the catalogue words it.
test('each product has one mark: #s10g\'s glyph where the icon set has it, the same on its sidebar row', () => {
  const glyphs = { PLANNING: 'gantt', POSTS: 'megaphone', WHITEBOARD: 'frame', SERVICE_DESK: 'headset', ASSETS: 'box', TIME: 'clock' } as const;
  for (const [module, icon] of Object.entries(glyphs)) assert.equal(markOf(module as keyof typeof glyphs).icon, icon, `${module} does not take #s10g's mark`);
  for (const row of [...PRODUCTS, ...HUB_TOOLS]) assert.equal(row.icon, markOf(row.module as Parameters<typeof markOf>[0]).icon, `${row.module}'s sidebar row draws another mark than its card`);
});

// One colour per product, the navigation's. A card's `product` draws the alias token, so the alias
// is followed to the label pair it names.
test('each product\'s card draws the colour of its sidebar row and its head band', () => {
  const tokens = JSON.parse(readFileSync(new URL('../../../../../packages/design-system/tokens/tokens.json', import.meta.url), 'utf8')) as {
    semantic: Record<'light' | 'dark', { product: Record<string, { surface: { $value: string }; ink: { $value: string } }> }>;
  };
  const colourOf = (mark: ReturnType<typeof markOf>, theme: 'light' | 'dark'): string | undefined => {
    if (mark.product === undefined) return mark.colorToken;
    const { surface, ink } = tokens.semantic[theme].product[mark.product]!;
    const surfaceLabel = /^\{semantic\.\w+\.label\.(\w+)\.bg\}$/.exec(surface.$value)?.[1];
    assert.equal(ink.$value, `{semantic.${theme}.label.${surfaceLabel}.fg}`, `product.${mark.product}'s ink and surface are not one label pair`);
    return surfaceLabel;
  };
  for (const row of PRODUCTS) {
    for (const theme of ['light', 'dark'] as const) {
      assert.equal(colourOf(markOf(row.module as Parameters<typeof markOf>[0]), theme), row.color, `${row.module}'s card is not drawn in its sidebar row's ${row.color} (${theme})`);
    }
  }
});

test('the cards carry the catalogue\'s marks and cores (#s10g)', () => {
  assert.deepEqual(BASE.map((each) => [each.key, each.mark.icon, each.mark.colorToken]), [['lists', 'list', 'slate'], ['notes', 'file-text', 'slate']]);
  const core = (key: string) => SOURCE[productCodes(key).core];
  assert.equal(core('POSTS'), 'The product whole — posts, replies, reactions, read confirmations, scheduling; discussion and confirmation chosen per post');
  assert.equal(core('WHITEBOARD'), 'Boards — the live canvas, drawing together, templates, entry cards; history, export, files, backlinks');
});

// S13 finding 7: *Administration → Products* in #s10h's order, whatever order the server answers.
test('the products stand in #s10h\'s order: Workflows, Wiki, Posts, Planning', () => {
  const answered = (['PLANNING', 'KNOWLEDGE', 'AGENTS', 'POSTS', 'WORKFLOWS', 'TIME'] as const).map((module) => ({ module }));
  assert.deepEqual(inProductOrder(answered).map((state) => state.module), ['WORKFLOWS', 'KNOWLEDGE', 'POSTS', 'PLANNING', 'TIME', 'AGENTS']);
});
