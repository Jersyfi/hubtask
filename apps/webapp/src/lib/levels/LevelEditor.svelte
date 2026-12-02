<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The level editor of scene #s3 (UC-WRK-47 checks 2, 3, 15 and 16): the levels in rank order, a
  // level inserted above, between or below, and a level's panel with its names, icon, shape and
  // the answer for its placement. The workspace's at *How we work → Levels*; with `hubId` a hub's
  // own in its settings, where the workspace's levels stand in the rank read-only and a level
  // added belongs to the hub (STRUCTURE at the hub).
  //
  // **The shape order holds before a request leaves**: a new level offers only the shapes between
  // its neighbours, and a level moves only past one of its own shape (`levelorder.ts`). What the
  // server still refuses is said beside the table, its levels by their names (P-12).
  //
  // **Under the release gate** the list stays readable and *Add level* is disabled with its reason
  // as text beside it, never a tooltip; the section message says why at the top.
  //
  // **What the reader may never do is not drawn** (P-05): without STRUCTURE where the levels belong
  // the editor lists them and offers no control.

  import { tick, untrack } from 'svelte';
  import {
    Button, Callout, Checkbox, EmptyState, Icon, IconButton, Input, LevelChip, Menu, Select, Spinner,
    StateLozenge, Switch, type MenuItem,
  } from '@hubtask/design-system/components';
  import { labelTokens } from '@hubtask/design-system';
  import type { IconName } from '@hubtask/design-system/icons';
  import type { Level, LevelChange, TransportError } from '@hubtask/sync-engine';

  import { entryTypes, keyFrom, TYPE_ICONS } from '../data/entrytypes.svelte.ts';
  import { canSwap, childChoices, levelColour, levelLabel, namedParams, shapesAt } from '../data/levelorder.ts';
  import { levelRows } from '../data/levelrows.svelte.ts';
  import FailureNote from '../frame/FailureNote.svelte';
  import { toast } from '../frame/toasts.svelte.ts';
  import { BUNDLED, messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';

  /** Up to thirty levels in use in a workspace (UC-WRK-47 check 9). */
  const MAXIMUM = 30;
  const SHAPE_WORD: Readonly<Record<string, string>> = {
    TASK: 'app.level.shape_task', WORK_PACKAGE: 'app.level.shape_work_package', ACTIVITY: 'app.level.shape_activity',
  };
  const SHAPE_ABOUT: Readonly<Record<string, string>> = {
    TASK: 'app.levels.shape_task_about', WORK_PACKAGE: 'app.levels.shape_work_package_about', ACTIVITY: 'app.levels.shape_activity_about',
  };
  const DEFAULT_ICON: Readonly<Record<string, IconName>> = { TASK: 'task', WORK_PACKAGE: 'work-package', ACTIVITY: 'activity' };

  interface Props {
    /** A hub whose own levels are edited; absent, the workspace's. */
    hubId?: string;
    /** STRUCTURE where the levels belong: at the workspace, or at the hub. */
    mayShape: boolean;
  }

  const { hubId, mayShape }: Props = $props();

  $effect(() => {
    const at = hubId;
    return untrack(() => levelRows.open(at));
  });
  // Workflows' options say whether the editor is offered; a reader who may not shape is refused them.
  $effect(() => {
    if (!mayShape) return;
    return untrack(() => levelRows.watchOptions());
  });
  $effect(() => untrack(() => entryTypes.open()));

  const reading = $derived(levelRows.state);
  const readRefusal = $derived(reading?.status === 'failed' ? renderProblem(reading.error, messages).message : undefined);
  const levels = $derived(levelRows.inUse);
  const isWaiting = $derived(levelRows.isReleaseWaiting);
  const isOffered = $derived(levelRows.isOwnLevelsOn !== false);
  const language = $derived(messages.locale);
  const others = $derived(BUNDLED.map((each) => each.locale).filter((locale) => locale !== language));

  const labelOf = (level: Level) => levelLabel(level, language, t);
  const iconOf = (level: Level) => ((TYPE_ICONS as readonly string[]).includes(level.icon) ? level.icon : DEFAULT_ICON[level.shape] ?? 'tag') as IconName;
  const typesOn = (level: Level) => entryTypes.all.filter((type) => !type.archived && (type.level_key ?? type.level) === (level.system ? level.shape : level.key));
  /** Whether this editor changes the level: a hub's editor only the hub's own. */
  const isMine = (level: Level) => mayShape && !isWaiting && (!hubId || level.hub_id === hubId);
  const colourOf = (level: Level) => levelColour(level, typesOn(level), labelTokens);

  let failure = $state<string | undefined>(undefined);

  /** A refusal in words, each level key it carries said by the level's name. */
  function say(error: unknown) {
    const problem = error as TransportError;
    const params = problem?.params ? namedParams(problem.params as Record<string, string>, levels, language, t) : undefined;
    failure = renderProblem((params ? { ...problem, params } : problem) as TransportError, messages).message;
  }

  // The insert row: where it stands in the rank, its name, icon and shape.
  let inserting = $state<number | undefined>(undefined);
  let newName = $state('');
  let newShape = $state('TASK');
  const offeredShapes = $derived(inserting === undefined ? [] : shapesAt(levels, inserting));

  /** The insert row opens and its name field takes the focus, from the foot and from a grip's menu alike. */
  async function insertAt(position: number) {
    failure = undefined;
    inserting = position;
    newName = '';
    newShape = shapesAt(levels, position)[0] ?? 'TASK';
    await tick();
    document.querySelector<HTMLInputElement>('[data-level-new]')?.focus();
  }

  let isAdding = $state(false);
  async function add() {
    if (inserting === undefined || newName.trim() === '') return;
    isAdding = true;
    failure = undefined;
    try {
      const made = await levelRows.create({
        key: keyFrom(newName), name: newName.trim(), shape: newShape as Level['shape'], icon: (DEFAULT_ICON[newShape] ?? 'tag') as string,
        position: inserting, standalone: inserting === 0, nests: 0, board: false, ...(hubId ? { hub_id: hubId } : {}),
      });
      toast.show({ text: t('app.levels.added', { level: made.name ?? newName.trim() }), tone: 'success' });
      inserting = undefined;
      selected = made.key;
    } catch (error) {
      say(error);
    } finally {
      isAdding = false;
    }
  }

  async function move(level: Level, by: -1 | 1) {
    const index = levels.findIndex((each) => each.key === level.key);
    const body: LevelChange = { position: index + by };
    failure = undefined;
    try {
      const preview = await levelRows.preview(level.key, body);
      if (preview.parents_broken > 0 || preview.ladders_broken > 0) {
        failure = [
          t('app.levels.preview_title', { level: labelOf(level) }),
          preview.parents_broken > 0 ? t('app.levels.preview_parents_broken', { count: String(preview.parents_broken) }) : '',
          preview.ladders_broken > 0 ? t('app.levels.preview_ladders_broken', { count: String(preview.ladders_broken) }) : '',
        ].filter(Boolean).join(' ');
        return;
      }
      await levelRows.change(level, body);
    } catch (error) {
      say(error);
    }
  }

  function rowMenu(level: Level): MenuItem[] {
    const reason = t('app.levels.move_within_shape');
    return [
      { id: 'open', label: t('app.levels.open', { level: labelOf(level) }) },
      { id: 'above', label: t('app.levels.insert_above'), hasSeparatorBefore: true, disabledReason: isWaiting ? t('app.levels.gate_add_reason') : undefined },
      { id: 'below', label: t('app.levels.insert_below'), disabledReason: isWaiting ? t('app.levels.gate_add_reason') : undefined },
      { id: 'up', label: t('app.levels.move_up'), hasSeparatorBefore: true, disabledReason: canSwap(levels, level.key, -1) ? undefined : reason },
      { id: 'down', label: t('app.levels.move_down'), disabledReason: canSwap(levels, level.key, 1) ? undefined : reason },
    ];
  }

  function onRowMenu(level: Level, index: number, id: string) {
    if (id === 'open') selected = level.key;
    else if (id === 'above') void insertAt(index);
    else if (id === 'below') void insertAt(index + 1);
    else if (id === 'up') void move(level, -1);
    else if (id === 'down') void move(level, 1);
  }

  // The panel of one level, its draft kept until saved.
  let selected = $state<string | undefined>(undefined);
  const current = $derived(levels.find((level) => level.key === selected));
  let draft = $state<{ name: string; plural: string; icon: string; standalone: boolean; nests: boolean; depth: string; children: string[]; translations: Record<string, { name: string; plural_name: string }> } | undefined>(undefined);

  $effect(() => {
    const level = current;
    untrack(() => {
      draft = level
        ? {
            name: level.name ?? '', plural: level.plural_name ?? '', icon: iconOf(level), standalone: level.standalone,
            nests: level.nests > 0, depth: String(Math.max(level.nests, 1)), children: [...level.children],
            translations: Object.fromEntries(others.map((locale) => [locale, {
              name: level.translations?.[locale]?.name ?? '', plural_name: level.translations?.[locale]?.plural_name ?? '',
            }])),
          }
        : undefined;
    });
  });

  let isSaving = $state(false);
  async function save() {
    const level = current;
    if (!level || !draft) return;
    const body: LevelChange = {
      name: draft.name.trim() || null, plural_name: draft.plural.trim() || null, icon: draft.icon,
      translations: Object.fromEntries(Object.entries(draft.translations)
        .filter(([, words]) => words.name.trim() !== '')
        .map(([locale, words]) => [locale, { name: words.name.trim(), ...(words.plural_name.trim() ? { plural_name: words.plural_name.trim() } : {}) }])),
      ...(level.system ? {} : {
        standalone: draft.standalone, nests: draft.nests ? Math.min(11, Math.max(1, Number(draft.depth) || 1)) : 0, children: draft.children,
      }),
    };
    isSaving = true;
    failure = undefined;
    try {
      const saved = await levelRows.change(level, body);
      toast.show({ text: t('app.levels.saved', { level: labelOf(saved) }), tone: 'success' });
    } catch (error) {
      say(error);
    } finally {
      isSaving = false;
    }
  }

  const iconItems: MenuItem[] = TYPE_ICONS.map((icon) => ({ id: icon, label: icon, icon }));

</script>

<div class="editor">
  <p class="quiet intro">{t(hubId ? 'app.levels.hub_intro' : 'app.levels.intro')}</p>

  {#if !isOffered}
    <EmptyState kind="settled" title={t('app.levels.not_offered_title')} description={t('app.levels.not_offered')} />
  {:else if !reading || reading.status === 'loading' || reading.status === 'idle'}
    <p class="quiet"><Spinner label={t('app.levels.reading')} /> <span>{t('app.levels.reading')}</span></p>
  {:else if readRefusal}
    <FailureNote problem={readRefusal} />
  {:else}
    {#if isWaiting}
      <Callout tone="info" title={t('app.levels.gate_title')}>{t('app.levels.gate_body')}</Callout>
    {/if}
    <div class="duo" data-panel={current && draft && isMine(current) ? '' : undefined}>
      <div class="list">
        <div class="tbl" role="table" aria-label={t('app.levels.title')} data-shaping={mayShape && !isWaiting ? '' : undefined}>
          <div class="tr th" role="row">
            {#if mayShape && !isWaiting}<span role="columnheader"></span>{/if}
            <span role="columnheader">{t('app.levels.column_rank')}</span>
            <span role="columnheader">{t('app.levels.column_level')}</span>
            <span role="columnheader">{t('app.levels.column_shape')}</span>
            <span role="columnheader" class="types">{t('app.levels.column_types')}</span>
            {#if mayShape && !isWaiting}<span role="columnheader"></span>{/if}
          </div>
          {#each levels as level, index (level.key)}
            {#if inserting === index}{@render insertRow()}{/if}
            <div class="tr" role="row" data-level={level.key} data-selected={selected === level.key ? '' : undefined}>
              {#if mayShape && !isWaiting && !isMine(level)}<span role="cell"></span>{/if}
              {#if isMine(level)}
                <!-- The grip is the keyboard's way to what a drag would do: its menu
                     inserts beside the level and moves it within its shape. -->
                <span role="cell" class="grip">
                  <Menu label={t('app.page.more_for', { name: labelOf(level) })} items={rowMenu(level)} onselect={(id) => onRowMenu(level, index, id)}>
                    {#snippet trigger(props)}<IconButton icon="grip-vertical" size="sm" tone="subtle" label={t('app.page.more_for', { name: labelOf(level) })} {...props} />{/snippet}
                  </Menu>
                </span>
              {/if}
              <span role="cell" class="num">{index + 1}</span>
              <span role="cell" class="tt">
                <span class="ti" data-token={colourOf(level)} aria-hidden="true"><Icon name={iconOf(level)} size="sm" /></span>
                {#if isMine(level)}
                  <button type="button" class="name" onclick={() => (selected = level.key)} aria-expanded={selected === level.key}>{labelOf(level)}</button>
                {:else}
                  <strong class="name">{labelOf(level)}</strong>
                {/if}
                {#if level.system}<StateLozenge shape="tag" icon="lock" label={t('app.levels.system')} />{/if}
                {#if hubId && level.hub_id === hubId}<StateLozenge shape="tag" label={t('app.levels.hub_own')} />{/if}
              </span>
              <span role="cell" class="shape"><span class="sh" data-shape={level.shape} aria-hidden="true"></span>{t(SHAPE_WORD[level.shape] ?? 'app.level.shape_task')}</span>
              <span role="cell" class="types">
                {#each typesOn(level) as type (type.key)}
                  <span class="pc"><span class="ti" data-token={type.color_token?.replace(/^label\./, '') || colourOf(level)} aria-hidden="true"><Icon name={(type.icon ?? iconOf(level)) as IconName} size="sm" /></span>{type.name ?? labelOf(level)}</span>
                {:else}<span class="dim" aria-hidden="true">—</span>{/each}
              </span>
              {#if isMine(level)}
                <span role="cell" class="more" aria-hidden="true"><Icon name="chevron-right" size="sm" /></span>
              {:else if mayShape && !isWaiting}<span role="cell"></span>{/if}
            </div>
          {/each}
          {#if inserting === levels.length}{@render insertRow()}{/if}
        </div>

        {#if mayShape}
          <div class="foot">
            <Button icon="plus" disabledReason={isWaiting ? t('app.levels.gate_add_reason') : levels.length >= MAXIMUM ? t('app.levels.count', { count: String(levels.length), maximum: String(MAXIMUM) }) : undefined} onclick={() => void insertAt(levels.length)}>{t('app.levels.add')}</Button>
            {#if isWaiting}
              <span class="why">{t('app.levels.gate_add_reason')}</span>
            {:else}
              <span class="dim">{t('app.levels.count', { count: String(levels.length), maximum: String(MAXIMUM) })}</span>
            {/if}
          </div>
        {/if}
        {#if failure}<FailureNote problem={failure} />{/if}
      </div>
      {#if current && draft && isMine(current)}{@render panel()}{/if}
    </div>
  {/if}
</div>

{#snippet panel()}
  {#if current && draft}
        <section class="panel" aria-label={labelOf(current)}>
          <header class="ph">
            <span class="ti" data-token={colourOf(current)} aria-hidden="true"><Icon name={iconOf(current)} size="sm" /></span><strong>{labelOf(current)}</strong>
            <span class="sp"><IconButton icon="x" size="sm" tone="subtle" label={t('app.levels.close', { level: labelOf(current) })} onclick={() => (selected = undefined)} /></span>
          </header>
          <div class="pad">
            <div class="fld">
              <Input label={t('app.levels.name')} bind:value={draft.name} />
              <Input label={t('app.levels.plural_name')} bind:value={draft.plural} />
              <div class="iconrow">
                <span class="lbltext" aria-hidden="true">{t('app.levels.icon')}</span>
                <span class="ti md" data-token={colourOf(current)} aria-hidden="true"><Icon name={draft.icon as IconName} size="md" /></span>
                <Menu label={t('app.levels.icon_of', { level: labelOf(current) })} items={iconItems} onselect={(id) => { if (draft) draft.icon = id; }}>
                  {#snippet trigger(props)}<Button size="sm" {...props} aria-label={t('app.levels.icon_change_for', { level: labelOf(current) })}>{t('app.levels.icon_change')}</Button>{/snippet}
                </Menu>
              </div>
            </div>
            {#if others.length > 0}
              <fieldset class="group fld">
                <legend class="lbl">{t('app.levels.translations')}</legend>
                {#each others as locale (locale)}
                  <Input label={t('app.levels.translation_name', { language: locale })} bind:value={draft.translations[locale]!.name} />
                  <Input label={t('app.levels.translation_plural', { language: locale })} bind:value={draft.translations[locale]!.plural_name} />
                {/each}
              </fieldset>
            {/if}
            <!-- The shape is fixed once a level is made (LevelChange), so the three are drawn as the
                 scene's cards with the level's own marked by a check, not a radio's ring (choice
                 489): nothing here looks as if it could be chosen. The reason is the line below. -->
            <div class="group">
              <p class="lbl" id="level-shape">{t('app.levels.shape')}</p>
              <ul class="shapes" aria-labelledby="level-shape">
                {#each ['TASK', 'WORK_PACKAGE', 'ACTIVITY'] as shape (shape)}
                  <li class="opt" data-chosen={current.shape === shape ? '' : undefined} aria-current={current.shape === shape ? 'true' : undefined}>
                    <span class="mk" aria-hidden="true">{#if current.shape === shape}<Icon name="check" size="sm" />{/if}</span>
                    <span><strong class="optname"><span class="sh" data-shape={shape} aria-hidden="true"></span>{t(SHAPE_WORD[shape] ?? '')}</strong><small>{t(SHAPE_ABOUT[shape] ?? '')}</small></span>
                  </li>
                {/each}
              </ul>
              <p class="why">{t('app.levels.shape_fixed')}</p>
            </div>
            <p class="lbl">{t(current.hub_id ? 'app.levels.answer_hub' : 'app.levels.answer')}</p>
            {#if current.system}
              <p class="why">{t('app.levels.system_fixed')}</p>
            {:else}
              {@const above = levels.find((level) => level.key !== current.key && level.children.includes(current.key))}
              <Switch
                label={t('app.levels.standalone')}
                hint={above ? t('app.levels.standalone_for', { level: labelOf(current), parent: labelOf(above) }) : t('app.levels.standalone_top', { level: labelOf(current) })}
                isControlAtEnd
                bind:checked={draft.standalone}
              />
              <Switch label={t('app.levels.nests')} hint={t('app.levels.nests_for', { level: labelOf(current), depth: draft.nests ? draft.depth : '—' })} isControlAtEnd bind:checked={draft.nests} />
              {#if draft.nests}<Input label={t('app.levels.depth')} type="number" min="1" max="11" bind:value={draft.depth} />{/if}
              <fieldset class="group">
                <legend class="lbl">{t('app.levels.children')}</legend>
                {#if current.shape === 'ACTIVITY'}<p class="why">{t('app.levels.children_step')}</p>{/if}
                <div class="below">
                  {#each childChoices(levels, current.key) as child (child.key)}
                    <span class="belowone">
                      <Checkbox
                        label={labelOf(child)}
                        isLabelHidden
                        checked={draft.children.includes(child.key)}
                        onchange={(event) => {
                          const on = (event.currentTarget as HTMLInputElement).checked;
                          if (draft) draft.children = on ? [...draft.children, child.key] : draft.children.filter((key) => key !== child.key);
                        }}
                      />
                      <span aria-hidden="true"><LevelChip name={labelOf(child)} shape={child.shape} colorToken={colourOf(child)} /></span>
                    </span>
                  {/each}
                </div>
                {#if current.shape !== 'ACTIVITY'}<p class="why">{t('app.levels.children_about')}</p>{/if}
              </fieldset>
            {/if}
            <div><Button tone="primary" isBusy={isSaving} busyLabel={t('app.levels.save')} onclick={save}>{t('app.levels.save')}</Button></div>
          </div>
        </section>
  {/if}
{/snippet}

{#snippet insertRow()}
  <div class="tr insert" role="row">
    <span role="cell" aria-hidden="true"><Icon name="plus" size="sm" /></span>
    <span role="cell"><StateLozenge shape="tag" label={t('app.levels.new_tag')} /></span>
    <span role="cell" class="tt">
      <Icon name={DEFAULT_ICON[newShape] ?? 'tag'} size="sm" />
      <Input label={t('app.levels.new_name')} isLabelHidden bind:value={newName} data-level-new onkeydown={(event: KeyboardEvent) => { if (event.key === 'Enter') void add(); if (event.key === 'Escape') inserting = undefined; }} />
    </span>
    <span role="cell"><Select label={t('app.levels.column_shape')} isLabelHidden options={offeredShapes.map((shape) => ({ value: shape, label: t(SHAPE_WORD[shape] ?? '') }))} bind:value={newShape} /></span>
    <span role="cell" class="acts">
      <Button tone="primary" size="sm" isBusy={isAdding} busyLabel={t('app.levels.add_here')} disabledReason={newName.trim() === '' ? t('app.levels.new_name_needed') : undefined} onclick={add}>{t('app.levels.add_here')}</Button>
      <Button size="sm" onclick={() => (inserting = undefined)}>{t('app.levels.cancel')}</Button>
    </span>
    <span role="cell"></span>
  </div>
{/snippet}

<style>
  .quiet { margin: 0; color: var(--text-secondary); }
  .intro { max-inline-size: 70ch; }
  .dim { color: var(--text-subtle); }
  .why { display: block; margin: 0; color: var(--text-secondary); font-size: var(--fs-075); line-height: var(--lh-snug); }
  .lbl { margin: 0; color: var(--text-subtle); font-size: var(--fs-050); font-weight: var(--fw-semibold); text-transform: uppercase; }

  .editor { display: grid; gap: var(--sp-200); container: levels / inline-size; }
  .duo { display: grid; gap: var(--sp-300); grid-template-columns: minmax(0, 1fr); align-items: start; }
  /* design-system-lint-ignore: `primitive.breakpoint.expanded` (905px); a container query cannot read a custom property. */
  @container levels (inline-size >= 905px) {
    .duo[data-panel] { grid-template-columns: minmax(0, 1fr) var(--layout-rail); }
  }

  .tbl { border: var(--bw-hairline) solid var(--border-default); border-radius: var(--r-lg); background: var(--bg-surface); overflow: hidden; }
  .tr {
    display: grid; grid-template-columns: var(--sp-400) minmax(0, 1.3fr) var(--layout-field-xs) minmax(0, 1fr);
    gap: var(--sp-150); align-items: center; min-block-size: var(--sp-500);
    padding-inline: var(--sp-200); border-block-end: var(--bw-hairline) solid var(--border-subtle);
  }
  .tbl[data-shaping] .tr { grid-template-columns: var(--sp-200) var(--sp-400) minmax(0, 1.3fr) var(--layout-field-xs) minmax(0, 1fr) var(--sp-400); }
  .tr:last-child { border-block-end: 0; }
  .th { min-block-size: var(--sp-400); background: var(--bg-surface-sunken); color: var(--text-subtle); font-size: var(--fs-050); font-weight: var(--fw-semibold); text-transform: uppercase; }
  .tr[data-selected] { background: var(--accent-primary-subtle); }
  .insert { min-block-size: var(--sp-600); background: var(--accent-primary-subtle); box-shadow: inset 0 var(--bw-thick) 0 var(--accent-primary); }
  .num { color: var(--text-subtle); font-variant-numeric: tabular-nums; }
  .grip, .dim { color: var(--text-subtle); }
  .tt { display: inline-flex; align-items: center; gap: var(--sp-100); min-inline-size: 0; }
  .name { font: inherit; font-weight: var(--fw-semibold); color: var(--text-primary); background: none; border: 0; padding: 0; cursor: pointer; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  button.name:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); border-radius: var(--r-xs); }
  .shape { display: inline-flex; align-items: center; gap: var(--sp-100); }
  .sh { flex: none; inline-size: var(--layout-level-mark); block-size: var(--layout-level-mark); border: var(--bw-thick) solid currentColor; border-radius: var(--layout-level-markcorner); }
  .sh[data-shape='TASK'] { background: currentColor; }
  .sh[data-shape='WORK_PACKAGE'] { background: linear-gradient(to top, currentColor 50%, transparent 50%); }
  .sh[data-shape='ACTIVITY'] { border-radius: var(--r-full); }
  .types { display: inline-flex; flex-wrap: wrap; gap: var(--sp-050); min-inline-size: 0; }
  /* Scene #s3's type chip: the type's colour tile, then its name. */
  .pc { display: inline-flex; align-items: center; gap: var(--sp-050); max-inline-size: 100%; padding-block: var(--bw-hairline); padding-inline: var(--sp-025) var(--sp-100); border: var(--bw-hairline) solid var(--border-default); border-radius: var(--r-sm); background: var(--bg-surface); font-size: var(--fs-075); white-space: nowrap; }
  .pc .ti { inline-size: var(--sp-200); block-size: var(--sp-200); border-radius: var(--r-xs); }
  .pc .ti :global(svg) { inline-size: var(--sp-150); block-size: var(--sp-150); }
  .acts { display: inline-flex; gap: var(--sp-100); }
  .more { justify-self: end; display: inline-flex; color: var(--text-subtle); }
  .tr[data-selected] .more { color: var(--text-primary); }

  .foot { display: flex; flex-wrap: wrap; align-items: flex-start; gap: var(--sp-150); margin-block-start: var(--sp-150); }
  .foot .why { flex: 1 1 var(--layout-field-sm); margin-block-start: var(--sp-100); }
  .foot .dim { flex: 1 1 var(--layout-field-sm); margin-block-start: var(--sp-100); font-size: var(--fs-075); }
  .ti { display: inline-grid; place-items: center; flex: none; inline-size: var(--sp-250); block-size: var(--sp-250); border-radius: var(--r-sm); background: var(--tile-bg, var(--bg-surface-sunken)); color: var(--tile-fg, var(--text-secondary)); }
  .ti.md { inline-size: var(--layout-level-tile); block-size: var(--layout-level-tile); border-radius: var(--r-md); }
  .ti[data-token='slate'] { --tile-bg: var(--label-slate-bg); --tile-fg: var(--label-slate-fg); }
  .ti[data-token='blue'] { --tile-bg: var(--label-blue-bg); --tile-fg: var(--label-blue-fg); }
  .ti[data-token='teal'] { --tile-bg: var(--label-teal-bg); --tile-fg: var(--label-teal-fg); }
  .ti[data-token='green'] { --tile-bg: var(--label-green-bg); --tile-fg: var(--label-green-fg); }
  .ti[data-token='lime'] { --tile-bg: var(--label-lime-bg); --tile-fg: var(--label-lime-fg); }
  .ti[data-token='amber'] { --tile-bg: var(--label-amber-bg); --tile-fg: var(--label-amber-fg); }
  .ti[data-token='orange'] { --tile-bg: var(--label-orange-bg); --tile-fg: var(--label-orange-fg); }
  .ti[data-token='red'] { --tile-bg: var(--label-red-bg); --tile-fg: var(--label-red-fg); }
  .ti[data-token='magenta'] { --tile-bg: var(--label-magenta-bg); --tile-fg: var(--label-magenta-fg); }
  .ti[data-token='violet'] { --tile-bg: var(--label-violet-bg); --tile-fg: var(--label-violet-fg); }

  .panel { border: var(--bw-hairline) solid var(--border-default); border-radius: var(--r-lg); background: var(--bg-surface); }
  .ph { display: flex; align-items: center; gap: var(--sp-100); padding: var(--sp-150) var(--sp-200); border-block-end: var(--bw-hairline) solid var(--border-subtle); }
  .sp { margin-inline-start: auto; }
  .pad { display: grid; gap: var(--sp-200); padding: var(--sp-200); }
  /* The scene's field grid: each label in a column beside its field. */
  .fld { display: grid; gap: var(--sp-100); }
  .fld :global(.field) { display: grid; grid-template-columns: var(--layout-level-label) minmax(0, 1fr); align-items: center; column-gap: var(--sp-150); }
  .fld :global(.field > .label), .lbltext { color: var(--text-subtle); font-size: var(--fs-075); font-weight: var(--fw-regular); }
  .iconrow { display: grid; grid-template-columns: var(--layout-level-label) auto auto; justify-content: start; align-items: center; gap: var(--sp-150); }
  .shapes { display: grid; gap: var(--sp-100); margin: 0; padding: 0; list-style: none; }
  .opt { display: flex; gap: var(--sp-150); align-items: flex-start; padding: var(--sp-150); border: var(--bw-hairline) solid var(--border-default); border-radius: var(--r-md); }
  .opt[data-chosen] { border-color: var(--accent-primary); background: var(--accent-primary-subtle); }
  .opt small { display: block; color: var(--text-secondary); font-size: var(--fs-075); }
  .optname { display: inline-flex; align-items: center; gap: var(--sp-100); }
  .opt:not([data-chosen]) { color: var(--text-secondary); }
  .mk { display: inline-grid; place-items: center; flex: none; box-sizing: border-box; inline-size: var(--sp-200); block-size: var(--sp-200); margin-block-start: var(--sp-025); border-radius: var(--r-full); }
  .opt[data-chosen] .mk { background: var(--accent-primary); color: var(--text-inverse); }
  .mk :global(svg) { inline-size: var(--sp-150); block-size: var(--sp-150); }
  .below { display: flex; flex-wrap: wrap; gap: var(--sp-100) var(--sp-200); }
  .belowone { display: inline-flex; align-items: center; gap: var(--sp-050); }
  .group { display: grid; gap: var(--sp-100); margin: 0; padding: 0; border: 0; }
  legend.lbl { padding: 0; margin-block-end: var(--sp-100); }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .tr, .tbl[data-shaping] .tr { grid-template-columns: var(--sp-300) minmax(0, 1fr) auto; padding-inline: var(--sp-150); }
    .tbl[data-shaping] .tr { grid-template-columns: var(--sp-300) var(--sp-200) minmax(0, 1fr) auto var(--sp-200); }
    .types { display: none; }
    .tt { flex-wrap: wrap; row-gap: var(--sp-025); padding-block: var(--sp-100); }
    /* One cell a line, while shaping too: the shaping columns left the acts 16 px (#s3 at 390). */
    .insert, .tbl[data-shaping] .insert { grid-template-columns: minmax(0, 1fr); padding-block: var(--sp-100); }
    .insert .acts { flex-wrap: wrap; }
  }
</style>
