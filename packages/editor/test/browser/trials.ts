// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The page editor over a live document in a real browser, for what a test without a document object
 * model cannot show: how large a seeded page's state is, when seeding writes it,
 * and what a read-only editor does with it. The web app's walk `pageseed` bundles this file and calls
 * `trials`.
 */

import * as Y from 'yjs';

import { createPageEditor, markdownOf } from '../../src/editor.ts';
import { LiveDocument, type LiveSocket } from '../../src/live.ts';
import { fromMarkdown, type DocNode } from '../../src/markdown.ts';

const WORDS = ('the page keeps what a team agreed on so that nobody has to ask twice and everyone who joins later '
  + 'finds the reason beside the rule with a date an owner and the next review').split(' ');
const word = (at: number) => WORDS[(at * 7 + (at >> 5)) % WORDS.length] as string;
const words = (at: number, count: number) => Array.from({ length: count }, (_, i) => word(at + i)).join(' ');
const uuid = (n: number) => `01a0e2e0-0000-7000-8000-${String(n).padStart(12, '0')}`;

/** `head`, then as many pieces as fit in `bytes`; every piece is ASCII. */
function filled(bytes: number, separator: string, piece: (at: number) => string, head = ''): string {
  const out: string[] = [];
  let size = head.length;
  for (let at = 0; ; at += 1) {
    const next = piece(at);
    if (size + next.length + separator.length > bytes) return head + out.join(separator);
    out.push(next);
    size += next.length + separator.length;
  }
}

const COLUMNS = 10;
/** One table of ten columns, as the editor writes a table. */
function table(bytes: number, cell: (at: number) => string): string {
  const row = (at: number) => `| ${Array.from({ length: COLUMNS }, (_, i) => cell(at * COLUMNS + i)).join(' | ')} |`;
  return filled(bytes, '\n', (at) => row(at + 1), `${row(0)}\n|${' --- |'.repeat(COLUMNS)}\n`);
}

/** One of a handbook's blocks: headings, paragraphs with a link and a mention, lists, notes, small tables. */
function handbookBlock(at: number): string {
  const text = (count: number) => words(at * 31, count);
  switch (at % 10) {
    case 0: return `## ${text(5)}`;
    case 3: return Array.from({ length: 6 }, (_, i) => `- ${words(at * 31 + i * 9, 16)}`).join('\n');
    case 5: return Array.from({ length: 6 }, (_, i) => `- [${i % 2 ? 'x' : ' '}] ${words(at * 31 + i * 9, 16)}`).join('\n');
    case 7: return `:::info\n${text(110)}\n:::`;
    case 8: return `| ${words(at, 3).split(' ').join(' | ')} |\n| --- | --- | --- |\n${Array.from({ length: 5 }, (_, i) => `| ${word(at + i)} | ${words(at + i, 14)} | ${i} |`).join('\n')}`;
    case 9: return `\`\`\`\n${text(110)}\n\`\`\``;
    default: return `${text(110)} **${word(at)}** [${word(at + 1)}](https://example.org/${at}) [](hubtask:entry/${uuid(at)})`;
  }
}

/** Bodies of at most `bytes`, by shape. */
const SHAPES = {
  prose: (bytes: number) => filled(bytes, '\n\n', (at) => words(at * 80, 80)),
  'one-word paragraphs': (bytes: number) => filled(bytes, '\n\n', word),
  handbook: (bytes: number) => filled(bytes, '\n\n', handbookBlock),
  'dense links and marks': (bytes: number) => filled(bytes, '\n\n', (line) => Array.from({ length: 40 }, (_, i) => {
    const each = word(line * 40 + i);
    return [`**${each}**`, `*${each}*`, `[${each}](https://example.org/${line})`, `~~${each}~~`][i % 4];
  }).join(' ')),
  'a table of words': (bytes: number) => table(bytes, word),
  'a table of figures': (bytes: number) => table(bytes, (at) => String((at * 7919) % 1000)),
  'a table of empty cells': (bytes: number) => table(bytes, () => ''),
};
export type Shape = keyof typeof SHAPES;

