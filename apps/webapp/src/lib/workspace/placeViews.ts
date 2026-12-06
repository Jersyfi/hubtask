// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * One view bar per object (the navigation concept §3): a hub tool's own tabs and a collection's
 * views, each only where its module is on at the hub (UC-INS-21). A hub itself has no bar - its
 * tools are rows of the sidebar's hub level (`navigation.ts`), never tabs - and there is never a
 * second strip: what was a tab's second strip is a view of the same bar.
 */

import type { IconName } from '@hubtask/design-system/components';

import { HUB_TOOLS, hubTools, toolPath } from '../navigation.ts';
import { isUnlocked, isViewUnlocked, type GatedView } from '../product/optionGates.ts';

export interface PlaceView {
  readonly id: string;
  readonly code: string;
  readonly icon?: IconName;
  readonly href: string;
}

/** What a hub tool's tabs depend on beyond the hub: whether the reader manages costs (*Budget*). */
export interface ToolInput {
  readonly mayCost?: boolean;
  /** Whether a collection of the hub runs sprints: *Plan*'s *Sprints* only then (§2.4, §6.3). */
  readonly runsSprints?: boolean;
  /** The options in use at the hub (`options_on`): a tab an option brings only where it is (`optionGates.ts`). */
  readonly optionsOn?: readonly string[];
}

/**
 * A hub tool's own tabs (§2.4): *Plan* the schedule, its table, its dependencies, the releases and
 * the sprints; *Inventory* its
 * tabs are its own (`inventoryPlace`: Stock, Map, Health, Alerts, Upkeep); *Time* the actuals,
 * the workload and, for whoever manages costs, the budget; *Goals* and *Insight* none of their own.
 */
export function toolViews(hubId: string, tool: string, input: ToolInput = {}): readonly PlaceView[] {
  return toolTabs(hubId, tool, input).filter((view) => isUnlocked(`tool:${tool}/${view.id}`, input.optionsOn));
}

function toolTabs(hubId: string, tool: string, input: ToolInput): readonly PlaceView[] {
  const base = `/hubs/${hubId}`;
  switch (tool) {
    case 'plan':
      return [
        { id: 'schedule', code: 'app.nav.view_schedule', icon: 'calendar', href: `${base}/plan` },
        { id: 'table', code: 'app.planning.view_table', icon: 'columns-3', href: `${base}/plan/table` },
        { id: 'dependencies', code: 'app.timeline.dependencies', icon: 'link', href: `${base}/plan/dependencies` },
        { id: 'releases', code: 'app.releases.title', href: `${base}/plan/releases` },
        ...(input.runsSprints ? [{ id: 'sprints', code: 'app.sprints.title', icon: 'repeat' as const, href: `${base}/plan/sprints` }] : []),
      ];
    case 'time':
      return [
        { id: 'actuals', code: 'app.nav.view_actuals', icon: 'clock', href: `${base}/time` },
        { id: 'workload', code: 'app.workload.title', icon: 'users', href: `${base}/time/workload` },
        ...(input.mayCost ? [{ id: 'budget', code: 'app.nav.view_budget', icon: 'gauge' as const, href: `${base}/time/budget` }] : []),
      ];
    case 'goals':
      return [{ id: 'goals', code: 'app.goals.tab_goals', icon: 'flag', href: `${base}/goals` }];
    default:
      return [];
  }
}

