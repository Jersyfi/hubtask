<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A table row's or column's menu, opened by its grip (§7.4, scene table): insert one before or
  // after it, the head row on or off (the first row only), and remove it. None has a key of its own.
  // A choice closes the menu first and then acts: the menu's question is cleared after both.
  import { ContextMenu, type MenuItem } from '@hubtask/design-system/components';
  import { MAX_COLS, MAX_ROWS, hasHead, tableShape } from '@hubtask/whiteboard';

  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store, room }: { store: BoardStore; room: HTMLElement | null } = $props();

  const asked = $derived(store.tableMenu);
  /** The line's place now: another person's row put in meanwhile moves it, one taken out closes the menu. */
  const index = $derived(store.tableMenuIndex);
  const table = $derived(asked ? store.tableOf(asked.id) : undefined);
  const items = $derived.by<MenuItem[]>(() => {
    if (!asked || !table || index === undefined) return [];
    const { rows, cols } = tableShape(table);
    const isRow = asked.axis === 'row';
    const full = isRow ? rows >= MAX_ROWS : cols >= MAX_COLS;
    const fullWhy = full ? t(isRow ? 'app.whiteboards.table_rows_full' : 'app.whiteboards.table_cols_full', { maximum: String(isRow ? MAX_ROWS : MAX_COLS) }) : undefined;
    const last = isRow ? rows <= 1 : cols <= 1;
    return [
      { id: 'before', label: t(isRow ? 'app.whiteboards.table_row_above' : 'app.whiteboards.table_col_left'), icon: isRow ? 'chevron-up' : 'chevron-left', disabledReason: fullWhy },
      { id: 'after', label: t(isRow ? 'app.whiteboards.table_row_below' : 'app.whiteboards.table_col_right'), icon: isRow ? 'chevron-down' : 'chevron-right', disabledReason: fullWhy },
      ...(isRow && index === 0 ? [{ id: 'head', label: t('app.whiteboards.table_head'), icon: 'table' as const, kind: 'radio' as const, checked: hasHead(table), hasSeparatorBefore: true }] : []),
      {
        id: 'remove', label: t(isRow ? 'app.whiteboards.table_row_remove' : 'app.whiteboards.table_col_remove'), icon: 'trash', isDestructive: true, hasSeparatorBefore: true,
        disabledReason: last ? t('app.whiteboards.table_least') : undefined,
      },
    ];
  });

  function chose(id: string) {
    const at = store.tableMenuIndex;
    if (!asked || at === undefined) return;
    const { id: table, axis } = asked;
    store.tableMenu = undefined;
    if (id === 'before') store.insertLine(table, axis, at);
    else if (id === 'after') store.insertLine(table, axis, at + 1);
    else if (id === 'head') store.toggleHead(table);
    else if (id === 'remove') store.removeLine(table, axis, at);
  }
</script>

<ContextMenu
  label={asked ? t(asked.axis === 'row' ? 'app.whiteboards.table_row_menu' : 'app.whiteboards.table_col_menu', { n: String((index ?? 0) + 1) }) : ''}
  {items}
  point={asked?.client ?? { x: 0, y: 0 }}
  isOpen={!!asked && !!table && index !== undefined && store.writable}
  {room}
  onselect={chose}
  onClose={() => queueMicrotask(() => { store.tableMenu = undefined; })}
/>
