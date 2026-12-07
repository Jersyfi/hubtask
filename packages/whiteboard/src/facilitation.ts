// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Facilitation on a board (research §4.2): a voting session and a timer every participant sees.
 * Both live in the board's live document beside its objects - the `facilitation` map - so they
 * reach everyone drawing at once and stay out of the scene the board saves.
 *
 * **Votes.** A session gives each person a number of votes to spread over the objects, several on
 * one if they like. A person's votes are kept under a voter key: their account in an open session,
 * a key their device minted in an anonymous one, so the document never names who voted what. Each
 * vote is a key of its own (`session:voter#vote`), so two devices of one voter voting at once
 * keep both; the votes past the voter's number, given at once, are not counted. A board that kept
 * a voter's votes as one list (`session:voter`) is still read.
 *
 * **Votes shown at the end** (`specification-client.md` §10.2): while such a vote runs each device
 * draws only its own votes on the objects; everyone's appear once it ends. The votes are in the
 * document every participant holds, so this is the screen's courtesy, as private mode is.
 *
 * **The timer** keeps when it ends (or, paused, what was left), not a ticking number, so every
 * device counts down by its own clock.
 *
 * **Private mode** (§10.2) is `private` in the map while it is on: who switched it on and when.
 * The objects put meanwhile carry `covered` in their own map (`Board.add`); *Reveal* takes every
 * cover off and ends it in one change.
 */

import * as Y from 'yjs';

import type { Board } from './scene.ts';

export interface Voting {
  id: string;
  /** Votes each person may give. */
  perPerson: number;
  anonymous: boolean;
  open: boolean;
  startedBy: string;
  /** Each person sees only their own votes until the vote ends. */
  shownAtEnd: boolean;
}

/** Private mode while it is on: who switched it on, and when (epoch ms). */
export interface Private {
  by: string;
  since: number;
}

export interface Timer {
  /** Milliseconds since the epoch the timer ends at, while it runs. */
  endsAt?: number;
  /** Milliseconds left, while it is paused. */
  left?: number;
  /** What it was started with, in milliseconds. */
  length: number;
}

export const MAX_VOTES_PER_PERSON = 20;
export const MAX_TIMER = 4 * 60 * 60 * 1000;

/** One vote: the key it is kept under, the object, and its place in a voter's list if listed. */
interface Ballot {
  key: string;
  elementId: string;
  listed?: number;
}

/** The live document's map of the session: the vote's state, the timer, private mode. */
const SESSION = 'facilitation';

/**
 * The origin of *Reveal*'s change: nobody's to undo. Undone, it would cover every note again for
 * everyone while private mode stays ended.
 */
const REVEALED = Symbol('revealed');

/** The origin of private mode's start: the old covers it takes off are nobody's to undo either. */
const STARTED = Symbol('started');

/** Whether private mode is on in a board's live document: a cover counts only while it is (§10.2). */
export function isPrivateOn(doc: Y.Doc): boolean {
  const raw = doc.getMap(SESSION).get('private') as { on?: unknown } | undefined;
  return raw?.on === true;
}

/** A board's voting session and timer in its live document. */
export class Facilitation {
  readonly #map: Y.Map<unknown>;
  readonly #votes: Y.Map<string[] | string>;

  constructor(doc: Y.Doc) {
    this.#map = doc.getMap(SESSION);
    this.#votes = doc.getMap<string[] | string>('votes');
  }

  get voting(): Voting | undefined {
    const raw = this.#map.get('voting') as Partial<Voting> | undefined;
    if (!raw || typeof raw.id !== 'string') return undefined;
    return { id: raw.id, perPerson: Number(raw.perPerson ?? 3), anonymous: raw.anonymous === true, open: raw.open === true, startedBy: String(raw.startedBy ?? ''), shownAtEnd: raw.shownAtEnd === true };
  }

