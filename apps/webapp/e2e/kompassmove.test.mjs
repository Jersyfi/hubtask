// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Moving in the navigation concept's sidebar (UC-WRK-38, UC-CNV-10 check 6, UC-WRK-37 check 6,
// UC-WRK-39 checks 6-8): the contents dragged and keyed with their zones, refusals, Esc and Undo;
// Move to… with its greyed places; hubs, stars and products ordered; a collection to another hub
// through the pre-check; offline a move waits and is sent (UC-WRK-38 check 8). `SHOTS=<dir>` also
// writes the screenshots the mockup is compared with.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { sharedChromium } from './browser.mjs';

import { copyHolds } from './fixture.mjs';
import { id, ACCOUNT, IT, PD, OTHERS, WEB, MOBILE, DESIGN, HUBS, COLLECTIONS, PD_PAGES, PD_BOARDS, ALL, served, open, side } from './kompassstub.mjs';

const SHOTS = process.env.SHOTS;
const PEOPLE = OTHERS[1];
const FINANCE = OTHERS[2];
/** The hub list's `viewer` as the memberships below give it: no role at Finance. */
const ROLES = { [FINANCE.id]: null };

test.after(() => served.close());

/** Records each move the walk sends; `hold` keeps an answer back until released. */
function recorder({ preview } = {}) {
  const moves = [];
  let held;
  const state = { offline: false };
  const extra = async (route, request, url) => {
    // Offline the browser's own emulation does not stop a route, so the stub refuses every request.
    if (state.offline) return route.abort('internetdisconnected'), true;
    const path = url.pathname;
    if (/\/api\/v1\/(pages|whiteboards|containers)\/[^/]+:(move|reorder)$/.test(path) && request.method() === 'POST') {
      moves.push({ path: path.replace('/api/v1', ''), body: request.postDataJSON() });
      if (held) await held;
      const of = path.split('/')[4].split(':')[0];
      const known = [...PD_PAGES, ...PD_BOARDS, ...HUBS, ...COLLECTIONS].find((each) => each.id === of) ?? { id: of, hub_id: PD.id, title: 'x', version: 2 };
      return route.fulfill({ json: { ...known, version: 2 } }), true;
    }
    // A page archived (PATCH) or a page or board put in the trash and restored, recorded as sent.
    const lifecycle = /\/api\/v1\/(pages|whiteboards)\/([^/:]+)(:restore)?$/.exec(path);
    if (lifecycle && ['PATCH', 'DELETE', 'POST'].includes(request.method()) && (request.method() !== 'POST' || lifecycle[3])) {
      moves.push({ path: path.replace('/api/v1', ''), method: request.method(), body: request.method() === 'PATCH' ? request.postDataJSON() : undefined });
      if (held) await held;
      const known = [...PD_PAGES, ...PD_BOARDS].find((each) => each.id === lifecycle[2]) ?? { id: lifecycle[2], hub_id: PD.id, title: 'x', version: 1 };
      return route.fulfill({ json: request.method() === 'DELETE' && lifecycle[1] === 'pages' ? { trashed: 1 } : { ...known, version: 2 } }), true;
    }
    if (/:move-preview$/.test(path)) {
      const to = request.postDataJSON().target_parent_id;
      return route.fulfill({ json: preview?.(to) ?? { movable: true, obstacles: [], consequences: [] } }), true;
    }
    // The reader holds STRUCTURE and WRITE_ITEMS at the two hubs, nothing at the workspace.
    if (path.endsWith('/api/v1/memberships')) {
      const scope = url.searchParams.get('scope_type');
      const at = url.searchParams.get('scope_id');
      const rows = scope === 'HUB' && at !== FINANCE.id ? [{ id: `m-${at}`, scope_type: 'HUB', scope_id: at, account_id: id(1), role: 'OWNER' }] : [];
      return route.fulfill({ json: { data: rows, page: { next_cursor: null, has_more: false } } }), true;
    }
    if (path.endsWith('/api/v1/accounts:resolve')) {
      return route.fulfill({ json: { data: [{ id: id(61), display_name: 'Tim Berg' }, { id: id(62), display_name: 'Ana Ruiz' }], page: { next_cursor: null, has_more: false } } }), true;
    }
    return false;
  };
  return { moves, extra, state, hold: () => { let release; held = new Promise((done) => { release = done; }); return () => { held = undefined; release(); }; } };
}

const contents = (page) => side(page).getByRole('tree', { name: 'Contents of Product development' });
const row = (page, name) => contents(page).locator('[role="treeitem"]', { has: page.locator('.name', { hasText: new RegExp(`^${name}$`) }) });

/** Presses on a row, travels, and hovers the target's share of its height (0 top, 1 bottom). */
async function carry(page, from, to, share, { release = true, wait = 0 } = {}) {
  const a = await from.boundingBox();
  const b = await to.boundingBox();
  await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2);
  await page.mouse.down();
  await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2 + 6, { steps: 3 });
  await page.mouse.move(b.x + b.width / 2, b.y + b.height * share, { steps: 8 });
  if (wait) await page.waitForTimeout(wait);
  if (release) await page.mouse.up();
}

/** Hovers a share of a row's height, measured afresh, until the drop line shows. */
async function expectLine(page, target, share) {
  for (let tries = 0; ; tries += 1) {
    const box = await target.boundingBox();
    await page.mouse.move(box.x + box.width / 2, box.y + box.height * share, { steps: 4 });
    try {
      await contents(page).locator('.line').waitFor({ timeout: 2_000 });
      return;
    } catch (error) {
      if (tries === 4) throw error;
    }
  }
}

