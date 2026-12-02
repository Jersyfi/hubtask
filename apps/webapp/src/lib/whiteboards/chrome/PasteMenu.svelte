<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The paste's own small menu (§7.5, scene table): values from a spreadsheet pasted on the empty
  // board land as a table, a note per row or a note per cell, each with what it makes. A grid past a
  // table's bounds offers the notes only and says why; Escape and a press elsewhere paste nothing.
  // A paste is a key (Ctrl/⌘ V), so the menu opens with its first choice ringed, as scene table
  // draws *As a table* ready to take Enter.
  import { ContextMenu, type MenuItem } from '@hubtask/design-system/components';
  import { MAX_COLS, MAX_ROWS, READ_COLS, READ_ROWS, type ValuesAs } from '@hubtask/whiteboard';

  import { messages, t } from '../../i18n/i18n.svelte.ts';
  import { formatCount } from '../../i18n/number.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store, room }: { store: BoardStore; room: HTMLElement | null } = $props();

  const pasting = $derived(store.pastingValues);
  const offer = $derived(pasting ? store.valuesOffer(pasting.values) : undefined);
  const n = (value: number) => formatCount(value, messages.locale);
  const items = $derived.by<MenuItem[]>(() => {
    if (!offer) return [];
    const why = offer.rows > READ_ROWS ? t('app.whiteboards.paste_past_rows', { rows: n(READ_ROWS), maximum: n(MAX_ROWS) })
      : offer.cols > READ_COLS ? t('app.whiteboards.paste_past_cols', { cols: n(READ_COLS), maximum: n(MAX_COLS) })
      : offer.rows > MAX_ROWS ? t('app.whiteboards.paste_too_many_rows', { rows: n(offer.rows), maximum: n(MAX_ROWS) })
      : offer.cols > MAX_COLS ? t('app.whiteboards.paste_too_many_cols', { cols: n(offer.cols), maximum: n(MAX_COLS) }) : undefined;
    return [
      ...(offer.fitsTable ? [{ id: 'TABLE', label: t('app.whiteboards.paste_as_table'), icon: 'table' as const, description: t('app.whiteboards.paste_as_table_hint', { rows: n(offer.rows), cols: n(offer.cols) }) }]
        : [{ id: 'none', label: t('app.whiteboards.paste_as_table'), icon: 'table' as const, disabledReason: why }]),
      ...(offer.rowNotesFit ? [{ id: 'NOTE_PER_ROW', label: t('app.whiteboards.paste_row_notes'), icon: 'list' as const, description: t('app.whiteboards.paste_notes_count', { count: offer.rowNotes }) }] : []),
      ...(offer.cellNotesFit ? [{ id: 'NOTE_PER_CELL', label: t('app.whiteboards.paste_cell_notes'), icon: 'layout-grid' as const, description: t('app.whiteboards.paste_cell_notes_count', { count: offer.cellNotes }) }] : []),
      ...(!offer.rowNotesFit && !offer.cellNotesFit && !offer.fitsTable ? [{ id: 'none-notes', label: t('app.whiteboards.paste_notes_full'), icon: 'sticky-note' as const, disabledReason: t('app.whiteboards.paste_notes_full') }] : []),
      { id: 'escape', label: t('app.whiteboards.paste_nothing'), icon: 'x', hasSeparatorBefore: true },
    ];
  });
  // Past a reading bound the size is not known: "more than" the bound, as the reason says it. A
  // plural's count is a number, which the message grouped as the locale groups it, as `n` does.
  const heading = $derived.by(() => {
    const rows = offer?.rows ?? 0;
    const cols = offer?.cols ?? 0;
    return t('app.whiteboards.paste_heading', {
      rows: Math.min(rows, READ_ROWS), rows_past: String(rows > READ_ROWS), cols: Math.min(cols, READ_COLS), cols_past: String(cols > READ_COLS),
    });
  });
</script>

<ContextMenu
  label={pasting ? heading : ''}
  isLabelShown
  isByKeyboard
  {items}
  point={pasting?.client ?? { x: 0, y: 0 }}
  isOpen={!!pasting && store.writable}
  {room}
  onselect={(id) => { if (id === 'TABLE' || id === 'NOTE_PER_ROW' || id === 'NOTE_PER_CELL') store.pasteValuesAs(id as ValuesAs); else store.pastingValues = undefined; }}
  onClose={() => queueMicrotask(() => { store.pastingValues = undefined; })}
/>
