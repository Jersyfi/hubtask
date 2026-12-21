<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The history's part of the pane (UC-CNV-06, scene history): *Now* and the versions newest first,
  // one chosen; choosing a version draws it on the board, read-only (check 6), choosing *Now* goes
  // back. A named version carries its name; its verbs are under ⋯.
  import { untrack } from 'svelte';
  import { Button, IconButton, Input, Menu, StateLozenge } from '@hubtask/design-system/components';

  import { accounts } from '../../../data/accounts.svelte.ts';
  import { viewport } from '../../../frame/viewport.svelte.ts';
  import { formatDateTimeAmong } from '../../../i18n/datetime.ts';
  import { messages, t } from '../../../i18n/i18n.svelte.ts';
  import { firstName } from '../../peers.ts';
  import { shownName } from '../../restore.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';
  import type { Presence } from '../../store/presence.svelte.ts';

  const { store, presence }: { store: BoardStore; presence: Presence } = $props();

  const chosen = $derived(store.looking?.version.seq);
  const here = $derived(presence.people.map((person) => firstName(person.name)).filter((name) => name !== '').join(', '));
  const nameOf = (id: string | null) => (id ? (accounts.nameOf(id) ?? t('app.people.unnamed')) : t('app.people.unnamed'));
  // Two versions of one minute are told apart by their seconds (UC-CNV-06 check 2).
  const moments = $derived((store.versions ?? []).map((each) => each.created_at));
  const when = (iso: string) => formatDateTimeAmong(iso, moments, messages.locale);
  // The version kept before a restore, in each reader's words (UC-CNV-06 check 3): by the time of the version
  // brought back, or "an earlier version" where that one is no longer listed. The mark stands in
  // place of the name the restorer's app sent beside it for an older server.
  function markOf(broughtBack: number | null | undefined): string | undefined {
    if (!broughtBack) return undefined;
    const back = store.versions?.find((each) => each.seq === broughtBack);
    return back ? t('app.whiteboards.before_restore', { when: when(back.created_at) }) : t('app.whiteboards.before_restore_earlier');
  }

  $effect(() => {
    const ids = (store.versions ?? []).map((each) => each.author_id).filter((id): id is string => !!id);
    untrack(() => accounts.resolve(ids));
  });

  async function choose(seq: number | undefined, input: HTMLInputElement) {
    if (seq === undefined) store.backToNow();
    else if (seq !== chosen) {
      await store.lookAt(seq);
      // On a phone the sheet would cover the version: it closes once the version is drawn, and the
      // band holds the way back. Choosing *Now* keeps it: the person is still choosing.
      if (viewport.isCompact && store.looking?.version.seq === seq && store.pane === 'history') store.closePane();
    }
    // A version that could not be read - offline -, or a later choice that came first, leaves the
    // radios on what the board shows: the input's own state is not the store's.
    const shown = String(store.looking?.version.seq ?? 'now');
    for (const each of input.closest('[data-board-versions]')?.querySelectorAll<HTMLInputElement>('input[type=radio]') ?? []) each.checked = each.dataset.boardVersion === shown;
  }
</script>

{#if !store.versions}
  <Button size="sm" tone="subtle" icon="clock" onclick={() => void store.openHistory()}>{t('app.whiteboards.history_show')}</Button>
{:else}
  <p class="quiet small">{t('app.whiteboards.history_about')}</p>
  <!-- A named group, not a radio group: each version's row holds its menu beside its radio, and a
       radio group holds its radios alone (design-system.md §4). The radios are one group by name. -->
  <div class="rows" role="group" aria-label={t('app.whiteboards.history')} data-board-versions>
    <label class="row" class:on={chosen === undefined}>
      <input type="radio" name="board-version" checked={chosen === undefined} onchange={(event) => void choose(undefined, event.currentTarget)} data-board-version="now" />
      <span class="row-text">
        <span class="row-name">{t('app.whiteboards.history_now')}</span>
        {#if here}<span class="quiet small">{here}</span>{/if}
      </span>
    </label>
    {#each store.versions as version (version.seq)}
      {@const mark = markOf(version.before_restore_of)}
      <div class="row" class:on={chosen === version.seq}>
        <label class="pick">
          <input type="radio" name="board-version" checked={chosen === version.seq} onchange={(event) => void choose(version.seq, event.currentTarget)} data-board-version={version.seq} />
          <span class="row-text">
            <span class="row-name">{when(version.created_at)}</span>
            <span class="quiet small">{t('app.whiteboards.version_saved_by', { name: nameOf(version.author_id) })} · {t('app.whiteboards.objects', { count: String(version.element_count) })}</span>
            {#if mark}<span class="mark small" data-board-version-mark>{mark}</span>
            {:else if version.name}<span class="name"><StateLozenge label={version.name} tone="info" size="sm" /></span>{/if}
          </span>
        </label>
        {#if store.mayWrite && store.isLive && chosen !== version.seq}
          <Menu label={t('app.whiteboards.version_more')}
            items={[{ id: 'restore', label: t('app.whiteboards.version_restore'), icon: 'rotate-ccw' }, { id: 'name', label: t('app.whiteboards.version_name'), icon: 'tag' }]}
            onselect={(id) => { if (id === 'restore') void store.askBringBack(version); else { store.namingSeq = version.seq; store.nameDraft = shownName(version) ?? ''; } }}>
            {#snippet trigger(props)}<IconButton {...props} size="sm" tone="subtle" icon="ellipsis" label={t('app.whiteboards.version_more')} />{/snippet}
          </Menu>
        {/if}
        {#if store.namingSeq === version.seq}
          <span class="row-form">
            <Input size="sm" label={t('app.whiteboards.version_name')} bind:value={store.nameDraft} maxlength={120} />
            <Button size="sm" tone="primary" onclick={() => void store.nameVersion(version.seq)}>{t('app.whiteboards.version_name_save')}</Button>
          </span>
        {/if}
      </div>
    {:else}
      <p class="quiet none">{t('app.whiteboards.history_empty')}</p>
    {/each}
  </div>
{/if}

<style>
  .rows { display: grid; gap: var(--sp-025); }
  .row { display: grid; grid-template-columns: 1fr auto; align-items: start; gap: var(--sp-100); padding: var(--sp-100); border-radius: var(--r-md); }
  label.row, .pick { display: flex; align-items: start; gap: var(--sp-100); cursor: pointer; }
  .row.on { background: var(--accent-primary-subtle); box-shadow: inset 0 0 0 var(--bw-hairline) var(--accent-primary); }
  input { margin: var(--sp-025) 0 0; accent-color: var(--accent-primary); }
  .row-text { display: grid; gap: var(--sp-025); min-inline-size: 0; }
  .row-name { overflow: hidden; color: var(--text-primary); font-weight: var(--fw-semibold); font-size: var(--fs-090); text-overflow: ellipsis; white-space: nowrap; }
  .name { display: flex; }
  .mark { color: var(--text-brand); }
  .quiet { margin: 0; color: var(--text-secondary); }
  .small { font-size: var(--fs-075); }
  .none { padding: var(--sp-200) 0; text-align: center; }
  .row-form { display: flex; grid-column: 1 / -1; align-items: end; gap: var(--sp-050); }
</style>
