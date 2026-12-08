<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An entry chosen from anywhere the reader can see: one search across every collection
  // (UC-PLN-01 check 1), for drawing a link and for mentioning an entry in a text. What it offers
  // is what search answers, so an entry out of the reader's sight is never offered (check 4).
  //
  // **The search is the full-text one, by `POST`** (`search.peek`): the words are the reader's
  // content and never travel in a URL. A later answer wins over an earlier one by generation, for
  // the reason the search screen gives - typing narrows several times a second.

  import { untrack } from 'svelte';

  import { Input, RadioItem, Spinner } from '@hubtask/design-system/components';
  import type { WorkItem } from '@hubtask/sync-engine';

  import { containers } from '../data/containers.svelte.ts';
  import { search } from '../data/search.svelte.ts';
  import { t } from '../i18n/i18n.svelte.ts';

  interface Props {
    /** Entries not to offer: the entry itself, and what it is already linked to. */
    excluded?: ReadonlySet<string>;
    /**
     * What narrows the search, in the item query's grammar. With one, the candidates are offered
     * before a word is typed - a filtered search without words is a work list.
     */
    filter?: unknown;
    /** Whether a hit may be offered at all, beyond `excluded`. */
    offers?: (item: WorkItem) => boolean;
    /** The field's name and hint, where the picker looks for something narrower than any entry. */
    label?: string;
    hint?: string;
    /** The entry chosen, or none while nothing is. */
    chosen?: WorkItem;
    /** Each candidate names its *Hub › Collection*: where same titles stand in several places. */
    showsPlace?: boolean;
    /**
     * Whether a press acts at once - sets the parent, writes the field - rather than choosing for a
     * button beside the picker. Acting, the hits are buttons; choosing, they are one radio group,
     * so a reader hears which is chosen and the arrows walk them.
     */
    isAction?: boolean;
    onchoose: (item: WorkItem | undefined) => void;
  }

  const { excluded = new Set(), filter, offers = () => true, label, hint, chosen, showsPlace = false, isAction = false, onchoose }: Props = $props();
  const uid = $props.id();

  const LIMIT = 8;

  let term = $state('');
  let hits = $state<readonly WorkItem[]>([]);
  let isSearching = $state(false);
  /** Whether an answer arrived: a narrowed picker says *nothing found* only after one. */
  let hasAnswered = $state(false);
  let generation = 0;

  async function ask(value: string) {
    term = value;
    onchoose(undefined);
    generation += 1;
    const mine = generation;
    if (value.trim() === '' && filter === undefined) {
      hits = [];
      isSearching = false;
      return;
    }
    isSearching = true;
    try {
      const found = await search.peek({ q: value, ...(filter === undefined ? {} : { filter }) }, LIMIT + excluded.size);
      if (mine !== generation) return;
      hits = found.filter((hit) => !excluded.has(hit.id) && offers(hit)).slice(0, LIMIT);
      hasAnswered = true;
    } catch {
      if (mine === generation) hits = [];
    } finally {
      if (mine === generation) isSearching = false;
    }
  }
  // The candidates' places, read as the trail reads its own; keyed by the ids as text, so a read
  // that arrives does not subscribe again.
  const collectionKey = $derived(showsPlace ? [...new Set(hits.map((hit) => hit.collection_id ?? ''))].filter(Boolean).sort().join(' ') : '');
  $effect(() => openEach(collectionKey));
  const hubKey = $derived(
    [...new Set(collectionKey.split(' ').map((id) => (id ? (containers.find(id)?.parent_id ?? '') : '')))].filter(Boolean).sort().join(' '),
  );
  $effect(() => openEach(hubKey));
  function openEach(key: string): () => void {
    const closers = untrack(() => key.split(' ').filter(Boolean).map((id) => containers.openSingle(id)));
    return () => closers.forEach((close) => close());
  }
  function placeOf(hit: WorkItem): string | undefined {
    const collection = hit.collection_id ? containers.find(hit.collection_id) : undefined;
    const hub = collection?.parent_id ? containers.find(collection.parent_id) : undefined;
    return collection && hub ? `${hub.name} › ${collection.name}` : collection?.name;
  }

  // A narrowed picker offers its candidates at once; the plain one waits for words.
  $effect(() => {
    if (filter !== undefined) untrack(() => void ask(''));
  });
</script>

<div class="picker">
  <Input
    label={label ?? t('app.links.search')}
    hint={hint ?? t('app.links.search_hint')}
    value={term}
    oninput={(event) => void ask((event.currentTarget as HTMLInputElement).value)}
  />
  {#if isSearching}
    <p class="quiet"><Spinner label={t('app.links.searching')} /> {t('app.links.searching')}</p>
  {:else if term.trim() !== '' && hits.length === 0}
    <p class="quiet" role="status">{t('app.links.no_hits')}</p>
  {:else if filter !== undefined && hasAnswered && hits.length === 0}
    <p class="quiet" role="status">{t('app.links.no_hits')}</p>
  {/if}
  {#if hits.length > 0}
    <!-- Radio rows answer one question, so their group carries the name; buttons are a named list. -->
    <div role={isAction ? undefined : 'radiogroup'} aria-label={isAction ? undefined : label ?? t('app.links.search')}>
    <ul class="hits" aria-label={isAction ? label ?? t('app.links.search') : undefined}>
      {#each hits as hit (hit.id)}
        {@const place = showsPlace ? placeOf(hit) : undefined}
        <li>
          {#if isAction}
            <button
              type="button"
              class="hit"
              data-hit={hit.id}
              aria-label={t('app.links.choose', { name: hit.title })}
              aria-describedby={place ? `${uid}-${hit.id}` : undefined}
              onclick={() => onchoose(hit)}
            >
              <span class="title">{hit.title}</span>
              {#if place}<span class="place" id={`${uid}-${hit.id}`}>{place}</span>{/if}
            </button>
          {:else}
            <RadioItem name={`${uid}-hits`} value={hit.id} group={chosen?.id ?? ''} label={hit.title} layout="row" data-hit={hit.id}
              aria-describedby={place ? `${uid}-${hit.id}` : undefined} onchange={() => onchoose(hit)}>
              <span class="pick"><span class="title">{hit.title}</span>{#if place}<span class="place" id={`${uid}-${hit.id}`}>{place}</span>{/if}</span>
            </RadioItem>
          {/if}
        </li>
      {/each}
    </ul>
    </div>
  {/if}
</div>

<style>
  .picker { display: flex; flex-direction: column; gap: var(--sp-100); }

  .quiet { margin: 0; display: flex; align-items: center; gap: var(--sp-100); color: var(--text-secondary); }

  .hits { margin: 0; padding: 0; list-style: none; display: grid; gap: var(--sp-025); }

  .hit {
    display: flex;
    align-items: baseline;
    gap: var(--sp-100);
    inline-size: 100%;
    padding-block: var(--density-row-block);
    padding-inline: var(--sp-100);
    border: var(--bw-hairline) solid transparent;
    border-radius: var(--r-md);
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    text-align: start;
    cursor: pointer;
  }

  .hit:hover { background: var(--bg-surface-hover); }
  .hit:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }

  .title { min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .hit:has(.place) { flex-direction: column; gap: 0; }
  .pick { display: grid; min-inline-size: 0; }
  .place { color: var(--text-subtle); font-size: var(--fs-075); font-weight: var(--fw-regular); }
</style>
