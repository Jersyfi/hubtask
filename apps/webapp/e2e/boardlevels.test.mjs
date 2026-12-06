// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The list, board and workflow model (build-plan §5) on screen: the state control by level on the
// list row, the card and the phone's row and sheet - L0 the mark, L1 the mark and a column chip, L2
// the mark and a status chip (UC-WRK-05 check 11, UC-WRK-04 check 1, UC-FLW-03 check 1), a board moving its cards with Workflows off (UC-FLW-06 check 5) -; at L2 the columns
// name the statuses they show, the statuses no column shows stand folded in *Ohne Spalte*; a drop
// several steps reach asks which (`CHOOSE`); a column a carried card may not enter dims with its
// reason; the done column stands folded. Columns a collection keeps without offering a board are
// named in its settings with *Remove columns*, confirmed as final (UC-WRK-05 check 13). While a new
// board level's entries are placed, the board says so and the unplaced ones stand in *Without
// column* (UC-WRK-47 check 13).

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { pressArea } from './press.mjs';
import { serve } from './serve.mjs';
import { BUCKETS, COLLECTION, ITEMS, MANIFEST, PAGE, PERMISSIONS, signedIn, stub, chooseView } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const WORKFLOW = {
  key: 'team', name: 'Team', system: false, hub_id: null, version: 1,
  published: {
    initial: 'open',
    statuses: [
      { key: 'open', name: 'Open', category: 'TODO' },
      { key: 'doing', name: 'Doing', category: 'IN_PROGRESS' },
      { key: 'review', name: 'Review', category: 'IN_PROGRESS' },
      { key: 'parked', name: 'Parked', category: 'TODO' },
      { key: 'done', name: 'Done', category: 'DONE' },
    ],
    steps: [
      { key: 'start', name: 'Start', from: ['open'], to: 'doing' },
      { key: 'ask', name: 'Ask for review', from: ['open'], to: 'review' },
      { key: 'finish', name: 'Finish', from: ['doing', 'review'], to: 'done' },
    ],
  },
};

/** The fixture's collection at a level, with every write recorded and `:drop` answered by `drop`. */
async function at(browser, level, { width = 1280, view = 'List', drop, workflowsOn = level === 'WORKFLOW', answer, types = {}, statuses = {}, columnless = [], structure } = {}) {
  const written = [];
  const tab = await signedIn(browser, width, 900);
  const columns = level === 'WORKFLOW'
    ? [{ ...BUCKETS[0], statuses: ['open'] }, { ...BUCKETS[1], statuses: ['doing', 'review'] }, { ...BUCKETS[2], statuses: ['done'] }]
    : BUCKETS.map((bucket) => ({ ...bucket, statuses: [] }));
  const entries = ITEMS.map((item, n) => ({ ...item, bucket_id: (n === 3 && level === 'WORKFLOW') || columnless.includes(item.id) ? null : BUCKETS[n % 2].id, ...(level === 'WORKFLOW' ? { status: n === 3 ? 'parked' : 'open' } : {}), ...(types[item.id] ? { entry_type: types[item.id], status: statuses[item.id] ?? 'open' } : {}) }));
  await tab.context.unroute('**/api/v1/**');
  await tab.context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^\/api\/v1/, '');
    if (request.method() !== 'GET') written.push({ method: request.method(), path, query: new URL(request.url()).search, body: request.postDataJSON() });
    const particular = answer?.(request, path);
    if (particular) return route.fulfill(particular);
    if (request.method() === 'GET' && path === `/containers/${COLLECTION.id}`) return route.fulfill({ json: { ...COLLECTION, state_mode: level, ...(structure ? { structure } : {}) } });
    if (workflowsOn && request.method() === 'GET' && path === '/meta/capabilities') {
      return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WORKFLOWS'], workspace_permissions: PERMISSIONS.OWNER } });
    }
    if (workflowsOn && /\/containers\/[^/]+\/modules$/.test(path)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WORKFLOWS'] } });
    if (request.method() === 'GET' && path === `/containers/${COLLECTION.id}/buckets`) return route.fulfill({ json: columns });
    if (request.method() === 'GET' && path === '/workflows' && level === 'WORKFLOW') {
      return route.fulfill({ json: { data: [WORKFLOW], scheme: [{ container_id: COLLECTION.id, entry_type: null, workflow: WORKFLOW.key }] } });
    }
    if (request.method() === 'DELETE' && path === `/containers/${COLLECTION.id}/buckets/${BUCKETS[2].id}` && !new URL(request.url()).searchParams.get('new_done_bucket_id')) {
      return route.fulfill({ status: 409, contentType: 'application/problem+json', json: { type: 'about:blank', title: 'conflict', status: 409, code: 'conflict', detail_code: 'buckets.done_successor_required', params: { suggested_bucket_id: BUCKETS[1].id } } });
    }
    if (request.method() === 'DELETE' && path.startsWith(`/containers/${COLLECTION.id}/buckets/`)) return route.fulfill({ status: 204, body: '' });
    if (request.method() === 'POST' && path.endsWith('/board:switch')) {
      const to = request.postDataJSON()?.to;
      return route.fulfill({ json: { dry_run: request.postDataJSON()?.dry_run ?? false, level_before: level, level_after: to, columns_created: to === 'COLUMNS' ? 2 : 0, columns_removed: to === 'NONE' ? 3 : 0, entries_placed: 4 } });
    }
    if (request.method() === 'POST' && path.endsWith('/board:workflow')) {
      return route.fulfill({ json: { dry_run: request.postDataJSON()?.dry_run ?? false, workflow: 'board_kitchen', entries: 4, statuses: BUCKETS.map((bucket, n) => ({ key: `s${n + 1}`, name: bucket.name, category: n === 0 ? 'TODO' : bucket.is_done_bucket ? 'DONE' : 'IN_PROGRESS', bucket_id: bucket.id, count: n + 1 })) } });
    }
    if (request.method() === 'POST' && path.endsWith(':drop') && drop) return route.fulfill({ json: drop(request.postDataJSON(), entries) });
    const stepped = request.method() === 'POST' && path.match(/^\/items\/([^/:]+):step$/);
    if (stepped) {
      // The entry as it now stands (`WorkItem`): the list's embedded `labels` are not part of it.
      const { labels: _, ...item } = entries.find((each) => each.id === stepped[1]);
      const to = WORKFLOW.published.steps.find((each) => each.key === request.postDataJSON()?.step)?.to ?? item.status;
      return route.fulfill({ json: { ...item, status: to, version: item.version + 1 } });
    }
    // The entries as they stand at this level: their column and, under the workflow, their status.
    const byId = new Map(entries.map((each) => [each.id, each]));
    const placed = (value) => Array.isArray(value)
      ? value.map(placed)
      : value && typeof value === 'object'
        ? Object.fromEntries(Object.entries(byId.has(value.id) ? { ...value, bucket_id: byId.get(value.id).bucket_id, status: byId.get(value.id).status, entry_type: byId.get(value.id).entry_type ?? value.entry_type } : structure && value.id === COLLECTION.id && value.type === 'COLLECTION' ? { ...value, structure } : value).map(([key, each]) => [key, placed(each)]))
        : value;
    return stub(new Proxy(route, { get: (target, name) => name === 'fulfill' ? (answer) => target.fulfill(answer?.json ? { ...answer, json: placed(answer.json) } : answer) : target[name].bind(target) }));
  });
  await tab.page.goto(`${served.origin}/collections/${COLLECTION.id}`);
  await chooseView(tab.page, view);
  return { ...tab, written, entries };
}

// UC-WRK-05 check 11 and UC-FLW-06 check 5, with the Workflows module off (it is off in this
// suite unless a level runs a workflow): the row's mark and its column chip; a column is the base
// product's write, `PATCH bucket_id`, never the module's `:drop`; the mark completes (E6).
// A list draws a state, not a board's place: an entry that stands in no column reads Open in its
// row, never the board's *No column* as if it were a status (classic's open phases, #s9).
test('chromium: L1 - a task row in no column reads Open, not No column', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context } = await at(browser, 'COLUMNS', { columnless: [ITEMS[3].id] });
  t.after(() => context.close());
  const chip = page.locator(`[data-row="${ITEMS[3].id}"] [data-state-chip]`);
  await chip.waitFor({ timeout: 15_000 });
  assert.equal((await chip.textContent())?.trim(), 'Open');
});

