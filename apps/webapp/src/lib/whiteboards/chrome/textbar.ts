// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** The glyph of each alignment, as the bar and the field's format bar draw it. */

import type { TextAlign } from '@hubtask/whiteboard';

export const ALIGN_GLYPHS = { LEFT: 'text-align-start', CENTER: 'text-align-center', RIGHT: 'text-align-end' } as const satisfies Record<TextAlign, string>;
