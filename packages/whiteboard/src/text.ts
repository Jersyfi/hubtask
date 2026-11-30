// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The words of an object (`specification-client.md` §4): read from the board's Markdown
 * (`specification.md` §2.4) into paragraphs of runs, wrapped into lines by measuring them, and
 * placed in the object's box. One layout serves the screen, the editing field's seed, the read-only
 * view and the export, so every one of them breaks the words at the same places. Nothing is cut:
 * the layout's height covers every line, and the object grows to it.
 *
 * The measuring is handed in (`Measurer`): the web app measures with the font the screen draws.
 */

import { parseAddress, parseInline, type DocNode, type ReferenceAttrs } from '@hubtask/editor/markdown';

import type { Element } from './scene.ts';

/** How an object's words stand in their box (`specification.md` §2.2). */
export type TextAlign = 'LEFT' | 'CENTER' | 'RIGHT';
export const TEXT_ALIGNS: readonly TextAlign[] = ['LEFT', 'CENTER', 'RIGHT'];

/** The bounds the server holds a text size to, and the size every object had before sizes. */
export const MIN_TEXT_SIZE = 12;
export const MAX_TEXT_SIZE = 144;
export const DEFAULT_TEXT_SIZE = 14;

/** The sizes the board offers: S, M, L and XL, then the steps for titles (§4.1). */
export const TEXT_SIZES: readonly number[] = [12, 14, 18, 24, 32, 48, 64, 96, 144];
/** The named steps, by size. */
export const SIZE_NAMES: Readonly<Record<number, 'S' | 'M' | 'L' | 'XL'>> = { 12: 'S', 14: 'M', 18: 'L', 24: 'XL' };

/** A line's height as a share of the size (as the export always drew it). */
export const LINE_HEIGHT = 1.3;
/** A list item's words stand this many sizes in from the line's start, after its marker. */
export const LIST_INDENT = 1.5;

/** A chip's name stands this many sizes in from each end of its pill, whose corners round by `CHIP_ROUND` sizes. */
export const CHIP_INSET = 0.4;
export const CHIP_ROUND = 0.3;

/** Words drawn smaller than this many screen pixels are drawn as bars (§4.7). */
export const FAR_OUT_PX = 6;
/** An object smaller than this many screen pixels draws its box and no words (§4.7). */
export const BOX_ONLY_PX = 4;

/** The least box a person drags a note, a shape and a text to (§4.4); a text's height is its lines'. */
export const LEAST_BOX: Readonly<Record<string, { width: number; height: number }>> = {
  STICKY: { width: 80, height: 80 },
  SHAPE: { width: 48, height: 32 },
  TEXT: { width: 40, height: 0 },
};

/** The kinds whose words carry a size and an alignment of their own. */
export const SIZED_KINDS: ReadonlySet<string> = new Set(['STICKY', 'SHAPE', 'TEXT']);

/** A font as the measurer is asked for it: the size in board units, and its two marks. */
export interface FontKey {
  readonly size: number;
  readonly bold?: boolean;
  readonly italic?: boolean;
}

/** Measures a text's width in a font; `epoch` rises whenever its answers change (fonts loaded). */
export interface Measurer {
  width(text: string, font: FontKey): number;
  readonly epoch: number;
}

/** A reference drawn as a chip, with the label it was written with where it has one (a mention's `@Name`). */
export type Chip = ReferenceAttrs & { readonly label?: string };

/** A piece of a line's words with its marks; a chip is a reference drawn as its name. */
export interface Run {
  text: string;
  bold?: true;
  italic?: true;
  strike?: true;
  href?: string;
  chip?: Chip;
}

/** One line of the source: a plain line, or an item of the one level of list. */
export interface Paragraph {
  list?: { kind: 'bullet' | 'number'; n: number };
  runs: Run[];
}

/** Where the words stand: the box's width, its padding all round, the size and the alignment. */
export interface TextBox {
  width: number;
  size: number;
  align: TextAlign;
  padding: number;
}

/** A drawn piece of a line: its words, where it starts from the box's left edge, and its marks. */
export interface PlacedRun {
  text: string;
  x: number;
  width: number;
  run: Run;
}

