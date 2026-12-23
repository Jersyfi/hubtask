// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Who else is on a board, from the live document's awareness (`specification-client.md` §2.1,
 * UC-CNV-05 check 3): the others with their names and cursors, the one being followed, and this
 * device's own view and cursor, told at most every 50 ms.
 */

import { AWARENESS_TIMEOUT_MS, type LiveDocument, type LiveStatus } from '@hubtask/editor';
import type { Point, Viewport } from '@hubtask/whiteboard';

import { actor } from '../../data/account.svelte.ts';
import { messages, t } from '../../i18n/i18n.svelte.ts';
import { announcer } from '../../announce.svelte.ts';
import { formatDateTime } from '../../i18n/datetime.ts';
import { toast, type ToastHandle } from '../../frame/toasts.svelte.ts';
import { TRAIL_MS, broughtTo, firstName, followEnds, followedView, followedViewport, othersOf, peersOf, peopleOf, personKey, pointsOnTurn, presenterOf, presentingStarts, followShown, restorer, revealer, timedOutUnheard, toldState, trailOf, trailedOf, viewCentre, type Peer, type Person, type TrailPoint } from '../peers.ts';

/** The least time between two tellings of this device's view and cursor, in milliseconds. */
const CURSOR_EVERY = 50;

/** Where the board's view is kept: following someone moves it. */
export interface ViewHolder { view: Viewport }

/** A version another person brought back, as their message names it: its name, or its moment. */
export interface RestoredVersion {
  readonly name?: string | null | undefined;
  readonly when: string;
}