test('UC-WRK-38 checks 1-5, UC-CNV-10 check 6: a page carried into a folded page, the reason on a board, Esc, Undo and Cmd/Ctrl+Z', async (t) => {
  const browser = await sharedChromium(t);
  const record = recorder();
  const { page, failures, close } = await open(browser, { roles: ROLES, path: `/hubs/${PD.id}`, modulesOn: ALL, owner: true, extra: record.extra });
  t.after(close);
  await row(page, 'Onboarding').waitFor({ timeout: 10_000 });
  // Check 1: the grip only where ordering is allowed, and a short press stays a click.
  assert.equal(await row(page, 'Onboarding').getAttribute('data-movable'), '');

  // Check 2: the middle of a folded page is *inside*; after 600 ms it opens.
  assert.equal(await row(page, 'Release notes').getAttribute('aria-expanded'), 'false');
  await carry(page, row(page, 'Onboarding'), row(page, 'Release notes'), 0.5, { release: false, wait: 900 });
  assert.equal(await row(page, 'Release notes').getAttribute('data-drop'), 'inside');
  assert.equal(await row(page, 'Release notes').getAttribute('aria-expanded'), 'true');
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/drag-inside.png`, clip: { x: 0, y: 0, width: 420, height: 900 } });
  // Check 2: the lower quarter of a row is *after*: a line at its level.
  // Measured again until the line shows: the page that just opened pushes the rows below it down.
  await expectLine(page, row(page, 'Meeting notes'), 0.9);
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/drag-line.png`, clip: { x: 0, y: 0, width: 420, height: 900 } });
  // Check 3: a board takes nothing in - no line, one sentence on the drag image.
  await row(page, 'Retro board').scrollIntoViewIfNeeded();
  const retro = await row(page, 'Retro board').boundingBox();
  await page.mouse.move(retro.x + retro.width / 2, retro.y + retro.height / 2, { steps: 4 });
  await page.locator('.ghost .why', { hasText: 'A whiteboard has no subpages' }).waitFor();
  assert.equal(await contents(page).locator('.line').count(), 0);
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/drag-refused.png`, clip: { x: 0, y: 0, width: 420, height: 900 } });
  // Check 4: Esc cancels; nothing is written.
  await page.keyboard.press('Escape');
  await page.mouse.up();
  assert.equal(record.moves.length, 0);
  await page.locator('#announcer, [aria-live]').filter({ hasText: 'Cancelled. Nothing changed.' }).first().waitFor({ state: 'attached' });

  // Check 5 and UC-CNV-10 check 6: a board dropped under a page lands there, *Undo* takes it back.
  await carry(page, row(page, 'Retro board'), row(page, 'Onboarding'), 0.5);
  await page.getByRole('button', { name: 'Undo' }).waitFor();
  assert.deepEqual(record.moves[0], { path: `/whiteboards/${id(411)}:move`, body: { parent_page_id: id(317), after_id: null } });
  await page.locator('.slot', { hasText: 'Moved. Position 1 of 1 under Onboarding.' }).waitFor();
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/drag-dropped.png`, clip: { x: 0, y: 0, width: 420, height: 900 } });
  await page.locator('main').click({ position: { x: 600, y: 400 } });
  await page.keyboard.press('ControlOrMeta+z');
  await page.locator('.slot', { hasText: 'Undone.' }).waitFor();
  assert.deepEqual(record.moves[1], { path: `/whiteboards/${id(411)}:move`, body: { parent_page_id: null, after_id: id(318) } });
  // Check 1: a press that travels less than 4 px stays a click.
  const box = await row(page, 'Meeting notes').boundingBox();
  await page.mouse.move(box.x + 60, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(box.x + 62, box.y + box.height / 2);
  await page.mouse.up();
  await page.waitForURL(`**/pages/${id(318)}`);
  assert.equal(record.moves.length, 2);
  assert.deepEqual(failures, []);
});

