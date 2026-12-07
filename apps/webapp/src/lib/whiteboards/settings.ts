// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// What the administration's whiteboard page says (`specification-client.md` §12.3): the history's
// period and a board's limits, each from where the server answers it.

import type { RetentionPolicy } from '@hubtask/sync-engine';

/**
 * How long a board's unnamed versions stay where the workspace wrote no WHITEBOARD_HISTORY rule:
 * the catalogue's `WhiteboardVersionDays`, which the retention catalogue answers as zero ("no rule").
 */
export const HISTORY_DEFAULT_DAYS = 90;

/** The workspace's own rule for a board's history (a hub's rule holds there only), or the default. */
export function historyDays(policies: readonly RetentionPolicy[] | undefined): { days: number; isDefault: boolean } {
  const rule = (policies ?? []).find((each) => each.data_kind === 'WHITEBOARD_HISTORY' && each.scope?.kind !== 'HUB' && each.scope?.kind !== 'COLLECTION' && each.enabled !== false);
  return rule ? { days: rule.retain_days, isDefault: false } : { days: HISTORY_DEFAULT_DAYS, isDefault: true };
}

export interface BoardLimits { elements?: number; sceneBytes?: number; files?: number; uploadBytes?: number }

const positive = (limits: Record<string, unknown> | undefined, key: string) => {
  const value = limits?.[key];
  return typeof value === 'number' && Number.isFinite(value) && value > 0 ? value : undefined;
};

/** A board's limits as the manifest's `limits` names them; one it does not name is not said. */
export function boardLimitsOf(limits: Record<string, unknown> | undefined): BoardLimits {
  return {
    elements: positive(limits, 'max_board_elements'),
    sceneBytes: positive(limits, 'max_board_scene_bytes'),
    files: positive(limits, 'max_board_files'),
    uploadBytes: positive(limits, 'max_upload_bytes'),
  };
}
