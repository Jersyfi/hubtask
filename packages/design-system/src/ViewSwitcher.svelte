<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Which shape the same entries are shown in: a list, a board, and whatever the installation
  // reports next.
  //
  // **Not `Tabs`, and the difference is what the control means.** A tab strip switches between
  // *subjects* and owns the panel it reveals; this switches between *renderings of one subject*
  // and owns nothing — the entries are the same entries, and it is the caller that draws them. A
  // radio group is what that is: choose one of several, arrows move and choose in the same press,
  // which is the ARIA practice for a radio group and what a reader expects of a segmented control.
  //
  // A layout the manifest reports and the client has no surface for is **shown with the reason**
  // rather than left out. Leaving it out would make the switcher disagree with the installation,
  // and a reader who has heard of the timeline would be looking for something that is simply
  // absent; there is no `disabled` boolean in this package for the same reason.
  //
  // Drawn by `SegmentedControl` at the small size, so every segmented choice has one look: each
  // view carries its id in `data-view`.

  import SegmentedControl from './SegmentedControl.svelte';
  import type { IconName } from './icons/index.ts';

  /** One layout on offer. The label is resolved text (ADR-0011), never a code. */
  export interface View {
    readonly id: string;
    readonly label: string;
    readonly icon?: IconName;
    /** Why this layout cannot be chosen here. Present means unavailable. */
    readonly unavailableReason?: string;
  }

  interface Props {
    /** What the choice is about. A group of controls with no name is a row of verbs. */
    label: string;
    views: readonly View[];
    selected?: string;
    onselect?: (id: string) => void;
    /**
     * Marks alone, for a choice of two or three a head has room for only as icons: each label is
     * still the radio's name, and its tooltip.
     */
    isIconOnly?: boolean;
  }

  let { label, views, selected = $bindable(views[0]?.id ?? ''), onselect, isIconOnly = false }: Props = $props();
</script>

<SegmentedControl {label} segments={views} bind:selected {onselect} {isIconOnly} size="sm" idAttribute="view" />
