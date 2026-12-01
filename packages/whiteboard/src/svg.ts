// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The board drawn as a picture: the outline of each shape (which the screen draws too), and a
 * whole SVG document of the board, a frame or a selection, for export (UC-CNV-03). The colours
 * are handed in - the application reads them from the design system's values (rule 15) - and a
 * card's words are what the reader sees of its entry, resolved before the export.
 */

import { strokePath, strokeWidthOf } from './draw.ts';
import { bounds } from './geometry.ts';
import { turnTransform } from './rotation.ts';
import { outlinePath } from './shapes.ts';
import { HEAD_SHAPES, HEAD_VIEW, headId, labelBox, pointAlong, routeOf } from './route.ts';
import { isKnownKind, lineLook, type Element, type Head } from './scene.ts';
import { TABLE_ROUND, cellLayout, hasHead, headPath, tableLayout } from './table.ts';
import { CHIP_INSET, CHIP_ROUND, NOTE_PADDING, layoutOf, wordsBox, wordsTop, type Measurer, type TextLayout } from './text.ts';

/** The colours a picture of the board is drawn in, from the design system's values. */
export interface Colours {
  /** The page behind the board. */
  paper: string;
  /** Words and outlines. */
  ink: string;
  /** Connectors and a frame's border. */
  line: string;
  /** A sticky note, shape or card of no colour of its own. */
  surface: string;
  /** A label token's colour by its name. */
  label: (token: string) => string | undefined;
  /** A label token's ink by its name: the edge of a frame of that colour. */
  labelInk?: (token: string) => string | undefined;
  /** A link's words, as the screen draws them; the words' ink where it is not given. */
  link?: string;
  /** A table's head row of no colour of its own (`bg.surface-sunken`); the surface where it is not given. */
  sunken?: string;
}

/** The weights the words were measured at (`specification-client.md` §4.2), written so a picture draws them so. */
export interface Weights { text: string; bold: string }

/** What a card shows in a picture: the entry as the reader sees it. */
export interface CardWords { title: string; key?: string | null; completed?: boolean }

export interface PictureOptions {
  colours: Colours;
  /** The words' weights as the layout measured them; without them, plain words and bold at 600. */
  weights?: Weights;
  title: string;
  /** The words a card shows; a card the reader cannot see is drawn without them. */
  card?: (entryId: string) => CardWords | undefined;
  /** What a card shows of an entry out of reach. */
  unavailable: string;
  /** A picture's or a file's upload as the reader has it: the picture's address and the file's name. */
  media?: (mediaId: string) => { href?: string; name?: string } | undefined;
  /** The words an object of a kind this client does not know is drawn with, in its place. */
  unknown?: string;
  /**
   * A note's, a shape's and a text's words laid out as the screen lays them out
   * (`specification-client.md` §4.6): the same lines at the same size. Without it, a measurer
   * that counts characters lays them out.
   */
  layout?: (e: Element) => TextLayout;
  /** A table's cell's words laid out as the screen lays them out (§7.2); without it, by a measurer that counts characters. */
  cellLayout?: (e: Element, text: string, width: number, isHead: boolean) => TextLayout;
  /** The font family the words are drawn in, the screen's. */
  fontFamily?: string;
  /**
   * The three widths of a line (`layout.line.*`, read from the tokens), as the screen draws a
   * connector's, a shape's and a frame's `stroke_width`; a dash and a head scale with the medium.
   */
  widths: Readonly<Record<'THIN' | 'MEDIUM' | 'THICK', number>>;
  margin?: number;
}

const escape = (value: string) =>
  value.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;');

/** A text broken into the lines a box of a width holds, roughly by the characters of a font. */
export function lines(text: string, width: number, size: number): string[] {
  const perLine = Math.max(4, Math.floor(width / (size * 0.55)));
  const out: string[] = [];
  for (const paragraph of text.split('\n')) {
    let line = '';
    for (const word of paragraph.split(/\s+/)) {
      if (!word) continue;
      if (line && line.length + 1 + word.length > perLine) {
        out.push(line);
        line = word;
      } else line = line ? `${line} ${word}` : word;
    }
    out.push(line);
  }
  return out;
}

function words(text: string, x: number, y: number, width: number, size: number, fill: string, anchor = 'start'): string {
  const rows = lines(text, width, size);
  return rows
    .map((row, i) => `<text x="${x}" y="${y + size * (i + 1) * 1.25}" font-size="${size}" fill="${fill}" text-anchor="${anchor}">${escape(row)}</text>`)
    .join('');
}

/** Counts characters, for a picture made where nothing measures. */
const COUNTED: Measurer = { epoch: 0, width: (text, font) => [...text].length * font.size * (font.bold ? 0.6 : 0.55) };

