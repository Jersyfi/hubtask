<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The island at the top end (W-1, W-5): who else is here, to follow; *Present* for everyone where
  // the board has frames, not on a phone (scene present); the session, the comments and the
  // history, each opening its part of the pane.
  import { BarSeam, Avatar, AvatarGroup, Button, CanvasIsland, IconButton, Popover, Tooltip, VisuallyHidden } from '@hubtask/design-system/components';

  import { actor } from '../../data/account.svelte.ts';
  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import type { Presence } from '../store/presence.svelte.ts';
  import type { SessionState } from '../store/sessionstate.svelte.ts';

  const { store, presence, sessionState, onpresent }: { store: BoardStore; presence: Presence; sessionState: SessionState; onpresent: () => void } = $props();
  /** A tablet: the frame's middle widths, where the session's button carries no word. */
  const isTablet = $derived(!viewport.isCompact && viewport.isBelowExpanded);
  let isPeopleOpen = $state(false);
</script>

<CanvasIsland corner="top-end" class="island top-right" label={t('app.whiteboards.island_people')} data-board-island="people" bind:element={store.islands.people} bind:width={store.islands.peopleWidth}>
  {#if presence.people.length > 0}
    <Popover label={t('app.whiteboards.here_now')} bind:isOpen={isPeopleOpen} placement={{ side: 'block-end', align: 'end' }}>
      {#snippet trigger(props)}
        <button type="button" class="faces" data-board-here {...props}>
          <AvatarGroup people={presence.people.map((person) => ({ name: person.name }))} max={3} size="sm" overflowLabel={t('app.whiteboards.here_more', { count: Math.max(0, presence.people.length - 3) })} />
          <VisuallyHidden>{t('app.whiteboards.here_now')}: {presence.people.map((person) => person.name).join(', ')}</VisuallyHidden>
        </button>
      {/snippet}
      <div class="people" data-board-people>
        <p class="people-title">{t('app.whiteboards.here_count', { count: String(presence.people.length + 1) })}</p>
        {#each presence.people as person (person.key)}
          <div class="person">
            <Avatar name={person.name} size="sm" />
            <span class="person-name">{person.name}</span>
            {#if person.views.some((view) => view.view)}
              <Button size="sm" tone="subtle" aria-pressed={presence.following === person.key} onclick={() => presence.follow(person.key)}>
                {t(presence.following === person.key ? 'app.whiteboards.following_you' : 'app.whiteboards.follow')}
              </Button>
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
  {/if}
</CanvasIsland>

<style>
  .faces { all: unset; display: inline-flex; cursor: pointer; border-radius: var(--r-md); padding: var(--sp-025); }
  .faces:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  .people { display: grid; gap: var(--sp-100); min-inline-size: var(--layout-gallery-card); }
  .people-title { margin: 0; font-weight: var(--fw-semibold); }
  .person { display: flex; align-items: center; gap: var(--sp-100); }
  .person-name { flex: 1 1 auto; }
  .quiet { margin: 0; color: var(--text-secondary); }
  .small { font-size: var(--fs-075); }
</style>
