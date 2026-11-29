<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An object from a newer Hubtask: its place, never its members (specification-client.md §3.4).
  // The board and a page's embed both draw it here, so it carries its own look.
  import type { Element } from '@hubtask/whiteboard';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: Pick<RenderContext, 'chosen'> } = $props();
</script>

<g class="object unknown" class:chosen={ctx.chosen.has(e.id)} class:locked={e.locked} data-unknown-kind={e.kind}>
  <rect class="place" x={e.x} y={e.y} width={Math.max(0, e.width)} height={Math.max(0, e.height)} />
  <text x={e.x + 12} y={e.y + 24} class="words quiet">{t('app.whiteboards.kind_unknown')}</text>
</g>

<style>
  .place { fill: none; stroke: var(--border-default); stroke-dasharray: 4 4; }
  .words { fill: var(--text-primary); font-size: var(--fs-100); }
</style>
