<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A collection of one level whose work stands in other places (scene #s8, UC-WRK-48 check 3): each
  // entry with its status, its progress from its parts and the hubs its parts stand in, unfolding
  // into the parts with their place. Progress and the hubs come from the server, for this reader
  // (`expand=progress,parts_in`): a hub the reader may not open is counted, never named. The
  // device's copy does not hold the list, so offline it says it needs a connection (clients.md §5).
  import { untrack } from 'svelte';

  import { Icon, LoadMore, ProductTile, ProgressBar, Skeleton, StateLozenge, progressOf, type IconName } from '@hubtask/design-system/components';
  import type { WorkItem } from '@hubtask/sync-engine';

  import { entryTypes } from '../data/entrytypes.svelte.ts';
  import { resource } from '../data/resource.svelte.ts';
  import FailureState from '../frame/FailureState.svelte';
  import { workflows } from '../data/workflows.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import ContainerMark from '../workspace/ContainerMark.svelte';
  import { entryStateOf } from './entrystate.ts';
  import PartsList from './PartsList.svelte';
  import { entryMark, shapeIcon } from './viewshow.ts';

  interface Page {
    readonly data?: readonly WorkItem[];
    readonly page?: { readonly has_more?: boolean };
  }

  interface Props {
    collectionId: string;
    /** The one level the collection holds, by the reader's names, symbol and colour. */
    look?: { readonly name: string; readonly icon: IconName; readonly colorToken?: string };
    /** A level's symbol and colour by its key, for the parts. */
    lookOf?: (level: string | undefined) => { readonly icon: IconName; readonly colorToken?: string } | undefined;
    onnavigate?: (path: string) => void;
    /** *Show what is inside*: every entry with parts stands unfolded. */
    isExpanded?: boolean;
  }

  const { collectionId, look, lookOf, onnavigate, isExpanded = false }: Props = $props();

  const page = resource<Page>({ path: untrack(() => `/items?collection_id=${encodeURIComponent(collectionId)}&expand=progress,parts_in`) });
  // A row wears its type's mark (`entryMark`), so the types are read.
  $effect(() => untrack(() => entryTypes.open()));
  const rows = $derived(page.state.status === 'ready' ? (page.state.data.data ?? []) : []);
  const failure = $derived(page.state.status === 'failed' ? renderProblem(page.state.error, messages) : undefined);
  const hasMore = $derived(page.state.status === 'ready' && (page.state.data.page?.has_more ?? false));
  $effect(() => untrack(() => workflows.open()));

  let unfolded = $state<string[]>([]);
  $effect(() => {
    const all = isExpanded;
    unfolded = all ? untrack(() => rows.filter((row) => (row.parts_in?.hubs.length ?? 0) + (row.parts_in?.others ?? 0) > 0).map((row) => row.id)) : [];
  });
  const toggle = (id: string) => (unfolded = unfolded.includes(id) ? unfolded.filter((each) => each !== id) : [...unfolded, id]);

  let isReadingMore = $state(false);
  async function readMore() {
    isReadingMore = true;
    try {
      await page.loadMore();
    } finally {
      isReadingMore = false;
    }
  }
</script>

{#if page.state.status === 'idle' || page.state.status === 'loading'}
  <div aria-busy="true"><Skeleton lines={4} /></div>
{:else if failure}
  <FailureState problem={failure} onRetry={() => void page.refresh()} />
{:else if rows.length === 0}
  <p class="empty">{t('app.level.portfolio_empty')}</p>
{:else}
  <div class="table">
    <div class="head">
      <span>{look?.name ?? t('app.list.col_title')}</span>
      <span>{t('app.level.portfolio_status')}</span>
      <span>{t('app.level.portfolio_progress')}</span>
      <span>{t('app.level.portfolio_parts_in')}</span>
    </div>
    <ul class="rows">
      {#each rows as row (row.id)}
        {@const state = entryStateOf(row, t)}
        {@const counted = row.progress}
        {@const figures = counted ? t('app.view.progress', { done: String(counted.done), total: String(counted.total) }) : undefined}
        {@const bar = counted ? progressOf(counted.done, counted.total) : undefined}
        {@const isOpen = unfolded.includes(row.id)}
        {@const hasParts = (row.parts_in?.hubs.length ?? 0) + (row.parts_in?.others ?? 0) > 0}
        {@const mark = entryMark(entryTypes.all, row, look)}
        <li>
          <div class="row">
            <span class="title">
              {#if hasParts}
                <button
                  type="button"
                  class="twist"
                  aria-expanded={isOpen}
                  aria-label={t(isOpen ? 'app.entries.collapse' : 'app.entries.expand', { title: row.title })}
                  onclick={() => toggle(row.id)}><Icon name={isOpen ? 'chevron-down' : 'chevron-right'} size="sm" /></button
                >
              {:else}
                <span class="gap" aria-hidden="true"></span>
              {/if}
              {#if mark?.colorToken}<ProductTile icon={mark.icon} color={mark.colorToken} size="sm" />{:else}<span class="mark" aria-hidden="true"><Icon name={mark?.icon ?? shapeIcon(row.type)} size="sm" /></span>{/if}
              <a
                href={`/items/${row.id}`}
                onclick={(event) => {
                  if (!onnavigate || event.metaKey || event.ctrlKey || event.shiftKey) return;
                  event.preventDefault();
                  onnavigate(`/items/${row.id}`);
                }}>{row.title}</a
              >
            </span>
            <span class="status"><StateLozenge shape="round" label={state.label} tone={state.tone} /></span>
            <span class="progress">
              {#if bar && figures}
                <span class="meter" data-done={bar.isDone ? '' : undefined}><ProgressBar label={figures} value={bar.percent} size="sm" /></span>
                <span class="figures" aria-hidden="true">{figures}</span>
              {/if}
            </span>
            <span class="hubs">
              {#each row.parts_in?.hubs ?? [] as hub (hub.id)}
                <span class="hub"><ContainerMark look={{ type: 'HUB', icon: hub.icon, color_token: hub.color_token }} size="xs" hasDefaultTile />{hub.name}</span>
              {/each}
              {#if (row.parts_in?.others ?? 0) > 0}
                <span class="others">{t('app.level.portfolio_others', { count: String(row.parts_in?.others ?? 0) })}</span>
              {/if}
            </span>
          </div>
          {#if isOpen}
            <PartsList itemId={row.id} {lookOf} {onnavigate} isNested />
          {/if}
        </li>
      {/each}
    </ul>
  </div>
  {#if hasMore}
    <LoadMore label={t('app.level.portfolio_more')} hasMore isBusy={isReadingMore} onLoadMore={() => void readMore()} />
  {/if}
{/if}

<style>
  .table {
    overflow: hidden;
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-surface);
  }
  .rows { margin: 0; padding: 0; list-style: none; }
  .rows > li { border-block-start: var(--bw-hairline) solid var(--border-subtle); }

  /* #s8's columns, the same as a part's (`PartsList`): the entry, its status, its progress, its hubs. */
  .head,
  .row {
    display: grid;
    grid-template-columns: minmax(0, 1.5fr) var(--layout-field-xs) var(--layout-field-sm) minmax(0, 1fr);
    align-items: center;
    gap: var(--sp-150);
    padding-inline: var(--sp-150);
  }
  .head {
    min-block-size: var(--sp-400);
    background: var(--bg-surface-hover);
    color: var(--text-subtle);
    font-size: var(--fs-050);
    font-weight: var(--fw-semibold);
    text-transform: uppercase;
  }
  .row { min-block-size: var(--sp-500); padding-block: var(--sp-050); font-size: var(--fs-090); }
  .rows :global(.parts) { padding-inline: var(--sp-150); }
  .rows :global(.parts .part:first-child) { border-block-start: var(--bw-hairline) solid var(--border-subtle); }

  .title { display: flex; align-items: center; gap: var(--sp-100); min-inline-size: 0; }
  .title a {
    min-inline-size: 0;
    overflow: hidden;
    border-radius: var(--r-sm);
    color: var(--text-primary);
    font-weight: var(--fw-semibold);
    text-decoration: none;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .title a:hover { text-decoration: underline; }
  .title a:focus-visible,
  .twist:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  .twist {
    display: inline-flex;
    flex: none;
    padding: 0;
    border: 0;
    border-radius: var(--r-sm);
    background: transparent;
    color: var(--text-subtle);
    cursor: pointer;
  }
  .twist:hover { color: var(--text-primary); }
  .gap { flex: none; inline-size: var(--sp-200); }
  .mark { display: inline-flex; flex: none; color: var(--text-subtle); }

  .progress { display: flex; align-items: center; gap: var(--sp-100); min-inline-size: 0; }
  .meter { display: inline-flex; flex: none; inline-size: var(--layout-field-xs); }
  .meter :global(.progress) { flex: 1 1 auto; }
  /* The track is the hairline's colour: on a surface, dark's recess is the surface itself. */
  .meter :global(.bar) { block-size: calc(var(--sp-050) + var(--sp-025)); background: var(--border-subtle); }
  .meter :global(progress.bar::-webkit-progress-bar) { background: var(--border-subtle); }
  .meter[data-done] :global(.bar::-webkit-progress-value) { background: var(--status-success-accent); }
  .meter[data-done] :global(.bar::-moz-progress-bar) { background: var(--status-success-accent); }
  .figures {
    color: var(--text-subtle);
    font-family: var(--font-mono);
    font-size: var(--fs-050);
    font-weight: var(--fw-medium);
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  .hubs { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050) var(--sp-150); min-inline-size: 0; }
  .hub,
  .others { display: inline-flex; align-items: center; gap: var(--sp-050); color: var(--text-secondary); font-size: var(--fs-075); white-space: nowrap; }
  .others { color: var(--text-subtle); white-space: normal; }

  .empty { inline-size: 100%; margin: 0; padding-block: var(--sp-300); color: var(--text-secondary); font-size: var(--fs-090); text-align: center; }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .head { display: none; }
    .row { grid-template-columns: auto minmax(0, 1fr); row-gap: var(--sp-050); padding-block: var(--sp-100); }
    .title,
    .hubs { grid-column: 1 / -1; }
  }
</style>
