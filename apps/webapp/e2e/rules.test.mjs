// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The rule editor, driven the way a person drives it: a card moved by drag and by keyboard
// and the stored order asserted on the write that leaves; a trigger let go on a gap refused with
// its sentence; and the phone-width layout, where the details come to the canvas as a sheet and a
// branch shows one arm at a time. Chromium only: the browser's own drag and drop is what the
// editor uses, and Playwright drives it there; the layout has no engine-specific part.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { PERMISSIONS, fallback, unstubbedSoFar } from './fixture.mjs';
import { serve } from './serve.mjs';
import { describedBy } from './several.mjs';
import { choose, chosenLabel, chosenValue, labelsOffered } from './choose.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');

const ACCOUNT = { id: '01a0e2e0-0000-7000-8000-000000000001', kind: 'USER', display_name: 'Rule Walker', email: 'rules@example.invalid', status: 'ACTIVE', locale: 'en', onboarding_completed_at: '2026-09-01T00:00:00Z' };
const HUB = { id: '01a0e2e0-0000-7000-8000-000000000002', type: 'HUB', parent_id: null, name: 'Marketing', order_key: 'a0', version: 1 };
const COLLECTION = { id: '01a0e2e0-0000-7000-8000-000000000003', type: 'COLLECTION', parent_id: HUB.id, name: 'Q4 campaign', order_key: 'a0', version: 1 };
const SERVICE_ACCOUNT = { id: '01a0e2e0-0000-7000-8000-000000000004', display_name: 'Automation', kind: 'SERVICE' };
const LABELS = [
  { id: '01a0e2e0-0000-7000-8000-000000000005', name: 'Approval', color_token: 'blue' },
  { id: '01a0e2e0-0000-7000-8000-000000000006', name: 'Escalated', color_token: 'red' },
];
const RULE = {
  id: '01a0e2e0-0000-7000-8000-000000000010',
  name: 'Escalate overdue approvals',
  scope: { type: 'HUB', id: HUB.id },
  enabled: true,
  run_as: SERVICE_ACCOUNT.id,
  trigger: { kind: 'EVENT', event_type: 'de.hubtask.work.item.overdue.v1' },
  conditions: [{ expr: "item.type == 'TASK'" }],
  actions: [
    { kind: 'ADD_LABEL', params: { label_id: LABELS[1].id } },
    {
      // The arms inside params: what the kind takes, and where the domain reads them.
      kind: 'BRANCH',
      params: {
        condition: 'has(item.due_at)',
        then: [{ kind: 'ADD_COMMENT', params: { body: 'Overdue' } }],
        else: [{ kind: 'WAIT', params: { duration: 'P1D' } }, { kind: 'STOP' }],
      },
    },
    { kind: 'SEND_WEBHOOK', params: { subscription_id: '01a0e2e0-0000-7000-8000-000000000007' } },
  ],
  throttle: { max_runs_per_hour: 100 },
  on_error: 'CONTINUE',
  failure_count: 0,
  version: 2,
  created_by: ACCOUNT.id,
  created_at: '2026-09-01T00:00:00Z',
  updated_at: '2026-09-01T00:00:00Z',
  findings: [],
  last_run: { at: '2026-09-20T15:00:00Z', status: 'SUCCEEDED' },
};
const MANIFEST = {
  product_version: '0.9.0', api_version: 'v1', tenancy_mode: 'single',
  item_types: [{ type: 'TASK', capabilities: ['COMPLETION'], allowed_child_types: [], max_depth: 3 }],
  supported_locales: [{ locale: 'en', direction: 'ltr' }],
  query_fields: [], view_layouts: ['LIST'], roles: [], limits: {}, features: {},
  // The workspace's owner: the rules are the administration's, which only they reach.
  workspace_permissions: PERMISSIONS.OWNER,
  event_types: ['de.hubtask.work.item.created.v1', 'de.hubtask.work.item.overdue.v1'],
  automation: {
    triggers: ['EVENT', 'SCHEDULE', 'RELATIVE_DATE', 'INBOUND_WEBHOOK', 'MANUAL', 'JUMBLE_ENTRY'],
    actions: ['ADD_COMMENT', 'ADD_LABEL', 'CREATE_ACCESS_TOKEN', 'SEND_WEBHOOK'],
    action_fields: {
      CREATE_ACCESS_TOKEN: [],
      ADD_COMMENT: [
        { name: 'id', kind: 'id', required: false, rule: false },
        { name: 'item_id', kind: 'id', required: true },
        { name: 'body', kind: 'string', required: true },
        { name: 'remind_at', kind: 'string', required: false, format: 'date-time' },
      ],
      ADD_LABEL: [{ name: 'item_id', kind: 'id', required: true }, { name: 'label_id', kind: 'id', required: true }],
      SEND_WEBHOOK: [{ name: 'subscription_id', kind: 'id', required: true }],
    },
  },
};
/** What a signed-out reader is answered: nothing held on the workspace, no action's declarations. */
const SIGNED_OUT_MANIFEST = {
  ...MANIFEST,
  workspace_permissions: undefined,
  automation: { ...MANIFEST.automation, action_fields: {}, action_summaries: {} },
};
const TOKENS = {
  token_type: 'Bearer', access_token: 'e2e-access', refresh_token: 'e2e-refresh',
  access_token_expires_at: '2099-01-01T00:00:00Z', refresh_token_expires_at: '2099-01-01T00:00:00Z',
};
const PAGE = { data: [], items: [], page: { next_cursor: null, has_more: false } };

const ITEM = { id: '01a0e2e0-0000-7000-8000-000000000020', type: 'TASK', title: 'Campaign approval Q4', collection_id: COLLECTION.id, order_key: 'a0', version: 1 };

/**
 * What the dry run answers for a sample about the entry, for the definition the probe sends - the
 * canvas's, with the webhook moved up: the gate held, the branch went the other way.
 */
const TEST_HELD = {
  matched: true,
  condition_results: [{ index: 0, matched: true }],
  actions: [
    { path: '0', kind: 'ADD_LABEL', would_run: true },
    { path: '1', kind: 'SEND_WEBHOOK', would_run: true },
    { path: '2', kind: 'BRANCH', would_run: true, matched: false },
    { path: '2/then/0', kind: 'ADD_COMMENT', would_run: false },
    { path: '2/else/0', kind: 'WAIT', would_run: true },
    { path: '2/else/1', kind: 'STOP', would_run: true },
  ],
};
const TEST_NOT_HELD = { matched: false, condition_results: [{ index: 0, matched: false }], actions: [] };
const RUNS = [
  { id: '01a0e2e0-0000-7000-8000-000000000031', rule_id: RULE.id, trigger: 'EVENT', status: 'SUCCEEDED', started_at: '2026-09-20T14:32:00Z', causation_depth: 1, condition_results: [{ index: 0, matched: true }], action_results: [{ index: 0, kind: 'ADD_LABEL', path: '0', status: 'SUCCEEDED' }, { index: 1, kind: 'BRANCH', path: '1', matched: true, status: 'SUCCEEDED' }, { index: 2, kind: 'ADD_COMMENT', path: '1/then/0', status: 'SUCCEEDED' }, { index: 3, kind: 'SEND_WEBHOOK', path: '2', status: 'SUCCEEDED' }] },
  { id: '01a0e2e0-0000-7000-8000-000000000032', rule_id: RULE.id, trigger: 'EVENT', status: 'FAILED', started_at: '2026-09-20T13:05:00Z', causation_depth: 1, condition_results: [{ index: 0, matched: true }], action_results: [{ index: 0, kind: 'ADD_LABEL', path: '0', status: 'FAILED', error_code: 'labels.not_found' }] },
  { id: '01a0e2e0-0000-7000-8000-000000000033', rule_id: RULE.id, trigger: 'EVENT', status: 'SKIPPED', started_at: '2026-09-19T20:16:00Z', causation_depth: 1, condition_results: [{ index: 0, matched: false }], action_results: [] },
];

