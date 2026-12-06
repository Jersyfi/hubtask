<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The steps of one object's history, newest first, read while the panel is open: what the
  // server answers to whoever may read the object, one sentence a step (objecthistory.ts).
  import { untrack } from 'svelte';
  import { ActivityFeed, LoadMore } from '@hubtask/design-system/components';
  import type { ObjectHistoryPage } from '@hubtask/sync-engine';

  import { accounts } from '../data/accounts.svelte.ts';
  import { actor } from '../data/account.svelte.ts';
  import { resource } from '../data/resource.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import { historyPath, historyStep, peopleOf, type HistoryKind } from './objecthistory.ts';

  interface Props {
    kind: HistoryKind;
    id: string;
    name: string;
    nameOf: (field: string, value: string) => string | undefined;
  }

  const { kind, id, name, nameOf }: Props = $props();

  const page = resource<ObjectHistoryPage>(untrack(() => historyPath(kind, id)));
  const rows = $derived(page.state.status === 'ready' ? page.state.data.data : []);
  const hasMore = $derived(page.state.status === 'ready' && (page.state.data.page?.has_more ?? false));
  const failure = $derived(page.state.status === 'failed' ? renderProblem(page.state.error, messages).message : undefined);
  let arrived = $state<string | undefined>(undefined);

  $effect(() => {
    const ids = peopleOf(rows);
    if (ids.length > 0) untrack(() => accounts.resolve(ids));
  });

  const steps = $derived(rows.map((step) => historyStep(step, {
    messages, selfId: actor.account?.id, personOf: (each) => accounts.nameOf(each), nameOf,
  })));

  async function more() {
    await page.loadMore();
    arrived = t('app.activity.arrived', { count: steps.length });
  }
</script>

<div class="feed" data-object-history={kind}>
  {#if failure}
    <p class="failure" role="alert">{failure}</p>
  {:else if page.state.status === 'ready'}
    <ActivityFeed label={t('app.history.label', { name })} {steps} emptyLabel={t('app.history.none')} />
    {#if hasMore || arrived}
      <LoadMore label={t('app.activity.more')} {hasMore} arrivedLabel={arrived} onLoadMore={() => void more()} />
    {/if}
  {/if}
</div>

<style>
  .feed { display: flex; flex-direction: column; gap: var(--sp-200); }
  .failure { margin: 0; color: var(--text-danger); }
</style>
