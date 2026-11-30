<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An entry's level with *Change level* (scene #s7, UC-WRK-47 check 11): the level's chip, and for
  // whoever may write the entry a menu of the other levels of its shape on the place's ladder. A
  // level change is never queued (clients.md §5), so offline the button is disabled and its reason
  // stands beside it as text - the button is described by that text and draws no bubble of its own.

  import { Button, LevelChip, Menu, provideReasonGroup, type MenuItem } from '@hubtask/design-system/components';

  import { t } from '../i18n/i18n.svelte.ts';

  interface Props {
    /** The level's name for this reader. */
    name: string;
    shape: string;
    colorToken?: string;
    /** The entry's title, for the menu's name. */
    title: string;
    /** The levels it may move to, by the reader's names; empty draws no button (P-05). */
    choices: readonly MenuItem[];
    /** Why it cannot change now - offline; absent while it can. */
    offline?: string;
    onchange: (level: string) => void;
  }

  const { name, shape, colorToken, title, choices, offline, onchange }: Props = $props();

  const reasonId = $props.id();
  provideReasonGroup(() => ({ id: `${reasonId}-why`, reason: offline }));
</script>

<span class="level-field">
  <LevelChip {name} {shape} {colorToken} />
  {#if choices.length > 0}
    {#if offline}
      <Button size="sm" tone="secondary" disabledReason={offline}>{t('app.level.change')}</Button>
      <span class="why" id={`${reasonId}-why`}>{offline}</span>
    {:else}
      <Menu label={t('app.level.change_of', { title })} items={choices} onselect={onchange}>
        {#snippet trigger(props)}<Button size="sm" tone="secondary" {...props}>{t('app.level.change')}</Button>{/snippet}
      </Menu>
    {/if}
  {/if}
</span>

<style>
  /*
   * #s7: the chip, the button beside it, and offline the reason after them where the field leaves
   * it room; a narrow field puts the reason on a line of its own.
   */
  .level-field {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--sp-100);
  }

  .why {
    flex: 1 1 var(--layout-field-sm);
    min-inline-size: 0;
    color: var(--text-secondary);
    font-size: var(--fs-075);
  }
</style>
