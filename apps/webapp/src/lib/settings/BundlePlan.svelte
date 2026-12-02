<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A bundle on an existing hub (scene #s10i, UC-WRK-50 check 12): the hub and the bundle chosen,
  // what it adds as the plan answers it with `add_only`, what is already here, what becomes of the
  // entries on a level the ladder leaves out, and that it overwrites nothing. The rows are what
  // the plan adds, not a choice: the contract takes no part of a first take back, so each row
  // carries a mark, not a checkbox (P-05).

  import { Icon, LevelChip, ProductTile, Select } from '@hubtask/design-system/components';
  import type { ConfigTemplate, ConfigTemplatePlan, Level } from '@hubtask/sync-engine';

  import ContainerMark from '../workspace/ContainerMark.svelte';
  import { containers } from '../data/containers.svelte.ts';
  import { changeWords } from '../data/configtemplates.ts';
  import { levelLabel } from '../data/levelorder.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { BASE, markOf, productCodes } from '../product/catalogue.ts';
  import { bundleSheet } from '../product/bundle.ts';

  interface Props {
    hubId: string;
    plan: ConfigTemplatePlan;
    chosen: ConfigTemplate;
    /** The bundles this hub may take now, the chosen one among them. */
    choices: readonly ConfigTemplate[];
    /** The workspace's levels, to name the ladder's keys. */
    levels: readonly Level[];
    nameOf: (template: ConfigTemplate) => string;
    onchoose: (template: ConfigTemplate) => void;
  }

  const { hubId, plan, chosen, choices, levels, nameOf, onchoose }: Props = $props();

  const hub = $derived(containers.find(hubId));
  const sheet = $derived(bundleSheet(plan));
  const offered = $derived(choices.some((each) => each.key === chosen.key) ? choices : [chosen, ...choices]);
  const optionNames = (module: string, options: readonly string[]) =>
    new Intl.ListFormat(messages.locale, { type: 'conjunction' }).format(options.map((option) => t(`app.products.${module.toLowerCase()}.${option}`)));
  const levelOf = (key: string): string => {
    const level = levels.find((each) => each.key === key);
    return level ? levelLabel(level, messages.locale, t) : key;
  };
  const shapeOf = (key: string): string => levels.find((each) => each.key === key)?.shape ?? 'TASK';
  /** The workspace's plural of a level, for what this hub's entries on it become. */
  const pluralOf = (key: string): string => {
    const level = levels.find((each) => each.key === key);
    const own = level?.translations?.[messages.locale]?.plural_name?.trim() || level?.plural_name?.trim();
    return own || t('app.view.show_plural', { shape: shapeOf(key) });
  };
  /** The rungs the template names other than the workspace does: the hub's entries on them take that name. */
  const renamed = $derived(sheet.ladder.filter((rung) => rung.name !== undefined && rung.name !== levelOf(rung.key)
    && !sheet.relevel.some((moved) => moved.from === rung.key) && levels.some((each) => each.key === rung.key)));
  const isEmpty = $derived(sheet.products.length + sheet.ladder.length + sheet.views.length + sheet.pages.length + sheet.others.length === 0);
  const otherText = (change: (typeof sheet.others)[number]) => {
    const words = changeWords(change);
    return t(words.code, { section: t(words.section), key: words.module ? t(words.module) : words.key });
  };
</script>

<div class="bundle" data-bundle-plan>
  <div class="which">
    {#if hub}<ContainerMark look={hub} size="sm" hasDefaultTile />{/if}
    {#if hub}<span class="hub">{hub.name}</span>{/if}
    <span class="choose">
      <Select label={t('app.bundles.choose')} isLabelHidden value={chosen.key} data-bundle-choose
        options={offered.map((each) => ({ value: each.key, label: nameOf(each) }))}
        onchange={(event: Event) => {
          const next = offered.find((each) => each.key === (event.currentTarget as HTMLSelectElement).value);
          if (next && next.key !== chosen.key) onchoose(next);
        }} />
    </span>
  </div>

  <section aria-labelledby="bundle-adds">
    <h3 class="lbl" id="bundle-adds">{t('app.bundles.adds')}</h3>
    {#if isEmpty}
      <p class="quiet" data-bundle-nothing>{t('app.bundles.adds_nothing')}</p>
    {:else}
      <ul class="rows" data-bundle-adds>
        {#each sheet.products as product (product.module)}
          {@const mark = markOf(product.module)}
          <li class="row" data-bundle-product={product.module}>
            <span class="mark" aria-hidden="true" data-tick><Icon name="check" size="sm" /></span>
            {#if mark}<ProductTile icon={mark.icon} product={mark.product} color={mark.colorToken} size="sm" />{/if}
            <span class="words"><b>{t(productCodes(product.module).name)}</b>{#if product.options.length > 0}<small>{optionNames(product.module, product.options)}</small>{/if}</span>
          </li>
        {/each}
        {#if sheet.ladder.length > 0}
          <li class="row" data-bundle-ladder>
            <span class="mark" aria-hidden="true" data-tick><Icon name="check" size="sm" /></span>
            <span class="ladder"><b>{t('app.bundles.levels')}</b>
              {#each sheet.ladder as rung, index (rung.key)}
                {#if index > 0}<span class="dim" aria-hidden="true"><Icon name="arrow-right" size="sm" /></span>{/if}
                <LevelChip name={rung.name ?? levelOf(rung.key)} shape={shapeOf(rung.key)} />
              {/each}
            </span>
          </li>
          {#each renamed as rung (rung.key)}
            <li class="row sub" data-bundle-renamed={rung.key}>{t('app.bundles.renamed', { level: pluralOf(rung.key), name: rung.name ?? '' })}</li>
          {/each}
          {#each sheet.relevel as moved (moved.from)}
            <li class="row sub" data-bundle-relevel={moved.from}>
              {moved.to
                ? t('app.bundles.relevel', { count: moved.entries, from: levelOf(moved.from), to: levelOf(moved.to) })
                : t('app.bundles.relevel_hidden', { count: moved.entries, from: levelOf(moved.from) })}
            </li>
          {/each}
        {/if}
        {#if sheet.views.length > 0}
          <li class="row" data-bundle-views>
            <span class="mark" aria-hidden="true" data-tick><Icon name="check" size="sm" /></span>
            <span class="words"><b>{t('app.bundles.views', { count: sheet.views.length })}</b><small>{sheet.views.join(' · ')}</small></span>
          </li>
        {/if}
        {#if sheet.pages.length > 0}
          <li class="row" data-bundle-pages>
            <span class="mark" aria-hidden="true" data-tick><Icon name="check" size="sm" /></span>
            <span class="words"><b>{t('app.bundles.pages', { count: sheet.pages.length })}</b><small>{sheet.pages.join(' · ')}</small></span>
          </li>
        {/if}
        {#each sheet.others as change (change.path)}
          <li class="row">
            <span class="mark" aria-hidden="true" data-tick><Icon name="check" size="sm" /></span>
            <span>{otherText(change)}</span>
          </li>
        {/each}
      </ul>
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

  <div class="ok" role="status" data-bundle-overwrites>
    <Icon name="check" size="sm" />
    <span>{[t('app.bundles.overwrites_nothing'), ...(sheet.kept > 0 ? [t('app.bundles.kept', { count: sheet.kept })] : [])].join(' ')}</span>
  </div>
  <p class="quiet from-narrow">{t('app.bundles.from', { template: nameOf(chosen) })}</p>
</div>

<style>
  .bundle { display: grid; gap: var(--sp-200); }
  .which { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); }
  .hub { color: var(--text-secondary); }
  .choose { min-inline-size: min(100%, 28ch); margin-inline-start: auto; }
  section { display: grid; gap: var(--sp-100); }
  .lbl {
    margin: 0;
    font-size: var(--fs-065);
    font-weight: var(--fw-semibold);
    letter-spacing: var(--ls-caps);
    text-transform: uppercase;
    color: var(--text-subtle);
  }
  .rows, .chips { margin: 0; padding: 0; list-style: none; }
  .row {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    min-block-size: calc(var(--sp-400) + var(--sp-050));
    padding-block: var(--sp-050);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
  }
  .row:last-child { border-block-end: 0; }
  .row small { color: var(--text-secondary); font-size: var(--fs-075); }
  .row.sub { padding-inline-start: calc(var(--sp-250) + var(--sp-100)); color: var(--text-secondary); font-size: var(--fs-075); }
  /* A tick, not a box: a filled square would read as a checkbox the take cannot honour. */
  .mark {
    display: inline-grid;
    place-items: center;
    flex: none;
    inline-size: var(--sp-200);
    block-size: var(--sp-200);
    color: var(--accent-primary);
  }
  .ladder { display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050); }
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
  .ok {
    display: flex;
    gap: var(--sp-100);
    align-items: flex-start;
    margin: 0;
    padding: var(--sp-100) var(--sp-150);
    border-radius: var(--r-md);
    background: var(--status-success-surface);
    color: var(--status-success-text);
  }
  .quiet { margin: 0; color: var(--text-secondary); }
  /* Where the dialog is full screen its foot goes, and with it the note beside Cancel. */
  .from-narrow { display: none; font-size: var(--fs-075); }
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px), where Dialog goes full screen; a media query cannot read a custom property. */
  @media (width < 600px) {
    .from-narrow { display: block; }
  }
</style>
