// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The objects of the workspace's own templates a screen draws, by `id@version`, read once for the
// whole app and shared by every gallery: two on one screen read once. A template's objects are
// content, so they end with the session (`offline-sync.md` §9.6).

import type { Element } from '@hubtask/whiteboard';

const drawn = new Map<string, readonly Element[]>();
const asked = new Set<string>();
const listeners = new Set<() => void>();

function changed(): void {
  for (const listener of listeners) listener();
}

/** Reads a template's objects unless they were asked for already; a failed read may be asked again. */
export function askDrawn(key: string, read: () => Promise<readonly Element[]>): void {
  if (asked.has(key)) return;
  asked.add(key);
  void read().then(
    (objects) => {
      drawn.set(key, objects);
      changed();
    },
    () => asked.delete(key),
  );
}

/** The objects read for `id@version`; none until they are read. */
export function drawnAt(key: string): readonly Element[] {
  return drawn.get(key) ?? [];
}

/** Calls the listener whenever objects arrive or are forgotten; answers its removal. */
export function whenDrawnChanges(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

/** Forgets every template's objects read and asked for: sign-out ends them with the session. */
export function forgetTemplatesDrawn(): void {
  drawn.clear();
  asked.clear();
  changed();
}
