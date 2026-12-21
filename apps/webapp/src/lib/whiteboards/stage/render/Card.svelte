<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A card, never a copy (P-19), resolved for the reader: an entry's key, title, person, status and
  // tick; a page's icon and title; a board's glyph, title and how many objects it holds - what
  // `references:resolve` answers, and nothing more (`specification-client.md` §8.7).
  import { DrawnIcon, lozengeLook, tokenLength } from '@hubtask/design-system/components';
  import { outlinePath, type Element } from '@hubtask/whiteboard';

  import { initialsOf } from '../../../data/grants.ts';
  import { viewport } from '../../../frame/viewport.svelte.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import { cardKind, cardPath, cardState, cardStatus, titleLines } from '../../cards.ts';
  import { measurer } from '../measure.ts';

  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
  const target = $derived(ctx.card(e));
  const kind = $derived(cardKind(e));
  const reach = $derived(cardState(target));
  const tile = tokenLength('--sp-300');
  const glyph = tokenLength('--fs-100');
  /** A tile's and a state's corner (rule 15): a rect's `rx` takes no var(). */
  const round = tokenLength('--r-xs');
  /** The tick's box is the product's check box (`CheckMark`): its small radius. */
  const boxRound = tokenLength('--r-sm');
  /** The title's lines, measured again once when the fonts arrive, as the board's other words are. */
  const titleRows = $derived.by(() => {
    void ctx.fontEpoch?.();
    const title = target?.available ? target.title ?? '' : '';
    return kind === 'ENTRY'
      ? titleLines(title, e.width - 36, Math.floor((e.height - 76) / 18), { size: 14 }, measurer)
      : titleLines(title, e.width - 24 - tile - 12 - glyph - 8, 1, { size: 14, bold: true }, measurer);
  });
  /**
   * Under a finger the open mark is a link only where it is at least a target's size on the screen
   * (WCAG 2.5.8): smaller, a tap beside it was taken for it, so a tap there chooses the card, whose
   * bar's *Open*, Enter and a double tap open it. A mouse keeps the link at every zoom.
   */
  const isMarkLink = $derived(ctx.isInteractive !== false && (!viewport.isSpacious || (glyph + 8) * (ctx.zoom?.() ?? 1) >= tokenLength('--sp-300')));
  /** A page's icon is its own character where it has one; else the pages' glyph. */
  const pageIcon = $derived(kind === 'PAGE' && target?.icon ? target.icon : undefined);
</script>

