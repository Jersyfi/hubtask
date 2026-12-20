// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Your settings as a section (ADR-0065 decision 3), walked where the finding was made: a pinned
// column beside eight screens, two lists that are tables, and rows whose switches line up.
//
// The alignment is **measured**, not read off the DOM. "Each row draws its switches where its own
// text ends" and "every row draws them in the same two places" produce the same markup and
// different pictures, and the picture is what the owner was looking at: the longest category -
// *I am invited to the workspace* - pushed its switches out of line with every other row.
//
// Chromium only: what this asserts is layout, and the layout has no engine-specific part.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { ACCOUNT, MANIFEST, stub } from './fixture.mjs';
import { serve } from './serve.mjs';
import { ENROLLMENT, walkSetup } from './secondfactor.mjs';
import { choose, chosenValue, labelsOffered } from './choose.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');

/** Seven categories on one channel: the list a real installation answers, longest name included. */
const CATEGORIES = ['ASSIGNMENT', 'MEMBERSHIP', 'COMMENT', 'INVITATION', 'REMINDER', 'INTEGRATION', 'RETENTION'];

/** Three sessions and three devices: enough that a reader has to scan rather than read. */
const SESSIONS = [
  { id: 's-1', user_agent: 'Firefox on Linux', created_at: '2026-09-01T08:00:00Z', last_used_at: '2026-09-20T08:00:00Z', ip_class: '10.0.0.0/24', current: false },
  { id: 's-2', user_agent: 'Safari on iPhone', created_at: '2026-09-22T08:00:00Z', last_used_at: null, ip_class: null, current: false },
  { id: 's-3', user_agent: 'Chrome on macOS', created_at: '2026-09-10T08:00:00Z', last_used_at: '2026-09-23T08:00:00Z', ip_class: '10.0.1.0/24', current: true },
];
const DEVICES = [
  { id: 'd-1', display_name: 'Work laptop', platform: 'web', last_seen_at: '2026-09-23T07:00:00Z', blocked: false },
  { id: 'd-2', display_name: 'Old phone', platform: 'ios', last_seen_at: '2026-08-01T07:00:00Z', blocked: true },
];

async function answer(route) {
  const url = new URL(route.request().url());
  const path = url.pathname.replace(/^.*\/api\/v1/, '');
  if (path === '/meta/capabilities') {
    return route.fulfill({ json: { ...MANIFEST, notification_categories: CATEGORIES, notification_channels: ['EMAIL'] } });
  }
  if (path === '/auth/sessions') return route.fulfill({ json: SESSIONS });
  if (path === '/sync/devices') return route.fulfill({ json: DEVICES });
  if (path === `/accounts/${ACCOUNT.id}/notification-preferences`) {
    return route.fulfill({ json: { data: CATEGORIES.map((category) => ({ category, channel: 'EMAIL', enabled: true, include_title: false, is_default: true })) } });
  }
  return stub(route);
}

const served = await serve(DIST);
test.after(() => served.close());

async function open(browser, width = 1280) {
  const context = await browser.newContext({ viewport: { width, height: 900 } });
  await context.route('**/api/v1/**', answer);
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  const failures = [];
  page.on('pageerror', (error) => failures.push(`${new URL(page.url()).pathname}: ${error}`));
  return { page, failures, close: () => context.close() };
}

/** The section's screens, and the word each puts at the end of its trail. */
const SECTION = [
  ['/profile', 'You'],
  ['/profile/appearance', 'On this device'],
  ['/profile/notifications', 'What you are told about'],
  // Renamed with the sign-in work: the screen holds the password, the recovery codes and
  // the second factor, and was named after the second of the three.
  ['/profile/security', 'Password and sign-in'],
  ['/profile/sessions', 'Where you are signed in'],
  ['/profile/devices', 'Devices that synchronise'],
  ['/profile/apps', 'Apps you have allowed'],
  ['/profile/tokens', 'Access tokens'],
];

test('chromium: 1280 px — the settings are a section, and every screen says where it is', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser);
  t.after(close);

  await page.goto(`${served.origin}/profile`);
  const section = page.getByRole('navigation', { name: 'Your settings', exact: true });
  await section.waitFor({ timeout: 15_000 });

  // The section's own list replaces the workspace's tree rather than joining it.
  assert.equal(await page.getByRole('navigation', { name: 'Workspace' }).count(), 0, 'the workspace tree is drawn inside the section');
  const rows = (await section.getByRole('link').allTextContents()).map((row) => row.trim());
  assert.equal(rows[0], 'The workspace', `the first row is ${JSON.stringify(rows[0])}`);
  // The way out and twelve screens, the calendars pushed to, the file stores and the reader's own
  // rules and agents among them (the agents' row only while that module is on, as it is here).
  assert.deepEqual(rows, [
    'The workspace', 'Name and language', 'On this device', 'Notifications', 'Password and sign-in', 'Signed in',
    'Devices', 'Apps', 'Access tokens', 'Calendars', 'File stores', 'Rules', 'Agents',
  ]);

  const untrailed = [];
  const unheaded = [];
  const unmarked = [];
  for (const [route, word] of SECTION) {
    await page.goto(`${served.origin}${route}`);
    const trail = page.getByRole('navigation', { name: 'Where you are in your settings' });
    const shown = await trail.textContent({ timeout: 4_000 }).catch(() => undefined);
    if (!shown || !shown.includes('Your settings') || !shown.includes(word)) untrailed.push(route);
    // One `h1` per screen, whether drawn or read: two headings is two answers to what a page is.
    if ((await page.locator('main h1').count()) !== 1) unheaded.push(route);
    // And the column says where the reader is, on every one of them.
    if ((await section.locator('[aria-current="page"]').count()) !== 1) unmarked.push(route);
  }

  assert.deepEqual(untrailed, [], `these screens do not say where they are: ${untrailed.join(', ')}`);
  assert.deepEqual(unheaded, [], `these screens do not have exactly one heading: ${unheaded.join(', ')}`);
  assert.deepEqual(unmarked, [], `the column marks no row on these: ${unmarked.join(', ')}`);

  // The way out, which is what a section somebody cannot leave would be missing.
  await section.getByRole('link', { name: 'The workspace', exact: true }).click();
  await page.waitForFunction(() => location.pathname === '/', null, { timeout: 5_000 });

  assert.deepEqual(failures, []);
});

