// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: one picture per mark (design-system.md §4, wave 1), walked in the built
// workbench under the product's `style-src 'self'`. A Checkbox's box and a Radio's ring are as tall
// as a Switch's track at md and the space step under it at sm, whole boxes; focus turns the
// picture's own edge into the focus colour, from the input and from a row that hosts it; a
// RadioItem group across a table's rows walks with the arrows; a Menu's choices are heard as
// radio and checkbox items, a checkbox item leaving the menu open, and a sheet groups its radio
// items as the menu does; a RadioItem row of a pick list is pressed anywhere and walks with the
// arrows; filter chips stand one height per size, a single choice moves with the arrows, one whose
// press acts at once does not, and a row kept to one line scrolls sideways.
// Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { chromium } from 'playwright';

import { serve } from './serve.mjs';

const WORKBENCH = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'packages', 'design-system', 'dist', 'workbench');

async function withStory(story, walk, context = {}) {
  assert.ok(existsSync(join(WORKBENCH, 'index.html')), 'no built workbench: run `make workbench-build` first');
  const server = await serve(WORKBENCH, { headers: { 'content-security-policy': "style-src 'self'" } });
  const browser = await chromium.launch().catch(async (error) => { await server.close(); throw error; });
  try {
    const page = await browser.newPage({ viewport: { width: 1280, height: 900 }, ...context });
    await page.goto(`${server.origin}/?story=${story}`);
    await walk(page);
  } finally {
    await browser.close();
    await server.close();
  }
}

/** The picture drawn beside an input: its box and its edge. */
const pictureOf = (control) => control.evaluate((input) => {
  const mark = input.parentElement.querySelector('.check-mark, .radio-mark');
  const box = mark.getBoundingClientRect();
  const style = getComputedStyle(mark);
  return { width: box.width, height: box.height, edge: style.borderTopColor, inset: style.boxShadow, sizing: style.boxSizing };
});

/** The focus colour, resolved as the browser paints it. */
const focusColour = (page) => page.evaluate(() => {
  const probe = document.createElement('span');
  probe.style.color = 'var(--focus-ring)';
  document.querySelector('.host')?.append(probe);
  const colour = getComputedStyle(probe).color;
  probe.remove();
  return colour;
});

const settled = (page) => page.waitForFunction(() => document.getAnimations().filter((each) => each instanceof CSSTransition).every((each) => each.playState !== 'running'));

test('chromium: a box and a radio are whole boxes as tall as a switch\'s track at md, the space step at sm', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-1-forms-checkbox--every', async (page) => {
    const track = await page.getByRole('switch', { name: 'A switch' }).evaluate((input) => input.parentElement.querySelector('.track').getBoundingClientRect().height);
    const md = await pictureOf(page.getByRole('checkbox', { name: 'A box' }));
    assert.equal(md.sizing, 'border-box');
    assert.deepEqual([md.width, md.height], [track, track], `the md box is ${md.width}×${md.height}, the track ${track} tall`);
    const sm = await pictureOf(page.getByRole('checkbox', { name: 'Off', exact: true }).nth(1));
    assert.deepEqual([sm.width, sm.height], [16, 16], `the sm box is ${sm.width}×${sm.height}`);
  });
  await withStory('wave-1-forms-radio--states', async (page) => {
    const md = await pictureOf(page.getByRole('group', { name: 'Repeat (md)' }).getByRole('radio').first());
    const sm = await pictureOf(page.getByRole('group', { name: 'Repeat (sm)' }).getByRole('radio').first());
    assert.deepEqual([md.width, md.height, sm.width, sm.height], [20, 20, 16, 16], `the rings are ${JSON.stringify({ md, sm })}`);
  });
});

