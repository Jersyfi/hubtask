// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * One onboarding order (user-experience.md §3.1): nothing opens by itself before the first entry
 * (concept §7.8). The starter and the base tour are started from Today's first steps; a product's
 * first-visit mark follows the base tour. The tour and the starter never open together.
 */

export interface Onboarding {
  /** The starter's dialog is open in this tab. */
  readonly starterOpen: boolean;
}

/** Whether a tour may open now: never beside the starter's dialog. */
export function tourMayStart(state: Onboarding): boolean {
  return !state.starterOpen;
}
