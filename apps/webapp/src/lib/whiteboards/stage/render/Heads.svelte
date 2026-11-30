<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The heads the drawn connectors carry, one marker per head kind and colour (§6.3), for a
  // drawing's defs: a marker's paint cannot follow its line's in every engine. The board and the
  // embed draw them alike.
  import { tokenLength } from '@hubtask/design-system/components';
  import { HEAD_SHAPES, HEAD_VIEW, headId, type Element, type Head } from '@hubtask/whiteboard';

  import { headColour } from './Connector.svelte';
  import type { RenderContext } from './context.ts';

  const { elements, ctx }: { elements: readonly Element[]; ctx: Pick<RenderContext, 'chosen' | 'tokenInk' | 'markerScope'> } = $props();

  /** A head is drawn for a medium line and scales with the line's width (`layout.line.medium`). */
  const scale = HEAD_VIEW.size / tokenLength('--layout-line-medium');
  const heads = $derived.by(() => {
    const out = new Map<string, { head: Exclude<Head, 'NONE'>; colour: string }>();
    for (const e of elements) {
      if (e.kind !== 'CONNECTOR') continue;
      const colour = headColour(e, ctx.chosen.has(e.id));
      for (const head of [e.start ?? 'NONE', e.end ?? 'ARROW']) if (head !== 'NONE') out.set(headId(head, colour), { head, colour });
    }
    return [...out.values()];
  });
</script>

{#each heads as m (headId(m.head, m.colour))}
  {@const drawn = HEAD_SHAPES[m.head]}
  <marker id={`${headId(m.head, m.colour)}${ctx.markerScope ?? ''}`} viewBox={HEAD_VIEW.box} refX="0" refY="0" markerWidth={scale} markerHeight={scale} markerUnits="strokeWidth" orient="auto-start-reverse">
    <path d={drawn.d} class="head" class:open={drawn.isOpen} class:bar={m.head === 'BAR'} class:chosen={m.colour === 'chosen'} style:color={ctx.tokenInk(m.colour)} />
  </marker>
{/each}

<style>
  .head { color: var(--text-secondary); fill: currentColor; }
  .head.open { fill: none; stroke: currentColor; stroke-width: var(--layout-line-medium); stroke-linecap: round; stroke-linejoin: round; }
  .head.bar { stroke-width: calc(2 * var(--layout-line-medium)); }
  .head.chosen { color: var(--accent-primary); }
</style>
