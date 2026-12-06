// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The bar at the selection as data (`specification-client.md` §11.3, the concept's §6.3): each
 * kind's row of command ids in its fixed order, `|` a seam. The bar draws what applies now; a
 * command a later stage builds is not offered until it is built (`BUILT`). Pure, so the order and
 * the rules are tested without a screen.
 */

import { isKnownKind, type Element } from '@hubtask/whiteboard';

export type BarKind =
  | 'STICKY' | 'SHAPE' | 'TEXT' | 'CONNECTOR' | 'FRAME' | 'TABLE' | 'IMAGE' | 'FILE' | 'LINK' | 'CARD' | 'STROKE'
  | 'SEVERAL' | 'LOCKED' | 'UNKNOWN';

export type BarItem = string;

export const BARS: Record<BarKind, readonly BarItem[]> = {
  STICKY: ['colour', 'text.size', 'text.bold', 'text.italic', 'text.list', 'text.align', '|', 'comment', 'lock', 'task.make', 'more'],
  SHAPE: ['shape.outline', 'shape.fill', 'line.style', 'text.size', 'text.bold', 'text.italic', 'text.align', '|', 'comment', 'lock', 'task.make', 'more'],
  TEXT: ['text.size', 'text.bold', 'text.italic', 'text.list', 'text.align', 'colour', '|', 'comment', 'lock', 'more'],
  CONNECTOR: ['line.style', 'connector.route', 'connector.head.start', 'connector.head.end', 'connector.label', '|', 'comment', 'lock', 'more'],
  FRAME: ['colour', 'line.style', 'task.make', '|', 'comment', 'lock', 'more'],
  TABLE: ['table.head', 'text.size', 'table.row.add', 'table.col.add', '|', 'comment', 'lock', 'more'],
  IMAGE: ['picture.replace', 'picture.caption', '|', 'comment', 'lock', 'more'],
  FILE: ['file.open', 'file.caption', '|', 'comment', 'lock', 'more'],
  LINK: ['link.open', 'link.address', '|', 'comment', 'lock', 'more'],
  CARD: ['card.open', '|', 'comment', 'lock', 'more'],
  STROKE: ['colour', 'line.style', '|', 'comment', 'lock', 'more'],
  SEVERAL: ['several.count', 'colour', 'arrange.align', 'arrange.distribute', 'group', 'task.make', '|', 'comment', 'lock', 'more'],
  LOCKED: ['lock', '|', 'comment', 'more'],
  UNKNOWN: ['lock', 'more'],
};

/** While a vote runs, the bar of a single chosen object starts with these (§10.2). */
export const VOTING: readonly BarItem[] = ['vote.give', 'vote.take'];

/**
 * The commands the board has today. The others come with their stage: a picture's with media.
 */
export const BUILT: ReadonlySet<BarItem> = new Set([
  'colour', 'text.size', 'text.bold', 'text.italic', 'text.list', 'text.align', 'shape.outline', 'shape.fill', 'line.style', 'connector.route', 'connector.head.start',
  'connector.head.end', 'connector.label', 'task.make', 'file.open', 'link.open', 'link.address', 'card.open',
  'several.count', 'arrange.align', 'arrange.distribute', 'group', 'comment', 'lock', 'more', 'table.head', 'table.row.add', 'table.col.add',
]);

/** Which bar a choice draws: one kind's, several, all locked, or an object from a newer Hubtask. */
export function barKind(chosen: readonly Pick<Element, 'kind' | 'locked'>[]): BarKind | undefined {
  if (chosen.length === 0) return undefined;
  if (chosen.every((e) => e.locked)) return 'LOCKED';
  const one = chosen.length === 1 ? chosen[0] : undefined;
  if (!one) return 'SEVERAL';
  if (!isKnownKind(one.kind)) return 'UNKNOWN';
  return one.kind in BARS ? (one.kind as BarKind) : 'UNKNOWN';
}

/**
 * The bar's row for a choice: the kind's items that are built and apply now, in order, a seam only
 * between two items that stand. While a vote runs, one chosen object's bar starts with the vote's
 * acts that apply.
 */
export function barOf(kind: BarKind, applies: (id: BarItem) => boolean, isVoting = false): BarItem[] {
  const row: BarItem[] = isVoting && kind !== 'SEVERAL' ? VOTING.filter((id) => applies(id)) : [];
  if (row.length > 0) row.push('|');
  for (const id of BARS[kind]) {
    if (id === '|') {
      if (row.length > 0 && row.at(-1) !== '|') row.push('|');
    } else if (BUILT.has(id) && applies(id)) row.push(id);
  }
  while (row.at(-1) === '|') row.pop();
  // A seam before ⋯ alone is no seam between groups.
  const more = row.indexOf('more');
  if (more > 0 && row[more - 1] === '|' && more === row.length - 1 && row.length === 2) row.splice(more - 1, 1);
  return row;
}

/**
 * The message code naming an object's kind. An object of a kind this version does not know is
 * named as one from a newer Hubtask (D-29), never by its raw kind; `isInSentence` names it as a
 * phrase inside a sentence ("an object …"), not as a label.
 */
export function kindCode(kind: string, isInSentence = false): string {
  if (isKnownKind(kind)) return `app.whiteboards.kind_${kind.toLowerCase()}`;
  return isInSentence ? 'app.whiteboards.kind_unknown_in_sentence' : 'app.whiteboards.kind_unknown';
}