// *You* (ux-inventory.md §E7): the display name is the person's own, saved under the save bar with
// the language, and the avatar the frame draws follows it. An emptied name is said at the field and
// sent nowhere; a changed one is the one write `PATCH /accounts/me`, and the preferences are left.
for (const width of [375, 1280]) {
  test(`chromium: ${width} px — You: the name is changed under the save bar and the avatar follows`, async (t) => {
    const browser = await sharedChromium(t);
    const context = await browser.newContext({ viewport: { width, height: 900 } });
    t.after(() => context.close());
    let held = ACCOUNT;
    const sent = [];
    await context.route('**/api/v1/**', async (route) => {
      const request = route.request();
      const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
      if (path === '/accounts/me' && request.method() === 'PATCH') {
        sent.push(['PATCH /accounts/me', request.postDataJSON()]);
        held = { ...held, ...request.postDataJSON() };
        return route.fulfill({ json: held });
      }
      if (path.endsWith('/preferences')) sent.push([`${request.method()} ${path}`]);
      if (path === '/accounts/me') return route.fulfill({ json: held });
      return answer(route);
    });
    await context.addInitScript(() => {
      sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
      sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
    });
    const page = await context.newPage();
    const failures = [];
    page.on('pageerror', (error) => failures.push(String(error)));
    await page.goto(`${served.origin}/profile/you/name`);

    const name = page.getByRole('textbox', { name: /^Your name/ });
    await name.waitFor({ timeout: 15_000 });
    assert.equal(await chosenValue(name), ACCOUNT.display_name);
    assert.equal(await page.locator('main').getByRole('img', { name: ACCOUNT.display_name }).count(), 1, 'no avatar beside the name');

    await name.fill('   ');
    await page.getByRole('button', { name: 'Save', exact: true }).click();
    await page.getByText('Your name cannot be empty').waitFor({ timeout: 5_000 });
    assert.deepEqual(sent, [], 'an empty name was sent');

    await name.fill('Ada Lovelace');
    // The avatar is made from the name as it is typed: what the others will see.
    await page.locator('main').getByRole('img', { name: 'Ada Lovelace' }).waitFor({ timeout: 5_000 });
    await page.getByText('1 change').first().waitFor({ timeout: 5_000 });
    await page.getByRole('button', { name: 'Save', exact: true }).click();
    await page.getByText('Saved.').first().waitFor({ timeout: 5_000 });

    assert.deepEqual(sent, [['PATCH /accounts/me', { display_name: 'Ada Lovelace' }]], 'the save sent more or less than the name');
    // The frame re-read the account: the bar's account button names the person as they now are
    // (from medium up; a phone reaches the account through the bottom bar's *You*).
    if (width >= 1280) {
      await page.getByRole('banner').getByRole('button', { name: 'Ada Lovelace' }).waitFor({ timeout: 5_000 });
    }
    assert.equal(await page.getByRole('img', { name: ACCOUNT.display_name }).count(), 0, 'the old name is still drawn');
    assert.deepEqual(failures, []);
  });
}

// A picture of one's own (#1732, ux-inventory.md §E7): uploaded on *You* through the three media
// steps as usage AVATAR and set on `me`, drawn from the download URL the server answers - in place
// of the initials, beside the name and in the bar - and removed again, leaving the initials.
test('chromium: 1280 px — You: a picture of one’s own is uploaded, shown and removed', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  const PICTURE = '01a0e2e0-0000-7000-8000-0000000017c1';
  // One transparent pixel: what the content route hands out once the object is READY.
  const PIXEL = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==', 'base64');
  const content = `${served.origin}/api/v1/media/${PICTURE}:content`;
  const record = { id: PICTURE, usage: 'AVATAR', content_type: 'image/png', size: PIXEL.length, ref_count: 0, created_by: ACCOUNT.id, created_at: '2026-10-23T10:00:00Z' };
  const later = new Date(Date.now() + 5 * 60_000).toISOString();
  let held = ACCOUNT;
  const sent = [];
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const method = request.method();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/media' && method === 'POST') {
      sent.push(['POST /media', request.postDataJSON().usage]);
      return route.fulfill({ status: 201, json: { ...record, status: 'PENDING', upload: { url: `${content}?t=up`, method: 'PUT', expires_at: later } } });
    }
    if (path === `/media/${PICTURE}:content` && method === 'PUT') {
      sent.push(['PUT bytes']);
      return route.fulfill({ status: 204 });
    }
    if (path === `/media/${PICTURE}:content`) return route.fulfill({ status: 200, contentType: 'image/png', body: PIXEL });
    if (path === `/media/${PICTURE}:confirm`) {
      sent.push(['confirm']);
      return route.fulfill({ json: { ...record, status: 'READY' } });
    }
    if (path === `/media/${PICTURE}`) {
      return route.fulfill({ json: { ...record, status: 'READY', download: { url: `${content}?t=down`, method: 'GET', expires_at: later } } });
    }
    if (path === '/accounts/me/avatar') {
      sent.push([`${method} /accounts/me/avatar`, method === 'PUT' ? request.postDataJSON() : undefined]);
      held = method === 'PUT' ? { ...held, avatar_media_id: request.postDataJSON().media_id } : { ...held, avatar_media_id: null };
      return route.fulfill({ json: held });
    }
    if (path === '/accounts/me') return route.fulfill({ json: held });
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  const failures = [];
  page.on('pageerror', (error) => failures.push(String(error)));
  await page.goto(`${served.origin}/profile`);

  const beside = page.locator('main').getByRole('img', { name: ACCOUNT.display_name });
  await beside.waitFor({ timeout: 15_000 });
  assert.equal(await beside.locator('img').count(), 0, 'a picture is drawn before there is one');
  assert.equal(await page.getByRole('button', { name: 'Remove the picture' }).count(), 0, 'Remove is offered without a picture');

  await page.locator('input[type="file"]').setInputFiles({ name: 'me.png', mimeType: 'image/png', buffer: PIXEL });
  await page.getByText('Your picture is shown.').first().waitFor({ timeout: 10_000 });
  assert.deepEqual(sent, [
    ['POST /media', 'AVATAR'],
    ['PUT bytes'],
    ['confirm'],
    ['PUT /accounts/me/avatar', { media_id: PICTURE }],
  ], 'the picture took another way');

  // Drawn from the download URL the server answered, beside the name and in the bar's account button.
  await beside.locator(`img[src="${content}?t=down"]`).waitFor({ timeout: 10_000 });
  await page.getByRole('banner').locator(`img[src="${content}?t=down"]`).first().waitFor({ timeout: 10_000 });

  await page.getByRole('button', { name: 'Remove the picture' }).click();
  await page.getByText('Your initials are shown again.').first().waitFor({ timeout: 10_000 });
  assert.deepEqual(sent.at(-1), ['DELETE /accounts/me/avatar', undefined]);
  await beside.locator('img').waitFor({ state: 'detached', timeout: 10_000 });
  assert.deepEqual(failures, []);
});

