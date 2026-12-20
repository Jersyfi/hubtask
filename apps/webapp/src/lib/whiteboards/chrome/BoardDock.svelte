<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The dock at the foot (W-2): the design system's `Dock` with the tools in their groups, each
  // with its key, and *Insert*; on a phone the way to the selection's bar; the shapes in a fan
  // at their tool, and the chosen pen's options at the pen.
  import { Button, Dock, FloatingBar, IconButton, Menu, type DockGroup, type DockPick, type MenuItem } from '@hubtask/design-system/components';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import { command, toolCommand } from '../commands.ts';
  import { device } from '../../device.svelte.ts';
  import { DOCK, dockGroups, penTool, phoneDock, type DockTool } from '../dock.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import type { Tool } from '../tools/types.ts';
  import { palette } from '../../palette/palette.svelte.ts';
  import { boardRows, menuActs } from '../commands.ts';
  import OutlinePicker from './OutlinePicker.svelte';
  import PenOptions from './PenOptions.svelte';

  const { store }: { store: BoardStore } = $props();
  const writable = $derived(store.writable);
  /** A tablet: the frame's middle widths, where *Insert* is a plus alone. */
  const isTablet = $derived(!viewport.isCompact && viewport.isBelowExpanded);

  /**
   * The dock as drawn here: what the reader may use (`commands.ts`); on a phone `phoneDock`'s, the
   * chosen drawing tool after select and a writer's rest under ＋. A pen carries its colour and words.
   */
  const groups = $derived<DockGroup[]>(
    dockGroups(viewport.isCompact, writable, store.tool).map((group) => ({
      id: group.group,
      label: t(`app.whiteboards.group_${group.group}`),
      tools: group.tools
        .filter((each) => command(toolCommand(each.tool)).applies(store))
        .map((each) => {
          const it = command(toolCommand(each.tool));
          const pen = each.tool === 'STROKE' || each.tool === 'HIGHLIGHTER' ? penTool(each.tool, device.pens, t) : undefined;
          return {
            id: each.tool, label: t(it.label), icon: it.icon, key: viewport.isCompact ? undefined : each.key,
            detail: pen ? pen.detail : it.detail ? t(it.detail) : undefined,
            isPressed: store.tool === each.tool, isHeld: store.tool === each.tool && store.held,
            // On a phone no corner mark: a second press there opens a sheet (scene pens).
            hasFan: each.tool === 'SHAPE' || (!!pen && !viewport.isCompact), tone: pen?.tone,
            // The shape's fan is drawn while it is chosen; a pen's options only after a second press.
            isFanOpen: store.tool === each.tool && (each.tool === 'SHAPE' || (!!pen && store.isPenOpen)),
          };
        }),
    })).filter((group) => group.tools.length > 0),
  );
  const foldedTools = $derived(
    viewport.isCompact && writable ? DOCK.flatMap((group) => group.tools).filter((each) => !phoneDock(writable).includes(each.tool)) : [],
  );

  const insertItems = $derived<MenuItem[]>([
    ...foldedTools.map((each) => ({ id: `tool:${each.tool}`, label: t(`app.whiteboards.tool_${each.tool.toLowerCase()}`), icon: command(toolCommand(each.tool)).icon })),
    ...(viewport.isCompact
      ? [{ id: 'redo', label: t('app.whiteboards.redo'), icon: 'redo-2' as const, disabledReason: store.canRedo ? undefined : t('app.whiteboards.nothing_to_redo') }]
      : []),
    // Scene dock's order: what is made here, then what comes from Hubtask, then the emoji and a
    // template, the import.
    { id: 'table', hasSeparatorBefore: foldedTools.length > 0, label: t('app.whiteboards.put_table'), icon: 'table' },
    { id: 'file', label: t('app.whiteboards.put_file'), icon: 'image', description: t('app.whiteboards.put_file_hint') },
    { id: 'tool:LINK', label: t('app.whiteboards.tool_link'), icon: 'link' },
    { id: 'entry', label: t('app.whiteboards.put_entry_short'), icon: 'square-check', description: t('app.whiteboards.put_entry_hint'), hasSeparatorBefore: true, groupHeading: t('app.whiteboards.insert_from_hubtask') },
    { id: 'card', label: t('app.whiteboards.put_card'), icon: 'book-open' },
    { id: 'emoji', label: t('app.whiteboards.put_emoji'), icon: 'smile', hasSeparatorBefore: true },
    // Templates wait for a larger screen (§7 Whiteboard).
    ...(viewport.isCompact ? [] : [{ id: 'template', label: t('app.whiteboards.put_template'), icon: 'layout-template' as const }]),
    { id: 'import', label: t('app.whiteboards.put_import'), icon: 'cloud-upload', description: t('app.whiteboards.put_import_hint') },
  ]);

  // *Insert*'s items in the palette too (§11.4), while the board is open and its person may write.
  // The palette is the keyboard's: its table is put at once where things land; the menu's waits for a press or a drag (§2.5).
  $effect(() => (writable ? palette.provide('whiteboard-insert', { rows: (words) => boardRows(menuActs(insertItems, (id) => (id === 'table' ? store.putTable() : insertChose(id))), words, t('app.whiteboards.palette_heading')) }) : undefined));

  function picked(id: string, how: DockPick) {
    command(toolCommand(id as DockTool)).run(store, how);
    // A click on the chosen pen opened its options: they open without the keyboard's ring.
    if (store.isPenOpen) store.isPenPressed = how !== 'keyboard';
  }

  function insertChose(id: string) {
    if (id.startsWith('tool:')) store.pickTool(id.slice(5) as Tool, false);
    else if (id === 'redo') store.redo();
    else if (id === 'table') store.pickTool('TABLE', false);
    else if (id === 'file') store.chooseFile();
    else if (id === 'entry') store.isPickingEntry = true;
    else if (id === 'card') store.isPickingCard = true;
    else if (id === 'emoji') store.isPickingEmoji = true;
    else if (id === 'template') store.isTemplating = true;
    else if (id === 'import') store.isImporting = true;
  }
