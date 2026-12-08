// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The parent a card names (scene #s5, UC-WRK-49 check 4): its tree parent from the heads the
 * server answered for this reader, else its parent in another place, else none. A tree parent
 * whose head is not among those read is *Not available* once every head is read, and unknown
 * before - never guessed (P-05). Pure.
 */

import type { EntryParentRef } from '@hubtask/sync-engine';

export type CardParent =
  | { readonly variant: 'parent'; readonly id: string; readonly title: string; readonly level?: string; readonly type?: string }
  | { readonly variant: 'not-available' }
  | { readonly variant: 'none' };

/** A group of a read by parent: its key, the parent's id or UNAVAILABLE, and its head. */
interface ParentGroup {
  readonly key?: string | null;
  readonly head?: EntryParentRef | null;
}

/** What a card's chip says, or undefined while its parent's head is not read yet. */
export function cardParentOf(
  card: { readonly parent_id?: string | null; readonly part_of?: EntryParentRef | null },
  groups: readonly ParentGroup[],
  isComplete: boolean,
): CardParent | undefined {
  if (card.parent_id) {
    const head = groups.find((group) => group.key === card.parent_id)?.head;
    if (head?.available && head.id && head.title !== undefined) return { variant: 'parent', id: head.id, title: head.title, level: head.level, type: head.type };
    return head || isComplete ? { variant: 'not-available' } : undefined;
  }
  const other = card.part_of;
  if (other?.available && other.id && other.title !== undefined) return { variant: 'parent', id: other.id, title: other.title, level: other.level, type: other.type };
  return other ? { variant: 'not-available' } : { variant: 'none' };
}

/**
 * The parent as a column named by a level shows it (#s6c): one of another level - an epic where the
 * capability between was skipped - is not that column's, and the cell stays empty.
 */
export function parentOnLevel(named: CardParent | undefined, level: string | undefined): CardParent | undefined {
  if (named?.variant !== 'parent' || level === undefined || named.level === undefined) return named;
  return named.level === level ? named : undefined;
}
