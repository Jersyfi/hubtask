<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Who can see this* (C §12.5, concept §6.8): who reads and writes the board, which is its hub's
  // people - there is no sharing of one board. The link to the hub's people is drawn only for whoever
  // may open the hub's settings (P-05).
  import { untrack } from 'svelte';
  import { Dialog, Skeleton } from '@hubtask/design-system/components';

  import { actor } from '../../../data/account.svelte.ts';
  import { holds, roleOrder } from '../../../data/capability.svelte.ts';
  import { containers } from '../../../data/containers.svelte.ts';
  import { people } from '../../../data/people.svelte.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';
  import { peopleHref, whoCanSee } from '../../whocansee.ts';

  const { store }: { store: BoardStore } = $props();

  const hubId = $derived(store.board.hub_id);
  const hub = $derived(containers.find(hubId));
  const isHubMissing = $derived(!hub);
  // A hub whose read failed is said so, rather than waited for: nothing would read it again.
  const isHubUnread = $derived(isHubMissing && containers.isSettled(hubId));
  // The hub is read on its own where the app's lists do not hold it yet.
  $effect(() => (isHubMissing ? untrack(() => containers.openSingle(hubId)) : undefined));
  $effect(() => people.open({ hubId }));
  const mayShapeHub = $derived(holds(people.roleOf({ hubId }, actor.account?.id, roleOrder()) ?? undefined, 'STRUCTURE').status === 'permitted');
  const said = $derived(hub ? whoCanSee(hub.name, Boolean(store.board.parent_page_id)) : []);
  const href = $derived(peopleHref(hubId, mayShapeHub));
</script>

<Dialog size="s" bind:isOpen={store.isShowingWho} title={t('app.whiteboards.who_title')} dismissLabel={t('app.create.close')}>
  {#if hub}
    <!-- One block: the dialog's body would set each sentence apart as a section of its own. -->
    <div class="who">
      {#each said as each (each.code)}<p>{t(each.code, each.params)}</p>{/each}
      {#if href}<a {href} data-who-people>{t('app.whiteboards.who_people', { hub: hub.name })}</a>{/if}
    </div>
  {:else if isHubUnread}
    <p class="unread" role="alert">{t('app.whiteboards.who_unread')}</p>
  {:else}
    <div aria-busy="true"><Skeleton lines={2} /></div>
  {/if}
</Dialog>

<style>
  .who { display: grid; gap: var(--sp-100); justify-items: start; }
  .who p, .unread { margin: 0; }
</style>