/** A rule somebody starts: the one *Start now* starts (UC-AUT-03). */
const MANUAL = { ...RULE, id: '01a0e2e0-0000-7000-8000-000000000012', name: 'Close the month', trigger: { kind: 'MANUAL' } };
/** A second rule, as the check found it: a label gone, and an action kind this version no longer serves. */
const STALE = {
  ...RULE,
  id: '01a0e2e0-0000-7000-8000-000000000011',
  name: 'Flag blocked work',
  enabled: false,
  last_run: null,
  // A stop with a step stored after it: the server accepts the shape, the run never reaches it.
  actions: [{ kind: 'ADD_LABEL', params: { label_id: '01a0e2e0-0000-7000-8000-0000000000ff' } }, { kind: 'STOP' }, { kind: 'ADD_ATTACHMENT_FROM_URL' }, { kind: 'ADD_COMMENT', params: {} }],
  findings: [
    { level: 'ATTENTION', path: '/run_as', code: 'automation.finding.runner_without_role', params: { account_id: RULE.run_as, scope: 'TENANT' } },
    { level: 'ATTENTION', path: '/actions/0/params/label_id', code: 'automation.finding.reference_gone', params: { kind: 'label', id: '01a0e2e0-0000-7000-8000-0000000000ff' } },
    { level: 'ATTENTION', path: '/actions/3/params/body', code: 'automation.finding.parameter_missing', params: { kind: 'ADD_COMMENT', parameter: 'body' } },
    { level: 'BROKEN', path: '/actions/2/kind', code: 'automation.finding.action_unknown', params: { kind: 'ADD_ATTACHMENT_FROM_URL' } },
  ],
  checked_at: '2026-09-20T15:00:00Z',
};

/** The API at the network edge, and a place the last write's body is kept for the assertions. */
function stubFor(written, tested = TEST_HELD, listed = [RULE, STALE]) {
  return async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname;
    if (path.endsWith('/api/v1/stream')) return route.abort();
    if (path.endsWith('/api/v1/sync:snapshot')) {
      const record = JSON.stringify({ op: 'UPSERT', entity: 'container', entity_id: HUB.id, container_id: null, payload: HUB });
      return route.fulfill({ status: 200, contentType: 'application/x-ndjson', body: `${record}\n{"cursor":"c-e2e"}\n` });
    }
    if (path.endsWith('/api/v1/sync:pull')) return route.fulfill({ json: { changes: [], cursor: 'c-e2e', has_more: false, tombstone_window_days: 90 } });
    if (path.endsWith('/api/v1/meta/capabilities')) return route.fulfill({ json: MANIFEST });
    if (path.endsWith('/api/v1/accounts/me')) return route.fulfill({ json: ACCOUNT });
    if (path.endsWith('/api/v1/containers') && url.searchParams.get('type') === 'HUB') return route.fulfill({ json: { ...PAGE, data: [HUB] } });
    if (path.endsWith('/api/v1/containers')) return route.fulfill({ json: { ...PAGE, data: [COLLECTION] } });
    if (path.endsWith('/labels')) return route.fulfill({ json: LABELS });
    if (path.endsWith('/buckets')) return route.fulfill({ json: [] });
    if (path.endsWith('/api/v1/auth/service-accounts')) return route.fulfill({ json: [SERVICE_ACCOUNT] });
    if (path.endsWith('/api/v1/integrations/webhooks')) return route.fulfill({ json: [] });
    if (path.endsWith(`/api/v1/automation/rules/${RULE.id}`) && request.method() === 'PATCH') {
      written.push(request.postDataJSON());
      return route.fulfill({ json: { ...RULE, ...request.postDataJSON(), version: RULE.version + written.length } });
    }
    if (path.endsWith('/api/v1/automation/rules')) return route.fulfill({ json: { ...PAGE, data: listed } });
    if (path.endsWith(':trigger') && request.method() === 'POST') {
      written.push({ triggered: path });
      return route.fulfill({ status: 202, json: { run_id: '01a0e2e0-0000-7000-8000-0000000000aa', rule_id: MANUAL.id } });
    }
    if (path.endsWith('/api/v1/automation/rules:check')) {
      written.push({ check: true });
      return route.fulfill({ json: { data: [RULE, STALE] } });
    }
    if (path.endsWith('/api/v1/automation/rules:test')) {
      written.push(request.postDataJSON());
      return route.fulfill({ json: tested });
    }
    if (path.endsWith('/api/v1/automation/runs')) {
      // The column's unnarrowed read for its *n failed* figure is the frame's, not the editor's.
      if (url.searchParams.size === 0) return route.fulfill({ json: { ...PAGE, data: [] } });
      written.push({ runs: Object.fromEntries(url.searchParams) });
      return route.fulfill({ json: { ...PAGE, data: RUNS } });
    }
    if (path.endsWith('/api/v1/search')) return route.fulfill({ json: { data: [ITEM], items: [ITEM], page: { next_cursor: null, has_more: false } } });
    if (path.endsWith('/api/v1/quotas')) return route.fulfill({ json: [{ quota: 'automation_runs_per_hour', limit: 500, used: 34, ratio: 0.068 }] });
    // The frame's own reads, in the shapes the API answers them, and a record of anything this
  // walk never prepared: a guess nobody notices is what `fallback` exists to prevent.
  return fallback(route, route.request(), path);
  };
}

const served = await serve(DIST);
test.after(() => served.close());

/** The panel's Blocks tab, opened: where every block is dragged or clicked from (automation.md §1.5). */
async function openBlocks(page) {
  await page.locator('aside.inspector').getByRole('tab', { name: 'Blocks' }).click();
  const blocks = page.locator('aside.inspector [data-blocks]');
  await blocks.waitFor();
  return blocks;
}

