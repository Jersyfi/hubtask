<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A connector: its route between its ends (§6.2), in its colour, width and style, a head at
  // each end by the marker of its kind and colour (§6.3), and its label half way along on a pill
  // of the canvas's colour, so the line does not cross the words (§6.4).
  import { NOTE_PADDING, headId, labelBox, lineLook, plainOf, pointAlong, routeOf, textSizeOf, type Element, type Head } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';
  import Words from './Words.svelte';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
  const isChosen = $derived(ctx.chosen.has(e.id));
  const path = $derived(routeOf(e, ctx.byId));
  /** Chosen, the line and its heads stand in the accent. */
  const colour = $derived(headColour(e, isChosen));
  const marker = (head: Head | undefined) => (head && head !== 'NONE' ? `url(#${headId(head, colour)}${ctx.markerScope ?? ''})` : undefined);
  /** Far out its words are bars, as every object's (§4.7): a board of labels lays none out there. */
  const detail = $derived(ctx.detail(textSizeOf(e), Number.POSITIVE_INFINITY) === 'bars' ? 'bars' : 'words');
  const label = $derived(e.text && ctx.editing !== e.id ? ctx.layout(labelBox(e), detail) : undefined);
  const at = $derived(pointAlong(path, 0.5));
  const wide = $derived(label ? Math.max(0, ...label.lines.map((line) => line.x + line.width)) - Math.min(...label.lines.map((line) => line.x)) : 0);
</script>

<script lang="ts" module>
  /** The colour a connector's heads are named by: chosen, its label token, or the ink. */
  export function headColour(e: Element, isChosen: boolean): string {
    return isChosen ? 'chosen' : e.color_token ?? 'ink';
  }
</script>

<g class="connector" class:chosen={isChosen} class:locked={e.locked} data-id={e.id}>
  <path
    d={path.d}
    class={`line width-${lineLook(e).width.toLowerCase()} style-${lineLook(e).style.toLowerCase()}`}
    style:stroke={isChosen ? undefined : ctx.tokenInk(e.color_token)}
    marker-start={marker(e.start ?? 'NONE')}
    marker-end={marker(e.end ?? 'ARROW')}
  />
  {#if label}
    {@const left = at.x - labelBox(e).width / 2}
    {@const first = Math.min(...label.lines.map((line) => line.x))}
    {@const inner = label.height - 2 * NOTE_PADDING}
    <!-- A label cut after its third line names its whole words in the pill's tooltip (§6.4). -->
    <g class="label">
      {#if label.isCut}<title>{plainOf(e.text ?? '')}</title>{/if}
      <rect class="label-pill" x={left + first - label.size / 2} y={at.y - inner / 2 - label.size / 4} width={wide + label.size} height={inner + label.size / 2} rx={label.size / 2} data-board-label />
      <Words layout={label} originX={left} originY={at.y - label.height / 2} {detail} isLive={ctx.isInteractive !== false} needsModifier={ctx.isWritable} />
    </g>
  {/if}
</g>

<style>
  /* Its line, width and style (§6.5, specification.md §2.1): a dash scales with the medium width. */
  .line { fill: none; stroke: var(--text-secondary); stroke-width: var(--layout-line-medium); stroke-linejoin: round; }
  .line.width-thin { stroke-width: var(--layout-line-thin); }
  .line.width-thick { stroke-width: var(--layout-line-thick); }
  .line.style-dashed { stroke-dasharray: calc(4 * var(--layout-line-medium)) calc(3 * var(--layout-line-medium)); }
  .line.style-dotted { stroke-dasharray: 0 calc(3 * var(--layout-line-medium)); stroke-linecap: round; }
  .label-pill { fill: var(--bg-canvas); }
  .chosen .line { stroke: var(--accent-primary); }
  /* Chosen, a label's pill is its handle (§6.5): ringed in the accent. */
  .chosen .label-pill { stroke: var(--accent-primary); stroke-width: var(--bw-ring); vector-effect: non-scaling-stroke; }
</style>
