// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A session on a board with two or three people at once (UC-CNV-05 checks 4, 5, 6, 7, 8, 9 and 10,
// UC-CNV-01 check 11's vote keys): a vote shown at the end, given and taken back by the bar, by
// + and − and on a phone's bar; the session bar beside an open pane at 820; private mode covering
// and revealing, in a copy too; presenting by its keys with the trail the others see; *Bring
// everyone to me*; the timer's sound and its mute; a reader without *Moderate*; no vote and no
// timer where the hub does not use *Sessions*.
//
// Each person is a browser context of their own. The realtime socket is played by the test as a
// relay: every page gets the server's hand-out of the drawing, and what one page sends reaches the
// others, as the server relays the live document's updates and awareness. Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { join, dirname } from 'node:path';
import { readFile } from 'node:fs/promises';

import { Board, Doc, Facilitation } from '@hubtask/whiteboard';

import { sharedChromium } from './browser.mjs';
import { choose } from './choose.mjs';

import { readEdges, scrollToShare } from './scrolledges.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, OTHER, modulesAt, signedIn, stub, untilAnswered } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0f7';
const READER = { ...OTHER, id: '01a0e2e0-0000-7000-8000-000000000013', display_name: 'Clara Neumann', email: 'c@example.invalid' };
const ELEMENTS = [
  { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 420, height: 300, text: 'Went well', slide: 1 },
  { id: 'f2', kind: 'FRAME', x: 600, y: 0, width: 420, height: 300, text: 'Next time', slide: 2 },
  { id: 's1', kind: 'STICKY', x: 20, y: 40, width: 180, height: 150, text: 'Pairing worked', color_token: 'green' },
  { id: 's2', kind: 'STICKY', x: 620, y: 40, width: 180, height: 150, text: 'Review earlier', color_token: 'blue' },
  { id: 's3', kind: 'STICKY', x: 204, y: 40, width: 180, height: 150, text: 'Short standups', color_token: 'green' },
];
const board = (writable, elements = ELEMENTS) => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', background: 'DOTS', background_color: 'DEFAULT', element_count: elements.length, elements, writable, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(elements).length, file_count: 0,
  created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-10-30T09:00:00Z', version: 1,
});

function varUint(n) {
  const out = [];
  while (n > 0x7f) { out.push(0x80 | (n & 0x7f)); n = Math.floor(n / 128); }
  out.push(n);
  return out;
}
const Y = await import(pathToFileURL(createRequire(import.meta.resolve('@hubtask/whiteboard')).resolve('yjs').replace(/\.cjs$/, '.mjs')).href);
/** The server's end of a hand-out (`102`), naming the last place handed out. */
const HANDED_OUT = Buffer.from([102, 0]);
/**
 * The server's hand-out of a drawing that holds these objects: its updates, then its state vector.
 * `covered`: objects put by their maker while private mode is on, as the live document holds them.
 */
function drawingOf(elements, covered = []) {
  const doc = new Doc();
  const model = new Board(doc);
  model.seed(elements);
  if (covered.length > 0) new Facilitation(doc).startPrivate(model, OTHER.id, 1);
  for (const { element, by } of covered) model.add(element, by, true);
  const update = Y.encodeStateAsUpdate(doc);
  const vector = Y.encodeStateVector(doc);
  return [Buffer.from([0, 1, ...varUint(update.length), ...update]), Buffer.from([0, 0, ...varUint(vector.length), ...vector])];
}

/**
 * The people of one session, each in a context of their own, joined by the relay. A person is
 * `{ account, writable, width, height }`; the first is the moderator.
 */
async function session(browser, people, { clock = false, saved = ELEMENTS, drawing = drawingOf(ELEMENTS), held, heard = false, hereWithin = 10_000, versions = [], options, features = {}, refusesMark = false } = {}) {
  const sockets = [];
  // No awareness is kept for a page that comes later: the server keeps none either.
  const handedOut = [];
  const opened = [];
  for (const [index, person] of people.entries()) {
    const { page, context, failures } = await signedIn(browser, person.width ?? 1440, person.height ?? 900);
    if (clock) await page.clock.install();
    // `heard`: every text a live region or a toast takes, from the first paint on, in `window.heard`.
    if (heard) await context.addInitScript(() => {
      window.heard = [];
      new MutationObserver((changes) => {
        for (const change of changes) {
          const at = change.target.nodeType === 1 ? change.target : change.target.parentElement;
          const region = at?.closest?.('[aria-live], [role=status], .toast');
          if (region?.textContent.trim()) window.heard.push(region.textContent.trim());
        }
      }).observe(document, { subtree: true, childList: true, characterData: true });
    });
    await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
      sockets[index] = ws;
      ws.onMessage((message) => {
        // As the server does, a page hears the others only after the drawing's hand-out.
        for (const [other, socket] of sockets.entries()) if (other !== index) void handedOut[other]?.then(() => socket?.send(message));
      });
      // `held`: the socket answers once the walk lets it, as a slow or a refused connection. As a
      // function it is asked at each connection: `'down'` closes it at once, as a lost network.
      const gate = typeof held === 'function' ? held() : held;
      if (gate === 'down') { ws.close(); return; }
      // `drawing` as a function is asked at each connection too: the server may hold another by then.
      const handOut = typeof drawing === 'function' ? drawing() : drawing;
      // As the server: the snapshot and the log, `102` with the last place handed out, then the state
      // vector, which only a writer is sent: the server asks only a writer for what it holds.
      const isStep1 = (message) => message[0] === 0 && message[1] === 0;
      const given = [...handOut.filter((message) => !isStep1(message) && message[0] !== HANDED_OUT[0]), HANDED_OUT, ...(person.writable ? handOut.filter(isStep1) : [])];
      handedOut[index] = (gate ?? Promise.resolve()).then(() => {
        for (const message of given) ws.send(message);
      });
    });
    await context.unroute('**/api/v1/**');
    await context.route('**/api/v1/**', (route) => {
      const request = route.request();
      const at = new URL(request.url()).pathname;
      if (at.endsWith('/api/v1/accounts/me')) return route.fulfill({ json: person.account });
      if (at.endsWith(`/whiteboards/${BOARD_ID}`) && request.method() === 'PATCH') return route.fulfill({ json: board(person.writable, saved) });
      if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: board(person.writable, saved) });
      if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
      // `versions`: the board's history, each with its objects.
      if (at.endsWith(`/whiteboards/${BOARD_ID}/versions`)) return route.fulfill({ json: { data: versions.map(({ elements: _, ...each }) => each) } });
      const versioned = new RegExp(`/whiteboards/${BOARD_ID}/versions/(\\d+)$`).exec(at);
      if (versioned && request.method() === 'PATCH') {
        const body = request.postDataJSON();
        // `refusesMark`: a server of the previous release, which does not know the mark (D-08).
        if (refusesMark && 'before_restore_of' in body) {
          return route.fulfill({ status: 422, contentType: 'application/problem+json', body: JSON.stringify({
            type: 'https://hubtask.eu/problems/validation_failed', title: 'validation_failed', status: 422, code: 'validation_failed',
            detail_code: 'usecase.input_invalid', field_errors: [{ path: '/before_restore_of', code: 'usecase.field_unknown' }],
          }) });
        }
        return route.fulfill({ json: { seq: Number(versioned[1]), name: body.name ?? null } });
      }
      if (versioned) return route.fulfill({ json: versions.find((each) => each.seq === Number(versioned[1])) });
      if (at.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [board(person.writable)] } });
      if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, features: { ...MANIFEST.features, ...features }, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
      // The hub uses every option of its products, *Sessions* too, unless the walk names its options.
      if (/\/containers\/[^/]+\/modules$/.test(at)) {
        const here = modulesAt([...(MANIFEST.modules_on ?? []), 'WHITEBOARD']);
        return route.fulfill({ json: options ? { ...here, options_on: options } : here });
      }
      return stub(route);
    });
    await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
    await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
    opened.push({ page, context, failures });
  }
  // Everyone knows the others: each page shows who else is here once their awareness arrived.
  if (people.length > 1 && !held) for (const { page } of opened) await page.locator('[data-board-here]').waitFor({ timeout: hereWithin });
  // A writer not among the pages: its update reaches every page, as the server relays it.
  opened.relay = (update) => { for (const socket of sockets) socket?.send(Buffer.from([0, 2, ...varUint(update.length), ...update])); };
  /** Closes a person's socket, as the network drops it. */
  opened.drop = (index) => sockets[index]?.close();
  /** Closes a person's socket as the server refuses a change too large to send. */
  opened.refuseTooLarge = (index) => sockets[index]?.close({ code: 1008, reason: 'realtime.update_too_large' });
  return opened;
}

/** Where a board point is on a page's screen, read from the canvas's viewBox. */
async function screenOf(page, x, y) {
  const canvas = page.getByRole('application');
  const [vx, vy, vw, vh] = (await canvas.getAttribute('viewBox')).split(/\s+/).map(Number);
  const area = await canvas.boundingBox();
  return { x: area.x + ((x - vx) / vw) * area.width, y: area.y + ((y - vy) / vh) * area.height };
}
async function chooseNote(page, id) {
  const at = await page.getByRole('application').locator(`g.object[data-id=${id}]`).boundingBox();
  await page.mouse.click(at.x + at.width / 2, at.y + at.height / 2);
  await page.getByRole('application').locator(`g.object.chosen[data-id=${id}]`).waitFor({ timeout: 5_000 });
}
const marks = (page, kind) => page.getByRole('application').locator(`[data-board-votes=${kind}]`);
const sessionBar = (page) => page.locator('[data-board-session]');
/** Chooses the note at the board's top and asserts that its bar stands clear of the session bar. */
async function chosenClearOf(page, sessionBarOf) {
  await chooseNote(page, 's1');
  const chosenBar = page.locator('[data-board-bar]');
  await chosenBar.locator('[data-bar]').first().waitFor({ timeout: 5_000 });
  const [a, b] = [await chosenBar.boundingBox(), await sessionBarOf.boundingBox()];
  const apart = a.y >= b.y + b.height || a.y + a.height <= b.y || a.x >= b.x + b.width || a.x + a.width <= b.x;
  assert.ok(apart, `the selection's bar (${JSON.stringify(a)}) lies on the session bar (${JSON.stringify(b)})`);
}
const close = (people) => Promise.all(people.map(({ context }) => context.close()));

/**
 * What the page's one live region, the announcer's, receives from here on, in order. It keeps only
 * the last sentence said in one tick, so a sentence said beside another may never reach it.
 */
async function hearing(page) {
  await page.evaluate(() => {
    const region = document.querySelector('.announcement[role="status"]');
    window.announced = [];
    new MutationObserver(() => { const said = region.textContent.trim(); if (said) window.announced.push(said); }).observe(region, { childList: true, characterData: true, subtree: true });
  });
  return {
    said: () => page.evaluate(() => window.announced),
    waitFor: (sentence) => page.waitForFunction((text) => window.announced.includes(text), sentence, { timeout: 5_000 }),
  };
}
/** The drawn handles of the chosen object - grips, the turn, the quick handles - that lie on the vote mark. */
const handlesOnMark = (page) => page.evaluate(() => {
  const mark = document.querySelector('[data-board-votes]')?.getBoundingClientRect();
  if (!mark) return ['no mark'];
  const drawn = [...document.querySelectorAll('[data-handle-set] .mark, [data-handle-set] .knob, [data-handle-set] .stem, [data-handle-set] .disc')];
  return drawn.filter((part) => {
    const box = part.getBoundingClientRect();
    return box.left < mark.right && box.right > mark.left && box.top < mark.bottom && box.bottom > mark.top;
  }).map((part) => part.closest('[data-handle]')?.getAttribute('data-handle'));
});
/** The acts, the clock and the bold words of a bar that stand past its edge or are cut short. */
const cutIn = (bar) => bar.evaluate((element) => {
  const room = element.getBoundingClientRect();
  const parts = [...element.querySelectorAll('button, strong, [role=timer]')];
  return parts.filter((part) => { const box = part.getBoundingClientRect(); return box.left < room.left || box.right > room.right + 0.5 || part.scrollWidth > part.clientWidth + 1; }).map((part) => part.textContent.trim() || part.getAttribute('aria-label'));
});

