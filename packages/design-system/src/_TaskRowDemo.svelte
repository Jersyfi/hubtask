<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import type { IconName } from './icons/index.ts';
  import InContext from './_InContext.svelte';
  import Badge from './Badge.svelte';
  import IconButton from './IconButton.svelte';
  import Stack from './Stack.svelte';
  import TaskRow from './TaskRow.svelte';
  import { outlineNumber } from './structure.ts';

  const { mode = 'levels' }: { mode?: 'levels' | 'collapsed' | 'unknown' | 'long' | 'phone' | 'subtree' | 'beside' | 'table' | 'anywhere' | 'twelve' | 'numbered' | 'numberedphone' | 'scrum' } = $props();

  // The three levels of domain-model.md §3.4, at the depths they sit at.
  const levels = [
    { id: 'a', type: 'TASK', title: 'The kitchen', depth: 0, expansion: 'expanded' as const },
    { id: 'b', type: 'WORK_PACKAGE', title: 'Electrics', depth: 1, expansion: 'expanded' as const },
    { id: 'c', type: 'ACTIVITY', title: 'Move the socket by the window', depth: 2, expansion: 'leaf' as const },
    { id: 'd', type: 'ACTIVITY', title: 'Book the electrician', depth: 2, expansion: 'leaf' as const, done: true },
  ];

  const collapsed = [
    { id: 'a', type: 'TASK', title: 'The kitchen', depth: 0, expansion: 'collapsed' as const },
    { id: 'e', type: 'TASK', title: 'The bathroom', depth: 0, expansion: 'collapsed' as const },
  ];

  // A type this client has never heard of, which an installation may report (domain-model.md §2's
  // extension example). It gets a row rather than being refused.
  const unknown = [
    { id: 'a', type: 'TASK', title: 'The kitchen', depth: 0, expansion: 'leaf' as const },
    { id: 'm', type: 'MILESTONE', title: 'Finished by the end of March', depth: 0, expansion: 'leaf' as const },
  ];

  const long = [
    { id: 'a', type: 'TASK', title: 'Küchenumbau und die vollständige Elektroinstallation', depth: 0, expansion: 'expanded' as const },
    { id: 'b', type: 'WORK_PACKAGE', title: 'Elektroarbeiten im Bereich der Fensterfront', depth: 1, expansion: 'leaf' as const },
  ];

  // The rows that break at 327 px without the wrap: a deep level with a badge and a menu beside a title
  // that is one word, and one that is many.
  const phone = [
    { id: 'a', type: 'TASK', title: 'The kitchen', depth: 0, expansion: 'expanded' as const },
    { id: 'b', type: 'WORK_PACKAGE', title: 'Electrics', depth: 1, expansion: 'expanded' as const },
    { id: 'c', type: 'ACTIVITY', title: 'Move the socket by the window and check the fuse box', depth: 2, expansion: 'leaf' as const },
    { id: 'd', type: 'ACTIVITY', title: 'Elektroinstallationsarbeiten', depth: 2, expansion: 'leaf' as const },
  ];

  // A subtree four levels deep, as a detail pane of `layout.pane.width` would hold it (arc42 Q-03:
  // a sixth level is depth 3 and no code). The step is smaller in a narrow tree and stops at the
  // third level; the type mark says the level from there.
  const subtree = [
    { id: 'a', type: 'TASK', title: 'The kitchen', depth: 0, expansion: 'expanded' as const },
    { id: 'b', type: 'WORK_PACKAGE', title: 'Electrics', depth: 1, expansion: 'expanded' as const },
    { id: 'c', type: 'ACTIVITY', title: 'Move the socket by the window', depth: 2, expansion: 'expanded' as const },
    { id: 'f', type: 'STEP', title: 'Switch the circuit off first', depth: 3, expansion: 'leaf' as const },
    { id: 'g', type: 'STEP', title: 'Test the socket afterwards', depth: 3, expansion: 'leaf' as const, done: true },
  ];

  // A phase nesting in itself twelve deep (L-3), the activity at the bottom.
  const twelve = [
    ...Array.from({ length: 11 }, (_, index) => ({ id: `p${index}`, type: 'TASK', title: `Phase ${index + 1}`, depth: index, expansion: 'expanded' as const })),
    { id: 'z', type: 'ACTIVITY', title: 'Label the crates by room', depth: 11, expansion: 'leaf' as const },
  ];

  // The levels' colours as the caller hands them, here the scene's: phase, work package, activity.
  const LEVEL_COLOURS: Record<string, string> = { TASK: 'amber', WORK_PACKAGE: 'teal', ACTIVITY: 'slate' };

  // The classic project tree of scene #s9: phases, work packages and activities, numbered.
  const numbered = [
    { id: 'n1', type: 'TASK', title: 'Preparation', depth: 0, expansion: 'expanded' as const, number: [1] },
    { id: 'n2', type: 'TASK', title: 'Lease and layout', depth: 1, expansion: 'expanded' as const, number: [1, 1] },
    { id: 'n3', type: 'WORK_PACKAGE', title: 'Sign the lease', depth: 2, expansion: 'expanded' as const, number: [1, 1, 1] },
    { id: 'n4', type: 'ACTIVITY', title: 'Read the draft contract', depth: 3, expansion: 'leaf' as const, number: [1, 1, 1, 1] },
    { id: 'n5', type: 'ACTIVITY', title: 'Collect the signatures', depth: 3, expansion: 'leaf' as const, number: [1, 1, 1, 2] },
    { id: 'n6', type: 'WORK_PACKAGE', title: 'Agree the floor plan', depth: 2, expansion: 'collapsed' as const, number: [1, 1, 2] },
    { id: 'n7', type: 'WORK_PACKAGE', title: 'Order the furniture', depth: 1, expansion: 'collapsed' as const, number: [1, 2] },
    { id: 'n8', type: 'TASK', title: 'The move', depth: 0, expansion: 'collapsed' as const, number: [2] },
  ];
  // Scene #s9 at a phone's width, in German: compound words longer than a narrow title's line.
  const numberedphone = [
    { id: 'p1', type: 'TASK', title: 'Projektvorbereitung', depth: 0, expansion: 'expanded' as const, number: [1] },
    { id: 'p2', type: 'TASK', title: 'Bedarfsplanung mit der Wehrführung', depth: 1, expansion: 'expanded' as const, number: [1, 1] },
    { id: 'p3', type: 'WORK_PACKAGE', title: 'Genehmigungsplanung', depth: 2, expansion: 'expanded' as const, number: [1, 1, 1] },
    { id: 'p4', type: 'ACTIVITY', title: 'Vollständigkeit vom Bauamt bestätigt', depth: 3, expansion: 'leaf' as const, number: [1, 1, 1, 1] },
  ];

  // A Scrum list of scene #s6c: an epic, its stories and a story's sub-tasks, each level its own
  // symbol and colour as the caller hands them; the epic and the story share a shape.
  const scrum = [
    { id: 's1', type: 'TASK', title: 'Checkout redesign', depth: 0, expansion: 'expanded' as const, icon: 'zap' as const, colour: 'violet' },
    { id: 's2', type: 'TASK', title: 'Pay with a saved card', depth: 1, expansion: 'expanded' as const, icon: 'square-check' as const, colour: 'green' },
    { id: 's3', type: 'WORK_PACKAGE', title: 'Store the card token', depth: 2, expansion: 'leaf' as const, icon: 'list-checks' as const, colour: 'teal' },
    { id: 's4', type: 'TASK', title: 'Address autocomplete', depth: 1, expansion: 'collapsed' as const, icon: 'square-check' as const, colour: 'green' },
  ];

  const rows: { id: string; type: string; title: string; depth: number; expansion: 'expanded' | 'collapsed' | 'leaf'; number?: number[]; icon?: IconName; colour?: string }[] = $derived(
    mode === 'twelve' ? twelve : mode === 'numbered' ? numbered : mode === 'numberedphone' ? numberedphone : mode === 'scrum' ? scrum :
    mode === 'collapsed' ? collapsed : mode === 'unknown' ? unknown : mode === 'long' ? long : mode === 'phone' ? phone : mode === 'subtree' ? subtree : levels,
  );

  /** Which row is open beside the list, when the list opens beside (ADR-0061 decision 4). */
  let chosenId = $state<string | undefined>(undefined);
  const openId = $derived(mode === 'beside' ? (chosenId ?? 'b') : undefined);

  let done = $state<string[]>(['d']);
  const isNumbered = $derived(mode === 'numbered' || mode === 'numberedphone');
