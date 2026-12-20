// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The workspace's sign-in rules, walked as an administrator meets them (UC-ID-12): every rule
// says where its value came from and whether it is locked, choices looser than the installation
// allows are not offered, a refusal lands at the rule it is about, and a rule that cannot be read is
// a sentence and a retry rather than a spinner.
//
// Chromium only: what is asserted is behaviour and text, not engine-specific layout.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { ACCOUNT, MANIFEST, stub } from './fixture.mjs';
import { serve } from './serve.mjs';
import { chosenValue, labelsOffered } from './choose.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');

/** One rule as the contract answers it. */
const rule = (value, installation, { lock = null, source = 'DEFAULT', above = 'DEFAULT' } = {}) =>
  ({ value, installation, lock, source, installation_source: above });

/** A workspace that tightened one rule, sits under one installation lock and one requirement. */
function policy() {
  return {
    password: {
      min_length: rule(16, 12, { source: 'WORKSPACE', above: 'INSTANCE' }),
      min_lowercase: rule(0, 0), min_uppercase: rule(0, 0), min_digits: rule(0, 0), min_symbols: rule(0, 0),
      min_classes: rule(0, 0), max_repeat: rule(0, 0),
      common_passwords: rule(true, true), context_words: rule(true, true),
      breach_check: rule(false, false),
      max_age_days: rule(0, 0),
      history_count: rule(5, 5, { lock: 'INSTANCE', source: 'INSTANCE', above: 'INSTANCE' }),
      min_age_hours: rule(0, 0),
    },
    mfa_required_for: rule('ADMINS', 'ADMINS', { source: 'INSTANCE', above: 'INSTANCE' }),
    methods: rule(['PASSWORD', 'OIDC'], ['PASSWORD', 'OIDC']),
    session: { max_days: rule(30, 30), idle_minutes: rule(30, 30, { source: 'INSTANCE', above: 'INSTANCE' }) },
    legal: {
      imprint_url: rule('', ''), privacy_url: rule('', ''), terms_url: rule('', ''), accessibility_url: rule('', ''),
      terms_version: rule('', ''),
    },
    rotation_from: null,
  };
}

const WORKSPACE = {
  id: 'w1', slug: 'acme', display_name: 'Acme', status: 'ACTIVE', default_locale: 'en',
  default_time_zone: 'Europe/Berlin', require_admin_totp: true, created_at: '2026-09-01T00:00:00Z', version: 3,
};

const served = await serve(DIST);
test.after(() => served.close());

