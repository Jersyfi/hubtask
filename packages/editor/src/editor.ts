// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The page editor: TipTap's MIT core with the blocks a page's Markdown carries, a reference inline
 * (a mention) and as a block (a card or a live view), an identifier on every block an inline comment
 * can stand at, and - for a writer - the live document and the other writers' carets.
 *
 * **No style of its own.** The editor's CSS injection is off (the content security policy refuses an
 * inline style element); every class it draws is styled by the application with the design tokens
 * (rule 15). A caret's colour is a class (`page-caret--0` … `--7`), not a value.
 */

import { Editor, Extension, Node, markInputRule, markPasteRule, mergeAttributes, resolveExtensions, type JSONContent } from '@tiptap/core';
import Collaboration from '@tiptap/extension-collaboration';
import CollaborationCaret from '@tiptap/extension-collaboration-caret';
import { ListItem, TaskItem, TaskList } from '@tiptap/extension-list';
import { TableKit } from '@tiptap/extension-table';
import { Plugin, PluginKey, Selection, type EditorState, type Transaction } from '@tiptap/pm/state';
import type { Node as PMNode } from '@tiptap/pm/model';
import { Decoration, DecorationSet } from '@tiptap/pm/view';
import StarterKit from '@tiptap/starter-kit';
import type * as Y from 'yjs';

import type { LiveDocument } from './live.ts';
import { CALLOUT_TONES, STATUS_TONES, embeddable, fromMarkdown, texOf, toMarkdown, type DocNode, type ReferenceAttrs } from './markdown.ts';
import { CodeBlocks, type DiagramColours } from './code.ts';
import { EmojiShortcodes } from './emoji.ts';
import { MathBlock } from './math.ts';
import { CommentPassages, blockWords, passagesKey, selectedWords, type Passage } from './passages.ts';
import { lineBelow, lineStart, moveLine, removeLine } from './lines.ts';
import { caretLabels } from './carets.ts';
import { placeholder } from './placeholder.ts';
import { readSelectionFirst } from './selection.ts';
import { MIRROR_META, linkLine, mirrorTicks, taskLineAt, tickedEntries, type TaskLine } from './tasks.ts';

/** How the application draws a reference: its label, kept current as the resolver answers. */
export interface ReferenceDrawing {
  /** The words a reference shows, or nothing while it is unresolved or out of the reader's reach. */
  label(ref: ReferenceAttrs): string | undefined;
  /** Called when a reference is clicked, to open what it points at. */
  open?(ref: ReferenceAttrs): void;
  /** Subscribes to label changes; answers the unsubscribe. */
  subscribe(listener: () => void): () => void;
  /**
   * Draws a live view in a block - a whiteboard, or one frame of it - into the block's element;
   * answers how to take it down, or nothing where the application draws no live view of that kind
   * and the block shows its label.
   */
  mount?(ref: ReferenceAttrs, into: HTMLElement): (() => void) | undefined;
  /** Draws the page's child pages into a child-pages block; answers how to take it down. */
  children?(into: HTMLElement): (() => void) | undefined;
  /** A day (`2026-10-31`) in the reader's words; the day as written where it is absent. */
  day?(iso: string): string;
  /** The words of the blocks that have no content of their own to show. */
  words?(key: 'toc_empty' | 'children' | 'embed' | 'details' | 'math' | 'math_error' | 'diagram' | 'diagram_error'): string;
  /** The colours a diagram is drawn in: a picture's, the same in either theme. */
  diagramColours?(): DiagramColours;
  /** The https origins the interface's policy frames (HUBTASK_UI_FRAME_SOURCES); none frames nothing. */
  frames?(): readonly string[];
}

const referenceAttributes = {
  kind: { default: 'entry' },
  id: { default: '' },
  anchor: { default: null },
};

function drawReference(dom: HTMLElement, ref: ReferenceAttrs, drawing: ReferenceDrawing | undefined, fallback: string) {
  dom.textContent = drawing?.label(ref) ?? fallback;
  dom.dataset['kind'] = ref.kind;
  dom.dataset['id'] = ref.id;
}

function referenceView(className: string, tag: string, fallback: string, live = false) {
  return ({ node, extension }: { node: { attrs: Record<string, unknown> }; extension: { options: { drawing?: ReferenceDrawing } } }) => {
    const dom = document.createElement(tag);
    dom.className = className;
    dom.setAttribute('contenteditable', 'false');
    const ref = { kind: String(node.attrs['kind']), id: String(node.attrs['id']), anchor: (node.attrs['anchor'] as string | null) ?? null };
    const drawing = extension.options.drawing;
    const unmount = live ? drawing?.mount?.(ref, dom) : undefined;
    if (unmount) {
      dom.classList.add(`${className}--live`);
      return { dom, stopEvent: () => true, ignoreMutation: () => true, destroy: () => unmount() };
    }
    drawReference(dom, ref, drawing, fallback);
    const stop = drawing?.subscribe(() => drawReference(dom, ref, drawing, fallback));
    dom.addEventListener('click', () => drawing?.open?.(ref));
    return { dom, destroy: () => stop?.() };
  };
}

/** A mention: `[](hubtask:<kind>/<id>)` inside a line. */
export const Reference = Node.create<{ drawing?: ReferenceDrawing; fallback: string }>({
  name: 'reference',
  group: 'inline',
  inline: true,
  atom: true,
  selectable: true,
  addOptions: () => ({ drawing: undefined, fallback: '…' }),
  addAttributes: () => referenceAttributes,
  parseHTML: () => [{ tag: 'span[data-reference]' }],
  renderHTML: ({ HTMLAttributes }) => ['span', mergeAttributes({ 'data-reference': '' }, HTMLAttributes)],
  addNodeView() {
    return referenceView('page-mention', 'span', this.options.fallback) as never;
  },
});

