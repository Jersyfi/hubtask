<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A picture as itself, or its place and name while it cannot be shown; its caption below.
  import { outlinePath, turnTransform, type Element } from '@hubtask/whiteboard';

  import { t } from '../../../i18n/i18n.svelte.ts';

  import type { RenderContext } from './context.ts';
  import { CoverHold } from './coverhold.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
  const isInView = $derived(ctx.inView?.(e) ?? true);
  const href = $derived(ctx.cover(e.media_id, isInView));
  const isBroken = $derived(!href && ctx.coverBroken(e.media_id));
  // Both lights' answers are drawn; the root's theme shows one (FC-9), so a change of appearance reads nothing again.
  const plate = $derived(href ? ctx.plate?.(e.media_id) : undefined);
  // Leaving the stage, or taking another file, frees the place of the file it loaded (`CoverHold`).
  const hold = new CoverHold((id) => ctx.coverLoaded(id, 'left'));
  $effect(() => hold.follow(e.media_id));
  $effect(() => () => hold.leave());
</script>

<g class="card" class:chosen={ctx.chosen.has(e.id)} transform={turnTransform(e)}>
  {#if href}
    {#if plate && (plate.light || plate.dark)}
      <rect class="plate" x={e.x} y={e.y} width={e.width} height={e.height} aria-hidden="true"
        data-in-light={plate.light ? '' : undefined} data-in-dark={plate.dark ? '' : undefined} />
    {/if}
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

<style>
  /* The picture keeps its own colours under forced colours, so its plate keeps its token too (FC-11). */
  .plate { fill: var(--board-picture-plate); rx: var(--r-sm); ry: var(--r-sm); pointer-events: none; forced-color-adjust: none; }
  :global(:root[data-theme='dark']) .plate:not([data-in-dark]),
  :global(:root:not([data-theme='dark'])) .plate:not([data-in-light]) { display: none; }
</style>