async function open(browser, answer, { tenancy } = {}) {
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  await context.route('**/api/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    // `answer` hands back the fulfilment it started, or nothing where the route is not its own.
    const handled = answer(route, path);
    if (handled) return handled;
    if (tenancy && path === '/meta/capabilities') return route.fulfill({ json: { ...MANIFEST, tenancy_mode: tenancy } });
    return stub(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  return { page, close: () => context.close() };
}

/** The origin line under a control, found by the control's label. */
async function originOf(page, label) {
  return page.getByLabel(label, { exact: true }).evaluate((input) => {
    const row = input.closest('[data-rule]');
    return row?.querySelector('[data-origin]')?.textContent?.trim() ?? '';
  });
}

/** A control by its label; a pattern for a required field, whose name carries its marker. */
/** The page's list of sections, one address each (page-system PS-9). */
const sectionList = (page) => page.locator('nav[aria-label^="Sections of "], nav[aria-label^="Abschnitte von "]');

/** Opens a section of the sign-in screen as a reader does: by its name in the list, its state after it. */
async function toTab(page, name) {
  const sections = sectionList(page);
  await sections.getByRole('link', { name: new RegExp(`^${name}`) }).click();
  await sections.locator('a[aria-current="page"]', { hasText: name }).waitFor();
}

/** The names of the sections in the list, without the state each says. */
const sectionNames = (page) => sectionList(page).locator('a').evaluateAll((links) => links.map((link) => link.firstElementChild?.textContent?.trim() ?? ''));

/** Unfolds a section's rare rules. */
const unfold = (page, label = 'Advanced') => page.getByRole('button', { name: new RegExp(`^${label}`) }).click();

const control = (page, label) => (label instanceof RegExp ? page.getByLabel(label) : page.getByLabel(label, { exact: true }));

/** All a rule says, found by its control's label: the control, its reason, its hint, its origin. */
async function ruleText(page, label) {
  return control(page, label).evaluate((input) => input.closest('[data-rule]')?.textContent ?? '');
}

/**
 * The source chips beside one rule (UC-WRK-32 check 5), as `ValueSource` marks them: the level, and
 * `-locked` where that level locked it. One rule, one chip.
 */
async function sourcesOf(page, label) {
  return control(page, label).evaluate((input) =>
    [...(input.closest('[data-rule]')?.querySelectorAll('[data-source]') ?? [])].map((chip) => chip.getAttribute('data-source')).join(' '));
}

test('chromium: every rule says where it comes from, and looser choices are not offered', async (t) => {
  const browser = await sharedChromium(t);
  const { page, close } = await open(browser, (route, path) =>
    path === '/tenant' ? route.fulfill({ json: { ...WORKSPACE, sign_in_policy: policy() } }) : undefined);
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in`);
  await page.getByLabel('Minimum length', { exact: true }).waitFor();

  // Set here, and the installation's value beside it because the installation decided one.
  const own = await originOf(page, 'Minimum length');
  assert.match(own, /Set here/, own);
  assert.match(own, /Installation: 12/, own);

  // Locked above: one chip with its lock beside the rule, and the control is not usable.
  assert.equal(await sourcesOf(page, 'Remember previous passwords'), 'INSTANCE-locked');
  assert.equal(await page.getByLabel('Remember previous passwords', { exact: true }).isDisabled(), true);

  // Nobody decided: the quiet *Default*, and no installation column - the private installation's case.
  const plain = await originOf(page, 'Check against known breaches');
  assert.match(plain, /Default/, plain);
  assert.doesNotMatch(plain, /Installation/, plain);

  // The installation requires a factor of administrators: "Nobody" is not a choice here. The
  // second factor is its own section.
  await toTab(page, 'Second factor');
  const options = await labelsOffered(page.getByLabel('Required of', { exact: true }));
  assert.ok(!options.includes('Nobody'), `a looser choice is offered: ${options.join(', ')}`);
  // UC-ID-12 check 1: the strictest choice says it covers sign-ins with a password - a provider is
  // trusted as a whole.
  assert.ok(options.includes('Everyone signing in with a password'), options.join(', '));
  await toTab(page, 'Passwords');

  // A number below the installation's is not offered either.
  assert.equal(await page.getByLabel('Minimum length', { exact: true }).getAttribute('min'), '12');

  // The eighteenth rule has its control, among the rare ones folded under *Advanced*.
  await unfold(page);
  assert.ok(await page.getByLabel('Earliest change after, in hours', { exact: true }).isVisible());

  // UC-ID-12 check 7: every rule ADR-0068 lets a workspace set has a control of its own, found by its
  // label - the password's thirteen on *Passwords*, the second factor on its own section (above),
  // the rotation in the head's menu, both session bounds on *Sessions*, the ways to sign in as one
  // list on *Ways and providers*. (`blocklist_file` is the installation's alone.)
  for (const label of [
    'Minimum length', 'Lowercase', 'Uppercase', 'Digits', 'Other', 'At least this many of the four kinds',
    'Most of the same character in a row', 'Refuse commonly used passwords',
    'Refuse the address, the name and the workspace name inside a password', 'Check against known breaches',
    'Expires after, in days', 'Remember previous passwords', 'Earliest change after, in hours',
  ]) {
    assert.equal(await page.getByLabel(label, { exact: true }).count(), 1, `no control for "${label}"`);
  }
  await page.getByRole('button', { name: 'More for Sign-in' }).click();
  assert.equal(await page.getByRole('menuitem', { name: 'Require a new password from everyone…' }).count(), 1, 'no rotation action');
  await page.keyboard.press('Escape');

  // A switch kept on by Hubtask's own default says so, not that the installation required it: the
  // origin line beside it says "Default", and the reason must not contradict it (check 4).
  const common = await page.getByLabel('Refuse commonly used passwords', { exact: true }).evaluate((input) =>
    input.closest('[data-rule]')?.textContent ?? '');
  assert.match(common, /Hubtask requires this of every workspace/, common);
  assert.doesNotMatch(common, /The installation requires this/, common);

  // The installation ends idle sessions after thirty minutes: "off" (an empty field) is not a choice,
  // and neither is a longer time.
  await toTab(page, 'Sessions');
  // By prefix: a required field's name carries its marker.
  const idle = page.getByLabel(/^End an idle session after, in minutes/);
  assert.equal(await idle.getAttribute('required'), '', 'an idle bound the installation set can be emptied');
  assert.equal(await idle.getAttribute('max'), '30');
  assert.equal(await page.getByLabel(/^End a session after, in days/).count(), 1, 'no control for the session\'s maximum age');
  assert.equal(await idle.count(), 1, 'no control for the idle time');

  // The password's own way in says where it comes from too.
  await toTab(page, 'Ways and providers');
  assert.ok(await page.locator('ul.ways li').count() >= 1, 'no list of the ways to sign in');
  const way = await page.locator('ul.ways li').first().locator('[data-origin]').textContent();
  assert.match(way ?? '', /Default/, way ?? '');
});

// UC-ID-12 check 4 (multi-tenancy.md §4.2): on a plan, the screen names it, and what the plan set
// or locked says "your plan" - never "the installation", which would send somebody to the wrong
// person.
function planPolicy() {
  const base = policy();
  return {
    ...base,
    plan: 'Family',
    password: {
      ...base.password,
      min_length: rule(18, 16, { source: 'WORKSPACE', above: 'PLAN' }),
      history_count: rule(5, 5, { lock: 'PLAN', source: 'PLAN', above: 'PLAN' }),
      common_passwords: rule(true, true, { source: 'PLAN', above: 'PLAN' }),
    },
    legal: { ...base.legal, terms_url: rule('https://plan.example/terms', 'https://plan.example/terms', { source: 'PLAN', above: 'PLAN' }) },
  };
}

test('chromium: a workspace on a plan names it, and what the plan set says so', async (t) => {
  const browser = await sharedChromium(t);
  const { page, close } = await open(browser, (route, path) =>
    path === '/tenant' ? route.fulfill({ json: { ...WORKSPACE, sign_in_policy: planPolicy() } }) : undefined);
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in`);
  await page.getByLabel('Minimum length', { exact: true }).waitFor();

  assert.equal((await page.getByTestId('sign-in-plan').textContent())?.trim(), 'Plan: Family');

  const own = await originOf(page, 'Minimum length');
  assert.match(own, /Set here/, own);
  assert.match(own, /Your plan: 16/, own);
  assert.doesNotMatch(own, /Installation/, own);

  const locked = await ruleText(page, 'Remember previous passwords');
  assert.equal(await sourcesOf(page, 'Remember previous passwords'), 'PLAN-locked');
  assert.doesNotMatch(locked, /installation/, locked);
  assert.equal(await page.getByLabel('Remember previous passwords', { exact: true }).isDisabled(), true);

  const required = await ruleText(page, 'Refuse commonly used passwords');
  assert.match(required, /Your plan requires this/, required);
  assert.doesNotMatch(required, /The installation requires this/, required);

  // The links are their own page, under the same rule and the same plan.
  await page.goto(`${served.origin}/administration/legal`);
  await page.getByLabel('Terms', { exact: true }).waitFor();
  const terms = await ruleText(page, 'Terms');
  assert.match(terms, /Empty here, so your plan.s applies: https:\/\/plan\.example\/terms/, terms);
});

test('chromium: a workspace on no plan names none', async (t) => {
  const browser = await sharedChromium(t);
  const { page, close } = await open(browser, (route, path) =>
    path === '/tenant' ? route.fulfill({ json: { ...WORKSPACE, sign_in_policy: { ...policy(), plan: null } } }) : undefined);
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in`);
  await page.getByLabel('Minimum length', { exact: true }).waitFor();
  assert.equal(await page.getByTestId('sign-in-plan').count(), 0);
});

test('chromium: a refusal is shown at the rule it is about', async (t) => {
  const browser = await sharedChromium(t);
  const { page, close } = await open(browser, (route, path) => {
    if (path !== '/tenant') return undefined;
    if (route.request().method() === 'PATCH') {
      return route.fulfill({
        status: 422,
        json: {
          code: 'errors.validation', detail_code: 'auth.policy_loosens', status: 422, request_id: 'req_x',
          field_errors: [{ path: '/sign_in_policy/session_max_days', code: 'auth.policy_loosens' }],
        },
      });
    }
    return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: policy() } });
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=sessions`);
  const field = page.getByLabel('End a session after, in days', { exact: true });
  await field.waitFor();
  await field.fill('20');
  await page.getByRole('button', { name: 'Save', exact: true }).click();

  await page.waitForFunction(() => document.querySelector('[aria-invalid="true"]') !== null);
  assert.equal(await field.getAttribute('aria-invalid'), 'true', 'the refusal is not at the rule');
});

