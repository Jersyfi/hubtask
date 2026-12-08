// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The onboarding coordinator (user-experience.md §3.1): whether the starter's dialog is open in
 * this tab, so that a tour never opens beside it.
 */

import { tourMayStart } from './order.ts';

class Coordinator {
  #starterOpen = $state(false);

  /** The starter's dialog says whether it is open. */
  starterOpen(open: boolean): void {
    this.#starterOpen = open;
  }

  /** Whether the starter's dialog is open in this tab: a tour already walking steps aside. */
  get starterIsOpen(): boolean {
    return this.#starterOpen;
  }

  /** Whether a tour may open now. */
  get tourMayStart(): boolean {
    return tourMayStart({ starterOpen: this.#starterOpen });
  }
}

export const onboarding = new Coordinator();
