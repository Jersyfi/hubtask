<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The editor of the field *Parent* (scene #s7, UC-WRK-48 checks 1 and 5): an entry without a
  // parent in its own list takes one parent in another place, found among the entries on a level
  // above its own, and a parent in another place is removed again. Neither is queued (clients.md
  // §5), so offline the panel says why and offers nothing. A refusal names the levels.

  import { Button } from '@hubtask/design-system/components';
  import type { WorkItem } from '@hubtask/sync-engine';

  import EntryPicker from './EntryPicker.svelte';
  import { t } from '../i18n/i18n.svelte.ts';

  interface Props {
    /** The entry's level by the reader's name, for the picker's hint. */
    levelName: string;
    /** The level keys ranked above the entry's, highest first; empty offers no picker. */
    above: readonly string[];
    /** The entry itself and its collection, which a parent in another place never is. */
    entryId: string;
    collectionId: string;
    /** The parent in another place's title, where one is set. */
    current?: string;
    /** Why nothing can change now - offline; absent while it can. */
    offline?: string;
    /** The last refusal, in words; absent while there is none. */
    failure?: string;
    onset: (parent: WorkItem) => void;
    onclear: () => void;
  }

  const { levelName, above, entryId, collectionId, current, offline, failure, onset, onclear }: Props = $props();

  const filter = $derived({ op: 'IN', field: 'level', value: [...above] });
</script>

<div class="parent-panel">
  {#if offline}
    <p class="why">{offline}</p>
  {:else if current !== undefined}
    <p class="current">{current}</p>
    <span><Button size="sm" tone="secondary" onclick={onclear}>{t('app.level.parent_clear')}</Button></span>
  {:else if above.length > 0}
    <EntryPicker
      label={t('app.level.parent_search')}
      hint={t('app.level.parent_search_hint', { level: levelName })}
      {filter}
      offers={(hit) => hit.id !== entryId && hit.collection_id !== collectionId}
      showsPlace
      isAction
      onchoose={(hit) => { if (hit) onset(hit); }}
    />
  {:else}
    <p class="why">{t('app.level.parent_none_above', { level: levelName })}</p>
  {/if}
  {#if failure}<p class="failure" role="alert">{failure}</p>{/if}
</div>

<style>
  .parent-panel { display: flex; flex-direction: column; gap: var(--sp-100); min-inline-size: var(--layout-field-md); }
  .current, .why { margin: 0; color: var(--text-secondary); }
  .failure { margin: 0; color: var(--text-danger); }
</style>
