<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The one sheet a new board starts from (`specification-client.md` §12.1, scene `empty`): the
  // workspace's templates first, then the shipped ones, as cards with their drawings; *Leave
  // empty* and *Import…* beside them. A choice is a radio and nothing happens until the primary
  // (SC 3.2.2). Where the board does not stand yet and several hubs could hold it, the hub is
  // asked first.
  import { Button, ChoiceCards, Dialog, Select, type ChoiceCardGroup } from '@hubtask/design-system/components';
  import { TEMPLATES } from '@hubtask/whiteboard';
  import { flushSync, untrack } from 'svelte';

  import { t } from '../../i18n/i18n.svelte.ts';
  import { startElements } from '../BoardTemplates.svelte';
  import BoardThumb from '../BoardThumb.svelte';
  import { ownTemplates } from '../ownTemplates.svelte.ts';
  import { heldChoice, isNewStart, shippedOf, shippedShown, workspaceIdOf, workspaceStart, type Start } from '../starts.ts';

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

  const templates = ownTemplates({ drawn: () => templates.list.map((each) => each.id), fresh: true });
  const own = $derived(templates.list);
  // A workspace template removed meanwhile is no choice: the sheet holds the first card.
  $effect(() => {
    if (!templates.isReady) return;
    const held = heldChoice(chosen, ['BLANK', ...own.map((each) => workspaceStart(each.id)), ...TEMPLATES], '');
    if (held !== chosen) untrack(() => (chosen = held));
  });

  let isAll = $state(false);
  let sheet = $state<HTMLElement | undefined>(undefined);
  const radioOf = (value: string) => [...(sheet?.querySelectorAll<HTMLInputElement>('input[type=radio]') ?? [])].find((radio) => radio.value === value);

  // A card pressed with the mouse leaves the focus on the dialog itself, which the dialog takes for
  // lost and moves to *Close* - where Enter would close the sheet. The card chosen takes it instead;
  // the choice the sheet opens with is left to the dialog's own first focus.
  let isFirstChoice = true;
  $effect(() => {
    const value = chosen;
    untrack(() => {
      if (isFirstChoice) {
        isFirstChoice = false;
        return;
      }
      const radio = radioOf(value);
      if (radio && document.activeElement !== radio) radio.focus({ preventScroll: true });
    });
  });

  /** Shows every shipped template; the focus goes to the first card shown now, not to *Close*. */
  function showAll() {
    const first = TEMPLATES.find((name) => !shipped.includes(name));
    flushSync(() => (isAll = true));
    if (first) radioOf(first)?.focus();
  }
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
      options: [...(own.length > 0 ? [] : [blank]), ...shipped.map((name) => ({ value: name, label: t(`app.whiteboards.start_${name.toLowerCase()}`), summary: t(`app.whiteboards.start_${name.toLowerCase()}_hint`), chips: isNewStart(name) ? [t('app.whiteboards.new_chip')] : undefined }))],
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
    label: chosen === 'BLANK' ? t('app.whiteboards.begin_leave_empty') : t('app.whiteboards.new_use', { name: nameOf(chosen) }),
    isBusy,
    busyLabel: t('app.whiteboards.new_making'),
    disabledReason: hubId ? undefined : t('app.whiteboards.new_hub_none'),
    onclick: use,
  }}>
  <div class="sheet" data-board-begin bind:this={sheet}>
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
        {@const objects = id ? templates.drawnOf(id) : (shippedDrawn.get(value as never) ?? [])}
        {#if objects.length > 0}<BoardThumb elements={objects} />{/if}
      {/snippet}
    </ChoiceCards>
    {#if !isAll && TEMPLATES.length > shipped.length}
      <div class="more">
        <Button size="sm" tone="subtle" onclick={showAll}>{t('app.whiteboards.new_show_all', { count: String(TEMPLATES.length) })}</Button>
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
