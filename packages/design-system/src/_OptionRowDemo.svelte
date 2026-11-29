<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import OptionRow from './OptionRow.svelte';

  const { mode = 'on' }: { mode?: 'on' | 'off' | 'lockedOn' | 'lockedOff' | 'notAllowed' } = $props();

  // The Wiki's options of scene #s10f, *Drafts* and *Verification* as two options (decision 251).
  let drafts = $state(true);
  let verification = $state(true);
  let draftsOff = $state(false);
  let verificationOff = $state(false);
</script>

<div class="options">
  {#if mode === 'on'}
    <OptionRow label="Drafts" help="Changed: on here" bind:checked={drafts} />
    <OptionRow label="Verification" help="A page asks to be checked again after a while." bind:checked={verification} />
  {:else if mode === 'off'}
    <OptionRow label="Drafts" bind:checked={draftsOff} />
    <OptionRow label="Verification" help="A page asks to be checked again after a while." bind:checked={verificationOff} />
  {:else if mode === 'lockedOn'}
    <OptionRow label="Drafts" bind:checked={drafts} />
    <OptionRow label="Verification" help="A page asks to be checked again after a while." lockLabel="Locked by the workspace" reason="The workspace keeps every page verified. Ask the workspace owner to change it." checked />
  {:else if mode === 'lockedOff'}
    <OptionRow label="Drafts" lockLabel="Locked by the hub" reason="This hub publishes every page at once. Ask a hub administrator." checked={false} />
    <OptionRow label="Verification" bind:checked={verification} />
  {:else}
    <OptionRow label="Drafts" bind:checked={drafts} />
    <OptionRow label="Verification" lockLabel="Not allowed" reason="Not allowed in this workspace — the administrator decided." isAllowed={false} />
    <OptionRow label="Sharing outside" lockLabel="Not allowed" reason="Not allowed in this workspace — the administrator decided." isAllowed={false} />
  {/if}
</div>

<style>
  .options {
    padding: 0 var(--sp-150);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-surface);
  }
</style>
