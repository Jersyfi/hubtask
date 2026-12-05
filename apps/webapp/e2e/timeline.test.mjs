// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The timeline shows time (ADR-0063 decision 12), not a list with one bar in it: the window is
// not pinned to the current month, a day's mark is labelled, and a date can be changed from the
// picture. Without the planning module a collection's *Timeline* is the plan's light presentation
// drawn from the entries' own dates (E-16). In a place with levels it nests the bars by level,
// numbered where a level nests, and a parent without dates spans its children: UC-WRK-49 check 5
// (scene #s9). Chromium only, as the other walks.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { ACCOUNT, COLLECTION, ITEMS, OWNER_GRANTS, PAGE, SCRUM_APP, signedIn, stub, chooseView } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

/** The one entry the fixture dates, and the one every drag here takes hold of. */
const DATED = ITEMS[1];

const DAY = 86_400_000;
const dayOf = (date) => Date.parse(`${date}T00:00:00Z`);
const addDays = (date, days) => new Date(dayOf(date) + days * DAY).toISOString().slice(0, 10);

/**
 * Which day an instant is, in the zone it was written with.
 *
 * Not the first ten characters of the instant: an all-day date is midnight in *its* zone, which
 * in Berlin is 22:00 the day before in UTC. Reading the prefix is how a date ends up a day short.
 */
const dayIn = (iso, zone) => new Intl.DateTimeFormat('en-CA', { timeZone: zone, dateStyle: 'short' }).format(Date.parse(iso));

/**
 * The timeline of the collection, with every write recorded.
 *
 * `rows` lets a walk serve its own entries: what the window opens on is decided from what the
 * first read answers, so a collection whose work is a season away has to be a different answer
 * rather than a different assertion.
 */
async function timeline(browser, { width = 1280, rows, zone = 'UTC', now, role } = {}) {
  const written = [];
  // The zone is the walk's, never the machine's: a timeline is drawn in days, and a day computed
  // here in one zone and drawn there in another is a day apart for some hours of every night.
  const { page, failures, context, unstubbed } = await signedIn(browser, width, 900, { timezoneId: zone });
  // A fixed clock where a walk names one; the timers keep running.
  if (now !== undefined) await context.clock.setFixedTime(now);
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    if (request.method() !== 'GET') written.push({ method: request.method(), path, body: request.postDataJSON() });
    // A reader who holds `role` on the workspace and nothing below it, where a walk names one.
    if (role && path.endsWith('/api/v1/memberships')) {
      const scope = new URL(request.url()).searchParams.get('scope_type');
      const held = scope === 'TENANT' ? [{ id: 'm0', scope_type: 'TENANT', account_id: ACCOUNT.id, role }] : [];
      return route.fulfill({ json: { ...PAGE, data: held, grantable_roles: role === 'OWNER' ? OWNER_GRANTS : [] } });
    }
    if (rows && path.endsWith('/api/v1/items:query') && !request.postDataJSON()?.group_by) {
      return route.fulfill({ json: { data: rows, groups: [], page: PAGE.page, total: rows.length } });
    }
    return stub(route);
  });
  await page.goto(`${served.origin}/collections/${COLLECTION.id}`);
  await chooseView(page, 'Timeline');
  await page.locator('.timeline .scroller').waitFor({ timeout: 15_000 });
  return { page, failures, written, close: () => context.close(), unstubbed };
}

/** The zoom the toolbar offers, chosen: one of its segments. */
async function zoom(page, scale) {
  await page.locator(`[data-zoom] [data-scale="${scale}"]`).click();
}

/** A pointer press carried from one point to another, in steps, as a hand would. */
async function carry(page, from, to, { steps = 12 } = {}) {
  await page.mouse.move(from.x, from.y);
  await page.mouse.down();
  for (let step = 1; step <= steps; step += 1) {
    await page.mouse.move(from.x + ((to.x - from.x) * step) / steps, from.y + ((to.y - from.y) * step) / steps);
    await page.waitForTimeout(20);
  }
  await page.mouse.up();
  await page.waitForTimeout(300);
}

/** How wide one day is on the axis, and how many of them are drawn. */
async function axisOf(page) {
  return page.evaluate(() => {
    const axis = document.querySelector('.timeline .axis');
    if (!axis) return null;
    const box = axis.getBoundingClientRect();
    return { x: box.left, y: box.top, width: box.width / axis.children.length, days: axis.children.length };
  });
}

