// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Whether a board's scene is the one the server already holds. The live document draws a scene
 * with its fields in its own order and without the defaults the server writes back (`locked:
 * false`, an empty text, a `null` colour, every member of version 2 at its kind's default), so a
 * plain comparison sees a change where there is none - and opening a board saved it again, gave it
 * a new `updated_at` and re-read the hub's contents.
 */

import { drawingOrder, isDefaultMember, type Element } from '@hubtask/whiteboard';

/**
 * One text per scene: the elements in their order, each element's fields sorted, a field that is
 * absent (`null`) or holds its kind's default (`MEMBER_DEFAULTS`) left out. A member or a kind the
 * table does not know is kept, so it counts as a difference.
 */
export function sceneKey(elements: readonly object[]): string {
  const bare = elements.map((element) => {
    const fields = element as Record<string, unknown>;
    const kind = typeof fields.kind === 'string' ? fields.kind : '';
    return Object.fromEntries(Object.entries(fields).filter(([name, value]) => !isDefaultMember(kind, name, value)));
  });
  return JSON.stringify(bare, (_, value: unknown) => {
    if (value === null || typeof value !== 'object' || Array.isArray(value)) return value;
    const fields = value as Record<string, unknown>;
    const kept: Record<string, unknown> = {};
    for (const name of Object.keys(fields).sort()) {
      if (fields[name] !== null && fields[name] !== undefined) kept[name] = fields[name];
    }
    return kept;
  });
}

/**
 * Whether the board draws a saved scene: its objects as the board orders them, frames under the
 * rest (`drawingOrder`), so a scene saved with a frame after other objects is not taken for a change.
 */
export function isSameScene(drawn: readonly object[], saved: readonly object[]): boolean {
  return sceneKey(drawingOrder(drawn as readonly Element[])) === sceneKey(drawingOrder(saved as readonly Element[]));
}

/** What the saver compares with what the server holds: the scene's key and the background and colour the board draws. */
export function saveKey(elements: readonly object[], background: string, colour: string): string {
  return `${background} ${colour}\n${sceneKey(elements)}`;
}
