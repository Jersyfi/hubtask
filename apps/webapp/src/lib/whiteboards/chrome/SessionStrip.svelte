<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The session bar (W-5): the running timer and vote, the same for everyone, at the top centre
  // level with the islands, below them where it would touch one, beside an open pane.
  import { Button, FloatingBar, Icon, IconButton } from '@hubtask/design-system/components';

  import { clockOf } from '../../data/whiteboards.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { SessionState } from '../store/sessionstate.svelte.ts';

  interface Props {
    sessionState: SessionState;
    writable: boolean;
    /** Level with the top islands; else below them. */
    isLevel: boolean;
    /** Below the islands, a pane stands open at the same height: the bar centres beside it. */
    isBeside: boolean;
    width?: number;
  }

  let { sessionState, writable, isLevel, isBeside, width = $bindable(0) }: Props = $props();
  const voting = $derived(sessionState.voting);
  const remaining = $derived(sessionState.remaining);
  const results = $derived(sessionState.results);
  const votesLeft = $derived(sessionState.votesLeft);
</script>

{#if remaining || voting}
  <!-- The session bar: the running timer and vote, the same for everyone (W-5). -->
  <FloatingBar class={['island session-bar', !isLevel && 'below', !isLevel && isBeside && 'beside']} role="group" aria-label={t('app.whiteboards.session')} data-board-session bind:width>
    {#if remaining}
      <Icon name="timer" size="sm" />
      <span class="clock" class:over={!remaining.running && remaining.left === 0} role="timer" aria-label={t('app.whiteboards.timer_left', { time: clockOf(remaining.left) })}>{clockOf(remaining.left)}</span>
      {#if writable}
        {#if remaining.running}
          <IconButton size="sm" icon="pause" label={t('app.whiteboards.timer_pause')} onclick={() => sessionState.session.pauseTimer(Date.now())} />
        {:else if remaining.left > 0}
          <IconButton size="sm" icon="play" label={t('app.whiteboards.timer_resume')} onclick={() => sessionState.session.resumeTimer(Date.now())} />
        {/if}
        <Button size="sm" tone="subtle" icon="plus" onclick={() => sessionState.addMinute()}>{t('app.whiteboards.timer_minute')}</Button>
        <IconButton size="sm" icon="x" label={t('app.whiteboards.timer_stop')} onclick={() => sessionState.session.stopTimer()} />
      {/if}
    {/if}
    {#if remaining && voting}<span class="seam" aria-hidden="true"></span>{/if}
    {#if voting}
      <Icon name="vote" size="sm" />
      <span class="vote-words">
        <strong>{t(voting.anonymous ? 'app.whiteboards.vote_bar_anonymous' : 'app.whiteboards.vote_bar')}</strong>
        <span class="quiet small">{voting.open ? t('app.whiteboards.vote_bar_left', { remaining: String(votesLeft), count: String(voting.perPerson), voters: String(results.voters) }) : t('app.whiteboards.vote_bar_closed', { voters: String(results.voters) })}</span>
      </span>
      {#if writable && voting.open}
        <Button size="sm" tone="primary" onclick={() => sessionState.session.endVoting()}>{t('app.whiteboards.vote_show')}</Button>
      {:else if writable}
        <Button size="sm" tone="subtle" onclick={() => sessionState.session.clearVoting()}>{t('app.whiteboards.voting_clear')}</Button>
      {/if}
    {/if}
  </FloatingBar>
{/if}

<style>
  .seam { align-self: stretch; inline-size: var(--bw-hairline); margin-inline: var(--sp-050); background: var(--border-subtle); }
  .vote-words { display: grid; line-height: var(--lh-tight); }
  .quiet { margin: 0; color: var(--text-secondary); }
  .small { font-size: var(--fs-075); }
  .clock { font-variant-numeric: tabular-nums; font-weight: var(--fw-semibold); color: var(--text-primary); }
  .clock.over { color: var(--text-danger); }
</style>
