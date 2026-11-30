// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The suite's modules at the workspace or one hub (UC-INS-21): which are on, which level decided
 * it and which locked it, and the switch. The answer of a switch is every module at the place, so
 * the read is invalidated rather than patched, and the capabilities with it - `modules_on` is what
 * every other screen asks.
 */

import type { ModuleList, ModuleOptionList, ModuleOptionSwitch, ModuleReach, ModulesOn, ModuleStandardSet, ModuleState, ModuleSwitch, ResourceState } from '@hubtask/sync-engine';

import { engine, INTENT } from './engine.ts';
import { switchBody } from './modules.ts';

export { asksFirst, asksWhichHubs, hubsOffered, isOfferSettled, isSetHere, offReach, modulesHere, moduleCodes, switchOnFor, unavailableBecause, type ModulePlace } from './modules.ts';

const PATH = '/tenant/modules';
const CAPABILITIES = '/meta/capabilities';
// Every place's own set, which a switch at the workspace or a hub can change.
const PLACES = '/containers/*/modules';

const pathAt = (hubId?: string) => (hubId ? `${PATH}?hub_id=${encodeURIComponent(hubId)}` : PATH);

class Modules {
  /**
   * Reads the modules at the workspace or one hub; the answer goes to the caller, because the
   * administration's section and a hub's settings each draw their own place. **From `untrack`**.
   */
  at(hubId: string | undefined, onNext: (state: ResourceState<ModuleList>) => void): () => void {
    return engine.subscribe<ModuleList>({ path: pathAt(hubId) }, onNext);
  }

  /** Reads one product's options at a collection, as it uses them (UC-WRK-50 check 7). **From `untrack`**. */
  optionsAtCollection(module: ModuleState['module'], collectionId: string, onNext: (state: ResourceState<ModuleOptionList>) => void): () => void {
    return engine.subscribe<ModuleOptionList>({ path: `${PATH}/${encodeURIComponent(module)}/options?collection_id=${encodeURIComponent(collectionId)}` }, onNext);
  }

  /**
   * Reads the modules on at a hub, or at the hub a collection is in, for anybody who may read the
   * place: what its screens are drawn for. **From `untrack`**.
   */
  here(containerId: string, onNext: (state: ResourceState<ModulesOn>) => void): () => void {
    return engine.subscribe<ModulesOn>({ path: `/containers/${encodeURIComponent(containerId)}/modules` }, onNext);
  }

  /** Reads whom and what switching a module off at the place reaches, before asking. **From `untrack`**. */
  reach(module: ModuleState['module'], hubId: string | undefined, onNext: (state: ResourceState<ModuleReach>) => void): () => void {
    const at = `${PATH}/${encodeURIComponent(module)}/reach`;
    return engine.subscribe<ModuleReach>({ path: hubId ? `${at}?hub_id=${encodeURIComponent(hubId)}` : at }, onNext);
  }

  /**
   * Reads what leaving an option out at a hub or a collection would hide, before asking (UC-WRK-50
   * check 8): how many objects of each kind it holds there. **From `untrack`**.
   */
  optionReach(
    module: ModuleState['module'], option: string, at: { hubId?: string | undefined; collectionId?: string | undefined },
    onNext: (state: ResourceState<ModuleReach>) => void,
  ): () => void {
    const query = at.collectionId ? `?collection_id=${encodeURIComponent(at.collectionId)}` : at.hubId ? `?hub_id=${encodeURIComponent(at.hubId)}` : '';
    return engine.subscribe<ModuleReach>({ path: `${PATH}/${encodeURIComponent(module)}/options/${encodeURIComponent(option)}/reach${query}` }, onNext);
  }

  /**
   * Switches one module on, off, or back to the level above. `inHubs` are the existing hubs a
   * workspace's switch-on switches on as well; without them no hub that exists changes.
   */
  async switch(module: ModuleState['module'], to: ModuleSwitch['switch'], hubId?: string, inHubs: readonly string[] = []): Promise<ModuleList> {
    return engine.mutate<ModuleList>('PUT', `${PATH}/${encodeURIComponent(module)}`, switchBody(to, hubId, inHubs), {
      idempotencyKey: INTENT,
      invalidates: [PATH, CAPABILITIES, PLACES],
    });
  }

  /**
   * Writes one option of a product at the workspace, a hub or a collection (UC-WRK-50 checks 6, 7
   * and 9). The answer is every option there; the modules' read carries them too, so it is read
   * again rather than patched.
   */
  async setOption(module: ModuleState['module'], option: string, body: ModuleOptionSwitch): Promise<ModuleOptionList> {
    return engine.mutate<ModuleOptionList>('PUT', `${PATH}/${encodeURIComponent(module)}/options/${encodeURIComponent(option)}`, body, {
      idempotencyKey: INTENT,
      invalidates: [PATH, CAPABILITIES, PLACES],
    });
  }

  /** Saves the product's standard set at the workspace in one write (check 10); no hub changes. */
  async setStandardSet(module: ModuleState['module'], body: ModuleStandardSet): Promise<ModuleOptionList> {
    return engine.mutate<ModuleOptionList>('PUT', `${PATH}/${encodeURIComponent(module)}/standard-set`, body, {
      invalidates: [PATH],
    });
  }
}

export const modules = new Modules();
