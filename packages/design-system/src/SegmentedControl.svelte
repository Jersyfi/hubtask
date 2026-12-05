<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One of two to five, every answer in sight: a recessed track with the chosen segment raised out
  // of it. A radio group - arrows move and choose in the same press (ARIA practice for a radio
  // group); more than five answers are a `Select`.
  //
  // The raised look is one indicator that slides from the segment left to the one chosen, on
  // `transform` (rule 6); its size is set, never animated. Under reduced motion it jumps. Until it
  // has been measured, the chosen segment draws the raised look itself, so nothing is ever unmarked.
  //
  // **The arrows reach an unavailable segment.** Focus lands on it - `aria-disabled`, its reason a
  // bubble - and the chosen segment stays chosen: skipping it would leave a keyboard reader no way
  // to learn why it is off (design-system.md §4).

  import { untrack } from 'svelte';

  import Reason from './_Reason.svelte';
  import Icon from './Icon.svelte';
  import type { ControlSize } from './control.ts';
  import { rovingIndex } from './focus.ts';
  import type { IconName } from './icons/index.ts';

  /** One answer. The label is resolved text (ADR-0011), never a code. */
  export interface Segment {
    readonly id: string;
    readonly label: string;
    readonly icon?: IconName;
    /** Why this answer cannot be chosen here. Present means unavailable. */
    readonly unavailableReason?: string;
  }

  interface Props {
    /** What the choice is about. A group of controls with no name is a row of verbs. */
    label: string;
    segments: readonly Segment[];
    selected?: string;
    /**
     * A choice made, and how: by the pointer, or by the keyboard - the arrows, or Space and Enter
     * on a segment. A caller that moves focus on a choice does so only on a pointer's, or the
     * arrows would leave the group they walk (APG radio group).
     */
    onselect?: (id: string, source: 'pointer' | 'keyboard') => void;
    /** The control height of the scale: `md` beside a form's fields, `sm` in a head or a toolbar. */
    size?: ControlSize;
    /** Marks alone, where a head has room only for icons: each label is still the radio's name and its tooltip. */
    isIconOnly?: boolean;
    /** The `data-` attribute each segment carries its id in, for a caller that names its segments otherwise. */
    idAttribute?: string;
    /** Whether the track fills its row, the segments sharing it equally - a choice at the top of a dialog. */
    isJustified?: boolean;
  }

  let {
    label,
    segments,
    selected = $bindable(segments[0]?.id ?? ''),
    onselect,
    size = 'md',
    isIconOnly = false,
    idAttribute = 'segment',
    isJustified = false,
  }: Props = $props();

  let group = $state<HTMLElement | null>(null);
  const segmentElements: (HTMLButtonElement | null)[] = $state([]);

  // Svelte's own id: unique per instance, so two controls on a page do not share their reasons' ids.
  const instanceId = $props.id();
  const reasonId = (id: string) => `segments-${instanceId}-reason-${id}`;

  const chosen = $derived(Math.max(0, segments.findIndex((segment) => segment.id === selected)));
  /** Where focus is; the chosen segment unless the arrows went onto an unavailable one. */
  let focused = $state<number | null>(null);
  const stop = $derived(focused ?? chosen);

  /** Where the indicator stands, measured off the chosen segment; `undefined` until measured. */
  let place = $state<{ x: string; y: string; w: string; h: string } | undefined>(undefined);
  /** Whether it has stood once: its first placing is not a slide from the start of the track. */
  let isPlaced = $state(false);

  function measure(): void {
    const track = group;
    const node = segmentElements[chosen];
    if (!track || !node || node.offsetWidth === 0) {
      place = undefined;
      return;
    }
    const isRtl = getComputedStyle(track).direction === 'rtl';
    // From the inline start of the track's padding box, where the indicator is anchored.
    const x = isRtl ? -(track.clientWidth - node.offsetLeft - node.offsetWidth) : node.offsetLeft;
    const next = { x: `${x}px`, y: `${node.offsetTop}px`, w: `${node.offsetWidth}px`, h: `${node.offsetHeight}px` };
    if (place && next.x === place.x && next.y === place.y && next.w === place.w && next.h === place.h) return;
    place = next;
    // Placed a frame after its first measure, by whichever measured it first - a control mounted
    // hidden is measured by the observer once shown - so the next change slides.
    if (!isPlaced) requestAnimationFrame(() => (isPlaced = true));
  }

  $effect(() => {
    void chosen;
    void segments.length;
    untrack(measure);
  });

  $effect(() => {
    const track = group;
    if (!track || typeof ResizeObserver === 'undefined') return;
    const observer = new ResizeObserver(() => untrack(measure));
    observer.observe(track);
    return () => observer.disconnect();
  });

  function choose(segment: Segment, source: 'pointer' | 'keyboard') {
    if (segment.unavailableReason !== undefined) return;
    selected = segment.id;
    onselect?.(segment.id, source);
  }

  function onKeydown(event: KeyboardEvent) {
    const dir = group !== null && getComputedStyle(group).direction === 'rtl' ? 'rtl' : 'ltr';
    const moved = rovingIndex(event.key, stop, segments.length, { orientation: 'horizontal', dir });
    if (moved === null) return;
    event.preventDefault();
    const segment = segments[moved];
    if (!segment) return;
    focused = moved;
    choose(segment, 'keyboard');
    segmentElements[moved]?.focus();
  }

  /** Leaving the group forgets an unavailable segment: `Tab` back in lands on the chosen one. */
  function onFocusout(event: FocusEvent) {
    if (group && event.relatedTarget instanceof Node && group.contains(event.relatedTarget)) return;
    focused = null;
  }
