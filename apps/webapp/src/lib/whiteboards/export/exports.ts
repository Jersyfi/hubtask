// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A board saved as a file (UC-CNV-03, `specification-client.md` §9.2-§9.6): PNG, SVG and PDF
 * pictures with their pictures inside, a PDF of a page per frame, the native package with its
 * files, the notes as values, and a picture on the clipboard - of the whole board, the chosen
 * frame, the selection or every frame, at a scale and on a background kept on the device.
 */

import { opacityValues, values } from '@hubtask/design-system';
import { lozengeLook, tokenLength } from '@hubtask/design-system/components';
import { ICONS } from '@hubtask/design-system/icons';
import {
  PICTURE_MARGIN, ZIP_LIMIT, ZipTooLargeError, bounds, carriedBoard, cellLayout, layoutOf, notesCsv, notesOf, packageEntries, pdfOfPages, runsOf, toSvg, withinFrame, zipStore, type Element, type PackedFile, type PdfPage,
} from '@hubtask/whiteboard';

import { accounts } from '../../data/accounts.svelte.ts';
import { manifest } from '../../data/capabilities.svelte.ts';
import { initialsOf } from '../../data/grants.ts';
import { live } from '../../data/live.svelte.ts';
import { media } from '../../data/media.svelte.ts';
import { BOARD_COLOURS, boardFileName, pictureColours, whiteboards } from '../../data/whiteboards.svelte.ts';
import { markOf } from '../../files/viewing.ts';
import { toast } from '../../frame/toasts.svelte.ts';
import { formatFileSize } from '../../i18n/bytes.ts';
import { messages, t } from '../../i18n/i18n.svelte.ts';
import { formatCount } from '../../i18n/number.ts';
import { platform } from '../../platform/index.ts';
import { renderProblem } from '../../problem.ts';
import { cardStatus, titleLines } from '../cards.ts';
import { faceWeights, measurer } from '../stage/measure.ts';
import { lineWidths } from '../stage/render/lines.ts';
import type { BoardStore } from '../store/BoardStore.svelte.ts';
import { leftOut } from '../store/cover.ts';
import { packageLimitsOf, packageRefusal, type PackageRefusal } from './bound.ts';
import { namedWhileOnline } from './names.ts';
import { needsPlate, plateBases } from '../media/plate.ts';
import { plates } from '../media/plates.svelte.ts';
import { pictureBytes, type Pictures } from './pictures.ts';
import { isDrawable, smallerScale, type Size } from './size.ts';

export type What = 'board' | 'frame' | 'selection' | 'frames';
export type Format = 'png' | 'svg' | 'pdf' | 'package' | 'csv';
export type Background = 'light' | 'dark' | 'none';
export type Scale = 1 | 2 | 4;

export interface Choice { what: What; format: Format; scale: Scale; background: Background }

/** What an export said it could not carry, or why it saved nothing, for the pane to keep in view (W-8). */
export interface Left { title: string; text: string; isRefused?: boolean }

const KEPT = 'hubtask.board.export';
const FORMATS: readonly Format[] = ['png', 'svg', 'pdf', 'package', 'csv'];

/** The choices this device made last time; what is exported follows what is chosen now. */
export function keptChoice(): Omit<Choice, 'what'> {
  const fallback: Omit<Choice, 'what'> = { format: 'pdf', scale: 2, background: 'light' };
  try {
    const kept = JSON.parse(localStorage.getItem(KEPT) ?? '{}') as Partial<Choice>;
    return {
      ...fallback,
      ...(FORMATS.includes(kept.format as Format) ? { format: kept.format as Format } : {}),
      ...([1, 2, 4].includes(kept.scale as number) ? { scale: kept.scale as Scale } : {}),
      ...(['light', 'dark', 'none'].includes(kept.background as string) ? { background: kept.background as Background } : {}),
    };
  } catch {
    return fallback;
  }
}

