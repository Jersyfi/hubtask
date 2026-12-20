// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A save refused for what a newer Hubtask wrote (D-29, `specification-client.md` §3.5): an object
// of a kind this release does not know, or a newer release's refusal of scene version 2.

import { isKnownKind } from '@hubtask/whiteboard';

interface Refusal {
  readonly detailCode?: string | undefined;
  readonly fieldErrors?: readonly { readonly path?: string; readonly code?: string }[] | undefined;
}

/** The object a newer Hubtask's content holds the save for, where the refusal is that; undefined otherwise. */
export function heldByNewer(error: Refusal, scene: readonly { readonly id: string; readonly kind: string }[]): { id?: string } | undefined {
  for (const field of error.fieldErrors ?? []) {
    if (field.code !== 'whiteboards.element_kind_unknown') continue;
    const at = /^\/elements\/(\d+)\//u.exec(field.path ?? '')?.[1];
    const object = at === undefined ? undefined : scene[Number(at)];
    // A kind this client knows refused as unknown is the server's older release, not a newer object.
    if (object && !isKnownKind(object.kind)) return { id: object.id };
  }
  if (error.detailCode !== 'whiteboards.scene_version_old') return undefined;
  const newer = scene.find((object) => !isKnownKind(object.kind));
  return newer ? { id: newer.id } : {};
}
