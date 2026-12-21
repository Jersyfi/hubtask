// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A template is chosen, then put (UC-CNV-04 check 5, SC 3.2.2): a template put on each change of a
// choice filled the shared board with stacked copies for everyone drawing. In the gallery of
// *Put a template on the whiteboard…* (user-experience.md §7.2) choosing cards puts nothing; the
// dialog's own button puts the one chosen, once. The gallery offers the workspace's templates
// first, then the fifteen shipped (UC-CNV-12 check 2). Whoever may shape the workspace keeps the
// board or its chosen frame as a template from the board's menu, and every gallery offers it at once
// (UC-CNV-12 check 1); the dialog says how many notes private mode covers for them are left out,
// and offers no saving where nothing else is left (UC-CNV-12 check 1); each refusal is said in
// words and the dialog stays; a writer and a reader are offered no *Save as template* (UC-CNV-12
// check 3).

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { template } from '@hubtask/whiteboard';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, OTHER, PERMISSIONS, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0c1';
const BOARD = {
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', background: 'DOTS', background_color: 'DEFAULT', element_count: 0, elements: [], writable: true, trashed_at: null, scene_version: 2, scene_bytes: 2, file_count: 0,
  created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-10-30T09:00:00Z', version: 1,
};

test('chromium: choosing templates in the gallery puts nothing; the button puts the one chosen, once', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context } = await signedIn(browser, 1440, 900);
  t.after(() => context.close());
  // The realtime server's answer for an empty board: no update, and its state vector.
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: BOARD });
    if (path.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (path.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.waitFor({ timeout: 20_000 });
  // Before the live document arrives a writer's board takes no change (specification-client.md §3.3): a person acts once the title says so.
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
  const objects = () => canvas.locator('g.object, g.frame').count();
  assert.equal(await objects(), 0);

  await page.locator('[data-board-insert]').click();
  await page.getByRole('menuitem', { name: 'Template' }).click();
  const dialog = page.getByRole('dialog', { name: 'Insert a template' });
  await dialog.waitFor({ timeout: 5_000 });
  // The gallery is a choice: radios, one checked at a time.
  assert.equal(await dialog.getByRole('radio', { name: /^Empty/u }).count(), 0, 'a board already open offers no blank start');
  for (const each of ['Brainstorm', 'Flowchart', 'User story map']) {
    await dialog.getByRole('radio', { name: each }).check();
    assert.equal(await dialog.getByRole('radio', { name: each }).isChecked(), true);
    assert.equal(await dialog.getByRole('radio', { checked: true }).count(), 1, 'more than one template is chosen');
  }
  await page.waitForTimeout(300);
  assert.equal(await objects(), 0, 'choosing in the gallery put a template on the board');

  await dialog.getByRole('button', { name: 'Put on the whiteboard', exact: true }).click();
  await canvas.locator('g.frame').first().waitFor({ timeout: 5_000 });
  assert.equal(await dialog.count(), 0, 'the dialog stays open after putting');
  const put = await objects();
  assert.ok(put > 0, 'the button put nothing');
  await page.waitForTimeout(300);
  assert.equal(await objects(), put, 'one choice put two templates');
});

