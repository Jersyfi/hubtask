<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The text size control (scene select, panel 14; specification-client.md §4.1, §4.4): S, M, L
  // and XL with a sample drawn at its size, the steps for titles, and *Larger* and *Smaller*. The
  // trigger names the step the size stands nearest to; a dragged size of 26 reads XL.
  import { Button, Icon, IconButton, Popover } from '@hubtask/design-system/components';
  import { SIZE_NAMES, TEXT_SIZES, nearestStep, stepped } from '@hubtask/whiteboard';

  import { t } from '../../i18n/i18n.svelte.ts';

  interface Props {
    size: number;
    onpick: (size: number) => void;
    /** On a phone's foot: a glyph alone on a thumb's target. */
    isFoot?: boolean;
    isOpen?: boolean;
    /** Why it takes no size now: the board waits for its live document. */
    disabledReason?: string;
  }

  let { size, onpick, isFoot = false, isOpen = $bindable(false), disabledReason }: Props = $props();
  const near = $derived(nearestStep(size));
  const shown = $derived(SIZE_NAMES[near] ?? String(near));
  const NAMED = TEXT_SIZES.filter((each) => SIZE_NAMES[each]);
  const TITLES = TEXT_SIZES.filter((each) => !SIZE_NAMES[each]);

  function pick(next: number) {
    isOpen = false;
    onpick(next);
  }
</script>

<Popover label={t('app.whiteboards.size')} bind:isOpen placement={{ side: 'block-start', align: 'center' }}>
  {#snippet trigger(props)}
    {#if isFoot}
      <IconButton size="sm" icon="a-large-small" {disabledReason} label={`${t('app.whiteboards.size')}: ${shown}`} {...props} />
    {:else}
      <Button size="sm" tone="subtle" icon="a-large-small" {disabledReason} aria-label={`${t('app.whiteboards.size')}: ${shown}`} {...props}>{shown}<span class="caret"><Icon name="chevron-down" size="sm" /></span></Button>
    {/if}
  {/snippet}
  <div class="sizes" data-board-sizes>
    <div class="named" role="group" aria-label={t('app.whiteboards.size')}>
      {#each NAMED as each (each)}
        <button type="button" class="row" aria-pressed={each === size} onclick={() => pick(each)} data-size={each}>
          <span class="sample" data-name={SIZE_NAMES[each]} aria-hidden="true">Aa</span>
          <span class="name">{t(`app.whiteboards.size_${(SIZE_NAMES[each] ?? '').toLowerCase()}`)}</span>
          {#if each === size}<Icon name="check" size="sm" />{/if}
        </button>
      {/each}
    </div>
    <p class="head" id="board-size-titles">{t('app.whiteboards.size_titles')}</p>
    <div class="titles" role="group" aria-labelledby="board-size-titles">
      {#each TITLES as each, i (each)}
        {#if i > 0}<span class="dot" aria-hidden="true">·</span>{/if}
        <button type="button" class="step" aria-pressed={each === size} onclick={() => pick(each)} data-size={each}>{each}</button>
      {/each}
    </div>
    <div class="steps">
      <button type="button" class="row" onclick={() => pick(stepped(size, 1))} data-size-step="up"><Icon name="plus" size="sm" /><span class="name">{t('app.whiteboards.size_larger')}</span></button>
      <button type="button" class="row" onclick={() => pick(stepped(size, -1))} data-size-step="down"><Icon name="minus" size="sm" /><span class="name">{t('app.whiteboards.size_smaller')}</span></button>
    </div>
  </div>
</Popover>

<style>
  /* Centred on the size's letter, not standing on its baseline (scene text). */
  .caret { display: inline-flex; margin-inline-start: var(--sp-025); vertical-align: middle; }
  .caret :global(svg) { inline-size: var(--fs-075); block-size: var(--fs-075); }
  .sizes { display: grid; gap: var(--sp-050); inline-size: var(--layout-arrange-width); max-inline-size: 100%; }
  .named, .steps { display: grid; }
  .steps { border-block-start: var(--bw-hairline) solid var(--border-subtle); padding-block-start: var(--sp-050); }
  .row {
    all: unset; box-sizing: border-box; display: flex; align-items: center; gap: var(--sp-100);
    min-block-size: var(--density-control-sm-min); padding-inline: var(--sp-100); border-radius: var(--r-md); cursor: pointer; color: var(--text-primary);
  }
  .row:hover { background: var(--bg-surface-hover); }
  .row[aria-pressed='true'] { background: var(--accent-primary-subtle); color: var(--text-brand); }
  .row:focus-visible, .step:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: calc(-1 * var(--bw-ring)); }
  .name { flex: 1; font-size: var(--fs-090); }
  /* *Larger* and *Smaller*: their glyphs in the secondary tone, as the scene draws them. */
  .steps .row :global(svg) { color: var(--text-secondary); }
  /* Each sample at its step's size, as the scene draws it. */
  .sample { font-weight: var(--fw-text); line-height: 1; }
  .sample[data-name='S'] { font-size: var(--fs-075); }
  .sample[data-name='M'] { font-size: var(--fs-100); }
  .sample[data-name='L'] { font-size: var(--fs-300); }
  .sample[data-name='XL'] { font-size: var(--fs-450); }
  /* A group's heading as a menu's (scene select, panel 14). */
  .head {
    margin: 0; padding-inline: var(--sp-100); border-block-start: var(--bw-hairline) solid var(--border-subtle); padding-block-start: var(--sp-100);
    color: var(--text-subtle); font-size: var(--fs-065); font-weight: var(--fw-semibold); text-transform: uppercase;
    /* design-system-lint-ignore: tracking in em follows the type step it spaces */
    letter-spacing: 0.08em;
  }
  /* The steps for titles in one row after the samples' column, a dot between them. */
  .titles { display: flex; align-items: center; padding-inline: calc(var(--sp-100) + var(--sp-400)) var(--sp-050); }
  .dot { color: var(--text-subtle); }
  .step {
    all: unset; box-sizing: border-box; padding-inline: var(--sp-050); text-align: center; min-block-size: var(--density-control-sm-min); line-height: var(--density-control-sm-min);
    border-radius: var(--r-md); cursor: pointer; font-size: var(--fs-090); color: var(--text-primary);
  }
  .step:hover { background: var(--bg-surface-hover); }
  .step[aria-pressed='true'] { background: var(--accent-primary-subtle); color: var(--text-brand); }
</style>
