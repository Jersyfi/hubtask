// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Cutting and counting text the way a reader sees it (i18n-l10n.md §6 line 8, §5).
 *
 * A JavaScript string is UTF-16 units, the server counts code points, and a reader sees
 * graphemes: a flag is two code points and four units, a family emoji is seven code points, and
 * `slice(0, 80)` in the middle of any of them hands a reader half a character. So a cut is made
 * between graphemes with `Intl.Segmenter` where the engine has it (every engine on the support
 * row does), and a length is counted the way the server counts it.
 */

const segmenters = new Map<string, Intl.Segmenter>();

function segmenterFor(locale: string): Intl.Segmenter | undefined {
  if (typeof Intl.Segmenter !== 'function') return undefined;
  let segmenter = segmenters.get(locale);
  if (!segmenter) {
    segmenter = new Intl.Segmenter(locale, { granularity: 'grapheme' });
    segmenters.set(locale, segmenter);
  }
  return segmenter;
}

/** The text as the graphemes a reader sees. Code points where the engine cannot segment. */
export function graphemes(text: string, locale = 'en'): string[] {
  const segmenter = segmenterFor(locale);
  if (!segmenter) return Array.from(text);
  return Array.from(segmenter.segment(text), (segment) => segment.segment);
}

/** The first `max` graphemes, never a partial one. */
export function truncateGraphemes(text: string, max: number, locale = 'en'): string {
  const parts = graphemes(text, locale);
  return parts.length <= max ? text : parts.slice(0, max).join('');
}


/** Languages that write a noun with its capital inside a sentence, as German does. */
const CAPITALISED_NOUNS = new Set(['de']);

/**
 * A name as it stands inside a phrase - a level's, *1 story · 8 points*: lower case where the
 * language writes nouns so, as it is where it capitalises them (*1 Story · 8 Punkte*). A name
 * that is an abbreviation, its second letter a capital too, stays as it is.
 */
export function nounInPhrase(name: string, locale: string): string {
  const language = locale.split('-')[0]?.toLowerCase() ?? '';
  const [first = '', second = ''] = Array.from(name);
  if (CAPITALISED_NOUNS.has(language) || second !== second.toLocaleLowerCase(locale)) return name;
  return first.toLocaleLowerCase(locale) + name.slice(first.length);
}
