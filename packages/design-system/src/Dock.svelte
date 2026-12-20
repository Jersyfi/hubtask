<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts" module>
  import type { LabelToken } from '../dist/tokens.ts';
  import type { IconName } from './icons/index.ts';

  export interface DockTool {
    readonly id: string;
    /** The tool's name, without its key: the key is the tooltip's and `aria-keyshortcuts`'. */
    readonly label: string;
    readonly icon: IconName;
    /** The key as drawn under the glyph and in the tooltip: one letter. */
    readonly key?: string;
    /** What the tool does, in a few words, under its name in the tooltip. */
    readonly detail?: string;
    readonly isPressed?: boolean;
    /** Held by a double click: it stays after one use, and a dot says so. */
    readonly isHeld?: boolean;
    /** It opens more of its kind or its options above the dock: a small corner mark says so. */
    readonly hasFan?: boolean;
    /** Its fan or options are drawn above it now: its tooltip gives way to them. */
    readonly isFanOpen?: boolean;
    /** The colour it draws in, as a dot at the button's top corner: see-through as a marker draws. */
    readonly tone?: { readonly colour: LabelToken | 'ink'; readonly isSeeThrough?: boolean };
  }

  export interface DockGroup {
    readonly id: string;
    readonly label: string;
    readonly tools: readonly DockTool[];
  }

  /** How a tool was picked: a click, a double click that holds it, or a key press on it. */
  export type DockPick = 'once' | 'hold' | 'keyboard';
</script>

<script lang="ts">
  // A canvas's tools at its foot (a board's dock, W-2): one raised strip in groups split by seams,
  // each tool a glyph with its key under it in a few pixels of its own, never touching the glyph.
  //
  // **One stop in the tab order.** `Toolbar` owns the roving `tabindex` and the arrows, so a reader
  // reaches the canvas past fifteen tools in one press of Tab.
  //
  // **The key is not in the name.** A name that ends in "(N)" is read as part of the tool's name;
  // the key is `aria-keyshortcuts` for a screen reader and the tooltip's `Kbd` for the eye.
  //
  // Below `medium` a phone's dock is a row of thumb targets without keys: a phone has no keyboard
  // to press them on.

  import type { Snippet } from 'svelte';

  import BarSeam from './BarSeam.svelte';
  import FloatingBar from './FloatingBar.svelte';
  import Icon from './Icon.svelte';
  import Toolbar from './Toolbar.svelte';
  import Tooltip from './Tooltip.svelte';
  import { dismissBubble } from './reason.ts';

  interface Props {
    /** What the tools are called: the toolbar's name. */
    label: string;
    groups: readonly DockGroup[];
    onpick: (id: string, how: DockPick) => void;
    /** After the last group, past a seam: what the tools leave out (*Insert*). Absent, no seam is drawn. */
    end?: Snippet;
    /** The dock's element, for whoever measures or focuses it. */
    element?: HTMLElement | null;
  }

  let { label, groups, onpick, end, element = $bindable(null) }: Props = $props();

  // A tool's fan opens above it, where its tooltip stands: the fan takes the place (scene dock).
  const isFanOpen = $derived(groups.some((group) => group.tools.some((tool) => tool.isFanOpen)));
  $effect(() => { if (isFanOpen) queueMicrotask(dismissBubble); });

  function pick(event: MouseEvent, id: string) {
    // A click the keyboard made has no pointer detail; a second click of a double click holds.
    onpick(id, event.detail === 0 ? 'keyboard' : event.detail === 2 ? 'hold' : 'once');
  }
</script>