test('chromium: Insert › Template offers the workspace\'s templates first, then the fifteen shipped; one put is read and drawn (UC-CNV-12 check 2)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context } = await signedIn(browser, 1440, 900);
  t.after(() => context.close());
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
  });
  const OWN = { id: '01a0e2e0-0000-7000-8000-00000000b0d1', name: 'Release planning', description: 'Goals, risks, dates', element_count: 1, created_by: ACCOUNT.id, created_at: '2026-11-20T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-11-20T09:00:00Z', version: 1 };
  const read = [];
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: BOARD });
    if (path.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (path.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [] } });
    if (path.endsWith('/whiteboard-templates')) return route.fulfill({ json: { data: [OWN], page: { next_cursor: null, has_more: false, total: 1 } } });
    if (path.endsWith(`/whiteboard-templates/${OWN.id}`)) {
      read.push(OWN.id);
      return route.fulfill({ json: { ...OWN, scene_version: 2, elements: [{ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Goals', color_token: 'amber' }] } });
    }
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.waitFor({ timeout: 20_000 });
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });

  await page.locator('[data-board-insert]').click();
  await page.getByRole('menuitem', { name: 'Template' }).click();
  const dialog = page.getByRole('dialog', { name: 'Insert a template' });
  await dialog.getByRole('radio', { name: /^Release planning/ }).waitFor({ timeout: 5_000 });
  const radios = dialog.getByRole('radio');
  assert.equal(await radios.count(), 16, 'not the workspace\'s one and the fifteen shipped');
  assert.match(await radios.first().ariaSnapshot(), /Release planning/u, 'the workspace\'s template is not first');
  for (const shipped of ['Mind map', 'SWOT', 'Icebreaker']) {
    assert.equal(await dialog.getByRole('radio', { name: new RegExp(`^${shipped}`, 'u') }).count(), 1, `${shipped} is not offered`);
  }
  await dialog.getByRole('radio', { name: /^Release planning/ }).check();
  const drawn = read.length;
  await dialog.getByRole('button', { name: 'Put on the whiteboard', exact: true }).click();
  await canvas.locator('g.object').first().waitFor({ timeout: 5_000 });
  assert.equal(read.length, drawn + 1, 'the template was not read once to be put');
  assert.equal(await canvas.locator('g.object').count(), 1, 'not the template\'s one note');
});

/** Whether everything drawn lies in the room the top islands and the dock leave. */
const inRoom = (page) => page.evaluate(() => {
  const drawn = [...document.querySelectorAll('[role=application] g.frame, [role=application] g.object')].map((g) => g.getBoundingClientRect()).filter((r) => r.height > 0);
  const top = Math.max(...['title', 'people'].map((name) => document.querySelector(`[data-board-island="${name}"]`)?.getBoundingClientRect().bottom ?? 0));
  const foot = Math.min(...[...document.querySelectorAll('[data-board] .zoombar, [data-board] [role=toolbar][aria-label="Tools"]')].map((e) => e.getBoundingClientRect().top));
  const area = { top: Math.min(...drawn.map((r) => r.top)), bottom: Math.max(...drawn.map((r) => r.bottom)) };
  return { count: drawn.length, inside: drawn.length > 0 && area.top >= top && area.bottom <= foot, area, room: { top, foot } };
});

test('chromium: a board that opens with a template, and a template put on an empty board, are fitted into the room the islands and the dock leave at 1440', async (t) => {
  const browser = await sharedChromium(t);
  for (const [name, label] of [['SWOT', 'SWOT'], ['ICEBREAKER', 'Icebreaker']]) {
    for (const how of ['opened', 'put']) {
      const { page, context } = await signedIn(browser, 1440, 900);
      await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
        ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
      });
      let n = 0;
      const elements = how === 'opened' ? template(name, { at: { x: 0, y: 0 }, words: (word) => word, newId: () => `e${++n}` }) : [];
      await context.unroute('**/api/v1/**');
      await context.route('**/api/v1/**', (route) => {
        const path = new URL(route.request().url()).pathname;
        if (path.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: { ...BOARD, elements, element_count: elements.length } });
        if (path.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
        if (path.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [] } });
        return stub(route);
      });
      await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
      const canvas = page.getByRole('application');
      await canvas.waitFor({ timeout: 20_000 });
      if (how === 'put') {
        await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
        await page.locator('[data-board-insert]').click();
        await page.getByRole('menuitem', { name: 'Template' }).click();
        const dialog = page.getByRole('dialog', { name: 'Insert a template' });
        await dialog.getByRole('radio', { name: new RegExp(`^${label}`, 'u') }).check();
        await dialog.getByRole('button', { name: 'Put on the whiteboard', exact: true }).click();
      }
      await canvas.locator('g.frame, g.object').first().waitFor({ timeout: 10_000 });
      const shown = await inRoom(page);
      assert.ok(shown.inside, `${label} ${how} lies under an island or the dock: ${JSON.stringify(shown)}`);
      await context.close();
    }
  }
});

