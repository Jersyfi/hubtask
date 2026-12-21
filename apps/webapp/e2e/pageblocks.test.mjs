// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A page's formula, diagram and highlighted code (fourth answers, 2) are drawn under the product's
// content security policy: the formula as MathML, the diagram as a picture, the code in colours,
// each library loaded only once the page holds such a block.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { chromium } from 'playwright';

import { ACCOUNT, HUB, signedIn, stub } from './fixture.mjs';
import { pressArea } from './press.mjs';
import { serve } from './serve.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
// The interface's policy as presentation/webui sends it: no inline style, no eval.
const POLICY = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; " +
  "manifest-src 'self'; worker-src 'self' blob:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'";
const served = await serve(DIST, { headers: { 'content-security-policy': POLICY } });
test.after(() => served.close());

const PAGE_ID = '01a0e2e0-0000-7000-8000-000000000951';
const PAGE = {
  id: PAGE_ID, hub_id: HUB.id, parent_id: null, title: 'Formulas', icon: null, position: 'a1', template: false, content_language: null, owner_id: null,
  verified_until: null, verified_at: null, verified_by: null, due_for_review: false, archived: false, restricted: false, daily_for: null,
  trashed_at: null, created_by: ACCOUNT.id, created_at: '2026-10-01T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-10-02T09:00:00Z', version: 1,
};
const BODY = ['$$', 'a^2 + b^2 = c^2', '$$', '', '```mermaid', 'graph TD', '  A[Request] --> B[Done]', '```', '', '```go', 'func main() {}', '```', ''].join('\n');
const empty = { data: [], page: { next_cursor: null, has_more: false } };

test('a formula, a diagram and coloured code are drawn under the policy', async () => {
  const browser = await chromium.launch();
  try {
    const { page, failures, context } = await signedIn(browser, 1280, 900);
    const refused = [];
    page.on('console', (message) => { if (/Content Security Policy|Refused to/u.test(message.text())) refused.push(message.text()); });
    await context.unroute('**/api/v1/**');
    await context.route('**/api/v1/**', async (route) => {
      const path = new URL(route.request().url()).pathname.replace('/api/v1', '');
      if (path === `/hubs/${HUB.id}/pages`) return route.fulfill({ json: { ...empty, data: [PAGE] } });
      if (path === `/hubs/${HUB.id}/page-labels` || path === `/hubs/${HUB.id}/trashed-pages`) return route.fulfill({ json: empty });
      if (path === `/hubs/${HUB.id}/page-drafts`) return route.fulfill({ json: { hub_id: HUB.id, drafts: false } });
      if (path === `/pages/${PAGE_ID}`) {
        return route.fulfill({ json: { ...PAGE, body: BODY, ancestors: [], writable: false, shared: false, drafts: false, unpublished: false, draft: null } });
      }
      if (/^\/pages\/[^/]+\/(comments|versions|backlinks)$/.test(path)) return route.fulfill({ json: empty });
      if (/^\/pages\/[^/]+\/language-variants$/.test(path)) return route.fulfill({ json: { page_id: PAGE_ID, source_page_id: null, language: null, variants: [] } });
      if (/^\/pages\/[^/]+\/labels$/.test(path)) return route.fulfill({ json: { page_id: PAGE_ID, labels: [] } });
      return stub(route);
    });
    await page.goto(`${served.origin}/pages/${PAGE_ID}`);
    await page.locator('.page-math__formula math').waitFor({ timeout: 20_000 });
    // WCAG 4.1.2: a page the reader may only read is its text, named by its page - no text box to type in
    // (the comment beside it is a text box of its own).
    assert.equal(await page.locator('[data-page-reading] article').getByRole('textbox').count(), 0, 'a read-only page is announced as a text box');
    assert.equal(await page.getByRole('document', { name: 'Text of Formulas' }).count(), 1, 'the page\'s text has no name');
    await page.locator('.hljs-keyword').first().waitFor({ timeout: 20_000 });
    const picture = page.locator('.page-diagram__picture');
    await picture.waitFor({ timeout: 20_000 });
    assert.match(await picture.getAttribute('src') ?? '', /^data:image\/svg\+xml/u);
    assert.ok(await picture.evaluate((image) => image.complete && image.naturalWidth > 0), 'the diagram picture loads');
    assert.equal(await page.locator('.page-diagram--error, .page-math__formula--error').count(), 0);
    assert.deepEqual(failures, []);
    // Mermaid measures its labels in the page and sets style attributes there; the policy refuses
    // them, which is what keeps the page unstyled by it. Nothing else may be refused - no script.
    assert.deepEqual(refused.filter((text) => !/^Applying inline style violates/u.test(text)), []);
    await context.close();
  } finally {
    await browser.close();
  }
});