/**
 * A card, a live view or one of the page's pictures and files: `![](hubtask:<kind>/<id>)` on a line
 * of its own. The application's `mount` draws a live view and a picture (`media`) in place.
 */
export const ReferenceBlock = Node.create<{ drawing?: ReferenceDrawing; fallback: string }>({
  name: 'referenceBlock',
  group: 'block',
  atom: true,
  selectable: true,
  draggable: true,
  addOptions: () => ({ drawing: undefined, fallback: '…' }),
  addAttributes: () => referenceAttributes,
  parseHTML: () => [{ tag: 'div[data-reference-block]' }],
  renderHTML: ({ HTMLAttributes }) => ['div', mergeAttributes({ 'data-reference-block': '' }, HTMLAttributes)],
  addNodeView() {
    return referenceView('page-card', 'div', this.options.fallback, true) as never;
  },
});

type DrawingOptions = { drawing?: ReferenceDrawing };

/** A callout: a tinted panel of blocks, `:::info` … `:::` (and warning, success, error). */
export const Callout = Node.create<DrawingOptions>({
  name: 'callout',
  group: 'block',
  content: 'block+',
  defining: true,
  addOptions: () => ({ drawing: undefined }),
  addAttributes: () => ({ tone: { default: 'info' } }),
  parseHTML: () => [{ tag: 'aside[data-callout]', getAttrs: (dom: HTMLElement) => ({ tone: dom.dataset['callout'] ?? 'info' }) }],
  renderHTML: ({ node, HTMLAttributes }) => {
    const tone = (CALLOUT_TONES as readonly string[]).includes(String(node.attrs['tone'])) ? String(node.attrs['tone']) : 'info';
    return ['aside', mergeAttributes(HTMLAttributes, { 'data-callout': tone, class: `page-callout page-callout--${tone}`, role: 'note' }), 0];
  },
});

/** A toggle: a summary line that opens the blocks under it, `:::details <summary>` … `:::`. */
export const Details = Node.create<DrawingOptions>({
  name: 'details',
  group: 'block',
  content: 'block+',
  defining: true,
  addOptions: () => ({ drawing: undefined }),
  addAttributes: () => ({ summary: { default: '' } }),
  parseHTML: () => [{ tag: 'details', getAttrs: (dom: HTMLElement) => ({ summary: dom.querySelector('summary')?.textContent ?? '' }) }],
  renderHTML: ({ node, HTMLAttributes }) => [
    'details', mergeAttributes(HTMLAttributes, { class: 'page-details', open: 'open' }),
    ['summary', { class: 'page-details__summary', contenteditable: 'false' }, String(node.attrs['summary'] ?? '')],
    ['div', { class: 'page-details__body' }, 0],
  ],
  addNodeView() {
    const drawing = this.options.drawing;
    return (({ node, editor, getPos }: { node: { attrs: Record<string, unknown> }; editor: Editor; getPos: () => number | undefined }) => {
      const dom = document.createElement('details');
      dom.className = 'page-details';
      dom.open = true;
      const summary = document.createElement('summary');
      summary.className = 'page-details__summary';
      summary.setAttribute('contenteditable', 'false');
      const words = () => String(node.attrs['summary'] ?? '') || (drawing?.words?.('details') ?? '');
      if (editor.isEditable) {
        // The summary is the block's attribute, typed in place; the blocks under it are the content.
        const input = document.createElement('input');
        input.className = 'page-details__input';
        input.value = String(node.attrs['summary'] ?? '');
        input.placeholder = drawing?.words?.('details') ?? '';
        input.addEventListener('keydown', (event) => event.stopPropagation());
        input.addEventListener('click', (event) => event.preventDefault());
        input.addEventListener('change', () => {
          const at = getPos();
          if (at === undefined) return;
          editor.view.dispatch(editor.state.tr.setNodeAttribute(at, 'summary', input.value.replace(/\s+/gu, ' ').trim()));
        });
        summary.append(input);
      } else summary.textContent = words();
      const body = document.createElement('div');
      body.className = 'page-details__body';
      dom.append(summary, body);
      return {
        dom, contentDOM: body,
        ignoreMutation: (mutation: { type: string; target: unknown }) => mutation.type === 'attributes' || summary.contains(mutation.target as never),
        stopEvent: (event: Event) => summary.contains(event.target as never),
      };
    }) as never;
  },
});

/** The page's headings as a list of links, `::toc`, kept current as the page is written. */
export const TableOfContents = Node.create<DrawingOptions>({
  name: 'tableOfContents',
  group: 'block',
  atom: true,
  selectable: true,
  addOptions: () => ({ drawing: undefined }),
  parseHTML: () => [{ tag: 'nav[data-toc]' }],
  renderHTML: ({ HTMLAttributes }) => ['nav', mergeAttributes(HTMLAttributes, { 'data-toc': '', class: 'page-toc' })],
  addNodeView() {
    const drawing = this.options.drawing;
    return (({ editor }: { editor: Editor }) => {
      const dom = document.createElement('nav');
      dom.className = 'page-toc';
      dom.setAttribute('contenteditable', 'false');
      const draw = () => {
        const list = document.createElement('ol');
        list.className = 'page-toc__list';
        editor.state.doc.forEach((node) => {
          if (node.type.name !== 'heading' || node.textContent.trim() === '') return;
          const item = document.createElement('li');
          item.className = `page-toc__item page-toc__item--${Math.min(6, Number(node.attrs['level'] ?? 1))}`;
          const link = document.createElement('button');
          link.type = 'button';
          link.className = 'page-toc__link';
          link.textContent = node.textContent;
          const id = node.attrs['blockId'] as string | null;
          link.addEventListener('click', () => id && revealBlock(editor, id));
          item.append(link);
          list.append(item);
        });
        if (list.childElementCount === 0) dom.replaceChildren(drawing?.words?.('toc_empty') ?? '');
        else dom.replaceChildren(list);
      };
      draw();
      editor.on('update', draw);
      return { dom, ignoreMutation: () => true, destroy: () => editor.off('update', draw) };
    }) as never;
  },
});