async function open(browser, written, viewport, tested) {
  const context = await browser.newContext({ viewport });
  await context.route('**/api/v1/**', stubFor(written, tested));
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/administration/rules/${RULE.id}`);
  await page.locator('[data-card="2"]').waitFor();
  return page;
}

test('chromium: a card moves by keyboard and by drag, and the write carries the new order', async (t) => {
  const browser = await sharedChromium(t);
  const written = [];
  const page = await open(browser, written, { width: 1400, height: 900 });

  // The three cards of the chain, in the order the fixture stores them.
  const titles = async () => page.locator('[data-canvas] [data-card="0"] .title, [data-canvas] [data-card="1"] .title, [data-canvas] [data-card="2"] .title').allTextContents();
  assert.deepEqual(await titles(), ['Add a label', 'Branch', 'Deliver to a webhook']);

  // By drag: the second card onto the gap at the top of the chain. Source and target are both in
  // view: the browser's own drag does not survive a scroll between the two.
  await page.locator('[data-card="1"] .kind').dragTo(page.locator('.gap[data-list=""][data-index="0"] [data-slot]'));
  await page.waitForTimeout(200);
  assert.deepEqual(await titles(), ['Branch', 'Add a label', 'Deliver to a webhook']);

  // By keyboard: the last card's "move up" tool, reached by focus, does what a drag would.
  await page.locator('[data-card="2"] button[aria-label="Move up"]').focus();
  await page.keyboard.press('Enter');
  assert.deepEqual(await titles(), ['Branch', 'Deliver to a webhook', 'Add a label']);

  // The write carries the order the canvas shows.
  await page.getByRole('button', { name: 'Save the rule' }).click();
  await page.waitForFunction(() => document.querySelector('[data-canvas]') !== null);
  await page.waitForTimeout(500);
  const patches = written.filter((body) => body.actions);
  assert.equal(patches.length, 1, 'one PATCH left');
  assert.deepEqual(patches[0].actions.map((action) => action.kind), ['BRANCH', 'SEND_WEBHOOK', 'ADD_LABEL']);
  assert.deepEqual(patches[0].actions[0].params.then.map((action) => action.kind), ['ADD_COMMENT']);
  // And the check right after it: the write leaves the rule unchecked, and the writer is told at
  // the card whether the repair held rather than at the next opening of the list.
  assert.ok(written.some((body) => body.check), 'the editor checked after the save');
});

test('chromium: the guardrails are the head\'s chip and the Rule tab, and nowhere else', async (t) => {
  const browser = await sharedChromium(t);
  const written = [];
  const page = await open(browser, written, { width: 1400, height: 900 });

  // The canvas draws the run's path and nothing that is not on it (automation.md §1.5).
  assert.equal(await page.locator('[data-canvas] [data-card="guardrails"]').count(), 0, 'no guardrails card on the canvas');

  // The chip says what the card said, and leads to the one place they are set.
  const chip = page.getByRole('button', { name: /^Guardrails/ });
  assert.match(await chip.textContent(), /Carry on|at most 100 runs an hour/);
  await chip.click();
  const panel = page.locator('aside.inspector');
  assert.equal(await panel.locator('[role="tab"][aria-selected="true"]').textContent(), 'Rule');
  await panel.getByLabel("At most this many runs an hour").fill('7');
  await page.waitForTimeout(200);
  assert.match(await chip.textContent(), /at most 7 runs an hour/, 'the chip follows the panel');
});

test('chromium: at the narrowest width beside the panel a selected card keeps its ring, and the background deselects', async (t) => {
  const browser = await sharedChromium(t);
  const written = [];
  // Just above the expanded breakpoint: the canvas and the panel side by side with the least
  // room between them, which is where a content-box card overhung its column (design-system.md §6).
  const page = await open(browser, written, { width: 960, height: 1000 });
  await page.locator('[data-card="0"]').click();

  const room = await page.evaluate(() => {
    const canvas = document.querySelector('.canvas');
    const card = document.querySelector('[data-card="0"]');
    const outer = canvas.getBoundingClientRect();
    const inner = card.getBoundingClientRect();
    return { start: Math.round(inner.left - outer.left), end: Math.round(outer.right - inner.right), clipped: canvas.scrollWidth > canvas.clientWidth };
  });
  assert.ok(room.start >= 4 && room.end >= 4, `the ring has room on both sides: ${JSON.stringify(room)}`);
  assert.equal(room.clipped, false, 'nothing overflows the canvas sideways');

  // The background deselects (automation.md §1.5): the panel leaves Details for Blocks, because what one
  // does after letting a card go is add another.
  const selected = () => page.locator('aside.inspector [role="tablist"][aria-label="Panel"] [role="tab"][aria-selected="true"]').textContent();
  assert.equal(await selected(), 'Details');
  // The canvas's own gutter beside the flow: background, not a card - and not the navigation's
  // width handle, which reaches a little over the canvas's edge to be easy to take.
  const gutter = await page.evaluate(() => {
    const canvas = document.querySelector('.canvas').getBoundingClientRect();
    const card = document.querySelector('[data-card="0"]').getBoundingClientRect();
    const handle = document.querySelector('[role="separator"][aria-orientation="vertical"]')?.getBoundingClientRect();
    const from = Math.max(canvas.left, handle && handle.right <= card.left ? handle.right : canvas.left);
    return { x: Math.round((from + card.left) / 2), y: Math.round(card.top + card.height / 2) };
  });
  await page.mouse.click(gutter.x, gutter.y);
  await page.waitForTimeout(200);
  assert.equal(await page.locator('[data-canvas] .card.selected').count(), 0, 'nothing is selected');
  assert.equal(await selected(), 'Blocks');

  // And Escape from a card does the same, without a pointer.
  await page.locator('[data-card="1"]').click();
  assert.equal(await selected(), 'Details');
  await page.keyboard.press('Escape');
  await page.waitForTimeout(200);
  assert.equal(await page.locator('[data-canvas] .card.selected').count(), 0);
  assert.equal(await selected(), 'Blocks');
});

test('chromium: a deep link into the editor reads each resource once, and only what the first paint needs', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1400, height: 1000 } });
  const seen = [];
  const stub = stubFor([]);
  await context.route('**/api/v1/**', (route) => {
    const url = new URL(route.request().url());
    seen.push(`${route.request().method()} ${url.pathname}${url.search}`);
    return stub(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/administration/rules/new`);
  await page.waitForFunction(() => document.querySelector('[data-canvas]') !== null);
  await page.waitForTimeout(1500);

  // Each GET once, and the labels, buckets, groups, templates and webhooks only when a field of
  // the rule names their kind: reading every subscription twice and every picker's store at once
  // meets the credential's burst on one screen.
  const gets = seen.filter((line) => line.startsWith('GET ') && !line.endsWith('/stream'));
  assert.deepEqual(gets.filter((line, index) => gets.indexOf(line) !== index), [], 'no resource read twice on open');
  for (const path of ['/labels', '/buckets', '/templates', '/groups']) {
    assert.equal(gets.some((line) => line.includes(path)), false, `${path} is not read before a field needs it`);
  }
  // The webhooks are the administration frame's, read once for its column's figure
  // (user-experience.md §7.10); the editor shares that read rather than asking again.
  assert.equal(gets.filter((line) => line.includes('/integrations/webhooks')).length, 1, 'the webhooks are read once, by the frame');
  // The frame's own reads grew by the person's AI notice, their emergency notices and
  // their address notices, each read once per frame (PH-03, PH-05, UC-INS-19), and the
  // administration's by the private hubs, the webhooks and the mailboxes its column counts
  // (user-experience.md §7.10), and its backup targets and schedules, latest runs and open privacy
  // requests for the figures of their rows (the navigation concept §2.6), and Workflows' options,
  // which decide whether the column offers *Levels*, and each hub's modules, whose options in use
  // decide the workspace-wide places an option brings (`optionGates.ts`) - what this bounds is
  // the editor's.
  assert.equal(gets.filter((line) => line.includes('/accounts/me/address-notices')).length, 1, 'the address notices are read once, by the frame');
  assert.equal(gets.filter((line) => line.includes('/tenant/modules/WORKFLOWS/options')).length, 1, 'Workflows\' options are read once, by the frame');
  assert.equal(gets.filter((line) => line.includes(`/containers/${HUB.id}/modules`)).length, 1, 'the hub\'s modules are read once, by the frame');
  assert.ok(gets.length <= 23, `${gets.length} reads on open: ${gets.join(', ')}`);

  // And the canvas meets the content region rather than standing in its padding: standing in it
  // draws a slab of one colour on a page of another, which reads as a border no other screen has.
  // Its start is the navigation's end and its end is the window's.
  const edges = await page.evaluate(() => {
    const editor = document.querySelector('main .editor')?.getBoundingClientRect();
    const nav = document.querySelector('aside.sidenav')?.getBoundingClientRect();
    return editor && nav ? { start: Math.round(editor.left - nav.right), end: Math.round(window.innerWidth - editor.right) } : null;
  });
  assert.deepEqual(edges, { start: 0, end: 0 }, 'the editor stands inside the frame\'s padding');
});

test('chromium: a step\'s form shows what a rule can decide: no plumbing, the run\'s fields in one line, a date as a date', async (t) => {
  const browser = await sharedChromium(t);
  const page = await open(browser, [], { width: 1400, height: 1000 });
  await page.locator('[data-card="1/then/0"]').click();
  const inspector = page.locator('aside.inspector');
  const labels = await inspector.locator('label').allTextContents();
  assert.equal(labels.some((label) => label.trim() === 'id'), false, 'the caller-minted id is not offered');
  assert.equal(labels.some((label) => label.trim() === 'item id'), false, 'what the run supplies is not a field');
  assert.equal(labels.some((label) => label.trim() === 'body'), true);
  await inspector.getByText('The run supplies item id').waitFor();
  assert.equal(await inspector.locator('input[type="datetime-local"]').count(), 1, 'a date-time is a date and time field');
});