test('chromium: 1280 px — a scale, dated gridlines, today marked, and a tray that folds', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close, unstubbed } = await timeline(browser);
  t.after(close);

  // The zoom is the plan's five, each a radio of one group, the chosen one checked.
  const scales = page.locator('[data-zoom] [data-scale]');
  assert.deepEqual((await scales.allTextContents()).map((each) => each.trim()), ['Days', 'Weeks', 'Months', 'Quarters', 'Years']);
  assert.equal(await page.locator('[data-zoom] [aria-checked="true"]').count(), 1);

  // Without the planning module the timeline is the plan's light presentation, and only that:
  // the Gantt needs the module (E-16).
  assert.equal(await page.locator('.timeline[data-look="light"], [data-plan-view="schedule"]').count() >= 1, true);
  assert.equal(await page.locator('[data-plan-presentation]').count(), 0, 'a Gantt is offered without the module');

  // Dated gridlines: the axis says dates rather than drawing unlabelled marks. *Today* brings the
  // window back to today, wherever the plan's fit opened it.
  await zoom(page, 'week');
  await page.getByRole('button', { name: 'Back to today', exact: true }).click();
  const labels = (await page.locator('.timeline .axis .tick').allTextContents()).filter((each) => each.trim() !== '');
  assert.ok(labels.length >= 4, `the axis carries ${labels.length} dated gridlines`);

  // Today is marked on the axis and through the rows, and said once in words.
  assert.equal(await page.locator('.timeline .axis .tick[data-today]').count(), 1);
  assert.ok(await page.locator('.timeline .track .cell[data-today]').count() >= 1, 'today is not marked through the rows');
  await page.getByText(/^Today is .*marked on the axis\.$/).waitFor({ timeout: 5_000 });

  // The window is said in the reader's dates, never as ISO text (user-experience.md §5.10).
  const range = (await page.locator('.window-said').textContent()) ?? '';
  assert.ok(range.trim() !== '' && !/\d{4}-\d{2}-\d{2}/.test(range), `the window reads "${range}"`);

  // The dated entry is on the axis; the four without dates are in the tray, folded until asked for.
  const tray = page.locator('.timeline details.undated');
  assert.equal(await tray.evaluate((el) => el.open), false, 'the tray opens unfolded');
  await page.locator('.timeline details.undated summary').click();
  assert.equal(await tray.evaluate((el) => el.open), true, 'the tray does not unfold');
  const trayed = (await tray.locator('.entry').allTextContents()).map((each) => each.trim());
  assert.deepEqual(trayed.sort(), ITEMS.filter((each) => !each.due_at).map((each) => each.title).sort());
  // The toolbar says how many have no dates and opens them as a list too.
  await page.locator('[data-undated-open]').click();
  assert.equal(await page.locator('[data-undated] li').count(), trayed.length);
  await page.keyboard.press('Escape');

  // The one dated entry is a row on the axis, and its row opens the entry: that is the keyboard
  // path every drag here has (SC 2.5.7). From `large` up it opens beside the timeline (UC-WRK-28
  // check 5).
  const row = page.locator('.timeline .rows .row button.title');
  assert.equal(await row.count(), 1);
  await row.focus();
  await page.keyboard.press('Enter');
  await page.waitForFunction((id) => new URLSearchParams(location.search).get('item') === id, DATED.id, { timeout: 5_000 })
    .catch(() => assert.fail(`the row led to ${page.url()} rather than to the entry beside the timeline`));

  assert.deepEqual(failures, []);
  // Nothing was answered by a guess: a shape this fixture never prepared is a shape the walk
  // cannot claim to have exercised (`fixture.mjs`).
  assert.deepEqual(unstubbed(), []);
});

test('chromium: 1280 px — a point dragged moves the one date it has, and invents no other', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, written, close, unstubbed } = await timeline(browser);
  t.after(close);

  await zoom(page, 'day');
  await page.waitForTimeout(200);

  const due = DATED.due_at.slice(0, 10);
  const at = await axisOf(page);
  const cell = page.locator('.timeline .track .cell[data-filled]').first();
  await cell.waitFor({ timeout: 5_000 });
  const box = await cell.boundingBox();
  assert.ok(box, 'the dated entry sits on no column');

  // Three columns later. The entry carries only a due date, so it is a point: the drag moves the
  // one date it has rather than inventing a start for it.
  await carry(page, { x: box.x + box.width / 2, y: box.y + box.height / 2 }, { x: box.x + box.width / 2 + at.width * 3, y: box.y + box.height / 2 });

  const wrote = written.find((each) => each.method === 'PUT' && each.path.endsWith(`/items/${DATED.id}/due`));
  assert.ok(wrote, `no due date was written: ${JSON.stringify(written.map((each) => `${each.method} ${each.path}`))}`);
  assert.equal(dayIn(wrote.body.due_at, wrote.body.due_time_zone), addDays(due, 3));
  // A bar is drawn in days, so the day it is dropped on is an all-day date rather than a time
  // this client invented.
  assert.equal(wrote.body.due_date_only, true);
  assert.equal(written.some((each) => each.method === 'PATCH' && 'start_at' in (each.body ?? {})), false);

  assert.deepEqual(failures, []);
  // Nothing was answered by a guess: a shape this fixture never prepared is a shape the walk
  // cannot claim to have exercised (`fixture.mjs`).
  assert.deepEqual(unstubbed(), []);
});