// A picture the server refuses is said at its field: the reason is the upload's description, said
// once, and the focus stays on the upload so the person can choose again (scene pictures-refused).
test('chromium: 1280 px — You: a refused picture is said at its field', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/media' && request.method() === 'POST') {
      return route.fulfill({ status: 422, contentType: 'application/problem+json', body: JSON.stringify({ status: 422, code: 'media.avatar_not_an_image' }) });
    }
    if (path === '/accounts/me') return route.fulfill({ json: ACCOUNT });
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  const failures = [];
  page.on('pageerror', (error) => failures.push(String(error)));
  await page.goto(`${served.origin}/profile`);
  await page.locator('main').getByRole('img', { name: ACCOUNT.display_name }).waitFor({ timeout: 15_000 });

  await page.locator('input[type="file"]').setInputFiles({ name: 'clip.png', mimeType: 'image/png', buffer: Buffer.from('not a picture') });
  const upload = page.getByRole('button', { name: 'Upload a picture' });
  await page.getByText('A picture of yourself has to be').first().waitFor({ timeout: 10_000 });
  const described = await upload.evaluate((button) => document.getElementById(button.getAttribute('aria-describedby') ?? '')?.textContent?.trim() ?? '');
  assert.match(described, /A picture of yourself has to be/, 'the reason is not the upload\'s description');
  assert.equal(await page.locator('[role="alert"]', { hasText: 'A picture of yourself has to be' }).count(), 0, 'the reason is said twice');
  assert.equal(await page.evaluate(() => document.activeElement?.textContent?.trim()), 'Upload a picture');

  // A second refusal with the keyboard's focus already on the upload: the focus stays and the
  // reason is still its description. Whether it is said again is not asserted: that needs a
  // polite live region on `UploadField`'s error (stage 6, build-state.md §5).
  await upload.focus();
  assert.equal(await page.evaluate(() => document.activeElement?.textContent?.trim()), 'Upload a picture');
  await Promise.all([
    page.waitForResponse((response) => new URL(response.url()).pathname.endsWith('/media') && response.status() === 422),
    page.locator('input[type="file"]').setInputFiles({ name: 'clip-2.png', mimeType: 'image/png', buffer: Buffer.from('still not a picture') }),
  ]);
  await page.getByText('A picture of yourself has to be').first().waitFor({ timeout: 10_000 });
  const again = await upload.evaluate((button) => document.getElementById(button.getAttribute('aria-describedby') ?? '')?.textContent?.trim() ?? '');
  assert.match(again, /A picture of yourself has to be/, 'the second reason is not the upload\'s description');
  assert.equal(await page.evaluate(() => document.activeElement?.textContent?.trim()), 'Upload a picture', 'the focus left the upload');
  assert.deepEqual(failures, []);
});

// "Mark the moments" is the account's (ADR-0043), so it moved from *On this device* to *You*
// (ux-inventory.md §E7): the device screen keeps the theme and motion alone, and the switch on
// *You* writes the account's preference.
test('chromium: 1280 px — the moments are switched on You, and On this device keeps the device', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser);
  t.after(close);
  const written = [];
  await page.route(`**/api/v1/accounts/${ACCOUNT.id}/preferences`, (route) => {
    written.push(route.request().postDataJSON());
    return route.fulfill({ json: { ...ACCOUNT, ...route.request().postDataJSON() } });
  });

  await page.goto(`${served.origin}/profile/appearance`);
  await page.getByText('Light or dark').first().waitFor({ timeout: 15_000 });
  assert.equal(await page.getByLabel('Mark the moments').count(), 0, 'the moments are still on the device screen');

  await page.goto(`${served.origin}/profile/you/moments`);
  const moments = page.getByLabel('Mark the moments');
  await moments.waitFor({ timeout: 15_000 });
  await moments.click();
  await page.getByText('Moments are not marked any more.').first().waitFor({ timeout: 5_000 });
  assert.deepEqual(written, [{ celebrations: false }]);
  assert.deepEqual(failures, []);
});

test('chromium: 1280 px — what you are told about is a row per category, and every row’s switches line up', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser);
  t.after(close);

  await page.goto(`${served.origin}/profile/notifications`);
  // A setting is one row (page-system PS-11): the category's name, its boxes at the control's place.
  const table = page.locator('main');
  const rows = page.locator('[data-setting^="notify-"]');
  await rows.first().waitFor({ timeout: 15_000 });
  assert.equal(await rows.count(), CATEGORIES.length, 'a row per category');

  // The finding, measured: every "Tell me" sits at one x, and so does every "Name the entry".
  const columns = await rows.evaluateAll((all) =>
    all.map((row) => [...row.querySelectorAll('input[type="checkbox"]')].map((box) => Math.round(box.getBoundingClientRect().x))),
  );
  assert.equal(columns.length, CATEGORIES.length);
  const first = columns[0];
  for (const [index, row] of columns.entries()) {
    assert.deepEqual(row, first, `row ${index} draws its switches at ${row}, not at ${first}`);
  }

  // The one category nobody can switch off says why, rather than being absent or silently on.
  const invitation = table.locator('[data-setting^="notify-"]').filter({ hasText: 'I am invited to the workspace' });
  // Unavailable rather than natively disabled: focusable, and it says why (design-system.md §4).
  assert.equal(await invitation.locator('input[type="checkbox"][aria-disabled="true"]').count(), 1, 'the always-on row is switchable');

  assert.deepEqual(failures, []);
});

test('chromium: 1280 px — the two lists are tables, this device first and the newest after it', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser);
  t.after(close);

  await page.goto(`${served.origin}/profile/sessions`);
  const sessions = page.getByRole('table', { name: 'Where you are signed in' });
  await sessions.waitFor({ timeout: 15_000 });
  const clients = await sessions.locator('tbody tr.row td:first-child').allTextContents();
  // This device first, then the newest of the rest: the row somebody looks for is the one that
  // appeared while they were not looking.
  assert.deepEqual(
    clients.map((row) => row.trim().replace(/\s+/g, ' ')),
    ['Chrome on macOS This device', 'Safari on iPhone', 'Firefox on Linux'],
  );
  // A column per fact, so a reader scans down rather than reading every row to its end.
  assert.deepEqual(
    (await sessions.locator('thead th').allTextContents()).map((head) => head.trim()),
    ['Client', 'Signed in', 'Signed in with', 'Last active', 'Network', 'Actions'],
  );

  await page.goto(`${served.origin}/profile/devices`);
  const devices = page.getByRole('table', { name: 'Devices that synchronise' });
  await devices.waitFor({ timeout: 10_000 });
  assert.equal(await devices.locator('tbody tr.row').count(), DEVICES.length);
  // A forgotten device is blocked rather than erased, and the row says which it is.
  assert.equal(await devices.getByRole('row').filter({ hasText: 'Old phone' }).getByText('Forgotten').count(), 1);

  assert.deepEqual(failures, []);
});