/** The page's child pages, `::children`, drawn by the application from the page tree. */
export const ChildPages = Node.create<DrawingOptions>({
  name: 'childPages',
  group: 'block',
  atom: true,
  selectable: true,
  addOptions: () => ({ drawing: undefined }),
  parseHTML: () => [{ tag: 'div[data-child-pages]' }],
  renderHTML: ({ HTMLAttributes }) => ['div', mergeAttributes(HTMLAttributes, { 'data-child-pages': '', class: 'page-children' })],
  addNodeView() {
    const drawing = this.options.drawing;
    return (() => {
      const dom = document.createElement('div');
      dom.className = 'page-children';
      dom.setAttribute('contenteditable', 'false');
      const unmount = drawing?.children?.(dom);
      if (!unmount) dom.textContent = drawing?.words?.('children') ?? '';
      return { dom, stopEvent: () => Boolean(unmount), ignoreMutation: () => true, destroy: () => unmount?.() };
    }) as never;
  },
});

/**
 * The frame an embed is drawn in, or nothing for the link card: only an https address whose origin
 * the installation frames, since a frame the policy refused would be an empty box (security.md §9).
 * The sandbox never pairs scripts with the framed page's own origin, which would let it lift the
 * sandbox off itself.
 */
export function embedFrame(src: string, frames: readonly string[] | undefined): { src: string; sandbox: string; referrerpolicy: string } | undefined {
  const address = embeddable(src);
  if (!address || !frames?.includes(new URL(address).origin)) return undefined;
  return { src: address, sandbox: 'allow-scripts allow-popups allow-presentation', referrerpolicy: 'no-referrer' };
}

/**
 * A video, a recording or another page of the web, `::embed <https address>`. Framed, sandboxed,
 * where the installation frames its origin (embedFrame); otherwise a card that opens it in a new tab.
 */
export const Embed = Node.create<DrawingOptions>({
  name: 'embed',
  group: 'block',
  atom: true,
  selectable: true,
  draggable: true,
  addOptions: () => ({ drawing: undefined }),
  addAttributes: () => ({ src: { default: null } }),
  parseHTML: () => [{ tag: 'div[data-embed]', getAttrs: (dom: HTMLElement) => ({ src: embeddable(dom.dataset['embed'] ?? '') ?? null }) }],
  renderHTML: ({ node, HTMLAttributes }) => ['div', mergeAttributes(HTMLAttributes, { 'data-embed': String(node.attrs['src'] ?? ''), class: 'page-embed' })],
  addNodeView() {
    const drawing = this.options.drawing;
    return (({ node }: { node: { attrs: Record<string, unknown> } }) => {
      const dom = document.createElement('div');
      dom.className = 'page-embed';
      dom.setAttribute('contenteditable', 'false');
      const address = embeddable(String(node.attrs['src'] ?? ''));
      const frame = address ? embedFrame(address, drawing?.frames?.()) : undefined;
      if (frame) {
        const view = document.createElement('iframe');
        view.className = 'page-embed__frame';
        view.src = frame.src;
        view.setAttribute('sandbox', frame.sandbox);
        view.referrerPolicy = frame.referrerpolicy as ReferrerPolicy;
        view.loading = 'lazy';
        view.title = drawing?.words?.('embed') ?? '';
        dom.append(view);
      } else if (address) {
        const link = document.createElement('a');
        link.className = 'page-embed__link';
        link.href = address;
        link.target = '_blank';
        link.rel = 'noopener noreferrer nofollow';
        const kind = document.createElement('span');
        kind.className = 'page-embed__kind';
        kind.textContent = drawing?.words?.('embed') ?? '';
        const host = document.createElement('span');
        host.className = 'page-embed__host';
        host.textContent = new URL(address).hostname;
        link.append(kind, host);
        dom.append(link);
      }
      return { dom, ignoreMutation: () => true };
    }) as never;
  },
});

/** A day inside a line, `:date[2026-10-31]`, drawn in the reader's words. */
export const DateChip = Node.create<DrawingOptions>({
  name: 'date',
  group: 'inline',
  inline: true,
  atom: true,
  selectable: true,
  addOptions: () => ({ drawing: undefined }),
  addAttributes: () => ({ date: { default: '' } }),
  parseHTML: () => [{ tag: 'time[data-date]', getAttrs: (dom: HTMLElement) => ({ date: dom.getAttribute('datetime') ?? '' }) }],
  renderHTML({ node, HTMLAttributes }) {
    const day = String(node.attrs['date'] ?? '');
    return ['time', mergeAttributes(HTMLAttributes, { 'data-date': '', datetime: day, class: 'page-date' }), this.options.drawing?.day?.(day) ?? day];
  },
});