// UC-WRK-32 checks 3 and 6: no save stands under an untouched form; a change brings the save bar
// with its count, Discard puts the rule back, Enter in a field saves as Save does, only what moved
// is sent, and the save confirms as a passing message.
test('chromium: the rules save through the save bar, and Enter saves', async (t) => {
  const browser = await sharedChromium(t);
  const patches = [];
  const { page, close } = await open(browser, (route, path) => {
    if (path !== '/tenant') return undefined;
    if (route.request().method() === 'PATCH') patches.push(route.request().postDataJSON());
    return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: policy() } });
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=sessions`);
  const field = page.getByLabel('End a session after, in days', { exact: true });
  await field.waitFor();
  const bar = page.getByRole('region', { name: 'Unsaved changes' });
  assert.equal(await bar.count(), 0, 'a save bar stands under an untouched form');
  assert.equal(await page.getByRole('button', { name: 'Save', exact: true }).count(), 0);

  await field.fill('20');
  await bar.getByText('1 change').waitFor();
  await bar.getByRole('button', { name: 'Discard' }).click();
  assert.equal(await chosenValue(field), '30');
  assert.equal(await bar.count(), 0);

  await field.fill('20');
  await field.press('Enter');
  await page.getByText('The sign-in rules were saved.').first().waitFor();
  assert.deepEqual(patches, [{ sign_in_policy: { session_max_days: 20 } }]);
});

// ux-inventory §E8: the sign-in rules are tabs, one save each. A row moved on one tab is neither
// counted nor sent by another tab's save, and waits on its own tab until that tab saves; the legal
// links are a page of their own with their own save.
test('chromium: each tab saves its own rows, and the legal links are their own page', async (t) => {
  const browser = await sharedChromium(t);
  const patches = [];
  const { page, close } = await open(browser, (route, path) => {
    if (path !== '/tenant') return undefined;
    if (route.request().method() === 'PATCH') patches.push(route.request().postDataJSON());
    return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: policy() } });
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in`);
  await page.getByLabel('Minimum length', { exact: true }).waitFor();
  assert.deepEqual(await sectionNames(page), ['Passwords', 'Second factor', 'Sessions', 'Ways and providers', 'Directory']);
  // No legal link on the sign-in screen: they are their own page, with their own breadcrumb.
  assert.equal(await page.getByLabel('Imprint', { exact: true }).count(), 0);

  await toTab(page, 'Sessions');
  assert.match(page.url(), /\/administration\/sign-in\/sessions$/, 'the section is not in the address');
  await page.getByLabel('End a session after, in days', { exact: true }).fill('20');
  const bar = page.getByRole('region', { name: 'Unsaved changes' });
  await bar.getByText('1 change').waitFor();

  await toTab(page, 'Passwords');
  assert.equal(await bar.count(), 0, 'the passwords tab counts a session row');
  const length = page.getByLabel('Minimum length', { exact: true });
  await length.fill('14');
  await bar.getByText('1 change').waitFor();
  await length.press('Enter');
  await page.getByText('The sign-in rules were saved.').first().waitFor();
  assert.deepEqual(patches, [{ sign_in_policy: { min_length: 14 } }], 'a tab sent another tab\'s row');

  await toTab(page, 'Sessions');
  assert.equal(await chosenValue(page.getByLabel('End a session after, in days', { exact: true })), '20', 'the waiting row was lost');
  await bar.getByText('1 change').waitFor();

  await page.goto(`${served.origin}/administration/legal`);
  await page.getByLabel('Imprint', { exact: true }).waitFor();
  // One section, so no list of sections at all (design-system.md §11.8): neither its own name nor a sign-in one.
  assert.deepEqual(await sectionNames(page), [], 'the legal page lists sections');
  assert.equal(await page.getByLabel('Minimum length', { exact: true }).count(), 0);
  const trail = await page.getByRole('navigation', { name: 'Where you are in the administration' }).innerText();
  assert.match(trail, /Legal links/, trail);
  await page.getByLabel('Imprint', { exact: true }).fill('https://acme.example/imprint');
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  await page.getByText('The sign-in rules were saved.').first().waitFor();
  assert.deepEqual(patches[1], { sign_in_policy: { imprint_url: 'https://acme.example/imprint' } });
});

// UC-ID-19: the terms' version sits beside their link, says what changing it does, travels in the
// patch, and a refusal of it lands at its field.
test('chromium: the terms version is set beside the link and its refusal lands there', async (t) => {
  const browser = await sharedChromium(t);
  let patched;
  const { page, close } = await open(browser, (route, path) => {
    if (path !== '/tenant') return undefined;
    if (route.request().method() === 'PATCH') {
      patched = route.request().postDataJSON();
      return route.fulfill({
        status: 422,
        json: {
          code: 'errors.validation', detail_code: 'auth.terms_version_without_link', status: 422, request_id: 'req_t',
          field_errors: [{ path: '/sign_in_policy/terms_version', code: 'auth.terms_version_without_link' }],
        },
      });
    }
    return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: policy() } });
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/legal`);
  const field = page.getByLabel('Version of the terms', { exact: true });
  await field.waitFor();
  await page.getByText(/asks every person to agree again at their next sign-in/).waitFor();
  await field.fill('4');
  await page.getByRole('button', { name: 'Save', exact: true }).click();

  await page.waitForFunction(() => document.querySelector('[aria-invalid="true"]') !== null);
  assert.equal(patched?.sign_in_policy?.terms_version, '4', 'the version was not sent');
  assert.equal(await field.getAttribute('aria-invalid'), 'true', 'the refusal is not at the version');
});

test('chromium: a rule that cannot be read is a sentence and a retry', async (t) => {
  const browser = await sharedChromium(t);
  // Refused until the reader asks again: what is asserted is that the screen offers the asking and
  // that asking is what reads the rule again. The stream is held open and silent, because a stream
  // that reconnected would re-read everything on its own and decide the race instead of the click.
  let mended = false;
  let reads = 0;
  const { page, close } = await open(browser, (route, path) => {
    if (path === '/stream') return new Promise(() => {});
    if (path !== '/tenant') return undefined;
    reads += 1;
    if (!mended) return route.fulfill({ status: 500, json: { code: 'errors.internal', status: 500, request_id: 'req_y' } });
    return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: policy() } });
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in`);
  const retry = page.getByRole('button', { name: 'Try again' });
  await retry.waitFor({ timeout: 15_000 });
  assert.equal(await page.locator('[aria-busy="true"]').count(), 0, 'a failed read is still drawn as loading');
  // The sentence holds while the engine keeps trying behind it - it is not traded for a spinner.
  await page.waitForTimeout(1500);
  assert.ok(await retry.isVisible(), 'the sentence and its retry did not hold');
  const before = reads;
  mended = true;
  // By the keyboard: the button is gone the moment the read succeeds, which a pointer click's
  // own bookkeeping reads as a click that never landed.
  await retry.focus();
  await page.keyboard.press('Enter');
  await page.getByLabel('Minimum length', { exact: true }).waitFor();
  assert.ok(reads > before, 'asking again read nothing');
});

