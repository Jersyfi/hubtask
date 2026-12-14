<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts" module>
  import type { LabelToken } from '../dist/tokens.ts';

  /**
   * A swatch's colour: one of the ten labels, paper (the raised surface), ink (a line's own colour),
   * none, or canvas (a board's Default).
   */
  export type SwatchColour = LabelToken | 'paper' | 'ink' | 'none' | 'canvas';

  export interface SwatchOption {
    readonly value: string;
    /** The colour's word, resolved: a swatch is never named by its colour alone. */
    readonly label: string;
    readonly token: SwatchColour;
  }
</script>

<script lang="ts">
  // A choice of one colour (a board's notes, a shape's fill): a radio group of round swatches,
  // each a 24 px target (44 on a coarse pointer) with its colour inside, its word under it and the
  // chosen one ringed and ticked, so colour is never the only sign. One tab stop; the arrows walk
  // and choose, Home and End jump. The colour reaches the swatch as `data-token`, which the rules
  // below select on: no inline style.
  import Icon from './Icon.svelte';

  interface Props {
    /** What is chosen: the group's accessible name. */
    label: string;
    value: string | undefined;
    options: readonly SwatchOption[];
    onchange: (value: string) => void;
    /**
     * What a swatch shows: a fill's pale tone, or the deep tone a line is drawn in (`line`), or that
     * tone at the marker's see-through (`marker`), or a board's colour in this light (`board`); ink
     * is the primary text colour in each.
     */
    look?: 'fill' | 'line' | 'marker' | 'board';
  }

  const { label, value, options, onchange, look = 'fill' }: Props = $props();

  let group = $state<HTMLElement | null>(null);
  /** The swatch that holds the tab stop: the chosen one, else the first. */
  const stop = $derived(Math.max(0, options.findIndex((each) => each.value === value)));

  function choose(i: number) {
    const next = options[(i + options.length) % options.length];
    if (!next) return;
    onchange(next.value);
    group?.querySelectorAll<HTMLElement>('[role=radio]')[(i + options.length) % options.length]?.focus();
  }

  function key(event: KeyboardEvent, i: number) {
    const rtl = group ? getComputedStyle(group).direction === 'rtl' : false;
    const step = { ArrowRight: rtl ? -1 : 1, ArrowLeft: rtl ? 1 : -1, ArrowDown: 1, ArrowUp: -1 }[event.key];
    if (step !== undefined) choose(i + step);
    else if (event.key === 'Home') choose(0);
    else if (event.key === 'End') choose(options.length - 1);
    else return;
    event.preventDefault();
  }
</script>

