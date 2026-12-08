<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import { labelTokens } from '../dist/tokens.ts';
  import Icon from './Icon.svelte';
  import Swatch from './Swatch.svelte';

  const { mode = 'pickers' }: { mode?: 'pickers' | 'colours' } = $props();

  let colour = $state('teal');
  let symbol = $state('');
  const symbols = ['rocket', 'house', 'book-open', 'briefcase'] as const;
</script>

<div class="pickers">
  <fieldset class="picker">
    <legend>Colour</legend>
    <div class="options">
      <Swatch name="swatch-colour" value="" bind:group={colour} label="No colour" isNone><Icon name="ban" size="sm" /></Swatch>
      {#each labelTokens as token (token)}
        <Swatch name="swatch-colour" value={token} bind:group={colour} label={token} {token} />
      {/each}
    </div>
  </fieldset>
  {#if mode === 'pickers'}
  <fieldset class="picker">
    <legend>Symbol</legend>
    <div class="options">
      <Swatch name="swatch-symbol" value="" bind:group={symbol} label="No symbol" shape="square" isNone><Icon name="ban" size="sm" /></Swatch>
      {#each symbols as each (each)}
        <Swatch name="swatch-symbol" value={each} bind:group={symbol} label={each} shape="square"><Icon name={each} size="sm" /></Swatch>
      {/each}
    </div>
  </fieldset>
  {/if}
</div>

<style>
  .pickers { display: grid; gap: var(--sp-200); }
  .picker { margin: 0; padding: 0; border: 0; }
  .picker legend { padding: 0; color: var(--text-secondary); font-size: var(--fs-090); font-weight: var(--fw-medium); }
  /* Further apart than a focus ring reaches, so no ring touches a neighbour. */
  .options { display: flex; flex-wrap: wrap; gap: var(--sp-100); margin-block-start: var(--sp-050); }
</style>
