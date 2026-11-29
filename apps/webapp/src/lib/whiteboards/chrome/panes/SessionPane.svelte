<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The session's part of the pane (research §4.2): a vote and the timer, started and ended here.
  import { Button, Checkbox, Inline, Select, Stack } from '@hubtask/design-system/components';
  import type { Element } from '@hubtask/whiteboard';

  import { clockOf } from '../../../data/whiteboards.svelte.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';
  import type { SessionState } from '../../store/sessionstate.svelte.ts';
  import { topResults } from '../../store/votes.ts';

  const { store, sessionState }: { store: BoardStore; sessionState: SessionState } = $props();
  const writable = $derived(store.writable);
  const session = $derived(store.session);
  const chosen = $derived(store.chosen);
  const voting = $derived(sessionState.voting);
  const results = $derived(sessionState.results);
  const timerState = $derived(sessionState.timer);
  const remaining = $derived(sessionState.remaining);
  const votesLeft = $derived(sessionState.votesLeft);
  const resultsShown = $derived(topResults(results.counts, store.byId));
</script>

<Stack gap="150">
  {#if voting || writable}
    <Stack gap="050">
      <h3 class="heading">{t('app.whiteboards.voting')}</h3>
      {#if voting?.open}
        <p class="quiet">{t(voting.anonymous ? 'app.whiteboards.voting_open_anonymous' : 'app.whiteboards.voting_open', { remaining: String(votesLeft), count: String(voting.perPerson) })}</p>
        {#if writable && chosen}
          <Inline gap="050">
            <Button size="sm" tone="secondary" icon="star" disabledReason={votesLeft > 0 ? undefined : t('app.whiteboards.no_votes_left')} onclick={() => sessionState.vote(chosen.id)}>{t('app.whiteboards.vote')}</Button>
            {#if sessionState.myVotes.includes(chosen.id)}
              <Button size="sm" tone="subtle" onclick={() => sessionState.unvote(chosen.id)}>{t('app.whiteboards.unvote')}</Button>
            {/if}
          </Inline>
        {/if}
        {#if writable}<Button size="sm" tone="subtle" onclick={() => session.endVoting()}>{t('app.whiteboards.voting_end')}</Button>{/if}
      {:else if writable}
        <Inline gap="050" align="end">
          <Select size="sm" label={t('app.whiteboards.votes_per_person')} bind:value={sessionState.votesPerPerson} options={['1', '2', '3', '5', '10'].map((n) => ({ value: n, label: n }))} />
          <Checkbox label={t('app.whiteboards.anonymous')} bind:checked={sessionState.isAnonymous} />
        </Inline>
        <Button size="sm" tone="secondary" icon="star" onclick={() => sessionState.startVoting()}>{t('app.whiteboards.voting_start')}</Button>
      {/if}
      {#if voting}
        <p class="quiet">{t('app.whiteboards.voters', { count: String(results.voters) })}</p>
        <ol class="choices" aria-label={t('app.whiteboards.results')}>
          {#each resultsShown as row (row.id)}
            <li><button type="button" class="choice" onclick={() => row.element && store.choose([row.element.id])}>{row.count} · {store.wordsOf(row.element as Element) || t(`app.whiteboards.kind_${(row.element as Element).kind.toLowerCase()}`)}</button></li>
          {/each}
        </ol>
        {#if writable && !voting.open}<Button size="sm" tone="subtle" onclick={() => session.clearVoting()}>{t('app.whiteboards.voting_clear')}</Button>{/if}
      {/if}
    </Stack>
  {/if}
  {#if timerState || writable}
    <Stack gap="050">
      <h3 class="heading">{t('app.whiteboards.timer')}</h3>
      {#if remaining}
        <p class="quiet">{remaining.running ? t('app.whiteboards.timer_left', { time: clockOf(remaining.left) }) : remaining.left === 0 ? t('app.whiteboards.time_up') : t('app.whiteboards.timer_paused', { time: clockOf(remaining.left) })}</p>
      {/if}
      {#if writable}
        <Inline gap="050" align="end">
          {#if !remaining || (!remaining.running && remaining.left === 0)}
            <Select size="sm" label={t('app.whiteboards.timer_minutes')} bind:value={sessionState.timerMinutes} options={['1', '3', '5', '10', '15', '30'].map((n) => ({ value: n, label: n }))} />
            <Button size="sm" tone="secondary" icon="clock" onclick={() => session.startTimer(Number(sessionState.timerMinutes) * 60 * 1000, Date.now())}>{t('app.whiteboards.timer_start')}</Button>
          {:else if remaining.running}
            <Button size="sm" tone="subtle" icon="pause" onclick={() => session.pauseTimer(Date.now())}>{t('app.whiteboards.timer_pause')}</Button>
          {:else}
            <Button size="sm" tone="subtle" icon="play" onclick={() => session.resumeTimer(Date.now())}>{t('app.whiteboards.timer_resume')}</Button>
          {/if}
          {#if remaining}<Button size="sm" tone="subtle" onclick={() => session.stopTimer()}>{t('app.whiteboards.timer_stop')}</Button>{/if}
        </Inline>
      {/if}
    </Stack>
  {/if}
</Stack>

<style>
  .heading { margin: 0; font-size: var(--fs-100); font-weight: var(--fw-semibold); }
  .quiet { margin: 0; color: var(--text-secondary); }
  .choices { margin: 0; padding: 0; list-style: none; display: grid; gap: var(--sp-025); }
  .choice { all: unset; cursor: pointer; padding: var(--sp-050); border-radius: var(--r-sm); color: var(--text-primary); }
  .choice:hover, .choice:focus-visible { background: var(--bg-surface-hover); }
</style>
