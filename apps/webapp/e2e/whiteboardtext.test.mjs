// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A text's words on the board (specification-client.md §4, §15.2): UC-CNV-01 checks 19 and 20.
// A text has its own size, set by the bar's size control and by dragging its corner, a whole
// number within 12–144; dragging its side re-wraps it at the same size; the editing field draws
// its lines where the board draws them, at 50 % and 200 % and on a turned note; Ctrl+B makes the
// words bold (Ctrl or ⌘, as the platform has it), and the format bar stands above the field; a note grows with its words; Tab in a text's field leaves it with the words kept;
// editing a note's words keeps a mention and a link it held; bold and italic on the same words are stored and drawn as both;
// keys typed at once into a field that has just opened - by Enter or by N - land in it, before the next frame is drawn.
// Chromium.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, OTHER, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0fb';
const LONG = 'Mittwoch ohne Termine ab Sprint 25 ausprobieren und nach zwei Wochen gemeinsam prüfen';
/** Words holding a mention and a link: editing another word keeps both as they were written. */
const HELD = `Bitte [@Mara Lind](hubtask:person/${OTHER.id}) fragen, siehe [die Retro](https://example.org/retro_2026)`;
const ELEMENTS = [
  { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 200, height: 160, text: LONG, color_token: 'amber' },
  { id: 't1', kind: 'TEXT', x: 320, y: 0, width: 240, height: 48, text: 'Was lief gut?' },
  { id: 's2', kind: 'STICKY', x: 0, y: 300, width: 200, height: 200, text: LONG, rotation: 30 },
  { id: 's3', kind: 'STICKY', x: 640, y: 0, width: 240, height: 200, text: HELD },
];
const board = { id: BOARD_ID, hub_id: HUB.id, title: 'Words', background: 'DOTS', background_color: 'DEFAULT', element_count: ELEMENTS.length, elements: ELEMENTS, writable: true, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(ELEMENTS).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-11-30T09:00:00Z', updated_by: OTHER.id, updated_at: '2026-11-30T09:00:00Z', version: 1 };

async function open(browser) {
  const { page, context, failures } = await signedIn(browser, 1440, 900);
  const saved = [];
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => { ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0])); });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const at = new URL(route.request().url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`) && route.request().method() === 'PATCH') {
      saved.push(route.request().postDataJSON());
      return route.fulfill({ json: { ...board, elements: route.request().postDataJSON().elements ?? ELEMENTS } });
    }
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: board });
    if (at.endsWith('/references:resolve')) return route.fulfill({ json: { data: [] } });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  await page.evaluate(() => document.fonts.ready);
  return { page, canvas, failures, saved };
}

/** The last saved object of an id, once a save carrying `has` has left after the `from`th save. */
async function savedOf(page, saved, id, has, from = 0) {
  const deadline = Date.now() + 10_000;
  for (;;) {
    const found = saved.slice(from).map((body) => body.elements?.find((e) => e.id === id)).filter(Boolean).reverse().find(has);
    if (found) return found;
    if (Date.now() > deadline) assert.fail(`no save carried ${id} as asked; last: ${JSON.stringify(saved.at(-1)?.elements?.find((e) => e.id === id))}`);
    await page.waitForResponse((r) => r.request().method() === 'PATCH', { timeout: 10_000 }).catch(() => {});
  }
}

/** The view's zoom set by the keys, and the object brought into the middle. */
async function zoomTo(page, canvas, zoom) {
  await canvas.focus();
  await page.keyboard.press('Control+0');
  const steps = Math.round(Math.log(zoom) / Math.log(2) * 4);
  for (let i = 0; i < Math.abs(steps); i++) await page.keyboard.press(steps > 0 ? 'Control+=' : 'Control+-');
}

/**
 * The lines an element's words stand on, read from the screen: each line's words and its middle,
 * measured across the turn so a turned note's lines are told apart as well.
 */
const drawnLines = (canvas, id, turn) => canvas.evaluate((svg, [chosenId, degrees]) => {
  const r = (degrees * Math.PI) / 180;
  const g = [...svg.querySelectorAll('g.object')].find((each) => each.querySelector('text.laid') && each.getAttribute('data-id') === chosenId) ?? null;
  const all = g ? [...g.querySelectorAll('text.laid:not(.marker)')] : [];
  return all.map((text) => {
    const box = text.getBoundingClientRect();
    const cx = box.x + box.width / 2;
    const cy = box.y + box.height / 2;
    return { words: text.textContent.trim(), across: -Math.sin(r) * cx + Math.cos(r) * cy };
  });
}, [id, turn]);

const fieldLines = (page, turn) => page.evaluate((degrees) => {
  const r = (degrees * Math.PI) / 180;
  const field = document.querySelector('.editor [contenteditable]');
  const chars = [];
  const walker = document.createTreeWalker(field, NodeFilter.SHOW_TEXT);
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    for (let i = 0; i < node.data.length; i++) {
      const range = document.createRange();
      range.setStart(node, i);
      range.setEnd(node, i + 1);
      const box = range.getBoundingClientRect();
      if (box.width === 0 && box.height === 0) continue;
      chars.push({ ch: node.data[i], across: -Math.sin(r) * (box.x + box.width / 2) + Math.cos(r) * (box.y + box.height / 2), height: box.height });
    }
  }
  const lines = [];
  for (const c of chars) {
    const last = lines.at(-1);
    if (last && Math.abs(c.across - last.across) < c.height / 2) { last.words += c.ch; last.n += 1; last.sum += c.across; last.across = last.sum / last.n; }
    else lines.push({ words: c.ch, across: c.across, sum: c.across, n: 1 });
  }
  return lines.map((line) => ({ words: line.words.trim(), across: line.across }));
}, turn);

async function sameLines(page, canvas, id, turn, zoom, label) {
  const drawn = await drawnLines(canvas, id, turn);
  assert.ok(drawn.length > 1, `${label}: the words stand on several lines (${drawn.length})`);
  await canvas.focus();
  await page.keyboard.press('Enter');
  await page.locator('.editor [contenteditable]').waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 });
  const typed = await fieldLines(page, turn);
  assert.deepEqual(typed.map((l) => l.words), drawn.map((l) => l.words), `${label}: the field breaks the words where the board does`);
  typed.forEach((line, i) => assert.ok(Math.abs(line.across - drawn[i].across) <= 3 * Math.max(1, zoom), `${label}: line ${i + 1} stands ${line.across - drawn[i].across}px from the drawn one`));
  await page.keyboard.press('Escape');
  await page.locator('.editor [contenteditable]').waitFor({ state: 'detached', timeout: 5_000 });
}

async function choose(page, canvas, id) {
  await canvas.focus();
  // Tab walks from the chosen one; with nothing chosen it starts at the first.
  if (await canvas.locator('g.object.chosen').count()) await page.keyboard.press('Escape');
  for (let i = 0; i < 8; i++) {
    // Past the last object Tab leaves the board; the walk comes back to it.
    if (!(await canvas.evaluate((svg) => svg === document.activeElement))) await canvas.focus();
    await page.keyboard.press('Tab');
    if (await canvas.locator(`g.object.chosen[data-id="${id}"]`).count()) return;
  }
  assert.fail(`Tab did not reach ${id}`);
}

test('chromium: the format bar sets its controls at the bar\'s gap, its size\'s chevron level with the letter, and a tooltip\'s keys at its end (scene text)', async (t) => {
  const { page, canvas, failures } = await open(await sharedChromium(t));
  await choose(page, canvas, 't1');
  await page.keyboard.press('Enter');
  await page.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 });
  const bar = page.getByRole('toolbar', { name: 'Format the words' });
  const [bold, italic, gap] = await bar.evaluate((toolbar) => {
    const at = (item) => toolbar.querySelector(`[data-toolbar-item="${item}"]`).getBoundingClientRect();
    return [at('bold'), at('italic'), getComputedStyle(toolbar.closest('[data-floating-toolbar]')).gap].map((each) => (typeof each === 'string' ? parseFloat(each) : { left: each.left, right: each.right }));
  });
  assert.equal(Math.round(italic.left - bold.right), gap, 'the controls stand further apart than the bar\'s gap');
  const [letter, chevron] = await page.getByRole('button', { name: 'Size: M' }).evaluate((button) => {
    const centre = (element) => { const r = element.getBoundingClientRect(); return r.top + r.height / 2; };
    const caret = button.querySelector('svg:last-of-type, .caret svg');
    const range = document.createRange();
    range.selectNodeContents(button.querySelector('.caret').previousSibling ?? button);
    return [centre(range), centre(caret)];
  });
  assert.ok(Math.abs(letter - chevron) <= 1, `the chevron stands ${letter - chevron}px above the size's letter`);
  await page.getByRole('button', { name: 'Bold' }).hover();
  const tip = page.getByRole('tooltip', { name: /Bold/u });
  await tip.waitFor({ timeout: 5_000 });
  const [name, keys, bubble] = await tip.evaluate((element) => [element.querySelector('.text').firstChild, element.querySelector('.keys'), element].map((each) => {
    if (each.nodeType === Node.TEXT_NODE) { const range = document.createRange(); range.selectNodeContents(each); return range.getBoundingClientRect().right; }
    return each.getBoundingClientRect();
  }));
  assert.ok(keys.left - name > keys.width, 'the keys stand right after the name, not at the tooltip\'s end');
  assert.ok(bubble.right - keys.right < keys.width, 'the keys do not stand at the tooltip\'s end');
  assert.deepEqual(failures, []);
});

