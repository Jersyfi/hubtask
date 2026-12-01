<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *My notes* (M3): today's note in the reader's personal space - a private hub only they read,
  // made with the first note (UC-DOC-07) - the way into that space, and the pages other people
  // shared with them read-only, which is where a guest outside every hub starts (UC-DOC-08).
  // Without the Wiki the page stands alone: sharing is the Wiki's, so only the reader's own notes,
  // and only where the workspace offers private hubs (UC-DOC-19 check 2); elsewhere it says so.

  import { untrack } from 'svelte';
  import { Button, EmptyState, ListRow, PageHeader, Skeleton, Stack, WorkPage } from '@hubtask/design-system/components';
  import FailureState from '../lib/frame/FailureState.svelte';
  import type { PersonalSpace, SharedPageList } from '@hubtask/sync-engine';

  import { pages, personalSpacePath, sharedPagesPath } from '../lib/data/pages.svelte.ts';
  import { resource } from '../lib/data/resource.svelte.ts';
  import { mayReadWorkspace } from '../lib/data/capability.svelte.ts';
  import { workspace } from '../lib/data/workspace.svelte.ts';
  import { page } from '../lib/frame/page.svelte.ts';
  import { viewport } from '../lib/frame/viewport.svelte.ts';
  import { messages, t } from '../lib/i18n/i18n.svelte.ts';
  import { renderProblem } from '../lib/problem.ts';

  // Embedded, the notes are the pages' home's *My notes* tab (user-experience.md §2.2): the home
  // draws the head and names the page.
  const { onnavigate, isEmbedded = false }: { onnavigate?: (path: string) => void; isEmbedded?: boolean } = $props();

  $effect(() => {
    if (!isEmbedded) page.entitle(t('app.notes.title'));
  });

  $effect(() => untrack(() => workspace.open()));
  const isOffered = $derived(workspace.workspace?.private_hubs_offered === true);
  /** Until the workspace is read nothing says whether notes of one's own are offered. */
  const isWorkspaceRead = $derived(workspace.state.status === 'ready' || workspace.state.status === 'failed' || mayReadWorkspace() === false);
  // Only the Wiki's home shows pages others shared; on its own the page holds one's own notes.
  const intro = $derived(t(isEmbedded ? 'app.notes.intro' : 'app.notes.intro_own'));
  const space = untrack(() => resource<PersonalSpace>(personalSpacePath));
  // Shared pages are the Wiki's, read only where the Wiki is on: embedded in its home.
  const shared = untrack(() => (isEmbedded ? resource<SharedPageList>(sharedPagesPath) : undefined));
  const hubId = $derived(space.state.status === 'ready' ? space.state.data.hub_id : null);
  const sharedRows = $derived(shared?.state.status === 'ready' ? shared.state.data.data : []);
  const sharedFailure = $derived(shared?.state.status === 'failed' ? renderProblem(shared.state.error, messages) : undefined);

  let isOpening = $state(false);
  let refusal = $state<string | undefined>(undefined);

  async function openToday() {
    isOpening = true;
    refusal = undefined;
    try {
      const note = await pages.today();
      onnavigate?.(`/pages/${note.id}`);
    } catch (error) {
      refusal = renderProblem(error as never, messages).message;
    } finally {
      isOpening = false;
    }
  }
</script>

<!-- Embedded, it is a tab of the product's home and that page's kind is the home's (PS-1). -->
{#if isEmbedded}
  <Stack gap="300">
    <p class="quiet">{intro}</p>
    {@render content()}
  </Stack>
{:else}
  <WorkPage>
    {#snippet top()}
      <PageHeader title={t('app.notes.title')} subtitle={intro} isTitleInBar={viewport.isCompact} />
    {/snippet}
    {@render content()}
  </WorkPage>
{/if}

{#snippet content()}

{#if !isWorkspaceRead}
  <div aria-busy="true"><Skeleton lines={3} /></div>
{:else if !isOffered && !isEmbedded}
  <EmptyState kind="unused" icon="file-text" title={t('app.notes.not_offered')} description={t('app.notes.not_offered_body')} />
{/if}
{#if isOffered}
<section aria-labelledby="notes-own">
  <Stack gap="100">
    <h2 class="heading" id="notes-own">{t('app.notes.own')}</h2>
    {#if refusal}<p class="refusal" role="alert">{refusal}</p>{/if}
    <div class="actions">
      <Button tone="primary" icon="sun" isBusy={isOpening} busyLabel={t('app.notes.opening')} onclick={() => void openToday()}>
        {t('app.notes.today')}
      </Button>
      {#if hubId}
        <Button tone="secondary" icon="file-text" onclick={() => onnavigate?.(`/hubs/${hubId}/pages`)}>{t('app.notes.all')}</Button>
      {/if}
    </div>
    <p class="quiet">{t('app.notes.own_hint')}</p>
  </Stack>
</section>
{/if}

{#if shared}
<section aria-labelledby="notes-shared">
  <Stack gap="100">
    <h2 class="heading" id="notes-shared">{t('app.notes.shared')}</h2>
    {#if sharedFailure}
      <FailureState problem={sharedFailure} onRetry={() => void shared?.refresh()} />
    {:else if shared.state.status !== 'ready'}
      <div aria-busy="true"><Skeleton lines={2} /></div>
    {:else if sharedRows.length === 0}
      <EmptyState kind="unused" icon="file-text" title={t('app.notes.shared_none')} description={t('app.notes.shared_none_body')} />
    {:else}
      {#each sharedRows as row (row.id)}
        <ListRow href={`/pages/${row.id}`} onactivate={() => onnavigate?.(`/pages/${row.id}`)}>
          {#if row.icon}<span aria-hidden="true">{row.icon}</span>{/if}
          {row.title}
        </ListRow>
      {/each}
    {/if}
  </Stack>
</section>
{/if}
{/snippet}

<style>
  .heading { margin: 0; font-size: var(--fs-100); font-weight: var(--fw-semibold); }
  .quiet { margin: 0; color: var(--text-secondary); }
  .refusal { margin: 0; color: var(--text-danger); }
  .actions { display: flex; flex-wrap: wrap; gap: var(--sp-100); }
</style>
