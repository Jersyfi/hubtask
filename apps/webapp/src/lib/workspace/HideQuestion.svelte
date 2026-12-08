<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Hide <option>?* (scene #s10f; UC-WRK-50 check 8): before anything that hides an option is
  // saved, what it holds at the place, read from `previewModuleOptionReach`, and that nothing is
  // deleted. Unread, the question is not answered: what it hides is unknown.

  import { untrack } from 'svelte';

  import { Button, Dialog, Spinner } from '@hubtask/design-system/components';
  import type { ModuleOption, ModuleReach, ResourceState } from '@hubtask/sync-engine';

  import { modules } from '../data/modules.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import { heldWords } from '../product/hub.ts';
  import { optionNameCode } from '../product/catalogue.ts';

  interface Props {
    /** The options it hides; one asks by its name, several by the question's own title. */
    options: readonly ModuleOption[];
    hubId?: string;
    collectionId?: string;
    title: string;
    confirmLabel: string;
    isOpen: boolean;
    onconfirm: () => void;
    onclose: () => void;
  }

  let { options, hubId, collectionId, title, confirmLabel, isOpen = $bindable(), onconfirm, onclose }: Props = $props();

  let reaches = $state<Record<string, ResourceState<ModuleReach>>>({});
  $effect(() => {
    const asked = options;
    const at = { hubId, collectionId };
    reaches = {};
    return untrack(() => {
      const stops = asked.map((option) => modules.optionReach(option.module, option.option, at, (next) => (reaches[option.option] = next)));
      return () => stops.forEach((stop) => stop());
    });
  });
  const states = $derived(options.map((option) => reaches[option.option] ?? { status: 'idle' as const }));
  const failure = $derived(states.find((state) => state.status === 'failed'));
  const isReading = $derived(states.some((state) => state.status === 'idle' || state.status === 'loading'));
  const lines = $derived(options.map((option, index) => {
    const state = states[index];
    return { option, held: state?.status === 'ready' ? heldWords(state.data.held, t) : undefined };
  }));
  const reason = $derived(
    failure?.status === 'failed' ? renderProblem(failure.error as never, messages).message
      : isReading ? t('app.products.hide_reading') : undefined,
  );
</script>

<Dialog size="s" bind:isOpen {title} dismissLabel={t('app.products.hide_cancel')} onClose={onclose}
  primary={{ label: confirmLabel, onclick: onconfirm, ...(reason ? { disabledReason: reason } : {}) }} actions={cancel}>
  <div class="reach" data-hide-reach>
    {#if isReading}
      <p class="quiet"><Spinner label={t('app.products.hide_reading')} /> {t('app.products.hide_reading')}</p>
    {:else if failure?.status === 'failed'}
      <p class="refusal" role="alert">{reason}</p>
    {:else}
      {#each lines as line (line.option.option)}
        {#if line.held}
          <p class="quiet" data-hide-held={line.option.option}>
            {#if options.length > 1}<b>{t(optionNameCode(line.option))}:</b> {/if}{t('app.products.hide_keeps', { held: line.held })}
          </p>
        {/if}
      {/each}
      {#if lines.every((line) => !line.held)}<p class="quiet">{t('app.products.hide_nothing')}</p>{/if}
    {/if}
  </div>
</Dialog>

{#snippet cancel()}
  <Button tone="secondary" onclick={() => (isOpen = false)}>{t('app.products.hide_cancel')}</Button>
{/snippet}

<style>
  .reach { display: flex; flex-direction: column; gap: var(--sp-100); }
  .quiet { margin: 0; color: var(--text-secondary); display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050); }
  .refusal { margin: 0; color: var(--text-danger); }
</style>
