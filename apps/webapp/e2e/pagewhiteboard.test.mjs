// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A board in a page (specification-client.md §8.6, §12.5, L-10): UC-CNV-03 check 6. "/" in a page
// offers Whiteboard in the Hubtask group; its dialog lists the hub's boards and then the chosen
// board's frames, Whole whiteboard first, and inserts the live board or one frame of it as the page's
// block. A board's address pasted on an empty line becomes the block; pasted inside words it stays
// a link. The embed draws what the board draws - a picture as itself, a file card - and a reader
// of the page sees it too; a note private mode covers stays covered in it, as the saved scene says
// (UC-CNV-05 check 7). In dark, the embed stands dark line art on its plate (UC-CNV-08 check 9);
// an Amber board's embed draws its colour (UC-CNV-01 check 36).
// Mouse and keyboard; Chromium.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { values } from '@hubtask/design-system';

import { sharedChromium } from './browser.mjs';
import { plateArt } from './fixture.mjs';
import { ACCOUNT, ALL, PD, PD_BOARDS, PD_PAGES, open, pageRead, served } from './kompassstub.mjs';

test.after(() => served.close());

const varUint = (n) => {
  const out = [];
  while (n > 0x7f) { out.push(0x80 | (n & 0x7f)); n = Math.floor(n / 128); }
  out.push(n);
  return out;
};
/** The server's answer to a new document: sync step 2 with an empty update, then its step 1. */
const EMPTY_DOCUMENT = Buffer.from([0, 1, ...varUint(2), 0, 0]);
const ASK_STATE = Buffer.from([0, 0, ...varUint(1), 0]);
const MAC = process.platform === 'darwin';
const LINE_END = MAC ? 'Meta+ArrowRight' : 'End';

const HANDBOOK = PD_PAGES[0];
const RETRO = PD_BOARDS[1];
const PICTURE_ID = '01a0e2e0-0000-7000-8000-0000000009a1';
const FILE_ID = '01a0e2e0-0000-7000-8000-0000000009a2';
/** The retro board: a frame named "Went well" holding a note, a picture and a file card, and a second frame. */
const RETRO_ELEMENTS = [
  { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 760, height: 360, text: 'Went well' },
  { id: 'f2', kind: 'FRAME', x: 0, y: 440, width: 400, height: 300, text: 'To change' },
  { id: 'n1', kind: 'STICKY', x: 40, y: 60, width: 180, height: 120, text: 'Pairing', color_token: 'green' },
  { id: 'i1', kind: 'IMAGE', x: 260, y: 60, width: 240, height: 160, media_id: PICTURE_ID },
  { id: 'c1', kind: 'FILE', x: 520, y: 60, width: 200, height: 160, media_id: FILE_ID },
  { id: 'n2', kind: 'STICKY', x: 40, y: 200, width: 180, height: 120, text: 'Read [the guide](https://example.org/guide)', color_token: 'green' },
  { id: 'l1', kind: 'LINK', x: 40, y: 480, width: 240, height: 64, url: 'https://example.org/board' },
];
// A one-pixel PNG: what the picture's download answers.
const PNG = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8DwHwAFBQIAX8jx0gAAAABJRU5ErkJggg==', 'base64');

/**
 * The retro board's scene, its pictures' records and their bytes (`picture`, where given, in place of
 * the one-pixel PNG); a page whose body is `body`, where given; with `isMoreRefused`, the hub's
 * boards a page at a time, the next page refused.
 */