// UC-WRK-13 check 7: a bar moves both dates, an end one.
test('chromium: 1280 px — a bar moves both dates and an end moves one', async (t) => {
  const browser = await sharedChromium(t);

  const today = new Date().toISOString().slice(0, 10);
  const span = { start: addDays(today, 1), due: addDays(today, 4) };
  const spanned = { ...ITEMS[0], start_at: `${span.start}T09:00:00Z`, due_at: `${span.due}T09:00:00Z` };

  /** One drag on the span, and the writes it made. */
  const dragged = async (which, columns) => {
    const { page, written, close, unstubbed } = await timeline(browser, { rows: [spanned] });
    t.after(close);
    await zoom(page, 'day');
    await page.waitForTimeout(200);
    const at = await axisOf(page);
    const target =
      which === 'bar'
        ? page.locator('.timeline .track .cell[data-filled]').nth(1)
        : page.getByRole('button', { name: which === 'start' ? 'Move the start' : 'Move the due date' });
    await target.waitFor({ timeout: 5_000 });
    const box = await target.boundingBox();
    const middle = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
    await carry(page, middle, { x: middle.x + at.width * columns, y: middle.y });
    return written.filter((each) => each.method !== 'POST');
  };

  // The whole bar: both dates move, and the span keeps its length.
  const both = await dragged('bar', 2);
  const movedStart = both.find((each) => each.method === 'PATCH' && 'start_at' in (each.body ?? {}));
  const movedDue = both.find((each) => each.method === 'PUT' && each.path.endsWith('/due'));
  assert.ok(movedStart && movedDue, `a bar wrote ${JSON.stringify(both.map((each) => `${each.method} ${each.path}`))}`);
  assert.equal(dayIn(movedDue.body.due_at, movedDue.body.due_time_zone), addDays(span.due, 2));

  // One end: one date, and the other is not touched.
  const end = await dragged('due', 2);
  assert.equal(end.some((each) => each.method === 'PATCH' && 'start_at' in (each.body ?? {})), false, 'an end dragged moved the start too');
  const onlyDue = end.find((each) => each.method === 'PUT' && each.path.endsWith('/due'));
  assert.ok(onlyDue, `an end wrote ${JSON.stringify(end.map((each) => `${each.method} ${each.path}`))}`);
  assert.equal(dayIn(onlyDue.body.due_at, onlyDue.body.due_time_zone), addDays(span.due, 2));
});

test('chromium: 1280 px — a bar end is a target, and a one-day bar has no ends to take', async (t) => {
  const browser = await sharedChromium(t);

  /** The handles a row of these dates draws, at each scale, as `width x height`. */
  const handlesOf = async (clock, start, due) => {
    const { page, close } = await timeline(browser, {
      ...clock,
      rows: [{ ...ITEMS[0], start_at: `${start}T09:00:00Z`, due_at: `${due}T09:00:00Z` }],
    });
    t.after(close);
    const measured = {};
    for (const scale of ['day', 'week', 'month']) {
      await zoom(page, scale);
      await page.waitForTimeout(200);
      measured[scale] = await page
        .locator('.timeline .end')
        .evaluateAll((ends) => ends.map((end) => {
          const box = end.getBoundingClientRect();
          return `${Math.round(box.width)}x${Math.round(box.height)}`;
        }));
    }
    return measured;
  };

  // Two clocks: noon in UTC, and half past midnight in Berlin, when Berlin's day is already one
  // ahead of UTC's. In both the bar starts on the reader's today - the column that carries the
  // today mark, and the one a bar starts on more often than any other.
  const utcDay = new Date().toISOString().slice(0, 10);
  for (const clock of [
    { zone: 'UTC', now: `${utcDay}T12:00:00Z` },
    { zone: 'Europe/Berlin', now: `${utcDay}T22:30:00Z` },
  ]) {
    const today = dayIn(clock.now, clock.zone);
    const where = `${clock.zone} at ${clock.now}`;

    // The target is the cell, not the mark drawn in it. At the day scale that is 24 x 24, which is
    // where design-system.md §6 rule 1 puts the floor (SC 2.5.8). Narrower columns cannot reach it
    // and rest on 2.5.8's Equivalent clause, which §11 names - but the block axis holds at every
    // scale, and the row does not get taller for it.
    const span = await handlesOf(clock, today, addDays(today, 3));
    assert.deepEqual(span.day, ['24x24', '24x24'], `a bar end is under the target floor at the day scale (${where})`);
    assert.deepEqual(span.week, ['8x24', '8x24'], where);
    assert.deepEqual(span.month, ['4x24', '4x24'], where);

    // One column wide, a bar has no two ends: the same cell would be both, so it is dragged as a
    // bar - which is the only reading a one-day span has.
    const oneDay = await handlesOf(clock, addDays(today, 2), addDays(today, 2));
    assert.deepEqual([oneDay.day, oneDay.week, oneDay.month], [[], [], []], where);
  }
});

