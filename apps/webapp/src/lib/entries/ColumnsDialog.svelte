<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Columns as the list's own structure (#s10d, UC-WRK-50 check 4): *Give this list columns?* names
  // the stages and which one means done; *Remove this list's columns?* takes them off again. The
  // list and every view stay. `columns:add` makes an open and a done column and places the entries;
  // the stages are written over those two through the columns' own rename, create and reorder, so
  // no entry moves. A write after `columns:add` that fails is named, and what was made stays: the
  // columns exist, and undoing them silently would lose what the person saw being made.
  import { untrack } from 'svelte';
  import { Button, Callout, Dialog, IconButton, Input, Menu, type MenuItem } from '@hubtask/design-system/components';
  import type { BoardSwitch, Bucket } from '@hubtask/sync-engine';

  import { announcer } from '../announce.svelte.ts';
  import { boardLevels, buckets } from '../data/buckets.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import { columnPlan, columnReorders, stagesProblem, type Stage } from './boardlevel.ts';

  interface Props {
    collectionId: string;
    asked: 'give' | 'take';
    onclose: () => void;
    /** After the columns are given or taken off. */
    ondone?: (asked: 'give' | 'take') => void;
  }

  const { collectionId, asked, onclose, ondone }: Props = $props();

  let stages = $state<Stage[]>([
    { name: t('app.view.columns_stage_todo'), isDone: false },
    { name: t('app.view.columns_stage_waiting'), isDone: false },
    { name: t('app.view.columns_stage_done'), isDone: true },
  ]);
  let failure = $state<string | undefined>(undefined);
  /** Set once `columns:add` answered: from then on a failure leaves what was made and offers no retry. */
  let isMade = $state(false);
  let isBusy = $state(false);
  let preview = $state<BoardSwitch | undefined>(undefined);

  const problemOf = (error: unknown) => renderProblem(error as never, messages).message;

  // Taking the columns off is previewed by the server's own dry run, which counts and writes nothing.
  $effect(() => {
    if (asked !== 'take') return;
    untrack(() => {
      boardLevels.switchTo(collectionId, 'NONE', true).then((answer) => (preview = answer), (error) => (failure = problemOf(error)));
    });
  });

  const problem = $derived(asked === 'give' ? stagesProblem(stages) : undefined);
  const groupName = `stages-${crypto.randomUUID()}`;

  function moveItems(index: number): MenuItem[] {
    return [
      { id: 'up', label: t('app.view.columns_move_up'), icon: 'arrow-up', disabledReason: index === 0 ? t('app.view.columns_first') : undefined },
      { id: 'down', label: t('app.view.columns_move_down'), icon: 'arrow-down', disabledReason: index === stages.length - 1 ? t('app.view.columns_last') : undefined },
    ];
  }

  function move(index: number, id: string) {
    const to = id === 'up' ? index - 1 : index + 1;
    if (to < 0 || to >= stages.length) return;
    const next = [...stages];
    [next[index], next[to]] = [next[to] as Stage, next[index] as Stage];
    stages = next;
    announcer.say(t('app.view.columns_moved', { name: next[to]?.name ?? '', position: to + 1, count: next.length }));
  }

  /** The writes after `columns:add`, each named where it fails. */
  async function writeStages() {
    let made: readonly Bucket[];
    try {
      made = await buckets.read(collectionId);
    } catch (error) {
      throw t('app.view.columns_failed_read', { problem: problemOf(error) });
    }
    const plan = columnPlan(stages, made);
    for (const rename of plan.renames) {
      const from = made.find((column) => column.id === rename.id)?.name ?? '';
      try {
        await buckets.update(collectionId, rename.id, { name: rename.name }, rename.version);
      } catch (error) {
        throw t('app.view.columns_failed_rename', { from, to: rename.name, problem: problemOf(error) });
      }
    }
    const taken = [...plan.taken];
    for (const create of plan.creates) {
      try {
        taken[create.index] = (await buckets.create(collectionId, { name: create.name }, crypto.randomUUID())).id;
      } catch (error) {
        throw t('app.view.columns_failed_create', { name: create.name, problem: problemOf(error) });
      }
    }
    const desired = taken.filter((id): id is string => id !== undefined);
    const current = [...made.map((column) => column.id), ...desired.filter((id) => !made.some((column) => column.id === id))];
    for (const each of columnReorders(current, desired)) {
      const name = stages[taken.indexOf(each.id)]?.name ?? '';
      try {
        await buckets.reorder(collectionId, each.id, each.before, crypto.randomUUID());
      } catch (error) {
        throw t('app.view.columns_failed_order', { name, problem: problemOf(error) });
      }
    }
  }

  async function confirm() {
    isBusy = true;
    failure = undefined;
    try {
      if (asked === 'take') {
        await boardLevels.removeColumns(collectionId);
      } else {
        await boardLevels.addColumns(collectionId);
        isMade = true;
        await writeStages();
      }
      announcer.say(t(asked === 'give' ? 'app.view.columns_given' : 'app.view.columns_taken'));
      ondone?.(asked);
      onclose();
    } catch (error) {
      failure = typeof error === 'string' ? error : problemOf(error);
      if (isMade) ondone?.(asked);
    } finally {
      isBusy = false;
    }
  }

  const primary = $derived(
    isMade
      ? undefined
      : asked === 'give'
        ? { label: t('app.view.columns_add'), tone: 'primary' as const, onclick: (): void => void confirm(), isBusy, disabledReason: problem ? t(problem) : undefined }
        : { label: t('app.view.columns_remove'), tone: 'danger' as const, onclick: (): void => void confirm(), isBusy, disabledReason: preview ? undefined : failure ?? t('app.board.level.reading') },
  );