export interface CollectionInput {
  readonly id: string;
  /** The modules on at the collection: the workspace's, narrowed by its hub. */
  readonly modulesOn: readonly string[];
  /** The options in use at the collection (`options_on`): a view an option brings only where it is (`optionGates.ts`). */
  readonly optionsOn?: readonly string[];
  /** The layouts the collection offers (`layoutsOffered`); the list is one view whichever value. */
  readonly layouts?: readonly string[];
  /** Whether it acts as a desk (UC-SVC-05): its views are the list, the board and the saved ones. */
  readonly isDesk?: boolean;
  /** Whether it runs sprints (its sprints' read says so): the board and the sprint lead. */
  readonly runsSprints?: boolean;
  /** The running sprint's name, which its view carries; *Sprint* while none runs. */
  readonly sprintName?: string;
  /** The keys of the collection's ladder: a saved view that can show none of their entries is left out. Unknown, none is. */
  readonly levels?: readonly string[];
  /** The collection's saved views, in their order, each with the layout it is drawn in. */
  readonly saved?: readonly ({ readonly id: string; readonly name: string; readonly layout?: string } & GatedView)[];
}

/** A collection's view as the bar names it: a code to translate, or a saved view's own name. */
export interface CollectionView extends Omit<PlaceView, 'code'> {
  readonly code?: string;
  readonly name?: string;
}

/**
 * A collection's one view bar (§2.4 part 3, §3): the list and the board, the timeline - the former
 * *Plan* where the plan is on, else the timeline layout -, the running sprint by its name and the
 * backlog where it runs sprints, the
 * time where time is on, then its saved views. A collection that runs sprints opens with the board
 * and the sprint; a desk keeps to the list, the board and its saved views.
 */
export function collectionViews(input: CollectionInput): readonly CollectionView[] {
  return collectionTabs(input).filter((view) => isUnlocked(`collection:${view.id}`, input.optionsOn));
}

function collectionTabs(input: CollectionInput): readonly CollectionView[] {
  const on = (module: string) => input.modulesOn.includes(module);
  const base = `/collections/${input.id}`;
  const layouts = input.layouts ?? ['LIST_COLLAPSED', 'KANBAN', 'TIMELINE'];
  const has = (layout: string) => layouts.includes(layout);
  const list: CollectionView = { id: 'list', code: 'app.view.LIST_COLLAPSED', icon: 'list', href: `${base}?layout=list` };
  const board: CollectionView[] = has('KANBAN') ? [{ id: 'board', code: 'app.view.KANBAN', icon: 'columns-3', href: `${base}?layout=board` }] : [];
  // One address for the timeline (§6.3, E-16): the plan's schedule where the plan is on, else the
  // timeline presentation - no layout of the collection's own screen.
  const timeline: CollectionView[] = on('PLANNING') || has('TIMELINE')
    ? [{ id: 'timeline', code: 'app.view.TIMELINE', icon: 'gantt', href: `${base}/timeline` }]
    : [];
  const sprint: CollectionView[] = on('PLANNING') && input.runsSprints
    ? [
        { id: 'sprint', ...(input.sprintName ? { name: input.sprintName } : { code: 'app.nav.view_sprint' }), icon: 'repeat', href: `${base}/sprint` },
        { id: 'backlog', code: 'app.sprints.backlog_column', icon: 'square-check', href: `${base}/backlog` },
      ]
    : [];
  const time: CollectionView[] = on('TIME') ? [{ id: 'time', code: 'app.nav.view_time', icon: 'clock', href: `${base}/time` }] : [];
  const saved: CollectionView[] = (input.saved ?? []).filter((view) => isInBar(view, input.optionsOn, input.levels)).map((view) => ({ id: `view:${view.id}`, name: view.name, icon: iconOfLayout(view.layout), href: `${base}?view=${view.id}` }));
  if (input.isDesk && on('SERVICE_DESK')) return [list, ...board, ...saved];
  if (sprint.length > 0) return [...board, ...sprint, list, ...timeline, ...time, ...saved];
  return [list, ...board, ...timeline, ...time, ...saved];
}

/**
 * Whether a saved view stands in a collection's bar: its options are in use and it can show an
 * entry of the collection's levels. The views menu opens the same views; Manage keeps the others.
 */
export const isInBar = (view: GatedView, optionsOn: readonly string[] | undefined, levels: readonly string[] | undefined): boolean =>
  isViewUnlocked(view, optionsOn) && showsALevelOf(view, levels);

