// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Today's product bands (user-experience.md §3.3, UC-WRK-34 check 8): *Needs your answer* where
// the service desk is on, *Waiting for your yes* with its approvals where Workflows is on, with or
// without the desk (UC-WRK-50 check 15) - and with page reviews where pages are on -, *Time today*
// where time is on, *Sprint* where planning is on, each fed by its product's own read, and none -
// nor its read - where the module is off. Walked at desk and phone width, light and dark.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { PERMISSIONS, fallback, modulesAt } from './fixture.mjs';
import { serve } from './serve.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');

const ACCOUNT = { id: '01a0e2e0-0000-7000-8000-0000000000b1', kind: 'USER', display_name: 'Band Walker', email: 'bands@example.invalid', status: 'ACTIVE', locale: 'en', timezone: 'UTC', onboarding_completed_at: '2026-09-01T00:00:00Z' };
const HUB = { id: '01a0e2e0-0000-7000-8000-0000000000b2', type: 'HUB', parent_id: null, name: 'Operations', order_key: 'a0', version: 1 };
const PAGE = { data: [], items: [], page: { next_cursor: null, has_more: false } };
const ENTRY = '01a0e2e0-0000-7000-8000-0000000000b3';
const APPROVAL = {
  id: '01a0e2e0-0000-7000-8000-0000000000b4', item_id: ENTRY, item_title: 'New laptop for the design team', item_number: 42,
  on_behalf_of: null, workflow: 'purchase', step: 'Budget', item_version: 3, state: 'PENDING', current_level: 1,
  levels: [{ rule: 'ANY', count: 1, approvers: [ACCOUNT.id], roles: [], needed: 1 }], decisions: [],
  requested_by: ACCOUNT.id, requested_at: new Date(Date.now() - 3_600_000).toISOString(), decided_at: null, due_at: null, may_decide: true, version: 1,
};
const today = new Date().toISOString().slice(0, 10);
const AGENT = { id: '01a0e2e0-0000-7000-8000-0000000000c1', account_id: null, name: 'Request sorter', purpose: 'Sorts new requests', kind: 'TICKET_TRIAGE', owner_id: ACCOUNT.id, status: 'ACTIVE' };
const act = (n, kind) => ({ id: `01a0e2e0-0000-7000-8000-0000000000d${n}`, agent_id: AGENT.id, use_case: 'UpdateItem', class: kind, input: {}, status: 'PENDING', decided_by: null, decided_at: null, code: '', created_at: new Date(Date.now() - 600_000).toISOString() });
const ACTS = [act(1, 'REVERSIBLE'), act(2, 'IRREVERSIBLE')];

const HOUR = 3_600_000;
const DESK_ENTRY = { id: '01a0e2e0-0000-7000-8000-0000000000e1', title: 'Printer on floor 3 jams', type: 'TASK', version: 1, collection_id: '01a0e2e0-0000-7000-8000-0000000000e2', completion: { is_completed: false } };
const SLA_GOAL = {
  goal: 'RESOLUTION', kind: 'SLA', policy_key: 'standard', assignee_group: null, standing: 'RUNNING', target_seconds: 28_800,
  armed_at: new Date(Date.now() - 6 * HOUR).toISOString(), due_at: new Date(Date.now() + 2 * HOUR).toISOString(), at_risk_at: null, met_at: null, breached_at: null,
};
const REVIEW = {
  id: '01a0e2e0-0000-7000-8000-0000000000e3', hub_id: HUB.id, parent_id: null, title: 'On-call handbook', icon: '', order_key: 'a0', template: false,
  owner_id: ACCOUNT.id, verified_until: '2026-10-01T00:00:00Z', verified_at: '2026-07-01T00:00:00Z', verified_by: ACCOUNT.id, due_for_review: true,
  archived: false, restricted: false, daily_for: null, trashed_at: null, updated_at: '2026-09-01T00:00:00Z', version: 1,
};
const day = (offset) => new Date(Date.now() + offset * 24 * HOUR).toISOString().slice(0, 10);
const SPRINT = {
  id: '01a0e2e0-0000-7000-8000-0000000000e4', collection_id: '01a0e2e0-0000-7000-8000-0000000000e5', name: 'Sprint 12', goal: '',
  start_on: day(-4), end_on: day(5), state: 'ACTIVE', unit: 'POINTS', committed_value: 20, committed_count: 6, completed_value: 8, completed_count: 2,
  started_at: `${day(-4)}T08:00:00Z`, closed_at: null, version: 2,
};
// A second hub whose entry breaks sooner than the first hub's (§3.3: nearest first across hubs).
const HUB_2 = { id: '01a0e2e0-0000-7000-8000-0000000000b5', type: 'HUB', parent_id: null, name: 'Facilities', order_key: 'a1', version: 1 };
const SOONER = { ...DESK_ENTRY, id: '01a0e2e0-0000-7000-8000-0000000000e6', title: 'Door to the lab will not lock', collection_id: '01a0e2e0-0000-7000-8000-0000000000e7' };
const SOONER_GOAL = { ...SLA_GOAL, due_at: new Date(Date.now() + HOUR / 2).toISOString() };
const BURNDOWN = [0, 1, 2, 3, 4].map((n) => ({ day: day(n - 4), remaining: 20 - 3 * n, scope: 20, ideal: 20 - 2 * n }));

