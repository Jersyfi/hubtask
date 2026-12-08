// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Hubs and collections in their own colour and symbol (UC-WRK-33 check 1): offered when creating
// and when editing, from the ten label colours and the symbol set, each option named in words; and
// drawn in the navigation, in the page head and next to entries in lists that mix collections.
// Chromium, over the shared fixture's places of their own, which read back what was written.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { HUB, LOOK_COLLECTION, LOOK_HUB, LOOK_PRIVATE_HUB, PLAIN_COLLECTION, showLooks, signedIn } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());
showLooks();

const LABEL_COLOURS = ['Slate', 'Blue', 'Teal', 'Green', 'Lime', 'Amber', 'Orange', 'Red', 'Magenta', 'Violet'];

/** A navigation row's tile colour, or `null` where it draws its mark without one. */
const tileOf = (page, id) => page.locator(`aside.sidenav [data-id="${id}"] .mark .tile`).first().getAttribute('data-token', { timeout: 2_000 }).catch(() => null);
/** The tile of the hub whose level the sidebar shows, in its head. */
const headTileOf = (page) => page.locator('aside.sidenav .hub .tile').first().getAttribute('data-token', { timeout: 5_000 });
/** The tile a place nobody chose a colour for stands on: every row is drawn on one (the mockup). */
const DEFAULT_TILE = 'blue';

/** Presses an option by its face, the tile a person presses; the radio under it is what is named. */
async function choose(dialog, name) {
  const radio = dialog.getByRole('radio', { name, exact: true });
  await radio.locator('xpath=..').click();
  assert.ok(await radio.isChecked(), name);
}

async function at(browser, width, path) {
  const tab = await signedIn(browser, width, 900);
  await tab.page.goto(`${served.origin}${path}`);
  await tab.page.locator('aside.sidenav').first().waitFor({ state: 'attached', timeout: 15_000 });
  return tab;
}

test('chromium: 1280 px — the navigation draws each place in its own colour, and one nobody chose for on the default tile', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await at(browser, 1280, `/collections/${LOOK_COLLECTION.id}`);
  t.after(() => context.close());

  // The collection shows its hub's level: the hub's tile in the head, each collection on its own.
  const current = page.locator(`aside.sidenav [data-id="${LOOK_COLLECTION.id}"]`);
  await current.waitFor({ timeout: 10_000 });
  assert.equal(await headTileOf(page), 'violet');
  assert.equal(await tileOf(page, LOOK_COLLECTION.id), 'amber');
  assert.equal(await tileOf(page, PLAIN_COLLECTION.id), DEFAULT_TILE, 'a collection nobody chose a colour for');
  // The colour never names the row: its name does.
  assert.equal(await current.getAttribute('aria-current'), 'page');
  assert.match(await current.textContent(), /Clients/);

  // The workspace level: each hub in its colour, a private hub saying so in words.
  await page.locator('aside.sidenav').getByRole('button', { name: 'All hubs' }).click();
  await page.locator(`aside.sidenav [data-id="${HUB.id}"]`).waitFor({ timeout: 5_000 });
  assert.equal(await tileOf(page, LOOK_HUB.id), 'violet');
  assert.equal(await tileOf(page, HUB.id), DEFAULT_TILE, 'a hub nobody chose a colour for');
  assert.equal(await tileOf(page, LOOK_PRIVATE_HUB.id), 'magenta');
  assert.equal(await page.locator(`aside.sidenav [data-id="${LOOK_PRIVATE_HUB.id}"] .badge`).getAttribute('title'), 'Private');

  // The page head: the same mark on its trail, decorative beside the name (the navigation concept's head).
  const head = page.locator('header .breadcrumb li:last-child > .mark');
  assert.equal(await head.getAttribute('aria-hidden'), 'true');
  assert.equal(await head.locator('[data-token]').getAttribute('data-token'), 'amber');
  assert.deepEqual(failures, []);
});

