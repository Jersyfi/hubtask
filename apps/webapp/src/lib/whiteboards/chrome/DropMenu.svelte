<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The small menu at the end of a quick handle's line let go on the empty board (§5.8, scene
  // connect): a note, a shape of the last outline, a text, a copy of the object, or the line
  // alone. The arrows choose, Enter puts, Escape and a press elsewhere leave the line with a free end.
  import { ContextMenu, type MenuItem } from '@hubtask/design-system/components';
  import { outlineName } from '@hubtask/whiteboard';

  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store, room }: { store: BoardStore; room: HTMLElement | null } = $props();

  const items = $derived<MenuItem[]>([
    { id: 'STICKY', label: t('app.whiteboards.drop_note'), icon: 'sticky-note' },
    { id: 'SHAPE', label: t('app.whiteboards.drop_shape'), icon: 'shapes', description: t('app.whiteboards.drop_shape_last', { outline: t(`app.whiteboards.outline_${outlineName(store.shape, 'basic')}`) }) },
    { id: 'TEXT', label: t('app.whiteboards.drop_text'), icon: 'type' },
    { id: 'COPY', label: t('app.whiteboards.drop_copy'), icon: 'copy' },
    { id: 'LINE', label: t('app.whiteboards.drop_line'), icon: 'pen-line', description: t('app.whiteboards.drop_line_hint'), hasSeparatorBefore: true },
  ]);
</script>

<ContextMenu
  label={t('app.whiteboards.drop_heading')}
  isLabelShown
  {items}
  point={store.dropping?.client ?? { x: 0, y: 0 }}
  isOpen={!!store.dropping && store.writable}
  {room}
  onselect={(id) => store.dropPut(id as 'STICKY' | 'SHAPE' | 'TEXT' | 'COPY' | 'LINE')}
  onClose={() => {
    // A choice closes the menu first and then puts; Escape or a press elsewhere only closes it.
    queueMicrotask(() => { if (store.dropping) store.dropPut('LINE'); });
  }}
/>
