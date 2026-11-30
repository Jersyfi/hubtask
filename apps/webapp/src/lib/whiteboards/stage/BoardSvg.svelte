<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The board's layers inside its SVG (specification-client.md §2.4): the dotted ground, each
  // object shown by the renderer of its kind with its votes, then what lies over the objects.
  // An object of a kind this client does not know is drawn as its place.
  import type { Component, ComponentProps } from 'svelte';
  import type { HandleId } from '@hubtask/design-system/components';
  import type { WhiteboardComment } from '@hubtask/sync-engine';
  import { HEAD_SHAPES, HEAD_VIEW, box, headId, type Element, type Head, type ElementKind, type Gap, type Guide, type Pen, type Point, type Viewport } from '@hubtask/whiteboard';

  import { t } from '../../i18n/i18n.svelte.ts';
  import type { Peer } from '../peers.ts';
  import { GRID } from '../store/placing.ts';
  import type { LineHandle } from '../tools/router.ts';
  import Card from './render/Card.svelte';
  import Connector, { headColour } from './render/Connector.svelte';
  import type { RenderContext } from './render/context.ts';
  import File from './render/File.svelte';
  import Frame from './render/Frame.svelte';
  import Handles from './render/Handles.svelte';
  import Link from './render/Link.svelte';
  import LockMark from './render/LockMark.svelte';
  import Overlays from './render/Overlays.svelte';
  import { rendererOf } from './render/pick.ts';
  import Picture from './render/Picture.svelte';
  import Shape from './render/Shape.svelte';
  import Sticky from './render/Sticky.svelte';
  import Stroke from './render/Stroke.svelte';
  import Text from './render/Text.svelte';
  import Unknown from './render/Unknown.svelte';

  interface Props {
    view: Viewport;
    /** Notes are drawn lifted, with their shadow: everywhere but far out. */
    isLifted: boolean;
    isGridOn: boolean;
    shown: readonly Element[];
    ctx: RenderContext;
    votes: ReadonlyMap<string, number>;
    /** Where an object's vote count stands: aside from a pin at the same corner. */
    voteX: (e: Element) => number;
    guides: readonly Guide[];
    /**
     * A choice being moved, with what it carries, and how far it went: what moves is drawn lifted,
     * a moved frame keeps its edge and its old place is drawn dashed (scene frames, S-7).
     */
    moving: { ids: ReadonlySet<string>; by: Point } | undefined;
    /** The equal gaps a moving choice stands at, with their measure (§5.7). */
    gaps: readonly Gap[];
    /** A frame being drawn by dragging, its two corners on the board. */
    framing: { from: Point; to: Point } | undefined;
    drafting: readonly Point[] | undefined;
    /** The selection box being drawn, its two corners on the board. */
    marquee: { from: Point; to: Point } | undefined;
    pen: Pen;
    /** The line a gesture draws, with the object it leaves and the one it would attach to. */
    connecting: ComponentProps<typeof Overlays>['connecting'];
    /** The chosen objects, whose box and handles are drawn; none while nothing is chosen or they move. */
    handled: readonly string[] | undefined;
    isWritable: boolean;
    onhandle: (event: PointerEvent, handle: HandleId | LineHandle) => void;
    pins: readonly { thread: WhiteboardComment; count: number; at: Point }[];
    openThread: string | undefined;
    onpin: (thread: string) => void;
    peers: readonly Peer[];
  }

  const {
    view, isLifted, isGridOn, moving, shown, ctx, votes, voteX, guides, gaps, framing, drafting, marquee, pen, connecting, handled, isWritable, onhandle, pins, openThread, onpin, peers,
  }: Props = $props();

  /** The heads the shown connectors draw, by kind and colour. */
  const heads = $derived.by(() => {
    const out = new Map<string, { head: Exclude<Head, 'NONE'>; colour: string }>();
    for (const e of shown) {
      if (e.kind !== 'CONNECTOR') continue;
      const colour = headColour(e, ctx.chosen.has(e.id));
      for (const head of [e.start ?? 'NONE', e.end ?? 'ARROW']) if (head !== 'NONE') out.set(headId(head, colour), { head, colour });
    }
    return [...out.values()];
  });

  const RENDERERS: Record<ElementKind, Component<{ element: Element; ctx: RenderContext }>> = {
    FRAME: Frame, CONNECTOR: Connector, STROKE: Stroke, LINK: Link, IMAGE: Picture, FILE: File, CARD: Card, STICKY: Sticky, SHAPE: Shape, TEXT: Text,
  };
