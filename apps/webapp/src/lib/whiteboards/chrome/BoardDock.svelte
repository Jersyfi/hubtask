<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The dock at the foot (W-2): the tools in their groups, each with its key, *Insert*, and on a
  // phone the way to the selection's bar; the shapes in a fan at their tool.
  import { Button, IconButton, Menu, type MenuItem } from '@hubtask/design-system/components';
  import type { IconName } from '@hubtask/design-system/icons';
  import { SHAPES } from '@hubtask/whiteboard';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import { DOCK, PHONE_DOCK } from '../dock.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import type { Tool } from '../tools/types.ts';

  const { store }: { store: BoardStore } = $props();
  const writable = $derived(store.writable);
  /** A tablet: the frame's middle widths, where *Insert* is a plus alone. */
  const isTablet = $derived(!viewport.isCompact && viewport.isBelowExpanded);

  const ICONS: Record<Tool, IconName> = {
    select: 'mouse-pointer-2', HAND: 'hand', STICKY: 'sticky-note', SHAPE: 'shapes', TEXT: 'type', CONNECTOR: 'move-up-right',
    FRAME: 'frame', STROKE: 'pencil', HIGHLIGHTER: 'highlighter', ERASER: 'eraser', COMMENT: 'message-circle', LINK: 'link',
  };
  /** The dock as drawn here: a reader has the hand and the comment; a phone the four of §7, the rest under ⋯. */
  const dockGroups = $derived(
    DOCK.map((group) => ({
      group: group.group,
      tools: group.tools.filter((each) => (writable || each.tool === 'select' || each.tool === 'HAND' || each.tool === 'COMMENT') && (!viewport.isCompact || PHONE_DOCK.includes(each.tool))),
    })).filter((group) => group.tools.length > 0),
  );
  const foldedTools = $derived(
    viewport.isCompact && writable ? DOCK.flatMap((group) => group.tools).filter((each) => !PHONE_DOCK.includes(each.tool)) : [],
  );

  const insertItems = $derived<MenuItem[]>([
    ...foldedTools.map((each) => ({ id: `tool:${each.tool}`, label: t(`app.whiteboards.tool_${each.tool.toLowerCase()}`), icon: ICONS[each.tool] })),
    ...(viewport.isCompact
      ? [{ id: 'redo', label: t('app.whiteboards.redo'), icon: 'redo-2' as const, disabledReason: store.canRedo ? undefined : t('app.whiteboards.nothing_to_redo') }]
      : []),
    { id: 'tool:LINK', hasSeparatorBefore: foldedTools.length > 0, label: t('app.whiteboards.tool_link'), icon: 'link' },
    { id: 'file', label: store.isUploading ? t('app.whiteboards.uploading') : t('app.whiteboards.put_file'), icon: 'paperclip', disabledReason: store.isUploading ? t('app.whiteboards.uploading') : undefined },
    { id: 'entry', label: t('app.whiteboards.put_entry'), icon: 'square-check' },
    // Templates wait for a larger screen (§7 Whiteboard).
    ...(viewport.isCompact ? [] : [{ id: 'template', label: t('app.whiteboards.template_put_menu'), icon: 'layout-template' as const, hasSeparatorBefore: true }]),
  ]);

  function insertChose(id: string) {
    if (id.startsWith('tool:')) store.pickTool(id.slice(5) as Tool, false);
    else if (id === 'redo') store.redo();
    else if (id === 'file') store.chooseFile();
    else if (id === 'entry') store.isPickingEntry = true;
    else if (id === 'template') store.isTemplating = true;
  }
</script>

