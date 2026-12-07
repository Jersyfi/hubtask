// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Presenting (`specification-client.md` §10.3): the board without its chrome, frame by frame in the
 * frames' order, full screen where the browser allows it and else filling the window. Each frame is
 * fitted with the glide of the `reorder` motion role, none under reduced motion; the frame shown
 * goes out in awareness. Leaving full screen by the browser ends it.
 */

import { tick } from 'svelte';
import { isMotionReduced, parseDuration, parseEasing, tokenLength } from '@hubtask/design-system/components';
import { box, fit, type Viewport } from '@hubtask/whiteboard';

import type { BoardStore } from './BoardStore.svelte.ts';
import { between, passesWhilePresenting, placeKept, presentKey } from './present.ts';
import type { Presence } from './presence.svelte.ts';

export class Presenting {
  /** The frame shown, by its place in the order; undefined while not presenting. */
  at = $state<number | undefined>(undefined);
  readonly #store: BoardStore;
  readonly #presence: Presence;
  #element: HTMLElement | null = null;
  #glide = 0;
  #stopKeys: (() => void) | undefined;
  /** The view before presenting, given back at its end. */
  #before: Viewport | undefined;
  /** Whether presenting was started from *Present*, which has the focus again at its end; else the board has it. */
  #isFromPresent = false;

  constructor(store: BoardStore, presence: Presence) {
    this.#store = store;
    this.#presence = presence;
  }

  get isOn(): boolean {
    return this.at !== undefined;
  }

  /** Starts with a frame, full screen on `element` where the browser grants it. */
  async start(element: HTMLElement | null, from = 0): Promise<void> {
    const store = this.#store;
    if (store.frames.length === 0 || this.isOn) return;
    this.#before = store.view;
    this.#isFromPresent = document.activeElement?.closest('[data-board-present]') != null;
    if (store.editing) store.commitEdit();
    store.selected = [];
    store.pane = undefined;
    this.#element = element;
    this.at = Math.max(0, Math.min(store.frames.length - 1, from));
    const keys = (event: KeyboardEvent) => this.#key(event);
    window.addEventListener('keydown', keys, true);
    const left = () => { if (!document.fullscreenElement && this.isOn) this.end(); };
    document.addEventListener('fullscreenchange', left);
    this.#stopKeys = () => { window.removeEventListener('keydown', keys, true); document.removeEventListener('fullscreenchange', left); };
    // A phone's browser without element full screen, or one that refuses it: the board fills the window instead.
    try { await element?.requestFullscreen?.(); } catch { /* the page's own full window stands */ }
    this.show(this.at, false);
  }

  /** Shows the frame at a place in the order, gliding there unless `isGliding` is false. */
  show(index: number, isGliding = true): void {
    const frame = this.#store.frames[index];
    if (!frame || !this.isOn) return;
    this.at = index;
    this.#shown = frame.id;
    this.#presence.present(frame.id);
    const view = this.#store.view;
    const target = fit(view, box(frame), tokenLength('--sp-1000'));
    this.#glideTo(target, isGliding);
  }

  /** The frame shown, by its id: a change of the frames that moves another into its place shows that one. */
  #shown: string | undefined;

  /**
   * The frames changed while presenting: the frame shown stays, at its new place; where it is gone
   * the frame in its place is shown, and presenting ends with the last frame gone.
   */
  keep(): void {
    if (this.at === undefined) return;
    const kept = placeKept(this.at, this.#shown, this.#store.frames.map((frame) => frame.id));
    if (kept === 'end') this.end();
    else if (kept.isNew) this.show(kept.at, false);
    else this.at = kept.at;
  }

  #size = { width: 0, height: 0 };

  /** Fits the frame shown again once the board has another size (full screen granted, a turned tablet). */
  refit(size: { width: number; height: number }): void {
    if (size.width === this.#size.width && size.height === this.#size.height) return;
    this.#size = size;
    if (this.at !== undefined) this.show(this.at, false);
  }

  end(): void {
    if (!this.isOn) return;
    this.at = undefined;
    this.#glide += 1;
    this.#stopKeys?.();
    this.#stopKeys = undefined;
    this.#presence.present(undefined);
    // The board as it was: its place and zoom; its size is the window's again once full screen ends.
    const before = this.#before;
    this.#before = undefined;
    if (before) this.#store.view = { ...this.#store.view, x: before.x, y: before.y, zoom: before.zoom };
    if (document.fullscreenElement) void document.exitFullscreen().catch(() => {});
    // The focus goes back to *Present*, drawn anew with the islands, where presenting was started
    // there; else to the board - the frames' pane that started it is closed (WCAG 2.4.3).
    const isFromPresent = this.#isFromPresent;
    void tick().then(() => ((isFromPresent ? document.querySelector<HTMLElement>('[data-board-present]') : null) ?? this.#store.parts.surface)?.focus());
  }

  #key(event: KeyboardEvent): void {
    if (this.at === undefined) return;
    const isOnTheBar = event.target instanceof Element && !!event.target.closest('[data-board-presenting]');
    // A focused button of the counter takes its own Space and Enter: Space on ‹ goes back.
    if (isOnTheBar && (event.key === ' ' || event.key === 'Enter')) return;
    const next = presentKey(event.key, this.at, this.#store.frames.length);
    const isModified = event.ctrlKey || event.metaKey || event.altKey;
    if (next === undefined || isModified) {
      // The board's own keys do nothing while presenting; the browser keeps its combinations.
      if (passesWhilePresenting(event.key)) return;
      if (!isModified) event.preventDefault();
      event.stopPropagation();
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    if (next === 'end') this.end();
    else if (next !== this.at) this.show(next);
  }

  #glideTo(target: Viewport, isGliding: boolean): void {
    const store = this.#store;
    const mine = (this.#glide += 1);
    const style = getComputedStyle(document.documentElement);
    const length = parseDuration(style.getPropertyValue('--motion-reorder-duration'));
    if (!isGliding || length <= 0 || isMotionReduced(this.#element ?? document.documentElement)) {
      store.view = target;
      return;
    }
    const ease = parseEasing(style.getPropertyValue('--motion-reorder-easing'));
    const from = store.view;
    const started = performance.now();
    const step = (now: number) => {
      if (mine !== this.#glide) return;
      const p = Math.min(1, (now - started) / length);
      store.view = between(from, { ...target, width: store.view.width, height: store.view.height }, ease(p));
      if (p < 1) requestAnimationFrame(step);
    };
    requestAnimationFrame(step);
  }
}