function extraFor({ body, isMoreRefused = false, elements = RETRO_ELEMENTS, picture = PNG, colour = 'DEFAULT' } = {}) {
  const later = new Date(Date.now() + 10 * 60_000).toISOString();
  const record = (id, name, type, size) => ({
    id, usage: 'ATTACHMENT', status: 'READY', file_name: name, content_type: type, size, ref_count: 1, created_by: ACCOUNT.id, created_at: '2026-12-02T09:00:00Z',
    download: { url: `${served.origin}/api/v1/media/${id}:content?token=down`, method: 'GET', expires_at: later },
  });
  return async (route, request, url) => {
    const path = url.pathname;
    if (isMoreRefused && path.endsWith(`/api/v1/hubs/${PD.id}/whiteboards`) && request.method() === 'GET') {
      if (url.searchParams.has('cursor')) await route.fulfill({ status: 429, contentType: 'application/problem+json', body: JSON.stringify({ status: 429, code: 'rate_limited' }) });
      else await route.fulfill({ json: { data: PD_BOARDS, page: { has_more: true, next_cursor: 'next' } } });
      return true;
    }
    if (path.endsWith(`/api/v1/whiteboards/${RETRO.id}`) && request.method() === 'GET') {
      await route.fulfill({
        json: {
          ...RETRO, background: 'DOTS', background_color: colour, elements, element_count: elements.length, scene_version: 2, scene_bytes: JSON.stringify(elements).length, file_count: 2, trashed_at: null,
          created_by: ACCOUNT.id, created_at: '2026-11-01T08:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-11-06T10:00:00Z', writable: false,
        },
      });
      return true;
    }
    if (path.endsWith(`/api/v1/media/${PICTURE_ID}`)) { await route.fulfill({ json: record(PICTURE_ID, 'Workshop.png', 'image/png', picture.length) }); return true; }
    if (path.endsWith(`/api/v1/media/${FILE_ID}`)) { await route.fulfill({ json: record(FILE_ID, 'Notes.txt', 'text/plain', 12) }); return true; }
    if (path.endsWith(`/api/v1/media/${PICTURE_ID}:content`)) { await route.fulfill({ status: 200, contentType: 'image/png', body: picture }); return true; }
    if (body !== undefined && path.endsWith(`/api/v1/pages/${HANDBOOK.id}`) && request.method() === 'GET') {
      await route.fulfill({ json: { ...pageRead(HANDBOOK, false), body } });
      return true;
    }
    return false;
  };
}

async function opened(browser, { owner = true, body, isMoreRefused, elements, picture, scheme, colour } = {}) {
  const { page, failures, close } = await open(browser, { modulesOn: ALL, owner, extra: extraFor({ body, isMoreRefused, elements, picture, colour }) });
  if (scheme) await page.emulateMedia({ colorScheme: scheme });
  await page.context().routeWebSocket(/\/realtime\/documents\/(page|whiteboard)\//, (ws) => {
    ws.onMessage(() => {});
    ws.send(EMPTY_DOCUMENT);
    ws.send(ASK_STATE);
  });
  await page.goto(new URL(`/pages/${HANDBOOK.id}`, page.url()).href);
  const text = page.getByRole('textbox', { name: /Product handbook/ });
  await page.getByText('Welcome to the team.').first().waitFor({ timeout: 10_000 });
  return { page, failures, close, text };
}

/** Waits for the page's save whose body the test accepts, registered before the act that causes it. */
const saveWhere = (page, accepts) => page.waitForRequest((request) => request.method() !== 'GET' && new URL(request.url()).pathname.endsWith(`/pages/${HANDBOOK.id}`) && accepts(request.postData() ?? ''), { timeout: 15_000 });

/** The embedded board, drawn as a picture of its objects. */
const embed = (page) => page.getByRole('img', { name: /Whiteboard “Retro board”/ });

/** Pastes plain text where the caret stands, as the browser hands a paste to the page. */
const pasteText = (page, text) => page.evaluate((words) => {
  const transfer = new DataTransfer();
  transfer.setData('text/plain', words);
  document.activeElement.dispatchEvent(new ClipboardEvent('paste', { clipboardData: transfer, bubbles: true, cancelable: true }));
}, text);

