// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * An import's counts by kind, as the preview's chips and the report's first part say them (scene
 * import): a glyph per kind and the count in words. A kind this build does not name is counted as
 * objects from a newer Hubtask, never dropped.
 */

import type { IconName } from '@hubtask/design-system/components';

const ICONS: Readonly<Record<string, IconName>> = {
  STICKY: 'sticky-note', SHAPE: 'shapes', TEXT: 'type', CONNECTOR: 'move-up-right', FRAME: 'frame', STROKE: 'pencil',
  IMAGE: 'image', FILE: 'file', TABLE: 'table', LINK: 'link', CARD: 'square-check',
};

/** The glyph of a kind, or none for a kind this build does not know. */
export const kindIcon = (kind: string): IconName | undefined => ICONS[kind];

interface Words { has(code: string): boolean; t(code: string, params?: Readonly<Record<string, string | number>>): string }

/** "18 shapes": a kind's count in the reader's words. */
export function kindWords(words: Words, kind: string, count: number): string {
  const code = `app.whiteboards.import_count_${kind.toLowerCase()}`;
  return words.has(code) ? words.t(code, { count }) : words.t('app.whiteboards.import_count_unknown', { count });
}
