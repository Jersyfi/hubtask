// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The options in use in any hub the reader sees: what a workspace-wide surface - a product home's
 * tab, a place of the navigation - an option brings is drawn by (`optionGates.ts`). Each hub's
 * modules read (`/containers/{id}/modules`) is the one every reader may ask; the workspace's own
 * option values are only its shapers'.
 */

import type { ModulesOn, ResourceState } from '@hubtask/sync-engine';

import { modules } from './modules.svelte.ts';

class OptionsAnywhere {
  #at = $state<Record<string, readonly string[]>>({});
  #hubs = $state<readonly string[]>([]);

  /** The options in use in any hub; `undefined` until every hub has answered. */
  get on(): readonly string[] | undefined {
    if (this.#hubs.some((id) => this.#at[id] === undefined)) return undefined;
    return [...new Set(this.#hubs.flatMap((id) => this.#at[id] ?? []))];
  }

  /** Reads the options of the hubs named, for as long as the answer is wanted. **From `untrack`.** */
  watch(hubIds: readonly string[]): () => void {
    this.#hubs = hubIds;
    this.#at = {};
    const stops = hubIds.map((id) => modules.here(id, (next: ResourceState<ModulesOn>) => {
      if (next.status === 'ready') this.#at = { ...this.#at, [id]: next.data.options_on ?? [] };
      // A hub that cannot be read uses nothing the reader would be shown.
      else if (next.status === 'failed') this.#at = { ...this.#at, [id]: [] };
    }));
    return () => stops.forEach((stop) => stop());
  }
}

export const optionsAnywhere = new OptionsAnywhere();