test('chromium: focus turns the picture\'s own edge into the focus colour, from the input and from a hosting row', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-1-forms-checkbox--every', async (page) => {
    const ring = await focusColour(page);
    const box = page.getByRole('checkbox', { name: 'On', exact: true }).first();
    await page.getByRole('checkbox', { name: 'Off', exact: true }).first().focus();
    await page.keyboard.press('Tab');
    await settled(page);
    const focused = await pictureOf(box);
    assert.equal(focused.edge, ring, 'a ticked box\'s edge is not the focus colour');
    assert.match(focused.inset, /inset/, 'a ticked box shows no surface ring inside its fill');
  });
  await withStory('wave-1-forms-check-mark--rows', async (page) => {
    const ring = await focusColour(page);
    const row = page.getByRole('option', { name: 'Bath' });
    await page.getByRole('option', { name: 'Kitchen' }).focus();
    await page.keyboard.press('Tab');
    await settled(page);
    const edge = await row.evaluate((node) => getComputedStyle(node.querySelector('.check-mark')).borderTopColor);
    assert.equal(edge, ring, 'the box does not answer its row\'s focus');
    await page.keyboard.press('Space');
    assert.equal(await row.getAttribute('aria-selected'), 'true');
  });
});

test('chromium: one radio group across a table\'s rows walks with the arrows; an unavailable row is not chosen', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-1-forms-radio-item--table', async (page) => {
    const radios = page.locator('.host input[type="radio"][name="board-level"]');
    assert.equal(await radios.count(), 4);
    await radios.nth(1).focus();
    assert.equal(await radios.nth(1).isChecked(), true, 'the chosen row is not the second');
    await page.keyboard.press('ArrowDown');
    assert.equal(await radios.nth(2).isChecked(), true, 'the arrow did not choose the next row');
    assert.equal(await radios.nth(1).isChecked(), false, 'two rows are chosen at once');
    await page.keyboard.press('ArrowDown');
    // The unavailable row takes focus and says why; the choice stays where it was.
    assert.equal(await radios.nth(3).evaluate((node) => node === document.activeElement), true);
    assert.equal(await radios.nth(3).isChecked(), false, 'the unavailable row was chosen');
    assert.equal(await radios.nth(2).isChecked(), true);
  });
});

test('chromium: a menu\'s choices are radio and checkbox items, checked, and a checkbox item leaves the menu open', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-1-overlays-menu--checkable', async (page) => {
    await page.getByRole('button', { name: 'Order' }).click();
    const order = page.getByRole('menu', { name: 'Order' });
    await order.waitFor();
    assert.equal(await order.getByRole('menuitemradio').count(), 4);
    assert.equal(await order.getByRole('menuitemradio', { name: 'Your order', checked: true }).count(), 1);
    // Among a plain item the radio items are a group of their own.
    assert.equal(await order.getByRole('group').getByRole('menuitemradio').count(), 4);
    assert.equal(await order.getByRole('group').getByRole('menuitem').count(), 0);
    await order.getByRole('menuitemradio', { name: 'By name' }).click();
    await order.waitFor({ state: 'detached' });

    await page.getByRole('button', { name: 'Labels' }).click();
    const labels = page.getByRole('menu', { name: 'Labels shown' });
    await labels.waitFor();
    await labels.getByRole('menuitemcheckbox', { name: 'Design' }).click();
    assert.ok(await labels.isVisible(), 'a checkbox item closed the menu');
    assert.equal(await labels.getByRole('menuitemcheckbox', { name: 'Design', checked: true }).count(), 1);
    // The mark stands at the item's end: after its label in the reading direction.
    const [label, mark] = await labels.getByRole('menuitemcheckbox', { name: 'Design' }).evaluate((item) =>
      [item.querySelector('.label').getBoundingClientRect().right, item.querySelector('.check').getBoundingClientRect().left]);
    assert.ok(mark > label, 'the mark does not stand after the label');
    await page.keyboard.press('Escape');
    assert.match(await page.locator('.host').innerText(), /Order: name · Labels: bug, design/);
  });
});

test('chromium: a sheet groups its radio items as the menu does, beside its act', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-5-shell-sheet--choices', async (page) => {
    await page.getByRole('button', { name: 'Order' }).click();
    const order = page.getByRole('menu', { name: 'Order' });
    await order.waitFor();
    assert.equal(await order.getByRole('menuitemradio').count(), 3);
    assert.equal(await order.getByRole('group').getByRole('menuitemradio').count(), 3, 'the orders are no group of their own');
    assert.equal(await order.getByRole('group').getByRole('menuitem').count(), 0);
    assert.equal(await order.getByRole('menuitemradio', { name: 'Your order', checked: true }).count(), 1);
    // The arrows still walk every row, across the group's edge.
    await order.getByRole('menuitemradio', { name: 'Last changed' }).focus();
    await page.keyboard.press('ArrowDown');
    assert.equal(await page.evaluate(() => document.activeElement?.textContent?.trim()), 'Reverse the order');
  });
});

