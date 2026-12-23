<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A product's options unfolded on *Administration → Products* (scene #s10h; UC-WRK-50 checks 9
  // and 10): its core line, each option with its own *Allowed* switch acting at once, and below
  // them the block *Standard set for new hubs* with its own *Save*, no switch inside it.
  //
  // A reader who may not shape the workspace reads each option's state as words and is offered no
  // switch and no box (P-05); a lock above the workspace stands as a tag with its reason in words.

  import { Button, Checkbox, OptionRow, StateLozenge } from '@hubtask/design-system/components';
  import type { ModuleOption, ModuleState } from '@hubtask/sync-engine';

  import WorkspaceTolerance from './WorkspaceTolerance.svelte';
  import { modules } from '../data/modules.svelte.ts';
  import { holdsHere } from '../data/capability.svelte.ts';
  import { toast } from '../frame/toasts.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import { allowedWrite, isAllowed, needsOf, optionLockOf, optionNameCode, productCodes, standardCandidates, standardSetBody, standardSetOf, workspaceOptions } from '../product/catalogue.ts';

  interface Props {
    moduleState: ModuleState;
    /** The product's name, resolved. */
    product: string;
  }

  const { moduleState, product }: Props = $props();

  const options = $derived(workspaceOptions(moduleState.options));
  const shapes = $derived(holdsHere('STRUCTURE') === true);
  /** A flag that opens something to people without an account asks MANAGE_MEMBERS as well. */
  const mayWrite = (option: ModuleOption): boolean => shapes && (option.kind !== 'FLAG' || holdsHere('MANAGE_MEMBERS') === true);

  const nameOf = (option: ModuleOption): string => t(optionNameCode(option));
  const needOf = (option: ModuleOption): string | undefined => {
    const names = needsOf(option, t);
    return names.length > 0 ? t('app.products.needs', { need: names.join(', ') }) : undefined;
  };

  /** The plans' tolerance is baselines' own: its read is refused while they are not allowed. */
  const hasTolerance = $derived(options.some((option) => option.option === 'baselines' && isAllowed(option)));

  /** What each switch draws while its write is under way; the read again once it is answered. */
  let drawn = $state<Record<string, boolean>>({});
  $effect(() => {
    drawn = Object.fromEntries(options.map((option) => [option.option, isAllowed(option)]));
  });
  let refusal = $state<string | undefined>(undefined);

  async function allow(option: ModuleOption, next: boolean) {
    refusal = undefined;
    drawn[option.option] = next;
    try {
      await modules.setOption(moduleState.module, option.option, { value: allowedWrite(option, next) });
      toast.show({ text: t(next ? 'app.products.option_allowed' : 'app.products.option_not_allowed', { option: nameOf(option) }), tone: 'success' });
    } catch (error) {
      drawn[option.option] = isAllowed(option);
      refusal = renderProblem(error as never, messages).message;
    }
  }

  // The block: the saved set, the reader's choice, and whether the two differ.
  const candidates = $derived(standardCandidates(options));
  const saved = $derived(standardSetOf(options));
  let chosen = $state<readonly string[]>([]);
  $effect(() => {
    chosen = saved;
  });
  const changed = $derived(candidates.filter((option) => chosen.includes(option.option) !== saved.includes(option.option)).map((option) => option.option));
  const outside = $derived(options.filter((option) => option.kind === 'CHOICE' && !isAllowed(option)));
  let isSaving = $state(false);
  let setRefusal = $state<string | undefined>(undefined);

  async function save() {
    setRefusal = undefined;
    isSaving = true;
    try {
      await modules.setStandardSet(moduleState.module, standardSetBody(options, chosen));
      toast.show({ text: t('app.products.standard_set_saved', { product }), tone: 'success' });
    } catch (error) {
      setRefusal = renderProblem(error as never, messages).message;
    } finally {
      isSaving = false;
    }
  }

  const headId = $props.id();
</script>

