<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // What a file makes, drawn small before anything is made (§9.1): the board's own renderers
  // (`BoardSvg`, not interactive), fitted to the objects. Pictures the conversion stored are drawn
  // from their uploads; a card names nothing yet, so it is drawn as one out of reach.
  import { tokens } from '@hubtask/design-system';
  import { bounds, drawingOrder, type Chip, type Element, type Viewport } from '@hubtask/whiteboard';
  import { onDestroy, untrack } from 'svelte';

  import { accounts } from '../../data/accounts.svelte.ts';
  import { media } from '../../data/media.svelte.ts';
  import { plateBases, platesOf } from '../media/plate.ts';
  import { plates } from '../media/plates.svelte.ts';
  import { BOARD_COLOURS, chipLabel } from '../../data/whiteboards.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import { Layouts } from '../stage/measure.ts';
  import BoardSvg from '../stage/BoardSvg.svelte';
  import type { RenderContext } from '../stage/render/context.ts';

  const { elements: given, label }: { elements: readonly Element[]; label: string } = $props();

  const NONE: ReadonlySet<string> = new Set();
  const NO_VOTES: ReadonlyMap<string, number> = new Map();
  const elements = $derived(drawingOrder([...given]));
  const byId = $derived(new Map(elements.map((e) => [e.id, e])));
  const area = $derived(bounds(elements));
  /** Board units of air around the drawing, and above it for a frame's name, which stands over its box. */
  const AIR = 16;
  const FRAME_NAME = 24;
  /** What an empty result shows: a board area of the preview's proportions. */
  const EMPTY: Viewport = { x: 0, y: 0, width: 400, height: 200, zoom: 1 };
  const view = $derived<Viewport>(area
    ? { x: area.left - AIR, y: area.top - AIR - FRAME_NAME, width: area.right - area.left + 2 * AIR, height: area.bottom - area.top + 2 * AIR + FRAME_NAME, zoom: 1 }
    : EMPTY);

  onDestroy(media.openBoard());
  const mediaIds = $derived(elements.filter((e) => (e.kind === 'FILE' || e.kind === 'IMAGE') && e.media_id).map((e) => e.media_id).join(','));
  $effect(() => {
    const ids = mediaIds;
    if (ids) untrack(() => media.resolve(ids.split(',')));
  });

  const layouts = new Layouts();
  const chipName = (ref: Chip) => chipLabel(ref, () => undefined, (id) => accounts.nameOf(id), t('app.whiteboards.card_unavailable'));
  const colour = (e: Element, part: 'bg' | 'fg') =>
    e.color_token && (BOARD_COLOURS as readonly string[]).includes(e.color_token) ? tokens.label[e.color_token as (typeof BOARD_COLOURS)[number]][part] : undefined;
  const instance = $props.id();
  // What the pictures stand on here, in each light (`specification-client.md` §18.1).
  const PLATE_BASES = plateBases('preview');
  const ctx: RenderContext = {
    get byId() { return byId; },
    markerScope: `-${instance}`,
    chosen: NONE,
    editing: undefined,
    isWritable: false,
    fillOf: (e) => colour(e, 'bg') ?? tokens.bg.raised,
    inkOf: (e) => colour(e, 'fg') ?? tokens.text.primary,
    tokenInk: (token) => (token && (BOARD_COLOURS as readonly string[]).includes(token) ? tokens.label[token as (typeof BOARD_COLOURS)[number]].fg : undefined),
    makerName: () => '',
    makerOf: () => undefined,
    wordsOf: (e) => e.text ?? '',
    layout: (e) => layouts.layout(e, 'words', chipName, 0),
    tableLayout: (e) => layouts.table(e, 'words'),
    cells: () => undefined,
    editingCell: undefined,
    detail: () => 'words',
    card: () => undefined,
    personName: (account) => accounts.nameOf(account) ?? '',
    isInteractive: false,
    cover: (id) => media.pictureUrl(id, Date.now()),
    coverLoaded: (id, outcome) => {
      media.pictureLoaded(id, outcome);
      if (outcome === 'loaded') plates.drawn(id);
    },
    plate: (id) => platesOf(plates.sampleOf(id), PLATE_BASES),
    coverBroken: (id) => media.isPictureBroken(id, Date.now()),
    record: (id) => media.recordOf(id),
    fileName: (id) => media.fileNameOf(id),
    firstPage: () => undefined,
    fileLine: () => '',
    openCard: () => {},
    tick: () => {},
    openFile: () => {},
  };
</script>

<svg class="preview" viewBox={`${view.x} ${view.y} ${view.width} ${view.height}`} role="img" aria-label={label} data-board-import-preview>
  <BoardSvg {view} isLifted background="NONE" shown={elements} {ctx} votes={NO_VOTES} voteX={() => 0} guides={[]} gaps={[]} moving={undefined} framing={undefined} drafting={undefined}
    marquee={undefined} connecting={undefined} handled={undefined} isWritable={false} onhandle={() => {}} pins={[]} openThread={undefined} onpin={() => {}} peers={[]} edges={undefined} />
</svg>

<style>
  .preview {
    display: block;
    inline-size: 100%;
    block-size: calc(var(--sp-400) * 7);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-md);
    background: var(--bg-canvas);
  }
</style>
