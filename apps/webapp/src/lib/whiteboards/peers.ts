// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Who else is on a board (UC-CNV-05 check 3): the others' awareness states read as people with a
// name, a cursor and the middle of their view, and the view of the one being followed.

import type { Point, Viewport } from '@hubtask/whiteboard';

/** The middle of a person's view and its zoom: what a follower centres on. */
export interface PeerView { x: number; y: number; zoom: number }

export interface Peer {
  id: number;
  /** The account this view belongs to (§3.7): one person's tabs and devices share it (D-22). */
  account?: string;
  name: string;
  cursor?: Point;
  view?: PeerView;
  writes: boolean;
  /** How often this person asked everyone to them (*Bring everyone to me*, §10.4). */
  summon?: number;
  /** How often this person revealed every covered note (*Reveal*, §10.2). */
  reveal?: number;
  /** How often this person brought a version back, and the last one's time (D-28). */
  restore?: { seq: number; at: string; version?: number };
  /** The frame this person presents (§10.3), and their pointer's trail: x and y pairs, oldest first (§10.5). */
  presenting?: string;
  trail?: number[];
}

/** The most a trail holds: 24 positions, as x and y (§3.7). */
export const TRAIL_NUMBERS = 48;

/** The longest account id read from another client's awareness (§3.7). */
const ACCOUNT_LENGTH = 64;
/** The longest time of a version brought back read from another client's awareness (§3.7). */
const RESTORE_AT_LENGTH = 40;

/**
 * The others on the board, the reader's own state left out. A state without a name reads as
 * `someone`, so a person is never listed blank.
 */
export function peersOf(states: Map<number, unknown>, self: number, someone: string): Peer[] {
  const out: Peer[] = [];
  states.forEach((state, id) => {
    if (id === self || !state) return;
    const s = state as { account?: unknown; name?: unknown; cursor?: Point; view?: PeerView; writes?: unknown; summon?: { seq?: unknown }; reveal?: { seq?: unknown }; restore?: { seq?: unknown; at?: unknown; version?: unknown }; presenting?: { frame?: unknown }; trail?: unknown };
    const summon = typeof s.summon?.seq === 'number' ? s.summon.seq : undefined;
    const reveal = typeof s.reveal?.seq === 'number' ? s.reveal.seq : undefined;
    const restore = typeof s.restore?.seq === 'number' && typeof s.restore.at === 'string' && s.restore.at.length <= RESTORE_AT_LENGTH ? { seq: s.restore.seq, at: s.restore.at, ...(Number.isInteger(s.restore.version) ? { version: s.restore.version as number } : {}) } : undefined;
    const presenting = typeof s.presenting?.frame === 'string' ? s.presenting.frame : undefined;
    // Another client's trail is read only as pairs of numbers within the bound: anything else draws nothing.
    const trail = Array.isArray(s.trail) && s.trail.length <= TRAIL_NUMBERS && s.trail.length % 2 === 0 && s.trail.every((n) => typeof n === 'number' && Number.isFinite(n)) ? (s.trail as number[]) : undefined;
    const account = typeof s.account === 'string' && s.account !== '' && s.account.length <= ACCOUNT_LENGTH ? s.account : undefined;
    out.push({
      id, ...(account !== undefined ? { account } : {}), name: typeof s.name === 'string' && s.name ? s.name : someone, cursor: s.cursor, view: s.view, writes: typeof s.writes === 'number' && s.writes >= 2,
      ...(summon !== undefined ? { summon } : {}), ...(reveal !== undefined ? { reveal } : {}), ...(restore !== undefined ? { restore } : {}), ...(presenting !== undefined ? { presenting } : {}), ...(trail && trail.length > 0 ? { trail } : {}),
    });
  });
  return out;
}

/**
 * One person on the board however many tabs or devices they have open (D-22): the views of one
 * account, or a view that names no account by itself. Named by their newest view.
 */
export interface Person {
  /** The account, or `client:<id>` for a view without one. */
  key: string;
  account?: string;
  name: string;
  /** Whether any of their views may write. */
  writes: boolean;
  /** Their views, the one that moved last first. */
  views: Peer[];
}

/** Whose a view is: its account, else the view itself. */
export function personKey(peer: Pick<Peer, 'id' | 'account'>): string {
  return peer.account ?? `client:${peer.id}`;
}

/**
 * The people behind the others' views, each once, in the order they were first listed; this
 * person's own other tabs left out. `movedAt` says when a view last moved: a person is named by,
 * and followed to, the view that moved last. A merge by name would join two people of one name.
 */
