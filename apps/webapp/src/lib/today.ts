// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What *Today* draws, decided from what the reads answered (UC-WRK-34).
 *
 * Pure and tested, because the rules that matter are here and nowhere else:
 *
 * * **Where the day ends is the reader's.** An entry is due today when its date falls before the
 *   reader's next day begins - a timed date by the instant, an all-day date by the day it names in
 *   its own zone - and overdue as `data/due.ts` says, the one answer to it (UC-WRK-20 check 1).
 * * **Earlier, today, coming up.** Overdue entries keep a band of their own, but the band's word
 *   is a time and not a verdict: nothing on the page says what the person did not do (check 6).
 * * **A list is one tile, not its entries** (check 2). A collection whose figure is *open* is drawn
 *   as itself with its count, so its entries are left out of the bands.
 * * **A project shows its next due step** (check 3): a collection whose figure is *progress*.
 */

import type { Container, EntrySlaList, WorkItem } from '@hubtask/sync-engine';

import { dateIn, instantOf, todayIn } from './i18n/zone.ts';
import { isOverdue, nextDay } from './data/due.ts';

/** The three bands of what is on the reader, each soonest first as the server sorted them. */
export interface DayBands {
  /** Due before now: overdue, said as a time. */
  readonly earlier: readonly WorkItem[];
  /** Due before the reader's day ends, and not yet past. */
  readonly today: readonly WorkItem[];
  /** Due after today, or without a date. UC-WRK-20's *next*. */
  readonly later: readonly WorkItem[];
}

/**
 * What the first panel draws from: the open entries assigned to the reader, with a date or without
 * - an undated entry is on somebody as much as a dated one ("0 on you", concept §10), and waits
 * under *upcoming*. No `sort`: the contract's default for a search with no words is
 * `due_at ASC NULLS LAST` (ADR-0064), so the undated come last. `@me` is resolved on the server.
 */
export const MINE_QUERY = {
  filter: {
    op: 'AND',
    nodes: [
      { op: 'EQ', field: 'assignee_id', value: '@me' },
      { op: 'EQ', field: 'is_completed', value: false },
    ],
  },
  page: { size: 20 },
} as const;

/** Whether the entry falls due before the reader's next day begins. */
export function isDueByTonight(item: WorkItem, readerZone: string, now: number): boolean {
  if (item.completion?.is_completed || !item.due_at) return false;
  const today = todayIn(readerZone, now);
  if (item.due_date_only) {
    const day = dateIn(item.due_at, item.due_time_zone ?? readerZone);
    return day !== undefined && day <= today;
  }
  const tomorrow = instantOf(nextDay(today), undefined, readerZone);
  const at = Date.parse(item.due_at);
  return tomorrow !== undefined && !Number.isNaN(at) && at < Date.parse(tomorrow);
}

/**
 * The entries on the reader, split where their day divides them. An entry of a list is left out:
 * the list's tile stands for it (`isList`).
 */
export function bandsOf(
  items: readonly WorkItem[],
  readerZone: string,
  now: number,
  isList: (collectionId: string) => boolean,
): DayBands {
  const earlier: WorkItem[] = [];
  const today: WorkItem[] = [];
  const later: WorkItem[] = [];
  for (const item of items) {
    if (isList(item.collection_id)) continue;
    if (isOverdue(item, readerZone, now)) earlier.push(item);
    else if (isDueByTonight(item, readerZone, now)) today.push(item);
    else later.push(item);
  }
  return { earlier, today, later };
}

/** Whether a collection counts what is open: a list, drawn on *Today* as one tile. */
export function isListFigure(collection: Container): boolean {
  return collection.type === 'COLLECTION' && collection.figure?.kind === 'OPEN';
}

/** Whether a collection counts its progress: a project, drawn with its next due step. */
export function isProjectFigure(collection: Container): boolean {
  return collection.type === 'COLLECTION' && collection.figure?.kind === 'PROGRESS';
}

/**
 * The read of a project's next due step: its open entries with a date, at any level, soonest
 * first, one of them. `items:query` because it is anchored to the collection the tile names.
 */