test('chromium: the size popover opened by a press focuses its first row without the ring; opened by the keyboard, with it', async (t) => {
  const { page, canvas, failures } = await open(await sharedChromium(t));
  await choose(page, canvas, 't1');
  await page.keyboard.press('Enter');
  await page.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 });
  // Typed first: the field's focus is a keyboard's, which a press on the bar must not hand on.
  await page.keyboard.type('x');
  const first = page.locator('[data-board-sizes] [data-size="12"]');
  const ringed = () => first.evaluate((row) => row === document.activeElement && row.matches(':focus-visible'));
  const focused = () => first.evaluate((row) => row === document.activeElement);
  await page.getByRole('button', { name: 'Size: M' }).click();
  await first.waitFor({ timeout: 5_000 });
  assert.ok(await focused(), 'the popover did not take the focus into its first row');
  assert.equal(await ringed(), false, 'a press drew the keyboard\'s focus ring');
  await page.keyboard.press('Escape');
  await first.waitFor({ state: 'detached', timeout: 5_000 });
  await page.getByRole('button', { name: 'Size: M' }).focus();
  await page.keyboard.press('Enter');
  await first.waitFor({ timeout: 5_000 });
  assert.ok(await ringed(), 'the keyboard\'s focus in the popover draws no ring');
  assert.deepEqual(failures, []);
});

