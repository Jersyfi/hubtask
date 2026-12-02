<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An entry's card, never a copy (P-19): key, title, person, status and tick, resolved for the reader.
  import { lines, outlinePath, type Element } from '@hubtask/whiteboard';

  import { initialsOf } from '../../../data/grants.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';

  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
  const target = $derived(ctx.card(e));
</script>

<g class="card" class:chosen={ctx.chosen.has(e.id)} class:done={target?.completed}>
  <path d={outlinePath(e)} />
  {#if target?.available}
    {@const state = target.status_name ?? t(`app.whiteboards.card_state_${(target.status_category ?? (target.completed ? 'DONE' : 'TODO')).toLowerCase()}`)}
    {@const person = target.assignee_id ? ctx.personName(target.assignee_id) : ''}
    <!-- A note made a task is that task, live: key, person, status and tick (W-6). The key opens it. -->
    <rect class="card-top" x={e.x} y={e.y} width={e.width} height="3" />
    {#if ctx.isInteractive !== false}<a
      href={`/items/${target.id}`}
      onclick={(event) => { event.preventDefault(); ctx.openEntry(target.id); }}
      aria-label={t('app.whiteboards.card_open', { title: target.title ?? '' })}
    ><text x={e.x + 12} y={e.y + 24} class="key open-key">{target.key ?? '↗'}</text></a>{:else}<text x={e.x + 12} y={e.y + 24} class="key">{target.key ?? ''}</text>{/if}
    {#each lines(target.title ?? '', e.width - 36, 14).slice(0, Math.max(1, Math.floor((e.height - 76) / 18))) as row, i (i)}
      <text x={e.x + 12} y={e.y + 48 + i * 18} class="words">{row}</text>
    {/each}
    {#if target.assignee_id}
      <g class="person" data-card-person={target.assignee_id}>
        <title>{person}</title>
        <circle cx={e.x + e.width - 22} cy={e.y + 19} r="10" />
        <text x={e.x + e.width - 22} y={e.y + 22.5} text-anchor="middle">{initialsOf(person)}</text>
      </g>
    {/if}
    <g class={`state ${(target.status_category ?? (target.completed ? 'DONE' : 'TODO')).toLowerCase()}`}>
      <rect x={e.x + 42} y={e.y + e.height - 33} width={Math.min(e.width - 54, 16 + state.length * 7.5)} height="20" rx="4" />
      <text x={e.x + 50} y={e.y + e.height - 19}>{state}</text>
    </g>
    {#if ctx.isWritable}
      <g
        role="checkbox"
        aria-checked={target.completed ?? false}
        aria-label={t('app.whiteboards.card_tick', { title: target.title ?? '' })}
        tabindex="-1"
        class="tick"
        class:done={target.completed}
        onpointerdown={(event) => { event.stopPropagation(); ctx.tick(e); }}
        onkeydown={(event) => { if (event.key === ' ') ctx.tick(e); }}
      >
        <rect x={e.x + 12} y={e.y + e.height - 34} width="22" height="22" rx="4" />
        {#if target.completed}<text x={e.x + 23} y={e.y + e.height - 17} text-anchor="middle">✓</text>{/if}
      </g>
    {/if}
  {:else}
    <text x={e.x + 12} y={e.y + 30} class="words quiet">{t('app.whiteboards.card_unavailable')}</text>
  {/if}
</g>
