<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An entry's parts in other places (UC-WRK-48 check 3, scenes #s7 and #s8): each part's title as
  // a link, its status, its own progress for this reader and its place, *Hub › Collection*. The
  // server answers only the parts whose collection the reader may read (`listEntryParts`), so
  // nothing here decides who sees what. A page that says more arrives through `LoadMore`.
  import { untrack } from 'svelte';

  import { FoldingSection, Icon, LoadMore, ProductTile, ProgressBar, StateLozenge, progressOf, type IconName } from '@hubtask/design-system/components';
  import type { WorkItem } from '@hubtask/sync-engine';

  import { containers } from '../data/containers.svelte.ts';
  import { resource } from '../data/resource.svelte.ts';
  import { boardShapeIn, statusLabel, workflows } from '../data/workflows.svelte.ts';
  import { t } from '../i18n/i18n.svelte.ts';
  import { groupTone } from '../servicedesk/queues.ts';
  import ContainerMark from '../workspace/ContainerMark.svelte';
  import { shapeIcon } from './viewshow.ts';

  interface PartsPage {
    readonly data?: readonly WorkItem[];
    readonly page?: { readonly has_more?: boolean };
  }

  interface Props {
    itemId: string;
    /** A level's symbol and colour by its key, as the reader's places name it. */
    lookOf?: (level: string | undefined) => { readonly icon: IconName; readonly colorToken?: string } | undefined;
    onnavigate?: (path: string) => void;
    /** Given, the parts stand in a section of the entry's main column under this heading (#s7). */
    section?: { readonly id: string; readonly title: string };
    /** The entry's progress where it stands over its parts alone: the section's bar and count. */
    progress?: { readonly done: number; readonly total: number };
    /** Each row stands one step in, under the entry whose parts these are (#s8). */
    isNested?: boolean;
  }

  const { itemId, lookOf, onnavigate, section, progress, isNested = false }: Props = $props();

  const page = resource<PartsPage>({ path: untrack(() => `/items/${itemId}/parts`) });
  const parts = $derived(page.state.status === 'ready' ? (page.state.data.data ?? []) : []);
  const hasMore = $derived(page.state.status === 'ready' && (page.state.data.page?.has_more ?? false));

  // The places the parts stand in, and their hubs, read as the trail reads its own. Keyed by the
  // ids as text: a read that arrives changes the store, and a fresh array would subscribe again.
  const collectionKey = $derived([...new Set(parts.map((part) => part.collection_id ?? ''))].filter(Boolean).sort().join(' '));
  $effect(() => openEach(collectionKey));
  const hubKey = $derived(
    [...new Set(collectionKey.split(' ').map((id) => (id ? (containers.find(id)?.parent_id ?? '') : '')))].filter(Boolean).sort().join(' '),
  );
  $effect(() => openEach(hubKey));
  function openEach(key: string): () => void {
    const closers = untrack(() => key.split(' ').filter(Boolean).map((id) => containers.openSingle(id)));
    return () => closers.forEach((close) => close());
  }
  $effect(() => untrack(() => workflows.open()));

  function placeOf(part: WorkItem) {
    const collection = part.collection_id ? containers.find(part.collection_id) : undefined;
    const hub = collection?.parent_id ? containers.find(collection.parent_id) : undefined;
    return { hub, name: collection && hub ? `${hub.name} › ${collection.name}` : collection?.name };
  }
  function stateOf(part: WorkItem): { readonly label: string; readonly tone: 'success' | 'info' | 'neutral' } {
    const hubId = part.collection_id ? (containers.find(part.collection_id)?.parent_id ?? undefined) : undefined;
    const workflow = part.collection_id ? boardShapeIn(workflows.list, part.collection_id, hubId) : undefined;
    const status = part.status ? workflow?.statuses.find((each) => each.key === part.status) : undefined;
    if (status) return { label: statusLabel(status, t), tone: groupTone(status.category) };
    return part.completion?.is_completed ? { label: t('app.view.done'), tone: 'success' } : { label: t('app.view.open'), tone: 'info' };
  }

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

