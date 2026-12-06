<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import { untrack } from 'svelte';

  import Button from './Button.svelte';
  import CreatableSelect from './CreatableSelect.svelte';
  import Stack from './Stack.svelte';

  const { mode = 'resting' }: { mode?: 'resting' | 'refused' | 'form' | 'open' } = $props();

  const groups = [
    { value: 'g-design', label: 'Design' },
    { value: 'g-delivery', label: 'Delivery' },
    { value: 'g-support', label: 'Support desk' },
  ];

  // An option with an empty value is the answer "none": the field shows it as its placeholder.
  const options = $derived(mode === 'open' ? [{ value: '', label: 'Not now' }, ...groups] : groups);

  let value = $state(untrack(() => (mode === 'open' ? '' : 'g-design')));
  let created = $state<string | undefined>();
  let submitted = $state('');

  const createLabel = (name: string) => `Create “${name}”`;
  const refusalOf = (name: string) => (name.length > 20 ? 'A group name has at most twenty characters.' : undefined);

  /** As an application's form whose save is elsewhere: Enter in a text field asks it to submit. */
  function enterSubmits(form: HTMLFormElement): () => void {
    const onKeydown = (event: KeyboardEvent) => {
      if (event.key !== 'Enter' || !(event.target instanceof HTMLInputElement)) return;
      event.preventDefault();
      form.requestSubmit();
    };
    form.addEventListener('keydown', onKeydown);
    return () => form.removeEventListener('keydown', onKeydown);
  }
</script>

{#if mode === 'form'}
  <form class="form" {@attach enterSubmits} onsubmit={(event) => { event.preventDefault(); submitted = created ? `made “${created}”` : value; }}>
    <div class="row">
      <CreatableSelect label="Group" options={groups} bind:value bind:created {createLabel} newLabel="New" />
      <Button tone="primary" type="submit">Save</Button>
    </div>
    <div class="row">
      <CreatableSelect label="Group" options={groups} bind:value bind:created {createLabel} newLabel="New" size="sm" />
      <Button tone="primary" size="sm" type="submit">Save</Button>
    </div>
    <output data-submitted>{submitted}</output>
  </form>
{:else}
  <Stack gap="300" class="form">
    <CreatableSelect
      label="Group"
      {options}
      bind:value
      bind:created
      {createLabel}
      newLabel="New"
      refusalOf={mode === 'refused' ? refusalOf : undefined}
      hint="Choose a group, or type a new name."
    />
    <output data-chosen>{created ? `new: ${created}` : value}</output>
  </Stack>
{/if}

<style>
  :global(.form) { max-width: 40ch; }
  .row { display: flex; align-items: flex-end; gap: var(--sp-100); margin-block-end: var(--sp-200); }
  .row > :global(:first-child) { flex: 1; }
</style>
