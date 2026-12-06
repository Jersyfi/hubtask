<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import { platform } from '../platform/index.ts';
  import AddRow from './AddRow.svelte';
  // The entries of a collection, one level at a time.
  //
  // `LIST_COLLAPSED` and `LIST_EXPANDED` are not two components and not a prop: they are whether a
  // row's children are shown, one row at a time, and expanding is what fetches them. A layout that
  // read the whole subtree would be fetching levels nobody has opened.
  //
  // Which types may be created where comes from the **manifest** (`lib/data/capability.ts`), never
  // from the three names this product happens to have today: `domain-model.md` §2's extension
  // example — a new type is a profile entry and no code change — is only true if nothing here
  // spells them out.

  import { untrack } from 'svelte';
  import { manifest } from '../data/capabilities.svelte.ts';
  import { entryTypes, iconOf, typeNameOf, typeOf, typeOrder, typesShown } from '../data/entrytypes.svelte.ts';

  import {
    Badge,
    Button,
    Checkbox,
    Dialog,
    EmptyState,
    GroupHead,
    Icon,
    IconButton,
    Inline,
    Input,
    LabelChip,
    LabelPicker,
    LoadMore,
    ParentChip,
    Popover,
    ProgressBar,
    Sheet,
    provideReasonGroup,
    rankIntent,
    rankTarget,
    Skeleton,
    Stack,
    StateLozenge,
    TaskRow,
    type RankCommand,
    PriorityMark,
  } from '@hubtask/design-system/components';
  import { groupTone, priorityLevel, priorityOf } from '../servicedesk/queues.ts';
  import FailureState from '../frame/FailureState.svelte';
  import type { BulkResult, EffectiveStructure, GoalList, StateMode, WorkflowShape, WorkItem } from '@hubtask/sync-engine';

  import { partition, type Sections } from './simplelist.ts';
  import { DUE_BANDS, dueBandOf, groupRows, isParentGrouping, isServerGrouping, type ListArrangement, type ListField } from './listview.ts';
  import { childRungsOf, entryMark, type MarkLook, estimateSum, outlineLevelsOf, shapeIcon, type LevelLook } from './viewshow.ts';
  import { nounInPhrase } from '../i18n/text.ts';
  import { cardParentOf, parentOnLevel } from './cardparent.ts';
  import { buckets } from '../data/buckets.svelte.ts';
  import { statusLabel } from '../data/workflows.ts';
  import StateChip from './StateChip.svelte';
  import EntryMark from './EntryMark.svelte';
  import { chipOf, markOf, type Chip, type Mark } from './statechip.ts';
  import { takeMark } from './statetake.ts';
  import SlaRemaining from '../servicedesk/SlaRemaining.svelte';
  import { accounts } from '../data/accounts.svelte.ts';
  import { actor } from '../data/account.svelte.ts';
  import { classify, edgeInset, HOLD_MS as GESTURE_HOLD_MS, startsAtEdge, swipeThreshold, type Point } from './swipe.ts';

  import type { Archival } from '../data/containers.ts';
  import { containers } from '../data/containers.svelte.ts';
  import { workspace } from '../data/workspace.svelte.ts';

  import type { ItemsQuery } from '../data/items.svelte.ts';

  import EntryActions from './EntryActions.svelte';
  import EntryMenu from './EntryMenu.svelte';
  import CategoriesDialog from './CategoriesDialog.svelte';
  import { capture as captureField } from '../capture/capture.svelte.ts';
  import { createDrag } from './dragging.svelte.ts';
  import { attachEntryGestures } from './entryGestures.ts';
  import { entryMenu } from './entryMenu.ts';
  import { offerUndo } from './undo.svelte.ts';

  import { announcer } from '../announce.svelte.ts';
  import { celebration } from '../celebration.svelte.ts';
  import CelebrationSlot from './CelebrationSlot.svelte';
  import { offerIn } from '../data/capability.svelte.ts';
  import { items } from '../data/items.svelte.ts';
  import { engine } from '../data/engine.ts';
  import { goalsPath } from '../data/goals.svelte.ts';
  import { queue } from '../data/queue.svelte.ts';
  import { labels } from '../data/labels.svelte.ts';
  import { selection } from '../data/selection.svelte.ts';
  import DueMark from './DueMark.svelte';
  import EntryKey from './EntryKey.svelte';
  import ReplicaMark from '../frame/ReplicaMark.svelte';
  import { outcomeOf } from '../data/bulk.ts';
  import { archivalOfItem, isBelowArchived } from '../data/lifecycle.ts';
  import { anchorFor } from '../data/rank.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { formatShortMoment } from '../i18n/datetime.ts';
  import { figureOf, groupFigures, headFigures, rolledColumn, type Figures, type HeadFigures } from './rollup.ts';
  import PeopleMarks from '../people/PeopleMarks.svelte';
  import { renderProblem } from '../problem.ts';
  import { viewport } from '../frame/viewport.svelte.ts';
  import TemplateCards from '../product/TemplateCards.svelte';

  interface Props {
    collectionId: string;
    /**
     * The entry whose subtree this list is, instead of the collection's top level (ADR-0061,
     * design-system.md §11.8): the same flatten, the same rows, the same menus, mounted one level
     * down. With a root, the top level is the root's children, "add" creates under the root with
     * the types the manifest lets it take, direct children open and deeper levels start closed,
     * and the expansion is kept per entry on this device (design-system.md §11.10). The id is what design-system.md
     * §11.8 calls `rootId`; the type, the parent and the depth travel with it because the add form
     * and "move out" need them and the list should not read the entry a second time.
     */
    root?: Pick<WorkItem, 'id' | 'type' | 'parent_id' | 'depth'>;
    /** Whether the collection is archived — the entries in it are then read-only too (I-C3). */
    isReadOnly?: boolean;
    /**
     * While read-only, the sentence the page's one notice says and that notice's id: the rows say
     * nothing of their own, and the completion box each keeps - it is how a row says done - names
     * the notice as its description rather than repeating it (design-system.md §4, case 5).
     */
    readOnlyReason?: string;
    readOnlyNoticeId?: string;
    /** What the reader has asked of this level: a filter, an order. Built from the manifest. */
    query?: ItemsQuery;
    /** Empties what is seen, for the filtered empty state's one act (§4.2). */
    onshowall?: () => void;
    /** Opens the templates, the empty collection's main way in (WB-6). */
    ontemplate?: () => void;
    /** The templates along the path as cards under the empty collection's ways (scene empty). */
    starts?: readonly { label: string; description?: string; onclick: () => void }[];
    /** The import, the empty collection's side way where no template is (E-4). */
    onimport?: () => void;
    /**
     * `LIST_EXPANDED` rather than `LIST_COLLAPSED`: every row that takes children shows them.
     *
     * The layout is not a second component and not a prop on the row — it is
     * whether the children are shown, and expanding is still what fetches them. So this opens the
     * rows as they arrive rather than reading a subtree the reader has not asked for.
     */
    isExpanded?: boolean;
    /**
     * A subtree folded to its first top-level rows (ET-3) - every row under an open one with them,
     * so a task shows its first work packages whole; *Show all* draws the rest.
     */
    rowLimit?: number;
    /** The top level is added to by the capture line its caller draws in place under the list (C-4). */
    isAddedInPlace?: boolean;
    /**
     * What the last bulk did, by entry.
     *
     * Handed in rather than read from a store, because the report belongs to the rows: a refusal
     * is about an entry and the place a reader looks for it is the row it happened to. An entry
     * that is not in the map was not part of that bulk.
     */
    lastResults?: ReadonlyMap<string, BulkResult>;
    /**
     * Asked to open an entry beside the list rather than on its page (ADR-0061 decision 4). The
     * view decides, because whether there is room beside the list is the view's width; a list
     * without it leaves the rows as the links they are.
     */
    onopen?: (itemId: string) => void;
    /** The entry open beside the list, so its row is announced as current. */
    currentId?: string;
    /** Where a link the list cannot follow itself leads: the entry's page, a copy made from it. */
    onnavigate?: (path: string) => void;
    /** Whether the reader may share an entry here (`MANAGE_MEMBERS` along the path, D5). */
    mayShare?: boolean;
    /**
     * Why the reader may not change this entry, in their words, or nothing where they may - from
     * their role along the path (UC-WRK-22 checks 1, 2). The view decides, because the role is the
     * view's to know; a row it answers for has no control that writes it, only its completion mark
     * with the reason.
     */
    changeRefusal: (item: WorkItem) => string | undefined;
    /** Whether the reader may create entries here: the add controls are drawn only then. */
    mayCreate: boolean;
    /**
     * Whether rows can be picked for the bulk bar. Only where the screen draws that bar: a list that
     * drew checkboxes nothing acts on would be asking the reader to select for nothing.
     */
    isSelectable?: boolean;
    /**
     * The collection's structure in force, as its record carries it (domain-model.md §2): what the
     * capture line recognises - several lines, a leading amount - and which types carry an
     * amount. Absent from a server that does not answer one, and then nothing is recognised.
     */
    structure?: EffectiveStructure;
    /**
     * Whether the reader may change the collection's shape (`STRUCTURE`): a simple list then
     * offers to rename its *Done* section and to choose its categories where it is used. Absent
     * for everybody else (P-05).
     */
    mayShape?: boolean;
    /** The collection's version, which a change of its structure is made against. */
    containerVersion?: number;
    /**
     * What the list draws besides each title, how it groups and where what is done goes (concept
     * round 2, §2; `listview.ts`). A collection's own list is handed the view's; a subtree draws
     * its parts with the fields an entry carries and no grouping.
     */
    arrangement?: ListArrangement;
    /** The order in force, for the column head that says it: the field and the direction. */
    sortField?: string;
    sortDir?: 'ASC' | 'DESC';
    /** A press on a sortable column head asks for that order. */
    onsort?: (field: string) => void;
    /** The fields the installation can sort by, so only those heads are buttons. */
    sortable?: readonly string[];
    /**
     * The collection's level for its tasks (build-plan §5): at COLUMNS a task's row shows the mark
     * and its column chip, at WORKFLOW the mark and its status chip; at NONE the mark alone.
     */
    stateMode?: StateMode;
    /** The Workflows module is off here: a workflow in force is paused, and its chip says so. */
    isWorkflowPaused?: boolean;
    /** The workflow the collection runs, for the status chip's names and steps. */
    workflow?: WorkflowShape;
    /**
     * An entry type's own level and workflow where it differs from the tasks' (build-plan §5: the
     * level is per entry type): a story running a workflow in a collection whose tasks stand in
     * columns shows its status, never *Keine Spalte*.
     */
    levelOfType?: (entryType: string, entryLevel: string | null | undefined, shape: string) => { readonly mode: StateMode | undefined; readonly workflow: WorkflowShape | undefined } | undefined;
    /** A desk's collection with its module on: a phone's row carries the SLA bar (§7). */
    withSla?: boolean;
    /** The custom fields' names by key, for their columns' heads. */
    customNames?: Readonly<Record<string, string>>;
    /**
     * Grouped by a parent or a level above: that level, which *Without <level>* names, and the
     * level the list shows, which a group's count names (UC-WRK-47 check 7).
     */
    groupLook?: LevelLook;
    shownLook?: LevelLook;
    /** The key of the level the list shows, where the view shows one: what the foot's add adds. */
    shownLevel?: string;
    /** A level's look by its key: a group head's symbol and colour. */
    lookOf?: (key: string) => LevelLook | undefined;
    /**
     * Grouped by a level further up (#s6c): the level of each row's parent, whose chip stands in a
     * column of its own, named by the level.
     */
    parentLook?: LevelLook;
    /** The key of `parentLook`'s level: a parent of another level is not that column's. */
    parentLevel?: string;
    /**
     * The tree is numbered (scene #s9): each row its outline number by its place among its
     * siblings, where the caller's ladder has a level that nests and the list shows no one level.
     */
    isNumbered?: boolean;
  }

  const {
    collectionId,
    root,
    isReadOnly = false,
    readOnlyReason,
    readOnlyNoticeId,
    query,
    onshowall,
    ontemplate,
    starts,
    onimport,
    isExpanded = false,
    lastResults,
    onopen,
    currentId,
    onnavigate,
    mayShare = false,
    changeRefusal,
    mayCreate,
    isSelectable = false,
    structure,
    mayShape = false,
    containerVersion,
    arrangement,
    sortField,
    sortDir = 'ASC',
    onsort,
    sortable = [],
    rowLimit,
    isAddedInPlace = false,
    stateMode,
    isWorkflowPaused = false,
    workflow,
    levelOfType,
    withSla = false,
    customNames,
    groupLook,
    shownLook,
    shownLevel,
    lookOf,
    parentLook,
    parentLevel,
    isNumbered = false,
  }: Props = $props();

  // Grouped by goals, each group is named by its goal's title, as the goal list answers it to this
  // reader (UC-WRK-49 check 8).
  let goalTitles = $state<ReadonlyMap<string, string>>(new Map());
  $effect(() => {
    if (arrangement?.grouping !== 'goals') return;
    return untrack(() => engine.subscribe<GoalList>({ path: goalsPath() }, (next) => {
      if (next.status === 'ready') goalTitles = new Map(next.data.data.map((goal) => [goal.id, goal.title]));
    }));
  });

  // A column chip reads the board's columns (an engine subscription, shared with the board's own).
  $effect(() => {
    if (stateMode !== 'COLUMNS') return;
    const wanted = collectionId;
    return untrack(() => buckets.open(wanted));
  });
  /** A task's level and the workflow it runs: its type's own where it has one, never another type's. */
  function levelFor(entry: WorkItem) {
    const own = entry.entry_type ? levelOfType?.(entry.entry_type, entry.level, entry.type) : undefined;
    return own ? { mode: own.mode, shape: own.workflow } : { mode: stateMode, shape: workflow };
  }
  function stepNameIn(shape: WorkflowShape | undefined) {
    return (_key: string, name: string | null | undefined, to: string) => {
      const status = shape?.statuses.find((each) => each.key === to);
      return name ?? (status ? statusLabel(status, t) : to);
    };
  }
  /** The state chip of a task's row at L1 and L2, or nothing where the mark alone stands. */
  function chipFor(entry: WorkItem): Chip | undefined {
    if (entry.type !== 'TASK') return undefined;
    const { mode, shape } = levelFor(entry);
    return chipOf(mode, entry, buckets.of(collectionId), shape, {
      // A list draws a state, not a board's place: an entry in no column reads open or done.
      noColumn: t(entry.completion?.is_completed ? 'app.view.done' : 'app.view.open'),
      statusName: (key) => {
        const status = shape?.statuses.find((each) => each.key === key);
        return status ? statusLabel(status, t) : key;
      },
      stepName: stepNameIn(shape),
      paused: isWorkflowPaused ? { label: t('app.entries.workflow_paused'), reason: t('app.entries.workflow_paused_reason') } : undefined,
    });
  }
  /** What one press on a row's mark does (E5): completes, reopens, or takes the next step. */
  function markFor(entry: WorkItem): Mark | undefined {
    const { mode, shape } = levelFor(entry);
    return markOf(entry.type === 'TASK' ? mode : undefined, entry, isWorkflowPaused ? 'paused' : shape, stepNameIn(shape));
  }
  let isAllRowsShown = $state(false);
  /** Where `rowLimit` cuts the rows: before the first top-level row past the limit. */
  const cutAt = $derived.by(() => {
    if (!rowLimit) return rows.length;
    let tops = 0;
    const past = rows.findIndex((row) => row.depth === 0 && ++tops > rowLimit);
    return past < 0 ? rows.length : past;
  });

  /** The groups folded now (WB-4): a group's head is a twist; kept while the list is open. */
  let folded = $state<string[]>([]);
  const isFolded = (fold: string) => folded.includes(fold);
  const toggleFold = (fold: string) => (folded = isFolded(fold) ? folded.filter((each) => each !== fold) : [...folded, fold]);

  /** Where a swipe towards the end - and the menu's *advance* - carries an entry at L2. */
  function advanceFor(item: WorkItem) {
    const mark = markFor(item);
    return mark?.kind === 'step' ? mark.choice : undefined;
  }

  /**
   * A row's one act (work-surface concept §7): the mark's - at L0 and L1 it completes or reopens
   * the entry (E6), at L2 it takes the next step. Its menu offers the same.
   */
  async function act(id: string) {
    const row = rowById.get(id);
    if (!row || isFrozen(row)) return;
    const mark = markFor(row.item);
    if (!mark) return;
    if (mark.kind !== 'step') return void toggleComplete(row.item);
    writeFailure = undefined;
    try {
      await takeMark(row.item, mark);
    } catch (error) {
      writeFailure = renderProblem(error as never, messages);
    }
  }

  /** The columns beside each title: the view's, or for a subtree what an entry carries. */
  // The collection the keys are read from (ticket.ts); a list is always one collection's.
  const keyedCollection = $derived(containers.find(collectionId));
  // A subtree is the parts' table (UC-WRK-03): type, due, person, progress beside each title.
  const fields = $derived<readonly ListField[]>(arrangement?.fields ?? (root ? ['type', 'due', 'people', 'progress'] : ['due', 'people', 'labels', 'progress']));
  /** A column's head: the list's own word, a custom field by its definition's name. */
  /**
   * A desk's own list is its queue (UC-SVC-03 check 12, scene queue): the key leads the row, before
   * its state and title, and the title's head names the request.
   */
  const isKeyFirst = $derived(withSla && fields.includes('key'));
  /**
   * Every list's row on a phone (§7, scene queue 4): title, one meta line - key, state, priority and
   * the fields - the SLA bar where the desk runs one, the person at the end; no grip, no tools, the
   * menu by a swipe or a long press.
   */
  const isPhoneRow = $derived(viewport.isCompact && !root);
  /** An entry's parts on a phone (#s7): one line each - the check, the tile, the title, due and person. */
  const isChecklistRow = $derived(viewport.isCompact && root !== undefined);
  /** The language titles are written in where an entry states none: the workspace's, which templates arrive in. */
  const contentLanguage = $derived(workspace.workspace?.default_locale);
  const statusNameOf = (key: string) => {
    const status = workflow?.statuses.find((each) => each.key === key);
    return status ? statusLabel(status, t) : key;
  };
  /** One column set per collection kind (§6.2): a desk's list names its columns as its queue does. */
  const DESK_WORDS: Partial<Record<ListField, string>> = { key: 'app.desk_queues.col_key', requester: 'app.desk_queues.col_requester', people: 'app.desk_queues.col_assignee', type: 'app.desk_queues.col_type', priority: 'app.desk_queues.col_priority', sla: 'app.desk_queues.col_sla' };
  const columnName = (field: ListField) => {
    const rolled = rolledColumn(field);
    if (rolled) return t(rolled.code, rolled.key ? { field: customNames?.[rolled.key] ?? rolled.key } : {});
    return field === 'parent' ? (parentLook?.name ?? '') : field.startsWith('cf.') ? (customNames?.[field.slice(3)] ?? field.slice(3)) : t((isKeyFirst ? DESK_WORDS[field] : undefined) ?? `app.list.col_${field}`);
  };
  /**
   * A row's tile in a place with levels: its type's own icon and colour where the type has them
   * (#s5, #s6: a story's bookmark, a bug's bug), else its level's.
   */
  function tileOf(item: WorkItem): MarkLook | undefined {
    return entryMark(entryTypes.all, item, lookOf?.(item.level ?? ''));
  }

  /** A figure of what lies below as the reader reads it: a sum the locale's way, a due its day. */
  const figureText = (value: string, field: ListField) =>
    field === 'earliest' || field === 'latest' ? formatShortMoment(value, messages.locale) : new Intl.NumberFormat(messages.locale).format(value as unknown as number);
  /** The sort key a field's column head orders by, where the installation can order by it. */
  const SORT_OF: Partial<Record<ListField | 'title', string>> = { title: 'title', due: 'due_at', amount: 'amount', people: 'assignee_id', column: 'bucket_id', sla: 'sla_due' };
  const sortOf = (field: ListField | 'title') => {
    const key = field.startsWith('cf.') ? `custom_fields.${field.slice(3)}` : SORT_OF[field];
    return key && sortable.includes(key) ? key : undefined;
  };

  /**
   * The simple arrangement (UC-WRK-25, record D6): a collection's own list whose levels in force
   * are one. Its rows sit in sections - open under their categories, *Done*, *Recently* - rather
   * than in one tree, a tap on a row ticks it, a swipe ticks or reopens it, and a still hold opens
   * its menu (ADR-0088). Every other list is drawn as it always was.
   */
  const isSimple = $derived(!root && (structure?.settings?.levels?.length ?? 0) === 1);
  const simpleLevel = $derived(structure?.settings?.levels?.[0]);
  /** What the collection calls its done entries, where somebody named them (UC-WRK-25 check 3). */
  const doneName = $derived(simpleLevel?.done_name ?? undefined);
  /** The labels the collection groups by, in their order (UC-WRK-25 check 5). */
  const categories = $derived(
    simpleLevel ? (structure?.settings?.fields?.[simpleLevel.type]?.categories ?? []) : [],
  );

  /** Whether the shape controls are drawn: the right, an active collection, a version to write against. */
  const shapes = $derived(isSimple && mayShape && !isReadOnly && containerVersion !== undefined);
  let isChoosingCategories = $state(false);
  let renamingDone = $state(false);
  let draftDoneName = $state('');

  /**
   * Names the *Done* section (UC-WRK-25 check 3): the `levels` setting is written whole, the unit
   * a structure stores, with this level's done name changed and every other part as it is.
   */
  async function saveDoneName() {
    if (!structure?.settings?.levels || !simpleLevel || containerVersion === undefined) return;
    writeFailure = undefined;
    try {
      const name = draftDoneName.trim();
      const levels = structure.settings.levels.map((level) =>
        level.type === simpleLevel?.type ? { ...level, done_name: name === '' ? null : name } : level,
      );
      await containers.setStructure(collectionId, { settings: { levels } }, containerVersion);
      announcer.say(t('app.entries.done_name_saved_announced'));
      renamingDone = false;
    } catch (error) {
      writeFailure = renderProblem(error as never, messages);
    }
  }

  /** The clock the sections are drawn at, moved on when the oldest entry under *Done* leaves it. */
  let now = $state(Date.now());

  provideReasonGroup(() => ({ id: readOnlyNoticeId ?? '', reason: isReadOnly && readOnlyNoticeId ? inheritedReason() : undefined }));

  /**
   * What this collection offers (UC-WRK-23 check 4): the twist, adding, moving and labelling follow
   * its structure in force. A level it does not offer is hidden, never deleted (domain-model.md §2):
   * a list draws no twist for children it does not hold.
   */
  const offer = $derived(offerIn(containers.find(collectionId)?.structure?.settings));
  const childTypes = (type: string) => offer.childTypes(type);
  const rootTypes = () => offer.rootTypes();
  const supports = (type: string, capability: string) => offer.supports(type, capability);
  const acceptsChild = (parentType: string, childType: string, parentDepth = 0) => offer.acceptsChild(parentType, childType, parentDepth);
  const placementOf: typeof offer.placementOf = (type, destination) => offer.placementOf(type, destination);

  /**
   * The rungs an entry may hold here, by the place's ladder; `undefined` where the ladder does not
   * say, and the shapes answer (#s6: an epic adds a story, only a story a sub-task).
   */
  const ladder = $derived(containers.find(collectionId)?.structure?.settings?.ladder ?? []);
  const childRungs = (entry: { readonly level?: string | null }) => childRungsOf(ladder, entry.level);
  /** The types an entry may hold here: its rungs' shapes, else what its shape may hold. */
  function childTypesOf(entry: { readonly type: string; readonly level?: string | null }): readonly string[] {
    const rungs = childRungs(entry);
    return rungs ? [...new Set(rungs.map((rung) => rung.shape as string))] : childTypes(entry.type);
  }

  /** The types the top level of this list may hold: the collection's roots, or the root's children. */
  const topTypes = () => (root ? childTypesOf(root) : rootTypes());

  /** Where this device keeps which levels of a subtree are open (design-system.md §11.10). */
  const expansionKey = $derived(root ? `hubtask.subtree.${root.id}` : undefined);

  function rememberedExpansion(): string[] | undefined {
    if (!expansionKey) return undefined;
    try {
      const kept = sessionStorage.getItem(expansionKey);
      return kept ? (JSON.parse(kept) as string[]) : undefined;
    } catch {
      return undefined;
    }
  }

  /** The sentence one row shows about the last bulk, or nothing where it was not in it. */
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

  /** The entries whose children are shown. Expanding one is what reads its level. */
  let expanded = $state<string[]>(rememberedExpansion() ?? []);
  /** How many direct children of a subtree start open: the rows a reader meets first. */
  const OPEN_BY_DEFAULT = 3;
  /** Whether the subtree's default - the first direct children open - has been applied once they arrived. */
  let hasDefaultExpansion = rememberedExpansion() !== undefined;

  // `untrack`, because the listener writes the store and writing it reads it,
  // so an effect that subscribes while tracking that read cancels itself before the answer lands.
  // A subtree is read whole - every level under the root in one query, unfiltered as every child
  // level is: a level per branch would be a request per branch, twice after every write.
  // The workspace's entry types, read where the workflows module is on: a row marks a type of
  // the workspace's own (UC-FLW-01 checks 6, 8).
  const showsTypes = $derived(typesShown(manifest.value));
  /**
   * The fields beside the title, each under its head: where entry types are on, the type is one of
   * them - a mark beside the title outside every column pushed the columns out of line (WB-4).
   */
  const cellFields = $derived<readonly ListField[]>([
    ...(parentLook && !root ? ['parent' as const] : []),
    ...(showsTypes && !root && !fields.includes('type') ? ['type' as const] : []),
    ...(isKeyFirst ? fields.filter((field) => field !== 'key') : fields),
  ]);
  $effect(() => {
    if (!showsTypes) return;
    return untrack(() => entryTypes.open());
  });
  // The parents' column (#s6c): a row carries its parent's id, not its title, so the list's filter
  // is read once more grouped by `parent`, one row a group, for the heads alone.
  $effect(() => {
    const wanted = collectionId;
    const asked = query;
    if (!parentLook || root) return;
    return untrack(() => items.openParents(wanted, asked?.filter ? { filter: asked.filter } : {}));
  });
  const parentHeads = $derived(parentLook && !root ? items.boardParents(collectionId) : undefined);

  $effect(() => {
    const wanted = collectionId;
    const asked = query;
    const under = root?.id;
    return untrack(() => (under ? items.openSubtree(under) : items.openCollection(wanted, asked)));
  });

  // In a subtree, the first direct children that hold anything start open, the rest and deeper
  // levels closed (design-system.md §11.8, the `task` scene) - applied once, when the first
  // level has arrived, unless this device remembers a choice. Kept whenever it changes, and only
  // for a subtree.
  $effect(() => {
    if (!root || hasDefaultExpansion) return;
    const first = items.childrenOf(root.id);
    if (first.length === 0) return;
    hasDefaultExpansion = true;
    expanded = first.filter((item) => childTypes(item.type).length > 0 && items.childrenOf(item.id).length > 0).slice(0, OPEN_BY_DEFAULT).map((item) => item.id);
  });
  $effect(() => {
    // Read first, so the effect follows `expanded` from its first run and not only once the
    // default has been applied - an early return before the read would track nothing.
    const kept = JSON.stringify(expanded);
    if (!expansionKey || !hasDefaultExpansion) return;
    try {
      sessionStorage.setItem(expansionKey, kept);
    } catch {
      // A browser that refuses storage keeps the choice for as long as the page is open.
    }
  });

  /** Opens or closes every level of the subtree: the section head's one control over all of them. */
  export function expandAll(isOpen: boolean) {
    hasDefaultExpansion = true;
    expanded = isOpen ? rows.filter((row) => row.takesChildren).map((row) => row.item.id) : [];
  }

  // The collection's labels, read once for the whole list: every row picks from the same set,
  // because a label belongs to a collection (I-W3).
  $effect(() => {
    const wanted = collectionId;
    return untrack(() => labels.open(wanted));
  });

  const available = $derived(
    labels.of(collectionId).map((entry) => ({
      id: entry.id,
      name: entry.name,
      colorToken: entry.color_token,
      description: entry.description,
    })),
  );

  async function toggleLabel(item: WorkItem, labelId: string) {
    writeFailure = undefined;
    try {
      const isOn = (item.label_ids ?? []).includes(labelId);
      await labels.setOnItem(item.id, labelId, !isOn, crypto.randomUUID());
      // Taking one off is at once, with the way back (UC-WRK-28 check 3); putting one on is its own
      // undo.
      if (isOn) offerUndo({ kind: 'label-removed', itemId: item.id, labelId, title: item.title });
      else announcer.say(t('app.labels.toggled_announced'));
    } catch (error) {
      writeFailure = renderProblem(error as never, messages);
    }
  }

  interface Row {
    readonly item: WorkItem;
    readonly depth: number;
    readonly takesChildren: boolean;
    /**
     * The level this row is ranked within, and where it sits in it.
     *
     * Carried on the row rather than looked up when a command runs, because the flattened list is
     * not the level: a row at depth 2 is ranked among its parent's children, and the rows above it
     * on screen belong to other levels. `:reorder` moves an entry within its own level and nowhere
     * else, so the level is what a command has to be answered against.
     */
    readonly siblings: readonly WorkItem[];
    readonly index: number;
    /** The entry this one sits inside, or `null` for the top level of the collection. */
    readonly parentId: string | null;
    /**
     * Where this row stands in the archive — its own, or inherited from what holds it.
     *
     * Three values rather than a boolean, because they are three different offers: an archived row
     * has an unarchive control here, a row under an archived one has that control on the thing
     * above it, and an active row has neither (I-C3, I-W4).
     */
    readonly archival: Archival;
    /** In the simple arrangement, the section the row is drawn in; ranking stays within it. */
    readonly section?: 'open' | 'done' | 'recently';
    /** Its outline number, "1.2.1", where the tree is numbered. */
    readonly outlineNumber?: string;
  }

  /**
   * Whether a row may be written to at all. Archived is read-only, whichever way it got there; and
   * so is a row the reader's role may not change.
   */
  const isFrozen = (row: Row) => row.archival !== 'active' || changeRefusal(row.item) !== undefined;

  /**
   * Whether the reader's role keeps them from changing this row: then its changing controls are
   * absent rather than off (P-05), and only the completion mark stays, with the reason.
   */
  const isRoleRefused = (row: Row) => changeRefusal(row.item) !== undefined;

  /** Why it may not, in the reader's words. There is no `disabled` boolean anywhere. */
  function frozenReason(row: Row): string | undefined {
    // A read-only list is one area with one reason, the page's notice: it outlasts any row's own
    // archive or the reader's role, since nothing in it can be changed until it is lifted (I-C3).
    if (isReadOnly) return inheritedReason();
    const refusal = changeRefusal(row.item);
    if (refusal) return refusal;
    if (row.archival === 'archived') return t('app.entries.archived');
    return undefined;
  }

  /** Why a row of a read-only list cannot be changed: the page's notice, said in its words. */
  function inheritedReason(): string {
    return readOnlyReason ?? t('app.entries.read_only');
  }

  /** A tree a filter narrows arrived whole, with the matches' ancestors: it is nested from that one answer. */
  const isTree = $derived(!root && query?.withAncestors === true);
  // What `LIST_EXPANDED` means, one row at a time: a row that takes children is open, and
  // opening it is what reads its level — so the rows that arrive are opened in turn rather than a
  // whole subtree being fetched at once. A tree a filter narrows opens its ancestors, so the matches
  // they were answered for are seen. Derived, not written by an effect: the rows' keyed blocks
  // follow it (known-traps.md, "Clients").
  const opensAll = $derived(isExpanded || isTree);
  /** The rows the layout opened and the person closed; the layout opening all again forgets them. */
  let closedByPerson = $derived.by((): readonly string[] => {
    void opensAll;
    return [];
  });
  const isRowOpen = (row: { readonly item: WorkItem; readonly takesChildren: boolean }): boolean =>
    expanded.includes(row.item.id) || (opensAll && row.takesChildren && !closedByPerson.includes(row.item.id));
  function toggleRow(row: { readonly item: WorkItem; readonly takesChildren: boolean }) {
    const id = row.item.id;
    if (isRowOpen(row)) {
      expanded = expanded.filter((each) => each !== id);
      if (opensAll) closedByPerson = [...closedByPerson, id];
    } else {
      closedByPerson = closedByPerson.filter((each) => each !== id);
      if (!opensAll || !row.takesChildren) expanded = [...expanded, id];
    }
  }

  const childrenHeld = (itemId: string): readonly WorkItem[] => (isTree ? items.treeChildrenOf(collectionId, itemId) : items.childrenOf(itemId));
  /** How many entries of the tree the filter keeps; the rest are their ancestors (UC-WRK-49 check 3). */
  const treeMatches = $derived(isTree ? items.inCollection(collectionId).filter((item) => item.matched !== false).length : 0);

  /** Numbered only as the collection's own tree: a subtree and the simple list are not the outline. */
  const numbersRows = $derived(isNumbered && !root && !isSimple);
  const outlineLevels = $derived(outlineLevelsOf(ladder));
  /** The visible rows, in the order the eye walks them. */
  function flatten(
    parents: readonly WorkItem[],
    depth: number,
    parentId: string | null,
    isUnderArchive: boolean,
    prefix = '',
  ): Row[] {
    const rows: Row[] = [];
    // A top row of a level beside the outline (the RAID log, #s9) takes no number and counts none.
    let numbered = 0;
    parents.forEach((item, index) => {
      const outlined = numbersRows && (prefix !== '' || !item.level || !ladder.some((rung) => rung.key === item.level) || outlineLevels.has(item.level));
      const outlineNumber = outlined ? `${prefix === '' ? '' : `${prefix}.`}${++numbered}` : undefined;
      const archival = archivalOfItem(item, isUnderArchive);
      // Whether it *may* hold children is the collection's answer; whether it *does* is what the
      // row's counts say, or its children once read - a twist that opens onto nothing is a promise
      // the row cannot keep (concept round 3). Where neither is known yet, the type decides.
      const known = item.counts ? item.counts.parts > 0 : undefined;
      const held = isTree ? childrenHeld(item.id).length > 0 : items.hasChildrenOf(item.id) ? items.childrenOf(item.id).length > 0 : undefined;
      const row = {
        item,
        depth,
        takesChildren: childTypesOf(item).length > 0 && (held ?? known ?? true),
        siblings: parents,
        index,
        parentId,
        archival,
        outlineNumber,
      };
      rows.push(row);
      if (isRowOpen(row)) {
        // Only an archived collection reaches the rows under an entry - `isReadOnly` here. An
        // archived entry freezes itself, not its children (lifecycle.ts, `isBelowArchived`).
        rows.push(
          ...flatten(childrenHeld(item.id), depth + 1, item.id, isBelowArchived(archival, isReadOnly), outlineNumber ?? ''),
        );
      }
    });
    return rows;
  }

  /** The simple arrangement's sections, from the level the list reads (`simplelist.ts`). */
  const sections = $derived<Sections<WorkItem> | undefined>(
    isSimple
      ? partition(items.inCollection(collectionId), now, categories, new Set(available.map((label) => label.id)))
      : undefined,
  );

  // A timer to the moment the oldest entry under *Done* reaches its 24 hours, so the sections
  // re-sort then rather than at the next read.
  $effect(() => {
    const boundary = sections?.nextBoundary;
    if (boundary === undefined) return;
    const timer = setTimeout(() => (now = Date.now()), Math.max(0, boundary - Date.now()) + 1);
    return () => clearTimeout(timer);
  });

  /** *Recently*, at the list's end (UC-WRK-25 check 4): choosing one reopens it. */
  const recentlyShown = $derived(sections ? sections.recently : []);

  /** The rows of one section: ranked among their own group, so a drag and a rank stay in it. */
  function sectionRows(entries: readonly WorkItem[], section: 'open' | 'done' | 'recently'): Row[] {
    return entries.map((item, index) => ({
      item,
      depth: 0,
      takesChildren: false,
      siblings: entries,
      index,
      parentId: null,
      archival: archivalOfItem(item, isReadOnly),
      section,
    }));
  }

  const rows = $derived(
    sections
      ? [
          ...sections.open.flatMap((group) => sectionRows(group.entries, 'open')),
          ...sectionRows(sections.done, 'done'),
          ...sectionRows(recentlyShown, 'recently'),
        ]
      : flatten(root ? items.childrenOf(root.id) : isTree ? items.treeChildrenOf(collectionId, null) : items.inCollection(collectionId), 0, root?.id ?? null, isReadOnly),
  );
  const rowById = $derived(new Map(rows.map((row) => [row.item.id, row])));

  /** A day as the reader reads it, YYYY-MM-DD in their zone: what a due band compares. */
  function dayIn(at: number | string, zone: string): string {
    const parts = new Intl.DateTimeFormat('en-CA', { timeZone: zone, year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(new Date(at));
    const part = (type: string) => parts.find((each) => each.type === type)?.value ?? '';
    return `${part('year')}-${part('month')}-${part('day')}`;
  }

  /**
   * The top level in groups and what is done apart (L4, L5; `listview.ts`): for a collection's own
   * list that is not the simple one, whose sections already are its groups.
   */
  const arranged = $derived.by(() => {
    if (!arrangement || root || sections) return undefined;
    const zone = actor.zone;
    const today = dayIn(now, zone);
    const weekEnd = dayIn(now + 6 * 86_400_000, zone);
    const columnOrder = buckets.of(collectionId).map((bucket) => bucket.id);
    const labelOrder = available.map((label) => label.id);
    // Grouped by a parent or by goals, the server made the groups: a row stands in the group it was
    // answered in, the first where it was answered in several (an entry serving two goals).
    const byParent = isServerGrouping(arrangement.grouping);
    const served = byParent ? items.collectionGroups(collectionId) : [];
    const servedKey = new Map<string, string | null>();
    for (const group of served) for (const item of group.data) if (!servedKey.has(item.id)) servedKey.set(item.id, group.key ?? null);
    const keyOf = (row: Row): string | null => {
      if (byParent) return servedKey.get(row.item.id) ?? null;
      switch (arrangement.grouping) {
        case 'type':
          return typeOf(entryTypes.all, row.item.type, row.item.entry_type)?.key ?? row.item.entry_type ?? null;
        case 'column':
          return row.item.bucket_id ?? null;
        case 'status':
          return row.item.status ?? null;
        case 'assignee':
          return row.item.assignee_id ?? null;
        case 'category':
          return labelOrder.find((id) => (row.item.label_ids ?? []).includes(id)) ?? null;
        case 'due':
          return dueBandOf(row.item.due_at ? dayIn(row.item.due_at, row.item.due_time_zone ?? zone) : undefined, today, weekEnd);
        default:
          return null;
      }
    };
    const order = byParent
      ? served.flatMap((group) => (group.key === null || group.key === undefined ? [] : [group.key]))
      : arrangement.grouping === 'column'
        ? columnOrder
        : arrangement.grouping === 'status'
          ? (workflow?.statuses ?? []).map((status) => status.key)
        : arrangement.grouping === 'category'
          ? labelOrder
          : arrangement.grouping === 'due'
            ? [...DUE_BANDS]
            : arrangement.grouping === 'type'
              ? typeOrder(entryTypes.all).map((type) => type.key)
              : [];
    return groupRows(rows, {
      depthOf: (row) => row.depth,
      keyOf,
      isDone: (row) => row.item.completion?.is_completed ?? false,
      order,
      done: arrangement.done,
      grouping: arrangement.grouping,
    });
  });

  /** Grouped or put in another order, the list is not the manual order, so nothing is dragged. */
  /** Every group ends in its own add line (L-6): the foot then adds no second one under them. */
  const hasGroupAdds = $derived(
    !root && arrangement !== undefined && !sections && (arrangement.grouping === 'column' || (arrangement.grouping === 'status' && withSla)),
  );
  const isArranged = $derived((arrangement !== undefined && arrangement.grouping !== 'none' && !sections) || query?.sort !== undefined);
  /** Whether the done group stands open. Folded, as the concept draws it. */
  let isDoneOpen = $state(false);

  /** Grouped by status, the group's head says the status, so a top row draws no chip of its own (L-2). */
  const isByStatus = $derived(arranged !== undefined && arrangement?.grouping === 'status');
  const rowChipOf = (row: Row) => (isByStatus && row.depth === 0 ? undefined : chipFor(row.item));
  /** A status column of its own before the titles, so every title starts at one place (N12). */
  const hasStateColumn = $derived(!isKeyFirst && !root && rows.some((row) => rowChipOf(row) !== undefined));
  /** A status group's badge, as the queue draws it; every other grouping's head is its name. */
  function groupBadge(key: string | null): 'success' | 'info' | 'neutral' | undefined {
    if (arrangement?.grouping !== 'status') return undefined;
    return groupTone(workflow?.statuses.find((each) => each.key === key)?.category);
  }

  /** A group's heading: the value it is grouped by, in words. */
  function groupName(key: string | null): string {
    switch (arrangement?.grouping) {
      case 'type':
        return key === null ? t('app.list.type_none') : typeName(key);
      case 'column':
        return key === null ? t('app.board.unbucketed') : (buckets.of(collectionId).find((bucket) => bucket.id === key)?.name ?? key);
      case 'status':
        return key === null ? t('app.desk_queues.no_status') : statusNameOf(key);
      case 'assignee':
        return key === null ? t('app.list.nobody') : (accounts.nameOf(key) ?? t('app.people.unnamed'));
      case 'category':
        return categoryName(key);
      case 'due':
        return key === null ? t('app.list.due_none') : t(`app.list.due_${key}`);
      case 'goals':
        return key === null ? t('app.list.no_goal') : (goalTitles.get(key) ?? t('app.list.goal_unread'));
      default:
        return '';
    }
  }

  /** A type's name: its own, a level's own type named after its level, an unread key as itself. */
  function typeName(key: string): string {
    return typeNameOf(entryTypes.all, key, (level) => t('app.entry_types.level', { level }));
  }

  /** The TYPE column's word: a level's own type is called by its level as the place names it (#s7: *Sub-task*). */
  const typeWord = (type: { readonly key: string; readonly system?: boolean }, level: string | null | undefined): string =>
    (type.system && level ? lookOf?.(level)?.name : undefined) ?? typeName(type.key);

  /** A category's heading: its label's name, or the words for the entries that carry none. */
  function categoryName(category: string | null): string {
    if (category === null) return t('app.entries.no_category');
    return available.find((label) => label.id === category)?.name ?? t('app.entries.no_category');
  }

  /** The row whose amount is being changed from its menu. */
  let amending = $state<Row | undefined>(undefined);
  let draftAmount = $state('');
  /** The row whose category is being chosen from its menu. */
  let categorising = $state<Row | undefined>(undefined);
  /** The entry whose labels are chosen in a bottom sheet on a phone (page-system §5.1: a popover's phone form). */
  let labelling = $state<WorkItem | undefined>(undefined);

  // In the collection's list only an open row's level is read; a subtree arrived whole, so a
  // closed row there already knows what it hides and nothing more is read.
  const readIds = $derived(
    root || isTree ? [] : opensAll ? [...expanded, ...rows.filter((row) => row.takesChildren && !expanded.includes(row.item.id)).map((row) => row.item.id)] : expanded,
  );
  // Keyed by the ids as one string: reading a level writes the store, the store rebuilds the rows,
  // and a fresh array of the same ids would re-run this effect and re-read the level - forever.
  const readKey = $derived(readIds.join(' '));
  $effect(() => {
    const open = readKey === '' ? [] : readKey.split(' ');
    return untrack(() => {
      const stops = open.map((id) => items.openChildren(id));
      return () => {
        for (const stop of stops) stop();
      };
    });
  });

  /** What a row hides or shows: its direct children's completion, once they have been read. */
  function progressOf(itemId: string): { done: number; total: number } | undefined {
    if (!items.hasChildrenOf(itemId)) return undefined;
    const children = items.childrenOf(itemId);
    return { done: children.filter((child) => child.completion?.is_completed).length, total: children.length };
  }

  /** The moment standing, and which row of this level carries it. */
  const moment = $derived(celebration.current);
  const slotRowId = $derived.by(() => {
    if (!moment) return undefined;
    if (moment.tier === 2 && moment.reason === 'parent' && moment.item.parent_id
      && rows.some((row) => row.item.id === moment.item.parent_id)) {
      return moment.item.parent_id;
    }
    return moment.item.id;
  });
  // Leaving the screen lets the moment go: a slot nobody is looking at is not a moment.
  $effect(() => () => celebration.dismiss());

  /**
   * The entries on screen, in the order they are drawn.
   *
   * What a range is measured through and what "select every entry on screen" means. Rows that have
   * left — filtered away, moved, trashed by somebody else — are dropped from the selection here,
   * because a bar acting on an entry nobody can see is a bar acting in the dark.
   */
  const visibleIds = $derived(rows.map((row) => row.item.id));

  $effect(() => {
    selection.keepVisible(visibleIds);
  });
  // Not called `state`: a variable of that name collides with the `$state` rune in what the
  // compiler generates, and the error it produces names a line that looks unrelated.
  const levelState = $derived(items.stateOf(root ? `subtree:${root.id}` : `container:${collectionId}`));
  const listPage = $derived(items.collectionPage(collectionId));
  let isLoadingMore = $state(false);
  let moreFailed = $state<string | undefined>(undefined);
  async function loadMore() {
    if (isLoadingMore) return;
    isLoadingMore = true;
    moreFailed = undefined;
    try {
      await items.loadMoreCollection(collectionId);
    } catch {
      moreFailed = t('app.entries.load_more_failed');
    } finally {
      isLoadingMore = false;
    }
  }
  let isLoadingGroups = $state(false);
  let groupsFailed = $state<string | undefined>(undefined);
  async function loadMoreGroups() {
    if (isLoadingGroups) return;
    isLoadingGroups = true;
    groupsFailed = undefined;
    try {
      await items.loadMoreGroups(collectionId);
    } catch {
      groupsFailed = t('app.entries.load_more_failed');
    } finally {
      isLoadingGroups = false;
    }
  }
  /** The groups reading their next rows, and those whose next rows did not arrive, by key. */
  let groupsLoading = $state<Record<string, boolean>>({});
  let groupFailed = $state<Record<string, boolean>>({});
  async function loadMoreInGroup(key: string | null) {
    const at = key ?? '';
    if (groupsLoading[at]) return;
    groupsLoading = { ...groupsLoading, [at]: true };
    groupFailed = { ...groupFailed, [at]: false };
    try {
      await items.loadMoreInGroup(collectionId, key);
    } catch {
      groupFailed = { ...groupFailed, [at]: true };
    } finally {
      groupsLoading = { ...groupsLoading, [at]: false };
    }
  }
  /** A group the server made, by its head's title or the words for the group without one. */
  function servedGroupName(key: string | null): string {
    if (arrangement?.grouping === 'goals') return groupName(key);
    const head = items.collectionGroups(collectionId).find((each) => (each.key ?? null) === key)?.head;
    if (head?.available && head.title) return head.title;
    return key === 'UNAVAILABLE' ? t('app.view.not_available') : t('app.view.without_level', { level: groupLook?.name ?? '' });
  }
  const failure = $derived(
    levelState?.status === 'failed' ? renderProblem(levelState.error, messages) : undefined,
  );

  let writeFailure = $state<ReturnType<typeof renderProblem> | undefined>(undefined);

  /** Whether the collection's fields in force give this type an amount. */
  const offersAmount = (type: string) =>
    (structure?.settings?.fields?.[type]?.capabilities ?? []).includes('AMOUNT');

  /**
   * What the control at the end of the top level says: "Add an entry" in a collection; in a
   * subtree the name of what it adds, because "Add a work package" under a task says which level
   * the reader is adding to. A collection whose one top level carries a name a person gave it says
   * that name - "Add item" - since "entry" would be the one place the level went unnamed
   * (UC-WRK-23 check 6).
   */
  const addLabel = $derived.by(() => {
    if (topTypes().length !== 1) return t('app.entries.add');
    const words = offer.level(topTypes()[0] ?? '');
    return root || words.name !== undefined ? words.add : t('app.entries.add');
  });

  /**
   * The page head's primary action: opens the form at the list's end and focuses into it,
   * exactly as the button at the end does. Exported so the view can ask without owning the
   * form's state, which is the list's.
   */
  export function addEntry(several = false) {
    if (isReadOnly || !mayCreate || topTypes().length === 0) return;
    captureField.open({ collectionId, parentId: root?.id, types: topTypes(), mode: several ? 'lines' : 'one', keepsOpen: isSimple });
  }

  /**
   * Every add control here opens capture pointed at where it stands (design-system.md §11.8): the
   * collection, the entry it goes under, the levels that may go there - so the list, a row's ＋ and
   * the entry page's subtree add the way the bar's *Capture* does, through one field.
   */
  function startAdding(under: string, type?: string, kind?: string) {
    const row = under === 'root' ? undefined : rows.find((each) => each.item.id === under)?.item;
    const parentId = under === 'root' ? root?.id : row?.id;
    const types = type ? [type] : under === 'root' ? topTypes() : row ? childTypesOf(row) : [];
    captureField.open({ collectionId, parentId, parentTitle: row?.title, types, ...(kind ? { kind } : {}), keepsOpen: isSimple && under === 'root' });
  }

  /**
   * The controls at the end of the top level: one "Add an entry" in a collection, and in a subtree
   * one per type the entry may hold - "Add a work package" and "Add an activity" under a task - so
   * that the reader names the level by the control rather than by a chooser in the form.
   */
  /**
   * A view of one level (#s6: features by epic) adds that level at its foot, by its first type, and
   * says so; where no type names it, the foot says *Entry*, never a level the view does not show.
   */
  const shownRung = $derived(shownLevel && !root ? ladder.find((rung) => rung.key === shownLevel) : undefined);
  const footKind = $derived.by(() => {
    const key = showsTypes ? shownRung?.entry_types?.[0] : undefined;
    return key && entryTypes.all.some((type) => type.key === key && !type.archived) ? key : undefined;
  });

  /** The foot's add: in a view of one level, that level by its type; else what the top holds. */
  function startFootAdding(type?: string) {
    if (root || !footKind) startAdding('root', type);
    else startAdding('root', shownRung?.shape, footKind);
  }

  /** The foot's add in a collection: the level's own name where a person gave it one (UC-WRK-23 check 6). */
  const footAddLabel = $derived.by(() => {
    const group = keyedCollection?.name ?? '';
    if (shownRung) return footKind && shownLook ? t('app.entries.add_named_in', { name: shownLook.name, group }) : t('app.entries.add_in', { group });
    const name = topTypes().length === 1 ? offer.level(topTypes()[0] ?? '').name : undefined;
    return name !== undefined ? t('app.entries.add_named_in', { name, group }) : t('app.entries.add_in', { group });
  });

  const addControls = $derived(
    root && topTypes().length > 1
      ? topTypes().map((type) => ({ type, label: offer.level(type).add }))
      : [{ type: undefined, label: addLabel }],
  );

  /**
   * Ranks a row within its level — the whole command path, in one function.
   *
   * **Built first, and the pointer path is measured against it.** WCAG 2.2 SC 2.5.7 wants a
   * single-pointer alternative to every dragging movement, and a rank change is a command before
   * it is a gesture: a menu item and a key press are this call, and so is a drag. Built the other
   * way round it would be a retrofit, and the retrofit is what an audit finds.
   *
   * The `Idempotency-Key` is minted **per intent**. Pressing "move down" twice is two intents and
   * moves the entry twice, which is what the reader asked for; one press delivered twice — a proxy
   * retry, a flaky connection — is one key and the server replays its own answer rather than
   * moving anything a second time.
   *
   * Nothing is inserted into the list by hand. The write invalidates `/items` and the level is
   * read again, so the order on screen is the server's order rather than this component's guess at
   * it — which is also what makes a second client's move appear rather than being overwritten.
   */
  async function rank(row: Row, command: RankCommand) {
    const target = rankTarget(command, row.index, row.siblings.length);
    if (target === null) return;
    await rankTo(row, target);
  }

  /** The call itself, once something — a command, a key or a drag — has named the position. */
  async function rankTo(row: Row, target: number) {
    writeFailure = undefined;
    try {
      await items.reorder(
        row.item.id,
        anchorFor(row.siblings, row.item.id, target),
        row.item.version,
        crypto.randomUUID(),
      );
      // Said out loud, because a rank change is invisible to a screen reader: the focused control
      // did not change and neither did its name, and the list quietly rearranged itself.
      announcer.say(
        t('app.rank.announced', {
          title: row.item.title,
          position: target + 1,
          count: row.siblings.length,
        }),
      );
    } catch (error) {
      writeFailure = renderProblem(error as never, messages);
    }
  }

  /**
   * The keyboard shortcuts, on the level rather than on a row.
   *
   * Listened for rather than bound in the markup: a `<div>` with an `onkeydown` is a static element
   * with an interaction, which Svelte warns about and is right to — the handler here belongs to the
   * *list*, and the events reach it from the row controls that are properly focusable. Attaching it
   * in an effect also means it is removed when the list is, with nothing for a caller to forget.
   */
  let level = $state<HTMLElement | null>(null);

  /**
   * Whether the fields stand in columns under their heads: only where the heads - the title's
   * least room (`layout.list.title`) and each field's column - fit the list's own width, which a
   * viewport query cannot know beside a wide sidebar. The head is laid out either way and its
   * overflow is the answer, so no width is written here; once in columns it stays while it fits.
   */
  let fieldsHead = $state<HTMLElement | null>(null);
  let hasColumns = $state(false);
  /**
   * How many fields stand as columns: those that fit beside the title's least room, in the
   * arrangement's order; the rest go to the row's meta line under the title (§7, the tablet's
   * rule, at every width with a head) - so a list always has its head (WB-4). Every head cell is
   * laid out, a column that does not fit out of sight, so its width is known to grow back.
   */
  let fitCount = $state(Number.POSITIVE_INFINITY);
  /** The fields standing in columns, and those the meta line under the title carries. */
  const columnFields = $derived(hasColumns ? cellFields.slice(0, fitCount) : cellFields);
  const metaFields = $derived(hasColumns ? cellFields.slice(fitCount) : []);
  $effect(() => {
    const head = fieldsHead;
    if (!head) return;
    const measure = () => {
      const style = getComputedStyle(head);
      const title = head.querySelector<HTMLElement>('.title-head');
      const gap = Number.parseFloat(style.columnGap) || 0;
      // The desk's key and the status column lead the title; their room is not the title's.
      const leads = [...head.querySelectorAll<HTMLElement>('.key-head, .state-head')].reduce((sum, lead) => sum + lead.offsetWidth + gap, 0);
      // Where no pointer hovers, a row's tools stay in it and take their room from the title too.
      const tools = matchMedia('(hover: none)').matches ? (level?.querySelector<HTMLElement>('.tools')?.offsetWidth ?? 0) : 0;
      let room = head.clientWidth - (Number.parseFloat(style.paddingInlineStart) || 0) - (Number.parseFloat(style.paddingInlineEnd) || 0)
        - (title ? Number.parseFloat(getComputedStyle(title).flexBasis) || 0 : 0) - leads - (tools > 0 ? tools + gap : 0);
      let count = 0;
      for (const cell of head.querySelectorAll<HTMLElement>('.cells > .col-head')) {
        room -= cell.offsetWidth + gap;
        if (room < 0) break;
        count += 1;
      }
      fitCount = count;
      hasColumns = style.display !== 'none';
    };
    // No first measure here: the observer's first answer arrives before the frame is painted, and
    // a write from this effect would break the keyed columns' update (known-traps.md, "Clients").
    const observer = new ResizeObserver(measure);
    observer.observe(head);
    if (level) observer.observe(level);
    return () => observer.disconnect();
  });

  $effect(() => {
    const node = level;
    if (!node) return;

    const onKeydown = (event: KeyboardEvent) => {
      const id = (event.target as Element | null)?.closest?.('[data-row]')?.getAttribute('data-row');
      const row = rows.find((each) => each.item.id === id);
      if (!row) return;
      if (walk(event, node, row.item.id)) return;
      if (isFrozen(row)) return;

      const target = rankIntent(event, row.index, row.siblings.length);
      if (target === null) return;
      // Alt+Down scrolls in some engines. The command is answered, so the scroll is not.
      event.preventDefault();
      void rank(row, keyCommand(event));
    };

    node.addEventListener('keydown', onKeydown);
    return () => node.removeEventListener('keydown', onKeydown);
  });

  /** A row's title, the link `ListRow` draws for it. */
  const TITLE = '[data-row] .task-row > .row > .content';

  /**
   * The table's keys (WB-4): ↑ and ↓ walk from a row's title to the next one's, Enter opens it (the
   * title is a link), Space on it picks it for the bulk bar. Alt with the arrows stays the rank's.
   */
  function walk(event: KeyboardEvent, node: HTMLElement, id: string): boolean {
    if (event.altKey || event.ctrlKey || event.metaKey) return false;
    // On a row's mark ↓ opens the state's menu where a chip beside it has one (design §3.1, the
    // mark's own key); a mark alone - a list without columns - walks to the next row's mark.
    const mark = (event.target as Element).closest<HTMLElement>('[data-row] .state-mark');
    if (mark && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
      if (event.key === 'ArrowDown' && mark.closest('[data-row]')?.querySelector('button[data-state-chip]')) return false;
      const marks = [...node.querySelectorAll<HTMLElement>('[data-row] .state-mark')];
      const next = marks[marks.indexOf(mark) + (event.key === 'ArrowDown' ? 1 : -1)];
      if (!next) return false;
      event.preventDefault();
      next.focus();
      return true;
    }
    // The row's own title, never a `.content` around the list (the frame has one): the mark and
    // the chip beside the title keep their keys - Space on the mark is its press, not a pick.
    const title = (event.target as Element).closest(TITLE);
    if (!title) return false;
    if (event.key === ' ' && isSelectable) {
      event.preventDefault();
      selection.pick(visibleIds, id, { range: event.shiftKey });
      return true;
    }
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return false;
    const titles = [...node.querySelectorAll<HTMLElement>(TITLE)];
    const next = titles[titles.indexOf(title as HTMLElement) + (event.key === 'ArrowDown' ? 1 : -1)];
    if (!next) return false;
    event.preventDefault();
    next.focus();
    return true;
  }

  /** Which command a press was, once `rankIntent` has said it is one at all. */
  function keyCommand(event: KeyboardEvent): RankCommand {
    if (event.key === 'ArrowUp') return event.shiftKey ? 'top' : 'up';
    return event.shiftKey ? 'bottom' : 'down';
  }

  /**
   * The entry this row would move inside: the sibling directly above it.
   *
   * "Another parent" is a position the reader can see, so it is a command rather than a picker —
   * the sibling above is the one destination that needs no list of everything. Whether the move is
   * permitted is the **manifest's** answer and not this component's: a work package holds
   * activities on one installation and something else on the next, and `domain-model.md` §2's
   * extension example is only true if nothing here spells the three names out.
   */
  const previousSibling = (row: Row): WorkItem | undefined => row.siblings[row.index - 1];

  /** Why an entry cannot move inside the one above it, or nothing. */
  function insideReason(row: Row): string | undefined {
    const frozen = frozenReason(row);
    if (frozen) return frozen;
    const target = previousSibling(row);
    if (!target) return t('app.move.nothing_above');
    const verdict = acceptsChild(target.type, row.item.type, row.depth);
    if (verdict.status === 'permitted') return undefined;
    // The server's own code where there is one, so a prediction and a refusal read the same way.
    return verdict.status === 'refused' ? offer.refusal(verdict) : t('app.move.moving');
  }

  /** The entry a row moves out to: its parent's parent, or `null` for the collection's top level. */
  function grandParentOf(row: Row): string | null {
    const parent = rows.find((each) => each.item.id === row.parentId);
    // In a subtree the top level's parent is the root, which is not a row: its parent is the root's.
    return parent ? parent.parentId : root && row.parentId === root.id ? root.parent_id ?? null : null;
  }

  /**
   * Why a row cannot move out one level, or nothing.
   *
   * The server answers a move with the placement rules (`Place`): an activity may sit in a task or
   * a work package and never at the top of a collection, so "out" from a task is a refusal the
   * screen can know beforehand (P-05). The destination's stored depth goes to the verdict; where
   * the entry above is not loaded here, the move is offered and the server answers.
   */
  function outReason(row: Row): string | undefined {
    const frozen = frozenReason(row);
    if (frozen) return frozen;
    if (!row.parentId) return t('app.move.already_top');
    const grandParentId = grandParentOf(row);
    const above =
      grandParentId === null
        ? null
        : (rows.find((each) => each.item.id === grandParentId)?.item ??
          (root?.id === grandParentId ? root : items.find(grandParentId)));
    const verdict = placementOf(
      row.item.type,
      above === null ? null : above?.depth === undefined ? undefined : { type: above.type, depth: above.depth },
    );
    return verdict.status === 'refused' ? offer.refusal(verdict) : undefined;
  }

  /**
   * The row's menu: the one every surface draws (UC-WRK-28 check 1), with this level's reasons. A
   * simple list's adds its amount and its category, which its still hold opens with *Select* first
   * (ADR-0088).
   */
  /** What the ＋ under a row says: the one level it adds, or "something" where it may add several. */
  function addInsideLabel(row: Row): string {
    const rungs = childRungs(row.item);
    const rung = rungs?.length === 1 ? rungs[0] : undefined;
    if (rung) return t('app.level.add_inside', { level: lookOf?.(rung.key)?.name ?? rung.name ?? offer.level(rung.shape).label, title: row.item.title });
    const types = childTypesOf(row.item);
    return types.length === 1 ? offer.level(types[0] ?? '').addInside(row.item.title) : t('app.entries.add_child', { title: row.item.title });
  }

  function menuItems(row: Row) {
    const next = isFrozen(row) ? undefined : advanceFor(row.item);
    const menu = entryMenu(
      {
        sendsLinks: platform.sendLink !== undefined,
        surface: root ? 'subtree' : isSimple ? 'simple' : isSelectable ? 'list' : 'subtree',
        item: {
          title: row.item.title,
          isCompleted: row.item.completion?.is_completed ?? false,
          hasDue: Boolean(row.item.due_at),
        },
        archival: row.archival,
        isCollectionReadOnly: isReadOnly,
        mayChange: !isRoleRefused(row),
        mayCreate,
        mayShare,
        carries: (capability) => supports(row.item.type, capability).status === 'permitted',
        level: {
          index: row.index,
          count: row.siblings.length,
          aboveTitle: previousSibling(row)?.title,
          insideReason: insideReason(row),
          outReason: outReason(row),
        },
        simple: {
          amount: offersAmount(row.item.type),
          category: categories.length > 0 && supports(row.item.type, 'LABELS').status === 'permitted',
        },
      },
      t,
    );
    // A phone's row draws no ＋ (§7: title, meta line, SLA bar); adding inside it stays a press
    // away in its menu, after *Select* and *Open*.
    if (isPhoneRow && row.archival === 'active' && mayCreate && row.takesChildren) {
      const at = menu.findIndex((item) => item.id !== 'select' && item.id !== 'open');
      const inside = { id: 'add-inside', label: addInsideLabel(row) };
      menu.splice(at === -1 ? menu.length : at, 0, inside);
    }
    if (!next) return menu;
    // The swipe's act at L1 and L2, without the gesture (WCAG 2.5.7): after *Select* and *Open*.
    const at = menu.findIndex((item) => item.id !== 'select' && item.id !== 'open');
    const advance = { id: 'advance', label: t('app.entries.advance', { name: next.label }) };
    return at === -1 ? [...menu, advance] : [...menu.slice(0, at), advance, ...menu.slice(at)];
  }

  /** The menus of the rows, so a right click, a key or a long press can open one. */
  const menus = $state<Record<string, EntryMenu | undefined>>({});
  /** Each row's state chip, whose menu ↓ on the mark beside it opens. */
  const chips = $state<Record<string, StateChip | undefined>>({});
  let actions = $state<EntryActions | undefined>(undefined);

  /**
   * The pointer path, and it reaches the same call.
   *
   * A drag names a **position**, which is the number the menu items already name, so the two
   * cannot come to disagree about where the fourth row lands — and a drag that ends where it
   * began writes nothing, which is what makes thinking better of it free.
   *
   * The level is the row's own, and a drag stays in it: `:reorder` is a rank within a level, and a
   * gesture that reparented an entry by drifting over another level's rows would be performing
   * `:move` without the reader asking for it. Changing the parent is the menu's, where it is a
   * decision rather than a slip.
   */
  const rowIdAt = (target: EventTarget | null) =>
    (target as Element | null)?.closest?.('[data-row]')?.getAttribute('data-row') ?? undefined;

  /**
   * A right click, the context-menu key and a long press open the row's menu (ADR-0088): a still
   * hold opens it on release, *Select* first; a hold on the grip that moves is the drag's.
   */
  $effect(() => {
    const node = level;
    // The simple arrangement reads a finger its own way, in the effect below.
    if (!node || isSimple) return;
    return attachEntryGestures(node, {
      idAt: rowIdAt,
      open: (id) => menus[id]?.open(0),
      ignore: '[data-grip]',
      swipe: selection.isOn ? undefined : { toEnd: (id) => void act(id), toStart: (id) => menus[id]?.open(0) },
    });
  });

  /**
   * `Ctrl`/`⌘`-click picks a row (UC-WRK-28 check 4), where the screen has a bar to act on it. On the
   * level itself, for the reason the key handler beside it is there: a `<div>` carrying an
   * interaction is a static element with one, and Svelte is right to warn.
   */
  $effect(() => {
    const node = level;
    if (!node || !isSelectable) return;
    // The capture phase, because the row is a link and the router listens for the click after it.
    const onClick = (event: MouseEvent) => {
      if (!(event.metaKey || event.ctrlKey)) return;
      const id = rowIdAt(event.target);
      if (!id) return;
      event.preventDefault();
      event.stopPropagation();
      selection.pick(visibleIds, id);
    };
    node.addEventListener('click', onClick, true);
    return () => node.removeEventListener('click', onClick, true);
  });

  /**
   * A simple list's row under a finger and a pointer (UC-WRK-25 check 6, ADR-0088): the checkbox
   * ticks and the row opens (design-system.md §11.8) - a tap on the row's start, a target of at
   * least 44 points around the small box, ticks it; a tap anywhere else but its controls opens the
   * entry. A swipe towards the inline end ticks an open entry and reopens a done one; a still hold
   * opens the entry menu when the finger lifts, *Select* first, and ticks nothing. The grip still
   * drags, and `Ctrl`/`Cmd`-click still selects. A tap on the checkbox itself is the checkbox's,
   * and the row lets it be, so nothing is ticked twice.
   */
  $effect(() => {
    const node = level;
    if (!node || !isSimple) return;
    let press: { id: string; start: Point; acted: boolean } | undefined;
    let swallowsClick = false;
    const idAt = (target: EventTarget | null) =>
      (target as Element | null)?.closest?.('[data-row]')?.getAttribute('data-row') ?? undefined;
    const isRtl = () => getComputedStyle(node).direction === 'rtl';
    const onDown = (event: PointerEvent) => {
      swallowsClick = false;
      press = undefined;
      if (event.pointerType === 'mouse' || selection.isOn) return;
      const id = idAt(event.target);
      if (!id || (event.target as Element).closest('[data-grip]')) return;
      // The screen edge's band is the platform's back gesture.
      if (startsAtEdge(event.clientX, window.innerWidth, edgeInset(node))) return;
      press = { id, start: { x: event.clientX, y: event.clientY, at: event.timeStamp }, acted: false };
    };
    const onMove = (event: PointerEvent) => {
      if (!press || press.acted) return;
      const gesture = classify(
        press.start, { x: event.clientX, y: event.clientY, at: event.timeStamp }, swipeThreshold(node), isRtl(),
      );
      if (gesture === 'swipe-end') {
        press.acted = true;
        swallowsClick = true;
        void act(press.id);
      } else if (gesture === 'swipe-start') {
        press.acted = true;
        swallowsClick = true;
        menus[press.id]?.open(0);
      } else if (gesture !== 'pending' && gesture !== 'hold') {
        press = undefined;
      }
    };
    const onUp = (event: PointerEvent) => {
      if (press && !press.acted && event.timeStamp - press.start.at >= GESTURE_HOLD_MS) {
        menus[press.id]?.open(0);
        swallowsClick = true;
      }
      press = undefined;
    };
    const onCancel = () => (press = undefined);
    // A right click and the context-menu key open the same menu, as on every surface
    // (`entryGestures.ts`); a finger's long press is the release's, not the browser's menu.
    const onContextMenu = (event: MouseEvent) => {
      const id = idAt(event.target);
      if (!id) return;
      if ((event as PointerEvent).pointerType === 'touch' || press !== undefined) {
        event.preventDefault();
        return;
      }
      if (event.shiftKey) return;
      event.preventDefault();
      menus[id]?.open(0);
    };
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== 'ContextMenu' && !(event.key === 'F10' && event.shiftKey)) return;
      const id = idAt(event.target);
      if (!id) return;
      event.preventDefault();
      menus[id]?.open(0);
    };
    // The capture phase, so that a press a gesture already answered reaches no control.
    const onClick = (event: MouseEvent) => {
      const id = idAt(event.target);
      if (!id) return;
      if (swallowsClick) {
        swallowsClick = false;
        event.preventDefault();
        event.stopPropagation();
        return;
      }
      if (event.metaKey || event.ctrlKey) {
        if (selection.isOn) return;
        event.preventDefault();
        event.stopPropagation();
        selection.pick(visibleIds, id);
        return;
      }
      if (selection.isOn) return;
      if ((event.target as Element).closest('button, a, input, textarea, select, label, summary, [role="menu"], [role="menuitem"]')) return;
      const row = rowById.get(id);
      if (!row) return;
      if ((event.target as Element).closest('.leading')) {
        if (!isFrozen(row)) void toggleComplete(row.item);
      } else if (onopen) onopen(id);
      else onnavigate?.(`/items/${id}`);
    };
    node.addEventListener('pointerdown', onDown);
    node.addEventListener('pointermove', onMove);
    node.addEventListener('pointerup', onUp);
    node.addEventListener('pointercancel', onCancel);
    node.addEventListener('click', onClick, true);
    node.addEventListener('contextmenu', onContextMenu);
    node.addEventListener('keydown', onKey);
    return () => {
      node.removeEventListener('pointerdown', onDown);
      node.removeEventListener('pointermove', onMove);
      node.removeEventListener('pointerup', onUp);
      node.removeEventListener('pointercancel', onCancel);
      node.removeEventListener('click', onClick, true);
      node.removeEventListener('contextmenu', onContextMenu);
      node.removeEventListener('keydown', onKey);
    };
  });

  /** Writes the amount from the row menu's dialog: empty clears it. */
  async function saveAmount() {
    const row = amending;
    if (!row) return;
    writeFailure = undefined;
    try {
      await items.update(row.item.id, { amount: draftAmount.trim() }, row.item.version);
      announcer.say(t('app.entries.amount_saved_announced', { title: row.item.title }));
      amending = undefined;
    } catch (error) {
      writeFailure = renderProblem(error as never, messages);
    }
  }

  /**
   * Puts an entry under one category: the chosen label on, every other category label off, other
   * labels left alone - an entry sits under one aisle, and its other labels are labels.
   */
  async function chooseCategory(row: Row, category: string | null) {
    writeFailure = undefined;
    try {
      const carried = row.item.label_ids ?? [];
      for (const each of categories) {
        const wanted = each === category;
        if (wanted !== carried.includes(each)) {
          await labels.setOnItem(row.item.id, each, wanted, crypto.randomUUID());
        }
      }
      announcer.say(t('app.labels.toggled_announced'));
      categorising = undefined;
    } catch (error) {
      writeFailure = renderProblem(error as never, messages);
    }
  }


  const drag = createDrag({
    start: (grip) => {
      const id = grip.closest('[data-row]')?.getAttribute('data-row');
      const row = rows.find((each) => each.item.id === id);
      if (!row || isFrozen(row) || !level) return null;
      return {
        id: row.item.id,
        index: row.index,
        level: {
          key: row.parentId ?? 'root',
          // The level's rows in drawn order — the siblings, not everything on screen. A row at
          // depth 2 is ranked among its parent's children, and the rows above it belong to others.
          elements: row.siblings
            .map((sibling) => level?.querySelector<HTMLElement>(`[data-row="${sibling.id}"]`))
            .filter((element): element is HTMLElement => element !== null),
        },
      };
    },
    ondrop: ({ id, to }) => {
      const row = rows.find((each) => each.item.id === id);
      if (!row) return;
      void rankTo(row, to);
    },
    // A finger held still on the grip and lifted asks for the menu, as anywhere else on the row.
    onhold: (id) => menus[id]?.open(0),
  });

  $effect(() => {
    const node = level;
    return node ? drag.attach(node) : undefined;
  });

  /** One chosen item: what only the list knows answers here, the rest is the screen's actions. */
  function chose(row: Row, id: string) {
    if (id === 'add-inside') {
      startAdding(row.item.id);
      return;
    }
    if (id === 'advance') {
      void act(row.item.id);
      return;
    }
    if (id === 'select') {
      selection.pick(visibleIds, row.item.id);
      return;
    }
    if (id === 'open' && !onopen) {
      onnavigate?.(`/items/${row.item.id}`);
      return;
    }
    // A simple list's own items: its amount and its category.
    if (id === 'amount') {
      amending = row;
      draftAmount = row.item.amount ?? '';
      return;
    }
    if (id === 'category') {
      categorising = row;
      return;
    }
    void actions?.run(row.item, id, row.siblings);
  }

  async function toggleComplete(item: WorkItem) {
    writeFailure = undefined;
    try {
      // Re-read rather than predicted: with `completionPolicy = ROLLUP` a parent completes when its
      // children do (I-W5), and that is a change this client learns by asking.
      const answered = await items.setCompleted(item.id, !item.completion?.is_completed, crypto.randomUUID());
      // The checkbox that changed keeps focus, but its name did not change and a screen reader
      // hears nothing else (4.1.3).
      announcer.say(
        t(item.completion?.is_completed ? 'app.entries.reopened_announced' : 'app.entries.completed_announced', {
          title: item.title,
        }),
      );
      // The moment, if it is one (§7): decided from the copy, mounted at the tier the table says.
      if (answered.completion?.is_completed) void celebration.celebrate(answered);
    } catch (error) {
      writeFailure = renderProblem(error as never, messages);
    }
  }
