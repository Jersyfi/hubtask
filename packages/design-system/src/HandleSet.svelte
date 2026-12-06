<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts" module>
  /** One handle of the set: a corner or a side by its compass point, the turn, or a quick one beside a side. */
  export type HandleId = 'nw' | 'n' | 'ne' | 'e' | 'se' | 's' | 'sw' | 'w' | 'rotate' | 'quick-n' | 'quick-e' | 'quick-s' | 'quick-w';
  export type HandleKind = 'corners' | 'sides' | 'rotate' | 'quick';
  /** A box in the drawing's units, which the set draws in at the screen's size. */
  export interface HandleBox { readonly x: number; readonly y: number; readonly width: number; readonly height: number }
</script>

<script lang="ts">
  import DrawnIcon from './DrawnIcon.svelte';
  import { gripsOf } from './handles.ts';
  import { isCompactWidth } from './media.ts';

  // The box round what is chosen on a canvas (a board's selection, §5.2 of its specification),
  // drawn in an SVG at the screen's size: the outline, eight resize handles at its corners and
  // sides, the turn above it, and the quick handles beside each side. Its handles are pointer marks
  // only: their keyboard way is the caller's (the arrows with Alt, an object's menu, WCAG 2.5.7), so
  // none takes the focus. A locked choice draws its box dashed and no handle.
  //
  // Every drawn distance comes from the space scale through the stylesheet: a handle is placed at
  // its point by the box's own numbers, and drawn there by rules, so no length is written here.

  interface Props {
    box: HandleBox;
    /** Degrees about the box's centre. */
    rotation?: number;
    handles: readonly HandleKind[];
    /** A locked choice: the box dashed, no handle. */
    isLocked?: boolean;
    /** A handle pressed. */
    ondown?: (event: PointerEvent, handle: HandleId) => void;
  }

  const { box, rotation = 0, handles, isLocked = false, ondown }: Props = $props();

  const { x, y, width: w, height: h } = $derived(box);
  const has = (kind: HandleKind) => !isLocked && handles.includes(kind);
  /** A grip's target on the screen, from the space scale: a thumb's on a coarse pointer or a phone. */
  let target = $state(0);
  $effect(() => {
    const style = getComputedStyle(document.documentElement);
    const isCoarse = (typeof matchMedia === 'function' && matchMedia('(pointer: coarse)').matches) || isCompactWidth();
    target = Number.parseFloat(style.getPropertyValue(isCoarse ? '--layout-target' : '--sp-300')) || 0;
  });
  // A box too small for its grips keeps its corners only, outside it, so a press inside moves it.
  const grips = $derived(gripsOf(box, target, { corners: has('corners'), sides: has('sides') }));
  // The top quick handle would stand where the turn does; with the turn it is left out.
  const quick = $derived<[HandleId, number, number][]>(has('quick')
    ? ([['quick-n', x + w / 2, y], ['quick-e', x + w, y + h / 2], ['quick-s', x + w / 2, y + h], ['quick-w', x, y + h / 2]] as [HandleId, number, number][])
      .filter(([id]) => id !== 'quick-n' || !has('rotate'))
    : []);

  const press = (handle: HandleId) => (event: PointerEvent) => {
    event.stopPropagation();
    ondown?.(event, handle);
  };
</script>