/** A provider as the listing answers it. */
const provider = (id, name, scope, { enabled = true, offered = enabled } = {}) => ({
  id, scope, issuer: `https://${id}.example`, client_id: 'hubtask', display_name: name, kind: 'GENERIC',
  provisioning: 'INVITED_ONLY', position: 0, enabled, offered_here: offered,
  allowed_email_domains: [], allowed_directories: [], created_at: '2026-09-01T00:00:00Z', version: 1,
});

// UC-ID-12 check 6 and UC-ID-11 check 8: every way in - the password, the workspace's own providers
// and the ones the installation offers - is one row with one switch, in one list; the last way in
// that is on cannot be switched off.
test('chromium: the ways to sign in are one list, one switch each, and the last cannot go', async (t) => {
  const browser = await sharedChromium(t);
  const sent = [];
  const onlyProvider = policy();
  onlyProvider.methods = rule(['OIDC'], ['PASSWORD', 'OIDC'], { source: 'WORKSPACE' });
  const { page, close } = await open(browser, (route, path) => {
    const request = route.request();
    if (path === '/tenant' && request.method() === 'GET') {
      return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: onlyProvider } });
    }
    if (path === '/identity-providers') {
      return route.fulfill({ json: [
        provider('own', 'Contoso Entra ID', 'workspace'),
        provider('platform', 'The platform', 'installation', { enabled: true, offered: false }),
      ] });
    }
    if (path.endsWith(':offer')) {
      sent.push({ path, body: request.postDataJSON() });
      return route.fulfill({ json: provider('platform', 'The platform', 'installation', { offered: true }) });
    }
    return undefined;
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=ways`);
  const list = page.getByRole('list', { name: 'Ways to sign in' });
  await list.waitFor();
  const rows = (await list.getByRole('listitem').allTextContents()).map((row) => row.replace(/\s+/g, ' ').trim());
  assert.equal(rows.length, 4, rows.join(' | '));
  assert.match(rows[0], /Password/);
  // Passkeys, below the password: never a way in on their own, and here not offered above
  // (identity.md §23.4) - so held, with the reason.
  assert.match(rows[1], /Passkeys/);
  assert.equal(await list.getByRole('listitem').filter({ hasText: 'Passkeys' }).locator('input').isDisabled(), true,
    'passkeys could be switched on where the installation does not offer them');
  assert.equal(await list.getByRole('switch').count() + await list.locator('input[type="checkbox"]').count() > 0, true);

  // The password is off and one provider is on: that provider is the last way in.
  const own = list.getByRole('listitem').filter({ hasText: 'Contoso Entra ID' }).locator('input');
  assert.equal(await own.isDisabled(), true, 'the last way in can be switched off');
  assert.match(rows[2], /only way in/i, rows[2]);

  // Taking the installation's provider is the one verb, from this list.
  await list.getByRole('listitem').filter({ hasText: 'The platform' }).locator('input').check();
  await page.waitForFunction(() => true);
  await new Promise((resolve) => setTimeout(resolve, 300));
  assert.deepEqual(sent, [{ path: '/identity-providers/platform:offer', body: { offered: true } }]);
});

// ADR-0076 §2, UC-ID-12 check 6: a provider the installation withdraws says its day under
// its switch while there is time to act on it, and from the day it has no switch at all.
test('chromium: a provider the installation withdraws says when, under its switch', async (t) => {
  const browser = await sharedChromium(t);
  const soon = new Date(Date.now() + 5 * 86_400_000).toISOString();
  const { page, close } = await open(browser, (route, path) => {
    if (path === '/tenant') return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: policy() } });
    if (path === '/identity-providers') {
      return route.fulfill({ json: [
        { ...provider('platform', 'The platform', 'installation', { offered: true }), withdraw_at: soon },
        { ...provider('gone', 'The old platform', 'installation', { offered: false }), withdraw_at: '2026-01-01T00:00:00Z' },
      ] });
    }
    return undefined;
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=ways`);
  const list = page.getByRole('list', { name: 'Ways to sign in' });
  await list.waitFor();
  const withdrawing = list.getByRole('listitem').filter({ hasText: 'The platform' });
  await withdrawing.getByText(/The installation withdraws this provider on .*Switch on another way/).waitFor();
  assert.equal(await withdrawing.locator('input').count(), 1, 'a provider still offered lost its switch');

  // From its day it is a way in nowhere: no switch, a sentence.
  const gone = list.getByRole('listitem').filter({ hasText: 'The old platform' });
  assert.equal(await gone.locator('input').count(), 0, 'a withdrawn provider still has a switch');
  assert.match(await gone.textContent() ?? '', /Switched off by the installation/);
});