test('chromium: a text has its own size — L by the bar keeps the width, a corner doubles it, a side re-wraps it (UC-CNV-01 checks 19 and 20)', async (t) => {
  const { page, canvas, failures, saved } = await open(await sharedChromium(t));
  await choose(page, canvas, 't1');
  const drawnSize = () => canvas.locator('g.object.text text.laid').first().evaluate((t) => getComputedStyle(t).fontSize);
  assert.equal(await drawnSize(), '14px');
  await page.getByRole('button', { name: 'Size: M' }).click();
  await page.locator('[data-board-sizes] [data-size="18"]').click();
  const large = await savedOf(page, saved, 't1', (e) => e.text_size === 18);
  assert.equal(large.width, 240, 'the size control kept the width');
  assert.equal(await drawnSize(), '18px', 'the words are not drawn 18/14 as large');
  assert.equal(await page.getByRole('button', { name: 'Size: L' }).count(), 1, 'the bar does not name the step');

  // The corner to twice the width: the words twice as large, a whole number.
  const se = page.locator('[data-handle="se"]');
  const box = await se.boundingBox();
  const textBox = await canvas.locator('g.object.text.chosen [data-text-box]').boundingBox();
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(box.x + box.width / 2 + textBox.width * 0.6, box.y + box.height / 2 + 5, { steps: 6 });
  await page.mouse.move(box.x + box.width / 2 + textBox.width, box.y + box.height / 2 + 5, { steps: 6 });
  await page.mouse.up();
  const doubled = await savedOf(page, saved, 't1', (e) => e.width > 400);
  assert.ok(Number.isInteger(doubled.text_size) && doubled.text_size >= 12 && doubled.text_size <= 144, `a corner stored ${doubled.text_size}`);
  assert.ok(Math.abs(doubled.text_size - 36) <= 1, `twice the width is twice the size: ${doubled.text_size}`);

  // A side: narrower, the words keep their size and wrap onto more lines.
  const before = await canvas.locator('g.object.text text.laid').count();
  const sent = saved.length;
  const e = await page.locator('[data-handle="e"]').boundingBox();
  await page.mouse.move(e.x + e.width / 2, e.y + e.height / 2);
  await page.mouse.down();
  await page.mouse.move(e.x + e.width / 2 - doubled.width * 0.65, e.y + e.height / 2, { steps: 8 });
  await page.mouse.up();
  const wrapped = await savedOf(page, saved, 't1', (x) => x.width < doubled.width - 50, sent);
  assert.equal(wrapped.text_size, doubled.text_size, 'a side drag changed the size');
  assert.ok(await canvas.locator('g.object.text text.laid').count() > before, 'a side drag did not re-wrap the words');
  assert.ok(wrapped.height >= doubled.height, 'the re-wrapped text was cut');
  assert.deepEqual(failures, []);
  await page.close();
});

