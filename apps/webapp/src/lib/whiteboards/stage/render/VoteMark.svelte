<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An object's votes at its top corner, at the screen's size (§10.2, scene session), beside the
  // corner's handle while the object is chosen: everyone's
  // count on the accent; while a vote shown at the end runs, the person's own as "✓ yours" on the
  // raised surface with an accent edge.
  import { DrawnIcon, tokenLength } from '@hubtask/design-system/components';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import { measurer } from '../measure.ts';

  interface Props {
    x: number;
    y: number;
    zoom: number;
    count: number;
    isOwn: boolean;
    /** The object is chosen: the mark ends before its corner's handle, so both stay whole. */
    isBesideHandle?: boolean;
  }

  const { x, y, zoom, count, isOwn, isBesideHandle = false }: Props = $props();
  const handle = tokenLength('--layout-handle');
  const size = tokenLength('--fs-075');
  const height = tokenLength('--sp-300');
  const pad = tokenLength('--sp-100');
  const gap = tokenLength('--sp-050');
  const words = $derived(isOwn ? t('app.whiteboards.vote_mine', { count }) : String(count));
  const glyph = $derived(isOwn ? size : 0);
  const width = $derived(Math.max(height, measurer.width(words, { size, bold: true }) + 2 * pad + (isOwn ? glyph + gap : 0)));
</script>

<g class="votes" class:mine={isOwn} transform={`translate(${x} ${y}) scale(${1 / zoom})${isBesideHandle ? ` translate(${-(width / 2 + handle / 2 + gap)} 0)` : ''}`} role="img" aria-label={t(isOwn ? 'app.whiteboards.votes_mine' : 'app.whiteboards.votes_on', { count })} data-board-votes={isOwn ? 'mine' : 'all'}>
  <rect x={-width / 2} y={-height / 2} width={width} height={height} rx={height / 2} />
  {#if isOwn}<g transform={`translate(${-width / 2 + pad + glyph / 2} 0)`}><DrawnIcon name="check" class="vote-check" /></g>{/if}
  <text x={isOwn ? -width / 2 + pad + glyph + gap : 0} y={size * 0.35} text-anchor={isOwn ? 'start' : 'middle'} font-size={size}>{words}</text>
</g>

<style>
  .votes rect { fill: var(--accent-primary); }
  .votes text { fill: var(--text-inverse); font-weight: var(--fw-bold); }
  .votes.mine rect { fill: var(--bg-raised); stroke: var(--accent-primary); stroke-width: var(--bw-ring); }
  .votes.mine text, .votes.mine :global(.vote-check) { fill: none; color: var(--text-brand); }
  .votes.mine text { fill: var(--text-brand); }
  .votes :global(.vote-check) { stroke-width: 2.5; }
</style>