export interface TextLine {
  /** Where the line's first run starts, from the box's left edge. */
  x: number;
  baseline: number;
  /** The line's width without its trailing spaces. */
  width: number;
  runs: PlacedRun[];
  /** A list item's marker (`•` or `n.`) and where it starts. */
  marker?: string;
  markerX?: number;
}

export interface TextLayout {
  lines: TextLine[];
  /** `2·padding + lines·1.3·size`: every line is inside it. */
  height: number;
  size: number;
}

/** The name a chip draws for a reference, resolved by the application. */
export type ChipName = (ref: Chip) => string;

// --- The source read into runs --------------------------------------------------------------------

const BULLET = /^ *- (.*)$/su;
const NUMBER = /^ *(\d{1,9})\. (.*)$/su;
/** A stand-in for `_` while the inline grammar is read: the board draws no emphasis written with it. */
const UNDERSCORE = '\uE000';
/** A `_` of a pair the board draws no mark for: kept as written, drawn as nothing. */
const PAIRED = '\uE001';
/** Where a construct the field does not edit as marks stood (`Source`), one per construct, in order. */
const HOLE = '\uFFFC';
const LINK = /^(!?)\[((?:\\.|[^\]\\])*)\]\(([^)\s]+)\)/u;
const DATE = /^:date\[(\d{4}-\d{2}-\d{2})\]/u;
const STATUS = /^:status\[([^\]\n]+)\]\{([a-z]+)\}/u;

/**
 * A construct of a line the field cannot edit as marks: a reference or a mention, a code span, a
 * date, a status, a picture, a link to another scheme, a `_` of a pair. The field keeps it as the
 * characters it was written with, so editing other words never changes it (§4.5); the board draws
 * its `words`.
 */
interface Source { source: string; words: string; chip?: Chip }

/**
 * A text read into paragraphs of runs (§4.1). A line starting `- ` is a bulleted item, `<n>. ` a
 * numbered one, at one level whatever its indentation. Bold, italic, strike and a link keep their
 * marks; a code span and emphasis written with `_` or `__` draw their words plain; a reference is a
 * chip; a date or a status draws its words; a picture and a link to another scheme draw their
 * characters (`specification.md` §2.4).
 */
export function runsOf(markdown: string): Paragraph[] {
  return linesOf(markdown).map(({ list, rest }) => ({ ...(list ? { list } : {}), runs: inlineRuns(rest) }));
}

function linesOf(markdown: string): { list?: Paragraph['list']; rest: string }[] {
  return markdown.replace(/\r\n?/gu, '\n').split('\n').map((line) => {
    const bullet = BULLET.exec(line);
    const number = bullet ? undefined : NUMBER.exec(line);
    const rest = bullet ? bullet[1] ?? '' : number ? number[2] ?? '' : line;
    const list = bullet ? { kind: 'bullet' as const, n: 0 } : number ? { kind: 'number' as const, n: Number(number[1]) } : undefined;
    return { ...(list ? { list } : {}), rest };
  });
}

function inlineRuns(text: string): Run[] {
  const runs: Run[] = [];
  for (const node of inlineNodes(text)) {
    const source = node.type === 'source' ? (node.attrs as unknown as Source) : undefined;
    if (source?.chip) {
      runs.push({ text: '', chip: source.chip });
      continue;
    }
    const words = source ? source.words : node.text ?? '';
    if (words === '') continue;
    const run: Run = { text: words };
    for (const mark of node.marks ?? []) {
      if (mark.type === 'bold') run.bold = true;
      else if (mark.type === 'italic') run.italic = true;
      else if (mark.type === 'strike') run.strike = true;
      else if (mark.type === 'link' && typeof mark.attrs?.['href'] === 'string') run.href = mark.attrs['href'];
    }
    const last = runs.at(-1);
    if (last && !last.chip && sameMarks(last, run)) last.text += run.text;
    else runs.push(run);
  }
  return runs;
}

/**
 * A line's inline part read by the page's reader with the board's subset kept: text nodes with the
 * marks bold, italic, strike and a link to http or https, and `source` nodes for every other
 * construct, which hold the characters they were written with (`Source`).
 */