export function peopleOf(peers: readonly Peer[], ownAccount: string | undefined, movedAt: (id: number) => number = () => 0): Person[] {
  const byKey = new Map<string, Peer[]>();
  for (const peer of peers) {
    if (ownAccount !== undefined && peer.account === ownAccount) continue;
    const key = personKey(peer);
    byKey.set(key, [...(byKey.get(key) ?? []), peer]);
  }
  return [...byKey].map(([key, views]) => {
    const newest = [...views].sort((a, b) => movedAt(b.id) - movedAt(a.id));
    const first = newest[0] as Peer;
    return { key, ...(first.account !== undefined ? { account: first.account } : {}), name: first.name, writes: views.some((view) => view.writes), views: newest };
  });
}

/**
 * The views of other people: one's own other tabs and devices are left out (D-22), so they draw no
 * pointer and no face. Their call still brings this view, as `broughtTo` reads every view. Before one's account is known every view is another's.
 */
export function othersOf(peers: readonly Peer[], ownAccount: string | undefined): Peer[] {
  return ownAccount === undefined ? [...peers] : peers.filter((peer) => peer.account !== ownAccount);
}

/**
 * The other people's views that started presenting since last seen (`startedPresenting`): each
 * is said once. One's own other view's start is neither said nor followed (D-22; D-21 adds no
 * request to follow). `ownAccount` is undefined while the account is read: no view can be told
 * apart, so nothing starts and `seen` stays as it was. It is null once the read ended without
 * one: every view is then another's, as `othersOf` draws it, one's own other view included.
 */
export function presentingStarts(peers: readonly Peer[], ownAccount: string | null | undefined, seen: Set<number>): Peer[] {
  if (ownAccount === undefined) return [];
  return startedPresenting(peers, seen).filter((peer) => peer.account !== ownAccount);
}

/** The views whose trail is drawn: the others' and, while it is followed, one's own other view (D-22). */
export function trailedOf(others: readonly Peer[], followed: Peer | undefined, ownAccount: string | undefined): Peer[] {
  return followed && ownAccount !== undefined && followed.account === ownAccount ? [...others, followed] : [...others];
}

/** The view a person is followed to: one that presents, else the one that moved last and said where it looks. */
export function followedView(person: Person): Peer | undefined {
  return person.views.find((view) => view.presenting !== undefined && view.view) ?? person.views.find((view) => view.view) ?? person.views[0];
}

/**
 * Why following a person ends as the others change, or undefined while it goes on: they left the
 * board, or a follow begun while they presented outlived the presentation (UC-CNV-05 check 3).
 * `heard` is false while this device has not heard from the board since its own connection
 * dropped: the others are gone from its awareness, not from the board, so nobody has left.
 */
export function followEnds(person: Pick<Person, 'views'> | undefined, begunPresenting: boolean, heard = true): 'left' | 'presenting_ended' | undefined {
  if (!person) return heard ? 'left' : undefined;
  return begunPresenting && !person.views.some((view) => view.presenting !== undefined) ? 'presenting_ended' : undefined;
}

/**
 * The name the follow bar shows: the person followed while heard, the last name heard while the
 * follow is held unheard, none once it ended.
 */
export function followShown(followedName: string | undefined, following: string | undefined, lastName: string): string | undefined {
  return following === undefined ? undefined : followedName ?? lastName;
}

/**
 * Whether a removal by the awareness timeout says nothing of the person: the library judges by the
 * wall clock, so after a sleep or a clock set forward it removes everyone. On the monotonic clock,
 * this device then heard no message for the timeout, or heard a removed view within it.
 */
export function timedOutUnheard(now: number, lastMessage: number, lastOfRemoved: readonly (number | undefined)[], timeout: number): boolean {
  return now - lastMessage >= timeout || lastOfRemoved.some((at) => at !== undefined && now - at < timeout);
}

/** The person who presents (§10.3): the first whose view says which frame it shows (D-21). */
export function presenterOf(people: readonly Person[]): Person | undefined {
  return people.find((person) => person.views.some((view) => view.presenting !== undefined));
}

/**
 * The views that started presenting since they were last seen: each start is said once. `seen`
 * holds the views seen presenting, and forgets one that stops or leaves, so its next start is said again.
 */
export function startedPresenting(peers: readonly Peer[], seen: Set<number>): Peer[] {
  const started = peers.filter((peer) => peer.presenting !== undefined && !seen.has(peer.id));
  for (const id of seen) if (!peers.some((peer) => peer.id === id && peer.presenting !== undefined)) seen.delete(id);
  for (const peer of started) seen.add(peer.id);
  return started;
}

/**
 * The follower's viewport centred where the followed person looks, at their zoom; undefined
 * where they have said nothing of their view yet.
 */
export function followedViewport(
  peers: Peer[], following: number | undefined, size: { width: number; height: number },
): { x: number; y: number; zoom: number } | undefined {
  const leader = following === undefined ? undefined : peers.find((p) => p.id === following);
  if (!leader?.view) return undefined;
  const zoom = leader.view.zoom;
  return { zoom, x: leader.view.x - size.width / zoom / 2, y: leader.view.y - size.height / zoom / 2 };
}