</script>

<!-- `tabindex="-1"` on the group: it holds the keydown handler, and the radios carry the roving 0.
     A group that was itself tabbable would put one press between the reader and the choice. -->
<div
  class="track"
  data-size={size}
  data-icon-only={isIconOnly ? '' : undefined}
  data-justified={isJustified ? '' : undefined}
  data-measured={place ? '' : undefined}
  role="radiogroup"
  aria-label={label}
  tabindex="-1"
  bind:this={group}
  onkeydown={onKeydown}
  onfocusout={onFocusout}
>
  {#if place}
    <span
      class="indicator"
      aria-hidden="true"
      data-placed={isPlaced ? '' : undefined}
      style:--seg-x={place.x}
      style:--seg-y={place.y}
      style:--seg-w={place.w}
      style:--seg-h={place.h}
    ></span>
  {/if}
  {#each segments as segment, position (segment.id)}
    {@const isChosen = segment.id === selected}
    {@const isOff = segment.unavailableReason !== undefined}
    <button
      type="button"
      class="segment"
      role="radio"
      {...{ [`data-${idAttribute}`]: segment.id }}
      aria-checked={isChosen}
      aria-disabled={isOff ? 'true' : undefined}
      aria-describedby={isOff ? reasonId(segment.id) : undefined}
      title={isIconOnly ? segment.label : undefined}
      tabindex={position === stop ? 0 : -1}
      bind:this={segmentElements[position]}
      onclick={(event) => {
        focused = position;
        // A click with no detail is Space or Enter on the focused segment.
        choose(segment, event.detail === 0 ? 'keyboard' : 'pointer');
      }}
    >
      {#if segment.icon}<Icon name={segment.icon} size="sm" />{/if}
      <span class:named={isIconOnly}>{segment.label}</span>
    </button>
  {/each}
</div>
<!-- Outside the radio group, whose children are radios; out of the flow wherever they are. -->
{#each segments as segment, position (segment.id)}
  {#if segment.unavailableReason !== undefined}
    <Reason id={reasonId(segment.id)} text={segment.unavailableReason} control={segmentElements[position] ?? null} />
  {/if}
{/each}

<style>
  .track {
    --track-inset: var(--sp-025);
    position: relative;
    display: inline-flex;
    flex-wrap: wrap;
    align-items: stretch;
    gap: var(--sp-025);
    box-sizing: border-box;
    /* A recessed track (rule 1) as tall as the scale's control of its size, so it lines up with
       the fields and buttons beside it. */
    padding: var(--track-inset);
    border-radius: var(--r-md);
    background: var(--bg-recess);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--border-subtle);
  }

  .track[data-justified] { display: flex; }
  .track[data-justified] .segment { flex: 1 1 0; min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; }

  .track[data-size='md'] { min-block-size: var(--density-control-md-min); }
  .track[data-size='sm'] { min-block-size: var(--density-control-sm-min); }

  /* The raised look, one piece that slides. Size set, position animated (rule 6). */
  .indicator {
    position: absolute;
    inset-block-start: 0;
    inset-inline-start: 0;
    inline-size: var(--seg-w);
    block-size: var(--seg-h);
    box-sizing: border-box;
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-sm);
    background: var(--bg-surface);
    box-shadow: var(--shadow-raised);
    transform: translate(var(--seg-x), var(--seg-y));
    pointer-events: none;
  }

  .indicator[data-placed] { transition: transform var(--motion-state-duration) var(--motion-state-easing); }

  .segment {
    position: relative;
    display: inline-flex;
    flex: 1 0 auto;
    align-items: center;
    /* A thumb's target below widens the segment past its content; the content stays in its middle. */
    justify-content: center;
    gap: var(--sp-050);
    box-sizing: border-box;
    padding-inline: var(--sp-150);
    border: var(--bw-hairline) solid transparent;
    border-radius: var(--r-sm);
    background: transparent;
    color: var(--text-secondary);
    font: inherit;
    font-size: var(--fs-100);
    font-weight: var(--fw-medium);
    /* A segment's name and count stay on one line: a strip of many scrolls sideways. */
    white-space: nowrap;
    cursor: pointer;
  }

  .track[data-size='sm'] .segment { padding-inline: var(--sp-100); font-size: var(--fs-075); }

  .segment:hover:not([aria-checked='true'], [aria-disabled='true']) { background: var(--bg-surface-hover); color: var(--text-primary); }

  /* Rule 3: the chosen segment is not told apart by a tint. It carries the surface *and* the
     border, so the choice reads in greyscale - drawn by the indicator once it is measured. */
  .segment[aria-checked='true'] { color: var(--text-primary); font-weight: var(--fw-semibold); }

  .track:not([data-measured]) .segment[aria-checked='true'] {
    border-color: var(--border-subtle);
    background: var(--bg-surface);
    box-shadow: var(--shadow-raised);
  }

  /* Rule 5, as a field's: the segment's own border takes the focus colour and doubles inward. The
     transparent outline draws nothing - until forced colours paint it, where border and shadow
     no longer tell focus apart. */
  .segment:focus-visible {
    outline: var(--bw-ring) solid transparent;
    outline-offset: calc(-1 * var(--bw-ring));
    border-color: var(--focus-ring);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring);
  }

  /* Icon-only: square segments, as tall as the track inside its inset. */
  .track[data-icon-only] { flex-wrap: nowrap; }
  .track[data-icon-only] .segment {
    flex: none;
    inline-size: calc(var(--density-control-md-min) - 2 * var(--track-inset));
    padding: 0;
  }
  .track[data-icon-only][data-size='sm'] .segment { inline-size: calc(var(--density-control-sm-min) - 2 * var(--track-inset)); }

  /* Icon-only: the label is read and not drawn - the name of the radio, never `display: none`. */
  .named { position: absolute; inline-size: var(--sp-025); block-size: var(--sp-025); overflow: hidden; clip-path: inset(50%); white-space: nowrap; }

  /* A thumb's target (§7): where the pointer is coarse or the window a phone's, each segment is at
     least layout.target in both directions. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (pointer: coarse), (width < 600px) {
    .segment,
    .track[data-icon-only] .segment { min-block-size: var(--layout-target); min-inline-size: var(--layout-target); }
  }

  .segment[aria-disabled='true'] { color: var(--text-subtle); cursor: not-allowed; }

  @media (prefers-reduced-motion: reduce) {
    .indicator[data-placed] { transition-duration: var(--dur-instant); }
  }

  :global([data-motion='reduced']) .indicator[data-placed] { transition-duration: var(--dur-instant); }
</style>