// UC-WRK-13 check 7: an undated entry dragged out of the tray gets its first dates.
test('chromium: 1280 px — a tray entry carried across the axis is given its first dates', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, written, close, unstubbed } = await timeline(browser);
  t.after(close);

  await zoom(page, 'day');
  await page.waitForTimeout(200);

  const undatedEntry = ITEMS.find((each) => !each.due_at && !each.completion?.is_completed);
  // The tray is folded until asked for.
  await page.locator('.timeline details.undated summary').click();
  const entry = page.locator('.timeline details.undated .entry', { hasText: undatedEntry.title });
  const box = await entry.boundingBox();
  const axis = await axisOf(page);
  const width = axis.width;

  // From the tray onto the axis, across four columns: the drag begins where the pointer went down,
  // which is the column under the tray entry, and ends four columns along.
  const start = { x: axis.x + width * 2.5, y: box.y + box.height / 2 };
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(start.x, start.y);
  await carryFrom(page, start, { x: axis.x + width * 6.5, y: axis.y + 40 });

  const patched = written.find((each) => each.method === 'PATCH' && 'start_at' in (each.body ?? {}));
  const dued = written.find((each) => each.method === 'PUT' && each.path.endsWith(`/items/${undatedEntry.id}/due`));
  assert.ok(patched, `no start was written: ${JSON.stringify(written.map((each) => `${each.method} ${each.path}`))}`);
  assert.ok(dued, 'no due date was written');
  assert.ok(patched.body.start_at < dued.body.due_at, 'the entry was given a due date before its start');

  assert.deepEqual(failures, []);
  // Nothing was answered by a guess: a shape this fixture never prepared is a shape the walk
  // cannot claim to have exercised (`fixture.mjs`).
  assert.deepEqual(unstubbed(), []);
});

/** The second half of a carry, for a gesture that began somewhere else. */
async function carryFrom(page, from, to, { steps = 12 } = {}) {
  for (let step = 1; step <= steps; step += 1) {
    await page.mouse.move(from.x + ((to.x - from.x) * step) / steps, from.y + ((to.y - from.y) * step) / steps);
    await page.waitForTimeout(20);
  }
  await page.mouse.up();
  await page.waitForTimeout(300);
}

test('chromium: 1280 px — a collection whose work is a season away opens on it', async (t) => {
  const browser = await sharedChromium(t);

  // Far enough out that no window around today reaches it: an entry outside the window is said,
  // never left out with nothing saying so.
  const today = new Date().toISOString().slice(0, 10);
  const far = addDays(today, 240);
  const { page, failures, close, unstubbed } = await timeline(browser, {
    rows: [{ ...ITEMS[0], due_at: `${far}T09:00:00Z`, start_at: `${addDays(far, -4)}T09:00:00Z` }],
  });
  t.after(close);

  // The entry is drawn, which is the whole of the acceptance: a window that opened on today would
  // hold nothing at all.
  await page.locator('.timeline .rows .row').first().waitFor({ timeout: 10_000 });
  assert.equal(await page.locator('.timeline .rows .row').count(), 1);
  assert.ok(await page.locator('.timeline .track .cell[data-filled]').count() >= 1, 'the entry is on no column');
  // And today is not in that window, so nothing pretends it is.
  assert.equal(await page.locator('.timeline .axis .tick[data-today]').count(), 0);

  assert.deepEqual(failures, []);
  // Nothing was answered by a guess: a shape this fixture never prepared is a shape the walk
  // cannot claim to have exercised (`fixture.mjs`).
  assert.deepEqual(unstubbed(), []);
});

test('chromium: 375 px — the scale is reachable and the axis shows a usable range', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close, unstubbed } = await timeline(browser, { width: 375 });
  t.after(close);

  await zoom(page, 'day');
  await page.waitForTimeout(200);

  // A fortnight is drawn, whatever the width: the range is the scale's, and the scroller is what
  // makes it usable rather than a narrower window nobody chose.
  assert.equal(await page.locator('.timeline .axis .tick').count(), 14);
  // And the page does not scroll sideways because of it - the timeline scrolls inside itself.
  const scroll = await page.evaluate(() => ({ width: document.documentElement.scrollWidth, viewport: window.innerWidth }));
  assert.equal(scroll.width, scroll.viewport, 'the timeline widens the page');

  assert.deepEqual(failures, []);
  // Nothing was answered by a guess: a shape this fixture never prepared is a shape the walk
  // cannot claim to have exercised (`fixture.mjs`).
  assert.deepEqual(unstubbed(), []);
});