// Signed out the manifest carries the action declarations as empty maps; the rule editor's fields
// come from the manifest read again as the person who signed in, before the editor opened.
test('chromium: signed out the manifest declares no action\'s fields, and the editor after sign-in shows them', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1400, height: 1000 } });
  t.after(() => context.close());
  const asked = [];
  const rest = stubFor([]);
  await context.route('**/api/v1/**', (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    if (path.endsWith('/api/v1/meta/capabilities')) {
      const bearer = request.headers().authorization ?? null;
      asked.push(bearer);
      return route.fulfill({ json: bearer ? MANIFEST : SIGNED_OUT_MANIFEST });
    }
    if (path.endsWith('/api/v1/auth/sessions') && request.method() === 'POST') return route.fulfill({ status: 201, json: TOKENS });
    return rest(route);
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/administration/rules/${RULE.id}`);
  await page.locator('input[type="email"]').fill('rules@example.invalid');
  await page.locator('input[autocomplete="current-password"]').fill('a long enough password');
  await page.getByRole('button', { name: 'Sign in', exact: true }).click();

  await page.locator('[data-card="1/then/0"]').click();
  const inspector = page.locator('aside.inspector');
  await inspector.getByText('The run supplies item id').waitFor();
  const labels = await inspector.locator('label').allTextContents();
  assert.equal(labels.some((label) => label.trim() === 'body'), true, 'the action\'s fields are drawn');
  assert.equal(asked[0], null, 'the first read was signed out');
  assert.ok(asked.includes(`Bearer ${TOKENS.access_token}`), `the manifest was not read again signed in: ${asked.join(', ')}`);
});

test('chromium: a card moves by drag into a branch below it, arms and all', async (t) => {
  const browser = await sharedChromium(t);
  const page = await open(browser, [], { width: 1400, height: 1200 });
  const cards = async () => page.locator('[data-canvas] [data-card]').evaluateAll((els) => els.map((el) => el.getAttribute('data-card')));

  // The label, above the branch, into the branch's else arm: the arm's path is one shorter
  // once the label is out, which is what the gap has to know to light.
  const dt = await page.evaluateHandle(() => new DataTransfer());
  await page.dispatchEvent('[data-card="0"]', 'dragstart', { dataTransfer: dt });
  assert.equal(await page.locator('.gap[data-list="1/else"][data-index="2"]').count(), 0, 'after the end: no gap at all');
  const above = page.locator('.gap[data-list="1/else"][data-index="0"]');
  assert.equal(await above.evaluate((el) => el.classList.contains('target')), true, 'before the wait: a target');
  await above.dispatchEvent('dragover', { dataTransfer: dt });
  await above.dispatchEvent('drop', { dataTransfer: dt });
  await page.dispatchEvent('[data-card="0"]', 'dragend', { dataTransfer: dt });
  assert.deepEqual((await cards()).filter((card) => /^0/.test(card)), ['0', '0/then/0', '0/else/0', '0/else/1', '0/else/2'], 'the label leads the else arm; the branch is now first');
  assert.equal(await page.locator('[data-card="0/else/0"] .title').textContent(), 'Add a label');

  // And the branch itself, with its arms, down past the webhook.
  const dt2 = await page.evaluateHandle(() => new DataTransfer());
  await page.dispatchEvent('[data-card="0"]', 'dragstart', { dataTransfer: dt2 });
  const end = page.locator('.gap[data-list=""][data-index="2"]');
  await end.dispatchEvent('dragover', { dataTransfer: dt2 });
  await end.dispatchEvent('drop', { dataTransfer: dt2 });
  await page.dispatchEvent('[data-card="0"]', 'dragend', { dataTransfer: dt2 });
  assert.equal(await page.locator('[data-card="0"] .title').textContent(), 'Deliver to a webhook');
  assert.equal(await page.locator('[data-card="1/else/0"] .title').textContent(), 'Add a label', 'the arms travelled with the branch');
});

test('chromium: every building block carries its icon, and a kind outside the groups is found by typing', async (t) => {
  const browser = await sharedChromium(t);
  const page = await open(browser, [], { width: 1400, height: 900 });

  // The Blocks tab of the panel (automation.md §1.5): an icon in every item; the curated groups on the
  // first sub-tab, every served kind on the second - nothing hidden.
  const blocks = await openBlocks(page);
  const items = blocks.locator('.item');
  assert.equal(await items.count(), await items.locator('svg').count(), 'every block has an icon');
  assert.equal(await blocks.locator('.item', { hasText: 'Create access token' }).count(), 0, 'the rest is not among the blocks');
  await blocks.getByRole('tab', { name: /^All/ }).click();
  assert.equal(await blocks.locator('.item', { hasText: 'Create access token' }).count(), 1, 'and is in All, by eye');
  await blocks.locator('.item', { hasText: 'Create access token' }).click();
  assert.equal(await page.locator('[data-canvas] [data-card="3"] .title').textContent(), 'Create access token', 'a click appends to the chain');
  await openBlocks(page);
  await blocks.getByRole('tab', { name: 'Blocks', exact: true }).click();

  // The + menu: the same list, and typing reaches what the blocks leave out.
  await page.locator('.gap[data-list=""][data-index="0"] [data-slot]').click();
  const menu = page.locator('.menu');
  assert.equal(await menu.locator('.item').count(), await menu.locator('.item svg').count(), 'every menu item has an icon');
  assert.equal(await menu.locator('.item', { hasText: 'Create access token' }).count(), 0);
  await menu.locator('input[type="search"]').fill('access');
  await menu.locator('.item', { hasText: 'Create access token' }).click();
  assert.equal(await page.locator('[data-canvas] [data-card="0"] .title').textContent(), 'Create access token');
});

test('chromium: End the run belongs at the end of an arm, a branch ending on every path ends the chain, and + Else if adds a rung', async (t) => {
  const browser = await sharedChromium(t);
  const page = await open(browser, [], { width: 1400, height: 1200 });
  const titles = async () => page.locator('[data-canvas] [data-card="0"] .title, [data-canvas] [data-card="1"] .title, [data-canvas] [data-card="2"] .title, [data-canvas] [data-card="3"] .title').allTextContents();

  // Into the chain: refused with its own sentence in the hint line, the chain unchanged.
  // Frequent and Flow both list it; the block under Flow is the one dragged.
  const blocks = await openBlocks(page);
  const endTheRun = blocks.locator('[data-block="STOP"]').last();
  await endTheRun.dragTo(page.locator('.gap[data-list=""][data-index="1"]'));
  await page.locator('.dragline span', { hasText: 'goes at the end of an arm' }).waitFor();
  assert.deepEqual(await titles(), ['Add a label', 'Branch', 'Deliver to a webhook']);
  await endTheRun.dragTo(page.locator('.gap[data-list=""][data-index="3"]'));
  assert.deepEqual(await titles(), ['Add a label', 'Branch', 'Deliver to a webhook'], 'the chain ends the run anyway');

  // The + menu of the chain's last gap does not offer it; the last gap of an arm does. The else
  // arm already ends; once the then arm ends too, the branch ends on every path: no gap after it,
  // the end mark says so, and the step stored after it is never reached.
  await page.locator('.gap[data-list=""][data-index="3"] [data-slot]').click();
  assert.equal(await page.locator('.menu .item', { hasText: 'End the run' }).count(), 0);
  await page.keyboard.press('Escape');
  await page.locator('.gap[data-list="1/then"][data-index="1"] [data-slot]').click();
  await page.locator('.menu .item', { hasText: 'End the run' }).last().click();
  await page.locator('[data-card="1/then/1"]').waitFor();
  assert.equal(await page.locator('[data-branch="1"] .join.none').count(), 1, 'no join under a fork whose arms both end');
  assert.equal(await page.locator('.gap[data-list=""][data-index="2"]').count(), 0, 'no gap after a branch that ends every path');
  assert.equal(await page.locator('[data-end="1"]').count(), 1, 'the end mark stands after the branch');
  assert.equal(await page.locator('.never').count(), 1);
  assert.equal(await page.locator('[data-card="2"].unreachable').count(), 1, 'what was stored after it is never reached');
  assert.equal(await page.locator('[data-card="1/then/1"] button[aria-label="Move up"]').isDisabled(), true, 'the end does not move up');
  assert.equal(await page.locator('[data-card="1/then/0"] button[aria-label="Move down"]').isDisabled(), true, 'nothing moves below it');

  // + Else if: a rung under the branch, the former else arm as the last resort, drawn as a ladder.
  await page.locator('[data-add-rung="1"]').click();
  await page.locator('[data-ladder="1"]').waitFor();
  assert.equal(await page.locator('[data-rung="1"]').count(), 1);
  assert.equal(await page.locator('[data-rung="1/else/0"]').count(), 1, 'the new rung');
  assert.equal(await page.locator('[data-rung="1/else/0/else"]').count(), 1, 'the else after it');
  assert.equal(await page.locator('[data-card="1/else/0/else/0"] .title').textContent(), 'Wait', 'what the else held travelled down');
  assert.equal(await page.locator('[data-rung="1/else/0"] .rcond.selected').count(), 1, 'the rung is selected for its condition');

  // A stored rule with a step after an end: drawn faded, with the word once.
  await page.goto(`${served.origin}/administration/rules/${STALE.id}`);
  await page.locator('[data-card="2"]').waitFor();
  assert.equal(await page.locator('.never').count(), 1);
  assert.equal(await page.locator('[data-card="2"].unreachable').count(), 1);
  assert.equal(await page.locator('[data-card="1"].unreachable').count(), 0);
  assert.equal(await page.locator('[data-end=""]').count(), 0, 'the chain drew no second end mark');
});

test('chromium: a condition is composed as a tree in the gate and in a branch, and the write carries the CEL', async (t) => {
  const browser = await sharedChromium(t);
  const written = [];
  const page = await open(browser, written, { width: 1400, height: 1200 });
  const inspector = page.locator('aside.inspector');

  // The gate's condition: the sentence it holds becomes "any of" it and one more, with a group under them.
  await page.locator('[data-card="conditions/0"]').click();
  await inspector.getByRole('button', { name: 'Add another sentence' }).click();
  await choose(inspector.getByRole('combobox', { name: 'How the rows combine' }).first(), 'any');
  await choose(inspector.locator('[data-sentence="1"] button[role="combobox"]').nth(0), 'completed');
  await inspector.getByRole('button', { name: 'Add a group' }).click();
  await choose(inspector.locator('[data-group="2"]').getByRole('combobox', { name: 'How the rows combine' }), 'none');
  await choose(inspector.locator('[data-sentence="2/0"] button[role="combobox"]').nth(0), 'archived');
  assert.equal(await inspector.locator('code.compiled').textContent(), "item.type == 'TASK' || item.completed == true || (!(item.archived == true))");
  // On the canvas: the sentences in words, the modes as chips, the group marked.
  const shown = page.locator('[data-card="conditions/0"] .words');
  assert.equal(await shown.locator('.w').allTextContents().then((texts) => texts.join(' | ')), "the entry's type is TASK | completion yes | archived yes");
  assert.equal(await shown.locator('.chip').allTextContents().then((chips) => chips.join(',')), 'or,or,none of');
  assert.equal(await shown.locator('.group').count(), 1);
  assert.equal(await shown.locator('code').count(), 0, 'no raw expression on the canvas');

  // The branch card says its condition the same way, and the branch is a flow card.
  assert.equal(await page.locator('[data-card="1"] .cond .w').textContent(), 'a due date is set');
  assert.equal(await page.locator('[data-card="1"] .mark.flow').count(), 1);

  // A branch's condition takes the same composer.
  await page.locator('[data-card="1"]').click();
  await inspector.getByRole('button', { name: 'Add another sentence' }).click();
  await choose(inspector.locator('[data-sentence="1"] button[role="combobox"]').nth(0), 'title');
  await inspector.locator('[data-sentence="1"] input:not([type="hidden"])').fill('urgent');
  assert.equal(await inspector.locator('code.compiled').textContent(), "has(item.due_at) && item.title.matches('(?i)urgent')");

  await page.getByRole('button', { name: 'Save the rule' }).click();
  await page.waitForTimeout(500);
  const patch = written.find((body) => body.actions);
  assert.equal(patch.conditions[0].expr, "item.type == 'TASK' || item.completed == true || (!(item.archived == true))");
  assert.equal(patch.actions[1].params.condition, "has(item.due_at) && item.title.matches('(?i)urgent')");
});

test('chromium: the gate is edited as one thing, a group is offered from the first sentence, and a rung has a trash', async (t) => {
  const browser = await sharedChromium(t);
  const written = [];
  const page = await open(browser, written, { width: 1400, height: 1200 });
  const inspector = page.locator('aside.inspector');

  // The gate holds the condition, and so does its panel (automation.md §1.5). One condition is all
  // there is to offer: it can say anything the gate can ask (automation.md §1.5), so nothing adds a
  // second beside it.
  // The gate's own heading: a click on a condition inside it selects that one alone.
  await page.locator('[data-card="gate"] .ghead').click();
  await inspector.locator('[data-condition="0"]').waitFor();
  assert.equal(await inspector.locator('[data-condition]').count(), 1, 'the stored condition is in the gate\'s own panel');
  assert.equal(await inspector.locator('button', { hasText: 'Add a condition' }).count(), 0, 'and nothing offers a second');
  assert.equal(await page.locator('[data-card="gate"] .add').count(), 0);
  // One is the most there can be, so the head says nothing about how they join, and the
  // condition is not a second thing to click: it is the gate.
  assert.deepEqual(await page.locator('[data-card="gate"] .ghead .hint').allTextContents(), []);
  assert.equal(await page.locator('[data-card="conditions/0"]').getAttribute('role'), null);
  await page.locator('[data-card="conditions/0"]').click();
  await page.waitForTimeout(150);
  assert.equal(await page.locator('.gate.selected').count(), 1, 'the click reaches the gate');
  assert.equal(await page.locator('.condition.selected').count(), 0, 'and selects no condition of its own');
  assert.equal(await inspector.locator('h3').first().textContent(), 'Only when');

  // A group is offered from the first sentence, and the mode appears when there is something to
  // hold together.
  const composer = inspector.locator('[data-condition="0"]');
  assert.deepEqual((await composer.locator('.adds button').allTextContents()).map((text) => text.trim()), ['Add another sentence', 'Add a group']);
  assert.equal(await composer.getByRole('combobox', { name: 'How the rows combine' }).count(), 0, 'one sentence has no mode');
  await composer.locator('.adds button').nth(1).click();
  await page.waitForTimeout(150);
  assert.equal(await composer.getByRole('combobox', { name: 'How the rows combine' }).count(), 2, 'the root\'s mode and the new group\'s');
  assert.equal(await composer.locator('code.compiled').textContent(), "item.type == 'TASK' && (item.type == 'TASK')");

  // The condition is removed from the same panel, and only then is one offered again.
  await composer.locator('button', { hasText: 'Remove' }).first().click();
  await page.waitForTimeout(150);
  assert.equal(await inspector.locator('[data-condition]').count(), 0);
  await inspector.locator('button', { hasText: 'Add a condition' }).click();
  await page.waitForTimeout(150);
  assert.equal(await inspector.locator('[data-condition]').count(), 1, 'one again, and no second offer');
  assert.equal(await inspector.locator('button', { hasText: 'Add a condition' }).count(), 0);

  // A rung carries the trash every other card carries, and what it held as otherwise stays.
  await page.locator('[data-add-rung="1"]').click();
  await page.waitForTimeout(150);
  assert.equal(await page.locator('[data-remove-rung]').count(), 1, 'the first rung is the branch itself');
  await page.locator('[data-card="1"] button[aria-label="Fold the arms"]').click();
  assert.match(await page.locator('.folded').textContent(), /Conditions · 2/, 'a folded ladder counts its rungs, not the next one as a step');
  await page.locator('.folded').click();
  await page.locator('[data-remove-rung]').first().click();
  await page.waitForTimeout(150);
  assert.equal(await page.locator('[data-remove-rung]').count(), 0, 'the ladder closed over it');
  assert.equal(await page.locator('[data-card="1/else/0"] .title').textContent(), 'Wait', 'and the last resort is where it was');
});

test('chromium: a trigger let go on a gap is refused with its sentence, and the trigger stays', async (t) => {
  const browser = await sharedChromium(t);
  const page = await open(browser, [], { width: 1400, height: 900 });

  // While the piece is lifted: the hint on its own line, whole; the trigger card's strip inside
  // the card; the gap's pill readable on one line.
  await openBlocks(page);
  const dt = await page.evaluateHandle(() => new DataTransfer());
  await page.dispatchEvent('[data-blocks] [data-block="T:SCHEDULE"]', 'dragstart', { dataTransfer: dt });
  assert.equal(await page.locator('.dragline').textContent(), 'A trigger goes at the top: let it go on the trigger card, and it replaces the one there.');
  const strip = page.locator('[data-card="trigger"] .dropword');
  assert.equal(await strip.textContent(), 'Replace the trigger');
  const [card, badge] = await Promise.all([page.locator('[data-card="trigger"]').boundingBox(), strip.boundingBox()]);
  assert.ok(badge.y >= card.y && badge.y + badge.height <= card.y + card.height, 'the strip sits inside the card');
  await page.dispatchEvent('[data-blocks] [data-block="T:SCHEDULE"]', 'dragend', { dataTransfer: dt });
  await page.dispatchEvent('[data-blocks] [data-block="ADD_LABEL"]', 'dragstart', { dataTransfer: dt });
  const pill = page.locator('.gap[data-list=""][data-index="1"] [data-slot]');
  const pillBox = await pill.boundingBox();
  assert.ok(pillBox.width > pillBox.height * 2, 'the pill is wide, not a circle with two lines in it');
  assert.equal(await pill.evaluate((el) => el.scrollWidth <= el.clientWidth), true, 'nothing clipped');
  await page.dispatchEvent('[data-blocks] [data-block="ADD_LABEL"]', 'dragend', { dataTransfer: dt });
  assert.equal(await page.locator('.dragline').textContent(), '', 'the line stays and empties');

  await page.getByRole('button', { name: 'A schedule' }).dragTo(page.locator('.gap[data-list=""][data-index="1"]'));
  await page.getByText('A trigger can only be at the top.').waitFor();
  assert.equal(await page.locator('[data-card="trigger"] .title').textContent(), 'Something happens');
  // The event in words composed from its own name, not the wire name; the select groups the
  // manifest's types by what they are about and says them the same way.
  assert.equal(await page.locator('[data-card="trigger"] .meta').textContent(), 'An entry becomes overdue');
  await page.locator('[data-card="trigger"]').click();
  const eventSelect = page.locator('aside.inspector button[role="combobox"]').nth(1);
  // The placeholder stands in the closed field and is no option of the list.
  await eventSelect.click();
  assert.deepEqual(await page.getByRole('listbox').getByRole('group').evaluateAll((all) => all.map((group) => document.getElementById(group.getAttribute('aria-labelledby'))?.textContent?.trim())), ['Entries']);
  await page.keyboard.press('Escape');
  assert.deepEqual(await labelsOffered(eventSelect), ['An entry is created', 'An entry becomes overdue']);
  await page.getByText('On the wire: de.hubtask.work.item.overdue.v1').waitFor();

  // And on the trigger card it lands: the kind changes. Clicking the card opened Details; the
  // blocks are a tab away.
  await openBlocks(page);
  await page.getByRole('button', { name: 'A schedule' }).dragTo(page.locator('[data-card="trigger"]'));
  assert.equal(await page.locator('[data-card="trigger"] .title').textContent(), 'A schedule');
});

test('chromium: at phone width the details come as a sheet and a branch shows one arm at a time', async (t) => {
  const browser = await sharedChromium(t);
  const page = await open(browser, [], { width: 375, height: 812 });

  // The branch: one arm shown, the switch naming both with their counts.
  const seghead = page.locator('[data-branch="1"] .seghead');
  await seghead.waitFor();
  assert.equal(await page.locator('[data-arm="1/then"]').count(), 1);
  assert.equal(await page.locator('[data-arm="1/else"]').count(), 0);
  await page.locator('[data-arm-pick="1/else"]').click();
  assert.equal(await page.locator('[data-arm="1/else"]').count(), 1);
  assert.equal(await page.locator('[data-arm="1/then"]').count(), 0);

  // Selecting a card opens the sheet over the canvas, with the card's own settings in it.
  assert.equal(await page.locator('dialog[open]').count(), 0);
  await page.locator('[data-card="0"]').click();
  const sheet = page.locator('dialog[open]');
  await sheet.waitFor();
  assert.ok(await sheet.getByText('Add a label').first().isVisible());
  await page.keyboard.press('Escape');
  await page.waitForFunction(() => !document.querySelector('dialog[open]'));
});

test('chromium: the sheet keeps its head, is sized by the reader, and keeps that size', async (t) => {
  const browser = await sharedChromium(t);
  const page = await open(browser, [], { width: 375, height: 812 });

  await page.locator('[data-card="0"]').click();
  const sheet = page.locator('dialog[open]');
  await sheet.waitFor();
  const share = () => page.evaluate(() => {
    const open = document.querySelector('dialog[open]');
    return Math.round((open.getBoundingClientRect().height / window.innerHeight) * 100);
  });
  assert.equal(await share(), 50, 'it opens at half the screen');

  // The head and the tabs stay while the body scrolls: closing it never means scrolling back up.
  await page.evaluate(() => {
    const body = document.querySelector('dialog[open] .body');
    body.scrollTop = body.scrollHeight;
  });
  await page.waitForTimeout(150);
  assert.ok(await sheet.locator('header button[title="Close"]').isVisible(), 'the close is still there');
  assert.ok(await sheet.locator('[role="tab"][aria-selected="true"]').isVisible(), 'and so are the tabs');

  // The handle sizes it by keyboard, and says where it stands.
  const grip = sheet.locator('[role="separator"]');
  await grip.focus();
  await page.keyboard.press('ArrowUp');
  await page.keyboard.press('ArrowUp');
  await page.waitForTimeout(150);
  assert.equal(await grip.getAttribute('aria-valuenow'), '60');
  assert.equal(await share(), 60);
  await page.keyboard.press('Home');
  await page.waitForTimeout(150);
  assert.equal(await share(), 90, 'Home is as tall as it goes');
  await page.keyboard.press('ArrowDown');
  await page.waitForTimeout(150);
  assert.equal(await share(), 85);

  // Nothing of the sheet stands past its own bottom edge: scrolled to the end, the last control
  // is whole and the panel's own room is under it.
  await page.evaluate(() => {
    const body = document.querySelector('dialog[open] .body');
    body.scrollTop = body.scrollHeight;
  });
  await page.waitForTimeout(150);
  const foot = await page.evaluate(() => {
    const open = document.querySelector('dialog[open]');
    const body = open.querySelector('.body');
    const last = body.lastElementChild;
    return {
      sheet: Math.round(open.getBoundingClientRect().bottom),
      body: Math.round(body.getBoundingClientRect().bottom),
      last: Math.round(last.getBoundingClientRect().bottom),
    };
  });
  assert.ok(foot.body <= foot.sheet, `the body ends inside the sheet: ${JSON.stringify(foot)}`);
  assert.ok(foot.last <= foot.body, `and the last control inside the body: ${JSON.stringify(foot)}`);

  // Closed and opened again: the size the reader left it at.
  await page.keyboard.press('Escape');
  await page.waitForFunction(() => !document.querySelector('dialog[open]'));
  await page.locator('[data-card="0"]').click();
  await sheet.waitFor();
  assert.equal(await share(), 85, 'the sheet is where it was left');
});

test('chromium: the panel ends where the region ends, and the Runs as warning leads to the field', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1400, height: 900 } });
  await context.route('**/api/v1/**', stubFor([], undefined));
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/administration/rules/new`);
  await page.locator('[data-canvas]').waitFor();
  const inspector = page.locator('aside.inspector');
  await inspector.getByRole('tab', { name: 'Rule' }).click();

  // One screen: the page itself does not scroll, and the panel ends inside the window rather
  // than below it (design-system.md §11.1).
  const room = await page.evaluate(() => {
    const panel = document.querySelector('aside.inspector');
    return {
      bottom: Math.round(panel.getBoundingClientRect().bottom),
      viewport: window.innerHeight,
      pageScrolls: document.documentElement.scrollHeight > document.documentElement.clientHeight,
      panelScrolls: panel.scrollHeight > panel.clientHeight,
    };
  });
  assert.ok(room.bottom <= room.viewport, `the panel ends inside the window: ${JSON.stringify(room)}`);
  assert.equal(room.pageScrolls, false, 'the page does not scroll');
  assert.equal(room.panelScrolls, true, 'the panel scrolls on its own');

  // Scrolled to its end, the last thing in it is in view.
  await page.evaluate(() => {
    const panel = document.querySelector('aside.inspector');
    panel.scrollTop = panel.scrollHeight;
  });
  await page.waitForTimeout(150);
  const last = await page.evaluate(() => {
    const el = document.querySelector('aside.inspector .panel > :last-child');
    return { bottom: Math.round(el.getBoundingClientRect().bottom), viewport: window.innerHeight };
  });
  assert.ok(last.bottom <= last.viewport, `the panel's last control is reachable: ${JSON.stringify(last)}`);

  // The warning on the pill leads to the field it is about: scrolled to, focused, and the reason
  // under it rather than only on the pill.
  await page.getByRole('button', { name: /^Runs as/ }).click();
  await page.waitForTimeout(300);
  assert.equal(await inspector.locator('[role="tablist"][aria-label="Panel"] [role="tab"][aria-selected="true"]').textContent(), 'Rule');
  const field = await page.evaluate(() => {
    const active = document.activeElement;
    // The field's own description: what a screen reader reads with the control, and what the
    // reader sees under it.
    const described = (active.getAttribute('aria-describedby') ?? '')
      .split(' ')
      .map((id) => document.getElementById(id)?.textContent ?? '')
      .join(' ');
    return { role: active.getAttribute('role'), described };
  });
  assert.equal(field.role, 'combobox', 'the runner select has the focus');
  assert.match(field.described, /Nobody acts yet/, 'and the reason is at the field');
});

