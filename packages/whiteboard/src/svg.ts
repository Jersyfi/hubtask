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
import { dashOf } from './lines.ts';
import { isKnownKind, lineLook, type Element, type Head } from './scene.ts';
import { drawingOrder } from './sceneindex.ts';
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
  /** A frame's field, drawn at `FRAME_FILL_OPACITY` (`bg.canvas`); none where it is not given. */
  canvas?: string;
  /** A frame's edge of no colour of its own (`border.strong`); the line where it is not given. */
  edge?: string;
  /** A card's edge (`border.default`); the line where it is not given. */
  border?: string;
  /** A page's or a board's colours (`product.pages`, `product.whiteboards`): its card's band, tile and glyph. */
  product?: (kind: 'PAGE' | 'WHITEBOARD') => { surface: string; ink: string };
  /** An entry card's band and a ticked card's box (`accent.primary`); the line where it is not given. */
  accent?: string;
  /** The person on an entry card: the circle (`accent.primary-subtle`) and the initials (`text.brand`). */
  person?: { surface: string; ink: string };
  /** A card's quiet words, its key and a board's count (`text.subtle`); the line where it is not given. */
  subtle?: string;
  /** A file card's field above its name (`bg.recess`), its kind's mark (`bg.emphasis`) and the mark's words and a card's tick (`text.inverse`, the paper where it is not given). */
  recess?: string;
  emphasis?: string;
  inverse?: string;
}

/** The air around the objects of a picture, in the board's units, where no other is asked. */
export const PICTURE_MARGIN = 32;

/** How much of the board shows through a frame's field, as the screen draws it. */
export const FRAME_FILL_OPACITY = 0.6;

/** The weights the words were measured at (`specification-client.md` §4.2), written so a picture draws them so. */
export interface Weights { text: string; bold: string }

/** What a card shows in a picture: what it names as the reader sees it, its data and none of its controls. */
export interface CardWords {
  title: string;
  key?: string | null;
  completed?: boolean;
  /** Whether a ticked card draws its tick, as the board does only for a person who may tick it; drawn where not given. */
  tick?: boolean;
  /** What the card names; an entry where it is not given. */
  kind?: 'ENTRY' | 'PAGE' | 'WHITEBOARD';
  /** A page's own icon, a character; the pages' glyph where it has none. */
  icon?: string | null;
  /** A board's count of objects, in words ("38 objects"). */
  count?: string;
  /** The initials of the person an entry is on. */
  person?: string;
  /** An entry's status in the words of its workflow, in its tone's colours. */
  status?: { label: string; bg: string; fg: string; border?: string };
}

/** An icon drawn into a picture: its elements in a 24 box, its side and air in board units, its stroke. */
export interface Glyph { inner: string; side: number; air: number; stroke: number }

