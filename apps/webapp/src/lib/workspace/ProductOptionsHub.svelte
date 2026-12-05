<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A product's options in one hub's *Settings → Products* (scene #s10f; UC-WRK-50 checks 6, 8 and
  // 9): its core line, then each option as a switch the hub decides. What it needs and is not in use
  // is said before the switch acts, with *Add both*; switching off asks *Hide <option>?* with what
  // it holds here; an option the levels above do not allow stays visible, greyed, with its reason.

  import { Button, Icon, OptionRow } from '@hubtask/design-system/components';
  import type { ModuleOption, ModuleState } from '@hubtask/sync-engine';

  import { modules } from '../data/modules.svelte.ts';
  import { holdsHere } from '../data/capability.svelte.ts';
  import { toast } from '../frame/toasts.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import { needsOf, optionNameCode, productCodes } from '../product/catalogue.ts';
  import { isChangedHere, notAllowedHere, unmetNeeds } from '../product/hub.ts';
  import HideQuestion from './HideQuestion.svelte';

  interface Props {
    moduleState: ModuleState;
    hubId: string;
    /** The products on in the hub, for what an option needs. */
    productsOn: readonly ModuleState['module'][];
    /** The workspace's options of the product, the standard set a change is told against. */
    standard?: readonly ModuleOption[];
  }

  const { moduleState, hubId, productsOn, standard }: Props = $props();

  const options = $derived(moduleState.options ?? []);
  /** A flag that opens something to people without an account asks MANAGE_MEMBERS as well. */
  const mayWrite = (option: ModuleOption): boolean => option.kind !== 'FLAG' || holdsHere('MANAGE_MEMBERS') === true;
  const nameOf = (option: Pick<ModuleOption, 'module' | 'option'>): string => t(optionNameCode(option));
  /** The scenes give these options a line of their own; the others say only their name. */
  const ABOUT: ReadonlySet<string> = new Set(['WORKFLOWS.types_forms', 'WORKFLOWS.approvals', 'WORKFLOWS.own_levels']);
  function helpOf(option: ModuleOption): string | undefined {
    if (isChangedHere(option, standard)) return t(option.on ? 'app.products.changed_on' : 'app.products.changed_off');
    const needs = needsOf(option, t);
    if (needs.length > 0) return t('app.products.needs_line', { need: needs.join(', ') });
    return ABOUT.has(`${option.module}.${option.option}`) ? t(`${optionNameCode(option)}_about`) : undefined;
  }
  const needName = (need: string): string => {
    const [module, key] = need.split('.');
    return key ? t(`app.products.${module}.${key}`) : t(productCodes(module ?? need).need);
  };

  let drawn = $state<Record<string, boolean>>({});
  $effect(() => {
    drawn = Object.fromEntries(options.map((option) => [option.option, option.on]));
  });
  let busy = $state<string | undefined>(undefined);
  let refusal = $state<{ option: string; message: string } | undefined>(undefined);
  /** The option whose needs are said before it is switched on. */
  let needing = $state<{ option: ModuleOption; needs: string[] } | undefined>(undefined);
  /** The option whose switch-off is asked about. */
  let hiding = $state<ModuleOption | undefined>(undefined);
  let isHiding = $state(false);

  async function write(option: ModuleOption, value: 'ON' | 'OFF') {
    refusal = undefined;
    busy = option.option;
    drawn[option.option] = value === 'ON';
    try {
      await modules.setOption(option.module, option.option, { value, hub_id: hubId });
      toast.show({ text: t(value === 'ON' ? 'app.products.option_on' : 'app.products.option_off', { option: nameOf(option) }), tone: 'success' });
    } catch (error) {
      drawn[option.option] = option.on;
      refusal = { option: option.option, message: renderProblem(error as never, messages).message };
    } finally {
      busy = undefined;
    }
  }

  function change(option: ModuleOption, next: boolean) {
    // Drawn as it is until the question is answered: nothing changes before the answer.
    drawn[option.option] = option.on;
    if (!next) {
      hiding = option;
      isHiding = true;
      return;
    }
    const needs = unmetNeeds(option, options, productsOn);
    if (needs.length > 0) {
      needing = { option, needs };
      return;
    }
    void write(option, 'ON');
  }

  /** *Add both*: each need first, then the option; a refusal stops and is said on the option. */
  async function addWithNeeds() {
    const asked = needing;
    needing = undefined;
    if (!asked) return;
    busy = asked.option.option;
    try {
      for (const need of asked.needs) {
        const [module, key] = need.split('.');
        if (key) await modules.setOption(module!.toUpperCase() as ModuleState['module'], key, { value: 'ON', hub_id: hubId });
        else await modules.switch(need as ModuleState['module'], 'ON', hubId);
      }
    } catch (error) {
      refusal = { option: asked.option.option, message: renderProblem(error as never, messages).message };
      busy = undefined;
      return;
    }
    await write(asked.option, 'ON');
  }
</script>

<div class="options" data-options={moduleState.module}>
  <p class="core"><b>{t('app.products.core_label')}</b> {t(productCodes(moduleState.module).core)}</p>
  {#if options.length > 0}
    <div class="list">
      {#each options as option (option.option)}
        {@const barred = notAllowedHere(option)}
        <div class="row" data-option={option.option} data-changed={isChangedHere(option, standard) ? '' : undefined}>
          {#if barred}
            <OptionRow label={nameOf(option)} lockLabel={t(barred.tag)} reason={t(barred.reason, { product: nameOf(option) })} isAllowed={false} checked={false} />
          {:else}
            <OptionRow
              label={nameOf(option)}
              help={helpOf(option)}
              reason={mayWrite(option) ? undefined : t('app.products.public_needs_members')}
              bind:checked={() => drawn[option.option] ?? option.on, (value) => (drawn[option.option] = value)}
              onchange={(next) => change(option, next)}
            />
          {/if}
          {#if needing?.option.option === option.option}
            <div class="needing" data-needing={option.option}>
              <!-- #s10f's message: the info surface without a rule, the mark, the question and its
                   two answers; a question in the row, not a note, so not a Callout. -->
              <div class="asks">
                <span class="mark"><Icon name="plus" size="sm" /></span>
                <span class="body">
                  <b>{t('app.products.also_adds', { option: nameOf(option), need: needing.needs.map(needName).join(', ') })}</b>
                  <span class="acts">
                    <Button tone="primary" size="sm" onclick={() => void addWithNeeds()}>{t('app.products.add_both')}</Button>
                    <Button tone="secondary" size="sm" onclick={() => (needing = undefined)}>{t('app.products.add_cancel')}</Button>
                  </span>
                </span>
              </div>
            </div>
          {/if}
          {#if busy === option.option}<p class="quiet" role="status">{t('app.workspace.saving')}</p>{/if}
          {#if refusal?.option === option.option}<p class="refusal" role="alert">{refusal.message}</p>{/if}
        </div>
      {/each}
    </div>
  {/if}
</div>

{#if hiding}
  {@const option = hiding}
  <HideQuestion options={[option]} {hubId} bind:isOpen={isHiding}
    title={t('app.products.hide_title', { option: nameOf(option) })}
    confirmLabel={t('app.products.hide_confirm', { option: nameOf(option) })}
    onconfirm={() => { isHiding = false; void write(option, 'OFF'); }}
    onclose={() => (hiding = undefined)} />
{/if}

<style>
  .options { display: flex; flex-direction: column; gap: var(--sp-100); min-inline-size: 0; }
  .core { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .core b { color: var(--text-primary); }
  .list { display: flex; flex-direction: column; }
  .needing { padding-block: var(--sp-050) var(--sp-100); }
  .asks {
    display: flex;
    align-items: flex-start;
    gap: var(--sp-100);
    padding: var(--sp-100) var(--sp-150);
    border-radius: var(--r-md);
    background: var(--status-info-surface);
    color: var(--status-info-text);
    font-size: var(--fs-090);
  }
  .asks .mark { display: inline-flex; margin-block-start: var(--sp-025); color: var(--status-info-accent); }
  .asks .body { display: flex; flex-direction: column; gap: var(--sp-050); min-inline-size: 0; }
  .asks b { font-weight: var(--fw-semibold); }
  .acts { display: inline-flex; flex-wrap: wrap; gap: var(--sp-100); margin-block-start: var(--sp-050); }
  .quiet { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .refusal { margin: 0; color: var(--text-danger); }
</style>
