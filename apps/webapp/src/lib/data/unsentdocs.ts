// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A live document's local changes the server has not had yet, kept on the device so a tab closed
// or reloaded offline loses no word (offline-sync.md §13). They sit in the account's own store,
// under a collection of their own, so sign-out deletes them with the copy (§9.6); the browser
// store is not encrypted, by decision (ADR-0033 §4). And while any open document holds such
// changes, leaving the page asks first.

import type { KeptRecords, UpdateKeeper } from '@hubtask/editor';
import { LIVE_UNSENT as COLLECTION, type Storage } from '@hubtask/sync-engine';

interface Stored {
  readonly id: string;
  readonly owner?: number;
  readonly generation?: number;
  readonly updates: Uint8Array[];
  readonly counts?: number[];
}

// keeperIn keeps one document's unsent updates in the store, each tab's under a key of its own
// (`kind:id:owner`), so two tabs of one person never replace each other's records. A record the
// release before kept sits under `kind:id`, with no owner and no counts: it is read, never dropped.
export function keeperIn(storage: Storage, kind: string, id: string): UpdateKeeper {
  const key = `${kind}:${id}`;
  const keyOf = (owner: number | undefined) => (owner === undefined ? key : `${key}:${owner}`);
  return {
    load: async () => (await storage.all<Stored>(COLLECTION))
      .filter((record) => record.id === key || record.id.startsWith(`${key}:`))
      .map((record) => ({
        ...(record.owner !== undefined ? { owner: record.owner } : {}),
        ...(record.generation !== undefined ? { generation: record.generation } : {}),
        updates: record.updates,
        ...(record.counts ? { counts: record.counts } : {}),
      })),
    save: (owner, updates, counts, generation) => (updates.length === 0
      ? storage.delete(COLLECTION, keyOf(owner))
      : storage.put(COLLECTION, keyOf(owner), { id: keyOf(owner), owner, updates: [...updates], counts: [...counts], ...(generation === undefined ? {} : { generation }) })),
    // A tab still open may have kept more since it was read: then the key is left to that tab. The
    // compare and the delete are one step, so a save between them is never deleted (§13), and a
    // record stamped with its generation since is another one, though its bytes are the same.
    forget: async (seen: KeptRecords) => {
      await storage.deleteIf<Stored>(COLLECTION, keyOf(seen.owner), (now) => now.generation === seen.generation
        && now.updates.length === seen.updates.length
        && now.updates.every((update, at) => sameBytes(update, seen.updates[at])));
    },
  };
}

function sameBytes(a: Uint8Array, b: Uint8Array | undefined): boolean {
  return b !== undefined && a.byteLength === b.byteLength && a.every((byte, at) => byte === b[at]);
}

// UnsentDocuments counts the changes waiting across the open documents.
export class UnsentDocuments {
  readonly #counts = new Map<string, number>();

  get waiting(): number {
    let total = 0;
    for (const count of this.#counts.values()) total += count;
    return total;
  }

  set(key: string, count: number): void {
    this.#counts.set(key, count);
  }

  forget(key: string): void {
    this.#counts.delete(key);
  }
}

export const unsentDocuments = new UnsentDocuments();

if (typeof window !== 'undefined') {
  window.addEventListener('beforeunload', (event) => {
    if (unsentDocuments.waiting === 0) return;
    // The browser asks in its own words; a page may no longer choose them.
    event.preventDefault();
  });
}
