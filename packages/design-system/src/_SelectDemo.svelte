<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';
  import InContext from './_InContext.svelte';
  import Input from './Input.svelte';
  import Select from './Select.svelte';
  import Stack from './Stack.svelte';
  import { setCloseLabel, setListWords } from './media.ts';

  const { mode = 'resting' }: { mode?: 'resting' | 'states' | 'sizes' | 'long' | 'dialog' | 'gated' | 'grouped' | 'row' | 'table' | 'option' | 'form' | 'events' } = $props();

  // What the application gives once in its language; the workbench stands in for it.
  $effect(() => {
    setCloseLabel('Close');
    setListWords({ filter: 'Filter the list', noMatch: 'Nothing in the list matches this filter.', filterOf: (field) => `Filter ${field}` });
    return () => {
      setCloseLabel(undefined);
      setListWords(undefined);
    };
  });

  let kind = $state('task');
  let empty = $state('');
  let country = $state('');
  let inDialog = $state('');
  let isDialogOpen = $state(false);

  const plain = [
    { value: 'task', label: 'Task' },
    { value: 'work-package', label: 'Work package' },
    { value: 'activity', label: 'Activity' },
  ];

  const gated = [
    ...plain,
    { value: 'milestone', label: 'Milestone', disabledReason: 'Not available in this workspace.' },
  ];

  const countries = [
    'Austria', 'Belgium', 'Bulgaria', 'Croatia', 'Cyprus', 'Czechia', 'Denmark', 'Estonia', 'Finland', 'France',
    'Germany', 'Greece', 'Hungary', 'Ireland', 'Italy', 'Latvia', 'Lithuania', 'Luxembourg', 'Malta',
    'Netherlands', 'Poland', 'Portugal', 'Romania', 'Slovakia', 'Slovenia', 'Spain', 'Sweden',
  ].map((each) => ({ value: each.toLowerCase(), label: each }));

  // A list long enough to scan by heading: the events a rule can start on, by what they are about.
  let eventType = $state('item.created');
  const groups = [
    {
      label: 'Entries',
      options: [
        { value: 'item.created', label: 'An entry is created' },
        { value: 'item.completed', label: 'An entry is completed' },
        { value: 'item.overdue', label: 'An entry becomes overdue' },
      ],
    },
    {
      label: 'Hubs and collections',
      options: [
        { value: 'container.created', label: 'A hub or collection is created' },
        { value: 'container.archived', label: 'A hub or collection is archived' },
      ],
    },
    { label: 'Comments', options: [{ value: 'comment.created', label: 'A comment is written' }] },
  ];
  let saved = $state('');
  let changes = $state(0);
  let inputs = $state(0);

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

{#if mode === 'row' || mode === 'table'}
  <InContext context={mode} reason="The type is set by the template this entry came from.">
    {#snippet subject({ reason, onclick })}
      <Select label="Type" options={plain} value="task" disabledReason={reason} {onclick} />
    {/snippet}
  </InContext>
{:else if mode === 'option'}
  <InContext context="row" reason="Not available in this workspace.">
    {#snippet subject({ reason })}
      <Select
        label="Type"
        options={[...plain, { value: 'milestone', label: 'Milestone', disabledReason: reason }]}
        value="task"
        describeUnavailable={(label, why) => `${label} – ${why}`}
      />
    {/snippet}
  </InContext>
{:else if mode === 'states'}
  <Stack gap="300" class="form">
    <Select label="Chosen" options={plain} bind:value={kind} />
    <Select label="Nothing chosen yet" options={plain} bind:value={empty} placeholder="Choose a type" />
    <Select label="Required and wrong" options={plain} value="" placeholder="Choose a type" isRequired error="Choose the type this entry is." />
    <Select label="Unavailable" options={plain} value="task" disabledReason="The type is set by the template this entry came from." />
    <Select label="With a hint" options={plain} bind:value={kind} hint="What a type may carry is its capability profile, not a preference." />
  </Stack>
{:else if mode === 'sizes'}
  <Stack gap="300" class="form">
    <div class="row">
      <Input label="Title" value="Order paper" isLabelHidden />
      <Select label="Type" options={plain} bind:value={kind} isLabelHidden />
      <Button tone="primary">Add</Button>
    </div>
    <div class="row">
      <Input label="Title" value="Order paper" isLabelHidden size="sm" />
      <Select label="Type" options={plain} bind:value={kind} isLabelHidden size="sm" />
      <Button tone="primary" size="sm">Add</Button>
    </div>
  </Stack>
{:else if mode === 'events'}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="form" onchange={() => (changes += 1)} oninput={() => (inputs += 1)}>
    <Stack gap="200">
      <Select label="Type" options={plain} bind:value={kind} />
      <Button onclick={() => (kind = 'activity')}>Set Activity from outside</Button>
      <output data-events>{changes} change, {inputs} input</output>
    </Stack>
  </div>
{:else if mode === 'form'}
  <form class="form" {@attach enterSubmits} onsubmit={(event) => { event.preventDefault(); saved = country; }}>
    <Stack gap="200">
      <Select label="Country" options={countries} bind:value={country} placeholder="Choose a country" />
      <Input label="Note" value="" />
      <output data-saved>{saved}</output>
    </Stack>
  </form>
{:else if mode === 'dialog'}
  <Button tone="primary" onclick={() => (isDialogOpen = true)}>Move entry…</Button>
  <Dialog title="Move entry" bind:isOpen={isDialogOpen} dismissLabel="Close" size="m">
    <Stack gap="250">
      <Select label="Country" options={countries} bind:value={inDialog} placeholder="Choose a country" />
      <Select label="Type" options={plain} bind:value={kind} />
    </Stack>
  </Dialog>
{:else}
<Stack gap="300" class="form">
  {#if mode === 'grouped'}
    <Select label="Which event" options={[]} {groups} bind:value={eventType} hint="Grouped by what the event is about; the wire name of the chosen one stands under the field." />
  {:else if mode === 'long'}
    <Select label="Country" options={countries} bind:value={country} placeholder="Choose a country" hint="Past ten options a filter stands above the list." />
  {:else}
    <Select
      label="Type"
      options={mode === 'gated' ? gated : plain}
      bind:value={kind}
      hint="What a type may carry is its capability profile, not a preference."
    />
  {/if}
</Stack>
{/if}

<style>
  :global(.form) { max-width: 40ch; }
  .row { display: flex; align-items: flex-start; gap: var(--sp-100); }
</style>
