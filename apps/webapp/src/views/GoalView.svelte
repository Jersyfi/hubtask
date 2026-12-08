<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One goal (UC-GOL-01 check 9, UC-GOL-02 check 6): its status, confidence and progress, its key
  // results, the entries linked to it and its check-ins, the latest first.
  //
  // **Writes** where the reader may write at the goal's place: change it and its key results (a
  // number from a start to a target, a percentage, reached or not, a milestone waiting on an entry,
  // or a saved summary view's total), link and unlink entries, check in, delete it. A graded goal
  // changes no more; the server says so (`goals.graded`).
  //
  // **The server computes the numbers**: a view's total and a milestone's entry are counted for
  // this reader, and an entry they may not read is not listed (UC-GOL-01 check 5).

  import { referenceState } from '../lib/data/links.ts';
  import { untrack } from 'svelte';

  import FailureNote from '../lib/frame/FailureNote.svelte';
  import {
    Badge, Button, Dialog, EmptyState, Inline, Input, PageHeader, ProgressBar, Select, Skeleton, Stack, Textarea,
    DataTable, DetailPage, type DataColumn, type DataRowMenu, Breadcrumb, ObjectHead, StateLozenge, StatusButton, lozengeLook,
  } from '@hubtask/design-system/components';
  import type { Goal, GoalCheckInList, GoalList, WorkItem } from '@hubtask/sync-engine';

  import { actor } from '../lib/data/account.svelte.ts';
  import { accounts } from '../lib/data/accounts.svelte.ts';
  import { holds, holdsHere, roleOrder } from '../lib/data/capability.svelte.ts';
  import { containers } from '../lib/data/containers.svelte.ts';
  import { engine } from '../lib/data/engine.ts';
  import {
    checkInsPath, goalPath, goals, goalsPath, goalWrite, hubOf, parentChoices, percentOf, percentText, type CheckIn,
  } from '../lib/data/goals.svelte.ts';
  import { people } from '../lib/data/people.svelte.ts';
  import EntryPicker from '../lib/entries/EntryPicker.svelte';
  import { toast } from '../lib/frame/toasts.svelte.ts';
  import { page as frame } from '../lib/frame/page.svelte.ts';
  import { viewport } from '../lib/frame/viewport.svelte.ts';
  import { goalState, goalTone, healthMenu } from '../lib/goals/tone.ts';
  import ObjectHistory from '../lib/history/ObjectHistory.svelte';
  import { formatDateTime } from '../lib/i18n/datetime.ts';
  import { messages, t } from '../lib/i18n/i18n.svelte.ts';
  import { isNoSuchObject, isObjectId, renderProblem } from '../lib/problem.ts';

  interface Props {
    goalId: string;
    onnavigate: (path: string) => void;
  }

  const { goalId, onnavigate }: Props = $props();

  let goal = $state<Goal | undefined>(undefined);
  let refusal = $state<string | undefined>(undefined);
  /** The address names no goal: an id in no id's shape is not asked for at all (UX-5). */
  let isMissing = $state(false);
  $effect(() => {
    if (!isObjectId(goalId)) { isMissing = true; return; }
    const path = goalPath(goalId);
    return untrack(() => engine.subscribe<Goal>({ path }, (next) => {
      if (next.status === 'ready') { goal = next.data; refusal = undefined; isMissing = false; }
      if (next.status === 'failed') {
        isMissing = isNoSuchObject(next.error);
        refusal = isMissing ? undefined : renderProblem(next.error, messages).message;
      }
    }));
  });
  $effect(() => frame.entitle(goal ? goal.title : t('app.goals.goal')));
  $effect(() => frame.locate(goal ? hubOf(goal) : undefined));
  $effect(() => accounts.resolve([goal?.owner_id, ...(goal?.check_ins ?? []).map((each) => each.author_id)]));

  // The period's other goals, for the parent a goal hangs under.
  let siblings = $state<Goal[]>([]);
  $effect(() => {
    const period = goal?.period_id;
    if (!period) return;
    const path = goalsPath(period);
    return untrack(() => engine.subscribe<GoalList>({ path }, (next) => { if (next.status === 'ready') siblings = [...next.data.data]; }));
  });
  const parentName = $derived(goal?.parent_id ? siblings.find((each) => each.id === goal?.parent_id)?.title : undefined);
  const children = $derived(goal ? siblings.filter((each) => each.parent_id === goal?.id) : []);

  // Every check-in, beyond the latest twenty the goal carries.
  let history = $state<GoalCheckInList['data'] | undefined>(undefined);
  let isHistoryAsked = $state(false);
  $effect(() => {
    if (!isHistoryAsked) return;
    const path = checkInsPath(goalId);
    return untrack(() => engine.subscribe<GoalCheckInList>({ path }, (next) => { if (next.status === 'ready') history = next.data.data; }));
  });
  const checkIns = $derived(history ?? goal?.check_ins ?? []);

  // Who may write: WRITE_ITEMS at the goal's place - the hub's role, or the workspace's.
  $effect(() => {
    const hub = hubOf(goal);
    if (hub) return untrack(() => people.open({ hubId: hub }));
  });
  const mayWrite = $derived.by(() => {
    if (!goal || goal.grade !== null) return false;
    const hub = hubOf(goal);
    if (hub) return holds(people.roleOf({ hubId: hub }, actor.account?.id, roleOrder()) ?? undefined, 'WRITE_ITEMS').status === 'permitted';
    return holdsHere('WRITE_ITEMS') === true;
  });

  const placeHub = $derived(hubOf(goal));
  // Said whole per case: a place's name cannot be declined into "von {place}" (German grammar).
  const placeLine = $derived.by(() => {
    if (!placeHub) return t('app.goals.goal_subtitle_workspace');
    const name = containers.find(placeHub)?.name;
    return name ? t('app.goals.goal_subtitle', { place: name }) : t('app.goals.goal_subtitle_unread');
  });
  const personName = (id: string | null | undefined) => (id ? (accounts.nameOf(id) ?? t('app.people.unnamed')) : t('app.goals.nobody'));

  let failure = $state<string | undefined>(undefined);
  async function copyGoal() {
    let made: { id: string; title: string } | undefined;
    const ok = await act(async () => { made = await goals.copy(goalId); });
    if (ok && made) {
      toast.show({ text: t('app.copy.copied', { name: made.title }), tone: 'success' });
      onnavigate(`/goals/${made.id}`);
    }
  }

  async function act(run: () => Promise<unknown>, done?: string): Promise<boolean> {
    failure = undefined;
    try {
      await run();
      if (done) toast.show({ text: done, tone: 'success' });
      return true;
    } catch (error) {
      failure = renderProblem(error as never, messages).message;
      return false;
    }
  }

  const resultColumns = $derived<DataColumn[]>([
    { id: 'title', label: t('app.goals.kr_title'), priority: 1 },
    { id: 'kind', label: t('app.goals.kr_kind'), priority: 3 },
    { id: 'start', label: t('app.goals.kr_start'), align: 'end', priority: 3 },
    { id: 'target', label: t('app.goals.kr_target'), align: 'end', priority: 3 },
    { id: 'current', label: t('app.goals.kr_current'), align: 'end', priority: 2 },
    { id: 'progress', label: t('app.goals.col_progress'), priority: 1, isStatus: true },
  ]);
  type Result = NonNullable<typeof goal>['key_results'][number];
  type Linked = NonNullable<NonNullable<typeof goal>['linked_entries']>[number];
  type CheckInRow = (typeof checkIns)[number];
  const entryColumns = $derived<DataColumn[]>([
    { id: 'entry', label: t('app.goals.entry'), priority: 1 },
    { id: 'done', label: t('app.goals.entry_state'), priority: 1, isStatus: true },
  ]);
  const entryMenu = (entry: Linked): DataRowMenu | undefined =>
    mayWrite ? { label: t('app.page.more_for', { name: entry.title }), items: [{ id: 'unlink', label: t('app.goals.unlink', { title: entry.title }), isDestructive: true }] } : undefined;
  const checkInColumns = $derived<DataColumn[]>([
    { id: 'when', label: t('app.goals.checkin_when'), priority: 2 },
    { id: 'who', label: t('app.goals.checkin_who'), priority: 1 },
    { id: 'status', label: t('app.goals.col_status'), priority: 1, isStatus: true },
    { id: 'confidence', label: t('app.goals.col_confidence'), align: 'end', priority: 3 },
    { id: 'note', label: t('app.goals.checkin_note'), priority: 3 },
  ]);
  const locale = $derived(messages.locale);

  // --- Changing the goal ------------------------------------------------------------------------

  let isChanging = $state(false);
  const draft = $state({ title: '', description: '', status: 'NONE' as Goal['status'], parent: '', owner: '' });
  function openChange() {
    if (!goal) return;
    draft.title = goal.title;
    draft.description = goal.description;
    draft.status = goal.status;
    draft.parent = goal.parent_id ?? '';
    draft.owner = goal.owner_id ?? '';
    isChanging = true;
  }
  const ownerChoices = $derived([
    { value: '', label: t('app.goals.nobody') },
    ...(goal?.owner_id && goal.owner_id !== actor.account?.id ? [{ value: goal.owner_id, label: personName(goal.owner_id) }] : []),
    ...(actor.account ? [{ value: actor.account.id, label: t('app.goals.owner_me') }] : []),
  ]);
  async function saveChange() {
    const at = goal;
    if (!at) return;
    const ok = await act(() => goals.update(at, goalWrite(at, {
      title: draft.title.trim(), description: draft.description, status: draft.status, parent_id: draft.parent, owner_id: draft.owner,
    })), t('app.goals.saved'));
    if (ok) isChanging = false;
  }

  let isDeleting = $state(false);
  let isHistoryOpen = $state(false);
  /** The goal a copy was made from, by its title where it is one of the period's. */
  const historyName = (field: string, value: string) => (field === 'source' ? siblings.find((each) => each.id === value)?.title : undefined);
  async function remove() {
    const at = goal;
    if (!at) return;
    const ok = await act(() => goals.remove(at), t('app.goals.deleted', { title: at.title }));
    if (ok) { isDeleting = false; onnavigate(`/goals?period=${at.period_id}`); }
  }

  // --- Key results ------------------------------------------------------------------------------

  // Up to twenty repeated groups: a page of their own, past a Dialog L (page-system §5.1).
  const openResults = () => onnavigate(`/goals/${goalId}/results`);
  const numberOf = (text: string): number | undefined => {
    const value = Number(text.trim().replace(',', '.'));
    return text.trim() === '' || !Number.isFinite(value) ? undefined : value;
  };
  const valueText = (kind: string, value: number, unit: string) =>
    kind === 'BINARY' ? (value >= 1 ? t('app.goals.kr_reached') : t('app.goals.kr_not_reached'))
      : kind === 'PERCENT' ? t('app.goals.percent', { percent: String(value) })
        : unit ? t('app.goals.kr_value_unit', { value: String(value), unit }) : String(value);

  // --- Linked entries ---------------------------------------------------------------------------

  let isLinking = $state(false);
  let linking = $state<WorkItem | undefined>(undefined);
  const linked = $derived(new Set((goal?.linked_entries ?? []).map((each) => each.id)));
  async function link() {
    if (!goal || !linking) return;
    const ok = await act(() => goals.link(goalId, [linking!.id]), t('app.goals.linked', { title: linking.title }));
    if (ok) { isLinking = false; linking = undefined; }
  }

  // --- Checking in ------------------------------------------------------------------------------

  let isCheckingIn = $state(false);
  const checkIn = $state({ status: 'ON_TRACK' as CheckIn['status'], confidence: '7', note: '', values: {} as Record<string, string> });
  const manualResults = $derived((goal?.key_results ?? []).filter((each) => each.source === 'MANUAL' && each.kind !== 'MILESTONE'));
  function openCheckIn(status?: CheckIn['status']) {
    if (!goal) return;
    checkIn.status = status ?? (goal.status === 'NONE' ? 'ON_TRACK' : goal.status);
    checkIn.confidence = String(goal.confidence ?? 7);
    checkIn.note = '';
    checkIn.values = Object.fromEntries(manualResults.map((each) => [each.id, String(each.current)]));
    isCheckingIn = true;
  }
  const confidence = $derived(numberOf(checkIn.confidence));
  const confidenceError = $derived(confidence === undefined || !Number.isInteger(confidence) || confidence < 0 || confidence > 10 ? t('app.goals.confidence_range') : undefined);
  async function saveCheckIn() {
    if (confidence === undefined || confidenceError) return;
    const values = manualResults
      .map((each) => ({ key_result_id: each.id, value: numberOf(checkIn.values[each.id] ?? '') }))
      .filter((each): each is { key_result_id: string; value: number } => each.value !== undefined);
    const ok = await act(() => goals.checkIn(goalId, { status: checkIn.status, confidence, note: checkIn.note, values }), t('app.goals.checked_in'));
    if (ok) isCheckingIn = false;
  }

  const STATUSES = ['NONE', 'ON_TRACK', 'AT_RISK', 'OFF_TRACK', 'DONE', 'DROPPED'] as const;
