// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What a renderer reads besides its object (`specification-client.md` §2.4). A renderer draws
 * from its object and this; it changes nothing itself, and its few presses (open a card's entry,
 * tick it, open a file) are handed back through it.
 */

import type { MediaObject, ReferenceTarget } from '@hubtask/sync-engine';
import { textSizeOf, type Box, type Cell, type Element, type TableLayout, type TextLayout } from '@hubtask/whiteboard';

import type { FirstPage } from '../../../files/firstPage.ts';
import type { Plates } from '../../media/plate.ts';

export interface RenderContext {
  readonly byId: ReadonlyMap<string, Element>;
  /** Added to every marker id the drawing defines, so two drawings on one page never share one; none on the board. */
  readonly markerScope?: string;
  readonly chosen: ReadonlySet<string>;
  /** The object whose words stand in the editing field: it draws none of its own. */
  readonly editing: string | undefined;
  readonly isWritable: boolean;
  /** The strokes the eraser holds, drawn faint until its press ends. Absent, none. */
  readonly erasing?: ReadonlySet<string>;
  /** False in a drawing nobody works in (a page's embed): nothing in it opens or ticks. Absent, true. */
  readonly isInteractive?: boolean;
  /** A note's or a coloured shape's fill, and a stroke's ink, as custom properties. */
  fillOf(e: Element): string;
  inkOf(e: Element): string;
  /** A label token's ink as a custom property; undefined for none, which draws the kind's own. */
  tokenInk(token: string | null | undefined): string | undefined;
  /** The first name of a note's maker, and its account. */
  makerName(e: Element): string;
  makerOf(id: string): string | undefined;
  /** Private mode covers the object's words for this person (§10.2): drawn as bars with its mark. Absent, nothing is covered. */
  covered?(e: Element): boolean;
  /** Private mode covers the object's words for the others, and this person made it (D-25): its foot says so. */
  coveredForOthers?(e: Element): boolean;
  wordsOf(e: Element): string;
  /** An object's words laid out in its box (`specification-client.md` §4.2), kept per object; far out, estimated (§4.7). */
  layout(e: Element, detail: 'words' | 'bars'): TextLayout;
  /** A table's grid laid out (§7.2), kept per table; far out, estimated (§4.7). */
  tableLayout(e: Element, detail: 'words' | 'bars'): TableLayout;
  /** The board's area in view, with a margin: a table draws the cells within it. Absent where everything is drawn (the export, a thumbnail). */
  seen?(): Box;
  /** The chosen cells of a table, from one corner to the other; the cell in the field where its words are edited. */
  cells(id: string): { from: Cell; to: Cell; focus: Cell } | undefined;
  readonly editingCell: Cell | undefined;
  /** How words of a size on an object whose shorter side is `side` are drawn at the zoom (§4.7). */
  detail(size: number, side: number): 'words' | 'bars' | 'none';
  card(e: Element): ReferenceTarget | undefined;
  /** Rises when the fonts arrive: what a drawing measures itself is measured again then (§4.2). Absent, it never rises. */
  fontEpoch?(): number;
  personName(account: string): string;
  /** Where a picture loads from now; one in the view (`isInView`, default true) before one beside it. */
  cover(mediaId: string | undefined, isInView?: boolean): string | undefined;
  /** A picture drawn from `cover` loaded, failed to, or left the stage. */
  coverLoaded(mediaId: string | undefined, outcome: 'loaded' | 'failed' | 'left'): void;
  /** Whether a picture stands on a plate in each light (D-76); absent or undefined, on none. */
  plate?(mediaId: string | undefined): Plates | undefined;
  /** Whether a picture cannot be shown: its place says so instead of waiting without end. */
  coverBroken(mediaId: string | undefined): boolean;
  /** Whether an object meets the view itself, not its margin. Absent where everything is drawn. */
  inView?(e: Element): boolean;
  record(mediaId: string | undefined): MediaObject | undefined;
  fileName(mediaId: string | undefined): string | undefined;
  firstPage(recordId: string): FirstPage | undefined;
  /** A file card's second line: its pages where known, and its size. */
  fileLine(mediaId: string | undefined): string;
  /** The board's zoom: screen pixels per board unit. Absent, 1. */
  zoom?(): number;
  /** Opens what a card names: its entry, its page or its board. */
  openCard(e: Element): void;
  tick(e: Element): void;
  openFile(mediaId: string | undefined): void;
}

/**
 * A table's grid as it is drawn now: measured where its words are drawn, estimated far out (§4.7).
 * The renderer draws by it and the board hits a cell by it, so a press lands in the cell drawn there.
 */
export function drawnTable(ctx: Pick<RenderContext, 'detail' | 'tableLayout'>, e: Element): TableLayout {
  return ctx.tableLayout(e, ctx.detail(textSizeOf(e), Math.min(e.width, e.height)) === 'words' ? 'words' : 'bars');
}
