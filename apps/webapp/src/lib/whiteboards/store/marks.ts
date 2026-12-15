// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The bar's bold, italic and list on a whole text (`specification-client.md` §11.3): whether every
 * word carries the mark (the toggle is pressed), and the text with the mark given to or taken from
 * every word. One implementation for the bar's toggle and the store's act; pure, and tested.
 */

import type { DocNode } from '@hubtask/editor';
import { docOfText, textOfDoc } from '@hubtask/whiteboard';

/** The bar's marks on a whole text. */
export type TextMark = 'bold' | 'italic' | 'list';

/** Whether every word of a text carries a mark, or every line is a bulleted item; a text without words carries none. */
export function hasMark(text: string, mark: TextMark): boolean {
  const doc = docOfText(text);
  if (mark === 'list') return (doc.content ?? []).length > 0 && (doc.content ?? []).every((node) => node.type === 'bulletList');
  const words: DocNode[] = [];
  const walk = (node: DocNode) => (node.type === 'text' || node.type === 'source' ? words.push(node) : node.content?.forEach(walk));
  walk(doc);
  return words.length > 0 && words.every((node) => (node.marks ?? []).some((each) => each.type === mark));
}

/** A text with a mark given to, or taken from, every word; or every line made a bulleted item, or plain. */
export function withMark(text: string, mark: TextMark, on: boolean): string {
  if (mark === 'list') {
    return text.split('\n').map((line) => (on ? `- ${line.replace(/^ *(- |\d{1,9}\. )/u, '')}` : line.replace(/^ *- /u, ''))).join('\n');
  }
  const marked = (node: DocNode): DocNode => {
    if (node.type !== 'text' && node.type !== 'source') return { ...node, ...(node.content ? { content: node.content.map(marked) } : {}) };
    const rest = (node.marks ?? []).filter((each) => each.type !== mark);
    const marks = on ? [...rest, { type: mark }] : rest;
    const { marks: _old, ...own } = node;
    return { ...own, ...(marks.length > 0 ? { marks } : {}) };
  };
  return textOfDoc(marked(docOfText(text)));
}
