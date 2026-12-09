// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Focus (UC-CNV-01/34, `specification-client.md` §17.3): the board without the app around it,
 * every tool kept, in full screen where the browser allows it. A view of one person in one tab,
 * never remembered: it ends with the board's view and on reload.
 */

import { tick } from 'svelte';

import { announcer } from '../../announce.svelte.ts';
import { page } from '../../frame/page.svelte.ts';
import { enterFullScreen, leaveFullScreen, onFullScreenGone } from '../../fullscreen.ts';
import { t } from '../../i18n/i18n.svelte.ts';
import { keys } from '../objectacts.ts';
import type { BoardStore } from './BoardStore.svelte.ts';

export class Focus {
  isOn = $state(false);
  /** Whether the browser gave Focus full screen: only then does its end end Focus, and Esc leave it. */
  isFullScreen = $state(false);
  readonly #store: BoardStore;
  #showFrame: (() => void) | undefined;
  #stopGone: (() => void) | undefined;

  constructor(store: BoardStore) {
    this.#store = store;
  }

  toggle(): void {
    if (this.isOn) this.leave();
    else void this.enter();
  }

  async enter(): Promise<void> {
    if (this.isOn) return;
    this.isOn = true;
    this.#showFrame = page.hideFrame();
    announcer.say(t('app.whiteboards.focus_on', { key: keys('focus')?.drawn.join(' ') ?? '' }));
    this.#keepFocus();
    // The page's root, not the board's element: the toasts and the live region stand outside it.
    // Asked before any other await, while the press still counts as the person's.
    if (!(await enterFullScreen(document.documentElement))) return;
    // Left while the browser was still deciding: a quick second press of the key does it.
    if (!this.isOn) { leaveFullScreen(); return; }
    this.isFullScreen = true;
    this.#stopGone = onFullScreenGone(() => this.leave());
  }

  leave(): void {
    if (!this.isOn) return;
    this.#end();
    announcer.say(t('app.whiteboards.focus_off'));
    this.#keepFocus();
  }

  /** The board's view goes: Focus ends without a word, and the browser's full screen with it. */
  destroy(): void {
    if (this.isOn) this.#end();
  }

  #end(): void {
    this.isOn = false;
    this.#showFrame?.();
    this.#showFrame = undefined;
    this.#stopGone?.();
    this.#stopGone = undefined;
    // A navigation inside the app does not end the browser's full screen by itself.
    if (this.isFullScreen) leaveFullScreen();
    this.isFullScreen = false;
  }

  /** The keyboard focus stays where it was; where that went with the frame or the island, the board has it. */
  #keepFocus(): void {
    void tick().then(() => {
      const at = document.activeElement;
      if (!at || at === document.body || !at.isConnected) this.#store.parts.surface?.focus({ preventScroll: true });
    });
  }
}
