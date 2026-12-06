<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A bundle on an existing hub (scene #s10i, UC-WRK-50 check 12): the bundles the hub may take
  // beside the chosen one's preview, read from the plan `add_only` answers. A big bundle stays
  // clear by progressive disclosure: one summary line - what it adds and which products and options
  // it switches on -, the levels as chips in their own colour and icon, and every other part folded
  // under its count. The rows are what the plan adds, not a choice: the contract takes no part of a
  // first take back, so none carries a checkbox (P-05). Below `expanded` the list and the preview
  // are two steps.

  import { tick, untrack } from 'svelte';
  import { Button, Disclosure, Icon, LevelChip, ProductTile } from '@hubtask/design-system/components';
  import { labelTokens } from '@hubtask/design-system';
  import type { ConfigTemplate, ConfigTemplatePlan, EntryType, Level } from '@hubtask/sync-engine';

  import ContainerMark from '../workspace/ContainerMark.svelte';
  import { containers } from '../data/containers.svelte.ts';
  import { changeWords } from '../data/configtemplates.ts';
  import { levelLabel } from '../data/levelorder.ts';
  import { levelColourIn, levelLooks } from '../entries/viewshow.ts';
  import { viewport } from '../frame/viewport.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { BASE, markOf, productCodes } from '../product/catalogue.ts';
  import { bundleSheet, othersBySection } from '../product/bundle.ts';

  interface Props {
    hubId: string;
    plan: ConfigTemplatePlan;
    chosen: ConfigTemplate;
    /** The bundles this hub may take now, the chosen one among them. */
    choices: readonly ConfigTemplate[];
    /** The workspace's levels, to name the ladder's keys. */
    levels: readonly Level[];
    /** The workspace's types: what colours a level, and the names of the types a workflow is set for. */
    types: readonly EntryType[];
    nameOf: (template: ConfigTemplate) => string;
    onchoose: (template: ConfigTemplate) => void;
    /** Drawn anew for a bundle chosen from the list: in steps, the focus starts on the preview's head. */
    opensOnHead?: boolean;
  }

  const { hubId, plan, chosen, choices, levels, types, nameOf, onchoose, opensOnHead = false }: Props = $props();

  const hub = $derived(containers.find(hubId));
  const sheet = $derived(bundleSheet(plan));
  const offered = $derived(choices.some((each) => each.key === chosen.key) ? choices : [chosen, ...choices]);
  const isStepped = $derived(viewport.isBelowExpanded && offered.length > 1);
  let step = $state<'list' | 'preview'>('preview');
  const list = (names: readonly string[]) => new Intl.ListFormat(messages.locale, { type: 'conjunction' }).format(names);
  const optionName = (module: string, option: string) => t(`app.products.${module.toLowerCase()}.${option}`);
  const levelOf = (key: string): string => {
    const level = levels.find((each) => each.key === key);
    return level ? levelLabel(level, messages.locale, t) : key;
  };
  const typeName = (key: string): string => types.find((each) => each.key === key)?.name ?? key;
  /** The ladder as the hub will draw it: each level in the colour and icon its types give it. */
  const looks = $derived(levelLooks(
    sheet.ladder.map((rung) => ({ key: rung.key, shape: levels.find((each) => each.key === rung.key)?.shape ?? 'TASK', name: rung.name ?? null, entry_types: rung.entryTypes })) as never,
    levels, messages.locale, t, levelColourIn(types, labelTokens),
  ));
  /** The rungs the template names other than the workspace does: the hub's entries on them take that name. */
  const renamed = $derived(sheet.ladder.filter((rung) => rung.name !== undefined && rung.name !== levelOf(rung.key)
    && !sheet.relevel.some((moved) => moved.from === rung.key) && levels.some((each) => each.key === rung.key)));
  // The rules a bundle adds are the most of its other parts; the rest is one fold.
  const rules = $derived(othersBySection(sheet.others).find((group) => group.section === 'rules')?.names ?? []);
  const rest = $derived(sheet.others.filter((change) => change.section !== 'rules'));
  const isEmpty = $derived(sheet.products.length + sheet.ladder.length + sheet.workflows.length + sheet.views.length + sheet.pages.length + sheet.others.length === 0);
  /** What it switches on: each product it switches on, and each option it turns on in a product already here. */
  const turnsOn = $derived(sheet.products.flatMap((product) => (plan.changes.some((change) => change.section === 'modules' && change.key === product.module.toLowerCase() && change.before?.['switch'] !== 'ON')
    ? [t(productCodes(product.module).name)]
    : product.options.map((option) => optionName(product.module, option)))));
  const summary = $derived([
    ...(sheet.ladder.length > 0 ? [t('app.bundles.summary_levels', { count: sheet.ladder.length })] : []),
    ...(sheet.workflows.length > 0 ? [t('app.bundles.summary_workflows', { count: sheet.workflows.length })] : []),
    ...(sheet.views.length > 0 ? [t('app.bundles.views', { count: sheet.views.length })] : []),
    ...(sheet.pages.length > 0 ? [t('app.bundles.pages', { count: sheet.pages.length })] : []),
    ...(rules.length > 0 ? [t('app.bundles.summary_rules', { count: rules.length })] : []),
    ...(rest.length > 0 ? [t('app.bundles.summary_other', { count: rest.length })] : []),
    ...(turnsOn.length > 0 ? [t('app.bundles.turns_on', { names: list(turnsOn) })] : []),
  ].join(' · '));
  const counted = (label: string, count: number) => t('app.bundles.section_count', { section: label, count });
  /** How many parts the one fold holds: a dialog holds at most one Disclosure (design-system.md §11). */
  const details = $derived(sheet.products.length + sheet.workflows.length + sheet.views.length + rules.length + rest.length + sheet.pages.length);

  const otherText = (change: (typeof sheet.others)[number]) => {
    const words = changeWords(change);
    return t(words.code, { section: t(words.section), key: words.module ? t(words.module) : words.key });
  };

  /** The preview's head and the list: where the focus goes when a step hides the control that held it. */
  let previewHead = $state<HTMLElement | null>(null);
  let packages = $state<HTMLElement | null>(null);
  async function toStep(next: 'list' | 'preview') {
    const wasStepped = isStepped;
    step = next;
    if (!wasStepped) return;
    await tick();
    if (next === 'preview') previewHead?.focus();
    else packages?.querySelector<HTMLElement>('[aria-current="true"]')?.focus();
  }

  $effect(() => {
    if (untrack(() => opensOnHead && isStepped)) previewHead?.focus();
  });

  function choose(next: ConfigTemplate) {
    void toStep('preview');
    if (next.key !== chosen.key) onchoose(next);
  }
</script>

<div class="bundle" data-bundle-plan data-stepped={isStepped ? step : undefined} data-listed={offered.length > 1 ? '' : undefined}>
  {#if offered.length > 1}
    <nav class="packages" aria-label={t('app.bundles.packages')} bind:this={packages}>
      <ul data-bundle-choose>
        {#each offered as each (each.key)}
          <li>
            <button type="button" class="package" aria-current={each.key === chosen.key ? 'true' : undefined} onclick={() => choose(each)}>
              <span class="package-name">{nameOf(each)}</span>
              {#if each.key === chosen.key}<span class="chosen" aria-hidden="true"><Icon name="check" size="sm" /></span>{/if}
            </button>
          </li>
        {/each}
      </ul>
    </nav>
  {/if}

  <div class="preview">
    {#if isStepped}
      <span class="back"><Button tone="subtle" size="sm" icon="chevron-left" onclick={() => void toStep('list')}>{t('app.bundles.all_packages')}</Button></span>
    {/if}
    <div class="which" tabindex="-1" bind:this={previewHead}>
      {#if hub}<ContainerMark look={hub} size="sm" hasDefaultTile /><span class="hub">{hub.name}</span>{/if}
      <span class="arrow" aria-hidden="true"><Icon name="arrow-left" size="sm" /></span>
      <b class="name">{nameOf(chosen)}</b>
    </div>
    {#if summary !== ''}<p class="summary" data-bundle-summary>{summary}</p>{/if}

    <section class="adds" aria-labelledby="bundle-adds">
      <h3 class="lbl" id="bundle-adds">{t('app.bundles.adds')}</h3>
      {#if isEmpty}
        <p class="quiet" data-bundle-nothing>{t('app.bundles.adds_nothing')}</p>
      {:else}
        {#if sheet.ladder.length > 0}
          <div class="ladder" data-bundle-ladder>
            <span class="ladder-name">{t('app.bundles.levels')}</span>
            <ul class="rungs">
              {#each sheet.ladder as rung, index (rung.key)}
                {@const look = looks.get(rung.key)}
                <li>
                  {#if index > 0}<span class="dim" aria-hidden="true"><Icon name="arrow-right" size="sm" /></span>{/if}
                  <LevelChip name={rung.name ?? levelOf(rung.key)} shape={levels.find((each) => each.key === rung.key)?.shape ?? 'TASK'} colorToken={look?.colorToken} icon={look?.icon} />
                </li>
              {/each}
            </ul>
          </div>
          {#each renamed as rung (rung.key)}
            <p class="note" data-bundle-renamed={rung.key}>{t('app.bundles.renamed', { level: levelOf(rung.key), name: rung.name ?? '' })}</p>
          {/each}
          {#each sheet.relevel as moved (moved.from)}
            <p class="note" data-bundle-relevel={moved.from}>
              {moved.to
                ? t('app.bundles.relevel', { count: moved.entries, from: levelOf(moved.from), to: levelOf(moved.to) })
                : t('app.bundles.relevel_hidden', { count: moved.entries, from: levelOf(moved.from) })}
            </p>
          {/each}
        {/if}

        <Disclosure label={t('app.bundles.details', { count: details })} tone="row">
        <div class="folds">
          {#if sheet.products.length > 0}
            <section class="group"><h4>{counted(t('app.bundles.products_section'), sheet.products.length)}</h4>
              <ul class="rows" data-bundle-products>
                {#each sheet.products as product (product.module)}
                  {@const mark = markOf(product.module)}
                  <li class="row" data-bundle-product={product.module}>
                    {#if mark}<ProductTile icon={mark.icon} product={mark.product} color={mark.colorToken} size="sm" />{/if}
                    <span class="words"><b>{t(productCodes(product.module).name)}</b>{#if product.options.length > 0}<small>{list(product.options.map((option) => optionName(product.module, option)))}</small>{/if}</span>
                  </li>
                {/each}
              </ul>
            </section>
          {/if}
          {#if sheet.workflows.length > 0}
            <section class="group"><h4>{counted(t('app.bundles.workflows_section'), sheet.workflows.length)}</h4>
              <ul class="chips" data-bundle-workflows>
                {#each sheet.workflows as key (key)}<li class="chip">{typeName(key)}</li>{/each}
              </ul>
            </section>
          {/if}
          {#if sheet.views.length > 0}
            <section class="group"><h4>{counted(t('app.bundles.views_section'), sheet.views.length)}</h4>
              <ul class="chips" data-bundle-views>
                {#each sheet.views as name, index (index)}<li class="chip">{name}</li>{/each}
              </ul>
            </section>
          {/if}
          {#if rules.length > 0}
            <section class="group"><h4>{counted(t('app.bundles.rules_section'), rules.length)}</h4>
              <ul class="chips" data-bundle-rules>
                {#each rules as name, index (index)}<li class="chip">{name}</li>{/each}
              </ul>
            </section>
          {/if}
          {#if rest.length > 0}
            <section class="group"><h4>{counted(t('app.bundles.other_section'), rest.length)}</h4>
              <ul class="rows" data-bundle-other>
                {#each rest as change (change.path)}<li class="row">{otherText(change)}</li>{/each}
              </ul>
            </section>
          {/if}
          {#if sheet.pages.length > 0}
            <section class="group"><h4>{counted(t('app.bundles.pages_section'), sheet.pages.length)}</h4>
              <ul class="chips" data-bundle-pages>
                {#each sheet.pages as title, index (index)}<li class="chip">{title}</li>{/each}
              </ul>
            </section>
          {/if}
        </div>
        </Disclosure>
      {/if}
    </section>

    <section aria-labelledby="bundle-here">
      <h3 class="lbl" id="bundle-here">{t('app.bundles.already_here')}</h3>
      <ul class="chips" data-bundle-already>
        {#each [...BASE.map((each) => each.key), ...sheet.already] as key (key)}
          <li class="chip"><Icon name="check" size="sm" />{t(productCodes(key).name)}</li>
        {/each}
      </ul>
    </section>

    <!-- An option the hub had switched off itself and the bundle turns on is a change, said as one. -->
    <div class={sheet.overrides.length > 0 ? 'turns' : 'ok'} role="status" data-bundle-overwrites>
      <Icon name={sheet.overrides.length > 0 ? 'info' : 'check'} size="sm" />
      <span>{[
        sheet.overrides.length > 0 ? t('app.bundles.turns_on_own_off', { names: list(sheet.overrides.map((each) => optionName(each.module, each.option))) }) : t('app.bundles.overwrites_nothing'),
        ...(sheet.kept > 0 ? [t('app.bundles.kept', { count: sheet.kept })] : []),
      ].join(' ')}</span>
    </div>
    <p class="quiet from-narrow">{t('app.bundles.from', { template: nameOf(chosen) })}</p>
  </div>
</div>

<style>
  /* From `expanded` the list of bundles stands at the start and the preview beside it; below, the
     two are steps of one column. */
  .bundle { display: grid; gap: var(--sp-300); align-items: start; }
  .bundle[data-listed] { grid-template-columns: var(--layout-field-sm) minmax(0, 1fr); }
  .bundle[data-stepped] { grid-template-columns: minmax(0, 1fr); }
  .bundle[data-stepped='list'] .preview,
  .bundle[data-stepped='preview'] .packages { display: none; }

  .packages ul { margin: 0; padding: 0; list-style: none; display: grid; gap: var(--sp-050); }
  .package {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    inline-size: 100%;
    min-block-size: var(--density-control-md-min);
    padding: var(--sp-100) var(--sp-150);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-md);
    background: var(--bg-surface);
    color: var(--text-primary);
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .package:hover { background: var(--bg-surface-hover); }
  .package:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: 0; }
  /* The chosen one by its border and its check, never by colour alone (rule 3). */
  .package[aria-current='true'] { border-color: var(--accent-primary); box-shadow: inset 0 0 0 var(--bw-hairline) var(--accent-primary); font-weight: var(--fw-semibold); }
  .package-name { flex: 1; min-inline-size: 0; overflow-wrap: anywhere; }
  .chosen { display: inline-flex; flex: none; color: var(--accent-primary); }

  .preview { display: grid; gap: var(--sp-200); min-inline-size: 0; }
  .back { justify-self: start; }
  .which { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); }
  .which:focus { outline: none; }
  .hub { color: var(--text-secondary); }
  .arrow { display: inline-flex; color: var(--text-subtle); }
  .name { font-weight: var(--fw-semibold); }
  .summary { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  section { display: grid; gap: var(--sp-100); }
  .lbl {
    margin: 0;
    font-size: var(--fs-065);
    font-weight: var(--fw-semibold);
    letter-spacing: var(--ls-caps);
    text-transform: uppercase;
    color: var(--text-subtle);
  }
  .ladder { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); }
  .ladder-name { font-weight: var(--fw-semibold); }
  .rungs { margin: 0; padding: 0; list-style: none; display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050); }
  .rungs li { display: inline-flex; align-items: center; gap: var(--sp-050); }
  .note { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .folds { display: grid; gap: var(--sp-200); padding-block: var(--sp-100); }
  .group { gap: var(--sp-050); }
  .group h4 { margin: 0; font-size: var(--fs-075); font-weight: var(--fw-semibold); }
  .rows, .chips { margin: 0; padding: 0; list-style: none; }
  .row { display: flex; align-items: center; gap: var(--sp-100); padding-block: var(--sp-050); }
  .row small { color: var(--text-secondary); font-size: var(--fs-075); }
  .words { display: inline-flex; flex-wrap: wrap; align-items: baseline; column-gap: var(--sp-050); }
  .dim { color: var(--text-subtle); display: inline-flex; }
  .chips { display: flex; flex-wrap: wrap; gap: var(--sp-050); }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: var(--sp-050);
    padding-inline: var(--sp-100);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-full);
    color: var(--text-secondary);
    font-size: var(--fs-065);
  }
  .ok,
  .turns {
    display: flex;
    gap: var(--sp-100);
    align-items: flex-start;
    margin: 0;
    padding: var(--sp-100) var(--sp-150);
    border-radius: var(--r-md);
    background: var(--status-success-surface);
    color: var(--status-success-text);
  }
  .turns { background: var(--status-info-surface); color: var(--status-info-text); }
  .quiet { margin: 0; color: var(--text-secondary); }
  /* Where the dialog is full screen its foot goes, and with it the note beside Cancel. */
  .from-narrow { display: none; font-size: var(--fs-075); }
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px), where Dialog goes full screen; a media query cannot read a custom property. */
  @media (width < 600px) {
    .from-narrow { display: block; }
  }
</style>
