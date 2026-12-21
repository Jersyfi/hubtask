// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Who else is on a board (UC-CNV-05 check 3): a reader who may not write sees another person's
// cursor with their name and the list of who is there, follows their view, and stops following
// once they move the board themselves; one person with two tabs is listed once, and followed to
// the view that moved last; whoever presents stands first, marked, with *Follow* (D-21); a follow
// begun in a presentation ends with it, and any follow when its person leaves, each said (checks 3
// and 8); another person's restore names the version by its seconds where two share a minute.
// The realtime socket is played by the test, speaking the editors' framing: a sync step 2 with
// an empty drawing, then awareness updates for Ada's views.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { ACCOUNT, HUB, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0e1';
const BOARD = {
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', background: 'DOTS', background_color: 'DEFAULT', element_count: 1, writable: false, trashed_at: null, scene_version: 2, scene_bytes: 108, file_count: 0,
  elements: [{ id: 's1', kind: 'STICKY', x: 40, y: 40, width: 160, height: 160, text: 'Pairing', color_token: 'green' }],
  created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-10-30T09:00:00Z', version: 1,
};

const ADA = 4242;

function varUint(n) {
  const out = [];
  while (n > 0x7f) { out.push(0x80 | (n & 0x7f)); n = Math.floor(n / 128); }
  out.push(n);
  return out;
}
const varBytes = (bytes) => [...varUint(bytes.length), ...bytes];

/** One awareness message for one of Ada's views at a clock, in y-protocols' encoding inside the editors' frame. */
function awareness(clock, state, client = ADA) {
  const update = [...varUint(1), ...varUint(client), ...varUint(clock), ...varBytes([...Buffer.from(JSON.stringify(state))])];
  return Buffer.from([...varUint(1), ...varBytes(update)]);
}
const EMPTY_DRAWING = Buffer.from([0, 1, ...varBytes([0, 0])]);

