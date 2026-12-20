<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // What lies over the objects: the guides and equal gaps of a move, the stroke and the connector being drawn,
  // then `children` (the handles), then the comments' pins and the others' cursors on top.
  import type { Snippet } from 'svelte';
  import { tokens } from '@hubtask/design-system';
  import { Icon, tokenLength } from '@hubtask/design-system/components';
  import type { WhiteboardComment } from '@hubtask/sync-engine';
  import { HEAD_SHAPES, SIDES, anchorOf, turnTransform, type Element, type Gap, type Guide, type Point, type Side } from '@hubtask/whiteboard';

  import { peerColour } from '../../../data/whiteboards.svelte.ts';
  import { ERASER_REACH } from '../../tools/draw.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { Peer } from '../../peers.ts';
  import type { RenderContext } from './context.ts';
  import Stroke from './Stroke.svelte';
  import Trail from './Trail.svelte';

  interface Pin { thread: WhiteboardComment; count: number; at: Point }

  interface Props {
    zoom: number;
    guides: readonly Guide[];
    /** Equal gaps between three objects, each with its measure (§5.7, scene arrange). */
    gaps: readonly Gap[];
    ctx: RenderContext;
    /** The line in progress, as the stroke it becomes. */
    drafting: Element | undefined;
    /** With Shift, the level the straight line's angle counts from. */
    baseline?: { from: Point; to: Point };
    /** The eraser's place on the board, ringed by its reach. */
    eraserAt?: Point;
    marquee: { from: Point; to: Point } | undefined;
    /**
     * The line a gesture draws (§5.8, §6.5): its path; the object it leaves and that side; the
     * object it would attach to, ringed, and the side it would keep (scene connect); `set` where it
     * waits for the small menu, drawn as it will stand.
     */
    connecting: { d: string; from?: Element; fromSide?: Side | null; ring?: Element; side?: Side; set?: { start: Point; end: Point; angle: number } } | undefined;
    pins: readonly Pin[];
    /**
     * The new thread's pin where the comment tool was pressed, until it is sent or given up: this
     * device's alone, in no document and no awareness (scene comments).
     */
    pending?: { at: Point; initials: string; label: string };
    openThread: string | undefined;
    onpin: (thread: string) => void;
    peers: readonly Peer[];
    /** The views whose presenting trail is drawn: the others', and one's own other view while followed (D-22). */
    trailed: readonly Peer[];
    /** This device's own trail while it presents, in its colour (§10.5). */
    ownTrail?: { points: readonly number[]; colour: string };
    children?: Snippet;
  }

  /** The glyph that points the way a side faces. */
  const SIDE_ICON = { TOP: 'arrow-up', RIGHT: 'arrow-right', BOTTOM: 'arrow-down', LEFT: 'arrow-left' } as const;

  const { zoom, ctx, guides, gaps, drafting, baseline, eraserAt, marquee, connecting, pins, pending, openThread, onpin, peers, trailed, ownTrail, children }: Props = $props();

  // The marks a line's drawing puts at the screen's size, from the tokens (rule 15): a side's dot as
  // a handle, the side it leaves a ring wider, the side it would keep the turn's knob; the ring a
  // space step off the object; the side's chip under it, as wide as two of the largest space steps.
  const DOT = tokenLength('--layout-handle') / 2;
  const LEAVES = DOT + tokenLength('--bw-ring');
  const KEEPS = tokenLength('--sp-100');
  const PAD = tokenLength('--sp-025');
  const ROUND = tokenLength('--r-sm');
  const TARGET = tokenLength('--layout-target');
  const CHIP = { width: 2 * tokenLength('--sp-1000'), height: tokenLength('--sp-400'), gap: tokenLength('--sp-100') };
  const TIP = { width: tokenLength('--layout-tooltip-max'), height: tokenLength('--sp-500') };
</script>

