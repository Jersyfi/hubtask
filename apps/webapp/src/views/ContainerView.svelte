<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A hub or a collection, at its own address.
  //
  // One view for both, because the two differ in what they *hold* rather than in what they are:
  // a hub holds collections, a collection will hold entries. Everything above that line —
  // the trail, the name, the archive state, the controls — is the same screen, and two files would
  // be two places to fix the same thing.
  //
  // The breadcrumb is built from the **route** rather than from a remembered click, which is what
  // makes a deep link land with a correct trail: ADR-0028's `index.html` fallback exists so a deep
  // link survives a reload, and a trail assembled from navigation history would be empty after one.
  import { placeMark } from '../lib/workspace/PlaceMark.svelte';
  import ContainerMark from '../lib/workspace/ContainerMark.svelte';
  import StarToggle from '../lib/workspace/StarToggle.svelte';

  import {
    Button,
    DetailPane,
    Dialog,
    DensitySwitch,
    EmptyState,
    Icon,
    IconButton,
    PageHeader,
    ReadOnlyNotice,
    Skeleton,
    WorkPage,
    type ListDensity,
    type MenuItem,
    type PageAction,
  } from '@hubtask/design-system/components';

  import { untrack } from 'svelte';

  import Board from '../lib/entries/Board.svelte';
  import CollectionSummary from '../lib/entries/CollectionSummary.svelte';
  import CollectionFigure from '../lib/entries/CollectionFigure.svelte';
  import ContainerMilestone from '../lib/entries/ContainerMilestone.svelte';
  import { showsMilestone } from '../lib/data/kudos.ts';
  import { celebration } from '../lib/celebration.svelte.ts';
  import BulkBar from '../lib/entries/BulkBar.svelte';
  import TemplatesDialog from '../lib/entries/TemplatesDialog.svelte';
  import ViewsPanel from '../lib/entries/ViewsPanel.svelte';
  import ExportDialog from '../lib/entries/ExportDialog.svelte';
  import FeedsDialog from '../lib/entries/FeedsDialog.svelte';
  import EntryList from '../lib/entries/EntryList.svelte';
  import CollectionMoveDialog from '../lib/workspace/CollectionMoveDialog.svelte';
  import ViewPanel from '../lib/entries/ViewPanel.svelte';
  import QueryStrip from '../lib/entries/QueryStrip.svelte';
  import QueryChips from '../lib/entries/QueryChips.svelte';
  import { namesPlan, planNames } from '../lib/data/planNames.svelte.ts';
  import CalendarView from '../lib/entries/CalendarView.svelte';
  import { changedParts, groupingOf, lineOf, personNamed, readQuery, type Names, type ViewSetup } from '../lib/data/viewquery.ts';
  import { labels as labelStore } from '../lib/data/labels.svelte.ts';
  import { engine } from '../lib/data/engine.ts';
  import { READER_KEYS, formatQuery, segments, valuesRequest, type CountedValue, type QueryKey } from '@hubtask/query';
  import { VIEW_SCOPES, queryDocumentOf, scopeIdOf, type ViewScope } from '../lib/data/views.ts';
  import PlacePeople from '../lib/workspace/PlacePeople.svelte';
  import EmergencyNotice from '../lib/workspace/EmergencyNotice.svelte';
  import { actor } from '../lib/data/account.svelte.ts';
  import { deviceStore, openingLayout, rememberLayout } from '../lib/entries/layoutmemory.ts';
  import {
    isParentGrouping,
    isServerGrouping,
    offeredFields,
    rollupsAsked,
    offeredGrouping,
    offeredGroupings,
    openingArrangement,
    rememberArrangement,
    type DonePlacement,
    type ListArrangement,
    type ListField,
    type ListGrouping,
    type ListOffer,
  } from '../lib/entries/listview.ts';
  import { buckets } from '../lib/data/buckets.svelte.ts';
  import { accounts } from '../lib/data/accounts.svelte.ts';
  import { items } from '../lib/data/items.svelte.ts';
  import { changeRefusalCode, holds, mayDo, mayReadWorkspace, offerIn, roleOrder } from '../lib/data/capability.svelte.ts';
  import { manifest } from '../lib/data/capabilities.svelte.ts';
  import { entryTypesOffered, typesShown } from '../lib/data/entrytypes.ts';
  import { entryTypes } from '../lib/data/entrytypes.svelte.ts';
  import { actsAsDesk } from '../lib/portal/portal.ts';
  import { runsSprints } from '../lib/data/sprints.svelte.ts';
  import { modules, modulesHere } from '../lib/data/modules.svelte.ts';
  import { bothOf, groupOf, groupableFields, offeredByProfile, sortableFields } from '../lib/data/query.ts';
  import { customFields } from '../lib/data/customfields.svelte.ts';
  import { templates } from '../lib/data/templates.svelte.ts';
  import { feeds, views as savedViews } from '../lib/data/views.svelte.ts';
  import { queryOf } from '../lib/data/views.ts';
  import { captureRulesOf } from '../lib/entries/capture.ts';
  import { addsUp, queryFieldsFor } from '../lib/data/customfields.ts';
  import { rolledColumn } from '../lib/entries/rollup.ts';
  import { people } from '../lib/data/people.svelte.ts';
  import { takeOver } from '../lib/data/listhandoff.ts';
  import { selection } from '../lib/data/selection.svelte.ts';
  import { live } from '../lib/data/live.svelte.ts';
  import { suggestions } from '../lib/data/suggestions.svelte.ts';
  import { isPending } from '../lib/data/suggestions.ts';
  import { byItem } from '../lib/data/bulk.ts';
  import CreateCollectionDialog from '../lib/workspace/CreateCollectionDialog.svelte';
  import PositionDialog from '../lib/workspace/PositionDialog.svelte';
  import BoardLevelDialog from '../lib/entries/BoardLevelDialog.svelte';
  import ColumnsDialog from '../lib/entries/ColumnsDialog.svelte';
  import type { LevelSwitch } from '../lib/entries/boardlevel.ts';
  import { offerUndo } from '../lib/entries/undo.svelte.ts';
  import { placeMenu } from '../lib/workspace/placeMenu.ts';
  import { collectionViews } from '../lib/workspace/placeViews.ts';
  import CollectionHead from '../lib/workspace/CollectionHead.svelte';
  import AddViewMenu from '../lib/workspace/AddViewMenu.svelte';
  import { freeName, isInBar, isOwnPage, layoutOfView, newViewOf, viewOfLayout, viewsOfPlace } from '../lib/workspace/placeViews.ts';
  import CollectionCards from '../lib/workspace/CollectionCards.svelte';
  import HubProductLines from '../lib/workspace/HubProductLines.svelte';
  import HubActivity from '../lib/workspace/HubActivity.svelte';
  import { ownsHub, privacyAction, shutOut } from '../lib/workspace/privacy.ts';
  import { workspace } from '../lib/data/workspace.svelte.ts';
  import { boardShapeIn, ladderTypes, standsOnBoardLevel, typeLevelIn, workflows, workflowsIn } from '../lib/data/workflows.svelte.ts';
  import ItemView from './ItemView.svelte';

  import { announcer } from '../lib/announce.svelte.ts';
  import { page } from '../lib/frame/page.svelte.ts';
  import { recents } from '../lib/recents.svelte.ts';
  import { noteHubVisit } from '../lib/data/offlinehubs.ts';
  import { viewport } from '../lib/frame/viewport.svelte.ts';
  import { device } from '../lib/device.svelte.ts';
  import { capture } from '../lib/capture/capture.svelte.ts';
  import { create } from '../lib/create/create.svelte.ts';

  import { containers } from '../lib/data/containers.svelte.ts';
  import { archivalOf } from '../lib/data/containers.ts';
  import { DRAWABLE, isListLayout, layoutsOffered } from '../lib/entries/layouts.ts';
  import { actionsOfHead, type Act } from '../lib/palette/actions.ts';
  import { commands } from '../lib/palette/commands.svelte.ts';
  import { mayCreateIn } from '../lib/palette/sources.ts';
  import { anchorFor } from '../lib/data/rank.ts';
  import type {
    BulkOperation,
    BulkResult,
    SavedView,
    StateMode,
    TransportError,
    WorkItem,
  } from '@hubtask/sync-engine';

  import type { ItemsQuery } from '../lib/data/items.svelte.ts';

  import { messages, t } from '../lib/i18n/i18n.svelte.ts';
  import { renderProblem } from '../lib/problem.ts';
  import BoardPlacing from '../lib/levels/BoardPlacing.svelte';
  import InitiativeList from '../lib/entries/InitiativeList.svelte';
  import { levelRows } from '../lib/data/levelrows.svelte.ts';
  import { boardColumnsBy, boardReadLevel, columnsOf, groupingLevel, levelColourIn, levelLooks, levelsAbove, outlineLevelsOf, portfolioLevelOf, showChoices, shownLevel } from '../lib/entries/viewshow.ts';
  import { labelTokens } from '@hubtask/design-system';

  interface Props {
    id: string;
    /**
     * The entry open beside the list (ADR-0061 decision 4): `?item=` on the collection's address,
     * from `large` up. The frame's router resolved it and `App.svelte` redirected below `large`,
     * so here it is only ever a pane. Opening from a row sets it; closing clears it; both are
     * navigations, so the address, a reload and the back button agree.
     */
    openItemId?: string;
    /** The view of the collection's bar the address names (`?layout=list|board|timeline`). */
    layoutAsked?: string;
    /** A saved view the address opens (`?view=`), a view of the bar too. */
    viewAsked?: string;
    onnavigate: (path: string) => void;
    onreplace?: (path: string) => void;
  }

  const { id: idAsked, openItemId, layoutAsked, viewAsked, onnavigate, onreplace = onnavigate }: Props = $props();
  // The id as a derived value: `LazyView` spreads a new props object on every change of address,
  // and an effect reading the prop itself would re-run on a `?layout=` or `?item=` - its cleanup
  // emptying the selection the screen keeps across its views (design-system.md §11.9).
  const id = $derived(idAsked);

  /** The open entry, for the pane's head: read by the view inside; this only needs its words. */
  const openItem = $derived(openItemId ? items.find(openItemId) : undefined);

  /** The collection's address with the saved view it shows kept, so the pane never leaves the view. */
  function screenWith(itemId?: string): string {
    const params = new URLSearchParams();
    if (viewAsked) params.set('view', viewAsked);
    if (itemId) params.set('item', itemId);
    const search = params.toString();
    return `/collections/${id}${search ? `?${search}` : ''}`;
  }
  function openBeside(itemId: string) {
    onnavigate(screenWith(itemId));
  }

  /**
   * How a row opens its entry (design-system.md §11.8): beside the list in the panel, from `large`
   * up and where the person keeps the panel; whole, as its page, otherwise. Undefined lets the row
   * go to the page itself.
   */
  const opensBeside = $derived(viewport.isLarge && device.openMode === 'panel');

  /** The panel's width bounds: the tokens' floor, seven tenths of the window at most. */
  const panelBounds = $derived.by(() => {
    void viewport.isLarge;
    const root = getComputedStyle(document.documentElement);
    const read = (token: string) => Number.parseFloat(root.getPropertyValue(token)) || 0;
    return { min: read('--layout-panel-min'), reset: read('--layout-panel-width'), max: Math.round(window.innerWidth * 0.7) };
  });

  /** The switch in the panel's head: every entry whole from now on, starting with this one. */
  /** *Full page* in the panel's switch: this entry opens whole, and so does every one after it. */
  function openWhole() {
    device.setOpenMode('whole');
    if (openItemId) onnavigate(`/items/${openItemId}`);
  }

  /**
   * Closing the pane puts the focus back on the row it came from - the reader who opened it from
   * the list is still in the list, which is the point of a pane. The row is found after the
   * navigation has redrawn, when nothing has focus but the body.
   */
  function closePane() {
    const rowId = openItemId;
    onnavigate(screenWith());
    queueMicrotask(() => {
      if (document.activeElement && document.activeElement !== document.body) return;
      document.querySelector<HTMLElement>(`[data-row="${rowId}"] a`)?.focus();
    });
  }

  // Its own read as well as the levels. A deep link to a collection may be the first thing this
  // client ever asks for, and its hub is then not loaded either — looking only in the levels would
  // say "not in this workspace" about a container that is simply not fetched yet.
  // `untrack` for the reason `WorkspaceNav` records: the listener writes the store, writing it
  // reads it, and an effect tracking that read cancels its own subscription before the answer
  // lands. This one depends on `id`.
  $effect(() => {
    const wanted = id;
    return untrack(() => containers.openSingle(wanted));
  });

  /**
   * Which layout the reader is looking at, and what they have asked of the entries.
   *
   * The layout a person chose for a collection is kept for them on this device (UC-WRK-28 check 6,
   * design-system.md §11.10) and sent nowhere; saving a view is its own act, and a switch here
   * writes no `SavedView`.
   */
  let chosenLayout = $state('LIST_COLLAPSED');
  /** The layout drawn: a saved view's while the address opens one, else the one chosen. */
  let layout = $derived.by(() => {
    void viewKey;
    return untrack(() => (currentView && currentView.layout !== 'TIMELINE' ? currentView.layout : chosenLayout));
  });
  /** A layout chosen here, or opened from the device: drawn, and the one a view's end returns to. */
  function drawLayout(next: string) {
    chosenLayout = next;
    layout = next;
  }
  let query = $state<ItemsQuery>({});

  const container = $derived(containers.find(id));

  // The modules on where this place is (UC-INS-21 check 3): a hub narrows the workspace's, so its
  // screens are drawn for its own set, read beside the place; the workspace's until it answers.
  let placeModules = $state<readonly string[] | undefined>(undefined);
  // The options in use here: a read of an option that is off is refused, so it is not asked.
  let placeOptions = $state<readonly string[]>([]);
  $effect(() => {
    const at = id;
    placeModules = undefined;
    placeOptions = [];
    if (!at) return;
    return untrack(() => modules.here(at, (next) => {
      if (next.status !== 'ready') return;
      placeModules = next.data.modules_on;
      placeOptions = next.data.options_on ?? [];
    }));
  });
  const modulesOn = $derived(modulesHere(manifest.value?.modules_on, placeModules));
  const placeManifest = $derived(manifest.value ? { ...manifest.value, modules_on: modulesOn } : undefined);

  /** The collection's level for its tasks: a list, board columns or a workflow (build-plan §5). */
  let stateMode = $state<StateMode | undefined>(undefined);
  /** Each entry type's own level, from the same read: the replica's record carries neither. */
  let stateModes = $state<Readonly<Record<string, StateMode>> | undefined>(undefined);
  $effect(() => {
    const wanted = id;
    if (container?.type !== 'COLLECTION') return;
    return untrack(() => containers.levelOf(wanted, (level, byType) => {
      stateMode = level;
      stateModes = byType;
    }));
  });

  // The workflow the collection runs for its tasks, where it runs one: the board's columns then
  // show its statuses (build-plan §5), and the head names it with a link to where it is
  // defined (UC-FLW-02 check 5). Read only where the module is on: elsewhere the server refuses the
  // read, and every collection would log the refusal (run R3 at 10⁷ entries).
  const workflowsOn = $derived(typesShown(placeManifest));
  /** A workflow stays in force on the server with the module off (`WorkflowGate`): it is paused here. */
  const isWorkflowPaused = $derived(placeManifest !== undefined && !workflowsOn);
  $effect(() => {
    if (!workflowsOn) return;
    return untrack(() => workflows.open());
  });
  /** The types of its ladder: the head and the board read the workflows of these alone, never the hub's phases'. */
  const typesHere = $derived(ladderTypes(container?.structure?.settings.ladder ?? []));
  /** Every workflow a type of its ladder runs here, named in the head: a template maps its own types, not `task`. */
  const workflowsHere = $derived(
    container?.type === 'COLLECTION' ? workflowsIn(workflows.list, container.id, container.parent_id ?? undefined, typesHere) : [],
  );
  /** The board's status columns: every workflow a type of its ladder runs here, not only the task's. */
  const boardShape = $derived(
    container?.type === 'COLLECTION' ? boardShapeIn(workflows.list, container.id, container.parent_id ?? undefined, typesHere) : undefined,
  );
  /** The ladder's board level, whose entries stand in the collection's columns. */
  const boardRung = $derived((container?.structure?.settings.ladder ?? []).find((rung) => rung.board)?.key);
  /** An entry type's own level and workflow (build-plan §5): the server answers it per type. */
  function levelOfType(entryType: string, entryLevel: string | null | undefined, shape: string) {
    if (!container) return undefined;
    const isOnBoardLevel = standsOnBoardLevel(boardRung, entryLevel, shape);
    return typeLevelIn(workflows.list, container.id, container.parent_id ?? undefined, stateModes, stateMode, entryType, isOnBoardLevel);
  }

  /** What this collection offers: the installation's answers, narrowed to its structure in force. */
  const offer = $derived(offerIn(container?.structure?.settings));

  /** The layouts that may be chosen here: the switch's and the palette's one answer. */
  const offeredLayouts = $derived(container ? layoutsOffered(container, manifest.value) : []);
  /** Whether both list layouts are offered, so the list carries its *Show what is inside* toggle. */
  const listsBoth = $derived(['LIST_COLLAPSED', 'LIST_EXPANDED'].every((each) => offer.layouts.includes(each)));
  /** The list layout this collection offers, where the add form lives. */
  const listLayout = $derived(offeredLayouts.find(isListLayout) ?? 'LIST_COLLAPSED');

  /**
   * What the opening layout is chosen from: what may be chosen here, the list's both values where
   * the list is offered; everything this client draws while the manifest is not yet read.
   */
  const choosable = $derived(
    (offeredLayouts.length === 0
      ? DRAWABLE
      : DRAWABLE.filter((each) => offeredLayouts.includes(each) || (isListLayout(each) && offeredLayouts.some(isListLayout))))
      .filter((each) => each !== 'TIMELINE'),
  );

  /** What the collection offers and opens with, as one key, so a re-read that changes neither leaves the layout alone. */
  const offeredViews = $derived(JSON.stringify({ views: container?.structure?.settings?.views ?? null, choosable }));

  // The layout a collection opens with: the person's remembered one where it is still offered,
  // else the collection's default, else the list.
  $effect(() => {
    const wanted = id;
    const account = actor.account?.id;
    const read = JSON.parse(offeredViews) as {
      views: { offered?: string[]; default?: string } | null;
      choosable: string[];
    };
    untrack(() => {
      const opening = openingLayout({
        store: deviceStore(),
        accountId: account,
        collectionId: wanted,
        offered: read.views?.offered ?? [],
        preferred: read.views?.default,
        drawable: read.choosable,
      });
      // An open saved view keeps its own layout drawn: the opening one is what its end returns to.
      if (currentView && currentView.layout !== 'TIMELINE') chosenLayout = opening;
      else drawLayout(opening);
    });
  });

  /** The collection's *Timeline* address, keeping a saved view the reader is in. */
  const timelinePath = (viewId: string | undefined) => `/collections/${idAsked}/timeline${viewId ? `?view=${encodeURIComponent(viewId)}` : ''}`;
  // `?layout=timeline` of old links and bookmarks: the timeline's own address now.
  $effect(() => {
    if (layoutAsked === 'timeline') untrack(() => onreplace(timelinePath(viewAsked)));
  });

  // A view of the bar the address names wins over the remembered layout, once what may be chosen is read.
  $effect(() => {
    const asked = layoutOfView(layoutAsked, listLayout);
    void offeredViews;
    if (!asked || !choosable.includes(asked)) return;
    untrack(() => {
      if (asked === listLayout && isListLayout(layout)) return;
      // The list comes back as it was left: open or folded, as *Show what is inside* last said.
      chooseLayout(asked === listLayout && lastList && choosable.includes(lastList) ? lastList : asked);
    });
  });

  /**
   * A view of this collection's own screen keeps the entry open beside it (`?item=`), as the
   * layout switch did; a view that is a screen of its own does not.
   */
  function keepingOpen(path: string): string {
    const open = new URLSearchParams(location.search).get('item');
    const url = new URL(path, location.origin);
    // The collection's screen and its *Timeline* draw the same pane (§6.3).
    const sameScreen = [`/collections/${id}`, `/collections/${id}/timeline`];
    if (!open || !sameScreen.includes(url.pathname) || !sameScreen.includes(location.pathname)) return path;
    url.searchParams.set('item', open);
    return `${url.pathname}${url.search}`;
  }

  /** Which list layout was drawn last, so the bar's *List* returns to it. */
  let lastList = $state<string | undefined>(undefined);

  /** A layout the person chose: drawn, and kept for them on this device; a view opening keeps none. */
  function chooseLayout(chosen: string, isOpening = false) {
    // The timeline is its own address, and the list and the board are the collection's (§6.3).
    // A saved view opening in the other one replaces the address, so *Back* does not bounce.
    const go = isOpening ? onreplace : onnavigate;
    if (chosen === 'TIMELINE') {
      go(timelinePath(viewAsked));
      return;
    }
    // A view opened draws its layout on the screen only: neither the device nor a view's end,
    // which returns to the layout chosen here, keeps it - as with its arrangement.
    if (isOpening) layout = chosen;
    else drawLayout(chosen);
    if (isListLayout(chosen)) lastList = chosen;
    if (!isOpening) rememberLayout(deviceStore(), actor.account?.id, id, chosen);
  }

  /**
   * The path this container sits on, and the role this reader holds along it.
   *
   * `STRUCTURE` is what defining a custom field takes, and a role is held at a scope rather than
   * globally — so it is composed the same way the members dialog composes its own path. Nothing
   * here decides anything: the gate is a prediction, and the server's refusal is what a reader
   * meets when it is wrong.
   */
  const containerPath = $derived(
    container?.type === 'HUB'
      ? { hubId: container.id }
      : { hubId: container?.parent_id ?? undefined, collectionId: container?.id },
  );

  $effect(() => {
    if (!container) return;
    people.open(containerPath);
  });

  /**
   * The reader's effective role here - the strongest along the container's path, their own or a
   * group's - which is the role the server decides by (`people.roleOf`). `undefined` while it is
   * still being read; the shape controls and the dialogs then wait rather than guess.
   */
  const myRole = $derived(container ? people.roleOf(containerPath, actor.account?.id, roleOrder()) : undefined);
  const structureRole = $derived(myRole ?? undefined);
  /** The workspace's shape is the reader's to change: *Save as preset* then offers the workspace. */
  /** Whether the reader may create entries in this collection, and why a row is not theirs to change. */
  const mayCreateHere = $derived(mayDo(myRole, 'create', false) === true);
  function changeRefusalOf(row: WorkItem): string | undefined {
    const code = changeRefusalCode(myRole, row.assignee_id != null && row.assignee_id === actor.account?.id);
    return code ? t(code) : undefined;
  }

  /**
   * The definitions in force here, as fields the query editor can offer.
   *
   * Only for a collection: a hub's screen lists containers rather than entries, and a definition
   * belongs to a collection or to the workspace — so there is no one set in force above one.
   */
  const customFieldFilters = $derived(
    container?.type === 'COLLECTION' ? queryFieldsFor(customFields.of(container.id)) : [],
  );
  /** The custom fields that hold a figure a view can add up below an entry (UC-WRK-49 check 7). */
  const rollupKeys = $derived(container?.type === 'COLLECTION' ? customFields.of(container.id).filter((each) => addsUp(each.kind)).map((each) => each.key) : []);

  /**
   * What the last bulk did, per entry, until the reader dismisses it.
   *
   * Kept here rather than in the bar because it belongs to the rows: a refusal is about an entry,
   * and the place a reader looks for it is the row it happened to. Cleared when the selection is,
   * and when the screen changes.
   */
  let lastResults = $state<ReadonlyMap<string, BulkResult>>(new Map());

  // `Escape` leaves the selection mode, from anywhere on the screen: a mode with no way out but a
  // small button is one somebody is stuck in (ADR-0063 decision 8). It is on the window rather
  // than on a node, because the reader may be anywhere — a filter panel, a dialog's trigger, the
  // page head — and a dialog that is open takes the key first, as its own overlay should.
  $effect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || !selection.isOn) return;
      // An overlay that took the key - a select's open list - marks it; one press closes one layer.
      if (event.defaultPrevented) return;
      if (document.querySelector('dialog[open], [role="dialog"], [role="menu"]')) return;
      selection.stop();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  });

  // A selection is about what is in front of somebody, so it does not survive the screen.
  $effect(() => {
    void id;
    return () => {
      selection.clear();
      lastResults = new Map();
    };
  });

  // The views that apply here, and this reader's own feeds. Both read once for their dialogs.
  $effect(() => {
    if (container?.type !== 'COLLECTION') return;
    const wanted = container.id;
    return untrack(() => savedViews.open(wanted));
  });

  $effect(() => untrack(() => feeds.open()));

  // The templates that apply here, read once for the dialog.
  $effect(() => {
    if (container?.type !== 'COLLECTION') return;
    const wanted = container.id;
    return untrack(() => templates.open(wanted));
  });

  // The definitions in force here, read once for the dialog and for the filter editor below.
  $effect(() => {
    if (container?.type !== 'COLLECTION') return;
    const wanted = container.id;
    return untrack(() => customFields.open(wanted));
  });
  // The hub above a collection, for the trail. Read on its own for the same reason.
  $effect(() => {
    const parent = container?.type === 'COLLECTION' ? container.parent_id : undefined;
    if (!parent) return;
    return untrack(() => containers.openSingle(parent));
  });
  const hub = $derived(
    container?.type === 'COLLECTION' && container.parent_id
      ? containers.find(container.parent_id)
      : undefined,
  );
  const archival = $derived(container ? archivalOf(container) : 'active');
  const hasAi = $derived(manifest.value?.features?.ai_suggestions === true);

  /** The ✦ at the figure: how this collection stands, asked of AI and drawn under the head. */
  async function askHowItStands() {
    if (!container) return;
    failure = undefined;
    try {
      await suggestions.askContainer(container.id);
    } catch (error) {
      failure = renderProblem(error as TransportError, messages);
    }
  }
  const isReadOnly = $derived(archival !== 'active');

  /**
   * The level a kept summary becomes an entry of: the first top level that carries notes, where the
   * reader may add one and the collection is not read-only. None, and the summary is read only.
   */
  const summaryKeepType = $derived(
    mayCreateHere && !isReadOnly ? offer.rootTypes().find((type) => offer.supports(type, 'NOTES').status === 'permitted') : undefined,
  );
  /** Whether any level of this collection carries a capability - what its filter may ask about. */
  const carriedHere = $derived.by(() => {
    const levels = container?.structure?.settings?.levels;
    if (!levels) return undefined;
    return (capability: string) => levels.some((level) => offer.supports(level.type as string, capability).status === 'permitted');
  });
  const summaryAsk = $derived(container ? suggestions.askingOf(container.id) : undefined);

  /**
   * What this collection's list can show (concept round 2, §2; `listview.ts`): its levels, its
   * amount, its columns, and which of the fields its levels carry.
   */
  const listOffer = $derived.by((): ListOffer | undefined => {
    if (container?.type !== 'COLLECTION' || !carriedHere) return undefined;
    const settings = container.structure?.settings;
    const levels = settings?.levels ?? [];
    return {
      isSimple: levels.length === 1,
      isLevelled: levels.length > 1,
      offersAmount: Object.values(settings?.fields ?? {}).some((field) => (field?.capabilities ?? []).includes('AMOUNT')),
      hasColumns: buckets.of(container.id).length > 0,
      carriesDue: carriedHere('DUE_DATE'),
      carriesPeople: carriedHere('ASSIGNMENT') || carriedHere('MEMBERS'),
      carriesLabels: carriedHere('LABELS'),
      showsTypes: typesShown(placeManifest),
      isDesk: isDesk && modulesOn.includes('SERVICE_DESK'),
      runsWorkflow: stateMode === 'WORKFLOW' || workflowsHere.length > 0,
      customKeys: customFieldFilters.map((field) => field.field.slice('custom_fields.'.length)),
      offersGoals: modulesOn.includes('GOALS'),
      offersEstimate: modulesOn.includes('PLANNING') && placeOptions.includes('planning.estimates'),
      levelsAbove: aboveShown,
      rollupKeys,
    };
  });
  /**
   * What the device kept for this collection, else the template's. Derived, never written by an
   * effect: the list's keyed columns follow it, and an effect's write breaks their update when a
   * collection is opened again (known-traps.md, "Clients").
   */
  let deviceArrangement = $derived.by((): ListArrangement | undefined => {
    const wanted = id;
    const account = actor.account?.id;
    const offered = listOffer;
    return untrack(() => (offered ? openingArrangement({ store: deviceStore(), accountId: account, collectionId: wanted, offer: offered }) : undefined));
  });
  /**
   * What the person arranged in the open view, or a view applied from the menu where the address
   * names none: no new offer replaces it, and opening a view starts without it.
   */
  let viewArranged = $derived.by((): ListArrangement | undefined => {
    void viewKey;
    return undefined;
  });
  /**
   * The arrangement in force: a saved view's while the address opens one, else the device's. A
   * view's is its own, never written to the device, so its end gives the device's back.
   */
  const arrangement = $derived.by(() => {
    // What the person changed in the open view stands; else the view's own over the device's,
    // taken again while the offer completes (a desk's types arrive after its first answer), and
    // never on a fresh read of the same view.
    if (viewArranged) return viewArranged;
    if (viewKey === '') return deviceArrangement;
    const held = deviceArrangement;
    return untrack(() => (currentView ? arrangementOfView(held, currentView.layout, currentView.visible_fields ?? undefined, currentView.grouping as Record<string, unknown>) : held));
  });
  $effect(() => {
    if (container?.type === 'COLLECTION') return untrack(() => buckets.open(container.id));
  });
  function arrange(next: ListArrangement) {
    if (currentView) {
      viewArranged = next;
      return;
    }
    viewArranged = undefined;
    deviceArrangement = next;
    rememberArrangement(deviceStore(), actor.account?.id, id, next);
  }
  /** A column head pressed: that order, and the other direction when it already is. */
  function sortByColumn(field: string) {
    if (sortField === field) sortDir = sortDir === 'ASC' ? 'DESC' : 'ASC';
    else {
      sortField = field;
      sortDir = 'ASC';
    }
  }


  // Built from the route rather than from a remembered click, which is what makes a deep link land
  // with a correct trail: a trail assembled from navigation history would be empty after a reload,
  // and ADR-0028's `index.html` fallback exists precisely so a reload works.
  const trail = $derived([
    ...(hub ? [{ id: hub.id, label: hub.name, href: `/hubs/${hub.id}` }] : []),
    // The last one is where the reader is, so it has no href — `Breadcrumb` reads that from the
    // absent href rather than from a flag.
    ...(container ? [{ id: container.id, label: container.name }] : []),
  ]);

  // A hub's collections are their own level, so opening this screen is what reads them.
  $effect(() => {
    if (container?.type !== 'HUB') return;
    const wanted = id;
    return untrack(() => containers.openLevel(wanted));
  });
  const collections = $derived(container?.type === 'HUB' ? containers.collectionsOf(id) : []);

  /**
   * The level this container is ranked within, and where it currently sits in it.
   *
   * A hub's level is the tenant's hubs; a collection's is its hub's collections. Both are already
   * loaded by the time the controls are usable — the sidebar reads the hubs, and this view reads
   * the level of the hub it is in.
   */
  const siblings = $derived(
    container?.type === 'HUB'
      ? containers.hubs
      : container?.parent_id
        ? containers.collectionsOf(container.parent_id)
        : [],
  );

  /**
   * Ranks a place of this level one step up or down - the position dialog offers it for every row.
   *
   * The keyboard path: WCAG 2.2 SC 2.5.7 wants a single-pointer alternative to every drag, and
   * the drag is built **against** this rather than the other way round. A rank change is a command before it is a gesture.
   *
   * A **hub** goes through `:reorder`, which is the only operation that can rank one — it sits in
   * nothing, so `:move`'s required `target_parent_id` has nothing to name. A collection
   * goes through `:move` naming the hub it is already in, which the operation documents as a
   * reorder.
   */
  async function moveSibling(placeId: string, offset: number) {
    if (!container) return;
    const from = siblings.findIndex((entry) => entry.id === placeId);
    const moved = siblings[from];
    if (from < 0 || !moved) return;
    const target = from + offset;
    if (target < 0 || target >= siblings.length) return;

    failure = undefined;
    try {
      if (container.type === 'HUB') {
        await containers.reorder(placeId, siblings, target, crypto.randomUUID());
      } else if (container.parent_id) {
        await containers.move(
          placeId,
          container.parent_id,
          anchorFor(siblings, placeId, target),
          crypto.randomUUID(),
        );
      }
      // Said out loud, as an entry's rank change is: the control kept focus and its name, and
      // the list quietly rearranged itself (4.1.3).
      announcer.say(
        t('app.rank.announced', { title: moved.name, position: target + 1, count: siblings.length }),
      );
    } catch (error) {
      failure = renderProblem(error as TransportError, messages);
    }
  }

  /** Archives or reactivates, and says so: the button keeps focus and only its label changes. */
  async function toggleArchived() {
    if (!container) return;
    failure = undefined;
    const archiving = archival === 'active';
    try {
      await containers.setArchived(container.id, archiving, crypto.randomUUID());
      announcer.say(
        t(archiving ? 'app.workspace.archived_announced' : 'app.workspace.unarchived_announced', {
          name: container.name,
        }),
      );
      // Archiving is offered back for the message's while, as every act that takes something out
      // of sight is (UC-WRK-28 check 3): no question first, and no way lost.
      if (archiving) offerUndo({ kind: 'place-archived', containerId: container.id, name: container.name });
    } catch (error) {
      failure = renderProblem(error as TransportError, messages);
    }
  }

  /** Moving a collection into another hub: the dialog with the server's pre-check (§5.3). */
  let isMovingHub = $state(false);

  /**
   * Moving a container and everything under it to the trash.
   *
   * **Confirmed, although it is reversible.** The trash is a soft delete and a restore brings the
   * whole batch back (I-C2), so this is not an irreversible act — but a hub is
   * two hundred entries and "one deletion" is the thing worth saying before it happens rather than
   * afterwards. The sentence says what goes with it, which is what a person is actually deciding.
   */
  // The collection's labels: create, update and remove, so the set the picker offers can be made
  // inside the application.
  //
  // No subscription of its own: a collection renders either the list or the board, and both open
  // the level already. A third reader of one list is what the stores exist to avoid.
  /** *Edit*: its name, description, colour and symbol (UC-WRK-33), and a hub's preset. */
  let isUsingTemplates = $state(false);
  let isManagingViews = $state(false);
  /** Which act of the *Views* menu opened the views dialog: saving, or changing one. */
  let viewsIntent = $state<'save' | 'manage'>('manage');
  /** The question of the view opened last, which the filter's controls take over. */
  /** The collection as it is filtered, being exported without a saved view. */
  let isExportingFiltered = $state(false);
  /**
   * The hub's or the collection's *Structure* panel (UC-WRK-23), and its open tab: the settings,
   * or one of the collection's parts - labels, fields, templates, automation, people
   * (ux-inventory.md §E4).
   */
  let isManagingFeeds = $state(false);
  /** The view an export or a subscription is about, if either is open. */
  let exporting = $state<SavedView | undefined>(undefined);
  let subscribing = $state<SavedView | undefined>(undefined);
  /**
   * *Import…* is one of capture's ways of adding: the dialog opens on its tab with this place as
   * the place, so an import looks and is chosen like every other add (design-system.md §11.8).
   */
  function startImport() {
    if (!container) return;
    capture.open(container.type === 'HUB' ? { hubId: container.id, mode: 'import' } : { collectionId: container.id, mode: 'import' });
  }
  /**
   * `STRUCTURE` is what an import takes: on the hub because it creates collections there, on a
   * collection because it may add the file's columns and labels.
   */
  const structure = $derived(holds(structureRole, 'STRUCTURE'));
  /**
   * A control that changes the shape of the workspace, or nothing where the reader's role may not
   * (UC-WRK-22 check 4, UC-WRK-01 check 6): absent rather than offered and refused (P-05).
   */
  const mayShape = $derived(structure.status === 'permitted');
  /**
   * Why nothing here can be changed - the notice's sentence, and the reason every control that
   * stays on the page gives, so the page says one thing (design-system.md §4, case 5). Under an
   * archived hub it names the hub, which is where *Unarchive* is; here there is none. Archived in
   * its own right, it tells a reader who may not unarchive whom to ask instead.
   */
  const readOnlyReason = $derived(
    archival === 'inherited'
      ? t('app.workspace.archived_above', { hub: trail[0]?.label ?? '' })
      : archival === 'archived'
        ? t(mayShape ? 'app.workspace.archived' : 'app.workspace.archived_ask')
        : undefined,
  );
  /** The notice's sentence, which the boxes that stay in the list name as their description. */
  const instanceId = $props.id();
  const readOnlyNoticeId = `container-${instanceId}-read-only`;
  function structureControl<T>(control: T): T | undefined {
    return mayShape ? control : undefined;
  }

  /**
   * The level switches (build-plan §5), for whoever may shape the collection and where it is not
   * archived: a list offers *Als Board anzeigen*; a board without a workflow *Zurück zur Liste* and,
   * where workflows are on, *Workflow aus diesen Spalten*. Each opens its preview first.
   */
  let levelAsked = $state<LevelSwitch | undefined>(undefined);
  const levelMenu = $derived<MenuItem[]>(
    container?.type !== 'COLLECTION' || !mayShape || isReadOnly
      ? []
      : stateMode === 'NONE'
        ? [{ id: 'level:board', label: t('app.board.level.menu_board'), hasSeparatorBefore: true }]
        : stateMode === 'COLUMNS'
          ? [
              { id: 'level:list', label: t('app.board.level.menu_list'), hasSeparatorBefore: true },
              ...(workflowsOn ? [{ id: 'level:workflow', label: t('app.board.level.menu_workflow') }] : []),
            ]
          : [],
  );
  /**
   * Columns as the list's own structure (#s10d), from the board's panel: given to a list without
   * any, taken off where they are not a workflow's, for whoever may shape the collection.
   */
  let columnsAsked = $state<'give' | 'take' | undefined>(undefined);
  const columnsOffer = $derived<'give' | 'take' | undefined>(
    container?.type !== 'COLLECTION' || !mayShape || isReadOnly ? undefined : stateMode === 'NONE' ? 'give' : stateMode === 'COLUMNS' ? 'take' : undefined,
  );
  /** Given columns, the board shows them: the view groups by its columns from then on. */
  function columnsChanged(asked: 'give' | 'take') {
    if (asked === 'give') columnsBy = 'bucket_id';
    else if (columnsBy === 'bucket_id') columnsBy = 'is_completed';
  }

  function levelSwitched(asked: LevelSwitch) {
    if (asked === 'board' && offeredLayouts.includes('KANBAN')) chooseLayout('KANBAN');
    if (asked === 'list') chooseLayout(listLayout);
  }

  let isTrashing = $state(false);
  let isTrashingNow = $state(false);

  /**
   * Which privacy control the hub's menu draws, if any (UC-ID-16): only the one the server would
   * accept (P-05, `privacyAction`). The role on the workspace is read on its own path - along a
   * private hub it is not in force, and it is exactly what decides the right to create hubs.
   */
  $effect(() => {
    if (mayReadWorkspace() !== true) return;
    return untrack(() => workspace.open());
  });
  const workspaceRole = $derived(
    people
      .along({})
      .find((membership) => membership.account_id === actor.account?.id && membership.scope_type === 'TENANT')
      ?.role as string | undefined,
  );
  const privacyControl = $derived(
    container?.type === 'HUB'
      ? privacyAction({
          isPrivate: container.private === true,
          ownsHub: ownsHub(people.along(containerPath), actor.account?.id, container.id),
          mayCreateHubs: holds(workspaceRole, 'STRUCTURE').status === 'permitted',
          isOffered: workspace.workspace?.private_hubs_offered === true,
        })
      : undefined,
  );
  /** Who loses the hub when it turns private: read it through the workspace, hold nothing on it. */
  const losers = $derived(container?.type === 'HUB' ? shutOut(people.along(containerPath), container.id) : []);
  $effect(() => {
    accounts.resolve(losers);
  });
  let isChangingPrivacy = $state(false);
  let isChangingPrivacyNow = $state(false);

  async function changePrivacy() {
    if (!container) return;
    const name = container.name;
    const next = !container.private;
    isChangingPrivacyNow = true;
    failure = undefined;
    try {
      await containers.setPrivacy(container.id, next, container.version);
      isChangingPrivacy = false;
      announcer.say(t(next ? 'app.workspace.private_announced' : 'app.workspace.shared_announced', { name }));
    } catch (error) {
      isChangingPrivacy = false;
      failure = renderProblem(error as TransportError, messages);
    } finally {
      isChangingPrivacyNow = false;
    }
  }

  async function moveToTrash() {
    if (!container) return;
    const name = container.name;
    isTrashingNow = true;
    failure = undefined;
    try {
      await containers.trash(container.id, container.version);
      isTrashing = false;
      announcer.say(t('app.workspace.trashed_announced', { name }));
      // The container is gone from this address, so the reader goes somewhere that still exists.
      onnavigate(hub ? `/hubs/${hub.id}` : '/');
    } catch (error) {
      failure = renderProblem(error as TransportError, messages);
    } finally {
      isTrashingNow = false;
    }
  }

  // Creating a collection in this hub. A hub that holds none is where a workspace is started, and
  // before this the only way to start one was `hubctl`.
  let isCreatingCollection = $state(false);

  /**
   * *New* in a hub's head opens *Create* preset to the hub (§6.12, C-1, C-2): one way to create,
   * whose kinds follow the reader's role and the modules on here. Drawn where *Create* offers this
   * reader something to make here - a collection for whoever shapes the hub, a note wherever the
   * reader writes, as the base has it (UC-DOC-19 check 1); nothing offered, no button (P-05).
   */
  const mayWriteHere = $derived(holds(structureRole, 'WRITE_ITEMS').status === 'permitted');
  const offersNew = $derived(
    container?.type === 'HUB' && !readOnlyReason && (mayShape || mayWriteHere),
  );
  const newMenu = $derived(
    offersNew ? { label: t('app.nav.new'), icon: 'plus' as const, opener: 'new-in-hub', onclick: () => create.summon() } : undefined,
  );


  let failure = $state<ReturnType<typeof renderProblem> | undefined>(undefined);

  // The bar carries the title on a phone (ADR-0061 decision 2); the head then reads its heading
  // rather than drawing it. Cleared when this screen leaves.
  $effect(() => page.entitle(container?.name));

  // What the overview's "what you had open" is built from, for the two container levels. Noted
  // once the level is known, because the mark on the row is what it says.
  $effect(() => {
    if (!container?.name) return;
    recents.note({ kind: container.type === 'HUB' ? 'hub' : 'collection', id: container.id, title: container.name, placeId: container.parent_id ?? undefined });
  });
  // Which hubs the browser's copy of a very large workspace holds (offline-sync.md §1).
  $effect(() => {
    const hubId = container?.type === 'HUB' ? container.id : container?.parent_id;
    if (hubId) noteHubVisit(actor.account?.id, hubId, Date.now());
  });

  /** The list, for the head's primary action: the form is the list's, the button is the head's. */
  let list = $state<EntryList | undefined>(undefined);

  /** The one panel *Ansicht* (E-21): open beside the list, a sheet on a phone. */
  let isFilterOpen = $state(false);
  /** A phone's filter sheet, opened by *Filter* on the view chip's line. */
  let isPhoneFilterOpen = $state(false);
  /**
   * Comfortable or compact (WB-4, E-5), a matter of this device like the theme; the switch keeps
   * it. Only from `expanded`: below it the frame's own density (spacious on a phone) holds.
   */
  let listDensity = $state<ListDensity>('comfortable');

  /** Why an entry cannot be created here, or nothing. The gate is the list's; the words are shared. */
  const addDisabledReason = $derived(
    isReadOnly
      ? readOnlyReason
      : offer.rootTypes().length === 0
        ? t('app.entries.no_root_type')
        : undefined,
  );

  /** Creating from the head: on a board or the timeline, the list is where the form lives. */
  /**
   * The page's *Add an entry*: capture, pointed at this collection (design-system.md §11.8). One
   * feature for every way of adding; its modes are the split this button used to carry - several
   * lines, a template, a file - and a list typed line after line keeps the field open.
   */
  function addFromHead(several = false) {
    if (!container || addDisabledReason) return;
    capture.open({ collectionId: container.id, mode: several ? 'lines' : 'one', keepsOpen: splitsLines });
  }

  /**
   * Whether the collection's capture line takes several lines as several entries (UC-WRK-25
   * check 1) - the rule every capture field reads, so the split offers *Several lines…* exactly
   * where the line would split them.
   */
  const splitsLines = $derived(captureRulesOf(container?.structure, '', []).splitsLines);


  /**
   * The page menu, in the three groups of design-system.md §11.8: act on the object, set it up,
   * and trash - last and alone. A reason stays a reason: the rank at the top of its level and
   * the move of a hub are offered with why they cannot be used, not left out.
   */
  /** Whether the reader may change any entry here at all - what selecting entries is for. */
  const mayChangeSome = $derived(mayDo(myRole, 'change', true) === true);
  /** Whether the reader may put this container in the trash: `DELETE_CONTAINER`, the owner's alone. */
  const mayDelete = $derived(holds(structureRole, 'DELETE_CONTAINER').status === 'permitted');


  /**
   * The place's own menu, the same items as its row in the navigation (`placeMenu`, design-system.md
   * §11.8): what is done to the place itself, for whom it may be done. Entries are the toolbar's.
   */
  // The types are read only where the portal could be offered: a collection with the desk on.
  $effect(() => {
    if (container?.type !== 'COLLECTION' || !modulesOn.includes('SERVICE_DESK')) return;
    return untrack(() => entryTypes.open());
  });
  const isDesk = $derived(
    container?.type === 'COLLECTION'
      && actsAsDesk(entryTypes.all, entryTypesOffered(container.structure?.settings, 'TASK'), container.parent_id),
  );
  const sprintsAt = $derived(container?.type === 'COLLECTION' && modulesOn.includes('PLANNING') && placeOptions.includes('planning.sprints') ? container.id : undefined);
  let sprintsRun = $state(false);
  let sprintName = $state<string | undefined>(undefined);
  $effect(() => {
    const at = sprintsAt;
    sprintsRun = false;
    if (!at) return;
    return untrack(() => runsSprints(at, (runs, running) => { sprintsRun = runs; sprintName = running; }));
  });
  /**
   * The place's views (user-experience.md §2.4): the strip under the head, offered to the palette
   * as *Go to <place> › <tab>*. No product is a head button or a menu item: the menu holds only
   * verbs on the place.
   */
  const tabActs = $derived<readonly Act[]>(
    container === undefined
      ? []
      : container.type === 'HUB'
        ? []
        : collectionViews({ id: container.id, modulesOn, optionsOn: placeOptions, isDesk, runsSprints: sprintsRun, sprintName })
          .filter(isOwnPage)
          .map((tab) => ({
            id: `page:tab-${tab.id}`,
            label: t('app.place_tabs.go_to', { place: container.name, tab: tab.code ? t(tab.code) : (('name' in tab ? tab.name : undefined) ?? '') }),
            icon: tab.icon,
            run: () => onnavigate(tab.href),
          })),
  );
  const pageMenu = $derived<MenuItem[]>(
    container === undefined
      ? []
      : [
          ...placeMenu({ type: container.type === 'HUB' ? 'HUB' : 'COLLECTION', mayShape, mayDelete, archival, privacy: privacyControl, readOnlyReason, offersPosition: container.type !== 'HUB' }, (code) => t(code)),
          ...levelMenu,
        ],
  );

  /**
   * The *Views* menu (ux-inventory.md §E4): the saved views of the bar, each opened by its
   * row, then saving what is on screen, changing a view, exporting the list as it is filtered and
   * the calendar subscriptions.
   */
  const heldViews = $derived(container?.type === 'COLLECTION' ? viewsOfPlace(savedViews.of(container.id), container.id, container.parent_id) : []);
  /** The saved views the bar shows, which the menu opens; Manage and `?view=` reach the others. */
  const barViews = $derived(heldViews.filter((view) => isInBar(view, placeOptions, (container?.structure?.settings.ladder ?? []).map((rung) => rung.key))));
  const viewsMenu = $derived<MenuItem[]>(container?.type !== 'COLLECTION' ? [] : [
    ...barViews.map((view) => ({ id: `open:${view.id}`, label: t('app.views.open_named', { name: view.name }), icon: 'saved-view' as const })),
    { id: 'save', label: t('app.views.menu_save'), icon: 'star' as const, hasSeparatorBefore: barViews.length > 0 },
    ...(heldViews.length > 0 ? [{ id: 'manage', label: t('app.views.menu_manage'), icon: 'pencil' as const }] : []),
    { id: 'export', label: t('app.views.menu_export'), icon: 'file-text' as const, hasSeparatorBefore: true },
    { id: 'feeds', label: t('app.views.menu_feeds'), icon: 'calendar' as const },
  ]);

  /**
   * The saved view the address opens (the bar's view, §3), once it is read, and what of it decides
   * the screen: by its id alone, so a fresh read of the same view - a teammate saved it - keeps what
   * the person changed in it until they open it again. Everything the
   * view sets is derived from it - leaving it for a layout's own tab gives back that layout's own
   * state - so no effect writes the view's state while a board is torn down.
   */
  const currentView = $derived(viewAsked ? heldViews.find((each) => each.id === viewAsked) : undefined);
  const viewKey = $derived(currentView?.id ?? '');
  const viewState = $derived.by(() => {
    void viewKey;
    return untrack(() => (currentView ? stateOfView(queryOf(currentView.query as Record<string, unknown>, currentView.grouping as Record<string, unknown>), currentView.grouping as Record<string, unknown>) : stateOfView({}, undefined)));
  });
  // A view of the timeline is the timeline's own address (§6.3).
  $effect(() => {
    if (currentView?.layout === 'TIMELINE') untrack(() => onreplace(timelinePath(viewAsked)));
  });
  const barCurrent = $derived(viewAsked ? `view:${viewAsked}` : viewOfLayout(layout));

  function choseView(id: string) {
    if (id.startsWith('open:')) {
      const view = heldViews.find((each) => `open:${each.id}` === id);
      if (view) applyView(queryOf(view.query as Record<string, unknown>, view.grouping as Record<string, unknown>), view.layout, view.name, view.visible_fields ?? undefined, view.grouping as Record<string, unknown>);
    } else if (id === 'save' || id === 'manage') {
      viewsIntent = id;
      isManagingViews = true;
    } else if (id === 'export') isExportingFiltered = true;
    else if (id === 'feeds') {
      subscribing = undefined;
      isManagingFeeds = true;
    }
  }

  /**
   * The whole of a view's state: what it does not name is the layout's own, never the last view's.
   * The line is spelled with the names read by then; a filter no text spells is kept whole.
   */
  function stateOfView(asked: ItemsQuery, grouping: Record<string, unknown> | undefined) {
    const spelled = lineOf(asked, names);
    return {
      kept: spelled === undefined ? asked.filter : undefined,
      line: spelled ?? '',
      sortField: asked.sort?.[0]?.field ?? '',
      sortDir: asked.sort?.[0]?.dir ?? ('ASC' as 'ASC' | 'DESC'),
      columnsBy: asked.group?.field ?? 'bucket_id',
      lanesBy: typeof grouping?.['lanes_by'] === 'string' ? grouping['lanes_by'] : '',
      dateField: typeof grouping?.['date_field'] === 'string' ? grouping['date_field'] : 'due_at',
      showsLimits: grouping?.['limits'] !== false,
    };
  }

  /**
   * A view's list arrangement over the one in force. A view that names no list grouping groups its
   * list by its field where the list offers it: a template's *By parent* or *By goal* names only
   * `field`. The fields it shows, as far as this collection offers them (concept round 2, §2).
   */
  function arrangementOfView(held: ListArrangement | undefined, viewLayout: string, visible?: readonly string[], grouping?: Record<string, unknown>): ListArrangement | undefined {
    if (!held || !listOffer) return held;
    const list = grouping?.['list'] ?? (isListLayout(viewLayout) ? grouping?.['field'] : undefined);
    const done = grouping?.['done'];
    const offered = offeredFields(listOffer);
    return {
      ...held,
      ...(offeredGrouping(listOffer, list) ? { grouping: offeredGrouping(listOffer, list) as ListGrouping } : {}),
      ...(done === 'inline' || done === 'bottom' || done === 'hidden' ? { done } : {}),
      ...(visible && visible.length > 0 ? { fields: offered.filter((field) => visible.includes(field)) } : {}),
    };
  }

  /**
   * Opens a view from the menu or the views dialog, where the address names none: its query and
   * its layout together - the half only a client knows what to do with is the layout. Its layout
   * and its arrangement stay on the screen, never on the device.
   */
  function applyView(asked: ItemsQuery, appliedLayout: string, name: string, visible?: readonly string[], grouping?: Record<string, unknown>) {
    const state = stateOfView(asked, grouping);
    kept = state.kept;
    line = state.line;
    sortField = state.sortField;
    sortDir = state.sortDir;
    columnsBy = state.columnsBy;
    lanesBy = state.lanesBy;
    dateField = state.dateField;
    showsLimits = state.showsLimits;
    chooseLayout(appliedLayout, true);
    viewArranged = arrangementOfView(arrangement, appliedLayout, visible, grouping);
    announcer.say(t('app.views.layout_applied', { name, layout: t(`app.view.${appliedLayout}`) }));
    baseSetup = viewTaken = setup;
  }

  function choseFromMenu(id: string) {
    if (id === 'select') selection.start();
    else if (id.startsWith('level:')) levelAsked = id.slice('level:'.length) as LevelSwitch;
    else if (id === 'settings') openStructure();
    else if (id === 'move') isMovingHub = true;
    else if (id === 'import') startImport();
    else if (id === 'position') isPositioning = true;
    else if (id === 'archive') void toggleArchived();
    else if (id === 'privacy') isChangingPrivacy = true;
    else if (id === 'trash') isTrashing = true;
  }

  /** The place's position among its siblings, changed one step at a time (`PositionDialog`). */
  let isPositioning = $state(false);

  /** Where this place's settings live: a page with a section each, as the administration's areas are. */
  const settingsPath = $derived(`/${container?.type === 'HUB' ? 'hubs' : 'collections'}/${id}/settings`);

  /** The settings page at its own address: on a phone the section list first, on a desk the first section beside it (PS-9). */
  function openStructure() {
    onnavigate(settingsPath);
  }

  /**
   * The head's three lists, built once and handed to the head and to the palette alike: the
   * palette lists what the head offers and nothing else (UC-WRK-27 check 2). The hub's primary is
   * what a hub is for - a collection - with import beside it; the collection's is an entry, with
   * the filter beside it and the templates as the verb's own list.
   */
  /** "Add an entry", or "Add item" where the one top level carries a name a person gave it (UC-WRK-23 check 6). */
  const addLabel = $derived.by(() => {
    const tops = offer.rootTypes();
    const only = tops.length === 1 ? offer.level(tops[0] ?? '') : undefined;
    return only?.name !== undefined ? only.add : t('app.entries.add');
  });
  const headPrimary = $derived<PageAction | undefined>(
    container === undefined
      ? undefined
      : container.type === 'HUB'
        ? structureControl({
            label: t('app.workspace.create_collection'),
            icon: 'plus',
            onclick: () => (isCreatingCollection = true),
            disabledReason: readOnlyReason,
            opener: 'add-collection',
          })
        : mayCreateHere
          ? {
              label: addLabel,
              icon: 'plus',
              onclick: () => addFromHead(),
              disabledReason: addDisabledReason,
              opener: 'add-entry',
            }
          : undefined,
  );
  /**
   * The order, the toolbar's own menu (design-system.md §11.1): the fields the installation lets
   * the entries be ordered by, narrowed to what this collection carries, and the direction.
   */
  let sortField = $derived(viewState.sortField);
  let sortDir = $derived(viewState.sortDir);
  const sortFields = $derived(
    offeredByProfile(sortableFields(manifest.value, customFieldFilters), carriedHere).map((field) => field.field),
  );

  // --- The one panel *Ansicht* (E-21, scene viewcfg) ------------------------------------------
  /** What is seen, as the Hubtask query typed (§6.11); the tree is read from it. */
  let line = $derived(viewState.line);
  /** A saved view's filter no text spells, kept whole beside the line (ADR-0102: a view keeps its tree). */
  let kept = $derived<ItemsQuery['filter']>(viewState.kept);
  let columnsBy = $derived(viewState.columnsBy);
  let lanesBy = $derived(viewState.lanesBy);
  let dateField = $derived(viewState.dateField);
  let showsLimits = $derived(viewState.showsLimits);

  /** A release or a sprint the line names, read only then (§6.11, Q-2). */
  const planned = planNames(() => ({
    hubId: container?.type === 'HUB' ? container.id : (container?.parent_id ?? undefined),
    collectionIds: container?.type === 'COLLECTION' ? [container.id] : [],
    wanted: namesPlan(line),
  }));
  // The levels by the reader's words: *Show* offers the ladder's, and a chip names a level (UC-WRK-47 check 7).
  $effect(() => {
    const at = container?.type === 'COLLECTION' ? (container.parent_id ?? undefined) : undefined;
    if (container?.type !== 'COLLECTION') return;
    return untrack(() => levelRows.open(at));
  });
  const levelChoices = $derived(showChoices(container?.structure?.settings.ladder ?? [], levelRows.inUse, messages.locale, t));
  /** Each level's names, symbol and colour, for the group heads and the groupings that name them. */
  const looks = $derived(levelLooks(
    container?.structure?.settings.ladder ?? [], levelRows.inUse, messages.locale, t,
    levelColourIn(entryTypes.all, labelTokens),
  ));
  /** A level's look by key, for the cards of a place with levels (UC-WRK-49 check 4). */
  const lookOfLevel = (key: string) => looks.get(key);
  /** The level the view shows and those above it, nearest first: what a list may be grouped by. */
  const shownKey = $derived(shownLevel(line));
  const aboveShown = $derived(levelsAbove(container?.structure?.settings.ladder ?? [], shownKey));
  /** A board of a level other than the board's has no columns of its own (scene #s6e). */
  const boardColumns = $derived(boardColumnsBy(
    container?.structure?.settings.ladder ?? [], shownKey, columnsOf(columnsBy, stateMode),
    (types) => container?.type === 'COLLECTION' && boardShapeIn(workflows.list, container.id, container.parent_id ?? undefined, types) !== undefined,
  ));
  /** The board's status columns: the workflows of the level it shows, else of every type here. */
  const boardTypes = $derived.by(() => {
    const ladder = container?.structure?.settings.ladder ?? [];
    const key = shownKey ?? boardReadLevel(ladder, undefined, 'KANBAN');
    return ladder.find((rung) => rung.key === key)?.entry_types;
  });
  const levelShape = $derived(
    container?.type === 'COLLECTION' && boardTypes && boardTypes.length > 0 ? (boardShapeIn(workflows.list, container.id, container.parent_id ?? undefined, boardTypes) ?? boardShape) : boardShape,
  );
  /** The level the collection's columns carry, named for the board that has none of its own. */
  const columnsCarry = $derived(boardColumns.ownsColumns ? undefined : looks.get(boardRung ?? '')?.plural);
  /** A grouping's words: the client's own, the parent by its level, a level further up by its name. */
  /** Lanes by the parent or a level further up (UC-WRK-49 check 2), and that level where the shown one has it above. */
  const isLaneByLevel = $derived(lanesBy === 'parent' || lanesBy.startsWith('ancestor.'));
  /**
   * A board in lanes takes the rest of the page and scrolls on its own, from `medium` and where the
   * window is tall enough to keep the head above it; a short window scrolls the page.
   */
  const boardFills = $derived(container?.type === 'COLLECTION' && layout === 'KANBAN' && lanesBy !== '' && !viewport.isCompact && !viewport.isShort);
  $effect(() => (boardFills ? page.fill('medium') : undefined));
  const laneLevel = $derived(isLaneByLevel ? aboveShown.find((key) => key === groupingLevel(lanesBy, aboveShown)) : undefined);
  function groupingLabel(grouping: ListGrouping): string {
    if (!isParentGrouping(grouping)) return t(`app.list.group_${grouping}`);
    const named = looks.get(groupingLevel(grouping, aboveShown) ?? '')?.name ?? '';
    return grouping === 'parent' ? t('app.view.group_parent', { level: named }) : named;
  }
  /** Names typed into the line, looked up among what this reader already holds (ADR-0102). */
  const names: Names = {
    release: planned.release,
    sprint: planned.sprint,
    person: (name) => personNamed(name, people.candidates(containerPath), (id) => accounts.nameOf(id)),
    label: (name) => labelStore.of(id).find((each) => each.name.toLowerCase() === name.toLowerCase())?.id,
    collection: (name) => (container?.parent_id ? containers.collectionsOf(container.parent_id) : []).find((each) => each.name.toLowerCase() === name.toLowerCase())?.id,
    nameOf: (field, value) =>
      field === 'level' ? levelChoices.find((each) => each.key === value)?.label
      : field === 'labels' ? labelStore.of(id).find((each) => each.id === value)?.name
        : field === 'collection_id' ? containers.find(value)?.name
          : field === 'release_id' ? planned.releaseName(value)
            : field === 'sprint_id' ? planned.sprintName(value)
              : accounts.nameOf(value),
  };
  $effect(() => {
    const at = id;
    if (container?.type !== 'COLLECTION') return;
    return untrack(() => labelStore.open(at));
  });

  /** #s8's list: the place's one level whose entries keep their work in other places. */
  const portfolioLevel = $derived(portfolioLevelOf(container?.structure?.settings.ladder ?? [], levelRows.inUse, line));
  /** A view of the place already shows #s8's level by its own name (a template's): the list keeps its own, one tab per name. */
  const portfolioViewHeld = $derived(portfolioLevel !== undefined && heldViews.some((view) => view.query?.filter !== undefined && shownLevel(formatQuery({ filter: view.query.filter as never }) ?? '') === portfolioLevel));
  /** #s8's list is drawn: it selects nothing and takes neither density nor the *View* panel, so neither is offered. */
  const isPortfolioList = $derived(portfolioLevel !== undefined && layout !== 'CALENDAR' && layout !== 'KANBAN');
  /** A list of a place with levels that shows none: everything, as a tree. */
  const readsTree = $derived(levelChoices.length > 0 && shownKey === undefined && isListLayout(layout));
  // A string, so a fresh arrangement with the same grouping does not read the list again.
  const listGroupedBy = $derived(arrangement !== undefined && isServerGrouping(arrangement.grouping) ? arrangement.grouping : undefined);
  const lineRead = $derived(readQuery(line, names, sortField ? { field: sortField, dir: sortDir } : undefined));
  // The figures of what lies below, as a string so that the same figures do not read the list again.
  const listRollup = $derived(isListLayout(layout) && arrangement ? JSON.stringify(rollupsAsked(arrangement.fields, arrangement.grouping, rollupKeys)) : '[]');
  const listEstimate = $derived(isListLayout(layout) && (arrangement?.fields.includes('estimate') ?? false));
  // The read follows the line once it can be read; a line still being fixed leaves the list as it was.
  $effect(() => {
    const read = lineRead;
    const withEstimate = listEstimate;
    const byParent = listGroupedBy;
    // A parent's group draws 50 rows and offers the rest; the entries serving no goal are named by
    // no filter, so a group by goals keeps its 200.
    const grouped = layout === 'KANBAN' ? groupOf(manifest.value, boardColumns.field, customFieldFilters) : byParent ? { field: byParent, limit_per_group: byParent === 'goals' ? 200 : 50 } : undefined;
    const boardLevel = boardReadLevel(container?.structure?.settings.ladder ?? [], shownKey, layout);
    const held = kept;
    const asTree = readsTree;
    const rollup = JSON.parse(listRollup) as NonNullable<ItemsQuery['rollup']>;
    if (!read.ok) return;
    untrack(() => {
      const filter = bothOf(bothOf(held, read.query.filter), boardLevel ? ({ field: 'level', op: 'EQ', value: boardLevel } as NonNullable<ItemsQuery['filter']>) : undefined);
      // Everything as a tree with a filter keeps what the matches hang under (UC-WRK-49 check 3).
      const withAncestors = asTree && read.query.filter !== undefined;
      query = { ...(filter ? { filter } : {}), ...(read.query.sort ? { sort: read.query.sort } : {}), ...(grouped ? { group: grouped } : {}), ...(withAncestors ? { withAncestors } : {}), ...(rollup.length > 0 ? { rollup } : {}), ...(withEstimate ? { withEstimate } : {}) };
    });
  });
  /** The line's top-level pieces, drawn as chips over the list. */
  const queryPieces = $derived(segments(`${line} `).pieces);

  const setup = $derived<ViewSetup>({
    layout,
    line,
    order: sortField ? { field: sortField, dir: sortDir } : undefined,
    grouping: arrangement?.grouping ?? 'none',
    done: arrangement?.done ?? 'inline',
    fields: arrangement?.fields ?? [],
    columnsBy: columnsOf(columnsBy, stateMode),
    lanesBy,
    dateField,
    limits: showsLimits,
  });
  function applySetup(next: ViewSetup) {
    if (next.layout !== layout) chooseLayout(next.layout);
    if (next.line !== line) {
      line = next.line;
      if (next.line.trim() === '') kept = undefined;
    }
    sortField = next.order?.field ?? '';
    sortDir = next.order?.dir ?? 'ASC';
    if (arrangement && (next.grouping !== arrangement.grouping || next.done !== arrangement.done || next.fields.join() !== arrangement.fields.join())) {
      arrange({ fields: next.fields as readonly ListField[], grouping: next.grouping as ListGrouping, done: next.done as DonePlacement });
    }
    columnsBy = next.columnsBy;
    lanesBy = next.lanesBy;
    dateField = next.dateField;
    showsLimits = next.limits;
  }
  // The tab's view is what the changes are counted against, taken when the tab or its saved view
  // changes. A layout's own tab asks nothing and orders by hand, so a line, an order or lanes
  // carried into it from the panel stay counted as changes rather than becoming the tab's (scene
  // viewcfg 1); a saved view's is the view as it opened.
  // A saved view's is taken again while its arrangement still follows the offer (a desk's types
  // arrive after the view is known), so the offer completing is never counted as a change; once
  // the person arranges, the view taken last stands.
  const isArranged = $derived(arrangement !== undefined);
  let viewTaken: ViewSetup | undefined;
  let baseSetup = $derived.by<ViewSetup | undefined>(() => {
    void barCurrent;
    void viewKey;
    if (!isArranged) return undefined;
    if (currentView) void arrangement;
    return untrack(() => {
      if (currentView && viewArranged !== undefined && viewTaken !== undefined) return viewTaken;
      viewTaken = currentView ? setup : undefined;
      return currentView ? setup : { ...setup, line: '', order: undefined, lanesBy: '' };
    });
  });
  // A line handed over in memory (a dashboard widget's *Als Liste öffnen*) is applied once the
  // tab's view is taken, so it counts as a change to save or discard, never as the view.
  $effect(() => {
    const at = id;
    if (!arrangement || !baseSetup || container?.type !== 'COLLECTION' || viewAsked) return;
    untrack(() => {
      const handed = takeOver(at);
      if (handed === undefined) return;
      kept = undefined;
      line = handed;
    });
  });
  // The level arrives after the tab's view is taken: a list's board is by done either way.
  const baseShown = $derived(baseSetup ? { ...baseSetup, columnsBy: columnsOf(baseSetup.columnsBy, stateMode) } : undefined);
  const viewChanged = $derived(baseShown ? changedParts(setup, baseShown) : 0);
  const baseName = $derived(currentView?.name ?? t(`app.view.${baseSetup?.layout ?? layout}`));
  const mayOverwrite = $derived(currentView !== undefined && (currentView.owner_id === actor.account?.id || holds(structureRole ?? undefined, 'STRUCTURE').status === 'permitted'));

  /**
   * The layouts the panel offers (§6.2, E-21): list, outline, board, timeline, calendar - this
   * collection's, the outline where both list layouts are (the card and *Show what is inside* are
   * one switch), and the calendar wherever a list is.
   */
  const panelLayouts = $derived(
    [
      ...offeredLayouts.filter((each) => each !== 'CALENDAR').flatMap((each) => (isListLayout(each) && listsBoth ? ['LIST_COLLAPSED', 'LIST_EXPANDED'] : [each])),
      ...(offeredLayouts.some(isListLayout) || offeredLayouts.includes('CALENDAR') ? ['CALENDAR'] : []),
    ],
  );
  const fieldLabel = (field: string) => {
    if (field.startsWith('custom_fields.')) return customNames[field.slice('custom_fields.'.length)] ?? field;
    // The parent as the board groups by it; the reader's key `parent` names the tree's parent_id.
    if (field === 'parent') return t('app.qkey.parent');
    // Done has no reader key; the scene's *Group by* names it as the list names its group.
    if (field === 'is_completed') return t('app.view.done');
    const key = Object.entries(READER_KEYS).find(([, name]) => name === field)?.[0];
    return key && messages.has(`app.qkey.${key.replaceAll('.', '_')}`) ? t(`app.qkey.${key.replaceAll('.', '_')}`) : field;
  };
  const columnLabel = (field: ListField) => {
    const rolled = rolledColumn(field);
    if (rolled) return t(rolled.code, rolled.key ? { field: customNames[rolled.key] ?? rolled.key } : {});
    return field.startsWith('cf.') ? (customNames[field.slice(3)] ?? field.slice(3)) : t(`app.list.col_${field}`);
  };
  const customNames = $derived<Record<string, string>>(
    container?.type === 'COLLECTION' ? Object.fromEntries(customFields.of(container.id).map((each) => [each.key, each.name ?? each.key])) : {},
  );
  const boardFields = $derived(
    offeredByProfile(groupableFields(manifest.value, customFieldFilters), carriedHere).map((field) => ({ value: field.field, label: fieldLabel(field.field) })),
  );
  const dateFields = $derived(
    (manifest.value?.query_fields ?? []).filter((field) => field.kind === 'timestamp' && field.field !== 'archived_at').map((field) => ({ value: field.field, label: fieldLabel(field.field) })),
  );
  const queryKeys = $derived<readonly QueryKey[]>(
    ((manifest.value as { query_keys?: readonly QueryKey[] } | undefined)?.query_keys ?? []).filter((key) => !['asset', 'page', 'goal'].includes(key.product ?? '')),
  );
  /** A lane's value as it reads: a person, a label or a column by name. */
  /** The due groups the server answers, by the list's words for them. */
  const DUE_WORDS = { OVERDUE: 'app.list.due_overdue', TODAY: 'app.list.due_today', THIS_WEEK: 'app.list.due_week', LATER: 'app.list.due_later', NONE: 'app.list.due_none' } as const;
  function laneName(field: string, value: string): string | undefined {
    if (field === 'assignee_id' || field === 'created_by') return accounts.nameOf(value);
    if (field === 'bucket_id') return buckets.of(id).find((each) => each.id === value)?.name;
    if (field === 'labels') return labelStore.of(id).find((each) => each.id === value)?.name;
    if (field === 'due_bucket' && value in DUE_WORDS) return t(DUE_WORDS[value as keyof typeof DUE_WORDS]);
    return undefined;
  }

  /** The count while typing (Q-4), and a key's values with their counts (Q-3): summaries for the reader alone (Q-5). */
  let lineCount = $state<number | undefined>(undefined);
  $effect(() => {
    const read = lineRead;
    const at = id;
    // Counted while the panel is open, and on a phone for the strip's count (scene qline 5).
    if (!(isFilterOpen || viewport.isCompact) || !read.ok || container?.type !== 'COLLECTION') return;
    const filter = bothOf(kept, read.query.filter);
    return untrack(() => engine.subscribe<{ data: readonly { count: number }[] }>(
      { path: '/items:aggregate', body: { scope: { container_id: at, include_descendants: false }, ...(filter ? { filter } : {}), aggregate: { function: 'COUNT' } } },
      (next) => {
        if (next.status === 'ready') lineCount = next.data.data[0]?.count ?? 0;
      },
    ));
  });
  // The count asks the collection's top entries (`include_descendants: false`); where the list draws
  // an outline of entries in entries (#s9), the words say so rather than read as the whole tree.
  const countsTop = $derived(outlineLevelsOf(container?.structure?.settings.ladder ?? []).size > 0);
  let typingKey = $state<string | undefined>(undefined);
  let valueCounts = $state<Record<string, readonly CountedValue[]>>({});
  $effect(() => {
    const key = queryKeys.find((each) => each.key === typingKey);
    const at = id;
    if (!key || !(isFilterOpen || viewport.isCompact)) return;
    const body = valuesRequest(key, '', { container_id: at });
    if (!body) return;
    return untrack(() => engine.subscribe<{ data: readonly { count: number; group: string | null }[] }>(
      { path: '/items:aggregate', body: { ...body, scope: { container_id: at, include_descendants: false } } },
      (next) => {
        if (next.status !== 'ready') return;
        const counted = next.data.data
          .filter((row) => row.group !== null && !key.values.includes(String(row.group)))
          .map((row) => ({ value: String(row.group), label: key.field && key.field in { assignee_id: 1, created_by: 1 } ? (accounts.nameOf(String(row.group)) ?? String(row.group)) : String(row.group), countLabel: t('app.viewcfg.value_count', { count: String(row.count) }) }));
        valueCounts = { ...valueCounts, [key.key]: counted };
      },
    ));
  });

  /** Where a view may be saved: privately always, a container where the reader shapes it. */
  const saveScopes = $derived(
    VIEW_SCOPES.filter((scope) => {
      if (scope === 'ACCOUNT') return true;
      const at = scope === 'TENANT' ? {} : scope === 'HUB' ? { hubId: container?.parent_id ?? undefined } : containerPath;
      const held = people.roleOf(at, actor.account?.id, roleOrder());
      return held !== undefined && holds(held ?? undefined, 'STRUCTURE').status === 'permitted';
    }).map((scope) => ({ value: scope, label: t(`app.views.scope_${scope}`) })),
  );
  let isSavingView = $state(false);
  let saveFailure = $state<string | undefined>(undefined);
  async function savingView(work: () => Promise<unknown>) {
    isSavingView = true;
    saveFailure = undefined;
    try {
      await work();
      announcer.say(t('app.views.saved_announced'));
      baseSetup = viewTaken = setup;
    } catch (error) {
      saveFailure = renderProblem(error as never, messages).message;
    } finally {
      isSavingView = false;
    }
  }
  function saveView(name: string, scope: string, sharing: 'PRIVATE' | 'SCOPE') {
    if (!container) return;
    const scopeId = scopeIdOf(scope as ViewScope, { collectionId: container.id, hubId: container.parent_id ?? undefined });
    void savingView(() => savedViews.create(
      {
        scope_type: scope as never,
        ...(scopeId ? { scope_id: scopeId } : {}),
        name,
        layout,
        query: queryDocumentOf(query, container.id),
        grouping: groupingOf(setup),
        visible_fields: [...setup.fields],
        ...(sharing === 'SCOPE' && scope !== 'ACCOUNT' ? { sharing } : {}),
      } as never,
      crypto.randomUUID(),
    ));
  }
  function overwriteView() {
    const view = currentView;
    if (!view || !container) return;
    void savingView(() => savedViews.update(view.id, { layout, query: queryDocumentOf(query, container.id), grouping: groupingOf(setup), visible_fields: [...setup.fields] } as never, view.version));
  }

  /**
   * The view bar's ＋ (scene #s10c 1, UC-WRK-50 check 2): a layout chosen is written as a saved view
   * of the collection, named by the layout's word where no view of the bar carries it yet, and
   * opened. A board of a collection without columns is grouped by open and done.
   */
  async function addView(layout: string, sharing: 'PRIVATE' | 'SCOPE') {
    if (container?.type !== 'COLLECTION') return;
    const at = container.id;
    const word = t(layout === 'LIST_EXPANDED' ? 'app.views.add_tree' : `app.view.${layout}`);
    const taken = [...heldViews.map((view) => view.name), ...offeredLayouts.map((each) => t(isListLayout(each) ? 'app.view.LIST_COLLAPSED' : `app.view.${each}`))];
    const name = freeName(word, taken, (number) => t('app.views.add_numbered', { name: word, number: String(number) }));
    failure = undefined;
    try {
      const created = await savedViews.create(newViewOf({ collectionId: at, layout, name, sharing, hasColumns: buckets.of(at).length > 0 }) as never, crypto.randomUUID());
      announcer.say(t('app.views.added_announced', { name }));
      onnavigate(`/collections/${at}?view=${encodeURIComponent(created.id)}`);
    } catch (error) {
      failure = renderProblem(error as TransportError, messages);
    }
  }

  /** The filter's words: how many conditions hold, or the plain verb. */
  const filterLabel = $derived(viewChanged > 0 ? t('app.viewcfg.button_changed', { count: String(viewChanged) }) : t('app.viewcfg.button'));
  /** Whether the toolbar offers the selection mode, where a screen's verbs are (ADR-0063 decision 8). */
  const maySelect = $derived(container?.type === 'COLLECTION' && mayChangeSome && !isPortfolioList);
  /** Whether the head offers the ⚙ to the place's settings: to whom the shape belongs (UC-WRK-23 checks 1, 9). */
  const showsSettings = $derived(mayShape && Boolean(container?.structure));
  /**
   * What the toolbar and the ⚙ offer, as the palette lists them: the palette lists what the
   * screen offers (UC-WRK-27 check 2), wherever on the screen it stands.
   */
  const toolActs = $derived<readonly Act[]>([
    ...(container?.type === 'COLLECTION' && !isPortfolioList ? [{ id: 'page:filter', label: filterLabel, icon: 'sliders-horizontal' as const, run: () => (isFilterOpen = !isFilterOpen) }] : []),
    ...(maySelect ? [{ id: 'page:menu-select', label: t('app.bulk.select_mode'), icon: 'square-check' as const, run: () => selection.start() }] : []),
    ...(showsSettings && !readOnlyReason ? [{ id: 'page:menu-structure', label: t('app.settings.open', { name: container?.name ?? '' }), icon: 'settings' as const, run: () => openStructure() }] : []),
  ]);
  /** A phone's ⋯ leads with selecting, which the list's line holds from `medium` up (scene board 4). */
  const placeItems = $derived<MenuItem[]>(
    viewport.isCompact && maySelect
      ? [{ id: 'select', label: t('app.bulk.select_mode'), icon: 'square-check' }, ...pageMenu.map((item, index) => (index === 0 ? { ...item, hasSeparatorBefore: true } : item))]
      : pageMenu,
  );
  const headMenu = $derived({
    label: t('app.workspace.actions', { name: container?.name ?? '' }),
    items: pageMenu,
    onselect: choseFromMenu,
    opener: 'container-menu',
  });
  /** The other layouts this collection is shown in, as the palette's *Show as …*. */
  const layoutActs = $derived<readonly Act[]>(
    offeredLayouts
      .filter((each) => each !== layout && !(each.startsWith('LIST_') && layout.startsWith('LIST_')))
      .map((each) => ({
        id: `page:layout-${each}`,
        label: t('app.palette.show_as', { layout: each }),
        run: () => chooseLayout(each),
      })),
  );

  /** The *Views* menu's rows, as the palette lists them: the menu is the head's, so is the palette's. */
  const viewActs = $derived<readonly Act[]>(
    viewsMenu.map((item) => ({ id: `page:views-${item.id}`, label: item.label, icon: item.icon, run: () => choseView(item.id) })),
  );

  // What the palette may list here: the head's own lists, then the views, then the layouts.
  $effect(() => commands.offer('page', [...actionsOfHead('page', { primary: headPrimary, menu: headMenu }), ...toolActs, ...tabActs, ...viewActs, ...layoutActs]));

  // A wish the palette left for this collection - a layout, or the add form - taken once and acted
  // on only where this screen's own answers allow it. It wins over any layout this screen would
  // otherwise open with: it is what the reader just asked for.
  $effect(() => {
    if (!container || myRole === undefined || !commands.isWaitingFor(container.id)) return;
    const wish = commands.take(container.id);
    if (!wish) return;
    untrack(() => {
      if (wish.layout && offeredLayouts.includes(wish.layout)) chooseLayout(wish.layout);
      if (wish.act === 'template' && !readOnlyReason) isUsingTemplates = true;
      else if (wish.act === 'import' && mayShape && !readOnlyReason) startImport();
      else if (wish.act) {
        const item = pageMenu.find((each) => each.id === wish.act);
        if (item && !item.disabledReason) choseFromMenu(item.id);
      }
      if (wish.add && mayCreateIn(container, myRole, manifest.value)) {
        if (layout === 'KANBAN' || layout === 'TIMELINE') drawLayout(listLayout);
        isAddWished = true;
      }
    });
  });

  // The add form is the list's, and on arrival the list may not be drawn yet: the wish waits for
  // it rather than being spent on a list that is not there.
  let isAddWished = $state(false);
  $effect(() => {
    if (!isAddWished || !list) return;
    isAddWished = false;
    const drawn = list;
    untrack(() => drawn.addEntry());
  });
