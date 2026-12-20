<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A line's width and, where it has one, its style: one segmented choice each, one tab stop with the
  // arrows inside. The bar's *Line* and a pen's options draw it (specification-client.md §17.1).
  import { SegmentedControl } from '@hubtask/design-system/components';
  import type { StrokeStyle, StrokeWidth } from '@hubtask/whiteboard';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';

  interface Props {
    width: StrokeWidth;
    onwidth: (width: StrokeWidth) => void;
    /** Absent, no style is offered: a marker has none. */
    style?: StrokeStyle;
    onstyle?: (style: StrokeStyle) => void;
  }

  const { width, onwidth, style, onstyle }: Props = $props();

  const WIDTHS = ['THIN', 'MEDIUM', 'THICK'] as const;
  const STYLES = ['SOLID', 'DASHED', 'DOTTED'] as const;
  const widths = $derived(WIDTHS.map((id) => ({ id, label: t(`app.whiteboards.line_width_${id.toLowerCase()}`) })));
  const styles = $derived(STYLES.map((id) => ({ id, label: t(`app.whiteboards.line_style_${id.toLowerCase()}`) })));
</script>

<div class="line-row" class:stacked={viewport.isCompact}>
  <span class="line-name" aria-hidden="true">{t('app.whiteboards.line_width')}</span>
  <SegmentedControl size="sm" label={t('app.whiteboards.line_width')} segments={widths} selected={width} onselect={(id) => onwidth(id as StrokeWidth)} />
</div>
{#if style !== undefined && onstyle}
  <div class="line-row" class:stacked={viewport.isCompact}>
    <span class="line-name" aria-hidden="true">{t('app.whiteboards.line_style')}</span>
    <SegmentedControl size="sm" label={t('app.whiteboards.line_style')} segments={styles} selected={style} onselect={(id) => onstyle(id as StrokeStyle)} />
  </div>
{/if}

<style>
  /* Its name before it, as wide as the longest; on a phone above it (scene pens). */
  .line-row { display: flex; align-items: center; gap: var(--sp-150); }
  .line-row.stacked { flex-direction: column; align-items: flex-start; gap: var(--sp-050); }
  .line-name { inline-size: var(--sp-600); flex: none; color: var(--text-secondary); font-size: var(--fs-075); }
  .stacked .line-name { inline-size: auto; }
</style>
