<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The selection's box (§5.2): one box round what is chosen, drawn by `HandleSet` at the screen's
  // size whatever the zoom. A writer's box has its eight grips, and one object its quick handles
  // beside its sides: dragged they draw an arrow, pressed they put the neighbour (W-4). A stroke's
  // grips scale its points (scene select). A reader's box and a locked choice have none; a locked
  // one is dashed (W-10). One turned object has its box turned with it, its grips at its turned
  // corners; a note, a shape, a text, a picture and several with one of them have the turn above
  // (§5.1, §5.2). A connector's end handles are stage C's (§6.5).
  import { HandleSet, type HandleId, type HandleKind } from '@hubtask/design-system/components';
  import { TURNING, bounds, isKnownKind, localBox, turnOf, type Element, type Viewport } from '@hubtask/whiteboard';

  import { viewport } from '../../../frame/viewport.svelte.ts';

  interface Props {
    chosen: readonly Element[];
    view: Viewport;
    isWritable: boolean;
    onhandle: (event: PointerEvent, handle: HandleId) => void;
  }

  const { chosen, view, isWritable, onhandle }: Props = $props();
  const QUICK: ReadonlySet<string> = new Set(['STICKY', 'SHAPE', 'TEXT', 'CARD']);
  /** A connector shows its own line chosen; the box stands round the rest. */
  const boxed = $derived(chosen.filter((e) => e.kind !== 'CONNECTOR'));
  /** One turned object: its box unturned, which the set draws turned about its centre. */
  const turn = $derived(boxed.length === 1 && boxed[0] ? turnOf(boxed[0]) : 0);
  const area = $derived(turn !== 0 && boxed[0] ? localBox(boxed[0]) : bounds(boxed));
  const isLocked = $derived(boxed.length > 0 && boxed.every((e) => e.locked));
  const one = $derived(boxed.length === 1 ? boxed[0] : undefined);
  const handles = $derived<HandleKind[]>(
    !isWritable || boxed.some((e) => e.locked) || (one && !isKnownKind(one.kind)) ? []
    // The quick handles put a note's, a shape's, a text's or a card's next object (§5.8); another
    // kind has none, and a phone none, where they would lie on the neighbours (scene select draws none there).
    : [
      'corners', 'sides',
      ...(boxed.some((e) => TURNING.has(e.kind)) ? ['rotate' as const] : []),
      ...(one && QUICK.has(one.kind) && !viewport.isCompact ? ['quick' as const] : []),
    ],
  );
  // Drawn in the screen's pixels: the group turns the view's origin and zoom back.
  const box = $derived(area && {
    x: (area.left - view.x) * view.zoom, y: (area.top - view.y) * view.zoom,
    width: (area.right - area.left) * view.zoom, height: (area.bottom - area.top) * view.zoom,
  });
</script>

{#if box}
  <g transform={`translate(${view.x} ${view.y}) scale(${1 / view.zoom})`} data-board-box>
    <HandleSet {box} rotation={turn} {handles} {isLocked} ondown={onhandle} />
  </g>
{/if}
