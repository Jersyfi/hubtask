// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A page's block editor (M3): the editor, its live document's connection, the Markdown projection
 * and the comparison of two versions. The application hands in the socket and the drawing of
 * references; this package knows no address, no token and no screen.
 */

export { CALLOUT_TONES, STATUS_TONES, addressOf, embeddable, fromMarkdown, parseAddress, parseInline, texOf, textOf, toMarkdown } from './markdown.ts';
export type { DocNode, ReferenceAttrs } from './markdown.ts';
export { AWARENESS_TIMEOUT_MS, CLOSE_ACCESS_ENDED, LiveDocument, SEED_MAX_BYTES } from './live.ts';
export type { KeptRecords, LiveDocumentOptions, LiveMoved, LiveRefusal, LiveSocket, LiveStatus, UpdateKeeper } from './live.ts';
export { compareBlocks, compareBodies, MAX_COMPARED_LINES } from './compare.ts';
export type { BlockMarks, CompareLine } from './compare.ts';
export {
  actOnLine, blockInEmptyLine, lineAt, createPageEditor, createTextEditor, embedFrame, focusAtEnd, insertReference, insertWikiBlock, linkLineToEntry, markdownOf, mirrorCompletion, passageTops, replaceFromMarkdown, revealBlock, seedFromMarkdown,
  setPassages, taskLineOf,
} from './editor.ts';
export { lineBelow, lineStart, moveLine, removeLine } from './lines.ts';
export { linkLine, mirrorTicks, taskLineAt, taskLines, tickedEntries } from './tasks.ts';
export type { TaskLine } from './tasks.ts';
export type { Editor, PageEditorOptions, ReferenceDrawing, SelectedBlock, TextEditorOptions, WikiBlock } from './editor.ts';
export { EMOJI_SHORTCODES, EmojiShortcodes, emojiOf, shortcodeAt } from './emoji.ts';
export { CodeBlocks, diagramSource, highlight, runsOf } from './code.ts';
export type { CodeDrawing, CodeRun, DiagramColours } from './code.ts';
export { MathBlock, loadKatex, mathMarkup } from './math.ts';
export { blockLibraries } from './libraries.ts';
export { findPassage, selectedWords } from './passages.ts';
export type { Passage, PassageRange } from './passages.ts';
export { Doc } from 'yjs';