</script>

{#if live.hasLost(id)}
  <!-- The stream said this reader lost access while they were looking at it. `offline-sync.md` §6
       binds a client to drop what it holds for a container it lost, and leaving them on a page
       drawn from that dropped cache would be showing them what they may no longer read. -->
  <EmptyState kind="filtered" title={t('app.live.access_revoked')} />
{:else if !container && !containers.isSettled(id)}
  <div aria-busy="true"><Skeleton lines={3} /></div>
{:else if !container}
  <!-- Not an error state: the read succeeded and this address is simply not in the workspace. §4.4
       is about a *failure* rendered as an empty list; this is the other way round. -->
  <EmptyState kind="filtered" title={t('app.workspace.not_loaded')} />
{:else}
  <!-- What counts in the collection, or a hub's open entries from its collections, counted by the
       server on its read (UC-WRK-29). Absent offline and where it counts nothing. Beside it the milestone of a
       collection or hub, while the reader celebrates (checks 4 and 7). -->
  {@const hasMilestone = showsMilestone(container.milestone, celebration.isOn)}
  {#snippet collectionFigure()}
    {#if workflowsHere.length > 0}
      <p class="workflow-line" data-collection-workflows={workflowsHere.map((each) => each.key).join(' ')}>
        {t('app.workflows.runs_here')}
        {#each workflowsHere as each, index (each.key)}
          {#if index > 0}{' '}<span aria-hidden="true">·</span>{' '}{/if}
          <a href="/administration/workflows" data-collection-workflow={each.key} onclick={(event) => { event.preventDefault(); onnavigate('/administration/workflows'); }}>
            {each.name ?? t('workflows.default_name')}
          </a>
        {/each}
      </p>
    {/if}

    {#if container.type === 'COLLECTION' && hasAi}
      <!-- The ✦ where what counts is said (ux-inventory.md §E4): the question is about the figure. -->
      <IconButton
        icon="sparkles"
        size="sm"
        label={t('app.workspace.summarise')}
        disabledReason={isPending(summaryAsk) ? t('app.suggestions.pending') : undefined}
        data-opener="summarise"
        onclick={() => void askHowItStands()}
      />
    {/if}
    {#if container.figure}<CollectionFigure figure={container.figure} name={container.name} />{/if}
    {#if hasMilestone && container.milestone}<ContainerMilestone milestone={container.milestone} />{/if}
  {/snippet}
  {#snippet entryTools()}
    {#if isListLayout(layout) && !viewport.isBelowExpanded && !isPortfolioList}
      <DensitySwitch label={t('app.list.density')} comfortableLabel={t('app.list.density_comfortable')} compactLabel={t('app.list.density_compact')} list="collection" bind:density={listDensity} />
    {/if}
    {#if maySelect && !viewport.isCompact}
      <Button size="sm" tone="secondary" icon="square-check" data-opener="select" onclick={() => { isFilterOpen = false; selection.start(); }}>{t('app.bulk.select_mode')}</Button>
    {/if}
  {/snippet}
  {#snippet addViewMenu({ close }: { close: () => void })}
    <AddViewMenu mayShare={mayShape} isCompact={viewport.isCompact} onchoose={(layout, sharing) => { close(); void addView(layout, sharing); }} />
  {/snippet}
  {#snippet headNotices()}
    <!-- The two archive states say different things and offer different controls, which is the
         whole reason `archivalOf` distinguishes them. -->
    {#if container.type === 'HUB' && container.private}
      <p class="notice private"><Icon name="lock" size="sm" />{t('app.workspace.private_marker')}</p>
    {/if}
    {#if readOnlyReason}
      <!-- One notice for the whole page; the rows below say nothing about it. -->
      <ReadOnlyNotice text={readOnlyReason} textId={readOnlyNoticeId}>
        {#snippet action()}
          {#if archival === 'archived' && mayShape}
            <Button size="sm" tone="secondary" onclick={() => void toggleArchived()}>{t('app.workspace.unarchive')}</Button>
          {/if}
        {/snippet}
      </ReadOnlyNotice>
    {/if}
    {#if failure}
      <p class="failure" role="alert">{failure.message}</p>
    {/if}
  {/snippet}
  {#snippet people()}<PlacePeople placeId={container.id} />{/snippet}
    <!-- The collection's one head, the same on each of its views (CollectionHead): the list, the
         board, the timeline layout and the saved views are this screen; ＋ saves a view; the
         filter and the entries' tools at the bar's end. On a phone the filter is one button
         beside the chip, whose sheet holds the rest. -->
    {#snippet insideToggle()}
      {#if isListLayout(layout) && listsBoth}
        <!-- A toggle of the list's own, not a view: pressed, every level is shown open. -->
        <span data-tour="levels-inside"><Button
          size="sm"
          tone="subtle"
          icon="chevrons-up-down"
          aria-pressed={layout === 'LIST_EXPANDED'}
          onclick={() => chooseLayout(layout === 'LIST_EXPANDED' ? 'LIST_COLLAPSED' : 'LIST_EXPANDED')}
        >{t('app.view.show_inside')}</Button></span>
      {/if}
    {/snippet}
    {#snippet barTools()}
      {@render insideToggle()}
      {#if layout === 'KANBAN' && columnsCarry}
        <!-- A board of another level groups by state, not by the collection's columns; it names its
             grouping, which the view panel changes (#s6e). -->
        <Button size="sm" tone="subtle" icon="layout-grid" aria-expanded={isFilterOpen} onclick={() => (isFilterOpen = true)}>{t('app.board.group_named', { name: fieldLabel(boardColumns.field) })}</Button>
      {/if}
      {#if isDesk && modulesOn.includes('SERVICE_DESK')}<Button size="sm" tone="subtle" icon="external-link" onclick={() => onnavigate(`/portal/${container.id}`)}>{t('app.nav.open_portal')}</Button>{/if}
    {/snippet}
    {#snippet filterTool()}
      {#if !isPortfolioList}<Button size="sm" tone="secondary" icon="sliders-horizontal" data-opener="view" aria-expanded={isFilterOpen} onclick={() => (isFilterOpen = !isFilterOpen)}>{filterLabel}</Button>{/if}
    {/snippet}
    {#snippet compactTools()}
      {@render insideToggle()}
      <!-- A phone (scene board 4): *Filter* on the chip's line opens the strip's sheet, and *View*
           is reached from there; selecting is in ⋯. -->
      {#if container.type === 'COLLECTION' && !isPortfolioList}
        <Button size="sm" tone="secondary" icon="funnel" data-opener="filter" aria-expanded={isPhoneFilterOpen} onclick={() => (isPhoneFilterOpen = true)}>{t('app.viewcfg.phone_filter', { count: String(queryPieces.length) })}</Button>
      {/if}
    {/snippet}
    {#snippet phoneViewRow()}
      <button type="button" class="phone-view" data-opener="view" aria-expanded={isFilterOpen} onclick={() => { isPhoneFilterOpen = false; isFilterOpen = true; }}>
        <Icon name="sliders-horizontal" size="sm" />
        <span class="phone-view-name">{filterLabel}</span>
        <span class="phone-view-hint">{t('app.viewcfg.phone_view_hint')}</span>
        <Icon name="chevron-right" size="sm" />
      </button>
    {/snippet}
  <!-- From `expanded` the panel *Ansicht* stands beside the page, which narrows (scene viewcfg). -->
  <div class="beside-pane" data-fills={boardFills ? '' : undefined}>
  <WorkPage>
    {#snippet top()}
    {#if container.type === 'COLLECTION'}
    <CollectionHead
      collectionId={container.id}
      current={barCurrent}
      listName={portfolioLevel && !portfolioViewHeld ? t('app.level.portfolio_view', { levels: looks.get(portfolioLevel)?.plural ?? '' }) : undefined}
      changed={viewChanged > 0 ? t('app.viewcfg.tab_changed', { count: String(viewChanged) }) : undefined}
      onnavigate={(path) => onnavigate(keepingOpen(path))}
      figure={container.figure || hasAi || hasMilestone ? collectionFigure : undefined}
      primary={newMenu}
      place={{ items: placeItems, onselect: choseFromMenu }}
      add={{ label: t('app.views.add'), menu: addViewMenu }}
      tools={barTools}
      {compactTools}
      notices={headNotices}
    />
    {:else}
    <!-- The head (ADR-0061 decision 4): where this is, what it is called, the one thing one does
         here most, and the rest behind a menu in three groups. The hub's primary is what a hub is
         for - a collection - with import beside it. The title is read rather than drawn where the
         bar shows it. -->
    <PageHeader
      title={container.name}
      subtitle={container.description ?? undefined}
      isTitleInBar={viewport.isCompact}
      isMenuInBar={viewport.isCompact}
      onmenu={(offered) => page.offer(offered)}
      breadcrumb={{
        trail,
        mark: placeMark,
        label: t('app.workspace.trail'),
        expandLabel: t('app.workspace.expand_trail'),
        onnavigate: (crumbId) => {
          const crumb = containers.find(crumbId);
          if (crumb) onnavigate(crumb.type === 'HUB' ? `/hubs/${crumbId}` : `/collections/${crumbId}`);
        },
      }}
      menu={headMenu}
      primary={newMenu}
      figure={container.figure || hasMilestone ? collectionFigure : undefined}
      notices={headNotices}
      aside={people}
    >
      {#snippet mark()}
        <!-- The hub's own tile before its name (scene hub). -->
        <span data-hub-mark><ContainerMark look={container} size="md" hasDefaultTile /></span>
      {/snippet}
      {#snippet titleEnd()}
        <!-- ☆ right after the title (UC-WRK-37, the mockup's head): the same star as the sidebar's. -->
        <StarToggle kind="HUB" id={container.id} name={container.name} />
      {/snippet}
    </PageHeader>
    {/if}
    {/snippet}

    {#if container.type === 'HUB' && container.private}
      <!-- Who opened this hub through the emergency access, and the opener's own hour (ADR-0073 §4). -->
      <EmergencyNotice hubId={container.id} />
    {/if}

    <!-- The collection's status, summarised where the manifest says AI is configured here,
         and absent - not gated - where it is not (design-system.md §4, CapabilityGate). -->
    {#if container.type === 'COLLECTION' && hasAi}
      <CollectionSummary containerId={container.id} part="summary" keepAs={summaryKeepType} />
    {/if}

    {#if container.type === 'HUB'}
      <!-- One line per product on here (user-experience.md §7.9), above the collections it is about. -->
      <HubProductLines hubId={container.id} {modulesOn} optionsOn={placeOptions} collectionIds={collections.map((each) => each.id)} />
      {#if collections.length === 0}
        <!-- §4.1: say what this place is for, and offer the one action. An archived hub keeps it in
             its place with the page's reason as a bubble, as the head's own actions do
             (design-system.md §4, case 2), so the page does not change shape with the archive. -->
        <EmptyState kind="unused" title={t('app.workspace.no_collections')} icon="collection">
          {#snippet action()}
            {#if mayShape}
              <Button
                icon="plus"
                disabledReason={readOnlyReason}
                onclick={() => (isCreatingCollection = true)}
              >
                {t('app.workspace.create_collection')}
              </Button>
            {/if}
          {/snippet}
          {#snippet secondary()}
            <!-- Or the work brought in from where it is kept (user-experience.md §7.11). -->
            {#if mayShape}
              <Button tone="secondary" size="sm" icon="cloud-upload" disabledReason={readOnlyReason} onclick={startImport}>
                {t('app.import.from_elsewhere')}
              </Button>
            {/if}
          {/snippet}
        </EmptyState>
      {:else}
        <!-- The collections as cards with what counts in each (ux-inventory.md §E4), the way to a
             new one the last card, where they are. -->
        <!-- No card to create one: *New ▾* in the head and ＋ on *Collections* make it (the mockup). -->
        <CollectionCards {collections} planning={modulesOn.includes('PLANNING') && placeOptions.includes('planning.sprints')} />
      {/if}
      <!-- What changed last in the hub's collections (user-experience.md §7.9). -->
      <HubActivity hubId={container.id} {modulesOn} />
    {:else}
      <!-- What the reader has asked of the entries. Everything offered comes from the manifest:
           `query_fields` decides what can be asked, and nothing here is a list written down. The
           panel stays mounted while it is hidden, because the conditions are its state; inline from
           `expanded`, a drawer from the bottom below it. -->
      <!-- The line over the list (scene viewcfg): what is seen as chips, each removable, and the
           one panel *Ansicht* beside them, with what changed against the tab's view. -->
      <div class="list-tools" role="group" aria-label={t('app.list.tools')} data-bare={viewport.isCompact && queryPieces.length === 0 ? '' : undefined}>
        {#if viewport.isCompact}
          <!-- A phone: the strip with "+n" and the filter sheet (scene qline 5). -->
          <QueryStrip {line} keys={queryKeys} total={lineCount} isTopCount={countsTop} values={(key) => valueCounts[key] ?? []} ontyping={(key) => (typingKey = key)} onchange={(next) => { line = next; if (next.trim() === '') kept = undefined; }} bind:isSheetOpen={isPhoneFilterOpen} sheetEnd={phoneViewRow} nameOf={(key, value) => (key === 'level' ? names.nameOf?.(key, value) : undefined)} />
        {:else}
          <QueryChips {line} {names} onchange={(next) => (line = next)} />
        {/if}
        {#if !viewport.isCompact}<span class="tools-end">{@render filterTool()}{@render entryTools()}</span>{/if}
      </div>

      <!-- Above the entries, because it is about the ones below it. It draws itself only when
           something is picked, so a reader who never selects anything never sees it. -->
      <BulkBar
        collectionId={container.id}
        path={containerPath}
        onresults={(operations: readonly BulkOperation[], results: readonly BulkResult[]) =>
          (lastResults = byItem(operations, results))}
      />

      <!-- The list, and from `large` the pane beside it (ADR-0061 decision 4): the entry the
           address names, in the same form it takes on a phone. The pane is a place, not a
           feature - `/items/:id` is still the entry's address and this only draws it here. -->
      <!-- design-system-lint-ignore: the panel's width is the person's drag, kept by the device. -->
      <div class="split" data-pane={openItemId ? '' : undefined} style:--panel-width={device.panelWidth ? `${device.panelWidth}px` : undefined}>
        <div class="entries">
          {#if layout === 'CALENDAR'}
            <CalendarView collectionId={container.id} {query} dateField={dateField} onopen={(itemId) => (opensBeside ? openBeside(itemId) : onnavigate(`/items/${itemId}`))} />
          {:else if layout === 'KANBAN'}
            <!-- While a new board level's entries are placed, the board says so; the ones not yet
                 placed stand in the column-less column (UC-WRK-47 check 13). -->
            {#if container.structure?.settings.board_placing}
              <BoardPlacing ladder={container.structure.settings.ladder ?? []} hubId={container.parent_id ?? undefined} />
            {/if}
            <Board
              collectionId={container.id}
              isReadOnly={isReadOnly}
              {readOnlyReason}
              {query}
              {lastResults}
              onopen={opensBeside ? openBeside : undefined}
              currentId={openItemId}
              {onnavigate}
              mayShare={holds(myRole ?? undefined, 'MANAGE_MEMBERS').status === 'permitted'}
              changeRefusal={changeRefusalOf}
              mayCreate={mayCreateHere}
              {mayShape}
              level={stateMode}
              isWorkflowPaused={isWorkflowPaused}
              workflow={levelShape}
              placeWorkflow={boardShape}
              {levelOfType}
              showsKey={arrangement?.fields.includes('key') ?? false}
              lanesBy={isLaneByLevel && !laneLevel ? undefined : lanesBy || undefined}
              fills={boardFills}
              laneName={(value) => laneName(lanesBy, value)}
              parentLanes={laneLevel ? { parentLook: looks.get(laneLevel), shownLook: shownKey ? looks.get(shownKey) : undefined, ...(lanesBy === 'parent' ? {} : { betweenLook: looks.get(aboveShown[0] ?? '') }), lookOf: (key) => looks.get(key) } : undefined}
              {showsLimits}
              {columnsCarry}
              columnName={(value) => laneName(boardColumns.field, value)}
              cardLook={(container.structure?.settings.ladder ?? []).length > 0 ? lookOfLevel : undefined}
            />
          {:else if portfolioLevel}
            <InitiativeList collectionId={container.id} look={looks.get(portfolioLevel)} lookOf={(key) => looks.get(key ?? '')} {onnavigate} isExpanded={layout === 'LIST_EXPANDED'} />
          {:else}
            <!-- Read-only follows the container: an archived collection's entries are read-only with
                 it (I-C3), and the notice above says so once; the rows say nothing of their own.
                 From `large` a row opens beside the list and stays current. -->
            <div class="density" data-density={viewport.isBelowExpanded ? undefined : listDensity}>
            <EntryList
              bind:this={list}
              collectionId={container.id}
              isReadOnly={isReadOnly}
              {readOnlyReason}
              {readOnlyNoticeId}
              {query}
              onshowall={() => { line = ''; kept = undefined; }}
              ontemplate={!readOnlyReason && templates.of(container.id).length > 0 ? () => (isUsingTemplates = true) : undefined}
              starts={templates.of(container.id).slice(0, 3).map((each) => ({ label: each.name, description: each.description ?? undefined, onclick: () => (isUsingTemplates = true) }))}
              onimport={mayShape && !readOnlyReason ? startImport : undefined}
              isExpanded={layout === 'LIST_EXPANDED'}
              {lastResults}
              onopen={opensBeside ? openBeside : undefined}
              currentId={openItemId}
              {onnavigate}
              mayShare={holds(myRole ?? undefined, 'MANAGE_MEMBERS').status === 'permitted'}
              changeRefusal={changeRefusalOf}
              mayCreate={mayCreateHere}
              isSelectable
              structure={container.structure ?? undefined}
              {mayShape}
              containerVersion={container.version}
              {arrangement}
              sortField={sortField === '' ? undefined : sortField}
              {sortDir}
              onsort={sortByColumn}
              sortable={sortFields}
              {stateMode}
              {isWorkflowPaused}
              workflow={boardShape}
              {levelOfType}
              withSla={isDesk && modulesOn.includes('SERVICE_DESK')}
              {customNames}
              groupLook={arrangement && isParentGrouping(arrangement.grouping) ? looks.get(groupingLevel(arrangement.grouping, aboveShown) ?? '') : undefined}
              shownLook={shownKey ? looks.get(shownKey) : undefined}
              shownLevel={shownKey}
              lookOf={(key) => looks.get(key)}
              parentLook={arrangement?.grouping.startsWith('ancestor.') ? looks.get(aboveShown[0] ?? '') : undefined}
              parentLevel={arrangement?.grouping.startsWith('ancestor.') ? aboveShown[0] : undefined}
              isNumbered={!shownKey && (container.structure?.settings.ladder ?? []).some((rung) => (rung.nests ?? 0) > 0)}
            />
            </div>
          {/if}
        </div>
        {#if openItemId}
          {#key openItemId}
            <DetailPane
              title={openItem?.title ?? ''}
              kind={openItem ? offer.level(openItem.type).label : undefined}
              trail={trail.map((step) => step.label)}
              dismissLabel={t('app.pane.close')}
              view={{ label: t('app.pane.view'), panelLabel: t('app.pane.view_panel'), pageLabel: t('app.pane.view_page'), onpage: openWhole }}
              onClose={closePane}
              resize={{
                label: t('app.pane.width'),
                value: device.panelWidth ?? panelBounds.reset,
                min: panelBounds.min,
                max: panelBounds.max,
                reset: panelBounds.reset,
                onresize: (width) => device.setPanelWidth(width),
              }}
            >
              <ItemView id={openItemId} {onnavigate} isInPane />
            </DetailPane>
          {/key}
        {/if}
      </div>
    {/if}
  </WorkPage>
  {#if container.type !== 'HUB'}
    <ViewPanel
      bind:isOpen={isFilterOpen}
      bind:setup={() => setup, applySetup}
      base={baseShown ?? setup}
      baseName={baseName}
      changed={viewChanged}
      layouts={panelLayouts}
      {levelChoices}
      groupings={listOffer ? offeredGroupings(listOffer).map((each) => ({ value: each, label: groupingLabel(each), ...(isParentGrouping(each) ? { icon: looks.get(groupingLevel(each, aboveShown) ?? '')?.icon } : {}), ...(each.startsWith('ancestor.') ? { hint: t('app.view.level_above') } : {}) })) : []}
      sortFields={sortFields.map((field) => ({ value: field, label: fieldLabel(field) }))}
      fields={listOffer ? offeredFields(listOffer).map((each) => ({ value: each, label: columnLabel(each), isNew: each === 'requester' || each === 'priority' || each === 'sla' || each.startsWith('cf.') })) : []}
      boardFields={boardFields}
      columnsCarried={columnsCarry ? boardColumns.field : undefined}
      laneParents={aboveShown.map((key, at) => (at === 0 ? { value: 'parent', label: groupingLabel('parent') } : { value: `ancestor.${key}`, label: groupingLabel(`ancestor.${key}`) }))}
      dateFields={dateFields}
      keys={queryKeys}
      total={lineCount}
      isTopCount={countsTop}
      values={(key) => valueCounts[key] ?? []}
      ontyping={(key) => (typingKey = key)}
      words={lineRead.ok ? lineRead.words : []}
      unknown={lineRead.ok ? lineRead.unknown : []}
      scopes={saveScopes}
      mayShare={holds(structureRole ?? undefined, 'STRUCTURE').status === 'permitted'}
      overwritable={currentView && mayOverwrite ? currentView.name : undefined}
      isSaving={isSavingView}
      failure={saveFailure}
      onsave={saveView}
      onoverwrite={overwriteView}
      onexport={() => { isFilterOpen = false; isExportingFiltered = true; }}
      onfeeds={() => { isFilterOpen = false; subscribing = undefined; isManagingFeeds = true; }}
      onmanage={heldViews.length > 0 ? () => { isFilterOpen = false; viewsIntent = 'manage'; isManagingViews = true; } : undefined}
      columns={columnsOffer}
      oncolumns={() => { isFilterOpen = false; columnsAsked = columnsOffer; }}
    />
  {/if}
  </div>
{/if}

{#if container?.type === 'HUB'}
  <CreateCollectionDialog
    bind:isOpen={isCreatingCollection}
    parentId={container.id}
    oncreated={(collectionId, landing) => onnavigate(landing ?? `/collections/${collectionId}`)}
  />
{/if}

{#if container && mayShape}
  <PositionDialog
    bind:isOpen={isPositioning}
    id={container.id}
    name={container.name}
    siblings={siblings.map((each) => ({ id: each.id, name: each.name }))}
    onmove={(placeId, offset) => void moveSibling(placeId, offset)}
  />
{/if}



{#if container?.type === 'COLLECTION'}
  <ViewsPanel
    bind:isOpen={isManagingViews}
    intent={viewsIntent}
    collectionId={container.id}
    hubId={container.parent_id ?? undefined}
    mayShapeAt={(scope) => {
      const at = scope === 'TENANT' ? {} : scope === 'HUB' ? { hubId: container.parent_id ?? undefined } : containerPath;
      const held = people.roleOf(at, actor.account?.id, roleOrder());
      return held === undefined ? undefined : holds(held ?? undefined, 'STRUCTURE').status === 'permitted';
    }}
    {query}
    {layout}
    fields={arrangement?.fields}
    role={structureRole}
    onapply={applyView}
    onexport={(view) => {
      isManagingViews = false;
      exporting = view;
    }}
    onsubscribe={(view) => {
      isManagingViews = false;
      subscribing = view;
      isManagingFeeds = true;
    }}
  />
  <ExportDialog view={exporting} onclose={() => (exporting = undefined)} />
  <ExportDialog
    filtered={isExportingFiltered ? { collectionId: container.id, name: container.name, query, isTree: readsTree } : undefined}
    onclose={() => (isExportingFiltered = false)}
  />
  <FeedsDialog bind:isOpen={isManagingFeeds} view={subscribing} collectionId={container.id} />
  <TemplatesDialog
    bind:isOpen={isUsingTemplates}
    collectionId={container.id}
    path={containerPath}
    role={structureRole}
    onopened={(itemId) => {
      isUsingTemplates = false;
      onnavigate(`/items/${itemId}`);
    }}
  />
{/if}

{#if container}
  <!-- The path is the container's own: a collection composes the workspace, its hub and itself,
       and a hub composes the workspace and itself. -->
{/if}

{#if columnsAsked && container}
  <ColumnsDialog collectionId={container.id} asked={columnsAsked} onclose={() => (columnsAsked = undefined)} ondone={columnsChanged} />
{/if}
{#if levelAsked && container}
  <BoardLevelDialog collectionId={container.id} asked={levelAsked} onclose={() => (levelAsked = undefined)} ondone={levelSwitched} />
{/if}

{#if isTrashing && container}
  <!-- Reversible, and confirmed anyway: a hub is two hundred entries, and "one deletion" is worth
       saying before it happens rather than afterwards. The primary action is the caller's to name
       and to place last — and it is named for what it does, not "OK". -->
  <Dialog
    size="s"
    bind:isOpen={isTrashing}
    title={t('app.workspace.trash_confirm_title', { name: container.name })}
    dismissLabel={t('app.workspace.cancel')}
    primary={{ label: t('app.workspace.confirm'), onclick: moveToTrash, tone: 'danger', isBusy: isTrashingNow, busyLabel: t('app.workspace.saving') }}
  >
    <p class="notice">
      {container.type === 'HUB'
        ? t('app.workspace.trash_confirm_hub')
        : t('app.workspace.trash_confirm_collection')}
    </p>
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (isTrashing = false)}>
        {t('app.workspace.cancel')}
      </Button>
    {/snippet}
  </Dialog>
{/if}

{#if isChangingPrivacy && container}
  <!-- Making a hub private takes it away from people who read it today, so the confirmation names
       them; sharing it again takes nothing from anybody and says who gets it back. -->
  <Dialog
    size="s"
    bind:isOpen={isChangingPrivacy}
    title={container.private
      ? t('app.workspace.shared_confirm_title', { name: container.name })
      : t('app.workspace.private_confirm_title', { name: container.name })}
    dismissLabel={t('app.workspace.cancel')}
    primary={{ label: container.private ? t('app.workspace.make_shared') : t('app.workspace.make_private'), onclick: changePrivacy, isBusy: isChangingPrivacyNow, busyLabel: container.private ? t('app.workspace.sharing') : t('app.workspace.making_private') }}
  >
    {#if container.private}
      <p class="notice">{t('app.workspace.shared_confirm_body')}</p>
    {:else}
      <p class="notice">{t('app.workspace.private_confirm_body')}</p>
      <p class="notice">
        {losers.length > 0
          ? t('app.workspace.private_confirm_who', {
              names: losers.map((each) => accounts.nameOf(each) ?? t('app.people.unnamed')).join(', '),
            })
          : t('app.workspace.private_confirm_anyone')}
      </p>
    {/if}
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (isChangingPrivacy = false)}>
        {t('app.workspace.cancel')}
      </Button>
    {/snippet}
  </Dialog>
{/if}

{#if isMovingHub && container}
  <CollectionMoveDialog container={container} bind:isOpen={isMovingHub} {onnavigate} />
{/if}

<style>
  .beside-pane { display: flex; align-items: flex-start; }

  .beside-pane > :global(:first-child) { flex: 1; min-width: 0; }

  .density { display: contents; }
  .split { display: flex; align-items: flex-start; gap: var(--sp-300); min-width: 0; }

  .entries { flex: 1; min-width: 0; }

  /* A filled page (`page.fill`) draws its own edges: the frame's padding and measure, here, and
     a column down to the board, which takes what is left and scrolls on its own. The measure is
     the content's, the padding outside it, so the page stands as wide as in every other view. */
  .beside-pane[data-fills] {
    box-sizing: border-box;
    block-size: 100%;
    max-inline-size: calc(var(--layout-content-max) + var(--sp-300) + var(--sp-300));
    margin-inline: auto;
    padding: var(--sp-300);
    align-items: stretch;
  }
  .beside-pane[data-fills] > :global(.page) { min-block-size: 0; }
  .beside-pane[data-fills] .split { flex: 1; min-block-size: 0; align-items: stretch; }
  .beside-pane[data-fills] .entries { display: flex; flex-direction: column; min-block-size: 0; }



  .list-tools { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); }
  /* A phone with nothing asked: no line of its own, only the sheet it keeps. */
  .list-tools[data-bare], .list-tools[data-bare] :global(.query-strip), .list-tools[data-bare] :global(.query) { display: contents; }
  .phone-view {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--sp-050) var(--sp-100);
    inline-size: 100%;
    min-block-size: var(--layout-target);
    margin-block-end: var(--sp-200);
    padding: var(--sp-100) 0;
    border: 0;
    border-block: var(--bw-hairline) solid var(--border-subtle);
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .phone-view:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  .phone-view-name { font-weight: var(--fw-medium); }
  .phone-view-hint { flex: 1; color: var(--text-secondary); font-size: var(--fs-075); }
  .tools-end { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); margin-inline-start: auto; }

  .notice { margin: 0; color: var(--text-warning); font-size: var(--fs-075); max-width: 64ch; }
  /* Private is a fact about the hub, not a warning: said quietly, with the lock the tree shows. */
  .notice.private { display: flex; align-items: center; gap: var(--sp-050); color: var(--text-secondary); }

  .failure { margin: 0; color: var(--text-danger); font-size: var(--fs-075); max-width: 64ch; }


  .workflow-line { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  /* A line of names, not a sentence: the link style's, underlined on hover only. */
  .workflow-line a { text-decoration: none; }
  .workflow-line a:hover { text-decoration: underline; }
</style>
