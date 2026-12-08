// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The installation's defaults, walked as an operator meets them (UC-INS-09 checks 1-4, 7): every
// key in words with the control of its kind, the lock worded by kind and absent for a language, a
// value that was undecided saved as its kind, a refusal at its row, and no control while a file
// enforces the level.
//
// Against a stubbed API: what is asserted is what the screen shows and what it sends. Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { stub } from './fixture.mjs';
import { serve } from './serve.mjs';
import { describedBy } from './several.mjs';
import { choose, chosenLabel, chosenValue, labelsOffered } from './choose.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');

const served = await serve(DIST);
test.after(() => served.close());

const tighten = { workspace_may: 'TIGHTEN' };

/** One key of each kind, decided and undecided, as the server declares them. */
const LEVEL = {
  sign_in: {
    min_length: { set: true, value: 14, locked: true, kind: 'COUNT', minimum: 8, maximum: 128, ...tighten },
    min_digits: { set: false, locked: false, kind: 'COUNT', minimum: 0, ...tighten },
    breach_check: { set: false, locked: false, kind: 'FLAG', ...tighten },
    mfa_required_for: { set: true, value: 'ADMINS', locked: false, kind: 'CHOICE', options: ['NONE', 'ADMINS', 'EVERYONE'], ...tighten },
    methods: { set: false, locked: false, kind: 'CHOICES', options: ['PASSWORD', 'OIDC'], ...tighten },
  },
  legal: {
    accessibility_url: { set: false, locked: false, kind: 'LINK', workspace_may: 'REPLACE' },
    imprint_url: { set: true, value: 'https://provider.example/imprint', locked: true, kind: 'LINK', workspace_may: 'REPLACE' },
  },
  localisation: {
    locale: { set: true, value: 'de', locked: false, kind: 'LOCALE' },
    time_zone: { set: false, locked: false, kind: 'TIME_ZONE' },
    week_start: { set: false, locked: false, kind: 'CHOICE', options: ['MONDAY', 'SATURDAY', 'SUNDAY'] },
  },
  quotas: {
    items: { set: true, value: 0, locked: false, kind: 'COUNT', minimum: 0, workspace_may: 'RAISE' },
    export_jobs: { set: true, value: 3, locked: true, kind: 'COUNT', minimum: 0, workspace_may: 'RAISE' },
  },
  ai: {
    sources: { set: true, value: 'OFFERED', locked: true, kind: 'CHOICE', options: ['EITHER', 'OFFERED', 'OWN', 'NONE'], ...tighten },
  },
  source: 'database',
  is_enforced_from_file: false,
};

/** Opens the section of an area, as an operator does: the defaults show one area at a time. */
async function inArea(page, name) {
  const link = page.locator('nav.section-nav').getByRole('link', { name: new RegExp(`^${name}`) });
  await link.click();
  await page.locator('nav.section-nav [aria-current="page"]', { hasText: name }).waitFor();
}

/** A setting's row, by its name. */
const rowOf = (page, name) => page.locator('.setting-row').filter({ has: page.locator('.about .name', { hasText: name }) }).first();

/**
 * What a setting's row says, as a person reads it: its name, its help and the value in its
 * control - a field's text or placeholder, a choice's chosen words, the hints under them.
 */
const said = (page, name) =>
  rowOf(page, name).evaluate((node) => [
    node.querySelector('.about')?.textContent ?? '',
    ...[...node.querySelectorAll('input:not([type="checkbox"]):not([type="radio"]):not([type="hidden"]), select, button[role="combobox"]')].map((control) =>
      control instanceof HTMLSelectElement
        ? (control.selectedOptions[0]?.textContent ?? '')
        : control instanceof HTMLButtonElement ? (control.querySelector('.value')?.textContent ?? '') : (control.value || control.placeholder)),
    (() => {
      // The words beside the controls - a hint, a size - without every choice a select holds.
      const value = node.querySelector('.value')?.cloneNode(true);
      value?.querySelectorAll('select').forEach((each) => each.remove());
      return value?.textContent ?? '';
    })(),
  ].join(' · '));

