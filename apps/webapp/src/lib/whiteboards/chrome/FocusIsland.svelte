<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A phone's board in Focus (UC-CNV-01/34, scene focus): the frame's bar is gone, so its way out,
  // the board's title and the board's menu stand in an island at the top start.
  import { CanvasIsland, IconButton, Menu, type MenuItem } from '@hubtask/design-system/components';

  import { t } from '../../i18n/i18n.svelte.ts';

  interface Props {
    title: string;
    items: readonly MenuItem[];
    onselect: (id: string) => void;
    onleave: () => void;
  }

  const { title, items, onselect, onleave }: Props = $props();
</script>

<CanvasIsland corner="top-start" class="island top-left" label={t('app.whiteboards.island_title')} data-board-island="focus">
  <IconButton icon="minimize-2" tone="subtle" label={t('app.whiteboards.focus_leave')} onclick={onleave} />
  <!-- Drawn only: the board's heading, read once, stands beside the island. -->
  <span class="title" aria-hidden="true">{title}</span>
  <Menu label={t('app.whiteboards.board_menu')} {items} {onselect} placement={{ side: 'block-end', align: 'end' }}>
    {#snippet trigger(props)}
      <IconButton icon="ellipsis" tone="subtle" label={t('app.whiteboards.board_menu')} data-board-menu {...props} />
    {/snippet}
  </Menu>
</CanvasIsland>

<style>
  .title { min-inline-size: 0; overflow: hidden; padding-inline: var(--sp-050); font-size: var(--fs-090); font-weight: var(--fw-semibold); text-overflow: ellipsis; }
</style>
