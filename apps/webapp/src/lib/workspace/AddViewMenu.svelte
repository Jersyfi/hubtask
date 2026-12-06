<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The view bar's ＋ on a collection (scene #s10c 1, UC-WRK-50 check 2): every layout, whatever
  // the collection offers, each choice writing a saved view of it. Drawn by `ViewBar` in its
  // popover at the ＋. The arrows move between the layouts as in a menu; Tab reaches the rest.
  // *For everyone* stands only where the reader may shape the place (P-05); without it the menu
  // says that the view is the reader's own.
  import { Icon, ViewSwitcher } from '@hubtask/design-system/components';

  import { t } from '../i18n/i18n.svelte.ts';
  import { ADDABLE_LAYOUTS } from './placeViews.ts';

  interface Props {
    onchoose: (layout: string, sharing: 'PRIVATE' | 'SCOPE') => void;
    /** Whether the reader may shape the place, and so share a view with everyone who reads it. */
    mayShare: boolean;
    /** On a phone the menu is a sheet, whose title names it; its rows reach a thumb's target. */
    isCompact?: boolean;
  }
  const { onchoose, mayShare, isCompact = false }: Props = $props();

  let sharing = $state<'PRIVATE' | 'SCOPE'>('PRIVATE');

  const headId = $props.id();
  let list = $state<HTMLElement | null>(null);

  function walk(event: KeyboardEvent) {
    const rows = [...(list?.querySelectorAll<HTMLElement>('button') ?? [])];
    const at = rows.indexOf(document.activeElement as HTMLElement);
    if (at < 0) return;
    let next = at;
    if (event.key === 'ArrowDown') next = (at + 1) % rows.length;
    else if (event.key === 'ArrowUp') next = (at - 1 + rows.length) % rows.length;
    else if (event.key === 'Home') next = 0;
    else if (event.key === 'End') next = rows.length - 1;
    else return;
    event.preventDefault();
    rows[next]?.focus();
  }
</script>

<div class="add-view" data-compact={isCompact ? '' : undefined}>
  <p class="head" id={`add-view-${headId}`} hidden={isCompact}>{t('app.views.add')}</p>
  <!-- The keys move focus between the layouts; the buttons stay the controls. -->
  <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
  <ul aria-labelledby={`add-view-${headId}`} bind:this={list} onkeydown={walk}>
    {#each ADDABLE_LAYOUTS as each (each.layout)}
      <li>
        <button type="button" data-layout={each.layout} onclick={() => onchoose(each.layout, mayShare ? sharing : 'PRIVATE')}>
          <Icon name={each.icon} size="sm" />
          <span>{t(each.code)}</span>
        </button>
      </li>
    {/each}
  </ul>
  <hr />
  {#if mayShare}
    <div class="whom">
      <ViewSwitcher
        label={t('app.views.sharing')}
        views={[{ id: 'PRIVATE', label: t('app.views.add_for_me') }, { id: 'SCOPE', label: t('app.views.add_for_everyone') }]}
        bind:selected={sharing}
      />
    </div>
  {:else}
    <p class="whom note">{t('app.views.add_only_me')}</p>
  {/if}
</div>

<style>
  .add-view { display: flex; flex-direction: column; min-inline-size: calc(var(--sp-1000) * 2 + var(--sp-500)); }

  /* The scene's menu label: small capitals in the quiet text, above the rows. */
  .head {
    margin: 0;
    padding: var(--sp-100) var(--sp-100) var(--sp-050);
    color: var(--text-subtle);
    font-size: var(--fs-065);
    font-weight: var(--fw-semibold);
    letter-spacing: var(--ls-caps);
    text-transform: uppercase;
  }

  hr { inline-size: 100%; margin: var(--sp-050) 0; border: 0; border-block-start: var(--bw-hairline) solid var(--border-subtle); }
  .whom { padding: var(--sp-050) var(--sp-100); }
  .note { margin: 0; max-inline-size: calc(var(--sp-1000) * 2 + var(--sp-500)); color: var(--text-secondary); font-size: var(--fs-075); }

  ul { display: flex; flex-direction: column; margin: 0; padding: 0; list-style: none; }

  button {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    inline-size: 100%;
    padding: calc(var(--sp-050) + var(--sp-025)) var(--sp-100);
    border: 0;
    border-radius: var(--r-sm);
    background: none;
    color: var(--text-primary);
    font: inherit;
    font-size: var(--fs-090);
    text-align: start;
    cursor: pointer;
  }

  [data-compact] button { min-block-size: var(--layout-target); }

  button:hover,
  button:focus-visible { background: var(--bg-surface-hover); }
  button:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: calc(-1 * var(--bw-ring)); }
  button :global(.icon) { color: var(--text-secondary); }
</style>