/** The section's save bar. */
const barOf = (page) => page.getByRole('region', { name: 'Unsaved changes' });

async function open(browser, { level = LEVEL, refuse = undefined, width = 1280 } = {}) {
  const context = await browser.newContext({ viewport: { width, height: 900 } });
  const sent = [];
  /** The If-Match each save carried, beside its body. */
  const preconditions = [];
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/auth/sessions:elevate') {
      return route.fulfill({ json: { elevated_until: new Date(Date.now() + 3_600_000).toISOString() } });
    }
    if (path === '/admin/settings' && request.method() === 'GET') {
      return route.fulfill({ json: level, headers: { ETag: `"${level.version ?? 1}"` } });
    }
    if (path === '/admin/settings' && request.method() === 'PUT') {
      const body = request.postDataJSON();
      sent.push(body);
      preconditions.push(request.headers()['if-match']);
      if (refuse) return route.fulfill({ status: refuse.status, contentType: 'application/problem+json', json: refuse });
      return route.fulfill({ json: level });
    }
    return stub(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/instance/settings/sign-in`);
  await rowOf(page, 'Minimum length').waitFor({ timeout: 15_000 });
  return { page, sent, preconditions, close: () => context.close() };
}

test('chromium: every value is named in words, and the lock says what a workspace may still do', async (t) => {
  const browser = await sharedChromium(t);
  const { page, close } = await open(browser);
  t.after(close);

  const text = (await page.locator('main').textContent()) ?? '';
  // No key as the contract spells it, and no value as the contract spells it.
  assert.doesNotMatch(text, /sign_in\.|legal\.|localisation\.|quotas\.|ai\.sources|min_length|ADMINS|OFFERED/);

  // Each value in place in its row, with what a workspace may still do with it.
  const both = async (name, value, may) => {
    const text = await said(page, name);
    assert.match(text, value, text);
    assert.match(text, may, text);
  };
  await both('Minimum length', /14/, /not change it/);
  await both('Second factor', /Owners and administrators/, /make it stricter/i);
  await inArea(page, 'Limits');
  await both('Entries', /Unlimited/, /go higher/);
  await both('Exports', /3/, /not go higher/);
  await inArea(page, 'Legal information');
  await both('Imprint', /provider\.example/, /not change it/);
  await both('Accessibility', /Each workspace decides/, /use their own/);
  // A language is a default and never locked: its row says nothing about what a workspace may do.
  await inArea(page, 'Language and time');
  const language = await rowOf(page, 'Language').locator('.about').textContent() ?? '';
  assert.doesNotMatch(language, /stricter|change it|higher|their own/);
});

// page-system §9.4, PS-9: the defaults are one section per area, each at its own address, every
// value in place; the draft keeps what was changed in another section, and the save bar counts
// every area's changes because the save replaces the whole level.
test('chromium: the defaults are a section per area, and the draft keeps every section\'s changes', async (t) => {
  const browser = await sharedChromium(t);
  const { page, sent, close } = await open(browser);
  t.after(close);

  const links = await page.locator('nav.section-nav').getByRole('link').allTextContents();
  // No AI section: the fixture's installation is a private one, which offers no model (UC-AI-06 check 8).
  for (const name of ['Signing in', 'Legal information', 'Language and time', 'Limits', 'History']) {
    assert.ok(links.some((link) => link.trim().startsWith(name)), `${name} is not listed: ${links.join(' | ')}`);
  }
  assert.ok(!links.some((link) => link.trim().startsWith('AI')), 'the AI section is listed');
  // One area at a time.
  assert.equal(await rowOf(page, 'Entries').count(), 0);
  await inArea(page, 'Limits');
  assert.match(page.url(), /\/instance\/settings\/quotas$/, 'the section is not in the address');
  assert.equal(await rowOf(page, 'Minimum length').count(), 0);

  await page.locator('[data-value="quotas.items"]').getByRole('spinbutton').first().fill('500');
  await inArea(page, 'Signing in');
  await page.getByRole('spinbutton', { name: 'Digits, at least' }).fill('2');
  const bar = barOf(page);
  await bar.getByText('2 changes').waitFor();
  await bar.getByRole('button', { name: 'Save' }).click();
  await page.getByText('Saved.').first().waitFor({ timeout: 10_000 });
  assert.equal(sent.at(-1).quotas.items.value, 500, 'the other section\'s change was lost');
  assert.equal(sent.at(-1).sign_in.min_digits.value, 2);
});

test('chromium: an undecided value is saved as its kind, every kind from its own control', async (t) => {
  const browser = await sharedChromium(t);
  const { page, sent, close } = await open(browser);
  t.after(close);

  const form = page.locator('main');

  const digits = form.getByRole('spinbutton', { name: 'Digits, at least' });
  assert.equal(await digits.getAttribute('min'), '0');
  await digits.fill('2');
  await choose(form.getByRole('combobox', { name: 'Check against known breaches' }), 'true');
  // A list of choices is the design system's ticks, named by its row and described as undecided
  // until one is ticked.
  const ways = form.getByRole('group', { name: 'Ways to sign in', exact: true });
  assert.equal(await describedBy(ways), 'Each workspace decides');
  await ways.getByRole('checkbox', { name: 'Password' }).check();
  assert.equal(await describedBy(ways), '', 'a decided list still says each workspace decides');
  await inArea(page, 'Legal information');
  await form.getByRole('textbox', { name: 'Accessibility' }).fill('https://provider.example/a11y');
  // The statement's lock: a link is replaced by a workspace's own, or not.
  const locks = form.getByRole('combobox', { name: 'Workspaces may' });
  assert.ok(await locks.count() > 0);
  await inArea(page, 'Language and time');
  await choose(form.getByRole('combobox', { name: 'The week starts on' }), 'SUNDAY');
  // No lock for a language, a zone or a week start.
  assert.equal(await form.locator('[data-value="localisation.week_start"]').getByRole('combobox', { name: 'Workspaces may' }).count(), 0);

  await barOf(page).getByRole('button', { name: 'Save' }).click();
  await page.getByText('Saved.').first().waitFor({ timeout: 10_000 });

  const body = sent.at(-1);
  assert.deepEqual(body.sign_in.min_digits, { set: true, value: 2, locked: false });
  assert.equal(typeof body.sign_in.min_length.value, 'number');
  assert.equal(body.sign_in.breach_check.value, true);
  assert.deepEqual(body.sign_in.methods.value, ['PASSWORD']);
  assert.equal(body.localisation.week_start.value, 'SUNDAY');
  assert.equal(body.legal.accessibility_url.value, 'https://provider.example/a11y');
  assert.equal(body.localisation.time_zone, undefined, 'an undecided key is not sent');
  // Nothing read-only goes back.
  assert.equal(body.sign_in.min_length.kind, undefined);
});

// The terms' version sits beside its link, and its lock - which is the link's - reads the link's
// while the form is open, not the one the server last answered.
test("chromium: the terms' version follows its link, in place and in its lock", async (t) => {
  const browser = await sharedChromium(t);
  const replace = { kind: 'LINK', workspace_may: 'REPLACE' };
  const level = {
    ...LEVEL,
    legal: {
      imprint_url: { set: false, locked: false, ...replace, position: 0 },
      privacy_url: { set: false, locked: false, ...replace, position: 1 },
      terms_url: { set: true, value: 'https://provider.example/terms', locked: false, ...replace, position: 2 },
      terms_version: { set: true, value: '3', locked: false, kind: 'TEXT', workspace_may: 'REPLACE', position: 3 },
      accessibility_url: { set: false, locked: false, ...replace, position: 4 },
    },
  };
  const { page, close } = await open(browser, { level });
  t.after(close);

  await inArea(page, 'Legal information');
  const form = page.locator('main');
  const order = await form.locator('[data-value^="legal."]').evaluateAll(
    (rows) => rows.map((row) => row.getAttribute('data-value')),
  );
  assert.deepEqual(order, ['legal.imprint_url', 'legal.privacy_url', 'legal.terms_url', 'legal.terms_version', 'legal.accessibility_url']);

  const lockOf = (key) => form.locator(`[data-value="legal.${key}"]`).getByRole('combobox', { name: 'Workspaces may' });
  await choose(lockOf('terms_url'), 'locked');
  assert.equal(await chosenValue(lockOf('terms_version')), 'locked');
  assert.equal(await chosenLabel(lockOf('terms_version')), 'not change it');
  await choose(lockOf('terms_url'), 'open');
  assert.equal(await chosenValue(lockOf('terms_version')), 'open');
});

test('chromium: a refusal lands at the value it is about', async (t) => {
  const browser = await sharedChromium(t);
  const { page, close } = await open(browser, {
    refuse: {
      type: 'about:blank', title: 'validation_failed', status: 422, code: 'validation_failed',
      detail_code: 'auth.policy_value_invalid', params: { switch: 'quotas.items' },
      field_errors: [{ path: '/quotas/items', code: 'auth.policy_value_invalid' }],
    },
  });
  t.after(close);

  // No save stands under untouched values: the bar comes with the first change (UC-WRK-32 check 3).
  const bar = page.getByRole('region', { name: 'Unsaved changes' });
  assert.equal(await bar.count(), 0);
  await inArea(page, 'Limits');
  const field = page.locator('[data-value="quotas.items"]');
  await field.getByRole('spinbutton').first().fill('123');
  await bar.getByText('1 change').waitFor();
  await bar.getByRole('button', { name: /Save/ }).click();
  await field.getByRole('alert').or(field.locator('[aria-invalid="true"]')).first().waitFor({ timeout: 10_000 });
});

// UC-INS-09 check 8: the save is made on the version the screen read, and when somebody else saved
// first the screen says so - and keeps what this operator typed, so nothing of theirs vanishes.
test('chromium: a save on values somebody else saved since says so and keeps the draft', async (t) => {
  const browser = await sharedChromium(t);
  const { page, preconditions, close } = await open(browser, {
    level: { ...LEVEL, version: 4 },
    refuse: {
      type: 'about:blank', title: 'version_conflict', status: 409, code: 'version_conflict',
      detail_code: 'admin.instance_settings_version_conflict',
    },
  });
  t.after(close);

  const form = page.locator('main');
  await form.getByRole('spinbutton', { name: 'Digits, at least' }).fill('3');
  await barOf(page).getByRole('button', { name: 'Save' }).click();

  await page.getByText('Somebody else saved the installation’s defaults first')
    .or(page.getByText("Somebody else saved the installation's defaults first"))
    .first().waitFor({ timeout: 10_000 });
  assert.equal(preconditions.at(-1), '"4"');
  assert.equal(await chosenValue(form.getByRole('spinbutton', { name: 'Digits, at least' })), '3');
});

test('chromium: a level a file enforces is shown with its path and no control', async (t) => {
  const browser = await sharedChromium(t);
  const { page, close } = await open(browser, {
    // UC-INS-02 check 2: while a file enforces the level, the screen names it and offers no control.
    level: { ...LEVEL, is_enforced_from_file: true, source: '/etc/hubtask/instance.json' },
  });
  t.after(close);

  await page.getByText('/etc/hubtask/instance.json').waitFor({ timeout: 10_000 });
  assert.equal(await page.locator('main').getByRole('spinbutton').count(), 0, 'a value is offered for change');
  assert.equal(await page.locator('main').getByRole('combobox').count(), 0, 'a choice is offered for change');
});

test('chromium: at 375 px the form keeps every value and its lock inside the screen', async (t) => {
  const browser = await sharedChromium(t);
  const { page, close } = await open(browser, { width: 375 });
  t.after(close);

  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  assert.ok(overflow <= 0, `the page scrolls sideways by ${overflow}px`);
});

// P-12: a language is named, not its tag, and stored files are a size - in the table and at the
// field that takes the bytes.
test('chromium: a language is named and stored files are a size', async (t) => {
  const browser = await sharedChromium(t);
  const level = {
    ...LEVEL,
    quotas: { ...LEVEL.quotas, media_bytes: { set: true, value: 10737418240, locked: false, kind: 'COUNT', minimum: 0, workspace_may: 'RAISE' } },
  };
  const { page, close } = await open(browser, { level });
  t.after(close);

  await inArea(page, 'Language and time');
  const language = await said(page, 'Language');
  assert.match(language, /Deutsch/, language);
  await inArea(page, 'Limits');
  const stored = await rowOf(page, 'Stored files').textContent() ?? '';
  assert.match(stored, /10\.7\s?GB/, stored);

  const form = page.locator('main');
  await inArea(page, 'Language and time');
  const options = await labelsOffered(form.getByRole('combobox', { name: 'Language' }));
  assert.ok(options.some((each) => /English/.test(each)) && options.some((each) => /Deutsch/.test(each)), options.join(' | '));
  assert.ok(!options.includes('en') && !options.includes('de'), options.join(' | '));
  // UC-ID-12 check 1, at the installation: the strictest choice covers sign-ins with a password.
  await inArea(page, 'Signing in');
  const factor = await labelsOffered(form.getByRole('combobox', { name: 'A second factor is required of' }));
  assert.ok(factor.includes('Everyone signing in with a password'), factor.join(' | '));
  await inArea(page, 'Limits');
  const field = await form.locator('[data-value="quotas.media_bytes"]').textContent() ?? '';
  assert.match(field, /That is 10\.7\s?GB/, field);
});

// The provider's account link among the legal links (UC-INS-13 check 11): in multi mode its lock says
// what plans may, and a level without plans - single mode - answers no lock, so none is offered.
test('chromium: the account link is drawn with what plans may, and without a lock where there are none', async (t) => {
  const browser = await sharedChromium(t);
  const multi = {
    ...LEVEL,
    legal: { ...LEVEL.legal, account_url: { set: true, value: 'https://shop.example/account', locked: false, kind: 'LINK', workspace_may: 'PLAN_REPLACE' } },
  };
  const { page, close } = await open(browser, { level: multi });
  t.after(close);
  await inArea(page, 'Legal information');
  const account = await said(page, 'Provider\'s account page');
  assert.match(account, /shop\.example\/account/, account);
  assert.match(account, /set their own \(plans\)/, account);

  const single = { ...LEVEL, legal: { ...LEVEL.legal, account_url: { set: false, locked: false, kind: 'LINK' } } };
  const second = await open(browser, { level: single });
  t.after(second.close);
  await inArea(second.page, 'Legal information');
  const plain = await said(second.page, 'Provider\'s account page');
  assert.doesNotMatch(plain, /plans|their own|change it/);
});

// UC-INS-22 check 10, the installation's half: whether workspaces may show their own name and logo
// is a default with its lock, drawn and sent like every other switch of the sign-in rule.
test('chromium: the switch for a workspace\'s own name and logo is a default with its lock', async (t) => {
  const browser = await sharedChromium(t);
  const level = { ...LEVEL, sign_in: { ...LEVEL.sign_in, own_branding: { set: true, value: false, locked: true, kind: 'FLAG', ...tighten } } };
  const { page, close } = await open(browser, { level });
  t.after(close);
  const words = await said(page, 'Workspaces may show their own name and logo');
  assert.match(words, /not change it/, words);
  assert.match(words, /· Off ·/, words);
});
