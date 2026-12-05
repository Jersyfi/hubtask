// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// One Chromium per suite file, shared by its walks. Each walk still starts from nothing: what a
// walk opens lives in its own browser contexts - storage, cookies, routes, pages - and every
// context is closed when the walk ends, as closing a browser of its own would. Launching one per
// walk cost a browser start for each of about a thousand walks.

import { test } from 'node:test';

import { chromium } from 'playwright';

import './record.mjs';

/** The suite's browsers, launched on first use: one as Playwright starts it, one with scrollbars. */
const launched = new Map();

test.after(async () => {
  await Promise.all([...launched.values()].map(async (browser) => (await browser).close()));
});

/**
 * The suite's Chromium for walk `t`. The contexts the walk opens through it are closed when the
 * walk ends - its own only, so walks that run side by side keep theirs.
 *
 * `hasScrollbars` draws the classic scrollbars a mouse's system draws (Windows; macOS set to show
 * them always), which Playwright hides by default: a classic bar takes room from the page, and a
 * walk that never has it never sees what that room does to an overlay at the window's edge.
 * Without `OverlayScrollbar` off, Chromium on a macOS set to show them automatically overlays its
 * bars even so, and the walks of the classic bar fail there (measured: 0 px kept, 15 px with it).
 */
export async function sharedChromium(t, { hasScrollbars = false } = {}) {
  const key = hasScrollbars ? 'scrollbars' : 'default';
  if (!launched.has(key)) launched.set(key, chromium.launch(hasScrollbars ? { ignoreDefaultArgs: ['--hide-scrollbars'], args: ['--disable-features=OverlayScrollbar'] } : {}));
  const browser = await launched.get(key);
  const opened = new Set();
  t.after(() => Promise.all([...opened].map((context) => context.close().catch(() => undefined))));
  return new Proxy(browser, {
    get(target, name) {
      if (name === 'newContext') return async (...options) => {
        const context = await target.newContext(...options);
        opened.add(context);
        return context;
      };
      if (name === 'newPage') return async (...options) => {
        const page = await target.newPage(...options);
        opened.add(page.context());
        return page;
      };
      const value = Reflect.get(target, name, target);
      return typeof value === 'function' ? value.bind(target) : value;
    },
  });
}
