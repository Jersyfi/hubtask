// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The acts on a chosen object that only look - a card, a file or a web link opened, and the links
 * in its words - which a reader's menu is made of and a writer's holds among its others
 * (`specification-client.md` §11.4), and the addresses the board opens.
 */

import type { MenuItem } from '@hubtask/design-system/components';
import { linkHost, runsOf, type Element } from '@hubtask/whiteboard';

import { cardKind } from './cards.ts';

/** The most links of an object's words its menu lists, the first in reading order. */
const WORD_LINKS_LISTED = 5;

/** The addresses of the links in an object's words, each once, in reading order. */
export function wordLinks(text: string | undefined): string[] {
  const out: string[] = [];
  for (const paragraph of runsOf(text ?? '')) for (const run of paragraph.runs) if (run.href && !out.includes(run.href)) out.push(run.href);
  return out.slice(0, WORD_LINKS_LISTED);
}

/** What the open acts read of the board, and the words and the key they are said with. */
export interface OpenReading {
  card: (e: Element) => { available?: boolean; title?: string | null } | undefined;
  isCovered: (id: string) => boolean;
  say: (code: string, params?: Readonly<Record<string, string>>) => string;
  /** The key that opens the chosen object. */
  shortcut: MenuItem['shortcut'];
}

/** The acts that only look, for one chosen object; none for no choice or several. */
export function openActsOf(chosen: Element | undefined, count: number, reading: OpenReading): MenuItem[] {
  if (!chosen || count !== 1) return [];
  const { say, shortcut } = reading;
  const card = chosen.kind === 'CARD' ? reading.card(chosen) : undefined;
  return [
    ...(card?.available ? [{ id: 'open', label: cardKind(chosen) === 'ENTRY' ? say('app.whiteboards.card_open_entry') : say('app.whiteboards.card_open', { title: card.title ?? '' }), icon: 'external-link' as const, shortcut }] : []),
    ...(chosen.kind === 'FILE' ? [{ id: 'file', label: say('app.whiteboards.file_open_button'), icon: 'external-link' as const, shortcut }] : []),
    ...(chosen.kind === 'LINK' && chosen.url ? [{ id: 'link', label: say('app.whiteboards.link_open_button'), icon: 'external-link' as const, shortcut }] : []),
    // Covered words name no link to this person (§10.2).
    ...(reading.isCovered(chosen.id) ? [] : wordLinks(chosen.text).map((href, i) => ({ id: `wordlink:${i}`, label: say('app.whiteboards.words_link_open', { host: linkHost(href) }), icon: 'external-link' as const }))),
  ];
}

/**
 * Whether an address may be opened from the board: http or https only. A web link's or a word's
 * address comes from another person's live document, which no server check has read yet.
 */
export function isOpenable(url: string): boolean {
  try {
    const { protocol } = new URL(url);
    return protocol === 'http:' || protocol === 'https:';
  } catch {
    return false;
  }
}