// UC-ID-03 checks 5 and 6: where the workspace requires a second factor of this person, the profile
// says so and offers no way to turn it off; where nothing requires it, turning it off is offered.
test('chromium: 1280 px — the profile does not offer to turn off a factor the workspace requires', async (t) => {
  const browser = await sharedChromium(t);
  for (const required of [true, false]) {
    const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
    await context.route('**/api/v1/**', async (route) => {
      const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
      if (path === '/accounts/me') {
        return route.fulfill({ json: { ...ACCOUNT, has_second_factor: true, has_authenticator_app: true, authenticator_app_removable: !required, recovery_codes_remaining: 8, second_factor_required: required } });
      }
      return answer(route);
    });
    await context.addInitScript(() => {
      sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
      sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
    });
    const page = await context.newPage();
    await page.goto(`${served.origin}/profile/security/second-factor`);
    await page.getByText('Left: 8 of 10.').waitFor();
    const offered = await page.getByText('Turn the second factor off').count();
    const said = await page.getByText('Your workspace requires a second factor', { exact: false }).count();
    if (required) {
      assert.equal(offered, 0, 'turning off is offered although the workspace requires the factor');
      assert.ok(said > 0, 'the profile does not say why there is no way to turn it off');
    } else {
      assert.equal(offered, 1, 'turning off is not offered although nothing requires the factor');
      assert.equal(said, 0);
    }
    await context.close();
  }
});

// UC-ID-12 check 1: who needs a second factor is set in one place, the sign-in screen. The
// Workspace screen had its own switch for it, stored apart from the rule and able to disagree.
test('chromium: 1280 px — the workspace screen has no second-factor switch of its own', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  await context.route('**/api/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/tenant') {
      return route.fulfill({ json: { id: 'w1', slug: 'acme', display_name: 'Acme', status: 'ACTIVE', default_locale: 'en', default_time_zone: 'Europe/Berlin', require_admin_totp: true, created_at: '2026-09-01T00:00:00Z', version: 3 } });
    }
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/administration/workspace`);
  await page.waitForFunction(() => [...document.querySelectorAll('input')].some((input) => input.value === 'Acme'), null, { timeout: 15_000 });
  assert.equal(await page.getByText('Administrators need a second factor').count(), 0, 'the second place for the rule is still there');
  // The screen holds switches of its own (pages by public link among them); none is the factor's.
  assert.equal(await page.getByRole('switch', { name: /second factor|two-factor|TOTP/i }).count(), 0, 'a second-factor switch is left on the workspace screen');
  assert.equal(await page.getByRole('checkbox', { name: /second factor|two-factor|TOTP/i }).count(), 0, 'a second-factor box is left on the workspace screen');
});

// UC-ID-03 checks 1 and 2 on the profile: the same walk the forced setup during sign-in takes, and
// *Continue* ends it with the factor on and the codes gone from the screen.
test('chromium: 375 px — setting up a second factor on the profile confirms in the code field and shows the codes once', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 375, height: 812 }, permissions: ['clipboard-read', 'clipboard-write'] });
  t.after(() => context.close());
  const sent = {};
  let armed = false;
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/auth/mfa/totp:enroll') {
      sent.enroll = request.postDataJSON();
      return route.fulfill({ json: ENROLLMENT });
    }
    if (path === '/auth/mfa/totp:confirm') {
      sent.confirm = request.postDataJSON();
      armed = true;
      return route.fulfill({ json: { armed: true } });
    }
    if (path === '/accounts/me') {
      return route.fulfill({ json: { ...ACCOUNT, has_second_factor: armed, has_authenticator_app: armed, authenticator_app_removable: armed, ...(armed ? { recovery_codes_remaining: 10 } : {}) } });
    }
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  const failures = [];
  page.on('pageerror', (error) => failures.push(String(error)));

  await page.goto(`${served.origin}/profile/security/second-factor/new`);
  await walkSetup(page, sent, {
    // design-system.md's narrowest width: the secret and the code field fit it, and nothing - the
    // bottom bar included - is pushed past it.
    atSecret: async () => {
      const wide = await page.evaluate(() => document.documentElement.scrollWidth);
      assert.ok(wide <= 375, `the setup is ${wide} px wide at 375 px`);
    },
    // Confirmed: the factor is on while the ten codes are shown, and the card above them says so.
    atCodes: async () => {
      assert.equal(await page.getByText('Off. Your password', { exact: false }).count(), 0, 'the card says the factor is off while its codes are shown');
      assert.equal(await page.getByText('no second factor on this account yet', { exact: false }).count(), 0, 'the card says there is no factor while its codes are shown');
    },
  });
  assert.deepEqual(sent.enroll, {}, 'a signed-in setup presents no pending credential');
  assert.equal(sent.confirm?.pending_token, undefined);

  await page.getByText('The second factor is on.', { exact: false }).first().waitFor();
  assert.equal(await page.getByText(ENROLLMENT.recovery_codes[0]).count(), 0, 'the codes outlived the panel');
  assert.deepEqual(failures, []);
});

// UC-ID-05 check 5: an account that signs in only through a provider has no password, so the profile
// offers no password change, and no proof it is asked for is a password - a step-up names nothing
// it could give and the dialog says so instead of drawing a field.
test('chromium: 1280 px — a provider-only account is offered no password and asked for none', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  await context.route('**/api/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/accounts/me') {
      return route.fulfill({ json: { ...ACCOUNT, has_password: false, has_second_factor: true, has_authenticator_app: true, authenticator_app_removable: true, recovery_codes_remaining: 4 } });
    }
    if (path === '/auth/mfa/recovery:regenerate') {
      return route.fulfill({ status: 403, json: { code: 'errors.forbidden', detail_code: 'auth.step_up_required', status: 403, params: { methods: 'TOTP' }, request_id: 'req_s' } });
    }
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/profile/security/second-factor`);
  await page.getByText('Left: 4 of 10.').waitFor();

  // The *Password* section says why there is nothing to change, and offers no change.
  await page.goto(`${served.origin}/profile/security/password`);
  await page.getByText('signs in through a provider', { exact: false }).first().waitFor();
  assert.equal(await page.getByRole('button', { name: 'Change password…' }).count(), 0, 'a password change is offered to an account without one');
  assert.equal(await page.locator('input[autocomplete="current-password"]').count(), 0, 'a password is asked for on the profile');
  await page.goto(`${served.origin}/profile/security/second-factor`);
  await page.getByText('Left: 4 of 10.').waitFor();

  await page.getByRole('button', { name: 'Make new codes' }).click();
  const dialog = page.getByRole('dialog');
  await dialog.waitFor();
  assert.equal(await dialog.locator('input[type="password"]').count(), 0, 'the step-up asks a provider-only account for a password');
  // The account holds a factor and no password, so the server names the code alone and the dialog
  // asks for nothing else. (A refusal naming nothing at all is `stepup.test.ts`'s.)
  assert.equal(await dialog.locator('input[autocomplete="one-time-code"]').count(), 1, 'the dialog does not ask for the code');
});

