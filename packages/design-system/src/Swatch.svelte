<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One option of a picker whose answers are pictures: a colour's round swatch, a symbol's or a
  // cover's square. The colour or the symbol is the option, so no radio dot stands beside it; the
  // chosen one carries one ring, its own hairline edge in the accent, inside its box, so nothing
  // is drawn over the next swatch or the row below. "None" is dashed, as a start from nothing is.
  //
  // A native radio, transparent and over the tile: the caller gives every swatch of a picker the
  // same `name` and binds the same `group`, and the browser makes them one group with its arrow
  // keys. Every swatch has a name in words (rule 3): a colour is never told by its colour alone.

  import type { Snippet } from 'svelte';

  import type { LabelToken } from '../dist/tokens.ts';

  interface Props {
    /** The option's name in words: the radio's name and its tooltip. */
    label: string;
    /** The picker's group: the same on every swatch of it, unique on the page. */
    name: string;
    value: string;
    /** The picker's chosen value, bound on every swatch of it. */
    group?: string;
    /** `round` for a colour, `square` for a symbol or a cover. */
    shape?: 'round' | 'square';
    /** The label colour it shows, where the option is a colour. */
    token?: LabelToken;
    /** The answer "none": dashed, as a start from nothing is. */
    isNone?: boolean;
    /** What a square shows: a symbol, a cover's picture. */
    children?: Snippet;
  }

  let { label, name, value, group = $bindable(''), shape = 'round', token, isNone = false, children }: Props = $props();
</script>

<label class="swatch" data-shape={shape} data-token={token} data-none={isNone ? '' : undefined} title={label}>
  <input type="radio" class="native" {name} {value} aria-label={label} bind:group />
  {@render children?.()}
</label>

<style>
  .swatch {
    box-sizing: border-box;
    position: relative;
    display: inline-grid;
    place-items: center;
    border: var(--bw-hairline) solid transparent;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .swatch[data-shape='round'] {
    inline-size: calc(var(--sp-300) + var(--sp-050));
    block-size: calc(var(--sp-300) + var(--sp-050));
    border-radius: var(--r-full);
  }

  .swatch[data-shape='square'] {
    inline-size: var(--density-control-sm-min);
    block-size: var(--density-control-sm-min);
    border-radius: var(--r-md);
  }

  .swatch[data-shape='square']:hover { background: var(--bg-surface-hover); }

  /* The radio stays in the tab order and keeps the arrow keys a group has; the tile is its face. */
  .native { position: absolute; inset: 0; margin: 0; opacity: 0; cursor: inherit; }
  /* What the tile shows is a picture of the option, never what takes the press. */
  .swatch > :global(:not(.native)) { pointer-events: none; }

  /* The one ring: the swatch's own hairline edge in the accent, inside its box. */
  .swatch:has(.native:checked) { border-style: solid; border-color: var(--accent-primary); color: var(--text-brand); }
  .swatch[data-shape='square']:has(.native:checked) { background: var(--accent-primary-subtle); }

  .swatch[data-none] { border: var(--bw-hairline) dashed var(--border-default); color: var(--text-subtle); }
  .swatch[data-none]:has(.native:checked) { border-color: var(--accent-primary); color: var(--text-brand); }

  /* Rule 5's ring: the edge is the chosen mark, so focus is a ring outside it. */
  .swatch:has(.native:focus-visible) { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }

  .swatch[data-token='slate'] { background: var(--label-slate-bg); }
  .swatch[data-token='blue'] { background: var(--label-blue-bg); }
  .swatch[data-token='teal'] { background: var(--label-teal-bg); }
  .swatch[data-token='green'] { background: var(--label-green-bg); }
  .swatch[data-token='lime'] { background: var(--label-lime-bg); }
  .swatch[data-token='amber'] { background: var(--label-amber-bg); }
  .swatch[data-token='orange'] { background: var(--label-orange-bg); }
  .swatch[data-token='red'] { background: var(--label-red-bg); }
  .swatch[data-token='magenta'] { background: var(--label-magenta-bg); }
  .swatch[data-token='violet'] { background: var(--label-violet-bg); }

  /* Forced colours paint every swatch the same and drop the ring's colour: the swatch keeps its
     own, and the chosen one carries a ring in the highlight. Its words say which colour it is. */
  @media (forced-colors: active) {
    .swatch { forced-color-adjust: none; border-color: CanvasText; }
    .swatch:has(.native:checked) { border-color: Highlight; box-shadow: inset 0 0 0 var(--bw-ring) Highlight; }
    .swatch:has(.native:focus-visible) { outline-color: Highlight; }
  }

  /* On a narrow screen the round swatch grows; under a thumb every swatch is a whole target (§7). */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .swatch[data-shape='round'] { inline-size: calc(var(--sp-400) + var(--sp-050)); block-size: calc(var(--sp-400) + var(--sp-050)); }
  }

  @media (pointer: coarse) {
    .swatch[data-shape='round'],
    .swatch[data-shape='square'] { inline-size: var(--layout-target); block-size: var(--layout-target); }
  }
</style>