test('chromium: a vote shown at the end shows each person their own votes and how many voted, given and taken back by the bar and by + and −, and everyone\'s at the end (UC-CNV-05 check 6, UC-CNV-01 check 11)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }, { account: READER, writable: false }]);
  t.after(() => close(people));
  const [moderator, participant, reader] = people.map(({ page }) => page);

  // A reader has no *Moderate* (§11.6).
  assert.equal(await reader.locator('[data-board-sheet=session]').count(), 0, 'a reader sees Moderate');

  await moderator.locator('[data-board-sheet=session]').click();
  const pane = moderator.locator('[data-board-part=session]');
  assert.equal(await pane.getByRole('switch', { name: 'Show the votes only at the end' }).isChecked(), true, 'show at the end is not on by default');
  await pane.getByRole('button', { name: 'Start a vote' }).click();
  for (const page of [participant, reader]) await sessionBar(page).getByText('Vote · shown at the end').waitFor({ timeout: 10_000 });
  assert.ok((await pane.textContent()).includes("The votes are in the whiteboard's document, which everyone here has open."), 'the pane does not say where the votes are');
  // The switches fixed while the vote runs say why, in words that stand.
  await pane.getByRole('paragraph').filter({ hasText: 'Fixed for this vote.' }).waitFor({ timeout: 5_000 });

  // The participant votes by the bar's Vote: their own mark, nobody else's count.
  await chooseNote(participant, 's1');
  const bar = participant.locator('[data-board-bar]');
  assert.deepEqual((await bar.locator('[data-bar]').evaluateAll((parts) => parts.map((part) => part.getAttribute('data-bar')))).slice(0, 2), ['vote.give', 'colour'], 'the bar does not start with Vote');
  await bar.getByRole('button', { name: 'Vote', exact: true }).click();
  await marks(participant, 'mine').getByText('yours').waitFor({ timeout: 5_000 });
  // The mark stands over the neighbour that shares its corner.
  const mark = await marks(participant, 'mine').boundingBox();
  assert.ok(await participant.evaluate(([x, y]) => !!document.elementFromPoint(x, y)?.closest('[data-board-votes]'), [mark.x + mark.width - 6, mark.y + mark.height / 2]), 'the next note covers the vote mark');
  // Chosen, the note's corner handle stands beside the mark, not on its words.
  for (const x of [mark.x + 6, mark.x + mark.width / 2, mark.x + mark.width - 6]) {
    assert.ok(await participant.evaluate(([at, y]) => !!document.elementFromPoint(at, y)?.closest('[data-board-votes]'), [x, mark.y + mark.height / 2]), `something covers the vote mark at ${x}`);
  }
  assert.deepEqual(await handlesOnMark(participant), [], 'a handle lies on the vote mark');
  // Zoomed out, a note is narrower than the mark: no grip and not the turn lies on it either.
  await participant.getByRole('application').focus();
  const zoomOf = () => participant.evaluate(() => Number.parseInt(document.querySelector('[data-board-zoom]')?.textContent ?? '', 10));
  while (await zoomOf() > 50) {
    const before = await zoomOf();
    await participant.keyboard.press('ControlOrMeta+-');
    await participant.waitForFunction((was) => Number.parseInt(document.querySelector('[data-board-zoom]')?.textContent ?? '', 10) < was, before, { timeout: 5_000 });
  }
  await participant.getByRole('application').locator('g.object.chosen[data-id=s1]').waitFor({ timeout: 5_000 });
  assert.deepEqual(await handlesOnMark(participant), [], 'zoomed out, a handle lies on the vote mark');
  await sessionBar(participant).getByText('You: 2 of 3 votes left · 1 of 2 voted').waitFor({ timeout: 5_000 });
  // Take back stands where the person voted.
  await bar.getByRole('button', { name: 'Take back' }).click();
  await marks(participant, 'mine').waitFor({ state: 'detached', timeout: 5_000 });
  await bar.getByRole('button', { name: 'Vote', exact: true }).click();
  await marks(participant, 'mine').waitFor({ timeout: 5_000 });

  // The moderator votes by + and −, on the chosen object; V stays the select tool and votes nothing (S-13).
  await sessionBar(moderator).getByText('1 of 2 voted').waitFor({ timeout: 5_000 });
  assert.equal(await marks(moderator, 'all').count() + await marks(moderator, 'mine').count(), 0, 'another person\'s vote shows while the votes are shown at the end');
  await chooseNote(moderator, 's1');
  await moderator.keyboard.press('v');
  assert.equal(await marks(moderator, 'mine').count(), 0, 'V voted');
  await moderator.keyboard.press('+');
  await marks(moderator, 'mine').getByText('yours').waitFor({ timeout: 5_000 });
  await moderator.keyboard.press('+');
  await marks(moderator, 'mine').getByText('2 yours').waitFor({ timeout: 5_000 });
  await moderator.keyboard.press('-');
  await marks(moderator, 'mine').getByText('yours', { exact: true }).waitFor({ timeout: 5_000 });
  assert.equal(await marks(participant, 'mine').getByText('yours', { exact: true }).count(), 1, 'the participant saw the moderator\'s vote');

  // The reader reads how many voted and gives no vote.
  await sessionBar(reader).getByText('2 of 2 voted').waitFor({ timeout: 5_000 });
  await chooseNote(reader, 's1');
  await reader.keyboard.press('+');
  assert.equal(await reader.locator('[data-board-bar]').count(), 0, 'a reader has a bar');
  assert.equal(await marks(reader, 'all').count() + await marks(reader, 'mine').count(), 0, 'a reader sees counts while the votes are shown at the end');

  // As a list, the participant's row says the vote is their own.
  const listed = participant.locator('[data-board-list]');
  await participant.locator('[data-board-menu]').first().click();
  await participant.getByRole('menuitem', { name: 'Show as a list' }).click();
  await listed.getByText('1 vote of yours', { exact: true }).waitFor({ timeout: 5_000 });
  await participant.locator('[data-board-menu]').first().click();
  await participant.getByRole('menuitem', { name: 'Show as a surface' }).click();
  await listed.waitFor({ state: 'detached', timeout: 5_000 });

  // On a reload whose account answers after the board stands, the participant's own vote shows once it does.
  let answer;
  const answered = new Promise((resolve) => { answer = resolve; });
  const held = (route) => answered.then(() => route.fallback());
  await people[1].context.route('**/api/v1/accounts/me', held);
  // A page that is left says so as it goes (`pagehide`, which a reload fires first): the others no
  // longer list it, rather than for the awareness timeout. Fired here by hand, as the walk's socket
  // does not carry what a page sends while it unloads.
  const here = moderator.locator('[data-board-here]');
  assert.ok((await here.textContent()).includes(OTHER.display_name), 'the participant is not listed before leaving: the step below proves nothing');
  await participant.evaluate(() => window.dispatchEvent(new PageTransitionEvent('pagehide')));
  await moderator.waitForFunction((name) => !(document.querySelector('[data-board-here]')?.textContent ?? '').includes(name), OTHER.display_name, { timeout: 2_000 });
  await participant.reload();
  await sessionBar(participant).waitFor({ timeout: 20_000 });
  assert.equal(await marks(participant, 'mine').count(), 0, 'an own vote showed before the account was known: the step below proves nothing');
  answer();
  await marks(participant, 'mine').getByText('yours', { exact: true }).waitFor({ timeout: 10_000 });
  await people[1].context.unroute('**/api/v1/accounts/me', held);

  // At the end everyone sees everyone's count, the most voted ringed, and the bar names it.
  await sessionBar(moderator).getByRole('button', { name: 'End and show' }).click();
  for (const page of people.map((each) => each.page)) {
    await marks(page, 'all').getByText('2', { exact: true }).waitFor({ timeout: 5_000 });
    await page.getByRole('application').locator('[data-board-most-voted]').waitFor({ timeout: 5_000 });
    await sessionBar(page).getByText('Vote ended · 2 voted').waitFor({ timeout: 5_000 });
    await sessionBar(page).getByText('Most votes: “Pairing worked” · 2').waitFor({ timeout: 5_000 });
  }
  // The results are cleared in the pane, never by one press in the bar (scene session).
  assert.equal(await sessionBar(moderator).getByRole('button', { name: 'Clear the results' }).count(), 0, 'the bar clears the results');
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: at 820 beside the open pane the session bar cuts none of a timer, an ended vote and private mode, its parts one under another (UC-CNV-05 check 4)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true, width: 820, height: 1180 }]);
  t.after(() => close(people));
  const [{ page }] = people;
  await page.locator('[data-board-sheet=session]').click();
  const pane = page.locator('[data-board-part=session]');
  await pane.getByRole('button', { name: 'Start the timer' }).click();
  await pane.getByRole('button', { name: 'Start a vote' }).click();
  await pane.getByRole('button', { name: 'End and show' }).click();
  await pane.getByRole('switch', { name: 'Cover new notes for others' }).check();
  const bar = sessionBar(page);
  await bar.getByRole('button', { name: 'Reveal' }).waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => document.querySelector('[data-board-session]')?.hasAttribute('data-stacked'), null, { timeout: 5_000 });
  assert.deepEqual(await cutIn(bar), [], 'the session bar cuts these');
  const [paneBox, barBox] = [await pane.boundingBox(), await bar.boundingBox()];
  assert.ok(barBox.x + barBox.width <= paneBox.x, 'the session bar stands under the pane');
  await chosenClearOf(page, bar);
  await page.keyboard.press('Escape');
  // As a list, the first frame's heading starts under the session bar and every *Show* ends before the pane.
  await page.locator('[data-board-menu]').click();
  await page.getByRole('menuitem', { name: 'Show as a list' }).click();
  const heading = page.getByRole('heading', { name: /^Went well/u });
  await heading.waitFor({ timeout: 5_000 });
  const [head, under] = [await heading.boundingBox(), await bar.boundingBox()];
  assert.ok(head.y >= under.y + under.height, `the list's first heading (from ${head.y}) lies under the session bar (to ${under.y + under.height})`);
  const shows = await page.locator('[data-board-list]').getByRole('button', { name: 'Show' }).evaluateAll((buttons) => buttons.map((button) => button.getBoundingClientRect().right));
  const paneStart = (await pane.boundingBox()).x;
  assert.ok(shows.length > 0 && shows.every((right) => right <= paneStart), `a row's Show lies under the pane (${shows.join(', ')} past ${paneStart})`);
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: at 1280 × 600 a pane that scrolls shades its body only: the top shade under the head with *Moderate*, the bottom shade over the foot of *Frames*', async (t) => {
  const browser = await sharedChromium(t);
  const frames = Array.from({ length: 14 }, (_, i) => ({ id: `fr${i}`, kind: 'FRAME', x: (i % 4) * 600, y: Math.floor(i / 4) * 400, width: 420, height: 300, text: `Frame ${i + 1}`, slide: i + 1 })).concat(ELEMENTS.filter((each) => each.kind === 'STICKY'));
  const people = await session(browser, [{ account: ACCOUNT, writable: true, width: 1280, height: 600 }], { saved: frames, drawing: drawingOf(frames) });
  t.after(() => close(people));
  const [{ page, failures }] = people;
  /** The pane's scroller, scrolled half way, and where its shades and the pane's parts stand. */
  const shadesOf = async (pane, footName) => {
    const scroller = await pane.evaluateHandle((aside) => [...aside.querySelectorAll('*')].find((node) => /auto|scroll/.test(getComputedStyle(node).overflowY) && node.scrollHeight > node.clientHeight + 1) ?? null);
    assert.ok(await scroller.evaluate((node) => node !== null), 'the pane does not scroll at this height: this walk does not reach its case');
    await scrollToShare(scroller, 0.5);
    const edges = await readEdges(scroller);
    const head = await pane.getByRole('heading').first().boundingBox();
    const foot = footName ? await pane.getByRole('button', { name: footName }).boundingBox() : undefined;
    return { edges, head, foot, box: await pane.boundingBox() };
  };
  await page.locator('[data-board-sheet=session]').click();
  const moderate = page.getByRole('complementary', { name: 'Moderate' });
  await moderate.waitFor();
  const moderated = await shadesOf(moderate);
  assert.ok(moderated.edges.start && moderated.edges.shades.start.isPainted, 'scrolled half way, the pane shows no top shade');
  assert.ok(moderated.edges.shades.start.box.y0 >= moderated.head.y + moderated.head.height, `the top shade starts at ${moderated.edges.shades.start.box.y0}, over the title, which ends at ${moderated.head.y + moderated.head.height}`);
  await page.keyboard.press('Escape');
  await page.locator('[data-board-sheet=frames]').click();
  const list = page.getByRole('complementary', { name: 'Frames · 14' });
  await list.waitFor();
  const framed = await shadesOf(list, 'Present from here');
  assert.ok(framed.edges.end && framed.edges.shades.end.isPainted, 'scrolled half way, the pane shows no bottom shade');
  assert.ok(framed.edges.shades.end.box.y1 <= framed.foot.y, `the bottom shade ends at ${framed.edges.shades.end.box.y1}, under the foot's act, which starts at ${framed.foot.y}`);
  assert.ok(framed.edges.shades.start.box.y0 >= framed.head.y + framed.head.height, 'the frames pane\'s top shade stands over its title');
  assert.deepEqual(failures, []);
});