export interface PictureOptions {
  colours: Colours;
  /** The words' weights as the layout measured them; without them, plain words and bold at 600. */
  weights?: Weights;
  title: string;
  /** The words a card shows; a card the reader cannot see is drawn without them. */
  card?: (entryId: string) => CardWords | undefined;
  /**
   * A card's title in at most `most` lines of a width, broken and cut as the screen breaks it, at
   * 14 and bold where asked. Without it, words are broken by counted characters and a word longer
   * than a line is not broken.
   */
  titleLines?: (title: string, width: number, most: number, isBold: boolean) => string[];
  /** What a card shows of an entry out of reach. */
  unavailable: string;
  /**
   * A picture's or a file's upload as the reader has it: the picture's address, the file's name,
   * a PDF's first page, its kind's mark and its line (pages and size), as the screen draws a card.
   * `plate` is the plate a see-through picture stands on in the picture's light (D-77): its fill
   * and corner radius, given by the caller, as this package knows no design token.
   */
  media?: (mediaId: string) => { href?: string; name?: string; page?: string; mark?: string; line?: string; plate?: { fill: string; radius: number } } | undefined;
  /** The first name of a note's maker, drawn at its foot as the screen draws it; none where it is not given. */
  maker?: (e: Element) => string;
  /**
   * The glyphs drawn as the screen draws them: a frame's before its name, and a page's and a board's
   * card on its tile - the icon's elements in a 24 box, its side and air in board units, its stroke.
   */
  glyphs?: { frame?: Glyph; page?: Glyph; board?: Glyph };
  /**
   * The word for the foot of an object whose words are covered for the reader ("Covered"); none
   * where they are not. Such an object is drawn as the screen draws it (§4.7, §10.2): a bar per
   * line and the mark, so the picture holds no character of its words.
   */
  covered?: (e: Element) => string | undefined;
  /** The cover's mark (`eye-off`), shaped as `glyph`. */
  coverGlyph?: Glyph;
  /** No paper behind the board: a picture of a transparent background. */
  isPaperless?: boolean;
  /** The picture's size as a multiple of the board's units: its width and height, never its view box. */
  scale?: number;
  /** `@font-face` rules carried inside the picture, so it is drawn in the faces it was measured in wherever it is opened (§4.6). */
  fonts?: string;
  /**
   * The native document the picture was drawn from, base64, carried in its `<metadata>` so an
   * import reads the board back (`specification.md` §2.9).
   */
  board?: string;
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
   * connector's, a shape's and a frame's `stroke_width`; a head scales with the medium, a dash
   * with the width drawn (`dashOf`).
   */
  widths: Readonly<Record<'THIN' | 'MEDIUM' | 'THICK', number>>;
  /** A ticked card's check box as the screen draws it: its corner (`r.sm`) and its tick's stroke (`bw.ring`), read from the tokens. */
  tick?: { radius: number; stroke: number };
  /** A card's tile's and status's corner as the screen draws them (`r.xs`), read from the tokens. */
  corner?: number;
  /** The marker's see-through (`opacity.marker`), resolved from the tokens; without it a marker is drawn opaque. */
  markerOpacity?: string;
  margin?: number;
}