test('chromium: L1 - a task row shows the mark and its column chip; a column is written by PATCH with Workflows off', async (t) => {
  const browser = await sharedChromium(t);
  const { page, written, context } = await at(browser, 'COLUMNS');
  t.after(() => context.close());
  const row = page.locator(`[data-row="${ITEMS[0].id}"]`);
  const chip = row.locator('[data-state-chip]');
  await chip.waitFor({ timeout: 15_000 });
  assert.match((await chip.textContent()) ?? '', new RegExp(BUCKETS[0].name));
  const mark = row.getByRole('checkbox', { name: `Mark ${ITEMS[0].title} as done` });
  assert.equal(await mark.count(), 1, 'the mark beside the column chip');
  await chip.click();
  const choices = await page.getByRole('menuitemradio').allTextContents();
  assert.deepEqual(choices.map((each) => each.trim()), BUCKETS.map((bucket) => bucket.name));
  await page.getByRole('menuitemradio', { name: BUCKETS[2].name }).click();
  await page.waitForTimeout(300);
  const move = written.find((each) => each.method === 'PATCH' && each.path === `/items/${ITEMS[0].id}`);
  assert.equal(move?.body?.bucket_id, BUCKETS[2].id);
  assert.equal(written.filter((each) => each.path.endsWith(':drop')).length, 0, 'the column went through the module\'s :drop');
  assert.equal(written.filter((each) => each.path.endsWith(':complete')).length, 0, 'the client completed it itself');

  const completed = page.waitForResponse((response) => response.url().endsWith(`/items/${ITEMS[0].id}:complete`));
  await row.getByRole('checkbox', { name: `Mark ${ITEMS[0].title} as done` }).click();
  await completed;
  assert.equal(written.filter((each) => each.path === `/items/${ITEMS[0].id}:complete`).length, 1, 'the mark did not complete the entry');
});

// UC-WRK-45 check 5 and the design's keys (Enter/Space = the step): Space on a row's mark is
// the mark's press, as Enter is - it completes the entry and picks no row for the bulk bar.
for (const level of ['NONE', 'COLUMNS']) {
  test(`chromium: ${level === 'NONE' ? 'L0' : 'L1'} - Space on a row's mark completes it and selects nothing`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, written, context } = await at(browser, level);
    t.after(() => context.close());
    const mark = page.locator(`[data-row="${ITEMS[0].id}"]`).getByRole('checkbox', { name: `Mark ${ITEMS[0].title} as done` });
    await mark.waitFor({ timeout: 15_000 });
    await mark.focus();
    const completed = page.waitForResponse((response) => response.url().endsWith(`/items/${ITEMS[0].id}:complete`));
    await page.keyboard.press('Space');
    await completed;
    assert.equal(written.filter((each) => each.path === `/items/${ITEMS[0].id}:complete`).length, 1, 'Space did not complete the entry');
    assert.equal(await page.getByRole('checkbox', { name: `Select ${ITEMS[0].title}` }).count(), 0, 'Space picked the row for the bulk bar');
    assert.equal(await mark.evaluate((node) => node === document.activeElement), true, 'the focus left the mark');
  });
}

// The design's keys (§3.1): ↓ on either part of the state control opens its menu - on a row's mark
// and on a card's mark the chip's, Escape giving the focus back to the mark; a mark alone (L0)
// has no menu, and there ↓ walks to the next row's mark, as the list's arrows walk its titles.
test('chromium: L1 - ↓ on a row\'s or a card\'s mark opens the column menu; at L0 it walks to the next mark', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context } = await at(browser, 'COLUMNS');
  t.after(() => context.close());
  const mark = page.locator(`[data-row="${ITEMS[0].id}"]`).getByRole('checkbox', { name: `Mark ${ITEMS[0].title} as done` });
  await mark.waitFor({ timeout: 15_000 });
  await mark.focus();
  await page.keyboard.press('ArrowDown');
  const menu = page.getByRole('menu');
  await menu.waitFor({ timeout: 5_000 });
  assert.deepEqual((await menu.getByRole('menuitemradio').allTextContents()).map((each) => each.trim()), BUCKETS.map((bucket) => bucket.name));
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('role')), 'menuitemradio', 'the focus is not in the menu');
  await page.keyboard.press('Escape');
  assert.equal(await mark.evaluate((node) => node === document.activeElement), true, 'Escape did not give the focus back to the mark');

  await chooseView(page, 'Board');
  const cardMark = page.locator(`[data-card="${ITEMS[0].id}"]`).getByRole('checkbox', { name: `Mark ${ITEMS[0].title} as done` });
  await cardMark.waitFor({ timeout: 15_000 });
  await cardMark.focus();
  await page.keyboard.press('ArrowDown');
  await page.getByRole('menu').waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');

  const list = await at(browser, 'NONE');
  t.after(() => list.context.close());
  const first = list.page.locator(`[data-row="${ITEMS[0].id}"]`).getByRole('checkbox', { name: `Mark ${ITEMS[0].title} as done` });
  await first.waitFor({ timeout: 15_000 });
  await first.focus();
  await list.page.keyboard.press('ArrowDown');
  assert.equal(await list.page.getByRole('menu').count(), 0, 'a mark alone opened a menu');
  assert.equal(await list.page.evaluate(() => document.activeElement?.getAttribute('aria-label')), `Mark ${ITEMS[1].title} as done`, '↓ did not walk to the next row\'s mark');
});

// E5 and UC-WRK-05 check 11 at L2: the mark is the next step - an arrow named by it where it does
// not finish the entry -, the chip beside it lists every step.
test('chromium: L2 - the row\'s mark takes the next step towards done, an arrow where it does not finish', async (t) => {
  const browser = await sharedChromium(t);
  const { page, written, context } = await at(browser, 'WORKFLOW');
  t.after(() => context.close());
  const row = page.locator(`[data-row="${ITEMS[0].id}"]`);
  await row.locator('[data-state-chip]').waitFor({ timeout: 15_000 });
  const step = row.getByRole('button', { name: `${ITEMS[0].title}: Move on – Start` });
  assert.equal(await step.count(), 1, 'the mark is not the next step');
  const answered = page.waitForResponse((response) => response.url().endsWith(`/items/${ITEMS[0].id}:step`));
  await step.click();
  await answered;
  const taken = written.find((each) => each.path === `/items/${ITEMS[0].id}:step`);
  assert.deepEqual(taken?.body, { step: 'start' });
});

// A workflow stays in force on the server with its module off (`WorkflowGate`): the row says it
// is paused instead of pretending to be a list (UC-INS-21 check 14), offers no step, and its mark
// completes through the base product's `:complete`, which the server answers.
test('chromium: L2 with Workflows off - the chip says the workflow is paused, the mark completes', async (t) => {
  const browser = await sharedChromium(t);
  const { page, written, context } = await at(browser, 'WORKFLOW', { workflowsOn: false });
  t.after(() => context.close());
  const row = page.locator(`[data-row="${ITEMS[0].id}"]`);
  const chip = row.locator('[data-state-chip]');
  await chip.waitFor({ timeout: 15_000 });
  assert.match((await chip.textContent()) ?? '', /Workflow paused/);
  assert.equal(await chip.getByRole('button').count(), 0, 'a paused chip offers a menu');
  const completed = page.waitForResponse((response) => response.url().endsWith(`/items/${ITEMS[0].id}:complete`));
  await row.getByRole('checkbox', { name: `Mark ${ITEMS[0].title} as done` }).click();
  await completed;
  assert.equal(written.filter((each) => each.path === `/items/${ITEMS[0].id}:complete`).length, 1);
  assert.equal(written.filter((each) => each.path.endsWith(':step') || each.path.endsWith(':drop')).length, 0, 'a module door was asked');
});