test('chromium: a pick list\'s RadioItem row is pressed anywhere and walks with the arrows', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-1-forms-radio-item--list', async (page) => {
    const hits = page.locator('.host input[type="radio"][name="pick-hit"]');
    assert.equal(await hits.count(), 3);
    // A press on the row's second line, far from the ring, chooses it.
    const place = await page.locator('.host').getByText('Shop › Stories').first().boundingBox();
    await page.mouse.click(place.x + place.width - 2, place.y + place.height / 2);
    assert.equal(await hits.nth(1).isChecked(), true, 'a press on the row did not choose it');
    assert.equal(await page.getByRole('radio', { name: 'Choose Faster checkout on the phone' }).isChecked(), true, 'the radio is not named by its label');
    await page.keyboard.press('ArrowDown');
    assert.equal(await hits.nth(2).isChecked(), true, 'the arrow did not choose the next row');
    assert.match(await page.locator('.host').innerText(), /Chosen: h3/);
  });
});

test('chromium: filter chips stand one height per size; one of them moves with the arrows', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-1-forms-filter-chips--states', async (page) => {
    for (const size of ['md', 'sm']) {
      const heights = await page.locator('.host').evaluate((host, size) =>
        [...host.querySelectorAll(`.chips[data-size="${size}"] .chip`)].map((chip) => chip.getBoundingClientRect().height), size);
      assert.ok(heights.length > 4, `no ${size} chips`);
      assert.equal(new Set(heights).size, 1, `the ${size} chips differ in height: ${heights}`);
    }
  });
  await withStory('wave-1-forms-filter-chips--single', async (page) => {
    const group = page.getByRole('radiogroup', { name: 'Kind' });
    // A press in a gap between chips leaves focus where it was: the group itself takes none.
    assert.equal(await group.getAttribute('tabindex'), null);
    await group.getByRole('radio', { name: /Everything/ }).focus();
    await page.keyboard.press('ArrowRight');
    assert.equal(await group.getByRole('radio', { name: /Entries/, checked: true }).count(), 1, 'the arrow did not choose the next chip');
    assert.equal(await group.getByRole('radio', { checked: true }).count(), 1);
  });
  // A row that keeps one line scrolls sideways where it is wider than its place.
  await withStory('wave-1-forms-filter-chips--one-line', async (page) => {
    const group = page.getByRole('radiogroup', { name: 'Kind' });
    const tops = await group.getByRole('radio').evaluateAll((all) => all.map((chip) => chip.getBoundingClientRect().top));
    assert.equal(new Set(tops).size, 1, `the chips wrap: ${tops}`);
    assert.ok(await group.evaluate((node) => node.scrollWidth > node.clientWidth), 'the row is not wider than its place');
  }, { viewport: { width: 320, height: 700 } });
  // A row whose press acts at once is buttons: the arrows act on nothing, Tab walks, a press acts once.
  await withStory('wave-1-forms-filter-chips--action', async (page) => {
    const group = page.getByRole('group', { name: 'With a template' });
    assert.equal(await group.getByRole('radio').count(), 0, 'an acting row is a radio group');
    await group.getByRole('button', { name: 'Announcement' }).focus();
    await page.keyboard.press('ArrowRight');
    await page.keyboard.press('ArrowRight');
    assert.equal(await page.locator('.said').innerText(), 'Started: none · 0 starts', 'an arrow acted');
    await page.keyboard.press('Tab');
    await page.keyboard.press('Enter');
    assert.equal(await page.locator('.said').innerText(), 'Started: release · 1 starts');
    assert.equal(await group.getByRole('button', { name: 'Release note' }).getAttribute('aria-pressed'), 'true');
  });
});

/** The inset rings of a box shadow, outermost first: each one's spread in pixels and its colour. */
const insets = (shadow) => [...shadow.matchAll(/(rgba?\([^)]*\)) 0px 0px 0px ([\d.]+)px inset/g)].map(([, colour, spread]) => ({ colour, spread: Number(spread) }));