function keepChoice(choice: Choice): void {
  try {
    localStorage.setItem(KEPT, JSON.stringify({ format: choice.format, scale: choice.scale, background: choice.background }));
  } catch {
    // A device that keeps nothing asks again next time.
  }
}

/** What an export takes when the pane opens: the chosen frame, the selection of several, or the board. */
export function whatOf(store: BoardStore): What {
  return store.chosen?.kind === 'FRAME' ? 'frame' : store.selected.length > 1 ? 'selection' : 'board';
}

/** Why a part cannot be exported now, by part; none where it can. */
export function unavailable(store: BoardStore): Record<What, string | undefined> {
  return {
    board: undefined,
    frame: store.chosen?.kind === 'FRAME' ? undefined : t('app.whiteboards.export_what_frame_none'),
    selection: store.selected.length > 0 ? undefined : t('app.whiteboards.export_what_selection_none'),
    frames: store.frames.length > 0 ? undefined : t('app.whiteboards.export_what_frames_none'),
  };
}

/**
 * The formats that cannot be made now, each with its reason: while a version is looked at, those
 * the server builds from the live board - the package and the notes - since every other format
 * holds the version shown.
 */
export function formatsUnavailable(store: BoardStore): Partial<Record<Format, string>> {
  if (!store.looking) return {};
  const reason = t('app.whiteboards.export_looking_native');
  return { package: reason, csv: reason };
}

/** A part's objects with the connectors that join two of them. */
function joined(elements: readonly Element[], ids: ReadonlySet<string>): Element[] {
  return elements.filter((e) => ids.has(e.id) || (e.kind === 'CONNECTOR' && ids.has(e.from ?? '') && ids.has(e.to ?? '')));
}

/** The objects a part holds, in the board's order. */
export function partOf(store: BoardStore, what: What): Element[] {
  const { chosen, selected, elements } = store;
  if (what === 'frame' && chosen?.kind === 'FRAME') return withinFrame(elements, chosen);
  if (what === 'selection' && selected.length > 0) return joined(elements, new Set(selected));
  if (what === 'frames') return joined(elements, new Set(store.frames.flatMap((frame) => withinFrame(elements, frame).map((e) => e.id))));
  return [...elements];
}

/**
 * An icon as the screen draws it on the board: the frame's before a frame's name
 * (`render/Frame.svelte`) and on a board's card, a page's on its card (`render/Card.svelte`), the
 * cover's `eye-off` at a covered object (`render/CoverMark.svelte`).
 */
function glyph(name: 'frame' | 'eye-off' | 'book-open', side: '--fs-100' | '--fs-075') {
  const attribute = (value: unknown) => String(value).replaceAll('&', '&amp;').replaceAll('"', '&quot;');
  const inner = (ICONS[name] ?? []).map(([tag, attributes]) => `<${tag} ${Object.entries(attributes).map(([k, v]) => `${k}="${attribute(v)}"`).join(' ')}/>`).join('');
  return { inner, side: tokenLength(side), air: tokenLength('--sp-050'), stroke: tokenLength('--bw-ring') };
}

/**
 * The faces a picture of the parts carries; none where their module, loaded on first use, could not
 * be loaded - a page that went offline before its first export. The export then says so.
 */
async function facesOf(parts: readonly Element[]): Promise<string | undefined> {
  try {
    const { facesFor } = await import('./faces.ts');
    return facesFor({ isItalic: parts.some((e) => !!e.text && runsOf(e.text).some((p) => p.runs.some((run) => run.italic))) });
  } catch {
    return undefined;
  }
}

/**
 * Waits for the names a picture of the part draws - the people on its entry cards, the makers of
 * its notes - as it waits for its pictures' bytes: a picture once drawn draws no late name. Not
 * offline, where they cannot come (`names.ts`).
 */
