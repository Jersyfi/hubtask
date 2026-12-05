// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Notes are the base's (scene #s12 *Before*), UC-DOC-19 checks 1, 2, 3 and 4 and UC-WRK-50 check 18
// (a note moved to another hub after its pre-check), walked in a hub that does not use the Wiki:
//
// * UC-DOC-19 check 1 - the one button offers *Note* there, the hub's sidebar lists its notes, and
//   the search finds a note with nothing switched on;
// * UC-DOC-19 check 2 - *My notes* is no row of *For you*; its page holds the reader's notes where
//   private hubs are allowed, a workspace of one included, and is neither offered nor missed where
//   they are not;
// * UC-DOC-19 check 3 - the note's history is one of its acts: an earlier version read and brought
//   back;
// * UC-DOC-19 check 4 - no comment, share, cover or template is offered and no screen says a Wiki
//   word; *Add a page below* adds the Wiki to the hub, offered to whoever may shape it where the
//   workspace allows the Wiki;
// * UC-DOC-19 check 5 - the Wiki switched on in the hub gives the same note its tools where it
//   stands, and switched off again the note reads as before;
// * UC-DOC-19 check 7 - offline the note says that writing it waits for a connection;
// * UC-DOC-19 check 6 - *Make an entry from this note*, *Write a note about this entry* on an entry,
//   and an arrival filed as a note;
// * UC-WRK-50 check 18 - *Move to another hub* asks the pre-check, says what it found in words and
//   moves.
//
// The server's halves are core/application/service/knowledge/Notes_test.go,
// core/application/service/knowledge/MoveToHub_test.go, test/integration/page_move_to_hub_test.go,
// core/application/service/knowledge/NoteEntry_test.go and core/application/service/jumble/Filing_test.go.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { sharedChromium } from './browser.mjs';
import { WORKSPACE } from './fixture.mjs';
import { ACCOUNT, ARRIVALS, ENTRIES, IT, PD, PD_PAGES, WEB, open, pageRead, served, side } from './kompassstub.mjs';
import { choose } from './choose.mjs';

test.after(() => served.close());

const HANDBOOK = PD_PAGES[0];

/** A note as the contract's `Page` answers it. */
function asPage({ order_key: _order, ...found }) {
  return {
    icon: null, position: 'a1', content_language: 'en', owner_id: null, verified_until: null, verified_at: null, verified_by: null, due_for_review: false,
    archived: false, restricted: false, daily_for: null, trashed_at: null, created_by: ACCOUNT.id, created_at: '2026-11-01T08:00:00Z',
    updated_by: ACCOUNT.id, updated_at: '2026-11-06T10:00:00Z', ...found,
  };
}
/** An entry as the contract's `WorkItem` answers it. */
const asEntry = ({ labels: _labels, ...found }) => found;

/** The Wiki's words, which a hub without it never says (UC-DOC-19 check 4). */
const WIKI_WORDS = /\b(pages?|templates?|comments?|wiki)\b/giu;
/** The Wiki's words in a text, but those of `kept`: an entry's own templates and comments are the base's. */
const wikiWordsIn = (text, kept = []) => (text.match(WIKI_WORDS) ?? []).filter((word) => !kept.some((each) => each.test(word)));
const ENTRY_OWN = [/^templates?$/iu, /^comments?$/iu];

/**
 * The handbook opened by its owner in a hub without the Wiki, in a workspace that allows it unless
 * `wikiAllowed` is false; answers the move and the switch.
 */