function inlineNodes(text: string): DocNode[] {
  const sources: Source[] = [];
  const nodes = pairsMarked(parseInline(scan(text, sources)));
  const out: DocNode[] = [];
  let next = 0;
  for (const node of nodes) {
    if (node.type !== 'text') continue;
    const marks = node.marks ?? [];
    let words = '';
    const flush = () => {
      if (words !== '') out.push({ type: 'text', text: words, ...(marks.length > 0 ? { marks } : {}) });
      words = '';
    };
    for (const ch of node.text ?? '') {
      if (ch !== HOLE && ch !== PAIRED) { words += ch === UNDERSCORE ? '_' : ch; continue; }
      flush();
      const source: Source = ch === PAIRED ? { source: '_', words: '' } : sources[next++] ?? { source: '', words: '' };
      out.push({ type: 'source', attrs: { ...source }, ...(marks.length > 0 ? { marks } : {}) });
    }
    flush();
  }
  return out;
}

/**
 * The line with each construct the field cannot edit as marks put aside into `sources` and a
 * `HOLE` left in its place, and each `_` written as the stand-in. It reads as `parseInline` does:
 * an escape, a code span, a date, a status, a link (a link's label read the same way, its address
 * left as it is).
 */
function scan(text: string, sources: Source[]): string {
  let out = '';
  let i = 0;
  const aside = (source: Source) => { sources.push(source); out += HOLE; };
  while (i < text.length) {
    const rest = text.slice(i);
    const ch = text[i] ?? '';
    if (ch === '\\' && rest.length > 1) {
      const escaped = rest.slice(0, 2);
      if ([HOLE, UNDERSCORE, PAIRED].includes(rest[1] ?? '')) aside({ source: escaped, words: rest[1] ?? '' });
      else out += escaped;
      i += 2;
      continue;
    }
    if (ch === HOLE || ch === UNDERSCORE || ch === PAIRED) {
      aside({ source: ch, words: ch });
      i++;
      continue;
    }
    if (ch === '`') {
      const fence = rest.startsWith('``') ? '``' : '`';
      const end = text.indexOf(fence, i + fence.length);
      if (end > i) {
        aside({ source: text.slice(i, end + fence.length), words: text.slice(i + fence.length, end) });
        i = end + fence.length;
        continue;
      }
    }
    const construct = DATE.exec(rest) ?? STATUS.exec(rest);
    if (construct) {
      aside({ source: construct[0], words: (construct[1] ?? '').trim() });
      i += construct[0].length;
      continue;
    }
    const link = LINK.exec(rest);
    if (link) {
      const [whole, bang, label = '', href = ''] = link;
      const address = parseAddress(href);
      const words = label.replace(/\\(.)/gsu, '$1');
      if (address) aside({ source: whole, words, chip: { ...address, ...(words !== '' ? { label: words } : {}) } });
      // A picture and a link to any scheme but http and https stay the characters they were written with (§2.4).
      else if (bang !== '' || !/^https?:\/\//iu.test(href)) aside({ source: whole, words: whole });
      else out += `[${scan(label, sources)}](${href})`;
      i += whole.length;
      continue;
    }
    out += ch === '_' ? UNDERSCORE : ch;
    i++;
  }
  return out;
}

/** Pairs of `_` and `__` around words are no mark on a board: each of theirs becomes `PAIRED`, a lone one stays itself. */
function pairsMarked(nodes: DocNode[]): DocNode[] {
  const all = nodes.map((node) => (node.type === 'text' ? node.text ?? '' : '\u0000')).join('');
  if (!all.includes(UNDERSCORE)) return nodes;
  const gone = new Set<number>();
  const pair = new RegExp(`(${UNDERSCORE}${UNDERSCORE}?)(?=[^\\s${UNDERSCORE}])([^\\u0000]*?[^\\s${UNDERSCORE}])\\1`, 'gu');
  for (const match of all.matchAll(pair)) {
    const at = match.index ?? 0;
    const width = (match[1] ?? '').length;
    for (let i = 0; i < width; i++) {
      gone.add(at + i);
      gone.add(at + match[0].length - 1 - i);
    }
  }
  let offset = 0;
  return nodes.map((node) => {
    if (node.type !== 'text') { offset += 1; return node; }
    const source = node.text ?? '';
    let kept = '';
    for (let i = 0; i < source.length; i++) kept += gone.has(offset + i) ? PAIRED : source[i];
    offset += source.length;
    return { ...node, text: kept };
  });
}

const sameMarks = (a: Run, b: Run) => a.bold === b.bold && a.italic === b.italic && a.strike === b.strike && a.href === b.href;

/** The plain words of a text, its marks and markers left out: what a list reads and a search finds. */
export function plainOf(markdown: string): string {
  return runsOf(markdown).map((p) => p.runs.map((run) => run.text).join('')).join('\n');
}

// --- Lines --------------------------------------------------------------------------------------

const IDEOGRAPH = /[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Hangul}]/u;
const SOFT_HYPHEN = '­';
const graphemes = new Intl.Segmenter(undefined, { granularity: 'grapheme' });