export function nextStepQuery(collectionId: string) {
  return {
    scope: { container_id: collectionId, include_descendants: true },
    filter: {
      op: 'AND',
      nodes: [
        { op: 'EQ', field: 'is_completed', value: false },
        { op: 'NOT', nodes: [{ op: 'IS_NULL', field: 'due_at' }] },
      ],
    },
    sort: [{ field: 'due_at', dir: 'ASC' as const }],
    page: { size: 1 },
  };
}

/** The part of the day a greeting names, by the hour where the person is. */
export type DayPart = 'morning' | 'day' | 'evening';

/**
 * Morning from five, the day from eleven, the evening from six - read in the person's zone, not the
 * device's, so a person travelling is greeted by the day they live in.
 */
export function greetingOf(zone: string, now: number): DayPart {
  const hour = Number(new Intl.DateTimeFormat('en-GB', { hour: 'numeric', hourCycle: 'h23', timeZone: zone }).format(now));
  if (hour >= 5 && hour < 11) return 'morning';
  if (hour >= 11 && hour < 18) return 'day';
  return 'evening';
}

/** A band *Today* draws for a product (user-experience.md §3.3), in the order it is drawn. */
export type ProductBand = 'desk' | 'approvals' | 'agent_acts' | 'reviews' | 'time' | 'sprint';

/**
 * The product bands, each only where its module is on (UC-WRK-34 check 8): none while the modules
 * are unknown, because a band whose read the server refuses would be an error, not a day.
 * *Waiting for your yes* gathers three of them: approvals, agents' held acts and page reviews.
 * Approvals are Workflows', with or without the desk (UC-WRK-50 check 15).
 */
export function productBandsOf(modulesOn: readonly string[] | undefined): ProductBand[] {
  const on = new Set(modulesOn ?? []);
  return [
    ...(on.has('SERVICE_DESK') ? ['desk' as const] : []),
    ...(on.has('WORKFLOWS') ? ['approvals' as const] : []),
    ...(on.has('AGENTS') ? ['agent_acts' as const] : []),
    ...(on.has('KNOWLEDGE') ? ['reviews' as const] : []),
    ...(on.has('TIME') ? ['time' as const] : []),
    ...(on.has('PLANNING') ? ['sprint' as const] : []),
  ];
}

/**
 * *Needs your answer* at one hub (§3.3): the open entries on the reader, or on nobody yet in a
 * collection whose auto-assign policy names a group of the reader's (their groups' queue), whose
 * SLA target runs - `sla_due` is absent where none runs -, the one about to breach first. A hub at
 * a time, because the query needs a scope (api-guidelines.md, "Scope").
 */
export function deskAnswerQuery(hubId: string, size: number): Record<string, unknown> {
  return {
    scope: { container_id: hubId, include_descendants: true },
    filter: {
      op: 'AND',
      nodes: [
        { op: 'EQ', field: 'is_completed', value: false },
        // `@me` is resolved on the server: the client never names who is signed in.
        {
          op: 'OR',
          nodes: [
            { op: 'EQ', field: 'assignee_id', value: '@me' },
            { op: 'AND', nodes: [{ op: 'IS_NULL', field: 'assignee_id' }, { op: 'EQ', field: 'group_queue_of', value: '@me' }] },
          ],
        },
        { op: 'NOT', nodes: [{ op: 'IS_NULL', field: 'sla_due' }] },
      ],
    },
    sort: [{ field: 'sla_due', dir: 'ASC', nulls: 'LAST' }],
    page: { size },
  };
}

/**
 * The moment an entry's SLA is due, as the server sorts a queue by `sla_due`: the earliest due
 * moment of its goals that still run. None where no goal runs.
 */
export function runningDue(goals: EntrySlaList['data']): number | undefined {
  const due = goals.filter((goal) => goal.standing === 'RUNNING' && goal.due_at).map((goal) => Date.parse(goal.due_at as string));
  return due.length > 0 ? Math.min(...due) : undefined;
}

/**
 * *Needs your answer* across hubs (§3.3): each hub answers its own nearest first, so the hubs' rows
 * are merged by their due moments - an entry whose moment is not read yet keeps its place behind
 * those that are, in the order it came.
 */
