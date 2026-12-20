// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A caller that asks a refused read again on a schedule of its own passes `{ paced: true }`: without
// it the engine asks a 429 again first, up to five times, and the caller's own pace comes on top.
// Read from the source, as these callers use the engine the app shares.

import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const dir = fileURLToPath(new URL('./', import.meta.url));

/** Every `engine.refresh(…)` call in the text, parentheses counted. */
function refreshCalls(text: string): string[] {
  const calls: string[] = [];
  for (const match of text.matchAll(/engine\.refresh\b[^(]*\(/gu)) {
    let depth = 0;
    for (let i = match.index + match[0].length - 1; i < text.length; i += 1) {
      if (text[i] === '(') depth += 1;
      else if (text[i] === ')' && (depth -= 1) === 0) {
        calls.push(text.slice(match.index, i + 1));
        break;
      }
    }
  }
  return calls;
}

test('the job watcher\'s poll and the account names\' batch, which ask again themselves, are paced', () => {
  // The job watcher polls on `pollDelay`; the batch read throws a refusal, which `accountbatch.ts`
  // asks again after `Retry-After`. The read of one name at a time drops a failure instead of
  // throwing it, so nothing asks it again but the engine.
  const reads = [
    { name: 'jobs.svelte.ts', path: '`${JOBS}/${jobId}`', paced: true },
    { name: 'accounts.svelte.ts', path: "'/accounts:resolve'", paced: true },
    { name: 'accounts.svelte.ts', path: '`/accounts/${id}`', paced: false },
  ];
  for (const { name, path, paced } of reads) {
    const calls = refreshCalls(readFileSync(`${dir}${name}`, 'utf8')).filter((call) => call.includes(path));
    assert.equal(calls.length, 1, `${name}: ${path} is no longer read`);
    assert.equal(/paced:\s*true/u.test(calls[0]!), paced, `${name}: ${calls[0]}`);
  }
});