/** A piece of a word in one run, and whether a line may break after it. */
interface Piece { text: string; run: Run; breaks: boolean }

/**
 * Cuts a run into pieces at its break opportunities (§4.1): after a run of spaces, after a hyphen
 * or an en dash that follows a letter, after a soft hyphen, and between two ideographs. Spaces stay
 * with the word before them.
 */
function piecesOf(run: Run): Piece[] {
  if (run.chip) return [{ text: run.text, run, breaks: true }];
  const out: Piece[] = [];
  let current = '';
  const chars = [...graphemes.segment(run.text)].map((g) => g.segment);
  for (let i = 0; i < chars.length; i++) {
    const ch = chars[i] ?? '';
    const next = chars[i + 1];
    current += ch;
    const isSpace = /^\s+$/u.test(ch);
    const breaks =
      (isSpace && (next === undefined || !/^\s+$/u.test(next))) ||
      ((ch === '-' || ch === '–') && /\p{L}/u.test(chars[i - 1] ?? '') && next !== undefined && !/^\s/u.test(next)) ||
      ch === SOFT_HYPHEN ||
      (IDEOGRAPH.test(ch) && next !== undefined && IDEOGRAPH.test(next));
    if (breaks) {
      out.push({ text: current, run, breaks: true });
      current = '';
    }
  }
  if (current !== '') out.push({ text: current, run, breaks: false });
  return out;
}

const fontOf = (run: Run, size: number): FontKey => ({ size, ...(run.bold ? { bold: true } : {}), ...(run.italic ? { italic: true } : {}) });
/** A soft hyphen draws nothing, except as the hyphen at the end of a line broken at it. */
const drawn = (text: string) => text.replaceAll(SOFT_HYPHEN, '');

/**
 * The words laid out in a box (§4.3): each paragraph wrapped greedily by measured widths, a word
 * wider than a line broken between graphemes, a list item indented after its marker, each line
 * placed by the alignment. Nothing is dropped: every character of the source's words stands on a
 * line.
 */
