// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Asks the frame to open *Help and shortcuts* from a part of a page that does not own the dialog:
 * a board's corner (W-12). The frame owns the dialog and opens it on every ask.
 */
class HelpAsk {
  asked = $state(0);

  open(): void {
    this.asked += 1;
  }
}

export const help = new HelpAsk();
