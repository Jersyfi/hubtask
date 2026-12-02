// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { getSchema } from '@tiptap/core';
import { EditorState, TextSelection } from '@tiptap/pm/state';
import StarterKit from '@tiptap/starter-kit';

import { Reference, ReferenceBlock, blockInEmptyLine } from '../src/editor.ts';
import { fromMarkdown, toMarkdown, type DocNode } from '../src/markdown.ts';

const schema = getSchema([StarterKit, Reference, ReferenceBlock]);
const BOARD = { kind: 'whiteboard', id: '0198a2b3-0000-7000-8000-000000000001', anchor: 'f1' };

const stateAt = (markdown: string, place: (doc: ReturnType<typeof schema.nodeFromJSON>) => number) => {
  const doc = schema.nodeFromJSON(fromMarkdown(markdown));
  return EditorState.create({ doc, selection: TextSelection.create(doc, place(doc)) });
};
const bodyOf = (state: EditorState) => toMarkdown(state.doc.toJSON() as DocNode);

// specification-client.md §12.5: a board's address pasted on a line of its own is the live board.
test('an address pasted into an empty line becomes its block, in that line\'s place', () => {
  const doc = schema.nodeFromJSON({ type: 'doc', content: [{ type: 'paragraph', content: [{ type: 'text', text: 'Before' }] }, { type: 'paragraph' }, { type: 'paragraph', content: [{ type: 'text', text: 'After' }] }] });
  const state = EditorState.create({ doc, selection: TextSelection.create(doc, doc.child(0).nodeSize + 1) });
  assert.equal(state.selection.$from.parent.content.size, 0, 'the caret stands in an empty line');
  const tr = blockInEmptyLine(state, BOARD);
  assert.ok(tr);
  const body = bodyOf(state.apply(tr));
  assert.match(body, /!\[[^\]]*\]\(hubtask:whiteboard\/0198a2b3-0000-7000-8000-000000000001#f1\)/u);
  assert.match(body, /^Before\n\n!\[[^\n]*\n\nAfter/u);
});

test('pasted inside words, or over a selection, it stays what the paste makes of it', () => {
  const inWords = stateAt('Some words', () => 3);
  assert.equal(blockInEmptyLine(inWords, BOARD), null);
  const doc = schema.nodeFromJSON(fromMarkdown('Some words'));
  const selected = EditorState.create({ doc, selection: TextSelection.create(doc, 1, 5) });
  assert.equal(blockInEmptyLine(selected, BOARD), null);
});