test('chromium: the editor says what is missing before the probe is pressed', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1400, height: 1100 } });
  await context.route('**/api/v1/**', stubFor([], undefined));
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  // A rule being written, not a stored one: the check has said nothing about it and cannot.
  await page.goto(`${served.origin}/administration/rules/new`);
  await page.locator('[data-canvas]').waitFor();
  const inspector = page.locator('aside.inspector');

  await inspector.getByRole('tab', { name: 'Probe' }).click();
  const notes = inspector.locator('.notes .note');
  assert.deepEqual(await notes.allTextContents(), [
    'Nobody acts yet: choose the account this rule runs as.',
    'The rule does nothing yet: add a block to the chain.',
  ]);

  // A block with a required parameter nobody filled: said at the card and in the list.
  const blocks = await openBlocks(page);
  await blocks.locator('[data-block="ADD_LABEL"]').first().click();
  await inspector.getByRole('tab', { name: 'Probe' }).click();
  assert.ok((await notes.allTextContents()).includes('Add a label needs label id, and nothing is set.'));
  assert.equal(await page.locator('[data-card="0"] .flag').textContent(), 'Add a label needs label id, and nothing is set.');

  // Each line presses through to the card it is about.
  await notes.first().click();
  assert.equal(await inspector.locator('[role="tablist"][aria-label="Panel"] [role="tab"][aria-selected="true"]').textContent(), 'Rule');

  // Filled in, the review says so and the probe is nothing but the sample. On the Rule tab the
  // selects are scope, runs as, then the guardrails'. The first real option of each: a placeholder
  // is what the field says, not an option of its list.
  await choose(inspector.locator('button[role="combobox"]').nth(1), { index: 0 });
  await page.locator('[data-card="0"]').click();
  await choose(inspector.locator('button[role="combobox"]').last(), { index: 0 });
  await inspector.getByRole('tab', { name: 'Probe' }).click();
  assert.equal(await notes.count(), 0);
  assert.equal(await inspector.locator('.ready').textContent(), 'Nothing is missing: this rule can run.');
});

