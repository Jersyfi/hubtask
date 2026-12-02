<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The export pane's body (scene export, `specification-client.md` §9.3): what the last export
  // could not carry, the part, the format, and the scale and background a picture is drawn at.
  import { Banner, ChoiceCards, Select, Stack, ViewSwitcher } from '@hubtask/design-system/components';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { Exporting } from '../../export/choice.svelte.ts';
  import { unavailable, type Background, type Format, type What } from '../../export/exports.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store, exporting }: { store: BoardStore; exporting: Exporting } = $props();
  const reasons = $derived(unavailable(store));

  const whats = $derived((['board', 'frame', 'selection', 'frames'] as const).map((value) => ({
    value,
    label: value === 'frames' ? t('app.whiteboards.export_what_frames', { count: String(store.frames.length) }) : t(`app.whiteboards.export_what_${value}`),
    ...(reasons[value] ? { disabledReason: reasons[value] } : {}),
  })));
  const formats = $derived([
    { value: 'png', label: 'PNG', description: t('app.whiteboards.export_png_about'), icon: 'image' as const },
    { value: 'svg', label: 'SVG', description: t('app.whiteboards.export_svg_about'), icon: 'code' as const },
    { value: 'pdf', label: 'PDF', icon: 'file-text' as const },
    { value: 'package', label: t('app.whiteboards.export_package'), description: t('app.whiteboards.export_package_about'), icon: 'download' as const },
    { value: 'csv', label: t('app.whiteboards.export_csv'), description: t('app.whiteboards.export_csv_about'), icon: 'file-spreadsheet' as const },
  ]);
  const scales = ['1', '2', '4'].map((id) => ({ id, label: `${id}×` }));
  const backgrounds = $derived((['light', 'dark', 'none'] as const).map((id) => ({ id, label: t(`app.whiteboards.export_background_${id}`) })));
</script>

<Stack gap="150">
  {#if exporting.left}
    <Banner tone="warning" title={exporting.left.title}>{exporting.left.text}</Banner>
  {/if}
  <!-- Every question is named for assistive technology by its control and captioned alike to the eye (scene export). -->
  <div class="look"><span class="caption" aria-hidden="true">{t('app.whiteboards.export_what')}</span><Select size="sm" isLabelHidden label={t('app.whiteboards.export_what')} options={whats} bind:value={() => exporting.sure.what, (value) => (exporting.choice = { ...exporting.choice, what: value as What })} /></div>
  <div class="look"><span class="caption" aria-hidden="true">{t('app.whiteboards.export_format')}</span><ChoiceCards isLabelHidden label={t('app.whiteboards.export_format')} options={formats} mark="dot" bind:value={() => exporting.choice.format, (value) => (exporting.choice = { ...exporting.choice, format: value as Format })} /></div>
  {#if exporting.sure.what === 'frames' && exporting.choice.format === 'pdf'}
    <p class="quiet">{t('app.whiteboards.export_pages_hint')}</p>
  {/if}
  <div class="looks">
    <div class="look"><span class="caption" aria-hidden="true">{t('app.whiteboards.export_scale')}</span><ViewSwitcher label={t('app.whiteboards.export_scale')} views={scales} bind:selected={() => String(exporting.choice.scale), (id) => (exporting.choice = { ...exporting.choice, scale: Number(id) as 1 | 2 | 4 })} /></div>
    <div class="look"><span class="caption" aria-hidden="true">{t('app.whiteboards.export_background')}</span><ViewSwitcher label={t('app.whiteboards.export_background')} views={backgrounds} bind:selected={() => exporting.choice.background, (id) => (exporting.choice = { ...exporting.choice, background: id as Background })} /></div>
  </div>
</Stack>

<style>
  .quiet { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .looks { display: flex; flex-wrap: wrap; gap: var(--sp-200); }
  .look { display: grid; gap: var(--sp-050); }
  .looks .look { justify-items: start; }
  .caption { color: var(--text-secondary); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
</style>
