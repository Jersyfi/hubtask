<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import Inline from './Inline.svelte';
  import ParentChip from './ParentChip.svelte';
  import Stack from './Stack.svelte';

  const { mode = 'tree' }: { mode?: 'tree' | 'elsewhere' | 'unavailable' | 'trashed' | 'rail' | 'none' } = $props();
</script>

{#if mode === 'tree'}
  <Stack gap="100">
    <Inline gap="100">
      <ParentChip title="Checkout redesign" icon="zap" colorToken="violet" href="#checkout" />
      <ParentChip title="Pay with a saved card" icon="file-text" colorToken="green" href="#card" />
    </Inline>
    <span class="narrow"><ParentChip title="Split payment between two cards and a voucher" icon="file-text" colorToken="green" href="#split" /></span>
  </Stack>
{:else if mode === 'elsewhere'}
  <ParentChip title="Faster checkout everywhere" icon="flag" colorToken="magenta" place="Portfolio › Initiatives 2027" href="#initiative" />
{:else if mode === 'rail'}
  <Stack gap="100">
    <span class="narrow"><ParentChip title="Faster checkout everywhere" icon="flag" colorToken="magenta" place="Portfolio › Initiatives 2027" href="#initiative" /></span>
    <span class="narrow"><ParentChip title="Make checkout faster on every device we ship to" icon="flag" colorToken="magenta" place="Portfolio › Initiatives 2027" href="#initiative" /></span>
  </Stack>
{:else if mode === 'unavailable'}
  <ParentChip title="Not available" variant="not-available" href="#never" />
{:else if mode === 'trashed'}
  <Inline gap="100">
    <ParentChip title="Offline mode" icon="zap" colorToken="violet" href="#offline" isTrashed trashedLabel="in the trash" />
    <ParentChip title="Offline mode" icon="zap" colorToken="violet" href="#offline" isHidden hiddenLabel="its level is hidden here" />
  </Inline>
{:else}
  <ParentChip title="No parent" variant="none" />
{/if}

<style>
  .narrow { display: block; max-inline-size: var(--layout-field-sm); }
</style>
