<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import { untrack } from 'svelte';
  import Button from './Button.svelte';
  import Icon from './Icon.svelte';
  import Menu from './Menu.svelte';
  import ViewBar, { type View } from './ViewBar.svelte';

  const { mode = 'collection' }: { mode?: 'collection' | 'tool' | 'home' | 'compact' | 'menu' } = $props();
  const hasMenu = untrack(() => mode) === 'menu' || untrack(() => mode) === 'compact';
  const layouts = [
    { id: 'list', label: 'List', icon: 'list' },
    { id: 'board', label: 'Board', icon: 'columns-3' },
    { id: 'timeline', label: 'Timeline', icon: 'gantt' },
    { id: 'calendar', label: 'Calendar', icon: 'calendar' },
    { id: 'tree', label: 'Tree', icon: 'tree' },
  ] as const;
  let added = $state('');

  let views = $state<View[]>(
    untrack(() => mode) === 'tool'
      ? [
          { id: 'schedule', label: 'Schedule', href: '#schedule', icon: 'calendar' },
          { id: 'releases', label: 'Releases', href: '#releases' },
          { id: 'sprints', label: 'Sprints', href: '#sprints', icon: 'repeat' },
        ]
      : untrack(() => mode) === 'menu'
        ? [{ id: 'list', label: 'List', href: '#list', icon: 'list' }]
      : untrack(() => mode) === 'home'
        ? [
            { id: 'foryou', label: 'For you', href: '#foryou', count: 4 },
            { id: 'desks', label: 'Desks', href: '#desks' },
            { id: 'reports', label: 'Reports', href: '#reports' },
            { id: 'settings', label: 'Settings', href: '#settings' },
          ]
        : [
            { id: 'board', label: 'Board', href: '#board', icon: 'columns-3' },
            { id: 'sprint', label: 'Sprint 42', href: '#sprint', icon: 'repeat' },
            { id: 'backlog', label: 'Backlog', href: '#backlog', icon: 'square-check' },
            { id: 'list', label: 'List', href: '#list', icon: 'square-check' },
            { id: 'timeline', label: 'Timeline', href: '#timeline', icon: 'calendar' },
            { id: 'time', label: 'Time', href: '#time', icon: 'clock' },
            { id: 'mine', label: 'My open ones', href: '#mine', icon: 'star' },
          ],
  );
  let current = $state(untrack(() => views[0]!.id));

  function reorder(id: string, to: number) {
    const from = views.findIndex((view) => view.id === id);
    const next = [...views];
    const [moved] = next.splice(from, 1);
    next.splice(to, 0, moved!);
    views = next;
  }
</script>

<ViewBar
  label="Web app views"
  {views}
  {current}
  onnavigate={(id) => (current = id)}
  addLabel={mode === 'collection' || hasMenu ? 'Add a view' : undefined}
  onadd={mode === 'collection' ? () => {} : undefined}
  addMenu={hasMenu ? addMenu : undefined}
  onreorder={mode === 'collection' ? reorder : undefined}
  isCompact={mode === 'compact'}
  sheetTitle="Views"
  closeLabel="Close"
>
  {#snippet more()}
    {#if mode === 'tool'}
      <Menu label="Manage" items={[{ id: 'runs', label: 'Runs' }, { id: 'import', label: 'Import' }]} onselect={(id) => (current = id)}>
        {#snippet trigger(props)}
          <button type="button" aria-current={current === 'runs' || current === 'import' ? 'page' : undefined} {...props}>Manage <Icon name="chevron-down" size="sm" /></button>
        {/snippet}
      </Menu>
    {/if}
  {/snippet}
  {#snippet tools()}
    {#if mode === 'collection'}<Button size="sm" tone="secondary" icon="funnel">Filter</Button>{/if}
  {/snippet}
</ViewBar>
{#snippet addMenu({ close }: { close: () => void })}
  <ul class="menu">
    {#each layouts as layout (layout.id)}
      <li><button type="button" onclick={() => { added = layout.label; close(); }}><Icon name={layout.icon} size="sm" />{layout.label}</button></li>
    {/each}
  </ul>
{/snippet}
<p class="state">On: {current}.{#if added} Added: {added}.{/if}</p>

<style>
  .menu { display: grid; gap: var(--sp-025); margin: 0; padding: 0; list-style: none; }
  .menu button { display: flex; align-items: center; gap: var(--sp-100); inline-size: 100%; padding: var(--sp-050) var(--sp-100); border: 0; border-radius: var(--r-sm); background: none; color: var(--text-primary); font: inherit; cursor: pointer; }
  .menu button:hover { background: var(--bg-surface-hover); }
  .menu button:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); }
  .state { margin: 0; font-size: var(--fs-075); color: var(--text-secondary); }
</style>