test('chromium: 1280 px — a reader who may not change an entry cannot drag it, on the axis or from the tray', async (t) => {
  const browser = await sharedChromium(t);

  const today = new Date().toISOString().slice(0, 10);
  const mine = { ...ITEMS[0], assignee_id: ACCOUNT.id, start_at: `${addDays(today, 1)}T09:00:00Z`, due_at: `${addDays(today, 4)}T09:00:00Z` };
  const theirs = { ...ITEMS[1], assignee_id: null, start_at: `${addDays(today, 2)}T09:00:00Z`, due_at: `${addDays(today, 5)}T09:00:00Z` };
  const undatedEntry = { ...ITEMS.slice(2).find((each) => !each.due_at && !each.completion?.is_completed), assignee_id: null };

  /** Drags the first bar of `title` three columns along, then the tray entry onto the axis. */
  const tryEverything = async (page, title) => {
    await zoom(page, 'day');
    await page.waitForTimeout(400);
    const at = await axisOf(page);
    const bar = page.locator('.timeline .rows .row', { hasText: title }).locator('.cell[data-filled]').nth(1);
    const box = await bar.boundingBox();
    const middle = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
    await carry(page, middle, { x: middle.x + at.width * 3, y: middle.y });
    await page.locator('.timeline details.undated summary').click();
    const entry = page.locator('.timeline details.undated .entry', { hasText: undatedEntry.title });
    const tray = await entry.boundingBox();
    await carry(page, { x: tray.x + tray.width / 2, y: tray.y + tray.height / 2 }, { x: at.x + at.width * 6.5, y: at.y + 40 });
  };

  // A viewer: no row of theirs moves, no end is offered, and nothing is written.
  {
    const { page, failures, written, close, unstubbed } = await timeline(browser, { role: 'VIEWER', rows: [mine, theirs, undatedEntry] });
    t.after(close);
    await tryEverything(page, theirs.title);
    assert.equal(await page.locator('.timeline .end').count(), 0, 'a viewer is offered the ends of a bar');
    assert.equal(await page.locator('.timeline .rows .row[data-locked]').count(), 2, 'not every row is locked for a viewer');
    const writes = written.filter((each) => each.method === 'PATCH' || each.method === 'PUT');
    assert.deepEqual(writes, [], `a viewer's drag wrote ${JSON.stringify(writes.map((each) => `${each.method} ${each.path}`))}`);
    // The title still opens the entry, beside the timeline at this width: reading it is not what
    // the lock takes away.
    await page.locator('.timeline .rows .row button.title', { hasText: theirs.title }).click();
    await page.waitForFunction((id) => new URLSearchParams(location.search).get('item') === id, theirs.id, { timeout: 5_000 });
    assert.deepEqual(failures, []);
    assert.deepEqual(unstubbed(), []);
  }

  // A contributor: somebody else's bar and the unassigned tray entry stay put; their own moves.
  {
    const { page, failures, written, close, unstubbed } = await timeline(browser, { role: 'CONTRIBUTOR', rows: [mine, theirs, undatedEntry] });
    t.after(close);
    await tryEverything(page, theirs.title);
    const touched = (id) => written.some((each) => (each.method === 'PATCH' || each.method === 'PUT') && each.path.includes(id));
    assert.equal(touched(theirs.id), false, "a contributor moved somebody else's entry");
    assert.equal(touched(undatedEntry.id), false, "a contributor dated somebody else's entry from the tray");
    assert.equal(await page.locator('.timeline .rows .row', { hasText: mine.title }).locator('.end').count(), 2, 'their own bar lost its ends');

    const at = await axisOf(page);
    const own = page.locator('.timeline .rows .row', { hasText: mine.title }).locator('.cell[data-filled]').nth(1);
    const box = await own.boundingBox();
    const middle = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
    await carry(page, middle, { x: middle.x + at.width * 2, y: middle.y });
    assert.ok(touched(mine.id), 'a contributor could not move their own entry');
    assert.deepEqual(failures, []);
    assert.deepEqual(unstubbed(), []);
  }
});

// --- The classic project tree by level (scene #s9) ---------------------------------------------

