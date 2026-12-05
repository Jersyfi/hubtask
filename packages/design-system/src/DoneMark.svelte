<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Whether a step is done, read and never pressed: the first steps of a workspace, a setup's
  // checklist. Not a control, so it must not look like one: round where a box is square, a dashed
  // ring while it waits where a radio's is solid, and done a status - the success tint with its
  // tick (rule 3) - where a ticked box is the accent. The step's words beside it say what it is.

  import Icon from './Icon.svelte';

  interface Props {
    isDone?: boolean;
    /** Said to a reader where the words beside it do not say whether it is done; else not announced. */
    label?: string;
    /** `md` as tall as a Checkbox's box, `sm` as a small one. */
    size?: 'sm' | 'md';
  }

  const { isDone = false, label, size = 'md' }: Props = $props();
</script>

<span
  class="done-mark"
  data-size={size}
  data-done={isDone ? '' : undefined}
  role={label ? 'img' : undefined}
  aria-label={label}
  aria-hidden={label ? undefined : 'true'}
>{#if isDone}<Icon name="check" size="sm" />{/if}</span>

<style>
  .done-mark {
    box-sizing: border-box;
    display: inline-grid;
    flex: none;
    place-items: center;
    inline-size: var(--layout-switch-height);
    block-size: var(--layout-switch-height);
    border: var(--bw-thick) dashed var(--border-default);
    border-radius: var(--r-full);
  }

  .done-mark[data-size='sm'] { inline-size: var(--sp-200); block-size: var(--sp-200); }
  .done-mark[data-size='sm'] :global(.icon) { inline-size: var(--fs-075); block-size: var(--fs-075); }

  .done-mark[data-done] {
    border-style: solid;
    border-color: var(--status-success-border);
    background: var(--status-success-surface);
    color: var(--status-success-text);
  }
</style>
