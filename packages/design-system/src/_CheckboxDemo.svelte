<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import InContext from './_InContext.svelte';
  import Checkbox from './Checkbox.svelte';
  import Select from './Select.svelte';
  import Stack from './Stack.svelte';
  import Switch from './Switch.svelte';

  interface Props {
    mode?: 'states' | 'sizes' | 'unavailable' | 'row' | 'table' | 'busy' | 'invalid' | 'more' | 'every' | 'atEnd';
    isLong?: boolean;
  }

  const { mode = 'states', isLong = false }: Props = $props();

  let on = $state(true);
  let off = $state(false);
  let some = $state(false);

  const label = $derived(
    isLong
      ? 'Benachrichtigungen für dieses Arbeitspaket und alle darunter liegenden Aktivitäten'
      : 'Notify me about this work package',
  );
</script>

{#if mode === 'every'}
  <!-- Every state at once, both sizes, and beside the switch and the field it stands with. -->
  <Stack gap="250">
    {#each ['md', 'sm'] as const as density (density)}
      <div class="states">
        <Checkbox {density} label="Off" />
        <Checkbox {density} label="On" checked />
        <Checkbox {density} label="Partly" isIndeterminate />
        <Checkbox {density} label="Off, unavailable" disabledReason="Archived entries cannot be ticked." />
        <Checkbox {density} label="On, unavailable" checked disabledReason="Archived entries cannot be ticked." />
        <Checkbox {density} label="Busy" isBusy busyLabel="Saving" />
        <Checkbox {density} label="Invalid" error="Tick this to go on." />
        <Checkbox {density} label="With more" more="An example of what ticking it changes." />
      </div>
    {/each}
    <Checkbox label="At the end of its row" isControlAtEnd hint="Kept on this device only." />
    <div class="beside">
      <Switch label="A switch" checked />
      <Checkbox label="A box" checked />
      <Select label="A field" options={[{ value: 'one', label: 'One' }, { value: 'two', label: 'Two' }]} value="one" />
    </div>
  </Stack>
{:else if mode === 'atEnd'}
  <!-- A settings panel's column: boxes and switches with their control at the end, one edge. -->
  <div class="panel">
    <Checkbox label="Show completed entries" isControlAtEnd bind:checked={on} hint="They stay at the end of the list." />
    <Switch label="Celebrate a completed task" isControlAtEnd checked hint="Takes effect at once." />
    <Checkbox label="Include archived entries" isControlAtEnd bind:checked={off} more="Archived entries stay searchable either way." />
    <Checkbox label="Notify the assignee" isControlAtEnd disabledReason="Reminders need an email address." />
  </div>
{:else if mode === 'row'}
  <InContext context="row" reason="This entry is archived. Restore it to tick it off.">
    {#snippet subject({ reason, onclick })}
      <Checkbox label="Completed" disabledReason={reason} {onclick} />
    {/snippet}
  </InContext>
{:else if mode === 'table'}
  <InContext context="table" reason="This entry is archived. Restore it to tick it off.">
    {#snippet subject({ reason, onclick })}
      <Checkbox label="Completed" isLabelHidden disabledReason={reason} {onclick} />
    {/snippet}
  </InContext>
{:else if mode === 'busy'}
  <InContext context="row" reason="" driverLabel="Switch busy">
    {#snippet subject({ onclick, isOn })}
      <Checkbox label="Completed" isBusy={isOn} busyLabel="Saving" {onclick} />
    {/snippet}
  </InContext>
{:else}
<Stack gap="200">
  {#if mode === 'unavailable'}
    <Checkbox
      label="Notify me about this work package"
      disabledReason="Reminders need an email address. Add one in your account."
    />
  {:else if mode === 'invalid'}
    <Checkbox
      bind:checked={off}
      label="I have stored these codes somewhere safe"
      error={off ? undefined : 'Tick this once the codes are stored. They are not shown again.'}
    />
  {:else if mode === 'more'}
    <Checkbox
      bind:checked={off}
      label="Compare with the anchor"
      hint="Fetches the last anchor from the backup target and compares it with the chain here."
      more="A read of another machine, so it is asked for rather than always done."
    />
  {:else if mode === 'sizes'}
    {#each ['md', 'sm'] as const as density (density)}
      <Stack gap="100">
        <Checkbox {density} checked label="Done" />
        <Checkbox {density} label="Not yet" />
        <Checkbox {density} isIndeterminate label="Some of the steps" />
        <Checkbox {density} checked disabledReason="Archived entries cannot be ticked." label="Archived" />
      </Stack>
    {/each}
  {:else}
    <Checkbox bind:checked={on} label={label} />
    <Checkbox bind:checked={off} label="Include archived entries" hint="Archived entries stay searchable either way." />
    <Checkbox bind:checked={some} isIndeterminate label="All activities in this work package" />
  {/if}
</Stack>
{/if}

<style>
  .states { display: grid; grid-template-columns: repeat(auto-fill, minmax(var(--sp-1600), 1fr)); gap: var(--sp-200); }
  .beside { display: flex; flex-wrap: wrap; align-items: end; gap: var(--sp-300); }
  .panel { display: grid; gap: var(--sp-200); max-inline-size: var(--layout-pane-width); }
</style>
