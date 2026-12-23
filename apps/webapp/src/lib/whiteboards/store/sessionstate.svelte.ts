// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Votes, the timer and private mode as the screen shows them (`specification-client.md` §2.1,
 * §10): read from the live document's `Facilitation`, never from the saved scene. An anonymous vote
 * keeps this device's voter key under the vote's identifier, so a reload votes as the same person.
 * The timer's end is said and, unless this device turned it off, sounded (§10.6).
 */

import { untrack } from 'svelte';
import { elementId, type Board, type Facilitation } from '@hubtask/whiteboard';

import { announcer } from '../../announce.svelte.ts';
import { actor } from '../../data/account.svelte.ts';
import { voterKey } from '../../data/whiteboards.svelte.ts';
import { toast, type ToastHandle } from '../../frame/toasts.svelte.ts';
import { t } from '../../i18n/i18n.svelte.ts';
import { TimerSound, isSoundOn, keepSound, soundStorage } from './sound.ts';

/** How often a running timer is read again, in milliseconds. */
const TICK = 250;
/** How often a running timer's tones are put ahead again while the board is seen, in milliseconds. */
const RESCHEDULE_EVERY = 60_000;

/**
 * What the session reads of its board: whether the live document is in, whether the server's
 * hand-out of it has ended, and the saved scene's private mode; and where it tells the others of a
 * *Reveal*.
 */
export interface SessionBoard {
  isLive(): boolean;
  isHandedOut(): boolean;
  isSavedPrivate(): boolean;
  /** Whether the hub uses *Sessions*: where it does not, no vote and no timer is offered or shown (UC-CNV-05 check 5). */
  hasSessions(): boolean;
  revealed(): void;
}

export class SessionState {
  readonly session: Facilitation;
  voting = $state<Facilitation['voting']>();
  results = $state<ReturnType<Facilitation['results']>>({ counts: new Map(), voters: 0 });
  timer = $state<Facilitation['timer']>();
  /** Private mode while it is on (§10.2). */
  privacy = $state<Facilitation['private']>();
  /** The counts this device draws on the objects, and whether they are its person's own. */
  shown = $state<ReturnType<Facilitation['shownTo']>>({ counts: new Map(), isOwn: false });
  /** Whether this device plays the timer's sound. */
  isSoundOn = $state(isSoundOn(soundStorage()));
  readonly sound = new TimerSound();
  /** The end the tones are put at: the running timer's, none while muted. */
  readonly #soundEndsAt = $derived(this.isSoundOn ? this.timer?.endsAt : undefined);
  #scheduledAt = 0;
  now = $state(Date.now());
  /** The session pane's choices for the next vote and timer. */
  votesPerPerson = $state('3');
  isAnonymous = $state(false);
  /** Each person sees only their own votes until the vote ends: on by default (§10.2). */
  isShownAtEnd = $state(true);
  timerMinutes = $state('5');
  readonly #minted = new Map<string, string>();
  #wasRunning = false;
  readonly #board: SessionBoard;
  /** The message that a *Reveal* ended private mode: it closes once private mode is on again. */
  #revealedMessage: ToastHandle | undefined;

