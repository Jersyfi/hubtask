// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The entries of a collection, read **one level at a time** — the shape the containers turned out
 * to have, and the shape `/items:query` was built for.
 *
 * `ItemQuery`'s `include_descendants: false` is the level read in so many words: *"the entries
 * directly in the collection, or the direct children of the entry"*. So a collection's top level is
 * one query and each opened entry is another, and a collapsed entry costs nothing. Reading a whole
 * subtree at once would be the `LIST_EXPANDED` layout deciding what is fetched even when nobody has
 * expanded anything.
 *
 * It is `/items:query` rather than `GET /items` because the query is the one read that takes a
 * scope: an anchored question, checked once against that scope, rather than a filter a client
 * assembles. The engine knows that a `POST` can be a read.
 */

import { columnCards, columnRequest, continuedGroup, groupLeaf, reachOf, rowsOfGroups, type PageReach } from './paging.ts';
import type {
  Assignment,
  AutoAssignOutcome,
  BulkOperation,
  BulkResult,
  DropAnswer,
  DuplicateResult,
  FilterNode,
  ItemMembers,
  ItemQueryResult,
  MoveResult,
  ResourceState,
  WorkItem,
} from '@hubtask/sync-engine';

import { engine } from './engine.ts';
import { etagFor } from './etag.ts';
import { ENTRY_LISTS, TOUCHES_ANY_ENTRY, TOUCHES_ANY_STATUS, touchesOf } from './touches.ts';

const QUERY = '/items:query';



/**
 * What the reader has asked of a level beyond "show it": a filter, an order, a grouping.
 *
 * All three are the **manifest's** — built by `query.ts` from `query_fields` and never from a list
 * written here — and all three are optional, because the ordinary case is a collection shown the
 * way it was arranged. An absent one is left out of the document rather than sent as a null.
 */
export interface ItemsQuery {
  readonly filter?: FilterNode;
  readonly sort?: readonly { readonly field: string; readonly dir: 'ASC' | 'DESC' }[];
  readonly group?: { readonly field: string; readonly limit_per_group: number; readonly groups_cursor?: string };
  /** The tree a filter narrows: every level at once, with the ancestors of what it keeps (UC-WRK-49 check 3). */
  readonly withAncestors?: boolean;
  /** A board's cards with their children's progress and their parent in another place (UC-WRK-49 check 4). */
  readonly withParents?: boolean;
  /** Each entry's estimate, where the place uses Estimates (#s6); the server leaves it out elsewhere. */
  readonly withEstimate?: boolean;
  /** The figures of what lies below each entry and each group's head, at most four (UC-WRK-49 check 7). */
  readonly rollup?: readonly { readonly function: 'SUM' | 'MIN' | 'MAX'; readonly field: string }[];
}

/** A list grouped by the server: by the parent or a level above (UC-WRK-49 check 2), or by goals (check 8). */
const isParentGroup = (field: string | undefined) => field === 'parent' || field === 'goals' || (field?.startsWith('ancestor.') ?? false);

/** The manual order: `order_key ASC`, which is also the query's own default. */
const MANUAL = [{ field: 'order_key', dir: 'ASC' as const }];

/**
 * The question that reads one level: a collection's own entries, or one entry's children - or,
 * with `descendants`, everything under one entry at once (see `openSubtree`).
 */
function level(
  scope: { container_id?: string; item_id?: string },
  query: ItemsQuery = {},
  descendants = false,
): {
  path: string;
  body: unknown;
} {
  return {
    path: QUERY,
    body: {
      scope: { ...scope, include_descendants: descendants || query.withAncestors === true },
      // **Archived is read-only, not hidden** (I-W4). The query defaults to leaving archived
      // entries out, and taking that default would make "archived" mean "gone" — which is the
      // failure this prevents: the row stays and stays readable, and the screen says once why it
      // cannot be changed. A reader who wants them out filters them out; `archived_at` is a field
      // the manifest reports.
      //
      // `include_trashed` stays at its default. The trash is a different screen, and an entry
      // mixed into the list it was deleted from would be a deletion that did nothing.
      include_archived: true,
      // The manual order unless the reader asked for another. Named rather than left out, because
      // a list a person can drag has to be in the order they dragged it into.
      sort: query.sort ?? MANUAL,
      ...(query.filter ? { filter: query.filter } : {}),
      // Grouped by a parent, the server makes the groups and their heads, with the parent's
      // progress as this reader may count it; a list groups nothing else on the server.
      ...(isParentGroup(query.group?.field) ? { group_by: query.group } : {}),
      ...(query.withAncestors ? { with_ancestors: true } : {}),
      ...(query.rollup && query.rollup.length > 0 ? { rollup: query.rollup } : {}),
      expand: [...(isParentGroup(query.group?.field) ? ['labels', 'counts', 'progress', 'part_of'] : ['labels', 'counts']), ...(query.withEstimate ? ['estimate'] : [])],
      page: { size: 200 },
    },
  };
}

/**
 * The board: the same entries, grouped by bucket.
 *
 * `group_by` is what turns one read into columns — "one group per distinct value, each with its own
 * rows and its own cursor", which is the specification's own description and the reason a board is
 * not five queries. The entries with no bucket come back as the group whose key is null, and the
 * API puts it last.
 *
 * `count: 'exact'` because a column's count is what a WIP limit is read against, and a limit with
 * no count is a number nobody can act on. It costs a second pass — the contract says so out loud —
 * and this is the one read so far where it is worth it.
 */
