<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Move to another hub* for a note or a board (UC-WRK-50 check 18, ADR-0100 decision 5): the hubs,
  // those the reader may not write in greyed with the reason; for the chosen one the server's
  // pre-check as `MoveCheck` - each obstacle and each consequence in words. *Move* is enabled once
  // no obstacle remains. The same ladder as a collection's move (`CollectionMoveDialog`), without
  // its rename: a note's or a board's title is never taken.
  import { Button, Dialog, Icon, MoveCheck, type MoveCheckItem } from '@hubtask/design-system/components';
  import type { ContainerMovePreview, MoveFinding } from '@hubtask/sync-engine';

  import { announcer } from '../announce.svelte.ts';
  import { accounts } from '../data/accounts.svelte.ts';
  import { actor } from '../data/account.svelte.ts';
  import { holds, roleOrder } from '../data/capability.svelte.ts';
  import { containers } from '../data/containers.svelte.ts';
  import { engine } from '../data/engine.ts';
  import { people } from '../data/people.svelte.ts';
  import { viewport } from '../frame/viewport.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import ContainerMark from './ContainerMark.svelte';
  import { findingWords } from './moveCheck.ts';

  interface Props {
    /** What moves, as it is called. */
    name: string;
    /** The hub it stands in. */
    fromHubId: string;
    /** The pre-check's path, which takes `{target_hub_id}` and writes nothing. */
    previewPath: string;
    /** Makes the move; the dialog closes and announces it once this resolves. */
    onmove: (targetHubId: string) => Promise<unknown>;
    isOpen?: boolean;
  }

  let { name, fromHubId, previewPath, onmove, isOpen = $bindable(false) }: Props = $props();

  const from = $derived(containers.find(fromHubId));
  const mayWriteIn = (hubId: string) =>
    holds(people.roleOf({ hubId }, actor.account?.id, roleOrder()) ?? undefined, 'WRITE_ITEMS').status === 'permitted';
  const hubs = $derived(
    containers.hubs
      .filter((each) => each.id !== fromHubId && !each.effective_archived)
      .map((each) => ({ hub: each, reason: mayWriteIn(each.id) ? undefined : t('app.move.check_no_write') })),
  );

  let target = $state<string | undefined>(undefined);
  let isPicking = $state(true);
  let preview = $state<ContainerMovePreview | undefined>(undefined);
  let isMoving = $state(false);
  let failure = $state<string | undefined>(undefined);
  const destination = $derived(target ? containers.find(target) : undefined);

  $effect(() => {
    const at = target;
    preview = undefined;
    if (!at || !isOpen) return;
    return engine.subscribe<ContainerMovePreview>({ path: previewPath, body: { target_hub_id: at } }, (next) => {
      if (next.status === 'ready') preview = next.data;
      if (next.status === 'failed') failure = renderProblem(next.error as never, messages).message;
    });
  });

  // The accounts losing access are named, not counted only.
  $effect(() => {
    const ids = preview?.consequences.find((each) => each.code.endsWith('.move_loses_access'))?.params['account_ids'];
    if (ids) accounts.resolve(ids.split(','));
  });

  const words = (finding: MoveFinding) =>
    findingWords(finding, { from: from?.name ?? '', to: destination?.name ?? '', nameOf: (id) => accounts.nameOf(id) ?? '', hubName: (id) => containers.find(id)?.name ?? '' }, t);

  const items = $derived.by((): MoveCheckItem[] => {
    if (!preview || !destination) return [];
    const list: MoveCheckItem[] = [];
    if (!preview.obstacles.some((each) => each.code === 'access.not_permitted')) list.push({ id: 'right', tone: 'ok', text: t('app.move.check_write_right') });
    for (const finding of preview.obstacles) list.push({ id: finding.code, tone: 'obstacle', text: words(finding) });
    for (const finding of preview.consequences) list.push({ id: finding.code, tone: 'warning', text: words(finding) });
    return list;
  });

  async function move() {
    if (!target || !preview || preview.obstacles.length > 0) return;
    const hubName = destination?.name ?? '';
    isMoving = true;
    failure = undefined;
    try {
      await onmove(target);
      isOpen = false;
    } catch (error) {
      failure = renderProblem(error as never, messages).message;
      return;
    } finally {
      isMoving = false;
    }
    announcer.say(t('app.notes.moved', { name, hub: hubName }));
  }

  const confirmLabel = $derived(viewport.isCompact && destination ? t('app.move.confirm_to', { hub: destination.name }) : t('app.move.confirm'));
  const blocked = $derived(
    !target ? t('app.move.choose_hub_first') : !preview ? t('app.move.checking') : preview.obstacles.length > 0 ? t('app.move.obstacles_left', { count: preview.obstacles.length }) : undefined,
  );