export class Presence {
  /** Every other view, one per tab or device, one's own other ones included: a call and following read them (D-22). */
  views = $state<Peer[]>([]);
  /** The other people's views, one's own other ones left out (D-22): their pointers. */
  peers = $derived<Peer[]>(othersOf(this.views, actor.account?.id));
  /** The others as people, each once however many views they have (D-22): the island and the counts. */
  people = $derived<Person[]>(peopleOf(this.peers, actor.account?.id, (id) => this.#moved.get(id)?.at ?? 0));
  /** Everyone whose view this one can follow, oneself with one's other views included. */
  #followable = $derived<Person[]>(peopleOf(this.views, undefined, (id) => this.#moved.get(id)?.at ?? 0));
  /** The person who presents, shown first in the island (D-21). */
  presenter = $derived<Person | undefined>(presenterOf(this.people));
  /** The person followed, by `personKey`. */
  following = $state<string | undefined>(undefined);
  #followBegunPresenting = false;
  #followedName = '';
  /** The whole name of the person followed, as last heard. */
  #followedFull = '';
  /**
   * Whether this device has heard from the board since its own connection last dropped: until
   * every other device renewed its state (the awareness timeout), a person not seen has not left.
   */
  #heard = true;
  #wasConnected = false;
  #hearing: ReturnType<typeof setTimeout> | undefined;
  /** When, on the monotonic clock, this device last had a message, and from each view. */
  #lastMessage = performance.now();
  readonly #lastOf = new Map<number, number>();
  /** How often another person brought this device to them: the follow bar takes the focus each time. */
  brought = $state(0);
  readonly #live: () => LiveDocument | undefined;
  readonly #self: number;
  readonly #at: ViewHolder;
  #told = 0;
  /** When each view was last seen to move, and where it looked then: a person is followed to the view that moved last. */
  readonly #moved = new Map<number, { at: number; view: string }>();
  /** How often this device asked everyone to it. */
  #summons = 0;
  /** Each other person's count of calls, as last seen. */
  readonly #seen = new Map<number, number>();
  /** How often this device revealed, and each other person's count as last seen (§10.2). */
  #reveals = 0;
  readonly #revealsSeen = new Map<number, number>();
  /** How often this device brought a version back, and each other person's count as last seen (D-28). */
  #restores = 0;
  readonly #restoresSeen = new Map<number, number>();
  /** The message of each view's restore while it stands: closed once that view's undo took the restore back. */
  readonly #restoreMessages = new Map<number, ToastHandle>();
  /** The views seen presenting: each start is said once (D-21). */
  readonly #presentingSeen = new Set<number>();
  /** While this device presents: the frame, and the pointer's recent positions (§10.3, §10.5). */
  #presenting: string | undefined;
  #points: TrailPoint[] = [];
  #rest: ReturnType<typeof setTimeout> | undefined;
  /** This device's own trail while it presents, drawn as the others draw it. */
  ownTrail = $state<number[]>([]);

  readonly #onHistory: (version?: number) => void;
  readonly #versionOf: (restore: { at: string; version?: number }) => Promise<RestoredVersion | undefined>;
  readonly #onRevealed: () => void;

  /**
   * `onHistory` opens the board's history, the act of the message that another person brought a
   * version back; `versionOf` reads that version from the board's history - its name, and its moment
   * as the history writes it - where it is still listed;
   * `onRevealed` says that another person revealed (§10.2).
   */
  constructor(live: () => LiveDocument | undefined, self: number, at: ViewHolder, onHistory: (version?: number) => void, versionOf: (restore: { at: string; version?: number }) => Promise<RestoredVersion | undefined>, onRevealed: () => void) {
    this.#live = live;
    this.#self = self;
    this.#at = at;
    this.#onHistory = onHistory;
    this.#versionOf = versionOf;
    this.#onRevealed = onRevealed;
  }

  /** The view of the person followed, while any of theirs is on the board. */
  get followed(): Peer | undefined {
    const person = this.following === undefined ? undefined : this.#followable.find((each) => each.key === this.following);
    return person ? followedView(person) : undefined;
  }

  /** The name the follow bar shows, also while the follow is held unheard. */
  get followName(): string | undefined {
    return followShown(this.followed?.name, this.following, this.#followedFull);
  }

  /** Whether this view follows one of the person's own other views: the follow bar names no person then. */
  get followsOwn(): boolean {
    const own = actor.account?.id;
    return own !== undefined && this.following === own;
  }

  /** The views whose trail is drawn: the others', and one's own other view while it is followed. */
  get trailed(): Peer[] {
    return trailedOf(this.peers, this.followed, actor.account?.id);
  }

  /**
   * Where the live document's connection stands. Once it is back, the board is heard within the
   * awareness timeout; a follow held meanwhile then goes on, or ends and says so once.
   */
  connection(status: LiveStatus | 'reading'): void {
    clearTimeout(this.#hearing);
    // Before the first connection nobody is followed, and the others answer a newcomer at once.
    if (status !== 'connected') {
      if (this.#wasConnected) this.#heard = false;
      return;
    }
    this.#wasConnected = true;
    if (this.#heard) return;
    this.#awaitHearing();
  }

  #awaitHearing(): void {
    clearTimeout(this.#hearing);
    this.#hearing = setTimeout(() => {
      this.#heard = true;
      this.#followGoesOn();
    }, AWARENESS_TIMEOUT_MS);
  }

  /** Every awareness message, renewals included: what was heard, and when, on the monotonic clock. */
  heard = (change: { added: number[]; updated: number[]; removed: number[] }, origin: unknown): void => {
    if (typeof origin === 'string') return;
    const now = performance.now();
    this.#lastMessage = now;
    for (const id of [...change.added, ...change.updated]) this.#lastOf.set(id, now);
  };

  /** Stops the wait for the board after a reconnect. */
  destroy(): void {
    clearTimeout(this.#hearing);
  }

  /**
   * Reads the others again; the view follows the one followed. A removal of origin `connection` is
   * this device's own drop, which removes everyone before the status says so.
   */
  changed = (change?: { removed?: number[] }, origin?: unknown): void => {
    if (origin === 'connection') this.#heard = false;
    // A removal by the wall clock after a sleep or a clock set forward: decided again once heard.
    if (origin === 'timeout' && timedOutUnheard(performance.now(), this.#lastMessage, (change?.removed ?? []).map((id) => this.#lastOf.get(id)), AWARENESS_TIMEOUT_MS)) {
      this.#heard = false;
      this.#awaitHearing();
    }
    const live = this.#live();
    if (!live) return;
    const all = peersOf(live.awareness.getStates(), this.#self, t('app.whiteboards.someone'));
    const now = performance.now();
    for (const id of this.#moved.keys()) if (!all.some((peer) => peer.id === id)) this.#moved.delete(id);
    for (const peer of all) {
      const view = JSON.stringify(peer.view ?? null);
      if (this.#moved.get(peer.id)?.view !== view) this.#moved.set(peer.id, { at: now, view });
    }
    this.views = all;
    this.#followGoesOn();
    // *Bring everyone to me* moves every view, one's own other ones too (D-22).
    const caller = broughtTo(all, this.#seen, !!this.#presenting);
    if (caller) this.#bringTo(caller);
    if (revealer(all, this.#revealsSeen)) this.#onRevealed();
    // A restore taken back by its undo withdraws `restore`: its message is no longer true.
    for (const [id, message] of this.#restoreMessages) {
      if (!all.some((peer) => peer.id === id && !peer.restore)) continue;
      message.dismiss();
      this.#restoreMessages.delete(id);
    }
    const restoring = restorer(all, this.#restoresSeen);
    if (restoring?.restore && !Number.isNaN(Date.parse(restoring.restore.at))) {
      const { id, restore } = restoring;
      const { at, seq } = restore;
      const name = firstName(restoring.name);
      // The name is read from the history, not sent through awareness: a version's name is the board's content.
      // Private mode a restore switched on is said by the session, as any switch made elsewhere (§10.2).
      void this.#versionOf(restore).then((version) => {
        if (!this.views.some((peer) => peer.id === id && peer.restore?.seq === seq)) return;
        this.#restoreMessages.get(id)?.dismiss();
        this.#restoreMessages.set(id, toast.show({
          // The version the restorer names, by its name or its moment with seconds where two share
          // a minute; one no longer listed by the moment the restorer sent.
          text: version?.name ? t('app.whiteboards.version_back_by_named', { name, version: version.name }) : t('app.whiteboards.version_back_by', { name, when: version?.when ?? formatDateTime(at, messages.locale) }),
          action: { label: t('app.whiteboards.history'), run: () => this.#onHistory(restore.version) },
        }));
      });
    }
    // A start waits while the account is read, as one's own other view cannot be told apart yet;
    // a read that ended without one (refused or failed) holds it no longer.
    const account = actor.account?.id ?? (actor.state.status === 'loading' ? undefined : null);
    for (const peer of presentingStarts(all, account, this.#presentingSeen)) announcer.say(t('app.whiteboards.presents_note', { name: firstName(peer.name) }));
    const { view } = this.#at;
    const centred = followedViewport(all, this.followed?.id, view);
    if (centred) this.#at.view = { ...view, ...centred };
  };

  /** Ends following once its person left, or a presentation the follow began in ended; says why once. */
  #followGoesOn(): void {
    if (this.following === undefined) return;
    const person = this.#followable.find((each) => each.key === this.following);
    // Heard again after a drop, the person followed is there: a later absence is their leave.
    if (person && this.#live()?.status === 'connected') this.#heard = true;
    const ended = followEnds(person, this.#followBegunPresenting, this.#heard);
    if (person) {
      this.#followedFull = followedView(person)?.name ?? '';
      this.#followedName = firstName(this.#followedFull) || t('app.people.unnamed');
    }
    if (!ended) return;
    this.following = undefined;
    toast.show({ text: t(ended === 'left' ? 'app.whiteboards.follow_left' : 'app.whiteboards.follow_presenting_ended', { name: this.#followedName }), tone: 'info' });
  }

  /** Starts following a person; whether they present now decides whether the presentation's end ends it. */
  #startFollowing(key: string | undefined): void {
    this.following = key;
    const person = key === undefined ? undefined : this.#followable.find((each) => each.key === key);
    this.#followBegunPresenting = !!person?.views.some((view) => view.presenting !== undefined);
    if (person) {
      this.#followedFull = followedView(person)?.name ?? '';
      this.#followedName = firstName(this.#followedFull) || t('app.people.unnamed');
    }
  }

  /** Follows a view that called this one; the follow bar takes the focus. */
  #bringTo(view: Peer): void {
    this.#startFollowing(personKey(view));
    this.brought += 1;
    announcer.say(this.followsOwn ? t('app.whiteboards.following_own_note') : t('app.whiteboards.following_note', { name: firstName(view.name) }));
  }

  /** Follows a person, or stops following them. */
  follow(key: string): void {
    this.#startFollowing(this.following === key ? undefined : key);
    this.changed();
  }

  /** Asks every other device on the board to follow this one (*Bring everyone to me*, §10.4). */
  summon(): void {
    const live = this.#live();
    if (!live) return;
    this.#summons += 1;
    live.awareness.setLocalStateField('view', viewCentre(this.#at.view));
    live.awareness.setLocalStateField('summon', { seq: this.#summons });
    announcer.say(t('app.whiteboards.bring_done'));
  }

  /** Tells the others that this device revealed (§10.2): each of them says it once. */
  revealed(): void {
    this.#reveals += 1;
    this.#live()?.awareness.setLocalStateField('reveal', { seq: this.#reveals });
  }

  /** Tells the others that this device brought `version`, of `at`, back (D-28): each of them says it once. */
  restored(at: string, version: number): void {
    this.#restores += 1;
    this.#live()?.awareness.setLocalStateField('restore', { seq: this.#restores, at, version });
  }

  /**
   * Withdraws `restore` once this device's undo took its restore back: the others' message of it
   * closes. The count stays, so the next restore is told again.
   */
  restoreUndone(): void {
    this.#live()?.awareness.setLocalStateField('restore', undefined);
  }

  /** Tells the others which frame this device presents, or that it presents no more. */
  present(frame: string | undefined): void {
    this.#points = pointsOnTurn(this.#points, this.#presenting, frame);
    this.#presenting = frame;
    const live = this.#live();
    live?.awareness.setLocalStateField('presenting', frame ? { frame } : undefined);
    if (!frame) {
      this.ownTrail = [];
      clearTimeout(this.#rest);
      live?.awareness.setLocalStateField('trail', undefined);
    }
  }

  /** Tells the others where this device looks and, with a board point, where its pointer is. */
  tell(at?: Point): void {
    const live = this.#live();
    const now = performance.now();
    if (this.#presenting && at) this.#points = [...this.#points.filter((p) => now - p.at <= TRAIL_MS), { ...at, at: now }];
    if (!live || now - this.#told < CURSOR_EVERY) return;
    this.#told = now;
    // One message a telling: the view, the cursor and the trail together.
    live.awareness.setLocalState(toldState(live.awareness.getLocalState(), viewCentre(this.#at.view), at, this.#presenting ? this.#trail(now) : undefined));
  }

  /** The trail now, drawn here too; once the pointer rests it is sent again emptied, so no trail stays behind. */
  #trail(now: number): number[] {
    const trail = trailOf(this.#points, now);
    this.ownTrail = trail;
    clearTimeout(this.#rest);
    if (trail.length > 0) {
      this.#rest = setTimeout(() => {
        if (!this.#presenting) return;
        const rested = this.#trail(performance.now());
        this.#live()?.awareness.setLocalStateField('trail', rested.length > 0 ? rested : undefined);
      }, TRAIL_MS);
    }
    return trail;
  }
}
