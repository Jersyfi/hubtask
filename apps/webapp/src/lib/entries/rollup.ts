// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The figures of what lies below an entry (UC-WRK-49 check 7, scene #s6 a): which column draws
 * which figure of the answer's `rollup`, and what a group's head says of them.
 *
 * The server adds up what lies below an entry or a group's head for this reader; only a group
 * without a head - the entries without a parent - is added up here, from the rows it holds.
 * Pure, so what a head says is read in a test rather than walked.
 */

import { rollupName, type ListField, type RollupAsked } from './listview.ts';

/** An answer's figures by name, `SUM:custom_fields.points`: a decimal, a moment, or null. */
export type Figures = Readonly<Record<string, string | null>> | undefined;

/** The word that heads a rolled-up column, with the custom field it adds up. */
export function rolledColumn(field: ListField): { readonly code: string; readonly key?: string } | undefined {
  if (field.startsWith('sum.')) return { code: 'app.view.rollup_sum', key: field.slice(4) };
  if (field === 'earliest') return { code: 'app.view.rollup_earliest' };
  if (field === 'latest') return { code: 'app.view.rollup_latest' };
  return undefined;
}

const nameOf = (field: ListField): string | undefined =>
  field.startsWith('sum.') ? `SUM:custom_fields.${field.slice(4)}` : field === 'earliest' ? 'MIN:due_at' : field === 'latest' ? 'MAX:due_at' : undefined;

/** The figure a rolled-up column draws for one row, or null where nothing below holds one. */
export function figureOf(rollup: Figures, field: ListField): string | null {
  const name = nameOf(field);
  return (name && rollup?.[name]) ?? null;
}

/** What a group's head says: each sum asked that holds a value, and the span of the due dates. */
export interface HeadFigures {
  readonly sums: readonly { readonly key: string; readonly value: string }[];
  readonly earliest: string | null;
  readonly latest: string | null;
}

export function headFigures(rollup: Figures, asked: readonly RollupAsked[]): HeadFigures | undefined {
  if (!rollup) return undefined;
  const sums = asked.flatMap((each) => {
    const value = rollup[rollupName(each)];
    return each.function === 'SUM' && each.field.startsWith('custom_fields.') && value != null ? [{ key: each.field.slice('custom_fields.'.length), value }] : [];
  });
  return { sums, earliest: rollup['MIN:due_at'] ?? null, latest: rollup['MAX:due_at'] ?? null };
}

/** A row as the figures of its group need it: its own values, and what lies below it. */
export interface FiguredRow {
  readonly custom_fields?: Readonly<Record<string, unknown>> | null;
  readonly due_at?: string | null;
  readonly rollup?: Figures | null;
}

/**
 * The figures of a group without a head, over everything it holds: each row's own value with what
 * lies below it, as the server adds up a head's.
 */
export function groupFigures(rows: readonly FiguredRow[], asked: readonly RollupAsked[]): Figures {
  const out: Record<string, string | null> = {};
  for (const each of asked) {
    const name = rollupName(each);
    if (each.field.startsWith('custom_fields.')) {
      const key = each.field.slice('custom_fields.'.length);
      let sum: number | null = null;
      for (const row of rows) {
        for (const value of [row.custom_fields?.[key], row.rollup?.[name]]) {
          const number = typeof value === 'number' ? value : typeof value === 'string' && value !== '' ? Number(value) : Number.NaN;
          if (!Number.isNaN(number)) sum = (sum ?? 0) + number;
        }
      }
      out[name] = sum === null ? null : String(sum);
      continue;
    }
    const dates = rows.flatMap((row) => [row.due_at, row.rollup?.[name]]).filter((value): value is string => typeof value === 'string' && value !== '');
    const sorted = [...dates].sort((a, b) => Date.parse(a) - Date.parse(b));
    out[name] = (each.function === 'MIN' ? sorted[0] : sorted.at(-1)) ?? null;
  }
  return out;
}
