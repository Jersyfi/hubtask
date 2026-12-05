// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The arithmetic of choosing one of many, kept out of the DOM so that it can be tested
// (select.test.js), as multiselect.ts is for several. `Select` draws what this answers: which rows
// the open list holds, which one the keyboard is on, what typing finds, and whether a filter
// stands above the list (design-system.md §4, wave 1).
//
// The open list is rows, not options: an option is one kind of row. A row of another kind - the
// "Create …" `CreatableSelect` puts last when no option is named as typed - joins the rows and the
// keyboard walks it like the rest, without a second list beside the first.

import { filterSections, sectionsOf, type Section } from './multiselect.ts';

export interface Option {
  readonly value: string;
  /** Display text: a resolved message code, never a sentence written here (ADR-0011). */
  readonly label: string;
  readonly disabledReason?: string;
}

/** Options under one heading. */
export interface OptionGroup {
  readonly label: string;
  readonly options: readonly Option[];
}

/**
 * From this many options the open list has a filter above it. Up to ten a person reads the list
 * and type-ahead reaches any of them; past it they look for a word.
 */
export const FILTER_FROM = 11;

export function hasFilter(count: number): boolean {
  return count >= FILTER_FROM;
}

/** One line of the open list: an option, under the heading of its group if it has one. */
export interface OptionRow {
  readonly kind: 'option';
  readonly option: Option;
  /** The heading of the group it stands in, if any. */
  readonly group?: string;
  /** Its section's position among the shown ones: rows of one section are drawn as one run. */
  readonly section: number;
}

export type Row = OptionRow;

/** The rows the list shows for a filter term: the ungrouped options first, then each group. */
export function rowsOf(options: readonly Option[], groups: readonly OptionGroup[], term = '', locale?: string): readonly Row[] {
  const shown: readonly Section[] = filterSections(sectionsOf(options, groups), term, locale);
  return shown.flatMap((section, at) =>
    section.options.map((option): Row => ({ kind: 'option', option, section: at, group: section.label })),
  );
}

/** Whether a row can be chosen: an option with a reason stays in reach and says why, but holds. */
export function isChoosable(row: Row | undefined): boolean {
  return row !== undefined && row.option.disabledReason === undefined;
}

/** Where the keyboard starts when the list opens: the chosen option, or the first row. */
export function startOf(rows: readonly Row[], value: string): number {
  const at = rows.findIndex((row) => row.option.value === value);
  return at >= 0 ? at : 0;
}

/**
 * Where type-ahead lands: the next row whose label starts with what was typed. A single character
 * repeated walks the rows that share it; several typed in a run find the label that starts with
 * all of them, from the row the keyboard is on (WAI-ARIA APG, select-only combobox).
 */
export function typeAhead(typed: string, current: number, labels: readonly string[], locale?: string): number | null {
  const needle = typed.toLocaleLowerCase(locale);
  if (needle.trim() === '' || labels.length === 0) return null;
  const isRepeat = [...needle].every((character) => character === needle[0]);
  const search = isRepeat ? needle[0] ?? '' : needle;
  // A run of one letter moves on from the current row; a longer word may stay on it.
  const from = isRepeat ? 1 : 0;
  for (let step = from; step < labels.length + from; step += 1) {
    const index = (Math.max(current, 0) + step) % labels.length;
    if (labels[index]?.trim().toLocaleLowerCase(locale).startsWith(search)) return index;
  }
  return null;
}

/** How long a pause ends a run of typed characters, in milliseconds (APG: about half a second). */
export const TYPE_AHEAD_PAUSE = 500;

/** A key that opens the closed field, as the APG names them; a printable character opens it too. */
export function opensOn(key: string): boolean {
  return key === 'ArrowDown' || key === 'ArrowUp' || key === 'Enter' || key === ' ' || key === 'Home' || key === 'End';
}

/**
 * Where the keyboard goes in the open list for a key, or `null` for a key the list does not
 * answer. It stops at the ends rather than wrapping, as the APG's combobox does: a list that wraps
 * under a held arrow reads as one that started again.
 */