</script>

{#if mode === 'table'}
  <InContext context="table" reason="This collection is archived. Restore it to tick entries off.">
    {#snippet subject({ reason, onclick })}
      <TaskRow
        type="TASK"
        title="Order the tiles"
        completeLabel="Completed"
        completeDisabledReason={reason}
        onToggleComplete={onclick}
      />
    {/snippet}
  </InContext>
{:else}
<!-- The tree is the container the indent is measured against; the pane's width is the token's. -->
{#snippet rowList()}
  {#each rows as row (row.id)}
    {#snippet rowTrailing()}
      <Badge>{row.type.replace('_', ' ').toLowerCase()}</Badge>
      <IconButton icon="ellipsis" label={`Actions for ${row.title}`} size="sm" />
    {/snippet}
    <TaskRow
      type={row.type}
      title={row.title}
      depth={row.depth}
      expansion={row.expansion}
      isCompleted={done.includes(row.id)}
      href={`/items/${row.id}`}
      onOpen={mode === 'beside' ? () => (chosenId = row.id) : undefined}
      isCurrent={openId === row.id}
      completeLabel={`Mark “${row.title}” as done`}
      expandLabel={row.expansion === 'expanded' ? 'Hide what is inside' : 'Show what is inside'}
      hasTwist={mode !== 'anywhere'}
      entryKey={mode === 'anywhere' ? `SA-${row.id.charCodeAt(0) - 90}` : undefined}
      outlineNumber={row.number ? outlineNumber(row.number) : undefined}
      colorToken={isNumbered || mode === 'twelve' ? LEVEL_COLOURS[row.type] : row.colour}
      icon={row.icon}
      isRuled={isNumbered}
      hasStrongTitle={isNumbered && row.type === 'TASK'}
      titleLang={mode === 'numberedphone' ? 'de' : undefined}
      onToggleComplete={() =>
        (done = done.includes(row.id) ? done.filter((id) => id !== row.id) : [...done, row.id])}
      trailing={isNumbered ? undefined : rowTrailing}
    />
  {/each}
{/snippet}
<div class="tree" data-phone={mode === 'numberedphone' ? '' : undefined} data-pane={mode === 'subtree' ? '' : undefined} data-table={isNumbered ? '' : undefined}>
  {#if isNumbered}{@render rowList()}{:else}<Stack gap="050">{@render rowList()}</Stack>{/if}
</div>
{/if}

<style>
  .tree { container-type: inline-size; }

  .tree[data-pane] { max-inline-size: var(--layout-pane-width); }
  /* A phone's list: 390 points less the page's two gutters. */
  .tree[data-phone] { max-inline-size: calc(var(--layout-pane-width) - var(--sp-500)); }

  /* Scene #s9's table: one region, its rows ruled apart. */
  .tree[data-table] {
    overflow: hidden;
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-surface);
  }
</style>