function namesOf(store: BoardStore, part: readonly Element[]): Promise<void> {
  return namedWhileOnline(
    () => accounts.named(part.flatMap((e) => [store.cardOf(e)?.assignee_id, store.makers.get(e.id)])),
    { isOffline: () => live.state === 'offline', whenOffline: (then) => live.whenOffline(then) },
  );
}

/** An export reads no picture's pixels the page has read already (FC-13). */
const SAMPLED = { isSampled: (id: string) => plates.sampleOf(id) !== undefined };

/** The picture of a part, its pictures and its faces inside; with `carries`, the board it was drawn from in its metadata. */
function svgOf(store: BoardStore, part: readonly Element[], choice: Choice, pictures: Pictures, fonts: string | undefined, carries = false): string {
  const weights = faceWeights();
  const chip = (ref: Parameters<BoardStore['chipName']>[0]) => store.chipName(ref, t('app.whiteboards.card_unavailable_export'));
  const ids = new Set(part.map((e) => e.id));
  // The board a picture carries is the one it shows: a version looked at, else the live document.
  const drawn = store.looking ? store.elements : store.model.scene();
  const board = carries ? carriedBoard(store.title, new Date().toISOString(), leftOut(drawn.filter((e) => ids.has(e.id)), store.covered)) : undefined;
  const theme = choice.background === 'dark' ? 'dark' : 'light';
  const isPaperless = choice.background === 'none';
  // On Light or Dark the board's colour in that tone, a Default board's as before; None stays as it is (D-71, D-81).
  const colour = isPaperless ? 'DEFAULT' : store.backgroundColor;
  // The plate by the board's rule against the export's own paper; none on None (D-77, D-81).
  const plateOf = (id: string) => {
    const sample = plates.sampleOf(id) ?? pictures.samples.get(id);
    return !isPaperless && sample && needsPlate(sample, plateBases('export', colour)[theme])
      ? { plate: { fill: values[theme].board.picturePlate, radius: tokenLength('--r-sm') } }
      : {};
  };
  return toSvg(part, {
    title: store.title,
    colours: pictureColours(theme, colour),
    isPaperless,
    scale: choice.scale,
    ...(weights ? { weights } : {}),
    // A file is read by others: no "to you".
    unavailable: t('app.whiteboards.card_unavailable_export'),
    unknown: t('app.whiteboards.kind_unknown'),
    media: (id) => {
      const record = media.recordOf(id);
      return {
        href: pictures.hrefs.get(id), name: media.fileNameOf(id), page: pictures.pages.get(id),
        mark: record ? markOf(record) : undefined, line: store.fileLineOf(id), ...plateOf(id),
      };
    },
    // A covered note is drawn as on this person's screen: without its maker's name (§10.2).
    maker: (e) => (store.covered.has(e.id) ? '' : store.makerName(e)),
    glyphs: { frame: glyph('frame', '--fs-100'), page: glyph('book-open', '--fs-100'), board: glyph('frame', '--fs-100') },
    covered: (e) => (store.covered.has(e.id) ? t('app.whiteboards.covered') : undefined),
    coverGlyph: glyph('eye-off', '--fs-075'),
    // The screen's lines (`specification-client.md` §4.6): laid out by the measurer the board draws with.
    layout: (e) => layoutOf(e, measurer, chip),
    cellLayout: (e, text, width, isHead) => cellLayout(e, text, width, isHead, measurer),
    fontFamily: getComputedStyle(document.documentElement).getPropertyValue('--font-ui').trim() || 'sans-serif',
    ...(fonts ? { fonts } : {}),
    // The lines' widths the board draws (`layout.line.*`), read from the page's tokens.
    widths: lineWidths(),
    // A ticked card's box and tick as the board's check box draws them (`render/Card.svelte`).
    tick: { radius: tokenLength('--r-sm'), stroke: tokenLength('--bw-ring') },
    // A card's tile's and status's corner as the board draws them (`render/Card.svelte`).
    corner: tokenLength('--r-xs'),
    // The marker's see-through as the board draws it (`opacity.marker`).
    markerOpacity: opacityValues.marker,
    // A card's title in the lines the board breaks it into, measured as the board measures (`render/Card.svelte`).
    titleLines: (title, width, most, isBold) => titleLines(title, width, most, isBold ? { size: 14, bold: true } : { size: 14 }, measurer),
    // A card as the screen draws it, at the moment of the picture: what it names, with its count, person and status.
    card: (id) => {
      const target = store.cards.get(id.toLowerCase());
      if (!target?.available) return undefined;
      const kind: 'ENTRY' | 'PAGE' | 'WHITEBOARD' = target.kind === 'PAGE' || target.kind === 'WHITEBOARD' ? target.kind : 'ENTRY';
      // The board draws the tick only for a person who may tick it; the words are struck through for everyone.
      const words = { title: target.title ?? '', key: target.key ?? null, completed: target.completed ?? false, tick: store.writable, kind };
      if (kind === 'PAGE') return { ...words, icon: target.icon ?? null };
      if (kind === 'WHITEBOARD') return { ...words, count: t('app.whiteboards.objects', { count: String(target.element_count ?? 0) }) };
      const status = cardStatus(target, t);
      // The board draws the category's tone, and a tone with no status colours as neutral.
      const tones = values[theme].status;
      const look = lozengeLook('category', status.state).tone;
      const tone = look in tones ? tones[look as keyof typeof tones] : tones.neutral;
      return {
        ...words,
        ...(target.assignee_id ? { person: initialsOf(accounts.nameOf(target.assignee_id) ?? '') } : {}),
        status: { label: status.label, bg: tone.surface, fg: tone.text, border: tone.border },
      };
    },
    ...(board ? { board } : {}),
  });
}

