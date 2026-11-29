<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // What lies over the objects: the guides of a move, the stroke and the connector being drawn,
  // then `children` (the handles), then the comments' pins and the others' cursors on top.
  import type { Snippet } from 'svelte';
  import { tokens } from '@hubtask/design-system';
  import type { WhiteboardComment } from '@hubtask/sync-engine';
  import { PEN_WIDTH, type Element, type Guide, type Pen, type Point } from '@hubtask/whiteboard';

  import { peerColour } from '../../../data/whiteboards.svelte.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { Peer } from '../../peers.ts';

  interface Pin { thread: WhiteboardComment; count: number; at: Point }

  interface Props {
    zoom: number;
    guides: readonly Guide[];
    /** The stroke being drawn, with the pen drawing it. */
    drafting: readonly Point[] | undefined;
    marquee: { from: Point; to: Point } | undefined;
    pen: Pen;
    /** The connector being drawn: from an object to the pointer. */
    connecting: { from: Element; endX: number; endY: number } | undefined;
    pins: readonly Pin[];
    openThread: string | undefined;
    onpin: (thread: string) => void;
    peers: readonly Peer[];
    children?: Snippet;
  }

  const { zoom, guides, drafting, marquee, pen, connecting, pins, openThread, onpin, peers, children }: Props = $props();
</script>

{#if marquee}
  <rect class="marquee" x={Math.min(marquee.from.x, marquee.to.x)} y={Math.min(marquee.from.y, marquee.to.y)} width={Math.abs(marquee.to.x - marquee.from.x)} height={Math.abs(marquee.to.y - marquee.from.y)} data-board-marquee />
{/if}
{#each guides as guide, i (i)}
  {#if guide.axis === 'x'}
    <line class="guide" x1={guide.at} x2={guide.at} y1={guide.from} y2={guide.to} />
  {:else}
    <line class="guide" y1={guide.at} y2={guide.at} x1={guide.from} x2={guide.to} />
  {/if}
{/each}
{#if drafting && drafting.length > 0}
  <polyline class="stroke" class:highlighter={pen === 'HIGHLIGHTER'} points={drafting.map((p) => `${p.x},${p.y}`).join(' ')} style:stroke-width={String(PEN_WIDTH[pen])} />
{/if}
{#if connecting}
  {@const from = connecting.from}
  <path class="drafting" d={`M ${from.x + from.width / 2} ${from.y + from.height / 2} L ${connecting.endX} ${connecting.endY}`} />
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
    <!-- Unseen: the pin's press is layout.target square around its drawn mark (§7). -->
    <rect class="pin-hit" x="-5" y="-39" width="44" height="44" />
    <path d="M 0 0 L 0 -22 Q 0 -30 8 -30 L 26 -30 Q 34 -30 34 -22 L 34 -12 Q 34 -4 26 -4 L 8 -4 Z" />
    <text x="17" y="-12" text-anchor="middle">{pin.count}</text>
  </g>
{/each}
{#each peers as peer (peer.id)}
  {#if peer.cursor}
    <g class="peer" transform={`translate(${peer.cursor.x} ${peer.cursor.y}) scale(${1 / zoom})`} style:color={tokens.label[peerColour(peer.id)].fg}>
      <path d="M 0 0 L 0 16 L 4 12 L 8 20 L 11 19 L 7 11 L 12 11 Z" />
      <text x="14" y="26">{peer.name}</text>
    </g>
  {/if}
{/each}
