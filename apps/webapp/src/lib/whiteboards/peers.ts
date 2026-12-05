// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Who else is on a board (UC-CNV-05 check 3): the others' awareness states read as people with a
// name, a cursor and the middle of their view, and the view of the one being followed.

import type { Point, Viewport } from '@hubtask/whiteboard';

/** The middle of a person's view and its zoom: what a follower centres on. */
export interface PeerView { x: number; y: number; zoom: number }

export interface Peer {
  id: number;
  name: string;
  cursor?: Point;
  view?: PeerView;
  writes: boolean;
  /** How often this person asked everyone to them (*Bring everyone to me*, §10.4). */
  summon?: number;
  /** How often this person revealed every covered note (*Reveal*, §10.2). */
  reveal?: number;
  /** The frame this person presents (§10.3), and their pointer's trail: x and y pairs, oldest first (§10.5). */
  presenting?: string;
  trail?: number[];
}

/** The most a trail holds: 24 positions, as x and y (§3.7). */
export const TRAIL_NUMBERS = 48;

/**
 * The others on the board, the reader's own state left out. A state without a name reads as
 * `someone`, so a person is never listed blank.
 */
export function peersOf(states: Map<number, unknown>, self: number, someone: string): Peer[] {
  const out: Peer[] = [];
  states.forEach((state, id) => {
    if (id === self || !state) return;
    const s = state as { name?: unknown; cursor?: Point; view?: PeerView; writes?: unknown; summon?: { seq?: unknown }; reveal?: { seq?: unknown }; presenting?: { frame?: unknown }; trail?: unknown };
    const summon = typeof s.summon?.seq === 'number' ? s.summon.seq : undefined;
    const reveal = typeof s.reveal?.seq === 'number' ? s.reveal.seq : undefined;
    const presenting = typeof s.presenting?.frame === 'string' ? s.presenting.frame : undefined;
    // Another client's trail is read only as pairs of numbers within the bound: anything else draws nothing.
    const trail = Array.isArray(s.trail) && s.trail.length <= TRAIL_NUMBERS && s.trail.length % 2 === 0 && s.trail.every((n) => typeof n === 'number' && Number.isFinite(n)) ? (s.trail as number[]) : undefined;
    out.push({
      id, name: typeof s.name === 'string' && s.name ? s.name : someone, cursor: s.cursor, view: s.view, writes: s.writes === 2,
      ...(summon !== undefined ? { summon } : {}), ...(reveal !== undefined ? { reveal } : {}), ...(presenting !== undefined ? { presenting } : {}), ...(trail && trail.length > 0 ? { trail } : {}),
    });
  });
  return out;
}

/**
 * Who is followed after the others changed: nobody once that person has left the board.
 */
export function stillFollowing(peers: Peer[], following: number | undefined): number | undefined {
  return following !== undefined && peers.some((p) => p.id === following) ? following : undefined;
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
 * Whom a call brings this device to: the `summoner`, unless this device presents, which no call
 * pulls from its own presentation (§10.4). The call is noted all the same, so it brings nobody
 * once presenting ends.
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