// UC-ID-03 check 6, UC-ID-05 check 5: a provider-only member with a factor turns it off. The
// profile offers it where nothing requires the factor, asks for no password, and the step-up takes
// the authenticator's code - the account's own way, named by the refusal.
test('chromium: 1280 px — a provider-only member turns the factor off with a code', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  let armed = true;
  const disables = [];
  const proofs = [];
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/accounts/me') {
      return route.fulfill({ json: { ...ACCOUNT, has_password: false, has_second_factor: armed, has_authenticator_app: armed, authenticator_app_removable: armed, second_factor_required: false, ...(armed ? { recovery_codes_remaining: 6 } : {}) } });
    }
    if (path === '/auth/mfa:disable') {
      const proof = request.headers()['x-hubtask-step-up'] ?? null;
      disables.push({ proof, body: request.postDataJSON() });
      if (proof !== 'hbt_sup_off') {
        return route.fulfill({ status: 403, json: { code: 'errors.forbidden', detail_code: 'auth.step_up_required', status: 403, params: { methods: 'TOTP RECOVERY PROVIDER', provider: 'Contoso Entra ID' }, request_id: 'req_s' } });
      }
      armed = false;
      return route.fulfill({ status: 204 });
    }
    if (path === '/auth/step-up') {
      proofs.push(request.postDataJSON());
      return route.fulfill({ status: 201, json: { step_up_token: 'hbt_sup_off', expires_at: '2099-01-01T00:00:00Z', method: 'TOTP' } });
    }
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/profile/security/second-factor`);
  await page.getByText('Left: 6 of 10.').waitFor();

  await page.getByText('Turn the second factor off').click();
  assert.equal(await page.locator('input[autocomplete="current-password"]').count(), 0, 'turning off asks for a password the account does not have');
  await page.getByRole('button', { name: 'Turn it off' }).click();

  const dialog = page.getByRole('dialog');
  await dialog.waitFor();
  assert.ok(await dialog.getByRole('button', { name: 'Confirm with Contoso Entra ID' }).isVisible(), 'the provider is not offered');
  await dialog.getByLabel('Code from your authenticator').fill('123456');
  await dialog.getByRole('button', { name: 'Prove it' }).click();

  await page.getByText('The second factor is off.').first().waitFor({ timeout: 15_000 });
  assert.deepEqual(proofs, [{ code: '123456' }]);
  assert.deepEqual(disables.map((each) => each.proof), [null, 'hbt_sup_off']);
  assert.ok(disables.every((each) => !('password' in (each.body ?? {}))), 'the deprecated password was sent');
});

// UC-ID-05 checks 1-3: the change asks for one proof - the step-up - and no second "current password";
// the rules list ticks under the one field; after saving the screen says every other session was
// signed out.
test('chromium: 1280 px — the password is changed with one proof, the rules ticking, and the sessions said', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  const changes = [];
  const proofs = [];
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/accounts/me') {
      return route.fulfill({ json: { ...ACCOUNT, has_password: true, has_second_factor: false, second_factor_required: false } });
    }
    if (path === '/auth/password' && request.method() === 'POST') {
      const proof = request.headers()['x-hubtask-step-up'] ?? null;
      changes.push({ proof, body: request.postDataJSON() });
      if (proof !== 'hbt_sup_pw') {
        return route.fulfill({ status: 403, json: { code: 'errors.forbidden', detail_code: 'auth.step_up_required', status: 403, params: { methods: 'PASSWORD' }, request_id: 'req_s' } });
      }
      return route.fulfill({ status: 204 });
    }
    if (path === '/auth/step-up') {
      proofs.push(request.postDataJSON());
      return route.fulfill({ status: 201, json: { step_up_token: 'hbt_sup_pw', expires_at: '2099-01-01T00:00:00Z', method: 'PASSWORD' } });
    }
    if (path === '/auth/sign-in-rules') {
      return route.fulfill({ json: {
        workspace_host: 'acme.hubtask.eu', methods: ['PASSWORD'], providers: [], legal: {},
        password: {
          min_length: 14, min_lowercase: 0, min_uppercase: 0, min_digits: 0, min_symbols: 0,
          min_classes: 0, max_repeat: null, common_passwords: true, context_words: true,
          breach_check: false, history_count: 0, not_current: false,
        },
      } });
    }
    if (path === '/auth/password:check') return route.fulfill({ json: { violations: [] } });
    if (path === '/meta/capabilities') {
      return route.fulfill({ json: { ...MANIFEST, features: { ...MANIFEST.features, sign_in_rules: true } } });
    }
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  // The change is a Dialog M from the *Password* section (page-system §9.5).
  await page.goto(`${served.origin}/profile/security/password`);
  await page.getByRole('button', { name: 'Change password…' }).click();
  const field = page.getByLabel(/^New password/);
  await field.waitFor();

  // One field: no "current password" beside the new one (check 1).
  assert.equal(await page.locator('input[autocomplete="current-password"]').count(), 0, 'a current-password field beside the step-up');
  // The rules list under it, ticking as the person types (check 2).
  const length = page.locator('li', { hasText: 'At least 14 characters' });
  await length.waitFor();
  assert.match(await length.innerText(), /Not met/, 'the rule is not listed before the first keystroke');
  await field.fill('short');
  assert.match(await length.innerText(), /Not met/);
  await field.fill('a long enough new passphrase for this account');
  await page.waitForFunction(() => {
    const row = [...document.querySelectorAll('li')].find((li) => li.textContent?.includes('At least 14 characters'));
    return row && !/Not met/.test(row.textContent ?? '');
  });

  await page.getByRole('button', { name: 'Change the password' }).click();
  const dialog = page.getByRole('dialog').filter({ has: page.getByLabel('Your password') });
  await dialog.waitFor();
  await dialog.getByLabel('Your password').fill('the old one');
  await dialog.getByRole('button', { name: 'Prove it' }).click();

  // Confirmed as a passing message of the frame, which moves nothing in either panel.
  await page.locator('[data-tone="success"]', { hasText: 'The password was changed.' }).waitFor({ timeout: 15_000 });
  assert.deepEqual(proofs, [{ password: 'the old one' }], 'the proof was asked more than once, or not at all');
  assert.deepEqual(changes.map((each) => each.proof), [null, 'hbt_sup_pw']);
  assert.deepEqual(Object.keys(changes[1].body), ['password'], 'the change carries more than the new password');
});

// UC-ID-03 checks 4-6: under a rule that requires a second factor, the profile offers no way
// to turn it off but does offer to replace the authenticator - behind the step-up, confirmed with the
// new app, and ending in ten new codes shown once.
test('chromium: 1280 px — under a requiring rule the authenticator is replaced, never turned off', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  const steps = [];
  const NEW = ['AAAA-BBBB-CCCC-DDDD', 'EEEE-FFFF-GGGG-HHHH', 'IIII-JJJJ-KKKK-LLLL', 'MMMM-NNNN-OOOO-PPPP', 'QQQQ-RRRR-SSSS-TTTT',
    'UUUU-VVVV-WWWW-XXXX', 'YYYY-ZZZZ-2222-3333', '4444-5555-6666-7777', '8888-9999-AAAA-BBBB', 'CCCC-DDDD-EEEE-FFFF'];
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/accounts/me') {
      return route.fulfill({ json: { ...ACCOUNT, has_second_factor: true, has_authenticator_app: true, authenticator_app_removable: false, recovery_codes_remaining: 7, second_factor_required: true } });
    }
    if (path === '/auth/mfa/totp:replace') {
      const proof = request.headers()['x-hubtask-step-up'] ?? null;
      steps.push(`replace ${proof}`);
      if (proof !== 'hbt_sup_rep') {
        return route.fulfill({ status: 403, json: { code: 'errors.forbidden', detail_code: 'auth.step_up_required', status: 403, params: { methods: 'TOTP RECOVERY' }, request_id: 'req_r' } });
      }
      return route.fulfill({ status: 201, json: { secret: 'JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP', otpauth_uri: 'otpauth://totp/Hubtask:bert@example.org?secret=JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP&issuer=Hubtask', expires_at: '2099-01-01T00:00:00Z' } });
    }
    if (path === '/auth/step-up') {
      steps.push('step-up');
      return route.fulfill({ status: 201, json: { step_up_token: 'hbt_sup_rep', expires_at: '2099-01-01T00:00:00Z', method: 'TOTP' } });
    }
    if (path === '/auth/mfa/totp/replacement:confirm') {
      steps.push(`confirm ${request.postDataJSON().code}`);
      return route.fulfill({ status: 201, json: { recovery_codes: NEW } });
    }
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/profile/security/second-factor`);
  await page.getByText('Left: 7 of 10.').waitFor();

  assert.equal(await page.getByText('Turn the second factor off').count(), 0, 'turning off is offered under a requiring rule');
  await page.getByText('Replace your authenticator').click();
  await page.getByRole('button', { name: 'Begin the replacement' }).click();

  const dialog = page.getByRole('dialog');
  await dialog.waitFor();
  await dialog.getByLabel('Code from your authenticator').fill('111111');
  await dialog.getByRole('button', { name: 'Prove it' }).click();

  await page.getByLabel('Code from the new authenticator').waitFor({ timeout: 15_000 });
  assert.ok(await page.getByText('JBSW Y3DP', { exact: false }).isVisible(), 'the new secret is not shown');
  await page.getByLabel('Code from the new authenticator').fill('222222');
  await page.getByRole('button', { name: 'Confirm and replace' }).click();

  // The ten new codes, once, behind the acknowledgement.
  await page.getByText('Ten new recovery codes.', { exact: false }).waitFor();
  assert.deepEqual(steps, ['replace null', 'step-up', 'replace hbt_sup_rep', 'confirm 222222']);
  await page.getByRole('checkbox').check();
  await page.getByRole('button', { name: 'Continue' }).click();
  await page.getByText('Your authenticator is replaced.', { exact: false }).first().waitFor();
});