test('chromium 390 px: a phone offers no template on a board, neither in the board\'s menu nor in Insert (the concept\'s §6.10)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await signedIn(browser, 390, 844, { isMobile: true });
  t.after(() => context.close());
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: BOARD });
    if (path.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (path.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  await page.getByRole('application').waitFor({ timeout: 20_000 });
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Frames' }).waitFor({ timeout: 5_000 });
  assert.equal(await page.getByRole('menuitem', { name: 'Put a template on the whiteboard…' }).count(), 0, 'the board\'s menu offers a template on a phone');
  await page.keyboard.press('Escape');
  // The empty board's hint offers none either.
  await page.getByText('An empty whiteboard', { exact: true }).waitFor({ timeout: 10_000 });
  assert.equal(await page.getByRole('button', { name: 'Put a template on the whiteboard…' }).count(), 0, 'the empty board offers a template on a phone');
  // Nor does Insert, whose other things a phone keeps.
  await page.getByRole('button', { name: 'Insert', exact: true }).click();
  await page.getByRole('menuitem', { name: 'Emoji' }).waitFor({ timeout: 5_000 });
  assert.equal(await page.getByRole('menuitem', { name: 'Template', exact: true }).count(), 0, 'Insert offers a template on a phone');
  assert.deepEqual(failures, []);
});

const FRAMED = [
  { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 400, height: 300, text: 'Retro' },
  { id: 'n1', kind: 'STICKY', x: 40, y: 60, width: 160, height: 120, text: 'Liked', color_token: 'green' },
  { id: 'n2', kind: 'STICKY', x: 600, y: 60, width: 160, height: 120, text: 'Elsewhere', color_token: 'amber' },
];
const templateOf = (id, name, description = '') => ({ id, name, description, element_count: 2, created_by: ACCOUNT.id, created_at: '2026-12-01T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-12-01T09:00:00Z', version: 1 });