test('chromium: 1280 px — creating a hub offers the ten colours and the symbols by name, and sends the choice', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await at(browser, 1280, '/');
  t.after(() => context.close());

  const sent = [];
  page.on('request', (request) => {
    if (request.method() === 'POST' && request.url().endsWith('/api/v1/containers')) sent.push(request.postDataJSON());
  });

  // A page of its own (ADR-0111), the look open beside the name.
  await page.locator('aside.sidenav').getByRole('button', { name: 'Create hub' }).click();
  await page.waitForURL('**/hubs/new', { timeout: 5_000 });
  const dialog = page.locator('#main [data-create-hub]');
  await dialog.waitFor({ timeout: 5_000 });

  // Rule 3: every colour has a name in words, and "none" comes first.
  const colours = dialog.getByRole('group', { name: 'Colour' }).getByRole('radio');
  assert.deepEqual(await colours.evaluateAll((radios) => radios.map((radio) => radio.getAttribute('aria-label'))), ['No colour', ...LABEL_COLOURS]);
  const symbols = dialog.getByRole('group', { name: 'Symbol' }).getByRole('radio');
  assert.equal(await symbols.first().getAttribute('aria-label'), 'Default symbol');
  assert.ok((await symbols.count()) > 20, 'a set to choose from');
  assert.ok(await dialog.getByRole('radio', { name: 'No colour' }).isChecked(), 'nothing is chosen for the person');

  await dialog.getByRole('textbox', { name: 'Hub name' }).fill('Garden');
  await choose(dialog, 'Teal');
  await choose(dialog, 'Leaf');
  await page.locator('#main').getByRole('button', { name: 'Create hub', exact: true }).click();
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });

  assert.equal(sent.length, 1);
  assert.equal(sent[0].name, 'Garden');
  assert.equal(sent[0].color_token, 'teal');
  assert.equal(sent[0].icon, 'leaf');

  // Read back: the new hub's row and its page head carry the choice.
  await page.getByRole('heading', { name: 'Garden', level: 1 }).waitFor({ timeout: 10_000 });
  assert.equal(await page.locator('header .breadcrumb li:last-child > .mark [data-token]').getAttribute('data-token'), 'teal');
  // The new hub opens on its level, its head on the chosen tile.
  await page.locator('aside.sidenav').getByRole('heading', { name: 'Garden' }).waitFor({ timeout: 5_000 });
  assert.equal(await headTileOf(page), 'teal');
  assert.deepEqual(failures, []);
});

test('chromium: 1280 px — editing changes the colour and the symbol, and "none" clears the colour', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await at(browser, 1280, `/hubs/${LOOK_HUB.id}`);
  t.after(() => context.close());
  await page.getByRole('heading', { name: LOOK_HUB.name, level: 1 }).waitFor({ timeout: 10_000 });

  const sent = [];
  page.on('request', (request) => {
    if (request.method() === 'PATCH' && request.url().endsWith(`/api/v1/containers/${LOOK_HUB.id}`)) sent.push({ ...request.postDataJSON(), ifMatch: request.headers()['if-match'] });
  });

  // The look is changed in the hub's settings, which its menu opens.
  await page.getByRole('button', { name: `Actions for ${LOOK_HUB.name}` }).click();
  await page.getByRole('menuitem', { name: 'Settings' }).click();
  const dialog = page.locator('[data-place-general]');
  await dialog.getByRole('textbox', { name: 'Hub name' }).waitFor({ timeout: 5_000 });
  // It opens on what the hub has now.
  assert.ok(await dialog.getByRole('radio', { name: 'Violet' }).isChecked());
  assert.ok(await dialog.getByRole('radio', { name: 'Briefcase' }).isChecked());

  await choose(dialog, 'No colour');
  await choose(dialog, 'House');
  await page.getByRole('region', { name: 'Unsaved changes' }).getByRole('button', { name: 'Save' }).click();
  await page.waitForFunction(() => !document.querySelector('[data-save-bar][data-open]'), null, { timeout: 5_000 });

  // With the version the settings opened on, so a change that lost a race is refused (ADR-0025).
  assert.equal(sent.length, 1);
  assert.deepEqual({ icon: sent[0].icon, color_token: sent[0].color_token }, { icon: 'house', color_token: null });
  assert.ok(sent[0].ifMatch?.includes(String(LOOK_HUB.version)), sent[0].ifMatch);
  // The hub's head in the sidebar stands on the default tile once no colour is chosen.
  await page.waitForFunction((token) => document.querySelector('aside.sidenav .hub .tile')?.getAttribute('data-token') === token, DEFAULT_TILE, { timeout: 5_000 });
  assert.equal(await page.locator('header .title-mark [data-token]').count(), 0, 'no colour in the head');
  assert.deepEqual(failures, []);
});