test('chromium: at 1440 with the pane open, a chosen note\'s bar stands clear of the session bar under the islands (UC-CNV-05 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }]);
  t.after(() => close(people));
  const [{ page }] = people;
  await page.locator('[data-board-sheet=session]').click();
  const pane = page.locator('[data-board-part=session]');
  await pane.getByRole('button', { name: 'Start the timer' }).click();
  await pane.getByRole('button', { name: 'Start a vote' }).click();
  await pane.getByRole('switch', { name: 'Cover new notes for others' }).check();
  const bar = sessionBar(page);
  await bar.getByRole('button', { name: 'Reveal' }).waitFor({ timeout: 5_000 });
  await chosenClearOf(page, bar);
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: on a phone a chosen note\'s bar at the foot starts with Vote and Take back while a vote runs (UC-CNV-05 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true, width: 390, height: 844 }]);
  t.after(() => close(people));
  const [moderator, phone] = people.map(({ page }) => page);

  await moderator.locator('[data-board-sheet=session]').click();
  // Private mode alone: its one part, wider than the phone, wraps its words and keeps Reveal.
  await moderator.locator('[data-board-part=session]').getByRole('switch', { name: 'Cover new notes for others' }).check();
  await sessionBar(phone).getByRole('button', { name: 'Reveal' }).waitFor({ timeout: 10_000 });
  await phone.waitForFunction(() => document.querySelector('[data-board-session]')?.hasAttribute('data-stacked'), null, { timeout: 5_000 });
  // Stacked, the part alone wraps narrower than one row: the bar stays stacked, it does not flip.
  const flips = await sessionBar(phone).evaluate((bar) => new Promise((resolve) => {
    let count = 0;
    const watching = new MutationObserver((changes) => { count += changes.length; });
    watching.observe(bar, { attributes: true, attributeFilter: ['data-stacked'] });
    let frames = 0;
    const next = () => { if (++frames < 120) requestAnimationFrame(next); else { watching.disconnect(); resolve(count); } };
    requestAnimationFrame(next);
  }));
  assert.ok(flips <= 1, `the phone's bar of private mode alone changed between stacked and a row ${flips} times in 120 frames`);
  assert.deepEqual(await cutIn(sessionBar(phone)), [], 'the phone\'s bar of private mode alone cuts these');
  await moderator.locator('[data-board-part=session]').getByRole('button', { name: 'Start a vote' }).click();
  await sessionBar(phone).getByText('3 of 3 votes left').waitFor({ timeout: 10_000 });
  // The phone's strip counts the voters as the desktop's does, "of" those who may vote (scene session).
  await sessionBar(phone).getByText(/^0\s+of\s+2 voted$/u).waitFor({ timeout: 5_000 });
  await chooseNote(phone, 's1');
  await phone.getByRole('button', { name: 'Properties' }).click();
  const bar = phone.locator('[data-board-bar]');
  await bar.getByRole('button', { name: 'Vote', exact: true }).click();
  await marks(phone, 'mine').getByText('yours').waitFor({ timeout: 5_000 });
  assert.deepEqual(await handlesOnMark(phone), [], 'on a phone a handle lies on the vote mark');
  assert.deepEqual((await bar.locator('[data-bar]').evaluateAll((parts) => parts.map((part) => part.getAttribute('data-bar')))).slice(0, 2), ['vote.give', 'vote.take'], 'the bar does not start with Vote and Take back');
  await bar.getByRole('button', { name: 'Take back' }).click();
  await marks(phone, 'mine').waitFor({ state: 'detached', timeout: 5_000 });

  // With a timer and private mode beside the vote, the bar stands under the top islands, covering
  // none, and cuts none of its acts and words.
  const pane = moderator.locator('[data-board-part=session]');
  await pane.getByRole('button', { name: 'Start the timer' }).click();
  await sessionBar(phone).getByRole('timer').waitFor({ timeout: 5_000 });
  await phone.waitForFunction(() => document.querySelector('[data-board-session]')?.hasAttribute('data-stacked'), null, { timeout: 5_000 });
  const [island, strip] = [await phone.locator('[data-board-island=people]').boundingBox(), await sessionBar(phone).boundingBox()];
  // The frames pager and the island of who is here stand side by side, each whole.
  const pager = await phone.locator('[data-board-pager]').boundingBox();
  assert.ok(pager.x + pager.width <= island.x, `the frames pager (to ${pager.x + pager.width}) lies on the people island (from ${island.x})`);
  // The frame's name stands whole or at least as wide as the scene's "Retro", else not at all; it stays the button's name.
  const named = phone.locator('[data-board-pager]').getByRole('button', { name: /Went well/u });
  await named.waitFor({ timeout: 5_000 });
  const cut = await named.evaluate((button) => { const name = button.querySelector('.name'); return name ? { width: name.clientWidth, whole: name.scrollWidth } : undefined; });
  const least = await phone.evaluate(() => Number.parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--sp-600')));
  assert.ok(!cut || cut.whole <= cut.width || cut.width >= least, `the frame's name is cut to ${cut?.width} px of ${cut?.whole}`);
  assert.ok(strip.y >= island.y + island.height, `the session bar (from ${strip.y}) covers the top islands (to ${island.y + island.height})`);
  assert.deepEqual(await cutIn(sessionBar(phone)), [], 'the phone\'s session bar cuts these');
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: private mode covers what the others put until Reveal, is said to the other writers as it starts and shown to a reader by the bar, and the pane says the words are not secret (UC-CNV-05 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }, { account: READER, writable: false }]);
  t.after(() => close(people));
  const [moderator, participant, reader] = people.map(({ page }) => page);

  await moderator.locator('[data-board-sheet=session]').click();
  const pane = moderator.locator('[data-board-part=session]');
  assert.ok((await pane.textContent()).includes('Covering is a courtesy of the screen, not a secret.'), 'the pane does not say it honestly');
  await pane.getByRole('switch', { name: 'Cover new notes for others' }).check();
  // Every writer, the one who switched it on too, reads the same sentence: anyone of them reveals.
  for (const page of [moderator, participant]) await sessionBar(page).getByText('New notes are covered for others until someone reveals them.').waitFor({ timeout: 10_000 });
  await sessionBar(reader).getByText('New notes are covered until someone reveals them.').waitFor({ timeout: 10_000 });
  // The other writer and a reader are told in a message; the one who switched it on by their act.
  // The server ends a reader's hand-out with `102`, so a reader's device tells a switch from the
  // board's log replayed at opening (specification-client.md §10.2).
  const started = 'Private mode is on: new notes are covered for others until someone reveals them.';
  for (const page of [participant, reader]) await page.locator('.toast', { hasText: started }).waitFor({ timeout: 10_000 });
  assert.equal(await reader.locator('.toast', { hasText: started }).count(), 1, 'a reader is told more than once');
  // Scene live-reader-private draws it as information, not as a success.
  for (const page of [participant, reader]) assert.equal(await page.locator('.toast', { hasText: started }).getAttribute('data-tone'), 'info', 'the message is not in the info tone');
  assert.equal(await moderator.locator('.toast', { hasText: started }).count(), 0, 'the one who switched it on is told by a message');
  // The reader, who never opens the pane, reads the honest sentence behind the bar's info mark.
  await sessionBar(reader).getByRole('button', { name: 'What covering means' }).click();
  await reader.getByText('Covering is a courtesy of the screen, not a secret.').waitFor({ timeout: 5_000 });
  await reader.keyboard.press('Escape');
  await reader.getByText('Covering is a courtesy of the screen, not a secret.').waitFor({ state: 'hidden', timeout: 5_000 });
  // The reader's bar, without an act, stands in the islands' row as high as they do.
  const [title, level] = [await reader.locator('[data-board-island=title]').boundingBox(), await sessionBar(reader).boundingBox()];
  assert.deepEqual([level.y, level.height].map(Math.round), [title.y, title.height].map(Math.round), 'the reader\'s bar does not stand level with the islands');
  assert.ok((await pane.textContent()).includes('Switching it off reveals every note.'), 'the switch does not say that off reveals');

  // The participant puts a note and writes in it: on their screen the words, on everyone else's bars.
  const canvas = participant.getByRole('application');
  await canvas.focus();
  await participant.keyboard.press('n');
  await participant.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await participant.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 });
  await participant.keyboard.type('Secret plan');
  await participant.keyboard.press('Escape');
  await canvas.getByText('Secret plan').waitFor({ timeout: 5_000 });
  for (const page of [moderator, reader]) {
    await page.getByRole('application').locator('[data-board-covered]').waitFor({ timeout: 10_000 });
    assert.equal(await page.getByRole('application').getByText('Secret plan').count(), 0, 'covered words are drawn');
    assert.equal((await page.getByRole('application').locator('[data-board-covered]').textContent()).trim(), 'Covered', 'the others\' mark does not say "Covered"');
  }
  // The maker reads their words, and the note's foot says that the others do not, in place of their name.
  const ownNote = canvas.locator('g.object.sticky', { hasText: 'Secret plan' });
  assert.equal((await ownNote.locator('[data-board-covered=own]').textContent()).trim(), 'Covered for others', 'the maker\'s note does not say it is covered for others');
  assert.equal(await ownNote.locator('[data-note-maker]').count(), 0, 'the maker\'s covered note names its maker beside the mark');
  assert.equal(await canvas.locator('[data-board-covered=""]').count(), 0, 'the maker sees their own words covered');
  // An earlier note stays readable.
  assert.equal(await moderator.getByRole('application').getByText('Pairing worked').count(), 1);
  // As a list, the covered note's words stand neither for the other writer nor for the reader.
  for (const page of [moderator, reader]) {
    const listed = page.locator('[data-board-list]');
    await page.locator('[data-board-menu]').first().click();
    await page.getByRole('menuitem', { name: 'Show as a list' }).click();
    await listed.getByText('Covered', { exact: true }).waitFor({ timeout: 5_000 });
    assert.equal(await listed.getByText('Secret plan').count(), 0, 'a covered note\'s words stand in the list');
    await page.locator('[data-board-menu]').first().click();
    await page.getByRole('menuitem', { name: 'Show as a surface' }).click();
    await listed.waitFor({ state: 'detached', timeout: 5_000 });
  }

  // Copied by someone else, a covered note stays out of the clipboard, and they are told why; no
  // block character ever becomes words.
  await people[0].context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: served.origin });
  const hidden = moderator.getByRole('application').locator('g.object:has([data-board-covered])');
  const box = await hidden.boundingBox();
  await moderator.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
  await moderator.getByRole('application').locator('g.object.chosen:has([data-board-covered])').waitFor({ timeout: 5_000 });
  // Words they cannot see get no marks from them: the bar offers no bold, italic, list or alignment.
  const coveredBar = moderator.locator('[data-board-bar]');
  await coveredBar.locator('[data-bar]').first().waitFor({ timeout: 5_000 });
  const offered = await coveredBar.locator('[data-bar]').evaluateAll((parts) => parts.map((part) => part.getAttribute('data-bar')));
  assert.deepEqual(offered.filter((id) => /^text\.(bold|italic|list|align)$/u.test(id)), [], `a covered note's bar offers marks on its words: ${offered.join(', ')}`);
  await moderator.keyboard.press('ControlOrMeta+c');
  await moderator.getByText('Covered notes of others were left out.', { exact: false }).first().waitFor({ timeout: 5_000 });
  // An information, not a success: the toast's neutral tone, said once.
  assert.equal(await moderator.locator('.toast[data-tone=info]', { hasText: 'Copy again after Reveal to include them.' }).count(), 1, 'the copy\'s note is not one information');
  assert.equal(await moderator.locator('.toast', { hasText: 'Covered notes of others were left out.' }).count(), 1, 'the copy\'s note stands twice');
  // Nothing was copied, so no count is said: the note that covered ones were left out speaks alone.
  assert.equal(await moderator.getByRole('status').filter({ hasText: 'copied. Paste' }).count(), 0, 'a copy of nothing announced a count');
  await untilAnswered(moderator, async () => (await navigator.clipboard.readText()).includes('hubtask.whiteboard'), null, { timeout: 5_000, what: 'the clipboard' });
  const clipped = await moderator.evaluate(() => navigator.clipboard.readText());
  assert.ok(!clipped.includes('Secret plan') && !clipped.includes('STICKY') && !clipped.includes('█'), `the clipboard carries a covered note: ${clipped}`);
  // Duplicated on the board, the copy keeps the words and stays covered for the same people.
  await moderator.keyboard.press('ControlOrMeta+d');
  await moderator.getByRole('application').locator('g.object.sticky').nth(4).waitFor({ timeout: 5_000 });
  assert.equal(await moderator.getByRole('application').locator('[data-board-covered]').count(), 2, 'the duplicate is not covered');
  assert.equal(await moderator.getByRole('application').getByText('Secret plan').count(), 0, 'a duplicate shows covered words');
  await canvas.getByText('Secret plan').nth(1).waitFor({ timeout: 10_000 });
  await moderator.keyboard.press('Escape');

  // A picture of the board draws a covered note as the screen does: no words and no maker's name;
  // the board it carries leaves it out.
  const pictured = async () => {
    await moderator.locator('[data-board-menu]').first().click();
    await moderator.getByRole('menuitem', { name: 'Export…' }).click();
    const exporting = moderator.getByRole('complementary', { name: 'Export' });
    await exporting.getByRole('radio', { name: 'SVG' }).check();
    const downloading = moderator.waitForEvent('download', { timeout: 20_000 });
    await exporting.getByRole('button', { name: /^Export SVG/u }).click();
    const markup = (await readFile(await (await downloading).path())).toString('utf8');
    await exporting.getByRole('button', { name: 'Close' }).first().click();
    const carried = Buffer.from(/<hubtask-board xmlns="urn:hubtask:whiteboard" version="2">([^<]+)<\/hubtask-board>/u.exec(markup)?.[1] ?? '', 'base64').toString('utf8');
    return { markup, carried };
  };
  const covering = await pictured();
  // The picture shows them without their words; the board the file carries leaves them out (D-24).
  await moderator.locator('.toast[data-tone=info]', { hasText: 'Covered notes of others show without their words, and the file\'s whiteboard copy leaves them out. Export again after Reveal to include them.' }).waitFor({ timeout: 5_000 });
  assert.ok(!covering.markup.includes('Secret plan') && !covering.markup.includes('>Mara<'), 'the picture carries a covered note\'s words or maker');
  // Drawn as the screen draws it: a bar per line and "Covered" at its foot, no block character.
  assert.ok(!covering.markup.includes('█'), 'the picture draws a covered note\'s words as blocks');
  assert.match(covering.markup, />Covered<\/text>/u, 'the picture does not say the note is covered');
  assert.match(covering.markup, /fill-opacity="0\.35"/u, 'the picture draws no bar for a covered note');
  assert.ok(covering.carried.includes('Pairing worked') && !covering.carried.includes('█') && !covering.carried.includes('Secret plan'), 'the carried board holds a covered note');

  // *Task from it* over a covered note and a readable one turns the readable one, and its dialog says how many it left out.
  const leftOutSaid = moderator.locator('.toast', { hasText: 'Covered notes of others were left out.' });
  for (const shown of await leftOutSaid.all()) await shown.getByRole('button', { name: 'Dismiss' }).click();
  await leftOutSaid.first().waitFor({ state: 'detached', timeout: 5_000 });
  await chooseNote(moderator, 's1');
  const second = await hidden.first().boundingBox();
  await moderator.keyboard.down('Shift');
  await moderator.mouse.click(second.x + second.width / 2, second.y + second.height / 2);
  await moderator.keyboard.up('Shift');
  await moderator.getByRole('application').locator('g.object.chosen:has([data-board-covered])').first().waitFor({ timeout: 5_000 });
  assert.equal(await moderator.getByRole('application').locator('g.object.chosen').count(), 2);
  await moderator.locator('[data-board-bar]').getByRole('button', { name: 'Task from it' }).click();
  const making = moderator.getByRole('dialog', { name: 'Make a task from it' });
  await making.waitFor({ timeout: 5_000 });
  await making.getByText('1 covered note of another person was left out.', { exact: true }).waitFor({ timeout: 5_000 });
  await making.getByRole('button', { name: 'Cancel' }).last().click();
  await making.waitFor({ state: 'detached', timeout: 5_000 });
  await moderator.keyboard.press('Escape');

  // On a reload the account may answer after the board stands: until it does, every covered note
  // stays covered, and then the maker's own show their words. A note put meanwhile becomes theirs.
  let answer;
  const answered = new Promise((resolve) => { answer = resolve; });
  const held = (route) => answered.then(() => route.fallback());
  await people[1].context.route('**/api/v1/accounts/me', held);
  // The page that is left says so, fired by hand as above: else the others count it among the
  // writers until the awareness timeout, and where it was the lowest and the reloaded page is not,
  // nobody saves the step below in time.
  await participant.evaluate(() => window.dispatchEvent(new PageTransitionEvent('pagehide')));
  await moderator.waitForFunction((name) => !(document.querySelector('[data-board-here]')?.textContent ?? '').includes(name), OTHER.display_name, { timeout: 2_000 });
  await participant.reload();
  await participant.getByRole('application').locator('[data-board-covered]').first().waitFor({ timeout: 20_000 });
  await sessionBar(participant).waitFor({ timeout: 20_000 });
  await people[1].context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: served.origin });
  await participant.evaluate(() => navigator.clipboard.writeText('Early thought'));
  await participant.getByRole('application').focus();
  // Whoever saves, the save names the note's maker before the account answers: the account last
  // signed in on the device stands for it.
  const early = (request) => request.method() === 'PATCH' && (request.postData() ?? '').includes('Early thought');
  const saved = Promise.race([moderator, participant].map((page) => page.waitForRequest(early, { timeout: 20_000 })));
  await participant.keyboard.press('ControlOrMeta+v');
  await participant.getByRole('application').locator('g.object.sticky').nth(5).waitFor({ timeout: 5_000 });
  const note = ((await saved).postDataJSON().elements ?? []).find((e) => e.text === 'Early thought');
  assert.equal(note?.covered_by, OTHER.id, 'a note put before the account answered is saved without its maker');
  answer();
  await participant.getByRole('application').getByText('Secret plan').first().waitFor({ timeout: 20_000 });
  await participant.getByRole('application').getByText('Early thought').waitFor({ timeout: 10_000 });
  await moderator.getByRole('application').locator('g.object.sticky').nth(5).locator('[data-board-covered]').waitFor({ timeout: 10_000 });
  assert.equal(await moderator.getByRole('application').getByText('Early thought').count(), 0, 'a note put before the account was known shows its words to others');
  await people[1].context.unroute('**/api/v1/accounts/me', held);

  await sessionBar(moderator).getByRole('button', { name: 'Reveal' }).click();
  await participant.getByText('Revealed. Every note shows its words.').first().waitFor({ timeout: 10_000 });
  for (const page of [moderator, reader]) await page.getByRole('application').getByText('Secret plan').first().waitFor({ timeout: 10_000 });
  // Revealed, the maker's note names its maker again, without the mark.
  await ownNote.first().locator('[data-note-maker]').waitFor({ timeout: 10_000 });
  assert.equal(await canvas.locator('[data-board-covered]').count(), 0, 'a revealed note still says it is covered for others');
  assert.ok((await pictured()).markup.includes('>Mara<'), 'a revealed note\'s picture names no maker: the check before proves nothing');
  // Undo after Reveal takes back the moderator's own last step, never Reveal: nothing is covered again.
  await moderator.getByRole('application').focus();
  await moderator.keyboard.press('ControlOrMeta+z');
  await moderator.getByRole('application').locator('g.object.sticky').nth(5).waitFor({ state: 'detached', timeout: 5_000 });
  for (const page of [moderator, participant, reader]) {
    assert.equal(await page.getByRole('application').locator('[data-board-covered]').count(), 0, 'an undo covered a note again');
    assert.equal(await sessionBar(page).count(), 0, 'an undo brought private mode back');
  }
  await reader.getByRole('application').getByText('Secret plan').waitFor({ timeout: 10_000 });
  for (const { failures } of people) assert.deepEqual(failures, []);
});

/**
 * The server's hand-out of a board's history, as it hands out the log after a snapshot: each change
 * an update of its own, then its state vector. The function it returns hands out the history's first `n` changes,
 * so a later opening gets the same history grown.
 */
function historyOf(steps) {
  const doc = new Doc();
  const model = new Board(doc);
  const facilitation = new Facilitation(doc);
  const updates = [];
  const vectors = [Y.encodeStateVector(doc)];
  for (const step of steps) {
    step(model, facilitation);
    const update = Y.encodeStateAsUpdate(doc, vectors.at(-1));
    vectors.push(Y.encodeStateVector(doc));
    updates.push(Buffer.from([0, 2, ...varUint(update.length), ...update]));
  }
  return (n = steps.length) => [...updates.slice(0, n), Buffer.from([0, 0, ...varUint(vectors[n].length), ...vectors[n]])];
}