// The approved design: under a paused workflow a completed entry has no step back - its mark on the
// row and on the card is drawn, not pressable (its edge broken), with the reason, and sends nothing.
test('chromium: L2 with Workflows off - a completed entry\'s mark on the row and the card has no step back', async (t) => {
  const browser = await sharedChromium(t);
  const { page, written, context } = await at(browser, 'WORKFLOW', { workflowsOn: false });
  t.after(() => context.close());
  const done = ITEMS[4];
  for (const view of ['List', 'Board']) {
    if (view === 'Board') {
      // The done column stands folded; the person opens it to see the completed card.
      await chooseView(page, 'Board');
      await page.locator(`[data-column-zone="${BUCKETS[2].id}"]`).getByRole('button', { expanded: false }).first().click();
    }
    const place = view === 'List' ? page.locator(`[data-row="${done.id}"]`) : page.locator(`[data-card="${done.id}"]`);
    const mark = place.getByRole('checkbox', { name: `Mark ${done.title} as not done` });
    await mark.waitFor({ timeout: 15_000 });
    assert.equal(await mark.getAttribute('aria-checked'), 'true', `${view}: the mark is not ticked`);
    assert.equal(await mark.getAttribute('aria-disabled'), 'true', `${view}: the mark reopens under a paused workflow`);
    const reason = await mark.evaluate((node) => (node.getAttribute('aria-describedby') ?? '').split(' ').map((id) => document.getElementById(id)?.textContent ?? '').join(' '));
    assert.match(reason, /No step leads back while the workflow is paused/, `${view}: the mark does not say why`);
    assert.equal(await mark.evaluate((node) => getComputedStyle(node).borderTopStyle), 'dashed', `${view}: the edge is not broken`);
    await mark.click({ force: true });
  }
  // Back to the list, which the person sees drawn: a reopen the presses sent has left by then.
  await chooseView(page, 'List');
  await page.locator(`[data-row="${done.id}"]`).waitFor({ timeout: 15_000 });
  assert.equal(written.filter((each) => each.path.endsWith(':reopen')).length, 0, 'a press reopened the entry');
});

// A thumb's target (user-experience.md §7): on a phone the status chip, drawn small, takes a press
// across layout.target (44 px) each way.
test('chromium: L2 - at 375 px the status chip of a row takes a 44 px press', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context } = await at(browser, 'WORKFLOW', { width: 375 });
  t.after(() => context.close());
  const chip = page.locator(`[data-row="${ITEMS[0].id}"] [data-state-chip]`);
  await chip.waitFor({ timeout: 15_000 });
  const area = await pressArea(chip);
  assert.ok(area.width >= 44 && area.height >= 44, `the status chip takes ${JSON.stringify(area)}`);
});

// UC-WRK-05 check 11 on the card and on the phone: a board card's foot holds the mark and its
// chip; a phone row holds mark, chip and title on one line, as the approved design draws it, and
// the chip opens the phone's sheet with the choices.
for (const level of ['COLUMNS', 'WORKFLOW']) {
  const tier = level === 'COLUMNS' ? 'L1' : 'L2';
  const markName = level === 'COLUMNS' ? `Mark ${ITEMS[0].title} as done` : `${ITEMS[0].title}: Move on – Start`;
  const markRole = level === 'COLUMNS' ? 'checkbox' : 'button';
  test(`chromium: ${tier} - a board card carries the mark before its chip`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, context } = await at(browser, level, { view: 'Board' });
    t.after(() => context.close());
    const card = page.locator(`[data-card="${ITEMS[0].id}"]`);
    const mark = card.getByRole(markRole, { name: markName });
    await mark.waitFor({ timeout: 15_000 });
    const chip = card.locator('[data-state-chip]');
    const [m, c] = await Promise.all([mark.boundingBox(), chip.boundingBox()]);
    assert.ok(c.x > m.x + m.width - 1 && c.x - (m.x + m.width) <= 12, `the chip does not follow the mark: ${JSON.stringify({ m, c })}`);
    assert.ok(Math.abs((m.y + m.height / 2) - (c.y + c.height / 2)) < 3, 'mark and chip are not on one line');
    // The chip is the mark's height, so the two read as one control (the approved design).
    assert.ok(Math.abs(c.height - m.height) < 1, `the chip is ${c.height} px beside a ${m.height} px mark`);
  });

  // #s6 and #s9 at 390: the title takes the row's width beside the mark, the chip
  // stands under it on the meta line beside the key (UC-WRK-45 check 9).
  test(`chromium: ${tier} - at 390 px a row holds mark and title on one line, the chip under the title; the chip opens the sheet`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, context } = await at(browser, level, { width: 390 });
    t.after(() => context.close());
    const row = page.locator(`[data-row="${ITEMS[0].id}"]`);
    const mark = row.getByRole(markRole, { name: markName });
    await mark.waitFor({ timeout: 15_000 });
    const chip = row.locator('[data-state-chip]');
    const title = row.getByRole('link', { name: ITEMS[0].title });
    const [m, c, ti] = await Promise.all([mark.boundingBox(), chip.boundingBox(), title.boundingBox()]);
    assert.ok(ti.x > m.x + m.width - 1 && ti.x - (m.x + m.width) <= 16, `the title does not follow the mark: ${JSON.stringify({ m, ti })}`);
    assert.equal(await row.locator('.phone-meta [data-state-chip]').count(), 1, 'the chip is not on the meta line');
    assert.ok(c.y >= ti.y + ti.height - 1, `the chip is not under the title: ${JSON.stringify({ c, ti })}`);
    await chip.click();
    const sheet = page.getByRole('dialog');
    await sheet.waitFor({ timeout: 5_000 });
    const choices = (await sheet.getByRole(level === 'COLUMNS' ? 'menuitemradio' : 'menuitem').allTextContents()).map((each) => each.trim());
    assert.deepEqual(choices, level === 'COLUMNS' ? BUCKETS.map((bucket) => bucket.name) : ['Start', 'Ask for review'], 'the sheet does not hold the choices');
  });
}

// UC-WRK-31 check 5: under a workflow each column names its statuses, the rest fold into Ohne Spalte.
test('chromium: L2 - the status chip lists the steps; the board names its statuses and folds Ohne Spalte', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context } = await at(browser, 'WORKFLOW');
  t.after(() => context.close());
  const chip = page.locator(`[data-row="${ITEMS[0].id}"] [data-state-chip]`);
  await chip.waitFor({ timeout: 15_000 });
  assert.match((await chip.textContent()) ?? '', /Open/);
  await chip.click();
  assert.deepEqual((await page.getByRole('menuitem').allTextContents()).map((each) => each.trim()), ['Start', 'Ask for review']);
  await page.keyboard.press('Escape');

  await chooseView(page, 'Board');
  const doing = page.locator(`[data-column-zone="${BUCKETS[1].id}"]`);
  await doing.waitFor({ timeout: 15_000 });
  assert.equal((await doing.locator('.statuses').textContent())?.trim(), 'Doing · Review');
  assert.equal((await page.locator(`[data-column-zone="${BUCKETS[0].id}"] .statuses`).textContent())?.trim(), 'Open', 'a column names a status called otherwise');
  assert.equal(await page.locator(`[data-column-zone="${BUCKETS[2].id}"] .statuses`).count(), 0, 'a column repeats the name of its one status');
  const unmapped = page.locator('[data-column-zone="none"]');
  assert.equal(await unmapped.locator('[data-folded]').count(), 1, 'Ohne Spalte is not folded');
  assert.match((await unmapped.textContent()) ?? '', /Without column/);
  const zones = await page.locator('[data-column-zone]').evaluateAll((all) => all.map((each) => each.getAttribute('data-column-zone')));
  assert.equal(zones.at(-1), 'none', 'Ohne Spalte stands after the columns');
  assert.equal(await page.locator(`[data-column-zone="${BUCKETS[2].id}"] [data-folded]`).count(), 1, 'the done column is not folded');
});