<g class="handle-set" class:locked={isLocked} transform={rotation ? `rotate(${rotation} ${x + w / 2} ${y + h / 2})` : undefined} data-handle-set>
  <!-- The outline stands a space step outside the box, clear of the object's own edge; the inner
       drawing's size is the box's, so the step is the stylesheet's. -->
  <svg class="frame" {x} {y} width={w} height={h} overflow="visible"><rect class="outline" /></svg>
  {#if has('rotate')}
    <g transform={`translate(${x + w / 2} ${y})`}>
      <g class="turn" role="presentation" onpointerdown={press('rotate')} data-handle="rotate">
        <rect class="stem" />
        <circle class="hit" /><circle class="knob" /><DrawnIcon name="rotate-cw" class="glyph" />
      </g>
    </g>
  {/if}
  {#each quick as [id, px, py] (id)}
    <g transform={`translate(${px} ${py})`}>
      <!-- A pointer's handle only: the board it stands on is one Tab stop. -->
      <g class="quick" data-side={id.slice(6)} role="presentation" tabindex="-1" onpointerdown={press(id)} data-handle={id}>
        <circle class="hit" /><circle class="disc" />
        <!-- The plus stays upright on a turned box, where it would read as a cross. -->
        <g transform={`rotate(${-rotation})`} data-upright><DrawnIcon name="plus" side="--fs-300" class="glyph" /></g>
      </g>
    </g>
  {/each}
  {#each grips.grips as { id, x: px, y: py } (id)}
    <g transform={`translate(${px} ${py})`}>
      <g class="grip" data-at={id} role="presentation" onpointerdown={press(id)} data-handle={id}>
        <rect class="hit" /><rect class="mark" />
      </g>
    </g>
  {/each}
</g>

<style>
  /* The drawing's units are the screen's pixels here; every length is a token. */
  .frame { pointer-events: none; }
  .outline {
    x: calc(-1 * var(--sp-025));
    y: calc(-1 * var(--sp-025));
    width: calc(100% + 2 * var(--sp-025));
    height: calc(100% + 2 * var(--sp-025));
    rx: var(--r-xs);
    fill: none;
    stroke: var(--accent-primary);
    stroke-width: var(--bw-ring);
    pointer-events: none;
  }
  .locked .outline { stroke-width: var(--bw-thick); stroke-dasharray: var(--sp-050) var(--sp-050); }

  .grip .mark {
    x: calc(var(--layout-handle) / -2);
    y: calc(var(--layout-handle) / -2);
    width: var(--layout-handle);
    height: var(--layout-handle);
    rx: var(--sp-025);
    fill: var(--bg-surface);
    stroke: var(--accent-primary);
    stroke-width: var(--bw-ring);
  }
  .grip .hit, .turn .hit, .quick .hit { fill: transparent; }
  .grip .hit {
    x: calc(var(--sp-300) / -2);
    y: calc(var(--sp-300) / -2);
    width: var(--sp-300);
    height: var(--sp-300);
  }
  .grip[data-at='nw'], .grip[data-at='se'] { cursor: nwse-resize; }
  .grip[data-at='ne'], .grip[data-at='sw'] { cursor: nesw-resize; }
  .grip[data-at='n'], .grip[data-at='s'] { cursor: ns-resize; }
  .grip[data-at='e'], .grip[data-at='w'] { cursor: ew-resize; }

  /* The turn stands a space step above the top side's middle. */
  .turn { transform: translateY(calc(-1 * (var(--sp-300) + var(--sp-050)))); cursor: grab; }
  .turn .stem {
    x: calc(var(--bw-thick) / -2);
    y: var(--sp-100);
    width: var(--bw-thick);
    height: calc(var(--sp-300) + var(--sp-050) - var(--sp-100));
    fill: var(--accent-primary);
  }
  .turn .knob { r: var(--sp-100); fill: var(--bg-surface); stroke: var(--accent-primary); stroke-width: var(--bw-ring); }
  .turn .hit { r: var(--sp-150); }
  .turn :global(.glyph) { color: var(--accent-primary); stroke-width: calc(var(--bw-ring) + var(--bw-hairline)); }

  /* A quick handle stands beyond its side's middle, clear of an arrowhead ending there. */
  .quick { cursor: copy; }
  .quick[data-side='n'] { transform: translateY(calc(-1 * var(--layout-quick))); }
  .quick[data-side='e'] { transform: translateX(var(--layout-quick)); }
  .quick[data-side='s'] { transform: translateY(var(--layout-quick)); }
  .quick[data-side='w'] { transform: translateX(calc(-1 * var(--layout-quick))); }
  .quick .disc { r: var(--sp-150); fill: var(--accent-primary-subtle); stroke: var(--accent-primary); stroke-width: var(--bw-hairline); }
  .quick .hit { r: calc(var(--sp-300) / 2 + var(--sp-050)); }
  .quick :global(.glyph) { color: var(--text-brand); stroke-width: calc(var(--bw-ring) + var(--bw-hairline)); }
  .quick:hover .disc { fill: var(--accent-primary); }
  .quick:hover :global(.glyph) { color: var(--text-inverse); }

  /* A thumb's target (§7): every handle's hit area grows to layout.target. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (pointer: coarse), (width < 600px) {
    .grip .hit { x: calc(var(--layout-target) / -2); y: calc(var(--layout-target) / -2); width: var(--layout-target); height: var(--layout-target); }
    .turn .hit, .quick .hit { r: calc(var(--layout-target) / 2); }
  }
</style>