// ADR-0076 §4: a workspace the withdrawal left with no way in is told that the password opened
// again, from the same answer the sign-in card reads - in a sentence that names no cause, because the
// server opens the password whatever left the workspace without a way in (E2).
test('chromium: a workspace left without a way in is told the password is open again', async (t) => {
  const browser = await sharedChromium(t);
  const onlyProvider = policy();
  onlyProvider.methods = rule(['OIDC'], ['PASSWORD', 'OIDC'], { source: 'WORKSPACE' });
  const { page, close } = await open(browser, (route, path) => {
    if (path === '/tenant') return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: onlyProvider } });
    if (path === '/identity-providers') {
      return route.fulfill({ json: [
        { ...provider('gone', 'The old platform', 'installation', { offered: false }), withdraw_at: '2026-01-01T00:00:00Z' },
      ] });
    }
    if (path === '/meta/capabilities') {
      return route.fulfill({ json: { ...MANIFEST, features: { ...MANIFEST.features, sign_in_rules: true } } });
    }
    if (path === '/auth/sign-in-rules') {
      return route.fulfill({ json: {
        workspace_host: 'acme.hubtask.eu', methods: ['PASSWORD'], providers: [], legal: {},
        password: {
          min_length: 12, min_lowercase: 0, min_uppercase: 0, min_digits: 0, min_symbols: 0,
          min_classes: 0, max_repeat: 0, common_passwords: true, context_words: true,
          breach_check: false, history_count: 0, not_current: false,
        },
        password_fallback: true,
      } });
    }
    return undefined;
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=ways`);
  await page.getByText('The password is open again').waitFor();
  const said = await page.getByText(/until you switch on a way in/i).textContent() ?? '';
  assert.doesNotMatch(said, /withdr|invitation/i, 'the sentence names one cause of many');
});

// P-04, ADR-0078 §1: before the password goes off, its row says how many people here no
// provider switched on here signs in - the server's number - and says nothing once it is off, or
// where nobody is without one.
test('chromium: the password switch says how many people have no provider here before it goes off', async (t) => {
  const browser = await sharedChromium(t);
  let count = 3;
  let asked = 0;
  const { page, close } = await open(browser, (route, path) => {
    if (path === '/tenant') return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: policy() } });
    if (path === '/identity-providers') {
      return route.fulfill({ json: [provider('own', 'Contoso Entra ID', 'workspace')] });
    }
    if (path === '/tenant/accounts-without-provider') {
      asked += 1;
      return route.fulfill({ json: { count } });
    }
    return undefined;
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=ways`);
  const list = page.getByRole('list', { name: 'Ways to sign in' });
  await list.waitFor();
  const password = list.getByRole('listitem').filter({ hasText: 'Password' }).first();
  await password.getByText(/3 people here have no provider switched on here to sign in with/).waitFor();
  assert.match(await password.locator('[data-reach]').textContent() ?? '', /Get a sign-in link by mail/, 'the sentence names the card\'s control for the password-off workspace');
  assert.ok(asked >= 1, 'the count was never asked for');

  // One person: the singular, from the catalogue's plural.
  count = 1;
  await page.reload();
  await list.waitFor();
  await list.getByText(/1 person here has no provider/).waitFor();

  // Nobody without a provider: nothing to say.
  count = 0;
  await page.reload();
  await list.waitFor();
  await list.getByRole('listitem').filter({ hasText: 'Contoso Entra ID' }).waitFor();
  assert.equal(await list.locator('[data-reach]').count(), 0, 'a count of nobody was said');
});

// Under the installation's lock the password cannot go off here, so its cost is not said either -
// the case a provider the lock turns on makes common: a second way in beside a locked password.
test('chromium: a password the installation locked says no count', async (t) => {
  const browser = await sharedChromium(t);
  const locked = policy();
  locked.methods = rule(['PASSWORD', 'OIDC'], ['PASSWORD', 'OIDC'], { lock: 'INSTANCE', source: 'INSTANCE', above: 'INSTANCE' });
  const { page, close } = await open(browser, (route, path) => {
    if (path === '/tenant') return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: locked } });
    if (path === '/identity-providers') {
      return route.fulfill({ json: [
        { ...provider('platform', 'The platform', 'installation', { offered: true }), installation_lock: 'TURNS_ON' },
      ] });
    }
    if (path === '/tenant/accounts-without-provider') return route.fulfill({ json: { count: 3 } });
    return undefined;
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=ways`);
  const list = page.getByRole('list', { name: 'Ways to sign in' });
  await list.getByRole('listitem').filter({ hasText: 'The platform' }).waitFor();
  await new Promise((resolve) => setTimeout(resolve, 300));
  assert.equal(await list.locator('[data-reach]').count(), 0, 'the cost of a switch nobody here may move was said');
});

// The password already off: the cost is past, and the row says nothing of it.
test('chromium: a switched-off password says no count', async (t) => {
  const browser = await sharedChromium(t);
  const onlyProvider = policy();
  onlyProvider.methods = rule(['OIDC'], ['PASSWORD', 'OIDC'], { source: 'WORKSPACE' });
  const { page, close } = await open(browser, (route, path) => {
    if (path === '/tenant') return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: onlyProvider } });
    if (path === '/identity-providers') {
      return route.fulfill({ json: [provider('own', 'Contoso Entra ID', 'workspace')] });
    }
    if (path === '/tenant/accounts-without-provider') return route.fulfill({ json: { count: 3 } });
    return undefined;
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=ways`);
  const list = page.getByRole('list', { name: 'Ways to sign in' });
  await list.getByRole('listitem').filter({ hasText: 'Contoso Entra ID' }).waitFor();
  assert.equal(await list.locator('[data-reach]').count(), 0, 'a switched-off password still says the count');
});

// ADR-0078 §3: while the installation's operator has the password open, the administrators'
// screen says so - until when, who asked and why - instead of the sentence about no way in, which the
// sign-in card's fallback flag would otherwise draw: a person opened it, the settings did not.
test('chromium: an operator\'s opening of the password is said with its end, its requester and its reason', async (t) => {
  const browser = await sharedChromium(t);
  const onlyProvider = policy();
  onlyProvider.methods = rule(['OIDC'], ['PASSWORD', 'OIDC'], { source: 'WORKSPACE' });
  const opening = {
    until: '2026-10-07T14:30:00Z', requester: 'TICKET-4711', reason: 'the directory answers 500',
  };
  const { page, close } = await open(browser, (route, path) => {
    if (path === '/tenant') {
      return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: onlyProvider, password_opening: opening } });
    }
    if (path === '/meta/capabilities') {
      return route.fulfill({ json: { ...MANIFEST, features: { ...MANIFEST.features, sign_in_rules: true } } });
    }
    if (path === '/auth/sign-in-rules') {
      return route.fulfill({ json: {
        workspace_host: 'acme.hubtask.eu', methods: ['PASSWORD', 'OIDC'], providers: [], legal: {},
        password: {
          min_length: 12, min_lowercase: 0, min_uppercase: 0, min_digits: 0, min_symbols: 0,
          min_classes: 0, max_repeat: 0, common_passwords: true, context_words: true,
          breach_check: false, history_count: 0, not_current: false,
        },
        password_fallback: true,
      } });
    }
    return undefined;
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=ways`);
  await page.getByText('The installation\'s operator opened the password').waitFor();
  const said = await page.getByText(/whatever these settings say/).textContent() ?? '';
  assert.match(said, /Asked for by TICKET-4711: the directory answers 500/);
  assert.match(said, /2026/, 'the end is not said');
  assert.equal(await page.getByText('The password is open again').count(), 0,
    'the opening is told as a workspace with no way in');
});

// A reader without the configuration permission is answered the end alone; the banner says the rest
// rather than an empty attribution.
test('chromium: an opening answered without who asked is said without an empty attribution', async (t) => {
  const browser = await sharedChromium(t);
  const { page, close } = await open(browser, (route, path) =>
    path === '/tenant'
      ? route.fulfill({ json: { ...WORKSPACE, sign_in_policy: policy(), password_opening: { until: '2026-10-07T14:30:00Z' } } })
      : undefined);
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=ways`);
  await page.getByText('The installation\'s operator opened the password').waitFor();
  const said = await page.getByText(/whatever these settings say/).textContent() ?? '';
  assert.doesNotMatch(said, /Asked for by|undefined|\{/, said);
});

