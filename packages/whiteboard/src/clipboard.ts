// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Copy and paste - within a board and between boards - and groups. What is copied is the native
 * document's shape (`hubtask.whiteboard`, the one ExportWhiteboard writes), so a selection copied
 * on one board pastes into another, and a file exported pastes as well. Pasted objects take new
 * identifiers; connectors and groups are mapped to them.
 */

import { bounds, type Point } from './geometry.ts';
import { MAX_STROKE_POINTS } from './draw.ts';
import { normalised } from './normal.ts';
import { freedEnds } from './route.ts';
import { MAX_ELEMENTS, MAX_SIZE, wire, type Element } from './scene.ts';
import { MAX_TEXT_RUNES, runeCount } from './text.ts';

/**
 * Whether the board can keep an object pasted from words of unknown origin - an export edited by
 * hand, say. One the server refuses would stop every later save of the board, so it is left out.
 */
function keepable(e: Element): boolean {
  const sizes = [e.width ?? 0, e.height ?? 0];
  if (sizes.some((n) => Math.abs(n) > MAX_SIZE || (n < 0 && e.kind !== 'CONNECTOR'))) return false;
  if (e.text !== undefined && (typeof e.text !== 'string' || runeCount(e.text) > MAX_TEXT_RUNES)) return false;
  if (e.points !== undefined && (!Array.isArray(e.points) || e.points.length > 2 * MAX_STROKE_POINTS)) return false;
  if (e.kind === 'LINK' && !/^https?:\/\/[^\s]+$/iu.test(e.url ?? '')) return false;
  if (e.kind === 'TABLE' && (!Array.isArray(e.cells) || e.cells.some((row) => !Array.isArray(row) || row.some((cell) => typeof cell !== 'string' || runeCount(cell) > MAX_TEXT_RUNES)))) return false;
  return true;
}

export const CLIPBOARD_FORMAT = 'hubtask.whiteboard';

export interface Copied {
  format: typeof CLIPBOARD_FORMAT;
  version: 1 | 2;
  elements: Element[];
  /** How many objects were left out because their words pass the server's bound, which the board says. */
  tooLong?: number;
}

/** The chosen objects together with their groups' other members. */
export function withGroups(elements: readonly Element[], ids: readonly string[]): string[] {
  const chosen = new Set(ids);
  const groups = new Set(elements.filter((e) => chosen.has(e.id) && e.group).map((e) => e.group as string));
  if (groups.size === 0) return [...ids];
  return elements.filter((e) => chosen.has(e.id) || (e.group && groups.has(e.group))).map((e) => e.id);
}

/**
 * The chosen objects as copied: themselves and the connectors between two of them, in drawing
 * order. A chosen connector's end whose object is not copied is copied free, at the point it is
 * drawn at. `leaveOut`: objects never copied, not even as a group's members.
 */
export function copy(elements: readonly Element[], ids: readonly string[], leaveOut: ReadonlySet<string> = new Set()): Copied {
  const chosen = new Set(withGroups(elements, ids).filter((id) => !leaveOut.has(id)));
  const out = elements.filter((e) =>
    e.kind === 'CONNECTOR' ? chosen.has(e.id) || (chosen.has(e.from ?? '') && chosen.has(e.to ?? '')) : chosen.has(e.id),
  );
  const copied = new Set(out.map((e) => e.id));
  const byId = new Map(elements.map((e) => [e.id, e]));
  return {
    format: CLIPBOARD_FORMAT, version: 2, elements: out.map((e) => {
      const free = { from: !!e.from && !copied.has(e.from), to: !!e.to && !copied.has(e.to) };
      if (e.kind !== 'CONNECTOR' || (!free.from && !free.to)) return structuredClone(wire(e));
      const loose = normalised({ ...wire(e), ...freedEnds(e, byId, free) });
      for (const key of ['from', 'to'] as const) if (loose[key] === null) delete loose[key];
      return structuredClone(loose);
    }),
  };
}

/**
 * Reads copied objects from the clipboard's words; undefined for anything else. An object of a
 * kind or with members this client does not know - copied on a newer one - is kept whole.
 */
export function readCopied(text: string): Copied | undefined {
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch {
    return undefined;
  }
  const raw = value as { format?: unknown; elements?: unknown };
  if (!raw || raw.format !== CLIPBOARD_FORMAT || !Array.isArray(raw.elements)) return undefined;
  let tooLong = 0;
  const elements = (raw.elements as unknown[]).filter((e): e is Element => {
    const element = e as Partial<Element>;
    const kept = typeof element?.id === 'string' && typeof element.kind === 'string' && (element.kind as string) !== '' &&
      [element.x ?? 0, element.y ?? 0, element.width ?? 0, element.height ?? 0].every((n) => typeof n === 'number' && Number.isFinite(n)) &&
      keepable(element as Element);
    const cells = Array.isArray(element?.cells) ? element.cells.flat() : [];
    if (!kept && [element?.text, ...cells].some((words) => typeof words === 'string' && runeCount(words) > MAX_TEXT_RUNES)) tooLong++;
    return kept;
  });
  return { format: CLIPBOARD_FORMAT, version: 2, elements: elements.slice(0, MAX_ELEMENTS), ...(tooLong > 0 ? { tooLong } : {}) };
}

/**
 * The copied objects as new objects centred at a point: new identifiers, a connector attached to
 * the copies of its ends (an end not copied is left a free point where it was), a group made new
 * so the copy does not join the original's. A copy is not locked: the lock guards the original,
 * and a locked copy would stay on top of it while the rest of the copy moves (§5.4).
 */
export function paste(copied: Copied, at: Point, newId: () => string): Element[] {
  const area = bounds(copied.elements);
  if (!area) return [];
  const dx = Math.round(at.x - (area.left + area.right) / 2);
  const dy = Math.round(at.y - (area.top + area.bottom) / 2);
  const ids = new Map(copied.elements.map((e) => [e.id, newId()]));
  const groups = new Map<string, string>();
  const groupOf = (group: string) => {
    if (!groups.has(group)) groups.set(group, newId());
    return groups.get(group) as string;
  };
  return copied.elements.map((e) => {
    const next: Element = { ...structuredClone(e), id: ids.get(e.id) as string, x: e.x + dx, y: e.y + dy };
    delete next.locked;
    if (e.group) next.group = groupOf(e.group);
    if (e.kind === 'CONNECTOR') {
      next.from = e.from && ids.has(e.from) ? ids.get(e.from) : null;
      next.to = e.to && ids.has(e.to) ? ids.get(e.to) : null;
    }
    return next;
  });
}