for (const width of [1280, 820]) {
  test(`chromium: L2 - folded Ohne Spalte keeps its width beside the column before it at ${width}`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, context } = await at(browser, 'WORKFLOW', { width, view: 'Board' });
    t.after(() => context.close());
    const unmapped = page.locator('[data-column-zone="none"]');
    await unmapped.locator('[data-folded]').waitFor({ timeout: 15_000 });
    // Unfolding the done column widens the board past the screen, where a zone used to shrink.
    await page.locator(`[data-column-zone="${BUCKETS[2].id}"] .unfold`).click();
    const zone = await unmapped.boundingBox();
    const column = await unmapped.locator('[data-folded]').boundingBox();
    const before = await page.locator(`[data-column-zone="${BUCKETS[2].id}"]`).boundingBox();
    assert.ok(zone && column && before, 'a column is not drawn');
    assert.ok(zone.width >= column.width - 0.5, `the zone (${zone.width}) is narrower than its folded column (${column.width})`);
    assert.ok(before.x + before.width <= column.x + 0.5, `the column before ends at ${before.x + before.width}, Ohne Spalte starts at ${column.x}`);
    assert.equal(await unmapped.getByRole('button', { name: /Entry in/ }).count(), 0, 'a folded column shows its add button');
  });
}

// UC-WRK-05 check 11, UC-FLW-03 check 1: a collection mixing the board level's entries with entries
// of another level (a project's phases beside its RAID log). Each list chip reads what the entry's
// head reads, and its menu offers that type's own steps: a risk runs the risks' workflow, an issue
// the server's levels do not list runs its own, and a RAID item without one is a list - never the
// tasks' columns, nor the steps of the first workflow the collection runs.
const PHASES = {
  key: 'phases', name: 'Phases', system: false, hub_id: null, version: 1,
  published: {
    initial: 'planned',
    statuses: [
      { key: 'planned', name: 'Planned', category: 'TODO' },
      { key: 'working', name: 'Working', category: 'IN_PROGRESS' },
      { key: 'accepted', name: 'Accepted', category: 'DONE' },
    ],
    steps: [{ key: 'begin', name: 'Begin', from: ['planned'], to: 'working' }, { key: 'accept', name: 'Accept', from: ['working'], to: 'accepted' }],
  },
};
const RISKS = {
  key: 'risks', name: 'Risks', system: false, hub_id: null, version: 1,
  published: {
    initial: 'identified',
    statuses: [
      { key: 'identified', name: 'Identified', category: 'TODO' },
      { key: 'mitigating', name: 'Mitigating', category: 'IN_PROGRESS' },
      { key: 'closed', name: 'Closed', category: 'DONE' },
    ],
    steps: [{ key: 'mitigate', name: 'Mitigate', from: ['identified'], to: 'mitigating' }, { key: 'close', name: 'Close', from: [], to: 'closed' }],
  },
};

// An entry whose type the server leaves out of `state_modes` - archived, or no level offers it any
// more - and that stands on the board level keeps the collection's columns, as its head reads it,
// although a workflow is mapped to its type (`archived`).
for (const { level, modes, types, statuses, archived = [] } of [
  { level: 'COLUMNS', modes: { task: 'COLUMNS', risk: 'WORKFLOW', raid_item: 'NONE' }, types: { [ITEMS[1].id]: 'risk', [ITEMS[2].id]: 'issue', [ITEMS[3].id]: 'raid_item' }, statuses: {}, archived: ['issue'] },
  { level: 'WORKFLOW', modes: { task: 'WORKFLOW', deliverable: 'WORKFLOW', risk: 'WORKFLOW' }, types: { [ITEMS[0].id]: 'deliverable', [ITEMS[1].id]: 'risk' }, statuses: { [ITEMS[0].id]: 'planned' } },
]) {
  test(`chromium: ${level === 'COLUMNS' ? 'L1' : 'L2'} with entries of another level - each list chip reads the entry's head and offers its type's steps`, async (t) => {
    const browser = await sharedChromium(t);
    const flows = { deliverable: PHASES, risk: RISKS, issue: RISKS };
    const flowOf = (id) => (archived.includes(types[id]) ? undefined : flows[types[id] ?? 'task']);
    const statusOf = (id) => statuses[id] ?? (flowOf(id) ? 'identified' : null);
    const answer = (request, path) => {
      if (request.method() !== 'GET') return undefined;
      if (path === `/containers/${COLLECTION.id}`) return { json: { ...COLLECTION, state_mode: level, state_modes: modes } };
      if (path === '/workflows') {
        return { json: { data: [PHASES, RISKS], scheme: Object.entries(flows).map(([type, flow]) => ({ container_id: COLLECTION.id, entry_type: type, workflow: flow.key })) } };
      }
      const steps = path.match(/^\/items\/([^/]+)\/steps$/);
      if (!steps) return undefined;
      const flow = flowOf(steps[1]);
      if (flow) {
        const from = statusOf(steps[1]);
        const out = flow.published.steps.filter((step) => step.from.length === 0 || step.from.includes(from));
        return { json: { state_mode: 'WORKFLOW', workflow: flow.key, status: from, steps: out.map((step) => ({ ...step, asks: [], allowed: true })), blocked: [], done_route: [], picture: flow.published, by_default: false, may_design: false } };
      }
      if (types[steps[1]] === 'raid_item') return { json: { state_mode: 'NONE', workflow: null, status: null, steps: [], blocked: [], done_route: [], by_default: true, may_design: false } };
      return { json: { state_mode: 'COLUMNS', columns: BUCKETS.map((each) => ({ id: each.id, name: each.name, completes: each.is_done_bucket })), column_id: BUCKETS[0].id, workflow: null, status: null, steps: [], blocked: [], done_route: [], by_default: true, may_design: false } };
    };
    const offLevel = Object.keys(types).filter((id) => types[id] !== 'deliverable' && !archived.includes(types[id]));
    const placedStatuses = Object.fromEntries(Object.keys(types).map((id) => [id, statusOf(id)]));
    const { page, context, entries } = await at(browser, level, { workflowsOn: true, answer, types, statuses: placedStatuses, columnless: offLevel });
    t.after(() => context.close());
    for (const item of level === 'COLUMNS' ? ITEMS.slice(0, 4) : ITEMS.filter((each) => types[each.id])) {
      const chip = page.locator(`[data-row="${item.id}"] [data-state-chip]`);
      await page.locator(`[data-row="${item.id}"]`).waitFor({ timeout: 15_000 });
      if (types[item.id] === 'raid_item') {
        assert.equal(await chip.count(), 0, 'a RAID item without a workflow draws a chip');
        continue;
      }
      await chip.waitFor({ timeout: 15_000 });
      const listed = (await chip.textContent())?.trim();
      const flow = flowOf(item.id);
      if (archived.includes(types[item.id])) assert.equal(listed, BUCKETS.find((each) => each.id === entries.find((entry) => entry.id === item.id)?.bucket_id)?.name, `${types[item.id]}: an archived type on the board level reads ${listed}, not its column`);
      if (flow) {
        assert.equal(listed, flow.published.statuses.find((each) => each.key === statusOf(item.id))?.name, `${types[item.id]}: the chip reads ${listed}`);
        await chip.click();
        const offered = (await page.getByRole('menuitem').allTextContents()).map((each) => each.trim());
        const own = flow.published.steps.filter((step) => step.from.length === 0 || step.from.includes(statusOf(item.id))).map((step) => step.name);
        assert.deepEqual(offered, own, `${types[item.id]}: the chip offers another type's steps`);
        await page.keyboard.press('Escape');
      }
      const head = await context.newPage();
      await head.goto(`${served.origin}/items/${item.id}`);
      const status = head.locator('[data-tour="entry"] [data-steps]');
      await status.waitFor({ timeout: 15_000 });
      const name = await status.getByRole('button', { name: /^Status: / }).first().getAttribute('aria-label') ?? (await status.getByRole('button', { name: /^Status: / }).first().textContent());
      assert.ok(name?.includes(`Status: ${listed}.`), `${types[item.id] ?? 'task'}: the list reads ${listed}, the head ${name}`);
      await head.close();
    }
  });
}