  /** Made while a component starts: the timer's reading runs while it stands. */
  constructor(session: Facilitation, board: SessionBoard) {
    this.session = session;
    this.#board = board;
    this.changed();
    // The account can arrive after the live document: the counts shown are this person's once it
    // does. The first run finds the account read just above and reads nothing again.
    let account = actor.account?.id;
    $effect(() => {
      const now = actor.account?.id;
      if (now === account) return;
      account = now;
      untrack(() => this.changed());
    });
    // The hub's options arrive after the live document, and may change while the board is open.
    let sessions = board.hasSessions();
    $effect(() => {
      const now = this.#board.hasSessions();
      if (now === sessions) return;
      sessions = now;
      untrack(() => this.changed());
    });
    // The tones are put ahead on the sound's clock whenever the end changes or the sound is muted (D-23).
    $effect(() => {
      const endsAt = this.#soundEndsAt;
      untrack(() => { this.sound.schedule(endsAt, Date.now()); this.#scheduledAt = Date.now(); });
    });
    $effect(() => {
      if (!this.timer?.endsAt) return;
      const every = setInterval(() => {
        this.now = Date.now();
        // Put ahead again now and then while seen, so the sound's clock and the wall clock cannot drift apart.
        if (document.visibilityState === 'visible' && this.now - this.#scheduledAt >= RESCHEDULE_EVERY) {
          this.#scheduledAt = this.now;
          this.sound.schedule(this.#soundEndsAt, this.now);
        }
      }, TICK);
      return () => clearInterval(every);
    });
    $effect(() => {
      const running = this.remaining?.running ?? false;
      untrack(() => {
        if (this.#wasRunning && !running && this.timer?.endsAt !== undefined) {
          announcer.say(t('app.whiteboards.time_up'));
          if (this.isSoundOn) this.sound.playUnlessScheduled(this.timer.endsAt);
        }
        this.#wasRunning = running;
      });
    });
  }

  /**
   * Reads the vote and the timer again after the live document changed them (`isOwn`: on this
   * device). Private mode switched on closes a standing "Revealed"; where it arrived from another
   * device after the server's hand-out, by a switch, a restore, an undo or a redo, it is said as
   * the switch says it to its maker (§10.2). The hand-out, which replays the board's log, is no news;
   * it ends with the server's `102` for a reader as for a writer, so a reader is told too.
   */
  changed = (isOwn = true): void => {
    const wasPrivate = this.privacy !== undefined;
    // Without *Sessions* a vote or a timer in the live document - started by a client of its own -
    // is neither shown nor answered (`known-traps.md`, whiteboard sessions).
    const hasSessions = this.#board.hasSessions();
    this.voting = hasSessions ? this.session.voting : undefined;
    this.results = hasSessions ? this.session.results() : { counts: new Map(), voters: 0 };
    this.timer = hasSessions ? this.session.timer : undefined;
    this.privacy = this.session.private;
    this.shown = hasSessions ? this.session.shownTo(this.myKey()) : { counts: new Map(), isOwn: false };
    if (wasPrivate || this.privacy === undefined) return;
    this.#revealedMessage?.dismiss();
    this.#revealedMessage = undefined;
    if (!isOwn && this.#board.isHandedOut()) toast.show({ text: t('app.whiteboards.private_started'), tone: 'info' });
  };

  /** Says that another person revealed (§10.2), as this person's own *Reveal* is said. */
  othersRevealed(): void {
    this.#revealedMessage = toast.show({ text: t('app.whiteboards.private_revealed') });
  }

  /**
   * Private mode as the bar and the pane show it: the live document's; before it arrives, the saved
   * scene's, where a cover means it was on (§10.2). The board takes no change then, so no *Reveal*.
   */
  get isPrivate(): boolean {
    return this.#board.isLive() ? this.privacy !== undefined : this.#board.isSavedPrivate();
  }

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
    if (!this.voting) return;
    if (this.session.vote(this.myKey(), id)) announcer.say(t('app.whiteboards.voted', { remaining: String(Math.max(0, this.votesLeft - 1)) }));
    else announcer.say(t('app.whiteboards.no_votes_left'));
  }

  unvote(id: string): void {
    if (!this.voting) return;
    if (this.session.unvote(this.myKey(), id)) announcer.say(t('app.whiteboards.unvoted'));
  }

  startVoting(): void {
    this.session.startVoting({ id: elementId(), perPerson: Number(this.votesPerPerson), anonymous: this.isAnonymous, shownAtEnd: this.isShownAtEnd, startedBy: actor.account?.id ?? '' });
    announcer.say(t('app.whiteboards.voting_started'));
  }

  addMinute(): void {
    this.session.extendTimer(60_000, Date.now());
  }

  /**
   * Switches private mode on, or reveals every covered object and ends it. Everyone is told of a
   * *Reveal* (scene session, panel 9): this person by their act, the others through this person's awareness,
   * never by the document, whose replay at opening holds every earlier Reveal.
   */
  setPrivate(isOn: boolean, board: Board): void {
    if (isOn) {
      this.session.startPrivate(board, actor.account?.id ?? '', Date.now());
      announcer.say(t('app.whiteboards.private_started'));
      return;
    }
    this.session.reveal(board);
    this.#board.revealed();
    this.#revealedMessage = toast.show({ text: t('app.whiteboards.private_revealed') });
  }

  setSound(isOn: boolean): void {
    this.isSoundOn = isOn;
    keepSound(soundStorage(), isOn);
  }
}
