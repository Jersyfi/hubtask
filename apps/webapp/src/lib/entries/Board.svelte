<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import { platform } from '../platform/index.ts';
  import AddRow from './AddRow.svelte';
  // The collection as a board: one grouped query, one column per bucket.
  //
  // It is not a list fetched and then sorted in the browser. `group_by` is what turns the read into
  // columns — "one group per distinct value, each with its own rows and its own cursor". A column
  // draws its first 50 cards and offers the rest: continuing it asks for that group again, its key
  // as a filter and its cursor as the cursor (`items.loadMoreColumn`).
  //
  // **`BUCKET` is a `TASK` capability only.** Buckets apply to the entries directly in the
  // collection, so a board shows tasks; what a work package or an activity does on a board is
  // nothing, and this says so rather than filtering them out silently.

  import { untrack } from 'svelte';

  import { capture as captureField } from '../capture/capture.svelte.ts';

  import {
    BucketColumn,
    Button,
    Checkbox,
    Dialog,
    EmptyState,
    GroupHead,
    ParentChip,
    Avatar,
    IconButton,
    Icon,
    LabelChip,
    LoadMore,
    Menu,
    Skeleton,
    StateLozenge,
    ViewSwitcher,
    VisuallyHidden,
    WorkItemCard,
    flip,
    rankIntent,
    rankTarget,
    type RankCommand,
    type View,
  } from '@hubtask/design-system/components';
  import FailureState from '../frame/FailureState.svelte';
  import type { Bucket, BulkResult, DropAnswer, EntrySteps, StateMode, WorkflowShape, WorkItem } from '@hubtask/sync-engine';

  import type { ItemsQuery } from '../data/items.svelte.ts';

  import BucketDialog from './BucketDialog.svelte';
  import ReplicaMark from '../frame/ReplicaMark.svelte';
  import { createDrag } from './dragging.svelte.ts';
  import EntryActions from './EntryActions.svelte';
  import EntryMenu from './EntryMenu.svelte';
  import { attachEntryGestures } from './entryGestures.ts';
  import { entryMenu } from './entryMenu.ts';
  import { supports } from '../data/capability.svelte.ts';
  import { archivalOfItem } from '../data/lifecycle.ts';
  import { isSwipe, swipeThreshold } from './swipe.ts';
  import { goesOverLimit } from './wip.ts';
  import { laneOf, lanesOf } from '../data/viewquery.ts';
  import { groupTone } from '../servicedesk/queues.ts';
  import { entryMark, type MarkLook, hasLevelAbove, shapeIcon, type LevelLook } from './viewshow.ts';
  import { cardParentOf } from './cardparent.ts';
  import { NO_COLUMN, columnRefusals, laneMayHoldMore, unmappedStatuses } from './boardlevel.ts';
  import StateChip from './StateChip.svelte';
  import EntryMark from './EntryMark.svelte';
  import { chipOf, markOf } from './statechip.ts';

  import { actor } from '../data/account.svelte.ts';
  import { deviceStore, foldedLanesOf, rememberFoldedLanes } from './layoutmemory.ts';
  import { announcer } from '../announce.svelte.ts';
  import { celebration } from '../celebration.svelte.ts';
  import CelebrationSlot from './CelebrationSlot.svelte';
  import { buckets } from '../data/buckets.svelte.ts';
  import { items } from '../data/items.svelte.ts';
  import { statusLabel, workflows } from '../data/workflows.svelte.ts';
  import { queue } from '../data/queue.svelte.ts';
  import { labels } from '../data/labels.svelte.ts';
  import { entryTypes, typeNameOf } from '../data/entrytypes.svelte.ts';
  import { media } from '../data/media.svelte.ts';
  import { selection } from '../data/selection.svelte.ts';
  import DueMark from './DueMark.svelte';
  import EntryKey from './EntryKey.svelte';
  import { containers } from '../data/containers.svelte.ts';
  import { outcomeOf } from '../data/bulk.ts';
  import { coverImageIdOf } from '../data/media.ts';
  import { anchorFor } from '../data/rank.ts';
  import { viewport } from '../frame/viewport.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { formatToday } from '../i18n/datetime.ts';
  import PeopleMarks from '../people/PeopleMarks.svelte';
  import { renderProblem } from '../problem.ts';

  interface Props {
    collectionId: string;
    isReadOnly?: boolean;
    /** Why the board is read-only, said on each card's state controls. */
    readOnlyReason?: string;
    /**
     * What the reader has asked of the board: a filter, an order, and the field it groups by.
     *
     * The grouping arrives from the caller because the **manifest** decides which fields may be
     * grouped on. A board grouped by the column an entry is in is what a board is, and that is the
     * caller's default — but the field travels rather than being written here, and a board of an
     * installation that groups by something else renders that instead.
     */
    query?: ItemsQuery;
    /**
     * What the last bulk did, by entry.
     *
     * Handed in rather than read from a store, because the report belongs to the rows: a refusal
     * is about an entry and the place a reader looks for it is the row it happened to. An entry
     * that is not in the map was not part of that bulk.
     */
    lastResults?: ReadonlyMap<string, BulkResult>;
    /**
     * Asked to open a card beside the board rather than on its page (ADR-0061 decision 4), from
     * `large` up; without it a card is the link it is.
     */
    onopen?: (itemId: string) => void;
    /** The card open beside the board, so it is announced as current. */
    currentId?: string;
    /** Where a link the board cannot follow itself leads: the entry's page, a copy made from it. */
    onnavigate?: (path: string) => void;
    /** Whether the reader may share an entry here (`MANAGE_MEMBERS` along the path, D5). */
    mayShare?: boolean;
    /**
     * Whether a card draws its key (user-experience.md §5.6): what the list's *Fields* say, so a
     * card holding nothing else stays a title alone where nobody asked for keys.
     */
    showsKey?: boolean;
    /** The board's lanes (E-21, UC-WRK-05): a second grouping, each lane its row of the columns. */
    lanesBy?: string;
    /** A lane's value as it reads: a person's or a label's name. */
    laneName?: (value: string) => string | undefined;
    /** A column's value as it reads, grouped by a field other than the buckets: a person, a label. */
    columnName?: (value: string) => string | undefined;
    /**
     * Laned by `parent` or `ancestor.<key>` (UC-WRK-49 check 2): the lanes are the server's groups
     * of a second read, each head the parent or the ancestor. The lanes' level, the level the cards
     * are, by an ancestor the level between, and every level's look.
     */
    parentLanes?: { readonly parentLook?: LevelLook; readonly shownLook?: LevelLook; readonly betweenLook?: LevelLook; readonly lookOf: (key: string) => LevelLook | undefined };
    /**
     * A board of a level other than the board's (scene #s6e): the plural of the level the
     * collection's columns carry. The board then groups by status or by done and says so under it.
     */
    columnsCarry?: string;
    /** Whether the columns show their WIP limits (the panel's *Limits je Spalte*). */
    showsLimits?: boolean;
    /**
     * In a place with levels (scene #s5, UC-WRK-49 check 4): each level's look, by key. A card then
     * carries its level's tile, its parent's chip and its children's progress.
     */
    cardLook?: (key: string) => LevelLook | undefined;
    /**
     * Why the reader's role may not change this card, or nothing where it may (UC-WRK-22 checks
     * 1, 2): such a card is not carried, ranked or moved between columns, and its menu offers only
     * a copy where the reader may create one.
     */
    changeRefusal: (item: WorkItem) => string | undefined;
    /** Whether the reader may create entries here - what a copy is. */
    mayCreate: boolean;
    /** Whether the reader may change the board's columns, which are the collection's shape (`STRUCTURE`). */
    mayShape: boolean;
    /**
     * The collection's level for its tasks (build-plan §5): COLUMNS - the columns are the states;
     * WORKFLOW - each column shows one or more statuses of `workflow`, the statuses no column shows
     * stand folded in *Ohne Spalte*. A move at COLUMNS is the column write, at WORKFLOW `:drop`.
     */
    level?: StateMode;
    /** The Workflows module is off here: a workflow in force is paused, its cards do not move. */
    isWorkflowPaused?: boolean;
    /** An entry type's own level and workflow where it differs from the tasks' (build-plan §5). */
    levelOfType?: (entryType: string, entryLevel: string | null | undefined, shape: string) => { readonly mode: StateMode | undefined; readonly workflow: WorkflowShape | undefined } | undefined;
    /** The workflow the collection runs, where it runs one: the statuses' names. */
    workflow?: WorkflowShape;
    /** Every workflow a type runs here: a lane's parent runs its own type's, not the cards'. */
    placeWorkflow?: WorkflowShape;
    /**
     * The board takes the rest of the page's height and is its one scroller, both ways: the
     * columns' heads stay at its top and the lanes' heads at its start.
     */
    fills?: boolean;
  }

  const {
    collectionId,
    isReadOnly = false,
    readOnlyReason,
    query,
    lastResults,
    onopen,
    currentId,
    onnavigate,
    mayShare = false,
    changeRefusal,
    mayCreate,
    mayShape,
    level,
    isWorkflowPaused = false,
    levelOfType,
    workflow,
    placeWorkflow,
    showsKey = false,
    lanesBy,
    laneName,
    parentLanes,
    showsLimits = true,
    columnsCarry,
    columnName,
    cardLook,
    fills = false,
  }: Props = $props();
  /** Whether the cards carry their parent and progress: in a place with levels. */
  const withParents = $derived(cardLook !== undefined);
  /** A card's tile where the place has levels: its type's own icon and colour, else its level's (#s5). */
  function tileOf(card: WorkItem): MarkLook | undefined {
    return entryMark(entryTypes.all, card, card.level ? cardLook?.(card.level) : undefined);
  }
  /** The board's read: with each card's progress and parent in another place where it draws them. */
  const boardQuery = $derived(withParents ? { ...query, withParents: true } : query);
  // The collection the cards' keys are read from (ticket.ts).
  const keyedCollection = $derived(containers.find(collectionId));

  /** Whether a card may be carried, ranked or moved: not archived, and the reader's to change. */
  const isMovable = (card: WorkItem) => !isReadOnly && changeRefusal(card) === undefined;
  /** Why a card's mark and state chip are off: a read-only board first, then the reader's role. */
  const stateRefusal = (card: WorkItem) => (isReadOnly ? readOnlyReason : undefined) ?? changeRefusal(card);

  /** The sentence one card shows about the last bulk, or nothing where it was not in it. */
  function bulkNote(itemId: string): string | undefined {
    const result = lastResults?.get(itemId);
    if (!result) return undefined;
    if (outcomeOf(result) === 'applied') return undefined;
    // The server's own sentence wherever it sent one — including for a rollback, whose problem
    // names the operation that caused it. The client's own is the fallback for the shape the
    // schema describes, which carries no problem at all.
    return result.problem
      ? renderProblem(result.problem as never, messages).message
      : t('app.bulk.rolled_back');
  }

  $effect(() => {
    const wanted = collectionId;
    const asked = boardQuery;
    return untrack(() => {
      const stops = [
        buckets.open(wanted),
        items.openBoard(wanted, asked),
        labels.open(wanted),
        // A board grouped by type heads its columns by the types' names, and a card in a place
        // with levels wears its type's mark (`entryMark`), so either reads them.
        ...(asked?.group?.field === 'entry_type' || withParents ? [entryTypes.open()] : []),
      ];
      return () => {
        for (const stop of stops) stop();
      };
    });
  });
  // The lanes by parent are a read of their own, of the same filter.
  $effect(() => {
    const wanted = collectionId;
    const asked = query;
    const field = lanesBy ?? 'parent';
    if (!byParent) return;
    return untrack(() => {
      const stops = [
        items.openLanes(wanted, field, { ...(asked?.filter ? { filter: asked.filter } : {}), ...(asked?.sort ? { sort: asked.sort } : {}) }),
      ];
      return () => {
        for (const stop of stops) stop();
      };
    });
  });

  // Without lanes by parent, a card's parent is named from one read of the parents' heads, of
  // the same filter; laned by parent, from the lanes' own heads.
  $effect(() => {
    const wanted = collectionId;
    const asked = query;
    if (!withParents || (byParent && !byAncestor)) return;
    return untrack(() => items.openParents(wanted, { ...(asked?.filter ? { filter: asked.filter } : {}), ...(asked?.sort ? { sort: asked.sort } : {}) }));
  });

  const groups = $derived(items.boardGroups(collectionId));
  /** Grouped by due date, the week This week ends on and whose calendar decided it. */
  const week = $derived(query?.group?.field === 'due_bucket' ? items.boardWeek(collectionId) : undefined);

  /**
   * The card whose menu should hold focus again once the board has been read back. A card that
   * changed column is a card destroyed in one column and made anew in another, and the browser
   * drops focus to `body` in between, which leaves a keyboard reader at the top of the page
   * after every move. Set by `moveTo`, spent by the effect below the moment the board
   * that arrives holds the card - and only where nothing else took focus meanwhile.
   */
  let refocusId = $state<string | undefined>(undefined);

  $effect(() => {
    const wanted = refocusId;
    void groups;
    if (!wanted) return;
    queueMicrotask(() => {
      const trigger = document.querySelector<HTMLElement>(`[data-card-menu="${wanted}"] button`);
      if (!trigger) return;
      if (document.activeElement === document.body) trigger.focus();
      refocusId = undefined;
    });
  });

  /**
   * Whether this board is the bucket board.
   *
   * It is, unless the reader has grouped by something else — and then the columns are the values
   * the query grouped on rather than the collection's buckets, because a `wip_limit` and a done
   * column are properties of a bucket and mean nothing about a title or a type.
   */
  const isBucketBoard = $derived((query?.group?.field ?? 'bucket_id') === 'bucket_id');
  const isWorkflow = $derived(level === 'WORKFLOW');
  /** *means done* in words on the done column of a list's own given columns alone (#s10d); #s5 draws none. */
  const doneTag = $derived(level === 'COLUMNS' ? t('app.view.columns_means_done') : undefined);

  /** Grouped by state, a column per status of the workflow or Open and Done, each drawn even when empty. */
  const stateField = $derived(query?.group?.field === 'status' && workflow ? 'status' : query?.group?.field === 'is_completed' ? 'is_completed' : undefined);
  const stateColumns = (field: 'status' | 'is_completed') =>
    (field === 'status' ? (workflow?.statuses ?? []).map((status) => ({ id: status.key, name: statusName(status.key) })) : [
      { id: 'false', name: t('app.view.open') },
      { id: 'true', name: t('app.view.done') },
    ]).map((each) => ({ ...each, wip_limit: null, is_done_bucket: false, version: 0, statuses: [] as string[] }));
  /** A state column's tone: the status's category, else Open as information and Done as success. */
  function stateTone(key: string) {
    if (stateField === 'is_completed') return key === 'true' ? 'success' : 'info';
    return groupTone(workflow?.statuses.find((each) => each.key === key)?.category) ?? 'neutral';
  }

  const columns = $derived(
    isBucketBoard
      ? buckets.of(collectionId)
      : stateField
        ? stateColumns(stateField)
        : // A column per value the result came back grouped by, named by the value itself: the
        // grouping field is the installation's and this client has no vocabulary for its values -
        // except a type, whose key the workspace names (S-03), as the list names it, and a parent,
        // which the group's head names.
        groups
          .filter((group) => group.key !== null)
          .map((group) => ({
            id: group.key as string,
            name: query?.group?.field === 'entry_type'
              ? typeNameOf(entryTypes.all, group.key as string, (level) => t('app.entry_types.level', { level }))
              : group.key === UNAVAILABLE && query?.group?.field === 'parent'
                ? t('app.view.not_available')
                : (group.head?.title ?? columnName?.(group.key as string) ?? (group.key as string)),
            wip_limit: null,
            is_done_bucket: false,
            version: 0,
            statuses: [] as string[],
          })),
  );

  /** A status's name in the workflow, its key where the workflow does not name it. */
  function statusName(key: string): string {
    const status = workflow?.statuses.find((each) => each.key === key);
    return status ? statusLabel(status, t) : key;
  }
  /** A lane's parent's status: the cards' workflow first, else the one its own type runs here. */
  function headStatus(key: string): { readonly name: string; readonly category: string | undefined } {
    const status = workflow?.statuses.find((each) => each.key === key) ?? placeWorkflow?.statuses.find((each) => each.key === key);
    return { name: status ? statusLabel(status, t) : key, category: status?.category };
  }
  /** How the card's state chip names a column, a status and a step - the list row's words. */
  const chipNames = $derived({
    get noColumn() { return t('app.board.unmapped'); },
    statusName,
    stepName: (_key: string, name: string | null | undefined, to: string) => name ?? statusName(to),
    paused: isWorkflowPaused ? { label: t('app.entries.workflow_paused'), reason: t('app.entries.workflow_paused_reason') } : undefined,
  });
  /** The statuses no column shows (*Ohne Spalte*), folded, never hidden (build-plan §5). */
  const unmapped = $derived(isWorkflow && isBucketBoard ? unmappedStatuses(columns, workflow?.statuses.map((each) => each.key) ?? []) : []);

  /** The folded columns the reader opened, by key; the done column and *Ohne Spalte* start folded. */
  let unfolded = $state<Record<string, boolean>>({});
  const isFoldedColumn = (key: string, isDone: boolean) =>
    !unfolded[key] && !isOneColumn && (isDone || key === NO_COLUMN);

  /**
   * The columns a carried card may not enter, with the server's reason code (build-plan §5): read
   * from the card's steps when the drag starts, so the target dims while dragging. The server still
   * answers the drop itself.
   */
  let carriedSteps = $state<Pick<EntrySteps, 'status' | 'steps' | 'blocked'> | undefined>(undefined);
  let carriedFrom = $state<string | undefined>(undefined);
  /** The carried card's own level: the one `moveTo` writes by, so the refusals follow the same rule. */
  let carriedLevel = $state<StateMode | undefined>(undefined);
  let stopCarried: (() => void) | undefined;
  function carry(card: WorkItem | undefined, from: string) {
    stopCarried?.();
    stopCarried = undefined;
    carriedSteps = undefined;
    carriedFrom = card ? from : undefined;
    carriedLevel = card ? levelOfCard(card) : undefined;
    if (card && carriedLevel === 'WORKFLOW' && !isWorkflowPaused) {
      stopCarried = workflows.steps(card.id, (state) => {
        if (state.status === 'ready') carriedSteps = state.data;
      });
    }
  }
  const refusals = $derived(
    carriedFrom === undefined || !isBucketBoard ? new Map<string, string>() : columnRefusals(carriedLevel, columns, unmapped, carriedSteps, carriedFrom),
  );
  $effect(() => () => stopCarried?.());

  const boardState = $derived(items.stateOf(`board:${collectionId}`));
  const failure = $derived(
    boardState?.status === 'failed' ? renderProblem(boardState.error, messages) : undefined,
  );

  /** The cards of one column, from the group whose key is that bucket. */
  /**
   * Below `medium` the board shows one column at a time (ADR-0061 decision 4), the columns as a
   * strip above it: a tap or a swipe switches. The strip is `ViewSwitcher` - one subject, several
   * renderings - and each column keeps its own head with its own actions. Moving a card between
   * columns is the card's menu, which it has (SC 2.5.7). The strip lists every column that would be
   * drawn, the entries with no column included where there are any.
   */
  /** The column the reader chose; `undefined` until they chose one, and then the first is shown. */
  let shownColumn = $state<string | null | undefined>(undefined);
  const strip = $derived<readonly { id: string | null; label: string; count: number }[]>(
    [...columns, null]
      .filter((bucket) => bucket !== null || cardsOf(null).length > 0)
      .map((bucket) => ({ id: bucket?.id ?? null, label: bucket?.name ?? noColumnName, count: countOf(bucket?.id ?? null) ?? cardsOf(bucket?.id ?? null).length })),
  );
  const stripViews = $derived<View[]>(strip.map((column) => ({ id: column.id ?? 'none', label: t('app.board.column_with_count', { name: column.label, count: String(column.count) }) })));
  const shownKey = $derived(
    shownColumn !== undefined && strip.some((column) => (column.id ?? 'none') === (shownColumn ?? 'none'))
      ? (shownColumn ?? 'none')
      : (strip[0]?.id ?? 'none'),
  );
  const isOneColumn = $derived(viewport.isCompact);
  /** The entries no column shows stand in *Ohne Spalte*, last and folded (build-plan §5). */
  /** The column of the entries without a value: by the grouping's own words (#s10c 3). */
  const NO_VALUE: Record<string, string> = {
    assignee_id: 'app.board.no_one', labels: 'app.view.no_label', entry_type: 'app.list.type_none', parent: 'app.view.no_parent',
  };
  const noColumnName = $derived(
    isBucketBoard ? t('app.board.unmapped') : t(NO_VALUE[query?.group?.field ?? ''] ?? 'app.board.lane_none'),
  );

  function showColumn(key: string) {
    shownColumn = key === 'none' ? null : key;
  }

  /** A swipe across the board switches columns: a horizontal move that is more than a nudge. */
  let swipeStart: { x: number; y: number } | null = null;
  function onSwipeStart(event: TouchEvent) {
    const touch = event.touches[0];
    swipeStart = touch ? { x: touch.clientX, y: touch.clientY } : null;
  }
  function onSwipeEnd(event: TouchEvent) {
    const touch = event.changedTouches[0];
    if (!swipeStart || !touch || !isOneColumn) return;
    const dx = touch.clientX - swipeStart.x;
    const dy = touch.clientY - swipeStart.y;
    swipeStart = null;
    // Far enough sideways, and more sideways than down: a scroll is not a swipe (`swipe.ts`, the
    // rule the list's rows read too).
    if (!isSwipe(dx, dy, swipeThreshold(board))) return;
    const index = strip.findIndex((column) => (column.id ?? 'none') === shownKey);
    const dir = board !== null && getComputedStyle(board).direction === 'rtl' ? -1 : 1;
    const next = strip[index + (dx < 0 ? dir : -dir)];
    if (next) showColumn(next.id ?? 'none');
  }
  // Listened for in an effect rather than bound on the element: a `<div>` with a touch handler is
  // a static element with an interaction, and the a11y lint is right to say so. A swipe is a
  // pointer convenience over the strip, which is the control; nothing is reachable by it alone.
  $effect(() => {
    const element = board;
    if (!element) return;
    element.addEventListener('touchstart', onSwipeStart, { passive: true });
    element.addEventListener('touchend', onSwipeEnd, { passive: true });
    return () => {
      element.removeEventListener('touchstart', onSwipeStart);
      element.removeEventListener('touchend', onSwipeEnd);
    };
  });
  /** Laned by parent: the lanes are the server's groups, not values read off the cards. */
  const byParent = $derived((lanesBy === 'parent' || (lanesBy?.startsWith('ancestor.') ?? false)) && parentLanes !== undefined);
  /** Laned by a level further up: a card's parent is not its lane's head, and no drop writes one. */
  const byAncestor = $derived(byParent && parentLanes?.betweenLook !== undefined);
  const laneGroups = $derived(byParent ? items.boardLanes(collectionId) : []);
  const parentHeads = $derived(
    !withParents ? undefined
      : byParent && !byAncestor ? { groups: laneGroups, isComplete: items.boardLanesComplete(collectionId) }
        : items.boardParents(collectionId),
  );
  /** A card's children done and in all, where it has children and the board draws them. */
  const progressOf = (card: WorkItem) => (withParents && card.progress && card.progress.total > 0 ? card.progress : undefined);
  /** The lane each card was answered in; '' is the lane without a parent. */
  const laneByCard = $derived(new Map(laneGroups.flatMap((group) => group.data.map((row) => [row.id, group.key ?? ''] as const))));
  /** A card's lane: the group it was answered in, else its parent; a value of the lanes' field otherwise. */
  function laneOfCard(card: WorkItem): string {
    if (byParent) return laneByCard.get(card.id) ?? (byAncestor ? '' : (card.parent_id ?? ''));
    return lanesBy ? laneOf(card, lanesBy) : '';
  }
  /** The lanes in the server's order by parent, else in the order their first card stands, the cards without a value last. */
  const laneKeys = $derived.by(() => {
    if (!lanesBy) return [''];
    if (byParent) return laneGroups.length > 0 ? laneGroups.map((group) => group.key ?? '') : [''];
    void groups;
    const all = [null, ...columns].flatMap((bucket) => items.columnCards(collectionId, bucket?.id ?? null));
    const found = lanesOf(all, lanesBy);
    return found.length > 0 ? found : [''];
  });
  /**
   * The field a drop on another column writes (`:drop-on-group`, UC-WRK-50 check 3), or nothing
   * where the board's grouping is one no drop writes.
   */
  const dropField = $derived.by(() => {
    const field = query?.group?.field;
    if (isBucketBoard || field === undefined) return undefined;
    return ['is_completed', 'assignee_id', 'labels', 'due_bucket', 'entry_type', 'parent'].includes(field) || field.startsWith('custom_fields.') ? field : undefined;
  });
  /** Groups no card can be dropped on, whatever the grouping (`board.drop_not_writable`). */
  const CLOSED_GROUPS = new Set(['OVERDUE', 'LATER', 'UNAVAILABLE']);
  /** Why a carried card may not enter a column of a grouping other than the buckets, in words. */
  function groupRefusal(column: string): string | undefined {
    if (isBucketBoard || carriedFrom === undefined || carriedFrom === column) return undefined;
    if (dropField !== undefined && !CLOSED_GROUPS.has(column)) return undefined;
    return t('board.drop_not_writable', { group: CLOSED_GROUPS.has(column) ? column : 'other' });
  }
  /**
   * Writes the group a card was dropped on through the entry's own operation; the server's
   * refusal stands over the board in its words.
   */
  async function moveToGroup(card: WorkItem, from: string, to: string): Promise<WorkItem | undefined> {
    writeFailure = undefined;
    if (dropField === undefined) return undefined;
    try {
      const moved = await items.dropOnGroup(card.id, dropField, from === 'none' ? null : from, to === 'none' ? null : to, card.version);
      announcer.say(t('app.board.moved_to_lane', { title: card.title, lane: columns.find((each) => each.id === to)?.name ?? noColumnName }));
      return moved;
    } catch (error) {
      writeFailure = renderProblem(error as never, messages);
      return undefined;
    }
  }

  /** Heads once above rows of cells: in lanes, and on a board of another level (#s5, #s6e). */
  /** Lanes, and a board grouped by a field, draw the heads once above one row of cells (#s5, #s6e, #s10c). */
  const isSplit = $derived(Boolean(lanesBy) || !isBucketBoard);
  /** The columns drawn: every bucket, the column-less one once a card has no column; on a phone the one the strip chose. */
  const shownBuckets = $derived(
    [...columns, null].filter((bucket) => (bucket !== null || cardsOf(null).length > 0 || unmapped.length > 0) && (!isOneColumn || (bucket?.id ?? NO_COLUMN) === shownKey)),
  );
  /**
   * The columns of the rows drawn only on a split board (in lanes, or grouped by a field): none
   * where it is gone. Svelte can reconcile such a row once more after the switch to the plain
   * board, with columns it never drew there, and throws (known-traps.md, "Clients"); empty, the
   * row is taken away.
   */
  const headBuckets = $derived(isSplit ? shownBuckets : []);
  /** The same for a folded lane's counts, drawn only in lanes by parent. */
  const foldBuckets = $derived(byParent ? shownBuckets : []);
  /** A lane as it reads: its parent, *Not available* and *Without <level>*, else its value's name. */
  function laneTitle(lane: string): string {
    if (byParent) return parentLaneName(lane);
    return lane === '' ? t('app.board.lane_none') : (laneName?.(lane) ?? lane);
  }
  /** The cards read so far in every column, by id. */
  const readIds = $derived(new Set([null, ...columns].flatMap((bucket) => cardsOf(bucket?.id ?? null)).map((card) => card.id)));
  /** Whether a lane may hold entries not read yet (`laneMayHoldMore`). */
  function laneMayHaveMore(lane: string): boolean {
    return laneMayHoldMore(laneGroups.find((each) => (each.key ?? '') === lane), readIds);
  }
  /** Whether a column drawn has cards after the ones read: a lane by a field may hold some of them. */
  const isAnyColumnPartial = $derived(shownBuckets.some((bucket) => items.columnHasMore(collectionId, bucket?.id ?? null)));
  function entriesOfLane(lane: string): number {
    if (!lanesBy) return 0;
    return [null, ...columns].flatMap((bucket) => cardsOf(bucket?.id ?? null)).filter((card) => laneOfCard(card) === lane).length;
  }
  let isLoadingLanes = $state(false);
  let lanesFailed = $state(false);
  async function loadMoreLanes() {
    if (isLoadingLanes) return;
    isLoadingLanes = true;
    lanesFailed = false;
    try {
      await items.loadMoreLanes(collectionId);
    } catch {
      lanesFailed = true;
    } finally {
      isLoadingLanes = false;
    }
  }
  /** The lanes the reader folded, by key, as this device keeps them (design-system.md §11.10). */
  let foldedLanes = $state<Record<string, boolean>>(untrack(() => foldedLanesOf(deviceStore(), actor.account?.id, collectionId)));
  function foldLanes(next: Record<string, boolean>) {
    foldedLanes = next;
    rememberFoldedLanes(deviceStore(), actor.account?.id, collectionId, next);
  }
  /** Whether every lane is folded: the one control then shows them all again. */
  const isEveryLaneFolded = $derived(laneKeys.every((lane) => foldedLanes[lane]));
  /** The name a lane by parent goes by: the parent's title, *Not available* or *Without <level>*. */
  function parentLaneName(lane: string): string {
    const head = laneGroups.find((group) => (group.key ?? '') === lane)?.head;
    if (head?.available && head.title) return head.title;
    return lane === UNAVAILABLE ? t('app.view.not_available') : t('app.view.without_level', { level: parentLanes?.parentLook?.name ?? '' });
  }
  const UNAVAILABLE = 'UNAVAILABLE';
  /**
   * A drop zone is a column, in lanes a column of one lane: `column|lane`. A card's `data-zone`
   * names the zone it stands in, so a drag measures and ranks among the cards of that lane.
   */
  const SEP = '|';
  const zoneOf = (column: string, lane: string) => (lanesBy ? `${column}${SEP}${lane}` : column);
  function partsOf(zone: string): { column: string; lane: string } {
    const at = zone.indexOf(SEP);
    return at < 0 ? { column: zone, lane: '' } : { column: zone.slice(0, at), lane: zone.slice(at + 1) };
  }
  /** The cards of one zone in drawn order. */
  function zoneCards(zone: string): readonly WorkItem[] {
    const { column, lane } = partsOf(zone);
    const cards = cardsOf(column === NO_COLUMN ? null : column);
    return lanesBy ? cards.filter((card) => laneOfCard(card) === lane) : cards;
  }
  /** Why a carried card may not enter a lane by parent: one whose parent the reader may not read. */
  const laneRefusal = (lane: string) =>
    byAncestor ? t('app.board.lane_ancestor', { level: parentLanes?.shownLook?.name ?? '', parent: parentLanes?.betweenLook?.name ?? '', lanes: parentLanes?.parentLook?.name ?? '' })
      : byParent && lane === UNAVAILABLE ? t('app.board.lane_unavailable', { level: parentLanes?.shownLook?.name ?? '' }) : undefined;
  let carriedLane = $state<string | undefined>(undefined);

  /**
   * Puts a card under another lane's parent (`:drop-on-group`, `field: parent`), then into the
   * column it was dropped in where that differs too. A refusal names the level and the lane.
   */
  async function moveToLane(card: WorkItem, from: string, to: string, bucketId: string | null | undefined): Promise<WorkItem | undefined> {
    writeFailure = undefined;
    const refused = laneRefusal(to);
    if (refused) {
      writeFailure = { message: refused } as ReturnType<typeof renderProblem>;
      return undefined;
    }
    let moved: WorkItem;
    try {
      moved = await items.dropOnGroup(card.id, 'parent', from === '' ? null : from, to === '' ? null : to, card.version);
    } catch (error) {
      const reason = renderProblem(error as never, messages).message;
      writeFailure = { message: t('app.board.lane_refused', { level: parentLanes?.shownLook?.name ?? '', lane: parentLaneName(to), reason }) } as ReturnType<typeof renderProblem>;
      return undefined;
    }
    announcer.say(t('app.board.moved_to_lane', { title: card.title, lane: parentLaneName(to) }));
    refocusId = card.id;
    if (bucketId !== undefined) return moveTo(moved, bucketId);
    return moved;
  }

  function cardsOf(bucketId: string | null): readonly WorkItem[] {
    void groups;
    return items.columnCards(collectionId, bucketId);
  }

  /** The columns reading their next cards, and the ones whose next cards did not arrive. */
  let columnsLoading = $state<Record<string, boolean>>({});
  let columnsFailed = $state<Record<string, boolean>>({});

  async function loadMoreOf(bucketId: string | null) {
    const at = bucketId ?? 'none';
    if (columnsLoading[at]) return;
    columnsLoading = { ...columnsLoading, [at]: true };
    columnsFailed = { ...columnsFailed, [at]: false };
    try {
      await items.loadMoreColumn(collectionId, bucketId);
    } catch {
      columnsFailed = { ...columnsFailed, [at]: true };
    } finally {
      columnsLoading = { ...columnsLoading, [at]: false };
    }
  }

  function countOf(bucketId: string | null): number | null {
    return groups.find((group) => group.key === bucketId)?.count ?? null;
  }

  /**
   * Every card on the board, column by column and in the order each column draws them.
   *
   * A range therefore runs *through the board as it is read* — down a column and on into the next
   * — rather than through one column alone, which is what somebody shift-clicking across two
   * columns means. Cards that have left the board leave the selection with them.
   */
  const visibleIds = $derived(
    columns.flatMap((column) => cardsOf(column.id).map((card) => card.id)).concat(
      cardsOf(null).map((card) => card.id),
    ),
  );

  $effect(() => {
    selection.keepVisible(visibleIds);
  });

  const available = $derived(labels.of(collectionId));

  let writeFailure = $state<ReturnType<typeof renderProblem> | undefined>(undefined);

  /** The moment standing: on the card that was completed, whichever tier. */
  const moment = $derived(celebration.current);
  $effect(() => () => celebration.dismiss());

  // Managing the columns themselves. `buckets` has `create`, `update`, `remove` and `reorder`,
  // and without this a collection's board could only be set up outside the application -
  // including `wip_limit` and `is_done_bucket`, both of which this board reads and
  // acts on.
  let editing = $state<Bucket | undefined>(undefined);
  let isEditingColumn = $state(false);
  let deleting = $state<Bucket | undefined>(undefined);
  let isDeletingColumn = $state(false);

  function editColumn(bucket: Bucket | undefined) {
    editing = bucket;
    isEditingColumn = true;
  }

  const COLUMN_ACTIONS = [
    { id: 'edit', label: 'app.board.edit_column' },
    { id: 'delete', label: 'app.board.delete_column', isDestructive: true },
  ];

  // By identifier rather than by the column object: a board grouped by anything but a bucket has
  // synthesised columns that are not buckets, and looking the real one up here is what makes it
  // impossible to act on one of those rather than merely unlikely.
  function choseForColumn(bucketId: string, id: string) {
    const column = buckets.of(collectionId).find((each) => each.id === bucketId);
    if (!column) return;
    if (id === 'edit') {
      editColumn(column);
      return;
    }
    deleting = column;
    successor = undefined;
    isDeletingColumn = true;
  }

  /**
   * Which column means done once the done column goes (build-plan §5): asked only when the server
   * refuses the delete without one (`buckets.done_successor_required`), its suggestion preselected.
   */
  let successor = $state<string | undefined>(undefined);
  async function deleteColumn() {
    if (!deleting) return;
    writeFailure = undefined;
    try {
      await buckets.remove(collectionId, deleting.id, deleting.version, successor);
      announcer.say(t('app.buckets.removed_announced'));
      isDeletingColumn = false;
    } catch (error) {
      const failed = error as { detailCode?: string; params?: Readonly<Record<string, string>> };
      if (failed.detailCode === 'buckets.done_successor_required' && successor === undefined) {
        successor = failed.params?.suggested_bucket_id ?? columns.find((each) => each.id !== deleting?.id)?.id;
        return;
      }
      writeFailure = renderProblem(error as never, messages);
    }
  }

  /** A card's own level: its entry type's where that differs from the tasks'. */
  const levelOfCard = (card: WorkItem) => (card.entry_type ? levelOfType?.(card.entry_type, card.level, card.type)?.mode : undefined) ?? level;

  /**
   * Moves a card into a column (build-plan §5). Where no workflow runs (L1) it is the base
   * product's column write, `PATCH bucket_id` - the server completes into the done column and
   * reopens out of it, and it works with the Workflows module off, which refuses `:drop`
   * (UC-FLW-06 check 5). Under a workflow (L2) it is `:drop`: the one step that reaches the column,
   * or the steps to choose among, which opens the picker and writes nothing until one is chosen.
   * A refusal is the server's code, said in words.
   */
  async function moveTo(item: WorkItem, bucketId: string | null, step?: string): Promise<WorkItem | undefined> {
    writeFailure = undefined;
    const target = columns.find((column) => column.id === bucketId);
    // A limit is advice: the move goes ahead, and is announced as going over it (UC-WRK-31 check 3).
    const isOverLimit =
      item.bucket_id !== bucketId && goesOverLimit(target?.wip_limit, countOf(bucketId), cardsOf(bucketId).length);
    // A paused workflow still decides where its entries stand, and its steps are the module's.
    if (isWorkflowPaused && levelOfCard(item) === 'WORKFLOW') {
      writeFailure = { message: t('app.entries.workflow_paused_board') } as ReturnType<typeof renderProblem>;
      return undefined;
    }
    try {
      const answer: DropAnswer = levelOfCard(item) === 'WORKFLOW'
        ? await items.drop(item.id, bucketId, item.version, step)
        : { outcome: 'MOVED', steps: [], item: await items.setBucket(item.id, bucketId, item.version) };
      if (answer.outcome === 'CHOOSE') {
        choosing = { item, bucketId, steps: answer.steps };
        return undefined;
      }
      const moved = answer.item;
      if (moved.completion?.is_completed && !item.completion?.is_completed) void celebration.celebrate(moved);
      announcer.say(
        t(isOverLimit ? 'app.board.moved_over_limit' : 'app.board.moved', {
          title: item.title,
          name: target?.name ?? noColumnName,
          limit: String(target?.wip_limit ?? ''),
        }),
      );
      refocusId = item.id;
      // The card as it now stands, version included: a drag ranks it straight afterwards.
      return moved;
    } catch (error) {
      writeFailure = renderProblem(error as never, messages);
      return undefined;
    }
  }

  /** A drop several steps reach: the steps to choose among, until one is chosen or the picker closes. */
  let choosing = $state<{ item: WorkItem; bucketId: string | null; steps: DropAnswer['steps'] } | undefined>(undefined);
  async function chooseStep(step: string) {
    const asked = choosing;
    choosing = undefined;
    if (asked) await moveTo(asked.item, asked.bucketId, step);
  }

  /**
   * Ranks a card within its column.
   *
   * **A column is not a level.** The level `:reorder` moves an entry within is the collection's
   * top level, and a column is that level seen through one bucket — so the neighbour named here is
   * the next card *in the column*, which is a position in the level and lands the card where the
   * reader watched it go. Naming the next entry of the level instead would put the card in front
   * of one it cannot see.
   *
   * The same call the list makes, from the same arithmetic, with an `Idempotency-Key` per intent.
   */
  async function rank(card: WorkItem, cards: readonly WorkItem[], command: RankCommand) {
    const index = cards.findIndex((each) => each.id === card.id);
    const target = rankTarget(command, index, cards.length);
    if (target === null) return;
    await rankTo(card, cards, target);
  }

  /** The call itself, once something — a command, a key or a drag — has named the position. */
  async function rankTo(card: WorkItem, cards: readonly WorkItem[], target: number) {
    writeFailure = undefined;
    try {
      await items.reorder(
        card.id,
        anchorFor(cards, card.id, target),
        card.version,
        crypto.randomUUID(),
      );
      announcer.say(
        t('app.rank.announced', {
          title: card.title,
          position: target + 1,
          count: cards.length,
        }),
      );
    } catch (error) {
      writeFailure = renderProblem(error as never, messages);
    }
  }

  /**
   * A card's menu: the one every surface draws (UC-WRK-28 check 1), ranked within its column, and
   * after the moves the columns - but only where a column is a **bucket**. Grouping by something
   * else makes the columns values rather than places, and "move this entry into `WORK_PACKAGE`" is
   * not an offer: a type is a property of the entry, not a column it can be put in.
   */
  function menuItems(card: WorkItem, cards: readonly WorkItem[]) {
    const level = actions?.levelOf(card, cards);
    return entryMenu(
      {
        sendsLinks: platform.sendLink !== undefined,
        surface: 'board',
        item: {
          title: card.title,
          isCompleted: card.completion?.is_completed ?? false,
          hasDue: Boolean(card.due_at),
        },
        archival: archivalOfItem(card, false),
        isCollectionReadOnly: isReadOnly,
        mayChange: changeRefusal(card) === undefined,
        mayCreate,
        mayShare,
        carries: (capability) => supports(card.type, capability).status === 'permitted',
        level: level && { ...level, outReason: level.outReason },
        // *Move to* every other column - the keyboard's and the long press's way across the board
        // (WCAG 2.5.7). *Ohne Spalte* only where it is a place: at L2, or where the card has no
        // column yet; at L1 an entry stands in a column (`board.column_required`).
        extras: dropField !== undefined
          ? [...columns, ...(cardsOf(null).length > 0 ? [null] : [])]
              .filter((target) => !CLOSED_GROUPS.has(target?.id ?? '') && !cardsOf(target?.id ?? null).some((each) => each.id === card.id))
              .map((target) => ({ id: `group:${target?.id ?? 'none'}`, label: t('app.board.move_to', { title: card.title, name: target?.name ?? noColumnName }) }))
          : isBucketBoard
          ? [...columns, ...(isWorkflow ? [null] : [])]
              .filter((target) => (target?.id ?? null) !== (card.bucket_id ?? null))
              .map((target) => ({
                id: `bucket:${target?.id ?? NO_COLUMN}`,
                label: t('app.board.move_to', { title: card.title, name: target?.name ?? noColumnName }),
              }))
          : [],
      },
      t,
    );
  }

  /** The menus of the cards, so a right click, a key or a long press can open one. */
  const menus = $state<Record<string, EntryMenu | undefined>>({});
  /** Each card's state chip, whose menu ↓ on the mark beside it opens. */
  const chips = $state<Record<string, StateChip | undefined>>({});
  let actions = $state<EntryActions | undefined>(undefined);

  function chose(card: WorkItem, cards: readonly WorkItem[], id: string) {
    if (id === 'select') {
      selection.pick(visibleIds, card.id);
      return;
    }
    if (id === 'open' && !onopen) {
      onnavigate?.(`/items/${card.id}`);
      return;
    }
    // Ranked within the column, which is a position in the level the reader can see.
    if (id === 'up' || id === 'down' || id === 'top' || id === 'bottom') {
      void rank(card, cards, id);
      return;
    }
    if (id.startsWith('group:')) {
      const from = [...columns.map((each) => each.id), 'none'].find((key) => cardsOf(key === 'none' ? null : key).some((each) => each.id === card.id)) ?? 'none';
      void moveToGroup(card, from, id.slice('group:'.length));
      return;
    }
    if (id.startsWith('bucket:')) {
      const bucketId = id.slice('bucket:'.length);
      void moveTo(card, bucketId === 'none' ? null : bucketId);
      return;
    }
    void actions?.run(card, id, cards);
  }

  /**
   * The pointer path, and the one surface where a drag may leave the list it started in.
   *
   * A card carried into another column is a **column change and a rank change**, and the board
   * already had a call for the first: the same `PATCH bucket_id` the menu makes, with everything
   * that hangs off it — the done column still completes the card, because that reaction is this
   * client's rather than the server's. Then the rank, so the card lands where the reader dropped
   * it rather than at the end of the column they dropped it into.
   *
   * Two writes again, and not atomic, for the reason `moveTo` records: if the second fails the
   * card has still changed column, which is the larger half of what was asked for and is the
   * honest outcome rather than a rollback that hides it.
   */
  const drag = createDrag({
    // The card is the handle (ADR-0063 decision 11). A board is the one surface where moving the
    // thing *is* what it is for, and the 14 × 22 px grip beside it was an affordance nobody found:
    // the gesture always worked, and nothing said so.
    handle: '[data-card]',
    start: (grip) => {
      const held = grip.closest('[data-card]');
      const cardId = held?.getAttribute('data-card');
      const zone = held?.getAttribute('data-zone') ?? 'none';
      const cards = zoneCards(zone);
      const index = cards.findIndex((each) => each.id === cardId);
      const card = cards[index];
      if (!cardId || index < 0 || !card || !isMovable(card)) return null;
      carry(card, partsOf(zone).column);
      carriedLane = partsOf(zone).lane;
      return { id: cardId, index, level: { key: zone, elements: elementsOf(zone) } };
    },
    // Which column the pointer is over. Hit-tested rather than a rectangle kept from the start of
    // the gesture: a board scrolls sideways while a card is being carried across it. Every element
    // at the point, so a column under a stuck head still takes the drop.
    levelAt: ({ x, y }) => {
      const zone = document.elementsFromPoint(x, y).map((element) => element.closest('[data-column-zone]')).find((each) => each !== null);
      const key = zone?.getAttribute('data-column-zone');
      return key === null || key === undefined ? null : { key, elements: elementsOf(key) };
    },
    ondrop: ({ id, to, levelKey }) => {
      const from = board?.querySelector(`[data-card="${id}"]`)?.getAttribute('data-zone') ?? 'none';
      const card = zoneCards(from).find((each) => each.id === id);
      const source = partsOf(from);
      const target = partsOf(levelKey);
      // Read before the carry ends: ending it empties the refusals.
      const refused = source.column === target.column ? undefined : (refusals.has(target.column) ? t(refusals.get(target.column) ?? '') : groupRefusal(target.column));
      carry(undefined, NO_COLUMN);
      carriedLane = undefined;
      if (card) void drop(card, from, levelKey, to, refused);
    },
    // A finger held still on a card and lifted asks for its menu (ADR-0088); one that moves drags.
    onhold: (id) => menus[id]?.open(0),
  });

  /** The card elements of one zone, in drawn order, for the measuring. */
  function elementsOf(zone: string): HTMLElement[] {
    return [...(board?.querySelectorAll<HTMLElement>(`[data-zone="${zone}"]`) ?? [])];
  }

  async function drop(card: WorkItem, fromZone: string, toZone: string, position: number, refused: string | undefined) {
    const { column: from, lane: fromLane } = partsOf(fromZone);
    const { column: to, lane: toLane } = partsOf(toZone);
    // Across columns is a column change only where a column is a bucket. On any other grouping the
    // drag ranks within the column it was dropped in and changes nothing else, because the value
    // it was grouped by is not a place an entry can be put.
    // A column that refuses says so while the card is carried, and nothing is written.
    if (refused) {
      writeFailure = { message: refused } as ReturnType<typeof renderProblem>;
      return;
    }
    // Another lane by parent puts the card under that lane's parent first (UC-WRK-50 check 3).
    if (byParent && fromLane !== toLane) {
      const cards = zoneCards(toZone);
      const moved = await moveToLane(card, fromLane, toLane, isBucketBoard && from !== to ? (to === 'none' ? null : to) : undefined);
      if (!moved) return;
      await items.reorder(card.id, anchorFor(cards, card.id, position), moved.version, crypto.randomUUID());
      return;
    }
    // Another group of a field a drop writes takes the card there first (UC-WRK-50 check 3).
    if (!isBucketBoard && dropField !== undefined && from !== to) {
      const cards = cardsOf(to === 'none' ? null : to);
      const moved = await moveToGroup(card, from, to);
      if (!moved) return;
      await items.reorder(card.id, anchorFor(cards, card.id, position), moved.version, crypto.randomUUID());
      return;
    }
    if (!isBucketBoard) {
      await rankTo(card, byParent ? zoneCards(toZone) : cardsOf(to === 'none' ? null : to), position);
      return;
    }
    const bucketId = to === 'none' ? null : to;
    // The destination's cards **as the reader saw them**, taken before anything is written. The
    // board re-reads after a write, and reading it again afterwards would rank the card against a
    // list that arrived later than the gesture it is answering. Laned by parent, a card ranks
    // among its lane's: its siblings.
    const cards = byParent ? zoneCards(toZone) : cardsOf(bucketId);

    if (from === to) {
      await rankTo(card, cards, position);
      return;
    }

    const moved = await moveTo(card, bucketId);
    if (!moved) return;
    await items.reorder(
      card.id,
      anchorFor(cards, card.id, position),
      moved.version,
      crypto.randomUUID(),
    );
  }

  $effect(() => {
    const node = board;
    return node ? drag.attach(node) : undefined;
  });

  /**
   * The keyboard shortcuts, listened for on the board rather than bound in the markup — a `<div>`
   * with an `onkeydown` is a static element with an interaction, and Svelte is right to warn.
   *
   * `data-card` is how a press finds its way back from the focused control to the card, and
   * `data-column` says which column's cards it is ranked among.
   */
  let board = $state<HTMLElement | null>(null);

  /** Whether columns lie past the board's start and end edge, for the shadows that say so. */
  let edges = $state({ start: false, end: false });
  /** The row of the columns' heads, which a lane's head stands under while the board scrolls. */
  let heads = $state<HTMLElement | null>(null);
  /**
   * Measured, not designed: the heads' and a lane head's height and the board's visible width, for
   * the sticky lane heads and the room a focused card keeps below them.
   */
  let sticky = $state<{ readonly heads: string; readonly lane: string; readonly view: string; readonly isScrolled: boolean } | undefined>(undefined);

  // Runs on every scroll: each is written only when it changed, so a scroll that changes nothing
  // re-runs nothing that reads them.
  function measureEdges() {
    const laneHead = board?.querySelector<HTMLElement>('.parent-lane, .lane-head');
    const next = fills && board ? { heads: `${heads?.offsetHeight ?? 0}px`, lane: `${laneHead?.offsetHeight ?? 0}px`, view: `${board.clientWidth}px`, isScrolled: board.scrollTop > 0 } : undefined;
    if (next?.heads !== sticky?.heads || next?.lane !== sticky?.lane || next?.view !== sticky?.view || next?.isScrolled !== sticky?.isScrolled) sticky = next;
    let start = false;
    let end = false;
    if (board && !isOneColumn) {
      // `scrollLeft` runs negative from zero in a right-to-left board, so its size is what counts.
      const travelled = Math.abs(board.scrollLeft);
      const room = board.scrollWidth - board.clientWidth;
      start = travelled > 1;
      end = room - travelled > 1;
    }
    if (start !== edges.start || end !== edges.end) edges = { start, end };
  }

  $effect(() => {
    if (!board) return;
    const watched = board;
    const observer = new ResizeObserver(measureEdges);
    observer.observe(watched);
    for (const child of watched.children) observer.observe(child);
    if (heads) observer.observe(heads);
    measureEdges();
    return () => observer.disconnect();
  });

  /**
   * Where the carried card came from and how much room it takes, read once when the drag begins:
   * the cards it passes slide aside by that much, so the landing place is a real gap and nothing is
   * drawn over anything (design-system.md §11.9).
   */
  let dragOrigin = $state<{ key: string; index: number } | null>(null);
  let dragGap = $state<string | undefined>(undefined);
  /**
   * Where the carried card's copy starts, in the viewport: the copy is what follows the pointer,
   * above every column, because a column scrolls its cards and so clips anything inside it that
   * moves out of it (design-system.md §11.9). The card itself keeps its slot, unseen.
   */
  let ghost = $state<{ readonly card: WorkItem; readonly start: string; readonly top: string; readonly width: string } | null>(null);
  $effect(() => {
    const id = drag.id;
    if (id === null) {
      untrack(() => carry(undefined, NO_COLUMN));
      dragOrigin = null;
      dragGap = undefined;
      ghost = null;
      return;
    }
    untrack(() => {
      const element = board?.querySelector<HTMLElement>(`[data-card="${id}"]`);
      const card = [...columns.map((column) => column.id), null].flatMap((key) => cardsOf(key)).find((each) => each.id === id);
      if (element && card) {
        const box = element.getBoundingClientRect();
        const isRtl = getComputedStyle(element).direction === 'rtl';
        // Measured, not designed: the card's own place on the screen when it was picked up, from
        // the start of the line - the right edge in a right-to-left document.
        // design-system-lint-ignore: a measured box is physical; the start edge is worked out from it.
        ghost = { card, start: `${isRtl ? innerWidth - box.right : box.left}px`, top: `${box.top}px`, width: `${box.width}px` };
      }
      const key = element?.getAttribute('data-column') ?? 'none';
      dragOrigin = { key, index: cardsOf(key === 'none' ? null : key).findIndex((each) => each.id === id) };
      const parent = element?.parentElement;
      const rowGap = parent ? Number.parseFloat(getComputedStyle(parent).rowGap) || 0 : 0;
      // The card's own height and the column's gap: what a card measures, not a design value.
      dragGap = element ? `${element.offsetHeight + rowGap}px` : undefined;
    });
  });

  /** Which way a card slides while another is carried past it, if at all. */
  function shiftOf(card: WorkItem, key: string, cards: readonly WorkItem[]): 'up' | 'down' | undefined {
    const origin = dragOrigin;
    const target = drag.levelKey;
    const to = drag.position;
    if (drag.id === null || card.id === drag.id || origin === null || target === null || to === null) return undefined;
    const index = cards.indexOf(card);
    if (origin.key === key && target === key) {
      if (to > origin.index && index > origin.index && index <= to) return 'up';
      if (to < origin.index && index >= to && index < origin.index) return 'down';
      return undefined;
    }
    if (origin.key === key && index > origin.index) return 'up';
    if (target === key && index >= to) return 'down';
    return undefined;
  }

  const cardIdAt = (target: EventTarget | null) =>
    (target as Element | null)?.closest?.('[data-card]')?.getAttribute('data-card') ?? undefined;

  /**
   * A right click and the context-menu key open a card's menu; the long press is the drag
   * helper's, which opens it on a still release (`onhold`).
   */
  $effect(() => {
    const node = board;
    if (!node) return;
    return attachEntryGestures(node, { idAt: cardIdAt, open: (id) => menus[id]?.open(0), ignore: '[data-card]' });
  });

  /**
   * A click anywhere on a card opens it, not only on its title (concept round 3): a press that
   * moves is the drag, whose release the drag helper keeps from becoming a click, and a press held
   * still on a touch screen is the menu. The title stays the link the keyboard and a middle click
   * reach; the card's own controls keep their clicks.
   */
  $effect(() => {
    const node = board;
    if (!node) return;
    const onClick = (event: MouseEvent) => {
      if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      if (selection.isOn) return;
      const target = event.target as Element | null;
      if (target?.closest('a, button, input, label, select, textarea, [role="menu"], [role="menuitem"]')) return;
      const id = cardIdAt(target);
      if (!id) return;
      if (onopen) onopen(id);
      else onnavigate?.(`/items/${id}`);
    };
    node.addEventListener('click', onClick);
    return () => node.removeEventListener('click', onClick);
  });

  /**
   * `Ctrl`/`⌘`-click picks a card (UC-WRK-28 check 4), captured before the link under it, as the
   * list does.
   */
  $effect(() => {
    const node = board;
    if (!node) return;
    const onClick = (event: MouseEvent) => {
      if (!(event.metaKey || event.ctrlKey)) return;
      const id = cardIdAt(event.target);
      if (!id) return;
      event.preventDefault();
      event.stopPropagation();
      selection.pick(visibleIds, id);
    };
    node.addEventListener('click', onClick, true);
    return () => node.removeEventListener('click', onClick, true);
  });

  $effect(() => {
    const node = board;
    if (!node || isReadOnly) return;

    const onKeydown = (event: KeyboardEvent) => {
      const held = (event.target as Element | null)?.closest?.('[data-card]');
      const cardId = held?.getAttribute('data-card');
      if (!cardId) return;
      const column = held?.getAttribute('data-column') ?? null;
      const zone = held?.getAttribute('data-zone') ?? 'none';
      const cards = byParent ? zoneCards(zone) : cardsOf(column === 'none' ? null : column);
      const index = cards.findIndex((each) => each.id === cardId);
      const card = cards[index];
      if (!card || !isMovable(card)) return;

      // Alt with an arrow along the line carries the card into the next column - dragging by
      // keyboard (WCAG 2.5.7), through the same `:drop` a pointer's drop takes.
      if (event.altKey && isBucketBoard && (event.key === 'ArrowLeft' || event.key === 'ArrowRight')) {
        event.preventDefault();
        const isRtl = getComputedStyle(node).direction === 'rtl';
        const forward = (event.key === 'ArrowRight') !== isRtl;
        const order: (string | null)[] = [...columns.map((each) => each.id), ...(isWorkflow ? [null] : [])];
        const next = order[order.indexOf(column === NO_COLUMN ? null : column) + (forward ? 1 : -1)];
        if (next !== undefined) void moveTo(card, next);
        return;
      }

      // Laned by parent, Alt with an arrow across the lanes carries the card past its lane's first
      // or last card into the lane before or after - over *Not available*, which takes no card.
      if (byParent && event.altKey && !event.shiftKey && !event.ctrlKey && !event.metaKey && (event.key === 'ArrowUp' || event.key === 'ArrowDown') && rankIntent(event, index, cards.length) === null) {
        event.preventDefault();
        const lane = partsOf(zone).lane;
        const writable = laneKeys.filter((each) => each === lane || laneRefusal(each) === undefined);
        const next = writable[writable.indexOf(lane) + (event.key === 'ArrowDown' ? 1 : -1)];
        if (next !== undefined) void moveToLane(card, lane, next, undefined);
        return;
      }

      if (rankIntent(event, index, cards.length) === null) return;
      event.preventDefault();
      void rank(
        card,
        cards,
        event.key === 'ArrowUp' ? (event.shiftKey ? 'top' : 'up') : event.shiftKey ? 'bottom' : 'down',
      );
    };

    node.addEventListener('keydown', onKeydown);
    return () => node.removeEventListener('keydown', onKeydown);
  });