// A RAID log made under a hub whose phases run a workflow, then given a ladder of the log level
// alone and the list's views (the showcase's *Risiken & Offene Punkte*): no board, none of the
// hub's phase views beside the one of its own level, the head naming the workflows of its own
// types only, and each chip the entry's status. Every view of its bar opens.
test('chromium: L2 - a RAID log of the log level alone offers its list, not the phases\' board, views or workflow', async (t) => {
  const browser = await sharedChromium(t);
  const structure = {
    preset: 'LIST',
    settings: {
      levels: [], fields: {}, counts: { figure: 'OPEN', field_key: null }, completion: 'MANUAL', capture: [], celebration: 'ALL', automation: [],
      ladder: [{ key: 'log_entry', shape: 'TASK', name: 'RAID entry', children: [], standalone: true, nests: 0, board: true, entry_types: ['raid_item', 'risk', 'issue'] }],
      views: { offered: ['LIST_EXPANDED', 'LIST_COLLAPSED'], default: 'LIST_EXPANDED' },
    },
    sources: { levels: 'COLLECTION', views: 'COLLECTION' }, locks: {}, counts_clipped: null,
  };
  const level = (value) => ({ field: 'level', op: 'EQ', value });
  const view = (n, name, layout, filter) => ({
    id: `01a0e2e0-0000-7000-8000-0000000009${n}0`, key: '', scope_type: 'HUB', scope_id: COLLECTION.parent_id, owner_id: COLLECTION.id, name, layout,
    query: { scope_container_id: COLLECTION.parent_id, filter }, grouping: {}, visible_fields: [], sharing: 'SCOPE', queue: false, queue_position: null, version: 1,
  });
  const views = [
    view(1, 'Phase plan', 'TIMELINE', level('task')),
    view(2, 'By phase', 'LIST_COLLAPSED', level('work_package')),
    view(3, 'Tree with numbers', 'LIST_COLLAPSED', { op: 'NOT', nodes: [level('log_entry')] }),
    view(4, 'Open risks', 'LIST_EXPANDED', { op: 'AND', nodes: [level('log_entry'), { field: 'entry_type', op: 'EQ', value: 'risk' }] }),
  ];
  const types = { [ITEMS[0].id]: 'risk', [ITEMS[1].id]: 'risk', [ITEMS[2].id]: 'issue' };
  const statuses = { [ITEMS[0].id]: 'mitigating', [ITEMS[1].id]: 'identified', [ITEMS[2].id]: 'identified' };
  const answer = (request, path) => {
    if (request.method() !== 'GET') return undefined;
    // The head's figure carries the workflow line: the hub's collections read with what they count.
    const raid = { ...COLLECTION, structure, figure: { kind: 'OPEN', today: new Date().toISOString().slice(0, 10), open: 3 } };
    if (path === '/containers' && new URL(request.url()).searchParams.get('parent_id') === COLLECTION.parent_id) return { json: { ...PAGE, data: [raid] } };
    if (path === `/containers/${COLLECTION.id}`) return { json: { ...raid, state_mode: 'WORKFLOW', state_modes: { raid_item: 'NONE', risk: 'WORKFLOW', issue: 'WORKFLOW' } } };
    if (path === `/containers/${COLLECTION.id}/buckets`) return { json: [] };
    if (path === '/views') return { json: views };
    if (path === '/workflows') {
      return { json: { data: [PHASES, RISKS], scheme: [
        { container_id: COLLECTION.parent_id, entry_type: 'deliverable', workflow: PHASES.key },
        { container_id: COLLECTION.parent_id, entry_type: 'risk', workflow: RISKS.key },
        { container_id: COLLECTION.parent_id, entry_type: 'issue', workflow: RISKS.key },
      ] } };
    }
    return undefined;
  };
  const { page, context, failures } = await at(browser, 'WORKFLOW', { workflowsOn: true, answer, structure, types, statuses, columnless: ITEMS.map((each) => each.id) });
  t.after(() => context.close());

  const bar = page.locator('[data-tour="layouts"]').getByRole('link');
  await page.locator('[data-tour="layouts"]').getByRole('link', { name: 'Open risks', exact: true }).waitFor({ timeout: 15_000 });
  const names = (await bar.allTextContents()).map((each) => each.trim());
  assert.equal(names.includes('Board'), false, `a board the RAID log does not offer: ${names.join(', ')}`);
  for (const phases of ['Phase plan', 'By phase', 'Tree with numbers']) assert.equal(names.includes(phases), false, `${phases} shows no entry of the log level: ${names.join(', ')}`);
  assert.equal(new Set(names).size, names.length, `a name twice in the bar: ${names.join(', ')}`);
  assert.equal(await page.locator('[data-collection-workflows]').getAttribute('data-collection-workflows'), RISKS.key, 'the head names a workflow of the hub\'s phases');
  // The views menu, as the palette lists it, opens the views the bar shows and no other.
  await page.keyboard.press('Control+k');
  await page.getByRole('combobox', { name: 'Search everything' }).fill('Show');
  const offered = page.locator('#search-menu').getByRole('option');
  await offered.filter({ hasText: 'Show Open risks' }).first().waitFor({ timeout: 15_000 });
  const rows = (await offered.allTextContents()).join(' | ');
  for (const phases of ['Phase plan', 'By phase', 'Tree with numbers']) assert.equal(rows.includes(`Show ${phases}`), false, `the views menu opens ${phases}: ${rows}`);
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  for (const item of ITEMS.slice(0, 3)) {
    const chip = page.locator(`[data-row="${item.id}"] [data-state-chip]`);
    await chip.waitFor({ timeout: 15_000 });
    assert.equal((await chip.textContent())?.trim(), RISKS.published.statuses.find((each) => each.key === statuses[item.id])?.name);
  }
  // Every view of the bar opens, and its address is the one it names.
  for (const name of names) {
    const link = page.locator('[data-tour="layouts"]').getByRole('link', { name, exact: true });
    const href = await link.getAttribute('href');
    await link.click();
    await page.waitForURL((url) => `${url.pathname}${url.search}` === href, { timeout: 15_000 });
  }
  assert.deepEqual(failures, []);
});

