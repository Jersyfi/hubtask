// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * One list for everything (concept round 2, §2): what a list draws besides each entry's title is
 * an arrangement, not a different list.
 *
 * Four lists had four rows - the simple list, the entry list, the subtree, Today's and search's -
 * each for a good reason, and each reason is a setting: which **fields** stand as columns beside
 * the title (L2, L3), how the rows are **grouped** (L4), and where what is **done** goes (L5). A
 * template brings its own arrangement (`defaultArrangement`); the reader changes it with *Fields*
 * and *Group*, the device keeps it per collection, and a saved view carries the fields.
 *
 * Pure, so what a list holds and in which order is read in a test rather than walked.
 */

import type { LayoutStore } from './layoutmemory.ts';

/**
 * What can stand beside a title, in the order the columns are drawn. The key first: it is what a
 * person quotes, drawn as everywhere else (`ticket.ts`, user-experience.md §5.6).
 */
/**
 * `parent` is no field a person chooses: the column of each row's parent where the list groups by
 * a level further up (#s6c). `sum.<key>`, `earliest` and `latest` are figures of what lies below a
 * row (UC-WRK-49 check 7): the sum of a number field, the earliest and the latest due.
 */
export type ListField = 'key' | 'type' | 'requester' | 'priority' | 'sla' | 'amount' | 'column' | 'estimate' | 'due' | 'people' | 'labels' | 'progress' | 'parent' | `cf.${string}` | RolledField;
export type RolledField = `sum.${string}` | 'earliest' | 'latest';
export const LIST_FIELDS: readonly ListField[] = ['key', 'type', 'requester', 'priority', 'sla', 'amount', 'column', 'estimate', 'due', 'people', 'labels', 'progress'];

/**
 * How the top level is grouped: nothing, by one value each entry has, or - grouped by the server,
 * which alone knows a parent the reader may not see - by the parent or by a level further up.
 */
export type ListGrouping = 'none' | 'status' | 'type' | 'category' | 'column' | 'assignee' | 'due' | 'goals' | ParentGrouping;
export type ParentGrouping = 'parent' | `ancestor.${string}`;
export const LIST_GROUPINGS: readonly ListGrouping[] = ['none', 'status', 'type', 'category', 'column', 'assignee', 'due', 'goals'];

/** Whether the server groups the list: by the parent or a level above (UC-WRK-49 check 2). */
export const isParentGrouping = (grouping: string): grouping is ParentGrouping =>
  grouping === 'parent' || /^ancestor\.[a-z][a-z0-9_]*$/u.test(grouping);

/**
 * Whether the server makes the groups: by the parent, a level above, or the goals the entries serve
 * (UC-WRK-49 check 8), which only the server reads as this reader may see them.
 */
export const isServerGrouping = (grouping: string): boolean => isParentGrouping(grouping) || grouping === 'goals';

/** Where a done entry goes: where it stands, gathered at the end, or out of sight. */
export type DonePlacement = 'inline' | 'bottom' | 'hidden';
export const DONE_PLACEMENTS: readonly DonePlacement[] = ['inline', 'bottom', 'hidden'];

export interface ListArrangement {
  readonly fields: readonly ListField[];
  readonly grouping: ListGrouping;
  readonly done: DonePlacement;
}

