<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The one sheet a new board starts from (`specification-client.md` §12.1, scene `empty`): the
  // workspace's templates first, then the shipped ones, as cards with their drawings; *Leave
  // empty* and *Import…* beside them. A choice is a radio and nothing happens until the primary
  // (SC 3.2.2). Where the board does not stand yet and several hubs could hold it, the hub is
  // asked first.
  import type { WhiteboardTemplateList } from '@hubtask/sync-engine';
  import { Button, ChoiceCards, Dialog, Select, type ChoiceCardGroup } from '@hubtask/design-system/components';
  import { TEMPLATES, type Element } from '@hubtask/whiteboard';
  import { untrack } from 'svelte';

  import { resource } from '../../data/resource.svelte.ts';
  import { templatesPath, whiteboardTemplates } from '../../data/whiteboardTemplates.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import { startElements } from '../BoardTemplates.svelte';
  import BoardThumb from '../BoardThumb.svelte';
  import { shippedOf, shippedShown, workspaceIdOf, workspaceStart, type Start } from '../starts.ts';

  interface Props {
    isOpen?: boolean;
    chosen?: Start;
    /** The hubs the board may stand in; one is named, several are a choice. */
    hubs: readonly { readonly id: string; readonly label: string }[];
    hubId?: string;
    /** The name an empty board gets, drawn on its card. */
    blankName: string;
    isBusy?: boolean;
    /** Use the chosen card: a workspace template comes with its name. */
    onuse: (start: Start, hubId: string, name: string) => void;
    onempty: (hubId: string) => void;
    /** Absent where the board cannot take a file yet. */
    onimport?: (hubId: string) => void;
    /** Closed without an answer. */
    onclose?: () => void;
  }

  let { isOpen = $bindable(true), chosen = $bindable('BLANK'), hubs, hubId = $bindable(''), blankName, isBusy = false, onuse, onempty, onimport, onclose }: Props = $props();

  $effect(() => {
    if (!hubs.some((hub) => hub.id === hubId) && hubs[0]) untrack(() => (hubId = hubs[0]!.id));
  });

  const listed = resource<WhiteboardTemplateList>(templatesPath);
  const own = $derived(listed.state.status === 'ready' ? listed.state.data.data : []);

  // A workspace template's drawing needs its objects: each is read once, as it is offered.
  let drawn = $state<Record<string, Element[]>>({});
  $effect(() => {
    const ids = own.map((each) => each.id);
    untrack(() => {
      for (const id of ids) {
        if (drawn[id]) continue;
        drawn = { ...drawn, [id]: [] };
        void whiteboardTemplates.read(id).then((read) => (drawn = { ...drawn, [id]: read.elements as Element[] }), () => undefined);
      }
    });
  });

  let isAll = $state(false);
  let counter = 0;
  const previewId = () => `preview-${++counter}`;
  const shipped = $derived(shippedShown(chosen, isAll));
  const shippedDrawn = $derived(new Map(shipped.map((name) => [name, startElements(name, (key) => t(`app.whiteboards.word_${key}`), previewId)] as const)));

  const blank = $derived({ value: 'BLANK', label: t('app.whiteboards.new_blank'), summary: t('app.whiteboards.new_blank_named', { name: blankName }), isBlank: true });
  const groups = $derived<ChoiceCardGroup[]>([
    {
      label: t('app.whiteboards.new_group_workspace', { count: String(own.length) }),
      options: own.length > 0 ? [blank, ...own.map((each) => ({ value: workspaceStart(each.id), label: each.name, summary: each.description || undefined }))] : [],
    },
    {
      label: t('app.whiteboards.new_group_shipped', { count: String(TEMPLATES.length) }),
      options: [...(own.length > 0 ? [] : [blank]), ...shipped.map((name) => ({ value: name, label: t(`app.whiteboards.start_${name.toLowerCase()}`), summary: t(`app.whiteboards.start_${name.toLowerCase()}_hint`) }))],
    },
  ]);

  const nameOf = (start: Start): string => {
    const id = workspaceIdOf(start);
    if (id) return own.find((each) => each.id === id)?.name ?? '';
    const name = shippedOf(start);
    return name ? t(`app.whiteboards.start_${name.toLowerCase()}`) : blankName;
  };
  const hubName = $derived(hubs.find((hub) => hub.id === hubId)?.label ?? '');

  function use() {
    if (!hubId) return;
    if (chosen === 'BLANK') onempty(hubId);
    else onuse(chosen, hubId, nameOf(chosen));
  }