/** A drawn board, the workspace's templates as `own` holds them, and each POST answered by `answer`. */
async function framedBoard(browser, { permissions = MANIFEST.workspace_permissions, writable = true, answer, templates = [], elements = FRAMED, width = 1440, height = 900 } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height);
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
  });
  const own = [...templates];
  const posted = [];
  let listed = 0;
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    if (path.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, workspace_permissions: permissions } });
    if (path.endsWith(`/whiteboards/${BOARD_ID}`) && request.method() === 'PATCH') return route.fulfill({ json: { ...BOARD, title: 'Sprint 24', elements, element_count: elements.length, writable, version: 2 } });
    if (path.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: { ...BOARD, title: 'Sprint 24', elements, element_count: elements.length, writable } });
    if (path.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (path.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [] } });
    if (path.endsWith('/whiteboard-templates') && request.method() === 'POST') {
      const body = request.postDataJSON();
      posted.push(body);
      return answer(route, body, own);
    }
    if (path.endsWith('/whiteboard-templates')) { listed += 1; return route.fulfill({ json: { data: own, page: { next_cursor: null, has_more: false, total: own.length } } }); }
    const one = own.find((each) => path.endsWith(`/whiteboard-templates/${each.id}`));
    if (one) return route.fulfill({ json: { ...one, scene_version: 2, elements: FRAMED.slice(0, 2) } });
    if (/\/whiteboard-templates\/[^/]+$/u.test(path)) return route.fulfill({ status: 404, contentType: 'application/problem+json', json: { status: 404, code: 'not_found', detail_code: 'whiteboards.template_not_found' } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.locator('g.frame, g.object').first().waitFor({ timeout: 20_000 });
  await page.waitForFunction((word) => document.querySelector('[data-board-status]')?.textContent.includes(word), writable ? 'Saved' : 'Read only', { timeout: 10_000 });
  return { page, context, failures, canvas, own, posted, listed: () => listed };
}

/** Clicks a board point: the frame is chosen by its name above its top-left corner. */
async function clickBoard(page, x, y) {
  const at = await page.getByRole('application').evaluate((svg, [bx, by]) => {
    const [vx, vy, vw] = svg.getAttribute('viewBox').split(/\s+/u).map(Number);
    const rect = svg.getBoundingClientRect();
    const zoom = rect.width / vw;
    return { x: rect.x + (bx - vx) * zoom, y: rect.y + (by - vy) * zoom };
  }, [x, y]);
  await page.mouse.click(at.x, at.y);
}

const kept = (route, body, own) => {
  const made = templateOf('01a0e2e0-0000-7000-8000-00000000b0e1', body.name, body.description);
  own.push(made);
  return route.fulfill({ status: 201, json: { ...made, scene_version: 2, elements: FRAMED.slice(0, 2) } });
};

test('chromium: the board\'s menu keeps the chosen frame as a template under a name, and the gallery offers it at once (UC-CNV-12 check 1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas, posted, listed } = await framedBoard(browser, { answer: kept });
  t.after(() => context.close());
  await clickBoard(page, 10, -10);
  await canvas.locator('g.frame.chosen').waitFor({ timeout: 5_000 });

  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Save as template…' }).click();
  const dialog = page.getByRole('dialog', { name: 'Save as template' });
  await dialog.waitFor({ timeout: 5_000 });
  assert.equal(await dialog.getByRole('radio', { name: 'Frame “Retro”' }).isChecked(), true, 'the chosen frame is not what is kept');
  const name = dialog.getByRole('textbox', { name: 'Name' });
  assert.equal(await name.inputValue(), 'Retro', 'the name is not the frame\'s');
  await dialog.getByRole('radio', { name: 'Whole whiteboard' }).click();
  assert.equal(await name.inputValue(), 'Sprint 24', 'the whole board is not offered under its own name');
  await dialog.getByRole('radio', { name: 'Frame “Retro”' }).click();
  await name.fill('Sprint retro');
  await dialog.getByRole('textbox', { name: 'Description' }).fill('Our way with a check-in');
  const before = listed();
  await dialog.getByRole('button', { name: 'Save template' }).click();
  await page.getByText('Saved as the template “Sprint retro”.', { exact: false }).first().waitFor({ timeout: 5_000 });

  assert.deepEqual(posted, [{ name: 'Sprint retro', description: 'Our way with a check-in', whiteboard_id: BOARD_ID, frame: 'f1' }]);
  assert.equal(await dialog.count(), 0, 'the dialog stays open after keeping');
  await page.locator('[data-board-insert]').click();
  await page.getByRole('menuitem', { name: 'Template' }).click();
  const gallery = page.getByRole('dialog', { name: 'Insert a template' });
  await gallery.getByRole('radio', { name: /^Sprint retro/ }).waitFor({ timeout: 5_000 });
  assert.ok(listed() > before, 'the list was not read again after keeping');
  assert.match(await gallery.getByRole('radio').first().ariaSnapshot(), /Sprint retro/u, 'the new template is not offered first');
  assert.deepEqual(failures, []);
});

