<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The chosen object's handles (W-4): drag an edge's dot to draw an arrow, the corner to size it;
  // "+" beside a note or a shape adds its neighbour. Drawn at the screen's size whatever the zoom.
  import type { Element } from '@hubtask/whiteboard';

  import { t } from '../../../i18n/i18n.svelte.ts';

  interface Props {
    element: Element;
    zoom: number;
    onconnect: (event: PointerEvent, e: Element) => void;
    onresize: (event: PointerEvent, e: Element) => void;
    onneighbour: (e: Element) => void;
  }

  const { element: chosen, zoom, onconnect, onresize, onneighbour }: Props = $props();
  const r = $derived(5 / zoom);
</script>

<!-- The plus before the handles: its wider press on a phone lies under the edge's dot and the corner. -->
{#if chosen.kind === 'STICKY' || chosen.kind === 'SHAPE'}
  <g class="plus" role="button" tabindex="-1" aria-label={t('app.whiteboards.add_neighbour')} transform={`translate(${chosen.x + chosen.width + 14 / zoom} ${chosen.y + chosen.height / 2}) scale(${1 / zoom})`}
    onpointerdown={(event) => { event.stopPropagation(); onneighbour(chosen); }} data-board-plus>
    <circle class="plus-hit" r="10" /><circle r="10" /><path d="M -5 0 H 5 M 0 -5 V 5" />
  </g>
{/if}
{#if chosen.kind !== 'FRAME'}
  {#each [[chosen.x + chosen.width / 2, chosen.y], [chosen.x + chosen.width, chosen.y + chosen.height / 2], [chosen.x + chosen.width / 2, chosen.y + chosen.height], [chosen.x, chosen.y + chosen.height / 2]] as [cx, cy], i (i)}
    <circle class="dot-handle" {cx} {cy} {r} onpointerdown={(event) => onconnect(event, chosen)} role="presentation" data-board-handle />
  {/each}
{/if}
<rect class="handle" x={chosen.x + chosen.width - r} y={chosen.y + chosen.height - r} width={2 * r} height={2 * r} onpointerdown={(event) => onresize(event, chosen)} role="presentation" />