async function opened(browser, t, { owner = true, wikiAllowed = true } = {}) {
  const { page, failures, close } = await open(browser, {
    modulesOn: wikiAllowed ? ['PLANNING', 'KNOWLEDGE'] : ['PLANNING'], hubModules: { [PD.id]: ['PLANNING'] }, owner, path: `/pages/${HANDBOOK.id}`,
  });
  t.after(close);
  const seen = { previews: [], moves: [], switches: [] };
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace('/api/v1', '');
    if (path === `/pages/${HANDBOOK.id}:move-to-hub-preview`) {
      seen.previews.push(request.postDataJSON());
      return route.fulfill({ json: { movable: true, obstacles: [], consequences: [{ code: 'pages.move_takes_subpages', params: { count: '2' } }] } });
    }
    if (path === `/pages/${HANDBOOK.id}:move-to-hub` && request.method() === 'POST') {
      seen.moves.push(request.postDataJSON());
      return route.fulfill({ json: asPage({ ...HANDBOOK, hub_id: IT.id, version: 2 }) });
    }
    if (path === '/tenant/modules/KNOWLEDGE' && request.method() === 'PUT') {
      seen.switches.push(request.postDataJSON());
      return route.fulfill({ json: { data: [] } });
    }
    return route.fallback();
  });
  await page.locator('[data-page-head]').waitFor({ timeout: 10_000 });
  return { page, failures, seen };
}

test('a note in a hub without the Wiki: its acts in one row, no Wiki word, and Add a page below for the owner (UC-DOC-19 checks 3, 4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures } = await opened(browser, t);
  const acts = page.locator('[data-note-acts]');
  await acts.getByRole('button', { name: /^History/ }).waitFor({ timeout: 10_000 });
  assert.deepEqual(
    (await acts.getByRole('button').allTextContents()).map((each) => each.trim().replace(/ · .*/u, '')),
    ['History', 'Move to another hub', 'Export', 'Copy'],
    'the note\'s acts, in #s12\'s order',
  );
  assert.equal(await page.locator('[data-page-comments]').count(), 0, 'a comment is the Wiki\'s');
  assert.equal(await page.locator('[data-page-share]').count(), 0, 'sharing is the Wiki\'s');
  assert.equal(await page.locator('[data-page-cover-add]').count(), 0, 'a cover is the Wiki\'s');
  const grow = page.locator('[data-add-page-below]');
  assert.match(await grow.innerText(), /Add a page below\s+Adds the Wiki to this hub\./u);
  // No Wiki word on the note's screen and in the sidebar, the offer to add it aside.
  const said = (await page.locator('main').innerText()).replace(await grow.innerText(), '');
  assert.deepEqual(said.match(WIKI_WORDS) ?? [], [], 'the note\'s screen says a Wiki word');
  assert.deepEqual((await side(page).innerText()).match(WIKI_WORDS) ?? [], [], 'the sidebar says a Wiki word');
  assert.deepEqual(failures, []);
});

test('the create menu, the hub\'s settings and an entry say no Wiki word without the Wiki (UC-DOC-19 check 4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures } = await opened(browser, t);
  // The create menu where the hub is the place: *From template …* names the entries' templates.
  await page.goto(`${served.origin}/hubs/${PD.id}`);
  await page.getByRole('banner').getByRole('button', { name: 'Create' }).click();
  const create = page.getByRole('group', { name: 'Create' });
  await create.locator('[data-kind="note"]').getByText('Something to write down').waitFor({ timeout: 5_000 });
  assert.deepEqual(wikiWordsIn(await create.innerText(), ENTRY_OWN), [], 'the create menu says a Wiki word');
  await page.keyboard.press('Escape');
  await page.goto(`${served.origin}/hubs/${PD.id}/settings`);
  const settings = page.locator('main');
  await settings.getByRole('heading', { level: 1 }).waitFor({ timeout: 10_000 });
  // Its *Templates* are the entries' templates, the base's.
  assert.deepEqual(wikiWordsIn(await settings.innerText(), ENTRY_OWN), [], 'the hub\'s settings say a Wiki word');
  const entry = ENTRIES.find((each) => each.collection_id === WEB.id);
  await page.goto(`${served.origin}/items/${entry.id}`);
  const panel = page.locator('main');
  await panel.getByText(entry.title).first().waitFor({ timeout: 10_000 });
  // An entry's own comments and templates are the entry's, not the Wiki's; *Full page* is its layout.
  assert.deepEqual(wikiWordsIn((await panel.innerText()).replace(/full page/giu, ''), ENTRY_OWN), [], 'the entry says a Wiki word');
  assert.deepEqual(failures, []);
});