test('chromium: Save as template says how many notes covered for the person are left out, and saves nothing where only those are (UC-CNV-12 check 1)', async (t) => {
  const browser = await sharedChromium(t);
  // Private mode: Mara's note and the arrow tied to it are covered for the person saving; their own covered note is not.
  const elements = [
    ...FRAMED,
    { id: 'n3', kind: 'STICKY', x: 220, y: 60, width: 160, height: 120, text: 'Mine', color_token: 'green', covered_by: ACCOUNT.id },
    { id: 'n4', kind: 'STICKY', x: 900, y: 60, width: 160, height: 120, text: 'Maras', color_token: 'amber', covered_by: OTHER.id },
    { id: 'c1', kind: 'CONNECTOR', from: 'n2', to: 'n4', x: 0, y: 0, width: 0, height: 0 },
    { id: 'f2', kind: 'FRAME', x: 860, y: 0, width: 300, height: 300, text: 'Hers' },
  ];
  const { page, context, failures, canvas, posted } = await framedBoard(browser, { answer: kept, elements });
  t.after(() => context.close());
  const open = async () => {
    await page.getByRole('button', { name: 'More on this whiteboard' }).click();
    await page.getByRole('menuitem', { name: 'Save as template…' }).click();
    const dialog = page.getByRole('dialog', { name: 'Save as template' });
    await dialog.waitFor({ timeout: 5_000 });
    return dialog;
  };
  const line = 'covered note of another person is left out. Save again after Reveal to include them.';

  // The whole board: Mara's note is counted; one's own is not; what comes along is everything else.
  let dialog = await open();
  await dialog.getByText(`1 ${line}`, { exact: true }).waitFor({ timeout: 5_000 });
  assert.equal(await dialog.getByText('Everything else on the whiteboard comes along as it stands', { exact: false }).count(), 1, 'everything else is not said to come along');
  assert.equal(await dialog.getByText('Everything on the whiteboard comes along', { exact: false }).count(), 0, 'everything is said to come along though a note is left out');
  await dialog.getByRole('button', { name: 'Save template' }).click();
  await page.getByText('Saved as the template “Sprint 24”.', { exact: false }).first().waitFor({ timeout: 5_000 });
  assert.deepEqual(posted, [{ name: 'Sprint 24', description: '', whiteboard_id: BOARD_ID }]);

  // A frame holding only Mara's covered note: nothing but the empty frame would be kept, which the
  // dialog says in its body in place of the count, and it draws no empty frame as the template.
  const onlyCovered = 'Everything here is covered for you. Save it after Reveal.';
  await clickBoard(page, 870, -10);
  await canvas.locator('g.frame.chosen').waitFor({ timeout: 5_000 });
  dialog = await open();
  assert.equal(await dialog.getByRole('radio', { name: 'Frame “Hers”' }).isChecked(), true);
  await dialog.getByRole('paragraph').filter({ hasText: onlyCovered }).waitFor({ timeout: 5_000 });
  assert.equal(await dialog.getByText(line, { exact: false }).count(), 0, 'a frame of only covered content says a note is left out to save again');
  assert.equal(await dialog.locator('[data-template-kept] svg').count(), 0, 'the empty frame is drawn as the template');
  assert.equal(await dialog.getByRole('button', { name: 'Save template' }).getAttribute('aria-disabled'), 'true');

  // The frame "Retro" holds nothing covered for the person: no line.
  await dialog.getByRole('button', { name: 'Cancel' }).last().click();
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  await clickBoard(page, 10, -10);
  dialog = await open();
  assert.equal(await dialog.getByRole('radio', { name: 'Frame “Retro”' }).isChecked(), true);
  assert.equal(await dialog.getByText(line, { exact: false }).count(), 0, 'a frame without covered notes says some are left out');
  assert.equal(await dialog.getByText('Everything in the frame comes along as it stands', { exact: false }).count(), 1, 'a frame without covered notes does not say everything comes along');
  assert.deepEqual(failures, []);

  // A board holding nothing but Mara's covered note: nothing is left to keep, and saving waits with its reason.
  const only = await framedBoard(browser, { answer: kept, elements: [elements[4]] });
  t.after(() => only.context.close());
  await only.page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await only.page.getByRole('menuitem', { name: 'Save as template…' }).click();
  const alone = only.page.getByRole('dialog', { name: 'Save as template' });
  await alone.getByRole('paragraph').filter({ hasText: onlyCovered }).waitFor({ timeout: 5_000 });
  assert.equal(await alone.locator('[data-template-kept] svg').count(), 0, 'nothing kept is drawn as the template');
  assert.equal(await alone.getByText(line, { exact: false }).count(), 0, 'a board of only covered content says a note is left out to save again');
  const save = alone.getByRole('button', { name: 'Save template' });
  assert.equal(await save.getAttribute('aria-disabled'), 'true', 'a template of nothing but covered notes can be saved');
  const reason = await save.evaluate((button) => document.getElementById(button.getAttribute('aria-describedby') ?? '')?.textContent?.trim());
  assert.equal(reason, 'Everything here is covered for you. Save it after Reveal.');
  assert.equal(await alone.getByText('comes along as it stands', { exact: false }).count(), 0, 'something is said to come along where nothing is kept');
  assert.deepEqual(only.failures, []);
});