// A log under a hub whose phases run a workflow, whose board level's own type runs none: its board,
// opened by its address, names the statuses of its ladder's types and never the phases', as its
// head names their workflows only.
test('chromium: L2 - a log\'s board by its address shows no status of the hub\'s phases', async (t) => {
  const browser = await sharedChromium(t);
  const rung = (key, board, entryTypes) => ({ key, shape: 'TASK', name: key, children: [], standalone: true, nests: 0, board, entry_types: entryTypes });
  const structure = {
    preset: 'LIST',
    settings: {
      levels: [], fields: {}, counts: { figure: 'OPEN', field_key: null }, completion: 'MANUAL', capture: [], celebration: 'ALL', automation: [],
      ladder: [rung('log_entry', true, ['raid_item']), rung('risk_entry', false, ['risk', 'issue'])],
      views: { offered: ['LIST_EXPANDED', 'LIST_COLLAPSED', 'KANBAN'], default: 'LIST_EXPANDED' },
    },
    sources: { levels: 'COLLECTION', views: 'COLLECTION' }, locks: {}, counts_clipped: null,
  };
  const types = { [ITEMS[0].id]: 'risk', [ITEMS[1].id]: 'issue' };
  const statuses = { [ITEMS[0].id]: 'identified', [ITEMS[1].id]: 'identified' };
  const answer = (request, path) => {
    if (request.method() !== 'GET') return undefined;
    const log = { ...COLLECTION, structure };
    if (path === '/containers' && new URL(request.url()).searchParams.get('parent_id') === COLLECTION.parent_id) return { json: { ...PAGE, data: [log] } };
    if (path === `/containers/${COLLECTION.id}`) return { json: { ...log, state_mode: 'WORKFLOW', state_modes: { raid_item: 'NONE', risk: 'WORKFLOW', issue: 'WORKFLOW' } } };
    if (path === `/containers/${COLLECTION.id}/buckets`) return { json: [{ ...BUCKETS[0], statuses: ['identified'] }, { ...BUCKETS[2], statuses: ['closed'] }] };
    if (path === '/workflows') {
      return { json: { data: [PHASES, RISKS], scheme: [
        { container_id: COLLECTION.parent_id, entry_type: 'deliverable', workflow: PHASES.key },
        { container_id: COLLECTION.parent_id, entry_type: 'risk', workflow: RISKS.key },
        { container_id: COLLECTION.parent_id, entry_type: 'issue', workflow: RISKS.key },
      ] } };
    }
    return undefined;
  };
  const { page, context, failures } = await at(browser, 'WORKFLOW', { workflowsOn: true, answer, structure, types, statuses });
  t.after(() => context.close());
  await page.goto(`${page.url().split('?')[0]}?layout=board`);
  const unmapped = page.locator('[data-column-zone="none"]');
  await unmapped.locator('.unfold').click({ timeout: 15_000 });
  await unmapped.locator('.statuses').waitFor({ timeout: 15_000 });
  const board = (await page.locator('[data-column-zone]').allTextContents()).join(' ');
  for (const phase of PHASES.published.statuses) assert.equal(board.includes(phase.name), false, `the board shows the phases' status ${phase.name}: ${board}`);
  assert.equal((await unmapped.locator('.statuses').textContent())?.trim(), 'Mitigating', 'the risks\' status no column shows stands in Without column');
  assert.deepEqual(failures, []);
});

// A board whose tasks keep columns, carrying a card whose type runs its own workflow: the columns
// it may not enter are read from its own steps, as its drop is written by them (`:drop`).
test('chromium: L1 - a carried card whose type runs a workflow dims the column no step of it reaches', async (t) => {
  const browser = await sharedChromium(t);
  const columns = [{ ...BUCKETS[0], statuses: ['open'] }, { ...BUCKETS[1], statuses: ['doing', 'review'] }, { ...BUCKETS[2], statuses: ['done'] }];
  const answer = (request, path) => {
    if (request.method() !== 'GET') return undefined;
    if (path === `/containers/${COLLECTION.id}`) return { json: { ...COLLECTION, state_mode: 'COLUMNS', state_modes: { story: 'WORKFLOW' } } };
    if (path === `/containers/${COLLECTION.id}/buckets`) return { json: columns };
    if (path === '/workflows') return { json: { data: [WORKFLOW], scheme: [{ container_id: COLLECTION.id, entry_type: 'story', workflow: WORKFLOW.key }] } };
    if (path === `/items/${ITEMS[0].id}/steps`) return { json: { state_mode: 'WORKFLOW', workflow: WORKFLOW.key, status: 'open', steps: [], blocked: [] } };
    return undefined;
  };
  const { page, written, context } = await at(browser, 'COLUMNS', { view: 'Board', workflowsOn: true, answer, types: { [ITEMS[0].id]: 'story' } });
  t.after(() => context.close());
  const card = page.locator(`[data-card="${ITEMS[0].id}"]`);
  await card.waitFor({ timeout: 15_000 });
  const steps = page.waitForRequest((request) => new URL(request.url()).pathname.endsWith(`/items/${ITEMS[0].id}/steps`), { timeout: 10_000 });
  const from = await card.boundingBox();
  const to = await page.locator(`[data-column-zone="${BUCKETS[1].id}"]`).boundingBox();
  await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2);
  await page.mouse.down();
  for (let step = 1; step <= 12; step += 1) await page.mouse.move(from.x + from.width / 2 + ((to.x + to.width / 2 - from.x - from.width / 2) * step) / 12, from.y + from.height / 2);
  await steps.catch(() => assert.fail('the carried card\'s steps were not read'));
  const refused = page.locator(`[data-column-zone="${BUCKETS[1].id}"] [data-refused]`);
  await refused.filter({ hasText: 'No step of the workflow leads into this column.' }).waitFor({ timeout: 5_000 })
    .catch(() => assert.fail('the column no step reaches is not dimmed'));
  await page.mouse.up();
  // The drop is answered on screen before anything is counted: a write leaves after the release,
  // and a count taken at once passes while one is still on its way.
  await page.getByRole('alert').filter({ hasText: 'No step of the workflow leads into this column.' }).waitFor({ timeout: 5_000 })
    .catch(() => assert.fail('the drop onto the dimmed column does not say why it was refused'));
  assert.equal(written.filter((each) => each.path.endsWith(':drop') || each.method === 'PATCH').length, 0, `a refused column was written: ${JSON.stringify(written)}`);
});

/**
 * How a column is marked while a card is carried over it: whether its column draws the accent ring
 * inside its edge, and whether the zone draws an outline of its own (the dashed one with a gap).
 */
const dropMark = (zone) => zone.evaluate((element) => {
  const probe = document.createElement('i');
  probe.style.color = 'var(--accent-primary)';
  document.body.append(probe);
  const accent = getComputedStyle(probe).color;
  probe.remove();
  const shadow = getComputedStyle(element.querySelector('.column')).boxShadow;
  return { accentRing: shadow.includes(accent) && shadow.includes('inset'), outline: getComputedStyle(element).outlineStyle };
});

// The other columns a carried card may not enter: *Ohne Spalte* on a board whose tasks keep
// columns, and a column that shows no status under a workflow. Each dims while carried and draws
// no drop ring, and a drop there says why and writes nothing. The column the card would enter draws
// the accent ring inside its edge, with no gap.
for (const { level, reason, into, columns, columnless } of [
  { level: 'COLUMNS', reason: 'Choose a column.', into: 'none', columnless: [ITEMS[3].id] },
  { level: 'WORKFLOW', reason: 'This column shows no status yet.', into: BUCKETS[1].id, columns: [{ ...BUCKETS[0], statuses: ['open'] }, { ...BUCKETS[1], statuses: [] }, { ...BUCKETS[2], statuses: ['done'] }] },
]) {
  test(`chromium: ${level === 'COLUMNS' ? 'L1' : 'L2'} - a card dropped where it may not stand says so and writes nothing: ${reason}`, async (t) => {
    const browser = await sharedChromium(t);
    const answer = (request, path) => (columns && request.method() === 'GET' && path === `/containers/${COLLECTION.id}/buckets` ? { json: columns } : undefined);
    const { page, written, context } = await at(browser, level, { view: 'Board', answer, columnless });
    t.after(() => context.close());
    const card = page.locator(`[data-card="${ITEMS[0].id}"]`);
    await card.waitFor({ timeout: 15_000 });
    const from = await card.boundingBox();
    const start = { x: from.x + from.width / 2, y: from.y + from.height / 2 };
    await page.mouse.move(start.x, start.y);
    await page.mouse.down();
    await page.mouse.move(start.x + 20, start.y);
    const zone = page.locator(`[data-column-zone="${into}"]`);
    // A folded column opens once a card is carried, so the target is measured after the lift.
    const refused = zone.locator('[data-refused]').filter({ hasText: reason });
    await refused.waitFor({ timeout: 5_000 }).catch(() => assert.fail('the column the card may not enter is not dimmed'));
    if (level === 'COLUMNS') {
      const open = page.locator(`[data-column-zone="${BUCKETS[1].id}"]`);
      const over = await open.boundingBox();
      for (let step = 1; step <= 6; step += 1) await page.mouse.move(start.x + 20 + ((over.x + over.width / 2 - start.x - 20) * step) / 6, start.y);
      await open.and(page.locator('[data-target]')).waitFor({ timeout: 5_000 }).catch(() => assert.fail('the column under the card is not the target'));
      assert.deepEqual(await dropMark(open), { accentRing: true, outline: 'none' }, 'the target column draws the accent ring inside its edge, no outline with a gap');
      // Forced colours paint no shadow: the ring is an outline there, inside the column's edge.
      await page.emulateMedia({ forcedColors: 'active' });
      const forced = await open.locator('.column').evaluate((element) => {
        const style = getComputedStyle(element);
        return { style: style.outlineStyle, painted: style.outlineColor !== 'rgba(0, 0, 0, 0)', inside: parseFloat(style.outlineOffset) < 0 };
      });
      assert.deepEqual(forced, { style: 'solid', painted: true, inside: true }, 'in forced colours the target column draws its ring as an outline inside its edge');
      await page.emulateMedia({ forcedColors: 'none' });
    }
    await zone.scrollIntoViewIfNeeded();
    const to = await zone.boundingBox();
    for (let step = 1; step <= 12; step += 1) await page.mouse.move(start.x + 20 + ((to.x + to.width / 2 - start.x - 20) * step) / 12, start.y);
    assert.deepEqual(await dropMark(zone), { accentRing: false, outline: 'none' }, 'a column the card may not enter draws no drop mark');
    await page.mouse.up();
    await page.getByRole('alert').filter({ hasText: reason }).waitFor({ timeout: 5_000 })
      .catch(() => assert.fail('the drop onto the dimmed column does not say why it was refused'));
    assert.equal(written.filter((each) => each.path.endsWith(':drop') || each.method === 'PATCH').length, 0, `a refused column was written: ${JSON.stringify(written)}`);
  });
}