test('UC-WRK-38 checks 6 and 8: Alt+arrows indent a page, M offers greyed places, a move shows waiting until answered', async (t) => {
  const browser = await sharedChromium(t);
  const record = recorder();
  const { page, failures, close } = await open(browser, { roles: ROLES, path: `/hubs/${PD.id}`, modulesOn: ALL, owner: true, extra: record.extra });
  t.after(close);
  await row(page, 'Onboarding').waitFor({ timeout: 10_000 });
  // Check 8: the move stands at once with *waiting* until the server answers.
  const release = record.hold();
  await row(page, 'Onboarding').focus();
  await page.keyboard.press('Alt+ArrowRight');
  await row(page, 'Onboarding').locator('.waiting').waitFor({ state: 'attached' });
  release();
  await page.getByRole('button', { name: 'Undo' }).waitFor();
  assert.deepEqual(record.moves[0], { path: `/pages/${id(317)}:move`, body: { parent_id: id(316) } });
  await row(page, 'Onboarding').locator('.waiting').waitFor({ state: 'detached' });

  // Check 6: M opens Move to…, the board and the row itself greyed with the reason.
  await row(page, 'Release notes').focus();
  await page.keyboard.press('m');
  const picker = page.getByRole('dialog', { name: 'Move “Release notes” to…' });
  await picker.waitFor();
  const greyed = picker.getByRole('button', { name: /Retro board/ });
  assert.equal(await greyed.getAttribute('aria-disabled'), 'true');
  assert.ok((await greyed.innerText()).includes('A whiteboard has no subpages'));
  assert.ok((await picker.getByRole('button', { name: /Release 3.1/ }).innerText()).includes('Not under itself'));
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/move-picker.png` });
  await picker.getByRole('textbox').fill('hand');
  await picker.getByRole('button', { name: /Product handbook/ }).click();
  await page.waitForFunction(() => document.querySelectorAll('[role="dialog"]').length === 0);
  assert.deepEqual(record.moves[1], { path: `/pages/${id(313)}:move`, body: { parent_id: id(310), after_id: id(312) } });
  assert.deepEqual(failures, []);
});

test('UC-WRK-38 check 7, UC-WRK-37 check 6: hubs ordered in the shared order with Undo, stars and products personally', async (t) => {
  const browser = await sharedChromium(t);
  const record = recorder();
  const { page, failures, written, close } = await open(browser, { roles: ROLES, modulesOn: ALL, owner: true, extra: record.extra, stars: [{ kind: 'HUB', id: IT.id }, { kind: 'COLLECTION', id: WEB.id }] });
  t.after(close);
  const hubs = side(page).getByRole('tree', { name: 'Hubs' });
  await hubs.getByRole('treeitem', { name: /^IT operations/ }).waitFor({ timeout: 10_000 });
  await carry(page, hubs.getByRole('treeitem', { name: /^IT operations/ }), hubs.getByRole('treeitem', { name: /^Product development/ }), 0.1);
  await page.getByRole('button', { name: 'Undo' }).click();
  await page.locator('.slot', { hasText: 'Undone.' }).waitFor();
  assert.deepEqual(record.moves.map((each) => each.path), [`/containers/${IT.id}:reorder`, `/containers/${IT.id}:reorder`]);
  assert.equal(record.moves[0].body.before_container_id, PD.id);

  // Stars: Web app dragged above IT operations, written as the whole list.
  const starred = side(page).getByRole('tree', { name: 'Starred' });
  await carry(page, starred.getByRole('treeitem', { name: /^Web app/ }), starred.getByRole('treeitem', { name: /^IT operations/ }), 0.1);
  await page.getByRole('button', { name: 'Undo' }).last().waitFor();
  assert.deepEqual(written.stars.at(-1).stars.map((each) => each.kind), ['COLLECTION', 'HUB']);

  // Products: Alt+↓ on Planning writes the person's order.
  const products = side(page).getByRole('tree', { name: 'Products' });
  await products.getByRole('treeitem', { name: /^Planning/ }).focus();
  await page.keyboard.press('Alt+ArrowDown');
  await page.waitForFunction(() => document.body.innerText.includes('Position 2 of'));
  assert.deepEqual(written.preferences.at(-1).nav_products.slice(0, 2), ['KNOWLEDGE', 'PLANNING']);
  assert.deepEqual(failures, []);
});

const PREVIEW = (to) =>
  to === IT.id
    ? {
        movable: false,
        obstacles: [{ code: 'containers.name_taken', params: {} }, { code: 'entry_types.hub_bound', params: {} }],
        consequences: [
          { code: 'containers.move_loses_access', params: { count: '2', account_ids: `${id(61)},${id(62)}` } },
          { code: 'containers.move_takes_structure', params: { hub_id: IT.id } },
          { code: 'containers.move_keeps_releases', params: { count: '4', hub_id: PD.id } },
        ],
      }
    : { movable: true, obstacles: [], consequences: [{ code: 'containers.move_loses_access', params: { count: '1', account_ids: id(61) } }] };

/** A finger's long press on an element: the hold, then the lift (ADR-0088). */
async function longPress(page, locator) {
  const box = await locator.boundingBox();
  const at = { x: box.x + box.width / 3, y: box.y + box.height / 2 };
  await locator.dispatchEvent('pointerdown', { pointerType: 'touch', button: 0, clientX: at.x, clientY: at.y, isPrimary: true });
  await page.waitForTimeout(450);
  await page.evaluate((point) => window.dispatchEvent(new PointerEvent('pointerup', { pointerType: 'touch', clientX: point.x, clientY: point.y, bubbles: true })), at);
  // The lift's own click is swallowed for the hold's length; a real finger sends it at once.
  await page.waitForTimeout(400);
}

/** Walks the dialog of UC-WRK-39 checks 6-8, wherever it was opened. */
async function walkMoveDialog(page, record, isPhone) {
  const dialog = page.getByRole('dialog', { name: 'Move “Web app”' });
  await dialog.waitFor();
  // Check 6: a hub without STRUCTURE is greyed with the reason.
  const finance = dialog.getByRole('radio', { name: /^Finance/ });
  assert.equal(await finance.getAttribute('aria-disabled'), 'true');
  // The row says why beside the hub's name, and the radio is described by it.
  assert.ok((await finance.locator('xpath=ancestor::li[1]').innerText()).includes('No permission to order there'));
  const why = await finance.evaluate((radio) => (radio.getAttribute('aria-describedby') ?? '').split(' ').map((id) => document.getElementById(id)?.textContent ?? '').join(' '));
  assert.ok(why.includes('No permission to order there'), why);
  // Check 7: obstacles with their ways out, warnings in words, never a code.
  await dialog.getByRole('radio', { name: /^IT operations/ }).click();
  const checks = dialog.getByRole('list', { name: 'Before moving' });
  await checks.getByText('The name is taken in IT operations.', { exact: false }).waitFor();
  // The people are named once their names are read, a moment after the line itself.
  await checks.getByText('2 people will no longer see it: Tim Berg, Ana Ruiz.', { exact: false }).waitFor();
  const said = await checks.innerText();
  for (const words of ['Entries here use a type of Product development', '2 people will no longer see it: Tim Berg, Ana Ruiz.', 'It takes on the fields, views and rules of IT operations.', '4 entries stay in releases of Product development.']) {
    assert.ok(said.includes(words), said);
  }
  assert.ok(!/[a-z]+\.[a-z]+_[a-z_]+/.test(said), `a code shows: ${said}`);
  await checks.getByRole('button', { name: "Change the entries' types" }).waitFor();
  // Check 8: Move is enabled only while no obstacle remains; on a phone it names the destination.
  const confirm = dialog.getByRole('button', { name: /^Move/ });
  assert.equal(await confirm.getAttribute('aria-disabled'), 'true');
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/move-${isPhone ? 'phone' : 'desk'}.png` });
  // On a desktop the chosen hub folds the list into its field, *To: …*, which opens it again.
  if (!isPhone) {
    const field = dialog.getByRole('button', { name: /^To:\s*IT operations/ });
    assert.equal(await field.getAttribute('aria-expanded'), 'false');
    await field.click();
    // A press on the hub already chosen folds the list as well.
    await dialog.getByRole('radio', { name: /^IT operations/ }).click();
    assert.equal(await field.getAttribute('aria-expanded'), 'false', 'a press on the chosen hub left the list open');
    await field.click();
    // A refused press leaves the list open, and the keyboard after it only chooses.
    await finance.click({ force: true });
    assert.equal(await field.getAttribute('aria-expanded'), 'true', 'a refused press folded the list');
    await dialog.getByRole('radio', { name: /^People/ }).focus();
    await page.keyboard.press('Space');
    assert.equal(await dialog.getByRole('radio', { name: /^People/ }).isChecked(), true);
    assert.equal(await dialog.getByRole('button', { name: /^To:\s*People/ }).getAttribute('aria-expanded'), 'true', 'a keyboard choice folded the list');
  }
  await dialog.getByRole('radio', { name: /^People/ }).click();
  await checks.getByText('1 person will no longer see it: Tim Berg.').waitFor();
  assert.equal((await confirm.innerText()).trim(), isPhone ? 'Move to “People”' : 'Move');
  await page.waitForFunction(() => [...document.querySelectorAll('[role="dialog"] button, dialog button')].some((b) => /^Move/.test(b.textContent?.trim() ?? '') && b.getAttribute('aria-disabled') !== 'true'));
  await confirm.click();
  await dialog.waitFor({ state: 'hidden' });
  assert.deepEqual(record.moves.at(-1), { path: `/containers/${WEB.id}:move`, body: { target_parent_id: PEOPLE.id, before_container_id: null } });
}