<div class="options" data-options={moduleState.module}>
  <p class="core"><b>{t('app.products.core_label')}</b> {t(productCodes(moduleState.module).core)}</p>
  {#if options.length > 0}
    <div class="table" role="group" aria-labelledby={`${headId}-head`}>
      <div class="th" id={`${headId}-head`}>
        <span>{t('app.products.option_column')}</span><span>{t('app.products.allowed')}</span>
      </div>
      {#each options as option (option.option)}
        {@const lock = optionLockOf(option)}
        <div class="tr" data-option={option.option}>
          {#if mayWrite(option)}
            <OptionRow
              label={nameOf(option)}
              need={needOf(option)}
              switchWord={t('app.products.allowed')}
              lockLabel={lock ? t(lock.tag) : undefined}
              reason={lock ? t(lock.reason, { product: nameOf(option) }) : undefined}
              isAllowed={lock === undefined || isAllowed(option)}
              bind:checked={() => drawn[option.option] ?? isAllowed(option), (value) => (drawn[option.option] = value)}
              onchange={(next) => void allow(option, next)}
            />
          {:else}
            <!-- No switch for whom may not shape: the state in words (P-05). -->
            <p class="read" data-option-state>
              <span class="name">{nameOf(option)}{#if needOf(option)}<span class="need"> {needOf(option)}</span>{/if}</span>
              <span>{t(isAllowed(option) ? 'app.products.allowed' : 'app.products.not_allowed')}</span>
            </p>
          {/if}
        </div>
      {/each}
    </div>
    {#if refusal}<p class="refusal" role="alert">{refusal}</p>{/if}
    {#if options.some(mayWrite)}<p class="quiet">{t('app.products.acts_at_once')}</p>{/if}

    {#if candidates.length > 0 || outside.length > 0}
      <section class="standard" aria-label={t('app.products.standard_set_heading')} data-standard-set={moduleState.module}>
        <!-- Whom may shape reads the heading as the boxes' legend, the boxes stacked, a change
             tagged and an option not allowed a box that cannot be ticked (#s10h); whom may not,
             the heading as a line. -->
        {#if shapes}
          <fieldset class="boxes">
            <legend class="label">{t('app.products.standard_set_heading')}</legend>
            {#each candidates as option (option.option)}
              <span class="box">
                <Checkbox
                  label={nameOf(option)}
                  bind:checked={() => chosen.includes(option.option), (on) => (chosen = on ? [...chosen, option.option] : chosen.filter((each) => each !== option.option))}
                />
                {#if changed.includes(option.option)}<StateLozenge label={t('app.products.standard_changed')} tone="warning" shape="tag" />{/if}
              </span>
            {/each}
            {#each outside as option (option.option)}
              <span class="box" data-outside>
                <Checkbox label={t('app.products.standard_not_allowed', { option: nameOf(option) })} disabledReason={t('app.products.not_allowed_hint')} />
              </span>
            {/each}
          </fieldset>
        {:else}
          <p class="label">{t('app.products.standard_set_heading')}</p>
          <ul class="set">
            {#each candidates as option (option.option)}
              <li>{nameOf(option)} — {t(saved.includes(option.option) ? 'app.products.option.ON' : 'app.products.option.AVAILABLE')}</li>
            {/each}
          </ul>
          {#each outside as option (option.option)}
            <p class="quiet" data-outside>{t('app.products.standard_not_allowed', { option: nameOf(option) })}</p>
          {/each}
        {/if}
        <div class="foot">
          <span class="quiet">{t('app.products.standard_set_hint', { product })}</span>
          {#if shapes && changed.length > 0}
            <span class="acts">
              <Button tone="secondary" size="sm" onclick={() => (chosen = saved)}>{t('app.products.standard_set_cancel')}</Button>
              <Button tone="primary" size="sm" onclick={save} isBusy={isSaving} busyLabel={t('app.products.standard_set_saving')}>{t('app.products.standard_set_save')}</Button>
            </span>
          {/if}
        </div>
        {#if setRefusal}<p class="refusal" role="alert">{setRefusal}</p>{/if}
      </section>
    {/if}
  {/if}
  <!-- The plans' tolerance the workspace decides (UC-PLN-04 check 7) is Planning's own setting:
       it stands in Planning's options, as #s10h draws no block of its own on the page. -->
  {#if moduleState.module === 'PLANNING' && moduleState.on && hasTolerance}<WorkspaceTolerance />{/if}
</div>

<style>
  .options { display: flex; flex-direction: column; gap: var(--sp-100); min-inline-size: 0; }
  .core { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .core b { color: var(--text-primary); }

  /* The scene's table of options: a frame on the surface, a head row of two words in small
     capitals on the hover tint, a hairline under each row (#s10h). */
  .table {
    display: flex;
    flex-direction: column;
    margin-block-start: var(--sp-050);
    overflow: hidden;
    background: var(--bg-surface);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
  }
  .th {
    display: flex;
    justify-content: space-between;
    padding: var(--sp-100) var(--sp-150);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
    background: var(--bg-surface-hover);
    color: var(--text-subtle);
    font-size: var(--fs-065);
    font-weight: var(--fw-semibold);
    letter-spacing: var(--ls-caps);
    text-transform: uppercase;
  }
  .tr { padding-inline: var(--sp-150); border-block-end: var(--bw-hairline) solid var(--border-subtle); }
  .tr:last-child { border-block-end: 0; }
  .read { display: flex; justify-content: space-between; gap: var(--sp-100); margin: 0; padding-block: var(--sp-100); font-size: var(--fs-090); }
  .name { font-weight: var(--fw-semibold); }
  .need { color: var(--text-secondary); font-weight: var(--fw-regular); }

  .quiet { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .refusal { margin: 0; color: var(--text-danger); }

  /* The block sits apart from the switches: the scene's kit, a dashed frame on the card. */
  .standard {
    display: flex;
    flex-direction: column;
    gap: var(--sp-100);
    margin-block-start: var(--sp-150);
    padding: var(--sp-150);
    border: var(--bw-thick) dashed var(--border-strong);
    border-radius: var(--r-xl);
  }
  .label {
    margin: 0 0 var(--sp-100);
    padding: 0;
    color: var(--text-subtle);
    font-size: var(--fs-065);
    font-weight: var(--fw-semibold);
    letter-spacing: var(--ls-caps);
    text-transform: uppercase;
  }
  .boxes { display: flex; flex-direction: column; gap: var(--sp-100); min-inline-size: 0; margin: 0; padding: 0; border: 0; }
  .box { display: flex; align-items: center; gap: var(--sp-100); }
  .set { margin: 0; padding-inline-start: var(--sp-250); font-size: var(--fs-090); }
  .foot { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); margin-block-start: var(--sp-050); }
  .foot .quiet { flex: 1 1 20ch; }
  .acts { display: inline-flex; gap: var(--sp-100); margin-inline-start: auto; }
</style>