// UC-ID-06 check 1: every open session is listed with its device and last use, the current one
// marked. UC-ID-06 check 3: once the session is ended, its next request fails and the card says
// "Your session ended." rather than a refusal.
test('chromium: every session is listed, this one marked, and an ended one says so on its next request', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  let ended = false;
  await context.route('**/api/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    // Only the list and the exchange are refused: a background pull of the page before the reload
    // would otherwise get a 401 that syncPull does not declare, whenever it outlasts the reload.
    if (ended && (path === '/auth/sessions' || path === '/auth/sessions:refresh')) {
      return route.fulfill({ status: 401, json: { code: 'errors.unauthenticated', status: 401, request_id: 'req_e2e' } });
    }
    if (path === '/auth/sessions') return route.fulfill({ json: SESSIONS });
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/profile/sessions`);
  await page.getByText('Safari on iPhone', { exact: true }).waitFor();

  const row = async (client) => (await page.locator('tr', { hasText: client }).innerText()).replace(/\s+/g, ' ');
  for (const client of ['Firefox on Linux', 'Safari on iPhone', 'Chrome on macOS']) {
    assert.equal(await page.locator('tr', { hasText: client }).count(), 1, `${client} is not listed once`);
  }
  assert.match(await row('Chrome on macOS'), /This device/);
  assert.doesNotMatch(await row('Firefox on Linux'), /This device/);
  assert.doesNotMatch(await row('Firefox on Linux'), /Not used since/, 'a used session shows no last use');
  assert.match(await row('Safari on iPhone'), /Not used since/);

  ended = true;
  await page.reload();
  await page.getByText('Your session ended.').waitFor({ timeout: 10_000 });
  assert.equal(await page.getByRole('alert').count(), 0, 'an ended session is told as a refusal');
});

// UC-ID-06 check 2: every session says how it was opened, in words, and the provider by its name.
test('chromium: 1280 px — every session says how it was opened', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  const opened = [
    { id: 'm1', user_agent: 'Firefox on Linux', created_at: '2026-09-01T08:00:00Z', last_used_at: null, ip_class: null, current: true, signed_in_with: 'PASSWORD_TOTP' },
    { id: 'm2', user_agent: 'Safari on iPhone', created_at: '2026-09-02T08:00:00Z', last_used_at: null, ip_class: null, current: false, signed_in_with: 'OIDC', signed_in_provider: 'Contoso Entra ID' },
    { id: 'm3', user_agent: 'Chrome on macOS', created_at: '2026-09-03T08:00:00Z', last_used_at: null, ip_class: null, current: false, signed_in_with: 'PASSWORD_RECOVERY' },
    { id: 'm4', user_agent: 'Edge on Windows', created_at: '2026-09-04T08:00:00Z', last_used_at: null, ip_class: null, current: false, signed_in_with: null },
    { id: 'm5', user_agent: 'Opera on Linux', created_at: '2026-09-05T08:00:00Z', last_used_at: null, ip_class: null, current: false, signed_in_with: 'PASSWORD' },
    { id: 'm6', user_agent: 'Vivaldi on macOS', created_at: '2026-09-06T08:00:00Z', last_used_at: null, ip_class: null, current: false, signed_in_with: 'INVITATION' },
    { id: 'm7', user_agent: 'Brave on Windows', created_at: '2026-09-07T08:00:00Z', last_used_at: null, ip_class: null, current: false, signed_in_with: 'RESET' },
  ];
  await context.route('**/api/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/auth/sessions') return route.fulfill({ json: opened });
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/profile/sessions`);
  await page.getByText('Safari on iPhone', { exact: true }).waitFor();

  const row = async (client) => (await page.locator('tr', { hasText: client }).innerText()).replace(/\s+/g, ' ');
  assert.match(await row('Firefox on Linux'), /Password and second factor/);
  assert.match(await row('Safari on iPhone'), /Contoso Entra ID/);
  assert.match(await row('Chrome on macOS'), /Recovery code/);
  assert.match(await row('Opera on Linux'), /Password(?! and)/);
  assert.match(await row('Vivaldi on macOS'), /Invitation/);
  assert.match(await row('Brave on Windows'), /Password reset/);
  assert.doesNotMatch(await row('Edge on Windows'), /OIDC|PASSWORD|undefined|null/);
});

