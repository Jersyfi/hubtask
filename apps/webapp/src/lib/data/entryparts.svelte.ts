// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The parts in other places of several entries at once (UC-WRK-48 check 3): one read of
 * `GET /items/{id}/parts` per entry, the same read an entry's own section asks, so the two share
 * it. The server answers only the parts this reader may read (P-12); the first page of each.
 */

import { untrack } from 'svelte';

import type { WorkItem } from '@hubtask/sync-engine';

import { engine } from './engine.ts';

interface PartsPage {
  readonly data?: readonly WorkItem[];
}

/** Where an entry's parts in other places are read. */
export const partsPath = (itemId: string) => `/items/${itemId}/parts`;

/** Each entry's parts, read while the calling component lives; keyed by the ids as text, so a fresh array asks nothing again. */
export function partsOfEach(itemIds: () => readonly string[]): { of(itemId: string): readonly WorkItem[] } {
  let found = $state<Readonly<Record<string, readonly WorkItem[]>>>({});
  const key = $derived([...new Set(itemIds())].sort().join(' '));
  $effect(() => {
    const ids = key.split(' ').filter(Boolean);
    return untrack(() => {
      const stops = ids.map((id) =>
        engine.subscribe<PartsPage>({ path: partsPath(id) }, (next) => {
          if (next.status === 'ready') found = { ...found, [id]: next.data.data ?? [] };
        }),
      );
      return () => stops.forEach((stop) => stop());
    });
  });
  return {
    of: (itemId) => found[itemId] ?? [],
  };
}