export function layoutText(markdown: string, box: TextBox, measure: Measurer, chipName: ChipName = () => ''): TextLayout {
  const { size, padding, align } = box;
  const step = size * LINE_HEIGHT;
  const lines: TextLine[] = [];
  for (const paragraph of runsOf(markdown)) {
    const marker = paragraph.list ? (paragraph.list.kind === 'bullet' ? '•' : `${paragraph.list.n}.`) : undefined;
    const markerWidth = marker ? measure.width(marker, { size }) : 0;
    const indent = marker ? Math.max(LIST_INDENT * size, markerWidth + 0.5 * size) : 0;
    const room = Math.max(size, box.width - 2 * padding - indent);
    const words: Piece[][] = [];
    let word: Piece[] = [];
    for (const source of paragraph.runs) {
      const run = source.chip ? { ...source, text: chipName(source.chip) } : source;
      for (const piece of piecesOf(run)) {
        word.push(piece);
        if (piece.breaks) { words.push(word); word = []; }
      }
    }
    if (word.length > 0) words.push(word);
    const widthOf = (piece: Piece) => (piece.run.chip ? measure.width(piece.text, { size }) + 2 * CHIP_INSET * size : measure.width(drawn(piece.text), fontOf(piece.run, size)));
    let line: { piece: Piece; width: number }[] = [];
    let used = 0;
    const firstLine = lines.length;
    /** Ends the line; `broken` where the paragraph goes on, so a soft hyphen at its end draws as one. */
    const flush = (broken: boolean) => {
      const last = line.at(-1);
      if (broken && last && last.piece.text.endsWith(SOFT_HYPHEN)) {
        const text = `${drawn(last.piece.text)}-`;
        line[line.length - 1] = { piece: { ...last.piece, text }, width: measure.width(text, fontOf(last.piece.run, size)) };
      }
      lines.push(placed(line, lines.length));
      line = [];
      used = 0;
    };
    const placed = (pieces: readonly { piece: Piece; width: number }[], at: number): TextLine => {
      const runs: PlacedRun[] = [];
      let x = 0;
      let width = 0;
      for (const { piece, width: w } of pieces) {
        const text = drawn(piece.text);
        const prev = runs.at(-1);
        if (prev && !piece.run.chip && prev.run === piece.run) {
          prev.text += text;
          prev.width += w;
        } else runs.push({ text, x, width: w, run: piece.run });
        x += w;
        const trimmed = text.replace(/\s+$/u, '');
        // Trailing spaces are not part of the line's width, which the alignment places.
        if (trimmed !== '' || piece.run.chip) width = trimmed === text ? x : x - measure.width(text.slice(trimmed.length), fontOf(piece.run, size));
      }
      const left = align === 'CENTER' ? (box.width - width) / 2 : align === 'RIGHT' ? box.width - padding - width : padding + indent;
      for (const run of runs) run.x += left;
      return {
        x: left, baseline: padding + size + at * step, width, runs,
        ...(marker && at === firstLine ? { marker, markerX: left - indent } : {}),
      };
    };
    for (const each of words) {
      const pieces = each.map((piece) => ({ piece, width: widthOf(piece) }));
      const full = pieces.reduce((sum, p) => sum + p.width, 0);
      const last = pieces.at(-1);
      const tail = last && !last.piece.run.chip ? trailing(last.piece, size, measure) : 0;
      const softTail = last?.piece.text.endsWith(SOFT_HYPHEN) ? measure.width('-', fontOf(last.piece.run, size)) : 0;
      if (line.length > 0 && used + full - tail + softTail > room) flush(true);
      if (full - tail > room) {
        // Wider than a whole line: broken between graphemes, as many on each line as fit.
        for (const piece of pieces) {
          if (piece.piece.run.chip) {
            if (line.length > 0 && used + piece.width > room) flush(true);
            line.push(piece);
            used += piece.width;
            continue;
          }
          for (const { segment } of graphemes.segment(piece.piece.text)) {
            const w = measure.width(drawn(segment), fontOf(piece.piece.run, size));
            if (line.length > 0 && used + w > room && !/^\s+$/u.test(segment)) flush(true);
            line.push({ piece: { text: segment, run: piece.piece.run, breaks: false }, width: w });
            used += w;
          }
        }
        continue;
      }
      line.push(...pieces);
      used += full;
    }
    flush(false);
  }
  return { lines, height: 2 * padding + lines.length * step, size };
}

function trailing(piece: Piece, size: number, measure: Measurer): number {
  const spaces = /\s+$/u.exec(piece.text)?.[0];
  return spaces ? measure.width(spaces, fontOf(piece.run, size)) : 0;
}

// --- An object's words: its size, alignment and box ------------------------------------------------

/** An object's text size: its own, or 14 where it carries none. */
export function textSizeOf(e: Pick<Element, 'text_size'>): number {
  const size = e.text_size;
  return typeof size === 'number' && Number.isInteger(size) && size >= MIN_TEXT_SIZE && size <= MAX_TEXT_SIZE ? size : DEFAULT_TEXT_SIZE;
}

