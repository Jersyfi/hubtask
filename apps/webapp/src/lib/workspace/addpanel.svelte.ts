// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The hub's ＋ Add (scene #s10e) is a panel over the main area: the sidebar opens it, the frame
// draws it where the page would be, and any navigation leaves it. This is the one place both read.

/** The hub whose ＋ Add is open, if any. */
export interface AddPanelHub {
  readonly id: string;
  readonly name: string;
}

class AddPanel {
  hub = $state<AddPanelHub | undefined>(undefined);

  open(hub: AddPanelHub): void {
    this.hub = { id: hub.id, name: hub.name };
  }

  close(): void {
    this.hub = undefined;
  }
}

export const addPanel = new AddPanel();