test('chromium: a board opened after a Reveal neither shows nor says it, nor that private mode is on, to a writer and to a reader, while private mode is on again and once it is off; a Reveal seen live tells everyone once (UC-CNV-05 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const secret = { id: 'c1', kind: 'STICKY', x: 420, y: 340, width: 160, height: 150, text: 'Secret plan' };
  // Private mode on, a covered note, Reveal, private mode on again: the log replays each change.
  // Then the Reveal made live, and private mode on once more, for the reader's later openings.
  const history = historyOf([
    (model) => model.seed(ELEMENTS),
    (model, facilitation) => facilitation.startPrivate(model, OTHER.id, 1),
    (model) => model.add(secret, OTHER.id, true),
    (model, facilitation) => facilitation.reveal(model),
    (model, facilitation) => facilitation.startPrivate(model, OTHER.id, 2),
    (model, facilitation) => facilitation.reveal(model),
    (model, facilitation) => facilitation.startPrivate(model, OTHER.id, 3),
  ]);
  let handedOut = history(5);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }, { account: READER, writable: false }], { saved: [...ELEMENTS, secret], drawing: () => handedOut, heard: true });
  t.after(() => close(people));
  const [moderator, participant, reader] = people.map(({ page }) => page);
  const revealed = 'Revealed. Every note shows its words.';
  const covering = (page) => (page === reader ? 'New notes are covered until someone reveals them.' : 'New notes are covered for others until someone reveals them.');
  const started = 'Private mode is on: new notes are covered for others until someone reveals them.';
  /** Neither the toast nor a live region says a Reveal on this page, nor the private mode it opened with. */
  const saysNoReveal = async (page) => {
    assert.equal(await page.locator('.toast', { hasText: revealed }).count(), 0, 'an opening shows the toast of a Reveal before it');
    assert.deepEqual((await page.evaluate(() => window.heard)).filter((text) => text.includes(revealed)), [], 'an opening says a Reveal before it');
    assert.deepEqual((await page.evaluate(() => window.heard)).filter((text) => text.includes(started)), [], 'an opening says the private mode it found');
  };

  for (const page of [moderator, participant, reader]) {
    // Live: the bar says private mode is on, and the note revealed before shows its words.
    await sessionBar(page).getByText(covering(page)).waitFor({ timeout: 10_000 });
    await page.getByRole('application').getByText('Secret plan').waitFor({ timeout: 10_000 });
    await saysNoReveal(page);
  }

  // A Reveal while everyone is here is shown and said to everyone, once: the reader too.
  await sessionBar(moderator).getByRole('button', { name: 'Reveal' }).click();
  for (const page of [moderator, participant, reader]) {
    await page.locator('.toast', { hasText: revealed }).waitFor({ timeout: 10_000 });
    await page.waitForFunction((text) => window.heard.some((each) => each.includes(text)), revealed, { timeout: 5_000 });
    assert.equal(await page.locator('.toast', { hasText: revealed }).count(), 1, 'a Reveal is shown twice');
  }

  // The reader opens the board afresh, as the server holds it after that Reveal and then with
  // private mode on again: neither opening says the Reveal, though the moderator who made it is here.
  let readerPage = reader;
  for (const [upTo, isPrivate] of [[6, false], [7, true]]) {
    handedOut = history(upTo);
    const fresh = await people[2].context.newPage();
    await readerPage.close();
    readerPage = fresh;
    await fresh.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
    await fresh.getByRole('application').getByText('Secret plan').waitFor({ timeout: 20_000 });
    // The moderator's awareness, which carries the Reveal's count, reaches the page after the hand-out.
    await fresh.waitForFunction((name) => (document.querySelector('[data-board-here]')?.textContent ?? '').includes(name), ACCOUNT.display_name, { timeout: 10_000 });
    if (isPrivate) await sessionBar(fresh).getByText(covering(reader)).waitFor({ timeout: 10_000 });
    else assert.equal(await sessionBar(fresh).count(), 0, 'private mode stands after the Reveal');
    await saysNoReveal(fresh);
  }
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: a person who opens the board while the others rest sees them at once, and a Reveal made right after, with no pointer over the board, tells her once (UC-CNV-05 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const secret = { id: 'c1', kind: 'STICKY', x: 420, y: 340, width: 160, height: 150, text: 'Secret plan' };
  // The reader opens last. Nobody moves a pointer over the board, and the walk ends long before an
  // awareness renewal: only the others' answer to a newcomer can tell her who is here.
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }, { account: READER, writable: false }], {
    saved: [...ELEMENTS, { ...secret, covered_by: OTHER.id }], drawing: drawingOf(ELEMENTS, [{ element: secret, by: OTHER.id }]), heard: true, hereWithin: 2_000,
  });
  t.after(() => close(people));
  const [moderator, , reader] = people.map(({ page }) => page);
  const revealed = 'Revealed. Every note shows its words.';

  await reader.waitForFunction((names) => names.every((name) => (document.querySelector('[data-board-here]')?.textContent ?? '').includes(name)), [ACCOUNT.display_name, OTHER.display_name], { timeout: 2_000 });
  await sessionBar(reader).getByText('New notes are covered until someone reveals them.').waitFor({ timeout: 5_000 });

  // Playwright's click jumps to the button: the moderator's pointer never crosses the board.
  await sessionBar(moderator).getByRole('button', { name: 'Reveal' }).click();
  await reader.getByRole('application').getByText('Secret plan').waitFor({ timeout: 5_000 });
  await reader.locator('.toast', { hasText: revealed }).waitFor({ timeout: 5_000 });
  await reader.waitForFunction((text) => window.heard.some((each) => each.includes(text)), revealed, { timeout: 5_000 });
  assert.equal(await reader.locator('.toast', { hasText: revealed }).count(), 1, 'a Reveal is shown twice');
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: before the live document arrives, a covered note shows its words to its maker alone, as the saved scene says, and still after it arrives (UC-CNV-05 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const secret = { id: 'c1', kind: 'STICKY', x: 420, y: 340, width: 160, height: 150, text: 'Secret plan' };
  let release;
  const held = new Promise((resolve) => { release = resolve; });
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }, { account: READER, writable: false }], {
    saved: [...ELEMENTS, { ...secret, covered_by: OTHER.id }], drawing: drawingOf(ELEMENTS, [{ element: secret, by: OTHER.id }]), held,
  });
  t.after(() => close(people));
  const [writer, maker, reader] = people.map(({ page }) => page);
  const coveredOn = (page) => page.getByRole('application').locator('g.object[data-id=c1] [data-board-covered]');

  // The socket held back: each page draws the saved scene, which names the note's maker.
  for (const page of [writer, reader]) {
    await coveredOn(page).waitFor({ timeout: 10_000 });
    assert.equal((await page.content()).includes('Secret plan'), false, 'a covered word stands in the page before the live document');
  }
  await maker.getByRole('application').getByText('Secret plan').waitFor({ timeout: 10_000 });
  // Before the live document the board takes no change (§3): neither Ctrl+D nor an Alt-drag puts a
  // copy, and Ctrl+C copies none of the covered words.
  await people[0].context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: served.origin });
  const objects = writer.getByRole('application').locator('g.object');
  const count = await objects.count();
  await chooseNote(writer, 'c1');
  // The chosen note's bar says it waits: its changing acts are unavailable, a comment is not.
  const waitingBar = writer.locator('[data-board-bar]');
  await waitingBar.getByRole('button', { name: 'Lock in place' }).waitFor({ timeout: 5_000 });
  for (const name of ['Lock in place', /^Colour/u]) assert.equal(await waitingBar.getByRole('button', { name }).getAttribute('aria-disabled'), 'true', `${name} takes a change before the live document`);
  assert.equal(await waitingBar.getByRole('button', { name: 'Comment', exact: true }).getAttribute('aria-disabled'), null, 'a comment waits for the live document');
  // The object's menu says why once, at its head, and its changing acts are unavailable without a line each.
  const at0 = await objects.and(writer.locator('[data-id=c1]')).boundingBox();
  await writer.mouse.click(at0.x + at0.width / 2, at0.y + at0.height / 2, { button: 'right' });
  const menu = writer.getByRole('menu');
  await menu.waitFor({ timeout: 5_000 });
  assert.equal(await menu.getByText('Connecting…').count(), 1, 'the menu repeats why it waits');
  assert.equal((await menu.getByRole('menuitem').first().textContent()).trim(), 'Connecting…', 'the menu does not start with why it waits');
  assert.equal(await menu.getByRole('menuitem', { name: 'Duplicate' }).getAttribute('aria-disabled'), 'true', 'Duplicate takes a change before the live document');
  await writer.keyboard.press('Escape');
  await menu.waitFor({ state: 'detached', timeout: 5_000 });
  await writer.keyboard.press('ControlOrMeta+d');
  const at = await objects.and(writer.locator('[data-id=c1]')).boundingBox();
  await writer.mouse.move(at.x + at.width / 2, at.y + at.height / 2);
  await writer.keyboard.down('Alt');
  await writer.mouse.down();
  await writer.mouse.move(at.x + at.width / 2 + 120, at.y + at.height / 2 + 80, { steps: 5 });
  await writer.mouse.up();
  await writer.keyboard.up('Alt');
  assert.equal(await objects.count(), count, 'a copy was put before the live document arrived');
  assert.deepEqual(await objects.and(writer.locator('[data-id=c1]')).boundingBox(), at, 'the Alt-drag moved the note before the live document arrived');
  await writer.getByRole('application').focus();
  await writer.keyboard.press('ControlOrMeta+c');
  await untilAnswered(writer, async () => (await navigator.clipboard.readText()).includes('hubtask.whiteboard'), null, { timeout: 5_000, what: 'the clipboard' });
  const clipped = await writer.evaluate(() => navigator.clipboard.readText());
  assert.ok(!clipped.includes('Secret plan') && !clipped.includes('█'), `the clipboard carries a covered note: ${clipped}`);
  assert.equal((await writer.content()).includes('Secret plan'), false, 'a covered word stands in the page before the live document');

  // The saved scene's cover says private mode is on: the bar says so before the live document,
  // without *Reveal*, since the board takes no change yet; the pane's switch is on, and says why it waits.
  for (const page of [writer, reader]) await sessionBar(page).getByText(page === writer ? 'New notes are covered for others until someone reveals them.' : 'New notes are covered until someone reveals them.').waitFor({ timeout: 10_000 });
  assert.equal(await sessionBar(writer).getByRole('button', { name: 'Reveal' }).count(), 0, 'Reveal is offered before the live document');
  await writer.keyboard.press('Escape');
  await writer.locator('[data-board-sheet=session]').click();
  const privateSwitch = writer.locator('[data-board-part=session]').getByRole('switch', { name: 'Cover new notes for others' });
  await privateSwitch.waitFor({ timeout: 5_000 });
  assert.equal(await privateSwitch.isChecked(), true, 'the pane says private mode is off before the live document');
  assert.equal(await privateSwitch.isDisabled(), true, 'the switch takes a change before the live document');
  assert.ok(await writer.locator('[data-board-part=session] [data-session-section=private]').getByRole('paragraph').filter({ hasText: 'Connecting…' }).isVisible(), 'the switch does not say why it waits');

  // The live document arrives, holding the note covered while private mode is on.
  release();
  // Private mode's part of the session bar stands on once the live document is in, now with *Reveal*.
  await sessionBar(writer).getByRole('button', { name: 'Reveal' }).waitFor({ timeout: 10_000 });
  await privateSwitch.and(writer.locator(':enabled')).waitFor({ timeout: 10_000 });
  assert.equal(await privateSwitch.isChecked(), true, 'the switch turned off when the live document arrived');
  await writer.keyboard.press('Escape');
  for (const page of [writer, reader]) {
    await coveredOn(page).waitFor({ timeout: 10_000 });
    assert.equal((await page.content()).includes('Secret plan'), false, 'a covered word stands in the page after the live document');
  }
  await maker.getByRole('application').getByText('Secret plan').waitFor({ timeout: 10_000 });
  // The maker reads it, and its foot says that the others do not (D-25).
  assert.equal(await coveredOn(maker).getAttribute('data-board-covered'), 'own', 'the maker sees their own note covered');
  // Once it has arrived the copy is put, covered as its original is, for the same maker.
  await chooseNote(writer, 'c1');
  await writer.keyboard.press('ControlOrMeta+d');
  await writer.getByRole('application').locator('g.object.chosen:not([data-id=c1])').waitFor({ timeout: 10_000 });
  assert.equal(await objects.count(), count + 1);
  assert.equal(await writer.getByRole('application').locator('g.object.chosen [data-board-covered]').count(), 1, 'the copy is not covered');
  assert.equal((await writer.content()).includes('Secret plan'), false, 'a copy shows covered words');
  await maker.getByRole('application').getByText('Secret plan').nth(1).waitFor({ timeout: 10_000 });
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: a writer whose copy of a covered note was kept on the device offline, on a board whose live document the server holds empty, keeps the saved scene, its covers and private mode (UC-CNV-05 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const secret = { id: 'c1', kind: 'STICKY', x: 420, y: 340, width: 160, height: 150, text: 'Secret plan' };
  // The connection: answered, then lost, then held back on the next visit until the walk lets it.
  let network = 'up';
  let release;
  const back = new Promise((resolve) => { release = resolve; });
  const held = () => (network === 'down' ? 'down' : network === 'held' ? back : undefined);
  // On the first visit the server holds the note covered while private mode is on; by the next it
  // holds nothing: no snapshot, no update, its empty state vector.
  const drawing = () => (network === 'up' ? drawingOf(ELEMENTS, [{ element: secret, by: OTHER.id }]) : [Buffer.from([0, 0, 1, 0])]);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }], { saved: [...ELEMENTS, { ...secret, covered_by: OTHER.id }], drawing, held });
  const [{ context, page: first }] = people;
  t.after(() => context.close());

  // An earlier visit: live, then offline. An open board is drawn on offline, and the copy waits on the device.
  // Live once *Reveal* stands: the bar stands before, from the saved scene's covers, while the board takes no change.
  await sessionBar(first).getByRole('button', { name: 'Reveal' }).waitFor({ timeout: 10_000 });
  network = 'down';
  people.drop(0);
  await first.waitForFunction(() => /Not connected|cannot connect/u.test(document.querySelector('[data-board-status]')?.textContent ?? ''), null, { timeout: 10_000 });
  await chooseNote(first, 'c1');
  await first.keyboard.press('ControlOrMeta+d');
  await first.getByRole('application').locator('g.object.chosen:not([data-id=c1])').waitFor({ timeout: 10_000 });
  const copyId = await first.getByRole('application').locator('g.object.chosen').getAttribute('data-id');
  await first.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('not sent yet'), null, { timeout: 5_000 });

  // The next visit on this device, the connection held back: the saved scene stays drawn with the kept copy on top, both covered.
  network = 'held';
  const writer = await context.newPage();
  const thrown = [];
  writer.on('pageerror', (error) => thrown.push(String(error)));
  await first.close();
  await writer.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  // Frames are drawn beneath, not as one of these.
  const objects = writer.getByRole('application').locator('g.object');
  const ids = ['s1', 's2', 's3', 'c1', copyId];
  for (const id of ids) await objects.and(writer.locator(`[data-id="${id}"]`)).waitFor({ timeout: 10_000 });
  assert.deepEqual((await objects.evaluateAll((all) => all.map((g) => g.getAttribute('data-id')))).sort(), [...ids].sort(), 'the kept copy hid the saved scene');
  for (const id of ['c1', copyId]) assert.equal(await objects.and(writer.locator(`[data-id="${id}"]`)).locator('[data-board-covered]').count(), 1, `${id} is not covered before the live document`);
  assert.equal((await writer.content()).includes('Secret plan'), false, 'a covered word stands in the page');
  // Ctrl+C on a saved note copies it while the kept copy stands on the saved scene.
  await context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: served.origin });
  await chooseNote(writer, 's1');
  await writer.keyboard.press('ControlOrMeta+c');
  await untilAnswered(writer, async () => { const text = await navigator.clipboard.readText(); return text.includes('hubtask.whiteboard') && text.includes('Pairing worked'); }, null, { timeout: 5_000, what: 'the clipboard' });
  assert.deepEqual(thrown, [], 'the copy threw');

  const saving = writer.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID), { timeout: 20_000 });
  release();
  // Private mode's part of the session bar stands: the seed started it from the saved scene's covers.
  await sessionBar(writer).waitFor({ timeout: 10_000 });
  for (const id of ids) await objects.and(writer.locator(`[data-id="${id}"]`)).waitFor({ timeout: 10_000 });
  assert.deepEqual((await objects.evaluateAll((all) => all.map((g) => g.getAttribute('data-id')))).sort(), [...ids].sort(), 'the board lost objects of its saved scene');
  for (const id of ['c1', copyId]) assert.equal(await objects.and(writer.locator(`[data-id="${id}"]`)).locator('[data-board-covered]').count(), 1, `${id} is not covered`);
  assert.equal((await writer.content()).includes('Secret plan'), false, 'a covered word stands in the page');

  // What the save sends: the whole saved scene with the copy, both covered by the note's maker.
  const sent = (await saving).postDataJSON().elements ?? [];
  assert.deepEqual(sent.map((e) => e.id).sort(), [...ELEMENTS.map((e) => e.id), 'c1', copyId].sort(), 'the save does not hold the saved scene and the copy');
  for (const id of ['c1', copyId]) assert.equal(sent.find((e) => e.id === id)?.covered_by, OTHER.id, `${id} is saved uncovered`);
  assert.deepEqual(people[0].failures, []);
  assert.deepEqual(thrown, []);
});