<g class="card" class:chosen={ctx.chosen.has(e.id)} class:done={target?.completed} data-card-kind={kind.toLowerCase()} data-card-reach={reach} data-id={e.id}>
  {#if target?.available && target.title}<title>{target.title}</title>{:else if reach === 'trashed'}<title>{t('app.whiteboards.card_trashed')}</title>{/if}
  <path d={outlinePath(e)} />
  {#if target?.available && kind !== 'ENTRY'}
    <!-- A page's or a board's card: its tile, its title, and for a board how many objects it holds. -->
    <rect class={`card-top ${kind === 'PAGE' ? 'pages' : 'boards'}`} x={e.x} y={e.y} width={e.width} height="3" />
    <rect class={`card-tile ${kind === 'PAGE' ? 'pages' : 'boards'}`} x={e.x + 12} y={e.y + 14} width={tile} height={tile} rx={round} />
    {#if pageIcon}
      <text x={e.x + 12 + tile / 2} y={e.y + 14 + tile / 2 + 5} text-anchor="middle" class="card-emoji">{pageIcon}</text>
    {:else}
      <g transform={`translate(${e.x + 12 + tile / 2} ${e.y + 14 + tile / 2})`} class={`card-glyph ${kind === 'PAGE' ? 'pages' : 'boards'}`}><DrawnIcon name={kind === 'PAGE' ? 'book-open' : 'frame'} side="--fs-100" /></g>
    {/if}
    {#each titleRows as row, i (i)}
      <text x={e.x + 20 + tile} y={e.y + 31} class="words title">{row}</text>
    {/each}
    {#if kind === 'WHITEBOARD'}
      <text x={e.x + 20 + tile} y={e.y + 56} class="key count">{t('app.whiteboards.objects', { count: String(target.element_count ?? 0) })}</text>
    {/if}
    {#snippet mark()}<g transform={`translate(${e.x + e.width - 12 - glyph / 2} ${e.y + 14 + tile / 2})`} class="open-mark"><rect x={-glyph / 2 - 4} y={-glyph / 2 - 4} width={glyph + 8} height={glyph + 8} class="open-hit" /><DrawnIcon name="external-link" side="--fs-100" /></g>{/snippet}
    {#if isMarkLink}<a
      href={cardPath(e)}
      tabindex="-1"
      onpointerdown={(event) => { if (!event.shiftKey) event.stopPropagation(); }}
      onclick={(event) => { if (event.ctrlKey || event.metaKey) return; event.preventDefault(); if (!event.shiftKey) ctx.openCard(e); }}
      aria-label={t('app.whiteboards.card_open', { title: target.title ?? '' })}
    >{@render mark()}</a>{:else if ctx.isInteractive !== false}{@render mark()}{/if}
  {:else if target?.available}
    {@const status = cardStatus(target, t)}
    {@const state = status.label}
    {@const person = target.assignee_id ? ctx.personName(target.assignee_id) : ''}
    <!-- A note made a task is that task, live: key, person, status and tick (W-6). The key opens it; a
         press on it starts no gesture, whose pointer capture would take the click. With Shift the
         press is the board's, as on a web link's ↗ and a file's mark: it chooses, and nothing opens. -->
    <rect class="card-top" x={e.x} y={e.y} width={e.width} height="3" />
    {#if ctx.isInteractive !== false}<a
      href={cardPath(e)}
      tabindex="-1"
      onpointerdown={(event) => { if (!event.shiftKey) event.stopPropagation(); }}
      onclick={(event) => { if (event.ctrlKey || event.metaKey) return; event.preventDefault(); if (!event.shiftKey) ctx.openCard(e); }}
      aria-label={t('app.whiteboards.card_open', { title: target.title ?? '' })}
    ><text x={e.x + 12} y={e.y + 24} class="key open-key">{target.key ?? '↗'}</text></a>{:else}<text x={e.x + 12} y={e.y + 24} class="key">{target.key ?? ''}</text>{/if}
    {#each titleRows as row, i (i)}
      <text x={e.x + 12} y={e.y + 48 + i * 18} class="words">{row}</text>
    {/each}
    {#if target.assignee_id}
      <g class="person" data-card-person={target.assignee_id}>
        <title>{person}</title>
        <circle cx={e.x + e.width - 22} cy={e.y + 19} r="10" />
        <text x={e.x + e.width - 22} y={e.y + 22.5} text-anchor="middle">{initialsOf(person)}</text>
      </g>
    {/if}
    <g class={`state ${status.category}`} data-tone={lozengeLook('category', status.state).tone}>
      <rect class="state-fill" x={e.x + 42} y={e.y + e.height - 33} width={Math.min(e.width - 54, 16 + state.length * 7.5)} height="20" rx={round} />
      <text class="state-word" x={e.x + 50} y={e.y + e.height - 19}>{state}</text>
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
        <!-- The radius is the rect's attribute, which every engine reads; as a style property it is not. -->
        <rect x={e.x + 12} y={e.y + e.height - 33} width="20" height="20" rx={boxRound} />
        {#if target.completed}<path d={`M${e.x + 17} ${e.y + e.height - 23}l3.5 3.5 7-7`} />{/if}
      </g>
    {/if}
  {:else if reach === 'pending'}
    <!-- No answer yet, or its read failed (offline the device's copy answers instead): the card's
         kind without words - its glyph, and quiet bars where its words will stand, as a covered
         note's words are drawn. -->
    <rect class={`card-top ${kind === 'PAGE' ? 'pages' : kind === 'WHITEBOARD' ? 'boards' : ''}`} x={e.x} y={e.y} width={e.width} height="3" />
    {#if kind !== 'ENTRY'}
      <rect class={`card-tile ${kind === 'PAGE' ? 'pages' : 'boards'}`} x={e.x + 12} y={e.y + 14} width={tile} height={tile} rx={round} />
      <g transform={`translate(${e.x + 12 + tile / 2} ${e.y + 14 + tile / 2})`} class={`card-glyph ${kind === 'PAGE' ? 'pages' : 'boards'}`}><DrawnIcon name={kind === 'PAGE' ? 'book-open' : 'frame'} side="--fs-100" /></g>
      <rect class="card-placeholder" x={e.x + 20 + tile} y={e.y + 31 - 10.5} width={Math.max(0, (e.width - 24 - tile - 12 - glyph - 8) * 0.7)} height="7" />
    {:else}
      <g transform={`translate(${e.x + 12 + glyph / 2} ${e.y + 19})`} class="card-glyph entries"><DrawnIcon name="square-check" side="--fs-100" /></g>
      <rect class="card-placeholder" x={e.x + 20 + glyph} y={e.y + 24 - 9} width="48" height="6" />
      {#each [0.85, 0.55].slice(0, Math.max(1, Math.floor((e.height - 76) / 18))) as part, i (i)}
        <rect class="card-placeholder" x={e.x + 12} y={e.y + 48 + i * 18 - 10.5} width={(e.width - 36) * part} height="7" />
      {/each}
    {/if}
  {:else if reach === 'trashed'}
    <g transform={`translate(${e.x + 12 + glyph / 2} ${e.y + 25})`} class="card-glyph quiet"><DrawnIcon name="trash" side="--fs-100" /></g>
    <text x={e.x + 20 + glyph} y={e.y + 30} class="words quiet">{t('app.whiteboards.card_trashed')}</text>
  {:else}
    <text x={e.x + 12} y={e.y + 30} class="words quiet">{t('app.whiteboards.card_unavailable')}</text>
  {/if}
</g>