test('chromium: each refusal of Save as template is said in words, and the dialog stays as it was to try again', async (t) => {
  const browser = await sharedChromium(t);
  const problem = (status, code, detail, params, fieldErrors) => ({ status, contentType: 'application/problem+json', json: { status, code, ...(detail ? { detail_code: detail } : {}), ...(params ? { params } : {}), ...(fieldErrors ? { field_errors: fieldErrors } : {}) } });
  const refusals = [
    [problem(409, 'conflict', 'whiteboards.template_name_taken'), 'A whiteboard template of this name exists already. Choose another name.'],
    [problem(409, 'conflict', 'whiteboards.templates_full', { maximum: '200' }), 'A workspace keeps at most 200 whiteboard templates. Remove one the workspace no longer needs to make room.'],
    [problem(422, 'validation_failed', 'whiteboards.template_empty', undefined, [{ path: '/elements', code: 'whiteboards.template_empty' }]), 'A template needs at least one object.'],
    [problem(422, 'validation_failed', 'whiteboards.too_many_elements', { maximum: '5000' }), 'at most 5000 objects'],
    [problem(422, 'validation_failed', 'whiteboards.template_description_malformed', undefined, [{ path: '/description', code: 'whiteboards.template_description_malformed' }]), 'The description holds characters that cannot be stored.'],
    [problem(404, 'not_found', 'whiteboards.media_not_found'), 'There is no such file you may place'],
    [problem(422, 'validation_failed', 'whiteboards.scene_too_large', { maximum: '4194304', size: '5000000' }), 'objects may take at most 4'],
    [problem(404, 'not_found', 'whiteboards.not_found'), 'The whiteboard was not found.'],
    [problem(403, 'forbidden'), 'You do not have permission for this action.'],
    // A template's definition is written online only: not kept, and said so (offline-sync.md §1).
    ['offline', 'This needs a connection. It is not kept on this device, and the server cannot be reached right now.'],
  ];
  let at = 0;
  const answer = (route, body, own) => {
    const next = refusals[at++];
    if (!next) return kept(route, body, own);
    return next[0] === 'offline' ? route.abort('internetdisconnected') : route.fulfill(next[0]);
  };
  const { page, context, posted } = await framedBoard(browser, { answer });
  t.after(() => context.close());
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Save as template…' }).click();
  const dialog = page.getByRole('dialog', { name: 'Save as template' });
  await dialog.waitFor({ timeout: 5_000 });
  assert.equal(await dialog.getByRole('radio').count(), 0, 'no frame is chosen, yet a choice of what is offered');
  const name = dialog.getByRole('textbox', { name: 'Name' });
  await name.fill('Release planning');
  for (const [, words] of refusals) {
    await dialog.getByRole('button', { name: 'Save template' }).click();
    await dialog.getByText(words, { exact: false }).first().waitFor({ timeout: 5_000 });
    assert.equal(await name.inputValue(), 'Release planning', `after “${words}” the name is gone`);
    assert.equal(await dialog.getByRole('button', { name: 'Save template' }).isEnabled(), true, `after “${words}” the dialog cannot be used again`);
  }
  await dialog.getByRole('button', { name: 'Save template' }).click();
  await page.getByText('Saved as the template “Release planning”.', { exact: false }).first().waitFor({ timeout: 5_000 });
  assert.equal(posted.length, refusals.length + 1, 'not one request a press');
  assert.deepEqual(posted.at(-1), { name: 'Release planning', description: '', whiteboard_id: BOARD_ID });
});

