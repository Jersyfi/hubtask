// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The query line's language as a collection's view speaks it (§6.11, E-21): the keys and problems
 * in the reader's words, and a `word:` that names no field searched as words, said at its chip
 * with the field it may have meant as the fix (Q-2). One for the panel and the phone's strip, so
 * both read a line alike.
 */

import { createLanguage, parseQuery, type QueryKey, type Token as QueryToken, type Wording } from '@hubtask/query';

import { messages, t } from '../i18n/i18n.svelte.ts';
import { naming } from '../data/viewquery.ts';
import { entryTypes } from '../data/entrytypes.svelte.ts';
import { levelRows } from '../data/levelrows.svelte.ts';

const named = (code: string, fallback: string, params?: Record<string, string>) => (messages.has(code) ? t(code, params) : fallback);

export const wording = {
  key: (key: string) => named(`app.qkey.${key.replaceAll('.', '_')}`, key),
  value: valueWord,
  kind: (key: QueryKey) => [key.value, key.product ? named(`app.qproduct.${key.product}`, key.product) : ''].filter(Boolean).join(' · '),
  problem: (error: { code: string; params: Readonly<Record<string, string>> }) => named(error.code, error.code, error.params as Record<string, string>),
};

/**
 * A value as the reader names it: *none* and *me* in their language, a type and a level by their
 * names (a level the place's ladder does not hold by the workspace's), never a key.
 */
function valueWord(key: string, value: string): string {
  if (value === 'none' || value === 'me') return t(`app.qvalue.${value}`);
  if (key === 'entry_type') return entryTypes.all.find((type) => type.key === value)?.name ?? value;
  if (key === 'level') {
    const level = levelRows.inUse.find((each) => each.key === value);
    const own = level?.translations?.[messages.locale];
    return own?.plural_name ?? level?.plural_name ?? own?.name ?? level?.name ?? value;
  }
  return value;
}

/** A chip in words, as the line's chips and the list's chips say it: *Level: not Log entries*. */
export function chipWords(token: QueryToken): string {
  if (token.kind === 'text') return token.text;
  const not = token.isNegated ? `${t('app.viewcfg.not')} ` : '';
  return `${token.fieldLabel}: ${not}${token.operatorLabel ?? ''}${token.values.map((value) => value.label).join(', ')}`;
}

export const language = languageOf(wording);

/**
 * The language of a line whose values a place names: a level is sent by its key and spoken by the
 * Show's word on its chip, on the phone's strip as over the desktop's list.
 */
export function languageNaming(nameOf: (key: string, value: string) => string | undefined) {
  return languageOf(naming(wording, nameOf));
}

function languageOf(words: Wording) {
  const base = createLanguage(words);
  return {
  format: base.format,
  parse(text: string) {
    const read = base.parse(text);
    return {
      rest: read.rest,
      tokens: read.tokens.map((token) => {
        if (!token.problem) return token;
        const spelled = base.format(token);
        const parsed = parseQuery(spelled);
        if (parsed.ok || parsed.error.code !== 'query.field_unknown') return token;
        const suggestion = parsed.error.params['suggestion'];
        const rest = spelled.slice(spelled.indexOf(':') + 1).trim();
        return {
          ...token,
          problem: {
            message: t('app.viewcfg.as_words'),
            ...(suggestion ? { fix: `${suggestion}: ${rest}`, fixLabel: t('app.viewcfg.meant', { key: suggestion }) } : {}),
          },
        };
      }),
    };
  },
  };
}
