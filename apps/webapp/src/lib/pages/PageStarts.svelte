<!-- SPDX-License-Identifier: Apache-2.0 -->
<!-- Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A new page's starts (S-6, scene pnew 2): the templates as chips under the empty title, the
  // space's other templates under *All templates*, a whole space's pages as chips below. A chip
  // chooses what is previewed beside the page; the preview's button uses it.
  import { Button, FilterChips, Menu } from '@hubtask/design-system/components';
  import { SHIPPED_SPACES, type ShippedSpace } from '../data/pages.svelte.ts';
  import { t } from '../i18n/i18n.svelte.ts';
  import { START_ICONS, startChips, startKey, type PageStart } from './starts.ts';

  interface Props {
    /** The space's own templates. */
    own: readonly { id: string; title: string; icon: string | null }[];
    /** The start being previewed. */
    chosen?: PageStart;
    onchoose: (start: PageStart) => void;
  }

  const { own, chosen, onchoose }: Props = $props();

  const chips = $derived(startChips(own));
  const chosenKey = $derived(chosen ? startKey(chosen) : '');
  const all = $derived([
    ...own.map((row) => ({ id: `own:${row.id}`, label: `${row.icon ? `${row.icon} ` : ''}${row.title}` })),
    ...chips.filter((chip) => chip.kind === 'shipped').map((chip) => ({ id: startKey(chip), label: labelOf(chip) })),
    ...SHIPPED_SPACES.map((key) => ({ id: `space:${key}`, label: t(`app.pages.space.${key}.title`), hasSeparatorBefore: key === SHIPPED_SPACES[0] })),
  ]);

  function labelOf(start: PageStart): string {
    if (start.kind === 'own') return `${start.icon ? `${start.icon} ` : ''}${start.title}`;
    if (start.kind === 'space') return t(`app.pages.space.${start.key}.title`);
    return `${START_ICONS[start.key]} ${t(`app.pages.template.${start.key}.title`)}`;
  }

  function chooseId(id: string) {
    const [kind, rest] = [id.slice(0, id.indexOf(':')), id.slice(id.indexOf(':') + 1)];
    if (kind === 'own') {
      const row = own.find((each) => each.id === rest);
      if (row) onchoose({ kind: 'own', id: row.id, title: row.title, icon: row.icon });
    } else if (kind === 'space') onchoose({ kind: 'space', key: rest as ShippedSpace });
    else {
      const chip = chips.find((each) => startKey(each) === id);
      if (chip) onchoose(chip);
    }
  }
</script>

<section class="starts" aria-labelledby="page-starts" data-page-starts>
  <p class="label" id="page-starts">{t('app.pages.start_with')}</p>
  <div class="chips">
    <FilterChips
      label={t('app.pages.start_with')}
      chips={chips.map((chip) => ({ id: startKey(chip), label: labelOf(chip) }))}
      selected={[chosenKey]}
      onchange={([id]) => { const chip = chips.find((each) => startKey(each) === id); if (chip) onchoose(chip); }}
    />
    <Menu label={t('app.pages.all_templates')} items={all} onselect={chooseId}>
      {#snippet trigger(props)}
        <Button tone="subtle" icon="ellipsis" data-page-start-all {...props}>{t('app.pages.all_templates')}</Button>
      {/snippet}
    </Menu>
  </div>
  <div class="spaces">
    <span aria-hidden="true">{t('app.pages.whole_space')}</span>
    <FilterChips
      label={t('app.pages.whole_space')}
      size="sm"
      chips={SHIPPED_SPACES.map((key) => ({ id: `space:${key}`, label: t(`app.pages.space.${key}.title`) }))}
      selected={[chosenKey]}
      onchange={([id]) => { const key = SHIPPED_SPACES.find((each) => `space:${each}` === id); if (key) onchoose({ kind: 'space', key }); }}
    />
  </div>
</section>

<style>
  .starts { display: grid; gap: var(--sp-100); margin-block: var(--sp-200); }
  .label { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .chips { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); }
  .spaces { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); color: var(--text-secondary); font-size: var(--fs-075); }
</style>
