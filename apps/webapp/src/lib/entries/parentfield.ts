// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What an opened entry's field *Parent* shows (scene #s7, UC-WRK-48 checks 1, 2 and 4): one field
 * for the tree parent and the parent in another place, the second with its place. A parent out of
 * reach is *Not available* and nothing else - no id, no link (P-05). Pure.
 */

import type { EntryParentRef, WorkItem } from '@hubtask/sync-engine';

export type ParentField =
  | {
      readonly variant: 'parent';
      readonly id: string;
      readonly title: string;
      readonly level?: string;
      readonly type?: string;
      /** "Portfolio › Initiatives 2027", only for a parent in another place. */
      readonly place?: string;
      readonly isTrashed: boolean;
      readonly isHidden: boolean;
    }
  | { readonly variant: 'not-available' };

/**
 * The field, or undefined where the entry has no parent or its tree parent is not read yet.
 * `placeOf` names a collection and its hub as the reader's navigation does.
 */
export function parentFieldOf(
  entry: { readonly parent_id?: string | null; readonly part_of?: EntryParentRef | null },
  treeParent: Pick<WorkItem, 'id' | 'title' | 'level' | 'type' | 'deleted_at' | 'hidden'> | undefined,
  placeOf: (collectionId: string, hubId?: string) => string | undefined,
): ParentField | undefined {
  if (entry.parent_id) {
    if (!treeParent || treeParent.id !== entry.parent_id) return undefined;
    return {
      variant: 'parent', id: treeParent.id, title: treeParent.title, level: treeParent.level, type: treeParent.type,
      isTrashed: Boolean(treeParent.deleted_at), isHidden: treeParent.hidden?.level === true,
    };
  }
  const other = entry.part_of;
  if (!other) return undefined;
  if (!other.available || !other.id || other.title === undefined) return { variant: 'not-available' };
  const place = other.collection_id ? placeOf(other.collection_id, other.hub_id) : undefined;
  return {
    variant: 'parent', id: other.id, title: other.title, level: other.level, type: other.type,
    ...(place ? { place } : {}),
    isTrashed: other.trashed === true, isHidden: other.hidden === true,
  };
}

/** The entry's children done and in all, for the bar and *2 of 3* (#s7); undefined with none. */
export function childrenProgressOf(
  entry: { readonly progress?: { readonly done: number; readonly total: number } | null },
  children: readonly { readonly completion?: { readonly is_completed?: boolean } | null }[],
): { readonly done: number; readonly total: number } | undefined {
  // The server counts children and parts in other places for this reader; a copy without its
  // count still knows the children it holds.
  if (entry.progress) return { done: entry.progress.done, total: entry.progress.total };
  if (children.length === 0) return undefined;
  return { done: children.filter((child) => child.completion?.is_completed).length, total: children.length };
}

/** The level the entry's children stand on, where its level holds exactly one. */
export function childLevelOf(level: string | undefined, levels: readonly { readonly key: string; readonly children?: readonly string[] | null }[]): string | undefined {
  const children = levels.find((each) => each.key === level)?.children ?? [];
  return children.length === 1 ? children[0] : undefined;
}
