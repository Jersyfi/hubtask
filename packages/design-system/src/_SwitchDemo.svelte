<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import InContext from './_InContext.svelte';
  import Button from './Button.svelte';
  import Toast from './Toast.svelte';
  import Switch from './Switch.svelte';
  import Stack from './Stack.svelte';
  import Checkbox from './Checkbox.svelte';
  import Select from './Select.svelte';

  const { mode = 'resting' }: { mode?: 'resting' | 'unavailable' | 'row' | 'table' | 'busy' | 'saving' | 'states' } = $props();

  let celebrations = $state(true);
  let digest = $state(false);

  // The save a caller would send, stood in for by a pause: busy while it runs, then confirmed.
  let isSaving = $state(false);
  let isSaved = $state(false);
  function save() {
    isSaving = true;
    isSaved = false;
    setTimeout(() => {
      isSaving = false;
      isSaved = true;
    }, 900);
  }
  function undo() {
    digest = !digest;
    isSaved = false;
  }
</script>

{#if mode === 'states'}
  <!-- Every state at once, and beside the box and the field it sits with in a form. -->
  <Stack gap="250">
    <Switch label="Off" />
    <Switch label="On" checked />
    <Switch label="Off, unavailable" disabledReason="Your workspace decides this." />
    <Switch label="On, unavailable" checked disabledReason="Your workspace decides this." />
    <Switch label="Busy" isBusy busyLabel="Saving" />
    <Switch label="On, busy" checked isBusy busyLabel="Saving" />
    <Switch label="At the end of its row" isControlAtEnd hint="Takes effect at once." />
    <div class="beside">
      <Switch label="A switch" checked />
      <Checkbox label="A box" checked />
      <Select label="A field" options={[{ value: 'one', label: 'One' }, { value: 'two', label: 'Two' }]} value="one" />
    </div>
  </Stack>
{:else if mode === 'row' || mode === 'table'}
  <InContext context={mode} reason="Your workspace switches this on for everybody.">
    {#snippet subject({ reason, onclick })}
      <Switch label="Celebrate a completed task" disabledReason={reason} {onclick} />
    {/snippet}
  </InContext>
{:else if mode === 'busy'}
  <InContext context="row" reason="" driverLabel="Switch busy">
    {#snippet subject({ onclick, isOn })}
      <Switch label="Celebrate a completed task" isBusy={isOn} busyLabel="Saving" {onclick} />
    {/snippet}
  </InContext>
{:else if mode === 'saving'}
  <Stack gap="250">
    <Switch
      label="Send a daily digest"
      bind:checked={digest}
      isBusy={isSaving}
      busyLabel="Saving"
      onchange={save}
    />
    {#if isSaved}
      <Toast tone="success" dismissLabel="Dismiss" onDismiss={() => (isSaved = false)}>
        Saved.
        {#snippet action()}<Button tone="subtle" size="sm" onclick={undo}>Undo</Button>{/snippet}
      </Toast>
    {/if}
  </Stack>
{:else}
<Stack gap="250">
  {#if mode === 'unavailable'}
    <Switch
      label="Celebrate a completed task"
      disabledReason="This workspace has switched celebrations off for everybody."
    />
  {:else}
    <Switch bind:checked={celebrations} label="Celebrate a completed task" hint="Takes effect at once." />
    <Switch bind:checked={digest} label="Send a daily digest instead of single messages" />
  {/if}
</Stack>
{/if}

<style>
  .beside { display: flex; flex-wrap: wrap; align-items: end; gap: var(--sp-300); }
</style>