interface FilterNode {
  readonly field?: string;
  readonly op?: string;
  readonly value?: unknown;
  readonly nodes?: readonly FilterNode[];
}

/**
 * Whether a saved view can show an entry of one of the collection's levels: a hub's view of its
 * phases shows nothing in a collection whose ladder holds the log level alone. Only the filter's
 * level conditions are judged; any other condition may hold.
 */
function showsALevelOf(view: GatedView, levels: readonly string[] | undefined): boolean {
  const filter = view.query?.filter as FilterNode | undefined;
  if (!levels || levels.length === 0 || !filter) return true;
  return judged(filter, levels).shown.size > 0;
}

/**
 * The levels among `levels` whose entries a filter node may let through, and whether that is
 * exact: a condition on the level alone is, so its negation is too; any other lets every level through.
 */
function judged(node: FilterNode, levels: readonly string[]): { readonly shown: ReadonlySet<string>; readonly exact: boolean } {
  const all = new Set(levels);
  const op = node.op?.toUpperCase();
  if (node.nodes && (op === 'AND' || op === 'OR')) {
    const parts = node.nodes.map((each) => judged(each, levels));
    const shown = op === 'AND'
      ? levels.filter((level) => parts.every((part) => part.shown.has(level)))
      : levels.filter((level) => parts.some((part) => part.shown.has(level)));
    return { shown: new Set(shown), exact: parts.every((part) => part.exact) };
  }
  if (node.nodes && op === 'NOT') {
    const [inner] = node.nodes;
    const part = inner ? judged(inner, levels) : { shown: all, exact: false };
    return part.exact ? { shown: new Set(levels.filter((level) => !part.shown.has(level))), exact: true } : { shown: all, exact: false };
  }
  if (node.field !== 'level') return { shown: all, exact: false };
  const values = Array.isArray(node.value) ? node.value.map(String) : [String(node.value)];
  if (op === 'EQ' || op === 'IN') return { shown: new Set(levels.filter((level) => values.includes(level))), exact: true };
  if (op === 'NEQ' || op === 'NOT_IN') return { shown: new Set(levels.filter((level) => !values.includes(level))), exact: true };
  return { shown: all, exact: false };
}

/**
 * The saved views of a collection's bar: those scoped to the collection, to its hub or to the
 * workspace, and the reader's own views asked of this collection. `GET /views` answers the
 * reader's own views wherever they live beside what is shared along the path, so an own view of
 * another place is left out here, not shown in every bar.
 */
export function viewsOfPlace<T extends { readonly scope_type: string; readonly scope_id?: string | null; readonly query?: Readonly<Record<string, unknown>> }>(
  views: readonly T[],
  collectionId: string,
  hubId: string | null | undefined,
): readonly T[] {
  return views.filter((view) => view.scope_type === 'TENANT'
    || (view.scope_type === 'ACCOUNT' ? view.query?.scope_container_id === collectionId : view.scope_id === collectionId || (!!hubId && view.scope_id === hubId)));
}

/**
 * The layouts the view bar's ＋ adds on every collection, in the order scene #s10c draws them
 * (UC-WRK-50 check 2): the tree is the expanded list, named as the scene names it.
 */
export const ADDABLE_LAYOUTS: readonly { readonly layout: string; readonly code: string; readonly icon: IconName }[] = [
  { layout: 'LIST_COLLAPSED', code: 'app.view.LIST_COLLAPSED', icon: 'list' },
  { layout: 'KANBAN', code: 'app.view.KANBAN', icon: 'columns-3' },
  { layout: 'TIMELINE', code: 'app.view.TIMELINE', icon: 'gantt' },
  { layout: 'CALENDAR', code: 'app.view.CALENDAR', icon: 'calendar' },
  { layout: 'LIST_EXPANDED', code: 'app.views.add_tree', icon: 'tree' },
];

