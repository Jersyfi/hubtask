<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A collection's *From this hub's products* (scene #s10j; UC-WRK-50 checks 6, 7 and 16): the
  // options marked *collection* its hub uses, each a switch this collection may leave out. What
  // taking one back needs is said before the switch acts, with *Add both*; leaving out *Types and
  // forms* says first that every entry keeps its type, marked hidden. An option the hub does not
  // use is not listed. Where the hub uses Workflows, the row *Workflow* comes first: it names what
  // runs here, and a change shows what it does before it acts - stopping the workflow the way back
  // to columns (check 16).
  import { untrack } from 'svelte';

  import { Button, Callout, OptionRow, Select, SettingsSection, Spinner } from '@hubtask/design-system/components';
  import type { ModuleList, ModuleOption, ModuleOptionList, ModuleState, ResourceState, WorkflowPreview } from '@hubtask/sync-engine';

  import FailureNote from '../frame/FailureNote.svelte';
  import { toast } from '../frame/toasts.svelte.ts';
  import { modules } from '../data/modules.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import { optionNameCode, productCodes } from '../product/catalogue.ts';
  import { collectionRows, collectionWrite, unmetHere, wayBack, workflowChoices } from '../product/collection.ts';
  import { workflows, workflowsIn } from '../data/workflows.svelte.ts';
  import type { WayBack } from '../product/collection.ts';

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

  // The row Workflow: read where the hub uses Workflows (the store asks nothing while it is off).
  const usesWorkflows = $derived(hubReading.status === 'ready' && hubReading.data.modules.some((state) => state.module === 'WORKFLOWS' && state.on));
  $effect(() => {
    if (!usesWorkflows) return;
    return untrack(() => workflows.open());
  });
  const flowName = (workflow: { name?: string | null }): string => workflow.name ?? t('workflows.default_name');
  const runsHere = $derived(workflowsIn(workflows.list, collectionId, hubId));
  const choices = $derived(workflowChoices(workflows.list, collectionId, hubId));
  /** The chooser's value for no row of its own: the hub's workflow, or columns. */
  const NONE = '';
  const choiceOptions = $derived([
    ...choices.usable.map((workflow) => ({ value: workflow.key, label: flowName(workflow) })),
    { value: NONE, label: choices.hub ? t('app.products.collection.workflow_as_hub', { workflow: flowName(choices.hub) }) : t('app.products.collection.workflow_columns') },
  ]);
  let isChanging = $state(false);
  let chosen = $state(NONE);
  let flowBusy = $state(false);
  let flowRefusal = $state<string | undefined>(undefined);
  let pending = $state<{ key: string; preview: WorkflowPreview; back?: WayBack } | undefined>(undefined);

  function startChange() {
    isChanging = true;
    chosen = choices.own ?? NONE;
    pending = undefined;
    flowRefusal = undefined;
  }

  /** What the choice would do, changing nothing; leaving shows the way back to columns first. */
  async function preview(key: string) {
    chosen = key;
    pending = undefined;
    flowRefusal = undefined;
    if (key === (choices.own ?? NONE)) return;
    flowBusy = true;
    try {
      const answer = await workflows.previewScheme({ container_id: collectionId, ...(key === NONE ? {} : { workflow: key }) });
      const back = wayBack(answer, collectionId, key === NONE && !choices.hub);
      pending = { key, preview: answer, ...(back ? { back } : {}) };
    } catch (error) {
      flowRefusal = renderProblem(error as never, messages).message;
    } finally {
      flowBusy = false;
    }
  }

  async function applyFlow() {
    const asked = pending;
    if (!asked) return;
    flowBusy = true;
    flowRefusal = undefined;
    try {
      await workflows.setScheme({ container_id: collectionId, ...(asked.key === NONE ? {} : { workflow: asked.key }) });
      const named = choices.usable.find((workflow) => workflow.key === asked.key) ?? (asked.key === NONE ? choices.hub : undefined);
      toast.show({ text: asked.back ? t('app.products.collection.on_columns') : t('app.products.collection.workflow_runs', { workflow: named ? flowName(named) : '' }), tone: 'success' });
      pending = undefined;
      isChanging = false;
    } catch (error) {
      flowRefusal = renderProblem(error as never, messages).message;
    } finally {
      flowBusy = false;
    }
  }

  function cancelFlow() {
    pending = undefined;
    isChanging = false;
    flowRefusal = undefined;
  }

  const needName = (need: string): string => {
    const [module, key] = need.split('.');
    return t(`app.products.${module}.${key}`);
  };
</script>

<div class="frame"><div class="duo">
<SettingsSection title={t('app.products.collection.title')}>
  <div class="body" data-collection-options>
    {#if failed?.status === 'failed'}
      <FailureNote problem={renderProblem(failed.error, messages)} />
    {:else if isReading}
      <p class="quiet"><Spinner label={t('app.products.reading')} /><span>{t('app.products.reading')}</span></p>
    {:else if rows.length === 0 && !usesWorkflows}
      <p class="quiet" data-collection-none>{t('app.products.collection.none', { hub: hubName })}</p>
    {:else}
      <div class="list">
        {#if usesWorkflows}
          <div class="row" data-option="WORKFLOWS.workflow">
            <div class="flow">
              <div class="text">
                <span class="name" id="collection-workflow">{t('app.products.collection.workflow')}</span>
                <span class="line">{runsHere.length > 0
                  ? t('app.products.collection.workflow_line', { product: t(productCodes('WORKFLOWS').name), workflow: runsHere.map(flowName).join(', ') })
                  : t('app.products.collection.workflow_none', { product: t(productCodes('WORKFLOWS').name) })}</span>
              </div>
              {#if !isChanging}
                <Button tone="secondary" size="sm" aria-describedby="collection-workflow" onclick={startChange}>{t('app.products.collection.workflow_change')}</Button>
              {/if}
            </div>
            {#if isChanging}
              <div class="asking" data-workflow-change>
                <Select label={t('app.products.collection.workflow_choose')} options={choiceOptions} value={chosen} onchange={(event: Event) => void preview((event.currentTarget as HTMLSelectElement).value)} />
                {#if flowBusy}<p class="quiet" role="status"><Spinner label={t('app.products.reading')} /><span>{t('app.products.reading')}</span></p>{/if}
                {#if pending?.back}
                  <Callout tone="neutral" icon="columns-3" title={t('app.products.collection.back_title')}>
                    <span class="said">{pending.back.columns.length > 0
                      ? t('app.products.collection.back_board', { columns: pending.back.columns.join(' · '), done: pending.back.done ?? '', count: pending.back.moved })
                      : t('app.products.collection.back_list')}</span>
                    <span class="acts">
                      <Button tone="primary" size="sm" isBusy={flowBusy} onclick={() => void applyFlow()}>{t('app.products.collection.back_confirm')}</Button>
                      <Button tone="secondary" size="sm" onclick={cancelFlow}>{t('app.products.add_cancel')}</Button>
                    </span>
                  </Callout>
                {:else if pending}
                  <Callout tone="info" icon="git-branch" title={t('app.products.collection.other_title', { count: pending.preview.entries })}>
                    <span class="acts">
                      <Button tone="primary" size="sm" isBusy={flowBusy} onclick={() => void applyFlow()}>{t('app.products.collection.use_it')}</Button>
                      <Button tone="secondary" size="sm" onclick={cancelFlow}>{t('app.products.add_cancel')}</Button>
                    </span>
                  </Callout>
                {:else if !flowBusy}
                  <span class="acts"><Button tone="secondary" size="sm" onclick={cancelFlow}>{t('app.products.add_cancel')}</Button></span>
                {/if}
                {#if flowRefusal}<p class="refusal" role="alert">{flowRefusal}</p>{/if}
              </div>
            {/if}
          </div>
        {/if}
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
      {#if rows.length > 0}<p class="quiet">{t('app.products.collection.only_used', { hub: hubName })}</p>{/if}
    {/if}
  </div>
</SettingsSection>
{#if rows.length > 0 && !isReading && failed === undefined}
  <!-- Beside the section, as #s10j draws it beside the panel; under it where the row is narrow. -->
  <aside class="note"><Callout tone="neutral" icon="repeat">{t('app.products.collection.hidden_note')}</Callout></aside>
{/if}
</div></div>

<style>
  /* The query reads the frame: a container never matches a query on its own size. */
  .frame { container-type: inline-size; }
  .duo { display: grid; gap: var(--sp-200); }
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a container query cannot read a custom property. */
  @container (inline-size >= 600px) {
    .duo { grid-template-columns: minmax(0, 3fr) minmax(0, 2fr); align-items: start; }
  }
  .flow {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    min-block-size: var(--density-control-md-min);
    padding-block: var(--sp-050);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
  }
  .flow :global(button) { margin-inline-start: auto; }
  .text { display: flex; flex: 1 1 auto; flex-direction: column; min-inline-size: 0; }
  .name { color: var(--text-primary); font-size: var(--fs-090); font-weight: var(--fw-semibold); }
  .line { color: var(--text-secondary); font-size: var(--fs-075); line-height: var(--lh-snug); }
  .said { display: block; }
  .body { display: flex; flex-direction: column; gap: var(--sp-150); min-inline-size: 0; padding: var(--sp-150) var(--sp-200); }
  .list { display: flex; flex-direction: column; }
  .asking { padding-block: var(--sp-050) var(--sp-100); }
  .acts { display: inline-flex; flex-wrap: wrap; gap: var(--sp-100); margin-block-start: var(--sp-050); }
  .quiet { display: flex; align-items: center; gap: var(--sp-100); margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .refusal { margin: 0; color: var(--text-danger); }
</style>