function board(containerId: string, query: ItemsQuery): { path: string; body: unknown } {
  return {
    path: QUERY,
    body: {
      scope: { container_id: containerId, include_descendants: false },
      // As above: an archived card stays on the board and says so, rather than vanishing from it.
      include_archived: true,
      // The grouping is the caller's, and the caller reads it from the manifest. A board grouped
      // by the column an entry is in is what a board *is*, but which fields may be grouped on at
      // all is `groupable` in `query_fields` — so the field travels rather than being written here.
      ...(query.group ? { group_by: query.group } : {}),
      sort: query.sort ?? MANUAL,
      ...(query.filter ? { filter: query.filter } : {}),
      expand: query.withParents ? ['labels', 'counts', 'progress', 'part_of'] : ['labels', 'counts'],
      count: 'exact',
    },
  };
}

const columnKey = (containerId: string, key: string | null) => `column:${containerId}:${key ?? ''}`;
/** A list's group continued past its first rows, by collection and key. */
const listGroupKey = (containerId: string, key: string | null) => `group:${containerId}:${key ?? ''}`;

/** A level's rows: an ungrouped answer's, else its groups' in their order. */
const rowsOf = (state: ResourceState<ItemQueryResult> | undefined): readonly WorkItem[] => {
  if (state?.status !== 'ready') return [];
  const grouped = state.data.groups ?? [];
  if (grouped.length === 0) return state.data.data ?? [];
  // Grouped by goals an entry stands in each of its goals' groups; a list's row stands once.
  return rowsOfGroups(grouped);
};

type ItemGroup = NonNullable<ItemQueryResult['groups']>[number];

class Items {
  /** One entry per level that has been opened, keyed by the scope it was read for. */
  #levels = $state<Record<string, ResourceState<ItemQueryResult>>>({});

  /**
   * A tree read with its ancestors, by parent: the entries under one of its entries, or with
   * `null` those whose parent the answer does not hold - its roots.
   */
  treeChildrenOf(containerId: string, itemId: string | null): readonly WorkItem[] {
    const rows = this.inCollection(containerId);
    if (itemId !== null) return rows.filter((item) => item.parent_id === itemId);
    const held = new Set(rows.map((item) => item.id));
    return rows.filter((item) => !item.parent_id || !held.has(item.parent_id));
  }

  /**
   * The entries directly in a collection. Grouped, the rows of every page of groups read and of
   * every group read past its first rows: a later page's groups are drawn from these rows.
   */
  inCollection(containerId: string): readonly WorkItem[] {
    const state = this.#levels[`container:${containerId}`];
    if (state?.status === 'ready' && (state.data.groups ?? []).length > 0) return rowsOfGroups(this.collectionGroups(containerId));
    return rowsOf(state);
  }

  /**
   * The direct children of an entry: from its own level where one was opened, and from the
   * subtree read that covers it otherwise.
   */
  childrenOf(itemId: string): readonly WorkItem[] {
    const own = this.#levels[`item:${itemId}`];
    if (own) return rowsOf(own);
    const subtree = this.#subtreeCovering(itemId);
    return subtree ? rowsOf(subtree).filter((item) => item.parent_id === itemId) : [];
  }

  stateOf(key: string): ResourceState<ItemQueryResult> | undefined {
    return this.#levels[key];
  }

