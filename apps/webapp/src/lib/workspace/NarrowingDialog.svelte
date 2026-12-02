<!--
  What a change of structure would stop showing, before it is made (UC-WRK-24 checks 2, 6, 7): the
  levels with how many entries each, the values on entries that stay shown, the views, what would
  pause, and for a hub the collections that keep their own value. *Hide* is the default and undone
  by switching back; *Flatten* moves the hidden entries to the top level and says it is not.

  A level taken out of the ladder (UC-WRK-47 check 6; scene #s4) says first how many entries it
  reaches, then offers per level *Hide* or *Move to* a level of its shape the ladder keeps; the
  move is asked of the server before it is offered for saving (`levels.move_refuses_children`),
  and the level can be put back instead.
-->
<script lang="ts">
  import { Button, Callout, Dialog, Inline, MoveCheck, Radio, Select, Stack, type MoveCheckItem } from '@hubtask/design-system/components';
  import type { StructurePreview, StructureSettings } from '@hubtask/sync-engine';

  import { levelWords } from '../data/levels.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';

  /** What the dialog needs to offer a level's entries a place: names, targets, the check, the way back. */
  export interface Relevel {
    /** A level's name for this place, from its key. */
    nameOf: (key: string) => string;
    /** A level's plural for this place, from its key. */
    pluralOf: (key: string) => string;
    /** The plurals of the levels a removed level held below it. */
    belowOf: (key: string) => readonly string[];
    /** The levels of the new ladder a removed level's entries may move to, honouring the entries below them. */
    targetsOf: (key: string, hasChildren: boolean) => readonly string[];
    isHub: boolean;
    /** Asks the server whether the choices hold; a refusal in words, or nothing. */
    check: (choices: Readonly<Record<string, string>>) => Promise<string | undefined>;
    /** Puts the level back into the draft's ladder; the dialog closes. */
    onputback: (key: string) => void;
  }

  interface Props {
    preview: StructurePreview;
    /** The structure in force now: the levels keep the names they have before the change. */
    settings: StructureSettings | undefined;
    isSaving: boolean;
    relevel?: Relevel;
    /** The level in the columns changes (UC-WRK-47 check 13): the one leaving and the one entering, by name. */
    board?: { readonly leaving?: string; readonly entering: string };
    onconfirm: (narrowing: 'HIDE' | 'FLATTEN', removed: Readonly<Record<string, string>>) => void;
    oncancel: () => void;
  }

  let { preview, settings, isSaving, relevel, board, onconfirm, oncancel }: Props = $props();

  let isOpen = $state(true);
  let narrowing = $state<'HIDE' | 'FLATTEN'>('HIDE');

  const flattens = $derived(preview.flatten.entries);

  // The levels the ladder leaves out, each hidden until the person names a level to move to.
  const removed = $derived(relevel ? (preview.relevel ?? []) : []);
  let choices = $state<Record<string, string>>({});
  const choiceOf = (key: string): string => choices[key] ?? 'HIDE';
  const isMoving = $derived(removed.some((row) => choiceOf(row.from) !== 'HIDE'));

  /** The server's answer to the moves chosen; asked again whenever they change. */
  let refused = $state<string | undefined>(undefined);
  let isChecking = $state(false);
  $effect(() => {
    const asked = Object.fromEntries(removed.map((row) => [row.from, choiceOf(row.from)]));
    refused = undefined;
    if (!relevel || !Object.values(asked).some((choice) => choice !== 'HIDE')) return;
    let isCurrent = true;
    isChecking = true;
    void relevel.check(asked).then((answer) => {
      if (!isCurrent) return;
      refused = answer;
      isChecking = false;
    });
    return () => {
      isCurrent = false;
    };
  });

  function choose(key: string, choice: string) {
    choices = { ...choices, [key]: choice };
  }

  /** Only the level in the columns changes: nothing is hidden, the dialog is the board's preview. */
  const isBoardOnly = $derived(board !== undefined && removed.length === 0 && !preview.narrows);

  const title = $derived.by(() => {
    if (isBoardOnly) return t('app.structure.ladder.board_change_title');
    if (!relevel || removed.length === 0) return t('app.structure.narrowing.title');
    const place = relevel.isHub ? 'hub' : 'collection';
    return removed.length === 1
      ? t(`app.structure.ladder.remove_title_${place}`, { level: relevel.nameOf(removed[0]!.from) })
      : t(`app.structure.ladder.remove_many_${place}`, { count: removed.length });
  });

  const checks = $derived<MoveCheckItem[]>([
    ...removed
      .filter((row) => choiceOf(row.from) !== 'HIDE')
      .map<MoveCheckItem>((row) =>
        refused !== undefined
          ? { id: `move-${row.from}`, tone: 'obstacle', text: refused, way: { label: t('app.structure.ladder.hide_instead'), onselect: () => choose(row.from, 'HIDE') } }
          : { id: `move-${row.from}`, tone: isChecking ? 'warning' : 'ok', text: t('app.structure.ladder.move_ok', { count: row.entries, level: relevel?.nameOf(choiceOf(row.from)) ?? '' }) },
      ),
  ]);

  const primaryLabel = $derived(
    isBoardOnly
      ? t('app.structure.ladder.board_confirm')
      : removed.length === 0
      ? t(narrowing === 'FLATTEN' ? 'app.structure.narrowing.confirm_flatten' : 'app.structure.narrowing.confirm_hide')
      : isMoving
        ? t('app.structure.ladder.confirm_move')
        : t(removed.length === 1 ? 'app.structure.ladder.confirm_hide' : 'app.structure.ladder.confirm_hide_many'),
  );
  const holdReason = $derived(refused !== undefined ? t('app.structure.ladder.move_held') : (isChecking ? t('app.structure.ladder.checking') : undefined));
  const removedChoices = (): Record<string, string> => Object.fromEntries(removed.map((row) => [row.from, choiceOf(row.from)]));
</script>

<Dialog size="m" primary={{ label: primaryLabel, isBusy: isSaving, disabledReason: removed.length > 0 ? holdReason : undefined, onclick: () => onconfirm(narrowing, removedChoices()) }}
  bind:isOpen
  {title}
  dismissLabel={t('app.workspace.cancel')}
  onClose={oncancel}
>
  <div class="narrowing" data-narrowing-dialog>
    <Stack gap="200">
      {#each removed as row (row.from)}
        {@const name = relevel?.nameOf(row.from) ?? row.from}
        {@const targets = relevel?.targetsOf(row.from, row.children > 0) ?? []}
        {@const below = relevel?.belowOf(row.from) ?? []}
        <section class="relevel" data-relevel={row.from} aria-label={name}>
          <Callout tone="neutral" icon="layers"><b>{t('app.structure.ladder.remove_reach', { count: row.entries, level: name, levels: relevel?.pluralOf(row.from) ?? name })}</b>
            {#if row.children > 0}{t('app.structure.ladder.remove_reach_children', { count: row.children, below: below.length > 0 ? new Intl.ListFormat(messages.locale, { type: 'conjunction' }).format(below) : t('app.structure.ladder.entries_word') })}{/if}
            {t('app.structure.ladder.remove_choose')}</Callout>
          <div class="choices" role="radiogroup" aria-label={t('app.structure.ladder.remove_choice', { level: name })}>
            <label class="choice" data-on={choiceOf(row.from) === 'HIDE' ? '' : undefined}>
              <input class="dot" type="radio" name={`relevel-${row.from}`} checked={choiceOf(row.from) === 'HIDE'} onchange={() => choose(row.from, 'HIDE')} />
              <span><b>{t('app.structure.ladder.hide')}</b><small>{t('app.structure.ladder.hide_about')}</small></span>
            </label>
            <div class="choice" data-on={choiceOf(row.from) !== 'HIDE' ? '' : undefined}>
              <input class="dot" id={`relevel-${row.from}-move`} type="radio" name={`relevel-${row.from}`} checked={choiceOf(row.from) !== 'HIDE'} aria-disabled={targets.length === 0 ? 'true' : undefined} aria-describedby={`relevel-${row.from}-about`} onclick={(event) => { if (targets.length === 0) event.preventDefault(); }} onchange={() => targets[0] && choose(row.from, targets[0])} />
              <span>
                <label for={`relevel-${row.from}-move`}><b>{t('app.structure.ladder.move_to')}</b></label>
                {#if targets.length > 0}
                  <span class="target">
                    <Select
                      label={t('app.structure.ladder.move_target', { level: name })}
                      isLabelHidden
                      size="sm"
                      options={targets.map((key) => ({ value: key, label: relevel?.nameOf(key) ?? key }))}
                      bind:value={() => (choiceOf(row.from) === 'HIDE' ? (targets[0] ?? '') : choiceOf(row.from)), (key) => choose(row.from, key)}
                    />
                  </span>
                {/if}
                <small id={`relevel-${row.from}-about`}>{t(targets.length > 0 ? 'app.structure.ladder.move_about' : 'app.structure.ladder.move_none')}</small>
              </span>
            </div>
          </div>
          {#if relevel}
            <Button size="sm" tone="subtle" icon="rotate-ccw" onclick={() => { isOpen = false; relevel.onputback(row.from); }}>{t('app.structure.ladder.put_back', { level: name })}</Button>
          {/if}
        </section>
      {/each}
      {#if board}
        <section class="board" data-board-change aria-label={t('app.structure.ladder.board_change_title')}>
          <Callout tone="neutral" icon="layout-grid">
            {#if board.leaving}<b>{t('app.structure.ladder.board_leaving', { level: board.leaving })}</b>{/if}
            {t('app.structure.ladder.board_entering', { level: board.entering })}</Callout>
        </section>
      {/if}
      {#if removed.length > 0}
        {#if checks.length > 0}
          <MoveCheck label={t('app.structure.ladder.check_label')} items={checks} toneLabels={{ ok: t('app.move.tone_ok'), obstacle: t('app.move.tone_obstacle'), warning: t('app.move.tone_warning') }} />
        {/if}
        <Callout tone="success" icon="check">{t('app.structure.ladder.nothing_deleted')}</Callout>
      {:else if !isBoardOnly}
        <p class="hint">{t('app.structure.narrowing.intro')}</p>
      {/if}
      <ul class="lost">
        {#each removed.length > 0 ? [] : preview.levels as level (level.type)}
          <li data-narrowed-level={level.type}>
            {t('app.structure.narrowing.level', { level: levelWords(settings, level.type, t).label, count: String(level.entries) })}
          </li>
        {/each}
        {#each preview.fields as field (`${field.type}/${field.capability}`)}
          <li data-narrowed-field={field.capability}>
            {t('app.structure.narrowing.field', {
              field: t(`app.structure.field.${field.capability}`),
              level: levelWords(settings, field.type, t).label,
              count: String(field.entries),
            })}
          </li>
        {/each}
        {#each preview.views as view (view)}
          <li data-narrowed-view={view}>{t('app.structure.narrowing.view', { view: t(`app.view.${view}`) })}</li>
        {/each}
        {#if preview.automation.length > 0}
          <li>{t('app.structure.narrowing.automation', { count: String(preview.automation.length) })}</li>
        {/if}
      </ul>
      {#if preview.keeping.length > 0}
        <p class="hint">{t('app.structure.narrowing.keeping_intro')}</p>
        <ul class="lost">
          {#each preview.keeping as kept (kept.container_id)}
            <li data-keeping={kept.container_id}>
              {t('app.structure.narrowing.keeping', {
                name: kept.name,
                settings: kept.settings.map((setting) => t(`app.structure.setting.${setting}`)).join(', '),
              })}
            </li>
          {/each}
        </ul>
      {/if}
      {#if removed.length === 0 && !isBoardOnly}
      <Radio
        label={t('app.structure.narrowing.choice')}
        options={[
          { value: 'HIDE', label: t('app.structure.narrowing.hide'), hint: t('app.structure.narrowing.hide_hint') },
          {
            value: 'FLATTEN',
            label: t('app.structure.narrowing.flatten'),
            hint: t('app.structure.narrowing.flatten_hint', { count: String(flattens) }),
            disabledReason: flattens === 0 ? t('app.structure.narrowing.flatten_nothing') : undefined,
          },
        ]}
        bind:value={() => narrowing, (choice) => (narrowing = choice === 'FLATTEN' ? 'FLATTEN' : 'HIDE')}
      />
      {/if}
    </Stack>
  </div>
  {#snippet actions()}
    <Inline gap="100">
      <Button tone="secondary" onclick={() => { isOpen = false; oncancel(); }}>{t('app.workspace.cancel')}</Button>
    </Inline>
  {/snippet}
</Dialog>

<style>
  .narrowing { max-width: 64ch; }
  .hint { margin: 0; color: var(--text-secondary); }
  .lost { margin: 0; padding-inline-start: var(--sp-300); display: grid; gap: var(--sp-050); }
  /* The message and the choices one width, as in #s4; the way back stands at the start. */
  .relevel { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--sp-100); }
  .relevel > :global(button) { justify-self: start; }
  .choices { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--sp-100); }
  .choice {
    display: flex;
    gap: var(--sp-150);
    align-items: flex-start;
    padding: var(--sp-150);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-md);
    cursor: pointer;
  }
  .choice[data-on] { border-color: var(--accent-primary); background: var(--accent-primary-subtle); }
  .choice > span { display: grid; gap: var(--sp-050); min-inline-size: 0; }
  .choice small { color: var(--text-secondary); font-size: var(--fs-075); }
  .target { display: inline-flex; }
  .dot {
    appearance: none;
    flex: none;
    inline-size: var(--sp-200);
    block-size: var(--sp-200);
    margin: var(--sp-025) 0 0;
    border: var(--bw-thick) solid var(--border-default);
    border-radius: var(--r-full);
    background: var(--bg-surface);
  }
  .dot:checked { border-color: var(--accent-primary); border-width: var(--sp-050); }
  .dot:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
</style>