// contract.md §5: the server ends every hand-out with 102, a writer's before its state vector, so
// the first writer seeds the board only once that vector says the live document is empty.
test('chromium: the first writer of a board with a saved scene and an empty live document, handed 102 before the state vector as the server hands it, sees the saved scene and a save keeps it (UC-CNV-05 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }], { drawing: [Buffer.from([0, 0, 1, 0])] });
  const [{ page, context, failures }] = people;
  t.after(() => context.close());
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
  const objects = page.getByRole('application').locator('g.object');
  for (const id of ['s1', 's2', 's3']) await objects.and(page.locator(`[data-id="${id}"]`)).waitFor({ timeout: 10_000 });
  const saving = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID) && (request.postData() ?? '').includes('New thought'), { timeout: 20_000 });
  await page.getByRole('application').focus();
  await page.keyboard.press('n');
  await page.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 });
  await page.keyboard.type('New thought');
  await page.keyboard.press('Escape');
  const sent = (await saving).postDataJSON().elements ?? [];
  assert.deepEqual(ELEMENTS.map((e) => e.id).filter((id) => !sent.some((e) => e.id === id)), [], 'the save left out objects of the saved scene');
  for (const id of ['s1', 's2', 's3']) await objects.and(page.locator(`[data-id="${id}"]`)).waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

// contract.md §5.2: a change the server still refuses as too large stops the reconnecting; the
// title island says so, and on a phone the note under the bar (scene live-too-large-board).
test('chromium: a change the server refuses as too large says "Not saved" with its sentence and Try again, said once, at 1440 and on a phone; Try again connects again (UC-CNV-01 check 4)', async (t) => {
  const browser = await sharedChromium(t);
  const sentence = 'A change here is too large to send, so it is not saved. Make it smaller, then try again.';
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    let connections = 0;
    const people = await session(browser, [{ account: ACCOUNT, writable: true, width, height }], { held: () => { connections += 1; } });
    const [{ page, context, failures }] = people;
    t.after(() => context.close());
    await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
    const heard = await hearing(page);
    people.refuseTooLarge(0);
    if (width > 600) {
      const island = page.locator('[data-board-island=title]');
      await island.locator('[data-board-status]', { hasText: 'Not saved' }).waitFor({ timeout: 5_000 });
      assert.equal(await island.locator('[data-board-status]').getAttribute('data-glyph'), 'circle-alert', `${width}: not the alert glyph`);
      assert.equal(await island.locator('[data-board-status]').getAttribute('data-tone'), 'danger', `${width}: not the danger tone`);
      await heard.waitFor(sentence);
      await island.locator('[data-board-status]').hover();
      await island.getByText(sentence).waitFor({ timeout: 5_000 });
    } else {
      await page.locator('[data-board-too-large]').getByText(sentence).waitFor({ timeout: 5_000 });
      assert.deepEqual(await heard.said(), [], `${width}: the announcer said it beside the note's own alert`);
    }
    const retry = (width > 600 ? page.locator('[data-board-island=title]') : page.locator('[data-board-too-large]')).getByRole('button', { name: 'Try again' });
    await retry.waitFor({ timeout: 5_000 });
    if (width < 600) assert.ok((await retry.boundingBox()).height >= 44, `${width}: Try again is smaller than the target a finger needs`);
    assert.equal(connections, 1, `${width}: the board connected again after the final refusal`);
    if (width > 600) assert.equal((await heard.said()).filter((said) => said === sentence).length, 1, `${width}: the refusal is not said once`);
    await retry.click();
    await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
    assert.equal(connections, 2, `${width}: Try again did not connect again`);
    assert.equal(await retry.count(), 0, `${width}: Try again stays`);
    assert.deepEqual(failures, []);
  }
});

test('chromium: Present shows the frames without the chrome, stepped by its keys with a counter, the pointer\'s trail reaching the others, and Esc ends it (UC-CNV-05 check 8)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }]);
  t.after(() => close(people));
  const [presenter, watcher] = people.map(({ page }) => page);

  // A browser without element full screen, as a phone's: the board fills the window, the page's keys still listen.
  await presenter.evaluate(() => { Element.prototype.requestFullscreen = undefined; });
  const viewBefore = await presenter.getByRole('application').getAttribute('viewBox');
  await presenter.locator('[data-board-present]').click();
  const counter = presenter.locator('[data-board-presenting]');
  await counter.getByText('1 / 2').waitFor({ timeout: 5_000 });
  // It starts on ›, as the scene draws it.
  await presenter.waitForFunction(() => document.activeElement?.hasAttribute('data-present-next'), null, { timeout: 5_000 });
  assert.equal(await counter.getByRole('button', { name: 'Next frame' }).evaluate((button) => button === document.activeElement), true, 'presenting does not start on ›');
  // Started by a click, › still wears the keyboard's ring, as the scene draws it.
  assert.equal(await counter.getByRole('button', { name: 'Next frame' }).evaluate((button) => button.matches(':focus-visible')), true, 'presenting started by a click shows no ring on ›');
  assert.equal(await presenter.locator('[data-board-island]').count(), 0, 'the islands stand while presenting');
  assert.equal(await presenter.locator('[data-board-sheet=session]').count(), 0);
  await presenter.getByRole('application').locator('[data-board-spotlight]').waitFor();
  await presenter.keyboard.press('ArrowRight');
  await counter.getByText('2 / 2').waitFor({ timeout: 5_000 });
  await presenter.keyboard.press('Home');
  await counter.getByText('1 / 2').waitFor({ timeout: 5_000 });
  await presenter.keyboard.press(' ');
  await counter.getByText('2 / 2').waitFor({ timeout: 5_000 });
  await presenter.keyboard.press('PageUp');
  await counter.getByText('1 / 2').waitFor({ timeout: 5_000 });
  await presenter.keyboard.press('End');
  await counter.getByText('2 / 2').waitFor({ timeout: 5_000 });
  // Space on a focused ‹ presses ‹, not the next frame; Enter on a focused › presses ›.
  await counter.getByRole('button', { name: 'Previous frame' }).focus();
  await presenter.keyboard.press(' ');
  await counter.getByText('1 / 2').waitFor({ timeout: 5_000 });
  await counter.getByRole('button', { name: 'Next frame' }).focus();
  await presenter.keyboard.press('Enter');
  await counter.getByText('2 / 2').waitFor({ timeout: 5_000 });
  // A pointer's click on ‹ leaves the focus on ›: the space bar then steps forward.
  await counter.getByRole('button', { name: 'Previous frame' }).click();
  await counter.getByText('1 / 2').waitFor({ timeout: 5_000 });
  await presenter.keyboard.press(' ');
  await counter.getByText('2 / 2').waitFor({ timeout: 5_000 });
  // Another writer adds a frame before the one shown: the same frame stays shown, the counter says its new place.
  const adding = new Doc();
  new Board(adding).add({ id: 'f0', kind: 'FRAME', x: -600, y: 0, width: 420, height: 300, text: 'First of all', slide: 1 });
  people.relay(Y.encodeStateAsUpdate(adding));
  await counter.getByText('3 / 3').waitFor({ timeout: 5_000 });
  assert.equal(await counter.locator('strong').textContent(), 'Next time', 'the frame shown changed when another was added before it');
  // The frame shown stands in the middle of the board. A frame's group carries no element id.
  await presenter.waitForFunction(() => {
    const frame = [...document.querySelectorAll('g.frame')].find((each) => each.textContent.includes('Next time'))?.getBoundingClientRect();
    const stage = document.querySelector('[role=application]')?.getBoundingClientRect();
    return !!frame && !!stage && Math.abs(frame.x + frame.width / 2 - (stage.x + stage.width / 2)) < 4;
  }, null, { timeout: 5_000 });

  // The pointer's trail reaches the others in the presenter's colour.
  const stage = await presenter.getByRole('application').boundingBox();
  for (let i = 0; i < 8; i += 1) await presenter.mouse.move(stage.x + 400 + i * 30, stage.y + 300 + i * 10, { steps: 2 });
  await watcher.getByRole('application').locator('[data-board-trail]').first().waitFor({ timeout: 5_000 });
  assert.ok(Number(await watcher.getByRole('application').locator('[data-board-trail]').first().getAttribute('data-board-trail')) >= 2, 'the trail holds one point');

  // The board's own keys do nothing while presenting, wherever the focus went: / opens no palette,
  // ? no help, and Esc ends presenting alone.
  await presenter.evaluate(() => document.activeElement?.blur());
  await presenter.keyboard.press('/');
  assert.equal(await presenter.evaluate(() => document.activeElement?.matches('input, textarea, [contenteditable]') ?? false), false, '/ took the focus into a field behind the presentation');
  await presenter.keyboard.press('?');
  assert.equal(await presenter.getByRole('dialog').count(), 0, 'a board key opened a dialog behind the presentation');
  await presenter.keyboard.press('Escape');
  await counter.waitFor({ state: 'detached', timeout: 5_000 });
  await presenter.locator('[data-board-island=people]').waitFor({ timeout: 5_000 });
  assert.equal(await presenter.getByRole('dialog').count(), 0, 'a dialog stands after the presentation');
  // The board is where it was before presenting, at its zoom.
  await presenter.waitForFunction((before) => document.querySelector('[role=application]')?.getAttribute('viewBox') === before, viewBefore, { timeout: 5_000 });
  // The focus is back on Present, where presenting was started, not on the page's body.
  await presenter.waitForFunction(() => document.activeElement?.closest('[data-board-present]') !== null, null, { timeout: 5_000 });
  await watcher.getByRole('application').locator('[data-board-trail]').waitFor({ state: 'detached', timeout: 5_000 });
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: Bring everyone to me makes the others follow the caller, a reader too, until they press Stop (UC-CNV-05 check 9)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }, { account: READER, writable: false }]);
  t.after(() => close(people));
  const [caller, participant, reader] = people.map(({ page }) => page);

  // The participant is writing in a new note when the call comes.
  const written = participant.getByRole('application');
  await written.focus();
  await participant.keyboard.press('n');
  await participant.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await participant.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 });
  await participant.keyboard.type('Draft');

  // The caller looks at the second frame.
  const at = await screenOf(caller, 810, 150);
  await caller.mouse.move(at.x, at.y);
  for (let i = 0; i < 8; i += 1) await caller.mouse.wheel(0, -120);
  await caller.locator('[data-board-sheet=session]').click();
  await caller.locator('[data-board-part=session]').getByRole('button', { name: 'Bring everyone to me' }).click();
  for (const page of [participant, reader]) await page.locator('[data-board-following]').getByText('You follow Jérôme', { exact: true }).waitFor({ timeout: 10_000 });
  // The reader, holding nothing, gets the focus on Stop.
  await reader.waitForFunction(() => document.activeElement?.closest('[data-board-following]') !== null, null, { timeout: 5_000 });
  // The view follows the caller while the participant's field stays open.
  const centre = async (page) => {
    const [x, y, w, h] = (await page.getByRole('application').getAttribute('viewBox')).split(/\s+/).map(Number);
    return { x: x + w / 2, y: y + h / 2 };
  };
  const [want, got] = [await centre(caller), await centre(participant)];
  assert.ok(Math.abs(want.x - got.x) < 30 && Math.abs(want.y - got.y) < 30, `the participant looks at ${got.x},${got.y}, the caller at ${want.x},${want.y}`);
  // The field keeps the focus: the next key writes on.
  assert.equal(await participant.evaluate(() => !!document.activeElement?.closest('.editor')), true, 'the call took the focus out of the field');
  await participant.keyboard.type(' idea');
  await participant.keyboard.press('Escape');
  await written.getByText('Draft idea').waitFor({ timeout: 5_000 });
  await participant.locator('[data-board-following]').waitFor({ timeout: 5_000 });
  // Stop, focused, ends following by a key.
  await reader.keyboard.press('Enter');
  await reader.locator('[data-board-following]').waitFor({ state: 'detached', timeout: 5_000 });
  // The focus goes back to the board, not to the page's body.
  assert.equal(await reader.evaluate(() => document.activeElement?.getAttribute('role')), 'application', 'after Stop the focus fell out of the board');
  // The participant leaves by moving their board.
  const there = await participant.getByRole('application').boundingBox();
  await participant.mouse.move(there.x + there.width / 2, there.y + there.height * 0.7);
  await participant.mouse.wheel(0, 200);
  await participant.locator('[data-board-following]').waitFor({ state: 'detached', timeout: 5_000 });
  for (const { failures } of people) assert.deepEqual(failures, []);
});

/**
 * In the page: `window.tones` counts the tones that sound - started, and not taken back before
 * they were due. The page's clock is the test's, the sound's clock the machine's, so a timer run
 * on by the test ends before the tones put ahead are due: the end takes them back and plays them.
 */
function countTones() {
  const started = [];
  const start = OscillatorNode.prototype.start;
  const disconnect = OscillatorNode.prototype.disconnect;
  OscillatorNode.prototype.start = function (...args) { this.when = args[0]; started.push(this); return start.apply(this, args); };
  OscillatorNode.prototype.disconnect = function (...args) { this.takenBack = true; return disconnect.apply(this, args); };
  Object.defineProperty(window, 'tones', { get: () => started.filter((node) => !node.takenBack).length, configurable: true });
  // The tones standing ahead on the sound's clock, more than a second before they are due.
  window.ahead = () => started.filter((node) => !node.takenBack && node.when > node.context.currentTime + 1).length;
}