/** What the collection can show at all: a field it does not carry is not offered (P-05). */
export interface ListOffer {
  /** One level in force: the simple list (UC-WRK-25). */
  readonly isSimple: boolean;
  /** More than one level: rows have parts, so their progress is a field. */
  readonly isLevelled: boolean;
  readonly offersAmount: boolean;
  readonly hasColumns: boolean;
  readonly carriesDue: boolean;
  readonly carriesPeople: boolean;
  readonly carriesLabels: boolean;
  /** The workspace shows entry types (the workflows module is on, UC-FLW-01 check 8). */
  readonly showsTypes?: boolean;
  /** A desk's collection (service desk on): the queue's requester, priority and SLA (UC-WRK-45 check 1). */
  readonly isDesk?: boolean;
  /** A workflow runs for the collection's entries: they stand in statuses, a way to group them. */
  readonly runsWorkflow?: boolean;
  /** The custom fields in force, offered as `cf.<key>` columns after the collection's own (E-21). */
  readonly customKeys?: readonly string[];
  /** The place uses Planning's option *Estimates*: each entry's estimate is a column (#s6). */
  readonly offersEstimate?: boolean;
  /** Goals are on where the list stands: its entries can serve a goal, a way to group them. */
  readonly offersGoals?: boolean;
  /** The levels above the one the view shows, nearest first: its parent's, then each further up. */
  readonly levelsAbove?: readonly string[];
  /** The custom fields in force that hold a number, an amount or a duration: what can be added up. */
  readonly rollupKeys?: readonly string[];
}

/** The fields the collection offers, in column order. */
export function offeredFields(offer: ListOffer): readonly ListField[] {
  const own = LIST_FIELDS.filter((field) => {
    switch (field) {
      case 'requester':
      case 'priority':
      case 'sla':
        return offer.isDesk === true && !offer.isSimple;
      case 'key':
        return !offer.isSimple;
      case 'type':
        return offer.showsTypes === true;
      case 'amount':
        return offer.offersAmount;
      case 'column':
        return offer.hasColumns && !offer.isSimple;
      case 'estimate':
        return offer.offersEstimate === true;
      case 'due':
        return offer.carriesDue;
      case 'people':
        return offer.carriesPeople;
      case 'labels':
        return offer.carriesLabels;
      case 'progress':
        return offer.isLevelled;
      default:
        return false;
    }
  });
  const rolled: readonly ListField[] = offer.isLevelled
    ? [...(offer.rollupKeys ?? []).map((key): ListField => `sum.${key}`), ...(offer.carriesDue ? (['earliest', 'latest'] as const) : [])]
    : [];
  return [...own, ...(offer.customKeys ?? []).map((key): ListField => `cf.${key}`), ...rolled];
}

/** The groupings the collection offers: a value it does not hold is not a way to group by. */
export function offeredGroupings(offer: ListOffer): readonly ListGrouping[] {
  const [, ...further] = offer.levelsAbove ?? [];
  const above: readonly ListGrouping[] = (offer.levelsAbove ?? []).length > 0 ? ['parent', ...further.map((key): ListGrouping => `ancestor.${key}`)] : [];
  return [...LIST_GROUPINGS.filter((grouping) => {
    switch (grouping) {
      case 'none':
        return true;
      case 'status':
        return offer.runsWorkflow === true && !offer.isSimple;
      case 'type':
        return offer.showsTypes === true;
      case 'category':
        return offer.carriesLabels;
      case 'column':
        return offer.hasColumns && !offer.isSimple;
      case 'assignee':
        return offer.carriesPeople;
      case 'due':
        return offer.carriesDue;
      case 'goals':
        return offer.offersGoals === true;
      default:
        return false;
    }
  }), ...above];
}

/**
 * A grouping a view or a kept arrangement names, as this list offers it: `ancestor.<level>` where
 * that level is the shown level's parent groups by *Parent*, which the list offers in its place
 * (#s6: Scrum's *Backlog by epic* over stories whose parents are the epics). Undefined where the
 * list does not offer it.
 */
export function offeredGrouping(offer: ListOffer, asked: unknown): ListGrouping | undefined {
  if (typeof asked !== 'string') return undefined;
  const parentLevel = offer.levelsAbove?.[0];
  const named = parentLevel !== undefined && asked === `ancestor.${parentLevel}` ? 'parent' : asked;
  return offeredGroupings(offer).includes(named as ListGrouping) ? (named as ListGrouping) : undefined;
}

/**
 * What a template brings (L3): a list its amount, grouped by category with what is done gathered
 * at the end - the shopping list as it always was -; anything with levels its dates, people,
 * labels and the progress of its parts, where they stand.
 */