/** A body as the editor's content; `named` gives each block the identifier the editor would. */
function contentOf(body: string, named: boolean): DocNode {
  const content = fromMarkdown(body);
  if (named) content.content?.forEach((node, at) => { node.attrs = { ...node.attrs, blockId: `b${String(at).padStart(9, '0')}` }; });
  return content;
}

/** An editor over a live document whose socket never opens, as `PageEditor` puts the two together. */
function mounted(editable: boolean, doc = new Y.Doc(), open: () => LiveSocket | Promise<LiveSocket> = () => new Promise(() => {})) {
  // The widest identifier, so a state's size is the same in every run and the most it can be.
  doc.clientID = 0xffffffff;
  const element = document.createElement('div');
  document.body.append(element);
  const connection = new LiveDocument(doc, { open, writable: true });
  const editor = createPageEditor({ element, body: '', editable, live: { doc, connection, user: { name: 'Mara', caret: 1 } } });
  return {
    doc, editor,
    put: (content: DocNode) => editor.commands.setContent(content as never),
    end() {
      editor.destroy();
      connection.destroy();
      doc.destroy();
      element.remove();
    },
  };
}

/** What a second person's editor shows of a state, as Markdown. */
function shownElsewhere(state: Uint8Array): string {
  const doc = new Y.Doc();
  Y.applyUpdate(doc, state);
  const other = mounted(false, doc);
  const shown = markdownOf(other.editor);
  other.end();
  return shown;
}

/** Long enough for a timer of zero, a microtask and two drawn frames to have run. */
const settled = () => new Promise<void>((done) => {
  requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(done, 50)));
});

const HANDBOOK_START = '# Handbook\n\nWelcome to the team.\n\n- [ ] Read this page\n\n| a | b |\n| --- | --- |\n| 1 | 2 |\n';

const trials = {
  /** Seeds a shape of at most `bytes`; the state is encoded in the call that seeds it. */
  size(shape: Shape, bytes: number, { editable, named }: { editable: boolean; named: boolean }) {
    const at = mounted(editable);
    const body = SHAPES[shape](bytes);
    const content = contentOf(body, named);
    const start = performance.now();
    at.put(content);
    const state = Y.encodeStateAsUpdate(at.doc);
    const answer = {
      body: new TextEncoder().encode(body).byteLength, blocks: at.editor.state.doc.childCount,
      state: state.byteLength, milliseconds: Math.round(performance.now() - start),
    };
    at.end();
    return answer;
  },

  /** What stands in the document right after the seeding call, and what is written later on its own. */
  async moment(editable: boolean, body = HANDBOOK_START) {
    const at = mounted(editable);
    await settled();
    const before = Y.encodeStateAsUpdate(at.doc);
    let updates = 0;
    at.doc.on('update', () => { updates += 1; });
    const took = at.put(contentOf(body, false));
    const during = updates;
    const state = Y.encodeStateAsUpdate(at.doc);
    await settled();
    const answer = {
      took, before: [...before], during, later: updates - during, state: [...state],
      own: markdownOf(at.editor), elsewhere: shownElsewhere(state),
    };
    at.end();
    return answer;
  },

  /** A read-only editor seeded, then made editable and typed into once. */
  firstLetter(blocks: number, named: boolean) {
    const at = mounted(false);
    at.put(contentOf(Array.from({ length: blocks }, (_, i) => words(i, 6)).join('\n\n'), named));
    const names = () => {
      let count = 0;
      at.editor.state.doc.forEach((node) => { if (node.attrs['blockId']) count += 1; });
      return count;
    };
    const seeded = names();
    let bytes = 0;
    at.doc.on('update', (update: Uint8Array) => { bytes += update.byteLength; });
    at.editor.setEditable(true);
    const onlyEditable = bytes;
    at.editor.view.dispatch(at.editor.state.tr.insertText('x', 1));
    const answer = { seeded, onlyEditable, typed: names(), bytes };
    at.end();
    return answer;
  },
};

export type Trials = typeof trials;
Object.assign(globalThis, { trials });