test('chromium: "/" offers Whiteboard; its dialog lists the hub\'s boards, then the frames with Whole whiteboard first, and inserts one frame live, drawing its picture and file card (UC-CNV-03 check 6, L-10)', async (t) => {
  const { page, failures, close, text } = await opened(await sharedChromium(t));
  t.after(close);
  await text.getByText('Welcome to the team.').click();
  await page.keyboard.press(LINE_END);
  await page.keyboard.press('Enter');
  await page.keyboard.type('/whi');
  const list = page.locator('[data-box-popover] [data-page-blocks]').getByRole('listbox', { name: 'Insert' });
  const offered = list.getByRole('option', { name: /Whiteboard/ });
  await offered.waitFor({ timeout: 5_000 });
  assert.match(await offered.innerText(), /A whiteboard or one frame of it, live/);
  await page.keyboard.press('Enter');
  const dialog = page.getByRole('dialog', { name: 'Embed a whiteboard' });
  await dialog.waitFor({ timeout: 5_000 });
  const boards = dialog.getByRole('group', { name: 'Which whiteboard' });
  await boards.getByRole('radio', { name: 'Retro board' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(await boards.getByRole('radio').evaluateAll((all) => all.map((r) => r.labels?.[0]?.innerText.trim())), PD_BOARDS.map((b) => b.title));
  await boards.getByRole('radio', { name: 'Retro board' }).check();
  const frames = dialog.getByRole('group', { name: 'Where on Retro board' });
  await frames.waitFor({ timeout: 5_000 });
  assert.deepEqual(await frames.getByRole('radio').evaluateAll((all) => all.map((r) => r.labels?.[0]?.innerText.trim())), ['Whole whiteboard', 'Went well', 'To change']);
  assert.ok(await frames.getByRole('radio', { name: 'Whole whiteboard' }).isChecked(), 'the whole board is chosen first');
  await frames.getByRole('radio', { name: 'Went well' }).check();
  const saving = saveWhere(page, (body) => body.includes(`hubtask:whiteboard/${RETRO.id}#f1`));
  await dialog.getByRole('button', { name: 'Insert', exact: true }).click();
  const saved = await saving;
  assert.doesNotMatch(saved.postData(), /\/whi/u, 'the slash and its words are gone');
  // The embed draws the frame: its picture as itself and its file card, not empty outlines (S-14).
  const drawn = embed(page);
  await drawn.waitFor({ timeout: 10_000 });
  await drawn.locator('image').first().waitFor({ timeout: 10_000 });
  assert.ok(await drawn.locator('image').count() >= 1, 'the picture is drawn');
  await drawn.getByText('Notes.txt').waitFor({ timeout: 10_000 });
  // Only the frame's objects: the second frame is not drawn.
  assert.equal(await drawn.getByText('To change').count(), 0);
  assert.deepEqual(failures, []);
});

test('chromium: the embed dialog says a page of boards that did not arrive, and opened again it says so no more (L-10)', async (t) => {
  const { page, failures, close, text } = await opened(await sharedChromium(t), { isMoreRefused: true });
  t.after(close);
  const dialog = page.getByRole('dialog', { name: 'Embed a whiteboard' });
  const ask = async () => {
    await text.getByText('Welcome to the team.').click();
    await page.keyboard.press(LINE_END);
    await page.keyboard.press('Enter');
    await page.keyboard.type('/whi');
    await page.locator('[data-box-popover] [data-page-blocks]').getByRole('option', { name: /Whiteboard/ }).waitFor({ timeout: 5_000 });
    await page.keyboard.press('Enter');
    await dialog.getByRole('radio', { name: 'Retro board' }).waitFor({ timeout: 5_000 });
  };
  await ask();
  await dialog.getByRole('button', { name: 'More boards' }).click();
  const said = dialog.getByRole('alert');
  await page.waitForFunction((alert) => alert.textContent.trim() !== '', await said.elementHandle(), { timeout: 5_000 });
  await page.keyboard.press('Escape');
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  await ask();
  assert.equal((await dialog.getByRole('alert').textContent()).trim(), '', 'the earlier failure is still said');
  assert.deepEqual(failures, []);
});

test('chromium: a board\'s address pasted on an empty line becomes the live board; pasted inside words it stays a link (L-10)', async (t) => {
  const { page, failures, close, text } = await opened(await sharedChromium(t));
  t.after(close);
  const address = `${served.origin}/whiteboards/${RETRO.id}`;
  await text.getByText('Welcome to the team.').click();
  await page.keyboard.press(LINE_END);
  await page.keyboard.press('Enter');
  await page.keyboard.type('See ');
  const linked = saveWhere(page, (body) => body.includes(`See ${address}`) || body.includes(`](${address})`));
  await pasteText(page, address);
  await linked;
  assert.equal(await embed(page).count(), 0, 'inside words the address stays a link');
  await page.keyboard.press('Enter');
  const block = saveWhere(page, (body) => body.includes(`hubtask:whiteboard/${RETRO.id}`));
  await pasteText(page, address);
  await block;
  await embed(page).waitFor({ timeout: 10_000 });
  assert.equal(await embed(page).count(), 1);
  assert.deepEqual(failures, []);
});

test('chromium: a board\'s hubtask: address pasted inside words is a link, and no page warns that the link library ignores the scheme (L-10)', async (t) => {
  const warnings = [];
  const { page, failures, close, text } = await opened(await sharedChromium(t));
  t.after(close);
  page.on('console', (message) => { if (/linkify/iu.test(message.text())) warnings.push(message.text()); });
  // A second page in the same tab: the scheme survives the first editor's teardown.
  await page.goto(new URL(`/pages/${HANDBOOK.id}`, page.url()).href);
  await page.getByText('Welcome to the team.').first().waitFor({ timeout: 10_000 });
  const address = `hubtask:whiteboard/${RETRO.id}`;
  await text.getByText('Welcome to the team.').click();
  await page.keyboard.press(LINE_END);
  await page.keyboard.press('Enter');
  await page.keyboard.type('See ');
  const linked = saveWhere(page, (body) => body.includes(`](${address})`));
  await pasteText(page, address);
  await linked;
  await text.locator(`a[href="${address}"]`).waitFor({ timeout: 5_000 });
  assert.equal(await embed(page).count(), 0, 'inside words the address stays a link');
  assert.deepEqual(warnings, []);
  assert.deepEqual(failures, []);
});

test('chromium: a reader of the page sees the embedded board with its picture (UC-CNV-03 check 6)', async (t) => {
  const body = `Welcome to the team.\n\n![](hubtask:whiteboard/${RETRO.id})\n`;
  const { page, failures, close } = await opened(await sharedChromium(t), { owner: false, body });
  t.after(close);
  const drawn = embed(page);
  await drawn.waitFor({ timeout: 10_000 });
  await drawn.locator('image').first().waitFor({ timeout: 10_000 });
  await drawn.getByText('Notes.txt').waitFor({ timeout: 10_000 });
  // Nothing in the embed opens: a web link's arrow and a link inside words are drawn, not links.
  assert.equal(await drawn.locator('a').count(), 0, 'a link stands in the embed');
  // The board in words names its picture and its file as the list view does.
  const words = page.locator('[data-board-words]');
  await words.getByText('File: Notes.txt').waitFor({ state: 'attached', timeout: 5_000 });
  assert.equal(await words.getByText(/^Picture/u).count(), 1);
  assert.deepEqual(failures, []);
});

test('chromium: in dark, the embed stands dark line art on the dark plate, of the picture\'s box (UC-CNV-08 check 9)', async (t) => {
  const browser = await sharedChromium(t);
  const art = await plateArt(browser);
  const body = `Welcome to the team.\n\n![](hubtask:whiteboard/${RETRO.id})\n`;
  const { page, failures, close } = await opened(browser, { owner: false, body, picture: art.dark, scheme: 'dark' });
  t.after(close);
  const drawn = embed(page);
  await drawn.waitFor({ timeout: 10_000 });
  const plate = drawn.locator('rect.plate[data-in-dark]');
  await plate.waitFor({ timeout: 10_000 });
  const fill = await plate.evaluate((rect) => getComputedStyle(rect).fill);
  const hex = values.dark.board.picturePlate;
  assert.equal(fill, `rgb(${[1, 3, 5].map((at) => parseInt(hex.slice(at, at + 2), 16)).join(', ')})`);
  const [box, picture] = await Promise.all([plate.boundingBox(), drawn.locator('image').first().boundingBox()]);
  assert.deepEqual([box.x, box.y, box.width, box.height].map(Math.round), [picture.x, picture.y, picture.width, picture.height].map(Math.round), 'the plate is not the picture\'s box');
  assert.deepEqual(failures, []);
});

test('chromium: an Amber board\'s embed draws its colour in the reader\'s tone, light and dark (UC-CNV-01 check 36)', async (t) => {
  const browser = await sharedChromium(t);
  const body = `Welcome to the team.\n\n![](hubtask:whiteboard/${RETRO.id})\n`;
  const rgb = (hex) => `rgb(${[1, 3, 5].map((at) => parseInt(hex.slice(at, at + 2), 16)).join(', ')})`;
  for (const scheme of ['light', 'dark']) {
    const { page, failures, close } = await opened(browser, { owner: false, body, scheme, colour: 'AMBER' });
    t.after(close);
    const drawn = embed(page);
    await drawn.waitFor({ timeout: 10_000 });
    const ground = await drawn.evaluate((svg) => getComputedStyle(svg.closest('figure')).backgroundColor);
    assert.equal(ground, rgb(values[scheme].board.paper.amber), `the embed in ${scheme} is not Amber's tone`);
    assert.deepEqual(failures, []);
  }
});

test('chromium: a note private mode covers is covered in the embed and in its words for whoever did not write it, before any live document (UC-CNV-05 check 7)', async (t) => {
  const body = `Welcome to the team.\n\n![](hubtask:whiteboard/${RETRO.id})\n`;
  const maker = '01a0e2e0-0000-7000-8000-0000000000f1';
  const elements = RETRO_ELEMENTS.map((e) => (e.id === 'n1' ? { ...e, text: 'Secret plan', covered_by: maker } : e));
  const { page, failures, close } = await opened(await sharedChromium(t), { owner: false, body, elements });
  t.after(close);
  const drawn = embed(page);
  await drawn.locator('[data-board-covered]').first().waitFor({ timeout: 10_000 });
  await page.locator('[data-board-words]').getByText('Covered').waitFor({ state: 'attached', timeout: 5_000 });
  assert.equal((await page.content()).includes('Secret plan'), false, 'a covered word stands in the page');
  assert.deepEqual(failures, []);
});