test('a note\'s row in the sidebar offers no ＋ without the Wiki, where nothing goes under a note (UC-DOC-19 check 4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures } = await opened(browser, t);
  const tree = side(page);
  const row = tree.getByRole('treeitem', { name: new RegExp(HANDBOOK.title) }).first();
  await row.waitFor({ timeout: 10_000 });
  // A row's acts stand where the pointer is, as a person sees them.
  await row.hover();
  await tree.getByRole('button', { name: `Manage ${HANDBOOK.title}` }).waitFor({ timeout: 5_000 });
  // *Contents* still creates a note at the top: the hub is writable, so the row's missing ＋ is the rule.
  assert.equal(await tree.getByRole('button', { name: 'Create in Contents' }).count(), 1, 'the sidebar offers no note at the top');
  assert.equal(await tree.getByRole('button', { name: `Create under “${HANDBOOK.title}”` }).count(), 0, 'a note offers a note under it without the Wiki');
  assert.deepEqual(failures, []);
});

test('Add a page below is not offered where the workspace has not allowed the Wiki (UC-DOC-19 check 4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page } = await opened(browser, t, { wikiAllowed: false });
  // The owner's role has answered once the menu offers what only a writer may.
  await page.getByRole('button', { name: 'More for this note' }).click();
  await page.getByRole('menuitem', { name: 'Make an entry from this note' }).waitFor({ timeout: 10_000 });
  await page.keyboard.press('Escape');
  assert.equal(await page.locator('[data-add-page-below]').count(), 0, 'a hub cannot switch on what the workspace has off');
});

test('the note\'s history reads an earlier version and brings it back without the Wiki (UC-DOC-19 check 3)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures } = await opened(browser, t);
  const older = 'An older welcome, brought back.';
  const versions = [
    { seq: 2, title: HANDBOOK.title, author_id: ACCOUNT.id, name: null, restored_from: null, size: 20, created_at: '2026-11-06T10:00:00Z' },
    { seq: 1, title: HANDBOOK.title, author_id: ACCOUNT.id, name: 'Before the move', restored_from: null, size: 31, created_at: '2026-11-04T16:05:00Z' },
  ];
  const restores = [];
  // The live document answers empty and asks for the client's state, as pagehistory's does.
  const varUint = (n) => {
    const out = [];
    while (n > 0x7f) { out.push(0x80 | (n & 0x7f)); n = Math.floor(n / 128); }
    out.push(n);
    return out;
  };
  await page.context().routeWebSocket(/\/realtime\/documents\/page\//, (ws) => {
    ws.onMessage(() => {});
    ws.send(Buffer.from([0, 1, ...varUint(2), 0, 0]));
    ws.send(Buffer.from([0, 0, ...varUint(1), 0]));
  });
  await page.route('**/api/v1/pages/**', (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace('/api/v1', '');
    if (path === `/pages/${HANDBOOK.id}/versions`) return route.fulfill({ json: { data: versions, page: { next_cursor: null, has_more: false } } });
    if (path === `/pages/${HANDBOOK.id}/versions/1`) return route.fulfill({ json: { ...versions[1], page_id: HANDBOOK.id, body: older } });
    if (path === `/pages/${HANDBOOK.id}/versions/2`) return route.fulfill({ json: { ...versions[0], page_id: HANDBOOK.id, body: 'Welcome to the team.' } });
    if (path === `/pages/${HANDBOOK.id}/versions/1:restore` && request.method() === 'POST') {
      restores.push(1);
      return route.fulfill({ json: { ...pageRead(HANDBOOK), body: older, version: 3 } });
    }
    return route.fallback();
  });
  await page.reload();
  const history = page.locator('[data-note-acts]').getByRole('button', { name: 'History · 2 versions' });
  await history.click();
  await page.getByRole('button', { name: /Before the move/ }).click();
  await page.getByText(older).first().waitFor({ timeout: 5_000 });
  const restored = page.waitForResponse((answer) => answer.url().endsWith(`/pages/${HANDBOOK.id}/versions/1:restore`), { timeout: 5_000 });
  await page.getByRole('button', { name: 'Bring this version back' }).click();
  await restored;
  assert.deepEqual(restores, [1], 'the version is not brought back');
  await page.getByRole('button', { name: 'Back to the note' }).click();
  await page.getByRole('textbox', { name: new RegExp(HANDBOOK.title) }).getByText(older).waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