</script>

<g class="layers" class:lifted={isLifted} class:moving={!!moving}>
  <defs>
    <!-- One marker per head kind and colour drawn (§6.3): a marker's paint cannot follow its line's in every engine. -->
    {#each heads as m (headId(m.head, m.colour))}
      {@const drawn = HEAD_SHAPES[m.head]}
      <marker id={headId(m.head, m.colour)} viewBox={HEAD_VIEW.box} refX="0" refY="0" markerWidth={HEAD_VIEW.size / HEAD_VIEW.width} markerHeight={HEAD_VIEW.size / HEAD_VIEW.width} markerUnits="strokeWidth" orient="auto-start-reverse">
        <path d={drawn.d} class="head" class:open={drawn.isOpen} class:bar={m.head === 'BAR'} class:chosen={m.colour === 'chosen'} style:color={ctx.tokenInk(m.colour)} />
      </marker>
    {/each}
    <pattern id="wb-grid" width={GRID} height={GRID} patternUnits="userSpaceOnUse">
      <circle cx="1" cy="1" r="1" class="dot" />
    </pattern>
  </defs>
  <!-- The dots are the surface's texture; the grid switched on is what objects snap to. -->
  <rect class="grid" class:on={isGridOn} x={view.x} y={view.y} width={view.width / view.zoom} height={view.height / view.zoom} fill="url(#wb-grid)" />
  <!-- The selection box's tint lies under the objects, its line over them (scene arrange). -->
  {#if marquee}
    <rect class="marquee-tint" x={Math.min(marquee.from.x, marquee.to.x)} y={Math.min(marquee.from.y, marquee.to.y)} width={Math.abs(marquee.to.x - marquee.from.x)} height={Math.abs(marquee.to.y - marquee.from.y)} />
  {/if}
  {#if moving}
    {#each shown.filter((e) => e.kind === 'FRAME' && moving.ids.has(e.id)) as e (e.id)}
      <rect class="left-place" x={e.x - moving.by.x} y={e.y - moving.by.y} width={e.width} height={e.height} data-board-left-place />
    {/each}
  {/if}
  {#each shown as e (e.id)}
    {@const Renderer = rendererOf(e.kind, RENDERERS, Unknown)}
    {#if moving?.ids.has(e.id)}
      <g class="carried" data-board-carried><Renderer element={e} {ctx} /></g>
    {:else}
      <Renderer element={e} {ctx} />
    {/if}
    {#if votes.get(e.id)}
      <g class="votes" aria-label={t('app.whiteboards.votes_on', { count: String(votes.get(e.id)) })}>
        <circle cx={voteX(e)} cy={box(e).top} r={14 / view.zoom} />
        <text x={voteX(e)} y={box(e).top + 5 / view.zoom} text-anchor="middle" font-size={13 / view.zoom}>{votes.get(e.id)}</text>
      </g>
    {/if}
  {/each}
  {#if framing}
    <rect class="drafting framing" x={Math.min(framing.from.x, framing.to.x)} y={Math.min(framing.from.y, framing.to.y)} width={Math.abs(framing.to.x - framing.from.x)} height={Math.abs(framing.to.y - framing.from.y)} data-board-framing />
  {/if}
  <Overlays zoom={view.zoom} {guides} {gaps} {drafting} {marquee} {pen} {connecting} {pins} {openThread} {onpin} {peers}>
    {#if handled}
      <Handles chosen={handled.map((id) => ctx.byId.get(id)).filter((e): e is Element => !!e)} byId={ctx.byId} {view} {isWritable} {onhandle} />
    {/if}
  </Overlays>
  <!-- Over the chosen box's dashed line, so the line stops at the mark's disc (scene select). -->
  {#each shown as e (e.id)}
    {#if e.locked && e.kind !== 'CONNECTOR'}<LockMark element={e} zoom={view.zoom} />{/if}
  {/each}
</g>

<style>
  .layers :global {
    .dot { fill: var(--border-default); }
    .grid { pointer-events: none; opacity: 0.6; }
    .grid.on { opacity: 1; }
    /* A frame is a lighter field the dots still show through, its edge one hairline. */
    .frame > path { fill: var(--bg-canvas); fill-opacity: 0.6; stroke: var(--border-strong); }
    .frame-name { fill: var(--text-secondary); font-size: var(--fs-100); font-weight: var(--fw-semibold); }
    /* Chosen, the selection's outline is the frame's one line and its name stands in the accent (scene select). */
    .frame.chosen > path { stroke: none; }
    /* Moved, a frame keeps its own edge; the selection's box that drew it is hidden. */
    .carried > .frame.chosen > path { stroke: var(--border-strong); }
    /* Where a moved frame stood, dashed (scene frames). */
    .left-place { fill: none; stroke: var(--border-strong); stroke-dasharray: 6 5; vector-effect: non-scaling-stroke; pointer-events: none; }
    .frame.chosen .frame-name { fill: var(--accent-primary); }
    .frame-glyph { color: var(--text-secondary); stroke-width: var(--bw-ring); }
    .frame.chosen .frame-glyph { color: var(--accent-primary); }
    .connector .line { fill: none; stroke: var(--text-secondary); stroke-width: var(--layout-line-medium); stroke-linejoin: round; }
    /* The line's width and style (§6.5, specification.md §2.1); a dash scales with its width. */
    :is(.connector .line, .object.shape > path, .frame > path, .stroke).width-thin { stroke-width: var(--layout-line-thin); }
    :is(.connector .line, .object.shape > path, .frame > path, .stroke).width-medium { stroke-width: var(--layout-line-medium); }
    :is(.connector .line, .object.shape > path, .frame > path, .stroke).width-thick { stroke-width: var(--layout-line-thick); }
    .style-dashed { stroke-dasharray: calc(4 * var(--layout-line-medium)) calc(3 * var(--layout-line-medium)); }
    .style-dotted { stroke-dasharray: 0 calc(3 * var(--layout-line-medium)); stroke-linecap: round; }
    .label-pill { fill: var(--bg-canvas); }
    .head { color: var(--text-secondary); fill: currentColor; }
    .head.open { fill: none; stroke: currentColor; stroke-width: var(--layout-line-medium); stroke-linecap: round; stroke-linejoin: round; }
    .head.bar { stroke-width: calc(2 * var(--layout-line-medium)); }
    .head.chosen { color: var(--accent-primary); }
    .stroke { fill: none; stroke: var(--text-primary); stroke-linecap: round; stroke-linejoin: round; }
    .stroke.highlighter { stroke-opacity: 0.4; }
    .object > path { stroke: none; }
    .object.shape > path { fill: var(--bg-raised); stroke: var(--text-primary); stroke-width: var(--layout-line-thin); }
    .object.shape > path.unfilled { fill: none; }
    .words { fill: var(--text-primary); font-size: var(--fs-100); }
    /* A laid-out text's size is its object's own; its face is the measurer's (§4.2). */
    .laid { font-family: var(--font-ui); font-weight: var(--fw-text); white-space: pre; }
    .words .bold { font-weight: var(--fw-semibold); }
    .words .italic { font-style: italic; }
    .words .strike { text-decoration: line-through; }
    .words .link { fill: var(--text-brand); text-decoration: underline; }
    .words .chip-name { fill: var(--text-primary); }
    .chip { fill: var(--bg-surface-sunken); }
    /* Far out, a line is a bar at its place (§4.7). */
    .bar { fill: var(--text-primary); fill-opacity: 0.35; }
    .maker { fill: var(--text-secondary); font-size: var(--fs-065); }
    .card path { fill: var(--bg-raised); stroke: var(--border-default); }
    .card path.pending { stroke-dasharray: 4 4; }
    .card .file-top { fill: var(--bg-surface-sunken); }
    .card .file-mark { fill: var(--bg-emphasis); }
    .card .file-mark-text { fill: var(--text-inverse); font-size: var(--fs-065); font-weight: var(--fw-bold); }
    .card.done .words { text-decoration: line-through; fill: var(--text-subtle); }
    /* A card's quiet line lets a press through to the board, as the board's key marks do. */
    .card .key { fill: var(--text-subtle); font-family: inherit; font-size: var(--fs-075); line-height: 1; pointer-events: none; }
    .card .open { fill: var(--text-brand); font-size: var(--fs-100); }
    .card .open-key { cursor: pointer; }
    .card .person circle { fill: var(--accent-primary-subtle); stroke: var(--bg-raised); }
    .card .person text { fill: var(--text-brand); font-size: var(--fs-065); font-weight: var(--fw-semibold); }
    .tick rect { fill: var(--bg-surface); stroke: var(--border-strong); }
    .tick.done rect { stroke: var(--text-primary); }
    .tick text { fill: var(--text-primary); font-size: var(--fs-100); }
    .connector.chosen .line { stroke: var(--accent-primary); }
    /* Chosen, a label's pill is its handle (§6.5): ringed in the accent. */
    .connector.chosen .label-pill { stroke: var(--accent-primary); stroke-width: var(--bw-ring); vector-effect: non-scaling-stroke; }
    .text-box { fill: none; stroke: var(--accent-primary); stroke-width: 2; vector-effect: non-scaling-stroke; pointer-events: none; }
    .marquee-tint { fill: var(--accent-primary-subtle); fill-opacity: 0.5; pointer-events: none; }
    .marquee { fill: none; stroke: var(--accent-primary); stroke-width: 1; stroke-dasharray: 4 3; vector-effect: non-scaling-stroke; }
    .drafting { fill: none; stroke: var(--accent-primary); stroke-dasharray: 4 4; stroke-width: 2; }
    .guide { stroke: var(--accent-primary); stroke-width: 1; stroke-dasharray: 4 3; pointer-events: none; }
    .framing { fill: var(--accent-primary-subtle); fill-opacity: 0.3; vector-effect: non-scaling-stroke; pointer-events: none; }

    .card-top { fill: var(--accent-primary); }
    .state rect { fill: var(--bg-surface-sunken); stroke: var(--border-default); }
    .state text { fill: var(--text-primary); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
    .state.in_progress rect { fill: var(--accent-primary-subtle); stroke: var(--accent-primary); }
    .state.in_progress text { fill: var(--text-brand); }
    .state.done rect { fill: var(--bg-surface); }
    .votes circle { fill: var(--accent-primary); }
    .votes text { fill: var(--text-inverse); font-weight: var(--fw-semibold); }
    .pin { cursor: pointer; }
    .pin .pin-hit { fill: transparent; }
    .pin path { fill: var(--accent-primary); stroke: var(--bg-surface); stroke-width: 1.5; }
    .pin text { fill: var(--text-inverse); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
    .pin.open path { stroke: var(--text-primary); stroke-width: 2.5; }
    .pin.resolved path { fill: var(--border-strong); }
    .peer { pointer-events: none; }
    .peer path { fill: currentColor; stroke: var(--bg-surface); stroke-width: 1; }
    .peer text { fill: currentColor; font-size: var(--fs-075); font-weight: var(--fw-semibold); }
  }
  /* A note lifts off the board as a board card does (L-11): the raised shadow as a filter an SVG
     shape takes. A filter on thousands of shapes costs frames, so it is drawn only where the
     words are (§4.7). */
  .layers.lifted :global(.sticky > path:first-child) { filter: drop-shadow(var(--shadow-lift-near)) drop-shadow(var(--shadow-lift-far)); }
  /* What a drag moves is lifted higher than a resting note, at any zoom, as the scenes draw it:
     only those few objects take the larger filter. */
  .layers :global(.carried > :is(.object, .frame, .card) > path:first-child) { filter: drop-shadow(var(--shadow-lift-near)) drop-shadow(var(--shadow-lift-carried)); }
</style>