function stubFor({ modulesOn, asked, decided, twoHubs = false }) {
  const hubs = twoHubs ? [HUB, HUB_2] : [HUB];
  return async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname;
    if (path.endsWith('/api/v1/items:query') && JSON.stringify(request.postDataJSON()?.filter ?? {}).includes('sla_due')) {
      asked.push('desk');
      // UC-WRK-34 check 8: what the reader holds, or what nobody holds yet in their groups' queue.
      const filter = JSON.stringify(request.postDataJSON().filter);
      if (!filter.includes('{"op":"EQ","field":"assignee_id","value":"@me"}') || !filter.includes('{"op":"EQ","field":"group_queue_of","value":"@me"}')) asked.push('desk without the group queue');
      const rows = request.postDataJSON()?.scope?.container_id === HUB_2.id ? [SOONER] : [DESK_ENTRY];
      return route.fulfill({ json: { data: rows, page: { next_cursor: null, has_more: false } } });
    }
    if (path.endsWith(`/api/v1/items/${DESK_ENTRY.id}/sla`)) return route.fulfill({ json: { data: [SLA_GOAL] } });
    if (path.endsWith(`/api/v1/items/${SOONER.id}/sla`)) return route.fulfill({ json: { data: [SOONER_GOAL] } });
    if (path.endsWith(`/api/v1/containers/${HUB_2.id}/modules`)) return route.fulfill({ json: modulesAt(modulesOn) });
    if (path.endsWith(`/api/v1/containers/${HUB.id}/modules`)) return route.fulfill({ json: modulesAt(modulesOn) });
    if (path.endsWith(`/api/v1/hubs/${HUB.id}/pages`)) {
      asked.push('pages');
      return route.fulfill({ json: { data: [REVIEW] } });
    }
    if (path.endsWith('/api/v1/sprints')) {
      asked.push('sprints');
      return route.fulfill({ json: { data: [{ sprint: SPRINT, hub_id: HUB.id, my_entries: 3 }] } });
    }
    if (path.endsWith(`/api/v1/sprints/${SPRINT.id}`)) return route.fulfill({ json: { sprint: SPRINT, entries: [], burndown: BURNDOWN } });
    if (path.endsWith('/api/v1/stream')) return route.fulfill({ status: 200, contentType: 'text/event-stream', body: 'retry: 3600000\n\n' });
    if (path.endsWith('/api/v1/sync:snapshot')) {
      const records = hubs.map((hub) => JSON.stringify({ op: 'UPSERT', entity: 'container', entity_id: hub.id, container_id: null, payload: hub }));
      return route.fulfill({ status: 200, contentType: 'application/x-ndjson', body: `${records.join('\n')}\n{"cursor":"c-e2e"}\n` });
    }
    if (path.endsWith('/api/v1/sync:pull')) return route.fulfill({ json: { changes: [], cursor: 'c-e2e', has_more: false, tombstone_window_days: 90 } });
    if (path.endsWith('/api/v1/accounts/me')) return route.fulfill({ json: ACCOUNT });
    if (path.endsWith('/api/v1/meta/capabilities')) {
      return route.fulfill({ json: { product_version: '0.9.0', api_version: 'v1', tenancy_mode: 'single', item_types: [], supported_locales: [{ locale: 'en', direction: 'ltr' }], workspace_permissions: PERMISSIONS.OWNER, modules_on: modulesOn } });
    }
    if (path.endsWith('/api/v1/approvals')) {
      asked.push('approvals');
      return route.fulfill({ json: { data: decided.length > 0 ? [] : [APPROVAL] } });
    }
    if (path.endsWith(`/api/v1/approvals/${APPROVAL.id}:decide`)) {
      decided.push(request.postDataJSON());
      return route.fulfill({ json: { ...APPROVAL, state: 'APPROVED', may_decide: false } });
    }
    if (path.endsWith('/api/v1/agent-requests')) {
      asked.push('agent-requests');
      return route.fulfill({ json: { data: ACTS.filter((each) => !decided.some((d) => d.act === each.id)) } });
    }
    const deciding = /\/api\/v1\/agent-requests\/([^/]+):decide$/.exec(path);
    if (deciding) {
      decided.push({ act: deciding[1], ...request.postDataJSON() });
      return route.fulfill({ json: { ...ACTS.find((each) => each.id === deciding[1]), status: 'DECLINED' } });
    }
    if (path.endsWith('/api/v1/agents')) {
      asked.push('agents');
      return route.fulfill({ json: { data: [AGENT] } });
    }
    if (path.endsWith('/api/v1/timer')) {
      asked.push('timer');
      return route.fulfill({ json: { running: true, entry_id: ENTRY, work_type: 'dev', note: '', billable: false, started_at: new Date(Date.now() - 25 * 60_000).toISOString(), elapsed_minutes: 25 } });
    }
    if (/\/api\/v1\/timesheets\/\d{4}-\d{2}-\d{2}$/.test(path)) {
      asked.push('week');
      const week_start = path.slice(-10);
      return route.fulfill({ json: { account_id: ACCOUNT.id, week_start, state: 'OPEN', submitted_minutes: 0, submitted_at: null, decided_at: null, decided_by: null, reason: '', version: 1, records: [], days: [{ day: today, minutes: 150, locked: false }], minutes: 630 } });
    }
    if (path.endsWith('/api/v1/containers') && url.searchParams.get('type') === 'HUB') return route.fulfill({ json: { ...PAGE, data: hubs } });
    if (path.endsWith('/api/v1/containers')) return route.fulfill({ json: { ...PAGE, data: [] } });
    return fallback(route, request, path);
  };
}