// UC-DOC-19 check 2, UC-DOC-07 check 6: *My notes* is no row of *For you*. Its page holds the
// reader's notes where the workspace allows private hubs, a workspace of one person included, which
// offers nobody *Private* (UC-ID-16 check 8); where it does not allow them, the page says so, failing nothing.
const ONE = { several_people: false, private_hubs_offered: false };
const ruled = (value) => ({ ...WORKSPACE.sign_in_policy, private_hubs: { value, installation: true, lock: null, source: 'WORKSPACE', installation_source: 'DEFAULT' } });
for (const [name, answer, offered] of [
  ['private hubs are offered', { private_hubs_offered: true }, true],
  ['private hubs are not allowed', { private_hubs_offered: false, sign_in_policy: ruled(false) }, false],
  ['a workspace of one allows private hubs', { ...ONE, sign_in_policy: ruled(true) }, true],
  ['a workspace of one does not allow private hubs', { ...ONE, sign_in_policy: ruled(false) }, false],
]) {
  test(`My notes where ${name} (UC-DOC-19 check 2)`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, failures, close } = await open(browser, {
      modulesOn: ['PLANNING'], owner: true, path: '/notes',
      extra: async (route, request, url) => {
        if (url.pathname.endsWith('/api/v1/tenant') && request.method() === 'GET') {
          await route.fulfill({ json: { ...WORKSPACE, ...answer } });
          return true;
        }
        return false;
      },
    });
    t.after(close);
    const forYou = side(page).getByRole('list', { name: 'For you' });
    await forYou.getByRole('link', { name: 'Today' }).waitFor({ timeout: 10_000 });
    if (offered) {
      await page.getByRole('heading', { name: 'Your notes' }).waitFor({ timeout: 10_000 });
    } else {
      await page.getByText('No notes of your own here').waitFor({ timeout: 10_000 });
    }
    assert.equal(await forYou.getByRole('link', { name: 'My notes' }).count(), 0, 'My notes is a row of For you');
    assert.deepEqual((await page.locator('main').innerText()).match(WIKI_WORDS) ?? [], [], 'My notes says a Wiki word without the Wiki');
    assert.deepEqual(failures, []);
  });
}

test('the search finds a note with nothing switched on, and calls it a note (UC-DOC-19 check 1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser, { modulesOn: [], owner: true, path: '/search' });
  t.after(close);
  const asked = [];
  await page.route('**/api/v1/search:all', (route) => {
    asked.push(route.request().postDataJSON());
    const hit = { kind: 'PAGE', id: HANDBOOK.id, title: HANDBOOK.title, hub_id: PD.id, collection_id: null, tile: null, snippet: null, state: null, key: null, updated_at: null, created_at: null, author_id: null, on: null };
    return route.fulfill({ json: { data: [hit], facets: [{ kind: 'PAGE', count: 1, more: false }] } });
  });
  await page.locator('main [data-head="search"] input[role="combobox"]').fill('handbook');
  await page.locator(`[data-hit-row="${HANDBOOK.id}"]`).waitFor({ timeout: 10_000 });
  assert.ok(asked.at(-1).kinds.includes('PAGE'), 'the search does not ask for notes without the Wiki');
  assert.match(await page.locator('main nav [data-facet="PAGE"]').first().innerText(), /^Notes/u);
  assert.deepEqual(failures, []);
});