/** A picture drawn on a canvas at its size; a JPEG has no transparency, so `isOpaque` lays white under it. */
async function canvasOf(svg: string, isOpaque: boolean): Promise<HTMLCanvasElement> {
  const url = URL.createObjectURL(new Blob([svg], { type: 'image/svg+xml' }));
  try {
    const image = new Image();
    await new Promise<void>((resolve, reject) => {
      image.onload = () => resolve();
      image.onerror = () => reject(new Error('picture'));
      image.src = url;
    });
    const canvas = document.createElement('canvas');
    canvas.width = image.width;
    canvas.height = image.height;
    const context = canvas.getContext('2d');
    if (!context) throw new Error('picture');
    if (isOpaque) {
      context.fillStyle = pictureColours('light').paper;
      context.fillRect(0, 0, canvas.width, canvas.height);
    }
    context.drawImage(image, 0, 0);
    return canvas;
  } finally {
    URL.revokeObjectURL(url);
  }
}

const blobOf = (canvas: HTMLCanvasElement, type: string, quality?: number) =>
  new Promise<Blob>((resolve, reject) => canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error('picture'))), type, quality));

/** A part's picture in the board's units, its margin included, as `toSvg` crops it. */
const sizeOf = (part: readonly Element[]): Size => {
  const area = bounds(part) ?? { left: 0, top: 0, right: 1, bottom: 1 };
  return { width: area.right - area.left + 2 * PICTURE_MARGIN, height: area.bottom - area.top + 2 * PICTURE_MARGIN };
};

/** A picture larger than a canvas holds at the chosen scale (`size.ts`), with the smaller scale at which it fits. */
class PictureTooLargeError extends Error {
  readonly scale: number;
  readonly smaller: number | undefined;

  constructor(scale: number, smaller: number | undefined) {
    super('picture too large');
    this.scale = scale;
    this.smaller = smaller;
  }
}

/** Refuses, before anything is read or drawn, pictures no canvas holds at the scale. */
function drawable(parts: readonly (readonly Element[])[], scale: number): void {
  const sizes = parts.map(sizeOf);
  if (!isDrawable(sizes, scale)) throw new PictureTooLargeError(scale, smallerScale(sizes, scale));
}

