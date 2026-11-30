<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import Avatar from './Avatar.svelte';
  import BucketColumn from './BucketColumn.svelte';
  import IconButton from './IconButton.svelte';
  import Inline from './Inline.svelte';
  import LabelChip from './LabelChip.svelte';
  import ParentChip from './ParentChip.svelte';
  import StateLozenge from './StateLozenge.svelte';
  import StateMark from './StateMark.svelte';
  import ViewSwitcher, { type View } from './ViewSwitcher.svelte';
  import WorkItemCard from './WorkItemCard.svelte';

  const { mode = 'board' }: { mode?: 'board' | 'overLimit' | 'covers' | 'long' | 'phone' | 'beside' | 'zones' | 'withParent' | 'withChildren' | 'both' | 'neither' | 'lanes' | 'states' | 'givenColumns' | 'withMark' } = $props();

  // The card open beside the board: a plain press on a title opens it here rather than following
  // the link; a press with a modifier still opens the link in a new tab.
  let current = $state<string | undefined>('c');

  interface Card {
    id: string;
    title: string;
    // §5: a boolean asks a question, in a fixture as much as in a prop — the check reads the whole
    // package, and a demo that named it `done` would be a demo teaching the wrong habit.
    isDone?: boolean;
    cover?: { kind: 'COLOR' | 'IMAGE'; token?: string };
    labels?: { name: string; token: string }[];
    /** What the footer counts, and who is on it. */
    due?: string;
    counts?: string;
    people?: string[];
    /** The entry's level as a tile, its parent as a chip ('none' for *No parent*), its children. */
    level?: 'story' | 'bug';
    parent?: string | 'none';
    children?: [number, number];
  }

  // Scene #s5: Stories on a board, each with its parent epic and its sub-tasks done of all.
  const LEVEL_LOOK = { story: { icon: 'file-text', token: 'green' }, bug: { icon: 'circle-alert', token: 'red' } } as const;
  const scrum: Card[] = [
    { id: 's1', level: 'story', title: 'Split payment between two cards', parent: 'Checkout redesign', children: [0, 2] },
    { id: 's2', level: 'story', title: 'Pay with a saved card', parent: 'Checkout redesign', children: [2, 3], people: ['MK'] },
    { id: 's3', level: 'bug', title: 'Total is wrong after a coupon is removed', parent: 'Checkout redesign', children: [1, 1], people: ['TB'] },
    { id: 's4', level: 'bug', title: 'Keyboard covers the pay button', parent: 'Checkout redesign' },
    { id: 's5', level: 'story', title: 'Update the store screenshots', parent: 'none', children: [1, 2], people: ['TB'] },
  ];
  const levelColumn = (cards: Card[]): Column[] => [{ id: 'progress', name: 'In progress', cards }];
  const withParent = levelColumn(scrum.map(({ children: _children, ...card }) => card));
  const withChildren = levelColumn(scrum.map(({ parent: _parent, ...card }) => card));
  const neither = levelColumn(scrum.map(({ parent: _parent, children: _children, ...card }) => card));

  // Scene #s10c: a plain list's board grouped by open and done, each card with its round mark.
  const plain: Column[] = [
    { id: 'open', name: 'Open', cards: [
      { id: 'p1', title: 'Call the plumber about the kitchen tap', due: 'Tomorrow', people: ['SA'] },
      { id: 'p2', title: 'Plan Lena’s birthday', due: 'Sat 5 Dec', people: ['LS'] },
      { id: 'p3', title: 'Renew the parking permit', due: 'Fri 27 Nov' },
    ] },
    { id: 'done', name: 'Done', cards: [{ id: 'p4', title: 'Buy oat milk', isDone: true }] },
  ];

  // The card's zones, sparse and full side by side: a title alone, a date and a person, everything.
  const zones: Column[] = [
    {
      id: 'zones',
      name: 'Doing',
      cards: [
        { id: 'z1', title: 'Check the logo' },
        { id: 'z2', title: 'Call Mr Müller', due: 'today 9:00', people: ['BO'] },
        {
          id: 'z3',
          title: 'Write the home page and agree the tone for every sub-page with the client before the translations are ordered',
          cover: { kind: 'COLOR', token: 'violet' },
          labels: [{ name: 'Design', token: 'blue' }, { name: 'Urgent', token: 'red' }, { name: 'Text', token: 'green' }, { name: 'Web', token: 'teal' }],
          due: 'tomorrow 10:00',
          counts: '☑ 1/3 · 💬 4 · 📎 2',
          people: ['JW', 'AB'],
        },
      ],
    },
  ];

  const columns: Column[] = [
    {
      id: 'todo',
      name: 'To do',
      cards: [
        { id: 'a', title: 'Order the tiles', labels: [{ name: 'Materials', token: 'teal' }] },
        { id: 'b', title: 'Book the electrician', labels: [{ name: 'Urgent', token: 'red' }] },
      ],
    },
    {
      id: 'doing',
      name: 'Doing',
      wip: 2,
      cards: [{ id: 'c', title: 'Move the socket by the window' }],
    },
    {
      id: 'done',
      name: 'Done',
      isDoneBucket: true,
      cards: [{ id: 'd', title: 'Measure the wall', isDone: true }],
    },
  ];

  const overLimit: Column[] = columns.map((column) =>
    column.id === 'doing'
      ? {
          ...column,
          wip: 1,
          cards: [
            ...column.cards,
            { id: 'e', title: 'Seal the joints' },
            { id: 'f', title: 'Fit the splashback' },
          ],
        }
      : column,
  );

  /** A column, typed once so every fixture below is the same shape. */
  interface Column {
    id: string;
    name: string;
    wip?: number | null;
    isDoneBucket?: boolean;
    cards: Card[];
  }

  const covers: Column[] = [
    {
      id: 'todo',
      name: 'To do',
      cards: [
        { id: 'a', title: 'Order the tiles', cover: { kind: 'COLOR', token: 'amber' } },
        { id: 'b', title: 'Book the electrician', cover: { kind: 'COLOR', token: 'violet' } },
        { id: 'g', title: 'No cover at all' },
      ],
    },
  ];

  const long: Column[] = [
    {
      id: 'todo',
      name: 'Zu erledigen',
      wip: 3,
      cards: [
        {
          id: 'a',
          title: 'Wandfliesen für Küche und Bad bestellen und liefern lassen',
          labels: [{ name: 'Materialbeschaffung', token: 'teal' }],
        },
      ],
    },
  ];

  const all = $derived(
    mode === 'overLimit' ? overLimit : mode === 'covers' ? covers : mode === 'long' ? long : mode === 'zones' ? zones :
    mode === 'withParent' ? withParent : mode === 'withChildren' ? withChildren : mode === 'both' ? levelColumn(scrum) : mode === 'neither' ? neither : mode === 'withMark' ? plain : columns,
  );

  // On a phone the board is one column at a time (ADR-0061 decision 4): the strip above says which
  // and how many, a tap switches, and each column keeps its own head and its own actions.
  let shownId = $state('todo');
  const strip = $derived<View[]>(all.map((column) => ({ id: column.id, label: `${column.name} · ${column.cards.length}` })));
  const shown = $derived(mode === 'phone' ? all.filter((column) => column.id === shownId) : all);

  // Scene #s5: the columns' heads once above the lanes, each lane only cells, every column an
  // equal share of the width.
  const lanes = [
    { name: 'Checkout redesign', cards: { todo: ['Split payment between two cards'], doing: ['Pay with a saved card'], done: ['Address autocomplete', 'Guest checkout'] } },
    { name: 'Without Epic', cards: { todo: ['App icon is blurry on tablets'], doing: [], done: [] } },
  ] as const;
