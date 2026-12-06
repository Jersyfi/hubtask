<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import { LevelChip } from '@hubtask/design-system/components';

  // Three ladders, each level the product's own chip: its shape's mark and its label token. A
  // breakdown is as deep as the work, so the model is shown as depths a place chooses, never as
  // one fixed count of levels.
  const ladders = [
    { title: 'One', note: 'for a shopping list', levels: [{ name: 'Item', shape: 'TASK', tone: 'blue' }] },
    {
      title: 'Three',
      note: 'out of the box',
      levels: [
        { name: 'Task', shape: 'TASK', tone: 'blue' },
        { name: 'Work package', shape: 'WORK_PACKAGE', tone: 'teal' },
        { name: 'Activity', shape: 'ACTIVITY', tone: 'slate' },
      ],
    },
    {
      title: 'Your own names',
      note: 'for an initiative, an epic and a story',
      levels: [
        { name: 'Initiative', shape: 'TASK', tone: 'magenta' },
        { name: 'Epic', shape: 'TASK', tone: 'violet' },
        { name: 'Story', shape: 'TASK', tone: 'green' },
      ],
    },
  ] as const;
</script>

<ul class="site-ladders" aria-label="Three ladders of levels">
  {#each ladders as ladder (ladder.title)}
    <li class="site-ladder">
      <p class="site-ladder-title">{ladder.title}</p>
      <p class="site-ladder-note">{ladder.note}</p>
      <ol class="site-ladder-levels">
        {#each ladder.levels as level, depth (level.name)}
          <li class="site-ladder-rung" data-depth={depth}>
            <LevelChip name={level.name} shape={level.shape} colorToken={level.tone} />
          </li>
        {/each}
      </ol>
    </li>
  {/each}
</ul>