/** Says a picture is too large, with what helps for the act and the part: a copy offers no SVG, a frame or a selection no frame. */
const tooLarge = ({ scale, smaller }: PictureTooLargeError, act: 'export' | 'copy', what: What) => smaller
  ? t('app.whiteboards.export_picture_too_large', { scale: String(scale), smaller: String(smaller), act })
  : t('app.whiteboards.export_picture_too_large_part', { scale: String(scale), act, part: what === 'frame' || what === 'selection' ? 'part' : 'whole' });

/** The part as a PNG at the chosen scale and background; answers whether its faces stayed out. */
async function pngOf(store: BoardStore, choice: Choice, pictures: Pictures): Promise<{ blob: Blob; isFaceless: boolean }> {
  const part = partOf(store, choice.what);
  const fonts = await facesOf(part);
  return { blob: await blobOf(await canvasOf(svgOf(store, part, choice, pictures, fonts), false), 'image/png'), isFaceless: !fonts };
}

/**
 * Says what an export could not carry - pictures or files it could not read, the board's faces it
 * could not load - for the pane, and in a toast where the pane was closed meanwhile; the open pane
 * says it in its body, which a toast would cover (§9.2). Nothing where it carried all.
 */
function said(store: BoardStore, pictures: Pictures, code: 'app.whiteboards.export_pictures_unread' | 'app.whiteboards.export_files_unread', isFaceless = false): Left | undefined {
  const lefts: Left[] = [];
  // A picture is drawn as its place and name; a file card stands without its first page.
  for (const [ids, kind] of [[pictures.unread, 'picture'], [pictures.pagesUnread, 'page']] as const) {
    if (ids.length === 0) continue;
    const names = ids.map((id) => media.fileNameOf(id) ?? t('app.whiteboards.card_unavailable'));
    const count = String(names.length);
    const storage = kind === 'picture' && pictures.isRefusedByStorage ? [t('app.whiteboards.export_pictures_storage')] : [];
    lefts.push({ title: t(code, { count, kind }), text: [t(`${code}_names`, { count, kind, names: names.join(', ') }), ...storage].join(' ') });
  }
  if (isFaceless) lefts.push({ title: t('app.whiteboards.export_faces_left'), text: t('app.whiteboards.export_faces_left_why') });
  const [first, ...rest] = lefts;
  if (!first) return undefined;
  const left = { title: first.title, text: [first.text, ...rest.map((each) => `${each.title} ${each.text}`)].join(' ') };
  if (store.pane !== 'export') toast.show({ text: `${left.title} ${left.text}`, tone: 'warning' });
  return left;
}

async function picturesOf(store: BoardStore, choice: Choice): Promise<{ blob: Blob; name: string; pictures: Pictures; isFaceless: boolean }> {
  const title = store.title;
  if (choice.format === 'pdf') {
    const parts = choice.what === 'frames' ? store.frames.map((frame) => withinFrame(store.elements, frame)) : [partOf(store, choice.what)];
    drawable(parts, choice.scale);
    const [pictures] = await Promise.all([pictureBytes(parts.flat(), SAMPLED), namesOf(store, parts.flat())]);
    const fonts = await facesOf(parts.flat());
    const pages: PdfPage[] = [];
    // One page per frame in the frames pane's order (§9.4), each at the chosen scale.
    for (const part of parts) {
      const svg = svgOf(store, part, choice, pictures, fonts);
      const canvas = await canvasOf(svg, true);
      pages.push({ jpeg: new Uint8Array(await (await blobOf(canvas, 'image/jpeg', 0.92)).arrayBuffer()), width: canvas.width, height: canvas.height, page: { width: canvas.width / choice.scale, height: canvas.height / choice.scale } });
    }
    const blob = new Blob([pdfOfPages(pages, title) as BlobPart], { type: 'application/pdf' });
    tellShown(store, parts.flat(), false);
    return { blob, name: boardFileName(title, 'pdf'), pictures, isFaceless: !fonts };
  }
  const part = partOf(store, choice.what);
  // An SVG is not drawn on a canvas: it knows no such bound.
  if (choice.format !== 'svg') drawable([part], choice.scale);
  const [pictures] = await Promise.all([pictureBytes(part, SAMPLED), namesOf(store, part)]);
  if (choice.format === 'svg') {
    const fonts = await facesOf(part);
    const blob = new Blob([svgOf(store, part, choice, pictures, fonts, true)], { type: 'image/svg+xml' });
    tellShown(store, part, true);
    return { blob, name: boardFileName(title, 'svg'), pictures, isFaceless: !fonts };
  }
  const png = await pngOf(store, choice, pictures);
  tellShown(store, part, false);
  return { ...png, name: boardFileName(title, 'png'), pictures };
}