/** A saved view's mark in the bar: its layout's, else the star of a view of no known layout. */
export const iconOfLayout = (layout: string | undefined): IconName =>
  ADDABLE_LAYOUTS.find((each) => each.layout === layout)?.icon ?? 'star';

/** The name of a view added: the layout's word, else the first `numbered(n)` from 2 not taken. */
export function freeName(word: string, taken: readonly string[], numbered: (n: number) => string): string {
  if (!taken.includes(word)) return word;
  let n = 2;
  while (taken.includes(numbered(n))) n += 1;
  return numbered(n);
}

/**
 * The saved view the ＋ writes: the collection's whole content in the layout chosen, for the
 * reader (`PRIVATE`) or for everyone who reads the place (`SCOPE`). A board of a collection
 * without columns is grouped by open and done, so a plain list gets no columns.
 */
export function newViewOf(input: {
  readonly collectionId: string;
  readonly layout: string;
  readonly name: string;
  readonly sharing: 'PRIVATE' | 'SCOPE';
  readonly hasColumns: boolean;
}) {
  return {
    scope_type: 'COLLECTION' as const,
    scope_id: input.collectionId,
    name: input.name,
    layout: input.layout,
    sharing: input.sharing,
    query: { scope_container_id: input.collectionId, include_descendants: false },
    grouping: input.layout === 'KANBAN' ? { field: input.hasColumns ? 'bucket_id' : 'is_completed', limit_per_group: 50 } : {},
  };
}

/** Whether a view is a screen of its own, which the palette offers as *Go to*; a layout or a saved view is the collection's own screen. */
export const isOwnPage = (view: { readonly href: string }): boolean => !view.href.includes('?');

/** The view a collection's layout is in its bar: the list's two values are one view. */
export function viewOfLayout(layout: string): string {
  if (layout === 'KANBAN') return 'board';
  if (layout === 'TIMELINE') return 'timeline';
  return 'list';
}

/** The layout a view of the bar asks for (`?layout=`), or nothing for one that is not a layout. */
export function layoutOfView(view: string | undefined, listLayout: string): string | undefined {
  if (view === 'board') return 'KANBAN';
  if (view === 'timeline') return 'TIMELINE';
  if (view === 'list') return listLayout;
  return undefined;
}

/**
 * Where a hub's products are, for the palette's *Go to <hub> › <place>* (user-experience.md §5.3):
 * its tools - without *Queues*, whose desk the palette does not read -, its notes and boards, and its posts.
 * Notes are the base's, so every hub has *Contents* (UC-DOC-19 check 1).
 */
export function hubPlaces(hubId: string, modulesOn: readonly string[]): readonly PlaceView[] {
  return [
    ...hubTools({ modulesOn, hasDesk: false }).map((tool) => ({ id: tool.id, code: tool.code, icon: tool.icon, href: toolPath(hubId, tool.id) })),
    { id: 'contents', code: 'app.nav.all_contents', icon: 'file-text' as const, href: `/hubs/${hubId}/contents` },
    ...(modulesOn.includes('POSTS') ? [{ id: 'posts', code: 'app.posts.nav_section', icon: 'megaphone' as const, href: `/hubs/${hubId}/posts` }] : []),
  ];
}

/** Where a module is found in a hub once switched on, or nothing for one the hub does not show. */
export function hubPlaceOf(hubId: string, module: string): PlaceView | undefined {
  const tool = HUB_TOOLS.find((each) => each.module === module);
  if (tool) return { id: tool.id, code: tool.code, icon: tool.icon, href: toolPath(hubId, tool.id) };
  if (module === 'WHITEBOARD') return { id: 'contents', code: 'app.nav.all_contents', icon: 'frame', href: `/hubs/${hubId}/contents?kind=whiteboards` };
  if (module === 'POSTS') return hubPlaces(hubId, [module]).find((each) => each.id === 'posts');
  return module === 'KNOWLEDGE' ? hubPlaces(hubId, []).find((each) => each.id === 'contents') : undefined;
}
