// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Who else is on a board, from the live document's awareness (`specification-client.md` §2.1,
 * UC-CNV-05 check 3): the others with their names and cursors, the one being followed, and this
 * device's own view and cursor, told at most every 50 ms.
 */

import type { LiveDocument } from '@hubtask/editor';
import type { Point, Viewport } from '@hubtask/whiteboard';

import { t } from '../../i18n/i18n.svelte.ts';
import { announcer } from '../../announce.svelte.ts';
import { toast } from '../../frame/toasts.svelte.ts';
import { TRAIL_MS, broughtTo, firstName, followedViewport, peersOf, pointsOnTurn, revealer, stillFollowing, toldState, trailOf, viewCentre, type Peer, type TrailPoint } from '../peers.ts';

/** The least time between two tellings of this device's view and cursor, in milliseconds. */
const CURSOR_EVERY = 50;

/** Where the board's view is kept: following someone moves it. */
export interface ViewHolder { view: Viewport }

export class Presence {
  peers = $state<Peer[]>([]);
  following = $state<number | undefined>(undefined);
  /** How often another person brought this device to them: the follow bar takes the focus each time. */
  brought = $state(0);
  readonly #live: () => LiveDocument | undefined;
  readonly #self: number;
  readonly #at: ViewHolder;
  #told = 0;
  /** How often this device asked everyone to it. */
  #summons = 0;
  /** Each other person's count of calls, as last seen. */
  readonly #seen = new Map<number, number>();
  /** How often this device revealed, and each other person's count as last seen (§10.2). */
  #reveals = 0;
  readonly #revealsSeen = new Map<number, number>();
  /** While this device presents: the frame, and the pointer's recent positions (§10.3, §10.5). */
  #presenting: string | undefined;
  #points: TrailPoint[] = [];
  #rest: ReturnType<typeof setTimeout> | undefined;
  /** This device's own trail while it presents, drawn as the others draw it. */
  ownTrail = $state<number[]>([]);

  constructor(live: () => LiveDocument | undefined, self: number, at: ViewHolder) {
    this.#live = live;
    this.#self = self;
    this.#at = at;
  }

  /** The person followed, while they are on the board. */
  get followed(): Peer | undefined {
    return this.following === undefined ? undefined : this.peers.find((peer) => peer.id === this.following);
  }

  /** Reads the others again; the view follows the one followed. */
  changed = (): void => {
    const live = this.#live();
    if (!live) return;
    const next = peersOf(live.awareness.getStates(), this.#self, t('app.whiteboards.someone'));
    this.peers = next;
    this.following = stillFollowing(next, this.following);
    const caller = broughtTo(next, this.#seen, !!this.#presenting);
    if (caller) {
      this.following = caller.id;
      this.brought += 1;
      announcer.say(t('app.whiteboards.following_note', { name: firstName(caller.name) }));
    }
    if (revealer(next, this.#revealsSeen)) toast.show({ text: t('app.whiteboards.private_revealed') });
    const { view } = this.#at;
    const centred = followedViewport(next, this.following, view);
    if (centred) this.#at.view = { ...view, ...centred };
  };

  /** Follows a person, or stops following them. */
  follow(id: number): void {
    this.following = this.following === id ? undefined : id;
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