/** The sidebar's *Waiting for your yes*, whose figure counts what waits (the navigation concept, §2.2). */
const waitingRowOf = (page) => page.locator('aside.sidenav ul.foryou li').filter({ hasText: 'Waiting for your yes' });

const served = await serve(DIST);
test.after(() => served.close());

async function open(browser, { width, scheme = 'light', modulesOn, twoHubs = false }) {
  const asked = [];
  const decided = [];
  const context = await browser.newContext({ viewport: { width, height: 900 }, colorScheme: scheme, timezoneId: 'UTC' });
  await context.route('**/api/v1/**', stubFor({ modulesOn, asked, decided, twoHubs }));
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  const failures = [];
  page.on('pageerror', (error) => failures.push(String(error)));
  await page.goto(`${served.origin}/`);
  await page.getByRole('heading', { name: /^(Good morning|Hello|Good evening)/u, level: 1 }).waitFor({ state: 'attached', timeout: 15_000 });
  // A phone shows *Your day* or the overview (work-surface §7): the bands are the overview's.
  if (width < 600) await page.getByRole('tab', { name: 'Overview' }).click();
  return { page, failures, asked, decided, close: () => context.close() };
}

// The scheme changes no row or box asserted here: each width once, in one of them. The desk is
// never on without Workflows, which holds the approvals (`Key.Needs` in `module/Module.go`).
for (const [width, scheme] of [[1280, 'light'], [375, 'dark']]) {
  test(`chromium ${width} px, ${scheme}: the desk's and time's bands stand on Today where they are on`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, failures, decided, close } = await open(browser, { width, scheme, modulesOn: ['SERVICE_DESK', 'WORKFLOWS', 'TIME'] });
    t.after(close);

    // The approval waits in *Needs you*, one row and one act; the card counts it.
    const yes = page.getByRole('region', { name: 'Needs you' });
    await yes.getByText('#42 New laptop for the design team').waitFor({ timeout: 10_000 });
    assert.equal(await yes.getByRole('link', { name: '#42 New laptop for the design team' }).getAttribute('href'), `/items/${ENTRY}`);

    // *Time today* is a card: the day's figure, the week, the running timer, and its act Stop.
    const time = page.getByRole('region', { name: 'Time today' });
    await time.getByText('2:30').waitFor({ timeout: 10_000 });
    const words = (await time.textContent()) ?? '';
    assert.match(words, /of 10:30 this week · timer running/u, words);
    assert.equal(await time.getByRole('button', { name: 'Stop' }).count(), 1, words);

    const scroll = await page.evaluate(() => ({ width: document.documentElement.scrollWidth, viewport: window.innerWidth }));
    assert.equal(scroll.width, scroll.viewport, `the page scrolls sideways (${scroll.width} of ${scroll.viewport})`);

    // *Waiting for your yes* in the sidebar carries the band's count at desk width (the navigation
    // concept, §2.2); the phone's bar draws marks only.
    const waitingRow = waitingRowOf(page);
    if (width >= 1280) await waitingRow.filter({ has: page.locator('.figure', { hasText: /^1$/u }) }).waitFor({ timeout: 10_000 });

    // Accepted at the row: one decision sent, and the band goes once nothing waits.
    await yes.getByRole('button', { name: 'Approve' }).click();
    for (let tries = 0; tries < 50 && decided.length === 0; tries++) await page.waitForTimeout(100);
    assert.deepEqual(decided.map((each) => each.verdict), ['APPROVE']);
    await yes.getByText('#42 New laptop for the design team').waitFor({ state: 'detached', timeout: 10_000 });
    if (width >= 1280) await waitingRow.locator('.figure').waitFor({ state: 'detached', timeout: 5_000 }).catch(() => assert.fail('the count stays once nothing waits'));
    assert.deepEqual(failures, []);
  });
}