test('chromium: a writer and a reader of the board are offered no Save as template (UC-CNV-12 check 3)', async (t) => {
  const browser = await sharedChromium(t);
  for (const [who, permissions, writable] of [['writer', PERMISSIONS.MEMBER, true], ['reader', PERMISSIONS.VIEWER, false]]) {
    const { page, context } = await framedBoard(browser, { permissions, writable, answer: kept });
    await page.getByRole('button', { name: 'More on this whiteboard' }).click();
    await page.getByRole('menu').waitFor({ timeout: 5_000 });
    assert.equal(await page.getByRole('menuitem', { name: 'Save as template…' }).count(), 0, `a ${who} is offered Save as template`);
    assert.ok(await page.getByRole('menuitem').count() > 0);
    await context.close();
  }
  // The same board for the owner offers it: the walk tells the two apart.
  const { page, context } = await framedBoard(browser, { answer: kept });
  t.after(() => context.close());
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Save as template…' }).waitFor({ timeout: 5_000 });
  // On a phone the owner is offered no template on a board either (scene templates, the concept's §6.10).
  const phone = await framedBoard(browser, { answer: kept, width: 390, height: 844 });
  t.after(() => phone.context.close());
  await phone.page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await phone.page.getByRole('menuitem', { name: 'Frames' }).waitFor({ timeout: 5_000 });
  assert.equal(await phone.page.getByRole('menuitem', { name: 'Save as template…' }).count(), 0, 'a phone offers Save as template');
});

test('chromium: Insert › Template finds templates by their words, says what the chosen one puts, and leads whoever may shape the workspace to manage them (scene templates 1)', async (t) => {
  const browser = await sharedChromium(t);
  const templates = [templateOf('01a0e2e0-0000-7000-8000-00000000b0e2', 'Release planning', 'Goals, risks, dates'), templateOf('01a0e2e0-0000-7000-8000-00000000b0e3', 'Sprint retro', 'Our way')];
  for (const [who, permissions, manages] of [['owner', MANIFEST.workspace_permissions, true], ['writer', PERMISSIONS.MEMBER, false]]) {
    const { page, context, failures } = await framedBoard(browser, { permissions, answer: kept, templates });
    await page.locator('[data-board-insert]').click();
    await page.getByRole('menuitem', { name: 'Template' }).click();
    const dialog = page.getByRole('dialog', { name: 'Insert a template' });
    await dialog.getByRole('radio', { name: /^Release planning/u }).waitFor({ timeout: 5_000 });
    assert.equal(await dialog.getByRole('link', { name: 'Manage templates' }).count(), manages ? 1 : 0, `a ${who} is ${manages ? 'not ' : ''}led to manage the templates`);
    if (manages) assert.equal(await dialog.getByRole('link', { name: 'Manage templates' }).getAttribute('href'), '/administration/whiteboards');
    await dialog.getByRole('searchbox', { name: 'Search the templates' }).fill('RISKS');
    await dialog.getByRole('radio', { name: /^Sprint retro/u }).waitFor({ state: 'detached', timeout: 5_000 });
    assert.equal(await dialog.getByRole('radio').count(), 1, 'the search does not narrow to the one template whose line holds the words');
    await dialog.getByText('In this workspace · 1', { exact: true }).waitFor({ timeout: 5_000 });
    await dialog.getByRole('searchbox', { name: 'Search the templates' }).fill('kanban');
    assert.equal(await dialog.getByRole('radio').count(), 1);
    // A group's head counts the matches, not all it holds.
    await dialog.getByText('From Hubtask · 1', { exact: true }).waitFor({ timeout: 5_000 });
    await dialog.getByRole('radio', { name: /^Kanban sketch/u }).check();
    await dialog.getByText('“Kanban sketch” · ', { exact: false }).waitFor({ timeout: 5_000 });
    assert.match(await dialog.locator('[data-template-summary]').innerText(), /^“Kanban sketch” · \d+ frames?, \d+ objects?$/u);
    // A search that hides the chosen card leaves no choice: nothing is summed up or offered to be put.
    const put = dialog.getByRole('button', { name: 'Put on the whiteboard', exact: true });
    assert.equal(await put.getAttribute('aria-disabled'), null);
    await dialog.getByRole('searchbox', { name: 'Search the templates' }).fill('retro');
    await dialog.getByRole('radio', { name: /^Kanban sketch/u }).waitFor({ state: 'detached', timeout: 5_000 });
    await dialog.locator('[data-template-summary]').waitFor({ state: 'detached', timeout: 5_000 });
    assert.equal(await put.getAttribute('aria-disabled'), 'true', 'the hidden choice can still be put');
    await dialog.getByText('The search hides the chosen template.').first().waitFor({ state: 'attached', timeout: 5_000 });
    await dialog.getByRole('searchbox', { name: 'Search the templates' }).fill('kanban');
    await dialog.locator('[data-template-summary]').waitFor({ timeout: 5_000 });
    assert.equal(await put.getAttribute('aria-disabled'), null, 'the choice shown again is not offered again');
    await dialog.getByRole('searchbox', { name: 'Search the templates' }).fill('nothing like this');
    await dialog.getByText('No template matches “nothing like this”.').waitFor({ timeout: 5_000 });
    assert.deepEqual(failures, []);
    await context.close();
  }
});

