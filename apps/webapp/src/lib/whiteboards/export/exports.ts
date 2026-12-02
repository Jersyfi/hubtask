// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A board saved as a file (UC-CNV-03): SVG, PNG, PDF and the native file, of the whole board, the
 * chosen frame or the selection.
 */

import { tokenLength } from '@hubtask/design-system/components';
import { cellLayout, layoutOf, pdfOfPages, toSvg, withinFrame, type Element } from '@hubtask/whiteboard';

import { media } from '../../data/media.svelte.ts';
import { boardFileName, pictureColours, whiteboards } from '../../data/whiteboards.svelte.ts';
import { toast } from '../../frame/toasts.svelte.ts';
import { messages, t } from '../../i18n/i18n.svelte.ts';
import { platform } from '../../platform/index.ts';
import { renderProblem } from '../../problem.ts';
import { faceWeights, measurer } from '../stage/measure.ts';
import type { BoardStore } from '../store/BoardStore.svelte.ts';

export type Which = 'board' | 'frame' | 'selection';

/** What an export takes: the chosen frame, the selection of several, or the board. */
export function whichOf(store: BoardStore): Which {
  return store.chosen?.kind === 'FRAME' ? 'frame' : store.selected.length > 1 ? 'selection' : 'board';
}

function picture(store: BoardStore, part: Which): readonly Element[] {
  const { chosen, elements, selected } = store;
  if (part === 'frame' && chosen?.kind === 'FRAME') return withinFrame(elements, chosen);
  if (part === 'selection' && selected.length > 0) {
    const ids = new Set(selected);
    return elements.filter((e) => ids.has(e.id) || (e.kind === 'CONNECTOR' && ids.has(e.from ?? '') && ids.has(e.to ?? '')));
  }
  return elements;
}

/**
 * The pictures of an export as their own bytes (`data:`), so the file stands on its own and the
 * canvas a PNG or PDF is drawn on is not tainted. A picture the browser may not read back - a
 * storage of another origin that does not allow it - is left out and drawn as its place and name.
 */
async function inlined(part: readonly Element[]): Promise<Map<string, string>> {
  const out = new Map<string, string>();
  const ids = [...new Set(part.flatMap((e) => (e.kind === 'IMAGE' && e.media_id ? [e.media_id] : [])))];
  await Promise.all(ids.map(async (id) => {
    try {
      const url = await media.downloadUrl(id, Date.now());
      if (!url) return;
      const image = new Image();
      image.crossOrigin = 'anonymous';
      await new Promise<void>((resolve, reject) => {
        image.onload = () => resolve();
        image.onerror = () => reject(new Error('picture'));
        image.src = url;
      });
      const canvas = document.createElement('canvas');
      canvas.width = image.naturalWidth;
      canvas.height = image.naturalHeight;
      canvas.getContext('2d')?.drawImage(image, 0, 0);
      out.set(id, canvas.toDataURL('image/png'));
    } catch {
      // Unreadable here: the export draws its place and name.
    }
  }));
  return out;
}

async function svgOf(store: BoardStore, part: Which): Promise<string> {
  const shown = picture(store, part);
  const pictures = await inlined(shown);
  const weights = faceWeights();
  return toSvg(shown, {
    title: store.board.title, colours: pictureColours(), ...(weights ? { weights } : {}), unavailable: t('app.whiteboards.card_unavailable'), unknown: t('app.whiteboards.kind_unknown'),
    media: (id) => ({ href: pictures.get(id), name: media.fileNameOf(id) }),
    // The screen's lines (`specification-client.md` §4.6): laid out by the measurer the board draws with.
    layout: (e) => layoutOf(e, measurer, (ref) => store.chipName(ref)),
    cellLayout: (e, text, width, isHead) => cellLayout(e, text, width, isHead, measurer),
    fontFamily: getComputedStyle(document.documentElement).getPropertyValue('--font-ui').trim() || 'sans-serif',
    // The lines' widths the board draws (`layout.line.*`), read from the page's tokens.
    widths: { THIN: tokenLength('--layout-line-thin'), MEDIUM: tokenLength('--layout-line-medium'), THICK: tokenLength('--layout-line-thick') },
    card: (id) => {
      const target = store.cards.get(id.toLowerCase());
      return target?.available ? { title: target.title ?? '', key: target.key ?? null, completed: target.completed ?? false } : undefined;
    },
  });
}

export async function saveSvg(store: BoardStore, part: Which): Promise<void> {
  platform.saveFile(new Blob([await svgOf(store, part)], { type: 'image/svg+xml' }), boardFileName(store.board.title, 'svg'));
}

/** The picture drawn on a canvas at twice its size, for PNG and PDF. */
async function rendered(store: BoardStore, part: Which): Promise<{ canvas: HTMLCanvasElement; width: number; height: number }> {
  const url = URL.createObjectURL(new Blob([await svgOf(store, part)], { type: 'image/svg+xml' }));
  try {
    const image = new Image();
    await new Promise<void>((resolve, reject) => {
      image.onload = () => resolve();
      image.onerror = () => reject(new Error('picture'));
      image.src = url;
    });
    const canvas = document.createElement('canvas');
    const scale = 2;
    canvas.width = image.width * scale;
    canvas.height = image.height * scale;
    const context = canvas.getContext('2d');
    context?.scale(scale, scale);
    context?.drawImage(image, 0, 0);
    return { canvas, width: image.width, height: image.height };
  } finally {
    URL.revokeObjectURL(url);
  }
}

export async function savePng(store: BoardStore, part: Which): Promise<void> {
  try {
    const { canvas } = await rendered(store, part);
    const png = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/png'));
    if (png) platform.saveFile(png, boardFileName(store.board.title, 'png'));
  } catch {
    toast.show({ text: t('app.whiteboards.export_failed'), tone: 'danger' });
  }
}

export async function savePdf(store: BoardStore, part: Which): Promise<void> {
  try {
    const { canvas, width, height } = await rendered(store, part);
    const jpeg = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.92));
    if (!jpeg) throw new Error('picture');
    const bytes = pdfOfPages([{ jpeg: new Uint8Array(await jpeg.arrayBuffer()), width: canvas.width, height: canvas.height, page: { width, height } }], store.board.title);
    platform.saveFile(new Blob([bytes as BlobPart], { type: 'application/pdf' }), boardFileName(store.board.title, 'pdf'));
  } catch {
    toast.show({ text: t('app.whiteboards.export_failed'), tone: 'danger' });
  }
}

export async function saveNative(store: BoardStore): Promise<void> {
  try {
    const chosen = store.chosen;
    const native = await whiteboards.exportNative(store.board.id, chosen?.kind === 'FRAME' ? chosen.id : undefined);
    platform.saveFile(new Blob([JSON.stringify(native, null, 2)], { type: 'application/json' }), boardFileName(store.board.title, 'json'));
  } catch (error) {
    toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
  }
}