  /** Starts a new session; the votes of an earlier one are cleared. */
  startVoting(session: Omit<Voting, 'open'>): void {
    const perPerson = Math.max(1, Math.min(MAX_VOTES_PER_PERSON, Math.round(session.perPerson)));
    this.#map.doc?.transact(() => {
      this.#votes.clear();
      this.#map.set('voting', { ...session, perPerson, open: true });
    });
  }

  /** Ends the session; its results stay until the next one starts or they are cleared. */
  endVoting(): void {
    const voting = this.voting;
    if (voting) this.#map.set('voting', { ...voting, open: false });
  }

  clearVoting(): void {
    this.#map.doc?.transact(() => {
      this.#votes.clear();
      this.#map.delete('voting');
    });
  }

  /** The objects a voter gave their votes to, one entry per vote. */
  votesOf(voter: string): string[] {
    const voting = this.voting;
    return voting ? (this.#ballots(voting).get(voter) ?? []).map((b) => b.elementId) : [];
  }

  /** Gives one vote to an object; refused once the voter has none left or the session is closed. */
  vote(voter: string, elementId: string): boolean {
    const voting = this.voting;
    if (!voting?.open) return false;
    if (this.votesOf(voter).length >= voting.perPerson) return false;
    this.#votes.set(`${voting.id}:${voter}#${globalThis.crypto.randomUUID()}`, elementId);
    return true;
  }

  /** Takes one of the voter's votes back from an object. */
  unvote(voter: string, elementId: string): boolean {
    const voting = this.voting;
    if (!voting?.open) return false;
    const ballot = [...(this.#ballots(voting).get(voter) ?? [])].reverse().find((b) => b.elementId === elementId);
    if (!ballot) return false;
    if (ballot.listed === undefined) {
      this.#votes.delete(ballot.key);
      return true;
    }
    const kept = [...((this.#votes.get(ballot.key) as string[] | undefined) ?? [])];
    kept.splice(ballot.listed, 1);
    this.#votes.set(ballot.key, kept);
    return true;
  }

  /**
   * The counts this voter's device draws on the objects, and whether they are the voter's own:
   * while a vote shown at the end runs, only theirs; otherwise everyone's.
   */
  shownTo(voter: string): { counts: Map<string, number>; isOwn: boolean } {
    const voting = this.voting;
    if (!voting?.open || !voting.shownAtEnd) return { counts: this.results().counts, isOwn: false };
    const counts = new Map<string, number>();
    for (const id of this.votesOf(voter)) counts.set(id, (counts.get(id) ?? 0) + 1);
    return { counts, isOwn: true };
  }

  /** The votes each object got, most first; and how many people voted. */
  results(): { counts: Map<string, number>; voters: number } {
    const voting = this.voting;
    const counts = new Map<string, number>();
    let voters = 0;
    if (!voting) return { counts, voters };
    for (const ballots of this.#ballots(voting).values()) {
      if (ballots.length === 0) continue;
      voters += 1;
      for (const { elementId } of ballots) counts.set(elementId, (counts.get(elementId) ?? 0) + 1);
    }
    return { counts: new Map([...counts].sort((a, b) => b[1] - a[1])), voters };
  }

  /**
   * The session's votes by voter, in one order on every device - the listed ones first, then by
   * key - and at most the voter's number: votes given at once past it are not counted.
   */
  #ballots(voting: Voting): Map<string, Ballot[]> {
    const prefix = `${voting.id}:`;
    const byVoter = new Map<string, Ballot[]>();
    const add = (voter: string, ballot: Ballot) => {
      const list = byVoter.get(voter) ?? [];
      list.push(ballot);
      byVoter.set(voter, list);
    };
    const keys = [...this.#votes.keys()].filter((key) => key.startsWith(prefix)).sort();
    for (const key of keys) {
      const value = this.#votes.get(key);
      const rest = key.slice(prefix.length);
      const mark = rest.indexOf('#');
      if (Array.isArray(value) && mark < 0) {
        value.forEach((elementId, listed) => add(rest, { key, elementId, listed }));
      } else if (typeof value === 'string' && mark > 0) {
        add(rest.slice(0, mark), { key, elementId: value });
      }
    }
    for (const [voter, list] of byVoter) {
      byVoter.set(voter, [...list.filter((b) => b.listed !== undefined), ...list.filter((b) => b.listed === undefined)].slice(0, voting.perPerson));
    }
    return byVoter;
  }

  get timer(): Timer | undefined {
    const raw = this.#map.get('timer') as Partial<Timer> | undefined;
    if (!raw || typeof raw.length !== 'number') return undefined;
    return { length: raw.length, ...(typeof raw.endsAt === 'number' ? { endsAt: raw.endsAt } : {}), ...(typeof raw.left === 'number' ? { left: raw.left } : {}) };
  }

  startTimer(length: number, now: number): void {
    const bounded = Math.max(1000, Math.min(MAX_TIMER, Math.round(length)));
    this.#map.set('timer', { length: bounded, endsAt: now + bounded });
  }

  pauseTimer(now: number): void {
    const timer = this.timer;
    if (timer?.endsAt !== undefined) this.#map.set('timer', { length: timer.length, left: Math.max(0, timer.endsAt - now) });
  }

  resumeTimer(now: number): void {
    const timer = this.timer;
    if (timer?.left !== undefined) this.#map.set('timer', { length: timer.length, endsAt: now + timer.left });
  }

  /** One more stretch for the timer, running or paused; a timer that ran out starts again with it. */
  extendTimer(by: number, now: number): void {
    const timer = this.timer;
    if (!timer) return;
    const add = Math.max(0, Math.round(by));
    const length = Math.min(MAX_TIMER, timer.length + add);
    if (timer.endsAt !== undefined) this.#map.set('timer', { length, endsAt: Math.min(now + MAX_TIMER, Math.max(timer.endsAt, now) + add) });
    else this.#map.set('timer', { length, left: Math.min(MAX_TIMER, (timer.left ?? 0) + add) });
  }

  stopTimer(): void {
    this.#map.delete('timer');
  }

  /** What the timer shows at an instant: milliseconds left, and whether it runs. */
  remaining(now: number): { left: number; running: boolean } | undefined {
    const timer = this.timer;
    if (!timer) return undefined;
    if (timer.endsAt !== undefined) return { left: Math.max(0, timer.endsAt - now), running: timer.endsAt > now };
    return { left: timer.left ?? 0, running: false };
  }

  get private(): Private | undefined {
    const raw = this.#map.get('private') as Partial<Private> & { on?: unknown } | undefined;
    if (!raw || !this.#map.doc || !isPrivateOn(this.#map.doc)) return undefined;
    return { by: String(raw.by ?? ''), since: Number(raw.since ?? 0) };
  }

  /**
   * Switches private mode on: the objects put from now on are covered for all but their maker. A
   * cover that counts for nothing comes off in the same change, so it never counts: one on a note
   * put, or brought back by an undo, a redo or a restore, on a device that had not yet received
   * another person's *Reveal* - its words everyone has read since.
   */
  startPrivate(board: Board, by: string, now: number): void {
    const start = () => {
      board.uncoverAll();
      this.#map.set('private', { on: true, by, since: now });
    };
    if (this.#map.doc) this.#map.doc.transact(start, STARTED);
    else start();
  }

  /**
   * Switches private mode on where it is off, for a cover that a restore, an undo or a redo puts on
   * the board (§10.2): written in the caller's change, so the cover counts from the change that
   * brings it. No cover comes off, unlike `startPrivate`: these are the ones to count.
   */
  holdPrivate(by: string, now: number): void {
    if (!this.#map.doc || !isPrivateOn(this.#map.doc)) this.#map.set('private', { on: true, by, since: now });
  }

  /**
   * Takes every object's cover off and ends private mode, in one change everyone sees at once and
   * nobody undoes.
   */
  reveal(board: Board): void {
    this.#map.doc?.transact(() => {
      board.uncoverAll();
      this.#map.delete('private');
    }, REVEALED);
  }

  /** Tells `changed` of each change, and whether this device made it (`isOwn`) or it arrived. */
  observe(changed: (isOwn: boolean) => void): () => void {
    const handler = (_: unknown, transaction: Y.Transaction) => changed(transaction.local);
    this.#map.observe(handler);
    this.#votes.observe(handler);
    return () => {
      this.#map.unobserve(handler);
      this.#votes.unobserve(handler);
    };
  }
}
