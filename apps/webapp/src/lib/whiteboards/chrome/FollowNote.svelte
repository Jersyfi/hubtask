<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Whom the view follows, under the top islands, with *Stop* (W-5, §10.4, scene present): brought
  // by someone's *Bring everyone to me*, the focus goes to *Stop*, so a key press leaves at once -
  // unless a field, a dialog or a menu holds it: what the person types or chooses is left alone.
  import { Avatar, Button, CanvasIsland } from '@hubtask/design-system/components';
  import { tick } from 'svelte';

  import { t } from '../../i18n/i18n.svelte.ts';
  import { firstName } from '../peers.ts';
  import type { Presence } from '../store/presence.svelte.ts';

  /** `isAfterSession`: the session bar stands under the islands too, so this stands under it. */
  /** `end`: where the note ends, from the top of what holds it; 0 while nobody is followed. */
  let { presence, isAfterSession, end = $bindable(0) }: { presence: Presence; isAfterSession: boolean; end?: number } = $props();
  let stop = $state<HTMLElement | null>(null);
  let note = $state<HTMLElement | null>(null);
  $effect(() => {
    const element = note;
    void isAfterSession;
    if (!element) { end = 0; return; }
    const measure = () => (end = element.offsetTop + element.offsetHeight);
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  });

  /** Where the focus stood when *Stop* took it: it goes back there when *Stop* goes. */
  let before: HTMLElement | undefined;
  $effect(() => {
    if (presence.brought === 0) return;
    void tick().then(() => {
      if (isHeld(document.activeElement)) return;
      before = document.activeElement instanceof HTMLElement && document.activeElement !== document.body ? document.activeElement : undefined;
      stop?.querySelector('button')?.focus({ preventScroll: true });
    });
  });
  /** Stops following; the focus, which stood on *Stop*, goes back where it was, else to the board. */
  function stopFollowing() {
    const board = note?.closest('[data-board]')?.querySelector<HTMLElement>('[role=application]');
    const back = before?.isConnected ? before : board;
    before = undefined;
    presence.following = undefined;
    back?.focus({ preventScroll: true });
  }

  // A follow that ends by itself takes the bar away (one held while unheard keeps it); the focus the bar held goes back where it
  // was, else to the board (scene live-follow-ends). A focus elsewhere is left alone.
  let wasFollowing = false;
  $effect(() => {
    const following = presence.followName !== undefined;
    if (wasFollowing && !following) {
      const back = before;
      before = undefined;
      void tick().then(() => {
        if (document.activeElement && document.activeElement !== document.body) return;
        const board = document.querySelector<HTMLElement>('[data-board] [role=application]');
        (back?.isConnected ? back : board)?.focus({ preventScroll: true });
      });
    }
    wasFollowing = following;
  });

  /** Whether the focus stands where taking it would end what the person does: a field, a dialog, a menu. */
  function isHeld(active: Element | null): boolean {
    if (!(active instanceof HTMLElement)) return false;
    return active.isContentEditable || active.matches('input, textarea, select') || !!active.closest('[role=dialog], [role=alertdialog], [role=menu], [role=listbox], dialog');
  }
</script>

{#if presence.followName !== undefined}
  <CanvasIsland corner="top-center" class={['follow-bar', isAfterSession && 'after-session']} label={t('app.whiteboards.following_label')} bind:element={note} data-board-following>
    <Avatar name={presence.followName} size="sm" />
    <span class="words">{presence.followsOwn ? t('app.whiteboards.following_own_note') : t('app.whiteboards.following_note', { name: firstName(presence.followName) })}</span>
    <span class="stop" bind:this={stop}><Button size="sm" onclick={stopFollowing}>{t('app.whiteboards.follow_stop')}</Button></span>
  </CanvasIsland>
{/if}

<style>
  :global(.canvas-island.follow-bar[data-board-following]) {
    inset-block-start: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-200));
    gap: var(--sp-100);
    padding-inline-start: var(--sp-100);
  }
  /* Under the session bar as it is drawn, one row or stacked (`--session-end`, the board's). */
  :global(.canvas-island.follow-bar.after-session[data-board-following]) { inset-block-start: calc(var(--session-end, calc(2 * (var(--sp-200) + var(--density-control-md-min)))) + var(--sp-200)); }
  /* The island keeps its content on one line; a sentence too long for a phone wraps instead of running under *Stop*. */
  .words { font-size: var(--fs-090); font-weight: var(--fw-semibold); white-space: normal; min-inline-size: 0; }
</style>