test('chromium: the field breaks the words where the board does, at 50 % and 200 % and on a turned note (§4.5)', async (t) => {
  const { page, canvas, failures } = await open(await sharedChromium(t));
  for (const zoom of [0.5, 2]) {
    await zoomTo(page, canvas, zoom);
    await choose(page, canvas, 's1');
    await page.keyboard.press('Shift+2');
    await sameLines(page, canvas, 's1', 0, zoom, `${zoom * 100} %`);
  }
  await zoomTo(page, canvas, 1);
  await choose(page, canvas, 's2');
  await page.keyboard.press('Shift+2');
  await sameLines(page, canvas, 's2', 30, 1, 'turned 30°');
  assert.deepEqual(failures, []);
  await page.close();
});

test('chromium: Ctrl+B makes the chosen words bold, a note grows with its words, Tab leaves a text\'s field with its words (UC-CNV-01 checks 19 and 20)', async (t) => {
  const { page, canvas, failures, saved } = await open(await sharedChromium(t));
  await choose(page, canvas, 's1');
  await page.keyboard.press('Enter');
  const field = page.locator('.editor [contenteditable]');
  await field.waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 }).catch(() => assert.fail('Enter opened the field without its focus'));
  // The format bar stands above the field, in the window, without scrolling the page to it (§4.5).
  const placed = await page.evaluate(() => {
    const bar = document.querySelector('[data-board-format][data-floating-toolbar]')?.getBoundingClientRect();
    const box = document.querySelector('[data-board-field]')?.getBoundingClientRect();
    return bar && box ? { barBottom: bar.bottom, barTop: bar.top, fieldTop: box.top, overlaps: bar.left < box.right && bar.right > box.left, scrolled: document.scrollingElement?.scrollTop ?? 0 } : undefined;
  });
  assert.ok(placed && placed.barTop >= 0 && placed.barBottom <= placed.fieldTop && placed.overlaps && placed.scrolled === 0, `the format bar does not stand above the field: ${JSON.stringify(placed)}`);
  await page.keyboard.press('ControlOrMeta+A');
  await page.keyboard.press('ControlOrMeta+B');
  await page.keyboard.press('ArrowRight');
  await page.keyboard.type(' und danach im Team besprechen, was wir daraus lernen und im nächsten Sprint anders machen.');
  await page.keyboard.press('Escape');
  const grown = await savedOf(page, saved, 's1', (e) => (e.text ?? '').startsWith('**'));
  // The words typed after it go on in bold, as a page's do.
  assert.match(grown.text, /^\*\*Mittwoch ohne Termine.*prüfen und danach.*anders machen\.\*\*$/u, 'Ctrl+B did not write the words bold');
  assert.ok(grown.height > 160, `the note did not grow with its words: ${grown.height}`);
  assert.ok(await canvas.locator('g.object.sticky.chosen tspan.bold').count() > 0, 'the bold words are not drawn bold');
  // Every drawn line stands inside the grown note.
  const inside = await canvas.locator('g.object.sticky.chosen').evaluate((g) => {
    const note = g.querySelector('path').getBoundingClientRect();
    return [...g.querySelectorAll('text.laid')].every((t) => t.getBoundingClientRect().bottom <= note.bottom + 1);
  });
  assert.ok(inside, 'a line of the grown note was cut');

  await choose(page, canvas, 't1');
  await page.keyboard.press('Enter');
  await field.waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 });
  await page.keyboard.press('ArrowRight');
  await page.keyboard.type(' Viel');
  await page.keyboard.press('Tab');
  await field.waitFor({ state: 'detached', timeout: 5_000 });
  const kept = await savedOf(page, saved, 't1', (e) => (e.text ?? '').endsWith('Viel'));
  assert.equal(kept.text, 'Was lief gut? Viel');
  assert.equal(await page.evaluate(() => !!document.activeElement?.closest('.editor')), false, 'Tab left the focus in the text\'s field');
  assert.deepEqual(failures, []);
  await page.close();
});