// Approvals are Workflows': without the desk the approval waits on Today and the row counts it.
test('chromium 1280 px: with Workflows on and the desk off, the approval waits on Today (UC-WRK-50 check 15)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, asked, close } = await open(browser, { width: 1280, modulesOn: ['WORKFLOWS'] });
  t.after(close);
  const yes = page.getByRole('region', { name: 'Needs you' });
  await yes.getByText('#42 New laptop for the design team').waitFor({ timeout: 10_000 });
  await waitingRowOf(page).filter({ has: page.locator('.figure', { hasText: /^1$/u }) }).waitFor({ timeout: 10_000 });
  assert.equal(asked.includes('desk'), false, 'the desk was asked while it is off');
  assert.deepEqual(failures, []);
});

test('chromium 1280 px: with the products off, Today draws no product band and asks no product read', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, asked, close } = await open(browser, { width: 1280, modulesOn: ['GOALS'] });
  t.after(close);
  await page.waitForLoadState('networkidle');
  for (const band of ['Needs your answer', 'Waiting for your yes', 'Time today', 'Needs you']) {
    assert.equal(await page.getByRole('region', { name: band }).count(), 0, band);
  }
  assert.deepEqual(asked, [], 'a read of a module that is off was sent');
  assert.deepEqual(failures, []);
});

// §3.3: where agents are on, their held acts wait in the same band; one that cannot be undone is
// approved only where its preview is read, so its row offers Decline alone.
for (const [width, scheme] of [[1280, 'dark'], [375, 'light']]) {
  test(`chromium ${width} px, ${scheme}: an agent's held acts wait for the reader's yes on Today`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, failures, decided, close } = await open(browser, { width, scheme, modulesOn: ['AGENTS'] });
    t.after(close);
    const yes = page.getByRole('region', { name: 'Needs you' });
    await yes.waitFor({ timeout: 10_000 });
    const reversible = yes.locator(`[data-held-act="${ACTS[0].id}"]`);
    const irreversible = yes.locator(`[data-held-act="${ACTS[1].id}"]`);
    await irreversible.waitFor({ timeout: 10_000 });
    assert.equal(await reversible.getByRole('link', { name: 'Request sorter asks before acting' }).getAttribute('href'), `/agents?tab=requests&agent=${ACTS[0].agent_id}`);
    assert.equal(await reversible.getByRole('button', { name: 'Approve and do it' }).count(), 1);
    assert.equal(await irreversible.getByRole('button', { name: 'Approve and do it' }).count(), 0, 'an act that cannot be undone is approved from the row');
    const scroll = await page.evaluate(() => ({ width: document.documentElement.scrollWidth, viewport: window.innerWidth }));
    assert.equal(scroll.width, scroll.viewport, `the page scrolls sideways (${scroll.width} of ${scroll.viewport})`);
    await irreversible.getByRole('button', { name: 'Decline' }).click();
    for (let tries = 0; tries < 50 && decided.length === 0; tries++) await page.waitForTimeout(100);
    assert.deepEqual(decided, [{ act: ACTS[1].id, approve: false }]);
    await irreversible.waitFor({ state: 'detached', timeout: 10_000 });
    assert.deepEqual(failures, []);
  });
}

