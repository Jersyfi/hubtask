<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A picture as itself, or its place and name while it cannot be shown; its caption below.
  import { outlinePath, turnTransform, type Element } from '@hubtask/whiteboard';

  import { t } from '../../../i18n/i18n.svelte.ts';

  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
  const isInView = $derived(ctx.inView?.(e) ?? true);
  const href = $derived(ctx.cover(e.media_id, isInView));
  const isBroken = $derived(!href && ctx.coverBroken(e.media_id));
  // Leaving the stage, or taking another file, frees the place of the file it loaded: the id is
  // read here, since the cleanup runs after the object already names the next one. Only the id is
  // followed: the object arrives anew with every change of the board, and a place freed then was
  // given again to the same element, whose load or failure had already been said.
  const mediaId = $derived(e.media_id);
  $effect(() => {
    const id = mediaId;
    return () => ctx.coverLoaded(id, 'left');
  });
</script>

<g class="card" class:chosen={ctx.chosen.has(e.id)} transform={turnTransform(e)}>
  {#if href}
    <image {href} x={e.x} y={e.y} width={e.width} height={e.height} preserveAspectRatio="xMidYMid meet"
      onload={() => ctx.coverLoaded(e.media_id, 'loaded')} onerror={() => ctx.coverLoaded(e.media_id, 'failed')}>
      <title>{ctx.wordsOf(e)}</title>
    </image>
  {:else}
    <path d={outlinePath(e)} class="pending" class:broken={isBroken} />
    <!-- A picture waiting for its turn has no record yet: its place says nothing until it does. -->
    <text x={e.x + 12} y={e.y + 24} class="key">{ctx.fileName(e.media_id) ?? (isBroken ? t('app.whiteboards.card_unavailable') : '')}</text>
    {#if isBroken}<text x={e.x + 12} y={e.y + 44} class="key broken">{t('app.whiteboards.picture_broken')}</text>{/if}
  {/if}
  {#if e.text}<text x={e.x} y={e.y + e.height + 18} class="words">{e.text}</text>{/if}
</g>
