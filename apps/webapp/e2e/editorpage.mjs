// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The page editor alone in a browser: `packages/editor/test/browser/trials.ts` bundled with the
// real libraries and opened as a page of its own, whose `trials` a walk calls. The package has no
// browser and no bundler, and may not depend on an application; this suite's directory has both.

import { createServer } from 'node:http';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { build } from 'vite';

const editor = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'packages', 'editor');

let bundled;

/** The bundle's files by name. A diagram's and a formula's library stay out: no trial draws one. */
function files() {
  bundled ??= build({
    root: editor, configFile: false, logLevel: 'error',
    build: {
      write: false, minify: false, target: 'esnext',
      lib: { entry: join(editor, 'test', 'browser', 'trials.ts'), formats: ['es'], fileName: 'trials' },
      rollupOptions: { external: [/^mermaid/, /^katex/] },
    },
  }).then(([{ output }]) => new Map(output.map((each) => [`/${each.fileName}`, each.code])));
  return bundled;
}

const DOCUMENT = '<!doctype html><title>Editor</title><body><script type="module" src="/trials.js"></script>';

/** Serves the bundle on a free loopback port: from there a page may open a socket on another one. */
let serving;
function origin() {
  serving ??= files().then(async (sources) => {
    const server = createServer((request, response) => {
      const source = sources.get(request.url);
      response.writeHead(200, { 'content-type': source === undefined ? 'text/html' : 'text/javascript' });
      response.end(source ?? DOCUMENT);
    });
    await new Promise((done) => { server.listen(0, '127.0.0.1', done); });
    return { address: `http://127.0.0.1:${server.address().port}/`, server };
  });
  return serving;
}

test.after(async () => {
  if (!serving) return;
  const { server } = await serving;
  server.close();
  server.closeAllConnections();
});

/** A fresh page with the trials loaded, in a context of its own. */
export async function editorPage(browser) {
  const { address } = await origin();
  const context = await browser.newContext();
  const page = await context.newPage();
  const failures = [];
  page.on('pageerror', (error) => failures.push(error.message));
  await page.goto(address);
  await page.waitForFunction(() => 'trials' in globalThis);
  return { page, context, failures };
}