test('chromium: the probe runs the canvas\'s definition through the dry run and draws the answer', async (t) => {
  const browser = await sharedChromium(t);
  const written = [];
  const page = await open(browser, written, { width: 1400, height: 1200 });

  // An unsaved change first, so that what is tested is the canvas and not the stored rule.
  await page.locator('[data-card="2"] button[aria-label="Move up"]').focus();
  await page.keyboard.press('Enter');

  await page.getByRole('tab', { name: 'Probe' }).click();
  await page.getByRole('button', { name: 'Run it through' }).click();
  await page.locator('[data-card="trigger"] .verdict').waitFor();
  await page.getByText('4 steps would run.').waitFor();

  // The definition that left is the canvas's, and the sample names the event.
  const test = written.find((body) => body.rule);
  assert.ok(test, 'the dry run took a definition');
  assert.deepEqual(test.rule.actions.map((action) => action.kind), ['ADD_LABEL', 'SEND_WEBHOOK', 'BRANCH']);
  assert.equal(test.sample_event.type, RULE.trigger.event_type);

  // The drawing: the gate held, the branch went the other way, the arm not taken is skipped.
  assert.equal(await page.locator('[data-card="conditions/0"] .verdict').textContent(), 'held');
  assert.equal(await page.locator('[data-card="0"] .verdict').textContent(), 'would run');
  assert.ok(await page.locator('[data-card="2"].no').count());
  assert.equal(await page.locator('[data-card="2/then/0"].faded').count(), 1);
  assert.equal(await page.locator('[data-card="2/else/1"] .verdict').textContent(), 'ends the run');
});

