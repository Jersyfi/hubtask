// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Votes and the timer as the screen shows them (`specification-client.md` §2.1): read from the
 * live document's `Facilitation`, never from the saved scene. An anonymous vote keeps this
 * device's voter key under the vote's identifier, so a reload votes as the same person.
 */

import { untrack } from 'svelte';
import { elementId, type Facilitation } from '@hubtask/whiteboard';

import { announcer } from '../../announce.svelte.ts';
import { actor } from '../../data/account.svelte.ts';
import { voterKey } from '../../data/whiteboards.svelte.ts';
import { t } from '../../i18n/i18n.svelte.ts';

/** How often a running timer is read again, in milliseconds. */
const TICK = 250;

export class SessionState {
  readonly session: Facilitation;
  voting = $state<Facilitation['voting']>();
  results = $state<ReturnType<Facilitation['results']>>({ counts: new Map(), voters: 0 });
  timer = $state<Facilitation['timer']>();
  now = $state(Date.now());
  /** The session pane's choices for the next vote and timer. */
  votesPerPerson = $state('3');
  isAnonymous = $state(false);
  /** Each person sees only their own votes until the vote ends: on by default (§10.2). */
  isShownAtEnd = $state(true);
  timerMinutes = $state('5');
  readonly #minted = new Map<string, string>();
  #wasRunning = false;

  /** Made while a component starts: the timer's reading runs while it stands. */
  constructor(session: Facilitation) {
    this.session = session;
    this.changed();
    $effect(() => {
      if (!this.timer?.endsAt) return;
      const every = setInterval(() => (this.now = Date.now()), TICK);
      return () => clearInterval(every);
    });
    $effect(() => {
      const running = this.remaining?.running ?? false;
      untrack(() => {
        if (this.#wasRunning && !running && this.timer?.endsAt !== undefined) announcer.say(t('app.whiteboards.time_up'));
        this.#wasRunning = running;
      });
    });
  }

  /** Reads the vote and the timer again after the live document changed them. */
  changed = (): void => {
    this.voting = this.session.voting;
    this.results = this.session.results();
    this.timer = this.session.timer;
  };

  get myVotes(): string[] {
    return this.voting ? (void this.results, this.session.votesOf(this.myKey())) : [];
  }

  get votesLeft(): number {
    return this.voting ? Math.max(0, this.voting.perPerson - this.myVotes.length) : 0;
  }

  get remaining(): ReturnType<Facilitation['remaining']> {
    return this.timer ? this.session.remaining(this.now) : undefined;
  }

  /** Who this device votes as: the account, or in an anonymous vote a key minted once and kept. */
  myKey(): string {
    const current = this.voting;
    const account = actor.account?.id ?? '';
    if (!current) return account;
    let kept = this.#minted.get(current.id);
    if (current.anonymous && !kept) {
      try { kept = localStorage.getItem(`hubtask.board.voter.${current.id}`) ?? undefined; } catch { kept = undefined; }
    }
    const key = voterKey(current.anonymous, account, () => crypto.randomUUID(), kept);
    if (current.anonymous && key !== kept) {
      this.#minted.set(current.id, key);
      try { localStorage.setItem(`hubtask.board.voter.${current.id}`, key); } catch { /* a private window keeps the key for this visit only */ }
    }
    return key;
  }

  vote(id: string): void {
    if (this.session.vote(this.myKey(), id)) announcer.say(t('app.whiteboards.voted', { remaining: String(Math.max(0, this.votesLeft - 1)) }));
    else announcer.say(t('app.whiteboards.no_votes_left'));
  }

  unvote(id: string): void {
    if (this.session.unvote(this.myKey(), id)) announcer.say(t('app.whiteboards.unvoted'));
  }

  startVoting(): void {
    this.session.startVoting({ id: elementId(), perPerson: Number(this.votesPerPerson), anonymous: this.isAnonymous, shownAtEnd: this.isShownAtEnd, startedBy: actor.account?.id ?? '' });
    announcer.say(t('app.whiteboards.voting_started'));
  }

  addMinute(): void {
    this.session.extendTimer(60_000, Date.now());
  }
}