/** A status lozenge inside a line, `:status[In progress]{info}`. */
export const StatusChip = Node.create({
  name: 'status',
  group: 'inline',
  inline: true,
  atom: true,
  selectable: true,
  addAttributes: () => ({ label: { default: '' }, tone: { default: 'neutral' } }),
  parseHTML: () => [{ tag: 'span[data-status]', getAttrs: (dom: HTMLElement) => ({ label: dom.textContent ?? '', tone: dom.dataset['status'] ?? 'neutral' }) }],
  renderHTML: ({ node, HTMLAttributes }) => {
    const tone = (STATUS_TONES as readonly string[]).includes(String(node.attrs['tone'])) ? String(node.attrs['tone']) : 'neutral';
    return ['span', mergeAttributes(HTMLAttributes, { 'data-status': tone, class: `page-status page-status--${tone}` }), String(node.attrs['label'] ?? '')];
  },
});

const BLOCK_TYPES = [
  'paragraph', 'heading', 'blockquote', 'codeBlock', 'bulletList', 'orderedList', 'taskList', 'referenceBlock',
  'callout', 'details', 'tableOfContents', 'childPages', 'embed', 'table', 'mathBlock',
];

/** The table block: TipTap's own, without resizing - a width dragged would not survive Markdown. */
export const PageTable = TableKit.configure({ table: { resizable: false, HTMLAttributes: { class: 'page-table' } } });

/**
 * Every top block carries an identifier an inline comment stands at (`PageCommentCreate.anchor`).
 * It lives in the live document only - the Markdown has no place for it - and a block that has
 * none is given one by the first writer who touches the document.
 */
export const BlockIds = Extension.create<{ mint: () => string }>({
  name: 'blockIds',
  addOptions: () => ({ mint: () => Math.random().toString(36).slice(2, 12) }),
  addGlobalAttributes() {
    return [{
      types: BLOCK_TYPES,
      attributes: {
        blockId: {
          default: null,
          keepOnSplit: false,
          parseHTML: (element: HTMLElement) => element.getAttribute('data-block'),
          renderHTML: (attributes: Record<string, unknown>) => (attributes['blockId'] ? { 'data-block': attributes['blockId'] } : {}),
        },
      },
    }];
  },
  addProseMirrorPlugins() {
    const mint = this.options.mint;
    return [new Plugin({
      key: new PluginKey('blockIds'),
      appendTransaction: (transactions, _old, state) => {
        if (!transactions.some((each) => each.docChanged) || !this.editor.isEditable) return null;
        const seen = new Set<string>();
        let tr = state.tr;
        let changed = false;
        state.doc.forEach((node, offset) => {
          if (!BLOCK_TYPES.includes(node.type.name)) return;
          const id = node.attrs['blockId'] as string | null;
          if (id && !seen.has(id)) {
            seen.add(id);
            return;
          }
          const fresh = mint();
          seen.add(fresh);
          tr = tr.setNodeMarkup(offset, undefined, { ...node.attrs, blockId: fresh });
          changed = true;
        });
        return changed ? tr.setMeta('addToHistory', false) : null;
      },
    })];
  },
});

/** The block the selection stands in, and the words selected inside it. */
export interface SelectedBlock {
  readonly id: string;
  readonly text: string;
  readonly selected?: string;
}

export interface PageEditorOptions {
  readonly element: HTMLElement;
  /** The page's body, the content of a read-only editor and the seed of an empty live document. */
  readonly body: string;
  readonly editable: boolean;
  /** The live document, for a writer; a reader's editor draws the body alone. */
  readonly live?: { readonly doc: Y.Doc; readonly connection: LiveDocument; readonly user: { name: string; caret: number } };
  readonly drawing?: ReferenceDrawing;
  /** Called after a local change, with the document's Markdown. */
  readonly onChange?: (markdown: string) => void;
  /**
   * Called when the selection moves, with the block it stands in and the words selected in it -
   * what an inline comment stands at and quotes.
   */
  readonly onBlock?: (block: SelectedBlock | undefined) => void;
  /** The words drawn for a reference before it is resolved. */
  readonly fallback?: string;
  /** Called when the person ticks or unticks a line linked to an entry (UC-DOC-03). */
  readonly onTick?: (entryId: string, checked: boolean) => void;
  /** The text box's accessible name, resolved by the application: a text box without one is unnamed (WCAG 4.1.2). */
  readonly label?: string;
  /** The words an empty, writable document shows in its first line (`placeholder.ts`). */
  readonly placeholder?: string;
  /**
   * The block a pasted text stands for, where it is one on a line of its own (a board's address
   * pasted into an empty line becomes the live board); undefined keeps the paste as it is.
   */
  readonly pastedBlock?: (text: string) => ReferenceAttrs | undefined;
}

/**
 * A pasted address put as its block (`specification-client.md` §12.5): only into an empty
 * paragraph of the document's own, with nothing selected, which the block takes the place of. Null anywhere else, so
 * pasted inside words it stays the link the paste makes of it.
 */
export function blockInEmptyLine(state: EditorState, ref: ReferenceAttrs): Transaction | null {
  const { selection, schema } = state;
  const line = selection.$from.parent;
  // Only a line of the document itself: in a list item, a quote or a cell the block breaks the schema.
  if (!selection.empty || selection.$from.depth !== 1 || line.type.name !== 'paragraph' || line.content.size > 0 || !schema.nodes['referenceBlock']) return null;
  const at = selection.$from;
  return state.tr.replaceWith(at.before(), at.after(), schema.nodes['referenceBlock'].create({ ...ref })).scrollIntoView();
}

/**
 * The link library takes a scheme only before it first reads words, and its reset - which every
 * link mark ran when its editor was destroyed - forgets every scheme of every editor. So each editor
 * names the same schemes, the first one created registers them once, and none resets: `hubtask:`
 * addresses pasted inside words stay links on every page (`specification-client.md` §12.5).
 */
