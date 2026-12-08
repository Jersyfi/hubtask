// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The workspace's levels as rows (`GET /levels`, UC-WRK-47 check 1), with a hub's own where one is
 * named, and whether Workflows' option *Own levels* is in use at the workspace, which decides
 * whether the level editor is offered (check 2). Levels are written online only (clients.md §5),
 * so every write here is a direct request that invalidates the list.
 */

import type { Level, LevelChange, LevelChangePreview, LevelCreate, LevelList, ModuleOption, ResourceState } from '@hubtask/sync-engine';

import { engine, INTENT } from './engine.ts';
import { etagFor } from './etag.ts';
import { subscribeWhileOn } from './modulereads.svelte.ts';
import { CONFIG_CHECK } from './touches.ts';

const PATH = '/levels';
const OPTIONS = '/tenant/modules/WORKFLOWS/options';

/** The path of the list: the workspace's levels, and a hub's own with `hubId`. */
export const levelsPath = (hubId?: string): string => (hubId ? `${PATH}?hub_id=${encodeURIComponent(hubId)}` : PATH);

class LevelRows {
  #state = $state<ResourceState<LevelList> | undefined>(undefined);
  #options = $state<ResourceState<{ data: ModuleOption[] }> | undefined>(undefined);

  get state(): ResourceState<LevelList> | undefined {
    return this.#state;
  }

  /** The levels in rank order, the archived ones left out; empty until read. */
  get inUse(): readonly Level[] {
    return this.#state?.status === 'ready' ? this.#state.data.data.filter((level) => !level.archived) : [];
  }

  /** Whether own levels wait for the next update of the installation (check 16). */
  get isReleaseWaiting(): boolean {
    return this.#state?.status === 'ready' && this.#state.data.release_waiting === true;
  }

  /** Workflows' options in use at the workspace, as `workflows.<option>`; empty until read. */
  get optionsOn(): readonly string[] {
    if (this.#options?.status !== 'ready') return [];
    return this.#options.data.data.filter((option) => option.on).map((option) => `workflows.${option.option}`);
  }

  /** Whether *Own levels* is in use at the workspace; `undefined` until the options are read. */
  get isOwnLevelsOn(): boolean | undefined {
    if (this.#options?.status !== 'ready') return undefined;
    return this.optionsOn.includes('workflows.own_levels');
  }

  /** Reads Workflows' options at the workspace, for the navigation's row and the editor. **From `untrack`.** */
  watchOptions(): () => void {
    return subscribeWhileOn<{ data: ModuleOption[] }>('WORKFLOWS', { path: OPTIONS }, (next) => (this.#options = next));
  }

  /**
   * Reads the levels. **From `untrack`**, for the reason the other stores record. Workflows' options
   * are the level editor's (`watchOptions`): a reader who may not shape is refused them.
   */
  open(hubId?: string): () => void {
    return engine.subscribe<LevelList>({ path: levelsPath(hubId) }, (next) => (this.#state = next));
  }

  create(body: LevelCreate): Promise<Level> {
    return engine.mutate<Level>('POST', PATH, body, { idempotencyKey: INTENT, invalidates: [PATH, CONFIG_CHECK] });
  }

  /** A system level nobody changed is at version 0 and sends no precondition. */
  change(level: Pick<Level, 'key' | 'version'>, body: LevelChange): Promise<Level> {
    return engine.mutate<Level>('PATCH', `${PATH}/${encodeURIComponent(level.key)}`, body, {
      ...(level.version > 0 ? { ifMatch: etagFor(level.version) } : {}),
      invalidates: [PATH, CONFIG_CHECK],
    });
  }

  /** What a change of rank would break; writes nothing. */
  preview(key: string, body: LevelChange): Promise<LevelChangePreview> {
    return engine.mutate<LevelChangePreview>('POST', `${PATH}/${encodeURIComponent(key)}:change-preview`, body, { invalidates: [] });
  }
}

export const levelRows = new LevelRows();