/** How an object's words stand: its own, or its kind's (a shape's centred, the others' at the start). */
export function textAlignOf(e: Pick<Element, 'kind' | 'text_align'>): TextAlign {
  if (e.text_align && TEXT_ALIGNS.includes(e.text_align)) return e.text_align;
  return e.kind === 'SHAPE' ? 'CENTER' : 'LEFT';
}

/** A size as the server keeps it: a whole number within the bounds. */
export function wholeSize(size: number): number {
  return Math.min(MAX_TEXT_SIZE, Math.max(MIN_TEXT_SIZE, Math.round(Number.isFinite(size) ? size : DEFAULT_TEXT_SIZE)));
}

/** The step a size stands nearest to, which the bar names. */
export function nearestStep(size: number): number {
  return TEXT_SIZES.reduce((best, each) => (Math.abs(each - size) < Math.abs(best - size) ? each : best), DEFAULT_TEXT_SIZE);
}

/** *Larger* and *Smaller*: the next step up or down from a size, staying at the ends. */
export function stepped(size: number, by: 1 | -1): number {
  if (by > 0) return TEXT_SIZES.find((each) => each > size) ?? MAX_TEXT_SIZE;
  return [...TEXT_SIZES].reverse().find((each) => each < size) ?? MIN_TEXT_SIZE;
}

/**
 * A corner drag's factor held to what keeps the size within its bounds (§4.4): the drag stops where
 * the size would leave 12–144, and the size it stores is the nearest whole number.
 */
export function scaledSize(start: number, factor: number): { size: number; factor: number } {
  const held = Math.min(MAX_TEXT_SIZE / start, Math.max(MIN_TEXT_SIZE / start, Number.isFinite(factor) ? factor : 1));
  return { size: wholeSize(start * held), factor: held };
}

/** A note's padding, and the line at its foot that names its maker. */
export const NOTE_PADDING = 12;
export const MAKER_LINE = 22;
/** A text's padding: as far from its chosen outline as a note's words from its edge. */
export const TEXT_PADDING = 12;

/** A box in the object's own frame, unturned. */
export interface WordsBox { left: number; top: number; width: number; height: number; padding: number }

/**
 * Where a shape's words stand: the largest box its outline holds around the middle - for an
 * ellipse the inscribed rectangle, for a diamond its middle half - so no line runs over an edge.
 */
export function shapeInner(e: Pick<Element, 'kind' | 'shape' | 'x' | 'y' | 'width' | 'height'>): { left: number; top: number; width: number; height: number } {
  const { x, y, width: w, height: h } = e;
  switch (e.kind === 'SHAPE' ? e.shape ?? 'RECTANGLE' : 'RECTANGLE') {
    case 'ELLIPSE':
      return { left: x + (w - w / Math.SQRT2) / 2 + 4, top: y + (h - h / Math.SQRT2) / 2, width: w / Math.SQRT2 - 8, height: h / Math.SQRT2 };
    case 'DIAMOND':
      return { left: x + w / 4 + 4, top: y + h / 4, width: w / 2 - 8, height: h / 2 };
    case 'TRIANGLE':
      return { left: x + w / 4 + 4, top: y + h / 2, width: w / 2 - 8, height: h / 2 - 4 };
    case 'PARALLELOGRAM': {
      const slant = Math.min(w / 4, h / 2);
      return { left: x + slant + 4, top: y + 6, width: w - 2 * slant - 8, height: h - 12 };
    }
    default:
      return { left: x + 12, top: y + 6, width: w - 24, height: h - 12 };
  }
}

/** The box an object's words are laid out in, and its padding: what the screen, the field and the export share. */
export function wordsBox(e: Element): WordsBox {
  if (e.kind === 'SHAPE') {
    const inner = shapeInner(e);
    return { ...inner, width: Math.max(textSizeOf(e), inner.width), padding: 0 };
  }
  const padding = e.kind === 'TEXT' ? TEXT_PADDING : NOTE_PADDING;
  return { left: e.x, top: e.y, width: e.width, height: e.height, padding };
}

