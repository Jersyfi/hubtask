<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Moderate*, a writer's part of the pane (`specification-client.md` §10.1, scene session): the
  // timer with its sound, the vote, private mode and *Bring everyone to me*, each a section with its
  // glyph and, while it runs, its state.
  import { Button, Icon, IconButton, ProgressBar, Select, Stack, StateLozenge, Switch } from '@hubtask/design-system/components';
  import type { IconName } from '@hubtask/design-system/icons';
  import type { Element } from '@hubtask/whiteboard';

  import { clockOf, lengthOf } from '../../../data/whiteboards.svelte.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';
  import type { Presence } from '../../store/presence.svelte.ts';
  import type { SessionState } from '../../store/sessionstate.svelte.ts';
  import { eligibleVoters, topResults } from '../../store/votes.ts';
  import { kindCode } from '../../bars.ts';

  const { store, sessionState, presence }: { store: BoardStore; sessionState: SessionState; presence: Presence } = $props();
  const session = $derived(store.session);
  const voting = $derived(sessionState.voting);
  const results = $derived(sessionState.results);
  const remaining = $derived(sessionState.remaining);
  const resultsShown = $derived(topResults(results.counts, store.byId));
  const eligible = $derived(eligibleVoters(results.voters, presence.people.filter((person) => person.writes).length + 1));
  /** Before the live document arrives nothing is started: each start says why it waits (§3). */
  const waits = $derived(store.connectingReason ? t(store.connectingReason) : undefined);
  const timerWord = $derived(!remaining ? '' : remaining.running ? 'running' : remaining.left === 0 ? 'up' : 'paused');
</script>