test('chromium: a template removed elsewhere is not offered when Insert › Template opens again, and a put it refuses reads the list again', async (t) => {
  const browser = await sharedChromium(t);
  const templates = [templateOf('01a0e2e0-0000-7000-8000-00000000b0e2', 'Release planning'), templateOf('01a0e2e0-0000-7000-8000-00000000b0e3', 'Sprint retro')];
  const { page, context, own, failures } = await framedBoard(browser, { answer: kept, templates });
  t.after(() => context.close());
  const open = async () => {
    await page.locator('[data-board-insert]').click();
    await page.getByRole('menuitem', { name: 'Template' }).click();
    const dialog = page.getByRole('dialog', { name: 'Insert a template' });
    await dialog.waitFor({ timeout: 5_000 });
    return dialog;
  };
  let dialog = await open();
  await dialog.getByRole('radio', { name: /^Release planning/u }).waitFor({ timeout: 5_000 });
  await dialog.getByRole('button', { name: 'Cancel' }).last().click();
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });

  // An administrator removes it in another tab: the list held here still names it.
  own.splice(0, 1);
  dialog = await open();
  await dialog.getByRole('radio', { name: /^Release planning/u }).waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await dialog.getByRole('radio', { name: /^Sprint retro/u }).count(), 1, 'the template still kept is not offered');

  // Removed while the dialog is open: the put is refused, said, and the list is read again.
  await dialog.getByRole('radio', { name: /^Sprint retro/u }).check();
  own.splice(0, 1);
  const reread = page.waitForRequest((request) => request.method() === 'GET' && new URL(request.url()).pathname.endsWith('/whiteboard-templates'), { timeout: 5_000 });
  await dialog.getByRole('button', { name: 'Put on the whiteboard', exact: true }).click();
  await page.getByText('The workspace has no such whiteboard template.', { exact: false }).first().waitFor({ timeout: 5_000 });
  await reread;
  dialog = await open();
  await dialog.getByRole('radio', { name: /^Mind map/u }).waitFor({ timeout: 5_000 });
  assert.equal(await dialog.getByRole('radio', { name: /^Sprint retro/u }).count(), 0, 'the refused template is still offered');
  assert.equal(await dialog.getByRole('radio').first().isChecked(), true, 'the choice did not fall to the first card');
  assert.deepEqual(failures, []);
});