// The settings' General previews the pair: the place's mark beside its name follows the colour and
// the symbol chosen below, before anything is saved.
test('chromium: 1280 px — a place\'s General previews its colour and symbol beside the name', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await at(browser, 1280, `/hubs/${LOOK_HUB.id}/settings/general`);
  t.after(() => context.close());
  const general = page.locator('[data-place-general]');
  const name = general.getByRole('textbox', { name: 'Hub name' });
  await name.waitFor({ timeout: 10_000 });
  const mark = general.locator('[data-place-mark] [data-token]');
  assert.equal(await mark.getAttribute('data-token', { timeout: 5_000 }), 'violet', 'the mark beside the name does not show the hub\'s colour');
  const markBox = await general.locator('[data-place-mark]').boundingBox();
  const nameBox = await name.boundingBox();
  assert.ok(Math.abs(markBox.y + markBox.height / 2 - (nameBox.y + nameBox.height / 2)) < 12 && markBox.x + markBox.width <= nameBox.x, 'the mark does not stand beside the name');
  await choose(general, 'Teal');
  await page.waitForFunction(() => document.querySelector('[data-place-general] [data-place-mark] [data-token]')?.getAttribute('data-token') === 'teal', null, { timeout: 5_000 });
  assert.deepEqual(failures, []);
});

// The chosen colour's ring lies on the swatch's own edge: no gap to the colour, nothing drawn past
// its box onto the next swatch, and the symbol row stands a form's field gap below the colours.
test('chromium: 1280 px — the chosen colour is ringed inside its swatch, and the two rows stand apart', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await at(browser, 1280, `/hubs/${LOOK_HUB.id}/settings/general`);
  t.after(() => context.close());
  const general = page.locator('[data-place-general]');
  await general.getByRole('textbox', { name: 'Hub name' }).waitFor({ timeout: 10_000 });
  const look = await general.getByRole('group', { name: 'Colour' }).evaluate((colours) => {
    const chosen = colours.querySelector('label:has(input:checked)');
    const style = getComputedStyle(chosen);
    const symbols = colours.parentElement.querySelector('fieldset:not(:first-child)') ?? colours.nextElementSibling;
    const gap = getComputedStyle(document.documentElement).getPropertyValue('--sp-200').trim();
    return {
      shadows: style.boxShadow.split(/,(?![^(]*\))/).map((each) => each.trim()),
      edge: style.borderTopColor,
      rowGap: symbols.getBoundingClientRect().top - colours.getBoundingClientRect().bottom,
      gap: parseFloat(gap) * (gap.endsWith('rem') ? parseFloat(getComputedStyle(document.documentElement).fontSize) : 1),
    };
  });
  assert.ok(look.shadows.every((each) => each === 'none' || each.includes('inset')), `a ring drawn outside the swatch: ${look.shadows}`);
  assert.notEqual(look.edge, 'rgba(0, 0, 0, 0)', 'the chosen swatch has no ring on its edge');
  assert.equal(Math.round(look.rowGap), Math.round(look.gap), 'the symbol row does not stand a field gap below the colours');
  assert.deepEqual(failures, []);
});

/**
 * How thick the chosen option's ring is and in which colour: its edge, and any inset shadow in the
 * edge's colour laid inside it.
 */
function ringsOf(scope) {
  return scope.evaluate((root) => {
    const ring = (group) => {
      const chosen = [...root.querySelectorAll('fieldset')].find((each) => each.querySelector('legend')?.textContent === group)?.querySelector('label:has(input:checked)');
      const style = getComputedStyle(chosen);
      const inset = style.boxShadow === 'none' ? 0 : style.boxShadow.split(/,(?![^(]*\))/)
        .filter((each) => each.includes('inset') && each.includes(style.borderTopColor))
        .reduce((sum, each) => sum + parseFloat(each.replace(/rgba?\([^)]*\)/, '').trim().split(/\s+/).filter((part) => part !== 'inset')[3] ?? '0'), 0);
      return { width: parseFloat(style.borderTopWidth) + inset, colour: style.borderTopColor, style: style.borderTopStyle };
    };
    const hairline = getComputedStyle(document.documentElement).getPropertyValue('--bw-hairline').trim();
    return { colour: ring('Colour'), symbol: ring('Symbol'), hairline: parseFloat(hairline) };
  });
}