{#snippet head(icon: IconName, title: string, state?: string)}
  <div class="head">
    <Icon name={icon} size="sm" />
    <h3 class="heading">{title}</h3>
    {#if state}<StateLozenge label={state} tone="info" size="sm" />{/if}
  </div>
{/snippet}

<Stack gap="200">
  <!-- The timer and the vote are the hub's option *Sessions*; private mode and *Bring everyone to me* stay (UC-CNV-05 check 5). -->
  {#if store.hasSessions}
  <section class="section" data-session-section="timer">
    {@render head('timer', t('app.whiteboards.timer'), remaining?.running ? t('app.whiteboards.session_running') : remaining && remaining.left > 0 ? t('app.whiteboards.session_paused') : undefined)}
    {#if remaining}
      <div class="row">
        <span class="clock" role="timer" aria-label={t('app.whiteboards.timer_left', { time: clockOf(remaining.left) })}>{clockOf(remaining.left)}</span>
        <span class="quiet small grow">{t(`app.whiteboards.timer_of_${timerWord}`, { length: lengthOf(sessionState.timer?.length ?? 0) })}</span>
        {#if remaining.running}
          <IconButton size="sm" icon="pause" label={t('app.whiteboards.timer_pause')} onclick={() => session.pauseTimer(Date.now())} />
        {:else if remaining.left > 0}
          <IconButton size="sm" icon="play" label={t('app.whiteboards.timer_resume')} onclick={() => session.resumeTimer(Date.now())} />
        {/if}
        <Button size="sm" tone="subtle" icon="plus" onclick={() => sessionState.addMinute()}>{t('app.whiteboards.timer_minute')}</Button>
        <IconButton size="sm" icon="square" label={t('app.whiteboards.timer_stop')} onclick={() => session.stopTimer()} />
      </div>
    {:else}
      <div class="row end">
        <Select size="sm" label={t('app.whiteboards.timer_minutes')} bind:value={sessionState.timerMinutes} options={['1', '3', '5', '10', '15', '30'].map((n) => ({ value: n, label: n }))} />
        <Button size="sm" tone="secondary" icon="timer" disabledReason={waits} onclick={() => session.startTimer(Number(sessionState.timerMinutes) * 60 * 1000, Date.now())}>{t('app.whiteboards.timer_start')}</Button>
      </div>
    {/if}
    <Switch label={t('app.whiteboards.timer_sound')} hint={t('app.whiteboards.timer_sound_hint')} checked={sessionState.isSoundOn} onchange={(event) => sessionState.setSound(event.currentTarget.checked)} />
  </section>

  <section class="section" data-session-section="vote">
    {@render head('vote', t('app.whiteboards.voting'), voting?.open ? t('app.whiteboards.session_running') : voting ? t('app.whiteboards.vote_ended') : undefined)}
    {#if voting?.open}
      <p class="small">{t('app.whiteboards.voting_per_person', { count: voting.perPerson })}</p>
      <Switch label={t('app.whiteboards.voting_shown_at_end')} hint={t('app.whiteboards.voting_shown_at_end_hint')} checked={voting.shownAtEnd} disabledReason={t('app.whiteboards.vote_fixed')} />
      <Switch label={t('app.whiteboards.anonymous')} checked={voting.anonymous} disabledReason={t('app.whiteboards.vote_fixed')} />
      <p class="quiet small" data-session-fixed>{t('app.whiteboards.vote_fixed')}</p>
      <ProgressBar size="sm" label={t('app.whiteboards.voting')} value={eligible > 0 ? Math.round((results.voters / eligible) * 100) : 0} valueLabel={t('app.whiteboards.voted_of', { voters: String(results.voters), count: String(eligible) })} />
      <p class="quiet small">{t('app.whiteboards.votes_where')}</p>
      <!-- Its own row, as wide as the pane: the vote's settings are another branch. -->
      <div class="wide"><Button tone="primary" onclick={() => session.endVoting()}>{t('app.whiteboards.vote_show')}</Button></div>
    {:else if voting}
      <p class="quiet small">{t('app.whiteboards.voters', { count: String(results.voters) })}</p>
      <ol class="choices" aria-label={t('app.whiteboards.results')}>
        {#each resultsShown as row (row.id)}
          <li><button type="button" class="choice" onclick={() => row.element && store.choose([row.element.id])}>{row.count} · {store.wordsOf(row.element as Element) || t(kindCode((row.element as Element).kind))}</button></li>
        {/each}
      </ol>
      <div><Button size="sm" tone="subtle" onclick={() => session.clearVoting()}>{t('app.whiteboards.voting_clear')}</Button></div>
    {:else}
      <Select size="sm" label={t('app.whiteboards.votes_per_person')} bind:value={sessionState.votesPerPerson} options={['1', '2', '3', '5', '10'].map((n) => ({ value: n, label: n }))} />
      <Switch label={t('app.whiteboards.voting_shown_at_end')} hint={t('app.whiteboards.voting_shown_at_end_hint')} bind:checked={sessionState.isShownAtEnd} />
      <Switch label={t('app.whiteboards.anonymous')} bind:checked={sessionState.isAnonymous} />
      <div><Button size="sm" tone="secondary" icon="vote" disabledReason={waits} onclick={() => sessionState.startVoting()}>{t('app.whiteboards.voting_start')}</Button></div>
    {/if}
  </section>
  {/if}

  <section class="section" data-session-section="private">
    {@render head('eye-off', t('app.whiteboards.private'), sessionState.isPrivate ? t('app.whiteboards.session_running') : undefined)}
    <Switch label={t('app.whiteboards.private_switch')} hint={t('app.whiteboards.private_switch_hint')} checked={sessionState.isPrivate} disabledReason={waits} onchange={(event) => sessionState.setPrivate(event.currentTarget.checked, store.model)} />
    <!-- Why it waits, in words too, as the vote's fixed switches say why they do not change. -->
    {#if waits}<p class="quiet small" data-session-waits>{waits}</p>{/if}
    <p class="quiet small">{t('app.whiteboards.private_honest')}</p>
  </section>

  <section class="section" data-session-section="bring">
    {@render head('locate-fixed', t('app.whiteboards.bring'))}
    <p class="quiet small">{t('app.whiteboards.bring_hint')}</p>
    <div><Button size="sm" icon="locate-fixed" onclick={() => presence.summon()}>{t('app.whiteboards.bring_act')}</Button></div>
  </section>
</Stack>

<style>
  .section { display: grid; gap: var(--sp-100); }
  .wide { display: grid; }
  .section + .section { padding-block-start: var(--sp-200); border-block-start: var(--bw-hairline) solid var(--border-subtle); }
  .head { display: flex; align-items: center; gap: var(--sp-100); }
  .heading { flex: 1 1 auto; margin: 0; font-size: var(--fs-100); font-weight: var(--fw-semibold); }
  .row { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); }
  .row.end { align-items: end; }
  .grow { flex: 1 1 auto; }
  .clock { font-family: var(--font-mono); font-size: var(--fs-200); font-weight: var(--fw-bold); font-variant-numeric: tabular-nums; color: var(--text-primary); }
  .small { margin: 0; font-size: var(--fs-090); }
  .quiet { color: var(--text-secondary); }
  .choices { margin: 0; padding: 0; list-style: none; display: grid; gap: var(--sp-025); }
  .choice { all: unset; cursor: pointer; padding: var(--sp-050); border-radius: var(--r-sm); color: var(--text-primary); }
  .choice:hover, .choice:focus-visible { background: var(--bg-surface-hover); }
</style>