// UC-ID-11 check 8: the provider screen configures; it switches nothing - not with a control, and
// not with the deprecated field in the body it saves (ADR-0076 §5).
test('chromium: the providers\' configuration has no switch of its own, and its old address lands on its tab', async (t) => {
  const browser = await sharedChromium(t);
  const saved = [];
  const { page, close } = await open(browser, (route, path) => {
    const request = route.request();
    if (path === '/identity-providers/own' && request.method() === 'PUT') {
      saved.push(request.postDataJSON());
      return route.fulfill({ json: provider('own', 'Contoso Entra ID', 'workspace') });
    }
    if (path === '/identity-providers') {
      return route.fulfill({ json: [
        provider('own', 'Contoso Entra ID', 'workspace'),
        provider('platform', 'The platform', 'installation', { offered: false }),
      ] });
    }
    return undefined;
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/identity-provider`);
  await page.waitForURL(/\/administration\/sign-in\/ways$/);
  // The sections are drawn once the rules are read, a moment after the address lands.
  const openSection = sectionList(page).locator('a[aria-current="page"]');
  await openSection.filter({ hasText: 'Ways and providers' }).waitFor();
  assert.equal(await openSection.count(), 1);
  // The providers are a table under the ways; a row's menu changes one in its dialog.
  const providers = page.locator('section[aria-labelledby="providers"]');
  await providers.getByText('Contoso Entra ID').first().waitFor();
  await providers.getByRole('button', { name: 'More for Contoso Entra ID' }).first().click();
  await page.getByRole('menuitem', { name: 'Change…' }).click();
  const form = page.getByRole('dialog', { name: 'Change the provider' });
  await form.waitFor();
  assert.equal(await form.locator('input[type="checkbox"], [role="switch"]').count(), 0,
    'a provider is still switched in its configuration');

  await form.getByRole('button', { name: 'Save the provider' }).click();
  // Said as a toast now that the form is a dialog that closes.
  await page.getByText('Saved. The provider answered its metadata.').first().waitFor();
  assert.equal(saved.length, 1, 'the form was not saved');
  assert.equal('enabled' in saved[0], false, `the form still sends the switch: ${JSON.stringify(saved[0])}`);
});

// UC-ID-12 check 9: the screen reads in German, with no rule falling back to English.
test('chromium: the sign-in rules read in German', async (t) => {
  const browser = await sharedChromium(t);
  const { page, close } = await open(browser, (route, path) => {
    if (path === '/accounts/me') return route.fulfill({ json: { ...ACCOUNT, locale: 'de' } });
    if (path === '/tenant') return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: policy() } });
    if (path === '/identity-providers') return route.fulfill({ json: [provider('own', 'Contoso Entra ID', 'workspace')] });
    return undefined;
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in`);
  await page.getByLabel('Mindestlänge', { exact: true }).waitFor({ timeout: 15_000 });
  await unfold(page, 'Erweitert');
  await page.getByLabel('Frühestens änderbar nach, in Stunden', { exact: true }).waitFor();
  const text = await page.locator('main').innerText();
  for (const german of ['Wege und Anbieter', 'Hier festgelegt', 'Vorgabe', 'Frühestens änderbar nach, in Stunden', 'Zweiter Faktor']) {
    assert.ok(text.includes(german), `"${german}" is missing`);
  }
  for (const english of ['Minimum length', 'Ways to sign in', 'Set here', "Hubtask's default", 'Required of', 'Sessions', 'Imprint', 'Where you are in the administration']) {
    assert.ok(!text.includes(english), `"${english}" fell back to English`);
  }
  // UC-ID-12 check 1: the rule covers sign-ins with a password, in German too - in its own section.
  await sectionList(page).getByRole('link', { name: /^Zweiter Faktor/ }).click();
  const options = await labelsOffered(page.getByLabel('Verlangt von', { exact: true }));
  assert.ok(options.includes('Allen, die sich mit einem Passwort anmelden'), options.join(', '));
});

// UC-INS-11 check 4: under the installation's lock on the ways to sign in, an offered provider
// admitted as "Only people invited here" is shown on and set by the installation - its switch kept,
// on, switched off with the reason - while one admitted by domain stays this workspace's switch.
test('chromium: a provider the installation\'s lock turns on is shown on and set by the installation', async (t) => {
  const browser = await sharedChromium(t);
  const sent = [];
  const locked = policy();
  locked.methods = rule(['OIDC'], ['OIDC'], { lock: 'INSTANCE', source: 'INSTANCE', above: 'INSTANCE' });
  const { page, close } = await open(browser, (route, path) => {
    if (path === '/tenant') return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: locked } });
    if (path === '/identity-providers') {
      return route.fulfill({ json: [
        { ...provider('platform', 'The platform', 'installation', { offered: true }), installation_lock: 'TURNS_ON' },
        {
          ...provider('entra', 'Entra', 'installation', { offered: false }),
          provisioning: 'DOMAINS', installation_lock: 'LEAVES_TO_WORKSPACE',
        },
      ] });
    }
    if (path.endsWith(':offer')) {
      sent.push(path);
      return route.fulfill({ json: provider('entra', 'Entra', 'installation', { offered: true }) });
    }
    return undefined;
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=ways`);
  const list = page.getByRole('list', { name: 'Ways to sign in' });
  await list.waitFor();

  const mandated = list.getByRole('listitem').filter({ hasText: 'The platform' });
  const mandatedSwitch = mandated.locator('input');
  assert.equal(await mandatedSwitch.isChecked(), true, 'the mandated provider is not shown on');
  assert.equal(await mandatedSwitch.isDisabled(), true, 'the mandated provider can be switched off');
  const said = (await mandated.textContent() ?? '').replace(/\s+/g, ' ');
  assert.match(said, /on in every workspace while its ways to sign in are locked/, said);
  // A single installation, as the fixture's: the lock applies to every workspace (UC-INS-09 check 5).
  assert.match(said, /Applies to every workspace\./, said);

  // Admitted by domain: still this workspace's own switch.
  const own = list.getByRole('listitem').filter({ hasText: 'Entra' }).locator('input');
  assert.equal(await own.isDisabled(), false, 'a provider admitted by domain lost its switch');
  await own.check();
  await new Promise((resolve) => setTimeout(resolve, 300));
  assert.deepEqual(sent, ['/identity-providers/entra:offer']);
});

// UC-ID-18 check 3 and UC-INS-09 check 5: each link field holds the workspace's own, and the
// installation's link is said beside it - inherited where the workspace set none, beside its own
// where both are set, with the lock where the installation fixed it, and nothing where nobody set one.
test('chromium: a link field holds the workspace\'s own, with the installation\'s beside it', async (t) => {
  const browser = await sharedChromium(t);
  const answer = policy();
  answer.legal = {
    imprint_url: rule('https://provider.example/imprint', 'https://provider.example/imprint', { source: 'INSTANCE', above: 'INSTANCE' }),
    privacy_url: rule('https://acme.example/privacy', 'https://provider.example/privacy', { source: 'WORKSPACE', above: 'INSTANCE' }),
    terms_url: rule('', ''),
    accessibility_url: rule('https://provider.example/a11y', 'https://provider.example/a11y', { lock: 'INSTANCE', source: 'INSTANCE', above: 'INSTANCE' }),
  };
  const { page, close } = await open(browser, (route, path) =>
    path === '/tenant' ? route.fulfill({ json: { ...WORKSPACE, sign_in_policy: answer } }) : undefined);
  t.after(close);

  await page.goto(`${served.origin}/administration/legal`);
  await page.getByLabel('Imprint', { exact: true }).waitFor();

  // Inherited: the workspace's own field is empty, and the installation's link is said under it.
  assert.equal(await chosenValue(page.getByLabel('Imprint', { exact: true })), '');
  assert.match(await originOf(page, 'Imprint'), /installation.s applies: https:\/\/provider\.example\/imprint/);
  // Both set: the workspace's own in the field, the installation's beside it.
  assert.equal(await chosenValue(page.getByLabel('Privacy', { exact: true })), 'https://acme.example/privacy');
  assert.match(await originOf(page, 'Privacy'), /Set here\s+Installation: https:\/\/provider\.example\/privacy/);
  // Nobody set one: said, not left blank.
  assert.match(await originOf(page, 'Terms'), /shows none/);
  // Locked: the installation's link, the lock, and no way to change it.
  const statement = page.getByLabel('Accessibility', { exact: true });
  assert.equal(await chosenValue(statement), 'https://provider.example/a11y');
  assert.equal(await statement.isDisabled(), true);
  assert.equal(await sourcesOf(page, 'Accessibility'), 'INSTANCE-locked');
});

// UC-ID-12 check 4, UC-ID-18 check 2, UC-WRK-32 check 5: a rule or a link locked by the
// installation or by a plan carries one chip with its lock - whose value, and whom to ask - its
// control is not usable, and the reason is the control's own description. UC-INS-09 check 5: in
// single mode the chip, the reason and the pressed chip's sentence say the lock applies to every
// workspace and name no installation (deployments.md D1); the pressed chip's line on who changes
// it still names one. An installation of many keeps its words.
for (const [tenancy, installationChip, installationReason, installationSentence] of [
  ['single', 'Locked for every workspace', 'Applies to every workspace.', 'Applies to every workspace, and locked: it cannot be changed here.'],
  ['multi', 'Locked by the installation', 'Set by the installation for every workspace.', 'Set by the installation for every workspace, and locked: it cannot be changed here.'],
]) {
  test(`chromium: ${tenancy} mode — a locked rule or link says its lock once`, async (t) => {
    const browser = await sharedChromium(t);
    const locked = policy();
    locked.password.max_age_days = rule(90, 90, { lock: 'PLAN', source: 'PLAN', above: 'INSTANCE' });
    locked.legal.imprint_url = rule('https://provider.example/imprint', 'https://provider.example/imprint', { lock: 'INSTANCE', source: 'INSTANCE', above: 'INSTANCE' });
    const { page, close } = await open(browser, (route, path) =>
      path === '/tenant' ? route.fulfill({ json: { ...WORKSPACE, sign_in_policy: locked } }) : undefined, { tenancy });
    t.after(close);

    await page.goto(`${served.origin}/administration/sign-in`);
    await page.getByLabel('Minimum length', { exact: true }).waitFor();

    const lockedRules = [
      ['Remember previous passwords', 'INSTANCE-locked', installationReason],
      [/^Expires after, in days/, 'PLAN-locked', 'Set by your plan.'],
      ['Imprint', 'INSTANCE-locked', installationReason],
    ];
    for (const [label, chip, reason] of lockedRules) {
      if (label === 'Imprint') {
        // An open rule keeps its origin line.
        assert.match(await originOf(page, 'Minimum length'), /Set here/);
        await page.goto(`${served.origin}/administration/legal`);
        await page.getByLabel('Imprint', { exact: true }).waitFor();
      }
      assert.equal(await sourcesOf(page, label), chip, String(label));
      assert.equal(await control(page, label).isDisabled(), true, String(label));
      const described = await control(page, label).evaluate((input) =>
        (input.getAttribute('aria-describedby') ?? '').split(' ').map((id) => document.getElementById(id)?.textContent?.trim()).join(' '));
      assert.ok(described.includes(reason), `${label}: ${described}`);
      if (chip === 'INSTANCE-locked') {
        const said = await originOf(page, label);
        assert.ok(said.includes(installationChip), `${label}: ${said}`);
        if (tenancy === 'single') assert.doesNotMatch(said, /installation/i, `${label}: ${said}`);
      }
    }
    // Pressed, the chip says the lock in a sentence.
    await page.getByRole('button', { name: installationChip }).click();
    await page.getByText(installationSentence, { exact: true }).waitFor({ timeout: 5_000 });
  });
}

test('chromium: a provider the plan\'s lock turns on says it is the plan\'s', async (t) => {
  const browser = await sharedChromium(t);
  const locked = { ...policy(), plan: 'Family' };
  locked.methods = rule(['OIDC'], ['OIDC'], { lock: 'PLAN', source: 'PLAN', above: 'PLAN' });
  const { page, close } = await open(browser, (route, path) => {
    if (path === '/tenant') return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: locked } });
    if (path === '/identity-providers') {
      return route.fulfill({ json: [
        { ...provider('platform', 'The platform', 'installation', { offered: true }), installation_lock: 'TURNS_ON' },
      ] });
    }
    return undefined;
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=ways`);
  const list = page.getByRole('list', { name: 'Ways to sign in' });
  await list.waitFor();

  const mandated = list.getByRole('listitem').filter({ hasText: 'The platform' });
  assert.equal(await mandated.locator('input').isDisabled(), true, 'the mandated provider can be switched off');
  const said = (await mandated.textContent() ?? '').replace(/\s+/g, ' ');
  assert.match(said, /on in every workspace on your plan while the plan locks the ways to sign in/, said);
  assert.match(said, /Set by your plan/, said);
  assert.doesNotMatch(said, /Set by the installation/, said);
});

