<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The board's layers inside its SVG (specification-client.md §2.4): the background, each
  // object shown by the renderer of its kind with its votes, then what lies over the objects.
  // An object of a kind this client does not know is drawn as its place.
  import type { Component, ComponentProps } from 'svelte';
  import { tokenLength, type HandleId } from '@hubtask/design-system/components';
  import type { WhiteboardComment } from '@hubtask/sync-engine';
  import { box, outlinePath, patternStep, turnTransform, type Background, type Box, type Element, type ElementKind, type Gap, type Guide, type Point, type Viewport } from '@hubtask/whiteboard';

  import type { Peer } from '../peers.ts';
  import { GRID } from '../store/placing.ts';
  import type { LineHandle } from '../tools/router.ts';
  import Card from './render/Card.svelte';
  import Connector from './render/Connector.svelte';
  import type { RenderContext } from './render/context.ts';
  import File from './render/File.svelte';
  import Frame from './render/Frame.svelte';
  import Handles from './render/Handles.svelte';
  import Heads from './render/Heads.svelte';
  import Link from './render/Link.svelte';
  import LockMark from './render/LockMark.svelte';
  import Overlays from './render/Overlays.svelte';
  import { rendererOf } from './render/pick.ts';
  import Picture from './render/Picture.svelte';
  import Shape from './render/Shape.svelte';
  import Sticky from './render/Sticky.svelte';
  import Stroke from './render/Stroke.svelte';
  import Table from './render/Table.svelte';
  import TableEdges from './render/TableEdges.svelte';
  import Text from './render/Text.svelte';
  import Unknown from './render/Unknown.svelte';
  import VoteMark from './render/VoteMark.svelte';

  interface Props {
    view: Viewport;
    /** Notes are drawn lifted, with their shadow: everywhere but far out. */
    isLifted: boolean;
    /** The board's background (UC-CNV-01/32); NONE where nothing is drawn behind the objects. */
    background: Background;
    shown: readonly Element[];
    ctx: RenderContext;
    votes: ReadonlyMap<string, number>;
    /** The counts are the person's own, a vote shown at the end running (§10.2). */
    votesOwn?: boolean;
    /** The objects with the most votes, ringed once a vote has ended. */
    ringed?: ReadonlySet<string>;
    /** Find on the board (§12.4): the objects with a hit, marked, and the box of the hit shown, ringed. */
    found?: { ids: ReadonlySet<string>; at: Box | undefined };
    /** Where an object's vote count stands: aside from a pin at the same corner. */
    voteX: (e: Element, isChosen?: boolean) => number;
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
    /** The line in progress, as the stroke it becomes. */
    drafting: Element | undefined;
    baseline?: ComponentProps<typeof Overlays>['baseline'];
    eraserAt?: Point;
    /** The selection box being drawn, its two corners on the board. */
    marquee: { from: Point; to: Point } | undefined;
    /** The line a gesture draws, with the object it leaves and the one it would attach to. */
    connecting: ComponentProps<typeof Overlays>['connecting'];
    /** The chosen objects, whose box and handles are drawn; none while nothing is chosen or they move. */
    handled: readonly string[] | undefined;
    isWritable: boolean;
    onhandle: (event: PointerEvent, handle: HandleId | LineHandle) => void;
    pins: readonly { thread: WhiteboardComment; count: number; at: Point }[];
    pending?: ComponentProps<typeof Overlays>['pending'];
    openThread: string | undefined;
    onpin: (thread: string) => void;
    peers: readonly Peer[];
    /** The views whose presenting trail is drawn (D-22). */
    trailed?: readonly Peer[];
    /** While presenting: the frame shown, everything round it veiled in the canvas's colour (scene present). */
    spotlight?: Element;
    ownTrail?: { points: readonly number[]; colour: string };
    /** A chosen table's grips, its "+" and its columns' lines (§7.4), where a writer may change it. */
    edges: ComponentProps<typeof TableEdges> | undefined;
  }

  const {
    view, isLifted, background, moving, shown, ctx, votes, votesOwn = false, ringed, found, voteX, guides, gaps, framing, drafting, baseline, eraserAt, marquee, connecting, handled, isWritable, onhandle, pins, pending, openThread, onpin, peers, trailed = [], edges, spotlight, ownTrail,
  }: Props = $props();

  const RENDERERS: Record<ElementKind, Component<{ element: Element; ctx: RenderContext }>> = {
    FRAME: Frame, CONNECTOR: Connector, STROKE: Stroke, LINK: Link, IMAGE: Picture, FILE: File, CARD: Card, STICKY: Sticky, SHAPE: Shape, TEXT: Text, TABLE: Table,
  };

  /** The pattern's step: the grid's far out every fifth, so a board never turns grey (UC-CNV-01/32). */
  const step = $derived(patternStep(view.zoom, GRID));
  /** One screen pixel in board units: a dot's radius at every zoom. */
  const pixel = $derived(1 / view.zoom);
  /** The grid's lines through the view, on the steps snapping uses. */
  const lines = $derived.by(() => {
    if (background !== 'LINES') return '';
    const right = view.x + view.width / view.zoom;
    const bottom = view.y + view.height / view.zoom;
    let d = '';
    for (let x = Math.ceil(view.x / step) * step; x <= right; x += step) d += `M${x} ${view.y}V${bottom}`;
    for (let y = Math.ceil(view.y / step) * step; y <= bottom; y += step) d += `M${view.x} ${y}H${right}`;
    return d;
  });