const LINK_PROTOCOLS = [{ scheme: 'hubtask', optionalSlashes: true }];
let areSchemesRegistered = false;
const Kit = StarterKit.extend({
  addExtensions() {
    return (this.parent?.() ?? []).map((extension) => {
      if (extension.name !== 'link') return extension;
      const register = extension.config.onCreate as ((this: unknown) => void) | undefined;
      return extension.extend({
        onCreate() {
          if (areSchemesRegistered) return;
          areSchemesRegistered = true;
          register?.call(this);
        },
        onDestroy() {},
      });
    });
  },
});

/** Builds the editor. The caller destroys it with the screen. */
/** Before every keymap: a key acts on the selection the browser holds (`selection.ts`). */
const SelectionFirst = Extension.create({
  name: 'selectionFirst',
  priority: 10_000,
  addProseMirrorPlugins: () => [readSelectionFirst],
});

/** A co-writer's name beside their caret never covers words (`carets.ts`). */
const CaretLabels = Extension.create({
  name: 'caretLabels',
  addProseMirrorPlugins: () => [caretLabels],
});

export function createPageEditor(options: PageEditorOptions): Editor {
  const fallback = options.fallback ?? '…';
  const extensions = [
    SelectionFirst,
    Kit.configure({
      // The live document keeps its own history; a second one would undo another writer's typing.
      undoRedo: options.live ? false : {},
      // Markdown has no underline; a page that drew one would lose it on the next save.
      underline: false,
      link: { openOnClick: false, autolink: true, protocols: LINK_PROTOCOLS },
    }),
    TaskList,
    TaskItem.configure({ nested: true }),
    Reference.configure({ drawing: options.drawing, fallback }),
    ReferenceBlock.configure({ drawing: options.drawing, fallback }),
    Callout,
    Details.configure({ drawing: options.drawing }),
    // A Markdown table (GitHub's dialect), edited in place; columns are as wide as their words.
    PageTable,
    TableOfContents.configure({ drawing: options.drawing }),
    ChildPages.configure({ drawing: options.drawing }),
    Embed.configure({ drawing: options.drawing }),
    DateChip.configure({ drawing: options.drawing }),
    StatusChip,
    MathBlock.configure({ drawing: options.drawing }),
    // Colours for a fenced block's language and the diagram of a `mermaid` one, both loaded lazily.
    CodeBlocks.configure({
      ...(options.drawing?.diagramColours ? { diagramColours: () => options.drawing!.diagramColours!() } : {}),
      ...(options.drawing?.words ? { words: (key: 'diagram' | 'diagram_error') => options.drawing!.words!(key) } : {}),
    }),
    EmojiShortcodes,
    BlockIds,
    CommentPassages,
  ];
  if (options.live) {
    extensions.push(Collaboration.configure({ document: options.live.doc, field: 'default' }) as never);
    extensions.push(CollaborationCaret.configure({
      provider: options.live.connection,
      user: { name: options.live.user.name, caret: options.live.user.caret },
      render: (user: Record<string, unknown>) => {
        const caret = document.createElement('span');
        caret.className = `page-caret page-caret--${Number(user['caret'] ?? 0) % 8}`;
        const label = document.createElement('span');
        label.className = 'page-caret__label';
        label.textContent = String(user['name'] ?? '');
        caret.append(label);
        return caret;
      },
    }) as never);
    extensions.push(CaretLabels);
  }
  if (options.pastedBlock) {
    const blockOf = options.pastedBlock;
    extensions.push(Extension.create({
      name: 'pastedBlock',
      addProseMirrorPlugins: () => [new Plugin({
        props: {
          handlePaste: (view, event) => {
            const ref = blockOf((event.clipboardData?.getData('text/plain') ?? '').trim());
            const tr = ref ? blockInEmptyLine(view.state, ref) : null;
            if (!tr) return false;
            view.dispatch(tr);
            return true;
          },
        },
      })],
    }));
  }
  if (options.editable && options.placeholder) {
    const words = options.placeholder;
    extensions.push(Extension.create({ name: 'pagePlaceholder', addProseMirrorPlugins: () => [placeholder(words)] }));
  }
  let made: Editor | undefined;
  const editor = new Editor({
    element: options.element,
    injectCSS: false,
    editable: options.editable,
    extensions,
    // A live document brings its own content; seeding it is `seedFromMarkdown`'s.
    ...(options.live ? {} : { content: fromMarkdown(options.body) as JSONContent }),
    // Only a text that can be written in is a textbox: read only, it is announced as the text it is. The
    // role is written both ways because the editor adds `textbox` to whatever is left out. Asked on
    // every state, so `setEditable` changes the role too.
    editorProps: {
      attributes: (): Record<string, string> => (made?.options.editable ?? options.editable)
        ? { class: 'page-body', 'aria-multiline': 'true', role: 'textbox', ...(options.label ? { 'aria-label': options.label } : {}) }
        : { class: 'page-body', role: 'document', ...(options.label ? { 'aria-label': options.label } : {}) },
    },
    onUpdate: ({ editor: current, transaction }) => {
      if (transaction.getMeta('y-sync$')?.isChangeOrigin) return;
      if (!transaction.getMeta(MIRROR_META)) {
        for (const tick of tickedEntries(transaction.before, current.state.doc)) options.onTick?.(tick.entryId, tick.checked);
      }
      options.onChange?.(toMarkdown(current.getJSON() as DocNode));
    },
    onSelectionUpdate: ({ editor: current }) => {
      const { $from, from, to } = current.state.selection;
      const top = $from.depth > 0 ? $from.node(1) : undefined;
      const id = top?.attrs['blockId'] as string | null | undefined;
      const selected = selectedWords(current.state.doc, from, to)?.slice(0, 500);
      options.onBlock?.(top && id ? { id, text: blockWords(top).slice(0, 500), ...(selected ? { selected } : {}) } : undefined);
    },
  });
  made = editor;
  return editor;
}