/** The reader on the board, the socket played by `opened`: it gets the empty drawing and whatever `opened` sends. */
async function onBoard(browser, opened, { heard = false, width = 1280, height = 900, account, refused = false, locale = 'en', versions = [] } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height);
  // `heard`: every text a live region takes, from the first paint on, in `window.heard`.
  if (heard) await context.addInitScript(() => {
    window.heard = [];
    new MutationObserver((changes) => {
      for (const change of changes) {
        const at = change.target.nodeType === 1 ? change.target : change.target.parentElement;
        const region = at?.closest?.('[aria-live]');
        if (region?.textContent.trim()) window.heard.push(region.textContent.trim());
      }
    }).observe(document, { subtree: true, childList: true, characterData: true });
  });
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.send(EMPTY_DRAWING);
    opened(ws);
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', async (route) => {
    const at = new URL(route.request().url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: BOARD });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/versions`)) return route.fulfill({ json: { data: versions } });
    if (at.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [] } });
    // `account`: the reader's own account is answered once it settles, so the board can be there before it.
    if (account && at.endsWith('/accounts/me')) await account;
    // `refused`: the read of the reader's own account ends without one, once `account` settles.
    if (refused && at.endsWith('/accounts/me')) return route.fulfill({ status: 403, contentType: 'application/problem+json', body: JSON.stringify({ status: 403, code: 'forbidden' }) });
    if (locale !== 'en' && at.endsWith('/accounts/me')) return route.fulfill({ json: { ...ACCOUNT, locale } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  return { page, context, failures };
}

/** The middle of what the canvas shows, read from its viewBox. */
async function centreOf(page) {
  const [x, y, w, h] = (await page.getByRole('application').getAttribute('viewBox')).split(/\s+/).map(Number);
  return { x: x + w / 2, y: y + h / 2 };
}

test('chromium: a reader sees who is there, follows them, and stops when they move the board', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await signedIn(browser, 1280, 900);
  t.after(() => context.close());
  const told = [];
  let socket;
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    socket = ws;
    ws.onMessage((message) => told.push(message));
    ws.send(EMPTY_DRAWING);
    ws.send(awareness(1, { name: 'Ada', cursor: { x: 120, y: 80 }, view: { x: 2000, y: 1500, zoom: 1 } }));
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const at = new URL(route.request().url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: BOARD });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);

  const canvas = page.getByRole('application');
  await canvas.locator('g.peer').getByText('Ada', { exact: true }).waitFor({ timeout: 15_000 });
  assert.ok(told.length > 0, 'the reader told the others nothing of where they are');

  // The faces top right (W-5): a click on one follows, and a frame in their colour says so.
  await page.locator('[data-board-here]').click();
  const follow = page.getByRole('button', { name: 'Follow', exact: true });
  await page.locator('[data-board-people]').getByText('Here now · 2').waitFor();
  await follow.click();
  // A toggle keeps its name: pressed, it is still Follow.
  await page.getByRole('button', { name: 'Follow', exact: true, pressed: true }).waitFor();
  await page.locator('[data-board-following]').getByText('You follow Ada').waitFor();
  assert.notEqual(await page.locator('.stage').evaluate((stage) => getComputedStyle(stage).boxShadow), 'none', 'following draws no frame');
  await page.keyboard.press('Escape');
  let centre = await centreOf(page);
  assert.ok(Math.abs(centre.x - 2000) < 2 && Math.abs(centre.y - 1500) < 2, `the follower looks at ${JSON.stringify(centre)}`);

  // Ada moves on, and the follower with her.
  socket.send(awareness(2, { name: 'Ada', cursor: { x: 300, y: 200 }, view: { x: 600, y: 400, zoom: 1 } }));
  await page.waitForFunction(() => {
    const [x, , w] = document.querySelector('[role="application"]').getAttribute('viewBox').split(/\s+/).map(Number);
    return Math.abs(x + w / 2 - 600) < 2;
  });

  // The reader carries the board themselves, with the wheel (a drag on the empty board draws a
  // selection box, W-11): following ends, and Ada's next move leaves the view.
  const area = await canvas.boundingBox();
  await page.mouse.move(area.x + area.width / 2, area.y + area.height / 2);
  await page.mouse.wheel(80, 40);
  await page.locator('[data-board-following]').waitFor({ state: 'detached' });
  centre = await centreOf(page);
  socket.send(awareness(3, { name: 'Ada', cursor: { x: 0, y: 0 }, view: { x: -3000, y: -3000, zoom: 1 } }));
  await page.waitForTimeout(300);
  const after = await centreOf(page);
  assert.ok(Math.abs(after.x - centre.x) < 2 && Math.abs(after.y - centre.y) < 2, 'the view still followed after the reader moved it');
  assert.deepEqual(failures, []);
});

test('chromium: one person with two tabs is one face and one row, and is followed to the view that moved last (D-22)', async (t) => {
  const browser = await sharedChromium(t);
  let socket;
  const ada = { account: '01a0e2e0-0000-7000-8000-0000000000ad', name: 'Ada Lovelace' };
  const { page, context, failures } = await onBoard(browser, (ws) => {
    socket = ws;
    ws.send(awareness(1, { ...ada, cursor: { x: 120, y: 80 }, view: { x: 2000, y: 1500, zoom: 1 } }, ADA));
    ws.send(awareness(1, { ...ada, cursor: { x: 60, y: 60 }, view: { x: -800, y: -600, zoom: 1 } }, ADA + 1));
    // This person's own other tab: no pointer, no face, no row.
    ws.send(awareness(1, { account: ACCOUNT.id, name: 'Own other tab', cursor: { x: 90, y: 90 }, view: { x: 0, y: 0, zoom: 1 } }, ADA + 2));
  });
  t.after(() => context.close());
  const here = page.locator('[data-board-here]');
  await here.waitFor({ timeout: 15_000 });
  // Both views have arrived: each draws its cursor, while the island lists the person once.
  await page.waitForFunction(() => document.querySelectorAll('[role="application"] g.peer').length === 2, null, { timeout: 10_000 });
  assert.equal((await here.textContent()).match(/Ada Lovelace/gu)?.length, 1, 'one person in two tabs is named twice to a screen reader');
  assert.equal(await here.locator('.avatar').count(), 1, 'one person in two tabs shows two faces');
  await here.click();
  await page.locator('[data-board-people]').getByText('Here now · 2').waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('[data-board-people]').getByRole('button', { name: 'Follow', exact: true }).count(), 1, 'one person in two tabs has two rows');

  // The second view moves: following Ada goes there, not to the view that stood still.
  socket.send(awareness(2, { ...ada, view: { x: 600, y: 400, zoom: 1 } }, ADA + 1));
  await page.getByRole('button', { name: 'Follow', exact: true }).click();
  await page.waitForFunction(() => {
    const [x, , w] = document.querySelector('[role="application"]').getAttribute('viewBox').split(/\s+/).map(Number);
    return Math.abs(x + w / 2 - 600) < 2;
  }, null, { timeout: 5_000 });
  // The view that moved goes away: Ada is still here, and still followed, to her other view.
  socket.send(Buffer.from([...varUint(1), ...varBytes([...varUint(1), ...varUint(ADA + 1), ...varUint(3), ...varBytes([...Buffer.from('null')])])]));
  socket.send(awareness(2, { ...ada, view: { x: 2100, y: 1500, zoom: 1 } }, ADA));
  await page.waitForFunction(() => {
    const [x, , w] = document.querySelector('[role="application"]').getAttribute('viewBox').split(/\s+/).map(Number);
    return Math.abs(x + w / 2 - 2100) < 2;
  }, null, { timeout: 5_000 });
  await page.locator('[data-board-following]').getByText('You follow Ada').waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('[role="application"] g.peer', { hasText: 'Own' }).count(), 0, 'one\'s own other tab draws a pointer');
  // Her last view leaves: she is followed no more, and the follow bar goes.
  socket.send(Buffer.from([...varUint(1), ...varBytes([...varUint(1), ...varUint(ADA), ...varUint(3), ...varBytes([...Buffer.from('null')])])]));
  await page.locator('[data-board-following]').waitFor({ state: 'detached', timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: whoever presents stands first in the island, named as presenting, said once, and Follow follows them (D-21)', async (t) => {
  const browser = await sharedChromium(t);
  let socket;
  const sven = { account: '01a0e2e0-0000-7000-8000-0000000000b5', name: 'Sven Roth', view: { x: -500, y: -500, zoom: 1 } };
  const ada = { account: '01a0e2e0-0000-7000-8000-0000000000ad', name: 'Ada Lovelace', view: { x: 900, y: 700, zoom: 1 } };
  const { page, context, failures } = await onBoard(browser, (ws) => {
    socket = ws;
    ws.send(awareness(1, sven, ADA + 7));
    ws.send(awareness(1, ada, ADA));
  }, { heard: true });
  t.after(() => context.close());
  const here = page.locator('[data-board-here]');
  await page.waitForFunction(() => (document.querySelector('[data-board-here]')?.textContent ?? '').includes('Ada Lovelace'), null, { timeout: 15_000 });
  assert.equal(await here.locator('[data-board-presenter]').count(), 0, 'somebody is marked as presenting before anyone presents');
  const said = () => page.evaluate(() => window.heard.filter((text) => text.includes('Ada presents.')).length);

  // Ada starts presenting: she stands first, marked, and the device says so once.
  socket.send(awareness(2, { ...ada, presenting: { frame: 'f1' } }, ADA));
  await here.locator('[data-board-presenter]').waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => window.heard.some((text) => text.includes('Ada presents.')), null, { timeout: 5_000 });
  const names = await here.evaluate((button) => button.textContent);
  assert.ok(names.includes('Here now: Ada Lovelace, presenting, Sven Roth'), `the island does not name the presenter first: ${names}`);
  const first = await here.evaluate((button) => button.querySelector('.avatar')?.getAttribute('aria-label'));
  assert.equal(first, 'Ada Lovelace', 'the presenter\'s face is not the first');
  // The next frame is no new start: asserted once following has read the message after it.
  socket.send(awareness(3, { ...ada, presenting: { frame: 'f2' } }, ADA));

  // Her row comes first, says "presents", and its Follow is the primary act; it follows her.
  await here.click();
  const rows = page.locator('[data-board-people] .person');
  await rows.first().getByText('presents', { exact: true }).waitFor({ timeout: 5_000 });
  assert.ok((await rows.first().textContent()).includes('Ada Lovelace'), 'the presenter\'s row is not the first');
  const follow = rows.first().getByRole('button', { name: 'Follow', exact: true });
  assert.equal(await follow.getAttribute('data-tone'), 'primary', 'the presenter\'s Follow is not the primary act');
  // The list wraps its words within the popover at 1280: no act and no sentence is cut at its edge.
  const cut = await page.locator('[data-board-people]').evaluate((list) => {
    const edge = list.getBoundingClientRect().right;
    return [...list.querySelectorAll('*')].filter((each) => each.getBoundingClientRect().right > edge + 0.5).map((each) => each.textContent.trim());
  });
  assert.deepEqual(cut, [], 'the list runs past its popover');
  await follow.click();
  await page.locator('[data-board-following]').getByText('You follow Ada').waitFor({ timeout: 5_000 });
  // Followed, the row's act is the pressed toggle of every row, never a pressed primary.
  const following = rows.first().getByRole('button', { name: 'Follow', exact: true, pressed: true });
  assert.deepEqual([await following.getAttribute('aria-pressed'), await following.getAttribute('data-tone')], ['true', 'subtle']);
  assert.equal(await following.evaluate((button) => button === document.activeElement), true, 'the focus left the presenter\'s row');
  await page.waitForFunction(() => {
    const [x, , w] = document.querySelector('[role="application"]').getAttribute('viewBox').split(/\s+/).map(Number);
    return Math.abs(x + w / 2 - 900) < 2;
  }, null, { timeout: 5_000 });
  assert.equal(await said(), 1, 'the start of presenting is not said exactly once');
  assert.deepEqual(failures, []);
});

test('chromium 390 px: the phone\'s sheet of who is here says the count once in its header, its rows within the header\'s padding, and the presenter\'s badge clear of the initials (D-21, D-22)', async (t) => {
  const browser = await sharedChromium(t);
  const sven = { account: '01a0e2e0-0000-7000-8000-0000000000b5', name: 'Sven Roth', view: { x: -500, y: -500, zoom: 1 } };
  const ada = { account: '01a0e2e0-0000-7000-8000-0000000000ad', name: 'Ada Lovelace', view: { x: 900, y: 700, zoom: 1 }, presenting: { frame: 'f1' } };
  const { page, context, failures } = await onBoard(browser, (ws) => {
    ws.send(awareness(1, sven, ADA + 7));
    ws.send(awareness(1, ada, ADA));
  }, { width: 390, height: 844 });
  t.after(() => context.close());
  const here = page.locator('[data-board-here]');
  await here.locator('[data-board-presenter]').waitFor({ timeout: 15_000 });
  await page.waitForFunction(() => (document.querySelector('[data-board-here]')?.textContent ?? '').includes('Sven Roth'), null, { timeout: 10_000 });
  // The badge stands at the face's bottom-end corner, outside the initials.
  const face = await here.evaluate((button) => {
    const box = (el) => { const r = el.getBoundingClientRect(); return { left: r.left, right: r.right, top: r.top, bottom: r.bottom }; };
    const presenter = button.querySelector('[data-board-presenter]');
    const range = document.createRange();
    range.selectNodeContents(presenter.querySelector('.initials'));
    return { avatar: box(presenter.querySelector('.avatar')), initials: box(range), badge: box(presenter.querySelector('.badge')), next: box(presenter.nextElementSibling.querySelector('.avatar')) };
  });
  const meets = (a, b) => a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;
  assert.ok(!meets(face.badge, face.initials), `the badge covers the initials: ${JSON.stringify(face)}`);
  assert.ok(face.badge.right <= face.next.left, `the next face starts under the badge: ${JSON.stringify(face)}`);
  await here.click();
  const sheet = page.getByRole('dialog', { name: 'Here now · 3' });
  await sheet.waitFor({ timeout: 5_000 });
  assert.equal(await sheet.getByText('Here now', { exact: true }).count(), 0, 'the sheet says "Here now" above its count');
  assert.equal(await sheet.getByText('Here now · 3', { exact: true }).count(), 1, 'the sheet does not say the count once');
  const sizes = await sheet.evaluate((root) => {
    const title = root.querySelector('h2, [data-sheet-title], .title');
    const rows = [...root.querySelectorAll('[data-board-people] .person')].map((row) => row.getBoundingClientRect());
    const acts = [...root.querySelectorAll('[data-board-people] .person button')].map((b) => b.getBoundingClientRect().right);
    const head = title?.getBoundingClientRect();
    return { title: head && { left: head.left, right: head.right }, rows: rows.map((r) => ({ left: r.left, right: r.right })), acts, width: window.innerWidth };
  });
  // The rows and their acts keep the title's inset on both sides; the presenter's primary Follow too.
  for (const row of sizes.rows) assert.deepEqual([row.left, row.right], [sizes.title.left, sizes.width - sizes.title.left], `a row runs past the title's inset: ${JSON.stringify(sizes)}`);
  for (const right of sizes.acts) assert.ok(right <= sizes.width - sizes.title.left, `an act runs to ${right} of ${sizes.width}`);
  assert.deepEqual(failures, []);
});