/** The saved scene is what the server answers: a writer's drawing not yet saved is saved first (§9.5). */
class UnsavedError extends Error {
  /** The save's reason as the board's note says it; none where the server failed. */
  readonly reason: string;

  constructor(reason: string) {
    super('unsaved');
    this.reason = reason;
  }
}

/**
 * Saves as the board saves (`store.save()`), so a refusal leaves the board's save state and
 * reason as any failed save does; the export then says that reason.
 */
async function savedFirst(store: BoardStore): Promise<void> {
  if (!store.writable || !store.isLive) return;
  // Bounded by the engine's deadline on the save's request (rule 7).
  if (!(await store.save())) throw new UnsavedError(store.saveFailedReason);
}

/** The native document the server answers for a part: the chosen frame's, else the board's (`specification.md` §4.5). */
const nativeAsked = (store: BoardStore, what: What) =>
  whiteboards.exportNative(store.board.id, what === 'frame' && store.chosen?.kind === 'FRAME' ? store.chosen.id : undefined);

/** The objects of a part the server does not narrow (the selection, every frame); none where it does. */
const narrowed = (store: BoardStore, what: What) => (what === 'selection' || what === 'frames' ? new Set(partOf(store, what).map((e) => e.id)) : undefined);

/** The native document the server answers, narrowed to the part: every door reads the same facts (`specification.md` §4.5). */
async function nativeOf(store: BoardStore, what: What) {
  await savedFirst(store);
  const native = await nativeAsked(store, what);
  const ids = narrowed(store, what);
  tellLeftOut(store, ids ? native.elements.filter((e) => ids.has(e.id)) : native.elements);
  if (!ids) return { ...native, elements: leftOut(native.elements, store.covered) };
  const elements = leftOut(native.elements.filter((e) => ids.has(e.id)), store.covered);
  const named = new Set(elements.flatMap((e) => (e.media_id ? [e.media_id] : [])));
  return { ...native, elements, ...(native.files ? { files: native.files.filter((f) => named.has(f.media_id)) } : {}) };
}

/**
 * Says once that a picture draws another person's covered objects without their words (D-24); an
 * SVG's carried board leaves them out, which its own sentence says.
 */
function tellShown(store: BoardStore, elements: readonly Pick<Element, 'id'>[], carries: boolean): void {
  if (!elements.some((e) => store.covered.has(e.id))) return;
  toast.show({ text: t(carries ? 'app.whiteboards.covered_shown_export_svg' : 'app.whiteboards.covered_shown_export'), tone: 'info' });
}

/** Says once that another person's covered objects stay out of what leaves the board (§10.2). */
function tellLeftOut(store: BoardStore, elements: readonly Pick<Element, 'id'>[]): void {
  if (elements.some((e) => store.covered.has(e.id))) toast.show({ text: t('app.whiteboards.covered_left_out_export'), tone: 'info' });
}