/** A laid-out text as SVG: one text per line, one span per run at its measured place (§4.6). */
function laidOut(layout: TextLayout, left: number, top: number, ink: string, sunken: string, link: string, weights?: Weights): string {
  const out: string[] = [];
  const size = layout.size;
  for (const line of layout.lines) {
    const y = top + line.baseline;
    if (line.marker !== undefined && line.markerX !== undefined) out.push(`<text x="${n1(left + line.markerX)}" y="${n1(y)}" font-size="${size}"${weights ? ` font-weight="${escape(weights.text)}"` : ''} fill="${ink}">${escape(line.marker)}</text>`);
    for (const run of line.runs) {
      if (run.run.chip) out.push(`<rect x="${n1(left + run.x)}" y="${n1(y - 0.95 * size)}" width="${n1(run.width)}" height="${n1(1.25 * size)}" rx="${n1(CHIP_ROUND * size)}" fill="${sunken}"/>`);
    }
    const spans = line.runs.map((run) => {
      const marks = [
        run.run.bold ? ` font-weight="${escape(weights?.bold ?? '600')}"` : '', run.run.italic ? ' font-style="italic"' : '',
        run.run.strike || run.run.href ? ` text-decoration="${run.run.strike ? 'line-through' : 'underline'}"` : '',
        run.run.href && !run.run.chip ? ` fill="${link}"` : '',
      ].join('');
      return `<tspan x="${n1(left + run.x + (run.run.chip ? CHIP_INSET * size : 0))}"${marks}>${escape(run.text)}</tspan>`;
    }).join('');
    if (spans) out.push(`<text y="${n1(y)}" font-size="${size}"${weights ? ` font-weight="${escape(weights.text)}"` : ''} fill="${ink}" xml:space="preserve">${spans}</text>`);
  }
  return out.join('');
}

const n1 = (value: number) => Math.round(value * 10) / 10;

/** A web link's host, what its card is headed by; the address itself where it has none. */
export function linkHost(address: string): string {
  try {
    return new URL(address).host || address;
  } catch {
    return address;
  }
}

