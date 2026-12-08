<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A few words about the control under the pointer.
  //
  // **It is a description, not a name.** `aria-describedby`, set on the control itself rather than
  // on the wrapper - a description announced for a wrapper is a description nobody hears. An
  // icon-only control still needs its own name through `VisuallyHidden`; a tooltip that was the
  // name would vanish for anyone who never hovers.
  //
  // **The bubble is the reason's.** `_Reason.svelte` draws it and decides when it shows and what
  // closes it, and the same part says why an unavailable control cannot be used - so a tooltip and
  // a reason cannot disagree about hover, focus, tap, the grace or `Escape`. Here it guards
  // nothing: the control it describes works.
  //
  // **It is not in the layer register.** `layers.ts` says why: a tooltip paints above a dialog and
  // is dismissed by the pointer, the blur or the `Escape` that concerns it, so putting it in the
  // register would let it swallow the `Escape` meant for the dialog underneath.

  import type { Snippet } from 'svelte';

  import Reason from './_Reason.svelte';
  import { rectAnchor, type Placement } from './anchor.ts';
  import { takesFocus } from './reason.ts';

  interface Props {
    /** The description. Resolved text (ADR-0011), and short: this is not a place for a paragraph. */
    text: string;
    /**
     * The control's keys as drawn (tier E: a tooltip carries a shortcut). The caller also writes
     * them as the control's `aria-keyshortcuts`; here they are decoration.
     */
    keys?: readonly string[];
    /** A few words on what the control does, under its name: a board's tool (W-12). */
    detail?: string;
    /** Where it sits. Logical, so it follows the writing direction (ADR-0039). */
    placement?: Placement;
    /** The control being described, inside the tooltip. */
    children?: Snippet;
    /**
     * The control being described, where it is not inside the tooltip: a mark in an SVG drawing,
     * which no HTML element can wrap. The bubble is drawn from its box on the screen. Without a
     * `tabindex` it is a pointer mark: its bubble shows on hover, and a press does not focus it.
     */
    control?: SVGElement | null;
  }

  const { text, keys, detail, placement = { side: 'block-start', align: 'start' }, children, control: given }: Props = $props();

  // Svelte's own id, not a random one: unique per instance and the same on every render, so a
  // prerendered page is identical between builds and a hydrated one matches its markup.
  const instanceId = $props.id();
  const id = `tooltip-${instanceId}`;

  let wrapper = $state<HTMLElement | null>(null);
  const control = $derived(given !== undefined ? given : ((wrapper?.firstElementChild as HTMLElement | null | undefined) ?? null));

  /**
   * What the bubble is drawn from for a control that is no HTML element: a phantom over its box,
   * measured as the pointer or the focus arrives, since an anchor must be an HTML element.
   */
  let phantom = $state<HTMLElement | null>(null);
  $effect(() => {
    const node = control;
    const host = wrapper;
    if (!node || !host || node instanceof HTMLElement) return;
    const made = rectAnchor(host);
    const place = () => made.place(node.getBoundingClientRect());
    place();
    phantom = made.element;
    const isFocusable = takesFocus(node);
    node.addEventListener('pointerenter', place);
    if (isFocusable) node.addEventListener('focus', place, { capture: true });
    return () => {
      node.removeEventListener('pointerenter', place);
      if (isFocusable) node.removeEventListener('focus', place, { capture: true });
      made.release();
      phantom = null;
    };
  });

  /**
   * The described control is the first element inside the wrapper, and the attribute is set on it
   * rather than rendered here: the control is the caller's markup, and there is no way to hand it
   * a prop from out here. Set for as long as the tooltip exists, not only while it shows.
   */
  $effect(() => {
    const node = control;
    if (!node) return;
    node.setAttribute('aria-describedby', id);
    return () => node.removeAttribute('aria-describedby');
  });
</script>

<span class="wrapper" bind:this={wrapper}>
  {@render children?.()}
  <Reason {id} {text} {keys} {detail} {control} anchor={phantom} {placement} isGuarding={false} />
</span>

<style>
  .wrapper { display: inline-flex; }
</style>