<div class="dock" role="toolbar" aria-label={t('app.whiteboards.tools')} bind:this={store.parts.tools} data-board-tools>
  {#each dockGroups as group, g (group.group)}
    {#if g > 0}<span class="seam" aria-hidden="true"></span>{/if}
    <div class="dock-group" role="group" aria-label={t(`app.whiteboards.group_${group.group}`)} data-dock-group={group.group}>
      {#each group.tools as each (each.tool)}
        <span class="dock-tool">
          <IconButton
            size="sm"
            icon={ICONS[each.tool]}
            tone="subtle"
            aria-pressed={store.tool === each.tool}
            aria-keyshortcuts={each.key}
            label={`${t(`app.whiteboards.tool_${each.tool.toLowerCase()}`)} (${each.key})`}
            data-tool={each.tool}
            onclick={(event: MouseEvent) => store.pickTool(each.tool, event.detail === 0, event.detail === 2)}
          />
          {#if !viewport.isCompact}<kbd class="key" aria-hidden="true">{each.key}</kbd>{/if}
          {#if store.tool === each.tool && store.held}<span class="held" aria-hidden="true"></span>{/if}
        </span>
      {/each}
    </div>
  {/each}
  {#if writable}
    <Menu label={t('app.whiteboards.insert')} items={insertItems} onselect={insertChose} placement={{ side: 'block-start', align: 'center' }}>
      {#snippet trigger(props)}
        {#if viewport.isCompact}
          <IconButton icon="ellipsis" label={t('app.whiteboards.insert')} data-board-insert {...props} />
        {:else if isTablet}
          <IconButton size="sm" icon="plus" label={t('app.whiteboards.insert')} data-board-insert {...props} />
        {:else}
          <Button size="sm" tone="secondary" icon="plus" data-board-insert {...props}>{t('app.whiteboards.insert_short')}</Button>
        {/if}
      {/snippet}
    </Menu>
  {/if}
  {#if viewport.isCompact && store.selected.length > 0 && writable}
    <IconButton icon="sliders-horizontal" label={t('app.whiteboards.properties')} onclick={() => (store.isBarAsked = !store.isBarAsked)} />
  {/if}
</div>
{#if store.tool === 'SHAPE'}
  <!-- The shapes in a fan at their tool (W-2). -->
  <div class="fan" role="radiogroup" aria-label={t('app.whiteboards.shape')} data-board-fan>
    {#each SHAPES as each (each)}
      <button type="button" role="radio" class="fan-shape" aria-checked={store.shape === each} onclick={() => (store.shape = each)}>{t(`app.whiteboards.shape_${each.toLowerCase()}`)}</button>
    {/each}
  </div>
{/if}

<style>
  .dock, .fan {
    position: absolute;
    display: flex;
    align-items: center;
    gap: var(--sp-025);
    box-sizing: border-box;
    padding: var(--sp-050);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-raised);
    box-shadow: var(--shadow-overlay);
  }
  .seam { align-self: stretch; inline-size: var(--bw-hairline); margin-inline: var(--sp-050); background: var(--border-subtle); }

  /* The dock at the foot, grouped, each tool with its key (W-2). */
  .dock {
    inset-block-end: var(--sp-200);
    inset-inline: 0;
    margin-inline: auto;
    inline-size: fit-content;
    max-inline-size: calc(100% - 2 * var(--sp-200));
    overflow-x: auto;
  }
  .dock-group { display: flex; gap: var(--sp-025); }
  .dock-tool { position: relative; display: inline-flex; }
  .key {
    position: absolute;
    inset-block-end: 0;
    inset-inline-end: var(--sp-025);
    color: var(--text-subtle);
    font-family: inherit;
    font-size: var(--fs-050);
    line-height: 1;
    pointer-events: none;
  }
  .held { position: absolute; inset-block-start: var(--sp-025); inset-inline-end: var(--sp-025); inline-size: var(--sp-050); block-size: var(--sp-050); border-radius: var(--r-full); background: var(--accent-primary); }
  .fan {
    inset-block-end: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-300));
    inset-inline: 0;
    margin-inline: auto;
    inline-size: fit-content;
  }
  .fan-shape { all: unset; padding: var(--sp-050) var(--sp-100); border-radius: var(--r-sm); font-size: var(--fs-075); cursor: pointer; }
  .fan-shape[aria-checked='true'] { background: var(--accent-primary-subtle); color: var(--text-brand); font-weight: var(--fw-semibold); }
  .fan-shape:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .dock { inset-block-end: var(--sp-100); }
  }
</style>