/**
 * Fills an empty live document from the page's body: a page written through the API, imported,
 * or made from a template has a body and no live document yet. Only a writer seeds, and only once
 * the server's state has arrived, so that a document with content is never seeded twice.
 */
export function seedFromMarkdown(editor: Editor, body: string): boolean {
  if (!editor.isEditable || body.trim() === '' || !editor.isEmpty) return false;
  editor.commands.setContent(fromMarkdown(body) as JSONContent);
  return true;
}

/**
 * Puts a body in place of the document's: a draft thrown away brings the live document back to
 * the page as published (UC-DOC-15). Every writer's editor follows through the live document.
 */
export function replaceFromMarkdown(editor: Editor, body: string): boolean {
  if (!editor.isEditable) return false;
  editor.commands.setContent(fromMarkdown(body) as JSONContent);
  return true;
}

/** The document's Markdown, as the page saves it. */
export function markdownOf(editor: Editor): string {
  return toMarkdown(editor.getJSON() as DocNode);
}

/** Inserts a reference at the selection: a mention inline, a card or a live view as a block. */
export function insertReference(editor: Editor, ref: ReferenceAttrs, inPlace: boolean): void {
  const node = { type: inPlace ? 'referenceBlock' : 'reference', attrs: { ...ref } };
  editor.chain().focus().insertContent(node).run();
}

/** A wiki block the toolbar inserts. */
export type WikiBlock =
  | { kind: 'callout'; tone: (typeof CALLOUT_TONES)[number] }
  | { kind: 'details'; summary: string }
  | { kind: 'toc' }
  | { kind: 'children' }
  | { kind: 'embed'; src: string }
  | { kind: 'math'; latex: string }
  | { kind: 'diagram'; source: string }
  | { kind: 'emoji'; emoji: string }
  | { kind: 'date'; date: string }
  | { kind: 'status'; label: string; tone: (typeof STATUS_TONES)[number] };

/** Inserts a wiki block at the selection; an embed whose address is not https inserts nothing. */
export function insertWikiBlock(editor: Editor, block: WikiBlock): boolean {
  const empty = [{ type: 'paragraph' }];
  let node: JSONContent;
  switch (block.kind) {
    case 'callout':
      node = { type: 'callout', attrs: { tone: block.tone }, content: empty };
      break;
    case 'details':
      node = { type: 'details', attrs: { summary: block.summary }, content: empty };
      break;
    case 'toc':
      node = { type: 'tableOfContents' };
      break;
    case 'children':
      node = { type: 'childPages' };
      break;
    case 'embed': {
      const src = embeddable(block.src);
      if (!src) return false;
      node = { type: 'embed', attrs: { src } };
      break;
    }
    case 'math': {
      const latex = texOf(block.latex);
      if (latex === '') return false;
      node = { type: 'mathBlock', attrs: { latex } };
      break;
    }
    case 'diagram':
      if (block.source.trim() === '') return false;
      node = { type: 'codeBlock', attrs: { language: 'mermaid' }, content: [{ type: 'text', text: block.source }] };
      break;
    case 'emoji':
      // One emoji, as its characters: a picker hands over nothing else.
      if (block.emoji === '' || block.emoji.length > 32 || /[\p{L}\s<>&]/u.test(block.emoji)) return false;
      return editor.chain().focus().insertContent(block.emoji).run();
    case 'date':
      if (!/^\d{4}-\d{2}-\d{2}$/u.test(block.date)) return false;
      node = { type: 'date', attrs: { date: block.date } };
      break;
    case 'status':
      if (block.label.trim() === '') return false;
      node = { type: 'status', attrs: { label: block.label.trim(), tone: block.tone } };
      break;
  }
  return editor.chain().focus().insertContent(node).run();
}

/** Scrolls to the block an inline comment stands at, and marks it for a moment. */
export function revealBlock(editor: Editor, blockId: string): boolean {
  const element = editor.view.dom.querySelector(`[data-block="${CSS.escape(blockId)}"]`);
  if (!element) return false;
  element.scrollIntoView({ block: 'center' });
  return true;
}

/** The checklist line the selection stands in, for turning it into a task. */
export function taskLineOf(editor: Editor): TaskLine | undefined {
  return taskLineAt(editor.state.doc, editor.state.selection.from);
}

/** Replaces a line's words by a mention of the entry they became (UC-DOC-03). */
export function linkLineToEntry(editor: Editor, line: TaskLine, entryId: string): boolean {
  const tr = linkLine(editor.state, line, entryId);
  if (!tr) return false;
  editor.view.dispatch(tr);
  return true;
}

/** Ticks the lines linked to entries as the entries stand. */
export function mirrorCompletion(editor: Editor, completed: ReadonlyMap<string, boolean>): void {
  if (editor.isDestroyed) return;
  const tr = mirrorTicks(editor.state, completed);
  if (tr) editor.view.dispatch(tr);
}

/** Marks the passages of the page's open threads in the page. */
export function setPassages(editor: Editor, passages: readonly Passage[]): void {
  if (editor.isDestroyed) return;
  editor.view.dispatch(editor.state.tr.setMeta(passagesKey, passages).setMeta('addToHistory', false));
}

/**
 * Where each marked passage starts, as a distance from the top of the viewport - the margin draws
 * its thread level with it. A passage whose words are gone has none.
 */