test('chromium: a chosen radio keeps its whole dot under focus, at md and at sm', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-1-forms-radio--states', async (page) => {
    for (const size of ['md', 'sm']) {
      const chosen = page.getByRole('group', { name: `Repeat (${size})` }).getByRole('radio', { checked: true });
      const rest = insets((await pictureOf(chosen)).inset);
      await chosen.focus();
      assert.ok(await chosen.evaluate((node) => node.matches(':focus-visible')));
      await settled(page);
      const focused = insets((await pictureOf(chosen)).inset);
      const accent = focused.at(-1);
      const surface = focused.length > 1 ? focused[0].spread : 0;
      assert.equal(accent.colour, rest[0].colour, `${size}: the dot is not the accent under focus`);
      assert.equal(accent.spread - surface, rest[0].spread, `${size}: the dot is ${accent.spread - surface}px under focus, ${rest[0].spread}px at rest`);
      await page.locator('body').focus();
    }
  });
});

test('chromium: in forced colours a chosen radio and a chosen swatch stay marked', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-1-forms-radio--states', async (page) => {
    await page.emulateMedia({ forcedColors: 'active' });
    const group = page.getByRole('group', { name: 'Repeat (md)' });
    const chosen = await pictureOf(group.getByRole('radio', { checked: true }));
    const other = await pictureOf(group.getByRole('radio', { checked: false }).first());
    assert.notEqual(chosen.inset, 'none', 'the chosen radio has no dot in forced colours');
    assert.notDeepEqual([chosen.inset, chosen.edge], [other.inset, other.edge], 'a chosen radio looks as an unchosen one');
  });
  await withStory('wave-1-forms-swatch--colours', async (page) => {
    await page.emulateMedia({ forcedColors: 'active' });
    const look = (name) => page.getByRole('radio', { name, exact: true }).evaluate((input) => {
      const style = getComputedStyle(input.parentElement);
      return [style.borderTopColor, style.borderTopWidth, style.boxShadow];
    });
    assert.notDeepEqual(await look('teal'), await look('blue'), 'the chosen swatch looks as the others');
  });
});

test('chromium: a chosen chip under focus shows a ring of the surface inside its edge', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-1-forms-filter-chips--single', async (page) => {
    const surface = await page.evaluate(() => {
      const probe = document.createElement('span');
      probe.style.color = 'var(--bg-surface)';
      document.querySelector('.host')?.append(probe);
      const colour = getComputedStyle(probe).color;
      probe.remove();
      return colour;
    });
    const chip = page.getByRole('radiogroup', { name: 'Kind' }).getByRole('radio', { checked: true });
    await chip.focus();
    await settled(page);
    const rings = insets(await chip.evaluate((node) => getComputedStyle(node).boxShadow));
    assert.ok(rings.some((ring) => ring.colour === surface), `no surface ring: ${JSON.stringify(rings)}`);
  });
});

test('chromium: under a thumb a swatch is a whole target', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-1-forms-swatch--pickers', async (page) => {
    assert.ok(await page.evaluate(() => matchMedia('(pointer: coarse)').matches), 'the pointer is not coarse');
    const sizes = await page.locator('.host .swatch').evaluateAll((all) => all.map((each) => each.getBoundingClientRect().height));
    assert.ok(sizes.length > 4 && sizes.every((size) => size >= 44), `swatches under 44px: ${sizes}`);
  }, { hasTouch: true, isMobile: true });
});

test('chromium: under a thumb a box at the end of its row reaches no further than the row', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-1-forms-checkbox--at-end', async (page) => {
    const [row, input] = await page.getByRole('checkbox', { name: 'Show completed entries' }).evaluate((node) =>
      [node.closest('.row').getBoundingClientRect().right, node.getBoundingClientRect().right]);
    assert.ok(input <= row + 0.5, `the input reaches ${input - row}px past its row`);
  }, { hasTouch: true, isMobile: true });
});

test('chromium: under a thumb every radio is a whole target', { timeout: 2 * 60_000 }, async () => {
  await withStory('wave-1-forms-radio--states', async (page) => {
    const sizes = await page.getByRole('group', { name: 'Repeat (sm)' }).getByRole('radio').evaluateAll((all) =>
      all.map((each) => { const box = each.getBoundingClientRect(); return Math.min(box.width, box.height); }));
    assert.ok(sizes.length > 1 && sizes.every((size) => size >= 44), `radio targets under 44px: ${sizes}`);
  }, { hasTouch: true, isMobile: true });
});
