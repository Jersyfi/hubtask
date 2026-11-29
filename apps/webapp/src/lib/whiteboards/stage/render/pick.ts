// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** Which renderer draws an object (`specification-client.md` §2.4). */

import { isKnownKind, type ElementKind } from '@hubtask/whiteboard';

/**
 * The renderer of an object's kind, or `unknown` for a kind this client does not draw. The kind
 * comes from the live document, so it is tested against the known kinds, never used as a key
 * alone: `constructor` or `__proto__` would find what every object has.
 */
export function rendererOf<R>(kind: string, renderers: Readonly<Record<ElementKind, R>>, unknown: R): R {
  return isKnownKind(kind) ? renderers[kind] : unknown;
}