const classicLevel = (key, shape, name, plural, extra = {}) => ({
  key, shape, system: false, name, plural_name: plural, translations: {}, icon: 'flag', rank: 0,
  children: [], standalone: false, nests: 0, board: false, hub_id: null, archived: false, version: 1, ...extra,
});
// Scene #s9's ladder: a phase of the workspace's own above Hubtask's own work package and
// activity, which wear their shapes' colours, teal and slate.
const CLASSIC_LEVELS = [
  classicLevel('phase', 'TASK', 'Phase', 'Phases', { standalone: true, nests: 3, children: ['phase', 'work_package'], board: true }),
  classicLevel('work_package', 'WORK_PACKAGE', 'Work package', 'Work packages', { system: true, icon: 'work-package', children: ['activity'] }),
  classicLevel('activity', 'ACTIVITY', 'Activity', 'Activities', { system: true, icon: 'activity' }),
].map((each, rank) => ({ ...each, rank }));
const MOVE_PLAN = {
  ...SCRUM_APP, name: 'Move plan',
  structure: {
    ...SCRUM_APP.structure,
    settings: {
      ...SCRUM_APP.structure.settings,
      levels: [{ type: 'TASK', name: null }, { type: 'WORK_PACKAGE', name: null }, { type: 'ACTIVITY', name: null }],
      views: { offered: ['LIST_COLLAPSED', 'LIST_EXPANDED', 'TIMELINE'], default: 'LIST_EXPANDED' },
      ladder: [
        { key: 'phase', shape: 'TASK', name: null, standalone: true, nests: 3, board: true },
        { key: 'work_package', shape: 'WORK_PACKAGE', name: null, standalone: false, nests: 0, board: false },
        { key: 'activity', shape: 'ACTIVITY', name: null, standalone: false, nests: 0, board: false },
      ],
    },
  },
};
const inDaysAt = (days) => `${new Date(Date.now() + days * DAY).toISOString().slice(0, 10)}T00:00:00Z`;
const planned = (n, title, levelKey, parent, extra = {}) => ({
  id: `01a0e2e0-0000-7000-8000-0000000069${n}`, type: levelKey === 'phase' ? 'TASK' : levelKey === 'work_package' ? 'WORK_PACKAGE' : 'ACTIVITY',
  level: levelKey, title, collection_id: MOVE_PLAN.id, parent_id: parent?.id ?? null, depth: parent ? parent.depth + 1 : 0,
  order_key: `a${n}`, version: 1, number: Number(n), completion: { is_completed: false }, labels: [], label_ids: [], ...extra,
});
const PREPARATION = planned('01', 'Preparation', 'phase');
const LEASE = planned('02', 'Lease and layout', 'phase', PREPARATION);
const SIGN = planned('03', 'Sign the lease', 'work_package', LEASE, { start_at: inDaysAt(2), due_at: inDaysAt(9) });
const SIGNATURES = planned('04', 'Collect the signatures', 'activity', SIGN, { due_at: inDaysAt(6) });
const FURNITURE = planned('05', 'Order the furniture', 'work_package', PREPARATION, { start_at: inDaysAt(12), due_at: inDaysAt(20) });
const MOVE = planned('06', 'The move', 'phase', undefined, { start_at: inDaysAt(24), due_at: inDaysAt(30) });
const CLASSIC = [PREPARATION, LEASE, SIGN, SIGNATURES, FURNITURE, MOVE];

/** The collection's timeline without the planning module, its tree by level, with every read kept. */
async function classicTimeline(t, { width = 1440, height = 900, isMobile = false, empty = false } = {}) {
  const browser = await sharedChromium(t);
  const reads = [];
  const walk = await productWalk(browser, {
    modules: ['WORKFLOWS'], width, height, isMobile,
    answer: (method, path, query, body) => {
      if (path === '/levels' && method === 'GET') return { json: { data: CLASSIC_LEVELS, release_waiting: false } };
      if (path === `/containers/${MOVE_PLAN.id}` && method === 'GET') return { json: MOVE_PLAN };
      if (path === '/containers' && query.get('parent_id') === MOVE_PLAN.parent_id) return { json: { data: [MOVE_PLAN], items: [], page: PAGE.page } };
      if (path === '/items:query' && body?.scope?.container_id === MOVE_PLAN.id) {
        reads.push(body);
        // The server's answer to the scope: the top entries alone unless the read asks for every depth.
        const rows = empty ? [] : body.scope.include_descendants ? CLASSIC : CLASSIC.filter((row) => row.parent_id === null);
        return { json: { data: rows, groups: [], page: PAGE.page, total: rows.length } };
      }
      return undefined;
    },
  });
  t.after(walk.close);
  await walk.page.goto(`${served.origin}/collections/${MOVE_PLAN.id}`);
  await chooseView(walk.page, 'Timeline');
  await walk.page.locator('.timeline').or(walk.page.getByText('Nothing to plan here yet')).first().waitFor({ timeout: 15_000 });
  return { ...walk, reads };
}