test('chromium: a sample the gate refuses stops at the gate, and a recorded run is drawn from its log', async (t) => {
  const browser = await sharedChromium(t);
  const written = [];
  const page = await open(browser, written, { width: 1400, height: 1200 }, TEST_NOT_HELD);

  await page.getByRole('tab', { name: 'Probe' }).click();
  await page.getByRole('button', { name: 'Run it through' }).click();
  await page.locator('[data-card="conditions/0"] .verdict').waitFor();
  assert.equal(await page.locator('[data-card="conditions/0"] .verdict').textContent(), 'did not hold');
  await page.getByText('A condition did not hold').waitFor();
  assert.equal(await page.locator('[data-card="0"].faded').count(), 1, 'the chain fades');

  // The runs tab: the health from the last runs, and a run drawn onto the canvas.
  // The runs tab reads the log again when it opens: a run recorded since the editor opened is
  // announced by nothing, so the listing the editor subscribed to at its start would miss it.
  const readBefore = written.filter((body) => body.runs).length;
  await page.getByRole('tab', { name: 'Runs' }).click();
  await page.getByText('Fails sometimes').waitFor();
  await page.getByText('1 of 3 runs failed').waitFor();
  assert.equal(written.filter((body) => body.runs).length, readBefore + 1, 'the tab read the runs again');
  // The runs' own list: the sidebar's levels have rows of the same class.
  await page.getByRole('main').locator('.rows .row').nth(1).click();
  await page.locator('[data-card="0"] .verdict').waitFor();
  assert.equal(await page.locator('[data-card="0"] .verdict').textContent(), 'failed');
  await page.getByText('Failed', { exact: true }).first().waitFor();
});

test('chromium: the list checks the rules when it opens and says what the check found', async (t) => {
  const browser = await sharedChromium(t);
  const written = [];
  const context = await browser.newContext({ viewport: { width: 1400, height: 1000 } });
  await context.route('**/api/v1/**', stubFor(written));
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/administration/rules`);

  await page.getByText('The check found one rule that needs your attention.').waitFor();
  assert.ok(written.some((body) => body.check), 'the list asked for the check');
  await page.getByText('Broken', { exact: true }).waitFor();
  await page.getByText('The account it runs as: The account the rule runs as holds no role at the rule\'s scope; every step on an entry would find nothing.').waitFor();
  await page.getByText('Works', { exact: true }).waitFor();
  // The last run under the word: the rule that ran says when and how, the other says never.
  assert.match(await page.locator('tbody tr', { hasText: RULE.name }).textContent(), /Succeeded/);
  assert.match(await page.locator('tbody tr', { hasText: STALE.name }).textContent(), /never/);

  // On the shell: one heading, from the PageHeader; the check's banner among its
  // notices; *Write a rule* the primary action, which opens the editor at its address.
  assert.equal(await page.getByRole('heading', { level: 1 }).count(), 1);
  assert.equal((await page.getByRole('heading', { level: 1 }).textContent()).trim(), 'Rules');
  await page.locator('[data-opener="new-rule"]').click();
  await page.waitForURL(/\/administration\/rules\/new$/, { timeout: 5_000 });
  await page.goBack();
  await page.getByText('Works', { exact: true }).waitFor();

  // The rule itself: the findings at their cards, and the switch refused with the reason.
  await page.getByRole('link', { name: 'Flag blocked work' }).click();
  await page.locator('[data-card="2"] .flag').waitFor();
  assert.match(await page.locator('[data-card="2"] .flag').textContent(), /no action ADD_ATTACHMENT_FROM_URL/);
  assert.match(await page.locator('[data-card="0"] .flag').textContent(), /no longer exists/);
  // The two findings of automation.md §2.3: the missing parameter at its step, the roleless runner at the pill.
  assert.match(await page.locator('[data-card="3"] .flag').textContent(), /needs body/);
  assert.match(await page.locator('.chip-flag').textContent(), /holds no role/, 'the sentence is there for a screen reader');
  assert.match(await page.locator('.chip.flagged').getAttribute('title'), /holds no role/, 'and on hover');
  // Switching on is the record page's ⋯ (page-system §7.2), refused there with the reason.
  await page.getByRole('button', { name: /^More for / }).click();
  const enable = page.getByRole('menuitem', { name: /^Switch it on/ });
  assert.equal(await enable.getAttribute('aria-disabled'), 'true');
});

test('chromium: a step naming a deleted label says it is gone, never its identifier', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1400, height: 1000 } });
  await context.route('**/api/v1/**', stubFor([]));
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/administration/rules/${STALE.id}`);
  const card = page.locator('[data-card="0"]');
  await card.locator('.flag').waitFor();
  const gone = STALE.actions[0].params.label_id;
  assert.equal((await card.textContent()).includes(gone), false, 'the card does not show the identifier');
  await card.click();
  const picker = page.locator('aside.inspector button[role="combobox"]');
  await picker.waitFor();
  assert.equal(await chosenValue(picker), gone, 'the stored value is kept until a new choice is made');
  assert.equal(await chosenLabel(picker), 'No longer exists — choose another');
  assert.match(await page.locator('aside.inspector').textContent(), /The label this step points at no longer exists/, 'the field is marked with the check\'s sentence');
  assert.equal((await page.locator('aside.inspector').textContent()).includes(gone), false, 'the panel does not show the identifier');
});

test('chromium: the runs page opens prefiltered on a rule and narrows to a window', async (t) => {
  const browser = await sharedChromium(t);
  const written = [];
  const context = await browser.newContext({ viewport: { width: 1400, height: 1000 } });
  await context.route('**/api/v1/**', stubFor(written));
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/administration/runs?rule_id=${RULE.id}`);
  await page.locator('[data-strip]').waitFor();
  await page.waitForFunction(() => document.querySelector('[data-strip] dd')?.textContent === '3');
  assert.ok(written.some((body) => body.runs?.rule_id === RULE.id), 'the listing was asked for the rule');
  // On the shell: one heading, from the PageHeader.
  assert.equal(await page.getByRole('heading', { level: 1 }).count(), 1);
  assert.equal((await page.getByRole('heading', { level: 1 }).textContent()).trim(), 'Rule runs');
  // Trying and starting a rule left this page for the editor (ux-inventory.md §E9).
  assert.equal(await page.getByRole('heading', { name: 'Try a rule' }).count(), 0);
  assert.equal(await page.getByRole('combobox', { name: 'Which rule' }).count(), 0);

  // The window is the time range chip's, the first of the filter bar (page-system §7.6).
  await page.getByRole('button', { name: 'Any time' }).click();
  await page.getByRole('textbox', { name: 'From' }).fill('2026-09-20T00:00');
  await page.getByRole('textbox', { name: 'To', exact: true }).fill('2026-09-21T00:00');
  await page.waitForFunction(() => performance.now() > 0);
  await page.waitForTimeout(500);
  const windowed = written.find((body) => body.runs?.from && body.runs?.to);
  assert.ok(windowed, 'the listing was asked for the window');
  assert.ok(windowed.runs.to > windowed.runs.from, `to ${windowed.runs.to} after from ${windowed.runs.from}`);
  assert.equal(await page.locator('[data-strip] .stat').count(), 5);
  // The hour's standing and the link to Limits.
  await page.locator('[data-hourly]').waitFor();
  assert.match(await page.locator('[data-hourly]').textContent(), /This hour: 34 of 500 runs/);
  assert.equal(await page.locator('[data-hourly] a').getAttribute('href'), '/administration/quotas');
});

// *Start now* is in every rule's editor (ux-inventory.md §E9): a rule somebody starts is started
// from there, and any other rule says why it is not, as the server would (UC-AUT-03 check 4).
test('chromium: every rule\'s editor has Start now, and only a rule somebody starts is started', async (t) => {
  const browser = await sharedChromium(t);
  const written = [];
  const context = await browser.newContext({ viewport: { width: 1400, height: 1000 } });
  await context.route('**/api/v1/**', stubFor(written, TEST_HELD, [RULE, STALE, MANUAL]));
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  const failures = [];
  page.on('pageerror', (error) => failures.push(String(error)));

  // An event's rule: offered, unavailable, with the reason.
  // *Start now* is the record page's ⋯ (page-system §7.2).
  await page.goto(`${served.origin}/administration/rules/${RULE.id}`);
  await page.getByRole('button', { name: /^More for / }).click();
  const refused = page.getByRole('menuitem', { name: /^Start now/ });
  await refused.waitFor({ timeout: 15_000 });
  assert.equal(await refused.getAttribute('aria-disabled'), 'true');
  const reason = await page.locator(`#${await refused.getAttribute('aria-describedby')}`).textContent();
  assert.match(reason, /Only a rule whose trigger is “Somebody starts it” starts by hand/);
  await refused.click({ force: true });
  assert.equal(written.filter((body) => body.triggered).length, 0, 'a refused rule was started');

  // A rule somebody starts: pressed, it is started.
  await page.goto(`${served.origin}/administration/rules/${MANUAL.id}`);
  await page.getByRole('button', { name: /^More for / }).click();
  const start = page.getByRole('menuitem', { name: /^Start now/ });
  await start.waitFor({ timeout: 15_000 });
  assert.equal(await start.getAttribute('aria-disabled'), null);
  await start.click();
  for (let tries = 0; tries < 100 && !written.some((body) => body.triggered); tries += 1) await page.waitForTimeout(50);
  assert.deepEqual(written.filter((body) => body.triggered), [{ triggered: `/api/v1/automation/rules/${MANUAL.id}:trigger` }]);
  assert.deepEqual(failures, []);
});

