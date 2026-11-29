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
import { followedViewport, peersOf, stillFollowing, viewCentre, type Peer } from '../peers.ts';

/** The least time between two tellings of this device's view and cursor, in milliseconds. */
const CURSOR_EVERY = 50;

/** Where the board's view is kept: following someone moves it. */
export interface ViewHolder { view: Viewport }

export class Presence {
  peers = $state<Peer[]>([]);
  following = $state<number | undefined>(undefined);
  readonly #live: () => LiveDocument | undefined;
  readonly #self: number;
  readonly #at: ViewHolder;
  #told = 0;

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
    const { view } = this.#at;
    const centred = followedViewport(next, this.following, view);
    if (centred) this.#at.view = { ...view, ...centred };
  };

  /** Follows a person, or stops following them. */
  follow(id: number): void {
    this.following = this.following === id ? undefined : id;
    this.changed();
  }

  /** Tells the others where this device looks and, with a board point, where its pointer is. */
  tell(at?: Point): void {
    const live = this.#live();
    const now = performance.now();
    if (!live || now - this.#told < CURSOR_EVERY) return;
    this.#told = now;
    live.awareness.setLocalStateField('view', viewCentre(this.#at.view));
    if (at) live.awareness.setLocalStateField('cursor', { x: Math.round(at.x), y: Math.round(at.y) });
  }
}