export function nearestFirst<T extends { readonly id: string }>(rows: readonly T[], dueOf: Readonly<Record<string, number | undefined>>): T[] {
  const key = (row: T): number => dueOf[row.id] ?? Number.POSITIVE_INFINITY;
  return rows.map((row, index) => ({ row, index })).sort((a, b) => key(a.row) - key(b.row) || a.index - b.index).map(({ row }) => row);
}

/** The days a sprint has left, today among them: one on its last day, none after it. */
export function sprintDaysLeft(endOn: string, today: string): number {
  const days = (Date.parse(`${endOn}T00:00:00Z`) - Date.parse(`${today}T00:00:00Z`)) / 86_400_000;
  return Math.max(0, Math.round(days) + 1);
}

/**
 * The count *Waiting for your yes* carries in the sidebar (user-experience.md §2.1): the approvals,
 * the agents' held acts and the pages waiting for the reader's yes. Nothing while unknown or none,
 * so the row never says "0".
 */
export function todayRowCountOf(
  approvals: readonly { readonly state: string }[] | undefined,
  acts?: readonly { readonly status: string }[],
  approvalsHaveMore = false,
  reviews = 0,
): number | string | undefined {
  const count = (approvals?.filter((approval) => approval.state === 'PENDING').length ?? 0)
    + (acts?.filter((act) => act.status === 'PENDING').length ?? 0)
    + reviews;
  if (count === 0) return undefined;
  return approvalsHaveMore ? `${count}+` : count;
}

/** One held act on Today: whose agent, since when, and where it is decided. */
export interface HeldActRow {
  readonly id: string;
  readonly name: string;
  readonly at: string;
  /** An act that cannot be undone is approved where its preview is read, never from a row. */
  readonly mayApproveHere: boolean;
  readonly path: string | undefined;
}

/**
 * The agents' acts waiting for the reader (`GET /agent-requests` answers only those the reader
 * may decide), each leading to the agents' held acts narrowed to its agent (user-experience.md
 * §7.8) where the reader may decide it: their own agent's, or anybody's where they reach the
 * administration.
 */
export function heldActRows(
  acts: readonly { readonly id: string; readonly agent_id: string; readonly class: string; readonly status: string; readonly created_at: string }[] | undefined,
  agents: readonly { readonly id: string; readonly name: string; readonly owner_id: string | null }[],
  viewerId: string | undefined,
  isAdministrationReachable: boolean,
): HeldActRow[] {
  const byId = new Map(agents.map((agent) => [agent.id, agent]));
  return (acts ?? [])
    .filter((act) => act.status === 'PENDING')
    .map((act) => {
      const agent = byId.get(act.agent_id);
      const isOwn = agent !== undefined && viewerId !== undefined && agent.owner_id === viewerId;
      return {
        id: act.id,
        name: agent?.name ?? '',
        at: act.created_at,
        mayApproveHere: act.class === 'REVERSIBLE',
        path: isOwn || isAdministrationReachable ? `/agents?tab=requests&agent=${encodeURIComponent(act.agent_id)}` : undefined,
      };
    });
}

/** What *Time today* says: today's recorded minutes, the week's, and the timer while it runs. */
export interface TimeToday {
  readonly today: number;
  readonly week: number;
  readonly running: { readonly minutes: number; readonly entryId: string | null | undefined; readonly entryTitle?: string | undefined } | undefined;
}

/** Undefined until the week is read: a zero shown before then would be a figure nobody measured. */
export function timeTodayOf(
  week: { readonly minutes: number; readonly days: readonly { readonly day: string; readonly minutes: number }[] } | undefined,
  day: string,
  timer: { readonly running: boolean; readonly elapsed_minutes?: number; readonly entry_id?: string | null; readonly entry_title?: string } | undefined,
): TimeToday | undefined {
  if (!week) return undefined;
  return {
    today: week.days.find((each) => each.day === day)?.minutes ?? 0,
    week: week.minutes,
    running: timer?.running ? { minutes: timer.elapsed_minutes ?? 0, entryId: timer.entry_id, ...(timer.entry_title ? { entryTitle: timer.entry_title } : {}) } : undefined,
  };
}

