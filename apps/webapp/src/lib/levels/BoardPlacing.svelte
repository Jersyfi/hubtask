<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // While a new board level's entries are placed, the board says so (UC-WRK-47 check 13, scene
  // #s4's neutral message). The level is named as the place names it: its rung's own name, else
  // the workspace's level in the reader's language - rungs normally carry no name of their own.
  import { untrack } from 'svelte';

  import { Icon } from '@hubtask/design-system/components';
  import type { LadderLevel } from '@hubtask/sync-engine';

  import { levelLabel } from '../data/levelorder.ts';
  import { levelRows } from '../data/levelrows.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';

  interface Props {
    ladder: readonly LadderLevel[];
    /** The hub whose own levels the place may use. */
    hubId?: string;
  }

  const { ladder, hubId }: Props = $props();

  $effect(() => {
    const at = hubId;
    return untrack(() => levelRows.open(at));
  });

  const name = $derived.by(() => {
    const rung = ladder.find((each) => each.board);
    if (!rung) return undefined;
    const own = rung.name?.trim();
    if (own) return own;
    const level = levelRows.inUse.find((each) => each.key === rung.key);
    return level ? levelLabel(level, messages.locale, t) : undefined;
  });
</script>

<p class="placing" data-board-placing role="status">
  <Icon name="layout-grid" size="sm" />
  <span><b>{name ? t('app.view.board_placing_named', { level: name }) : t('app.view.board_placing')}</b> {t('app.view.board_placing_rest')}</span>
</p>

<style>
  .placing {
    display: flex;
    gap: var(--sp-100);
    align-items: flex-start;
    max-inline-size: none;
    margin: 0 0 var(--sp-150);
    padding: var(--sp-100) var(--sp-150);
    border-radius: var(--r-md);
    background: var(--status-neutral-surface);
    color: var(--status-neutral-text);
  }
</style>