test('chromium: the timer plays three tones when its time is up, unless this device turned the sound off (UC-CNV-05 check 10)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }], { clock: true });
  t.after(() => close(people));
  const [{ page }] = people;
  // The tones that sound, counted where the browser makes them: the tones put ahead on the sound's
  // clock and taken back before they were due (disconnected) do not.
  await page.evaluate(countTones);
  await page.locator('[data-board-sheet=session]').click();
  const pane = page.locator('[data-board-part=session]');
  const sound = pane.getByRole('switch', { name: 'Sound when the time is up' });
  assert.equal(await sound.isChecked(), true, 'the sound is off by default');
  await choose(pane.getByRole('combobox', { name: 'Minutes' }), '1');
  await pane.getByRole('button', { name: 'Start the timer' }).click();
  await sessionBar(page).getByRole('timer').waitFor();
  // Put ahead at the start, so a hidden tab rings on time (D-23).
  await page.waitForFunction(() => window.ahead() === 3, null, { timeout: 5_000 });
  await page.clock.runFor(61_000);
  await page.waitForFunction(() => window.tones === 3, null, { timeout: 5_000 });
  assert.equal(await page.evaluate(() => window.ahead()), 0, 'tones put ahead still stand after the end played them');

  await sound.uncheck();
  assert.equal(await page.evaluate(() => localStorage.getItem('hubtask.board.timer-sound')), 'off', 'the choice is not kept on the device');
  await pane.getByRole('button', { name: 'Stop' }).click();
  await pane.getByRole('button', { name: 'Start the timer' }).click();
  await page.clock.runFor(61_000);
  await sessionBar(page).getByRole('timer').getByText('00:00').waitFor({ timeout: 5_000 });
  assert.equal(await page.evaluate(() => window.tones), 3, 'a muted device played the sound');
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: a reader, who has no pane, mutes the timer\'s tones in the session bar on their device (UC-CNV-05 check 10)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: READER, writable: false }], { clock: true });
  t.after(() => close(people));
  const [moderator, reader] = people.map(({ page }) => page);
  for (const page of [moderator, reader]) await page.evaluate(countTones);
  // A press on the board lets the page make sound (the browsers' rule).
  await reader.getByRole('application').click({ position: { x: 700, y: 600 } });
  await moderator.locator('[data-board-sheet=session]').click();
  const pane = moderator.locator('[data-board-part=session]');
  await choose(pane.getByRole('combobox', { name: 'Minutes' }), '1');
  const ring = async () => {
    await pane.getByRole('button', { name: 'Start the timer' }).click();
    await sessionBar(reader).getByRole('timer').waitFor({ timeout: 10_000 });
    for (const page of [moderator, reader]) await page.clock.runFor(62_000);
    await sessionBar(reader).getByRole('timer').getByText('00:00').waitFor({ timeout: 5_000 });
    await pane.getByRole('button', { name: 'Stop' }).click();
  };
  await ring();
  await reader.waitForFunction(() => window.tones === 3, null, { timeout: 5_000 });

  // The reader mutes in the bar while the next timer runs; their device stays silent, the moderator's not.
  await pane.getByRole('button', { name: 'Start the timer' }).click();
  // Paused by the moderator, the reader's bar says so, without an act.
  await sessionBar(moderator).getByRole('button', { name: 'Pause' }).click();
  await sessionBar(reader).getByText('Paused').waitFor({ timeout: 5_000 });
  await sessionBar(moderator).getByRole('button', { name: 'Go on' }).click();
  await sessionBar(reader).getByText('Paused').waitFor({ state: 'detached', timeout: 5_000 });
  const mute = sessionBar(reader).getByRole('button', { name: 'Sound when the time is up' });
  assert.equal(await mute.getAttribute('aria-pressed'), 'true');
  await mute.click();
  assert.equal(await mute.getAttribute('aria-pressed'), 'false');
  assert.equal(await reader.evaluate(() => localStorage.getItem('hubtask.board.timer-sound')), 'off', 'the choice is not kept on the device');
  for (const page of [moderator, reader]) await page.clock.runFor(62_000);
  await moderator.waitForFunction(() => window.tones === 6, null, { timeout: 5_000 });
  await sessionBar(reader).getByRole('timer').getByText('00:00').waitFor({ timeout: 5_000 });
  assert.equal(await reader.evaluate(() => window.tones), 3, 'a muted reader heard the tones');
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: a reader with no writer here reads how many voted, never "0 of 0" (UC-CNV-05 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const doc = new Doc();
  new Board(doc).seed(ELEMENTS);
  const update = Y.encodeStateAsUpdate(doc);
  const vector = Y.encodeStateVector(doc);
  const people = await session(browser, [{ account: READER, writable: false }], {
    drawing: [Buffer.from([0, 1, ...varUint(update.length), ...update]), Buffer.from([0, 0, ...varUint(vector.length), ...vector])],
  });
  t.after(() => close(people));
  const [{ page: reader }] = people;
  // A writer who is not here starts a vote: its update reaches the reader, as the server relays it.
  const before = Y.encodeStateVector(doc);
  new Facilitation(doc).startVoting({ id: 'v1', perPerson: 3, anonymous: false, shownAtEnd: true, startedBy: ACCOUNT.id });
  people.relay(Y.encodeStateAsUpdate(doc, before));
  await sessionBar(reader).getByText('0 voted', { exact: true }).waitFor({ timeout: 10_000 });
  assert.equal(await sessionBar(reader).getByText(/of\s0/u).count(), 0, 'the reader reads a total of nobody');
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: words typed into a note another person removes meanwhile are offered back until answered, and put back with them (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }], { clock: true });
  t.after(() => close(people));
  const [remover, writer] = people.map(({ page }) => page);
  // The writer opens the note's field and types; the words are in the field alone until it closes.
  await chooseNote(writer, 's2');
  await writer.keyboard.press('Enter');
  await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await writer.keyboard.press('End');
  await writer.keyboard.type(' before Friday');
  // The other person takes the note off the board.
  await chooseNote(remover, 's2');
  await remover.keyboard.press('Delete');
  await writer.getByRole('application').locator('g.object[data-id=s2]').waitFor({ state: 'detached', timeout: 10_000 });
  const told = writer.locator('.toast', { hasText: 'The object you were writing in is no longer on the board.' });
  await told.waitFor({ timeout: 5_000 });
  assert.equal(await writer.getByRole('textbox', { name: 'Words' }).count(), 0, 'the field stays open on nothing');
  // The warning holds the only copy of the words: it does not run out, long past an offer's dwell.
  await writer.clock.runFor(60_000);
  assert.equal(await told.count(), 1, 'the words ran out with the warning');
  await told.getByRole('button', { name: 'Put back' }).click();
  await writer.getByRole('application').getByText('Review earlier before Friday').waitFor({ timeout: 5_000 });
  await remover.getByRole('application').getByText('Review earlier before Friday').waitFor({ timeout: 10_000 });
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: words offered back for a removed note are offered as added once the remover undoes, go into it, and no second note is put (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }]);
  t.after(() => close(people));
  const [remover, writer] = people.map(({ page }) => page);
  const objects = writer.getByRole('application').locator('g.object');
  const drawn = await objects.count();
  await chooseNote(writer, 's2');
  await writer.keyboard.press('Enter');
  await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await writer.keyboard.press('End');
  await writer.keyboard.type(' before Friday');
  await chooseNote(remover, 's2');
  await remover.keyboard.press('Delete');
  const told = writer.locator('.toast', { hasText: 'The object you were writing in is no longer on the board.' });
  await told.waitFor({ timeout: 10_000 });
  // The remover's undo brings the note back without the words typed: the warning says so, and its act adds them.
  await remover.keyboard.press('ControlOrMeta+z');
  await writer.getByRole('application').locator('g.object[data-id=s2]').waitFor({ timeout: 10_000 });
  const back = writer.locator('.toast', { hasText: 'The note you were writing in is back, without your words.' });
  await back.waitFor({ timeout: 5_000 });
  assert.equal(await told.count(), 0, 'the warning still says the note is no longer on the board');
  await back.getByRole('button', { name: 'Add my words' }).click();
  await writer.getByRole('application').getByText('Review earlier before Friday').waitFor({ timeout: 5_000 });
  await remover.getByRole('application').getByText('Review earlier before Friday').waitFor({ timeout: 10_000 });
  assert.equal(await objects.count(), drawn, 'Put back put a second note');
  assert.equal(await writer.getByRole('application').locator('g.object[data-id=s2]').count(), 1);
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: words offered back for a note that came back with words written meanwhile stand in a new note beside it, shown, and the other\'s note keeps its words (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }]);
  t.after(() => close(people));
  const [remover, writer] = people.map(({ page }) => page);
  await chooseNote(writer, 's2');
  await writer.keyboard.press('Enter');
  await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await writer.keyboard.press('End');
  await writer.keyboard.type(' before Friday');
  await chooseNote(remover, 's2');
  await remover.keyboard.press('Delete');
  await writer.locator('.toast', { hasText: 'The object you were writing in is no longer on the board.' }).waitFor({ timeout: 10_000 });
  // The remover undoes, then writes into the note that is back.
  await remover.keyboard.press('ControlOrMeta+z');
  await chooseNote(remover, 's2');
  await remover.keyboard.press('Enter');
  await remover.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await remover.keyboard.press('End');
  await remover.keyboard.type(' with Ada');
  await remover.keyboard.press('Escape');
  const stage = writer.getByRole('application');
  const theirs = stage.locator('g.object[data-id=s2]');
  await theirs.getByText('Review earlier with Ada').waitFor({ timeout: 10_000 });
  const changed = writer.locator('.toast', { hasText: 'The note you were writing in is back, with other words.' });
  await changed.waitFor({ timeout: 5_000 });
  // The writer looks elsewhere: the other's note stands at the stage's right edge, the room beside it out of view.
  const [area, at] = [await stage.boundingBox(), await theirs.boundingBox()];
  await writer.mouse.move(area.x + area.width / 2, area.y + area.height / 2);
  await writer.mouse.wheel(-(area.x + area.width - (at.x + at.width) - 8), 0);
  await writer.waitForFunction((right) => {
    const box = document.querySelector('[role=application] g.object[data-id=s2]')?.getBoundingClientRect();
    return box !== undefined && box.right > right - 40;
  }, area.x + area.width, { timeout: 5_000 });
  const drawn = await stage.locator('g.object').count();
  await changed.getByRole('button', { name: 'Put mine beside it' }).click();
  await writer.locator('.toast', { hasText: 'Your words stand in a new note beside it.' }).waitFor({ timeout: 5_000 });
  assert.equal(await changed.count(), 0, 'the offer stayed though the words were put');
  // On both screens: one note more, holding exactly her field's words; the other's note holds its own; both saved.
  for (const page of [writer, remover]) {
    const board = page.getByRole('application');
    await board.locator('g.object').nth(drawn).waitFor({ timeout: 10_000 });
    assert.equal(await board.locator('g.object').count(), drawn + 1);
    // Her note is the one id the board did not hold; a line may wrap, so its lines are read joined.
    const hers = board.locator(`g.object${ELEMENTS.map((e) => `:not([data-id=${e.id}])`).join('')}`);
    assert.equal((await hers.locator('text.words').allTextContents()).map((line) => line.trim()).join(' '), 'Review earlier before Friday', 'the new note holds other words than her field\'s');
    assert.deepEqual(await board.locator('g.object[data-id=s2] text.words').allTextContents(), ['Review earlier with Ada'], 'the other\'s note changed');
    await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
  }
  const hers = stage.locator(`g.object.chosen${ELEMENTS.map((e) => `:not([data-id=${e.id}])`).join('')}`);
  assert.equal(await hers.count(), 1, 'the new note is not chosen');
  const [shown, room] = [await hers.boundingBox(), await stage.boundingBox()];
  assert.ok(shown.x >= room.x && shown.x + shown.width <= room.x + room.width, `the new note lies out of view: ${JSON.stringify(shown)} in ${JSON.stringify(room)}`);
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: a frame removed while its name is typed says the name was not kept and offers no frame back (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }]);
  t.after(() => close(people));
  const [remover, writer] = people.map(({ page }) => page);
  // A frame is chosen by its name above it.
  const chooseFrame = async (page) => {
    const frame = page.getByRole('application').locator('g.frame', { hasText: 'Next time' });
    const at = await frame.boundingBox();
    await page.mouse.click(at.x + 24, at.y + 6);
    await page.getByRole('application').locator('g.frame.chosen', { hasText: 'Next time' }).waitFor({ timeout: 5_000 });
  };
  await chooseFrame(writer);
  await writer.keyboard.press('Enter');
  await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await writer.keyboard.press('End');
  await writer.keyboard.type(' sometime');
  await chooseFrame(remover);
  await remover.keyboard.press('Delete');
  await writer.getByRole('application').locator('g.frame', { hasText: 'Next time' }).waitFor({ state: 'detached', timeout: 10_000 });
  const told = writer.locator('.toast', { hasText: 'The frame you were naming is no longer on the board, so its new name was not kept.' });
  await told.waitFor({ timeout: 5_000 });
  assert.equal(await told.getByRole('button', { name: 'Put back' }).count(), 0, 'a whole frame is offered back for its name');
  assert.equal(await writer.locator('.toast', { hasText: 'The object you were writing in is no longer on the board.' }).count(), 0);
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: words offered back are offered on their board only: leaving it closes the warning (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }]);
  t.after(() => close(people));
  const [remover, writer] = people.map(({ page }) => page);
  await chooseNote(writer, 's2');
  await writer.keyboard.press('Enter');
  await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await writer.keyboard.press('End');
  await writer.keyboard.type(' before Friday');
  await chooseNote(remover, 's2');
  await remover.keyboard.press('Delete');
  const told = writer.locator('.toast', { hasText: 'The object you were writing in is no longer on the board.' });
  await told.waitFor({ timeout: 10_000 });
  await writer.getByRole('button', { name: 'Back to the whiteboards' }).click();
  await writer.getByRole('application').waitFor({ state: 'detached', timeout: 10_000 });
  await told.waitFor({ state: 'detached', timeout: 5_000 });
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: two notes removed in turn while typed in keep two warnings, and each puts its own words back (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }]);
  t.after(() => close(people));
  const [remover, writer] = people.map(({ page }) => page);
  const gone = writer.locator('.toast', { hasText: 'The object you were writing in is no longer on the board.' });
  for (const [id, typed] of [['s2', ' before Friday'], ['s3', ' twice a week']]) {
    await chooseNote(writer, id);
    await writer.keyboard.press('Enter');
    await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
    await writer.keyboard.press('End');
    await writer.keyboard.type(typed);
    await chooseNote(remover, id);
    await remover.keyboard.press('Delete');
    await writer.getByRole('application').locator(`g.object[data-id=${id}]`).waitFor({ state: 'detached', timeout: 10_000 });
  }
  await gone.nth(1).waitFor({ timeout: 5_000 });
  assert.equal(await gone.count(), 2, 'the second removal took the first one\'s words with it');
  await gone.first().getByRole('button', { name: 'Put back' }).click();
  await writer.getByRole('application').getByText('Review earlier before Friday').waitFor({ timeout: 5_000 });
  assert.equal(await gone.count(), 1, 'the answered warning stands, or the other one went with it');
  await gone.first().getByRole('button', { name: 'Put back' }).click();
  for (const page of [writer, remover]) {
    await page.getByRole('application').getByText('Review earlier before Friday').waitFor({ timeout: 10_000 });
    await page.getByRole('application').getByText('Short standups twice a week').waitFor({ timeout: 10_000 });
  }
  assert.equal(await gone.count(), 0);
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: one note removed twice while typed in keeps both fields\' words offered, and each puts its own back (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }]);
  t.after(() => close(people));
  const [remover, writer] = people.map(({ page }) => page);
  const gone = writer.locator('.toast', { hasText: 'The object you were writing in is no longer on the board.' });
  await chooseNote(writer, 's2');
  await writer.keyboard.press('Enter');
  await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await writer.keyboard.press('End');
  await writer.keyboard.type(' before Friday');
  await chooseNote(remover, 's2');
  await remover.keyboard.press('Delete');
  await gone.waitFor({ timeout: 10_000 });
  // The remover's undo brings the note back; the writer, her first words still offered, types in it again.
  await remover.keyboard.press('ControlOrMeta+z');
  await writer.locator('.toast', { hasText: 'The note you were writing in is back, without your words.' }).waitFor({ timeout: 10_000 });
  await chooseNote(writer, 's2');
  await writer.keyboard.press('Enter');
  await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await writer.keyboard.press('End');
  await writer.keyboard.type(' at noon');
  await chooseNote(remover, 's2');
  await remover.keyboard.press('Delete');
  await writer.getByRole('application').locator('g.object[data-id=s2]').waitFor({ state: 'detached', timeout: 10_000 });
  await gone.nth(1).waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await gone.count(), 2, 'the second field\'s words replaced the first one\'s without a word');
  await gone.first().getByRole('button', { name: 'Put back' }).click();
  await gone.first().getByRole('button', { name: 'Put back' }).click();
  for (const page of [writer, remover]) {
    await page.getByRole('application').getByText('Review earlier before Friday').waitFor({ timeout: 10_000 });
    await page.getByRole('application').getByText('Review earlier at noon').waitFor({ timeout: 10_000 });
  }
  assert.equal(await gone.count(), 0);
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: Add my words on a note locked meanwhile says it is locked and keeps the words offered, and adds them once it is unlocked (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }]);
  t.after(() => close(people));
  const [remover, writer] = people.map(({ page }) => page);
  await chooseNote(writer, 's2');
  await writer.keyboard.press('Enter');
  await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await writer.keyboard.press('End');
  await writer.keyboard.type(' before Friday');
  await chooseNote(remover, 's2');
  await remover.keyboard.press('Delete');
  await writer.locator('.toast', { hasText: 'The object you were writing in is no longer on the board.' }).waitFor({ timeout: 10_000 });
  // The remover undoes and locks the note that is back.
  await remover.keyboard.press('ControlOrMeta+z');
  await chooseNote(remover, 's2');
  await remover.keyboard.press('ControlOrMeta+Shift+L');
  await writer.getByRole('application').getByRole('img', { name: 'Locked' }).waitFor({ timeout: 10_000 });
  const back = writer.locator('.toast', { hasText: 'The note you were writing in is back, without your words.' });
  await back.waitFor({ timeout: 5_000 });
  const heard = await hearing(writer);
  await back.getByRole('button', { name: 'Add my words' }).click();
  await writer.locator('.toast', { hasText: 'Locked: unlock it first to change it.' }).waitFor({ timeout: 5_000 });
  await heard.waitFor('Locked: unlock it first to change it.');
  await back.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await back.count(), 1, 'the words went with the refused act');
  assert.equal(await writer.getByRole('application').getByText('Review earlier before Friday').count(), 0);
  // Unlocked, the same act adds them.
  await remover.keyboard.press('ControlOrMeta+Shift+L');
  await writer.getByRole('application').getByRole('img', { name: 'Locked' }).waitFor({ state: 'detached', timeout: 10_000 });
  await back.getByRole('button', { name: 'Add my words' }).click();
  for (const page of [writer, remover]) await page.getByRole('application').getByText('Review earlier before Friday').waitFor({ timeout: 10_000 });
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: a warning dismissed says once that the words were discarded, and one answered says nothing of the kind (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }]);
  t.after(() => close(people));
  const [remover, writer] = people.map(({ page }) => page);
  const gone = writer.locator('.toast', { hasText: 'The object you were writing in is no longer on the board.' });
  const unkept = writer.locator('.toast', { hasText: 'Your words were discarded.' });
  for (const [id, typed] of [['s2', ' before Friday'], ['s3', ' twice a week']]) {
    await chooseNote(writer, id);
    await writer.keyboard.press('Enter');
    await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
    await writer.keyboard.press('End');
    await writer.keyboard.type(typed);
    await chooseNote(remover, id);
    await remover.keyboard.press('Delete');
    await writer.getByRole('application').locator(`g.object[data-id=${id}]`).waitFor({ state: 'detached', timeout: 10_000 });
  }
  await gone.nth(1).waitFor({ timeout: 5_000 });
  const heard = await hearing(writer);
  // The first is answered: its words are on the board, and nothing says they were lost.
  await gone.first().getByRole('button', { name: 'Put back' }).click();
  await writer.getByRole('application').getByText('Review earlier before Friday').waitFor({ timeout: 5_000 });
  assert.equal(await unkept.count(), 0, 'words put back were said discarded');
  // The second is dismissed: the board says so, once.
  await gone.first().getByRole('button', { name: 'Dismiss' }).click();
  await unkept.waitFor({ timeout: 5_000 });
  await heard.waitFor('Your words were discarded.');
  assert.equal(await gone.count(), 0);
  assert.equal(await unkept.count(), 1);
  assert.equal(await writer.getByRole('application').getByText('Short standups twice a week').count(), 0, 'dismissed words were put');
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: Put back while a version is looked at changes nothing, keeps the warning and says to go back to now (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const version = (seq, elements, name = null) => ({ seq, title: 'Retro', author_id: ACCOUNT.id, name, element_count: elements.length, created_at: `2026-11-2${seq}T16:05:00Z`, elements });
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }], { versions: [version(2, ELEMENTS), version(1, ELEMENTS, 'Before the retro')] });
  t.after(() => close(people));
  const [remover, writer] = people.map(({ page }) => page);
  await chooseNote(writer, 's2');
  await writer.keyboard.press('Enter');
  await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await writer.keyboard.press('End');
  await writer.keyboard.type(' before Friday');
  await chooseNote(remover, 's2');
  await remover.keyboard.press('Delete');
  const told = writer.locator('.toast', { hasText: 'The object you were writing in is no longer on the board.' });
  await told.waitFor({ timeout: 10_000 });
  await writer.locator('[data-board-sheet=history]').click();
  await writer.locator('[data-board-side]').getByRole('radio', { name: /Before the retro/u }).check();
  await writer.getByRole('button', { name: 'Back to now' }).waitFor({ timeout: 10_000 });
  const heard = await hearing(writer);
  await told.getByRole('button', { name: 'Put back' }).click();
  await writer.locator('.toast', { hasText: 'Back to now to change the whiteboard.' }).waitFor({ timeout: 5_000 });
  assert.equal(await told.count(), 1, 'the warning went though nothing was put back');
  // The refusal is the news: the warning raised again is not said over it.
  await heard.waitFor('Back to now to change the whiteboard.');
  assert.deepEqual(await heard.said(), ['Back to now to change the whiteboard.'], 'the warning said again took the refusal\'s place');
  // Pressed again while the refusal still stands, the refusal is said again rather than nothing.
  await told.getByRole('button', { name: 'Put back' }).click();
  await writer.waitForFunction(() => window.announced.length === 2, null, { timeout: 5_000 });
  assert.deepEqual(await heard.said(), ['Back to now to change the whiteboard.', 'Back to now to change the whiteboard.'], 'a second Put back said nothing');
  assert.equal(await writer.locator('.toast', { hasText: 'Back to now to change the whiteboard.' }).count(), 1, 'the refusal stands twice');
  assert.equal(await remover.getByRole('application').getByText('Review earlier before Friday').count(), 0, 'the words were put while a version was looked at');
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: a version brought back is told once to the others with History, named as the restorer reads it in the question, the message and the history, and words typed into a note it lacks are offered back (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const older = ELEMENTS.filter((e) => e.id !== 's2');
  const version = (seq, elements, name = null) => ({ seq, title: 'Retro', author_id: ACCOUNT.id, name, element_count: elements.length, created_at: `2026-11-2${seq}T16:05:00Z`, elements });
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }], { versions: [version(2, ELEMENTS), version(1, older, 'Before the retro')] });
  t.after(() => close(people));
  const [restorer, writer] = people.map(({ page }) => page);
  // The writer types into the note the older version lacks.
  await chooseNote(writer, 's2');
  await writer.keyboard.press('Enter');
  await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await writer.keyboard.press('End');
  await writer.keyboard.type(' first');
  // The other brings version 1 back from the history.
  await restorer.locator('[data-board-sheet=history]').click();
  const pane = restorer.locator('[data-board-side]');
  await pane.getByRole('button', { name: 'More for this version' }).nth(1).click();
  await restorer.getByRole('menuitem', { name: 'Bring back' }).click();
  // The restorer reads the version by its name, as the others do: in the question, the message and the row kept before it.
  const asked = restorer.getByRole('dialog', { name: 'Bring this version back for everyone?' });
  await asked.getByText('The version “Before the retro” replaces the whiteboard for everyone drawing on it now.', { exact: false }).waitFor({ timeout: 5_000 });
  const kept = restorer.waitForRequest((request) => request.method() === 'PATCH' && /\/versions\/2$/u.test(request.url()), { timeout: 10_000 });
  await asked.getByRole('button', { name: 'Bring it back' }).click();
  // The name kept is quoted where it is shown, so it holds no quotes of its own.
  assert.equal((await kept).postDataJSON().name, 'Before bringing back Before the retro');
  await restorer.locator('.toast', { hasText: 'The version “Before the retro” is back on the whiteboard; what stood before is kept in the history.' }).waitFor({ timeout: 10_000 });
  // The writer is told who brought which version back, by its name, once, with History; the restorer by their own act only.
  const told = writer.locator('.toast', { hasText: /Jérôme brought back the version “Before the retro”; what stood before is kept in the history\./u });
  await told.waitFor({ timeout: 10_000 });
  assert.equal(await restorer.locator('.toast', { hasText: 'brought back the version' }).count(), 0, 'the restorer is told of their own act by the others\' message');
  // The note being written in is gone: its words are offered back.
  const gone = writer.locator('.toast', { hasText: 'The object you were writing in is no longer on the board.' });
  await gone.waitFor({ timeout: 5_000 });
  await gone.getByRole('button', { name: 'Put back' }).click();
  await writer.getByRole('application').getByText('Review earlier first').waitFor({ timeout: 5_000 });
  await told.getByRole('button', { name: 'History' }).click();
  await writer.locator('[data-board-side]').getByRole('button', { name: 'More for this version' }).first().waitFor({ timeout: 5_000 });
  assert.ok(await writer.locator('.toast', { hasText: 'brought back the version' }).count() <= 1, 'the message stands twice');
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: where the server announces the mark, the version kept before a restore is marked and named in one request, and named alone where an older server refuses the mark (UC-CNV-06 check 3, D-08)', async (t) => {
  const browser = await sharedChromium(t);
  const older = ELEMENTS.filter((e) => e.id !== 's2');
  const version = (seq, elements, name = null) => ({ seq, title: 'Retro', author_id: ACCOUNT.id, name, before_restore_of: null, element_count: elements.length, created_at: `2026-11-2${seq}T16:05:00Z`, elements });
  for (const refusesMark of [false, true]) {
    const people = await session(browser, [{ account: ACCOUNT, writable: true }], {
      versions: [version(2, ELEMENTS), version(1, older, 'Before the retro')], features: { whiteboard_restore_marker: true }, refusesMark,
    });
    const [{ page }] = people;
    const sent = [];
    page.on('request', (request) => {
      if (request.method() === 'PATCH' && /\/versions\/2$/u.test(request.url())) sent.push(request.postDataJSON());
    });
    await page.locator('[data-board-sheet=history]').click();
    await page.locator('[data-board-side]').getByRole('button', { name: 'More for this version' }).nth(1).click();
    await page.getByRole('menuitem', { name: 'Bring back' }).click();
    await page.getByRole('dialog', { name: 'Bring this version back for everyone?' }).getByRole('button', { name: 'Bring it back' }).click();
    await page.locator('.toast', { hasText: 'The version “Before the retro” is back on the whiteboard; what stood before is kept in the history.' }).waitFor({ timeout: 10_000 });
    // A pod of the previous release does not read the mark, but spares a named version from the fold.
    const both = { name: 'Before bringing back Before the retro', before_restore_of: 1 };
    assert.deepEqual(sent, refusesMark ? [both, { name: both.name }] : [both], `the kept version's requests, refusesMark ${refusesMark}`);
    assert.deepEqual(people[0].failures, []);
    await close(people);
  }
});