</script>

{#snippet insert()}
  <Menu label={t('app.whiteboards.insert_short')} items={insertItems} onselect={insertChose} placement={{ side: 'block-start', align: 'end' }}>
    {#snippet trigger(props)}
      {#if viewport.isCompact}
        <IconButton icon="plus" label={t('app.whiteboards.insert_short')} data-board-insert {...props} />
      {:else if isTablet}
        <IconButton size="sm" icon="plus" label={t('app.whiteboards.insert_short')} data-board-insert {...props} />
      {:else}
        <Button size="sm" tone="subtle" icon="plus" data-board-insert {...props}>{t('app.whiteboards.insert_short')}</Button>
      {/if}
    {/snippet}
  </Menu>
  {#if viewport.isCompact && store.selected.length > 0}
    <IconButton icon="sliders-horizontal" label={t('app.whiteboards.properties')} onclick={() => (store.isBarAsked = !store.isBarAsked)} />
  {/if}
{/snippet}

<div class="dock-at" data-board-tools>
  <!-- A reader's dock ends with hand: no Insert, and no seam before nothing (§11.6). -->
  <Dock label={t('app.whiteboards.tools')} {groups} bind:element={store.parts.tools} end={writable ? insert : undefined} onpick={picked} />
</div>
{#if store.tool === 'STROKE' || store.tool === 'HIGHLIGHTER'}<PenOptions {store} />{/if}
{#if store.tool === 'SHAPE'}
  <!-- The twenty outlines as pictures in a popover at their tool (W-2, L-8; scene dock). -->
  <FloatingBar class="fan" role="group" aria-label={t('app.whiteboards.shape')} data-board-fan>
    <OutlinePicker heading={t('app.whiteboards.kind_shape')} keys={['R']} value={store.shape} onpick={(next) => (store.shape = next)} isTool />
  </FloatingBar>
{/if}

<style>
  /* Insert's menu open, its button looks pressed, as scene dock draws it: a toggle's selected look. */
  .dock-at :global([data-board-insert][aria-expanded='true']) {
    border-color: var(--accent-primary);
    background: var(--accent-primary-subtle);
    color: var(--text-brand);
  }
  /* The dock at the foot's middle (W-2); the Dock draws itself and scrolls inside its bar. */
  .dock-at {
    position: absolute;
    inset-block-end: var(--sp-200);
    inset-inline: 0;
    margin-inline: auto;
    inline-size: fit-content;
    max-inline-size: calc(100% - 2 * var(--sp-200));
  }
  /* As scene dock's popover: a space step and a half round the outlines. */
  :global(.floating-bar.fan) {
    padding: var(--sp-150);
    border-radius: var(--r-lg);
    position: absolute;
    inset-block-end: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-300));
    inset-inline: 0;
    margin-inline: auto;
    inline-size: fit-content;
  }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .dock-at { inset-block-end: var(--sp-100); }
  }
</style>
