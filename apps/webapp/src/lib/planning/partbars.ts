// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The bars of an entry's parts in other places on a roadmap (scene #s8): each part by its own
 * dates, and the entry without dates of its own spanning them. Pure, so the days are the caller's
 * (`dayOf` turns an instant into the reader's day).
 */

export interface DatedPart {
  readonly start_at?: string | null;
  readonly due_at?: string | null;
  readonly due_date_only?: boolean;
}

/** A part's days: a span from its start to its due, a point where it has a due date alone. */
export function partDays(part: DatedPart, dayOf: (instant: string) => string | undefined): { readonly start?: string; readonly due?: string } {
  const due = part.due_at ? dayOf(part.due_at) : undefined;
  const start = part.start_at && due ? dayOf(part.start_at) : undefined;
  return { ...(start ? { start } : {}), ...(due ? { due } : {}) };
}

/** Where an entry without dates spans its parts: their earliest day to their latest, or nothing where none has a date. */
export function spanOfParts(parts: readonly DatedPart[], dayOf: (instant: string) => string | undefined): { readonly start: string; readonly due: string } | undefined {
  const days = parts.flatMap((part) => {
    const { start, due } = partDays(part, dayOf);
    return [start, due].filter((day): day is string => day !== undefined);
  });
  if (days.length === 0) return undefined;
  const sorted = [...days].sort();
  return { start: sorted[0]!, due: sorted[sorted.length - 1]! };
}