/** What this device tells of its view: the board point at its middle, and its zoom. */
export function viewCentre(view: Viewport): PeerView {
  return { x: view.x + view.width / view.zoom / 2, y: view.y + view.height / view.zoom / 2, zoom: view.zoom };
}

/**
 * This device's awareness after one telling: the state it held with the view, and the cursor and
 * the trail where given, so one telling is one message to the others. An empty trail is no trail.
 */
export function toldState(state: Readonly<Record<string, unknown>> | null, view: PeerView, cursor?: Point, trail?: readonly number[]): Record<string, unknown> {
  const next: Record<string, unknown> = { ...(state ?? {}), view };
  if (cursor) next.cursor = { x: Math.round(cursor.x), y: Math.round(cursor.y) };
  if (trail) next.trail = trail.length > 0 ? [...trail] : undefined;
  return next;
}

/**
 * The writer whose count rose since it was last seen; `seen` keeps each person's last count. A
 * count first seen is only noted: one who comes after the act is not told of it. A reader's count
 * tells nothing. The highest count seen is kept, so an act that comes back with its person's state
 * after a gap tells nothing again.
 */
function risen(peers: readonly Peer[], seen: Map<number, number>, count: (peer: Peer) => number | undefined): Peer | undefined {
  let by: Peer | undefined;
  for (const peer of peers) {
    const now = count(peer) ?? 0;
    const was = seen.get(peer.id);
    seen.set(peer.id, Math.max(was ?? 0, now));
    if (was !== undefined && now > was && peer.writes) by = peer;
  }
  return by;
}

/** The writer whose *Bring everyone to me* rose since it was last seen (§10.4), whom this device then follows. */
export function summoner(peers: readonly Peer[], seen: Map<number, number>): Peer | undefined {
  return risen(peers, seen, (peer) => peer.summon);
}

/**
 * The writer whose *Reveal* rose since it was last seen (§10.2), which this device then says. The
 * document carries the Reveal itself; its replay at opening is no news, so a page that comes
 * later says nothing and a page that was there says it once.
 */
export function revealer(peers: readonly Peer[], seen: Map<number, number>): Peer | undefined {
  return risen(peers, seen, (peer) => peer.reveal);
}

/**
 * The version a restore brought back, among those listed: the one the restorer names by
 * `version`; from a restorer of an earlier release, which names none, the one of its moment.
 */
export function restoredVersion<V extends { readonly seq: number; readonly created_at: string }>(restore: { readonly at: string; readonly version?: number }, versions: readonly V[]): V | undefined {
  return restore.version !== undefined ? versions.find((each) => each.seq === restore.version) : versions.find((each) => each.created_at === restore.at);
}

/**
 * The writer who brought a version back since last seen (D-28), which this device then says once,
 * as a *Reveal* is said: one who comes later is not told.
 */
export function restorer(peers: readonly Peer[], seen: Map<number, number>): Peer | undefined {
  return risen(peers, seen, (peer) => peer.restore?.seq);
}

/**
 * Whom a call brings this device to: the `summoner`, unless this device presents, which no call
 * pulls from its own presentation (§10.4). The call is noted all the same, so it brings nobody
 * once presenting ends. Read over every view: a call from one's own other tab brings this one too (D-22).
 */
export function broughtTo(peers: readonly Peer[], seen: Map<number, number>, isPresenting: boolean): Peer | undefined {
  const caller = summoner(peers, seen);
  return isPresenting ? undefined : caller;
}

/** A person as the board's lines name them: the first word of their name, as the bar and a note's foot do. */
export function firstName(name: string): string {
  return name.trim().split(/\s+/u)[0] ?? name;
}

/** How long the trail behind the presenter's pointer reaches back, in milliseconds (§10.5). */
export const TRAIL_MS = 600;

/** A pointer position at a time. */
export interface TrailPoint { x: number; y: number; at: number }

/** The trail as it goes out: the positions of the last `TRAIL_MS`, at most 24, x and y as whole numbers, oldest first. */
export function trailOf(points: readonly TrailPoint[], now: number): number[] {
  return points.filter((p) => now - p.at <= TRAIL_MS).slice(-(TRAIL_NUMBERS / 2)).flatMap((p) => [Math.round(p.x), Math.round(p.y)]);
}

/**
 * The pointer positions kept when presenting turns from frame `was` to `frame`: all on the same
 * frame, none on another or once presenting ends. Another frame glides the board under a still
 * pointer, so no line may join the two.
 */
export function pointsOnTurn(points: readonly TrailPoint[], was: string | undefined, frame: string | undefined): TrailPoint[] {
  return frame !== undefined && frame === was ? [...points] : [];
}