test('chromium: the history tells two versions of one minute apart by their seconds and says which version was kept before a restore, by the time of the one brought back or as an earlier one (UC-CNV-06 checks 2 and 3, scene live-history-pane)', async (t) => {
  const browser = await sharedChromium(t);
  const at = (seq, created_at, before_restore_of = null, name = null) => ({ seq, title: 'Retro', author_id: ACCOUNT.id, name, before_restore_of, element_count: ELEMENTS.length, created_at, elements: ELEMENTS });
  const people = await session(browser, [{ account: ACCOUNT, writable: true }], { versions: [
    at(5, '2026-12-17T14:40:00Z', 1, 'Before bringing back 3 Dec'),
    at(4, '2026-12-17T14:33:00Z', 2, 'Vor dem Zurückholen von 17.12.2026, 14:32'),
    at(3, '2026-12-17T14:32:51Z'),
    at(2, '2026-12-17T14:32:08Z'),
  ] });
  t.after(() => close(people));
  const [{ page, failures }] = people;
  await page.locator('[data-board-sheet=history]').click();
  const rows = page.getByRole('group', { name: 'History' });
  await rows.getByRole('radio').nth(4).waitFor({ timeout: 5_000 });
  const names = await rows.locator('.row-name').allTextContents();
  // Now, then the four versions: the two of 14:32 with seconds, the others to the minute.
  assert.match(names[3], /:32:51/u, 'the version of 14:32:51 shows no seconds');
  assert.match(names[4], /:32:08/u, 'the version of 14:32:08 shows no seconds');
  assert.doesNotMatch(names[2], /:33:00/u, 'a version alone in its minute shows seconds');
  const marks = await rows.locator('[data-board-version-mark]').allTextContents();
  assert.equal(marks.length, 2, 'not every marked version says it');
  assert.equal(marks[0], 'Before bringing back an earlier version', 'a mark of a version no longer listed');
  assert.match(marks[1], /^Before bringing back .*:32:08/u, 'the mark does not name the version brought back by its time, with seconds');
  // The mark stands in place of the name an older server needed, written in the restorer's language.
  assert.equal(await rows.getByText('Vor dem Zurückholen von 17.12.2026, 14:32').count(), 0, 'the restorer\'s words stand beside the mark');
  assert.deepEqual(failures, []);
});