export function moveIn(key: string, current: number, count: number, page = 10): number | null {
  if (count <= 0) return null;
  if (key === 'ArrowDown') return Math.min(count - 1, current + 1);
  if (key === 'ArrowUp') return Math.max(0, current - 1);
  if (key === 'Home') return 0;
  if (key === 'End') return count - 1;
  if (key === 'PageDown') return Math.min(count - 1, current + page);
  if (key === 'PageUp') return Math.max(0, current - page);
  return null;
}

/** The last row of a creatable field's list: what was typed, offered as a new option. */
export interface CreateRow {
  readonly kind: 'create';
  /** The trimmed text the new option is named by. */
  readonly text: string;
  /** Why the name cannot be created, from the caller's own rule; the row stays and says it. */
  readonly disabledReason?: string;
}

export type EditableRow = OptionRow | CreateRow;

/** What a creatable field hands its caller: an option's value, or the name of a new one. */
export interface CreatableChoice {
  readonly value: string;
  readonly created?: string;
}

/**
 * What a creatable field offers to create for the typed text: the trimmed text when it is not
 * empty and names no option, case folded; otherwise nothing. A case-only match is the existing
 * option, so no near-duplicate is made beside it.
 */
export function createOffered(term: string, options: readonly Option[], locale?: string): string | undefined {
  const text = term.trim();
  if (text === '') return undefined;
  const folded = text.toLocaleLowerCase(locale);
  const isNamed = options.some((option) => option.label.trim().toLocaleLowerCase(locale) === folded || option.value.toLocaleLowerCase(locale) === folded);
  return isNamed ? undefined : text;
}

/** The rows of a creatable field for what was typed: the matches first, the create row last. */
export function creatableRowsOf(
  options: readonly Option[],
  term: string,
  locale?: string,
  reasonOf?: (text: string) => string | undefined,
): readonly EditableRow[] {
  const rows: EditableRow[] = [...rowsOf(options, [], term.trim(), locale)];
  const text = createOffered(term, options, locale);
  if (text !== undefined) {
    const reason = reasonOf?.(text);
    rows.push(reason === undefined ? { kind: 'create', text } : { kind: 'create', text, disabledReason: reason });
  }
  return rows;
}

/** What a creatable field takes for cleared text left: the answer "none". */
export interface NoneRow {
  readonly kind: 'none';
}

/**
 * What a creatable field takes when focus leaves with typed text - by Tab, a press elsewhere, the
 * form's own button: cleared text is the answer "none"; otherwise the row the keyboard is on, or
 * the first, as a list autocomplete combobox does (WAI-ARIA APG). The matches stand before the
 * create row, so typed text becomes a new name only when no option matches it. A refused new name
 * comes back with its reason, for the field to keep typed.
 */
export function keptOf(rows: readonly EditableRow[], active: number, typed: string): EditableRow | NoneRow | undefined {
  if (typed.trim() === '') return { kind: 'none' };
  return rows[active] ?? rows[0];
}

/** Where the keyboard goes as the person types: the option the text names, case folded, else the first row. */
export function startOfTyped(rows: readonly EditableRow[], typed: string, locale?: string): number {
  const folded = typed.trim().toLocaleLowerCase(locale);
  const at = rows.findIndex((row) => row.kind === 'option' && row.option.label.trim().toLocaleLowerCase(locale) === folded);
  return at >= 0 ? at : 0;
}

/** Whether a row of either kind can be chosen. */
export function isRowChoosable(row: EditableRow | undefined): boolean {
  if (row === undefined) return false;
  return (row.kind === 'create' ? row.disabledReason : row.option.disabledReason) === undefined;
}

/** `moveIn` for a field one types into: Home and End stay with the caret (WAI-ARIA APG, editable combobox). */
export function moveInEditable(key: string, current: number, count: number): number | null {
  return key === 'Home' || key === 'End' ? null : moveIn(key, current, count);
}