// UC-ID-06 check 4: *Sign out everywhere else* ends every other session and leaves this one -
// the reader stays on the screen, signed in, and the list shows only this device.
test('chromium: signing out everywhere else keeps this session and shows it alone', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  let listed = SESSIONS;
  const sent = [];
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/auth/sessions:revoke-others' && request.method() === 'POST') {
      sent.push(path);
      listed = SESSIONS.filter((one) => one.current);
      return route.fulfill({ status: 204 });
    }
    if (path === '/auth/sessions' && request.method() === 'DELETE') {
      sent.push('DELETE /auth/sessions');
      return route.fulfill({ status: 204 });
    }
    if (path === '/auth/sessions') return route.fulfill({ json: listed });
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/profile/sessions`);
  await page.getByText('Safari on iPhone', { exact: true }).waitFor();

  assert.match(await page.getByText(/You stay signed in here/).textContent() ?? '', /every other session/);
  // A final act asks first (ux-inventory.md §E0); *Cancel* sends nothing. It is destructive, so it
  // is the head's ⋯ (page-system PS-6).
  const head = page.getByRole('button', { name: 'More for Where you are signed in' });
  const everywhere = async () => {
    await head.click();
    await page.getByRole('menuitem', { name: 'Sign out everywhere else' }).click();
  };
  await everywhere();
  const asked = page.getByRole('dialog', { name: 'Sign out everywhere else?' });
  await asked.waitFor({ timeout: 5_000 });
  await asked.getByRole('button', { name: 'Cancel' }).last().click();
  await asked.waitFor({ state: 'detached' });
  assert.deepEqual(sent, [], 'cancelling ended something');
  await everywhere();
  await asked.getByRole('button', { name: 'Sign out everywhere else' }).click();
  await page.getByText('Safari on iPhone', { exact: true }).waitFor({ state: 'detached' });

  assert.deepEqual(sent, ['/auth/sessions:revoke-others'], 'the screen ended this session too');
  const rows = await page.getByRole('table', { name: 'Where you are signed in' }).locator('tbody tr.row').count();
  assert.equal(rows, 1, 'more than this session is still listed');
  assert.equal(new URL(page.url()).pathname, '/profile/sessions', 'the reader was signed out');
  // Nothing else to end: the control is gone with the sessions it ended.
  assert.equal(await head.count(), 0);
});

// Ending one session, withdrawing an app and withdrawing a token take access away for good - nothing
// on the server brings them back - so each is a final act that asks in a dialog first
// (ux-inventory.md §E0, §E7). The dialog names what ends; *Cancel* sends nothing.
test('chromium: 1280 px — ending a session, an app and a token each asks first', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  const GRANT = { id: '01a0e2e0-0000-7000-8000-00000000f701', client_id: 'c-1', client_name: 'Calendar bridge', scopes: ['items:read'], granted_at: '2026-09-01T08:00:00Z' };
  const TOKEN = { id: '01a0e2e0-0000-7000-8000-00000000f702', name: 'Nightly script', scopes: ['items:read'], created_at: '2026-09-01T08:00:00Z', expires_at: '2027-09-01T08:00:00Z', revoked_at: null };
  const sent = [];
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (request.method() === 'DELETE' || (request.method() === 'POST' && /revoke|withdraw/.test(path))) {
      sent.push(`${request.method()} ${path}`);
      return route.fulfill({ status: 204 });
    }
    if (path === '/oauth/grants') return route.fulfill({ json: [GRANT] });
    if (path === '/auth/tokens') return route.fulfill({ json: [TOKEN] });
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();

  // Each is destructive, so it is the row's ⋯ (page-system PS-6).
  const fromMenu = (row, item) => async () => {
    await row.getByRole('button', { name: /^More for / }).click();
    await page.getByRole('menuitem', { name: item }).click();
  };
  const ask = async (open, title, confirm) => {
    await open();
    const dialog = page.getByRole('dialog', { name: title });
    await dialog.waitFor({ timeout: 5_000 });
    await dialog.getByRole('button', { name: 'Cancel' }).last().click();
    await dialog.waitFor({ state: 'detached' });
    assert.deepEqual(sent, [], `cancelling "${title}" sent ${sent.join(', ')}`);
    await open();
    await dialog.getByRole('button', { name: confirm, exact: true }).click();
    await dialog.waitFor({ state: 'detached' });
  };

  await page.goto(`${served.origin}/profile/sessions`);
  await page.getByText('Safari on iPhone', { exact: true }).waitFor({ timeout: 15_000 });
  const row = page.getByRole('row', { name: /Safari on iPhone/ });
  await ask(fromMenu(row, 'End session…'), 'End this session?', 'End');
  assert.equal(sent.length, 1, `ending one session sent ${sent.join(', ')}`);

  sent.length = 0;
  await page.goto(`${served.origin}/profile/apps`);
  const app = page.getByRole('row').filter({ hasText: 'Calendar bridge' });
  await app.waitFor({ timeout: 15_000 });
  await ask(fromMenu(app, 'Withdraw…'), 'Withdraw what Calendar bridge may do?', 'Withdraw');
  assert.equal(sent.length, 1, `withdrawing the app sent ${sent.join(', ')}`);

  sent.length = 0;
  await page.goto(`${served.origin}/profile/tokens`);
  const token = page.getByRole('row', { name: /Nightly script/ });
  await token.waitFor({ timeout: 15_000 });
  // What it may do is said in words, never as the scope's key (user-experience.md §5.4).
  await token.getByText('Read your entries').waitFor({ timeout: 5_000 });
  assert.equal(await token.getByText('items:read', { exact: true }).count(), 0, 'the scope is shown as its key');
  await ask(fromMenu(token, 'Withdraw…'), 'Withdraw Nightly script?', 'Withdraw');
  assert.equal(sent.length, 1, `withdrawing the token sent ${sent.join(', ')}`);
});

// UC-INS-09 checks 4 and 5: the workspace screen says the installation's language and zone beside
// its own, and offers a week start of its own whose empty choice names the installation's day.
test('chromium: 1280 px — the workspace screen names the installation\'s defaults and takes its own week start', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  const sent = [];
  const tenant = {
    id: 'w1', slug: 'acme', display_name: 'Acme', status: 'ACTIVE', default_locale: 'en', default_time_zone: 'Europe/Berlin',
    require_admin_totp: false, created_at: '2026-09-01T00:00:00Z', version: 3,
    installation_defaults: { locale: 'de', time_zone: 'Europe/Vienna', week_start: 'SUNDAY' },
  };
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/tenant' && request.method() === 'PATCH') {
      sent.push(request.postDataJSON());
      return route.fulfill({ json: { ...tenant, default_week_start: 'MONDAY', version: 4 } });
    }
    if (path === '/tenant') return route.fulfill({ json: tenant });
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/administration/workspace/language`);
  const weekStart = page.getByLabel('A week starts on', { exact: true });
  await weekStart.waitFor({ timeout: 15_000 });

  const text = (await page.locator('main').textContent()) ?? '';
  // A language by its name, never its tag (P-12).
  assert.match(text, /The installation's default: Deutsch[^.]*\./);
  assert.doesNotMatch(text, /default: de\./);
  const languages = await labelsOffered(page.getByLabel(/^Fallback language/));
  assert.ok(languages.some((each) => /English/.test(each)) && !languages.includes('en'), languages.join(', '));
  assert.match(text, /The installation's default: Europe\/Vienna\./);
  const choices = await labelsOffered(weekStart);
  assert.equal(choices[0], 'As the installation says: Sunday', choices.join(', '));
  // Following the installation, the week start carries the chip that says whose day it is
  // (UC-WRK-32 check 5); no save stands under the untouched form.
  assert.equal(await page.locator('[data-source="INSTANCE"]').count(), 1);
  assert.equal(await page.getByRole('button', { name: 'Save' }).count(), 0);

  await choose(weekStart, 'MONDAY');
  await page.getByRole('region', { name: 'Unsaved changes' }).getByText('1 change').waitFor();
  assert.equal(await page.locator('[data-source="INSTANCE"]').count(), 0);
  await page.getByRole('button', { name: 'Save' }).click();
  await page.getByText('Saved.').first().waitFor({ timeout: 10_000 });
  assert.deepEqual(sent.at(-1), { default_week_start: 'MONDAY' });
});