test('UC-WRK-39 checks 6-8: M on a collection row opens the move with its pre-check', async (t) => {
  const browser = await sharedChromium(t);
  const record = recorder({ preview: PREVIEW });
  const { page, failures, close } = await open(browser, { roles: ROLES, path: `/hubs/${PD.id}`, modulesOn: ALL, owner: true, extra: record.extra });
  t.after(close);
  const web = side(page).getByRole('tree', { name: 'Collections of Product development' }).getByRole('treeitem', { name: /^Web app/ });
  await web.waitFor({ timeout: 10_000 });
  await web.focus();
  await page.keyboard.press('m');
  await walkMoveDialog(page, record, false);
  assert.deepEqual(failures, []);
});

const phone = (browser, path, options) =>
  open(browser, { roles: ROLES, path, modulesOn: ALL, owner: true, width: 390, height: 844, hasTouch: true, ready: (page) => page.locator('[data-phone-bar]'), ...options });

test('UC-WRK-38 check 9, UC-WRK-39 check 8: a long press opens the row\'s sheet; Move to… names the destination on its button', async (t) => {
  const browser = await sharedChromium(t);
  const record = recorder({ preview: PREVIEW });
  const { page, failures, close } = await phone(browser, `/browse/hubs/${PD.id}`, { extra: record.extra });
  t.after(close);
  const web = page.locator('[data-press-row] li[data-id]', { hasText: 'Web app' });
  await web.waitFor({ timeout: 10_000 });
  await longPress(page, web);
  const sheet = page.getByRole('dialog', { name: 'Web app' });
  await sheet.waitFor();
  const items = (await sheet.locator('li').allInnerTexts()).map((each) => each.trim());
  assert.deepEqual(items.slice(0, 3), ['Star', 'Move to…', 'Change order'], JSON.stringify(items));
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/phone-7.png` });
  await sheet.getByRole('button', { name: 'Move to…' }).click();
  await walkMoveDialog(page, record, true);
  assert.deepEqual(failures, []);
});

test('UC-WRK-38 check 9: Change order opens reorder mode - grips at the end, Done - and no row drags outside it', async (t) => {
  const browser = await sharedChromium(t);
  const record = recorder();
  const { page, failures, close } = await phone(browser, `/browse/hubs/${PD.id}`, { extra: record.extra });
  t.after(close);
  const rows = page.locator('[data-press-row] li[data-id]');
  await rows.filter({ hasText: 'Web app' }).waitFor({ timeout: 10_000 });
  assert.equal(await page.locator('.reorder').count(), 0);
  await longPress(page, rows.filter({ hasText: 'Mobile' }));
  await page.getByRole('dialog', { name: 'Mobile' }).getByRole('button', { name: 'Change order' }).click();
  await page.getByRole('button', { name: 'Done' }).waitFor();
  const grips = page.locator('[data-reordering] .reorder');
  assert.ok((await grips.count()) >= 3);
  // Only the part being ordered stands: no tools, and the contents are not taken for empty.
  assert.equal(await page.getByRole('list', { name: 'Tools of Product development' }).count(), 0);
  assert.equal(await page.getByText('Create the first page').count(), 0);
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/phone-8.png` });
  // The last collection carried by its grip above the first.
  const ordered = page.locator('[data-reordering] li[data-id]');
  const last = ordered.last();
  const lastName = (await last.innerText()).split('\n')[0];
  const grip = await last.locator('.reorder').boundingBox();
  const first = await ordered.first().boundingBox();
  await page.mouse.move(grip.x + grip.width / 2, grip.y + grip.height / 2);
  await page.mouse.down();
  await page.mouse.move(grip.x + grip.width / 2, first.y + 4, { steps: 6 });
  await page.mouse.up();
  await page.getByRole('button', { name: 'Undo' }).waitFor();
  // Within its hub a collection is ranked, never moved: a reorder, which waits offline (C-97).
  assert.match(record.moves.at(-1).path, /^\/containers\/[^/]+:reorder$/);
  assert.ok(lastName.length > 0);
  await page.getByRole('button', { name: 'Done' }).click();
  await page.locator('.reorder').first().waitFor({ state: 'detached' });
  assert.deepEqual(failures, []);
});