test('a member who may not shape the hub is not offered Add a page below (UC-DOC-19 check 4, P-05)', async (t) => {
  const browser = await sharedChromium(t);
  const { page } = await opened(browser, t, { owner: false });
  // The member's role is read before anything is said about what it does not offer.
  const roles = page.waitForResponse((answer) => new URL(answer.url()).pathname.endsWith('/memberships'), { timeout: 10_000 });
  await page.reload();
  await roles;
  await page.locator('[data-note-acts]').waitFor({ timeout: 10_000 });
  assert.equal(await page.locator('[data-add-page-below]').count(), 0);
});

test('Add a page below switches the Wiki on in this hub before anything else (UC-DOC-19 check 4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, seen } = await opened(browser, t);
  const switched = page.waitForResponse((answer) => answer.url().endsWith('/tenant/modules/KNOWLEDGE'), { timeout: 5_000 });
  await page.locator('[data-add-page-below]').getByRole('button', { name: 'Add' }).click();
  await switched;
  assert.equal(seen.switches.length, 1);
  assert.equal(seen.switches[0].hub_id, PD.id, 'the hub, not the workspace');
});

test('a note moves to another hub after the pre-check, which says what changes (UC-WRK-50 check 18)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, seen, failures } = await opened(browser, t);
  await page.locator('[data-note-acts]').getByRole('button', { name: 'Move to another hub' }).click();
  const dialog = page.getByRole('dialog', { name: `Move “${HANDBOOK.title}”` });
  await dialog.getByRole('radio', { name: IT.name }).click();
  await dialog.getByText('2 pages below go with it.').waitFor({ timeout: 5_000 });
  assert.deepEqual(seen.previews.at(-1), { target_hub_id: IT.id });
  await dialog.getByRole('button', { name: 'Move', exact: true }).click();
  await dialog.waitFor({ state: 'hidden', timeout: 5_000 });
  assert.deepEqual(seen.moves, [{ target_hub_id: IT.id }]);
  assert.deepEqual(failures, []);
});

test('a note makes an entry in a collection of its hub and stays (UC-DOC-19 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures } = await opened(browser, t);
  const made = [];
  await page.route(`**/api/v1/pages/${HANDBOOK.id}:make-entry`, (route) => {
    made.push(route.request().postDataJSON());
    return route.fulfill({ status: 201, json: asEntry({ ...ENTRIES[0], title: HANDBOOK.title }) });
  });
  await page.getByRole('button', { name: 'More for this note' }).click();
  await page.getByRole('menuitem', { name: 'Make an entry from this note' }).click();
  const dialog = page.getByRole('dialog', { name: `Make an entry from “${HANDBOOK.title}”` });
  await choose(dialog.getByLabel('Collection'), { label: WEB.name });
  await dialog.getByRole('button', { name: 'Make the entry' }).click();
  await page.waitForURL(`**/items/${ENTRIES[0].id}`, { timeout: 5_000 });
  assert.deepEqual(made, [{ collection_id: WEB.id }]);
  assert.deepEqual(failures, []);
});

