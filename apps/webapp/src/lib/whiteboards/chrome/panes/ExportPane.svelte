<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The export's part of the pane (UC-CNV-03): the chosen frame, the selection or the whole board.
  import { Button, Inline, Stack } from '@hubtask/design-system/components';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import { saveNative, savePdf, savePng, saveSvg, whichOf } from '../../export/exports.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  const which = $derived(whichOf(store));
</script>

<Stack gap="050">
  <Inline gap="050">
    <Button size="sm" tone="subtle" onclick={() => void saveSvg(store, which)}>SVG</Button>
    <Button size="sm" tone="subtle" onclick={() => void savePng(store, which)}>PNG</Button>
    <Button size="sm" tone="subtle" onclick={() => void savePdf(store, which)}>PDF</Button>
    <Button size="sm" tone="subtle" onclick={() => void saveNative(store)}>{t('app.whiteboards.export_native')}</Button>
  </Inline>
  <p class="quiet">{t(which === 'frame' ? 'app.whiteboards.export_frame' : which === 'selection' ? 'app.whiteboards.export_selection' : 'app.whiteboards.export_board')}</p>
</Stack>

<style>
  .quiet { margin: 0; color: var(--text-secondary); }
</style>