/** A package the installation could not read back (`bound.ts`): nothing is saved. */
class PackageTooLargeError extends Error {
  readonly refusal: PackageRefusal;

  constructor(refusal: PackageRefusal) {
    super('package too large');
    this.refusal = refusal;
  }
}

/** Refuses a package past the installation's bounds. */
function bounded(entries: number, unpacked: number, packed?: number): void {
  const refusal = packageRefusal(packageLimitsOf(manifest.value?.limits as Record<string, unknown> | undefined), { entries, unpacked, ...(packed === undefined ? {} : { packed }) });
  if (refusal) throw new PackageTooLargeError(refusal);
}

/** Says why a package is not saved, the bound and what to do for the part, in the pane - and in a toast where the pane was closed meanwhile. */
function refusedPackage(store: BoardStore, { kind, limit, found }: PackageRefusal, what: What): Left {
  const { locale } = messages;
  const amount = (n: number) => (kind === 'entries' ? formatCount(n, locale) : formatFileSize(n, locale, t));
  const left = {
    title: t('app.whiteboards.export_package_refused'),
    text: t(`app.whiteboards.export_package_${kind}`, { limit: amount(limit), found: amount(found), part: what === 'frame' || what === 'selection' ? 'part' : 'whole' }),
    isRefused: true,
  };
  if (store.pane !== 'export') toast.show({ text: `${left.title} ${left.text}`, tone: 'danger' });
  return left;
}

const hex = (bytes: ArrayBuffer) => [...new Uint8Array(bytes)].map((b) => b.toString(16).padStart(2, '0')).join('');

/** The package (`specification.md` §2.9): the document with each file's path and hash, and the files' bytes under `files/`. */
async function packageOf(store: BoardStore, what: What): Promise<{ blob: Blob; pictures: Pictures }> {
  const native = await nativeOf(store, what);
  const listed = new TextEncoder().encode(JSON.stringify(native)).length;
  // Before any file is read, by the records' sizes: one entry for the board, one per file.
  bounded(1 + (native.files ?? []).length, listed + (native.files ?? []).reduce((sum, file) => sum + file.byte_size, 0));
  const pictures = await pictureBytes(native.elements as Element[], { withFiles: true });
  const packed: PackedFile[] = [];
  for (const file of native.files ?? []) {
    const blob = pictures.blobs.get(file.media_id);
    // A file whose bytes could not be read is named in the message (`said`) and not given.
    if (!blob) continue;
    const bytes = new Uint8Array(await blob.arrayBuffer());
    packed.push({ file, bytes, sha256: hex(await crypto.subtle.digest('SHA-256', bytes)) });
  }
  const entries = packageEntries(native, packed, new Date());
  const zip = zipStore(entries);
  bounded(entries.length, entries.reduce((sum, entry) => sum + entry.bytes.length, 0), zip.length);
  return { blob: new Blob([zip as BlobPart], { type: 'application/zip' }), pictures };
}

/**
 * The notes as values from the native document: words, colour in the reader's language, and the
 * first frame holding it on the document the server answered - a chosen note keeps its frame
 * though the frame is not chosen (`boardInWords`'s rule).
 */
async function csvOf(store: BoardStore, what: What): Promise<Blob> {
  await savedFirst(store);
  const native = await nativeAsked(store, what);
  const colour = (token?: string | null) => (token && (BOARD_COLOURS as readonly string[]).includes(token) ? t(`app.colour.${token}`) : '');
  const ids = narrowed(store, what);
  tellLeftOut(store, ids ? native.elements.filter((e) => ids.has(e.id)) : native.elements);
  const rows = notesOf(leftOut(native.elements as Element[], store.covered), ids).map(({ note, frame }) => ({ words: store.wordsOf(note, t('app.whiteboards.card_unavailable_export')), colour: colour(note.color_token), frame }));
  const head = { words: t('app.whiteboards.export_csv_words'), colour: t('app.whiteboards.export_csv_colour'), frame: t('app.whiteboards.export_csv_frame') };
  return new Blob([notesCsv(head, rows)], { type: 'text/csv;charset=utf-8' });
}