  /**
   * Whether an entry's children are known - its level has arrived, or a subtree read that holds
   * it has. What a row's "done of total" waits for.
   */
  hasChildrenOf(itemId: string): boolean {
    if (this.#levels[`item:${itemId}`]?.status === 'ready') return true;
    return this.#subtreeCovering(itemId)?.status === 'ready';
  }

  /** The subtree read whose root is this entry or whose rows hold it, if one is open. */
  #subtreeCovering(itemId: string): ResourceState<ItemQueryResult> | undefined {
    const own = this.#levels[`subtree:${itemId}`];
    if (own) return own;
    for (const [key, state] of Object.entries(this.#levels)) {
      if (key.startsWith('subtree:') && rowsOf(state).some((item) => item.id === itemId)) return state;
    }
    return undefined;
  }

  /** An entry among the levels that have been read, wherever it sits; nothing is read for it. */
  find(itemId: string): WorkItem | undefined {
    for (const state of [...Object.values(this.#levels), ...Object.values(this.#columns)]) {
      const found = rowsOf(state).find((item) => item.id === itemId);
      if (found) return found;
    }
    for (const page of Object.values(this.#groupPages).flat()) {
      const found = rowsOfGroups(page.groups ?? []).find((item) => item.id === itemId);
      if (found) return found;
    }
    return undefined;
  }

  /**
   * Starts one level. **Call this from `untrack`** — the listener writes the store and writing it
   * reads it, so an effect that subscribes while tracking that read cancels its own subscription
   * before the answer arrives.
   */
  openCollection(containerId: string, query: ItemsQuery = {}): () => void {
    const stop = this.#open(`container:${containerId}`, level({ container_id: containerId }, query));
    return () => {
      stop();
      this.#closeColumns(listGroupKey(containerId, ''));
    };
  }

  /**
   * A child level is read **unfiltered**, and that is deliberate rather than an omission.
   *
   * A filter narrows what the reader is looking for at the level they are looking at; applying it
   * again to the children of a row that matched would hide the entries *inside* a match, which is
   * the opposite of what expanding a row asks for.
   */
  openChildren(itemId: string): () => void {
    return this.#open(`item:${itemId}`, level({ item_id: itemId }));
  }

  /**
   * Everything under one entry, in one read: the subtree the entry page shows.
   *
   * One level at a time is the collection's shape, where a collapsed row costs nothing; a
   * subtree shows every level and says "done of total" on every branch, so reading it level by
   * level was one request per branch, twice after every write. One
   * `include_descendants` query answers every level, and `childrenOf` groups it by parent - the
   * server orders by `order_key`, which orders siblings under every parent alike. The anchor is
   * not in its own subtree, exactly as one level below it does not include it.
   */
  openSubtree(rootId: string): () => void {
    return this.#open(`subtree:${rootId}`, level({ item_id: rootId }, {}, true));
  }

  /**
   * The entries of a collection whose dates a timeline can place, plus the ones with none.
   *
   * A level read like any other, with the window in the filter and `start_at` as the order — the
   * timeline is a layout over the same query rather than a second kind of read. Its own key, so
   * that switching layouts does not make the list and the timeline overwrite each other's answer.
   */
  openTimeline(containerId: string, query: ItemsQuery = {}): () => void {
    // Every depth, so the timeline nests bars by level and a parent spans its children (UC-WRK-49 check 5).
    return this.#open(`timeline:${containerId}`, level({ container_id: containerId }, query, true));
  }

  /** The entries a timeline has read. */
  onTimeline(containerId: string): readonly WorkItem[] {
    return rowsOf(this.#levels[`timeline:${containerId}`]);
  }

  /** Starts the board. **From `untrack`**, like every other subscription here. */
  openBoard(containerId: string, query: ItemsQuery = {}): () => void {
    const stop = this.#open(`board:${containerId}`, board(containerId, query));
    return () => {
      stop();
      this.#closeColumns(columnKey(containerId, ''));
    };
  }

  /**
   * One column's cards: the board's first ones for it, and those its continuation read after them.
   * A grouped read draws the first 50 of each column; the column's own read brings the rest.
   */
  columnCards(containerId: string, key: string | null): readonly WorkItem[] {
    const first = this.boardGroups(containerId).find((group) => group.key === key)?.data ?? [];
    const more = this.#columns[columnKey(containerId, key)];
    return columnCards(first, more?.status === 'ready' ? (more.data.data ?? []) : []);
  }

  /** Whether a column has cards after the ones it draws. */
  columnHasMore(containerId: string, key: string | null): boolean {
    const more = this.#columns[columnKey(containerId, key)];
    if (more) return more.status === 'ready' && reachOf(more.data).hasMore;
    const group = this.boardGroups(containerId).find((each) => each.key === key);
    return reachOf(group ? { data: group.data, page: group.page } : undefined).hasMore;
  }

  /**
   * Reads a column's next cards. The first time, the column's own read is opened from the group's
   * cursor; after that it pages like any list. A reload of either keeps what was read.
   */
  async loadMoreColumn(containerId: string, key: string | null): Promise<void> {
    const cursor = this.boardGroups(containerId).find((group) => group.key === key)?.page?.next_cursor;
    await this.#continueGroup(columnKey(containerId, key), this.#requests[`board:${containerId}`], key, cursor);
  }

  /**
   * Opens a group's continuation from its cursor the first time, and pages it like any list after
   * that: a board's column, a list's group. A reload of either keeps what was read.
   */
  async #continueGroup(
    at: string, grouped: { path: string; body: unknown } | undefined, key: string | null, cursor: string | null | undefined,
  ): Promise<void> {
    const opened = this.#columnRequests[at];
    if (opened) {
      await engine.loadMore<ItemQueryResult>(opened);
      return;
    }
    const body = grouped && cursor ? columnRequest(grouped.body as Record<string, unknown>, key, cursor) : undefined;
    if (!grouped || !body) return;
    const request = { path: grouped.path, body };
    this.#columnRequests[at] = request;
    await new Promise<void>((resolve, reject) => {
      let arrived = false;
      const stop = engine.subscribe<ItemQueryResult>(request, (next) => {
        if (next.status === 'failed' && !arrived) {
          // A group whose first continuation did not arrive is asked again from its cursor next
          // time; a later reload that fails keeps what the group showed.
          this.#stopColumn(at);
          reject(next.error);
          return;
        }
        if (next.status !== 'ready' && arrived) return;
        this.#columns = { ...this.#columns, [at]: next };
        if (next.status === 'ready') {
          arrived = true;
          resolve();
        }
      });
      this.#columnStops[at] = stop;
    });
  }

  /** Each opened column continuation, by board and key, and how to stop it. */
  #columns = $state<Record<string, ResourceState<ItemQueryResult>>>({});
  #columnRequests: Record<string, { path: string; body: unknown }> = {};
  #columnStops: Record<string, () => void> = {};

  #stopColumn(at: string): void {
    this.#columnStops[at]?.();
    delete this.#columnStops[at];
    delete this.#columnRequests[at];
    const { [at]: _gone, ...rest } = this.#columns;
    this.#columns = rest;
  }

  /** Stops every continuation whose key starts so: a board's columns, a list's groups. */
  #closeColumns(prefix: string): void {
    for (const at of Object.keys(this.#columnRequests)) {
      if (at.startsWith(prefix)) this.#stopColumn(at);
    }
  }

  /**
   * The board's groups, in the order the server returned them — the field's own order, with the
   * entries that have no bucket last.
   */
  boardGroups(containerId: string): readonly NonNullable<ItemQueryResult['groups']>[number][] {
    const state = this.#levels[`board:${containerId}`];
    return state?.status === 'ready' ? (state.data.groups ?? []) : [];
  }

  /** Grouped by due date, the week the board's groups were cut by; undefined for any other board. */
  boardWeek(containerId: string): ItemQueryResult['week'] {
    const state = this.#levels[`board:${containerId}`];
    return state?.status === 'ready' ? state.data.week : undefined;
  }

  /**
   * How far a collection's list has been read: the rows held, the total where the answer counted
   * them, and whether a next page exists. A list that stopped at its first page without saying so
   * hid every entry after it (`page.size` is 200), so the list says how many it shows and offers
   * the rest.
   */
  collectionPage(containerId: string): PageReach {
    const state = this.#levels[`container:${containerId}`];
    return reachOf(state?.status === 'ready' ? state.data : undefined);
  }

  /**
   * A list grouped by a parent: its groups as the server made them, the next pages' after the
   * first's. Empty for a list grouped on the client or not at all.
   */
  collectionGroups(containerId: string): readonly ItemGroup[] {
    return this.#groupsOf(`container:${containerId}`).map((group) => {
      const more = this.#columns[listGroupKey(containerId, group.key ?? null)];
      return continuedGroup(group, more?.status === 'ready' ? more.data : undefined);
    });
  }

  /**
   * Whether a group of a list grouped by the server has rows after the ones it draws, and a leaf
   * can name it - the parents out of sight cannot be asked for by themselves.
   */
  collectionGroupHasMore(containerId: string, key: string | null): boolean {
    const field = (this.#requests[`container:${containerId}`]?.body as { group_by?: { field?: string } } | undefined)?.group_by?.field;
    if (!field || !groupLeaf(field, key)) return false;
    return reachOf(this.collectionGroups(containerId).find((group) => (group.key ?? null) === key)).hasMore;
  }

  /** Reads a list group's next rows, as a board's column reads its next cards. */
  async loadMoreInGroup(containerId: string, key: string | null): Promise<void> {
    const cursor = this.#groupsOf(`container:${containerId}`).find((group) => (group.key ?? null) === key)?.page?.next_cursor;
    await this.#continueGroup(listGroupKey(containerId, key), this.#requests[`container:${containerId}`], key, cursor);
  }

  /** Whether a list grouped by a parent has groups after the ones it holds. */
  collectionHasMoreGroups(containerId: string): boolean {
    return this.#nextGroups(`container:${containerId}`) !== undefined;
  }

  /** Reads the next groups of a list grouped by a parent and appends them (`groups_page`). */
  loadMoreGroups(containerId: string): Promise<void> {
    return this.#loadMoreGroupsOf(`container:${containerId}`);
  }

  /**
   * A board's lanes by parent or a level further up (UC-WRK-49 check 2): a second read of the
   * board's filter, grouped by `parent` or `ancestor.<key>` with each head's progress; the board's
   * columns keep their own read.
   */
  openLanes(containerId: string, field: string, query: ItemsQuery = {}): () => void {
    return this.#open(`lanes:${containerId}`, level({ container_id: containerId }, { ...query, group: { field, limit_per_group: 200 } }));
  }

  /**
   * The parents of a board's cards where it has no lanes by parent (UC-WRK-49 check 4): a card
   * carries its parent's id, not its title, so the board's filter is read once more grouped by
   * `parent`, one row a group, for the heads alone.
   */
  openParents(containerId: string, query: ItemsQuery = {}): () => void {
    const key = `parents:${containerId}`;
    return this.#open(key, level({ container_id: containerId }, { ...query, group: { field: 'parent', limit_per_group: 1 } }), () => void this.#readEveryGroup(key));
  }

  /** Keys whose further groups are being read, so that a page read twice is not read twice at once. */
  #readingGroups = new Set<string>();

  /** Reads a grouping's further pages one after another until none is left (the parents' heads). */
  async #readEveryGroup(key: string): Promise<void> {
    if (this.#readingGroups.has(key)) return;
    this.#readingGroups.add(key);
    try {
      while (this.#nextGroups(key) !== undefined) await this.#loadMoreGroupsOf(key);
    } catch {
      // A page that failed leaves the heads it holds; the chips of the rest stay unknown.
    } finally {
      this.#readingGroups.delete(key);
    }
  }

  /** The heads of a board's parents, and whether every group of them is read. */
  boardParents(containerId: string): { readonly groups: readonly ItemGroup[]; readonly isComplete: boolean } {
    const key = `parents:${containerId}`;
    return { groups: this.#groupsOf(key), isComplete: this.#levels[key]?.status === 'ready' && this.#nextGroups(key) === undefined };
  }

  /** Whether a board laned by parent has read every lane. */
  boardLanesComplete(containerId: string): boolean {
    const key = `lanes:${containerId}`;
    return this.#levels[key]?.status === 'ready' && this.#nextGroups(key) === undefined;
  }

  /** The board's lanes in the server's order, the next pages' after the first's. */
  boardLanes(containerId: string): readonly ItemGroup[] {
    return this.#groupsOf(`lanes:${containerId}`);
  }

  /** Whether a board has lanes after the ones it holds. */
  boardHasMoreLanes(containerId: string): boolean {
    return this.#nextGroups(`lanes:${containerId}`) !== undefined;
  }

  /** Reads a board's next lanes and appends them. */
  loadMoreLanes(containerId: string): Promise<void> {
    return this.#loadMoreGroupsOf(`lanes:${containerId}`);
  }

  #groupsOf(key: string): readonly ItemGroup[] {
    const first = this.#levels[key];
    const firstGroups = first?.status === 'ready' ? (first.data.groups ?? []) : [];
    return [...firstGroups, ...(this.#groupPages[key] ?? []).flatMap((each) => each.groups ?? [])];
  }

  async #loadMoreGroupsOf(key: string): Promise<void> {
    const cursor = this.#nextGroups(key);
    const request = this.#requests[key];
    if (!cursor || !request) return;
    const body = request.body as { group_by: Record<string, unknown> };
    const next = { path: request.path, body: { ...body, group_by: { ...body.group_by, groups_cursor: cursor } } };
    const at = (this.#groupPages[key] ?? []).length;
    await new Promise<void>((resolve, reject) => {
      let arrived = false;
      const stop = engine.subscribe<ItemQueryResult>(next, (state) => {
        if (state.status === 'failed' && !arrived) {
          stop();
          reject(state.error);
          return;
        }
        if (state.status !== 'ready') return;
        const pages = [...(this.#groupPages[key] ?? [])];
        pages[at] = state.data;
        this.#groupPages = { ...this.#groupPages, [key]: pages };
        arrived = true;
        resolve();
      });
      this.#groupStops[key] = [...(this.#groupStops[key] ?? []), stop];
    });
  }

  /** The groups read after a grouped read's first answer, by the read's key, and how to stop them. */
  #groupPages = $state<Record<string, readonly ItemQueryResult[]>>({});
  #groupStops: Record<string, (() => void)[]> = {};

  #nextGroups(key: string): string | undefined {
    const first = this.#levels[key];
    if (first?.status !== 'ready' || (first.data.groups ?? []).length === 0) return undefined;
    const last = this.#groupPages[key]?.at(-1) ?? first.data;
    return last.groups_page?.next_cursor ?? undefined;
  }

  /** Reads the collection's next page and appends it; nothing when there is none. */
  async loadMoreCollection(containerId: string): Promise<void> {
    const request = this.#requests[`container:${containerId}`];
    if (request) await engine.loadMore<ItemQueryResult>(request);
  }

  /** The request each level was opened with, which its next page continues. */
  #requests: Record<string, { path: string; body: unknown }> = {};

  #open(key: string, request: { path: string; body: unknown }, onReady?: () => void): () => void {
    this.#requests[key] = request;
    if (this.#groupStops[key] || this.#groupPages[key]) {
      for (const stop of this.#groupStops[key] ?? []) stop();
      delete this.#groupStops[key];
      const { [key]: _gone, ...rest } = this.#groupPages;
      this.#groupPages = rest;
    }
    return engine.subscribe<ItemQueryResult>(request, (next) => {
      this.#levels = { ...this.#levels, [key]: next };
      if (next.status === 'ready') onReady?.();
    });
  }

  /**
   * Creates an entry.
   *
   * The type and the parent are the caller's, because whether that combination is permitted is the
   * manifest's answer and `lib/data/capability.ts` is what asks it — a create that decided for
   * itself would be the hard-coded matrix §2's extension example rules out.
   */
  async create(
    body: {
      type: string;
      collection_id?: string;
      parent_id?: string | null;
      title: string;
      notes?: string | null;
      /** How much of it, where the collection carries AMOUNT (UC-WRK-25 check 2). */
      amount?: string | null;
      /** BCP-47, the language the title and the notes are in. Omitted takes the creator's locale. */
      content_language?: string | null;
      /** The three due fields, together or not at all (`due.ts`, `dueInputFor`). */
      due_at?: string;
      due_date_only?: boolean;
      due_time_zone?: string;
      assignee_id?: string;
      label_ids?: readonly string[];
      /** The key of the entry's type, absent for its level's own (UC-FLW-01). */
      entry_type?: string;
      /** What the type's form asked for (UC-FLW-01 check 2), one value per custom key. */
      custom_fields?: Readonly<Record<string, unknown>>;
    },
    idempotencyKey: string,
  ): Promise<WorkItem> {
    // `due_date_only` is required by the contract and false is what "no due date" means here.
    return engine.mutate<WorkItem>('POST', '/items', { due_date_only: false, ...body }, {
      idempotencyKey,
      // A new entry is a row in a list and nothing else yet: nobody holds its document open.
      invalidates: [ENTRY_LISTS],
    });
  }

  /** Retitles or renotes one, against the version the reader had (ADR-0025). */
  async update(
    id: string,
    // `start_at` is a plain scalar on the patch on purpose: a start is one
    // instant with nothing qualifying it, while a due date is three fields that only mean
    // something together and therefore has a writer of its own.
    body: {
      title?: string;
      notes?: string | null;
      amount?: string | null;
      start_at?: string | null;
      content_language?: string | null;
    },
    version: number,
  ): Promise<WorkItem> {
    return engine.mutate<WorkItem>('PATCH', `/items/${id}`, body, {
      ifMatch: etagFor(version),
      invalidates: touchesOf(id),
    });
  }

  /**
   * Gives the entry another type of its level (UC-FLW-01 check 4). A type that would drop a value
   * the entry holds is refused by the server, naming the fields, so nothing is written unseen.
   */
  async setEntryType(id: string, entryType: string, version: number, dropValues = false): Promise<WorkItem> {
    const body = dropValues ? { entry_type: entryType, drop_values: true } : { entry_type: entryType };
    return engine.mutate<WorkItem>('PUT', `/items/${id}/entry-type`, body, {
      ifMatch: etagFor(version),
      invalidates: touchesOf(id),
    });
  }

  /** Moves an entry to another level of its shape (UC-WRK-47 check 11). Online only: never queued. */
  async setLevel(id: string, level: string, version: number): Promise<WorkItem> {
    return engine.mutate<WorkItem>('PUT', `/items/${id}/level`, { level }, {
      ifMatch: etagFor(version),
      invalidates: touchesOf(id),
    });
  }

  /** Gives an entry a parent in another place (UC-WRK-48 check 1). Online only: never queued. */
  async setPartOf(id: string, parentId: string, version: number): Promise<WorkItem> {
    return engine.mutate<WorkItem>('PUT', `/items/${id}/part-of`, { parent_id: parentId }, {
      ifMatch: etagFor(version),
      invalidates: touchesOf(id),
    });
  }

  /** Removes an entry's parent in another place. Online only: never queued. */
  async clearPartOf(id: string, version: number): Promise<WorkItem> {
    return engine.mutate<WorkItem>('DELETE', `/items/${id}/part-of`, undefined, {
      ifMatch: etagFor(version),
      invalidates: touchesOf(id),
    });
  }

  /**
   * "Write mine again" after a conflict on the notes (offline-sync.md §5): an ordinary
   * PATCH of the one field from the entry's current version - read first, so the write states
   * the version the server holds now and not the one that lost - and nothing else. Never a merge
   * of the two texts, and never an automatic retry: the person chose this.
   */
  async rewriteNotes(id: string, notes: string): Promise<WorkItem> {
    const current = await engine.refresh<WorkItem>({ path: `/items/${id}` });
    // Unread, there is no version to write against: nothing is written over a text nobody saw.
    if (current.status !== 'ready') throw current.status === 'failed' ? current.error : new Error('the entry was not read');
    return engine.mutate<WorkItem>('PATCH', `/items/${id}`, { notes }, {
      ifMatch: etagFor(current.data.version),
      invalidates: touchesOf(id),
    });
  }

  /**
   * Moves an entry into a bucket, or out of every one.
   *
   * A `PATCH` rather than an action, because `bucket_id` is a field of the entry. What happens next
   * may not be only a move: `isDoneBucket` can trigger completion (`domain-model.md` §3.5), and
   * that is the server's doing — so the answer is re-read rather than predicted, and the card comes
   * back completed if it was.
   */
  async setBucket(id: string, bucketId: string | null, version: number): Promise<WorkItem> {
    return engine.mutate<WorkItem>('PATCH', `/items/${id}`, { bucket_id: bucketId }, {
      ifMatch: etagFor(version),
      invalidates: touchesOf(id),
    });
  }

  /**
   * Drops an entry onto a board's column (`:drop`, build-plan §5): the server decides what a drop
   * is at the collection's level - a move, the one step reaching the column, or the steps to
   * choose among (`CHOOSE`, nothing written; asked again with `step`). `bucketId` null is the
   * column of the statuses no column shows. Completion follows the done column on the server.
   */
  async drop(id: string, bucketId: string | null, version: number, step?: string): Promise<DropAnswer> {
    return engine.mutate<DropAnswer>(
      'POST',
      `/items/${id}:drop`,
      { ...(bucketId ? { bucket_id: bucketId } : {}), ...(step ? { step } : {}) },
      { ifMatch: etagFor(version), idempotencyKey: crypto.randomUUID(), invalidates: [...touchesOf(id), '/items'] },
    );
  }

  /**
   * Drops an entry onto a group of a board (`:drop-on-group`, UC-WRK-50 check 3): the server writes
   * the grouped field through the entry's own operation and refuses with that operation's code.
   * `to` null is the group without a value.
   */
  async dropOnGroup(id: string, field: string, from: string | null, to: string | null, version: number): Promise<WorkItem> {
    return engine.mutate<WorkItem>(
      'POST',
      `/items/${id}:drop-on-group`,
      { field, from, to },
      { ifMatch: etagFor(version), idempotencyKey: crypto.randomUUID(), invalidates: [...touchesOf(id), '/items'] },
    );
  }

  /**
   * Ranks an entry within the level it already sits in.
   *
   * The position travels as **the sibling to go before**, because the rank is a fractional index
   * and a fractional index has no index to hand over. That is also what keeps the neighbours
   * alone: the server writes one key between two others and renumbers nothing, and this client
   * never sends the level back to be renumbered.
   *
   * `ifMatch` although the contract declares no `If-Match` on an action. The server reads the
   * header anyway and says why (`PlacementController.go`): a rank change against a version the
   * reader no longer has is a lost race, and losing it silently is what an optimistic lock exists
   * to prevent. A pointer drag is the case that makes it worth sending — a drag takes seconds, and
   * seconds are long enough for the row to have moved underneath.
   */
  async reorder(
    id: string,
    beforeItemId: string | null,
    version: number,
    idempotencyKey: string,
  ): Promise<WorkItem> {
    return engine.mutate<WorkItem>(
      'POST',
      `/items/${id}:reorder`,
      { before_item_id: beforeItemId },
      { idempotencyKey, ifMatch: etagFor(version), invalidates: touchesOf(id) },
    );
  }

  /**
   * Moves an entry, and its whole subtree, to another parent or another collection.
   *
   * `:move` rather than `:reorder` the moment the parent changes, and it answers a `MoveResult`
   * rather than the entry: invariant I-W6 says a reference the destination cannot resolve is
   * **reported** rather than dropped in silence, and `dropped_references` is that report. A caller
   * that ignored it would turn a designed behaviour into data loss — the labels would simply be
   * gone, indistinguishable from a rendering fault.
   *
   * `target_collection_id` is sent only when the destination names one: an entry's collection is
   * the one its parent is in, and naming both is how a client says something the server has to
   * refuse. `target_parent_id` is always sent, because `null` is the top level of a collection and
   * omitting it means "leave the parent alone" — the value cannot tell the two apart, which is the
   * same distinction `MoveWorkItem` reads a presence map for on the server side.
   */
  async move(
    id: string,
    destination: {
      parentId: string | null;
      collectionId?: string;
      beforeItemId?: string | null;
    },
    version: number,
    idempotencyKey: string,
  ): Promise<MoveResult> {
    return engine.mutate<MoveResult>(
      'POST',
      `/items/${id}:move`,
      {
        target_parent_id: destination.parentId,
        ...(destination.collectionId ? { target_collection_id: destination.collectionId } : {}),
        before_item_id: destination.beforeItemId ?? null,
      },
      { idempotencyKey, ifMatch: etagFor(version), invalidates: TOUCHES_ANY_STATUS },
    );
  }

  /**
   * Archives an entry, or brings it back.
   *
   * Archived is **read-only, not hidden** (I-W4): the entry stays where it is and stays readable,
   * and the screen says once why it cannot be changed. That is the screen's half; this is the write.
   * Its children are not archived with it (ArchiveWorkItem.go).
   */
  async setArchived(id: string, isArchived: boolean, idempotencyKey: string): Promise<WorkItem> {
    return engine.mutate<WorkItem>(
      'POST',
      `/items/${id}:${isArchived ? 'archive' : 'unarchive'}`,
      undefined,
      { idempotencyKey, invalidates: TOUCHES_ANY_ENTRY },
    );
  }

  /**
   * Moves an entry and everything under it to the trash.
   *
   * A **soft** delete, and a batch: the subtree goes in under one deletion sharing a
   * `trash_batch_id` "so that restoring is atomic" (I-C2). Nothing here says how long it stays —
   * that is the workspace's retention period, and it is not this client's to assert.
   *
   * `If-Match`, because the contract declares one on this `DELETE`: deleting a subtree that moved
   * underneath the reader is the case an optimistic lock is for.
   */
  async trash(id: string, version: number): Promise<void> {
    await engine.mutate<void>('DELETE', `/items/${id}`, undefined, {
      ifMatch: etagFor(version),
      invalidates: [...TOUCHES_ANY_ENTRY, '/trash'],
    });
  }

  /**
   * Takes one deletion back out of the trash, whole.
   *
   * Exactly what went in together comes back, because a restore is keyed on the **deletion** and
   * not on the subtree — so a younger deletion inside it stays where it is. An entry archived when
   * it was deleted comes back archived: restoring undoes the deletion and nothing else.
   */
  async restore(id: string, idempotencyKey: string): Promise<WorkItem> {
    return engine.mutate<WorkItem>('POST', `/items/${id}:restore`, undefined, {
      idempotencyKey,
      // The trash changes and so does whatever level the entry came back to.
      invalidates: [...TOUCHES_ANY_ENTRY, '/trash'],
    });
  }

  /**
   * Destroys an entry in the trash, and everything under it, for good.
   *
   * Irreversible — "no restore brings it back, and a backup taken before it does not either" — so
   * the screen that calls this asks first and says what will go. A legal hold refuses it, and the
   * answer says at which level; that refusal is rendered as its own sentence rather than as a
   * generic failure, which is `problem.ts`'s doing and the reason the code travels.
   */
  async purge(id: string, idempotencyKey: string): Promise<void> {
    await engine.mutate<void>('POST', `/items/${id}:purge`, undefined, {
      idempotencyKey,
      invalidates: [ENTRY_LISTS, '/trash'],
    });
  }

  /**
   * Ticks an entry off, or puts it back.
   *
   * Two operations rather than a field, because the server has two: `:complete` and `:reopen`. And
   * the answer is re-read rather than assumed — with `completionPolicy = ROLLUP` a parent completes
   * when its children do (I-W5), which is a change this client learns by asking rather than by
   * predicting.
   */
  async setCompleted(id: string, isCompleted: boolean, idempotencyKey: string): Promise<WorkItem> {
    return engine.mutate<WorkItem>(
      'POST',
      `/items/${id}:${isCompleted ? 'complete' : 'reopen'}`,
      undefined,
      { idempotencyKey, invalidates: TOUCHES_ANY_STATUS },
    );
  }

  /**
   * Who the entry belongs to. One account, or nobody.
   *
   * Two operations rather than a nullable field, because the server has two — and because the
   * scalar and the member list are written separately on purpose: an assignee is
   * last-write-wins and a member list is an OR-set, so they cannot share a request without one of
   * the two merge rules losing.
   *
   * The account is **not checked here**. The server refuses one that cannot see the entry, with
   * the same answer for an account of another tenant and one that does not exist, and that answer
   * is a sentence the reader gets. A client that filtered instead would be a second implementation
   * of an authorisation rule, always one deployment behind.
   */
  async assign(id: string, accountId: string, version: number, idempotencyKey: string): Promise<WorkItem> {
    return engine.mutate<WorkItem>(
      'POST',
      `/items/${id}:assign`,
      // Typed as the contract's `Assignment`, so the field's name comes from the specification and
      // not from memory: the entry's field is `assignee_id`, the body's is `account_id`, and the
      // other spelling was refused as unknown by every real server.
      { account_id: accountId } satisfies Assignment,
      { idempotencyKey, ifMatch: etagFor(version), invalidates: touchesOf(id) },
    );
  }

  async unassign(id: string, version: number, idempotencyKey: string): Promise<WorkItem> {
    return engine.mutate<WorkItem>(
      'POST',
      `/items/${id}:unassign`,
      undefined,
      { idempotencyKey, ifMatch: etagFor(version), invalidates: touchesOf(id) },
    );
  }

  /**
   * Lets the collection's policy pick somebody.
   *
   * "Nobody was eligible" comes back as a **result** and not as a failure: the answer carries
   * `assigned: false` and a code, and rendering it as an error would tell a reader something broke
   * when the truth is that the policy ran and found no one.
   */
  async autoAssign(id: string, idempotencyKey: string): Promise<AutoAssignOutcome> {
    return engine.mutate<AutoAssignOutcome>(
      'POST',
      `/items/${id}:auto-assign`,
      undefined,
      { idempotencyKey, invalidates: touchesOf(id) },
    );
  }

  /**
   * Who else is on the entry. **One member per call**, and that is the contract's shape rather
   * than a convenience this client declined: the set merges as an OR-set, so adding and removing
   * are the two operations that commute, and a whole-list `PUT` would be a last-write-wins
   * replacement wearing a set's clothes.
   *
   * The answer is `ItemMembers` rather than the entry, because neither call touches the entry's
   * own row — an entry whose version moved would be telling a client its title had changed too.
   */
  async addMember(id: string, accountId: string, idempotencyKey: string): Promise<ItemMembers> {
    return engine.mutate<ItemMembers>(
      'PUT',
      `/items/${id}/members/${accountId}`,
      undefined,
      { idempotencyKey, invalidates: touchesOf(id) },
    );
  }

  /**
   * Puts a due date on the entry: the instant, the all-day flag and the zone, together.
   *
   * One call rather than three fields on a patch, because "the three describe one date" — and the
   * same three on the create and update paths dispatch into this writer anyway, so a client that
   * spread them across a `PATCH` would be taking a longer road to the same place.
   */
  async setDue(
    id: string,
    due: { due_at: string; due_date_only: boolean; due_time_zone: string },
    version: number,
  ): Promise<WorkItem> {
    return engine.mutate<WorkItem>('PUT', `/items/${id}/due`, due, {
      ifMatch: etagFor(version),
      invalidates: touchesOf(id),
    });
  }

  /** Takes it off — all three, because none of them means anything alone. */
  async clearDue(id: string, version: number): Promise<WorkItem> {
    return engine.mutate<WorkItem>('DELETE', `/items/${id}/due`, undefined, {
      ifMatch: etagFor(version),
      invalidates: touchesOf(id),
    });
  }

  /**
   * One bulk, one request, one idempotency key.
   *
   * The key belongs to the intent, which is the whole bulk rather than an operation in it: a retry
   * of "complete these twelve" is the same intent, and twelve keys would let a retry trash twice.
   *
   * `/trash` is invalidated as well as `/items`, because `TRASH_ITEM` is one of the nine — and the
   * seam matches by prefix, so naming both costs one extra reload of a screen that is usually not
   * open.
   */
  async bulk(
    operations: readonly BulkOperation[],
    atomic: boolean,
    idempotencyKey: string,
  ): Promise<readonly BulkResult[]> {
    const answer = await engine.mutate<{ results?: readonly BulkResult[] }>(
      'POST',
      '/items:bulk',
      { atomic, operations },
      { idempotencyKey, invalidates: [...TOUCHES_ANY_ENTRY, '/trash'] },
    );
    // HTTP 200 says the bulk was carried out, never that every operation in it succeeded. What
    // happened is in the results, and a caller that read the status would learn nothing.
    return answer.results ?? [];
  }

  /**
   * Copies an entry, and everything below it when asked.
   *
   * The title is the caller's: the server copies the original's unchanged, because a server that
   * invented "Copy of …" would be writing display text (ADR-0011). What the destination could not
   * resolve comes back in `dropped_references` rather than being lost quietly (I-W6).
   */
  async duplicate(
    id: string,
    body: {
      include_subtree?: boolean;
      target_parent_id?: string | null;
      target_collection_id?: string;
      title?: string;
    },
    idempotencyKey: string,
  ): Promise<DuplicateResult> {
    return engine.mutate<DuplicateResult>('POST', `/items/${id}:duplicate`, body, {
      idempotencyKey,
      invalidates: [ENTRY_LISTS],
    });
  }

  /** Takes the entry into another that asks the same: linked as its duplicate and archived (UC-SVC-03 check 5). */
  async merge(id: string, intoId: string): Promise<{ merged_id: string; into_id: string; link_id: string }> {
    return engine.mutate('POST', `/items/${id}:merge`, { into_id: intoId }, {
      invalidates: [...touchesOf(id), ...touchesOf(intoId), ENTRY_LISTS],
    });
  }

  /** A part of the entry split off into an entry of its own, for the same requester (UC-SVC-03 check 6). */
  async split(id: string, body: { title: string; notes?: string; link_type?: string }, idempotencyKey: string): Promise<DuplicateResult> {
    return engine.mutate<DuplicateResult>('POST', `/items/${id}:split`, body, {
      idempotencyKey,
      invalidates: [...touchesOf(id), ENTRY_LISTS],
    });
  }

  async removeMember(id: string, accountId: string): Promise<ItemMembers> {
    return engine.mutate<ItemMembers>(
      'DELETE',
      `/items/${id}/members/${accountId}`,
      undefined,
      { invalidates: touchesOf(id) },
    );
  }
}

export const items = new Items();