// UC-AUT-01 check 12: *for which entries* is one field of the trigger, the query line of every
// list; a name nobody bears is refused by name, and the write carries the line with its names as
// identifiers.
test('chromium: the trigger chooses its entries with one query line, names resolved before the write', async (t) => {
  const browser = await sharedChromium(t);
  const written = [];
  const page = await open(browser, written, { width: 1400, height: 900 });

  await page.locator('[data-card="trigger"]').click();
  // The chips of every list's line (Q-1), not a text field of its own.
  const entries = page.locator('aside.inspector').getByRole('group', { name: 'For which entries' });
  assert.equal(await entries.locator('[data-query-strip]').count(), 1, 'the field is the query line of every list');
  const line = entries.getByRole('combobox', { name: 'What is seen' });
  await line.click();
  await page.keyboard.type('is: open in: Nowhere ');
  await line.press('Enter');
  await page.getByText('Nothing here is named Nowhere.').waitFor({ timeout: 5_000 });
  await entries.getByRole('button', { name: 'Remove in: Nowhere' }).click();
  await line.click();
  await page.keyboard.type('in: "Q4 campaign" ');
  await line.press('Enter');
  for (let waited = 0; await page.getByText('Nothing here is named Nowhere.').count() > 0 && waited < 50; waited++) await page.waitForTimeout(100);
  assert.equal(await page.getByText('Nothing here is named Nowhere.').count(), 0, 'the refusal goes once the name is known');

  await page.getByRole('button', { name: 'Save the rule' }).click();
  for (let waited = 0; !written.some((body) => body.entries !== undefined) && waited < 50; waited++) await page.waitForTimeout(100);
  const patch = written.find((body) => body.entries !== undefined);
  assert.ok(patch, 'the write carries for which entries');
  assert.match(patch.entries, /is: open/u);
  assert.ok(patch.entries.includes(COLLECTION.id) && !patch.entries.includes('Q4 campaign'), `the name went as its identifier: ${patch.entries}`);
});

// The fields an update waits for are eight ticks (design-system.md §4: inside the panel that is a
// sheet on a phone, a field would open a second sheet): one group named by its question and
// described by what none means, ticked by the keyboard; the save carries the fields in the order
// ticked, and the rule read again after the write shows them ticked.
test('chromium: the fields an update waits for are ticks, chosen by the keyboard and saved', async (t) => {
  const browser = await sharedChromium(t);
  const written = [];
  const UPDATED = 'de.hubtask.work.item.updated.v1';
  const context = await browser.newContext({ viewport: { width: 1400, height: 1200 } });
  t.after(() => context.close());
  let stored = RULE;
  await context.route('**/api/v1/**', stubFor(written));
  // The rule as the server holds it after the write, not the one before (e2e/AGENTS.md).
  await context.route('**/api/v1/automation/rules**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    if (path.endsWith(`/automation/rules/${RULE.id}`) && request.method() === 'PATCH') {
      written.push(request.postDataJSON());
      stored = { ...stored, ...request.postDataJSON(), version: stored.version + 1 };
      return route.fulfill({ json: stored });
    }
    if (path.endsWith('/automation/rules') && request.method() === 'GET') return route.fulfill({ json: { ...PAGE, data: [stored, STALE] } });
    return route.fallback();
  });
  await context.route('**/api/v1/meta/capabilities', (route) => route.fulfill({ json: { ...MANIFEST, event_types: [...MANIFEST.event_types, UPDATED] } }));
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/administration/rules/${RULE.id}`);
  await page.locator('[data-card="2"]').waitFor();
  await page.locator('[data-card="trigger"]').click();
  const inspector = page.locator('aside.inspector');
  await choose(inspector.getByLabel('Which event'), UPDATED);

  const ticks = inspector.getByRole('group', { name: 'Only when one of these changed' });
  await ticks.waitFor({ timeout: 5_000 });
  assert.equal(await inspector.getByRole('button', { name: /^Only when one of these changed/u }).count(), 0, 'the changed fields open a list of their own');
  assert.equal(await describedBy(ticks), 'None means: on every change, a rename included.');
  assert.equal(await ticks.getByRole('checkbox').count(), 8);
  await ticks.getByRole('checkbox', { name: 'Title', exact: true }).focus();
  await page.keyboard.press('Space');
  await ticks.getByRole('checkbox', { name: 'Due date', exact: true }).focus();
  await page.keyboard.press('Space');
  assert.equal(await ticks.getByRole('checkbox', { name: 'Due date', exact: true }).isChecked(), true);

  const sent = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(`/automation/rules/${RULE.id}`));
  await page.getByRole('button', { name: 'Save the rule' }).click();
  assert.deepEqual((await sent).postDataJSON().trigger, { kind: 'EVENT', event_type: UPDATED, changed_fields: ['title', 'due_at'] });

  // The screen after the write: the rule read again carries the two ticked.
  await page.reload();
  await page.locator('[data-card="trigger"]').click({ timeout: 15_000 });
  const again = page.locator('aside.inspector').getByRole('group', { name: 'Only when one of these changed' });
  await again.waitFor({ timeout: 5_000 });
  assert.equal(await again.getByRole('checkbox', { checked: true }).count(), 2, 'the rule read again does not carry what was saved');
  assert.equal(await again.getByRole('checkbox', { name: 'Title', exact: true }).isChecked(), true);
  assert.equal(await again.getByRole('checkbox', { name: 'Due date', exact: true }).isChecked(), true);
});

// At a phone's width the rule's panel is a sheet: the changed fields are ticks inside it, and
// ticking one opens no second sheet over it (design-system.md §4).
test('chromium: 390 px - the fields an update waits for are ticks inside the panel\'s sheet', async (t) => {
  const browser = await sharedChromium(t);
  const UPDATED = 'de.hubtask.work.item.updated.v1';
  const context = await browser.newContext({ viewport: { width: 390, height: 800 } });
  t.after(() => context.close());
  await context.route('**/api/v1/**', stubFor([]));
  await context.route('**/api/v1/meta/capabilities', (route) => route.fulfill({ json: { ...MANIFEST, event_types: [...MANIFEST.event_types, UPDATED] } }));
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/administration/rules/${RULE.id}`);
  await page.locator('[data-card="2"]').waitFor();
  await page.locator('[data-card="trigger"]').click();
  await choose(page.getByLabel('Which event'), UPDATED);
  const ticks = page.getByRole('group', { name: 'Only when one of these changed' });
  await ticks.waitFor({ timeout: 5_000 });
  const title = ticks.getByRole('checkbox', { name: 'Title', exact: true });
  await title.scrollIntoViewIfNeeded();
  await title.focus();
  await page.keyboard.press('Space');
  assert.equal(await title.isChecked(), true);
  const modals = await page.evaluate(() => [...document.querySelectorAll('dialog[open]')].filter((each) => each.matches(':modal')).length);
  assert.equal(modals, 1, 'a second sheet opened over the panel');
});