// The board scrolls sideways, and its last item is Create column: focused at the scroller's end,
// its focus ring stands whole inside the scroller rather than cut by its edge.
test('chromium: Create column, focused at the end of a board that scrolls sideways, shows its whole focus ring', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context } = await at(browser, 'COLUMNS', { view: 'Board', width: 700 });
  t.after(() => context.close());
  const create = page.getByRole('button', { name: 'Create column', exact: true });
  await create.waitFor({ timeout: 15_000 });
  await create.focus();
  await page.keyboard.press('Shift+Tab');
  await page.keyboard.press('Tab');
  const measured = await create.evaluate((element) => {
    const board = element.closest('.board');
    board.scrollLeft = board.scrollWidth;
    const style = getComputedStyle(element);
    const ring = parseFloat(style.outlineWidth) + parseFloat(style.outlineOffset);
    const box = element.getBoundingClientRect();
    const edge = board.getBoundingClientRect().left + board.clientLeft + board.clientWidth;
    return { scrolls: board.scrollWidth > board.clientWidth, focused: element.matches(':focus-visible'), ringEnd: box.right + ring, edge };
  });
  assert.ok(measured.scrolls && measured.focused, `the board scrolls and the button shows focus: ${JSON.stringify(measured)}`);
  assert.ok(measured.ringEnd <= measured.edge + 0.5, `the focus ring ends inside the scroller: ${JSON.stringify(measured)}`);
});

// UC-FLW-03 check 8: a drop several steps reach offers them and writes nothing until one is chosen.
test('chromium: L2 - a drop several steps reach asks which, and sends the one chosen', async (t) => {
  const browser = await sharedChromium(t);
  const drop = (body, entries) => {
    const item = entries.find((each) => each.id === ITEMS[0].id);
    return body.step
      ? { outcome: 'STEP_TAKEN', steps: [{ key: body.step, name: null, to: 'review' }], item: { ...item, status: 'review', bucket_id: body.bucket_id, version: item.version + 1 } }
      : { outcome: 'CHOOSE', steps: [{ key: 'start', name: 'Start', to: 'doing' }, { key: 'ask', name: 'Ask for review', to: 'review' }], item };
  };
  const { page, written, context } = await at(browser, 'WORKFLOW', { view: 'Board', drop });
  t.after(() => context.close());
  const card = page.locator(`[data-card="${ITEMS[0].id}"]`);
  await card.waitFor({ timeout: 15_000 });
  await card.click({ button: 'right' });
  await page.getByRole('menuitem', { name: `Move ${ITEMS[0].title} to ${BUCKETS[1].name}`, exact: true }).click();
  const dialog = page.getByRole('dialog');
  await dialog.waitFor({ timeout: 5_000 });
  assert.match((await dialog.textContent()) ?? '', /Which step should/);
  await dialog.getByRole('button', { name: /Ask for review/ }).click();
  await page.waitForTimeout(300);
  const drops = written.filter((each) => each.path === `/items/${ITEMS[0].id}:drop`);
  assert.deepEqual(drops.map((each) => each.body), [{ bucket_id: BUCKETS[1].id }, { bucket_id: BUCKETS[1].id, step: 'ask' }]);
});

test('chromium: L1 - Alt and an arrow carry a card into the next column by keyboard (WCAG 2.5.7)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, written, context } = await at(browser, 'COLUMNS', { view: 'Board' });
  t.after(() => context.close());
  const card = page.locator(`[data-card="${ITEMS[0].id}"]`);
  await card.waitFor({ timeout: 15_000 });
  await card.getByRole('link').first().focus();
  await page.keyboard.press('Alt+ArrowRight');
  await page.waitForTimeout(300);
  // With Workflows off a board moves its cards by the base product's write (UC-FLW-06 check 5).
  const move = written.find((each) => each.method === 'PATCH' && each.path === `/items/${ITEMS[0].id}`);
  assert.equal(move?.body?.bucket_id, BUCKETS[1].id);
  assert.equal(written.filter((each) => each.path.endsWith(':drop')).length, 0);
  // The card carries the mark and its column chip in its foot (UC-WRK-05 check 11).
  assert.equal(await card.getByRole('checkbox', { name: `Mark ${ITEMS[0].title} as done` }).count(), 1, 'the card has no mark');
});

// UC-WRK-47 check 13: the ladder's level in the columns changed, and the server is placing its
// entries (`board_placing`); the board says so, and an entry not yet placed has no column.
test('chromium: L1 - while a new board level is placed the board says so, the unplaced entries in Without column', async (t) => {
  const browser = await sharedChromium(t);
  // The rung carries no name of its own, as a ladder's rungs normally do not: the workspace's level names it.
  const settings = { ...COLLECTION.structure.settings, ladder: [{ key: 'story', shape: 'TASK', name: null, board: true }], board_placing: true };
  const story = {
    key: 'story', shape: 'TASK', system: false, name: 'Story', plural_name: null, translations: {}, icon: 'flag', rank: 0, children: [],
    standalone: true, nests: 0, board: true, hub_id: null, archived: false, version: 1,
  };
  const answer = (request, path) => (request.method() === 'GET' && path === '/levels' ? { json: { data: [story], release_waiting: false } } : undefined);
  const { page, context } = await at(browser, 'COLUMNS', { view: 'Board', columnless: [ITEMS[1].id], structure: { ...COLLECTION.structure, settings }, answer });
  t.after(() => context.close());
  const notice = page.locator('[data-board-placing]');
  await notice.waitFor({ timeout: 15_000 });
  // The workspace's levels arrive after the board: the message names the level once they have.
  const named = await notice.getByText('Placing the entries on Story in the columns.').waitFor({ timeout: 5_000 }).then(() => true, () => false);
  assert.equal(named, true, 'the level is named from the workspace\'s levels');
  await notice.getByText('The board shows the entries not yet placed in Without column.').waitFor();
  assert.equal(await notice.locator('b').filter({ hasText: 'Placing the entries on Story in the columns.' }).count(), 1, 'the message leads with its words in bold, as scene #s4 says it');
  const unplaced = page.locator('[data-column-zone="none"]');
  await unplaced.waitFor({ timeout: 5_000 });
  assert.match((await unplaced.textContent()) ?? '', /Without column/);
});

/** Opens the collection's own menu and one of its items. */
async function fromPlaceMenu(page, item) {
  await page.getByRole('button', { name: `Actions for ${COLLECTION.name}` }).click();
  await page.getByRole('menuitem', { name: item }).click();
}