// UC-ID-21 check 8: passkeys switched on and off from the list, and switching the password keeps
// them as they are.
test('chromium: passkeys switch on and off beside the password, which keeps them', async (t) => {
  const browser = await sharedChromium(t);
  const patches = [];
  const offered = policy();
  offered.methods = rule(['PASSWORD', 'OIDC'], ['PASSWORD', 'OIDC', 'PASSKEY']);
  const { page, close } = await open(browser, (route, path) => {
    const request = route.request();
    if (path === '/tenant' && request.method() === 'GET') {
      return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: offered } });
    }
    if (path === '/tenant' && request.method() === 'PATCH') {
      const methods = request.postDataJSON().sign_in_policy?.methods;
      patches.push(methods);
      offered.methods = rule(methods, ['PASSWORD', 'OIDC', 'PASSKEY'], { source: 'WORKSPACE' });
      return route.fulfill({ json: { ...WORKSPACE, version: WORKSPACE.version + patches.length, sign_in_policy: offered } });
    }
    if (path === '/identity-providers') {
      return route.fulfill({ json: [provider('own', 'Contoso Entra ID', 'workspace')] });
    }
    return undefined;
  });
  t.after(close);
  await page.goto(`${served.origin}/administration/sign-in?tab=ways`);
  const list = page.getByRole('list', { name: 'Ways to sign in' });
  await list.waitFor();
  const passkeys = list.getByRole('listitem').filter({ hasText: 'Passkeys' }).locator('input');
  assert.equal(await passkeys.isDisabled(), false);
  await passkeys.check();
  await page.waitForFunction(() => true);
  await new Promise((resolve) => setTimeout(resolve, 500));
  assert.deepEqual(patches[0], ['PASSWORD', 'OIDC', 'PASSKEY']);
});

