<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The selection's box (§5.2): one box round what is chosen, drawn by `HandleSet` at the screen's
  // size whatever the zoom. A writer's box has its eight grips, and one object its quick handles
  // beside its sides: dragged they draw an arrow, pressed they put the neighbour (W-4). A stroke's
  // grips scale its points (scene select). A reader's box and a locked choice have none; a locked
  // one is dashed (W-10). One turned object has its box turned with it, its grips at its turned
  // corners; a note, a shape, a text, a picture and several with one of them have the turn above
  // (§5.1, §5.2). One chosen connector has a handle at each end and one at its label's place
  // (§6.5): an end dragged re-attaches, the label's opens its field or drags a free line; a reader's
  // and a locked connector have none.
  import { HandleSet, type HandleId, type HandleKind } from '@hubtask/design-system/components';
  import { TURNING, bounds, endsOf, isKnownKind, localBox, pointAlong, routeOf, turnOf, type Element, type Point, type Viewport } from '@hubtask/whiteboard';

  import type { LineHandle } from '../../tools/router.ts';

  interface Props {
    chosen: readonly Element[];
    byId: ReadonlyMap<string, Element>;
    view: Viewport;
    isWritable: boolean;
    onhandle: (event: PointerEvent, handle: HandleId | LineHandle) => void;
  }

  const { chosen, byId, view, isWritable, onhandle }: Props = $props();
  /** One chosen connector a writer may change: its ends and its label's place on the screen. */
  const line = $derived.by(() => {
    const [c] = chosen;
    if (chosen.length !== 1 || c?.kind !== 'CONNECTOR' || !isWritable || c.locked) return undefined;
    const [s, e] = endsOf(c, byId);
    const screen = (p: Point) => ({ x: (p.x - view.x) * view.zoom, y: (p.y - view.y) * view.zoom });
    return { from: screen(s.at), to: screen(e.at), label: screen(pointAlong(routeOf(c, byId), 0.5)), hasLabel: !!c.text };
  });
  const press = (handle: LineHandle) => (event: PointerEvent) => {
    event.stopPropagation();
    onhandle(event, handle);
  };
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
    // The quick handles put a note's, a shape's, a text's or a card's next object (§5.8), on a phone
    // too; another kind has none.
    // A table alone has its corners only, as scene table draws it: its sides' middles are its rows' and columns' grips' places.
    : [
      'corners', ...(one?.kind === 'TABLE' ? [] : ['sides' as const]),
      ...(boxed.some((e) => TURNING.has(e.kind)) ? ['rotate' as const] : []),
      ...(one && QUICK.has(one.kind) ? ['quick' as const] : []),
    ],
  );
  // Drawn in the screen's pixels: the group turns the view's origin and zoom back.
  const box = $derived(area && {
    x: (area.left - view.x) * view.zoom, y: (area.top - view.y) * view.zoom,
    width: (area.right - area.left) * view.zoom, height: (area.bottom - area.top) * view.zoom,
  });
</script>

{#if line}
  <g transform={`translate(${view.x} ${view.y}) scale(${1 / view.zoom})`} data-board-line-handles>
    {#if !line.hasLabel}
      <g class="line-grip" transform={`translate(${line.label.x} ${line.label.y})`} role="presentation" onpointerdown={press('label')} data-handle="label">
        <circle class="hit" /><rect class="mark" />
      </g>
    {/if}
    {#each [['end-from', line.from], ['end-to', line.to]] as const as [id, at] (id)}
      <g class="line-end" transform={`translate(${at.x} ${at.y})`} role="presentation" onpointerdown={press(id)} data-handle={id}>
        <circle class="hit" /><circle class="mark" />
      </g>
    {/each}
  </g>
{/if}
{#if box}
  <g transform={`translate(${view.x} ${view.y}) scale(${1 / view.zoom})`} data-board-box>
    <HandleSet {box} rotation={turn} {handles} {isLocked} ondown={onhandle} />
  </g>
{/if}

<style>
  /* A connector's handles at the screen's size, as scene connect draws its ends. */
  .line-end, .line-grip { cursor: move; }
  .line-end .mark { r: calc(var(--layout-handle) / 2); fill: var(--bg-surface); stroke: var(--accent-primary); stroke-width: var(--bw-ring); }
  .line-grip .mark {
    x: calc(var(--layout-handle) / -2);
    y: calc(var(--layout-handle) / -2);
    width: var(--layout-handle);
    height: var(--layout-handle);
    rx: var(--sp-025);
    fill: var(--accent-primary-subtle);
    stroke: var(--accent-primary);
    stroke-width: var(--bw-ring);
  }
  .line-end .hit, .line-grip .hit { r: var(--sp-150); fill: transparent; }
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (pointer: coarse), (width < 600px) {
    .line-end .hit, .line-grip .hit { r: calc(var(--layout-target) / 2); }
  }
</style>