test('chromium: L0 - "Show as board" previews the server\'s dry run, then switches', async (t) => {
  const browser = await sharedChromium(t);
  const { page, written, context } = await at(browser, 'NONE');
  t.after(() => context.close());
  await page.locator(`[data-row="${ITEMS[0].id}"]`).waitFor({ timeout: 15_000 });
  assert.equal(await page.locator(`[data-row="${ITEMS[0].id}"]`).getByRole('checkbox').count(), 1, 'L0 completes with the checkbox');
  await fromPlaceMenu(page, 'Show as board');
  const preview = page.locator('[data-level-preview]');
  await preview.waitFor({ timeout: 5_000 });
  assert.match((await preview.textContent()) ?? '', /2 columns are created.*4 entries change column/s);
  const switches = () => written.filter((each) => each.path.endsWith('/board:switch')).map((each) => each.body);
  assert.deepEqual(switches(), [{ to: 'COLUMNS', dry_run: true }], 'the preview wrote');
  await page.getByRole('dialog').getByRole('button', { name: 'Show as board' }).click();
  await page.waitForTimeout(300);
  assert.deepEqual(switches().at(-1), { to: 'COLUMNS', dry_run: false });
});

// UC-FLW-02 check 10: *Workflow from these columns* previews the server's dry run, then makes it.
test('chromium: L1 - "Back to the list" and "Workflow from these columns" each preview first', async (t) => {
  const browser = await sharedChromium(t);
  const { page, written, context } = await at(browser, 'COLUMNS', { workflowsOn: true });
  t.after(() => context.close());
  await page.locator(`[data-row="${ITEMS[0].id}"] [data-state-chip]`).waitFor({ timeout: 15_000 });
  await fromPlaceMenu(page, 'Back to the list');
  const preview = page.locator('[data-level-preview]');
  await preview.waitFor({ timeout: 5_000 });
  assert.match((await preview.textContent()) ?? '', /3 columns are removed.*Done stays done/s);
  await page.keyboard.press('Escape');
  assert.equal(written.filter((each) => each.body?.dry_run === false).length, 0, 'closing the preview switched');
  await fromPlaceMenu(page, 'Workflow from these columns');
  await page.locator('[data-level-preview] [data-mapping-row]').first().waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('[data-level-preview] [data-mapping-row]').count(), BUCKETS.length, 'a status per column');
  await page.getByRole('dialog').getByRole('button', { name: 'Make the workflow' }).click();
  await page.waitForTimeout(300);
  assert.deepEqual(written.filter((each) => each.path.endsWith('/board:workflow')).map((each) => each.body), [{ dry_run: true }, { dry_run: false }]);
});

test('chromium: L1 - deleting the done column asks which column means done, the server\'s suggestion chosen', async (t) => {
  const browser = await sharedChromium(t);
  const { page, written, context } = await at(browser, 'COLUMNS', { view: 'Board' });
  t.after(() => context.close());
  const done = page.locator(`[data-column-zone="${BUCKETS[2].id}"]`);
  await done.locator('button.unfold').click({ timeout: 15_000 });
  await done.getByRole('button', { name: `Actions for ${BUCKETS[2].name}` }).click();
  await page.getByRole('menuitem', { name: 'Delete column' }).click();
  const dialog = page.getByRole('dialog');
  await dialog.getByRole('button', { name: `Actions for ${BUCKETS[2].name}` }).click();
  const chosen = dialog.getByRole('radio', { name: BUCKETS[1].name });
  await chosen.waitFor({ timeout: 5_000 });
  assert.equal(await chosen.isChecked(), true, 'the server\'s suggestion is not preselected');
  await dialog.getByRole('button', { name: `Actions for ${BUCKETS[2].name}` }).click();
  await page.waitForTimeout(300);
  const deletes = written.filter((each) => each.method === 'DELETE');
  assert.deepEqual(deletes.map((each) => each.query), ['', `?new_done_bucket_id=${BUCKETS[1].id}`]);
});

/**
 * The collection's settings at L1 while it offers no board: the level, the columns and a
 * `board:switch` that empties both once it is sent without `dry_run`, each switch recorded.
 */
async function settingsWithoutBoard(browser, width) {
  const written = [];
  let removed = false;
  const tab = await signedIn(browser, width, 900);
  const structure = { ...COLLECTION.structure, settings: { ...COLLECTION.structure.settings, views: { offered: ['LIST_COLLAPSED', 'LIST_EXPANDED', 'TIMELINE'], default: 'LIST_COLLAPSED' } } };
  await tab.context.unroute('**/api/v1/**');
  await tab.context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^\/api\/v1/, '');
    if (request.method() === 'GET' && path === `/containers/${COLLECTION.id}`) return route.fulfill({ json: { ...COLLECTION, structure, state_mode: removed ? 'NONE' : 'COLUMNS' } });
    if (request.method() === 'GET' && path === `/containers/${COLLECTION.id}/buckets`) return route.fulfill({ json: removed ? [] : BUCKETS.map((bucket) => ({ ...bucket, statuses: [] })) });
    if (request.method() === 'POST' && path === `/containers/${COLLECTION.id}/board:switch`) {
      const body = request.postDataJSON();
      written.push(body);
      if (body?.dry_run === false) removed = true;
      return route.fulfill({ json: { dry_run: body?.dry_run ?? false, level_before: 'COLUMNS', level_after: 'NONE', columns_created: 0, columns_removed: BUCKETS.length, entries_placed: 4 } });
    }
    // The collection offers no board wherever it is answered - the hub's list of collections too.
    const shaped = (value) => Array.isArray(value)
      ? value.map(shaped)
      : value && typeof value === 'object'
        ? Object.fromEntries(Object.entries(value.id === COLLECTION.id && value.type === 'COLLECTION' ? { ...value, structure } : value).map(([key, each]) => [key, shaped(each)]))
        : value;
    return stub(new Proxy(route, { get: (target, name) => name === 'fulfill' ? (answer) => target.fulfill(answer?.json ? { ...answer, json: shaped(answer.json) } : answer) : target[name].bind(target) }));
  });
  await tab.page.goto(`${served.origin}/collections/${COLLECTION.id}/settings/views`);
  return { ...tab, written };
}

// UC-WRK-05 check 13: columns kept without a board are named in the settings with their number and
// *Remove columns*; the confirmation, read from the dry run, says how many go, that completion
// stays and that it cannot be undone; confirming sends the switch without `dry_run`, and the
// settings no longer name columns.
for (const width of [1280, 375]) {
  test(`chromium: a collection with columns and no board offers to remove them, and says it is final, at ${width}`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, written, context } = await settingsWithoutBoard(browser, width);
    t.after(() => context.close());
    const hint = page.getByRole('note').filter({ hasText: 'offers no board' });
    await hint.waitFor({ timeout: 15_000 });
    assert.match((await hint.textContent()) ?? '', /This collection has 3 columns that set its entries' state, but offers no board\./);
    assert.deepEqual(written, [], 'the hint asked the server before anybody pressed');

    await hint.getByRole('button', { name: 'Remove columns' }).click();
    const dialog = page.getByRole('dialog', { name: 'Remove columns' });
    const preview = dialog.locator('[data-level-preview]');
    await preview.waitFor({ timeout: 5_000 });
    assert.match((await preview.textContent()) ?? '', /3 columns are removed.*4 entries leave their column.*Done stays done, open stays open\./s);
    assert.match((await dialog.getByRole('note').textContent()) ?? '', /This cannot be undone\. A board switched on later starts with two new columns, Open and Done, not these\./);
    assert.deepEqual(written, [{ to: 'NONE', dry_run: true }], 'the preview is not the dry run');

    const sent = page.waitForRequest((request) => request.url().endsWith('/board:switch') && request.postDataJSON()?.dry_run === false);
    await dialog.getByRole('button', { name: 'Remove columns' }).click();
    await sent;
    assert.deepEqual(written.at(-1), { to: 'NONE', dry_run: false });
    await dialog.waitFor({ state: 'detached', timeout: 5_000 });
    await hint.waitFor({ state: 'detached', timeout: 15_000 });
  });
}
