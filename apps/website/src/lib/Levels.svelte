<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Three ladders, each level in its own label token. A breakdown is as deep as the work, so the
  // model is shown as depths a place chooses, never as one fixed count of levels.
  const ladders = [
    { title: 'One', note: 'for a shopping list', levels: [{ name: 'Item', tone: 'blue' }] },
    {
      title: 'Three',
      note: 'out of the box',
      levels: [
        { name: 'Task', tone: 'blue' },
        { name: 'Work package', tone: 'teal' },
        { name: 'Activity', tone: 'slate' },
      ],
    },
    {
      title: 'Your own names',
      note: 'for an initiative, an epic and a story',
      levels: [
        { name: 'Initiative', tone: 'orange' },
        { name: 'Epic', tone: 'violet' },
        { name: 'Story', tone: 'green' },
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
          <li class="site-ladder-depth-{depth}"><span class="site-chip site-chip-{level.tone}">{level.name}</span></li>
        {/each}
      </ol>
    </li>
  {/each}
</ul>