/** What XML 1.0 does not allow in a document, a lone surrogate included: dropped, or no engine reads the picture. */
const NOT_XML = /[\u0000-\u0008\u000B\u000C\u000E-\u001F\uFFFE\uFFFF]|[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/gu;

const escape = (value: string) =>
  value.replace(NOT_XML, '').replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;');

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

/** The tile a page's or a board's card draws its icon on, and the icon's side, in board units (`--sp-300`, `--fs-100`). */
const CARD_TILE = 24;
const CARD_GLYPH = 14;

/** A line of words cut to a width with an ellipsis where it runs past it. */
const cut = (text: string, width: number, size: number, most: number): string[] => {
  const rows = lines(text, width, size);
  return rows.length > most ? [...rows.slice(0, most - 1), `${rows[most - 1]}…`] : rows;
};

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
      // Its measured width, so a face other than the measured one - a script the picture carries no
      // face for - keeps a bold run off the next word (§4.6).
      const inset = run.run.chip ? CHIP_INSET * size : 0;
      const length = run.width - 2 * inset;
      return `<tspan x="${n1(left + run.x + inset)}"${length > 0 && run.text.trim() ? ` textLength="${n1(length)}"` : ''}${marks}>${escape(run.text)}</tspan>`;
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
  const margin = options.margin ?? PICTURE_MARGIN;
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
  /** A line's width and dashes as the screen draws them: its own width or the kind's, dashed by `dashOf`. */
  const lineOf = (e: Element, width = options.widths[lineLook(e).width]) => {
    const dash = dashOf(e, width);
    return ` stroke-width="${n1(width)}"${dash ? ` stroke-dasharray="${dash.dasharray}"${dash.linecap === 'round' ? ' stroke-linecap="round"' : ''}` : ''}`;
  };
  /** A glyph centred on a point, in its own ink, as `DrawnIcon` draws it on the board. */
  const glyphCentred = (glyph: Glyph, x: number, y: number, ink: string) =>
    `<svg x="${n1(x - glyph.side / 2)}" y="${n1(y - glyph.side / 2)}" width="${n1(glyph.side)}" height="${n1(glyph.side)}" viewBox="0 0 24 24" fill="none" stroke="${ink}" stroke-width="${n1(glyph.stroke)}" stroke-linecap="round" stroke-linejoin="round">${glyph.inner}</svg>`;
  const titled = (title: string, width: number, most: number, isBold: boolean) => options.titleLines?.(title, width, most, isBold) ?? cut(title, width, 14, most);
  /** A card's data as the board draws it (`render/Card.svelte`); its open mark, the tick's empty box and its press areas left out. */
  const cardOf = (e: Element, shown: CardWords): string => {
    const out: string[] = [];
    const bold = options.weights ? ` font-weight="${escape(options.weights.bold)}"` : ' font-weight="600"';
    const subtle = colours.subtle ?? colours.line;
    const corner = options.corner !== undefined ? ` rx="${n1(options.corner)}"` : '';
    if (shown.kind === 'PAGE' || shown.kind === 'WHITEBOARD') {
      const tone = colours.product?.(shown.kind) ?? { surface: colours.surface, ink: colours.line };
      out.push(`<rect x="${n1(e.x)}" y="${n1(e.y)}" width="${n1(e.width)}" height="3" fill="${tone.ink}"/>`);
      out.push(`<rect x="${n1(e.x + 12)}" y="${n1(e.y + 14)}" width="${CARD_TILE}" height="${CARD_TILE}"${corner} fill="${tone.surface}"/>`);
      const glyph = shown.kind === 'PAGE' ? options.glyphs?.page : options.glyphs?.board;
      if (shown.kind === 'PAGE' && shown.icon) out.push(`<text x="${n1(e.x + 12 + CARD_TILE / 2)}" y="${n1(e.y + 14 + CARD_TILE / 2 + 5)}" font-size="${CARD_GLYPH}" text-anchor="middle">${escape(shown.icon)}</text>`);
      else if (glyph) out.push(glyphCentred(glyph, e.x + 12 + CARD_TILE / 2, e.y + 14 + CARD_TILE / 2, tone.ink));
      const title = titled(shown.title, e.width - 24 - CARD_TILE - 12 - CARD_GLYPH - 8, 1, true)[0] ?? '';
      out.push(`<text x="${n1(e.x + 20 + CARD_TILE)}" y="${n1(e.y + 31)}" font-size="14"${bold} fill="${colours.ink}">${escape(title)}</text>`);
      if (shown.kind === 'WHITEBOARD' && shown.count) out.push(`<text x="${n1(e.x + 20 + CARD_TILE)}" y="${n1(e.y + 56)}" font-size="12" fill="${subtle}">${escape(shown.count)}</text>`);
      return out.join('');
    }
    out.push(`<rect x="${n1(e.x)}" y="${n1(e.y)}" width="${n1(e.width)}" height="3" fill="${colours.accent ?? colours.line}"/>`);
    if (shown.key) out.push(`<text x="${n1(e.x + 12)}" y="${n1(e.y + 24)}" font-size="12" fill="${subtle}">${escape(shown.key)}</text>`);
    const rows = titled(shown.title, e.width - 36, Math.max(1, Math.floor((e.height - 76) / 18)), false);
    const done = shown.completed ? ` text-decoration="line-through"` : '';
    rows.forEach((row, i) => out.push(`<text x="${n1(e.x + 12)}" y="${n1(e.y + 48 + i * 18)}" font-size="14" fill="${shown.completed ? subtle : colours.ink}"${done}>${escape(row)}</text>`));
    if (shown.person) {
      const person = colours.person ?? { surface: colours.surface, ink: colours.ink };
      out.push(`<circle cx="${n1(e.x + e.width - 22)}" cy="${n1(e.y + 19)}" r="10" fill="${person.surface}" stroke="${colours.surface}"/>`);
      out.push(`<text x="${n1(e.x + e.width - 22)}" y="${n1(e.y + 22.5)}" font-size="10.5"${bold} fill="${person.ink}" text-anchor="middle">${escape(shown.person)}</text>`);
    }
    if (shown.status) {
      const { label, bg, fg, border } = shown.status;
      out.push(`<rect x="${n1(e.x + 42)}" y="${n1(e.y + e.height - 33)}" width="${n1(Math.min(e.width - 54, 16 + label.length * 7.5))}" height="20"${corner} fill="${bg}"${border ? ` stroke="${border}"` : ''}/>`);
      out.push(`<text x="${n1(e.x + 50)}" y="${n1(e.y + e.height - 19)}" font-size="12"${bold} fill="${fg}">${escape(label)}</text>`);
    }
    // A ticked card keeps its tick as the screen's check box draws it (`render/Card.svelte`): the
    // box filled in the accent at `r.sm`, the tick a stroke of `bw.ring` (`options.tick`). The
    // empty box is a control and stays out of the picture.
    if (shown.completed && shown.tick !== false) {
      const fill = colours.accent ?? colours.line;
      out.push(`<rect x="${n1(e.x + 12)}" y="${n1(e.y + e.height - 33)}" width="20" height="20"${options.tick ? ` rx="${n1(options.tick.radius)}"` : ''} fill="${fill}" stroke="${fill}"/>`);
      out.push(`<path d="M${n1(e.x + 17)} ${n1(e.y + e.height - 23)}l3.5 3.5 7-7" fill="none" stroke="${colours.inverse ?? colours.paper}"${options.tick ? ` stroke-width="${n1(options.tick.stroke)}"` : ''} stroke-linecap="round" stroke-linejoin="round"/>`);
    }
    return out.join('');
  };
  /** A glyph whose middle stands at `side / 3` above the baseline `y`, as the screen's `CoverMark` places it. */
  const glyphAt = (glyph: Glyph, x: number, y: number) =>
    `<svg x="${n1(x)}" y="${n1(y - glyph.side / 3 - glyph.side / 2)}" width="${n1(glyph.side)}" height="${n1(glyph.side)}" viewBox="0 0 24 24" fill="none" stroke="${colours.line}" stroke-width="${n1(glyph.stroke)}" stroke-linecap="round" stroke-linejoin="round">${glyph.inner}</svg>`;
  /** The cover's mark at a board point, with the word after it where `isWorded`. */
  const coverMark = (word: string, x: number, y: number, isWorded: boolean) => {
    const glyph = options.coverGlyph;
    if (glyph) parts.push(glyphAt(glyph, x, y));
    if (isWorded) parts.push(`<text x="${n1(glyph ? x + glyph.side + glyph.air : x)}" y="${n1(y)}" font-size="10.5" fill="${colours.line}">${escape(word)}</text>`);
  };
  const ownWords = (e: Element, ink: string) => {
    if (!e.text) return;
    const laid = layout(e);
    const [left, top] = [wordsBox(e).left, wordsTop(e, laid)];
    if (options.covered?.(e) === undefined) {
      parts.push(laidOut(laid, left, top, ink, colours.surface, colours.link ?? ink, options.weights));
      return;
    }
    // Covered: each line a bar at its place and width (§4.7), never a character of the words.
    for (const line of laid.lines) {
      if (line.width > 0) parts.push(`<rect x="${n1(left + line.x)}" y="${n1(top + line.baseline - 0.75 * laid.size)}" width="${n1(line.width)}" height="${n1(0.5 * laid.size)}" fill="${ink}" fill-opacity="0.35"/>`);
    }
  };
  // The screen's order (§3.3): frames under what they hold, the rest as they lie.
  for (const e of drawingOrder(elements)) {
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
      case 'FRAME': {
        // As the screen draws it: its field, its edge in its colour (`specification.md` §2.3), its
        // name above in the secondary tone after the frame's glyph.
        parts.push(`<path d="${outlinePath(e)}" fill="${colours.canvas ?? 'none'}"${colours.canvas ? ` fill-opacity="${FRAME_FILL_OPACITY}"` : ''} stroke="${(e.color_token && colours.labelInk?.(e.color_token)) || colours.edge || colours.line}"${lineOf(e)}/>`);
        if (!e.text) break;
        const glyph = options.glyphs?.frame;
        if (glyph) parts.push(glyphAt(glyph, e.x, e.y - 8));
        parts.push(`<text x="${n1(glyph ? e.x + glyph.side + glyph.air : e.x)}" y="${n1(e.y - 8)}" font-size="14"${options.weights ? ` font-weight="${escape(options.weights.bold)}"` : ' font-weight="600"'} fill="${colours.line}" xml:space="preserve">${escape(e.text)}</text>`);
        break;
      }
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
      case 'TEXT': {
        ownWords(e, (e.color_token && colours.labelInk?.(e.color_token)) || colours.ink);
        const cover = options.covered?.(e);
        if (cover !== undefined) coverMark(cover, e.x, e.y + 12, false);
        break;
      }
      case 'CARD': {
        const shown = e.target ? options.card?.(e.target.id) : undefined;
        parts.push(`<path d="${outlinePath(e)}" fill="${colours.surface}" stroke="${colours.border ?? colours.line}"/>`);
        if (!shown) {
          parts.push(words(lines(options.unavailable, e.width - 24, 14)[0] ?? '', e.x + 12, e.y + 8, e.width - 24, 14, colours.ink));
          break;
        }
        parts.push(cardOf(e, shown));
        break;
      }
      case 'STROKE': {
        const pen = e.pen ?? 'PEN';
        // The label's ink, as the screen draws a pen and a marker (L-2).
        const ink = (e.color_token && colours.labelInk?.(e.color_token)) || colours.ink;
        const opacity = pen === 'HIGHLIGHTER' && options.markerOpacity ? ` stroke-opacity="${options.markerOpacity}"` : '';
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
          if (shown.plate) parts.push(`<rect x="${e.x}" y="${e.y}" width="${e.width}" height="${e.height}" rx="${n1(shown.plate.radius)}" fill="${escape(shown.plate.fill)}"/>`);
          parts.push(`<image href="${escape(shown.href)}" data-hubtask-id="${escape(e.id)}" x="${e.x}" y="${e.y}" width="${e.width}" height="${e.height}" preserveAspectRatio="xMidYMid meet"/>`);
        } else {
          parts.push(`<path d="${outlinePath(e)}" fill="${colours.surface}" stroke="${colours.line}" stroke-dasharray="4 4"/>`);
          parts.push(words(shown?.name ?? options.unavailable, e.x + 12, e.y + 8, e.width - 24, 12, colours.line));
        }
        if (e.text) parts.push(words(e.text, e.x, e.y + e.height + 4, e.width, 12, colours.ink));
        break;
      }
      case 'FILE': {
        // As the screen draws a file's card (`render/File.svelte`): the first page above, the
        // kind's mark, the name and its line below.
        const shown = e.media_id ? options.media?.(e.media_id) : undefined;
        const foot = Math.min(e.height * 0.4, 64);
        parts.push(`<path d="${outlinePath(e)}" fill="${colours.surface}" stroke="${colours.border ?? colours.line}"/>`);
        parts.push(`<rect x="${e.x + 1}" y="${e.y + 1}" width="${Math.max(e.width - 2, 0)}" height="${n1(Math.max(e.height - foot - 1, 0))}" fill="${colours.recess ?? colours.surface}"/>`);
        // No `data-hubtask-id`: that names an IMAGE whose bytes an import takes (`specification.md` §2.9).
        if (shown?.page) parts.push(`<image href="${escape(shown.page)}" x="${n1(e.x + e.width * 0.3)}" y="${e.y + 12}" width="${n1(e.width * 0.4)}" height="${n1(Math.max(e.height - foot - 18, 0))}" preserveAspectRatio="xMidYMin meet"/>`);
        if (shown?.mark) {
          parts.push(`<rect x="${e.x + 10}" y="${e.y + 10}" width="${shown.mark.length * 8 + 12}" height="18" rx="3" fill="${colours.emphasis ?? colours.ink}"/>`);
          parts.push(`<text x="${e.x + 16}" y="${e.y + 23}" font-size="11" font-weight="700" fill="${colours.inverse ?? colours.paper}">${escape(shown.mark)}</text>`);
        }
        parts.push(`<text x="${e.x + 12}" y="${n1(e.y + e.height - foot + 24)}" font-size="14" fill="${colours.ink}">${escape(lines(shown?.name ?? options.unavailable, e.width - 48, 14)[0] ?? '')}</text>`);
        const line = e.text ? (lines(e.text, e.width - 48, 11)[0] ?? '') : (shown?.line ?? '');
        if (line) parts.push(`<text x="${e.x + 12}" y="${n1(e.y + e.height - foot + 46)}" font-size="11" fill="${colours.line}">${escape(line)}</text>`);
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
        const cover = options.covered?.(e);
        if (cover !== undefined) coverMark(cover, wordsBox(e).left, wordsBox(e).top + 12, false);
        break;
      }
      default: {
        parts.push(`<path d="${outlinePath(e)}" fill="${fill}" stroke="none"/>`);
        ownWords(e, colours.ink);
        // Who put a note there, at its foot as the screen draws it (L-2); a covered note says so there instead.
        const cover = e.kind === 'STICKY' ? options.covered?.(e) : undefined;
        if (cover !== undefined) coverMark(cover, e.x + 12, e.y + e.height - 12, true);
        const by = e.kind === 'STICKY' && cover === undefined ? options.maker?.(e) : undefined;
        if (by) parts.push(`<text x="${e.x + 12}" y="${e.y + e.height - 12}" font-size="10.5" fill="${colours.line}">${escape(by)}</text>`);
      }
    }
  }
  const markers = [...heads].map(([id, { head, ink }]) => {
    const drawn = HEAD_SHAPES[head];
    const medium = options.widths.MEDIUM;
    const paint = drawn.isOpen ? `fill="none" stroke="${ink}" stroke-width="${n1(head === 'BAR' ? 2 * medium : medium)}" stroke-linecap="round"` : `fill="${ink}"`;
    return `<marker id="${id}" viewBox="${HEAD_VIEW.box}" refX="0" refY="0" markerWidth="${n1(HEAD_VIEW.size / medium)}" markerHeight="${n1(HEAD_VIEW.size / medium)}" markerUnits="strokeWidth" orient="auto-start-reverse"><path d="${drawn.d}" ${paint}/></marker>`;
  }).join('');
  const scale = options.scale ?? 1;
  // The board carried first (`specification.md` §2.9), in a namespace that names no address.
  const carried = options.board ? `<metadata><hubtask-board xmlns="urn:hubtask:whiteboard" version="2">${options.board}</hubtask-board></metadata>` : '';
  return (
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${left} ${top} ${width} ${height}" width="${Math.ceil(width * scale)}" height="${Math.ceil(height * scale)}" font-family="${escape(options.fontFamily ?? 'sans-serif')}">` +
    `${carried}<title>${escape(options.title)}</title><defs>${options.fonts ? `<style>${options.fonts}</style>` : ''}${markers}</defs>` +
    `${options.isPaperless ? '' : `<rect x="${left}" y="${top}" width="${width}" height="${height}" fill="${colours.paper}"/>`}${parts.join('')}</svg>`
  );
}