test('chromium: one\'s own other view has no face, and its start of presenting is neither said nor followed; its call brings this view, which follows it with its trail (D-22)', async (t) => {
  const browser = await sharedChromium(t);
  let socket;
  const ada = { account: '01a0e2e0-0000-7000-8000-0000000000ad', name: 'Ada Lovelace', cursor: { x: 120, y: 80 }, view: { x: 2000, y: 1500, zoom: 1 } };
  const own = { account: ACCOUNT.id, name: ACCOUNT.display_name, writes: 2, cursor: { x: 90, y: 90 }, view: { x: -900, y: -700, zoom: 1 } };
  const { page, context, failures } = await onBoard(browser, (ws) => {
    socket = ws;
    ws.send(awareness(1, own, ADA + 2));
    ws.send(awareness(1, ada, ADA));
  }, { heard: true });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.peer').getByText('Ada Lovelace', { exact: true }).waitFor({ timeout: 15_000 });
  const here = page.locator('[data-board-here]');
  assert.equal(await here.locator('.avatar').count(), 1, 'one\'s own other view has a face');
  assert.equal(await canvas.locator('g.peer', { hasText: 'Jérôme' }).count(), 0, 'one\'s own other view draws a pointer with one\'s name');

  // The other view starts presenting: nothing is said, and this view stays where it is (D-21, D-22).
  const presenting = { ...own, presenting: { frame: 'f1' }, trail: [-920, -710, -900, -700] };
  socket.send(awareness(2, presenting, ADA + 2));
  // Ada's pointer moves after it: once it is drawn there, the start has been read.
  socket.send(awareness(2, { ...ada, cursor: { x: 300, y: 200 } }, ADA));
  await canvas.locator('g.peer[transform^="translate(300 200)"]').waitFor({ timeout: 5_000 });
  const bar = page.locator('[data-board-following]');
  assert.equal(await bar.count(), 0, 'one\'s own other view was followed as it started presenting');
  assert.equal(await canvas.locator('[data-board-trail]').count(), 0, 'the trail of a view nobody follows is drawn');
  assert.equal(await here.locator('[data-board-presenter]').count(), 0, 'one\'s own other view is marked as presenting');

  // It calls everyone while presenting: this view is brought to it as every other one, says so
  // truthfully, and draws its trail.
  socket.send(awareness(3, { ...presenting, view: { x: 1500, y: 1200, zoom: 1 }, summon: { seq: 1 } }, ADA + 2));
  await bar.getByText('This screen follows your other one', { exact: true }).waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => {
    const [x, , w] = document.querySelector('[role="application"]').getAttribute('viewBox').split(/\s+/).map(Number);
    return Math.abs(x + w / 2 - 1500) < 2;
  }, null, { timeout: 5_000 });
  await canvas.locator('[data-board-trail]').waitFor({ timeout: 5_000 });
  assert.equal(await here.locator('[data-board-presenter]').count(), 0, 'one\'s own other view is marked as presenting');
  assert.equal(await canvas.locator('g.peer', { hasText: 'Jérôme' }).count(), 0, 'the followed own view draws a pointer with one\'s name');
  const heard = await page.evaluate(() => window.heard);
  assert.equal(heard.filter((text) => text.includes('presents.')).length, 0, `one's own other view was said to present: ${JSON.stringify(heard)}`);
  assert.equal(heard.filter((text) => text.includes('This screen follows your other one')).length, 1, `following one's own other view was not said once: ${JSON.stringify(heard)}`);
  assert.deepEqual(failures, []);
});

