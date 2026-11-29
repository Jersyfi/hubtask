<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import LadderEditor, { type Rung } from './LadderEditor.svelte';
  import { LADDER_MAX } from './levels.ts';
  import IconButton from './IconButton.svelte';
  import Menu from './Menu.svelte';
  import SourceChip from './SourceChip.svelte';
  import { untrack } from 'svelte';

  const { mode = 'four' }: { mode?: 'one' | 'four' | 'eight' | 'refusal' | 'grip' } = $props();

  // The workspace's levels of scene #s3, top to bottom, in the colours the caller hands in.
  const LEVELS = [
    { key: 'initiative', name: 'Initiative', shape: 'TASK', colorToken: 'magenta' },
    { key: 'epic', name: 'Epic', shape: 'TASK', colorToken: 'violet' },
    { key: 'feature', name: 'Feature', shape: 'TASK', colorToken: 'blue' },
    { key: 'story', name: 'Story', shape: 'TASK', colorToken: 'green' },
    { key: 'task', name: 'Task', shape: 'TASK', colorToken: 'slate' },
    { key: 'wp', name: 'Work package', shape: 'WORK_PACKAGE', colorToken: 'teal' },
    { key: 'subtask', name: 'Sub-task', shape: 'WORK_PACKAGE', colorToken: 'lime' },
    { key: 'activity', name: 'Activity', shape: 'ACTIVITY', colorToken: 'amber' },
  ];

  const ladderOf = (keys: string[], board: string): Rung[] =>
    keys.map((key, index) => {
      const level = LEVELS.find((candidate) => candidate.key === key)!;
      const next = LEVELS.find((candidate) => candidate.key === keys[index + 1]);
      return {
        ...level,
        below: next ? { name: next.name, shape: next.shape, colorToken: next.colorToken } : undefined,
        // #s4: every level stands alone but the last of several; none nests under itself.
        canStandAlone: keys.length === 1 || index < keys.length - 1,
        canNest: false,
        isBoard: key === board,
        // #s4: Story offers its own type and Bug.
        types: key === 'story' ? [{ key: 'story', name: 'Story', icon: 'star', colorToken: 'green' }, { key: 'bug', name: 'Bug', icon: 'circle-alert', colorToken: 'red' }] : undefined,
        insertLabel: `Insert a level above ${level.name}`,
        removeLabel: `Take ${level.name} out of this ladder`,
      };
    });

  // Each story mounts its own demo, so the mode it starts in is the one it keeps.
  const startMode = untrack(() => mode);
  const initial =
    startMode === 'one' ? ladderOf(['task'], 'task')
    : startMode === 'eight' ? ladderOf(LEVELS.map((level) => level.key), 'story')
    : startMode === 'four' ? ladderOf(['initiative', 'epic', 'story', 'subtask'], 'story')
    : startMode === 'grip' ? ladderOf(['epic', 'story', 'subtask'], 'story')
    : ladderOf(['epic', 'story', 'subtask'], 'story');
  let rungs = $state<Rung[]>(initial);

  const set = (key: string, change: Partial<Rung>) => (rungs = rungs.map((rung) => (rung.key === key ? { ...rung, ...change } : rung)));
</script>

{#snippet gripOf(rung: Rung)}
  <Menu label={`More for ${rung.name}`} items={[{ id: 'name', label: 'Name it here' }, { id: 'remove', label: rung.removeLabel }]} onselect={(id) => { if (id === 'remove') rungs = rungs.filter((each) => each.key !== rung.key); }}>
    {#snippet trigger(props)}<IconButton icon="grip-vertical" size="sm" tone="subtle" label={`More for ${rung.name}`} {...props} />{/snippet}
  </Menu>
{/snippet}

{#snippet sourceOf(rung: Rung, column: string)}
  {#if mode === 'four' || mode === 'refusal' || mode === 'grip'}
    <!-- #s4's sources: what may stand below is decided here for Epic and Sub-task, the level in
         the columns for the rung that holds it; the rest comes from the workspace. -->
    {@const isHere = (column === 'below' && (rung.key === 'epic' || rung.key === 'subtask')) || column === 'board'}
    {#if column !== 'board' || rung.isBoard}
      <SourceChip label={isHere ? 'Decided here' : 'From the workspace'} isSetHere={isHere} detailsLabel="Where this comes from" value={rung.name} source={isHere ? 'Set in this hub.' : 'Set by the workspace Juniper Works.'} />
    {/if}
  {/if}
{/snippet}

<LadderEditor
  {rungs}
  heads={{ level: 'Level', below: 'Allowed below', standalone: 'Stands alone', nests: 'Under itself', board: 'In the columns' }}
  nothingLabel="nothing"
  boardOnlyLabel="Work levels only"
  boardLevelLabel="Board level"
  addLabel="Add a level from the workspace"
  countLabel={`${rungs.length} of ${LADDER_MAX} levels in this ladder`}
  fullReason="A ninth level cannot be added to this ladder. A breakdown has one to eight levels."
  refusal={mode === 'refusal' ? 'Story is a Work level and cannot stand under Work package, a Part level. Shapes only get smaller downwards: Work, Part, Step.' : undefined}
  source={sourceOf}
  grip={mode === 'grip' ? gripOf : undefined}
  onInsert={(index) => {
    const name = `Level ${rungs.length + 1}`;
    const added: Rung = { key: `new-${rungs.length + 1}`, name, shape: 'TASK', colorToken: 'slate', canStandAlone: true, canNest: false, isBoard: false, insertLabel: `Insert a level above ${name}`, removeLabel: `Take ${name} out of this ladder` };
    rungs = [...rungs.slice(0, index), added, ...rungs.slice(index)];
  }}
  onRemove={(key) => (rungs = rungs.filter((rung) => rung.key !== key))}
  onStandAlone={(key, value) => set(key, { canStandAlone: value })}
  onNest={(key, value) => set(key, { canNest: value })}
  onBoard={(key) => (rungs = rungs.map((rung) => ({ ...rung, isBoard: rung.key === key })))}
/>
