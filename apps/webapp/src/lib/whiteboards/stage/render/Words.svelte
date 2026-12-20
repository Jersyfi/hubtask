<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An object's words as laid out (specification-client.md §4.3): one text per line at its
  // baseline, one span per run at its measured place, so the lines are the layout's whatever the
  // browser would break. Far out each line is a bar (§4.7). A link is a link where the board can
  // follow one - a reader with a click, a writer with Ctrl/⌘ and a click - and names its address;
  // a chip is its name on a sunken pill.
  import { CHIP_INSET, CHIP_ROUND, type TextLayout } from '@hubtask/whiteboard';

  interface Props {
    layout: TextLayout;
    /** Where the box starts on the board (its x and y), which the layout's places count from. */
    originX: number;
    originY: number;
    detail: 'words' | 'bars' | 'none';
    /** The words' colour where the object has one of its own (a text's). */
    ink?: string | undefined;
    /** Links can be followed: not in a picture of the board. */
    isLive?: boolean;
    /** A writer's click chooses the object: only Ctrl/⌘ and a click follow the link (§4.3). */
    needsModifier?: boolean;
  }

  const { layout, originX: left, originY: top, detail, ink, isLive = false, needsModifier = false }: Props = $props();
  const follow = (event: MouseEvent) => { if (needsModifier && !event.ctrlKey && !event.metaKey) event.preventDefault(); };
  const size = $derived(layout.size);
</script>

{#if detail === 'bars'}
  {#each layout.lines as line, i (i)}
    {#if line.width > 0}<rect class="bar" x={left + line.x} y={top + line.baseline - 0.75 * size} width={line.width} height={0.5 * size} style:fill={ink} />{/if}
  {/each}
{:else if detail === 'words'}
  {#each layout.lines as line, i (i)}
    {#if line.marker !== undefined && line.markerX !== undefined}
      <text class="words laid marker" x={left + line.markerX} y={top + line.baseline} style:font-size={`${size}px`} style:fill={ink}>{line.marker}</text>
    {/if}
    {#each line.runs as run, k (k)}
      {#if run.run.chip}
        <rect class="chip" x={left + run.x} y={top + line.baseline - 0.95 * size} width={run.width} height={1.25 * size} rx={CHIP_ROUND * size} />
      {/if}
    {/each}
    <text class="words laid" y={top + line.baseline} style:font-size={`${size}px`} style:fill={ink}>
      {#each line.runs as run, k (k)}
        {#if run.run.href && isLive}
          <a href={run.run.href} target="_blank" rel="noopener noreferrer" tabindex="-1" onclick={follow}><title>{run.run.href}</title><tspan x={left + run.x} class="link" class:bold={run.run.bold} class:italic={run.run.italic} class:strike={run.run.strike}>{run.text}</tspan></a>
        {:else}
          <tspan
            x={left + run.x + (run.run.chip ? CHIP_INSET * size : 0)}
            class:bold={run.run.bold}
            class:italic={run.run.italic}
            class:strike={run.run.strike}
            class:link={!!run.run.href}
            class:chip-name={!!run.run.chip}
          >{run.text}</tspan>
        {/if}
      {/each}
    </text>
  {/each}
{/if}