/**
 * The server for an offline move: the device's pushes recorded, each move answered as `answer`
 * says, and the contents read from what the pushes placed. `state.offline` cuts every request
 * off, as a dropped network would, while the app itself stays loaded and can be reloaded.
 */
function pushing(record, answer) {
  const pushes = [];
  const placed = new Map();
  const extra = async (route, request, url) => {
    if (record.state.offline) return route.abort('internetdisconnected'), true;
    const path = url.pathname.replace('/api/v1', '');
    if (path === '/sync:push' && request.method() === 'POST') {
      const sent = request.postDataJSON();
      pushes.push(sent);
      const results = sent.mutations.map((mutation) => {
        const result = answer(mutation);
        if (result.result === 'APPLIED') placed.set(mutation.entity_id, result.server_state);
        return { op_id: mutation.op_id, entity_id: mutation.entity_id, ...result };
      });
      return route.fulfill({ json: { results, cursor: 'c-e2e' } }), true;
    }
    if (path === `/hubs/${PD.id}/pages` && request.method() === 'GET' && !url.searchParams.has('templates')) {
      return route.fulfill({ json: { data: PD_PAGES.map((each) => placed.get(each.id) ?? each), page: { next_cursor: null, has_more: false } } }), true;
    }
    return record.extra(route, request, url);
  };
  return { pushes, extra };
}

const ONBOARDING = PD_PAGES.find((each) => each.title === 'Onboarding');
const trigger = (page) => page.locator('.sync .trigger');
const waitingSaid = (page, words) => page.waitForFunction((said) => document.querySelector('.sync .trigger')?.getAttribute('aria-label')?.includes(said), words, { timeout: 15_000 });