test('an entry writes a note about itself, which opens (UC-DOC-19 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const entry = ENTRIES.find((each) => each.collection_id === WEB.id);
  const { page, failures, close } = await open(browser, { modulesOn: ['PLANNING'], owner: true, path: `/items/${entry.id}` });
  t.after(close);
  const asked = [];
  await page.route(`**/api/v1/items/${entry.id}:write-note`, (route) => {
    asked.push(route.request().postDataJSON());
    return route.fulfill({ status: 201, json: asPage({ ...HANDBOOK, title: entry.title }) });
  });
  await page.getByRole('button', { name: `Actions for ${entry.title}` }).first().click();
  await page.getByRole('menuitem', { name: 'Write a note about this entry' }).click();
  await page.waitForURL(`**/pages/${HANDBOOK.id}`, { timeout: 5_000 });
  assert.deepEqual(asked, [{}], 'the entry\'s own hub and title: the server\'s defaults');
  assert.deepEqual(failures, []);
});

test('an arrival in the inbox is filed as a note in a hub (UC-DOC-19 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser, { modulesOn: ['PLANNING'], owner: true, path: '/jumble' });
  t.after(close);
  const filed = [];
  await page.route('**/api/v1/jumble/destinations**', (route) =>
    route.fulfill({ json: { data: [{ id: WEB.id, name: WEB.name, hub_id: PD.id, hub_name: PD.name, hub_private: false }], page: { next_cursor: null, has_more: false } } }));
  await page.route(`**/api/v1/jumble/entries/${ARRIVALS[0].id}:file-as-note`, (route) => {
    filed.push(route.request().postDataJSON());
    return route.fulfill({ json: { ...ARRIVALS[0], status: 'PROCESSED', target_page_id: HANDBOOK.id } });
  });
  await page.reload();
  await page.locator('[data-file-as-note]').first().click();
  await choose(page.getByRole('combobox', { name: 'Hub', exact: true }), { label: PD.name });
  await page.getByRole('button', { name: 'File the note' }).click();
  await page.waitForURL(`**/pages/${HANDBOOK.id}`, { timeout: 5_000 });
  assert.deepEqual(filed, [{ hub_id: PD.id }]);
  assert.deepEqual(failures, []);
});

test('offline the note says that writing it waits for a connection (UC-DOC-19 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures } = await opened(browser, t);
  await page.context().setOffline(true);
  const notice = page.locator('[data-note-offline]');
  await notice.waitFor({ timeout: 10_000 });
  assert.match(await notice.innerText(), /writing it waits for a connection/u);
  // What writes waits, with the banner's reason; reading the history does not.
  const acts = page.locator('[data-note-acts]');
  for (const name of ['Move to another hub', 'Copy']) assert.equal(await acts.getByRole('button', { name }).getAttribute('aria-disabled'), 'true', `${name} is offered offline`);
  assert.equal(await page.locator('[data-add-page-below]').getByRole('button', { name: 'Add' }).getAttribute('aria-disabled'), 'true', 'Add a page below is offered offline');
  assert.equal(await acts.getByRole('button', { name: /^History/ }).getAttribute('aria-disabled'), null, 'the history is not read offline');
  await page.context().setOffline(false);
  await notice.waitFor({ state: 'detached', timeout: 10_000 });
  assert.deepEqual(failures, []);
});

