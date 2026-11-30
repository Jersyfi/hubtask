<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The twenty outlines as pictures, in their two groups (the concept's §5.4, scene dock; L-8): the
  // dock's shape tool and a shape's bar choose from it. Each button is named by its outline; the
  // picture is the path the board draws, at a small size.
  import { OUTLINE_GROUPS, outlineName, shapePath, type Shape } from '@hubtask/whiteboard';

  import { t } from '../../i18n/i18n.svelte.ts';

  interface Props {
    value: Shape;
    onpick: (shape: Shape) => void;
    /** The heading's words, with the tool's key where the dock opens it. */
    heading: string;
    keys?: readonly string[];
  }

  const { value, onpick, heading, keys = [] }: Props = $props();
  const GROUPS = ['basic', 'flowchart'] as const;
  /** The picture's box, in the picture's own units. */
  const PICTURE = { x: 1, y: 1, width: 22, height: 16 };
</script>

<div class="outlines" data-board-outlines>
  <p class="outlines-head">{heading}{#each keys as key (key)}<kbd>{key}</kbd>{/each}</p>
  {#each GROUPS as group (group)}
    <p class="outlines-group" id={`board-outlines-${group}`}>{t(`app.whiteboards.outline_group_${group}`, { count: String(OUTLINE_GROUPS[group].length) })}</p>
    <div class="outlines-grid" role="group" aria-labelledby={`board-outlines-${group}`}>
      {#each OUTLINE_GROUPS[group] as shape (shape)}
        {@const name = t(`app.whiteboards.outline_${outlineName(shape, group)}`)}
        <button type="button" class="outline" aria-pressed={shape === value} aria-label={name} title={name} data-outline={shape} onclick={() => onpick(shape)}>
          <svg viewBox="0 0 24 18" aria-hidden="true"><path d={shapePath(shape, PICTURE)} /></svg>
        </button>
      {/each}
    </div>
  {/each}
  <p class="outlines-last"><span>{t(`app.whiteboards.outline_${outlineName(value, 'basic')}`)}</span> · {t('app.whiteboards.outline_last')}</p>
</div>

<style>
  .outlines { display: flex; flex-direction: column; gap: var(--sp-100); }
  .outlines-head { display: flex; align-items: center; gap: var(--sp-100); font-weight: var(--fw-semibold); }
  .outlines-head kbd { font-family: var(--font-mono); font-size: var(--fs-075); color: var(--text-secondary); }
  .outlines-group { font-size: var(--fs-075); color: var(--text-secondary); }
  .outlines-grid { display: grid; grid-template-columns: repeat(8, calc(var(--sp-400) + var(--sp-050))); gap: var(--sp-050); }
  .outline {
    inline-size: calc(var(--sp-400) + var(--sp-050)); block-size: calc(var(--sp-400) + var(--sp-050));
    display: grid; place-items: center; border: var(--bw-hairline) solid transparent; border-radius: var(--r-md);
    background: transparent; color: var(--text-primary); cursor: pointer;
  }
  .outline:hover { background: var(--bg-surface-sunken); }
  .outline[aria-pressed='true'] { background: var(--accent-primary-subtle); border-color: var(--accent-primary); color: var(--text-brand); }
  .outline:focus-visible { outline: var(--bw-ring) solid var(--accent-primary); outline-offset: var(--bw-ring); }
  .outline svg { inline-size: var(--sp-300); overflow: visible; }
  .outline path { fill: none; stroke: currentColor; stroke-width: var(--layout-line-thin); stroke-linejoin: round; }
  .outlines-last { border-block-start: var(--bw-hairline) solid var(--border-subtle); padding-block-start: var(--sp-100); font-size: var(--fs-075); color: var(--text-secondary); }
  .outlines-last span { color: var(--text-primary); font-weight: var(--fw-semibold); }
</style>