test('chromium: the restorer\'s undo of a version brought back closes the others\' message of it, by the message\'s Undo and by Ctrl+Z, and the next restore is told again (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const older = ELEMENTS.filter((e) => e.id !== 's2');
  const version = (seq, elements, name = null) => ({ seq, title: 'Retro', author_id: ACCOUNT.id, name, element_count: elements.length, created_at: `2026-11-2${seq}T16:05:00Z`, elements });
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }], { versions: [version(2, ELEMENTS), version(1, older, 'Before the retro')] });
  t.after(() => close(people));
  const [restorer, writer] = people.map(({ page }) => page);
  const pane = restorer.locator('[data-board-side]');
  const told = writer.locator('.toast', { hasText: 'brought back the version' });
  const bringBack = async () => {
    if (!(await pane.getByRole('button', { name: 'More for this version' }).first().isVisible())) await restorer.locator('[data-board-sheet=history]').click();
    await pane.getByRole('button', { name: 'More for this version' }).nth(1).click();
    await restorer.getByRole('menuitem', { name: 'Bring back' }).click();
    await restorer.getByRole('dialog', { name: 'Bring this version back for everyone?' }).getByRole('button', { name: 'Bring it back' }).click();
    await told.waitFor({ timeout: 10_000 });
    return restorer.locator('.toast', { hasText: 'is back on the whiteboard' });
  };
  // The message's Undo.
  const back = await bringBack();
  await back.getByRole('button', { name: 'Undo' }).click();
  await told.waitFor({ state: 'detached', timeout: 5_000 });
  await writer.getByRole('application').locator('g.object[data-id=s2]').waitFor({ timeout: 5_000 });
  // Ctrl+Z, after a second restore that is told again.
  await bringBack();
  await restorer.getByRole('application').focus();
  await restorer.keyboard.press('ControlOrMeta+z');
  await told.waitFor({ state: 'detached', timeout: 5_000 });
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: a version brought back that names a covered note says to the restorer and to the others that private mode is on again, the others in a message of its own (UC-CNV-06, UC-CNV-05 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const secret = { id: 'c1', kind: 'STICKY', x: 420, y: 340, width: 160, height: 150, text: 'Secret plan', covered_by: OTHER.id };
  const version = (seq, elements, name = null) => ({ seq, title: 'Retro', author_id: ACCOUNT.id, name, element_count: elements.length, created_at: `2026-11-2${seq}T16:05:00Z`, elements });
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }], { versions: [version(2, ELEMENTS), version(1, [...ELEMENTS, secret], 'Before the retro')] });
  t.after(() => close(people));
  const [restorer, writer] = people.map(({ page }) => page);
  const started = 'Private mode is on: new notes are covered for others until someone reveals them.';
  await restorer.locator('[data-board-sheet=history]').click();
  await restorer.locator('[data-board-side]').getByRole('button', { name: 'More for this version' }).nth(1).click();
  await restorer.getByRole('menuitem', { name: 'Bring back' }).click();
  await restorer.getByRole('dialog', { name: 'Bring this version back for everyone?' }).getByRole('button', { name: 'Bring it back' }).click();
  await restorer.locator('.toast', { hasText: 'is back on the whiteboard' }).filter({ hasText: started }).waitFor({ timeout: 10_000 });
  await writer.locator('.toast', { hasText: 'brought back the version' }).waitFor({ timeout: 10_000 });
  await writer.locator('.toast', { hasText: started }).waitFor({ timeout: 10_000 });
  assert.equal(await writer.locator('.toast', { hasText: started }).count(), 1, 'the others are told twice that private mode is on');
  await sessionBar(writer).getByRole('button', { name: 'Reveal' }).waitFor({ timeout: 5_000 });
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: the undo of a restore leaves private mode on, and its redo after Reveal covers the note again and says private mode is on (UC-CNV-06, UC-CNV-05 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const secret = { id: 'c1', kind: 'STICKY', x: 420, y: 340, width: 160, height: 150, text: 'Secret plan', covered_by: OTHER.id };
  const version = (seq, elements, name = null) => ({ seq, title: 'Retro', author_id: ACCOUNT.id, name, element_count: elements.length, created_at: `2026-11-2${seq}T16:05:00Z`, elements });
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }], { versions: [version(2, ELEMENTS), version(1, [...ELEMENTS, secret], 'Before the retro')] });
  t.after(() => close(people));
  const [restorer, writer] = people.map(({ page }) => page);
  const started = 'Private mode is on: new notes are covered for others until someone reveals them.';
  const covered = restorer.getByRole('application').locator('[data-board-covered]');
  await restorer.locator('[data-board-sheet=history]').click();
  await restorer.locator('[data-board-side]').getByRole('button', { name: 'More for this version' }).nth(1).click();
  await restorer.getByRole('menuitem', { name: 'Bring back' }).click();
  await restorer.getByRole('dialog', { name: 'Bring this version back for everyone?' }).getByRole('button', { name: 'Bring it back' }).click();
  const back = restorer.locator('.toast', { hasText: 'is back on the whiteboard' }).filter({ hasText: started });
  await back.waitFor({ timeout: 10_000 });
  await covered.waitFor({ timeout: 5_000 });
  const heard = await hearing(restorer);
  await back.getByRole('button', { name: 'Undo' }).click();
  await covered.waitFor({ state: 'detached', timeout: 5_000 });
  await heard.waitFor('Undone.');
  // Only Reveal ends private mode (§10.2): the undo leaves it on for everyone, and says nothing of it.
  for (const page of [restorer, writer]) await sessionBar(page).getByRole('button', { name: 'Reveal' }).waitFor({ timeout: 5_000 });
  await sessionBar(restorer).getByRole('button', { name: 'Reveal' }).click();
  await sessionBar(writer).getByRole('button', { name: 'Reveal' }).waitFor({ state: 'detached', timeout: 5_000 });
  await restorer.getByRole('application').focus();
  await restorer.keyboard.press('ControlOrMeta+Shift+z');
  await heard.waitFor(`Your change is back. ${started}`);
  await covered.waitFor({ timeout: 5_000 });
  assert.equal(await restorer.getByRole('application').getByText('Secret plan').count(), 0, 'the redo showed words never revealed');
  await sessionBar(writer).getByRole('button', { name: 'Reveal' }).waitFor({ timeout: 5_000 });
  assert.deepEqual((await heard.said()).filter((said) => said.includes(started)), [`Your change is back. ${started}`], 'the undo or Reveal said private mode is on');
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: an undo of a covered note\'s removal after Reveal, by the message\'s Undo or by Ctrl+Z, says private mode is on to the writer and to the other, and closes the Reveal\'s message (UC-CNV-05 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const secret = { id: 'c1', kind: 'STICKY', x: 420, y: 340, width: 160, height: 150, text: 'Secret plan' };
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }], {
    saved: [...ELEMENTS, { ...secret, covered_by: OTHER.id }], drawing: drawingOf(ELEMENTS, [{ element: secret, by: OTHER.id }]),
  });
  t.after(() => close(people));
  const [remover, maker] = people.map(({ page }) => page);
  const started = 'Private mode is on: new notes are covered for others until someone reveals them.';
  const revealed = 'Revealed. Every note shows its words.';
  const covered = remover.getByRole('application').locator('g.object[data-id=c1] [data-board-covered]');
  await covered.waitFor({ timeout: 10_000 });
  const heard = await hearing(remover);
  const others = await hearing(maker);
  const removeAndReveal = async () => {
    await chooseNote(remover, 'c1');
    await remover.keyboard.press('Delete');
    await covered.waitFor({ state: 'detached', timeout: 5_000 });
    await sessionBar(remover).getByRole('button', { name: 'Reveal' }).click();
    await sessionBar(maker).getByRole('button', { name: 'Reveal' }).waitFor({ state: 'detached', timeout: 5_000 });
    for (const page of [remover, maker]) await page.locator('.toast', { hasText: revealed }).waitFor({ timeout: 5_000 });
  };
  /** Private mode on again: no page keeps the Reveal's message, and the other is told in one of its own. */
  const toldAgain = async (times) => {
    await sessionBar(maker).getByRole('button', { name: 'Reveal' }).waitFor({ timeout: 5_000 });
    for (const page of [remover, maker]) await page.locator('.toast', { hasText: revealed }).first().waitFor({ state: 'detached', timeout: 5_000 });
    await maker.waitForFunction(([text, count]) => window.announced.filter((said) => said === text).length === count, [started, times], { timeout: 5_000 });
  };

  // The message's Undo.
  await removeAndReveal();
  await remover.locator('.toast', { hasText: 'Taken off the whiteboard.' }).last().getByRole('button', { name: 'Undo' }).click();
  await heard.waitFor(`Undone. ${started}`);
  await covered.waitFor({ timeout: 5_000 });
  await toldAgain(1);

  // Ctrl+Z.
  await removeAndReveal();
  await remover.getByRole('application').focus();
  await remover.keyboard.press('ControlOrMeta+z');
  await heard.waitFor(`Your last change is undone. ${started}`);
  await covered.waitFor({ timeout: 5_000 });
  await toldAgain(2);

  assert.equal(await remover.getByRole('application').getByText('Secret plan').count(), 0, 'the undo showed words never revealed');
  assert.deepEqual((await others.said()).filter((said) => said.includes(started)), [started, started], 'the other was told something else, or the writer\'s sentence');
  assert.equal(await remover.locator('.toast', { hasText: started }).count(), 0, 'the writer was told by a message too');
  for (const { failures } of people) assert.deepEqual(failures, []);
});

test('chromium: at 390 the lasting warning of words offered back stands clear of the History sheet\'s rows and of the islands (D-28)', async (t) => {
  const browser = await sharedChromium(t);
  const older = ELEMENTS.filter((e) => e.id !== 's1');
  const version = (seq, elements, name = null) => ({ seq, title: 'Retro', author_id: ACCOUNT.id, name, element_count: elements.length, created_at: `2026-11-2${seq}T16:05:00Z`, elements });
  const people = await session(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true, width: 390, height: 844 }], { versions: [version(2, ELEMENTS), version(1, older, 'Before the retro')] });
  t.after(() => close(people));
  const [restorer, writer] = people.map(({ page }) => page);
  await chooseNote(writer, 's1');
  await writer.keyboard.press('Enter');
  await writer.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await writer.keyboard.press('End');
  await writer.keyboard.type(' first');
  await restorer.locator('[data-board-sheet=history]').click();
  await restorer.locator('[data-board-side]').getByRole('button', { name: 'More for this version' }).nth(1).click();
  await restorer.getByRole('menuitem', { name: 'Bring back' }).click();
  await restorer.getByRole('dialog', { name: 'Bring this version back for everyone?' }).getByRole('button', { name: 'Bring it back' }).click();
  const told = writer.locator('.toast', { hasText: 'brought back the version' });
  await told.waitFor({ timeout: 10_000 });
  const gone = writer.locator('.toast', { hasText: 'The object you were writing in is no longer on the board.' });
  await gone.waitFor({ timeout: 5_000 });
  await told.getByRole('button', { name: 'History' }).click();
  const sheet = writer.locator('[data-board-side]');
  await sheet.getByRole('button', { name: 'More for this version' }).first().waitFor({ timeout: 5_000 });
  const boxes = await writer.evaluate(() => {
    const box = (selector) => document.querySelector(selector)?.getBoundingClientRect();
    const toast = [...document.querySelectorAll('.toast')].find((each) => each.textContent.includes('no longer on the board')).getBoundingClientRect();
    return { toast: [toast.top, toast.bottom], sheet: box('[data-board-side]').top, islands: Math.max(...[...document.querySelectorAll('[data-board-island]')].map((each) => each.getBoundingClientRect().bottom)) };
  });
  assert.ok(boxes.toast[1] <= boxes.sheet, `the warning covers the sheet: ${JSON.stringify(boxes)}`);
  assert.ok(boxes.toast[0] >= boxes.islands, `the warning covers the islands: ${JSON.stringify(boxes)}`);
  // Both stay usable: the sheet's row is pressed, and the warning's act puts the words back.
  await sheet.getByRole('button', { name: 'More for this version' }).first().click();
  await writer.getByRole('menuitem', { name: 'Bring back' }).waitFor({ timeout: 5_000 });
  await writer.keyboard.press('Escape');
  await gone.getByRole('button', { name: 'Put back' }).click();
  await writer.getByRole('application').getByText('Pairing worked first').waitFor({ timeout: 5_000 });
  for (const { failures } of people) assert.deepEqual(failures, []);
});

// A writer's board waits for its live document on a slow line: it says so under the title island at
// the first act it refuses or after 2 s, whichever comes first, and no more once live (D-30).
test('chromium: a writer whose live document is slow is told so at the first press with the note tool, after 2 s without one, never once live, and not on a normal opening (D-30)', async (t) => {
  const browser = await sharedChromium(t);
  const waits = (page) => page.locator('[data-board-waits]');
  const words = 'The whiteboard is still connecting. You can look and comment already; you can change it once it is connected.';

  // A normal opening: the live document arrives at once, and nothing is said past 2 s.
  const quick = await session(browser, [{ account: ACCOUNT, writable: true }], { clock: true });
  t.after(() => close(quick));
  await quick[0].page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
  await quick[0].page.clock.runFor(3_000);
  assert.equal(await waits(quick[0].page).count(), 0, 'a normal opening says the board waits');

  // The socket held: nothing yet; the first press with the note tool says it at once.
  let release;
  const held = new Promise((resolve) => { release = resolve; });
  const slow = await session(browser, [{ account: ACCOUNT, writable: true }], { clock: true, held });
  t.after(() => close(slow));
  const page = slow[0].page;
  // The page's clock stands from here: only the walk moves it (the 2 s themselves are `waitsign.test.ts`'s).
  const pause = async (on) => on.clock.pauseAt(await on.evaluate(() => Date.now() + 50));
  await pause(page);
  assert.equal(await waits(page).count(), 0, 'said before any act or 2 s');
  // Its status stands mounted and empty before the act, and takes the sentence: a status inserted
  // with its words already set is not read by every screen reader.
  const region = page.locator('[data-board-wait-region]');
  assert.equal(await region.getByRole('status').count(), 1, 'no status stands mounted before the act');
  assert.equal((await region.textContent()).trim(), '', 'the status mounted before the act holds words');
  const mounted = await region.getByRole('status').elementHandle();
  await page.getByRole('button', { name: /^Sticky note/u }).first().click();
  assert.equal(await waits(page).count(), 0, 'choosing a tool is refused');
  // A press in the middle of the board.
  const drawn = await page.getByRole('application').locator('g.object').count();
  await page.mouse.click(720, 450);
  await waits(page).waitFor({ timeout: 5_000 });
  assert.equal((await waits(page).textContent()).trim(), words);
  assert.equal(await mounted.evaluate((status) => status.isConnected && status.textContent.trim()), words, 'the sentence came in a status inserted with it');
  assert.equal(await waits(page).getByRole('status').count(), 1, 'the note is not a status');
  assert.equal(await waits(page).locator('[data-tone=info]').count(), 1, 'the note is not in the information tone');
  assert.equal(await page.getByRole('application').locator('g.object').count(), drawn, 'the press put a note');
  // Once live the note goes.
  release();
  await waits(page).waitFor({ state: 'detached', timeout: 10_000 });

  // Held again, with select: a click that only chooses says nothing; dragging the note says it at once.
  const dragging = await session(browser, [{ account: ACCOUNT, writable: true }], { clock: true, held: new Promise(() => {}) });
  t.after(() => close(dragging));
  const drag = dragging[0].page;
  await pause(drag);
  await chooseNote(drag, 's2');
  assert.equal(await waits(drag).count(), 0, 'a click that only chooses is refused');
  const box = await drag.getByRole('application').locator('g.object[data-id=s2]').boundingBox();
  await drag.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await drag.mouse.down();
  await drag.mouse.move(box.x + box.width / 2 + 40, box.y + box.height / 2 + 30, { steps: 4 });
  await drag.mouse.up();
  await waits(drag).waitFor({ timeout: 5_000 });
  assert.deepEqual(await drag.getByRole('application').locator('g.object[data-id=s2]').boundingBox(), box, 'the drag moved the note');

  // Held again, without a press: said after 2 s of the page's clock.
  const later = await session(browser, [{ account: ACCOUNT, writable: true }], { clock: true, held: new Promise(() => {}) });
  t.after(() => close(later));
  await pause(later[0].page);
  assert.equal(await waits(later[0].page).count(), 0, 'said before any act or 2 s');
  await later[0].page.clock.runFor(2_000);
  await waits(later[0].page).waitFor({ timeout: 5_000 });
  for (const { failures } of [...quick, ...slow, ...dragging, ...later]) assert.deepEqual(failures, []);
});

// Votes and the timer are Whiteboards' option *Sessions*: where the hub does not use it, a vote and
// a timer that a client of its own put into the live document are neither offered nor shown, and
// private mode and *Bring everyone to me* stay (`known-traps.md`, whiteboard sessions).
test('chromium: where the hub does not use Sessions the board offers no vote and no timer and shows none running, and private mode and Bring everyone to me stay (UC-CNV-05 check 5)', async (t) => {
  const browser = await sharedChromium(t);
  const doc = new Doc();
  new Board(doc).seed(ELEMENTS);
  const running = new Facilitation(doc);
  running.startVoting({ id: 'v1', perPerson: 3, anonymous: false, shownAtEnd: false, startedBy: OTHER.id });
  running.vote(OTHER.id, 's1');
  running.startTimer(5 * 60_000, Date.now());
  const update = Y.encodeStateAsUpdate(doc);
  const vector = Y.encodeStateVector(doc);
  const drawing = [Buffer.from([0, 1, ...varUint(update.length), ...update]), Buffer.from([0, 0, ...varUint(vector.length), ...vector])];
  const people = await session(browser, [{ account: ACCOUNT, writable: true }], { drawing, options: modulesAt([...(MANIFEST.modules_on ?? []), 'WHITEBOARD']).options_on.filter((option) => option !== 'whiteboard.sessions') });
  t.after(() => close(people));
  const [{ page, failures }] = people;
  await page.locator('[data-board-status]').getByText('Saved').waitFor({ timeout: 10_000 });
  await page.locator('[data-board-sheet=session]').click();
  const pane = page.locator('[data-board-part=session]');
  await pane.locator('[data-session-section=private]').waitFor({ timeout: 5_000 });
  assert.equal(await pane.locator('[data-session-section=bring]').count(), 1, 'Bring everyone to me is gone');
  assert.deepEqual(await pane.locator('[data-session-section]').evaluateAll((all) => all.map((each) => each.dataset.sessionSection)), ['private', 'bring'], 'the pane offers a timer or a vote');
  assert.equal(await sessionBar(page).getByRole('timer').count(), 0, 'the bar shows a timer running');
  assert.equal(await page.getByRole('button', { name: 'End and show' }).count(), 0, 'the bar offers to end a vote');
  assert.equal(await marks(page, 'mine').count() + await marks(page, 'all').count(), 0, 'the board draws votes');
  assert.deepEqual(failures, []);
});