<FloatingBar class="dock" bind:element data-dock>
  <Toolbar {label}>
    {#each groups as group, g (group.id)}
      {#if g > 0}<BarSeam />{/if}
      <div class="group" role="group" aria-label={group.label} data-dock-group={group.id}>
        {#each group.tools as tool (tool.id)}
          <Tooltip text={tool.label} keys={tool.key ? [tool.key] : undefined} detail={tool.detail} placement={{ side: 'block-start', align: 'center' }}>
            <button
              type="button"
              class="tool"
              aria-label={tool.label}
              aria-pressed={tool.isPressed ? 'true' : 'false'}
              aria-keyshortcuts={tool.key}
              data-tool={tool.id}
              onclick={(event) => pick(event, tool.id)}
            >
              <Icon name={tool.icon} />
              {#if tool.key}<kbd class="key" aria-hidden="true">{tool.key}</kbd>{/if}
              {#if tool.isHeld}<span class="held" aria-hidden="true"></span>{/if}
              {#if tool.hasFan}<span class="fan" aria-hidden="true"></span>{/if}
              {#if tool.tone}<span class="tone" data-tone={tool.tone.colour} data-see-through={tool.tone.isSeeThrough ? '' : undefined} aria-hidden="true"></span>{/if}
            </button>
          </Tooltip>
        {/each}
      </div>
    {/each}
    {#if end}
      <BarSeam />
      {@render end()}
    {/if}
  </Toolbar>
</FloatingBar>

<style>
  /* Narrower than its tools, the dock scrolls inside its bar, so the bar's shadow is never cut: the
     scroll box reaches the bar's edge, where a tool's focus ring still fits. */
  :global(.floating-bar[data-dock]) { max-inline-size: 100%; }
  :global(.floating-bar[data-dock] > .toolbar) {
    flex-wrap: nowrap;
    gap: var(--sp-025);
    min-inline-size: 0;
    overflow-x: auto;
    padding: var(--sp-050);
    margin: calc(-1 * var(--sp-050));
  }
  .group { display: flex; gap: var(--sp-025); }
  :global(.floating-bar[data-dock] .bar-seam) { margin-inline: var(--sp-025); }

  /* A tool is a control of the dock's own size (40 px high), its glyph over its key. */
  .tool {
    position: relative;
    display: inline-flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--sp-025);
    box-sizing: border-box;
    inline-size: calc(var(--sp-400) + var(--sp-050));
    block-size: var(--density-control-md-min);
    padding: 0;
    border: var(--bw-hairline) solid transparent;
    border-radius: var(--r-md);
    background: transparent;
    color: var(--text-secondary);
    font: inherit;
    cursor: pointer;
  }
  .tool:hover { background: var(--bg-surface-hover); color: var(--text-primary); }
  /* The pressed look is IconButton's: tint and edge, never a filled square. */
  .tool[aria-pressed='true'] { border-color: var(--accent-primary); background: var(--accent-primary-subtle); color: var(--text-brand); }
  .tool:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }

  .key {
    font-family: var(--font-mono);
    font-size: var(--fs-065);
    font-weight: var(--fw-medium);
    line-height: 1;
    color: var(--text-subtle);
  }
  .tool[aria-pressed='true'] .key { color: var(--text-brand); }

  .held {
    position: absolute;
    inset-block-start: var(--sp-050);
    inset-inline-end: var(--sp-050);
    inline-size: var(--sp-050);
    block-size: var(--sp-050);
    border-radius: var(--r-full);
    background: var(--accent-primary);
  }
  .fan {
    position: absolute;
    inset-block-end: var(--sp-025);
    inset-inline-end: var(--sp-025);
    border-inline-start: var(--sp-050) solid transparent;
    border-block-end: var(--sp-050) solid currentColor;
    opacity: 0.6;
  }

  .tone {
    position: absolute;
    inset-block-start: var(--sp-050);
    inset-inline-end: var(--sp-050);
    inline-size: var(--sp-100);
    block-size: var(--sp-100);
    border-radius: var(--r-full);
    box-shadow: 0 0 0 var(--bw-hairline) var(--border-default);
  }
  .tone[data-see-through] { opacity: var(--opacity-marker); }
  /* The ink and the ten, written out: a custom property name cannot be built from a value. */
  .tone[data-tone='ink'] { background: var(--text-primary); }
  .tone[data-tone='slate'] { background: var(--label-slate-fg); }
  .tone[data-tone='blue'] { background: var(--label-blue-fg); }
  .tone[data-tone='teal'] { background: var(--label-teal-fg); }
  .tone[data-tone='green'] { background: var(--label-green-fg); }
  .tone[data-tone='lime'] { background: var(--label-lime-fg); }
  .tone[data-tone='amber'] { background: var(--label-amber-fg); }
  .tone[data-tone='orange'] { background: var(--label-orange-fg); }
  .tone[data-tone='red'] { background: var(--label-red-fg); }
  .tone[data-tone='magenta'] { background: var(--label-magenta-fg); }
  .tone[data-tone='violet'] { background: var(--label-violet-fg); }
  /* The colour is what the dot says, so forced colours keep it; its words are the tool's detail. */
  @media (forced-colors: active) {
    .tone { forced-color-adjust: none; box-shadow: 0 0 0 var(--bw-hairline) CanvasText; }
  }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .tool { inline-size: var(--layout-target); block-size: var(--layout-target); }
    .key { display: none; }
  }
</style>