{#if marquee}
  <rect class="marquee" x={Math.min(marquee.from.x, marquee.to.x)} y={Math.min(marquee.from.y, marquee.to.y)} width={Math.abs(marquee.to.x - marquee.from.x)} height={Math.abs(marquee.to.y - marquee.from.y)} data-board-marquee />
{/if}
{#each gaps as gap, i (i)}
  {@const size = String(Math.round(gap.to - gap.from))}
  <g class="gap" data-board-gap={size}>
    {#if gap.axis === 'x'}
      <line x1={gap.from} x2={gap.to} y1={gap.at} y2={gap.at} />
    {:else}
      <line y1={gap.from} y2={gap.to} x1={gap.at} x2={gap.at} />
    {/if}
    <!-- The measure at the screen's size, under the gap's middle, on the signature's pill. -->
    <g transform={`translate(${gap.axis === 'x' ? (gap.from + gap.to) / 2 : gap.at} ${gap.axis === 'x' ? gap.at : (gap.from + gap.to) / 2}) scale(${1 / zoom})`}>
      <text class="gap-mark" text-anchor="middle" dominant-baseline="central" aria-label={t('app.whiteboards.gap', { size })}>{size}</text>
    </g>
  </g>
{/each}
{#each guides as guide, i (i)}
  {#if guide.axis === 'x'}
    <line class="guide" x1={guide.at} x2={guide.at} y1={guide.from} y2={guide.to} />
  {:else}
    <line class="guide" y1={guide.at} y2={guide.at} x1={guide.from} x2={guide.to} />
  {/if}
{/each}
{#if baseline}<line class="baseline" x1={baseline.from.x} y1={baseline.from.y} x2={baseline.to.x} y2={baseline.to.y} data-board-baseline />{/if}
{#if drafting}<g data-board-drafting><Stroke element={drafting} {ctx} /></g>{/if}
{#if eraserAt}<circle class="eraser-ring" cx={eraserAt.x} cy={eraserAt.y} r={ERASER_REACH / zoom} data-board-eraser />{/if}
{#if connecting}
  <path class="line-draft" class:set={!!connecting.set} d={connecting.d} data-board-draft={connecting.set ? 'set' : ''} />
  {#if connecting.set}
    {@const set = connecting.set}
    <g transform={`translate(${set.end.x} ${set.end.y}) rotate(${set.angle}) scale(${1 / zoom})`} data-board-draft-head><path class="draft-head" d={HEAD_SHAPES.ARROW.d} /></g>
    {#each [set.start, set.end] as at, i (i)}<circle class="draft-end" cx={at.x} cy={at.y} r={DOT / zoom} data-board-draft-end />{/each}
  {/if}
  {#if connecting.from}
    {#each SIDES as side (side)}
      {@const at = anchorOf(connecting.from, side).at}
      <circle class="side-dot" class:on={side === connecting.fromSide} cx={at.x} cy={at.y} r={(side === connecting.fromSide ? LEAVES : DOT) / zoom} />
    {/each}
  {/if}
  {#if connecting.ring}
    {@const ring = connecting.ring}
    {@const pad = PAD / zoom}
    <rect class="ring" x={ring.x - pad} y={ring.y - pad} width={ring.width + 2 * pad} height={ring.height + 2 * pad} rx={ROUND / zoom} transform={turnTransform(ring)} data-board-ring={ring.id} />
    {#if connecting.side}
      {@const at = anchorOf(ring, connecting.side).at}
      <circle class="side-dot on" cx={at.x} cy={at.y} r={KEEPS / zoom} data-board-side={connecting.side} />
      <g class="side-chip" transform={`translate(${ring.x + ring.width / 2} ${ring.y + ring.height + 2 * pad}) scale(${1 / zoom})`}>
        <!-- The side's name as the chip scene connect draws under the ring: words the page lays out. -->
        <foreignObject x={-CHIP.width / 2} y={CHIP.gap} width={CHIP.width} height={CHIP.height}>
          <div class="side-chip-row"><span class="side-chip-pill"><Icon name={SIDE_ICON[connecting.side]} size="sm" />{t(`app.whiteboards.side_${connecting.side.toLowerCase()}`)}</span></div>
        </foreignObject>
      </g>
    {/if}
  {/if}
{/if}
{@render children?.()}
{#each pins as pin (pin.thread.id)}
  <g
    class="pin"
    class:open={openThread === pin.thread.id}
    class:resolved={pin.thread.resolved}
    role="button"
    tabindex="-1"
    aria-label={t('app.whiteboards.comment_pin', { count: String(pin.count) })}
    transform={`translate(${pin.at.x} ${pin.at.y}) scale(${1 / zoom})`}
    onpointerdown={(event) => { event.stopPropagation(); onpin(pin.thread.id); }}
    onkeydown={(event) => { if (event.key === 'Enter') onpin(pin.thread.id); }}
  >
    <!-- Unseen: the pin's press is layout.target square around the middle of its drawn mark (§7). -->
    <rect class="pin-hit" x={17 - TARGET / 2} y={-17 - TARGET / 2} width={TARGET} height={TARGET} />
    <path d="M 0 0 L 0 -22 Q 0 -30 8 -30 L 26 -30 Q 34 -30 34 -22 L 34 -12 Q 34 -4 26 -4 L 8 -4 Z" />
    <text x="17" y="-12" text-anchor="middle">{pin.count}</text>
  </g>
{/each}
{#if pending}
  <g class="pin pending" transform={`translate(${pending.at.x} ${pending.at.y}) scale(${1 / zoom})`} aria-hidden="true" data-board-pending-pin>
    <path d="M 0 0 L 0 -22 Q 0 -30 8 -30 L 26 -30 Q 34 -30 34 -22 L 34 -12 Q 34 -4 26 -4 L 8 -4 Z" />
    <text x="17" y="-12" text-anchor="middle">{pending.initials}</text>
    <foreignObject x={17 - TIP.width / 2} y={CHIP.gap} width={TIP.width} height={TIP.height}>
      <div class="tip-row"><span class="tip">{pending.label}</span></div>
    </foreignObject>
  </g>
{/if}
{#each trailed as peer (peer.id)}
  {#if peer.trail && peer.presenting}<Trail points={peer.trail} colour={tokens.label[peerColour(peer.id)].fg} {zoom} />{/if}
{/each}
{#if ownTrail && ownTrail.points.length > 0}<Trail points={ownTrail.points} colour={ownTrail.colour} {zoom} />{/if}
{#each peers as peer (peer.id)}
  {#if peer.cursor}
    <g class="peer" transform={`translate(${peer.cursor.x} ${peer.cursor.y}) scale(${1 / zoom})`} style:color={tokens.label[peerColour(peer.id)].fg}>
      <path d="M 0 0 L 0 16 L 4 12 L 8 20 L 11 19 L 7 11 L 12 11 Z" />
      <text x="14" y="26">{peer.name}</text>
    </g>
  {/if}
{/each}

<style>
  .line-draft { fill: none; stroke: var(--accent-primary); stroke-width: var(--bw-ring); stroke-dasharray: calc(var(--sp-050) + var(--sp-025)) var(--sp-050); vector-effect: non-scaling-stroke; pointer-events: none; }
  .line-draft.set { stroke-dasharray: none; }
  .baseline { stroke: var(--accent-primary); stroke-width: var(--bw-hairline); stroke-dasharray: var(--sp-050) var(--sp-050); vector-effect: non-scaling-stroke; pointer-events: none; }
  .eraser-ring { fill: none; stroke: var(--border-strong); stroke-width: var(--bw-thick); vector-effect: non-scaling-stroke; pointer-events: none; }
  @media (forced-colors: active) {
    .eraser-ring { stroke: Highlight; }
  }
  .draft-head { fill: none; stroke: var(--accent-primary); stroke-width: var(--layout-line-medium); stroke-linecap: round; stroke-linejoin: round; pointer-events: none; }
  .draft-end { fill: var(--bg-surface); stroke: var(--accent-primary); stroke-width: var(--bw-ring); vector-effect: non-scaling-stroke; pointer-events: none; }
  .ring { fill: none; stroke: var(--accent-primary); stroke-width: var(--bw-ring); vector-effect: non-scaling-stroke; pointer-events: none; }
  .side-dot { fill: var(--bg-surface); stroke: var(--accent-primary); stroke-width: var(--bw-ring); vector-effect: non-scaling-stroke; pointer-events: none; }
  .side-dot.on { fill: var(--accent-primary); }
  .side-chip { pointer-events: none; }
  .side-chip-row { display: flex; justify-content: center; }
  .side-chip-pill {
    display: inline-flex;
    align-items: center;
    gap: var(--sp-050);
    padding: 0 var(--sp-100);
    border-radius: var(--r-sm);
    background: var(--bg-surface);
    border: var(--bw-hairline) solid var(--border-subtle);
    color: var(--text-secondary);
    font-size: var(--fs-075);
    line-height: var(--sp-250);
    white-space: nowrap;
  }
  .pending { pointer-events: none; }
  .tip-row { display: flex; justify-content: center; }
  .tip {
    padding: var(--sp-050) var(--sp-100);
    border-radius: var(--r-sm);
    background: var(--text-primary);
    color: var(--bg-surface);
    box-shadow: var(--shadow-bubble);
    font-size: var(--fs-075);
    font-weight: var(--fw-semibold);
    line-height: var(--lh-snug);
    white-space: nowrap;
  }
  .gap { pointer-events: none; }
  .gap line { stroke: var(--accent-signature); stroke-width: var(--bw-ring); vector-effect: non-scaling-stroke; }
  /* The pill is the text's own wide stroke, drawn under its fill: no box to measure. */
  .gap-mark {
    fill: var(--text-inverse);
    font-family: var(--font-mono);
    font-size: var(--fs-050);
    font-weight: var(--fw-semibold);
    stroke: var(--accent-signature);
    stroke-width: var(--sp-150);
    stroke-linejoin: round;
    paint-order: stroke;
    transform: translateY(var(--sp-150));
  }
</style>