</script>

<g class="layers" class:lifted={isLifted} class:moving={!!moving}>
  <defs>
    <Heads elements={shown} {ctx} />
    {#if background === 'DOTS'}
      <pattern id="wb-dots" width={step} height={step} patternUnits="userSpaceOnUse">
        <circle cx={pixel} cy={pixel} r={pixel} class="dot" />
      </pattern>
    {/if}
  </defs>
  <!-- The board's background, the same for everyone; snapping does not change it (UC-CNV-01/33). -->
  {#if background === 'DOTS'}
    <rect class="pattern dots" data-board-background="DOTS" x={view.x} y={view.y} width={view.width / view.zoom} height={view.height / view.zoom} fill="url(#wb-dots)" />
  {:else if background === 'LINES'}
    <path class="pattern lines" data-board-background="LINES" d={lines} />
  {/if}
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
    {#if ringed?.has(e.id)}
      <path class="most-voted" d={outlinePath(e)} transform={turnTransform(e)} data-board-most-voted />
    {/if}
  {/each}
  <!-- Over every object, as the scene marks the hits and rings the one shown. -->
  {#if found}
    {#each shown as e (e.id)}
      {#if found.ids.has(e.id)}<path class="found" d={outlinePath(e)} transform={turnTransform(e)} data-board-found />{/if}
    {/each}
    {#if found.at}
      {@const air = tokenLength('--sp-050') / view.zoom}
      <rect class="found-at" x={found.at.left - air} y={found.at.top - air} width={found.at.right - found.at.left + 2 * air} height={found.at.bottom - found.at.top + 2 * air} rx={air} data-board-found-at />
    {/if}
  {/if}
  <!-- Over every object, so a neighbour drawn later does not cover a mark at the corner it shares (scene session). -->
  {#each [...votes] as [id, count] (id)}
    {@const e = ctx.byId.get(id)}
    {#if e && count > 0}<VoteMark x={voteX(e, !!handled?.includes(e.id))} y={box(e).top} zoom={view.zoom} {count} isOwn={votesOwn} isBesideHandle={!!handled?.includes(e.id)} />{/if}
  {/each}
  {#if spotlight}
    {@const b = box(spotlight)}
    {@const far = 1e6}
    <path class="spotlight" fill-rule="evenodd" d={`M ${-far} ${-far} H ${far} V ${far} H ${-far} Z M ${b.left} ${b.top} V ${b.bottom} H ${b.right} V ${b.top} Z`} data-board-spotlight />
  {/if}
  {#if framing}
    <rect class="drafting framing" x={Math.min(framing.from.x, framing.to.x)} y={Math.min(framing.from.y, framing.to.y)} width={Math.abs(framing.to.x - framing.from.x)} height={Math.abs(framing.to.y - framing.from.y)} data-board-framing />
  {/if}
  <Overlays zoom={view.zoom} {ctx} {guides} {gaps} {drafting} {baseline} {eraserAt} {marquee} {connecting} {pins} {pending} {openThread} {onpin} {peers} {trailed} {ownTrail}>
    {#if handled}
      <Handles chosen={handled.map((id) => ctx.byId.get(id)).filter((e): e is Element => !!e)} byId={ctx.byId} {view} {isWritable} {onhandle} />
    {/if}
    {#if edges}<TableEdges {...edges} />{/if}
  </Overlays>
  <!-- Over the chosen box's dashed line, so the line stops at the mark's disc (scene select). -->
  {#each shown as e (e.id)}
    {#if e.locked && e.kind !== 'CONNECTOR'}<LockMark element={e} zoom={view.zoom} />{/if}
  {/each}
</g>

<style>
  .layers :global {
    .dot { fill: var(--border-default); }
    .pattern { pointer-events: none; }
    .dots { opacity: var(--opacity-pattern); }
    .lines { fill: none; stroke: var(--border-subtle); stroke-width: var(--bw-hairline); vector-effect: non-scaling-stroke; }
    /* A frame is a lighter field the dots still show through (`FRAME_FILL_OPACITY`, the export's too), its edge one hairline. */
    .frame > path { fill: var(--bg-canvas); stroke: var(--border-strong); }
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
    /* A frame's and a stroke's width (specification.md §2.1); a connector and a shape draw their own
       (`render/Connector.svelte`, `render/Shape.svelte`), and every line's dashes are `dashOf`'s,
       set on the line by its renderer (`render/lines.ts`). */
    :is(.frame > path, .stroke).width-thin { stroke-width: var(--layout-line-thin); }
    :is(.frame > path, .stroke).width-medium { stroke-width: var(--layout-line-medium); }
    :is(.frame > path, .stroke).width-thick { stroke-width: var(--layout-line-thick); }
    .stroke { fill: none; stroke: var(--text-primary); stroke-linecap: round; stroke-linejoin: round; }
    .stroke.highlighter { stroke-opacity: var(--opacity-marker); }
    .stroke.erasing { opacity: var(--opacity-erasing); }
    /* A shape draws its own outline (`render/Shape.svelte`). */
    .object:not(.shape) > path { stroke: none; }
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
    .card path.pending.broken { stroke-dasharray: none; stroke: var(--border-strong); }
    /* A file card's preview area: a region set into the card, told apart from the canvas in dark too. */
    .card .file-top { fill: var(--bg-recess); }
    .card .file-mark { fill: var(--bg-emphasis); }
    .card .file-mark-text { fill: var(--text-inverse); font-size: var(--fs-065); font-weight: var(--fw-bold); }
    .card.done .words { text-decoration: line-through; fill: var(--text-subtle); }
    /* A card's quiet line lets a press through to the board, as the board's key marks do. */
    .card .key { fill: var(--text-subtle); font-family: inherit; font-size: var(--fs-075); line-height: 1; pointer-events: none; }
    .card .open { fill: var(--text-brand); font-size: var(--fs-100); }
    /* The key and the open mark lead where the card names; the rest of the card is pressed to choose it. */
    .card .open-key { cursor: pointer; pointer-events: auto; }
    .card .open-mark { color: var(--text-secondary); stroke-width: var(--bw-ring); }
    .card a .open-mark { cursor: pointer; }
    .card .open-hit { fill: transparent; }
    .card .card-tile.pages { fill: var(--product-pages-surface); }
    .card .card-tile.boards { fill: var(--product-whiteboards-surface); }
    .card .card-top.pages { fill: var(--product-pages-ink); }
    .card .card-top.boards { fill: var(--product-whiteboards-ink); }
    .card .card-glyph.pages { color: var(--product-pages-ink); stroke-width: var(--bw-ring); }
    .card .card-glyph.boards { color: var(--product-whiteboards-ink); stroke-width: var(--bw-ring); }
    .card .card-glyph.entries { color: var(--text-secondary); stroke-width: var(--bw-ring); }
    .card .card-glyph.quiet { color: var(--text-subtle); stroke-width: var(--bw-ring); }
    /* Where a card's words will stand until it is resolved: quiet, without motion. */
    .card .card-placeholder { fill: var(--border-subtle); }
    .card .card-emoji { font-size: var(--fs-100); }
    .card .title { font-weight: var(--fw-semibold); }
    .card .person circle { fill: var(--accent-primary-subtle); stroke: var(--bg-raised); }
    .card .person text { fill: var(--text-brand); font-size: var(--fs-065); font-weight: var(--fw-semibold); }
    /* A card's tick is the product's check box: the accent when done, the tick in the inverse text
       colour, which no chosen card's outline reaches. */
    .card .tick { cursor: pointer; }
    .card .tick rect { fill: var(--bg-surface); stroke: var(--border-default); stroke-width: var(--bw-thick); }
    .card .tick:hover rect { stroke: var(--accent-primary); }
    .card .tick.done rect { fill: var(--accent-primary); stroke: var(--accent-primary); }
    .card .tick path { fill: none; stroke: var(--text-inverse); stroke-width: var(--bw-ring); stroke-linecap: round; stroke-linejoin: round; }
    .text-box { fill: none; stroke: var(--accent-primary); stroke-width: 2; vector-effect: non-scaling-stroke; pointer-events: none; }
    .marquee-tint { fill: var(--accent-primary-subtle); fill-opacity: 0.5; pointer-events: none; }
    .marquee { fill: none; stroke: var(--accent-primary); stroke-width: 1; stroke-dasharray: 4 3; vector-effect: non-scaling-stroke; }
    .drafting { fill: none; stroke: var(--accent-primary); stroke-dasharray: 4 4; stroke-width: 2; }
    .guide { stroke: var(--accent-primary); stroke-width: 1; stroke-dasharray: 4 3; pointer-events: none; }
    .framing { fill: var(--accent-primary-subtle); fill-opacity: 0.3; vector-effect: non-scaling-stroke; pointer-events: none; }

    .card-top { fill: var(--accent-primary); }
    /* A state's surface is the group's fill, which its rect takes; its word overrides it. */
    .state { fill: var(--status-neutral-surface); }
    .state .state-fill { stroke: var(--status-neutral-border); }
    .state .state-word { fill: var(--status-neutral-text); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
    .state[data-tone='info'] { fill: var(--status-info-surface); }
    .state[data-tone='info'] .state-fill { stroke: var(--status-info-border); }
    .state[data-tone='info'] .state-word { fill: var(--status-info-text); }
    .state[data-tone='success'] { fill: var(--status-success-surface); }
    .state[data-tone='success'] .state-fill { stroke: var(--status-success-border); }
    .state[data-tone='success'] .state-word { fill: var(--status-success-text); }
    .spotlight { fill: var(--bg-canvas); opacity: 0.94; pointer-events: none; }
    .found { fill: none; stroke: var(--label-amber-fg); stroke-width: var(--bw-hairline); vector-effect: non-scaling-stroke; pointer-events: none; }
    .found-at { fill: none; stroke: var(--label-amber-fg); stroke-width: var(--bw-ring); vector-effect: non-scaling-stroke; pointer-events: none; }
    .most-voted { fill: none; stroke: var(--accent-primary); stroke-width: var(--bw-ring); vector-effect: non-scaling-stroke; pointer-events: none; }
    .pin { cursor: pointer; }
    .pin .pin-hit { fill: transparent; }
    .pin path { fill: var(--accent-primary); stroke: var(--bg-surface); stroke-width: 1.5; }
    .pin text { fill: var(--text-inverse); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
    .pin.open path { stroke: var(--text-primary); stroke-width: 2.5; }
    .pin.resolved path { fill: var(--border-strong); }
    .pin.pending path { fill: var(--bg-raised); stroke: var(--accent-primary); stroke-width: 2; }
    .pin.pending text { fill: var(--text-brand); font-weight: var(--fw-bold); }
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
  /* The background is a texture, not meaning: stronger where more contrast is asked, gone under forced colours (specification-client.md §17.2). */
  @media (prefers-contrast: more) {
    .layers :global(.dots) { opacity: 1; }
    .layers :global(.lines) { stroke: var(--border-default); }
  }
  @media (forced-colors: active) {
    .layers :global(.pattern) { display: none; }
  }
</style>