/** The layout of an object's words in its box. */
export function layoutOf(e: Element, measure: Measurer, chipName?: ChipName): TextLayout {
  const box = wordsBox(e);
  return layoutText(e.text ?? '', { width: box.width, size: textSizeOf(e), align: textAlignOf(e), padding: box.padding }, measure, chipName);
}

/**
 * Where a laid-out text's first line stands from the top of the object: a shape's words are
 * centred in its inner box (and may stand over its top where they outgrow it), the others' start
 * at the box's top.
 */
export function wordsTop(e: Element, layout: TextLayout): number {
  const box = wordsBox(e);
  return e.kind === 'SHAPE' ? box.top + (box.height - layout.height) / 2 : box.top;
}

/**
 * The height an object needs so its words are never cut (W-8, §4.4): a note's words and its maker
 * line, a shape's inner box round its words, a text's lines. Nothing shrinks by itself: the answer
 * is never below the height the object has.
 */
export function grownHeight(e: Element, layout: TextLayout, hasMaker: boolean): number {
  if (e.kind === 'STICKY') return Math.max(e.height, Math.ceil(layout.height + (hasMaker ? MAKER_LINE : 0)));
  if (e.kind === 'TEXT') return Math.max(e.height, Math.ceil(layout.height));
  if (e.kind === 'SHAPE') {
    // The inner box's height is linear in the outline's: a·h + b.
    const at = (h: number) => shapeInner({ ...e, height: h }).height;
    const a = (at(e.height + 100) - at(e.height)) / 100;
    const b = at(e.height) - a * e.height;
    return a > 0 ? Math.max(e.height, Math.ceil((layout.height - b) / a)) : e.height;
  }
  return e.height;
}

/** How words are drawn at a zoom (§4.7): the words, bars where they fall under 6 px, nothing on a speck. */
export function detailOf(size: number, zoom: number, side: number): 'words' | 'bars' | 'none' {
  if (side * zoom < BOX_ONLY_PX) return 'none';
  return size * zoom < FAR_OUT_PX ? 'bars' : 'words';
}

// --- The field's document, both ways -----------------------------------------------------------------

/**
 * A text as the editing field's first document: each line a paragraph, the list lines of one kind
 * in a row one list, the inline marks as the field's marks, and every other construct a `source`
 * node that keeps its characters and shows the words the board draws (a chip its name).
 */
export function docOfText(markdown: string, chipName?: ChipName): DocNode {
  const content: DocNode[] = [];
  for (const { list, rest } of linesOf(markdown)) {
    const inline = inlineNodes(rest).map((node): DocNode => {
      if (node.type !== 'source') return node;
      const source = node.attrs as unknown as Source;
      const words = source.chip ? chipName?.(source.chip) || source.words || '…' : source.words;
      return { ...node, attrs: { source: source.source, words, ...(source.chip ? { chip: true } : {}) } };
    });
    const block: DocNode = { type: 'paragraph', ...(inline.length > 0 ? { content: inline } : {}) };
    if (!list) { content.push(block); continue; }
    const type = list.kind === 'bullet' ? 'bulletList' : 'orderedList';
    const last = content.at(-1);
    const item: DocNode = { type: 'listItem', content: [block] };
    if (last?.type === type) last.content?.push(item);
    else content.push({ type, ...(type === 'orderedList' ? { attrs: { start: list.n } } : {}), content: [item] });
  }
  return { type: 'doc', content };
}

/**
 * The field's document as the board's Markdown: one line per paragraph and per list item, a nested
 * list lifted to the one level in its order (`specification.md` §2.4), a line break a new line.
 */