// UC-DOC-19 check 5: the Wiki switched on in the hub's Settings → Products gives the same note the
// Wiki's tools where it stands; switched off again, the note reads as before and nothing is lost.
test('the Wiki switched on and off on one note: its tools come and go, the note stays (UC-DOC-19 check 5)', async (t) => {
  const browser = await sharedChromium(t);
  let isWikiOn = false;
  const switches = [];
  const states = () => [
    { module: 'PLANNING', on: true, source: 'WORKSPACE', options: [] },
    { module: 'KNOWLEDGE', on: isWikiOn, source: 'HUB', options: [] },
  ];
  const { page, failures, close } = await open(browser, {
    modulesOn: ['PLANNING', 'KNOWLEDGE'], owner: true, path: `/pages/${HANDBOOK.id}`,
    ready: (shown) => shown.locator('[data-page-head]'),
  });
  t.after(close);
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace('/api/v1', '');
    if (path === `/containers/${PD.id}/modules`) return route.fulfill({ json: { modules_on: isWikiOn ? ['PLANNING', 'KNOWLEDGE'] : ['PLANNING'] } });
    if (path === '/tenant/modules' && request.method() === 'GET') return route.fulfill({ json: { modules: states() } });
    if (path === '/tenant/modules/KNOWLEDGE/reach') return route.fulfill({ json: { module: 'KNOWLEDGE', on: true, people: 3, hub_id: PD.id, held: [] } });
    if (path === '/tenant/modules/KNOWLEDGE' && request.method() === 'PUT') {
      const body = request.postDataJSON();
      switches.push(body);
      isWikiOn = body.switch === 'ON';
      return route.fulfill({ json: { modules: states() } });
    }
    return route.fallback();
  });
  await page.reload();
  const acts = page.locator('[data-note-acts]');
  const body = page.getByText('Welcome to the team.').first();
  assert.equal(await acts.waitFor({ timeout: 10_000 }).then(() => true, () => false), true, 'without the Wiki the note does not draw its row of acts');
  assert.equal(await page.locator('[data-page-share]').count(), 0, 'sharing is drawn without the Wiki');

  const settings = async () => {
    await page.goto(`${served.origin}/hubs/${PD.id}/settings/modules`);
    const wiki = page.locator('[data-module="KNOWLEDGE"]').getByRole('switch', { name: 'On in this hub' });
    assert.equal(await wiki.waitFor({ timeout: 10_000 }).then(() => true, () => false), true, 'the Wiki\'s switch is not offered in the hub');
    return wiki;
  };
  const back = () => page.goto(`${served.origin}/pages/${HANDBOOK.id}`);
  const switched = () => page.waitForResponse((answer) => answer.url().endsWith('/tenant/modules/KNOWLEDGE') && answer.request().method() === 'PUT', { timeout: 5_000 });

  const on = await settings();
  const sentOn = switched();
  await on.click();
  await sentOn;
  assert.deepEqual(switches, [{ switch: 'ON', hub_id: PD.id }]);
  await back();
  const share = page.locator('[data-page-share]');
  assert.equal(await share.waitFor({ timeout: 10_000 }).then(() => true, () => false), true, 'with the Wiki the note does not gain its sharing where it stands');
  assert.equal(await page.locator('[data-page-cover-add]').count(), 1, 'with the Wiki the note does not gain its cover');
  assert.equal(await acts.count(), 0, 'with the Wiki the note keeps the base\'s row');
  // With the Wiki the page draws #s12 *After*'s row.
  assert.deepEqual(
    (await page.locator('[data-page-acts]').getByRole('button').allTextContents()).map((each) => each.trim().replace(/ · .*/u, '')),
    ['History', 'Comments', 'Page below'],
    'the page\'s acts, in #s12 *After*\'s order',
  );
  assert.equal(await body.isVisible(), true, 'the note\'s text is gone with the Wiki on');

  await (await settings()).click();
  const dialog = page.getByRole('dialog', { name: 'Switch Wiki off?', exact: true });
  assert.equal(await dialog.waitFor({ timeout: 5_000 }).then(() => true, () => false), true, 'switching the Wiki off does not ask first');
  const sentOff = switched();
  await dialog.getByRole('button', { name: 'Switch off', exact: true }).click();
  await sentOff;
  assert.deepEqual(switches, [{ switch: 'ON', hub_id: PD.id }, { switch: 'OFF', hub_id: PD.id }]);
  await back();
  assert.equal(await acts.waitFor({ timeout: 10_000 }).then(() => true, () => false), true, 'without the Wiki again the note does not read as a note');
  assert.equal(await page.locator('[data-page-share]').count(), 0, 'sharing stays without the Wiki');
  assert.equal(await page.getByText(HANDBOOK.title).first().isVisible(), true, 'the note\'s title is lost');
  assert.equal(await body.isVisible(), true, 'the note\'s text is lost');
  assert.deepEqual(failures, []);
});