test('UC-WRK-38 check 8: offline a page\'s and a collection\'s move stand at once, wait through a reload and are sent once on return', async (t) => {
  const browser = await sharedChromium(t);
  const record = recorder();
  const server = pushing(record, (mutation) => ({
    result: 'APPLIED',
    server_state: mutation.kind === 'PAGE_MOVE' ? { ...ONBOARDING, parent_id: id(316), position: 'a316V', version: 2 } : { ...DESIGN, order_key: 'a211V', version: 2 },
  }));
  const { page, failures, close } = await open(browser, { roles: ROLES, path: `/hubs/${PD.id}`, modulesOn: ALL, owner: true, features: { offline_moves: true }, extra: server.extra });
  t.after(close);
  await row(page, 'Onboarding').waitFor({ timeout: 10_000 });
  await copyHolds(page, 'pages', ONBOARDING.id, ACCOUNT.id);
  // The snapshot is complete once its cursor is held: before, the copy is still being filled.
  await copyHolds(page, 'meta', 'position', ACCOUNT.id);
  await page.locator('.sync .trigger[data-connection="connected"]').waitFor({ timeout: 15_000 });
  await copyHolds(page, 'containers', DESIGN.id, ACCOUNT.id);
  record.state.offline = true;

  // The page indented by keys: it stands under Architecture decisions at once, marked waiting.
  await row(page, 'Onboarding').focus();
  await page.keyboard.press('Alt+ArrowRight');
  await row(page, 'Onboarding').locator('.waiting').waitFor({ state: 'attached', timeout: 10_000 });
  assert.equal(await row(page, 'Onboarding').getAttribute('aria-level'), '2');
  assert.equal(await side(page).locator('.failure').count(), 0, 'the sidebar said a move needs a connection');
  // The announcer says the new place and that it waits to be sent (clients.md §4, keyboard).
  await page.waitForFunction(() => /Moved\. Position .* Waiting to be sent\./.test(document.querySelector('.announcement')?.textContent ?? ''), null, { timeout: 10_000 });
  // Queued before the next move is made: the order made is the order sent.
  await waitingSaid(page, '1 change is waiting to be sent');
  // A collection ranked by keys within its hub: Design above Mobile.
  const design = () => side(page).getByRole('tree', { name: 'Collections of Product development' }).getByRole('treeitem', { name: /^Design/ });
  await design().focus();
  await page.keyboard.press('Alt+ArrowUp');
  await design().locator('.waiting').waitFor({ state: 'attached', timeout: 10_000 })
  await waitingSaid(page, '2 changes are waiting to be sent');
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/sync-move-offline-wait.png` });
  await trigger(page).click();
  const waiting = page.locator('.list.queued');
  await waiting.waitFor({ timeout: 10_000 });
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/sync-queue-panel-wait.png` });
  const listed = await waiting.innerText();
  assert.ok(listed.includes('Page moved') && listed.includes('Onboarding'), listed);
  assert.ok(listed.includes('Order in the sidebar changed') && listed.includes('Design'), listed);
  await page.keyboard.press('Escape');

  // A reload keeps both, drawn from the copy.
  await page.reload();
  await waitingSaid(page, '2 changes are waiting to be sent');
  await design().locator('.waiting').waitFor({ state: 'attached', timeout: 15_000 });
  assert.deepEqual(record.moves, [], 'a move left while the server was away');

  // Back online: both sent once, in the order made, and the marks go.
  record.state.offline = false;
  await page.waitForFunction(() => !document.querySelector('.sync .trigger')?.getAttribute('aria-label')?.includes('waiting to be sent'), null, { timeout: 30_000 });
  const sent = server.pushes.flatMap((push) => push.mutations).map(({ kind, entity_id: entityId, payload }) => ({ kind, entityId, payload }));
  assert.deepEqual(sent, [
    { kind: 'PAGE_MOVE', entityId: ONBOARDING.id, payload: { parent_id: id(316) } },
    { kind: 'CONTAINER_REORDER', entityId: DESIGN.id, payload: { before_container_id: MOBILE.id } },
  ]);
  assert.deepEqual(record.moves, [], 'a move was also sent directly');
  await design().locator('.waiting').waitFor({ state: 'detached', timeout: 10_000 });
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/sync-move-offline-sent.png` });
  assert.deepEqual(failures, []);
});

test('UC-WRK-38 check 8: a move refused on its return goes back where the server keeps it and says why', async (t) => {
  const browser = await sharedChromium(t);
  const record = recorder();
  const server = pushing(record, () => ({
    result: 'REJECTED', error: { code: 'validation_failed', message_code: 'pages.parent_cycle' }, server_state: ONBOARDING,
  }));
  const { page, failures, close } = await open(browser, { roles: ROLES, path: `/hubs/${PD.id}`, modulesOn: ALL, owner: true, features: { offline_moves: true }, extra: server.extra });
  t.after(close);
  await row(page, 'Onboarding').waitFor({ timeout: 10_000 });
  await copyHolds(page, 'pages', ONBOARDING.id, ACCOUNT.id);
  // The snapshot is complete once its cursor is held: before, the copy is still being filled.
  await copyHolds(page, 'meta', 'position', ACCOUNT.id);
  await page.locator('.sync .trigger[data-connection="connected"]').waitFor({ timeout: 15_000 });
  record.state.offline = true;
  // The browser offline as well: its return is what sends the queue at once.
  await page.context().setOffline(true);
  await row(page, 'Onboarding').focus();
  await page.keyboard.press('Alt+ArrowRight');
  await row(page, 'Onboarding').locator('.waiting').waitFor({ state: 'attached', timeout: 10_000 });
  await waitingSaid(page, '1 change is waiting to be sent');

  // Every sentence the announcer says, kept: a later one replaces it in the region.
  await page.evaluate(() => {
    const region = document.querySelector('.announcement');
    window.said = [];
    new MutationObserver(() => window.said.push(region.textContent)).observe(region, { childList: true, characterData: true, subtree: true });
  });
  record.state.offline = false;
  await page.context().setOffline(false);
  const why = 'A page cannot sit under itself or one of its own pages.';
  await page.waitForFunction((words) => window.said.some((each) => each.includes(words)), why, { timeout: 30_000 })
  assert.equal(server.pushes.length, 1);
  await row(page, 'Onboarding').locator('.waiting').waitFor({ state: 'detached', timeout: 10_000 });
  assert.equal(await row(page, 'Onboarding').getAttribute('aria-level'), '1', 'the row is not back where the server keeps it');
  // The scene draws no toast once refused: an *Undo* would move the row again.
  assert.equal(await page.getByRole('button', { name: 'Undo' }).count(), 0, 'the move\'s Undo outlived its refusal');
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/sync-move-offline-refused.png` });
  await trigger(page).click();
  await page.getByText('1 change not accepted').first().waitFor({ timeout: 10_000 });
  await page.locator('.list').getByText(why).first().waitFor({ timeout: 10_000 });
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/sync-queue-panel-refused.png` });

  // Said once: after a reload the refusal is still listed and not said again.
  await page.addInitScript(heard);
  await page.reload();
  await trigger(page).click();
  await page.getByText('1 change not accepted').first().waitFor({ timeout: 15_000 });
  await page.locator('.list').getByText(why).first().waitFor({ timeout: 10_000 });
  await row(page, 'Onboarding').waitFor({ timeout: 10_000 });
  assert.ok(!(await page.evaluate(() => window.heard)).some((each) => each.includes(why)), 'the refusal was said again after a reload');
  assert.deepEqual(record.moves, []);
  assert.deepEqual(failures, []);
});

/** Before the app starts: every sentence the announcement region holds, kept in `window.heard`. */
function heard() {
  window.heard = [];
  new MutationObserver(() => {
    const said = document.querySelector('.announcement')?.textContent ?? '';
    if (said && window.heard.at(-1) !== said) window.heard.push(said);
  }).observe(document, { childList: true, characterData: true, subtree: true });
}

test('UC-WRK-38 check 8: a move refused while the phone shows Today, without the tree, is said', async (t) => {
  const browser = await sharedChromium(t);
  const record = recorder();
  const server = pushing(record, () => ({
    result: 'REJECTED', error: { code: 'validation_failed', message_code: 'pages.parent_cycle' }, server_state: ONBOARDING,
  }));
  const { page, failures, close } = await open(browser, { roles: ROLES, path: `/hubs/${PD.id}`, modulesOn: ALL, owner: true, features: { offline_moves: true }, extra: server.extra });
  t.after(close);
  await row(page, 'Onboarding').waitFor({ timeout: 10_000 });
  await copyHolds(page, 'pages', ONBOARDING.id, ACCOUNT.id);
  await copyHolds(page, 'meta', 'position', ACCOUNT.id);
  await page.locator('.sync .trigger[data-connection="connected"]').waitFor({ timeout: 15_000 });
  record.state.offline = true;
  await page.context().setOffline(true);
  await row(page, 'Onboarding').focus();
  await page.keyboard.press('Alt+ArrowRight');
  await row(page, 'Onboarding').locator('.waiting').waitFor({ state: 'attached', timeout: 10_000 });
  await waitingSaid(page, '1 change is waiting to be sent');

  // The phone's width, on Today: no tree is drawn.
  await page.setViewportSize({ width: 390, height: 844 });
  await page.getByRole('navigation', { name: 'Sections' }).getByRole('link', { name: 'Today' }).click();
  await page.waitForFunction(() => !document.querySelector('[role="treeitem"]'), null, { timeout: 10_000 });
  await page.evaluate(heard);

  record.state.offline = false;
  await page.context().setOffline(false);
  const why = 'A page cannot sit under itself or one of its own pages.';
  await page.waitForFunction((words) => window.heard.some((each) => each.includes(words)), why, { timeout: 30_000 });
  assert.equal(server.pushes.length, 1);
  assert.deepEqual(record.moves, []);
  assert.deepEqual(failures, []);
});

test('UC-WRK-38 check 8: without the feature key, offline a move is not kept to send later, and the sidebar says so', async (t) => {
  const browser = await sharedChromium(t);
  const record = recorder();
  const { page, failures, close } = await open(browser, { roles: ROLES, path: `/hubs/${PD.id}`, modulesOn: ALL, owner: true, extra: record.extra });
  t.after(close);
  await row(page, 'Onboarding').waitFor({ timeout: 10_000 });
  await copyHolds(page, 'pages', ONBOARDING.id, ACCOUNT.id);
  // The snapshot is complete once its cursor is held: before, the copy is still being filled.
  await copyHolds(page, 'meta', 'position', ACCOUNT.id);
  await page.locator('.sync .trigger[data-connection="connected"]').waitFor({ timeout: 15_000 });
  record.state.offline = true;
  await page.context().setOffline(true);
  await row(page, 'Onboarding').focus();
  await page.keyboard.press('Alt+ArrowRight');
  const failure = side(page).locator('.failure', { hasText: 'Moving needs a connection' });
  await failure.waitFor({ timeout: 10_000 });
  // Under the tree of the row that was moved, as the scene draws it.
  const handle = await failure.elementHandle();
  assert.ok(await row(page, 'Onboarding').evaluate((moved, sentence) => (moved.compareDocumentPosition(sentence) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0, handle),
    'the sentence stands before the tree of the moved row');
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/sync-move-offline-old.png` });
  // It springs back: still at the top, nothing sent.
  assert.equal(await row(page, 'Onboarding').getAttribute('aria-level'), '1');
  assert.equal(record.moves.length, 0);
  record.state.offline = false;
  await page.context().setOffline(false);
  assert.deepEqual(failures, []);
});