{#snippet rows()}
  <ul class="parts" data-nested={isNested ? '' : undefined}>
    {#each parts as part (part.id)}
      {@const look = lookOf?.(part.level)}
      {@const place = placeOf(part)}
      {@const state = stateOf(part)}
      {@const progress = part.progress && part.progress.total > 0 ? progressOf(part.progress.done, part.progress.total) : undefined}
      {@const figures = part.progress ? t('app.view.progress', { done: String(part.progress.done), total: String(part.progress.total) }) : undefined}
      <li class="part">
        <span class="title">
          {#if look?.colorToken}<ProductTile icon={look.icon} color={look.colorToken} size="sm" />{:else}<span class="mark" aria-hidden="true"><Icon name={look?.icon ?? shapeIcon(part.type)} size="sm" /></span>{/if}
          <a
            href={`/items/${part.id}`}
            onclick={(event) => {
              if (!onnavigate || event.metaKey || event.ctrlKey || event.shiftKey) return;
              event.preventDefault();
              onnavigate(`/items/${part.id}`);
            }}>{part.title}</a
          >
        </span>
        <span class="status"><StateLozenge shape="round" label={state.label} tone={state.tone} /></span>
        <span class="progress">
          {#if progress && figures}
            <span class="meter" data-done={progress.isDone ? '' : undefined}><ProgressBar label={figures} value={progress.percent} size="sm" /></span>
            <span class="figures" aria-hidden="true">{figures}</span>
          {/if}
        </span>
        <span class="place">
          {#if place.hub}<ContainerMark look={place.hub} size="xs" hasDefaultTile />{/if}
          {#if place.name}<span class="place-name">{place.name}</span>{/if}
        </span>
      </li>
    {/each}
  </ul>
  {#if hasMore}
    <LoadMore label={t('app.level.parts_more')} hasMore isBusy={isReadingMore} onLoadMore={() => void readMore()} />
  {/if}
{/snippet}

{#if parts.length > 0}
  {#if section}
    <FoldingSection
      id={section.id}
      title={section.title}
      count={progress ? t('app.view.progress', { done: String(progress.done), total: String(progress.total) }) : hasMore ? undefined : String(parts.length)}
      {progress}
    >
      {#snippet children()}{@render rows()}{/snippet}
    </FoldingSection>
  {:else}
    {@render rows()}
  {/if}
{/if}

<style>
  .parts { display: flex; flex-direction: column; margin: 0; padding: 0; list-style: none; }

  /* #s8's columns: the part, its status, its progress, its place; a phone stacks them. */
  .part {
    display: grid;
    grid-template-columns: minmax(0, 1.5fr) var(--layout-field-xs) var(--layout-field-sm) minmax(0, 1fr);
    align-items: center;
    gap: var(--sp-150);
    min-block-size: var(--sp-500);
    padding-block: var(--sp-050);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
    font-size: var(--fs-090);
  }
  .part:last-child { border-block-end: 0; }
  .parts[data-nested] .part { padding-inline-start: var(--sp-300); }

  .title { display: flex; align-items: center; gap: var(--sp-100); min-inline-size: 0; }
  .title a {
    min-inline-size: 0;
    overflow: hidden;
    border-radius: var(--r-sm);
    color: var(--text-primary);
    text-decoration: none;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .title a:hover { text-decoration: underline; }
  .title a:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  .mark { display: inline-flex; flex: none; color: var(--text-subtle); }

  .progress { display: flex; align-items: center; gap: var(--sp-100); min-inline-size: 0; }
  .meter { display: inline-flex; flex: none; inline-size: var(--layout-field-xs); }
  .meter :global(.progress) { flex: 1 1 auto; }
  .meter :global(.bar) { block-size: calc(var(--sp-050) + var(--sp-025)); background: var(--bg-recess); }
  .meter :global(progress.bar::-webkit-progress-bar) { background: var(--bg-recess); }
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

  .place { display: inline-flex; align-items: center; gap: var(--sp-050); min-inline-size: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .place-name { min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .part { grid-template-columns: auto minmax(0, 1fr); row-gap: var(--sp-050); padding-block: var(--sp-100); }
    .title,
    .place { grid-column: 1 / -1; }
  }
</style>
