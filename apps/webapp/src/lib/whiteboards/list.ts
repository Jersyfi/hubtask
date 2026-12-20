// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The board read as a list (work surface §3): each frame with the objects whose middle stands in
 * it, then the objects in no frame, each in reading order - rows from the top, left to right in a
 * row. A connector follows the objects of the group its start stands in, read as "A → B: label"
 * (`specification-client.md` §13); strokes are not read.
 */

import type { Element } from '@hubtask/whiteboard';

export interface ListGroup {
  frame?: Element;
  items: Element[];
}

const READ: ReadonlySet<string> = new Set(['STICKY', 'SHAPE', 'TEXT', 'CARD', 'LINK', 'IMAGE', 'FILE', 'TABLE']);

/** Reading order: a row is objects whose tops lie within half the first one's height. */
export function readingOrder(items: readonly Element[]): Element[] {
  const byTop = [...items].sort((a, b) => a.y - b.y || a.x - b.x);
  const rows: Element[][] = [];
  for (const e of byTop) {
    const row = rows[rows.length - 1];
    const first = row?.[0];
    if (row && first && e.y - first.y < first.height / 2) row.push(e);
    else rows.push([e]);
  }
  return rows.flatMap((row) => row.sort((a, b) => a.x - b.x));
}

/** The frames as they are presented: those with a `slide` by its number, then the rest in reading order (§10.3). */
export function frameOrder(frames: readonly Element[]): Element[] {
  const read = readingOrder(frames);
  const place = new Map(read.map((e, i) => [e.id, i]));
  const numbered = read.filter((e) => typeof e.slide === 'number').sort((a, b) => (a.slide as number) - (b.slide as number) || (place.get(a.id) ?? 0) - (place.get(b.id) ?? 0));
  return [...numbered, ...read.filter((e) => typeof e.slide !== 'number')];
}

export function listOfBoard(elements: readonly Element[], frames: readonly Element[]): ListGroup[] {
  const ordered = readingOrder(frames);
  const placed = new Set<string>();
  const groups: ListGroup[] = ordered.map((frame) => {
    const items = elements.filter((e) => {
      if (!READ.has(e.kind) || placed.has(e.id)) return false;
      const cx = e.x + e.width / 2;
      const cy = e.y + e.height / 2;
      return cx >= frame.x && cx <= frame.x + frame.width && cy >= frame.y && cy <= frame.y + frame.height;
    });
    for (const e of items) placed.add(e.id);
    return { frame, items: readingOrder(items) };
  });
  const loose: ListGroup = { items: readingOrder(elements.filter((e) => READ.has(e.kind) && !placed.has(e.id))) };
  const groupOf = new Map<string, ListGroup>();
  for (const group of [...groups, loose]) for (const e of group.items) groupOf.set(e.id, group);
  for (const e of elements) if (e.kind === 'CONNECTOR') (groupOf.get(e.from ?? '') ?? loose).items.push(e);
  if (loose.items.length > 0) groups.push(loose);
  return groups;
}

/**
 * A connector's row: "A → B: label", each end named by the object it is attached to, "—" where an
 * end is free or its object is gone.
 */
export function connectorLine(e: Pick<Element, 'from' | 'to' | 'text'>, nameOf: (id: string) => string | undefined): string {
  const end = (id: string | null | undefined) => (id ? nameOf(id) : undefined) || '—';
  const label = (e.text ?? '').trim();
  return `${end(e.from)} → ${end(e.to)}${label ? `: ${label}` : ''}`;
}
