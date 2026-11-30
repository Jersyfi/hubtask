<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A collection's *From this hub's products* (scene #s10j; UC-WRK-50 checks 6, 7 and 16): the
  // options marked *collection* its hub uses, each a switch this collection may leave out. What
  // taking one back needs is said before the switch acts, with *Add both*; leaving out *Types and
  // forms* says first that every entry keeps its type, marked hidden. An option the hub does not
  // use is not listed.
  import { untrack } from 'svelte';

  import { Button, Callout, OptionRow, SettingsSection, Spinner } from '@hubtask/design-system/components';
  import type { ModuleList, ModuleOption, ModuleOptionList, ModuleState, ResourceState } from '@hubtask/sync-engine';

  import FailureNote from '../frame/FailureNote.svelte';
  import { toast } from '../frame/toasts.svelte.ts';
  import { modules } from '../data/modules.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import { optionNameCode, productCodes } from '../product/catalogue.ts';
  import { collectionRows, collectionWrite, unmetHere } from '../product/collection.ts';

  type Module = ModuleState['module'];

  interface Props {
    collectionId: string;
    hubId: string;
    hubName: string;
  }

  const { collectionId, hubId, hubName }: Props = $props();

  // The hub's products say which of them carry options a collection may leave out.
  let hubReading = $state<ResourceState<ModuleList>>({ status: 'idle' });
  $effect(() => {
    const at = hubId;
    return untrack(() => modules.at(at, (next) => (hubReading = next)));
  });
  const products = $derived<Module[]>(hubReading.status === 'ready'
    ? hubReading.data.modules.filter((state) => state.on && (state.options ?? []).some((option) => option.collection)).map((state) => state.module)
    : []);

  let readings = $state<Partial<Record<Module, ResourceState<ModuleOptionList>>>>({});
  $effect(() => {
    const at = collectionId;
    const asked = products;
    return untrack(() => {
      const stops = asked.map((module) => modules.optionsAtCollection(module, at, (next) => (readings[module] = next)));
      return () => stops.forEach((stop) => stop());
    });
  });

  const options = $derived(products.flatMap((module) => {
    const reading = readings[module];
    return reading?.status === 'ready' ? reading.data.data : [];
  }));
  const rows = $derived(collectionRows(options));
  const failed = $derived([hubReading, ...products.map((module) => readings[module])].find((each) => each?.status === 'failed'));
  const isReading = $derived(hubReading.status !== 'ready' || products.some((module) => readings[module]?.status !== 'ready'));

  const nameOf = (option: Pick<ModuleOption, 'module' | 'option'>): string => t(optionNameCode(option));
  const productOf = (option: Pick<ModuleOption, 'module'>): string => t(productCodes(option.module).name);
  const keyOf = (option: Pick<ModuleOption, 'module' | 'option'>): string => `${option.module}.${option.option}`;
  const isTypes = (option: Pick<ModuleOption, 'module' | 'option'>): boolean => option.module === 'WORKFLOWS' && option.option === 'types_forms';

  let drawn = $state<Record<string, boolean>>({});
  $effect(() => {
    drawn = Object.fromEntries(options.map((option) => [keyOf(option), option.on]));
  });
  let busy = $state<string | undefined>(undefined);
  let refusal = $state<{ key: string; message: string } | undefined>(undefined);
  /** The option whose switch is said about before it acts: what it needs, or what leaving out keeps. */
  let asking = $state<{ option: ModuleOption; needs: string[] } | undefined>(undefined);

  async function write(option: ModuleOption, on: boolean) {
    const key = keyOf(option);
    refusal = undefined;
    busy = key;
    drawn[key] = on;
    try {
      await modules.setOption(option.module, option.option, collectionWrite(on, collectionId));
      toast.show({ text: t(on ? 'app.products.collection.option_in' : 'app.products.collection.option_out', { option: nameOf(option) }), tone: 'success' });
    } catch (error) {
      drawn[key] = option.on;
      refusal = { key, message: renderProblem(error as never, messages).message };
    } finally {
      busy = undefined;
    }
  }

  function change(option: ModuleOption, next: boolean) {
    // Drawn as it is until what is said is answered: nothing changes before.
    drawn[keyOf(option)] = option.on;
    if (!next && isTypes(option)) {
      asking = { option, needs: [] };
      return;
    }
    const needs = next ? unmetHere(option, options) : [];
    if (needs.length > 0) {
      asking = { option, needs };
      return;
    }
    void write(option, next);
  }

  /** *Add both* or *Leave out*: each need first, then the option; a refusal stops on its row. */
  async function answer() {
    const asked = asking;
    asking = undefined;
    if (!asked) return;
    if (asked.needs.length === 0) return void write(asked.option, false);
    busy = keyOf(asked.option);
    try {
      for (const need of asked.needs) {
        const [module, key] = need.split('.');
        await modules.setOption(module!.toUpperCase() as Module, key!, collectionWrite(true, collectionId));
      }
    } catch (error) {
      refusal = { key: keyOf(asked.option), message: renderProblem(error as never, messages).message };
      busy = undefined;
      return;
    }
    await write(asked.option, true);
  }

  const needName = (need: string): string => {
    const [module, key] = need.split('.');
    return t(`app.products.${module}.${key}`);
  };
</script>

<SettingsSection title={t('app.products.collection.title')}>
  <div class="body" data-collection-options>
    {#if failed?.status === 'failed'}
      <FailureNote problem={renderProblem(failed.error, messages)} />
    {:else if isReading}
      <p class="quiet"><Spinner label={t('app.products.reading')} /><span>{t('app.products.reading')}</span></p>
    {:else if rows.length === 0}
      <p class="quiet" data-collection-none>{t('app.products.collection.none', { hub: hubName })}</p>
    {:else}
      <div class="list">
        {#each rows as row (keyOf(row.option))}
          {@const option = row.option}
          {@const key = keyOf(option)}
          <div class="row" data-option={key}>
            <OptionRow
              label={nameOf(option)}
              help={row.isLeftOut
                ? t('app.products.collection.left_out', { product: productOf(option) })
                : isTypes(option) ? t('app.products.collection.line', { product: productOf(option), about: t('app.products.workflows.types_forms_about') }) : productOf(option)}
              bind:checked={() => drawn[key] ?? option.on, (value) => (drawn[key] = value)}
              onchange={(next) => change(option, next)}
            />
            {#if asking && keyOf(asking.option) === key}
              <div class="asking" data-asking={key}>
                {#if asking.needs.length > 0}
                  <Callout tone="info" icon="plus" title={t('app.products.also_adds', { option: nameOf(option), need: asking.needs.map(needName).join(', ') })}>
                    <span class="acts">
                      <Button tone="primary" size="sm" onclick={() => void answer()}>{t('app.products.add_both')}</Button>
                      <Button tone="secondary" size="sm" onclick={() => (asking = undefined)}>{t('app.products.add_cancel')}</Button>
                    </span>
                  </Callout>
                {:else}
                  <Callout tone="neutral" icon="eye-off" title={t('app.products.collection.types_question')}>
                    <span class="acts">
                      <Button tone="primary" size="sm" onclick={() => void answer()}>{t('app.products.collection.leave_out')}</Button>
                      <Button tone="secondary" size="sm" onclick={() => (asking = undefined)}>{t('app.products.add_cancel')}</Button>
                    </span>
                  </Callout>
                {/if}
              </div>
            {/if}
            {#if busy === key}<p class="quiet" role="status">{t('app.workspace.saving')}</p>{/if}
            {#if refusal?.key === key}<p class="refusal" role="alert">{refusal.message}</p>{/if}
          </div>
        {/each}
      </div>
      <p class="quiet">{t('app.products.collection.only_used', { hub: hubName })}</p>
      <Callout tone="neutral" icon="repeat">{t('app.products.collection.hidden_note')}</Callout>
    {/if}
  </div>
</SettingsSection>

<style>
  .body { display: flex; flex-direction: column; gap: var(--sp-150); min-inline-size: 0; padding: var(--sp-150) var(--sp-200); }
  .list { display: flex; flex-direction: column; }
  .asking { padding-block: var(--sp-050) var(--sp-100); }
  .acts { display: inline-flex; flex-wrap: wrap; gap: var(--sp-100); margin-block-start: var(--sp-050); }
  .quiet { display: flex; align-items: center; gap: var(--sp-100); margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .refusal { margin: 0; color: var(--text-danger); }
</style>