</script>

<Stack gap="200">
  {#if levelState === undefined || levelState.status === 'loading' || levelState.status === 'idle'}
    <div aria-busy="true"><Skeleton lines={4} /></div>
  {:else if failure}
    <FailureState problem={failure} onRetry={() => (root ? items.openSubtree(root.id) : items.openCollection(collectionId))()} />
  {:else}
    <ReplicaMark state={levelState} />
    {#if writeFailure}
      <p class="failure" role="alert">{writeFailure.message}</p>
    {/if}

    <!-- I-W6, on the screen. A label belongs to a collection and a column belongs to a board, so
         an entry carried to another collection leaves both behind — and the operation reports what
         it left rather than dropping it in silence. Showing it is the part that makes the report
         worth having; a client that swallowed it would turn a designed behaviour into data loss. -->
    <EntryActions bind:this={actions} onopen={(id) => (onopen ? onopen(id) : onnavigate?.(`/items/${id}`))} {onnavigate} />

    {#if rows.length === 0 && root}
      <!-- Under an entry, nothing yet: one quiet line and the adds as the list's own, not a big
           empty state in the middle of the entry (concept round 2, §4). -->
      <div class="sub-empty">
        <p class="sub-none">{t('app.item.no_children')}</p>
        {#if !isReadOnly && mayCreate && topTypes().length > 0 && !isAddedInPlace}
          {#each addControls as control (control.label)}
            <AddRow label={control.label} onclick={() => startAdding('root', control.type)} />
          {/each}
        {/if}
      </div>
    {:else if rows.length === 0 && query?.filter && !root}
      <!-- §4.2: empty because of what is seen, not because nothing is there - said so, with the way
           back to everything, never the empty collection's invitation. -->
      <EmptyState kind="filtered" title={t('app.entries.none_matching')} icon="funnel">
        {#snippet action()}
          {#if onshowall}<Button tone="secondary" onclick={onshowall}>{t('app.entries.show_all')}</Button>{/if}
        {/snippet}
      </EmptyState>
    {:else if rows.length === 0}
      <!-- §4.1's empty state, as the scene empty draws a first start: a template is the main way
           where the collection offers one, the first entry beside it and the templates as cards
           under them; without one, the first entry and the import as the side way (WB-6, E-4). -->
      {@const isTemplateFirst = ontemplate !== undefined && !root}
      <EmptyState kind="unused" title={t(root ? 'app.item.no_children' : 'app.entries.none')} description={isTemplateFirst && mayCreate && !isReadOnly ? t('app.entries.none_body') : undefined} icon="task">
        {#snippet action()}
          {#if !isReadOnly && mayCreate && topTypes().length > 0}
            <div class="empty-ways">
              {#if isTemplateFirst}<Button tone="primary" icon="copy" onclick={ontemplate}>{t('app.templates.from')}</Button>{/if}
              {#each addControls as control (control.label)}
                <Button tone={isTemplateFirst ? 'secondary' : 'primary'} icon="plus" data-opener="add-entry" onclick={() => startFootAdding(control.type)}>{root ? control.label : footAddLabel}</Button>
              {/each}
              {#if !isTemplateFirst && onimport}<Button tone="secondary" icon="cloud-upload" onclick={onimport}>{t('app.import.open')}</Button>{/if}
            </div>
            {#if isTemplateFirst && starts && starts.length > 0}<TemplateCards templates={starts} />{/if}
          {/if}
        {/snippet}
      </EmptyState>
    {:else}
      <!-- The level, and the element the shortcuts are listened for on. `data-row` is what a key
           press finds its way back from the focused control to the row by; the handler is added in
           an effect rather than bound here, because a `<div>` with an `onkeydown` is a static
           element with an interaction and Svelte is right to warn about one. -->
      {#if shapes && simpleLevel && supports(simpleLevel.type, 'LABELS').status === 'permitted'}
        <div>
          <Button size="sm" tone="subtle" icon="tag" onclick={() => (isChoosingCategories = true)}>
            {t('app.entries.categories')}
          </Button>
        </div>
      {/if}
      <!-- The column heads (L2): what each column beside the titles is, the sortable ones as
           buttons that order by it. From `expanded` up, where the fields stand in columns. -->
      <!-- One region with hairlines (WB-4): the heads, the groups with their counts and adds, the
           rows ruled apart, and the foot that continues the list. -->
      <div class="columns" data-subtree={root ? '' : undefined} data-desk={isKeyFirst && !root ? '' : undefined} role={root ? undefined : 'region'} aria-label={root ? undefined : t('app.entries.region', { name: keyedCollection?.name ?? '' })} data-table={root ? undefined : ''}>
      {#if (arrangement || root) && (fields.length > 0 || cellFields.includes('parent'))}
        <div class="fields-head" bind:this={fieldsHead} data-simple={isSimple ? '' : undefined} data-columns={hasColumns ? '' : undefined} data-state={hasStateColumn ? '' : undefined} aria-hidden={onsort && hasColumns ? undefined : 'true'}>
          {#if isKeyFirst}<span class="col-head key-head">{columnName('key')}</span>{/if}
          {#if hasStateColumn}<span class="col-head state-head">{t('app.list.col_status')}</span>{/if}
          {#if sortOf('title') && onsort}
            <button type="button" class="col-head title-head" onclick={() => onsort(sortOf('title') ?? '')}>{isKeyFirst ? t('app.desk_queues.col_request') : t('app.list.col_title')}{#if sortField === sortOf('title')}<Icon name={sortDir === 'DESC' ? 'chevron-down' : 'chevron-up'} size="sm" />{/if}</button>
          {:else}
            <span class="col-head title-head">{isKeyFirst ? t('app.desk_queues.col_request') : t('app.list.col_title')}</span>
          {/if}
          <span class="cells">
            {#each cellFields as field, index (field)}
              {@const key = sortOf(field)}
              {@const isOver = index >= fitCount}
              {#if key && onsort && !isOver}
                <button type="button" class="col-head cell" data-field={field} onclick={() => onsort(key)}>{columnName(field)}{#if sortField === key}<Icon name={sortDir === 'DESC' ? 'chevron-down' : 'chevron-up'} size="sm" />{/if}</button>
              {:else}
                <span class="col-head cell" data-field={field} data-overflow={isOver ? '' : undefined} aria-hidden={isOver ? 'true' : undefined}>{columnName(field)}</span>
              {/if}
            {/each}
          </span>
        </div>
      {/if}
      <div class="level" bind:this={level} data-simple={isSimple ? '' : undefined} data-ruled={root ? '' : undefined} data-columns={hasColumns && fieldsHead ? '' : undefined}>
        {#if moment && moment.tier === 3}
          <!-- The rare one takes the level: a slot no taller than the token, at its foot. -->
          <CelebrationSlot current={moment} />
        {/if}
        {#if sections}
          <!-- The simple arrangement (UC-WRK-25): what is still to get, under its categories in
               their order; what was ticked in the last 24 hours, under the collection's name for
               it; and what was ticked before, most used first. -->
          {#snippet recentlySection()}
            <h2 class="group-head" data-section="recently"><span>{t('app.entries.recently')}</span><span class="group-count">{recentlyShown.length}</span></h2>
            {#each recentlyShown as entry (entry.id)}
              {@const row = rowById.get(entry.id)}
              {#if row}{@render entryRow(row)}{/if}
            {/each}
          {/snippet}
          <!-- While the capture line holds words, what they match under *Recently* stands right
               under it: one tap brings an entry back where its name was being typed. -->
          {#each sections.open as group (group.category ?? '')}
            {@const fold = `category:${group.category ?? ''}`}
            {@const isHeaded = group.category !== null || sections.open.length > 1}
            {#if isHeaded}
              {@render groupHead(categoryName(group.category), group.entries.length, fold)}
            {/if}
            {#if !isHeaded || !isFolded(fold)}
              {#each group.entries as entry (entry.id)}
                {@const row = rowById.get(entry.id)}
                {#if row}{@render entryRow(row)}{/if}
              {/each}
            {/if}
          {/each}
          {#if sections.done.length > 0}
            {#if renamingDone}
              <Inline gap="100">
                <Input label={t('app.entries.done_name_label')} bind:value={draftDoneName} maxlength={60} />
                <Button onclick={saveDoneName}>{t('app.entries.save')}</Button>
                <Button tone="secondary" onclick={() => (renamingDone = false)}>{t('app.entries.cancel')}</Button>
              </Inline>
            {:else}
              <div class="section-row">
                <h2 class="group-head" data-section="done"><span>{doneName ?? t('app.entries.done_section')}</span><span class="group-count">{sections.done.length}</span></h2>
                {#if shapes}
                  <IconButton
                    icon="pencil"
                    size="sm"
                    label={t('app.entries.rename_done')}
                    onclick={() => {
                      draftDoneName = doneName ?? '';
                      renamingDone = true;
                    }}
                  />
                {/if}
              </div>
            {/if}
            {#each sections.done as entry (entry.id)}
              {@const row = rowById.get(entry.id)}
              {#if row}{@render entryRow(row)}{/if}
            {/each}
          {/if}
          {#if recentlyShown.length > 0}{@render recentlySection()}{/if}
        {:else if arranged}
          {#each arranged.groups as group (group.key ?? '')}
            {@const fold = `group:${group.key ?? ''}`}
            {@const isHeaded = arrangement !== undefined && arrangement.grouping !== 'none'}
            {#if isHeaded && arrangement && isParentGrouping(arrangement.grouping)}
              {@render parentHead(group.key, group.rows.filter((row) => row.depth === 0), fold)}
            {:else if isHeaded}
              {@render groupHead(groupName(group.key), group.rows.filter((row) => row.depth === 0).length, fold, groupBadge(group.key))}
            {/if}
            {#if !isHeaded || !isFolded(fold)}
              {#each group.rows as row (row.item.id)}
                {@render entryRow(row)}
              {/each}
              <!-- A group the server made draws its first rows; the rest come a page at a time, as a
                   board's column's cards do. -->
              {#if isHeaded && arrangement && isServerGrouping(arrangement.grouping) && items.collectionGroupHasMore(collectionId, group.key)}
                {@const at = group.key ?? ''}
                <div class="foot" data-group-more>
                  <LoadMore
                    label={t('app.list.group_more', { group: servedGroupName(group.key), shown: String(items.collectionGroups(collectionId).find((each) => (each.key ?? null) === group.key)?.data.length ?? 0) })}
                    busyLabel={t('app.entries.loading_more')}
                    hasMore
                    isBusy={groupsLoading[at] ?? false}
                    {...(groupFailed[at] ? { failedLabel: t('app.entries.load_more_failed') } : {})}
                    onLoadMore={() => void loadMoreInGroup(group.key)}
                  />
                </div>
              {/if}
              <!-- "+ Entry in <column>": capture, pointed at the group's column (C-4). Only where
                   capture can place an entry in the group; the other groupings keep the one add at
                   the foot rather than an add that would land elsewhere. -->
              {#if isHeaded && arrangement?.grouping === 'column' && group.key !== null && !isReadOnly && mayCreate && topTypes().length > 0}
                {@const bucketId = group.key}
                <div class="group-add"><AddRow label={t('app.entries.add_in', { group: groupName(group.key) })} onclick={() => captureField.open({ collectionId, types: topTypes(), bucketId })} /></div>
              {:else if isHeaded && arrangement?.grouping === 'status' && withSla && !isReadOnly && mayCreate && topTypes().length > 0}
                <!-- A desk's group ends in capture's door for the desk, as the hub's queue does: a
                     new request starts where its workflow starts, whichever group it is added under. -->
                <div class="group-add"><AddRow label={t('app.desk_queues.add_in', { desk: keyedCollection?.name ?? '' })} onclick={() => captureField.open({ collectionId, types: topTypes() })} /></div>
              {/if}
            {/if}
          {/each}
          {#if arranged.done.length > 0}
            <!-- What is done, gathered at the end and folded (L5): one press away, never gone. -->
            <button type="button" class="group-head done-head" aria-expanded={isDoneOpen} onclick={() => (isDoneOpen = !isDoneOpen)}>
              <Icon name={isDoneOpen ? 'chevron-down' : 'chevron-right'} size="sm" />
              <span>{t('app.entries.done_section')}</span>
              <span class="group-count">{arranged.done.filter((row) => row.depth === 0).length}</span>
            </button>
            {#if isDoneOpen}
              {#each arranged.done as row (row.item.id)}
                {@render entryRow(row)}
              {/each}
            {/if}
          {/if}
        {:else}
          {#each rowLimit && !isAllRowsShown ? rows.slice(0, cutAt) : rows as row (row.item.id)}
            {@render entryRow(row)}
          {/each}
        {/if}
      </div>
        <!-- A list grouped by a parent is read 200 groups at a time; the next ones are offered. -->
        {#if !root && arranged && items.collectionHasMoreGroups(collectionId)}
          <div class="foot">
          <LoadMore
            label={t('app.view.groups_more', { shown: String(items.collectionGroups(collectionId).length) })}
            busyLabel={t('app.entries.loading_more')}
            hasMore
            isBusy={isLoadingGroups}
            {...(groupsFailed ? { failedLabel: groupsFailed } : {})}
            onLoadMore={() => void loadMoreGroups()}
          />
          </div>
        {/if}
        <!-- The collection's list is read a page at a time: what is not on the first page is said
             and offered, never silently left out. -->
        {#if !root && listPage.hasMore}
          <div class="foot">
          <LoadMore
            label={listPage.total === undefined
              ? t('app.entries.load_more', { shown: String(listPage.shown) })
              : t('app.entries.load_more_of', { shown: String(listPage.shown), total: String(listPage.total) })}
            busyLabel={t('app.entries.loading_more')}
            hasMore
            isBusy={isLoadingMore}
            {...(moreFailed ? { failedLabel: moreFailed } : {})}
            onLoadMore={() => void loadMore()}
          />
          </div>
        {/if}

      </div>
      {#if isTree && rows.length > 0}
        <p class="tree-note" role="status"><Icon name="tree" size="sm" /><span>{t('app.view.tree_matches', { count: String(treeMatches) })}</span></p>
      {/if}
      {#if !root && !isReadOnly && viewport.isCompact}
        <p class="swipe-hint">{t('app.list.swipe_hint')}</p>
      {/if}
      {#if rowLimit && rows.length > cutAt}
        <button type="button" class="all-rows" aria-expanded={isAllRowsShown} onclick={() => (isAllRowsShown = !isAllRowsShown)}>
          <Icon name={isAllRowsShown ? 'chevron-up' : 'chevron-down'} size="sm" />{isAllRowsShown ? t('app.entry.show_less') : t('app.entry.show_all', { count: String(rows.length) })}
        </button>
      {/if}

      {#if !isReadOnly && mayCreate && topTypes().length > 0 && !isAddedInPlace && !hasGroupAdds}
        {#if !(viewport.isCompact && !root)}
          <!-- Capture, pointed here: a door into the one add, said as quietly as the board's column
               foot says it (design-system.md §11.8). Not on a phone's collection, where the bottom
               bar's ＋ is that door. -->
          <Inline gap="100">
            {#each addControls as control (control.label)}
              <!-- "+ <kind> in „<group>“" as every group's add says it (§8): the collection is the group. -->
              <AddRow label={root ? control.label : footAddLabel} onclick={() => startFootAdding(control.type)} />
            {/each}
          </Inline>
        {/if}
      {/if}
    {/if}
  {/if}
</Stack>

{#snippet parentHead(key: string | null, held: readonly Row[], fold: string)}
  <!-- The parent is the group's head (UC-WRK-49 check 2): its type, title, state and progress, and
       its title opens it; the entries without one and those whose parent is out of sight are
       groups too, named by the level (UC-WRK-47 check 7). -->
  {@const served = items.collectionGroups(collectionId).find((each) => (each.key ?? null) === key)}
  {@const parent = served?.head?.available ? served.head : undefined}
  {@const count = held.length}
  <!-- The sums and dates of what is below (#s6 a, UC-WRK-49 check 7): the server's for a parent,
       added up from the rows for the entries without one while they are all here, none for a
       parent out of sight. -->
  {@const asked = query?.rollup ?? []}
  {@const figures = parent ? headFigures(parent.rollup as Figures, asked) : key === null && !served?.page?.has_more ? headFigures(groupFigures(held.map((row) => row.item as never), asked), asked) : undefined}
  {@const truncated = parent?.rollup_truncated === true || (key === null && held.some((row) => (row.item as { rollup_truncated?: boolean }).rollup_truncated === true))}
  {@const look = parent?.level ? lookOf?.(parent.level) : undefined}
  {@const title = parent?.title ?? (key === 'UNAVAILABLE' ? t('app.view.not_available') : t('app.view.without_level', { level: groupLook?.name ?? '' }))}
  <div class="parent-head" role="heading" aria-level="2" data-fold={fold}>
    <GroupHead
      {title}
      variant={parent ? 'parent' : key === 'UNAVAILABLE' ? 'not-available' : 'none'}
      icon={look?.icon}
      colorToken={look?.colorToken}
      href={parent?.id ? `/items/${parent.id}` : undefined}
      onOpen={parent?.id && onnavigate ? () => onnavigate(`/items/${parent.id}`) : undefined}
      done={parent?.progress?.done}
      total={parent?.progress?.total}
      progressLabel={parent?.progress ? t('app.view.progress', { done: String(parent.progress.done), total: String(parent.progress.total) }) : undefined}
      isExpanded={!isFolded(fold)}
      toggleLabel={t(isFolded(fold) ? 'app.list.unfold_group' : 'app.list.fold_group', { group: title })}
      onToggle={() => toggleFold(fold)}
    >
      {#snippet status()}
        {@const category = parent?.status ? workflow?.statuses.find((each) => each.key === parent.status)?.category : undefined}
        <StateLozenge
          shape="round"
          label={parent?.status ? statusNameOf(parent.status) : t(parent?.is_completed ? 'app.view.done' : 'app.view.open')}
          tone={parent?.status ? (groupTone(category) ?? 'neutral') : parent?.is_completed ? 'success' : 'info'}
        />
      {/snippet}
      {#snippet summary()}
        <!-- Where the list stands in columns each figure stands in its own (#s6 a): a sum under
             its field's column, else under its rolled-up one; the span of the dates under Due.
             A figure without a column stays at the head's end. -->
        {@const columned = hasColumns && fieldsHead ? columnFields : []}
        {@const sumColumn = (key: string) => columned.find((field) => field === `cf.${key}`) ?? columned.find((field) => field === `sum.${key}`)}
        {@const spanColumn = columned.includes('due') ? 'due' : undefined}
        <!-- A parent's own head counts nothing more, its progress says how far (#s6 a); a head
             further up (#s6c) and a head without a parent say what they hold. -->
        {#if !parent || arrangement?.grouping !== 'parent'}<span>{t(served?.page?.has_more ? 'app.view.group_count_shown' : 'app.view.group_count', { count: String(count), name: nounInPhrase((count === 1 ? shownLook?.name : shownLook?.plural) ?? '', messages.locale) })}</span>{/if}
        {#if figures}
          {#each figures.sums.filter((sum) => !sumColumn(sum.key)) as sum (sum.key)}{@render headSum(sum)}{/each}
          {#if !spanColumn}{@render headSpan(figures)}{/if}
          {#if truncated}<span class="rolled-cut">{t('app.view.rollup_truncated')}</span>{/if}
        {/if}
        {#if columned.length > 0}
          <!-- The points add up from the rows shown (#s6 *34 points*); a group with more to load says so. -->
          {@const points = columned.includes('estimate') ? estimateSum(held.map((row) => row.item)) : undefined}
          <span class="cells">{#each columned as field (field)}{@const sum = figures?.sums.find((each) => sumColumn(each.key) === field)}<span class="cell" data-field={field}>{#if sum}{@render headSum(sum)}{:else if figures && field === spanColumn}{@render headSpan(figures)}{:else if field === 'estimate' && points}{@render estimateSumOf(points, served?.page?.has_more ?? false)}{/if}</span>{/each}</span>
        {:else if fields.includes('estimate')}
          <!-- Without columns (a phone) the sum stays at the head's end, as UC-WRK-49 check 7 asks. -->
          {@const points = estimateSum(held.map((row) => row.item))}
          {#if points}{@render estimateSumOf(points, served?.page?.has_more ?? false)}{/if}
        {/if}
      {/snippet}
    </GroupHead>
  </div>
{/snippet}

{#snippet estimateSumOf(points: { readonly unit: string; readonly value: number }, hasMore: boolean)}
  <span class="estimate-sum">{t(hasMore ? 'app.list.estimate_sum_shown' : 'app.list.estimate_sum', { value: new Intl.NumberFormat(messages.locale).format(points.value), unit: t(points.unit === 'HOURS' ? 'app.sprints.unit_short_HOURS' : 'app.sprints.unit_POINTS') })}</span>
{/snippet}

{#snippet headSum(sum: HeadFigures['sums'][number])}
  {@const marker = '\u0001'}
  {@const [before = '', after = ''] = t('app.view.rollup_head_sum', { sum: marker, field: customNames?.[sum.key] ?? sum.key }).split(marker)}
  <span>{before}<b class="figure">{figureText(sum.value, `sum.${sum.key}`)}</b>{after}</span>
{/snippet}

{#snippet headSpan(figures: HeadFigures)}
  {#if figures.earliest && figures.latest}
    <span>{t('app.view.rollup_span', { from: figureText(figures.earliest, 'earliest'), to: figureText(figures.latest, 'latest') })}</span>
  {:else if figures.earliest ?? figures.latest}
    <span>{figureText((figures.earliest ?? figures.latest) as string, 'earliest')}</span>
  {/if}
{/snippet}

{#snippet groupHead(name: string, count: number, fold: string, badge?: 'success' | 'info' | 'neutral')}
  <!-- One group head for every grouping (L4): its name and how many, the same in every list; its
       twist folds the group (WB-4). -->
  <h2 class="group-head" data-fold={fold}><span class="group-name"><button type="button" class="twist" aria-expanded={!isFolded(fold)} aria-label={t(isFolded(fold) ? 'app.list.unfold_group' : 'app.list.fold_group', { group: name })} onclick={() => toggleFold(fold)}><Icon name={isFolded(fold) ? 'chevron-right' : 'chevron-down'} size="sm" /></button>{#if badge}<StateLozenge label={name} tone={badge} />{:else}{name}{/if}</span><span class="group-count">{count}</span></h2>
{/snippet}

{#snippet fieldValue(row: Row, field: ListField)}
  {#if field === 'parent'}
    <!-- The row's parent as a card names it (#s6c, UC-WRK-49 check 4): Not available has no link. -->
    {@const named = parentHeads ? parentOnLevel(cardParentOf(row.item, parentHeads.groups, parentHeads.isComplete), parentLevel) : undefined}
    {#if named?.variant === 'parent'}
      {@const look = named.level ? lookOf?.(named.level) : undefined}
      <ParentChip title={named.title} icon={look?.icon ?? shapeIcon(named.type)} colorToken={look?.colorToken} href={`/items/${named.id}`} onOpen={onnavigate ? () => onnavigate(`/items/${named.id}`) : undefined} />
    {:else if named}
      <ParentChip variant={named.variant} title={t(named.variant === 'none' ? 'app.view.no_parent' : 'app.view.not_available')} />
    {/if}
  {:else if field === 'key'}
    <EntryKey collection={keyedCollection} number={row.item.number} />
  {:else if field === 'type'}
    <!-- The type as a column (S-03): every row's, the level's own included, so the
         column reads as a value rather than as a mark only some rows carry. -->
    {@const type = typeOf(entryTypes.all, row.item.type, row.item.entry_type)}
    {#if type}
      <!-- A mark and a word, as the queue names its kinds (§6.2): one look in every list. -->
      <span class="type-word" data-entry-type={type.key}><Icon name={iconOf(type)} size="sm" />{typeWord(type, row.item.level)}</span>
    {/if}
  {:else if field === 'requester'}
    <span class="who">{accounts.nameOf(row.item.created_by) ?? ''}</span>
  {:else if field === 'priority'}
    {@const priority = priorityOf(row.item, [])}
    {#if priority}<PriorityMark level={priorityLevel(priority)} label={priority} />{/if}
  {:else if field === 'sla'}
    {#if withSla}{#key row.item.id}<SlaRemaining itemId={row.item.id} now={new Date(now)} />{/key}{/if}
  {:else if rolledColumn(field)}
    <!-- A figure of what lies below the row; where more than 10 000 lie below, it says so. -->
    {@const figure = figureOf((row.item as { rollup?: Figures }).rollup, field)}
    {#if figure !== null}<span class="rolled"><span class="custom">{figureText(figure, field)}</span>{#if (row.item as { rollup_truncated?: boolean }).rollup_truncated}<span class="rolled-cut">{t('app.view.rollup_truncated')}</span>{/if}</span>{/if}
  {:else if field.startsWith('cf.')}
    {@const value = row.item.custom_fields?.[field.slice(3)]}
    {#if value !== undefined && value !== null && value !== ''}<span class="custom">{String(value)}</span>{/if}
  {:else if field === 'amount' && row.item.amount}
    <span class="amount">{row.item.amount}</span>
  {:else if field === 'estimate' && row.item.estimate}
    {@const estimate = row.item.estimate}
    <span class="estimate">{estimate.unit === 'SIZE' ? (estimate.size ?? '') : estimate.unit === 'HOURS' ? t('app.sprints.column_value', { value: new Intl.NumberFormat(messages.locale).format(estimate.value), unit: t('app.sprints.unit_short_HOURS') }) : new Intl.NumberFormat(messages.locale).format(estimate.value)}</span>
  {:else if field === 'column' && row.item.bucket_id}
    {@const column = buckets.of(collectionId).find((bucket) => bucket.id === row.item.bucket_id)}
    {#if column}<span class="column-chip">{column.name}</span>{/if}
  {:else if field === 'due' && supports(row.item.type, 'DUE_DATE').status === 'permitted'}
    <DueMark item={row.item} />
  {:else if field === 'people' && (supports(row.item.type, 'ASSIGNMENT').status === 'permitted' || supports(row.item.type, 'MEMBERS').status === 'permitted')}
    <PeopleMarks assigneeId={row.item.assignee_id} memberIds={row.item.member_ids ?? []} />
  {:else if field === 'labels' && supports(row.item.type, 'LABELS').status === 'permitted'}
    {@const carried = (row.item.label_ids ?? []).flatMap((labelId) => available.filter((each) => each.id === labelId && !(isSimple && categories.includes(each.id))))}
    {#each carried.slice(0, 2) as entry (entry.id)}
      <LabelChip
        name={entry.name}
        colorToken={entry.colorToken}
        description={entry.description}
      />
    {/each}
    {#if carried.length > 2}<span class="more-labels" title={carried.slice(2).map((entry) => entry.name).join(', ')}>+{carried.length - 2}</span>{/if}
  {:else if field === 'progress' && row.takesChildren}
    <!-- What a row that takes children holds, done of total (ADR-0061 decision 4); the
         server's count where the read carried one, else the level once it is read. -->
    {@const progress = row.item.counts ? { done: row.item.counts.parts_done, total: row.item.counts.parts } : progressOf(row.item.id)}
    {#if progress && progress.total > 0}
      <!-- In a subtree a bar beside the count, as the `task` scene's parts draw it. -->
      {#if root}<span class="progress-bar" aria-hidden="true"><ProgressBar size="sm" label="" value={Math.round((progress.done / progress.total) * 100)} /></span>{/if}
      <span class="progress" aria-label={t('app.entries.progress', { done: String(progress.done), total: String(progress.total) })}>{progress.done}/{progress.total}</span>
    {/if}
  {/if}
{/snippet}

{#snippet entryRow(row: Row)}
    <!-- Two ways into the mode from a row, and they are the two a pointer has. A modifier
         press is the fine pointer's — and it is caught in the capture phase, because the
         row is a link and the router listens for the click after it. A press held is the
         coarse pointer's, which is what a finger has instead of a modifier; the threshold
         is the drag helper's hold, so the two gestures cannot disagree about what a hold is.
         Both go through `selection.pick`, which turns the mode on. -->
    <div
      class="row"
      data-row={row.item.id}
      data-depth={row.depth}
      data-ancestor={row.item.matched === false ? '' : undefined}
      data-phone={isPhoneRow ? '' : undefined}
      data-checklist={isChecklistRow ? '' : undefined}
      data-celebrating={moment && moment.tier !== 3 && slotRowId === row.item.id ? '' : undefined}
      data-archived={row.archival !== 'active' ? '' : undefined}
      data-dragging={drag.id === row.item.id ? '' : undefined}
      data-drop={drag.id !== null &&
      drag.id !== row.item.id &&
      drag.levelKey === (row.parentId ?? 'root') &&
      drag.position === row.index
        ? ''
        : undefined}
      style:--drag-offset={drag.id === row.item.id ? drag.offset : undefined}
    >
      <!-- The pick, first in the row and first in the tab order, so a keyboard reaches it
           the way a pointer does — and drawn only while somebody is selecting (ADR-0063
           decision 8). Shift is read from the event rather than from a mode of its own: one
           code path for the pointer and the keyboard is what keeps the two from drifting
           apart, and `selection.pick` is where it lives. -->
      {#if isSelectable && selection.isOn}
      <span class="pick">
        <Checkbox
          label={t('app.bulk.select', { title: row.item.title })}
          isLabelHidden={true}
          checked={selection.has(row.item.id)}
          onclick={(event: MouseEvent) =>
            selection.pick(visibleIds, row.item.id, { range: event.shiftKey })}
          onkeydown={(event: KeyboardEvent) => {
            if (event.key !== ' ' && event.key !== 'Enter') return;
            event.preventDefault();
            selection.pick(visibleIds, row.item.id, { range: event.shiftKey });
          }}
        />
      </span>
      {/if}
      <!-- A picture, not a control. The single-pointer alternative SC 2.5.7 asks for is the
           menu at the end of the row, and it is a real one — so a second focusable element
           that does nothing for the keyboard would be noise in the tab order rather than
           access. -->
      {#if !isRoleRefused(row) && !isReadOnly && !isArranged && !isPhoneRow && (!isSimple || row.section === 'open')}
        <span class="grip" data-grip aria-hidden="true">
          <Icon name="grip-vertical" size="sm" />
        </span>
      {/if}
      {#if moment && moment.tier !== 3 && slotRowId === row.item.id}
        <!-- Tier 1 on the completed row, tier 2 across the parent's - or the completed row
             where the parent is not on this screen. -->
        <CelebrationSlot current={moment} />
      {/if}
      {#snippet rowEnd()}
        <span class="row-end">
          <!-- The fields as cells (L2): each in its column, in the arrangement's order, and only
               where the entry's type carries it here (UC-WRK-23 check 4) - an empty cell keeps the
               column's width so the columns stand straight. -->
          <span class="cells">
            {#each columnFields as field (field)}
              <span class="cell" data-field={field}>{@render fieldValue(row, field)}</span>
            {/each}
          </span>
          <!-- UC-WRK-24 check 4: what the collection's levels hide under this entry, so nobody
               believes it lost. -->
          {#if (row.item.hidden?.below ?? 0) > 0}
            {@const below = row.item.hidden?.below ?? 0}
            <span class="hidden-below" title={t('app.entries.hidden_below_title', { count: below })}>{t('app.entries.hidden_below', { count: below })}</span>
          {/if}
          <!-- Rule 3: an entry archived in its own right says the word. -->
          {#if row.archival === 'archived' && !isReadOnly}
            <Badge size="sm" icon="archive">{t('app.entries.archived_label')}</Badge>
          {/if}

          <!-- The row's tools, over the row's end where the pointer or the focus is: they take no
               column, so the columns stand straight with and without them. -->
          <span class="tools">
            <!-- The row's one act on hover (WB-4): its ⋯ menu opens it too. -->
            {#if !root}
              <span class="on-hover act"><Button size="sm" tone="subtle" onclick={() => (onopen ? onopen(row.item.id) : onnavigate?.(`/items/${row.item.id}`))}>{t('app.entry_menu.open')}</Button></span>
            {/if}
            {#if supports(row.item.type, 'LABELS').status === 'permitted' && !isFrozen(row) && !isSimple}
              <span class="on-hover">
                {#if viewport.isCompact}
                  <IconButton icon="tag" size="sm" label={t('app.labels.on_entry', { title: row.item.title })} onclick={() => (labelling = row.item)} />
                {:else}
                <Popover label={t('app.labels.on_entry', { title: row.item.title })}>
                  {#snippet trigger(props)}
                    <IconButton icon="tag" size="sm" label={t('app.labels.on_entry', { title: row.item.title })} {...props} />
                  {/snippet}
                  <LabelPicker
                    label={t('app.labels.on_entry', { title: row.item.title })}
                    labels={available}
                    selected={row.item.label_ids ?? []}
                    filterLabel={t('app.labels.filter')}
                    locale={messages.locale}
                    emptyLabel={t('app.labels.none_yet')}
                    noMatchLabel={t('app.labels.no_match')}
                    onToggle={(labelId) => toggleLabel(row.item, labelId)}
                  />
                </Popover>
                {/if}
              </span>
            {/if}
            {#if row.archival === 'active' && mayCreate && row.takesChildren}
              <span class="on-hover">
                <IconButton
                  icon="plus"
                  label={addInsideLabel(row)}
                  size="sm"
                  onclick={() => startAdding(row.item.id)}
                />
              </span>
            {/if}
            <!-- The entry menu every surface shares (UC-WRK-28 check 1), the single-pointer
                 alternative to a drag (SC 2.5.7). -->
            <span class="on-hover">
              <EntryMenu
                bind:this={menus[row.item.id]}
                title={row.item.title}
                items={menuItems(row)}
                onselect={(id) => chose(row, id)}
              />
            </span>
          </span>
        </span>
        {#if metaFields.length > 0}
          <!-- The fields that found no column, one line under the title (§7). -->
          <span class="meta-line">{#each metaFields as field (field)}<span class="meta-field" data-field={field}>{@render fieldValue(row, field)}</span>{/each}</span>
        {/if}
      {/snippet}
      {#snippet phoneEnd()}
        {@const type = typeOf(entryTypes.all, row.item.type, row.item.entry_type)}
        {@const priority = priorityOf(row.item, [])}
        {@const rest = cellFields.filter((field) => !['key', 'type', 'priority', 'sla', 'people', 'requester'].includes(field))}
        {@const phoneChip = rowChipOf(row)}
        <span class="phone-person">{#if fields.includes('people')}<PeopleMarks assigneeId={row.item.assignee_id} memberIds={[]} />{/if}</span>
        <span class="phone-meta">
          <span class="phone-key">{#if type && (isKeyFirst || showsTypes || fields.includes('type'))}<span class="type-mark" data-entry-type={type.key} title={typeName(type.key)}><Icon name={iconOf(type)} size="sm" /></span>{/if}<EntryKey collection={keyedCollection} number={row.item.number} /></span>
          {#if phoneChip}<StateChip bind:this={chips[row.item.id]} item={row.item} chip={phoneChip} disabledReason={frozenReason(row)} onfailure={(message) => (writeFailure = { message } as never)} />{/if}
          {#if priority}<PriorityMark level={priorityLevel(priority)} label={priority} />{/if}
          {#each rest as field (field)}<span class="meta-field" data-field={field}>{@render fieldValue(row, field)}</span>{/each}
        </span>
        {#if withSla}<span class="phone-sla">{#key row.item.id}<SlaRemaining itemId={row.item.id} now={new Date(now)} />{/key}</span>{/if}
        <!-- No ⋯ of its own on the row: a swipe to the start or a long press opens this menu, and
             it stays reachable for a keyboard and a screen reader. -->
        <span class="phone-menu">
          <EntryMenu bind:this={menus[row.item.id]} title={row.item.title} items={menuItems(row)} onselect={(id) => chose(row, id)} />
        </span>
      {/snippet}
      {#snippet checklistEnd()}
        <!-- The tile says the level, so no type word; the menu by a long press, as a phone row's. -->
        <span class="check-end">
          {#if fields.includes('due')}<span class="cell" data-field="due">{@render fieldValue(row, 'due')}</span>{/if}
          {#if fields.includes('people')}<span class="cell" data-field="people">{@render fieldValue(row, 'people')}</span>{/if}
          {#if row.takesChildren && fields.includes('progress')}<span class="cell" data-field="progress">{@render fieldValue(row, 'progress')}</span>{/if}
        </span>
        <span class="phone-menu">
          <EntryMenu bind:this={menus[row.item.id]} title={row.item.title} items={menuItems(row)} onselect={(id) => chose(row, id)} />
        </span>
      {/snippet}
      {#snippet markCell()}
        <EntryMark item={row.item} mark={markFor(row.item)} stateLabel={rowChipOf(row)?.label ?? ''} isPaused={rowChipOf(row)?.pausedReason !== undefined} onopenstate={() => chips[row.item.id]?.open() ?? false} disabledReason={frozenReason(row)} onfailure={(message) => (writeFailure = { message } as never)} />
      {/snippet}
      <!-- A phone row's mark stands before the title and its chip on the meta line under it, beside
           the key (UC-WRK-45 check 9): the title takes the row's width (#s6, #s9 at 390). -->
      {#snippet phoneState()}
        {#if rowChipOf(row)}<span class="phone-state">{@render markCell()}</span>{/if}
      {/snippet}
      {#snippet chipCell()}
        {@const rowChip = rowChipOf(row)}
        {#if isKeyFirst}<span class="lead-key"><EntryKey collection={keyedCollection} number={row.item.number} /></span>{/if}
        {#if rowChip}{@render markCell()}{/if}
        {#if rowChip}<span class="lead-state"><StateChip bind:this={chips[row.item.id]} item={row.item} chip={rowChip} disabledReason={frozenReason(row)} onfailure={(message) => (writeFailure = { message } as never)} /></span>{:else if hasStateColumn}<span class="lead-state"></span>{/if}
      {/snippet}
      <!-- One row in every list (L1): a simple list's line is the same row, without the twist,
           because nothing is inside it - and a press on it opens it as everywhere (L6). -->
      <TaskRow
        type={row.item.type}
        title={row.item.amount && !fields.includes('amount') ? t('app.entries.amount_title', { amount: row.item.amount, title: row.item.title }) : row.item.title}
        depth={row.depth}
        outlineNumber={row.outlineNumber}
        colorToken={tileOf(row.item)?.colorToken}
        icon={tileOf(row.item)?.icon}
        hasTwist={!isSimple}
        titleLang={row.item.content_language ?? contentLanguage}
        href={`/items/${row.item.id}`}
        onOpen={onopen ? () => onopen(row.item.id) : undefined}
        isCurrent={currentId === row.item.id}
        pendingLabel={queue.isPending(row.item.id) ? t('app.sync.pending_entry') : undefined}
        isCompleted={row.item.completion?.is_completed ?? false}
        expansion={!row.takesChildren
          ? 'leaf'
          : isRowOpen(row)
            ? 'expanded'
            : 'collapsed'}
        completeLabel={t(
          row.item.completion?.is_completed ? 'app.entries.reopen' : 'app.entries.complete',
          { title: row.item.title },
        )}
        completeDisabledReason={frozenReason(row)}
        expandLabel={t(
          isRowOpen(row) ? 'app.entries.collapse' : 'app.entries.expand',
          { title: row.item.title },
        )}
        onToggleComplete={() => toggleComplete(row.item)}
        onToggleExpand={() => toggleRow(row)}
        trailing={isPhoneRow ? phoneEnd : isChecklistRow ? checklistEnd : rowEnd}
        state={isPhoneRow ? (rowChipOf(row) ? phoneState : undefined) : rowChipOf(row) || isKeyFirst ? chipCell : undefined}
        isOneLine={root !== undefined}
        isRuled={root === undefined}
      />

    </div>

    {#if bulkNote(row.item.id)}
      <p class="bulk-note">{bulkNote(row.item.id)}</p>
    {/if}

{/snippet}



{#if isChoosingCategories && structure && simpleLevel && containerVersion !== undefined}
  <CategoriesDialog
    {collectionId}
    version={containerVersion}
    {structure}
    itemType={simpleLevel.type}
    onclose={() => (isChoosingCategories = false)}
  />
{/if}

{#if amending}
  <Dialog size="s"
    isOpen={true}
    title={t('app.entries.change_amount')}
    dismissLabel={t('app.entries.cancel')}
    onClose={() => (amending = undefined)}
    primary={{ label: t('app.entries.save'), onclick: saveAmount }}
  >
    <Input label={t('app.entries.amount_label')} bind:value={draftAmount} maxlength={40} />
    {#snippet actions()}<Button tone="secondary" onclick={() => (amending = undefined)}>{t('app.entries.cancel')}</Button>{/snippet}
  </Dialog>
{/if}

{#if labelling}
  {@const entry = items.find(labelling.id) ?? labelling}
  <Sheet title={t('app.labels.on_entry', { title: entry.title })} closeLabel={t('app.sheet_close')} isOpen={true} onClose={() => (labelling = undefined)}>
    <LabelPicker
      label={t('app.labels.on_entry', { title: entry.title })}
      labels={available}
      selected={entry.label_ids ?? []}
      filterLabel={t('app.labels.filter')}
      locale={messages.locale}
      emptyLabel={t('app.labels.none_yet')}
      noMatchLabel={t('app.labels.no_match')}
      onToggle={(labelId) => toggleLabel(entry, labelId)}
    />
  </Sheet>
{/if}

{#if categorising}
  {@const row = categorising}
  <Dialog size="s"
    isOpen={true}
    title={t('app.entries.choose_category')}
    dismissLabel={t('app.entries.cancel')}
    onClose={() => (categorising = undefined)}
  >
    <Stack gap="100">
      {#each categories.filter((each) => available.some((label) => label.id === each)) as category (category)}
        <!-- One value from a short set, saved at once: choices, none of them a primary (§5.1); the
             chosen one carries a check, not a tint (rule 3). -->
        <Button
          tone="secondary"
          icon={(row.item.label_ids ?? []).includes(category) ? 'check' : undefined}
          onclick={() => chooseCategory(row, category)}
        >
          {categoryName(category)}
        </Button>
      {/each}
      <Button tone="subtle" onclick={() => chooseCategory(row, null)}>{t('app.entries.no_category')}</Button>
    </Stack>
  </Dialog>
{/if}

<style>

  .all-rows {
    display: inline-flex;
    align-self: flex-start;
    align-items: center;
    gap: var(--sp-050);
    padding: var(--sp-050) 0;
    border: none;
    background: none;
    color: var(--text-brand);
    font: inherit;
    font-size: var(--fs-075);
    cursor: pointer;
  }
  .all-rows:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  .sub-empty { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050) var(--sp-100); }
  .sub-none { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); flex-basis: 100%; }

  /* The first add's mark under the sentence's first letter: its own padding pulled back, so the
     line and the adds share one start (concept round 3). */
  .sub-empty > :global(.add-row:first-of-type) { margin-inline-start: calc(var(--sp-100) * -1); }

  /* What `Stack gap="050"` was, written here because the level now owns a state of its own: a row
     being dragged is drawn differently, and a primitive that decorated would stop being one. */
  /* The concept's rhythm: one row-card under the next with a small gap (design-system.md §11.8). */
  .level { display: flex; flex-direction: column; gap: var(--sp-050); }
  /* Under an entry the rows are one line each and ruled apart (TaskRow \`isOneLine\`). */
  .level[data-ruled] { gap: 0; }

  /* The level is what a row's indent is measured against (`TaskRow` caps it below `medium` by a
     container query), so it is a container: the width of the tree, not of the screen, decides. */
  .level { container-type: inline-size; }

  .row { display: flex; align-items: center; gap: var(--sp-050); }
  /* An ancestor answered only to complete the tree reads subtle beside the matches (#s6 b). */
  .row[data-ancestor] :global(a) { color: var(--text-subtle); }
  .tree-note { display: flex; box-sizing: border-box; inline-size: 100%; align-items: flex-start; gap: var(--sp-100); margin: var(--sp-100) 0 0; padding: var(--sp-100) var(--sp-150); border-radius: var(--r-md); font-size: var(--fs-075); color: var(--status-neutral-text); background: var(--status-neutral-surface); }

  /* A simple list's row ticks under a sideways swipe; scrolling stays the browser's. */
  .level[data-simple] .row { touch-action: pan-y; }
  /* The tick's target: the row's start, at least 44 points square, the box in its middle - at its
     edge the box sat on the card's border and its title far off to the side (concept round 3). */
  .level[data-simple] .row :global(.leading) { min-inline-size: var(--sp-600); min-block-size: var(--sp-600); justify-content: center; }

  .section-row { display: flex; align-items: center; gap: var(--sp-050); }





  .progress-bar { flex: 1 1 auto; min-inline-size: var(--sp-400); }
  .progress,
  .hidden-below {
    font-size: var(--fs-075);
    font-variant-numeric: tabular-nums;
    color: var(--text-subtle);
    white-space: nowrap;
  }

  /* The rows and the level are the slots a moment sits over. */
  .level { position: relative; }
  .row[data-celebrating] { position: relative; }

  /* The badge beside it is what *says* archived; this only makes the row recede, so what can be
     acted on reads first. Rule 3 is kept by the badge, not by this. */
  .row[data-archived] { color: var(--text-subtle); }

  .row > :global(*:last-child) { flex: 1; min-width: 0; }

  /* In a narrow tree the task row stacks its controls under its title (`TaskRow`), so the pick
     and the grip keep to the title's line rather than floating beside the middle of the block:
     aligned to the start, and as tall as the title's line is - the spacious control and the
     row's padding - so the checkbox sits centred on it. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a container query cannot read a custom property. */
  @container (inline-size < 600px) {
    .row { align-items: start; }

    .pick,
    .grip { min-block-size: calc(var(--density-control-md-min) + 2 * var(--density-row-block)); }
  }

  /* `touch-action: none` is what makes a drag possible on a touch screen at all: without it the
     browser claims the gesture for scrolling and the pointer events stop arriving after the first
     few. It is on the grip alone, so the page still scrolls everywhere else. */
  .pick { display: flex; align-items: center; }

  /* A thumb's checkbox reaches a target's width past its box (Checkbox): the pick keeps that room
     itself, so the reach never lies over the title beside it (SC 2.5.8). */
  @media (pointer: coarse) {
    .pick { min-inline-size: var(--layout-target); justify-content: center; }
  }

  .bulk-note { margin: 0 0 0 var(--sp-300); color: var(--text-danger); font-size: var(--fs-075); }

  /* The row's tools - Open, the labels, ＋ and ⋯ - where a pointer that hovers is pointing, or
     the keyboard is (ux-inventory.md §E5). They take no column: the fields stand at the row's end
     with them and without them; a touch screen and a narrow window keep them in the row. */
  .tools { display: inline-flex; align-items: center; gap: var(--sp-025); }
  .row-end { display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050) var(--sp-100); }
  .on-hover { display: inline-flex; align-items: center; }

  @media (hover: hover) {
    /* The grip stands in the gutter before the row, so the rows start on the page's one edge
       (§13 G1) and the grip takes no width from them. */
    .row:has(> .grip) { position: relative; }
    .row > .grip { position: absolute; inset-block: 0; inset-inline-end: 100%; padding-inline-end: var(--sp-050); }
    .row .grip { opacity: 0; transition: opacity var(--motion-state-duration) var(--motion-state-easing); }

    .row:hover .grip,
    .row:focus-within .grip,
    .row[data-dragging] .grip { opacity: 1; }
  }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (hover: hover) and (width >= 600px) {
    .row { position: relative; }

    /* After the title, where the queue's mockup draws the act and ⋯ (WB-4): first in the row's end
       and in its flow, so drawn they shorten the title rather than cover it or a field - the
       fields stay where they stand, a label's ✕ stays pressable. */
    .row-end { flex-wrap: nowrap; }
    .tools { order: -1; }

    /* Out of sight until then, never out of reach: still in the reading order and focusable, so
       a screen reader finds a row's menu and the Tab key brings it into view. */
    .row:not(:hover, :focus-within, :has(:global([aria-expanded='true']))) .tools {
      /* Their containing block, so a visually hidden label is clipped with them, not past the row. */
      position: relative;
      inline-size: var(--sp-025);
      block-size: var(--sp-025);
      padding: 0;
      overflow: hidden;
      clip-path: inset(50%);
      white-space: nowrap;
    }

    /* An entry's parts narrow their columns to stand beside the rail: drawn in the flow the tools
       would push the row onto a second line under the pointer, so there they stand over its end. */
    .columns[data-subtree] .row:is(:hover, :focus-within, :has(:global([aria-expanded='true']))) .tools {
      position: absolute;
      inset-block: 0;
      inset-inline-end: var(--sp-150);
      padding-inline-start: var(--sp-100);
      background: var(--bg-surface-hover);
    }
  }

  /* The fields as cells (L2): chips that wrap on a narrow window; from `expanded` columns of one
     width each, so a field stands under its head in every row. */
  .cells { display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050) var(--sp-100); }
  .cell { display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050); min-width: 0; }
  .rolled { display: inline-flex; flex-direction: column; min-inline-size: 0; }
  .rolled-cut { color: var(--text-secondary); font-size: var(--fs-075); white-space: normal; }
  .parent-head .figure { color: var(--text-primary); font-weight: var(--fw-semibold); }
  .cell:empty { display: none; }
  .type-mark { display: inline-flex; align-items: center; gap: var(--sp-050); color: var(--text-secondary); }
  .type-word { display: inline-flex; align-items: center; gap: var(--sp-050); color: var(--text-secondary); font-size: var(--fs-075); white-space: nowrap; }

  /* The column heads and the rows' fields under them: the head is always laid out from
     `expanded` up - its overflow says whether the columns fit (`hasColumns`) - and drawn only where
     they do; the rows' cells take the columns' widths only then. Out of columns the head keeps
     the list's width with no height and nothing seen, so the answer it gives is for this width. */
  .columns { position: relative; display: flex; flex-direction: column; gap: var(--sp-200); }

  .fields-head { display: none; }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width >= 600px) {
    .fields-head .cells,
    .level[data-columns] .cells { flex-wrap: nowrap; }
    .fields-head .cell,
    .level[data-columns] .cell { flex: none; flex-wrap: nowrap; overflow: hidden; }
    .level[data-columns] .cell:empty { display: inline-flex; }
    :is(.fields-head, .level[data-columns]) .cell[data-field='key'] { inline-size: calc(var(--sp-1000) * 1.5); }
    :is(.fields-head, .level[data-columns]) .cell[data-field='requester'] { inline-size: calc(var(--sp-1000) * 1.5); }
    :is(.fields-head, .level[data-columns]) .cell[data-field='priority'] { inline-size: var(--sp-1000); }
    :is(.fields-head, .level[data-columns]) .cell[data-field='sla'] { inline-size: calc(var(--sp-1000) * 1.75); }
    /* A desk's queue keeps its six columns beside the request at a desktop's width (scene queue). */
    .columns[data-desk] :is(.fields-head, .level[data-columns]) .cell[data-field='type'] { inline-size: calc(var(--sp-1000) * 1.5); }
    .columns[data-desk] :is(.fields-head, .level[data-columns]) .cell[data-field='people'] { inline-size: var(--sp-1000); }
    /* The SLA's bar and its words whole, never cut (*Seit 21 St…*). */
    .columns[data-desk] :is(.fields-head, .level[data-columns]) .cell[data-field='sla'] { inline-size: calc(var(--sp-1000) * 2.75); }
    /* Seven columns beside the request in one row: its title gives up room first (L-2). */
    .columns[data-desk] .title-head { flex-basis: calc(var(--layout-list-title) * 0.625); }
    :is(.fields-head, .level[data-columns]) .cell[data-field='type'] { inline-size: calc(var(--sp-1000) * 2); }
    :is(.fields-head, .level[data-columns]) .cell[data-field='amount'] { inline-size: var(--sp-1000); }
    :is(.fields-head, .level[data-columns]) .cell[data-field='column'] { inline-size: calc(var(--sp-1000) * 1.5); }
    :is(.fields-head, .level[data-columns]) .cell[data-field='estimate'] { inline-size: var(--sp-1000); }
    :is(.fields-head, .level[data-columns]) .cell[data-field='due'] { inline-size: calc(var(--sp-1000) * 2.5); }
    :is(.fields-head, .level[data-columns]) .cell[data-field='people'] { inline-size: var(--sp-1000); }
    :is(.fields-head, .level[data-columns]) .cell[data-field='labels'] { inline-size: calc(var(--sp-1000) * 2.25); }
    :is(.fields-head, .level[data-columns]) .cell[data-field='progress'] { inline-size: var(--sp-600); }
    /* #s6c's parent column: room for a story's title in its chip, which loses its end beyond it. */
    :is(.fields-head, .level[data-columns]) .cell[data-field='parent'] { inline-size: calc(var(--sp-1000) * 3); }
    /* A custom field's column is one width in every row and in a group's head, whose sum stands
       under it (#s6 a); a content-wide cell moved the columns before it. */
    :is(.fields-head, .level[data-columns]) .cell[data-field^='cf.'] { inline-size: calc(var(--sp-1000) * 1.5); }
    /* The figures of what lies below, with room for the line that a figure counts the first 10 000. */
    :is(.fields-head, .level[data-columns]) .cell:is([data-field^='sum.'], [data-field='earliest'], [data-field='latest']) { inline-size: calc(var(--sp-1000) * 2); flex-wrap: wrap; }
    /* A subtree's narrower columns, so its head and columns fit the main column beside the rail
       (the `task` scene's parts: title, kind, due, who, progress with its bar). */
    .columns[data-subtree] { gap: 0; }
    .columns[data-subtree] .title-head { flex-basis: calc(var(--layout-list-title) * 0.625); }
    .columns[data-subtree] :is(.fields-head, .level[data-columns]) .cell[data-field='type'] { inline-size: calc(var(--sp-1000) + var(--sp-400)); }
    .columns[data-subtree] :is(.fields-head, .level[data-columns]) .cell[data-field='due'] { inline-size: calc(var(--sp-1000) + var(--sp-400)); }
    /* Room for its head's word and the sort mark beside it, not only for the avatars below. */
    .columns[data-subtree] :is(.fields-head, .level[data-columns]) .cell[data-field='people'] { inline-size: var(--sp-800); }
    .columns[data-subtree] :is(.fields-head, .level[data-columns]) .cell[data-field='progress'] { inline-size: calc(var(--sp-1000) + var(--sp-100)); }

    /* The title's at the start, the fields' over their cells; the rows' own start and end padding,
       so a head stands over its column. */
    .fields-head {
      display: flex;
      align-items: center;
      gap: var(--sp-100);
      /* Where a row's title starts: past the twist and the box - in a simple list past the box's
         44-point target alone. */
      padding-inline: calc(var(--sp-800) + var(--sp-100)) var(--sp-150);
      border-block-end: var(--bw-hairline) solid var(--border-subtle);
    }

    .fields-head[data-simple] { padding-inline-start: calc(var(--sp-600) + var(--sp-150)); }
    /* A desk's key stands where the box would: past the twist alone. */
    .columns[data-desk] .fields-head,
    .fields-head[data-state] { padding-inline-start: calc(var(--sp-800) + var(--sp-100) - var(--sp-300)); }

    /* A head cell whose field went to the meta line: laid out, so its width is known, not seen -
       at the list's start, where it cannot widen the page past its edge. */
    .fields-head .cell[data-overflow] { position: absolute; inset-inline-start: 0; visibility: hidden; }

    .fields-head:not([data-columns]) {
      position: absolute;
      inset-inline: 0;
      inset-block-start: 0;
      block-size: 0;
      overflow: hidden;
      visibility: hidden;
      border: 0;
    }
  }

  .col-head {
    display: inline-flex;
    align-items: center;
    gap: var(--sp-025);
    padding: var(--sp-050) 0;
    border: 0;
    background: transparent;
    color: var(--text-subtle);
    font: inherit;
    font-size: var(--fs-050);
    font-weight: var(--fw-semibold);
    text-transform: uppercase;
  }
  button.col-head { cursor: pointer; }
  button.col-head:hover { color: var(--text-primary); }
  button.col-head:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); border-radius: var(--r-xs); }
  .title-head { flex: 1 0 var(--layout-list-title); }
  /* A desk's key leads its row, one width in every row and under its head (scene queue). */
  .key-head,
  .lead-key { flex: none; display: inline-flex; inline-size: var(--sp-1000); }
  /* The status before the title, one width in every row and under its head (N12). */
  .state-head,
  .lead-state { flex: none; display: inline-flex; min-inline-size: calc(var(--sp-1000) * 1.25); }

  /* One group head for every grouping (L4) - the simple list's categories, a column, a person, a
     due band - and the done group's fold (L5). */
  .group-head {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    margin: var(--sp-150) 0 0;
    padding: var(--sp-050) var(--sp-100);
    border: 0;
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    font-size: var(--fs-100);
    font-weight: var(--fw-semibold);
    text-align: start;
  }
  .group-head:first-child { margin-block-start: 0; }
  .group-count { color: var(--text-subtle); font-size: var(--fs-075); font-weight: var(--fw-medium); font-variant-numeric: tabular-nums; }
  .done-head { color: var(--text-secondary); cursor: pointer; border-radius: var(--r-sm); }
  .done-head:hover { background: var(--bg-surface-hover); }
  .done-head:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }

  .amount {
    padding: var(--sp-025) var(--sp-100);
    border-radius: var(--r-sm);
    background: var(--label-green-bg);
    color: var(--label-green-fg);
    font-size: var(--fs-050);
    font-weight: var(--fw-medium);
    white-space: nowrap;
  }
  .column-chip {
    padding: var(--sp-025) var(--sp-100);
    border-radius: var(--r-sm);
    background: var(--bg-surface-sunken);
    color: var(--text-secondary);
    font-size: var(--fs-050);
    font-weight: var(--fw-medium);
    white-space: nowrap;
  }
  .more-labels { color: var(--text-secondary); font-size: var(--fs-050); }

  .grip {
    display: inline-flex;
    flex: none;
    align-items: center;
    color: var(--text-subtle);
    cursor: grab;
    touch-action: none;
  }

  /* Rule 6: the movement is a `translate` and nothing else, and it is direct manipulation rather
     than decoration — the row is under the reader's finger. */
  .row[data-dragging] {
    translate: 0 var(--drag-offset);
    /* Rule 1: it is off the surface while it is being carried, so it is raised. */
    box-shadow: var(--shadow-overlay);
    border-radius: var(--r-md);
    background: var(--bg-surface);
    /* Out of the way of the measuring: the element under the pointer must be the list, not the
       row being carried over it. */
    pointer-events: none;
  }

  .row[data-dragging] .grip { cursor: grabbing; }

  /* Where it would land. Rule 3: an outline and not a tint, so it reads in greyscale and to a
     reader who does not perceive the accent. */
  .row[data-drop] {
    outline: var(--bw-thick) dashed var(--accent-primary);
    outline-offset: var(--sp-025);
    border-radius: var(--r-md);
  }

  /* Rule 6's floor. Under a reduced-motion preference the row does not travel; the state and the
     landing slot still say what is happening, which is the colour change the rule fixes as the
     least a movement may reduce to. */
  @media (prefers-reduced-motion: reduce) {
    .row[data-dragging] { translate: none; }
  }

  :global([data-motion='reduced']) .row[data-dragging] { translate: none; }

  .failure { margin: 0; color: var(--text-danger); font-size: var(--fs-075); max-width: 64ch; }

  /* The calm table (WB-4): one region with hairlines - the heads, the groups as sunken heads with
     their counts and adds, the rows ruled apart (`TaskRow isRuled`), the foot. No clip: the grip
     stands in the gutter before the region. */
  .columns[data-table] {
    gap: 0;
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-md);
    background: var(--bg-surface);
  }
  .columns[data-table] .level { gap: 0; }
  .columns[data-table] .group-head {
    margin: 0;
    padding: var(--sp-050) var(--sp-100);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
    background: var(--bg-surface-sunken);
    font-size: var(--fs-075);
  }
  .columns[data-table] .done-head { border-radius: 0; inline-size: 100%; }
  .columns[data-table] .section-row .group-head { flex: 1; }
  .group-name { display: inline-flex; align-items: center; gap: var(--sp-050); }
  .twist {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    border: 0;
    border-radius: var(--r-sm);
    background: none;
    color: var(--text-secondary);
    cursor: pointer;
  }
  .twist:hover { background: var(--bg-surface-hover); }
  .twist:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  /* A parent's head stands where a group's name stands, edge to edge with the rows. */
  .parent-head { display: block; }
  .group-add { padding-inline: var(--sp-100); border-block-end: var(--bw-hairline) solid var(--border-subtle); }
  .foot { padding: var(--sp-100); }
  .swipe-hint { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  /* A finger's sideways swipe is the row's (§7); scrolling stays the browser's. */
  .columns[data-table] .row { touch-action: pan-y; }
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    /* A phone opens a row by its press; the act would only crowd the meta line. */
    .act { display: none; }
  }

  /* Every list's phone row (§7, scene queue 4): the check and the title, the person at the end of
     the title's line; under the title the meta line and, on a desk, the SLA bar, each one line. */
  .row[data-phone] { position: relative; }
  /* The whole phone row opens its entry (§7): the title's press is stretched over the row, and the
     row's own controls - the tick, the state, the person - stand above it. */
  .row[data-phone] :global(.task-row > .row) { position: relative; }
  .row[data-phone] :global(.task-row > .row > .content) { position: static; }
  .row[data-phone] :global(.task-row > .row > .content::after) { content: ''; position: absolute; inset: 0; }
  .row[data-phone] :global(.task-row > .row > .leading),
  .row[data-phone] .phone-meta :global(button),
  .row[data-phone] .phone-person { position: relative; z-index: 1; }
  .row[data-phone] :global(.task-row > .row) {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: start;
    column-gap: var(--sp-150);
    row-gap: var(--sp-100);
  }
  .row[data-phone] :global(.task-row > .row > .leading) { grid-column: 1; grid-row: 1 / 3; }
  .row[data-phone] :global(.task-row > .row > .content) { grid-column: 2; grid-row: 1; font-weight: var(--fw-semibold); }
  .row[data-phone] :global(.task-row > .row > .trailing) { display: contents; }
  /* A twist only where the entry holds parts: a leaf's empty slot would push the check in. */
  .row[data-phone] :global(.task-row .twist:empty) { display: none; }
  .phone-person { grid-column: 3; grid-row: 1; display: inline-flex; }
  .phone-meta { grid-column: 2 / 4; grid-row: 2; display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); min-inline-size: 0; font-size: var(--fs-075); }
  .phone-key { display: inline-flex; align-items: center; gap: var(--sp-050); }
  .phone-state { display: inline-flex; align-items: center; gap: var(--sp-100); }
  /* Mark and chip stand on the title's first line: the leading is that line high, and what is
     taller in it - the twist's thumb target - overflows it evenly. */
  .row[data-phone] :global(.task-row > .row > .leading:has(.phone-state)) { align-self: start; block-size: calc(var(--fs-100) * var(--lh-normal)); }
  .phone-key:empty { display: none; }
  .phone-sla { grid-column: 2 / 4; grid-row: 3; display: flex; min-inline-size: 0; }
  .phone-sla :global(.sla), .phone-sla :global(.deadline) { flex: 1; }
  /* An entry's parts on a phone (#s7): every part on one line, its title losing its end. */
  .row[data-checklist] { position: relative; }
  .row[data-checklist] :global(.task-row > .row) { flex-wrap: nowrap; }
  .row[data-checklist] :global(.task-row .twist:empty) { display: none; }
  /* The press is a target tall on a phone; the title stands in its middle, beside the check. */
  .row[data-checklist] :global(.task-row > .row > .content) { display: flex; align-items: center; }
  .check-end { display: inline-flex; align-items: center; gap: var(--sp-100); color: var(--text-secondary); font-size: var(--fs-075); white-space: nowrap; }
  .phone-menu { position: absolute; inset-block-start: 0; inset-inline-end: 0; inline-size: var(--bw-hairline); block-size: var(--bw-hairline); overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
  .meta-field { display: inline-flex; align-items: center; gap: var(--sp-050); }
  .meta-field:empty { display: none; }

  /* A field without a column (§7): one line under the title, beside the title's start. */
  .row:has(.meta-line .meta-field > :global(*)) :global(.task-row > .row) {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    column-gap: var(--sp-100);
  }
  .row:has(.meta-line .meta-field > :global(*)) :global(.task-row > .row > .leading) { grid-column: 1; grid-row: 1 / 3; }
  .row:has(.meta-line .meta-field > :global(*)) :global(.task-row > .row > .content) { grid-column: 2; grid-row: 1; }
  .row:has(.meta-line .meta-field > :global(*)) :global(.task-row > .row > .trailing) { display: contents; }
  .row:has(.meta-line .meta-field > :global(*)) .row-end { grid-column: 3; grid-row: 1 / 3; }
  .meta-line { grid-column: 2; grid-row: 2; display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050) var(--sp-150); min-inline-size: 0; font-size: var(--fs-075); color: var(--text-secondary); }
  .meta-line:not(:has(.meta-field > :global(*))) { display: none; }
  /* Two lines at most from a tablet's width - the title and this one (N12, N14). */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width >= 600px) {
    .meta-line { flex-wrap: nowrap; overflow: hidden; }
  }

  /* Rule 1: a standalone notice, so it is raised rather than tinted. Rule 3: it is a list of what
     was lost and why, so nothing about it rests on the colour. */

  .empty-ways { display: flex; flex-wrap: wrap; justify-content: center; gap: var(--sp-100); }

  /* A thumb's target (§7): where the pointer is coarse or the window a phone's, the control's press
     reaches layout.target beyond its drawn box (P-2). */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (pointer: coarse), (width < 600px) {
    /* The head is the press's height, so the press stays inside it and off the first row's tick. */
    .group-head { min-block-size: var(--layout-target); padding-block: 0; }
    .group-head .twist { position: relative; }
    .group-head .twist::after { content: ''; position: absolute; inset-block: min(0%, calc((100% - var(--layout-target)) / 2)); inset-inline: min(0%, calc((100% - var(--layout-target)) / 2)); }
  }
</style>