export function textOfDoc(doc: DocNode): string {
  const lines: string[] = [];
  const walk = (nodes: readonly DocNode[], list?: { kind: 'bullet' | 'number'; next: number }) => {
    for (const node of nodes) {
      if (node.type === 'bulletList' || node.type === 'orderedList' || node.type === 'taskList') {
        const own = node.type === 'orderedList' ? { kind: 'number' as const, next: Number(node.attrs?.['start'] ?? 1) || 1 } : { kind: 'bullet' as const, next: 0 };
        // A list inside an item keeps its own kind, lifted to the one level.
        walk(node.content ?? [], own);
      } else if (node.type === 'listItem' || node.type === 'taskItem') {
        const [first, ...rest] = node.content ?? [];
        const marker = list?.kind === 'number' ? `${list.next++}. ` : '- ';
        for (const line of first && !/List$/u.test(first.type) ? inlineLines(first.content ?? []) : ['']) lines.push(marker + line);
        walk(first && /List$/u.test(first.type) ? [first, ...rest] : rest, list);
      } else if (node.content && node.type !== 'paragraph' && node.type !== 'heading') {
        walk(node.content, list);
      } else {
        for (const line of inlineLines(node.content ?? [])) lines.push(lineStart(line));
      }
    }
  };
  walk(doc.content ?? []);
  return lines.join('\n');
}

/** A line that would read as a list item is written escaped, so it stays a plain line. */
const lineStart = (line: string) => line.replace(/^( *)(-|\d+\.)( )/u, (_, spaces: string, mark: string, space: string) => `${spaces}${mark === '-' ? '\\-' : mark.replace('.', '\\.')}${space}`);

/** Inline content as Markdown, cut into lines at its hard breaks. */
function inlineLines(nodes: readonly DocNode[]): string[] {
  const lines: string[] = [''];
  const order = ['link', 'bold', 'italic', 'strike'] as const;
  type Open = { type: (typeof order)[number]; href?: string };
  let open: Open[] = [];
  const write = (text: string) => { lines[lines.length - 1] += text; };
  const close = (from: number) => {
    for (let i = open.length - 1; i >= from; i--) {
      const mark = open[i] as Open;
      write(mark.type === 'link' ? `](${mark.href ?? ''})` : DELIMITER[mark.type]);
    }
    open = open.slice(0, from);
  };
  for (const node of nodes) {
    if (node.type === 'hardBreak') { close(0); lines.push(''); continue; }
    if (node.type === 'reference') {
      close(0);
      const attrs = node.attrs ?? {};
      write(`[](hubtask:${String(attrs['kind'] ?? 'entry')}/${String(attrs['id'] ?? '')}${attrs['anchor'] ? `#${String(attrs['anchor'])}` : ''})`);
      continue;
    }
    if (node.type !== 'text' && node.type !== 'source') continue;
    const wanted: Open[] = [];
    for (const type of order) {
      const mark = (node.marks ?? []).find((each) => each.type === type);
      if (mark) wanted.push(type === 'link' ? { type, href: String(mark.attrs?.['href'] ?? '') } : { type });
    }
    let keep = 0;
    while (keep < open.length && keep < wanted.length && open[keep]?.type === wanted[keep]?.type && open[keep]?.href === wanted[keep]?.href) keep++;
    close(keep);
    for (const mark of wanted.slice(keep)) write(mark.type === 'link' ? '[' : DELIMITER[mark.type]);
    open = wanted;
    // What the field kept as written is written so again; a line break in it would start a line.
    write(node.type === 'source' ? String(node.attrs?.['source'] ?? '').replace(/\n/gu, ' ') : escapeText(node.text ?? ''));
  }
  close(0);
  return lines;
}

const DELIMITER = { bold: '**', italic: '*', strike: '~~' } as const;

/** Escapes what the board's grammar would read as a mark; a typed `_` and `` ` `` stay characters too. */
function escapeText(text: string): string {
  return text.replace(/([\\`*_~[\]()])/gu, '\\$1');
}

/** The server's bound on an object's words, in characters (`whiteboards.element_text_too_long`). */
export const MAX_TEXT_RUNES = 2000;

/** How many characters the server counts in a text: code points, after it is normalised. */
export function runeCount(text: string): number {
  let count = 0;
  for (const _ of text.normalize('NFC')) count++;
  return count;
}

/**
 * Words as the server stores them (`Scene.go`): normalised to NFC, CR LF written as LF, no NUL. The
 * server normalises too; written so already, its answer equals the live scene and opening the board
 * saves nothing again.
 */
export function storedText(text: string): string {
  return text.replace(/\r\n?/gu, '\n').replaceAll('\u0000', '').normalize('NFC');
}