</script>

{#snippet hubList()}
  <ul class="hubs" id="hub-move-hubs" role="radiogroup" aria-label={t('app.move.hub')}>
    {#each hubs as row (row.hub.id)}
      <li>
        <button
          type="button"
          class="hub"
          role="radio"
          aria-checked={target === row.hub.id}
          aria-disabled={row.reason ? 'true' : undefined}
          onclick={() => {
            if (row.reason) return;
            target = row.hub.id;
            failure = undefined;
            isPicking = false;
          }}
        >
          <ContainerMark look={row.hub} size="xs" hasDefaultTile />
          <span class="name">{row.hub.name}</span>
          {#if row.reason}<small class="why">{row.reason}</small>{/if}
        </button>
      </li>
    {/each}
  </ul>
{/snippet}

<Dialog
  size="m"
  title={t('app.move.title', { name })}
  bind:isOpen
  dismissLabel={t('app.workspace.cancel')}
  primary={{ label: confirmLabel, onclick: () => void move(), isBusy: isMoving, disabledReason: blocked }}
>
  {#if hubs.length === 0}
    <p class="quiet">{t('app.move.no_hub')}</p>
  {:else}
    <button type="button" class="to" aria-expanded={isPicking} aria-controls="hub-move-hubs" onclick={() => (isPicking = !isPicking)}>
      <span class="to-label">{t('app.move.to')}</span>
      {#if destination}
        <ContainerMark look={destination} size="xs" hasDefaultTile />
        <span class="to-name">{destination.name}</span>
      {:else}
        <span class="quiet">{t('app.move.choose_hub')}</span>
      {/if}
      <Icon name="chevron-down" size="sm" />
    </button>
    {#if isPicking}{@render hubList()}{/if}
  {/if}
  {#if items.length > 0}
    <MoveCheck label={t('app.move.check_label')} {items} toneLabels={{ ok: t('app.move.tone_ok'), obstacle: t('app.move.tone_obstacle'), warning: t('app.move.tone_warning') }} />
  {/if}
  {#if failure}<p class="failure" role="alert">{failure}</p>{/if}
  {#snippet actions()}
    <Button tone="secondary" onclick={() => (isOpen = false)}>{t('app.workspace.cancel')}</Button>
  {/snippet}
</Dialog>

<style>
  .to {
    display: flex;
    align-items: center;
    gap: calc(var(--sp-050) + var(--sp-025));
    inline-size: 100%;
    min-block-size: var(--layout-nav-row);
    margin: 0 0 var(--sp-100);
    padding: var(--sp-050) var(--sp-100);
    border: var(--bw-hairline) solid var(--border-default);
    border-radius: var(--r-md);
    background: var(--bg-surface);
    color: var(--text-primary);
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .to:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  .to-label { color: var(--text-secondary); }
  .to-name { font-weight: var(--fw-semibold); }
  .quiet { color: var(--text-subtle); }
  .hubs { display: flex; flex-direction: column; gap: var(--sp-025); margin: 0 0 var(--sp-150); padding: 0; list-style: none; }
  .hub {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    inline-size: 100%;
    min-block-size: var(--layout-nav-row);
    padding: var(--sp-050) var(--sp-100);
    border: var(--bw-hairline) solid transparent;
    border-radius: var(--layout-nav-radius);
    background: none;
    color: var(--text-primary);
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .hub:hover:not([aria-disabled]) { background: var(--bg-surface-hover); }
  .hub[aria-checked='true'] { border-color: var(--focus-ring); background: var(--accent-primary-subtle); font-weight: var(--fw-semibold); }
  .hub:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: calc(-1 * var(--bw-ring)); }
  .hub[aria-disabled] { color: var(--text-subtle); cursor: not-allowed; }
  .name { flex: 1; min-width: 0; }
  .why { color: var(--text-subtle); }
  .failure { color: var(--text-danger); }
</style>