test('chromium: 1280 px — in a German session the settings menu is German throughout', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  await context.route('**/api/v1/**', (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/accounts/me') return route.fulfill({ json: { ...ACCOUNT, locale: 'de' } });
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/profile`);
  await page.waitForFunction(() => document.documentElement.lang === 'de', null, { timeout: 15_000 });
  const back = page.getByRole('link', { name: 'Der Arbeitsbereich', exact: true });
  await back.waitFor({ timeout: 15_000 });
  const rows = (await page.getByRole('link').allTextContents()).map((row) => row.trim());
  for (const english of ['The workspace', 'Name and language', 'Notifications', 'Signed in', 'Devices']) {
    assert.equal(rows.includes(english), false, `"${english}" is English in a German session: ${rows.join(', ')}`);
  }
  assert.ok(rows.includes('Name und Sprache'), rows.join(', '));
});

test('chromium: 1280 px — You: leaving a choice to the workspace names the workspace\'s value (user-experience.md §8.8)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser);
  t.after(close);
  await page.goto(`${served.origin}/profile/you/language`);
  // The fixture's workspace speaks English on UTC and decided no week start.
  const zone = page.locator('[data-setting="zone"]');
  await zone.waitFor({ timeout: 15_000 });
  const optionsOf = (setting) => labelsOffered(page.locator(`[data-setting="${setting}"] [role="combobox"]`));
  await labelsOffered(page.locator('[data-setting="zone"] [role="combobox"]'), { waitFor: "Use the workspace's: UTC" });
  assert.ok((await optionsOf('language')).includes("Use the workspace's: English"), (await optionsOf('language')).join(' | '));
  assert.ok((await optionsOf('week-start')).includes("Use the workspace's"), 'a week start the workspace never decided was named');
  assert.deepEqual(failures, []);
});

// UC-ID-03 check 3: the profile counts the recovery codes left, and none left is said in words -
// a sentence in a banner, not only a red number.
test('chromium: 1280 px — the security page says in words that no recovery code is left', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  let left = 0;
  await context.route('**/api/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/accounts/me') {
      return route.fulfill({ json: { ...ACCOUNT, has_second_factor: true, has_authenticator_app: true, authenticator_app_removable: true, recovery_codes_remaining: left } });
    }
    return answer(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/profile/security/second-factor`);
  const none = page.getByText('None left. Make new ones before your authenticator is out of reach.');
  await none.waitFor();
  assert.equal(await page.getByText(/^Left: \d+ of 10\.$/).count(), 0, 'zero is not drawn as a count');

  left = 3;
  await page.reload();
  await page.getByText('Left: 3 of 10.').waitFor();
  assert.equal(await none.count(), 0, 'the sentence for none left stays away while codes remain');
});