export function passageTops(editor: Editor): Map<string, number> {
  const tops = new Map<string, number>();
  if (editor.isDestroyed) return tops;
  const ranges = passagesKey.getState(editor.state)?.ranges;
  for (const [id, range] of ranges ?? []) tops.set(id, editor.view.coordsAtPos(range.from).top);
  return tops;
}

/** The line (top-level block) at a viewport point, or the caret's: its start and its element. */
export function lineAt(editor: Editor, point?: { left: number; top: number }): { start: number; element: HTMLElement } | undefined {
  if (editor.isDestroyed) return undefined;
  const pos = point ? editor.view.posAtCoords(point)?.pos : editor.state.selection.from;
  if (pos === undefined) return undefined;
  const start = lineStart(editor.state, pos);
  if (start === undefined) return undefined;
  const element = editor.view.nodeDOM(start);
  return element instanceof HTMLElement ? { start, element } : undefined;
}

/** Applies a line's act (`lines.ts`) to the line starting at `start`; answers whether it did. */
export function actOnLine(editor: Editor, start: number, act: 'up' | 'down' | 'remove' | 'below'): boolean {
  const { state } = editor;
  const tr = act === 'up' ? moveLine(state, start, -1) : act === 'down' ? moveLine(state, start, 1) : act === 'remove' ? removeLine(state, start) : lineBelow(state, start);
  if (!tr) return false;
  editor.view.dispatch(tr.scrollIntoView());
  editor.view.focus();
  return true;
}

export type { Editor };

/** What the field of a whiteboard's object is built with (`createTextEditor`). */
export interface TextEditorOptions {
  readonly element: HTMLElement;
  /** The words' first document: one paragraph per line, the one level of list. */
  readonly doc: DocNode;
  /** The text box's accessible name, resolved by the application. */
  readonly label?: string;
  /** Called after each change of the words, with the document. */
  readonly onChange?: (doc: DocNode) => void;
  /** Whether a changed document may stand; a change it refuses is not made, and `onRefused` is told. */
  readonly accepts?: (doc: DocNode) => boolean;
  readonly onRefused?: () => void;
  /**
   * The field's own keys, by TipTap's names (`Escape`, `Tab`, `Mod-Enter`, `Mod-k`): each answers
   * whether it acted. None acts while a composition is under way (IME).
   */
  readonly keys?: Readonly<Record<string, () => boolean>>;
  /**
   * How far a list item's words stand in after its marker (`•`, or a number as written), in
   * pixels: the board's layout decides, so the field breaks and places the lines where it does.
   */
  readonly listIndent?: (marker: string) => number;
  /** Whether the words take a list; without, `- ` and `1. ` stay the characters typed (a connector's label). */
  readonly hasLists?: boolean;
}

/** A list item's marker in the field, as the board draws it: `•`, or its own number, else the one after the item before. */
export function itemMarkers(doc: PMNode): { pos: number; marker: string }[] {
  const out: { pos: number; marker: string }[] = [];
  doc.descendants((node, pos) => {
    if (node.type.name !== 'bulletList' && node.type.name !== 'orderedList') return true;
    let next = Number(node.attrs['start'] ?? 1) || 1;
    node.forEach((item, offset) => {
      const own = item.attrs['number'];
      const digits = node.type.name === 'bulletList' ? undefined : typeof own === 'string' && /^\d{1,9}$/u.test(own) ? own : String(next);
      if (digits !== undefined) next = Number(digits) + 1;
      out.push({ pos: pos + 1 + offset, marker: digits === undefined ? '•' : `${digits}.` });
    });
    return false;
  });
  return out;
}

/** Bold and italic written with `*` only: on a board `_` is no mark (§2.4 of the whiteboard's specification). */
const STAR_BOLD = /(?:^|\s)(\*\*(?!\s+\*\*)((?:[^*]+))\*\*(?!\s+\*\*))$/u;
const STAR_BOLD_PASTED = /(?:^|\s)(\*\*(?!\s+\*\*)((?:[^*]+))\*\*(?!\s+\*\*))/gu;
const STAR_ITALIC = /(?:^|\s)(\*(?!\s+\*)((?:[^*]+))\*(?!\s+\*))$/u;
const STAR_ITALIC_PASTED = /(?:^|\s)(\*(?!\s+\*)((?:[^*]+))\*(?!\s+\*))/gu;

/**
 * What a whiteboard's words hold that the field does not edit as marks - a reference or a mention,
 * a code span, a date, a status, a picture, a link to another scheme: one piece that keeps the
 * characters it was written with (`source`) and shows the words the board draws (`words`), so
 * editing the words around it never changes it.
 */
const BoardSource = Node.create({
  name: 'source',
  group: 'inline',
  inline: true,
  atom: true,
  selectable: true,
  addAttributes: () => ({ source: { default: '' }, words: { default: '' }, chip: { default: false } }),
  parseHTML: () => [{
    tag: 'span[data-board-source]',
    getAttrs: (dom: HTMLElement) => ({ source: dom.dataset['boardSource'] ?? '', words: dom.textContent ?? '', chip: dom.hasAttribute('data-chip') }),
  }],
  renderHTML: ({ node }) => [
    'span',
    { 'data-board-source': String(node.attrs['source']), ...(node.attrs['chip'] ? { 'data-chip': '' } : {}), contenteditable: 'false' },
    String(node.attrs['words']),
  ],
});

/**
 * The field a whiteboard's object is written in (`specification-client.md` §4.5): the board's
 * marks - bold, italic, strike, link - and one level of list, with the field's own undo; no
 * headings, quotes, code or rules, which the board draws as their characters. Nothing is shared
 * while typing: the board writes the words once, when the field closes.
 */
