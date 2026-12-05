<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A level, named where an entry, a ladder or a view says which one (design-system.md §4, wave 3).
  //
  // The mark is the level's shape, so a ladder reads by its marks even where the names are a
  // team's own; where the caller hands in the level's configured icon, as a ladder a template
  // brings is previewed, the icon stands instead. The colour is a label pair the caller hands in.
  import type { IconName } from './icons/index.ts';
  import Icon from './Icon.svelte';
  import VisuallyHidden from './VisuallyHidden.svelte';
  import { labelTokenOr, shapeMark } from './levels.ts';

  interface Props {
    /** The level's name in this place, resolved. Content of the workspace, not a message code. */
    name: string;
    /** `TASK`, `WORK_PACKAGE` or `ACTIVITY`: the shape the level stands on. */
    shape: string;
    /** One of the ten label tokens; another value falls back to slate. */
    colorToken?: string;
    /** The level's configured icon, drawn in place of its shape's mark. */
    icon?: IconName;
    /** Whether the place hides this level: drawn quiet and dashed, with the eye struck through. */
    isHidden?: boolean;
    /** The word a screen reader hears for a hidden level - "hidden here". Required with `isHidden`. */
    hiddenLabel?: string;
  }

  const { name, shape, colorToken, icon, isHidden = false, hiddenLabel }: Props = $props();

  const token = $derived(labelTokenOr(colorToken));
  const mark = $derived(shapeMark(shape));
</script>

<span class="level-chip" data-token={token} data-hidden={isHidden ? '' : undefined}>
  {#if icon}
    <span class="icon" aria-hidden="true"><Icon name={icon} size="sm" /></span>
  {:else}
    <span class="mark" data-mark={mark} aria-hidden="true"></span>
  {/if}
  <span class="name" title={name}>{name}</span>
  {#if isHidden}
    <span class="hidden-mark" aria-hidden="true"><Icon name="eye-off" size="sm" /></span>
    {#if hiddenLabel}<VisuallyHidden>{hiddenLabel}</VisuallyHidden>{/if}
  {/if}
</span>

<style>
  /* The scenes' chip: a pill in the label's pair, the mark before the name. */
  .level-chip {
    display: inline-flex;
    align-items: center;
    gap: calc(var(--sp-050) + var(--sp-025));
    max-inline-size: 100%;
    padding-block: var(--bw-hairline);
    padding-inline: calc(var(--sp-100) - var(--bw-hairline)) calc(var(--sp-150) - var(--sp-025));
    border: var(--bw-hairline) solid transparent;
    border-radius: var(--r-full);
    background: var(--chip-bg);
    color: var(--chip-fg);
    font-size: var(--fs-075);
    font-weight: var(--fw-semibold);
    line-height: var(--sp-250);
    white-space: nowrap;
    vertical-align: middle;
  }

  .name { min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; }

  .mark {
    flex: none;
    inline-size: var(--layout-level-mark);
    block-size: var(--layout-level-mark);
    border: var(--bw-thick) solid currentColor;
    border-radius: var(--layout-level-markcorner);
  }
  .mark[data-mark='whole'] { background: currentColor; }
  /* Half filled from the bottom: two stops at the same place draw an edge, not a fade. */
  .mark[data-mark='half'] { background: linear-gradient(to top, currentColor 50%, transparent 50%); }
  .mark[data-mark='ring'] { border-radius: var(--r-full); }

  .hidden-mark,
  .icon { display: inline-flex; flex: none; }

  /* A hidden level is still named, quietly: the dashed edge and the struck eye say it without the
     colour, so it reads in greyscale (rule 3). */
  .level-chip[data-hidden] {
    border-style: dashed;
    border-color: var(--border-strong);
    background: transparent;
    color: var(--text-secondary);
  }

  .level-chip[data-token='slate'] { --chip-bg: var(--label-slate-bg); --chip-fg: var(--label-slate-fg); }
  .level-chip[data-token='blue'] { --chip-bg: var(--label-blue-bg); --chip-fg: var(--label-blue-fg); }
  .level-chip[data-token='teal'] { --chip-bg: var(--label-teal-bg); --chip-fg: var(--label-teal-fg); }
  .level-chip[data-token='green'] { --chip-bg: var(--label-green-bg); --chip-fg: var(--label-green-fg); }
  .level-chip[data-token='lime'] { --chip-bg: var(--label-lime-bg); --chip-fg: var(--label-lime-fg); }
  .level-chip[data-token='amber'] { --chip-bg: var(--label-amber-bg); --chip-fg: var(--label-amber-fg); }
  .level-chip[data-token='orange'] { --chip-bg: var(--label-orange-bg); --chip-fg: var(--label-orange-fg); }
  .level-chip[data-token='red'] { --chip-bg: var(--label-red-bg); --chip-fg: var(--label-red-fg); }
  .level-chip[data-token='magenta'] { --chip-bg: var(--label-magenta-bg); --chip-fg: var(--label-magenta-fg); }
  .level-chip[data-token='violet'] { --chip-bg: var(--label-violet-bg); --chip-fg: var(--label-violet-fg); }
</style>