// A thumb's target (user-experience.md §7), in a page as in a description: on a phone each box of a
// page's task list takes a press of layout.target (44 px) each way, and the list stays inside the
// phone's width - the page's own text is no narrower for the room the press takes.
test('390 px: a page\'s task list gives each box a 44 px press and stays inside the phone', async () => {
  const browser = await chromium.launch();
  try {
    const { page, failures, context } = await signedIn(browser, 390, 844);
    await context.unroute('**/api/v1/**');
    await context.route('**/api/v1/**', async (route) => {
      const path = new URL(route.request().url()).pathname.replace('/api/v1', '');
      if (path === `/hubs/${HUB.id}/pages`) return route.fulfill({ json: { ...empty, data: [PAGE] } });
      if (path === `/hubs/${HUB.id}/page-labels` || path === `/hubs/${HUB.id}/trashed-pages`) return route.fulfill({ json: empty });
      if (path === `/hubs/${HUB.id}/page-drafts`) return route.fulfill({ json: { hub_id: HUB.id, drafts: false } });
      if (path === `/pages/${PAGE_ID}`) {
        return route.fulfill({ json: { ...PAGE, body: '- [ ] Book the venue for the whole team, with room for the guests\n- [x] Measure the wall\n', ancestors: [], writable: false, shared: false, drafts: false, unpublished: false, draft: null } });
      }
      if (/^\/pages\/[^/]+\/(comments|versions|backlinks)$/.test(path)) return route.fulfill({ json: empty });
      if (/^\/pages\/[^/]+\/language-variants$/.test(path)) return route.fulfill({ json: { page_id: PAGE_ID, source_page_id: null, language: null, variants: [] } });
      if (/^\/pages\/[^/]+\/labels$/.test(path)) return route.fulfill({ json: { page_id: PAGE_ID, labels: [] } });
      return stub(route);
    });
    await page.goto(`${served.origin}/pages/${PAGE_ID}`);
    const boxes = page.locator('.page-body ul[data-type="taskList"] li > label');
    await boxes.first().waitFor({ timeout: 20_000 });
    assert.equal(await boxes.count(), 2);
    for (const box of await boxes.all()) {
      const area = await pressArea(box);
      assert.ok(area.width >= 44 && area.height >= 44, `a page's task box takes ${JSON.stringify(area)}`);
    }
    const [list, width] = await page.locator('.page-body ul[data-type="taskList"]').evaluate((ul) => [ul.getBoundingClientRect().right, document.documentElement.clientWidth]);
    assert.ok(list <= width, `the task list reaches ${list} px on a ${width} px phone`);
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth), true, 'the page scrolls sideways');
    assert.deepEqual(failures, []);
    await context.close();
  } finally {
    await browser.close();
  }
});