test('chromium: 1440 px — the timeline nests bars by level, numbered, and a parent without dates spans its children (UC-WRK-49 check 5)', async (t) => {
  const { page, reads, errors } = await classicTimeline(t);

  // The read asks for every depth, so a phase's parts reach the timeline at all.
  await page.locator('.timeline .row').first().waitFor({ timeout: 15_000 });
  assert.equal(reads.at(-1)?.scope?.include_descendants, true, 'the timeline reads its entries at every depth');

  // The tree in its order, each row numbered by its place among its siblings, indented by depth.
  await page.locator('.timeline .row', { hasText: 'Collect the signatures' }).waitFor({ timeout: 10_000 });
  const rows = await page.locator('.timeline .rows > .row').evaluateAll((each) => each.map((row) => ({
    number: row.querySelector('.number')?.textContent?.trim(),
    title: row.querySelector('.title')?.textContent?.trim(),
    depth: row.querySelector('.lead')?.getAttribute('data-depth'),
  })));
  assert.deepEqual(rows.map((row) => `${row.number} ${row.title}`), [
    '1 Preparation', '1.1 Lease and layout', '1.1.1 Sign the lease', '1.1.1.1 Collect the signatures', '1.2 Order the furniture', '2 The move',
  ]);
  assert.deepEqual(rows.map((row) => row.depth), ['0', '1', '2', '3', '1', '0']);
  assert.equal(await page.locator('.timeline .heads').textContent().then((text) => text?.includes('No.')), true, 'the numbers have their head');

  // A phase without dates spans its parts: from the first part's start to the last part's end,
  // drawn as a span and in the level's colour, and it is not trayed as undated.
  const filled = async (title) => page.locator('.timeline .rows > .row', { hasText: title }).first().locator('.track .cell[data-filled]').count();
  assert.equal(await filled('Preparation'), 19, 'Preparation spans Sign the lease to Order the furniture');
  assert.equal(await filled('Lease and layout'), 8, 'Lease and layout spans Sign the lease');
  assert.equal(await filled('Sign the lease'), 8, 'a work package keeps its own dates');
  const span = page.locator('.timeline .rows > .row', { hasText: 'Preparation' }).first().locator('.track .cell[data-filled]').first();
  assert.equal(await span.getAttribute('data-summary'), '', 'the phase is drawn as a span');
  assert.ok(await span.getAttribute('data-color'), 'the span takes its level colour');
  assert.equal(await page.locator('[data-undated-open]').count(), 0, 'a spanned phase is not without dates');

  // The phase's title is bold and the level's symbol stands before every title.
  assert.equal(await page.locator('.timeline .rows > .row', { hasText: 'The move' }).locator('.title[data-strong]').count(), 1);
  assert.equal(await page.locator('.timeline .rows > .row .lead > .tile').count(), 6);

  // What the bars say, in words under the chart.
  const legend = page.getByRole('list', { name: 'What the bars say' });
  assert.deepEqual((await legend.getByRole('listitem').allTextContents()).map((each) => each.trim()), [
    'No dates of its own: spans what is below', 'Its own dates', 'One date',
  ]);
  assert.deepEqual(errors(), []);
});

test('chromium: 1440 px — the bars wear their levels\' colours, a work package teal and filled, an activity\'s date a slate ring (scene #s9)', async (t) => {
  const { page, errors } = await classicTimeline(t);
  await page.locator('.timeline .row', { hasText: 'Collect the signatures' }).waitFor({ timeout: 15_000 });
  const bar = page.locator('.timeline .rows > .row', { hasText: 'Sign the lease' }).locator('.track .cell[data-filled]').first();
  assert.equal(await bar.getAttribute('data-color'), 'teal', 'a work package is teal');
  const point = page.locator('.timeline .rows > .row', { hasText: 'Collect the signatures' }).locator('.track .cell[data-point]');
  assert.equal(await point.getAttribute('data-color'), 'slate', 'an activity is slate');
  const drawn = await page.evaluate(() => {
    const css = (selector) => getComputedStyle(document.querySelector(selector));
    const probe = document.createElement('span');
    document.querySelector('.timeline').append(probe);
    probe.style.color = 'var(--label-teal-fg)';
    const teal = getComputedStyle(probe).color;
    probe.style.color = 'var(--label-slate-fg)';
    const slate = getComputedStyle(probe).color;
    probe.remove();
    return { teal, slate, bar: css('.row .cell[data-color="teal"][data-filled]').backgroundColor, ring: css('.row .cell[data-point][data-color="slate"]').boxShadow };
  });
  assert.equal(drawn.bar, drawn.teal, 'the bar is filled in teal');
  assert.ok(drawn.ring.startsWith(drawn.slate), `the date is a ring in slate: ${drawn.ring}`);
  assert.deepEqual(errors(), []);
});

test('chromium: 1440 px — on a month\'s plan every title reads whole, and no row menu stands over one until asked (scene #s9)', async (t) => {
  const { page, errors } = await classicTimeline(t);
  await page.locator('.timeline .row', { hasText: 'Collect the signatures' }).waitFor({ timeout: 15_000 });
  await page.mouse.move(1, 1);
  const titles = await page.locator('.timeline .rows > .row .lead .title').evaluateAll((all) => all.map((title) => ({
    text: title.textContent.trim(), isCut: title.scrollWidth > title.clientWidth,
  })));
  assert.deepEqual(titles.filter((each) => each.isCut).map((each) => each.text), [], 'no title is cut');
  const menus = await page.locator('.timeline .rows > .row .lead .action').evaluateAll((all) => all.map((menu) => menu.getBoundingClientRect().width));
  assert.ok(menus.length > 0 && menus.every((width) => width <= 2), `no menu is drawn before the pointer or the focus reaches its row: ${menus}`);
  assert.deepEqual(errors(), []);
});

test('chromium: 1440 px — an empty tree by level draws no numbers and no legend', async (t) => {
  const { page, reads } = await classicTimeline(t, { empty: true });
  await page.getByText('Nothing to plan here yet').waitFor({ timeout: 10_000 });
  assert.equal(reads.at(-1)?.scope?.include_descendants, true, 'the timeline reads its entries at every depth');
  assert.equal(await page.locator('.timeline .number').count(), 0);
  assert.equal(await page.getByRole('list', { name: 'What the bars say' }).count(), 0);
});

