// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The one measurer of the board's words (`specification-client.md` §4.2): the screen, the editing
 * field's seed, the read-only view and the export lay out their lines with it, so the lines are
 * the same everywhere. It measures on one detached canvas at a reference size and scales, and keeps
 * each word's width; when the fonts finish loading its answers change, so it forgets them and its
 * epoch rises.
 */

import { layoutOf, type ChipName, type Element, type FontKey, type Measurer, type TextLayout } from '@hubtask/whiteboard';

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

/** The board's measurer, one for the page. */
export const measurer = new CanvasMeasurer();

if (typeof document !== 'undefined' && 'fonts' in document) {
  document.fonts.addEventListener('loadingdone', () => measurer.forget());
}

/**
 * Each object's layout, kept until its words, size, alignment, width or the measurer's answers
 * change (§4.2): a moved object keeps its layout.
 */
export class Layouts {
  readonly #kept = new Map<string, { key: string; layout: TextLayout }>();

  layout(e: Element, chipName?: ChipName, names = 0): TextLayout {
    const key = `${e.text ?? ''}\u0000${e.text_size ?? ''}\u0000${e.text_align ?? ''}\u0000${e.kind}\u0000${e.shape ?? ''}\u0000${e.width}\u0000${e.height}\u0000${measurer.epoch}\u0000${names}`;
    const kept = this.#kept.get(e.id);
    if (kept?.key === key) return kept.layout;
    const layout = layoutOf(e, measurer, chipName);
    this.#kept.set(e.id, { key, layout });
    return layout;
  }
}