test('UC-WRK-38: a page\'s ⋯ archives it or puts it in the trash, a board\'s only the trash, each with Undo', async (t) => {
  const browser = await sharedChromium(t);
  const record = recorder();
  const { page, failures, close } = await open(browser, { roles: ROLES, path: `/hubs/${PD.id}`, modulesOn: ALL, owner: true, extra: record.extra });
  t.after(close);
  await row(page, 'Meeting notes').waitFor({ timeout: 10_000 });
  await row(page, 'Meeting notes').hover();
  await side(page).getByRole('button', { name: 'Manage Meeting notes' }).click();
  const items = (await page.getByRole('menuitem').allInnerTexts()).map((each) => each.trim());
  assert.deepEqual(items, ['Move to…', 'Archive', 'Move to the trash']);
  await page.getByRole('menuitem', { name: 'Archive' }).click();
  await page.getByText('“Meeting notes” is archived.').first().waitFor();
  assert.deepEqual(record.moves.at(-1), { path: `/pages/${id(318)}`, method: 'PATCH', body: { archived: true } });
  await page.getByRole('button', { name: 'Undo' }).click();
  await page.waitForFunction(() => document.body.innerText.includes('Undone.'));
  assert.deepEqual(record.moves.at(-1).body, { archived: false });

  await row(page, 'Retro board').hover();
  await side(page).getByRole('button', { name: 'Manage Retro board' }).click();
  assert.deepEqual((await page.getByRole('menuitem').allInnerTexts()).map((each) => each.trim()), ['Move to…', 'Move to the trash']);
  await page.getByRole('menuitem', { name: 'Move to the trash' }).click();
  await page.getByText('“Retro board” is in the trash.').first().waitFor();
  assert.deepEqual(record.moves.at(-1), { path: `/whiteboards/${id(411)}`, method: 'DELETE', body: undefined });
  await page.getByRole('button', { name: 'Undo' }).click();
  await page.waitForFunction(() => document.body.innerText.includes('Undone.'));
  assert.equal(record.moves.at(-1).path, `/whiteboards/${id(411)}:restore`);
  assert.deepEqual(failures, []);
});