// ADR-0025: every save of the rules states the version it was made from, so a way one
// administrator switches cannot be written back by another who read before them. A switch made
// after a save states the version that save answered, and a refusal is said at the switch.
test('chromium: the rules and the ways are saved against the version they were read at', async (t) => {
  const browser = await sharedChromium(t);
  const preconditions = [];
  const offered = policy();
  offered.methods = rule(['PASSWORD', 'OIDC'], ['PASSWORD', 'OIDC', 'PASSKEY']);
  let version = WORKSPACE.version;
  let refuseNext = false;
  const { page, close } = await open(browser, (route, path) => {
    const request = route.request();
    if (path === '/tenant' && request.method() === 'GET') {
      return route.fulfill({ json: { ...WORKSPACE, version, sign_in_policy: offered } });
    }
    if (path === '/tenant' && request.method() === 'PATCH') {
      preconditions.push(request.headers()['if-match']);
      if (refuseNext) {
        return route.fulfill({
          status: 409,
          json: { code: 'version_conflict', detail_code: 'workspace.version_conflict', status: 409, request_id: 'r1' },
        });
      }
      const changes = request.postDataJSON().sign_in_policy ?? {};
      if (changes.methods) offered.methods = rule(changes.methods, ['PASSWORD', 'OIDC', 'PASSKEY'], { source: 'WORKSPACE' });
      version += 1;
      return route.fulfill({ json: { ...WORKSPACE, version, sign_in_policy: offered } });
    }
    if (path === '/identity-providers') {
      return route.fulfill({ json: [provider('own', 'Contoso Entra ID', 'workspace')] });
    }
    return undefined;
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/sign-in?tab=sessions`);
  const field = page.getByLabel('End a session after, in days', { exact: true });
  await field.waitFor();
  await field.fill('20');
  await field.press('Enter');
  await page.getByText('The sign-in rules were saved.').first().waitFor();
  assert.deepEqual(preconditions, ['"3"'], 'the rules were saved without the version they were read at');

  await toTab(page, 'Ways and providers');
  const list = page.getByRole('list', { name: 'Ways to sign in' });
  const passkeys = list.getByRole('listitem').filter({ hasText: 'Passkeys' }).locator('input');
  await passkeys.check();
  await new Promise((resolve) => setTimeout(resolve, 300));
  assert.deepEqual(preconditions, ['"3"', '"4"'], 'a way was switched without the version the last save answered');

  refuseNext = true;
  await passkeys.uncheck();
  const row = list.getByRole('listitem').filter({ hasText: 'Passkeys' });
  await row.getByText('Somebody else changed the workspace.').waitFor();
  assert.equal(preconditions.length, 3);
});

test('chromium: the help links are set on the legal page, apart from the footer\'s, and saved with it', async (t) => {
  const browser = await sharedChromium(t);
  let patched;
  const shown = policy();
  shown.legal.support_url = rule('https://host.example/help', 'https://host.example/help', { source: 'INSTANCE', above: 'INSTANCE' });
  shown.legal.docs_url = rule('', '');
  const { page, close } = await open(browser, (route, path) => {
    if (path !== '/tenant') return undefined;
    if (route.request().method() === 'PATCH') {
      patched = route.request().postDataJSON();
      return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: shown } });
    }
    return route.fulfill({ json: { ...WORKSPACE, sign_in_policy: shown } });
  });
  t.after(close);

  await page.goto(`${served.origin}/administration/legal`);
  const section = page.locator('[data-help-links]');
  await section.getByRole('heading', { name: 'Where people get help' }).waitFor({ timeout: 15_000 });
  const support = section.getByLabel('Support contact', { exact: true });
  // The installation's is said beside the field, not filled into it.
  assert.equal(await chosenValue(support), '');
  await support.fill('mailto:help@acme.example');
  const saved = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith('/tenant'));
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  await saved;
  assert.equal(patched.sign_in_policy.support_url, 'mailto:help@acme.example');
  assert.equal('docs_url' in patched.sign_in_policy, false, 'an untouched link was sent');
});