/** A page holding one embedded view at `width`, its rows titled `titles`. */
async function openLive(width, titles, { refusedResolves = 0 } = {}) {
  const browser = await chromium.launch();
  {
    const { page, failures, context } = await signedIn(browser, width, 900, { isMobile: width < 600 });
    const view = '01a0e2e0-0000-7000-8000-000000000952';
    const collection = '01a0e2e0-0000-7000-8000-000000000953';
    const asked = [];
    const row = (n, title) => ({ id: `01a0e2e0-0000-7000-8000-00000000096${n}`, title, status: 'todo', collection_id: collection, entry_type: 'task', version: 1 });
    await context.unroute('**/api/v1/**');
    await context.route('**/api/v1/**', async (route) => {
      const path = new URL(route.request().url()).pathname.replace('/api/v1', '');
      if (path === `/hubs/${HUB.id}/pages`) return route.fulfill({ json: { ...empty, data: [PAGE] } });
      if (path === `/hubs/${HUB.id}/page-labels` || path === `/hubs/${HUB.id}/trashed-pages`) return route.fulfill({ json: empty });
      if (path === `/hubs/${HUB.id}/page-drafts`) return route.fulfill({ json: { hub_id: HUB.id, drafts: false } });
      if (path === `/pages/${PAGE_ID}`) {
        return route.fulfill({ json: { ...PAGE, body: `Before\n\n![](hubtask:view/${view})\n\nAfter\n`, ancestors: [], writable: false, shared: false, drafts: false, unpublished: false, draft: null } });
      }
      if (/^\/pages\/[^/]+\/(comments|versions|backlinks)$/.test(path)) return route.fulfill({ json: empty });
      if (/^\/pages\/[^/]+\/language-variants$/.test(path)) return route.fulfill({ json: { page_id: PAGE_ID, source_page_id: null, language: null, variants: [] } });
      if (/^\/pages\/[^/]+\/labels$/.test(path)) return route.fulfill({ json: { page_id: PAGE_ID, labels: [] } });
      if (path === '/references:resolve') {
        // A refusal as the server answers a bearer without the read's scope.
        if ((refusedResolves -= 1) >= 0) {
          return route.fulfill({ status: 403, contentType: 'application/problem+json', body: JSON.stringify({ status: 403, code: 'forbidden', detail_code: 'access.insufficient_scope' }) });
        }
        return route.fulfill({ json: { data: [{ kind: 'VIEW', id: view, anchor: null, available: true, title: 'Open, labelled app', collection_id: collection }] } });
      }
      if (path === `/views/${view}`) {
        return route.fulfill({ json: { id: view, name: 'Open, labelled app', query: { scope_container_id: collection, include_descendants: false, filter: { field: 'status', op: 'eq', value: 'todo' } }, version: 1 } });
      }
      if (path === '/items:query') {
        asked.push(route.request().postDataJSON());
        // The server answers only what the reader may see: two of the view's seven.
        return route.fulfill({ json: { data: titles.map((title, n) => row(n + 1, title)), total: 7, page: { next_cursor: null, has_more: false } } });
      }
      return stub(route);
    });
    await page.goto(`${served.origin}/pages/${PAGE_ID}`);
    const live = page.locator('[data-live-block]');
    await live.waitFor({ timeout: 20_000 });
    const rows = live.locator('[data-live-rows] li');
    await rows.first().waitFor({ timeout: 10_000 });
    return { browser, page, failures, context, live, rows, asked, collection };
  }
}

test('a view embedded in a page lives under its head: tile, Live in words, its rows read as the reader (S-4)', async () => {
  const { browser, failures, context, live, rows, asked, collection } = await openLive(1280, ['Sign in with a passkey', 'Offline orders']);
  try {
    assert.match(await live.innerText(), /Live/u, 'Live is said in words, not by a colour alone');
    assert.deepEqual(await rows.locator('.title').allInnerTexts(), ['Sign in with a passkey', 'Offline orders']);
    assert.match(await live.innerText(), /5 more in the view/u);
    const read = asked.find((body) => body.scope);
    assert.deepEqual(read.scope, { container_id: collection, include_descendants: false }, 'the view is read at its own scope');
    assert.deepEqual(read.filter, { field: 'status', op: 'eq', value: 'todo' }, 'with its own question');
    assert.deepEqual(failures, []);
    await context.close();
  } finally {
    await browser.close();
  }
});

test('an embed whose reference could not be read says so in its head and reads it again on Try again (scene live-embed-failed)', async () => {
  const { browser, failures, context, live } = await openLive(1280, ['Sign in with a passkey'], { refusedResolves: 1 });
  try {
    const failed = live.locator('[data-live-failed]');
    await failed.waitFor({ timeout: 10_000 });
    assert.equal(await failed.innerText(), 'Could not be read');
    assert.equal(await live.getAttribute('aria-label'), 'Could not be read', 'a screen reader hears the region as "…"');
    assert.doesNotMatch(await live.locator('.head').innerText(), /Live/u, 'a head that could not be read says Live');
    await live.getByRole('button', { name: 'Try again' }).click();
    await live.locator('.title', { hasText: 'Open, labelled app' }).waitFor({ timeout: 10_000 });
    assert.equal(await failed.count(), 0);
    assert.match(await live.locator('.head').innerText(), /Live/u);
    assert.deepEqual(failures, []);
    await context.close();
  } finally {
    await browser.close();
  }
});

test('a view embedded in a page keeps a phone\'s width: a long title ends in an ellipsis', async () => {
  const long = 'Checkout button hidden behind the keyboard on small screens when the order holds more than ten lines';
  const { browser, page, failures, context, rows } = await openLive(390, [long, 'Offline orders']);
  try {
    assert.equal(await page.evaluate(() => window.innerWidth), 390, 'the layout viewport widened past the phone');
    const title = rows.first().locator('.title');
    assert.ok(await title.evaluate((node) => node.scrollWidth > node.clientWidth), 'the long title is not cut with an ellipsis');
    assert.deepEqual(failures, []);
    await context.close();
  } finally {
    await browser.close();
  }
});