/** A whole SVG document of the objects given, cropped to them with a margin. */
export function toSvg(elements: readonly Element[], options: PictureOptions): string {
  const { colours } = options;
  const margin = options.margin ?? 32;
  const area = bounds(elements) ?? { left: 0, top: 0, right: 1, bottom: 1 };
  const left = area.left - margin;
  const top = area.top - margin;
  const width = area.right - area.left + 2 * margin;
  const height = area.bottom - area.top + 2 * margin;
  const byId = new Map(elements.map((e) => [e.id, e]));
  const parts: string[] = [];
  /** The heads drawn, one marker per kind and colour (specification-client.md §6.3). */
  const heads = new Map<string, { head: Exclude<Head, 'NONE'>; ink: string }>();
  const layout = options.layout ?? ((e: Element) => layoutOf(e, COUNTED));
  /**
   * A line's width and dashes as the screen draws them (`BoardSvg`): its own width or the kind's,
   * a dash four mediums long with three between, a dot every three mediums.
   */
  const lineOf = (e: Element, width?: number) => {
    const look = lineLook(e);
    const step = options.widths.MEDIUM;
    const dash = look.style === 'DASHED' ? ` stroke-dasharray="${n1(4 * step)} ${n1(3 * step)}"` : look.style === 'DOTTED' ? ` stroke-dasharray="0 ${n1(3 * step)}" stroke-linecap="round"` : '';
    return ` stroke-width="${n1(width ?? options.widths[look.width])}"${dash}`;
  };
  const ownWords = (e: Element, ink: string) => {
    if (!e.text) return;
    const laid = layout(e);
    parts.push(laidOut(laid, wordsBox(e).left, wordsTop(e, laid), ink, colours.surface, colours.link ?? ink, options.weights));
  };
  for (const e of elements) {
    const from = parts.length;
    drawn(e);
    // A turned object is drawn turned about its centre, as on the board (§5.1).
    const turn = turnTransform(e);
    if (turn && parts.length > from) parts.splice(from, parts.length - from, `<g transform="${turn}">${parts.slice(from).join('')}</g>`);
  }
  function drawn(e: Element): void {
    if (!isKnownKind(e.kind)) {
      // An object from a newer Hubtask: its place, never its members (specification-client.md §3.4),
      // filled, its words in the middle, as the board draws it (scene select).
      parts.push(`<rect x="${e.x}" y="${e.y}" width="${Math.max(0, e.width)}" height="${Math.max(0, e.height)}" rx="8" fill="${colours.surface}" stroke="${colours.line}" stroke-width="1.5"/>`);
      if (options.unknown) {
        const rows = lines(options.unknown, e.width - 24, 12).length;
        parts.push(words(options.unknown, e.x + e.width / 2, e.y + (e.height - rows * 12 * 1.25) / 2, e.width - 24, 12, colours.line, 'middle'));
      }
      return;
    }
    const fill = (e.color_token && colours.label(e.color_token)) || colours.surface;
    switch (e.kind) {
      case 'FRAME':
        // A frame's colour is its edge's (`specification.md` §2.3), in the label's ink as on the board.
        parts.push(`<path d="${outlinePath(e)}" fill="none" stroke="${(e.color_token && colours.labelInk?.(e.color_token)) || colours.line}"${lineOf(e)}/>`);
        parts.push(words(e.text ?? '', e.x, e.y - 24, e.width, 14, colours.ink));
        break;
      case 'CONNECTOR': {
        const colour = e.color_token ?? 'ink';
        const ink = (e.color_token && colours.labelInk?.(e.color_token)) || colours.line;
        const marker = (head: Head | undefined) => {
          if (!head || head === 'NONE') return '';
          heads.set(headId(head, colour), { head, ink });
          return `url(#${headId(head, colour)})`;
        };
        const start = marker(e.start ?? 'NONE');
        const end = marker(e.end ?? 'ARROW');
        const path = routeOf(e, byId);
        parts.push(`<path d="${path.d}" fill="none" stroke="${ink}"${lineOf(e)} stroke-linejoin="round"${start ? ` marker-start="${start}"` : ''}${end ? ` marker-end="${end}"` : ''}/>`);
        if (e.text) {
          // The label as the screen lays it out (§6.4): half way along, on a pill of the paper's colour.
          const at = pointAlong(path, 0.5);
          const box = labelBox(e);
          const laid = layout(box);
          const left = at.x - box.width / 2;
          const first = Math.min(...laid.lines.map((line) => line.x));
          const wide = Math.max(0, ...laid.lines.map((line) => line.x + line.width)) - first;
          const inner = laid.height - 2 * NOTE_PADDING;
          parts.push(`<rect x="${n1(left + first - laid.size / 2)}" y="${n1(at.y - inner / 2 - laid.size / 4)}" width="${n1(wide + laid.size)}" height="${n1(inner + laid.size / 2)}" rx="${n1(laid.size / 2)}" fill="${colours.paper}"/>`);
          parts.push(laidOut(laid, left, at.y - laid.height / 2, colours.ink, colours.surface, colours.link ?? colours.ink, options.weights));
        }
        break;
      }
      case 'TEXT':
        ownWords(e, (e.color_token && colours.labelInk?.(e.color_token)) || colours.ink);
        break;
      case 'CARD': {
        const shown = e.target ? options.card?.(e.target.id) : undefined;
        parts.push(`<path d="${outlinePath(e)}" fill="${colours.surface}" stroke="${colours.line}"/>`);
        const head = shown ? [shown.key, shown.completed ? '✓' : ''].filter(Boolean).join(' ') : '';
        if (head) parts.push(words(head, e.x + 12, e.y + 4, e.width - 24, 12, colours.line));
        parts.push(words(shown?.title ?? options.unavailable, e.x + 12, e.y + (head ? 22 : 8), e.width - 24, 14, colours.ink));
        break;
      }
      case 'STROKE': {
        const pen = e.pen ?? 'PEN';
        const ink = (e.color_token && colours.label(e.color_token)) || colours.ink;
        const opacity = pen === 'HIGHLIGHTER' ? ' stroke-opacity="0.4"' : '';
        const line = lineOf(e, strokeWidthOf(e));
        parts.push(`<path d="${strokePath(e)}" fill="none" stroke="${ink}"${line}${line.includes('stroke-linecap') ? '' : ' stroke-linecap="round"'} stroke-linejoin="round"${opacity}/>`);
        break;
      }
      case 'LINK': {
        parts.push(`<path d="${outlinePath(e)}" fill="${colours.surface}" stroke="${colours.line}"/>`);
        parts.push(words(linkHost(e.url ?? ''), e.x + 12, e.y + 4, e.width - 24, 14, colours.ink));
        parts.push(words(e.url ?? '', e.x + 12, e.y + 26, e.width - 24, 11, colours.line));
        break;
      }
      case 'IMAGE': {
        const shown = e.media_id ? options.media?.(e.media_id) : undefined;
        if (shown?.href) {
          parts.push(`<image href="${escape(shown.href)}" x="${e.x}" y="${e.y}" width="${e.width}" height="${e.height}" preserveAspectRatio="xMidYMid meet"/>`);
        } else {
          parts.push(`<path d="${outlinePath(e)}" fill="${colours.surface}" stroke="${colours.line}" stroke-dasharray="4 4"/>`);
          parts.push(words(shown?.name ?? options.unavailable, e.x + 12, e.y + 8, e.width - 24, 12, colours.line));
        }
        if (e.text) parts.push(words(e.text, e.x, e.y + e.height + 4, e.width, 12, colours.ink));
        break;
      }
      case 'FILE': {
        const shown = e.media_id ? options.media?.(e.media_id) : undefined;
        parts.push(`<path d="${outlinePath(e)}" fill="${colours.surface}" stroke="${colours.line}"/>`);
        parts.push(words(shown?.name ?? options.unavailable, e.x + 12, e.y + 4, e.width - 24, 14, colours.ink));
        if (e.text) parts.push(words(e.text, e.x + 12, e.y + 26, e.width - 24, 11, colours.line));
        break;
      }
      case 'TABLE': {
        // The grid as the screen draws it (§7.1): the head row in its colour, the cells' lines, each cell's words.
        const laid = tableLayout(e, options.cellLayout ? (text, w, isHead) => (options.cellLayout as NonNullable<PictureOptions['cellLayout']>)(e, text, w, isHead) : (text, w, isHead) => cellLayout(e, text, w, isHead, COUNTED));
        parts.push(`<rect x="${e.x}" y="${e.y}" width="${n1(laid.width)}" height="${n1(laid.height)}" rx="${TABLE_ROUND}" fill="${colours.surface}"/>`);
        if (hasHead(e)) parts.push(`<path d="${headPath(e.x, e.y, n1(laid.width), n1(laid.heights[0] ?? 0))}" fill="${(e.color_token && colours.label(e.color_token)) || colours.sunken || colours.surface}"/>`);
        const grid = [
          ...laid.lefts.slice(1, -1).map((x) => `M${n1(e.x + x)} ${e.y}V${n1(e.y + laid.height)}`),
          ...laid.tops.slice(1, -1).map((y) => `M${e.x} ${n1(e.y + y)}H${n1(e.x + laid.width)}`),
        ].join('');
        if (grid) parts.push(`<path d="${grid}" fill="none" stroke="${colours.line}" stroke-width="1"/>`);
        parts.push(`<rect x="${e.x}" y="${e.y}" width="${n1(laid.width)}" height="${n1(laid.height)}" rx="${TABLE_ROUND}" fill="none" stroke="${colours.line}" stroke-width="1"/>`);
        laid.cells.forEach((row, r) => row.forEach((cell, c) => {
          if (cell.lines.length > 0) parts.push(laidOut(cell, e.x + (laid.lefts[c] ?? 0), e.y + (laid.tops[r] ?? 0), colours.ink, colours.surface, colours.link ?? colours.ink, options.weights));
        }));
        break;
      }
      case 'SHAPE': {
        // Its outline's colour, width and style, and a fill of none, as the screen draws them.
        const line = (e.stroke_token && colours.labelInk?.(e.stroke_token)) || colours.ink;
        parts.push(`<path d="${outlinePath(e)}" fill="${e.fill === 'NONE' ? 'none' : fill}" stroke="${line}"${lineOf(e)}/>`);
        ownWords(e, colours.ink);
        break;
      }
      default:
        parts.push(`<path d="${outlinePath(e)}" fill="${fill}" stroke="none"/>`);
        ownWords(e, colours.ink);
    }
  }
  const markers = [...heads].map(([id, { head, ink }]) => {
    const drawn = HEAD_SHAPES[head];
    const medium = options.widths.MEDIUM;
    const paint = drawn.isOpen ? `fill="none" stroke="${ink}" stroke-width="${n1(head === 'BAR' ? 2 * medium : medium)}" stroke-linecap="round"` : `fill="${ink}"`;
    return `<marker id="${id}" viewBox="${HEAD_VIEW.box}" refX="0" refY="0" markerWidth="${n1(HEAD_VIEW.size / medium)}" markerHeight="${n1(HEAD_VIEW.size / medium)}" markerUnits="strokeWidth" orient="auto-start-reverse"><path d="${drawn.d}" ${paint}/></marker>`;
  }).join('');
  return (
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${left} ${top} ${width} ${height}" width="${Math.ceil(width)}" height="${Math.ceil(height)}" font-family="${escape(options.fontFamily ?? 'sans-serif')}">` +
    `<title>${escape(options.title)}</title><defs>${markers}</defs>` +
    `<rect x="${left}" y="${top}" width="${width}" height="${height}" fill="${colours.paper}"/>${parts.join('')}</svg>`
  );
}