<div class="swatches" role="radiogroup" aria-label={label} bind:this={group} data-swatch-group data-look={look}>
  {#each options as each, i (each.value)}
    <button type="button" role="radio" class="swatch" aria-checked={each.value === value} aria-label={each.label} tabindex={i === stop ? 0 : -1}
      data-token={each.token} onclick={() => onchange(each.value)} onkeydown={(event) => key(event, i)}>
      <span class="ring"><span class="fill">{#if each.value === value}<Icon name="check" size="sm" />{:else if each.token === 'none'}<Icon name="x" size="sm" />{/if}</span></span>
      <span class="word" aria-hidden="true">{each.label}</span>
    </button>
  {/each}
</div>

<style>
  .swatches { display: grid; grid-template-columns: repeat(5, var(--sp-600)); gap: var(--sp-050) 0; }
  .swatch {
    all: unset;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--sp-025);
    color: var(--text-secondary);
    font: inherit;
    font-size: var(--fs-050);
    cursor: pointer;
  }
  .ring {
    display: grid;
    place-items: center;
    inline-size: var(--sp-300);
    block-size: var(--sp-300);
    border-radius: var(--r-full);
  }
  .fill {
    display: grid;
    place-items: center;
    inline-size: var(--sp-250);
    block-size: var(--sp-250);
    border-radius: var(--r-full);
    background: var(--swatch-bg);
    color: var(--swatch-fg);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--border-default);
  }
  .swatch[aria-checked='true'] { color: var(--text-primary); font-weight: var(--fw-semibold); }
  .swatch[aria-checked='true'] .ring { box-shadow: 0 0 0 var(--bw-ring) var(--accent-primary); }
  .swatch:focus-visible .ring { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }

  /* A thumb's target (§7): the swatch's ring grows to layout.target. */
  @media (pointer: coarse) {
    .swatches { grid-template-columns: repeat(5, var(--layout-target)); }
    .ring { inline-size: var(--layout-target); block-size: var(--layout-target); }
  }

  /* The ten, paper, ink and none, written out: a custom property name cannot be built from a value. */
  .swatch[data-token='slate'] { --swatch-bg: var(--label-slate-bg); --swatch-fg: var(--label-slate-fg); }
  .swatch[data-token='blue'] { --swatch-bg: var(--label-blue-bg); --swatch-fg: var(--label-blue-fg); }
  .swatch[data-token='teal'] { --swatch-bg: var(--label-teal-bg); --swatch-fg: var(--label-teal-fg); }
  .swatch[data-token='green'] { --swatch-bg: var(--label-green-bg); --swatch-fg: var(--label-green-fg); }
  .swatch[data-token='lime'] { --swatch-bg: var(--label-lime-bg); --swatch-fg: var(--label-lime-fg); }
  .swatch[data-token='amber'] { --swatch-bg: var(--label-amber-bg); --swatch-fg: var(--label-amber-fg); }
  .swatch[data-token='orange'] { --swatch-bg: var(--label-orange-bg); --swatch-fg: var(--label-orange-fg); }
  .swatch[data-token='red'] { --swatch-bg: var(--label-red-bg); --swatch-fg: var(--label-red-fg); }
  .swatch[data-token='magenta'] { --swatch-bg: var(--label-magenta-bg); --swatch-fg: var(--label-magenta-fg); }
  .swatch[data-token='violet'] { --swatch-bg: var(--label-violet-bg); --swatch-fg: var(--label-violet-fg); }
  .swatch[data-token='paper'] { --swatch-bg: var(--bg-raised); --swatch-fg: var(--text-primary); }
  .swatch[data-token='ink'] { --swatch-bg: var(--text-primary); --swatch-fg: var(--text-inverse); }
  .swatch[data-token='none'] { --swatch-bg: var(--bg-surface); --swatch-fg: var(--text-secondary); }
  .swatch[data-token='canvas'] { --swatch-bg: var(--bg-canvas); --swatch-fg: var(--text-primary); }
  /* A line's look: the deep tone a stroke is drawn in, the tick inverse on it. A marker's: that tone
     at the marker's see-through under the tick, which stays opaque in the primary text colour. */
  .swatches:not([data-look='fill']) .swatch[data-token='slate'] { --swatch-bg: var(--label-slate-fg); }
  .swatches:not([data-look='fill']) .swatch[data-token='blue'] { --swatch-bg: var(--label-blue-fg); }
  .swatches:not([data-look='fill']) .swatch[data-token='teal'] { --swatch-bg: var(--label-teal-fg); }
  .swatches:not([data-look='fill']) .swatch[data-token='green'] { --swatch-bg: var(--label-green-fg); }
  .swatches:not([data-look='fill']) .swatch[data-token='lime'] { --swatch-bg: var(--label-lime-fg); }
  .swatches:not([data-look='fill']) .swatch[data-token='amber'] { --swatch-bg: var(--label-amber-fg); }
  .swatches:not([data-look='fill']) .swatch[data-token='orange'] { --swatch-bg: var(--label-orange-fg); }
  .swatches:not([data-look='fill']) .swatch[data-token='red'] { --swatch-bg: var(--label-red-fg); }
  .swatches:not([data-look='fill']) .swatch[data-token='magenta'] { --swatch-bg: var(--label-magenta-fg); }
  .swatches:not([data-look='fill']) .swatch[data-token='violet'] { --swatch-bg: var(--label-violet-fg); }
  .swatches[data-look='line'] .swatch { --swatch-fg: var(--text-inverse); }
  .swatches[data-look='marker'] .swatch { --swatch-fg: var(--text-primary); }
  .swatches[data-look='marker'] .fill { position: relative; isolation: isolate; background: none; }
  .swatches[data-look='marker'] .fill::before {
    content: '';
    position: absolute;
    inset: 0;
    z-index: -1;
    border-radius: inherit;
    background: var(--swatch-bg);
    opacity: var(--opacity-marker);
  }
  /* A board's look: the board's paper of each colour in this light, the tick in ink. After the line's
     rules, which select these swatches too. The longer words need air between the columns. */
  .swatches[data-look='board'] { column-gap: var(--sp-100); }
  .swatches[data-look='board'] .swatch { --swatch-fg: var(--text-primary); }
  .swatches[data-look='board'] .swatch[data-token='amber'] { --swatch-bg: var(--board-paper-amber); }
  .swatches[data-look='board'] .swatch[data-token='blue'] { --swatch-bg: var(--board-paper-blue); }
  .swatches[data-look='board'] .swatch[data-token='green'] { --swatch-bg: var(--board-paper-green); }
  .swatches[data-look='board'] .swatch[data-token='violet'] { --swatch-bg: var(--board-paper-violet); }
</style>