</script>

{#if mode === 'states'}
  <!-- Scene #s6e: a board of a level that has no columns of its own, grouped by status. -->
  <div class="lanes">
    {#each [{ name: 'To do', tone: 'neutral', cards: ['Onboarding in three screens'] }, { name: 'In progress', tone: 'info', cards: ['Checkout redesign', 'Offline mode'] }, { name: 'Done', tone: 'success', cards: ['Dark appearance'] }] as const as state (state.name)}
      <BucketColumn part="column" name={state.name} count={state.cards.length}>
        {#snippet title()}<StateLozenge label={state.name} tone={state.tone} />{/snippet}
        {#each state.cards as cardTitle (cardTitle)}<WorkItemCard title={cardTitle} href="#card" />{/each}
      </BucketColumn>
    {/each}
  </div>
{:else if mode === 'lanes'}
  <div class="lanes">
    {#each columns as column (column.id)}
      <BucketColumn part="head" name={column.name} count={lanes.reduce((sum, lane) => sum + lane.cards[column.id as 'todo' | 'doing' | 'done'].length, 0)}>
        {#snippet actions()}<IconButton icon="ellipsis" label={`Actions for ${column.name}`} size="sm" />{/snippet}
      </BucketColumn>
    {/each}
    {#each lanes as lane (lane.name)}
      <p class="lane">{lane.name}</p>
      {#each columns as column (column.id)}
        <BucketColumn part="cell" name={`${column.name}, ${lane.name}`}>
          {#each lane.cards[column.id as 'todo' | 'doing' | 'done'] as title (title)}
            <WorkItemCard {title} href="#card" />
          {/each}
        </BucketColumn>
      {/each}
    {/each}
  </div>
{:else}

{#if mode === 'phone'}
  <div class="strip">
    <ViewSwitcher label="Which column is shown" views={strip} selected={shownId} onselect={(id) => (shownId = id)} />
  </div>
{/if}

<div class="board" data-one-column={mode === 'phone' ? '' : undefined}>
  {#each shown as column (column.id)}
    <div class="column-slot">
    <BucketColumn
      name={column.name}
      count={column.cards.length}
      wipLimit={column.wip ?? null}
      overLimitLabel="More entries than this column is meant to hold."
      isDoneBucket={column.isDoneBucket ?? false}
      doneBucketLabel="Entries moved here are marked as done."
      doneTag={mode === 'givenColumns' ? 'means done' : undefined}
    >
      {#snippet actions()}
        <IconButton icon="ellipsis" label={`Actions for ${column.name}`} size="sm" />
      {/snippet}

      {#each column.cards as card (card.id)}
        {#snippet parentChip()}
          {#if card.parent === 'none'}
            <ParentChip title="No parent" variant="none" />
          {:else}
            <ParentChip title={card.parent ?? ''} icon="zap" colorToken="violet" href="#epic" />
          {/if}
        {/snippet}
        {#snippet mark()}
          <StateMark label={`Mark ${card.title} as ${card.isDone ? 'not done' : 'done'}`} checked={card.isDone ?? false} />
        {/snippet}
        <WorkItemCard
          state={mode === 'withMark' ? mark : undefined}
          levelIcon={card.level ? LEVEL_LOOK[card.level].icon : undefined}
          levelColorToken={card.level ? LEVEL_LOOK[card.level].token : undefined}
          parent={card.parent ? parentChip : undefined}
          done={card.children?.[0]}
          total={card.children?.[1]}
          progressLabel={card.children ? `${card.children[0]} of ${card.children[1]}` : undefined}
          title={card.title}
          href={`/items/${card.id}`}
          onOpen={mode === 'beside' ? () => (current = card.id) : undefined}
          isCurrent={mode === 'beside' && current === card.id}
          isCompleted={card.isDone ?? false}
          coverKind={card.cover?.kind ?? null}
          coverColorToken={card.cover?.token ?? null}
        >
          {#snippet labels()}
            {#each (card.labels ?? []).slice(0, 2) as label (label.name)}
              <LabelChip name={label.name} colorToken={label.token} />
            {/each}
            {#if (card.labels ?? []).length > 2}<span class="more">+{(card.labels ?? []).length - 2}</span>{/if}
          {/snippet}
          {#snippet footer()}
            {#if card.due}<span>{card.due}</span>{/if}
            {#if card.counts}<span>{card.counts}</span>{/if}
          {/snippet}
          {#snippet people()}
            {#each card.people ?? [] as initials (initials)}<Avatar name={initials} size="sm" />{/each}
          {/snippet}
        </WorkItemCard>
      {/each}
    </BucketColumn>
    </div>
  {/each}
</div>
{/if}

<style>
  .lanes { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--sp-100); }
  .lane { grid-column: 1 / -1; margin: var(--sp-100) 0 0; font-weight: var(--fw-semibold); }

  .more { color: var(--text-secondary); font-size: var(--fs-050); }

  /* The board scrolls sideways, not the page: a wide board that widened the document would take
     every other region with it. */
  .board {
    /* Positioned, as the product's board is: the containing block of what it scrolls. */
    position: relative;
    display: flex;
    gap: var(--sp-200);
    align-items: start;
    overflow-x: auto;
    padding-block-end: var(--sp-100);
  }

  /* One column on a phone: it takes the width the strip leaves it. */
  .board[data-one-column] { flex-direction: column; align-items: stretch; overflow-x: visible; }

  .column-slot { display: flex; flex: none; }

  .board[data-one-column] .column-slot > :global(*) { box-sizing: border-box; inline-size: 100%; }

  .strip { overflow-x: auto; margin-block-end: var(--sp-150); padding-block-end: var(--sp-050); }
</style>