// The chosen colour and the chosen symbol carry one ring: the symbol's hairline in the accent, on
// the page that creates a hub and in a hub's settings (the owner's word, feedback round 2).
test('chromium: 1280 px — the chosen colour and the chosen symbol are ringed alike, a hairline in the accent', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await at(browser, 1280, '/hubs/new');
  t.after(() => context.close());
  const create = page.locator('#main [data-create-hub]');
  await create.waitFor({ timeout: 10_000 });
  await choose(create, 'Teal');
  await choose(create, 'Leaf');
  const general = await signedIn(browser, 1280, 900);
  t.after(() => general.context.close());
  await general.page.goto(`${served.origin}/hubs/${LOOK_HUB.id}/settings/general`);
  const settings = general.page.locator('[data-place-general]');
  await settings.getByRole('textbox', { name: 'Hub name' }).waitFor({ timeout: 10_000 });
  for (const [where, scope] of [['creating a hub', create], ['a hub\'s settings', settings]]) {
    const rings = await ringsOf(scope);
    assert.equal(rings.colour.style, 'solid', `${where}: the chosen colour's ring is ${rings.colour.style}`);
    assert.equal(rings.colour.colour, rings.symbol.colour, `${where}: the two rings differ in colour`);
    assert.equal(rings.colour.width, rings.symbol.width, `${where}: the colour's ring is ${rings.colour.width}px, the symbol's ${rings.symbol.width}px`);
    assert.equal(rings.symbol.width, rings.hairline, `${where}: the ring is ${rings.symbol.width}px, not the hairline's ${rings.hairline}px`);
  }
  assert.deepEqual([...failures, ...general.failures], []);
});

// A swatch's focus ring, drawn outside its edge, keeps clear of the next swatch: the swatches stand
// further apart than the ring reaches.
test('chromium: 1280 px — a focused swatch\'s ring touches no neighbour', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await at(browser, 1280, `/hubs/${LOOK_HUB.id}/settings/general`);
  t.after(() => context.close());
  const colours = page.locator('[data-place-general]').getByRole('group', { name: 'Colour' });
  await colours.getByRole('radio').first().waitFor({ state: 'attached', timeout: 10_000 });
  await colours.getByRole('radio').first().focus();
  await page.keyboard.press('ArrowRight');
  const reach = await colours.evaluate((group) => {
    const focused = group.querySelector('label:has(input:focus-visible)');
    const style = getComputedStyle(focused);
    const out = parseFloat(style.outlineWidth) + parseFloat(style.outlineOffset);
    const box = focused.getBoundingClientRect();
    const next = focused.nextElementSibling.getBoundingClientRect();
    return { out, gap: next.left - box.right };
  });
  assert.ok(reach.out > 0, 'the focused swatch draws no ring');
  assert.ok(reach.gap > reach.out, `the ring reaches ${reach.out}px into a ${reach.gap}px gap`);
  assert.deepEqual(failures, []);
});

test('chromium: 1280 px — Today and search say where each entry lives, in the place’s colour', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await at(browser, 1280, '/');
  t.after(() => context.close());

  // Today names the hub first, in the hub's colour, then the collection in its own
  // (UC-WRK-34 check 1, UC-WRK-33 check 1).
  const mine = page.locator('[data-day]');
  const tokens = (place) => place.locator('[data-token]').evaluateAll((marks) => marks.map((mark) => mark.getAttribute('data-token')));
  const clients = mine.locator('.place', { hasText: LOOK_COLLECTION.name });
  await clients.first().waitFor({ timeout: 10_000 });
  assert.deepEqual(await tokens(clients.first()), ['violet', 'amber']);
  // What is coming up stands folded while something is due sooner (work-surface §6.1).
  const later = mine.getByText('Coming up');
  if (await later.count()) await later.click();
  const invoices = mine.locator('.place', { hasText: PLAIN_COLLECTION.name });
  await invoices.first().waitFor({ timeout: 5_000 });
  assert.deepEqual(await tokens(invoices.first()), ['violet'], 'a collection without a colour draws one');

  await page.goto(`${served.origin}/search`);
  await page.getByRole('combobox', { name: 'Search everything you can see' }).fill('offer');
  // The *Entries* facet is the entry list, whose rows name their place in its colour.
  await page.locator('main nav [data-facet="ENTRY"]').click();
  const hit = page.locator('.place', { hasText: LOOK_COLLECTION.name }).first();
  await hit.waitFor({ timeout: 10_000 });
  assert.equal(await hit.locator('[data-token]').getAttribute('data-token'), 'amber');
  assert.deepEqual(failures, []);
});