/** The cards of Today's row (work-surface concept §6.1), in the product's own order. */
export const TODAY_CARDS = ['OVERDUE', 'DUE_TODAY', 'REPLY', 'TIME', 'APPROVALS'] as const;
/** The tiles over the full width, in the product's own order. */
export const TODAY_TILES = ['COLLECTIONS', 'NEWS', 'INBOX', 'RECENT'] as const;
export type TodayCard = (typeof TODAY_CARDS)[number];
export type TodayTile = (typeof TODAY_TILES)[number];
export type TodaySection = TodayCard | TodayTile;

/**
 * The cards this person's modules give (P-17): the day's two always, *needs your reply* with the
 * service desk, *time today* with time, *waits for your yes* where approvals, held acts or page
 * reviews can wait - the bands of `productBandsOf` it gathers.
 */
export function cardsOf(modulesOn: readonly string[] | undefined): TodayCard[] {
  const bands = productBandsOf(modulesOn);
  return TODAY_CARDS.filter((card) => {
    if (card === 'REPLY') return bands.includes('desk');
    if (card === 'TIME') return bands.includes('time');
    if (card === 'APPROVALS') return bands.includes('approvals') || bands.includes('agent_acts') || bands.includes('reviews');
    return true;
  });
}

/**
 * *Abschnitte* (E-17): the sections given here in the person's order - those named first, the
 * rest after in the product's order - and those hidden. A stored section not given here stays
 * absent either way: a role or a module decides first, the person's arrangement second.
 */
export function arrangeSections<T extends string>(
  given: readonly T[],
  order: readonly string[] | null | undefined,
  hidden: readonly string[] | null | undefined,
): { shown: T[]; hidden: T[] } {
  const named = order ?? [];
  const rank = (key: T) => {
    const at = named.indexOf(key);
    return at === -1 ? named.length + given.indexOf(key) : at;
  };
  const sorted = [...given].sort((a, b) => rank(a) - rank(b));
  const off = new Set(hidden ?? []);
  return { shown: sorted.filter((key) => !off.has(key)), hidden: sorted.filter((key) => off.has(key)) };
}

/** The whole order a move up (`-1`) or down (`1`) writes; at the edge it stays as it was. */
export function movedSection<T extends string>(all: readonly T[], order: readonly string[] | null | undefined, key: T, by: -1 | 1): T[] {
  const { shown, hidden } = arrangeSections(all, order, undefined);
  const list = [...shown, ...hidden];
  const at = list.indexOf(key);
  const to = at + by;
  if (at === -1 || to < 0 || to >= list.length) return list;
  [list[at], list[to]] = [list[to] as T, list[at] as T];
  return list;
}

/** The whole hidden list a switch writes: `key` added at the end or taken out. */
export function hiddenSections(list: readonly string[] | null | undefined, key: string, isHidden: boolean): string[] {
  const rest = (list ?? []).filter((each) => each !== key);
  return isHidden ? [...rest, key] : rest;
}

/** How many rows each of the two columns draws before its "all n" (§6.1). */
export const ROWS_PER_COLUMN = 8;

/** A column's rows: at most eight, and how many are held back. */
export function capped<T>(rows: readonly T[], size = ROWS_PER_COLUMN): { shown: T[]; rest: number } {
  return { shown: rows.slice(0, size), rest: Math.max(0, rows.length - size) };
}

/** *Dein Tag*'s rows: eight across the bands, the soonest band first, and how many wait behind. */
export function dayRows(bands: DayBands, size = ROWS_PER_COLUMN): DayBands & { rest: number } {
  let left = size;
  const take = (rows: readonly WorkItem[]) => {
    const out = rows.slice(0, Math.max(0, left));
    left -= out.length;
    return out;
  };
  const earlier = take(bands.earlier);
  const today = take(bands.today);
  const later = take(bands.later);
  const all = bands.earlier.length + bands.today.length + bands.later.length;
  return { earlier, today, later, rest: all - earlier.length - today.length - later.length };
}

/** How many of the day's entries are due at a time of day rather than on the day. */
export function timedCount(items: readonly WorkItem[]): number {
  return items.filter((item) => item.due_at && !item.due_date_only).length;
}

/** How many of the desk's entries are past the moment their running SLA was due. */
export function breachedCount(ids: readonly string[], dueOf: Readonly<Record<string, number | undefined>>, now: number): number {
  return ids.filter((id) => {
    const due = dueOf[id];
    return due !== undefined && due < now;
  }).length;
}
