<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // What runs, the same for everyone (W-5, `specification-client.md` §10.1, scene session): the
  // timer, the vote and private mode in the `SessionBar` at the top centre, level with the islands,
  // below them where it would touch one, beside an open pane. Whoever may write the board pauses,
  // adds a minute, ends the vote and reveals here; everyone else reads.
  import { Button, HelpTip, Icon, IconButton, SessionBar } from '@hubtask/design-system/components';

  import { clockOf } from '../../data/whiteboards.svelte.ts';
  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import type { Presence } from '../store/presence.svelte.ts';
  import type { SessionState } from '../store/sessionstate.svelte.ts';
  import { eligibleVoters, sharingTheMost, shortWords, topResults } from '../store/votes.ts';
  import { kindCode } from '../bars.ts';

  interface Props {
    store: BoardStore;
    sessionState: SessionState;
    presence: Presence;
    /** Level with the top islands; else below them. */
    isLevel: boolean;
    /** Below the islands, a pane stands open at the same height: the bar centres beside it. */
    isBeside: boolean;
    /** The width the bar may take where it stands; wider in one row, its parts stack. */
    room: number;
    /** The bar's width in one row, which decides whether it stands level. */
    width?: number;
    /** Where the bar ends, from the top of what holds it; 0 while no bar stands. */
    end?: number;
  }

  let { store, sessionState, presence, isLevel, isBeside, room, width = $bindable(0), end = $bindable(0) }: Props = $props();
  let bar = $state<HTMLElement | null>(null);
  $effect(() => {
    const element = bar;
    // Standing level or below moves the bar without resizing it: measured again then too.
    void isLevel; void isBeside;
    if (!element) { end = 0; return; }
    const measure = () => (end = element.offsetTop + element.offsetHeight);
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  });
  const writable = $derived(store.writable);
  const voting = $derived(sessionState.voting);
  const remaining = $derived(sessionState.remaining);
  const results = $derived(sessionState.results);
  const votesLeft = $derived(sessionState.votesLeft);
  const isPrivate = $derived(sessionState.isPrivate);
  const isPhone = $derived(viewport.isCompact);
  const eligible = $derived(eligibleVoters(results.voters, presence.people.filter((person) => person.writes).length + (store.mayWrite ? 1 : 0)));
  const top = $derived(voting && !voting.open ? topResults(results.counts, store.byId)[0] : undefined);
  const tied = $derived(sharingTheMost(results.counts, store.byId));
</script>

