<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The island at the top end (W-1, W-5): who else is here, to follow; *Present* for everyone where
  // the board has frames, not on a phone (scene present); the session, the comments and the
  // history, each opening its part of the pane.
  import { tick } from 'svelte';

  import { BarSeam, Avatar, AvatarGroup, Button, CanvasIsland, Icon, IconButton, Popover, Tooltip, VisuallyHidden } from '@hubtask/design-system/components';

  import { actor } from '../../data/account.svelte.ts';
  import { peerColour } from '../../data/whiteboards.svelte.ts';
  import { followedView } from '../peers.ts';
  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import type { Focus } from '../store/focus.svelte.ts';
  import { keys } from '../objectacts.ts';
  import type { Presence } from '../store/presence.svelte.ts';
  import type { SessionState } from '../store/sessionstate.svelte.ts';

  const { store, focus, presence, sessionState, onpresent }: { store: BoardStore; focus: Focus; presence: Presence; sessionState: SessionState; onpresent: () => void } = $props();
  const focusKeys = $derived(keys('focus'));
  /** A tablet: the frame's middle widths, where the session's button carries no word. */
  const isTablet = $derived(!viewport.isCompact && viewport.isBelowExpanded);
  let isPeopleOpen = $state(false);
  // Who presents stands first, ringed in their colour (D-21); the group holds the others.
  const presenter = $derived(presence.presenter);
  const presenterColour = $derived.by(() => { const view = presenter && followedView(presenter); return view ? peerColour(view.id) : undefined; });
  const people = $derived(presenter ? [presenter, ...presence.people.filter((person) => person !== presenter)] : presence.people);
  const others = $derived(presenter ? people.slice(1) : people);
  /** The presenter's row's act: its primary *Follow* becomes the pressed toggle, and the focus stays on it. */
  let presenterAct = $state<HTMLElement | null>(null);
  function followPresenter(key: string): void {
    presence.follow(key);
    void tick().then(() => presenterAct?.querySelector('button')?.focus());
  }
</script>

