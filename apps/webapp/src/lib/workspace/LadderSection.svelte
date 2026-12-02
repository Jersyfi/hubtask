<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A hub's or a collection's ladder in its settings (scene #s4; UC-WRK-47 checks 5, 9 and 13):
  // where it comes from, where it starts - a preset, a template, the workspace's levels -, and the
  // rungs in `LadderEditor`, each answer with its source. The ladder keeps the workspace's rank
  // order (`levels.rank_order`), so the grip holds a rung's acts and nothing reorders.
  // It changes the panel's one draft; the save bar saves it with the rest.

  import { tick, untrack, type Snippet } from 'svelte';

  import { Icon, IconButton, Input, LadderEditor, Menu, Select, SourceChip, Button, type IconName, type MenuItem, type Rung, type RungColumn } from '@hubtask/design-system/components';
  import { labelTokens } from '@hubtask/design-system';
  import type { ConfigTemplate, ConfigTemplateList, Container, EffectiveStructure, LadderLevel, Level, Preset } from '@hubtask/sync-engine';

  import { announcer } from '../announce.svelte.ts';
  import { entryTypes } from '../data/entrytypes.svelte.ts';
  import { levelColour, levelLabel } from '../data/levelorder.ts';
  import { levelRows } from '../data/levelrows.svelte.ts';
  import { presetName, presets, presetValue } from '../data/presets.svelte.ts';
  import { containers } from '../data/containers.svelte.ts';
  import { config } from '../data/config.svelte.ts';
  import { optionWord, templateWordCode } from '../data/customfields.ts';
  import { workspaceLook } from '../data/workspacelook.svelte.ts';
  import { messages, naming as namingWords, t } from '../i18n/i18n.svelte.ts';
  import ContainerMark from './ContainerMark.svelte';
  import { holdsTemplateLadder } from './templateLadder.ts';
  import { addRung, belowOf, chooseBoard, LADDER_MAX, ladderOfPreset, nameRung, removeRung, sourceOf, switchRung } from './ladderDraft.ts';

  interface Props {
    container: Container;
    structure: EffectiveStructure;
    /** The ladder as the draft holds it. */
    ladder: readonly LadderLevel[];
    /** Why the ladder cannot be changed here: the lock and who set it. */
    lockReason?: string;
    /** A refusal of the last save that concerns the ladder, said under it. */
    refusal?: string;
    onchange: (ladder: LadderLevel[]) => void;
    /** The reset of a ladder set here, beside where it comes from (UC-WRK-23 check 3). */
    reset?: Snippet;
  }

  const { container, structure, ladder, lockReason, refusal, onchange, reset }: Props = $props();

  const isHub = $derived(container.type === 'HUB');
  const hubId = $derived(isHub ? container.id : (container.parent_id ?? undefined));
  $effect(() => {
    const at = hubId;
    return untrack(() => levelRows.open(at));
  });
  $effect(() => untrack(() => entryTypes.open()));

  // The refusal is drawn as a note under the ladder; it is said once as it appears.
  $effect(() => {
    const said = refusal;
    if (said) untrack(() => announcer.say(said));
  });

  const rank = $derived(levelRows.inUse);
  const language = $derived(messages.locale);
  const levelOf = (key: string): Level | undefined => rank.find((level) => level.key === key);
  const typesOn = (level: Level) => entryTypes.all.filter((type) => !type.archived && (type.level_key ?? type.level) === (level.system ? level.shape : level.key));
  const colourOf = (key: string): string | undefined => {
    const level = levelOf(key);
    return level ? levelColour(level, typesOn(level), labelTokens) : undefined;
  };
  /** The level's name in this place: the ladder's, else the workspace's in the reader's language. */
  const workspaceName = (rung: Pick<LadderLevel, 'key' | 'shape'>): string => {
    const level = levelOf(rung.key);
    return level ? levelLabel(level, language, t) : t('app.item.type_name', { type: String(rung.shape) });
  };
  const nameOf = (rung: LadderLevel): string => rung.name?.trim() || workspaceName(rung);

  const rungs = $derived<Rung[]>(
    ladder.map((rung) => {
      const name = nameOf(rung);
      const below = belowOf(rung, ladder, rank);
      const under = below ? ladder.find((each) => each.key === below) : undefined;
      const level = levelOf(rung.key);
      // A level's types are drawn where it offers more than its one (scene #s4's Story).
      const offered = level ? typesOn(level) : [];
      return {
        key: rung.key,
        name,
        shape: String(rung.shape),
        colorToken: colourOf(rung.key),
        below: under ? { name: nameOf(under), shape: String(under.shape), colorToken: colourOf(under.key) } : undefined,
        types: offered.length > 1 ? offered.map((type) => ({ key: type.key, name: type.name ?? name, icon: type.icon as IconName, colorToken: type.color_token ?? undefined })) : undefined,
        canStandAlone: rung.standalone ?? levelOf(rung.key)?.standalone ?? false,
        canNest: (rung.nests ?? levelOf(rung.key)?.nests ?? 0) > 0,
        isBoard: rung.board === true,
        insertLabel: t('app.structure.ladder.insert', { level: name }),
        removeLabel: t('app.structure.ladder.remove', { level: name }),
      };
    }),
  );

  // ---------------------------------------------------------------------------------------------
  // Where it comes from, and where it starts
  // ---------------------------------------------------------------------------------------------

  const source = $derived((structure.sources?.levels as string | undefined) ?? 'DEFAULT');
  const isChosenHere = $derived((source === 'HUB' && isHub) || source === 'COLLECTION');
  const hub = $derived(!isHub && container.parent_id ? containers.find(container.parent_id) : undefined);
  const workspace = $derived(workspaceLook.name);
  const isLocked = $derived(lockReason !== undefined);

  // The template the hub took (#s10f's *Started from*, the hub's applied-template record) whose
  // ladder the hub still holds as it came: #s4's *From a template: Scrum team*.
  let hubTemplates = $state<readonly ConfigTemplate[]>([]);
  $effect(() => {
    const at = isHub ? container.id : undefined;
    if (!at) return;
    return untrack(() => config.templates((next: { status: string; data?: ConfigTemplateList }) => {
      if (next.status === 'ready' && Array.isArray(next.data?.data)) hubTemplates = next.data.data;
    }, at));
  });
  /** A template's word as the reader reads it, and as names are stored (`naming`: the account's or the workspace's language). */
  const templateWords = (template: ConfigTemplate, text: string): string[] => {
    if (template.origin !== 'HUBTASK') return [text];
    const code = templateWordCode(text);
    const stored = namingWords.t(code);
    return [optionWord(text, { has: (each) => messages.has(each), t: (each) => t(each) }), ...(stored !== code ? [stored] : [])];
  };
  const templateName = (template: ConfigTemplate): string =>
    template.origin === 'HUBTASK' ? t(`app.structure.preset.${template.key.toUpperCase()}`) : template.name;
  const ladderTemplate = $derived(
    isHub && source === 'HUB'
      ? hubTemplates.find((template) => template.taken_version !== null && template.taken_version !== undefined &&
          holdsTemplateLadder(template, structure.settings?.ladder ?? [], (text) => templateWords(template, text)))
      : undefined,
  );
  const TEMPLATE_START = 'template:';

  const provenance = $derived(
    ladderTemplate
      ? t('app.structure.ladder.from_template_hub', { template: templateName(ladderTemplate) })
      : isChosenHere
      ? t(isHub ? 'app.structure.ladder.chosen_hub' : 'app.structure.ladder.chosen_collection')
      : source === 'HUB' && hub
        ? t('app.structure.ladder.inherited_hub', { name: hub.name })
        : t('app.structure.ladder.inherited_workspace', { name: workspace ?? '' }),
  );

  type Start = 'preset' | 'template' | 'levels';
  const builtIn = $derived(presets.all.filter((preset) => preset.key));
  const templates = $derived(presets.all.filter((preset) => !preset.key));
  let start = $state<Start>(untrack(() => (structure.preset_id ? 'template' : structure.preset ? 'preset' : 'levels')));
  let startedFrom = $state<string | undefined>(untrack(() => structure.preset ?? structure.preset_id ?? undefined));
  const startName = $props.id();
  // The template's start, once the record is read, unless the reader chose another start already.
  let hasChosenStart = false;
  $effect(() => {
    const taken = ladderTemplate;
    if (!taken || untrack(() => hasChosenStart)) return;
    start = 'template';
    startedFrom = `${TEMPLATE_START}${taken.key}`;
  });
  /** The saved templates, and the template whose ladder the hub holds. */
  const templateOptions = $derived([
    ...(ladderTemplate ? [{ value: `${TEMPLATE_START}${ladderTemplate.key}`, label: templateName(ladderTemplate) }] : []),
    ...templates.map((preset) => ({ value: presetValue(preset), label: presetName(preset) })),
  ]);

  /** The chosen preset's levels in this workspace's words, said under its chips (UC-WRK-47 check 5). */
  const chosenPreset = $derived(start === 'preset' ? presets.find(startedFrom) : undefined);
  const presetBrings = $derived(
    chosenPreset
      ? t('app.structure.ladder.preset_brings', {
          preset: presetName(chosenPreset),
          levels: new Intl.ListFormat(language, { type: 'conjunction' }).format(ladderOfPreset(chosenPreset.settings).map(nameOf)),
        })
      : undefined,
  );

  function startFrom(preset: Preset) {
    if (isLocked) return;
    hasChosenStart = true;
    startedFrom = presetValue(preset);
    start = preset.key ? 'preset' : 'template';
    onchange(ladderOfPreset(preset.settings));
  }

  /** A saved template's ladder, or the taken template's again: the ladder the hub saved from it. */
  function chooseTemplate(value: string) {
    if (isLocked) return;
    if (ladderTemplate && value === `${TEMPLATE_START}${ladderTemplate.key}`) {
      hasChosenStart = true;
      start = 'template';
      startedFrom = value;
      onchange([...(structure.settings?.ladder ?? [])]);
      return;
    }
    const preset = presets.find(value);
    if (preset) startFrom(preset);
  }

  // ---------------------------------------------------------------------------------------------
  // The rungs
  // ---------------------------------------------------------------------------------------------

  const addable = $derived(rank.filter((level) => !ladder.some((rung) => rung.key === level.key)));
  const addItems = $derived<MenuItem[]>(addable.map((level) => ({ id: level.key, label: levelLabel(level, language, t) })));

  function add(key: string) {
    const level = levelOf(key);
    if (!level || isLocked) return;
    hasChosenStart = true;
    start = 'levels';
    onchange(addRung(ladder, level, rank));
  }

  /** The rung whose name for this place is being written. */
  let naming = $state<string | undefined>(undefined);
  const namingRung = $derived(naming ? ladder.find((rung) => rung.key === naming) : undefined);

  function gripItems(rung: Rung): MenuItem[] {
    return [
      { id: 'name', label: t('app.structure.ladder.name_here'), icon: 'pencil', disabledReason: lockReason },
      { id: 'remove', label: rung.removeLabel, icon: 'x', isDestructive: true, disabledReason: lockReason ?? (ladder.length <= 1 ? t('app.structure.ladder.last') : undefined) },
    ];
  }

  function onGrip(rung: Rung, id: string) {
    if (id === 'name') void nameHere(rung.key);
    if (id === 'remove') remove(rung.key);
  }

  /** The name field opens under the ladder and takes the focus, as the menu's item said. */
  async function nameHere(key: string) {
    naming = key;
    await tick();
    document.querySelector<HTMLInputElement>('[data-ladder-name]')?.focus();
  }

  function remove(key: string) {
    if (isLocked || ladder.length <= 1) return;
    if (naming === key) naming = undefined;
    hasChosenStart = true;
    start = 'levels';
    onchange(removeRung(ladder, key));
  }

  const COLUMN_WORDS: Record<RungColumn, string> = {
    below: 'app.structure.ladder.children',
    standalone: 'app.structure.ladder.standalone',
    nests: 'app.structure.ladder.nests',
    board: 'app.structure.ladder.board',
  };

  function chipOf(rung: Rung, column: RungColumn) {
    const own = ladder.find((each) => each.key === rung.key);
    const fromWorkspace = !own || sourceOf(own, column, ladder, rank) === 'workspace';
    const fromHub = !fromWorkspace && source === 'HUB' && !isHub;
    const value =
      column === 'below' ? (rung.below?.name ?? t('app.structure.ladder.nothing'))
      : column === 'standalone' ? t(rung.canStandAlone ? 'app.structure.ladder.yes' : 'app.structure.ladder.no')
      : column === 'nests' ? t(rung.canNest ? 'app.structure.ladder.yes' : 'app.structure.ladder.no')
      : t(rung.isBoard ? 'app.structure.ladder.yes' : 'app.structure.ladder.no');
    return {
      label: t(fromWorkspace ? 'app.structure.ladder.from_workspace' : fromHub ? 'app.structure.ladder.from_hub' : 'app.structure.ladder.decided_here'),
      isSetHere: !fromWorkspace && !fromHub,
      detailsLabel: t('app.structure.ladder.where_value', { column: t(COLUMN_WORDS[column]), level: rung.name }),
      value,
      source: t(fromWorkspace ? 'app.structure.ladder.set_by_workspace' : fromHub ? 'app.structure.ladder.set_by_hub' : 'app.structure.ladder.set_here'),
    };
  }
</script>

{#snippet sourceOfRung(rung: Rung, column: RungColumn)}
  {#if column !== 'board' || rung.isBoard}
    {@const chip = chipOf(rung, column)}
    <SourceChip label={chip.label} isSetHere={chip.isSetHere} detailsLabel={chip.detailsLabel} value={chip.value} source={chip.source} />
  {/if}
{/snippet}

<!-- An arrow points where the path goes: along it, or down where a phone stacks the steps. -->
{#snippet arrow()}
  <li class="arrow" aria-hidden="true"><span class="along"><Icon name="arrow-right" size="sm" /></span><span class="down"><Icon name="arrow-down" size="sm" /></span></li>
{/snippet}

{#snippet gripOf(rung: Rung)}
  <Menu label={t('app.structure.ladder.more', { level: rung.name })} items={gripItems(rung)} onselect={(id) => onGrip(rung, id)}>
    {#snippet trigger(props)}<IconButton icon="grip-vertical" size="sm" tone="subtle" label={t('app.structure.ladder.more', { level: rung.name })} {...props} />{/snippet}
  </Menu>
{/snippet}

{#snippet addOf(reason: string | undefined)}
  <Menu label={t('app.structure.ladder.add')} items={addItems} onselect={add}>
    {#snippet trigger(props)}
      <Button size="sm" icon="plus" disabledReason={reason ?? (addItems.length === 0 ? t('app.structure.ladder.add_none') : undefined)} {...props}>{t('app.structure.ladder.add')}</Button>
    {/snippet}
  </Menu>
{/snippet}

<div class="ladder" data-ladder>
  <section class="part" aria-labelledby={`${startName}-from`}>
    <h3 class="label" id={`${startName}-from`}>{t('app.structure.ladder.where_from')}</h3>
    <ol class="path">
      <li class="step soft">{t('app.structure.ladder.installation')} <small>{t('app.structure.ladder.installation_about')}</small></li>
      {@render arrow()}
      <li class="step soft">
        {workspace ? t('app.structure.ladder.workspace', { name: workspace }) : t('app.structure.ladder.workspace_plain')}
        <small>{t('app.structure.ladder.workspace_levels', { count: rank.length })}</small>
        <span class="tag"><Icon name={isLocked ? 'lock' : 'lock-open'} size="sm" />{t(isLocked ? 'app.structure.ladder.locked' : 'app.structure.ladder.not_locked')}</span>
      </li>
      {@render arrow()}
      {#if isHub}
        <li class="step" aria-current="true"><ContainerMark look={container} size="sm" hasDefaultTile />{t('app.structure.ladder.this_hub')} <small>{t('app.structure.ladder.chooses_here')}</small></li>
        {@render arrow()}
        <li class="step soft">{t('app.structure.ladder.its_collections')} <small>{t('app.structure.ladder.inherit')}</small></li>
      {:else}
        <li class="step soft">{#if hub}<ContainerMark look={hub} size="sm" hasDefaultTile />{/if}{hub ? t('app.structure.ladder.the_hub', { name: hub.name }) : t('app.structure.ladder.this_hub')} <small>{t('app.structure.ladder.hub_about')}</small></li>
        {@render arrow()}
        <li class="step" aria-current="true">{t('app.structure.ladder.this_collection')} <small>{t('app.structure.ladder.chooses_here')}</small></li>
      {/if}
    </ol>
    <p class="note" data-ladder-provenance>{provenance}</p>
    {#if reset}<span class="reset">{@render reset()}</span>{/if}
  </section>

  <fieldset class="part starts">
    <legend class="label">{t('app.structure.ladder.title')}</legend>
    <div class="cards">
      <div class="card" data-on={start === 'preset' ? '' : undefined}>
        <label class="head">
          <input class="dot" type="radio" name={`${startName}-start`} value="preset" checked={start === 'preset'} aria-disabled={isLocked ? 'true' : undefined} onchange={() => { hasChosenStart = true; start = 'preset'; }} />
          <b>{t('app.structure.ladder.from_preset')}</b>
        </label>
        <span class="chips">
          {#each builtIn as preset (presetValue(preset))}
            {@const isChosen = start === 'preset' && startedFrom === presetValue(preset)}
            <button type="button" class="chip" aria-pressed={isChosen} aria-label={isChosen ? t('app.structure.ladder.preset_chosen', { preset: presetName(preset) }) : undefined} aria-describedby={isChosen && presetBrings ? `${startName}-brings` : undefined} aria-disabled={isLocked ? 'true' : undefined} onclick={() => startFrom(preset)}>{presetName(preset)}</button>
          {/each}
        </span>
        {#if presetBrings}<small id={`${startName}-brings`}>{presetBrings}</small>{/if}
      </div>
      <div class="card" data-on={start === 'template' ? '' : undefined}>
        <label class="head">
          <input class="dot" type="radio" name={`${startName}-start`} value="template" checked={start === 'template'} aria-disabled={isLocked ? 'true' : undefined} onchange={() => { hasChosenStart = true; start = 'template'; }} />
          <b>{t('app.structure.ladder.from_template')}</b>
        </label>
        <span class="pick">
          <Select
            label={t('app.structure.ladder.from_template')}
            isLabelHidden
            size="sm"
            placeholder={t('app.structure.ladder.template_choose')}
            disabledReason={lockReason ?? (templateOptions.length === 0 ? t('app.structure.ladder.template_none') : undefined)}
            options={templateOptions}
            bind:value={() => (start === 'template' ? (startedFrom ?? '') : ''), (value) => chooseTemplate(value)}
          />
        </span>
      </div>
      <div class="card" data-on={start === 'levels' ? '' : undefined}>
        <label class="head">
          <input class="dot" type="radio" name={`${startName}-start`} value="levels" checked={start === 'levels'} aria-disabled={isLocked ? 'true' : undefined} onchange={() => { hasChosenStart = true; start = 'levels'; }} />
          <b>{t('app.structure.ladder.from_levels')}</b>
        </label>
        <small>{t('app.structure.ladder.from_levels_about')}</small>
      </div>
    </div>
  </fieldset>

  <LadderEditor
    {rungs}
    heads={{ level: t('app.structure.ladder.level'), below: t('app.structure.ladder.children'), standalone: t('app.structure.ladder.standalone'), nests: t('app.structure.ladder.nests'), board: t('app.structure.ladder.board') }}
    nothingLabel={t('app.structure.ladder.nothing')}
    boardOnlyLabel={t('app.structure.ladder.board_only')}
    boardLevelLabel={t('app.structure.ladder.board_level')}
    addLabel={t('app.structure.ladder.add')}
    countLabel={t('app.structure.ladder.count', { count: String(ladder.length), max: String(LADDER_MAX) })}
    fullReason={t('app.structure.ladder.full')}
    disabledReason={lockReason}
    lastReason={t('app.structure.ladder.last')}
    {refusal}
    source={sourceOfRung}
    grip={gripOf}
    add={addOf}
    onRemove={remove}
    onStandAlone={(key, on) => onchange(switchRung(ladder, key, 'standalone', on, rank))}
    onNest={(key, on) => onchange(switchRung(ladder, key, 'nests', on, rank))}
    onBoard={(key) => onchange(chooseBoard(ladder, key))}
  />

  {#if namingRung}
    <div class="naming" data-ladder-naming={namingRung.key}>
      <Input
        label={t('app.structure.ladder.name_of', { level: workspaceName(namingRung) })}
        hint={t('app.structure.ladder.name_hint', { level: workspaceName(namingRung) })}
        maxlength={60}
        data-ladder-name
        value={namingRung.name ?? ''}
        oninput={(event: Event) => onchange(nameRung(ladder, namingRung.key, (event.currentTarget as HTMLInputElement).value))}
      />
      <!-- The plural beside the name: a child section and a group's count read it (#s7 *Sub-tasks*). -->
      <Input
        label={t('app.structure.ladder.plural_of', { level: nameOf(namingRung) })}
        hint={t('app.structure.ladder.plural_hint')}
        maxlength={60}
        value={namingRung.plural_name ?? ''}
        oninput={(event: Event) => onchange(nameRung(ladder, namingRung.key, (event.currentTarget as HTMLInputElement).value, 'plural_name'))}
      />
      <Button size="sm" tone="secondary" onclick={() => (naming = undefined)}>{t('app.structure.ladder.name_done')}</Button>
    </div>
  {/if}
</div>

<style>
  .ladder { display: grid; gap: var(--sp-250); min-inline-size: 0; padding: var(--sp-150) var(--sp-250); }
  .part { display: grid; gap: var(--sp-100); min-inline-size: 0; margin: 0; padding: 0; border: 0; }
  /* The scene's small heads over each part. */
  .label { margin: 0 0 var(--sp-100); padding: 0; color: var(--text-subtle); font-size: var(--fs-065); font-weight: var(--fw-semibold); text-transform: uppercase; letter-spacing: var(--ls-caps); }
  .note { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .reset { justify-self: start; }
  .reset:empty { display: none; }

  /* The scene's four steps on one line: a step narrows and wraps its own words before the path wraps. */
  .path { display: flex; flex-wrap: nowrap; align-items: center; gap: var(--sp-100); margin: 0; padding: 0; list-style: none; }
  .step {
    display: inline-flex;
    flex: 0 1 auto;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--sp-025) var(--sp-100);
    min-inline-size: 0;
    padding: var(--sp-100) var(--sp-150);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-md);
    background: var(--bg-surface);
    box-shadow: var(--shadow-raised);
    font-weight: var(--fw-semibold);
  }
  .step small { color: var(--text-subtle); font-weight: var(--fw-regular); }
  /* What the place inherits or passes on: dashed and quiet; the place itself stands raised. */
  .step.soft { border-style: dashed; box-shadow: none; color: var(--text-secondary); font-weight: var(--fw-regular); }
  .arrow { display: inline-flex; color: var(--text-subtle); }
  .arrow > span { display: inline-flex; }
  .arrow .down { display: none; }
  .tag {
    display: inline-flex;
    align-items: center;
    gap: var(--sp-050);
    padding: 0 var(--sp-050);
    border-radius: var(--r-xs);
    background: var(--status-neutral-surface);
    color: var(--status-neutral-text);
    font-family: var(--font-mono);
    font-size: var(--fs-050);
    text-transform: uppercase;
  }

  .cards { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--sp-100); }
  .card {
    display: flex;
    flex-direction: column;
    gap: var(--sp-100);
    min-inline-size: 0;
    padding: var(--sp-150);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-md);
  }
  .card[data-on] { border-color: var(--accent-primary); background: var(--accent-primary-subtle); }
  .card small { color: var(--text-secondary); font-size: var(--fs-075); padding-inline-start: var(--sp-300); }
  .head { display: inline-flex; align-items: center; gap: var(--sp-150); cursor: pointer; }
  .chips, .pick { display: flex; flex-wrap: wrap; gap: var(--sp-050); padding-inline-start: var(--sp-300); }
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
  .dot:focus-visible, .chip:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  .chip {
    display: inline-flex;
    align-items: center;
    padding: 0 var(--sp-100);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-full);
    background: var(--bg-surface);
    color: var(--text-secondary);
    font: inherit;
    font-size: var(--fs-065);
    line-height: var(--lh-tight);
    min-block-size: var(--sp-250);
    cursor: pointer;
  }
  .chip[aria-pressed='true'] { border-color: var(--accent-primary); color: var(--text-brand); font-weight: var(--fw-semibold); }

  .naming { display: flex; flex-wrap: wrap; align-items: flex-end; gap: var(--sp-150); max-inline-size: 48ch; }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .ladder { padding-inline: var(--sp-200); }
    .cards { grid-template-columns: minmax(0, 1fr); }
    .path { flex-direction: column; align-items: flex-start; }
    .arrow { padding-inline-start: var(--sp-150); }
    .arrow .along { display: none; }
    .arrow .down { display: inline-flex; }
  }
</style>
