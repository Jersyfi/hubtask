// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What a change of structure reaches, as the save bar says it before the save (configuration/ui.md
 * A3): "37 entries no longer shown · 2 views no longer offered". The numbers are the server's
 * preview (`previewContainerStructure`); this only phrases them. Pure, and tested beside itself.
 */

import type { StructurePreview } from '@hubtask/sync-engine';

import type { Translate } from '../palette/sources.ts';

/**
 * The save bar's line for a preview: what stops showing, or that nothing does. A level taken out of
 * the ladder hides its entries until the dialog moves them (`relevel`, UC-WRK-47 check 6), and the
 * server counts them under `levels` only where their shape leaves with it; `shapeOf` names a
 * level's shape, so they are counted once.
 */
export function reachOf(preview: StructurePreview, t: Translate, shapeOf: (key: string) => string | undefined = () => undefined): string {
  const hiddenShapes = new Set(preview.levels.map((level) => String(level.type)));
  const relevelled = (preview.relevel ?? [])
    .filter((line) => line.to === null || line.to === undefined)
    .filter((line) => !hiddenShapes.has(shapeOf(line.from) ?? ''))
    .reduce((sum, line) => sum + line.entries, 0);
  if (!preview.narrows && relevelled === 0) return t('app.settings.reach_nothing');
  const parts: string[] = [];
  const hidden = preview.levels.reduce((sum, level) => sum + level.entries, 0) + relevelled;
  if (hidden > 0) parts.push(t('app.settings.reach_entries', { count: String(hidden) }));
  const values = preview.fields.reduce((sum, field) => sum + field.entries, 0);
  if (values > 0) parts.push(t('app.settings.reach_values', { count: String(values) }));
  if (preview.views.length > 0) parts.push(t('app.settings.reach_views', { count: String(preview.views.length) }));
  return parts.length > 0 ? parts.join(' · ') : t('app.settings.reach_nothing');
}