{#snippet timer()}
  {#if remaining}
    <Icon name="timer" size="sm" />
    <span class="clock" class:over={!remaining.running && remaining.left === 0} role="timer" aria-label={t('app.whiteboards.timer_left', { time: clockOf(remaining.left) })}>{clockOf(remaining.left)}</span>
    {#if !remaining.running && remaining.left > 0}<span class="quiet small">{t('app.whiteboards.session_paused')}</span>{/if}
    <!-- Each person mutes the tones on their device, a reader too (UC-CNV-05 check 10). -->
    <IconButton size="sm" icon={sessionState.isSoundOn ? 'bell' : 'bell-off'} label={t('app.whiteboards.timer_sound')} aria-pressed={sessionState.isSoundOn} onclick={() => sessionState.setSound(!sessionState.isSoundOn)} />
    {#if writable}
      {#if remaining.running}
        <IconButton size="sm" icon="pause" label={t('app.whiteboards.timer_pause')} onclick={() => sessionState.session.pauseTimer(Date.now())} />
      {:else if remaining.left > 0}
        <IconButton size="sm" icon="play" label={t('app.whiteboards.timer_resume')} onclick={() => sessionState.session.resumeTimer(Date.now())} />
      {/if}
      {#if isPhone}
        <IconButton size="sm" icon="plus" label={t('app.whiteboards.timer_minute_more')} onclick={() => sessionState.addMinute()} />
      {:else}
        <Button size="sm" tone="subtle" icon="plus" aria-label={t('app.whiteboards.timer_minute_more')} onclick={() => sessionState.addMinute()}>{t('app.whiteboards.timer_minute')}</Button>
      {/if}
    {/if}
  {/if}
{/snippet}

{#snippet vote()}
  {#if voting}
    <Icon name="vote" size="sm" />
    <span class="vote-words">
      {#if voting.open && isPhone}
        <strong class="small">{writable ? t('app.whiteboards.vote_bar_left_short', { remaining: String(votesLeft), count: String(voting.perPerson) }) : t('app.whiteboards.vote_bar')}</strong>
        <span class="quiet small">{eligible > 0 ? t('app.whiteboards.voted_of', { voters: String(results.voters), count: String(eligible) }) : t('app.whiteboards.vote_bar_voters_short', { voters: String(results.voters) })}</span>
      {:else if voting.open}
        <strong class="small">{t(voting.anonymous ? (voting.shownAtEnd ? 'app.whiteboards.vote_bar_anonymous_end' : 'app.whiteboards.vote_bar_anonymous') : voting.shownAtEnd ? 'app.whiteboards.vote_bar_end' : 'app.whiteboards.vote_bar')}</strong>
        <span class="quiet small">{writable
          ? t('app.whiteboards.vote_bar_left', { remaining: String(votesLeft), count: String(voting.perPerson), voters: String(results.voters), eligible: String(eligible) })
          : eligible > 0 ? t('app.whiteboards.voted_of', { voters: String(results.voters), count: String(eligible) })
            // Nobody here who may vote: no "0 of 0".
            : t('app.whiteboards.vote_bar_voters_short', { voters: String(results.voters) })}</span>
      {:else}
        <strong class="small">{t('app.whiteboards.vote_bar_closed', { voters: String(results.voters) })}</strong>
        {#if top && tied > 1}<span class="quiet small">{t('app.whiteboards.vote_bar_tie', { notes: String(tied), count: String(top.count) })}</span>
        {:else if top}<span class="quiet small">{t('app.whiteboards.vote_bar_most', { words: shortWords(store.wordsOf(top.element)) || t(kindCode(top.element.kind)), count: String(top.count) })}</span>{/if}
      {/if}
    </span>
    <!-- The results are cleared in the pane alone: the scene's bar holds no act after the end. -->
    {#if writable && voting.open && !isPhone}
      <Button size="sm" tone="primary" onclick={() => sessionState.session.endVoting()}>{t('app.whiteboards.vote_show')}</Button>
    {/if}
  {/if}
{/snippet}

{#snippet mode()}
  <Icon name="eye-off" size="sm" />
  <!-- Any writer reveals, the one who switched it on too: one sentence for every writer. -->
  <span class="small"><strong>{t('app.whiteboards.private')}</strong> · {t(writable ? 'app.whiteboards.private_bar_mine' : 'app.whiteboards.private_bar_reader')}</span>
  <!-- The honest sentence for everyone on the board, readers too, not only in the writers' pane (D-19). -->
  <HelpTip subject={t('app.whiteboards.private_honest_open')} label={t('app.whiteboards.private_honest_open')} text={t('app.whiteboards.private_honest')} />
  <!-- Before the live document the board takes no change: the saved scene's private mode has no *Reveal*. -->
  {#if writable && store.isLive}<Button size="sm" onclick={() => sessionState.setPrivate(false, store.model)}>{t('app.whiteboards.private_reveal')}</Button>{/if}
{/snippet}

<SessionBar
  label={t('app.whiteboards.session')}
  timer={remaining ? timer : undefined}
  vote={voting ? vote : undefined}
  mode={isPrivate ? mode : undefined}
  isBelow={!isLevel}
  class={['island', !isLevel && isBeside && 'beside']}
  {room}
  data-board-session
  bind:rowWidth={width}
  bind:element={bar}
/>

<style>
  .vote-words { display: grid; min-inline-size: 0; line-height: var(--lh-tight); }
  .vote-words > * { overflow: hidden; text-overflow: ellipsis; }
  .quiet { color: var(--text-secondary); }
  .small { font-size: var(--fs-075); }
  .clock { font-family: var(--font-mono); font-size: var(--fs-200); font-weight: var(--fw-bold); font-variant-numeric: tabular-nums; color: var(--text-primary); }
  .clock.over { color: var(--text-danger); }
</style>
