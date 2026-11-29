<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The selection's box (§5.2): one box round what is chosen, drawn by `HandleSet` at the screen's
  // size whatever the zoom. A writer's box has its eight grips, and one object its quick handles
  // beside its sides: dragged they draw an arrow, pressed they put the neighbour (W-4). A stroke's
  // grips scale its points (scene select). A reader's box and a locked choice have none; a locked
  // one is dashed (W-10). The turn waits for rotation. A connector's end handles are stage C's (§6.5).
  import { HandleSet, type HandleId, type HandleKind } from '@hubtask/design-system/components';
  import { bounds, isKnownKind, type Element, type Viewport } from '@hubtask/whiteboard';

  import { viewport } from '../../../frame/viewport.svelte.ts';

  interface Props {
    chosen: readonly Element[];
    view: Viewport;
    isWritable: boolean;
    onhandle: (event: PointerEvent, handle: HandleId) => void;
  }

  const { chosen, view, isWritable, onhandle }: Props = $props();
  /** A connector shows its own line chosen; the box stands round the rest. */
  const boxed = $derived(chosen.filter((e) => e.kind !== 'CONNECTOR'));
  const area = $derived(bounds(boxed));
  const isLocked = $derived(boxed.length > 0 && boxed.every((e) => e.locked));
  const one = $derived(boxed.length === 1 ? boxed[0] : undefined);
  const handles = $derived<HandleKind[]>(
    !isWritable || boxed.some((e) => e.locked) || (one && !isKnownKind(one.kind)) ? []
    // The quick handles put a note's or a shape's next object (§5.8); another kind has none, and a
    // phone none, where they would lie on the neighbours (scene select draws none there).
    : one && (one.kind === 'STICKY' || one.kind === 'SHAPE') && !viewport.isCompact ? ['corners', 'sides', 'quick']
    : ['corners', 'sides'],
  );
  // Drawn in the screen's pixels: the group turns the view's origin and zoom back.
  const box = $derived(area && {
    x: (area.left - view.x) * view.zoom, y: (area.top - view.y) * view.zoom,
    width: (area.right - area.left) * view.zoom, height: (area.bottom - area.top) * view.zoom,
  });
</script>

{#if box}
  <g transform={`translate(${view.x} ${view.y}) scale(${1 / view.zoom})`} data-board-box>
    <HandleSet {box} {handles} {isLocked} ondown={onhandle} />
  </g>
{/if}