</script>

<Dialog size="l" bind:isOpen title={t('app.whiteboards.begin_title')} dismissLabel={t('app.links.cancel')} onClose={() => onclose?.()}
  primary={{
    label: chosen === 'BLANK' ? t('app.whiteboards.new_start_empty') : t('app.whiteboards.new_use', { name: nameOf(chosen) }),
    isBusy,
    busyLabel: t('app.whiteboards.new_making'),
    disabledReason: hubId ? undefined : t('app.whiteboards.new_hub_none'),
    onclick: use,
  }}>
  <div class="sheet" data-board-begin>
    {#if hubs.length > 1}
      <Select label={t('app.whiteboards.new_hub')} options={hubs.map((hub) => ({ value: hub.id, label: hub.label }))} bind:value={hubId} />
    {:else if hubs.length === 0}
      <p class="quiet">{t('app.whiteboards.new_hub_none')}</p>
    {/if}
    <div class="lead">
      <p class="quiet">{t('app.whiteboards.begin_body')}</p>
      <div class="ways">
        {#if onimport}
          <Button size="sm" tone="secondary" icon="cloud-upload" disabledReason={hubId ? undefined : t('app.whiteboards.new_hub_none')} onclick={() => onimport?.(hubId)}>{t('app.whiteboards.put_import')}</Button>
        {/if}
        <Button size="sm" tone="subtle" disabledReason={hubId ? undefined : t('app.whiteboards.new_hub_none')} onclick={() => onempty(hubId)}>{t('app.whiteboards.begin_leave_empty')}</Button>
      </div>
    </div>
    <ChoiceCards label={t('app.whiteboards.templates')} isLabelHidden mark="tick" layout="grid" {groups} bind:value={() => chosen, (next) => (chosen = next as Start)}>
      {#snippet picture(value)}
        {@const id = workspaceIdOf(value as Start)}
        {@const objects = id ? (drawn[id] ?? []) : (shippedDrawn.get(value as never) ?? [])}
        {#if objects.length > 0}<BoardThumb elements={objects} />{/if}
      {/snippet}
    </ChoiceCards>
    {#if !isAll && TEMPLATES.length > shipped.length}
      <div class="more">
        <Button size="sm" tone="subtle" onclick={() => (isAll = true)}>{t('app.whiteboards.new_show_all', { count: String(TEMPLATES.length) })}</Button>
      </div>
    {/if}
  </div>
  {#snippet actions()}
    {#if hubs.length === 1}<span class="hub">{t('app.whiteboards.new_in_hub', { hub: hubName })}</span>{/if}
    <Button tone="secondary" onclick={() => (isOpen = false)}>{t('app.links.cancel')}</Button>
  {/snippet}
</Dialog>

<style>
  .sheet { display: grid; gap: var(--sp-200); }
  .lead { display: flex; flex-wrap: wrap; align-items: start; justify-content: space-between; gap: var(--sp-100); }
  .ways { display: flex; flex-wrap: wrap; gap: var(--sp-100); }
  .quiet { margin: 0; color: var(--text-secondary); }
  .more { display: flex; justify-content: flex-end; }
  .hub { margin-inline-end: auto; align-self: center; color: var(--text-secondary); font-size: var(--fs-075); }
</style>