/**
 * Saves the part in the format chosen; answers what it could not carry, which it also says. `kept`
 * is the choice kept on the device for next time; a PNG saved for a refused copy keeps none.
 */
export async function exportBoard(store: BoardStore, choice: Choice, { kept }: { kept?: Choice } = {}): Promise<Left | undefined> {
  if (kept) keepChoice(kept);
  const title = store.title;
  try {
    if (choice.format === 'package') {
      let made: Awaited<ReturnType<typeof packageOf>>;
      try {
        made = await packageOf(store, choice.what);
      } catch (error) {
        if (error instanceof PackageTooLargeError) return refusedPackage(store, error.refusal, choice.what);
        throw error;
      }
      const { blob, pictures } = made;
      platform.saveFile(blob, boardFileName(title, 'whiteboard.zip'));
      return said(store, pictures, 'app.whiteboards.export_files_unread');
    }
    if (choice.format === 'csv') {
      platform.saveFile(await csvOf(store, choice.what), boardFileName(title, 'csv'));
      return undefined;
    }
    const { blob, name, pictures, isFaceless } = await picturesOf(store, choice);
    platform.saveFile(blob, name);
    return said(store, pictures, 'app.whiteboards.export_pictures_unread', isFaceless);
  } catch (error) {
    const text = error instanceof PictureTooLargeError ? tooLarge(error, 'export', choice.what)
      : error instanceof UnsavedError ? t('app.whiteboards.export_unsaved', { why: error.reason ? 'known' : 'unknown', reason: error.reason })
      : error instanceof ZipTooLargeError ? t('app.whiteboards.export_too_large', { limit: formatFileSize(ZIP_LIMIT, messages.locale, t) })
      : error instanceof Error && error.message === 'picture' ? t('app.whiteboards.export_failed')
      : renderProblem(error as never, messages).message;
    toast.show({ text, tone: 'danger' });
    return undefined;
  }
}

/**
 * Puts the part on the clipboard as a PNG (§9.6). The clipboard is written inside the press with
 * the picture's promise, so the press still counts while the picture is drawn; where the browser
 * has no such clipboard or refuses, the toast offers the file instead, saved by `saveInstead`.
 */
export async function copyPicture(store: BoardStore, choice: Choice, onLeft: (left: Left | undefined) => void, saveInstead: () => void): Promise<void> {
  const part = partOf(store, choice.what);
  try {
    drawable([part], choice.scale);
  } catch (error) {
    toast.show({ text: tooLarge(error as PictureTooLargeError, 'copy', choice.what), tone: 'danger' });
    return;
  }
  const read = Promise.all([pictureBytes(part, SAMPLED), namesOf(store, part)]).then(([pictures]) => pictures);
  const drawn = read.then((pictures) => pngOf(store, choice, pictures));
  const png = drawn.then(({ blob }) => blob);
  const refused = () => toast.show({
    text: t('app.whiteboards.export_copy_failed'), tone: 'danger',
    action: { label: t('app.whiteboards.export_save_png'), run: saveInstead },
  });
  if (typeof ClipboardItem === 'undefined' || !navigator.clipboard?.write) {
    refused();
    return;
  }
  // Written inside the press, before anything is awaited, so the press still counts.
  await navigator.clipboard.write([new ClipboardItem({ 'image/png': png })]).then(async () => {
    // One message: a second one said in the same turn would take the confirmation's place.
    toast.show({ text: t(part.some((e) => store.covered.has(e.id)) ? 'app.whiteboards.export_copied_covered' : 'app.whiteboards.export_copied') });
    onLeft(said(store, await read, 'app.whiteboards.export_pictures_unread', (await drawn).isFaceless));
  }, refused);
}