// The page or board open beside the sidebar, put in the trash from its row's ⋯, leaves for the
// hub's All contents: the screen does not stay on it, read it again and say it is not there. A
// phone has no sidebar beside an open page - its contents are a screen of their own.
for (const [kind, gone, name, toast, missing] of [
  ['pages', PD_PAGES.find((each) => each.title === 'Meeting notes'), 'page', '1 page went into the trash.', 'There is no such page.'],
  ['whiteboards', PD_BOARDS.find((each) => each.title === 'Retro board'), 'whiteboard', '“Retro board” is in the trash.', 'The whiteboard was not found.'],
]) {
  test(`1280 px: the open ${name} put in the trash from the sidebar leaves for All contents, never "not found"`, async (t) => {
    const browser = await sharedChromium(t);
    const record = recorder();
    const asked = [];
    let isGone = false;
    const extra = async (route, request, url) => {
      const path = url.pathname.replace('/api/v1', '');
      if (path.startsWith(`/${kind}/${gone.id}`) && isGone) asked.push(`${request.method()} ${path}`);
      if (path === `/${kind}/${gone.id}` && request.method() === 'GET' && isGone) {
        return route.fulfill({ status: 404, contentType: 'application/problem+json', body: JSON.stringify({ type: 'about:blank', title: 'not found', status: 404, code: 'not_found', detail_code: `${kind}.not_found` }) }), true;
      }
      if (path === `/${kind}/${gone.id}` && request.method() === 'DELETE') isGone = true;
      return record.extra(route, request, url);
    };
    const { page, failures, close } = await open(browser, { roles: ROLES, width: 1280, path: `/${kind}/${gone.id}`, modulesOn: ALL, owner: true, extra });
    t.after(close);
    const passed = [];
    page.on('framenavigated', (frame) => frame === page.mainFrame() && passed.push(new URL(frame.url()).pathname));
    await row(page, gone.title).waitFor({ timeout: 10_000 });
    await row(page, gone.title).hover();
    await side(page).getByRole('button', { name: `Manage ${gone.title}` }).click();
    await page.getByRole('menuitem', { name: 'Move to the trash' }).click();
    await page.getByText(toast).first().waitFor();
    assert.deepEqual(record.moves.at(-1), { path: `/${kind}/${gone.id}`, method: 'DELETE', body: undefined });
    await page.waitForURL(`**/hubs/${PD.id}/contents?kind=${kind}`, { timeout: 10_000 });
    await page.getByRole('heading', { name: 'All contents' }).first().waitFor({ timeout: 10_000 });
    assert.equal(await page.getByText(missing).count(), 0, `the ${name} that went was shown as not found`);
    assert.ok(!passed.slice(1).includes(`/${kind}/${gone.id}`), `the ${name} was opened again: ${passed.join(' → ')}`);
    assert.deepEqual(asked.filter((each) => each.startsWith('GET')), [], `the trashed ${name} was asked for after its delete`);
    assert.deepEqual(failures, []);
  });

  // The reader who opens another page while the trash is on its way stays there when it lands.
  test(`1280 px: the open ${name} put in the trash from the sidebar does not pull away a reader who went on meanwhile`, async (t) => {
    const browser = await sharedChromium(t);
    const record = recorder();
    const { page, failures, close } = await open(browser, { roles: ROLES, width: 1280, path: `/${kind}/${gone.id}`, modulesOn: ALL, owner: true, extra: record.extra });
    t.after(close);
    const onboarding = PD_PAGES.find((each) => each.title === 'Onboarding');
    await row(page, gone.title).waitFor({ timeout: 10_000 });
    await row(page, gone.title).hover();
    await side(page).getByRole('button', { name: `Manage ${gone.title}` }).click();
    const release = record.hold();
    const sent = page.waitForRequest((request) => request.method() === 'DELETE');
    await page.getByRole('menuitem', { name: 'Move to the trash' }).click();
    await sent;
    await row(page, 'Onboarding').click();
    await page.waitForURL(`**/pages/${onboarding.id}`, { timeout: 10_000 });
    assert.deepEqual(record.moves.at(-1), { path: `/${kind}/${gone.id}`, method: 'DELETE', body: undefined });
    release();
    await page.getByText(toast).first().waitFor();
    assert.equal(new URL(page.url()).pathname, `/pages/${onboarding.id}`, 'the finished trash pulled the reader away');
    assert.deepEqual(failures, []);
  });
}

test('UC-WRK-38 check 9: a page\'s sheet on the phone carries Archive and Move to the trash', async (t) => {
  const browser = await sharedChromium(t);
  const record = recorder();
  const { page, failures, close } = await phone(browser, `/browse/hubs/${PD.id}`, { extra: record.extra });
  t.after(close);
  const notes = page.locator('[data-press-row] li[data-id]', { hasText: 'Meeting notes' });
  await notes.waitFor({ timeout: 10_000 });
  await longPress(page, notes);
  const sheet = page.getByRole('dialog', { name: 'Meeting notes' });
  await sheet.waitFor();
  const items = (await sheet.locator('li').allInnerTexts()).map((each) => each.trim());
  assert.deepEqual(items, ['Star', 'Create beneath', 'Move to…', 'Change order', 'Archive', 'Move to the trash'], JSON.stringify(items));
  await sheet.getByRole('button', { name: 'Move to the trash' }).click();
  await page.getByText('1 page went into the trash.').first().waitFor();
  assert.deepEqual(record.moves.at(-1), { path: `/pages/${id(318)}`, method: 'DELETE', body: undefined });
  assert.deepEqual(failures, []);
});
