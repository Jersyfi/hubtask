// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** How far a paged read has come: the rows held, the total where the answer counted them, and whether more exist. */
export interface PageReach {
  readonly shown: number;
  readonly total: number | undefined;
  readonly hasMore: boolean;
}

interface PagedAnswer {
  readonly data?: readonly unknown[];
  readonly total?: number | null;
  readonly page?: { readonly next_cursor?: string | null; readonly has_more?: boolean; readonly total?: number } | null;
}

/**
 * reachOf reads a paged answer. A next page exists where the answer says so, or, from an answer
 * that does not say, where it handed a cursor: a list that stops at its first page without saying
 * so hides every entry after it.
 */
export function reachOf(answer: PagedAnswer | undefined): PageReach {
  if (!answer) return { shown: 0, total: undefined, hasMore: false };
  const shown = answer.data?.length ?? 0;
  // A query's count stands beside the page; a list's counted total inside it (api-guidelines.md §4).
  const counted = answer.total ?? answer.page?.total;
  const total = typeof counted === 'number' ? counted : undefined;
  const hasMore = answer.page?.has_more ?? Boolean(answer.page?.next_cursor);
  return { shown, total, hasMore };
}

/** How many more cards one continuation of a board column reads. */
export const COLUMN_PAGE = 50;

/**
 * groupLeaf is the filter leaf that names one group of a grouped read: its key as the value, the
 * group without a value as IS_NULL. A goal's group is named by CONTAINS, since an entry serves
 * several. None names the parents out of sight (`UNAVAILABLE`) or the entries serving no goal, so
 * those groups cannot be continued.
 */
export function groupLeaf(field: string, key: string | null): Record<string, unknown> | undefined {
  const byParent = field === 'parent' || field === 'parent_id' || field.startsWith('ancestor.');
  if (byParent && key === 'UNAVAILABLE') return undefined;
  if (field === 'goals') return key === null ? undefined : { field, op: 'CONTAINS', value: key };
  return key === null ? { field, op: 'IS_NULL' } : { field, op: 'EQ', value: key };
}

/**
 * columnRequest is the question that continues one group of a grouped read - a board's column, a
 * list's group: the same document without the grouping, the group's leaf as one more filter, the
 * group's cursor as the cursor (api-guidelines.md, `group_by`). A grouped answer has no single
 * walk, so a group is never a later page of the grouped read itself. Undefined where no leaf names
 * the group.
 */
export function columnRequest(
  board: Readonly<Record<string, unknown>>, key: string | null, cursor: string,
): Record<string, unknown> | undefined {
  const { group_by: grouping, filter, page: _page, count: _count, ...rest } = board as {
    group_by?: { field?: string };
    filter?: unknown;
    page?: unknown;
    count?: unknown;
  };
  const column = groupLeaf(grouping?.field ?? 'bucket_id', key);
  if (!column) return undefined;
  return {
    ...rest,
    filter: filter ? { op: 'AND', nodes: [filter, column] } : column,
    page: { cursor, size: COLUMN_PAGE },
    count: 'none',
  };
}

/** One group of a grouped answer: its key, its rows and its own page. */
export interface PagedGroup<T> {
  readonly key?: string | null;
  readonly data: readonly T[];
  readonly page?: PagedAnswer['page'];
}

/**
 * continuedGroup is a group with the rows its continuation read after its first ones, each once,
 * and the continuation's page in place of the group's, which says whether still more follow.
 */
export function continuedGroup<T extends { readonly id: string }, G extends PagedGroup<T>>(
  group: G, more: { readonly data?: readonly T[]; readonly page?: PagedAnswer['page'] } | undefined,
): G {
  if (!more) return group;
  return { ...group, data: columnCards(group.data, more.data ?? []), page: more.page ?? null };
}

/** The rows of grouped answers, in their groups' order, each once: an entry serving two goals stands in both groups. */
export function rowsOfGroups<T extends { readonly id: string }>(groups: readonly PagedGroup<T>[]): readonly T[] {
  const seen = new Set<string>();
  return groups.flatMap((group) => group.data).filter((row) => !seen.has(row.id) && seen.add(row.id));
}

/**
 * columnCards joins a column's first cards and the ones read after them, each card once: the board
 * and its continuation are two reads, and a card moved between them can stand in both.
 */
export function columnCards<T extends { readonly id: string }>(first: readonly T[], more: readonly T[]): readonly T[] {
  if (more.length === 0) return first;
  const seen = new Set(first.map((card) => card.id));
  return [...first, ...more.filter((card) => !seen.has(card.id))];
}