/** The names of every extension but those named: whose input and paste rules stay on. */
function rulesBut(extensions: Parameters<typeof resolveExtensions>[0], without: readonly string[]): string[] {
  return resolveExtensions(extensions).map((each) => each.name).filter((name) => !without.includes(name));
}

/**
 * Puts the caret at the end of the words and the focus in the field, now. The editor's own focus
 * command waits for a frame and then writes back the selection it had, which undoes a key a fast
 * typist pressed in between (a Shift+Arrow, a letter).
 */
export function focusAtEnd(editor: Editor): void {
  if (editor.isDestroyed) return;
  editor.view.dispatch(editor.state.tr.setSelection(Selection.atEnd(editor.state.doc)));
  editor.view.focus();
}

export function createTextEditor(options: TextEditorOptions): Editor {
  let made: Editor | undefined;
  const composing = () => made?.view.composing === true;
  const own: Record<string, () => boolean> = Object.fromEntries(Object.entries(options.keys ?? {}).map(([key, act]) => [key, () => !composing() && act()]));
  const extensions = [
    SelectionFirst,
    Kit.configure({
      heading: false,
      codeBlock: false,
      blockquote: false,
      horizontalRule: false,
      code: false,
      underline: false,
      // A board's words end where they end: no empty line added after a list.
      trailingNode: false,
      link: { openOnClick: false, autolink: false, protocols: LINK_PROTOCOLS },
      listItem: false,
      ...(options.hasLists === false ? { bulletList: false, orderedList: false } : {}),
    }),
    // A board's list has one level: an item splits on Enter and never nests or lifts on Tab. A
    // numbered item keeps the number it was written with; the one Enter makes has none of its own.
    ...(options.hasLists === false ? [] : [ListItem.extend({
      addKeyboardShortcuts() { return { Enter: () => this.editor.commands.splitListItem(this.name) }; },
      addAttributes: () => ({ number: { default: null, keepOnSplit: false, rendered: false } }),
      // The indent the layout gives the item's marker, set through the style object (the policy refuses a style attribute).
      addNodeView: () => ({ node, decorations }) => {
        const dom = document.createElement('li');
        const indent = (all: readonly unknown[]) => {
          const spec = (all as readonly { spec?: { indent?: number } }[]).find((each) => each.spec?.indent !== undefined)?.spec;
          dom.style.setProperty('--indent', `${spec?.indent ?? 0}px`);
        };
        indent(decorations);
        return {
          dom,
          contentDOM: dom,
          update: (next, again) => { if (next.type !== node.type) return false; indent(again); return true; },
          ignoreMutation: (mutation) => mutation.type === 'attributes' && mutation.target === dom,
        };
      },
    })]),
    Reference.configure({ fallback: '…' }),
    BoardSource,
    EmojiShortcodes,
    Extension.create({
      name: 'boardKeys',
      priority: 1_000,
      addKeyboardShortcuts: () => own,
    }),
    Extension.create({
      name: 'boardMarks',
      addInputRules() {
        const { bold, italic } = this.editor.schema.marks;
        return bold && italic ? [markInputRule({ find: STAR_BOLD, type: bold }), markInputRule({ find: STAR_ITALIC, type: italic })] : [];
      },
      addPasteRules() {
        const { bold, italic } = this.editor.schema.marks;
        return bold && italic ? [markPasteRule({ find: STAR_BOLD_PASTED, type: bold }), markPasteRule({ find: STAR_ITALIC_PASTED, type: italic })] : [];
      },
    }),
    Extension.create({
      name: 'boardMarkers',
      addProseMirrorPlugins: () => [new Plugin({
        key: new PluginKey('boardMarkers'),
        props: {
          decorations: (state) => DecorationSet.create(state.doc, itemMarkers(state.doc).flatMap(({ pos, marker }) => {
            const item = state.doc.nodeAt(pos);
            const indent = options.listIndent?.(marker) ?? 0;
            return item ? [
              Decoration.node(pos, pos + item.nodeSize, {}, { indent }),
              Decoration.widget(pos + 2, () => {
                const span = document.createElement('span');
                span.className = 'board-marker';
                span.contentEditable = 'false';
                span.textContent = marker;
                return span;
              }, { side: -1, ignoreSelection: true, marks: [], key: `marker:${marker}` }),
            ] : [];
          })),
        },
      })],
    }),
    Extension.create({
      name: 'boardLimit',
      addProseMirrorPlugins: () => [new Plugin({
        key: new PluginKey('boardLimit'),
        filterTransaction: (transaction) => {
          if (!transaction.docChanged || !options.accepts) return true;
          const fits = options.accepts(transaction.doc.toJSON() as DocNode);
          if (!fits) options.onRefused?.();
          return fits;
        },
      })],
    }),
  ];
  const editor = new Editor({
    element: options.element,
    injectCSS: false,
    extensions,
    content: options.doc as JSONContent,
    // Bold and italic from `_` and `__` would make marks a board's words do not have: only `boardMarks`' rules make them.
    enableInputRules: rulesBut(extensions, ['bold', 'italic']),
    enablePasteRules: rulesBut(extensions, ['bold', 'italic']),
    // The field never scrolls the page: the board moves its view to keep the caret in sight (`onCaret`).
    editorProps: { attributes: { class: 'board-field', role: 'textbox', 'aria-multiline': 'true', ...(options.label ? { 'aria-label': options.label } : {}) }, handleScrollToSelection: () => true },
    onUpdate: ({ editor: current }) => options.onChange?.(current.getJSON() as DocNode),
  });
  made = editor;
  return editor;
}