test('chromium: 1440 px — a phase folds its parts by its twist and by the keyboard, a phase in a phase is tagged, and a span says it comes from its parts (UC-WRK-49 check 5)', async (t) => {
  const { page, errors } = await classicTimeline(t);
  await page.locator('.timeline .row', { hasText: 'Collect the signatures' }).waitFor({ timeout: 15_000 });
  const titles = () => page.locator('.timeline .rows > .row .title').allTextContents().then((all) => all.map((each) => each.trim()));

  // The phase in a phase carries its tag; the top phase spans and says so after its band.
  const lease = page.locator('.timeline .rows > .row', { hasText: 'Lease and layout' });
  assert.deepEqual((await lease.locator('.tag').allTextContents()).map((each) => each.trim()), ['Phase in a Phase'], 'a phase in a phase is tagged');
  assert.deepEqual((await page.locator('.timeline .rows > .row', { hasText: 'Preparation' }).locator('[data-note]').allTextContents()).map((each) => each.trim()), ['from its parts'], 'a span says it comes from its parts');

  // A row with parts has a twist that says whether it is open; a leaf has none.
  const twist = page.getByRole('button', { name: 'Parts of Lease and layout' });
  assert.equal(await twist.getAttribute('aria-expanded'), 'true', 'an open row says so');
  assert.equal(await page.getByRole('button', { name: 'Parts of Collect the signatures' }).count(), 0, 'a leaf has no twist');
  await twist.click();
  assert.deepEqual(await titles(), ['Preparation', 'Lease and layout', 'Order the furniture', 'The move'], 'a folded row hides what is below it');
  assert.equal(await twist.getAttribute('aria-expanded'), 'false');
  // The numbers stay where the tree put them.
  assert.equal((await page.locator('.timeline .rows > .row', { hasText: 'Order the furniture' }).locator('.number').textContent())?.trim(), '1.2');

  // The keyboard: the arrow towards the reading direction opens, the one against it folds.
  await page.getByRole('button', { name: 'Lease and layout', exact: true }).focus();
  await page.keyboard.press('ArrowRight');
  assert.deepEqual(await titles(), ['Preparation', 'Lease and layout', 'Sign the lease', 'Collect the signatures', 'Order the furniture', 'The move'], 'ArrowRight opens it');
  await page.getByRole('button', { name: 'Preparation', exact: true }).focus();
  await page.keyboard.press('ArrowLeft');
  assert.deepEqual(await titles(), ['Preparation', 'The move'], 'ArrowLeft folds it');
  assert.deepEqual(errors(), []);
});

test('chromium: 1440 px — the list tree is numbered where a level nests, as the timeline is (scene #s9)', async (t) => {
  const browser = await sharedChromium(t);
  const walk = await productWalk(browser, {
    modules: ['WORKFLOWS'], width: 1440, height: 900,
    answer: (method, path, query, body) => {
      if (path === '/levels' && method === 'GET') return { json: { data: CLASSIC_LEVELS, release_waiting: false } };
      if (path === `/containers/${MOVE_PLAN.id}` && method === 'GET') return { json: MOVE_PLAN };
      if (path === '/containers' && query.get('parent_id') === MOVE_PLAN.parent_id) return { json: { data: [MOVE_PLAN], items: [], page: PAGE.page } };
      if (path === '/items:query' && body?.scope?.container_id === MOVE_PLAN.id) {
        // A tree a filter narrows arrives whole, with the ancestors of what it keeps.
        const rows = body.with_ancestors ? CLASSIC : CLASSIC.filter((row) => row.parent_id === null);
        return { json: { data: rows, groups: [], page: PAGE.page, total: rows.length } };
      }
      return undefined;
    },
  });
  t.after(walk.close);
  const { page } = walk;
  await page.goto(`${served.origin}/collections/${MOVE_PLAN.id}`);
  await page.locator('[data-opener="view"]:visible').click();
  await page.locator('[data-view-panel]').getByRole('combobox', { name: 'What is seen' }).click();
  await page.keyboard.type('is: open ');
  await page.keyboard.press('Escape');
  await page.getByRole('link', { name: 'Collect the signatures', exact: true }).waitFor({ timeout: 10_000 });
  const rows = await page.locator('.task-row').evaluateAll((all) => all.map((row) => `${row.querySelector('.number')?.textContent?.trim()} ${row.querySelector('a')?.textContent?.trim()}`));
  assert.deepEqual(rows, [
    '1 Preparation', '1.1 Lease and layout', '1.1.1 Sign the lease', '1.1.1.1 Collect the signatures', '1.2 Order the furniture', '2 The move',
  ], 'each row its outline number by its place among its siblings');
  assert.deepEqual(walk.errors(), []);
});