// §3.3: the desk entries on the reader with an SLA running, the pages waiting for their review and
// the running sprint they are in, each where its product is on.
// The scheme changes no row or box asserted here: each width once, in one of them.
for (const [width, scheme] of [[1280, 'light'], [375, 'dark']]) {
  test(`chromium ${width} px, ${scheme}: Needs your answer, a page review and the Sprint stand on Today`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, failures, asked, close } = await open(browser, { width, scheme, modulesOn: ['SERVICE_DESK', 'WORKFLOWS', 'KNOWLEDGE', 'PLANNING'] });
    t.after(close);

    const desk = page.getByRole('region', { name: 'Needs you' });
    await desk.getByRole('link', { name: DESK_ENTRY.title }).waitFor({ timeout: 10_000 });
    assert.equal(await desk.getByRole('link', { name: DESK_ENTRY.title }).getAttribute('href'), `/items/${DESK_ENTRY.id}`);
    await desk.getByText(/left/u).first().waitFor({ timeout: 10_000 });
    assert.equal(await desk.locator(`[data-desk-entry="${DESK_ENTRY.id}"]`).getByRole('button', { name: 'Reply' }).count(), 1);

    const yes = desk;
    assert.equal(await yes.getByRole('link', { name: `Review ${REVIEW.title}` }).getAttribute('href'), `/pages/${REVIEW.id}`);
    // *Waiting for your yes* counts the review with the approval, as the band does: two.
    if (width >= 1280) await waitingRowOf(page).filter({ has: page.locator('.figure', { hasText: /^2$/u }) }).waitFor({ timeout: 10_000 });

    // The sprint stands under *Needs you*, the whole card the way to it.
    const sprint = page.getByRole('region', { name: SPRINT.name });
    await sprint.waitFor({ timeout: 10_000 });
    assert.equal(await sprint.getByRole('link', { name: SPRINT.name }).count(), 1);
    await sprint.getByText(/3 of your entries/u).waitFor({ timeout: 10_000 });
    const words = (await sprint.textContent()) ?? '';
    assert.match(words, /6 days left/u, words);
    await sprint.getByRole('img', { name: /^Burndown: 8 points left/u }).waitFor({ timeout: 10_000 });
    assert.match((await sprint.textContent()) ?? '', /12 of 20 points done/u);
    // The chart says its axes - the top value and nothing, the first and the last day - and its
    // lines stay inside the frame, a line along the top included.
    const axis = (await sprint.locator('[data-burndown]').innerText()).replace(/\s+/gu, ' ');
    const said = (date) => new Intl.DateTimeFormat('en', { dateStyle: 'medium', timeZone: 'UTC' }).format(Date.parse(`${date}T00:00:00Z`));
    for (const word of ['20', '0', said(SPRINT.start_on), said(SPRINT.end_on)]) assert.ok(axis.includes(word), `the axis does not say ${word}: ${axis}`);
    const inside = await sprint.locator('svg polyline:not(.axis)').evaluateAll((lines) => lines.every((line) => {
      const frame = line.ownerSVGElement.getBoundingClientRect();
      const box = line.getBoundingClientRect();
      return box.top >= frame.top + 1 && box.bottom <= frame.bottom - 1;
    }));
    assert.ok(inside, 'a burndown line touches the edge of its frame');

    for (const read of ['desk', 'pages', 'sprints']) assert.ok(asked.includes(read), `${read} was not read`);
    assert.ok(!asked.includes('desk without the group queue'), 'Needs your answer did not ask for the groups\' queue');
    const scroll = await page.evaluate(() => ({ width: document.documentElement.scrollWidth, viewport: window.innerWidth }));
    assert.equal(scroll.width, scroll.viewport, `the page scrolls sideways (${scroll.width} of ${scroll.viewport})`);
    assert.deepEqual(failures, []);
  });
}

// §3.3: *Needs your answer* across hubs is nearest first - the second hub's entry, due sooner, stands
// above the first hub's, although the navigation draws the first hub first.
test('chromium 1280 px: Needs your answer puts the entry due soonest first across hubs', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser, { width: 1280, modulesOn: ['SERVICE_DESK', 'WORKFLOWS'], twoHubs: true });
  t.after(close);
  const desk = page.getByRole('region', { name: 'Needs you' });
  await desk.getByRole('link', { name: DESK_ENTRY.title }).waitFor({ timeout: 10_000 });
  await desk.getByRole('link', { name: SOONER.title }).waitFor({ timeout: 10_000 });
  for (let tries = 0; tries < 50; tries++) {
    const titles = (await desk.getByRole('link').allTextContents()).map((title) => title.trim());
    if (titles.indexOf(SOONER.title) === 0) break;
    await page.waitForTimeout(100);
  }
  const titles = (await desk.getByRole('link').allTextContents()).map((title) => title.trim());
  assert.deepEqual(titles.filter((title) => title === SOONER.title || title === DESK_ENTRY.title), [SOONER.title, DESK_ENTRY.title]);
  assert.deepEqual(failures, []);
});