</script>

<DetailPage>
  {#snippet top()}
  {#if goal}
    <!-- One head for every object (WB-1, the grammar scene): the goal's key, its title, its status,
         the check-in as the next step, its owner and confidence. -->
    {@const shown = goal}
    <ObjectHead hasActsOnPhone
      objectKey={{ label: t('app.goals.goal'), icon: 'flag', product: 'goals' }}
      meta={placeLine}
      title={shown.title}
      titleLabel={t('app.goals.goal')}
      next={mayWrite ? { label: t('app.goals.check_in'), icon: 'circle-check', onclick: () => openCheckIn() } : undefined}
      secondary={mayWrite ? { label: t('app.goals.change'), onclick: openChange } : undefined}
      person={{ name: personName(shown.owner_id), src: shown.owner_id ? accounts.pictureOf(shown.owner_id) : undefined }}
      trail={viewport.isCompact ? undefined : goalTrail}
      menu={{
        label: t('app.goals.more'),
        items: [
          ...(mayWrite ? [{ id: 'copy', label: t('app.copy.copy_goal'), icon: 'copy' as const }] : []),
          { id: 'history', label: t('app.history.show'), icon: 'clock' as const },
          ...(mayWrite ? [{ id: 'delete', label: t('app.goals.delete'), icon: 'trash' as const, isDestructive: true, hasSeparatorBefore: true }] : []),
        ],
        onselect: (id: string) => {
          if (id === 'copy') void copyGoal();
          if (id === 'history') isHistoryOpen = true;
          if (id === 'delete') isDeleting = true;
        },
      }}
    >
      {#snippet status()}
        {#if mayWrite}
          <!-- The status's ⌄ lists what a check-in gives; choosing one opens the check-in with it. -->
          {@const menu = healthMenu(shown.status, STATUSES.filter((each) => each !== 'NONE'), (each) => t(`app.goals.status_${each}`))}
          <span data-goal-status><StatusButton current={menu.current} statuses={menu.statuses} steps={menu.steps}
            look={lozengeLook('goal', goalState(shown.status))}
            label={t('app.goals.status_button', { state: menu.current.label })}
            menuTitle={t('app.goals.status_menu')}
            onstep={(step) => openCheckIn(step.to.id as CheckIn['status'])}
            closeLabel={t('app.workflows.close')} grabLabel={t('app.workflows.close')} /></span>
        {:else if shown.status !== 'NONE'}<StateLozenge vocabulary="goal" state={goalState(shown.status)} size="md" label={t(`app.goals.status_${shown.status}`)} />{/if}
      {/snippet}
      {#snippet facts()}{#if shown.confidence !== null}<span>{t('app.goals.confidence_of', { value: String(shown.confidence) })}</span>{/if}{/snippet}
    </ObjectHead>
  {:else}
    <PageHeader title={t('app.goals.goal')} isTitleInBar={viewport.isCompact} />
  {/if}
  {/snippet}


  {#if failure}<p class="failure" role="alert">{failure}</p>{/if}

  {#if isMissing}
    <EmptyState kind="unused" icon="flag" title={t('app.goals.missing_title')} description={t('app.goals.missing_body')}>
      {#snippet action()}<Button tone="primary" onclick={() => onnavigate('/goals')}>{t('app.goals.missing_back')}</Button>{/snippet}
    </EmptyState>
  {:else if refusal}
    <FailureNote problem={refusal} />
  {:else if !goal}
    <div aria-busy="true"><Skeleton lines={8} /></div>
  {:else}
    <section class="summary" aria-label={t('app.goals.summary')}>
      <div class="facts">
        {#if parentName && goal.parent_id}<span>{t('app.goals.serves')} <a href={`/goals/${goal.parent_id}`}>{parentName}</a></span>{/if}
        {#if goal.grade !== null}<Badge tone="info">{t('app.goals.graded', { percent: percentText(goal.grade) })}</Badge>{/if}
      </div>
      {#if goal.progress === null}
        <p class="quiet">{t('app.goals.no_progress_hint')}</p>
      {:else}
        <ProgressBar label={t('app.goals.progress_of', { title: goal.title })} value={percentOf(goal.progress)} valueLabel={t('app.goals.percent', { percent: percentText(goal.progress) })} />
      {/if}
      {#if goal.description}<p class="description">{goal.description}</p>{/if}
    </section>

    <section class="block" aria-labelledby="goal-results">
      <div class="head">
        <h2 id="goal-results" class="heading">{t('app.goals.key_results')}</h2>
        {#if mayWrite}<Button size="sm" tone="secondary" icon="pencil" onclick={openResults}>{t('app.goals.edit_results')}</Button>{/if}
      </div>
      <DataTable label={t('app.goals.key_results')} columns={resultColumns} rows={goal.key_results} key={(result: Result) => result.id}>
        {#snippet empty()}<p class="quiet">{t('app.goals.no_results')}</p>{/snippet}
        {#snippet cell(result: Result, column: DataColumn)}
          {#if column.id === 'title'}{result.title}{#if result.live}<span class="note">{t('app.goals.kr_live')}</span>{/if}
          {:else if column.id === 'kind'}{t(`app.goals.kind_${result.kind}`)}{#if result.source === 'VIEW'}<span class="note">{t('app.goals.kr_from_view')}</span>{/if}
          {:else if column.id === 'start'}<span class="number">{result.kind === 'NUMBER' ? valueText(result.kind, result.start, result.unit) : ''}</span>
          {:else if column.id === 'target'}<span class="number">{result.kind === 'NUMBER' ? valueText(result.kind, result.target, result.unit) : ''}</span>
          {:else if column.id === 'current'}
            <span class="number">
              {#if result.kind === 'MILESTONE'}
                {#if result.entry_id}<a href={`/items/${result.entry_id}`}>{result.progress >= 1 ? t('app.goals.kr_reached') : t('app.goals.kr_not_reached')}</a>{/if}
              {:else}{valueText(result.kind, result.current, result.unit)}{/if}
            </span>
          {:else}<span class="progress"><ProgressBar size="sm" label={t('app.goals.progress_of', { title: result.title })} value={percentOf(result.progress)} valueLabel={t('app.goals.percent', { percent: percentText(result.progress) })} /></span>{/if}
        {/snippet}
      </DataTable>
    </section>

    {#if children.length > 0 || goal.child_count > 0}
      <section class="block" aria-labelledby="goal-children">
        <h2 id="goal-children" class="heading">{t('app.goals.children', { count: goal.child_count })}</h2>
        <ul class="plain">
          {#each children as child (child.id)}
            <li><a href={`/goals/${child.id}`}>{child.title}</a> <span class="note">{t('app.goals.percent', { percent: percentText(child.progress) || '0' })}</span></li>
          {/each}
        </ul>
      </section>
    {/if}

    <section class="block" aria-labelledby="goal-entries">
      <div class="head">
        <h2 id="goal-entries" class="heading">{t('app.goals.entries', { done: String(goal.entries.done), total: String(goal.entries.total) })}</h2>
        {#if mayWrite}<Button size="sm" tone="secondary" icon="link" onclick={() => { linking = undefined; isLinking = true; }}>{t('app.goals.link_entry')}</Button>{/if}
      </div>
      <DataTable label={t('app.goals.entries_label')} columns={entryColumns} rows={goal.linked_entries ?? []} key={(entry: Linked) => entry.id}
        menu={entryMenu} onmenu={(entry: Linked) => void act(() => goals.unlink(goalId, entry.id), t('app.goals.unlinked', { title: entry.title }))}
        rowLabel={(entry: Linked) => entry.title} actionsLabel={t('app.goals.actions')} sheetDismissLabel={t('app.page.sheet_close')} sheetGrabLabel={t('app.page.sheet_grab')}>
        {#snippet empty()}<p class="quiet">{t('app.goals.no_entries')}</p>{/snippet}
        {#snippet cell(entry: Linked, column: DataColumn)}
          {#if column.id === 'entry'}<a href={`/items/${entry.id}`}>{entry.title}</a>{#if entry.key}<span class="note">{entry.key}</span>{/if}
          {:else}{@const state = referenceState({ completed: entry.completed, status_name: entry.status_name, status_category: entry.status_category }, t)}<StateLozenge size="sm" vocabulary="category" state={state.state} label={state.label} />{/if}
        {/snippet}
      </DataTable>
    </section>

    <section class="block" aria-labelledby="goal-checkins">
      <h2 id="goal-checkins" class="heading">{t('app.goals.checkins')}</h2>
      <DataTable label={t('app.goals.checkins')} columns={checkInColumns} rows={checkIns} key={(each: CheckInRow) => each.id}>
        {#snippet empty()}<p class="quiet">{t('app.goals.no_checkins')}</p>{/snippet}
        {#snippet cell(each: CheckInRow, column: DataColumn)}
          {#if column.id === 'when'}{formatDateTime(each.created_at, locale)}
          {:else if column.id === 'who'}{personName(each.author_id)}
          {:else if column.id === 'status'}<Badge size="sm" tone={goalTone(each.status)}>{t(`app.goals.status_${each.status}`)}</Badge>
          {:else if column.id === 'confidence'}<span class="number">{t('app.goals.confidence_of', { value: String(each.confidence) })}</span>
          {:else}<span class="clip">{each.note}</span>{/if}
        {/snippet}
      </DataTable>
      {#if !isHistoryAsked && (goal.check_ins?.length ?? 0) >= 20}
        <Inline><Button size="sm" tone="subtle" onclick={() => (isHistoryAsked = true)}>{t('app.goals.all_checkins')}</Button></Inline>
      {/if}
    </section>
  {/if}
</DetailPage>

{#if goal}<ObjectHistory kind="goal" id={goal.id} name={goal.title} nameOf={historyName} bind:isOpen={isHistoryOpen} />{/if}

{#snippet goalTrail()}
  {#if goal}
    {@const at = goal}
    <Breadcrumb label={t('app.goals.trail')} trail={[{ id: 'goals', label: t('app.goals.title'), href: `/goals?period=${at.period_id}` }, { id: 'goal', label: at.title }]}
      expandLabel={t('app.goals.expand_trail')} onnavigate={() => onnavigate(`/goals?period=${at.period_id}`)} />
  {/if}
{/snippet}

{#if isChanging && goal}
  <Dialog size="m" bind:isOpen={isChanging} title={t('app.goals.change')} dismissLabel={t('app.links.cancel')} primary={{ label: t('app.goals.save'), onclick: () => void saveChange(), disabledReason: draft.title.trim() === '' ? t('app.goals.title_needed') : undefined }}>
    <Stack gap="150">
      <Input label={t('app.goals.goal_title')} bind:value={draft.title} maxlength={200} />
      <Textarea label={t('app.goals.description')} bind:value={draft.description} maxlength={10000} />
      <Select label={t('app.goals.col_status')} bind:value={draft.status} options={STATUSES.map((each) => ({ value: each, label: t(`app.goals.status_${each}`) }))} />
      <Select label={t('app.goals.col_owner')} bind:value={draft.owner} options={ownerChoices} />
      <Select label={t('app.goals.parent')} hint={t('app.goals.parent_hint')} bind:value={draft.parent}
        options={[{ value: '', label: t('app.goals.no_parent') }, ...parentChoices(siblings, goal.id).map((each) => ({ value: each.id, label: each.title }))]} />
    </Stack>
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (isChanging = false)}>{t('app.links.cancel')}</Button>
    {/snippet}
  </Dialog>
{/if}

{#if isDeleting && goal}
  <Dialog size="s" bind:isOpen={isDeleting} title={t('app.goals.delete_title', { title: goal.title })} dismissLabel={t('app.links.cancel')} primary={{ label: t('app.goals.delete'), onclick: () => void remove(), tone: 'danger' }}>
    <Stack gap="150">
      <p class="quiet">{t('app.goals.delete_hint')}</p>
    </Stack>
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (isDeleting = false)}>{t('app.links.cancel')}</Button>
    {/snippet}
  </Dialog>
{/if}

{#if isLinking}
  <Dialog size="l" bind:isOpen={isLinking} title={t('app.goals.link_entry')} dismissLabel={t('app.links.cancel')} primary={{ label: t('app.goals.link'), onclick: () => void link(), disabledReason: linking ? undefined : t('app.goals.pick_entry') }}>
    <Stack gap="150">
      <EntryPicker excluded={linked} chosen={linking} onchoose={(item) => (linking = item)} />
    </Stack>
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (isLinking = false)}>{t('app.links.cancel')}</Button>
    {/snippet}
  </Dialog>
{/if}

{#if isCheckingIn && goal}
  <Dialog size="m" bind:isOpen={isCheckingIn} title={t('app.goals.check_in_title', { title: goal.title })} dismissLabel={t('app.links.cancel')} primary={{ label: t('app.goals.check_in'), onclick: () => void saveCheckIn(), disabledReason: confidenceError }}>
    <Stack gap="150">
      <Select label={t('app.goals.col_status')} bind:value={checkIn.status} options={STATUSES.filter((each) => each !== 'NONE').map((each) => ({ value: each, label: t(`app.goals.status_${each}`) }))} />
      <Input label={t('app.goals.col_confidence')} hint={t('app.goals.confidence_hint')} bind:value={checkIn.confidence} inputmode="numeric" error={confidenceError} />
      {#each manualResults as result (result.id)}
        {#if result.kind === 'BINARY'}
          <Select label={result.title} bind:value={checkIn.values[result.id]}
            options={[{ value: '0', label: t('app.goals.kr_not_reached') }, { value: '1', label: t('app.goals.kr_reached') }]} />
        {:else}
          <Input label={result.title} hint={result.kind === 'NUMBER' ? t('app.goals.kr_towards', { target: valueText(result.kind, result.target, result.unit) }) : undefined} bind:value={checkIn.values[result.id]} inputmode="decimal" />
        {/if}
      {/each}
      <Textarea label={t('app.goals.checkin_note')} hint={t('app.goals.checkin_note_hint')} bind:value={checkIn.note} maxlength={5000} />
    </Stack>
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (isCheckingIn = false)}>{t('app.links.cancel')}</Button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .summary, .block { display: flex; flex-direction: column; gap: var(--sp-100); min-width: 0; }
  .facts { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-150); color: var(--text-secondary); font-size: var(--fs-075); }
  .head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--sp-100); }
  /* The entry's section head (FoldingSection, H-6): one look for every object's parts. */
  .heading { margin: 0; font-family: var(--font-display); font-size: var(--fs-200); font-weight: var(--fw-semibold); line-height: var(--lh-tight); }
  .description { margin: 0; white-space: pre-wrap; }
  .quiet { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .failure { margin: 0; color: var(--text-danger); font-size: var(--fs-075); }
  .note { margin-inline-start: var(--sp-050); color: var(--text-subtle); font-size: var(--fs-075); }
  .number { text-align: end; font-variant-numeric: tabular-nums; white-space: nowrap; }
  .progress { display: block; min-width: var(--layout-board-column); }
  .clip { display: block; max-inline-size: var(--layout-panel-width); white-space: pre-wrap; }
  .plain { margin: 0; padding-inline-start: var(--sp-200); }
</style>
