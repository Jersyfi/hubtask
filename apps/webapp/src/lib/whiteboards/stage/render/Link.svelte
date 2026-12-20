<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A web link's card: its host, its address and the way out.
  import { lines, linkHost, outlinePath, type Element } from '@hubtask/whiteboard';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import { isOpenable } from '../../openacts.ts';

  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<g class="card" class:chosen={ctx.chosen.has(e.id)} data-id={e.id}>
  <path d={outlinePath(e)} />
  <text x={e.x + 12} y={e.y + 24} class="words">{linkHost(e.url ?? '')}</text>
  <text x={e.x + 12} y={e.y + 46} class="key">{lines(e.url ?? '', e.width - 48, 11)[0] ?? ''}</text>
  <!-- In the embed nothing opens (`context.ts`), nor does an address that is not http or https:
       the arrow is drawn, not a link. -->
  {#if ctx.isInteractive !== false && isOpenable(e.url ?? '')}
    <a href={e.url} target="_blank" rel="noopener noreferrer" tabindex="-1" data-link-open aria-label={t('app.whiteboards.link_open', { host: linkHost(e.url ?? '') })}>
      <text x={e.x + e.width - 12} y={e.y + 24} text-anchor="end" class="open">↗</text>
    </a>
  {:else}
    <text x={e.x + e.width - 12} y={e.y + 24} text-anchor="end" class="open">↗</text>
  {/if}
</g>