export function defaultArrangement(offer: ListOffer): ListArrangement {
  const offered = offeredFields(offer);
  if (offer.isSimple) {
    return {
      fields: offered.filter((field) => field === 'amount'),
      grouping: offer.carriesLabels ? 'category' : 'none',
      done: 'bottom',
    };
  }
  // A desk's own list is its queue (UC-SVC-03 check 12, scene queue): the key, type, requester,
  // priority, SLA and assignee, grouped by status.
  if (offer.isDesk === true) {
    return {
      fields: offered.filter((field) => field === 'key' || field === 'type' || field === 'requester' || field === 'priority' || field === 'sla' || field === 'people'),
      grouping: offeredGroupings(offer).includes('status') ? 'status' : 'none',
      done: 'inline',
    };
  }
  // The key where entries run through a workflow - a desk's queue, a team's tickets - which is
  // where they are quoted; a plain project list stays as quiet as it was.
  const shownKey = offer.showsTypes === true;
  return {
    fields: offered.filter((field) => ((field === 'key' || field === 'requester' || field === 'priority' || field === 'sla') && (shownKey || offer.isDesk === true)) || field === 'due' || field === 'people' || field === 'labels' || field === 'progress'),
    grouping: 'none',
    done: 'inline',
  };
}

/** Where the device keeps a collection's arrangement for one account. */
export const arrangementKey = (accountId: string, collectionId: string): string =>
  `hubtask.list.${accountId}.${collectionId}`;

/**
 * The arrangement in force: what the device kept, as far as the collection still offers it, else
 * the template's. A kept value the collection no longer offers falls back rather than failing.
 */
export function openingArrangement(options: {
  readonly store: LayoutStore | undefined;
  readonly accountId: string | undefined;
  readonly collectionId: string;
  readonly offer: ListOffer;
}): ListArrangement {
  const fallback = defaultArrangement(options.offer);
  if (!options.store || !options.accountId) return fallback;
  let kept: unknown;
  try {
    kept = JSON.parse(options.store.getItem(arrangementKey(options.accountId, options.collectionId)) ?? 'null');
  } catch {
    return fallback;
  }
  if (typeof kept !== 'object' || kept === null) return fallback;
  const read = kept as Partial<Record<keyof ListArrangement, unknown>>;
  const offeredF = offeredFields(options.offer);
  const fields = Array.isArray(read.fields)
    ? offeredF.filter((field) => (read.fields as unknown[]).includes(field))
    : fallback.fields;
  const grouping = offeredGrouping(options.offer, read.grouping) ?? fallback.grouping;
  const done = DONE_PLACEMENTS.includes(read.done as DonePlacement) ? (read.done as DonePlacement) : fallback.done;
  return { fields, grouping, done };
}

export function rememberArrangement(
  store: LayoutStore | undefined,
  accountId: string | undefined,
  collectionId: string,
  arrangement: ListArrangement,
): void {
  if (!store || !accountId) return;
  try {
    store.setItem(arrangementKey(accountId, collectionId), JSON.stringify(arrangement));
  } catch {
    // A browser that refuses storage keeps the arrangement for as long as the page is open.
  }
}

/** A field toggled on or off, the columns kept in their one order. */
export function toggleField(fields: readonly ListField[], field: ListField): readonly ListField[] {
  const next = fields.includes(field) ? fields.filter((each) => each !== field) : [...fields, field];
  return [
    ...LIST_FIELDS.filter((each) => next.includes(each)),
    ...next.filter((each) => each.startsWith('cf.')),
    ...next.filter((each) => each.startsWith('sum.')),
    ...(['earliest', 'latest'] as const).filter((each) => next.includes(each)),
  ];
}

/** One figure the list's read asks of what lies below each entry (`rollup`). */
export interface RollupAsked {
  readonly function: 'SUM' | 'MIN' | 'MAX';
  readonly field: string;
}

/** The server answers at most four figures a read. */
const ROLLUPS_PER_READ = 4;

/** A figure as the answer keys it: `SUM:custom_fields.points`. */
export const rollupName = (rollup: RollupAsked): string => `${rollup.function}:${rollup.field}`;

