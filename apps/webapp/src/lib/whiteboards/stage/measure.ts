// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The one measurer of the board's words (`specification-client.md` §4.2): the screen, the editing
 * field's seed, the read-only view and the export lay out their lines with it, so the lines are
 * the same everywhere. It measures on one detached canvas at a reference size and scales, and keeps
 * each word's width; when the fonts finish loading its answers change, so it forgets them and its
 * epoch rises.
 */

import { cellLayout, layoutOf, tableLayout, textAlignOf, textSizeOf, wordsBox, type ChipName, type Element, type FontKey, type Measurer, type TableLayout, type TextLayout } from '@hubtask/whiteboard';

/** The size every word is measured at; any other is that width scaled. */
const REFERENCE = 100;
/** Past this many words the cache starts again, so a long session's words do not pile up. */
const KEPT = 20_000;

class CanvasMeasurer implements Measurer {
  epoch = 0;
  #context: CanvasRenderingContext2D | null | undefined;
  #fonts: Record<string, string> = {};
  readonly #widths = new Map<string, number>();

  width(text: string, font: FontKey): number {
    if (text === '') return 0;
    const face = `${font.bold ? 'b' : ''}${font.italic ? 'i' : ''}`;
    const key = `${face}\u0000${text}`;
    let width = this.#widths.get(key);
    if (width === undefined) {
      const context = this.#canvas();
      if (!context) return text.length * font.size * 0.5;
      context.font = this.#fontOf(face);
      width = context.measureText(text).width;
      if (this.#widths.size >= KEPT) this.#widths.clear();
      this.#widths.set(key, width);
    }
    return (width * font.size) / REFERENCE;
  }

  /** The fonts changed: every width is measured again, and every layout laid out again. */
  forget(): void {
    this.#widths.clear();
    this.#fonts = {};
    this.epoch += 1;
  }

  #canvas(): CanvasRenderingContext2D | null {
    if (this.#context === undefined) this.#context = typeof document === 'undefined' ? null : document.createElement('canvas').getContext('2d');
    return this.#context;
  }

  /** The face's font string, from the design system's family and weights (rule 15). */
  #fontOf(face: string): string {
    const known = this.#fonts[face];
    if (known) return known;
    const style = getComputedStyle(document.documentElement);
    const family = style.getPropertyValue('--font-ui').trim() || 'sans-serif';
    const weight = style.getPropertyValue(face.includes('b') ? '--fw-semibold' : '--fw-text').trim();
    const made = `${face.includes('i') ? 'italic ' : ''}${weight} ${REFERENCE}px ${family}`;
    this.#fonts[face] = made;
    return made;
  }
}

/** The weights words are measured at, from the design system (rule 15): what an exported picture writes. */
export function faceWeights(): { text: string; bold: string } | undefined {
  if (typeof document === 'undefined') return undefined;
  const style = getComputedStyle(document.documentElement);
  const text = style.getPropertyValue('--fw-text').trim();
  const bold = style.getPropertyValue('--fw-semibold').trim();
  return text && bold ? { text, bold } : undefined;
}

/** The board's measurer, one for the page. */
export const measurer = new CanvasMeasurer();

if (typeof document !== 'undefined' && 'fonts' in document) {
  document.fonts.addEventListener('loadingdone', () => measurer.forget());
}

/**
 * Far out the words are bars (§4.7), under 6 screen pixels: their lines are laid out by an estimate,
 * half a size a character, so nothing is measured for what is not drawn as words, and a font that
 * arrives lays none of them out again.
 */
const ESTIMATE = 0.5;
const estimate: Measurer = { epoch: 0, width: (text, font) => [...text].length * font.size * ESTIMATE };

/** A table's layout and its cells' layouts by their words, width and head, for the next change to reuse. */
interface KeptTable { e: Element; key: string; layout: TableLayout; cells: Map<string, TextLayout> }

/**
 * Each object's layout, kept until its words, size, alignment, inner width or the measurer's
 * answers change (§4.2): a moved object keeps its layout.
 */
export class Layouts {
  readonly #kept = new Map<string, { key: string; layout: TextLayout }>();
  readonly #far = new Map<string, { key: string; layout: TextLayout }>();
  readonly #tables = new Map<string, KeptTable>();
  readonly #farTables = new Map<string, KeptTable>();

  /** Forgets the layouts of objects no longer on the board. */
  prune(has: (id: string) => boolean): void {
    for (const kept of [this.#kept, this.#far, this.#tables, this.#farTables]) for (const id of kept.keys()) if (!has(id)) kept.delete(id);
  }

  /**
   * A table's layout (§7.2): each cell laid out in its column, measured for words, estimated for
   * bars; kept while the object is the same and the measurer's answers stand. A change reads it
   * anew, laying out again only the cells whose words, column width or head changed: a word typed
   * into one cell of 2,000, or one column dragged, lays out that cell or that column.
   */
  table(e: Element, detail: 'words' | 'bars'): TableLayout {
    const isFar = detail === 'bars';
    const tables = isFar ? this.#farTables : this.#tables;
    const key = `${textSizeOf(e)}\u0000${textAlignOf(e)}\u0000${isFar ? '' : measurer.epoch}`;
    const kept = tables.get(e.id);
    if (kept?.e === e && kept.key === key) return kept.layout;
    const using = isFar ? estimate : measurer;
    const before = kept?.key === key ? kept.cells : undefined;
    const cells = new Map<string, TextLayout>();
    const layout = tableLayout(e, (text, width, isHead) => {
      const at = `${isHead ? 'h' : 'b'}${width}\u0000${text}`;
      const cell = cells.get(at) ?? before?.get(at) ?? cellLayout(e, text, width, isHead, using);
      cells.set(at, cell);
      return cell;
    });
    tables.set(e.id, { e, key, layout, cells });
    return layout;
  }

  /** The layout an object's words are drawn by: measured for words, estimated for bars. */
  layout(e: Element, detail: 'words' | 'bars', chipName?: ChipName, names = 0): TextLayout {
    const isFar = detail === 'bars';
    const box = wordsBox(e);
    const key = `${e.text ?? ''}\u0000${textSizeOf(e)}\u0000${textAlignOf(e)}\u0000${box.width}\u0000${box.padding}\u0000${isFar ? '' : measurer.epoch}\u0000${names}`;
    const kept = (isFar ? this.#far : this.#kept).get(e.id);
    if (kept?.key === key) return kept.layout;
    const layout = layoutOf(e, isFar ? estimate : measurer, chipName);
    (isFar ? this.#far : this.#kept).set(e.id, { key, layout });
    return layout;
  }
}