</script>

<Dialog
  size="m"
  isOpen={true}
  onClose={onclose}
  title={t(asked === 'give' ? 'app.view.columns_give_title' : 'app.view.columns_remove_title')}
  dismissLabel={t(isMade ? 'app.sheet_close' : 'app.workspace.cancel')}
  {primary}
>
  {#snippet actions()}{#if !isMade}<Button onclick={onclose}>{t('app.workspace.cancel')}</Button>{/if}{/snippet}
  <p class="lead">{t(asked === 'give' ? 'app.view.columns_give_lead' : 'app.view.columns_remove_lead')}</p>
  {#if asked === 'give'}
    <ol class="stages" aria-label={t('app.view.columns_stages')}>
      {#each stages as stage, index (index)}
        <li class="stage">
          <Menu label={t('app.view.columns_move', { name: stage.name })} items={moveItems(index)} onselect={(id) => move(index, id)}>
            {#snippet trigger(props)}<IconButton icon="grip-vertical" size="sm" tone="subtle" label={t('app.view.columns_move', { name: stage.name })} {...props} />{/snippet}
          </Menu>
          <Input
            label={t('app.view.columns_stage_name', { position: index + 1 })}
            isLabelHidden
            value={stage.name}
            disabledReason={isMade ? t('app.view.columns_made') : undefined}
            oninput={(event: Event) => (stages = stages.map((each, at) => (at === index ? { ...each, name: (event.currentTarget as HTMLInputElement).value } : each)))}
          />
          <label class="done" data-done={stage.isDone ? '' : undefined}>
            <input
              class="dot"
              type="radio"
              name={groupName}
              checked={stage.isDone}
              aria-disabled={isMade ? 'true' : undefined}
              onchange={() => { if (!isMade) stages = stages.map((each, at) => ({ ...each, isDone: at === index })); }}
            />
            <span>{t('app.view.columns_means_done')}</span>
          </label>
        </li>
      {/each}
    </ol>
  {:else if preview}
    <ul class="facts">
      <li>{t('app.view.columns_removed_count', { count: preview.columns_removed })}</li>
    </ul>
  {/if}
  <Callout tone="success" icon="check">{t('app.view.columns_views_stay')}</Callout>
  {#if asked === 'give'}<Callout tone="neutral" icon="repeat">{t('app.view.columns_taken_back')}</Callout>{:else}<Callout tone="neutral" icon="repeat">{t('app.view.columns_done_kept')}</Callout>{/if}
  {#if failure}<p class="failure" role="alert">{failure}</p>{/if}
</Dialog>

<style>
  .lead { margin: 0; color: var(--text-secondary); max-width: 64ch; }
  .failure { margin: 0; color: var(--text-danger); }
  .facts { margin: 0; padding-inline-start: var(--sp-200); }
  .stages { display: grid; gap: var(--sp-100); margin: 0; padding: 0; list-style: none; }
  .stage { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; gap: var(--sp-100); align-items: center; }
  .done { display: inline-flex; gap: var(--sp-100); align-items: center; color: var(--text-subtle); white-space: nowrap; }
  .done[data-done] { color: var(--text-primary); font-weight: var(--fw-semibold); }
  .dot {
    appearance: none;
    flex: none;
    inline-size: var(--sp-200);
    block-size: var(--sp-200);
    margin: 0;
    border: var(--bw-thick) solid var(--border-default);
    border-radius: var(--r-full);
    background: var(--bg-surface);
  }
  .dot:checked { border-color: var(--accent-primary); border-width: var(--sp-050); }
  .dot:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
</style>