</script>

{#if boardState === undefined || boardState.status === 'loading' || boardState.status === 'idle'}
  <div aria-busy="true"><Skeleton lines={3} shape="block" /></div>
{:else if failure}
  <FailureState problem={failure} onRetry={() => items.openBoard(collectionId, boardQuery)()} />
{:else if columns.length === 0 && cardsOf(null).length === 0}
  <ReplicaMark state={boardState} />
  <!-- §4.1: say what this place is for, and offer the one action. A board with no columns that
       explained what a column is and offered no way to make one would be a dead end. Only while
       there is no entry either: entries without a column keep their lane (ux-inventory.md E5), or switching to
       the board would make the work disappear. -->
  <EmptyState kind="unused" title={t('app.board.no_buckets')} icon="bucket">
    {#snippet action()}
      {#if isBucketBoard && !isReadOnly && mayShape}
        <Button icon="plus" onclick={() => editColumn(undefined)}>
          {t('app.board.create_column')}
        </Button>
      {/if}
    {/snippet}
  </EmptyState>
{:else}
  <ReplicaMark state={boardState} />
  {#if writeFailure}<p class="failure" role="alert">{writeFailure.message}</p>{/if}
  <EntryActions bind:this={actions} onopen={(id) => (onopen ? onopen(id) : onnavigate?.(`/items/${id}`))} {onnavigate} onselect={(id) => selection.pick(visibleIds, id)} />

  {#if isOneColumn && strip.length > 1}
    <div class="strip">
      <ViewSwitcher label={t('app.board.columns')} views={stripViews} selected={shownKey} onselect={showColumn} />
    </div>
  {/if}

  {#if byParent && laneKeys.length > 1}
    <!-- Every lane folded or shown at once, kept on this device like each lane's own twist. -->
    <div class="lane-tools">
      <Button tone="subtle" size="sm" icon={isEveryLaneFolded ? 'chevrons-up-down' : 'fold-vertical'}
        onclick={() => foldLanes(isEveryLaneFolded ? {} : Object.fromEntries(laneKeys.map((lane) => [lane, true])))}>
        {t(isEveryLaneFolded ? 'app.board.unfold_lanes' : 'app.board.fold_lanes')}
      </Button>
    </div>
  {/if}
  <!-- The edges say there are more columns past them: a shadow over the board, not behind it,
       so the columns cannot cover it. -->
  <div class="frame" data-fills={fills && !isOneColumn ? '' : undefined} data-more-start={edges.start ? '' : undefined} data-more-end={edges.end ? '' : undefined}>
  <!-- design-system-lint-ignore: the gap is the carried card's measured height, not a design value. -->
  <div class="board" data-one-column={isOneColumn ? '' : undefined} data-lanes={isSplit ? '' : undefined} data-one-row={isSplit && !lanesBy ? '' : undefined} data-scrolled={sticky?.isScrolled ? '' : undefined} bind:this={board} onscroll={measureEdges} style:--drag-gap={dragGap} style:--board-heads={sticky?.heads} style:--board-lane={sticky?.lane} style:--board-view={sticky?.view}>
    {#if isSplit}
      <!-- In lanes the columns' heads stand once above the lanes, and each lane holds only cells
           (scene #s5); the grid gives every column an equal share, so a head stands over its cells. -->
      <div class="lanes-head heads" bind:this={heads}>
        {#each headBuckets as bucket (bucket?.id ?? 'none')}
          {@const bucketId = bucket?.id ?? null}
          {@const shown = bucket ? (bucket.statuses ?? []) : unmapped}
          <BucketColumn
            part="head"
            name={bucket?.name ?? noColumnName}
            count={countOf(bucketId) ?? cardsOf(bucketId).length}
            wipLimit={showsLimits ? (bucket?.wip_limit ?? null) : null}
            limitLabel={showsLimits && bucket?.wip_limit ? t('app.board.wip', { count: String(countOf(bucketId) ?? cardsOf(bucketId).length), limit: String(bucket.wip_limit) }) : undefined}
            overLimitLabel={t('app.board.over_limit')}
            isDoneBucket={bucket?.is_done_bucket ?? false}
            doneBucketLabel={t('app.board.done_bucket')}
            doneTag={doneTag}
            statusesLabel={isWorkflow && shown.length > 0 && !(shown.length === 1 && statusName(shown[0] ?? "") === bucket?.name) ? shown.map(statusName).join(' · ') : undefined}
          >
            {#snippet actions()}{@render columnActions(bucket)}{/snippet}
            {#snippet title()}{@render columnTitle(bucket)}{/snippet}
          </BucketColumn>
        {/each}
      </div>
    {/if}
    {#each laneKeys as lane (lane)}
    <div class="lane-row" data-lane={lanesBy ? lane : undefined}>
    {#if byParent}{#if laneGroups.length > 0}{@render parentHead(lane)}{/if}
    {:else if lanesBy}
      <!-- Counted from the cards read so far: a plus while a column has more to read. -->
      {@const count = entriesOfLane(lane)}
      <p class="lane-head"><b>{laneTitle(lane)}</b> {#if isAnyColumnPartial}<span><span aria-hidden="true">{count}+</span><VisuallyHidden>{t('app.board.lane_count_partial', { name: laneTitle(lane), count: String(count) })}</VisuallyHidden></span>{:else}<span>{count}</span>{/if}</p>
    {/if}
    {#if byParent && foldedLanes[lane]}
      <!-- A folded lane is one line of counts, each under its column, so the board stays scannable. -->
      <div class="lane-counts">
        {#each foldBuckets as bucket (bucket?.id ?? 'none')}
          {@const count = zoneCards(zoneOf(bucket?.id ?? 'none', lane)).length}
          <!-- Counted from the cards read so far: a plus where the column has more to read and the
               lane may hold some of it - not where every entry of the lane is read already. -->
          {@const isPartial = laneMayHaveMore(lane) && items.columnHasMore(collectionId, bucket?.id ?? null)}
          <span data-empty={count === 0 ? '' : undefined}><span aria-hidden="true">{count}{isPartial ? '+' : ''}</span><VisuallyHidden>{t(isPartial ? 'app.board.lane_count_partial' : 'app.board.column_with_count', { name: bucket?.name ?? noColumnName, count: String(count) })}</VisuallyHidden></span>
        {/each}
      </div>
    {:else}
    <div class="lane-columns">
    {#each shownBuckets as bucket (bucket?.id ?? 'none')}
      {@const bucketId = bucket?.id ?? null}
      {@const zone = zoneOf(bucket?.id ?? 'none', lane)}
      {@const cards = zoneCards(zone)}
      <!-- The entries no column shows stand in *Ohne Spalte*, last and folded, never hidden
           (build-plan §5). On a phone only the column the strip chose is drawn. -->
      {@const key = bucket?.id ?? NO_COLUMN}
      {@const shown = bucket ? (bucket.statuses ?? []) : unmapped}
      {@const refusal = refusals.get(key) ?? (drag.id !== null ? groupRefusal(key) : undefined) ?? (drag.id !== null && carriedLane !== lane ? laneRefusal(lane) : undefined)}
        <!-- The column as a drop zone. `elementFromPoint` reads this while a card is being carried
             across the board, which is why it is the whole column rather than the list of cards:
             an empty column is a destination too. -->
        <div class="zone" data-column-zone={zone} data-over={drag.id !== null && drag.levelKey === zone ? '' : undefined} data-target={drag.id !== null && drag.levelKey === zone && !refusal ? '' : undefined}>
          {#if isSplit}
            <BucketColumn
              part="cell"
              name={lanesBy ? t('app.board.lane_cell', { column: bucket?.name ?? noColumnName, lane: laneTitle(lane) }) : (bucket?.name ?? noColumnName)}
              refusal={refusal ? (refusals.has(key) ? t(refusal) : refusal) : undefined}
            >
              {@render columnCards(bucket, zone, cards)}
              {#if cards.length === 0 && !isBucketBoard && CLOSED_GROUPS.has(key)}<p class="no-drop">{t('app.board.takes_no_drop')}</p>{/if}
            </BucketColumn>
          {:else}
          <BucketColumn
            name={bucket?.name ?? noColumnName}
            count={countOf(bucketId) ?? cards.length}
            wipLimit={showsLimits ? (bucket?.wip_limit ?? null) : null}
            limitLabel={showsLimits && bucket?.wip_limit ? t('app.board.wip', { count: String(countOf(bucketId) ?? cards.length), limit: String(bucket.wip_limit) }) : undefined}
            overLimitLabel={t('app.board.over_limit')}
            isDoneBucket={bucket?.is_done_bucket ?? false}
            doneBucketLabel={t('app.board.done_bucket')}
            doneTag={doneTag}
            statusesLabel={isWorkflow && shown.length > 0 && !(shown.length === 1 && statusName(shown[0] ?? "") === bucket?.name) ? shown.map(statusName).join(' · ') : undefined}
            isFolded={isFoldedColumn(key, bucket?.is_done_bucket ?? false) && drag.id === null}
            unfoldLabel={t('app.board.unfold', { name: bucket?.name ?? noColumnName })}
            onunfold={() => (unfolded = { ...unfolded, [key]: true })}
            refusal={refusal ? (refusals.has(key) ? t(refusal) : refusal) : undefined}
          >
            {#snippet actions()}{@render columnActions(bucket)}{/snippet}
            {#snippet title()}{@render columnTitle(bucket)}{/snippet}
            {@render columnCards(bucket, zone, cards)}
            <!-- A grouped read draws a column's first 50 cards; the rest are said and offered,
                 never silently left out. -->
            {#if items.columnHasMore(collectionId, bucketId)}
              {@const total = countOf(bucketId)}
              <LoadMore
                label={total === null
                  ? t('app.entries.load_more', { shown: String(cards.length) })
                  : t('app.entries.load_more_of', { shown: String(cards.length), total: String(total) })}
                busyLabel={t('app.entries.loading_more')}
                hasMore
                isBusy={columnsLoading[bucketId ?? 'none'] ?? false}
                {...(columnsFailed[bucketId ?? 'none'] ? { failedLabel: t('app.entries.load_more_failed') } : {})}
                onLoadMore={() => void loadMoreOf(bucketId)}
              />
            {/if}
            <!-- The column's own door to capture: pointed at this column, so an entry lands where it
                 is added (design-system.md §11.8). The same field as everywhere else. -->
            {#if mayCreate && !isReadOnly && isBucketBoard}
              <AddRow label={t('app.entries.add_in', { group: bucket?.name ?? noColumnName })} onclick={() => captureField.open({ collectionId, bucketId: bucket?.id })} />
            {/if}
          </BucketColumn>
          {/if}
        </div>
    {/each}
    </div>
    {/if}
    </div>
    {/each}
    {#if isSplit && shownBuckets.some((bucket) => items.columnHasMore(collectionId, bucket?.id ?? null))}
      <!-- A grouped read draws a column's first 50 cards; in lanes the rest are offered once, under
           the last lane, each beneath its column. -->
      <div class="lanes-head">
        {#each headBuckets as bucket (bucket?.id ?? 'none')}
          {@const bucketId = bucket?.id ?? null}
          <div>
            {#if items.columnHasMore(collectionId, bucketId)}
              {@const total = countOf(bucketId)}
              {@const cards = cardsOf(bucketId)}
              <LoadMore
                label={total === null
                  ? t('app.entries.load_more', { shown: String(cards.length) })
                  : t('app.entries.load_more_of', { shown: String(cards.length), total: String(total) })}
                busyLabel={t('app.entries.loading_more')}
                hasMore
                isBusy={columnsLoading[bucketId ?? 'none'] ?? false}
                {...(columnsFailed[bucketId ?? 'none'] ? { failedLabel: t('app.entries.load_more_failed') } : {})}
                onLoadMore={() => void loadMoreOf(bucketId)}
              />
            {/if}
          </div>
        {/each}
      </div>
    {/if}
    {#if byParent && items.boardHasMoreLanes(collectionId)}
      <LoadMore
        label={t('app.view.groups_more', { shown: String(laneGroups.length) })}
        busyLabel={t('app.entries.loading_more')}
        hasMore
        isBusy={isLoadingLanes}
        {...(lanesFailed ? { failedLabel: t('app.entries.load_more_failed') } : {})}
        onLoadMore={() => void loadMoreLanes()}
      />
    {/if}

    <!-- After the columns rather than above them: a new column is added at the end, and the dashed
         column sits where it will appear, as the concept draws it. -->
    {#if isBucketBoard && !isReadOnly && mayShape}
      <button type="button" class="add-column" onclick={() => editColumn(undefined)}>
        <Icon name="plus" size="sm" />{t('app.board.create_column')}
      </button>
    {/if}

    {#if ghost}
      <!-- design-system-lint-ignore: where the card was picked up and how far it travelled are measured, not designed. -->
      <div
        class="ghost"
        aria-hidden="true"
        style:--ghost-start={ghost.start}
        style:--ghost-top={ghost.top}
        style:--ghost-width={ghost.width}
        style:--drag-offset={drag.offset}
        style:--drag-offset-inline={drag.offsetInline}
      >
        <WorkItemCard title={ghost.card.title} isCompleted={ghost.card.completion?.is_completed ?? false} />
      </div>
    {/if}
  </div>
  </div>
  {#if !columnsCarry && stateField === 'is_completed' && buckets.stateOf(collectionId)?.status === 'ready' && buckets.of(collectionId).length === 0}
    <!-- A list without columns groups its board by done, and says it keeps none (#s10c 2, B-1). -->
    <p class="aside" role="note">{t('app.board.no_columns_done')}</p>
  {:else if week?.ends_on}
    <!-- Whose calendar ends This week, as the server cut the groups (#s10c 4). -->
    <p class="aside" role="note">{t(week.by === 'HUB' ? 'app.view.due_this_week_hub' : 'app.view.due_this_week_workspace', { day: formatToday(messages.locale, 'UTC', Date.parse(`${week.ends_on}T00:00:00Z`)) })}</p>
  {/if}
  {#if columnsCarry && stateField}
    <!-- The collection's columns carry one level; a board of another says why it groups by state (#s6e, L-6). -->
    <p class="carry" role="note"><Icon name="columns-3" size="sm" /><span>{t(stateField === 'status' ? 'app.board.carry_status' : 'app.board.carry_done', { level: columnsCarry })}</span></p>
  {/if}
{/if}

<BucketDialog bind:isOpen={isEditingColumn} {collectionId} bucket={editing} />

{#if choosing}
  {@const asked = choosing}
  <!-- Several steps reach the column (build-plan §5, `CHOOSE`): nothing is written until one is
       chosen; closing writes nothing. -->
  <Dialog size="s" isOpen={true} onClose={() => (choosing = undefined)}
    title={t('app.board.choose_step', { title: asked.item.title })}
    dismissLabel={t('app.workspace.cancel')}
  >
    <ul class="steps">
      {#each asked.steps as step (step.key)}
        <li><Button tone="secondary" onclick={() => void chooseStep(step.key)}>{step.name ?? statusName(step.to)}<span class="to">→ {statusName(step.to)}</span></Button></li>
      {/each}
    </ul>
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (choosing = undefined)}>{t('app.workspace.cancel')}</Button>
    {/snippet}
  </Dialog>
{/if}

{#if deleting}
  {@const column = deleting}
  <!-- Confirmed, and the confirmation says the one thing a reader would otherwise have to guess:
       the entries are not deleted with the column. -->
  <Dialog size="s"
    bind:isOpen={isDeletingColumn}
    title={t('app.board.delete_column')}
    dismissLabel={t('app.workspace.cancel')}
    primary={{ label: t('app.board.column_actions', { name: column.name }), onclick: deleteColumn, tone: 'danger' }}
  >
    <p class="notice">{t('app.board.delete_confirm')}</p>
    {#if successor !== undefined}
      <fieldset class="successor">
        <legend>{t('app.board.done_successor')}</legend>
        {#each columns.filter((each) => each.id !== column.id) as other (other.id)}
          <label class="choice"><input type="radio" name="done-successor" value={other.id} bind:group={successor} />{other.name}</label>
        {/each}
      </fieldset>
    {/if}
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (isDeletingColumn = false)}>
        {t('app.workspace.cancel')}
      </Button>
    {/snippet}
  </Dialog>
{/if}

{#snippet columnTitle(bucket: (typeof columns)[number] | null)}
  <!-- On a board of another level a column is headed by its state's lozenge, as #s6e draws it; a
       plain list's board names Open and Done plainly, as #s10c does. -->
  {#if stateField && columnsCarry && bucket}<StateLozenge shape="round" label={bucket.name} tone={stateTone(bucket.id)} />
  {:else if query?.group?.field === 'assignee_id' && bucket}<span class="person" aria-hidden="true"><Avatar name={bucket.name} size="sm" /></span>{bucket.name}{:else}{bucket?.name ?? noColumnName}{/if}
{/snippet}

{#snippet columnActions(bucket: (typeof columns)[number] | null)}
              <!-- A column's own actions are a **bucket's**: renaming it, its limit, deleting it.
                   Grouped by anything else the column is a value rather than a place, and there is
                   nothing to act on — so the control is absent rather than dead. Present and
                   dead, it would be the silent ignoring this project has a rule against. -->
              {#if bucket && isBucketBoard && !isReadOnly && mayShape}
                {@const column = bucket}
                <Menu
                  label={t('app.board.column_actions', { name: column.name })}
                  items={COLUMN_ACTIONS.map((action) => ({ ...action, label: t(action.label) }))}
                  onselect={(id) => choseForColumn(column.id, id)}
                >
                  {#snippet trigger(props)}
                    <IconButton
                      icon="ellipsis"
                      label={t('app.board.column_actions', { name: column.name })}
                      size="sm"
                      {...props}
                    />
                  {/snippet}
                </Menu>
              {/if}
{/snippet}

{#snippet columnCards(bucket: (typeof columns)[number] | null, zone: string, cards: readonly WorkItem[])}
            {#each cards as card (card.id)}
              <!-- `data-card` is how a key press finds its way back from the focused control to the
                   card, and `data-column` says which column's cards it is ranked among. -->
              <!-- A card moved by a drop or a rank command travels to its new place (motion.reorder). -->
              <div
                class="card"
                animate:flip
                data-card={card.id}
                data-column={bucket?.id ?? 'none'}
                data-zone={zone}
                data-celebrating={moment && moment.item.id === card.id ? '' : undefined}
                data-dragging={drag.id === card.id ? '' : undefined}
                data-shift={shiftOf(card, zone, cards)}
              >
                <!-- The same pick the list has, and deliberately the same code behind it: one
                     selection across both layouts, drawn only while somebody is selecting, and
                     shift read from the event rather than from a mode this component would keep.
                     The mode is the screen's, so switching between the list and the board keeps
                     it (ADR-0063 decision 8). -->
                {#if selection.isOn}
                <span class="pick">
                  <Checkbox
                    label={t('app.bulk.select', { title: card.title })}
                    isLabelHidden={true}
                    checked={selection.has(card.id)}
                    onclick={(event: MouseEvent) =>
                      selection.pick(visibleIds, card.id, { range: event.shiftKey })}
                    onkeydown={(event: KeyboardEvent) => {
                      if (event.key !== ' ' && event.key !== 'Enter') return;
                      event.preventDefault();
                      selection.pick(visibleIds, card.id, { range: event.shiftKey });
                    }}
                  />
                </span>
                {/if}
                {#if moment && moment.item.id === card.id}
                  <CelebrationSlot current={moment} />
                {/if}
                {#snippet cardParent()}
                  {@const named = parentHeads ? cardParentOf(card, parentHeads.groups, parentHeads.isComplete) : undefined}
                  {#if named?.variant === 'parent'}
                    {@const parentLook = named.level ? cardLook?.(named.level) : undefined}
                    <ParentChip title={named.title} icon={parentLook?.icon ?? shapeIcon(named.type)} colorToken={parentLook?.colorToken} href={`/items/${named.id}`} onOpen={onnavigate ? () => onnavigate(`/items/${named.id}`) : undefined} />
                  {:else if named && (named.variant !== 'none' || hasLevelAbove(keyedCollection?.structure?.settings.ladder ?? [], card.level))}
                    <ParentChip variant={named.variant} title={t(named.variant === 'none' ? 'app.view.no_parent' : 'app.view.not_available')} />
                  {/if}
                {/snippet}
                {#snippet cardMark()}
                  {@const own = card.entry_type ? levelOfType?.(card.entry_type, card.level, card.type) : undefined}
                  <EntryMark item={card} mark={markOf(own?.mode ?? level, card, isWorkflowPaused ? 'paused' : own?.workflow ?? workflow, chipNames.stepName)} stateLabel={card.status ? statusName(card.status) : ''} isPaused={isWorkflowPaused} disabledReason={stateRefusal(card)} onfailure={(message) => (writeFailure = { message } as never)} />
                {/snippet}
                <!-- On a board grouped by a field a card starts with its round mark, as its row does
                     (#s10c); one with its level's tile draws none (#s5, #s6e), and the columns'
                     own cards keep the mark beside their state in the footer. -->
                <WorkItemCard
                  title={card.title}
                  href={`/items/${card.id}`}
                  state={!isBucketBoard && !(card.level && cardLook?.(card.level)) ? cardMark : undefined}
                  levelIcon={tileOf(card)?.icon}
                  levelColorToken={tileOf(card)?.colorToken}
                  done={progressOf(card)?.done}
                  total={progressOf(card)?.total}
                  progressLabel={progressOf(card) ? t('app.view.progress', { done: String(progressOf(card)?.done), total: String(progressOf(card)?.total) }) : undefined}
                  parent={parentHeads ? cardParent : undefined}
                  onOpen={onopen ? () => onopen(card.id) : undefined}
                  isCurrent={currentId === card.id}
                  pendingLabel={queue.isPending(card.id) ? t('app.sync.pending_entry') : undefined}
                  isCompleted={card.completion?.is_completed ?? false}
                  coverKind={card.cover?.kind ?? null}
                  coverColorToken={card.cover?.color_token ?? null}
                  coverImageUrl={media.coverUrl(coverImageIdOf(card.cover), Date.now()) ?? null}
                  coverAlt=""
                >
                  <!-- The card's zones (concept round 2, §3): labels above the title, at most two and
                       "+n"; one footer line with the date and the counts, the people at its end. -->
                  {#snippet labels()}
                    {@const carried = (card.label_ids ?? []).map((labelId) => available.find((each) => each.id === labelId)).filter((label) => label !== undefined)}
                    {#each carried.slice(0, 2) as label (label.id)}
                      <LabelChip name={label.name} colorToken={label.color_token} />
                    {/each}
                    {#if carried.length > 2}
                      <span class="more-labels" title={carried.slice(2).map((label) => label.name).join(', ')}>
                        <span aria-hidden="true">+{carried.length - 2}</span><VisuallyHidden>{t('app.board.more_labels', { count: String(carried.length - 2) })}</VisuallyHidden>
                      </span>
                    {/if}
                  {/snippet}
                  {#snippet footer()}
                    {@const own = card.entry_type ? levelOfType?.(card.entry_type, card.level, card.type) : undefined}
                    {@const cardChip = card.type === 'TASK' && isBucketBoard ? chipOf(own?.mode ?? level, card, columns, own?.workflow ?? workflow, own?.mode === 'WORKFLOW' ? { ...chipNames, noColumn: t('app.board.unmapped') } : chipNames) : undefined}
                    {#if cardChip}<EntryMark item={card} mark={markOf(own?.mode ?? level, card, isWorkflowPaused ? 'paused' : own?.workflow ?? workflow, chipNames.stepName)} stateLabel={cardChip.label} isPaused={cardChip.pausedReason !== undefined} onopenstate={() => chips[card.id]?.open() ?? false} disabledReason={stateRefusal(card)} onfailure={(message) => (writeFailure = { message } as never)} />{/if}
                    {#if cardChip}<StateChip bind:this={chips[card.id]} item={card} chip={cardChip} disabledReason={stateRefusal(card)} onfailure={(message) => (writeFailure = { message } as never)} />{/if}
                    {#if showsKey}<EntryKey collection={keyedCollection} number={card.number} />{/if}
                    <DueMark item={card} />
                    {#if !withParents && card.counts && card.counts.parts > 0}
                      <span class="count"><Icon name="square-check" size="sm" /><span aria-hidden="true">{card.counts.parts_done}/{card.counts.parts}</span><VisuallyHidden>{t('app.board.parts_done', { done: String(card.counts.parts_done), count: String(card.counts.parts) })}</VisuallyHidden></span>
                    {/if}
                    {#if card.counts && card.counts.comments > 0}
                      <span class="count"><Icon name="message-square" size="sm" /><span aria-hidden="true">{card.counts.comments}</span><VisuallyHidden>{t('app.board.comments', { count: String(card.counts.comments) })}</VisuallyHidden></span>
                    {/if}
                    {#if card.counts && card.counts.attachments > 0}
                      <span class="count"><Icon name="paperclip" size="sm" /><span aria-hidden="true">{card.counts.attachments}</span><VisuallyHidden>{t('app.board.attachments', { count: String(card.counts.attachments) })}</VisuallyHidden></span>
                    {/if}
                  {/snippet}
                  {#snippet people()}
                    <PeopleMarks assigneeId={card.assignee_id} memberIds={card.member_ids ?? []} />
                  {/snippet}
                </WorkItemCard>
                <!-- In the card's corner rather than a line of its own, shown on hover and focus where
                     there is a hover. The keyboard path to moving a card - the drag is built against it, because
                     WCAG 2.2 SC 2.5.7 wants a single-pointer alternative and a rank change is
                     a command before it is a gesture. -->
                <span class="menu" data-card-menu={card.id}>
                  <EntryMenu
                    bind:this={menus[card.id]}
                    title={card.title}
                    items={menuItems(card, cards)}
                    onselect={(id) => chose(card, cards, id)}
                  />
                </span>
                {#if bulkNote(card.id)}
                  <p class="bulk-note">{bulkNote(card.id)}</p>
                {/if}
              </div>
            {/each}
{/snippet}

{#snippet parentHead(lane: string)}
  <!-- The lane's head is its parent (UC-WRK-49 check 2): its type, title, state and progress, the
       title opening it; *Not available* and *Without <level>* are lanes too, named by the level. -->
  {@const served = laneGroups.find((each) => (each.key ?? '') === lane)}
  {@const parent = served?.head?.available ? served.head : undefined}
  {@const look = parent?.level ? parentLanes?.lookOf(parent.level) : undefined}
  {@const title = parentLaneName(lane)}
  {@const count = entriesOfLane(lane)}
  <div class="parent-lane" role="heading" aria-level="2">
    <GroupHead
      {title}
      variant={parent ? 'parent' : lane === UNAVAILABLE ? 'not-available' : 'none'}
      icon={look?.icon}
      colorToken={look?.colorToken}
      href={parent?.id ? `/items/${parent.id}` : undefined}
      onOpen={parent?.id && onnavigate ? () => onnavigate(`/items/${parent.id}`) : undefined}
      done={parent?.progress?.done}
      total={parent?.progress?.total}
      progressLabel={parent?.progress ? t('app.view.progress', { done: String(parent.progress.done), total: String(parent.progress.total) }) : undefined}
      isExpanded={!foldedLanes[lane]}
      toggleLabel={t(foldedLanes[lane] ? 'app.list.unfold_group' : 'app.list.fold_group', { group: title })}
      onToggle={() => foldLanes({ ...foldedLanes, [lane]: !foldedLanes[lane] })}
    >
      {#snippet status()}
        {#if parent}
          {@const named = parent.status ? headStatus(parent.status) : undefined}
          <StateLozenge
            shape="round"
            label={named ? named.name : t(parent.is_completed ? 'app.view.done' : 'app.view.open')}
            tone={named ? (groupTone(named.category) ?? 'neutral') : parent.is_completed ? 'success' : 'info'}
          />
        {/if}
      {/snippet}
      {#snippet summary()}
        <!-- A parent's lane says its progress; the lanes without one say what they hold (#s5). -->
        {#if !parent}<span>{t('app.view.group_count', { count: String(count), name: (count === 1 ? parentLanes?.shownLook?.name : parentLanes?.shownLook?.plural) ?? '' })}</span>{/if}
      {/snippet}
    </GroupHead>
  </div>
{/snippet}

<style>

  .notice { margin: 0; color: var(--text-secondary); max-width: 64ch; }

  .steps { display: grid; gap: var(--sp-050); margin: 0; padding: 0; list-style: none; }
  .steps .to { margin-inline-start: var(--sp-100); color: var(--text-subtle); }

  .successor { display: grid; gap: var(--sp-050); margin: 0; padding: 0; border: 0; }
  .successor legend { padding: 0; margin-block-end: var(--sp-050); font-weight: var(--fw-medium); }
  .choice { display: flex; align-items: center; gap: var(--sp-100); }

  /* The card's wrapper carries what the two paths read — the identity a key press finds, and the
     state a drag draws. The card itself is the design system's. */
  .card { display: flex; align-items: start; gap: var(--sp-050); }

  /* A card is the slot a moment sits over; a column too, for the rare one. */
  .card[data-celebrating] { position: relative; }

  .card > :global(article) { flex: 1; min-width: 0; }

  .card { position: relative; }

  .menu { position: absolute; inset-block-start: var(--sp-050); inset-inline-end: var(--sp-050); }

  @media (hover: hover) {
    .card:not(:hover, :focus-within) .menu:not(:has([aria-expanded='true'])) { opacity: 0; }
  }

  /* A zone never shrinks below its column: a folded column, sized by its content, would be
     overlapped by the next one on a board wider than the screen. */
  .zone { display: flex; flex: none; }

  /* A count on the card's footer: its mark and its number, the number said in words to a reader. */
  .count { display: inline-flex; align-items: center; gap: var(--sp-025); font-variant-numeric: tabular-nums; }
  .more-labels {
    display: inline-flex;
    align-items: center;
    padding: var(--sp-025) var(--sp-050);
    border-radius: var(--r-sm);
    background: var(--bg-surface-sunken);
    color: var(--text-secondary);
    font-size: var(--fs-050);
    font-weight: var(--fw-medium);
  }

  /* The lane of cards nobody has put in a column is not a column: dashed and open, as the
     concept draws it, so it reads as a place to sort out rather than a stage of the work. Grouped
     by a field, the entries without a value are a group like the others (#s10c 3). */
  .board:not([data-one-row]) .zone[data-column-zone='none'] > :global(.column) {
    background: transparent;
    outline: var(--bw-hairline) dashed var(--border-default);
    outline-offset: calc(-1 * var(--bw-hairline));
  }

  /* `touch-action: none` is what makes a drag possible on a touch screen: without it the browser
     claims the gesture for scrolling, and the board scrolls sideways, so it would claim it at
     once. On the grip alone, so the board still scrolls everywhere else. */
  .pick { display: flex; align-items: center; }

  .bulk-note { margin: 0; color: var(--text-danger); font-size: var(--fs-075); }


  /* Rule 6: a translate and nothing else, and it is direct manipulation rather than decoration.
     Both axes, because a card carried towards another column that stayed where it was is a card
     the reader is told nothing about (ADR-0063 decision 11). */
  /* Lifted above every column - a later column must never paint over the card being carried -,
     tilted a little so it reads as held, and raised as an overlay is (rule 1). */
  /* The card keeps its slot, unseen, while its copy is carried: the gaps the others open are
     measured against the slots, and nothing the column clips is ever in view. */
  .card[data-dragging] {
    visibility: hidden;
    pointer-events: none;
  }

  /* The carried copy: above every column, tilted a little so it reads as held, and raised as an
     overlay is (rule 1). Fixed, so no column's scrolling can cut it. */
  .ghost {
    position: fixed;
    inset-block-start: var(--ghost-top);
    inset-inline-start: var(--ghost-start);
    z-index: var(--z-overlay);
    inline-size: var(--ghost-width);
    translate: var(--drag-offset-inline) var(--drag-offset);
    rotate: -1.5deg;
    border-radius: var(--r-md);
    box-shadow: var(--shadow-overlay);
    outline: var(--bw-thick) solid var(--accent-primary);
    pointer-events: none;
  }

  /* A card can be carried: the hand says so, and a press lifts it a little before it moves. */
  .card { cursor: pointer; }
  .card:active { cursor: grabbing; }
  .card:active { box-shadow: var(--shadow-raised); }

  /* The cards it passes slide aside by its height, so where it lands is a gap and nothing overlaps.
     A transform, so the layout the drag measures does not move (`dragging.svelte.ts`). */
  .card { transition: translate var(--motion-state-duration) var(--motion-state-easing); }
  .card[data-dragging] { transition: none; }
  .card[data-shift='down'] { translate: 0 var(--drag-gap); }
  .card[data-shift='up'] { translate: 0 calc(-1 * var(--drag-gap)); }

  /* Rule 6's floor: under a reduced-motion preference nothing travels or slides; the column's
     ring says where the card goes and the card's shadow which one is held. */
  @media (prefers-reduced-motion: reduce) {
    .card[data-dragging],
    .card[data-shift] { translate: none; rotate: none; transition: none; }
  }

  :global([data-motion='reduced']) .card[data-dragging],
  :global([data-motion='reduced']) .card[data-shift] { translate: none; rotate: none; transition: none; }

  @media (prefers-reduced-motion: reduce) { .ghost { rotate: none; } }
  :global([data-motion='reduced']) .ghost { rotate: none; }

  /* The column the card would land in, so that "where would this land" is a place rather than an
     outline on one card: the accent ring inside its edge, where its hairline stands. A column the
     card may not enter draws none - it is dimmed and says why. Rule 3: a border, not a tint alone.
     The transparent outline draws nothing until forced colours, which drop the shadow, paint it. */
  .zone[data-target] > :global(.column) {
    box-shadow: inset 0 0 0 var(--bw-thick) var(--accent-primary);
    outline: var(--bw-thick) solid transparent;
    outline-offset: calc(var(--bw-thick) * -1);
  }

  /* The gap the cards open is a translate, so the column grows by it too: the last card slides
     down into room rather than under the column's edge. */
  .zone[data-over] :global(.cards) { padding-block-end: var(--drag-gap); }

  /* A press on a card is a drag in waiting, so the browser's own text selection is out of the way
     and a touch does not scroll while one is being carried. */
  .card { touch-action: none; user-select: none; }

  /* The board scrolls sideways, not the page. Positioned, so that it is the containing block of
     what it scrolls: a card's checkbox hides its input the visually-hidden way, absolutely, and
     an absolute box inside an unpositioned scroller overflows the scroller's ancestor - which is
     how a board widens the page by four hundred pixels on a tablet. */
  /* Without lanes a row is no box: the columns stand in the board's own row. In lanes the heads
     stand once above the lanes and every lane is a row of cells on the same grid, each column an
     equal share of the width, so a column stands at one position in every lane (scene #s5). */
  .lane-row,
  .lane-columns { display: contents; }
  .board[data-lanes] { flex-direction: column; align-items: stretch; }
  .board[data-one-row] { gap: var(--sp-100); }
  .board[data-lanes] .lane-row { display: flex; flex-direction: column; gap: var(--sp-100); }
  .lanes-head,
  .board[data-lanes] .lane-columns { display: grid; grid-auto-flow: column; grid-auto-columns: minmax(0, 1fr); gap: var(--sp-100); align-items: start; }
  .board[data-lanes] .lane-columns { align-items: stretch; }
  /* A column takes its share of the lane and no more: a long parent chip ends in an ellipsis. */
  .board[data-lanes] .zone > :global(.column) { flex: 1; min-inline-size: 0; block-size: 100%; box-sizing: border-box; }
  .board[data-lanes] .add-column { align-self: flex-start; }
  /* A lane by parent is headed across the whole lane, its parent in a box (scene #s5). */
  .parent-lane { align-self: stretch; border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-md); overflow: hidden; }
  .lane-head { align-self: flex-start; margin: 0; font-size: var(--fs-075); color: var(--text-secondary); }
  .lane-head b { color: var(--text-primary); font-weight: var(--fw-semibold); }
  .board {
    position: relative;
    display: flex;
    gap: var(--sp-200);
    align-items: start;
    overflow-x: auto;
    /* Room between the columns and the scrollbar under them, and above them for the heads that
       stick; the margin gives the top back. Sideways the scroller is the page's own width, so a
       column scrolled past the edge ends under the edge's shadow, never beyond it. */
    padding-block: var(--sp-100) var(--sp-200);
    margin-block-start: calc(var(--sp-100) * -1);
  }

  .frame { position: relative; }

  .frame::before,
  .frame::after {
    content: '';
    position: absolute;
    inset-block: 0 var(--sp-200);
    z-index: var(--z-raised);
    inline-size: var(--sp-300);
    opacity: 0;
    pointer-events: none;
    transition: opacity var(--motion-state-duration) var(--motion-state-easing);
  }

  .frame::before { inset-inline-start: 0; background: linear-gradient(to right, var(--bg-canvas), transparent); }
  .frame::after { inset-inline-end: 0; background: linear-gradient(to left, var(--bg-canvas), transparent); }

  :global([dir='rtl']) .frame::before { background: linear-gradient(to left, var(--bg-canvas), transparent); }
  :global([dir='rtl']) .frame::after { background: linear-gradient(to right, var(--bg-canvas), transparent); }

  .frame[data-more-start]::before,
  .frame[data-more-end]::after { opacity: 1; }

  /* The next column, dashed where it will stand. */
  .add-column {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    gap: var(--sp-100);
    box-sizing: border-box;
    inline-size: var(--layout-board-column);
    align-self: start;
    min-block-size: var(--sp-1000);
    border: var(--bw-thick) dashed var(--border-default);
    border-radius: var(--r-lg);
    background: transparent;
    color: var(--text-secondary);
    font: inherit;
    font-weight: var(--fw-medium);
    cursor: pointer;
  }
  .add-column:hover { border-color: var(--accent-primary); color: var(--text-brand); }
  .add-column:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  /* The board's last item: room past its end for the focus ring, which the scroller would cut. */
  .add-column { margin-inline-end: calc(var(--bw-ring) + var(--sp-025)); }

  /* The board that takes the rest of the page is its one scroller both ways, so what sticks sticks
     to it and never has to know the app bar's height. In lanes a column keeps the board column's
     width and the board scrolls sideways rather than squeezing the cards. A card scrolled to by
     focus stops below the columns' and its lane's heads, never under them (WCAG 2.4.11). */
  .frame[data-fills] { display: flex; flex-direction: column; flex: 1; min-block-size: 0; }
  .frame[data-fills] > .board { flex: 1; min-block-size: 0; overflow: auto; overscroll-behavior: contain; scroll-padding-block-start: calc(var(--board-heads, var(--sp-100)) + var(--board-lane, var(--sp-100))); }
  .frame[data-fills] .board[data-lanes]:not([data-one-row]) :is(.lanes-head, .lane-columns, .lane-counts) { grid-auto-columns: minmax(var(--layout-board-column), 1fr); }
  .frame[data-fills] .board[data-lanes]:not([data-one-row]) > * { min-inline-size: min-content; }
  /* The columns' heads stay at the top, opaque over the cards passing under them, raised once the
     board has scrolled; each carries its column's count across every lane. */
  .frame[data-fills] .heads { position: sticky; inset-block-start: calc(-1 * var(--sp-100)); z-index: var(--z-sticky); margin-block-start: calc(-1 * var(--sp-100)); padding-block: var(--sp-100); background: var(--bg-canvas); }
  .frame[data-fills] .board[data-scrolled] .heads { box-shadow: var(--shadow-raised); }
  /* A lane's head stays under the columns' heads while its lane is in view, and at the board's
     start while the columns scroll sideways: as wide as the board shows, never as the lane. */
  .frame[data-fills] :is(.parent-lane, .lane-head) {
    position: sticky;
    inset-block-start: calc(var(--board-heads, var(--sp-100)) - var(--sp-100));
    inset-inline-start: 0;
    z-index: var(--z-raised);
    box-sizing: border-box;
    max-inline-size: calc(var(--board-view, 100%) - 2 * var(--sp-100));
    background: var(--bg-canvas);
  }

  /* A folded lane: its head and one line of counts, each under its column. */
  .lane-counts { display: grid; grid-auto-flow: column; grid-auto-columns: minmax(0, 1fr); gap: var(--sp-100); padding-inline: var(--sp-150); font-size: var(--fs-075); font-variant-numeric: tabular-nums; color: var(--text-secondary); }
  .lane-counts [data-empty] { color: var(--text-subtle); }
  .lane-counts > span { position: relative; }
  .lane-tools { display: flex; justify-content: flex-end; margin-block-end: var(--sp-100); }

  /* One column on a phone: it takes the width, and the strip above says which and how many. */
  .board[data-one-column] { flex-direction: column; align-items: stretch; overflow-x: visible; }

  .board[data-one-column] .zone,
  .board[data-one-column] .zone > :global(*) { box-sizing: border-box; inline-size: 100%; }
  .strip { overflow-x: auto; padding-block-end: var(--sp-050); }
  /* One row that scrolls sideways, as scene board 4 draws it: never wrapped onto a second line. */
  .strip :global(.switcher) { flex-wrap: nowrap; }

  /* The lines under a board run across it (#s6e, #s10c): a paragraph's measure (app.css) held them
     to a column's width. */
  .carry, .aside { max-inline-size: none; }
  .carry { display: flex; box-sizing: border-box; inline-size: 100%; align-self: stretch; align-items: flex-start; gap: var(--sp-100); margin: var(--sp-150) 0 0; padding: var(--sp-100) var(--sp-150); border-radius: var(--r-md); font-size: var(--fs-075); color: var(--status-neutral-text); background: var(--status-neutral-surface); }
  .person { display: inline-flex; vertical-align: middle; margin-inline-end: var(--sp-050); }
  .no-drop { margin: 0; font-size: var(--fs-075); color: var(--text-subtle); }
  /* The board's own padding below stands between it and the line (#s10c). */
  .aside { margin: 0; font-size: var(--fs-075); color: var(--text-subtle); }
  .failure { margin: 0; color: var(--text-danger); font-size: var(--fs-075); max-width: 64ch; }
</style>