test('chromium 390 px in German: the follow bar\'s sentence for one\'s own other view wraps instead of running under Stop (D-22)', async (t) => {
  const browser = await sharedChromium(t);
  let socket;
  const own = { account: ACCOUNT.id, name: ACCOUNT.display_name, writes: 2, cursor: { x: 90, y: 90 }, view: { x: -900, y: -700, zoom: 1 }, presenting: { frame: 'f1' } };
  const { page, context, failures } = await onBoard(browser, (ws) => {
    socket = ws;
    ws.send(awareness(1, own, ADA + 2));
  }, { width: 390, height: 844, locale: 'de' });
  t.after(() => context.close());
  await page.getByRole('application').waitFor({ timeout: 15_000 });
  await page.locator('html[lang="de"]').waitFor({ timeout: 10_000 });
  socket.send(awareness(2, { ...own, view: { x: 1500, y: 1200, zoom: 1 }, summon: { seq: 1 } }, ADA + 2));
  const bar = page.locator('[data-board-following]');
  const words = bar.getByText('Dieser Bildschirm folgt deinem anderen', { exact: true });
  await words.waitFor({ timeout: 5_000 });
  const box = await words.evaluate((el) => ({ scroll: el.scrollWidth, client: el.clientWidth, right: el.getBoundingClientRect().right, stop: el.parentElement.querySelector('button').getBoundingClientRect().left }));
  assert.ok(box.scroll <= box.client, `the sentence is cut: ${JSON.stringify(box)}`);
  assert.ok(box.right <= box.stop, `the sentence runs under Stop: ${JSON.stringify(box)}`);
  await bar.getByRole('button', { name: 'Stopp' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: where one\'s own account is known only after the board, a view of it that presents is neither followed nor said to present, and another person\'s start is said once it is (D-21, D-22)', async (t) => {
  const browser = await sharedChromium(t);
  let settle;
  const account = new Promise((resolve) => { settle = resolve; });
  let socket;
  const ada = { account: '01a0e2e0-0000-7000-8000-0000000000ad', name: 'Ada Lovelace', cursor: { x: 120, y: 80 }, view: { x: 2000, y: 1500, zoom: 1 } };
  const { page, context, failures } = await onBoard(browser, (ws) => {
    socket = ws;
    ws.send(awareness(1, { account: ACCOUNT.id, name: ACCOUNT.display_name, writes: 2, view: { x: -900, y: -700, zoom: 1 }, presenting: { frame: 'f1' } }, ADA + 2));
    ws.send(awareness(1, { ...ada, presenting: { frame: 'f1' } }, ADA));
  }, { heard: true, account });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.peer').getByText('Ada Lovelace', { exact: true }).waitFor({ timeout: 15_000 });
  // Until then nothing tells one's own other view apart: it stands in the island as another person's.
  assert.ok((await page.locator('[data-board-here]').textContent()).includes('Jérôme'), 'one\'s own other view is told apart before the account is known');
  assert.deepEqual(await page.evaluate(() => window.heard.filter((text) => text.includes('presents.'))), [], 'a start of presenting is said before one\'s own can be told apart');
  settle();
  // The account is known once one's own other view leaves the island; Ada's pointer moves after it.
  await page.waitForFunction(() => !(document.querySelector('[data-board-here]')?.textContent ?? '').includes('Jérôme'), null, { timeout: 5_000 });
  socket.send(awareness(2, { ...ada, cursor: { x: 300, y: 200 } }, ADA));
  await canvas.locator('g.peer[transform^="translate(300 200)"]').waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('[data-board-following]').count(), 0, 'one\'s own other view was followed once the account was known');
  const heard = await page.evaluate(() => window.heard);
  assert.deepEqual(heard.filter((text) => text.includes('presents.')), ['Ada presents.'], `not Ada's start alone was said, once: ${JSON.stringify(heard)}`);
  assert.deepEqual(failures, []);
});

test('chromium: where one\'s own account is never answered, another person\'s start of presenting is still said once the read has ended (D-21, D-22)', async (t) => {
  const browser = await sharedChromium(t);
  let settle;
  const account = new Promise((resolve) => { settle = resolve; });
  const ada = { account: '01a0e2e0-0000-7000-8000-0000000000ad', name: 'Ada Lovelace', cursor: { x: 120, y: 80 }, view: { x: 2000, y: 1500, zoom: 1 }, presenting: { frame: 'f1' } };
  const { page, context, failures } = await onBoard(browser, (ws) => ws.send(awareness(1, ada, ADA)), { heard: true, account, refused: true });
  t.after(() => context.close());
  await page.getByRole('application').locator('g.peer').getByText('Ada Lovelace', { exact: true }).waitFor({ timeout: 15_000 });
  assert.deepEqual(await page.evaluate(() => window.heard.filter((text) => text.includes('presents.'))), [], 'a start of presenting is said while one\'s own account is read');
  settle();
  await page.waitForFunction(() => window.heard.some((text) => text.includes('Ada presents.')), null, { timeout: 5_000 });
  assert.deepEqual(await page.evaluate(() => window.heard.filter((text) => text.includes('presents.'))), ['Ada presents.']);
  assert.deepEqual(failures, []);
});

test('chromium: a follow begun while the person presents ends with the presentation and says so; one begun before ends only when they leave, and says that (UC-CNV-05 checks 3 and 8, scene live-follow-ends)', async (t) => {
  const browser = await sharedChromium(t);
  let socket;
  const ada = { account: '01a0e2e0-0000-7000-8000-0000000000ad', name: 'Ada Lovelace', view: { x: 900, y: 700, zoom: 1 } };
  let reopened;
  const { page, context, failures } = await onBoard(browser, (ws) => {
    socket = ws;
    reopened?.();
    ws.send(awareness(1, { ...ada, presenting: { frame: 'f1' } }, ADA));
  });
  t.after(() => context.close());
  const here = page.locator('[data-board-here]');
  await here.locator('[data-board-presenter]').waitFor({ timeout: 15_000 });
  await here.click();
  await page.locator('[data-board-people] .person').first().getByRole('button', { name: 'Follow', exact: true }).click();
  const bar = page.locator('[data-board-following]');
  await bar.getByText('You follow Ada').waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  // The person stands on *Stop* when the follow ends by itself.
  await bar.getByRole('button', { name: 'Stop' }).focus();

  // Ada stops presenting and stays: the follow begun in her presentation ends, said once, and the
  // focus the bar held goes to the board (scene live-follow-ends).
  socket.send(awareness(2, ada, ADA));
  await bar.waitFor({ state: 'detached', timeout: 5_000 });
  await page.locator('.toast', { hasText: 'Ada stopped presenting, so you no longer follow.' }).waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => document.activeElement?.getAttribute('role') === 'application', null, { timeout: 5_000 });

  // Followed again while she does not present: her presentation's start and end leave the follow on.
  await here.click();
  await page.locator('[data-board-people] .person').first().getByRole('button', { name: 'Follow', exact: true }).click();
  await bar.getByText('You follow Ada').waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  socket.send(awareness(3, { ...ada, presenting: { frame: 'f1' } }, ADA));
  socket.send(awareness(4, ada, ADA));
  socket.send(awareness(5, { ...ada, view: { x: 600, y: 400, zoom: 1 } }, ADA));
  await page.waitForFunction(() => {
    const [x, , w] = document.querySelector('[role="application"]').getAttribute('viewBox').split(/\s+/).map(Number);
    return Math.abs(x + w / 2 - 600) < 2;
  }, null, { timeout: 5_000 });
  assert.equal(await bar.count(), 1, 'a follow begun outside a presentation ended with one');

  // This device's own connection drops and comes back while Ada stays: the follow is held, its
  // bar stays, nothing says she left, and it goes on once she is heard again (UC-CNV-05 check 3).
  const back = new Promise((resolve) => { reopened = resolve; });
  socket.close();
  await back;
  assert.equal(await bar.count(), 1, 'a follow held through one\'s own drop lost its bar');
  await bar.getByText('You follow Ada').waitFor({ timeout: 5_000 });
  socket.send(awareness(6, { ...ada, view: { x: 650, y: 400, zoom: 1 } }, ADA));
  await page.waitForFunction(() => {
    const [x, , w] = document.querySelector('[role="application"]').getAttribute('viewBox').split(/\s+/).map(Number);
    return Math.abs(x + w / 2 - 650) < 2;
  }, null, { timeout: 10_000 });
  assert.equal(await bar.count(), 1, 'one\'s own drop ended the follow');
  assert.equal(await page.locator('.toast', { hasText: 'Ada left the whiteboard' }).count(), 0, 'one\'s own drop said that Ada left');

  // She leaves: the follow ends, and the message says she left.
  socket.send(Buffer.from([...varUint(1), ...varBytes([...varUint(1), ...varUint(ADA), ...varUint(7), ...varBytes([...Buffer.from('null')])])]));
  await bar.waitFor({ state: 'detached', timeout: 5_000 });
  await page.locator('.toast', { hasText: 'Ada left the whiteboard, so you no longer follow.' }).waitFor({ timeout: 5_000 });
  // Said as a status, which a screen reader reads at its next pause.
  assert.equal(await page.getByRole('status').filter({ hasText: 'Ada left the whiteboard, so you no longer follow.' }).count(), 1);
  assert.deepEqual(failures, []);
});

test('chromium: another person\'s restore names the version they brought back, with seconds where two versions share its minute, and History opens the pane (scene live-restore-message)', async (t) => {
  const browser = await sharedChromium(t);
  let socket;
  // A writer, as the server stamps her state: only a writer's restore is said.
  const ada = { account: '01a0e2e0-0000-7000-8000-0000000000ad', name: 'Ada Lovelace', writes: 2, view: { x: 900, y: 700, zoom: 1 } };
  // As `GET /whiteboards/{id}/versions` answers: the newest first, two of one minute.
  const version = (seq, created_at) => ({ seq, title: 'Retro', author_id: ada.account, name: null, before_restore_of: null, element_count: 1, created_at });
  const versions = [version(4, '2026-12-17T14:40:00Z'), version(3, '2026-12-17T14:32:51Z'), version(2, '2026-12-17T14:32:08Z'), version(1, '2026-12-17T09:00:00Z')];
  const { page, context, failures } = await onBoard(browser, (ws) => {
    socket = ws;
    ws.send(awareness(1, ada, ADA));
  }, { versions });
  t.after(() => context.close());
  await page.waitForFunction(() => (document.querySelector('[data-board-here]')?.textContent ?? '').includes('Ada Lovelace'), null, { timeout: 15_000 });
  // Ada brings back version 2: her moment is the restore's, the version she names is 2.
  socket.send(awareness(2, { ...ada, restore: { seq: 1, at: '2026-12-17T14:45:00Z', version: 2 } }, ADA));
  const told = page.locator('.toast', { hasText: 'Ada brought back the version of' });
  await told.waitFor({ timeout: 5_000 });
  const words = (await told.textContent()).trim();
  assert.match(words, /Ada brought back the version of .*\b\d{1,2}:32:08\b.*; what stood before is kept in the history\./u, `the message does not name the version by its seconds: ${words}`);
  assert.doesNotMatch(words, /14:45|:45:00/u, `the message names the moment of the restore: ${words}`);
  await told.getByRole('button', { name: 'History' }).click();
  await page.getByRole('group', { name: 'History' }).getByRole('radio').first().waitFor({ timeout: 5_000 });
  // The focus stands on the version named (scene live-restore-message).
  await page.waitForFunction(() => document.activeElement?.getAttribute('data-board-version') === '2', null, { timeout: 5_000 });
  assert.deepEqual(failures, []);
});
