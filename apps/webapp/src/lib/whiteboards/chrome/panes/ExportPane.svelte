<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The export pane's body (scene export, `specification-client.md` §9.3): what the last export
  // could not carry, the part, the format, and the scale and background a picture is drawn at.
  import { Banner, ChoiceCards, Select, Stack, ViewSwitcher } from '@hubtask/design-system/components';

  import { formatDateTime } from '../../../i18n/datetime.ts';
  import { messages, t } from '../../../i18n/i18n.svelte.ts';
  import type { Exporting } from '../../export/choice.svelte.ts';
  import { formatsUnavailable, unavailable, type Background, type Format, type Scale, type What } from '../../export/exports.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store, exporting }: { store: BoardStore; exporting: Exporting } = $props();
  const reasons = $derived(unavailable(store));
  const formatReasons = $derived(formatsUnavailable(store));

  const whats = $derived((['board', 'frame', 'selection', 'frames'] as const).map((value) => ({
    value,
    label: value === 'frames' ? t('app.whiteboards.export_what_frames', { count: String(store.frames.length) }) : t(`app.whiteboards.export_what_${value}`),
    ...(reasons[value] ? { disabledReason: reasons[value] } : {}),
  })));
  const formats = $derived([
    { value: 'png', label: 'PNG', description: t('app.whiteboards.export_png_about'), icon: 'file-image' as const },
    { value: 'svg', label: 'SVG', description: t('app.whiteboards.export_svg_about'), icon: 'code' as const },
    { value: 'pdf', label: 'PDF', icon: 'file' as const },
    { value: 'package', label: t('app.whiteboards.export_package'), description: t('app.whiteboards.export_package_about'), icon: 'download' as const },
    { value: 'csv', label: t('app.whiteboards.export_csv'), description: t('app.whiteboards.export_csv_about'), icon: 'file-spreadsheet' as const },
  ].map((format) => (formatReasons[format.value as Format] ? { ...format, disabledReason: formatReasons[format.value as Format] } : format)));
  // A package and the notes hold no picture: their scale and background are offered with the reason they change nothing.
  const pictureOnly = $derived(exporting.sure.format === 'package' || exporting.sure.format === 'csv' ? { unavailableReason: t('app.whiteboards.export_picture_only') } : {});
  const scales = $derived(['1', '2', '4'].map((id) => ({ id, label: `${id}×`, ...pictureOnly })));
  const backgrounds = $derived((['light', 'dark', 'none'] as const).map((id) => ({ id, label: t(`app.whiteboards.export_background_${id}`), ...pictureOnly })));
</script>

<Stack gap="150">
  {#if store.looking}
    <!-- What a picture holds while a version is looked at: that version, as the band says. -->
    <p class="quiet" data-export-looking>{t('app.whiteboards.looking_when', { when: formatDateTime(store.looking.version.created_at, messages.locale) })}</p>
  {/if}
  {#if exporting.left}
    <!-- Its count and names in one run with the rest, the count in bold, as scene export writes it. -->
    <Banner tone={exporting.left.isRefused ? 'danger' : 'warning'}><strong>{exporting.left.title}</strong> {exporting.left.text}</Banner>
  {/if}
  <!-- Every question is named for assistive technology by its control and captioned alike to the eye (scene export). -->
  <div class="look"><span class="caption" aria-hidden="true">{t('app.whiteboards.export_what')}</span><Select size="sm" isLabelHidden label={t('app.whiteboards.export_what')} options={whats} describeUnavailable={(label, reason) => t('app.select.unavailable_option', { label, reason })} bind:value={() => exporting.sure.what, (value) => (exporting.what = value as What)} /></div>
  <div class="look"><span class="caption" aria-hidden="true">{t('app.whiteboards.export_format')}</span><ChoiceCards isLabelHidden label={t('app.whiteboards.export_format')} options={formats} mark="dot" size="sm" bind:value={() => exporting.sure.format, (value) => (exporting.format = value as Format)} /></div>
  {#if exporting.sure.what === 'frames' && exporting.sure.format === 'pdf'}
    <p class="quiet">{t('app.whiteboards.export_pages_hint')}</p>
  {/if}
  <div class="looks">
    <div class="look"><span class="caption" aria-hidden="true">{t('app.whiteboards.export_scale')}</span><ViewSwitcher label={t('app.whiteboards.export_scale')} views={scales} bind:selected={() => String(exporting.scale), (id) => (exporting.scale = Number(id) as Scale)} /></div>
    <div class="look"><span class="caption" aria-hidden="true">{t('app.whiteboards.export_background')}</span><ViewSwitcher label={t('app.whiteboards.export_background')} views={backgrounds} bind:selected={() => exporting.background, (id) => (exporting.background = id as Background)} /></div>
  </div>
</Stack>

<style>
  .quiet { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .looks { display: flex; flex-wrap: wrap; gap: var(--sp-200); }
  .look { display: grid; gap: var(--sp-050); }
  .looks .look { justify-items: start; }
  .caption { color: var(--text-secondary); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
</style>