<CanvasIsland corner="top-end" class="island top-right" label={t('app.whiteboards.island_people')} data-board-island="people" bind:element={store.islands.people} bind:width={store.islands.peopleWidth}>
  {#if presence.people.length > 0}
    <!-- The count is the phone's sheet's title; the popover elsewhere shows it as its first line. -->
    <Popover label={t('app.whiteboards.here_count', { count: String(presence.people.length + 1) })} bind:isOpen={isPeopleOpen} placement={{ side: 'block-end', align: 'end' }}>
      {#snippet trigger(props)}
        <button type="button" class="faces" data-board-here {...props}>
          {#if presenter}
            <span class="presenter" data-peer={presenterColour} data-board-presenter>
              <Avatar name={presenter.name} size="sm" />
              <span class="badge"><Icon name="presentation" size="sm" /></span>
            </span>
          {/if}
          {#if others.length > 0}
            <AvatarGroup people={others.map((person) => ({ name: person.name }))} max={presenter ? 2 : 3} size="sm" overflowLabel={t('app.whiteboards.here_more', { count: Math.max(0, others.length - (presenter ? 2 : 3)) })} />
          {/if}
          <VisuallyHidden>{t('app.whiteboards.here_now')}: {people.map((person) => (person === presenter ? t('app.whiteboards.presents_one', { name: person.name }) : person.name)).join(', ')}</VisuallyHidden>
        </button>
      {/snippet}
      <div class="people" class:sheet={viewport.isCompact} data-board-people>
        {#if !viewport.isCompact}<p class="people-title">{t('app.whiteboards.here_count', { count: String(presence.people.length + 1) })}</p>{/if}
        {#each people as person (person.key)}
          <div class="person">
            <Avatar name={person.name} size="sm" />
            <span class="person-name">{person.name}{#if person === presenter}<span class="presents">{t('app.whiteboards.presents')}</span>{/if}</span>
            {#if person.views.some((view) => view.view)}
              {#if person === presenter && presence.following !== person.key}
                <!-- Following the presenter is the act offered first (D-21); a pressed toggle never turns primary (WB-2). -->
                <span class="act" bind:this={presenterAct}><Button size="sm" tone="primary" onclick={() => followPresenter(person.key)}>{t('app.whiteboards.follow')}</Button></span>
              {:else if person === presenter}
                <span class="act" bind:this={presenterAct}>
                  <Button size="sm" tone="subtle" aria-pressed={true} onclick={() => presence.follow(person.key)}>{t('app.whiteboards.follow')}</Button>
                </span>
              {:else}
                <!-- A toggle keeps its name; pressed says that this person is followed (WAI-ARIA APG, button). -->
                <Button size="sm" tone="subtle" aria-pressed={presence.following === person.key} onclick={() => presence.follow(person.key)}>{t('app.whiteboards.follow')}</Button>
              {/if}
            {/if}
          </div>
        {/each}
        <div class="person"><Avatar name={actor.account?.display_name ?? ''} size="sm" /><span class="person-name">{t('app.whiteboards.you')}</span></div>
        <p class="quiet small">{t('app.whiteboards.follow_ends')}</p>
      </div>
    </Popover>
    <BarSeam />
  {/if}
  {#if !viewport.isCompact}
    <Button size="sm" tone="subtle" icon="presentation" aria-label={isTablet ? t('app.whiteboards.present') : undefined} disabledReason={store.looking ? t('app.whiteboards.present_looking') : store.frames.length === 0 ? t('app.whiteboards.present_none') : undefined} data-board-present onclick={onpresent}>
      {isTablet ? '' : t('app.whiteboards.present')}
    </Button>
  {/if}
  <!-- *Moderate* is a writer's: a reader reads what runs in the session bar (§11.6). -->
  {#if store.writable && (!viewport.isCompact || sessionState.voting || sessionState.timer)}
    <Button size="sm" tone="subtle" icon="timer" aria-label={viewport.isCompact || isTablet ? t('app.whiteboards.moderate') : undefined} aria-pressed={store.pane === 'session'} data-board-sheet="session" onclick={() => store.togglePane('session')}>
      {viewport.isCompact || isTablet ? '' : t('app.whiteboards.moderate')}
    </Button>
  {/if}
  {#if !viewport.isCompact || (store.writable && (sessionState.voting || sessionState.timer))}<BarSeam />{/if}
  <!-- The open threads' count is a mark on the glyph, as the scene draws it; the name says it. -->
  <IconButton size="sm" icon="message-circle" tone="subtle" count={store.openThreads > 0 ? store.openThreads : undefined} aria-pressed={store.pane === 'comments'} label={store.openThreads > 0 ? t('app.whiteboards.comments_open', { count: store.openThreads }) : t('app.whiteboards.comments_button')} data-board-sheet="comments" onclick={() => store.togglePane('comments')} />
  {#if !viewport.isCompact}
    <Tooltip text={t('app.whiteboards.history')}>
      <IconButton size="sm" icon="rotate-ccw-clock" tone="subtle" aria-pressed={store.pane === 'history'} label={t('app.whiteboards.history')} data-board-sheet="history" onclick={() => store.togglePane('history')} />
    </Tooltip>
    <!-- Focus, last, for a reader too (UC-CNV-01/34); a phone has it in the board's menu. A toggle
         keeps its name: pressed says Focus is on, the glyph and the tooltip how to leave it. -->
    <BarSeam />
    <Tooltip text={t(focus.isOn ? 'app.whiteboards.focus_leave' : 'app.whiteboards.focus')} detail={focus.isOn ? (focus.isFullScreen ? t('app.whiteboards.focus_leave_detail') : undefined) : t('app.whiteboards.focus_detail')} keys={focusKeys?.drawn} placement={{ side: 'block-end', align: 'end' }}>
      <IconButton size="sm" icon={focus.isOn ? 'minimize-2' : 'maximize-2'} tone="subtle" aria-pressed={focus.isOn} aria-keyshortcuts={focusKeys?.aria} label={t('app.whiteboards.focus')} data-board-focus onclick={() => focus.toggle()} />
    </Tooltip>
  {/if}
</CanvasIsland>

<style>
  .faces { all: unset; display: inline-flex; cursor: pointer; border-radius: var(--r-md); padding: var(--sp-025); }
  .faces:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  /* The island keeps its faces on one line; the list in its popover wraps within it. */
  .people { display: grid; gap: var(--sp-100); min-inline-size: var(--layout-gallery-card); white-space: normal; }
  /* On a phone's sheet the rows stand under its title: the title's inset is the body's and this. */
  .people.sheet { padding-inline: var(--sp-050); }
  .people-title { margin: 0; font-weight: var(--fw-semibold); }
  .person { display: flex; align-items: center; gap: var(--sp-100); }
  .person-name { display: grid; flex: 1 1 auto; }
  .act { display: contents; }
  .presents { color: var(--text-secondary); font-size: var(--fs-075); }
  /* The presenter's face: ringed in their colour, the presentation glyph at its corner, drawn
     before the group so the next face does not cover it. */
  /* The badge stands outside the face's bottom-end corner, clear of the initials, as a button's
     count stands outside its corner; the next face keeps its distance. */
  .presenter { position: relative; display: inline-flex; margin-inline-end: var(--sp-150); border-radius: var(--r-full); box-shadow: 0 0 0 var(--bw-ring) var(--peer); }
  .badge {
    position: absolute; inset-block-end: calc(var(--sp-100) * -1); inset-inline-end: calc(var(--sp-100) * -1);
    display: inline-grid; place-items: center; border-radius: var(--r-full);
    background: var(--peer); color: var(--text-inverse); line-height: 1;
  }
  .badge :global(.icon) { inline-size: var(--sp-150); block-size: var(--sp-150); }
  .presenter[data-peer='amber'] { --peer: var(--label-amber-fg); }
  .presenter[data-peer='lime'] { --peer: var(--label-lime-fg); }
  .presenter[data-peer='green'] { --peer: var(--label-green-fg); }
  .presenter[data-peer='teal'] { --peer: var(--label-teal-fg); }
  .presenter[data-peer='blue'] { --peer: var(--label-blue-fg); }
  .presenter[data-peer='violet'] { --peer: var(--label-violet-fg); }
  .presenter[data-peer='magenta'] { --peer: var(--label-magenta-fg); }
  .presenter[data-peer='red'] { --peer: var(--label-red-fg); }
  .presenter[data-peer='orange'] { --peer: var(--label-orange-fg); }
  .presenter[data-peer='slate'] { --peer: var(--label-slate-fg); }
  .quiet { margin: 0; color: var(--text-secondary); }
  .small { font-size: var(--fs-075); }
</style>