test('chromium: editing other words keeps a mention and a link; bold and italic together are stored and drawn as both (UC-CNV-01 check 19)', async (t) => {
  const { page, canvas, failures, saved } = await open(await sharedChromium(t));
  await choose(page, canvas, 's3');
  await page.keyboard.press('Enter');
  const field = page.locator('.editor [contenteditable="true"]');
  await field.waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 });
  // The field shows the mention by the name the board draws.
  assert.equal(await field.locator('[data-chip]').textContent(), '@Mara Lind');
  await page.keyboard.type(' heute');
  await page.keyboard.press('Escape');
  const kept = await savedOf(page, saved, 's3', (e) => (e.text ?? '').endsWith('heute'));
  assert.equal(kept.text, `${HELD} heute`, 'editing another word changed the mention or the link');
  assert.equal(await canvas.locator('g.object[data-id="s3"] tspan.link').first().textContent(), 'die Retro');

  // Bold and italic on the last word, by their keys: written so the reader reads both back.
  const sent = saved.length;
  await page.keyboard.press('Enter');
  await field.waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 });
  await page.keyboard.press('End');
  for (let i = 0; i < 'heute'.length; i++) await page.keyboard.press('Shift+ArrowLeft');
  await page.keyboard.press('ControlOrMeta+B');
  await page.keyboard.press('ControlOrMeta+I');
  await page.keyboard.press('Escape');
  const both = await savedOf(page, saved, 's3', (e) => !(e.text ?? '').endsWith(' heute'), sent);
  assert.equal(both.text, `${HELD} ***heute***`);
  const last = canvas.locator('g.object[data-id="s3"] tspan', { hasText: 'heute' });
  assert.deepEqual(await last.evaluate((span) => [span.classList.contains('bold'), span.classList.contains('italic')]), [true, true], 'the words are not drawn bold and italic');
  assert.deepEqual(failures, []);
  await page.close();
});

/** Frames held back, as on a busy machine: what the page asks to do at the next frame waits until `release`. */
const holdFrames = (page) => page.evaluate(() => {
  const held = [];
  const own = window.requestAnimationFrame;
  window.requestAnimationFrame = (callback) => held.push(callback);
  window.releaseFrames = () => { window.requestAnimationFrame = own; for (const callback of held.splice(0)) callback(performance.now()); };
});
const releaseFrames = (page) => page.evaluate(() => window.releaseFrames());

test('chromium: keys typed at once into a field just opened by Enter or by N land in it, before the next frame (§4.5)', async (t) => {
  const { page, canvas, failures, saved } = await open(await sharedChromium(t));
  await choose(page, canvas, 's1');
  await holdFrames(page);
  // Enter, the words typed and the last of them made bold, every key at once.
  await page.keyboard.press('Enter');
  await page.keyboard.press('End');
  await page.keyboard.type(' schnell', { delay: 0 });
  for (let i = 0; i < 'schnell'.length; i++) await page.keyboard.press('Shift+ArrowLeft');
  await page.keyboard.press('ControlOrMeta+B');
  await releaseFrames(page);
  await page.keyboard.press('Escape');
  const typed = await savedOf(page, saved, 's1', (e) => (e.text ?? '') !== LONG);
  assert.equal(typed.text, `${LONG} **schnell**`, 'a key typed before the field was drawn was lost or reached the board');
  // N puts a note and opens its field; the words typed at once are its.
  const sent = saved.length;
  await page.keyboard.press('Escape');
  await holdFrames(page);
  await page.keyboard.press('n');
  await page.keyboard.type('Neu', { delay: 0 });
  await releaseFrames(page);
  await page.keyboard.press('Escape');
  const ids = new Set(ELEMENTS.map((e) => e.id));
  const deadline = Date.now() + 10_000;
  let made;
  while (!(made = saved.slice(sent).flatMap((body) => body.elements ?? []).filter((e) => !ids.has(e.id) && e.kind === 'STICKY').at(-1))?.text && Date.now() < deadline) {
    await page.waitForResponse((r) => r.request().method() === 'PATCH', { timeout: 10_000 }).catch(() => {});
  }
  assert.equal(made?.text, 'Neu', 'a key typed into the new note before it was drawn was lost or reached the board');
  assert.equal(saved.slice(sent).flatMap((body) => body.elements ?? []).filter((e) => !ids.has(e.id)).length > 0, true);
  assert.deepEqual(failures, []);
  await page.close();
});