/**
 * The figures a list's read asks: each rolled-up column's, and - grouped by the parent or a level
 * above - the head's sum of each number shown and the span of the due dates shown (#s6 a), in the
 * order the columns stand, at most four. `numbers` are the keys that can be added up.
 */
export function rollupsAsked(fields: readonly ListField[], grouping: ListGrouping, numbers: readonly string[]): readonly RollupAsked[] {
  const headed = isParentGrouping(grouping);
  const asked: RollupAsked[] = [];
  const ask = (rollup: RollupAsked) => {
    if (!asked.some((each) => rollupName(each) === rollupName(rollup))) asked.push(rollup);
  };
  for (const field of fields) {
    const key = field.startsWith('sum.') ? field.slice(4) : headed && field.startsWith('cf.') ? field.slice(3) : undefined;
    if (key !== undefined && numbers.includes(key)) ask({ function: 'SUM', field: `custom_fields.${key}` });
    if (field === 'earliest' || (headed && field === 'due')) ask({ function: 'MIN', field: 'due_at' });
    if (field === 'latest' || (headed && field === 'due')) ask({ function: 'MAX', field: 'due_at' });
  }
  return asked.slice(0, ROLLUPS_PER_READ);
}

/** One group of a list: its key (null for the entries without the value), and what it holds. */
export interface ListGroup<T> {
  readonly key: string | null;
  readonly rows: readonly T[];
}

/**
 * The top level in groups (L4), each top-level row with what is open under it.
 *
 * `rows` is the flattened list; a block is a top-level row and the rows after it at a greater
 * depth. A block goes to the group of its top-level row's key; the groups come in `order`, the
 * entries without the value last. What is done goes where `done` says: its own group at the end
 * (key `'done'`), nowhere, or where it stands.
 */
export function groupRows<T>(
  rows: readonly T[],
  options: {
    readonly depthOf: (row: T) => number;
    readonly keyOf: (row: T) => string | null;
    readonly isDone: (row: T) => boolean;
    readonly order: readonly string[];
    readonly done: DonePlacement;
    readonly grouping: ListGrouping;
  },
): { readonly groups: readonly ListGroup<T>[]; readonly done: readonly T[] } {
  const blocks: T[][] = [];
  for (const row of rows) {
    if (options.depthOf(row) === 0 || blocks.length === 0) blocks.push([row]);
    else blocks[blocks.length - 1]!.push(row);
  }

  const done: T[] = [];
  const open: T[][] = [];
  for (const block of blocks) {
    if (options.done !== 'inline' && options.isDone(block[0]!)) {
      if (options.done === 'bottom') done.push(...block);
    } else {
      open.push(block);
    }
  }

  if (options.grouping === 'none') return { groups: [{ key: null, rows: open.flat() }], done };

  const byKey = new Map<string | null, T[]>();
  for (const block of open) {
    const key = options.keyOf(block[0]!);
    byKey.set(key, [...(byKey.get(key) ?? []), ...block]);
  }
  const keys = [...byKey.keys()];
  const ordered = [
    ...options.order.filter((key) => byKey.has(key)),
    ...keys.filter((key): key is string => key !== null && !options.order.includes(key)),
    ...(byKey.has(null) ? [null] : []),
  ];
  return { groups: ordered.map((key) => ({ key, rows: byKey.get(key) ?? [] })), done };
}

/** The due bands a list groups by: what is late, today, this week, later, and without a date. */
export type DueBand = 'overdue' | 'today' | 'week' | 'later';
export const DUE_BANDS: readonly DueBand[] = ['overdue', 'today', 'week', 'later'];

/** Which band a due instant falls in, read against the reader's day (`today` and `weekEnd` as YYYY-MM-DD there). */
export function dueBandOf(dueDay: string | undefined, today: string, weekEnd: string): DueBand | null {
  if (!dueDay) return null;
  if (dueDay < today) return 'overdue';
  if (dueDay === today) return 'today';
  if (dueDay <= weekEnd) return 'week';
  return 'later';
}
