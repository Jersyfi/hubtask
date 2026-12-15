// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The workspace's own templates as a screen offers them (`specification.md` §7.1): the list, and
// the objects of those a screen draws, each read once for the whole app (`templatesdrawn.ts`).

import type { WhiteboardTemplate, WhiteboardTemplateList } from '@hubtask/sync-engine';
import type { Element } from '@hubtask/whiteboard';
import { untrack } from 'svelte';

import { resource } from '../data/resource.svelte.ts';
import { templatesPath, whiteboardTemplates } from '../data/whiteboardTemplates.svelte.ts';
import { askDrawn, drawnAt, whenDrawnChanges } from './templatesdrawn.ts';

export interface OwnTemplates {
  readonly list: readonly WhiteboardTemplate[];
  /** Whether the list has arrived: before, an empty list says nothing about the workspace. */
  readonly isReady: boolean;
  /** The objects a template's card draws; none until they are read. */
  drawnOf(id: string): readonly Element[];
}

/** Counts the changes to the objects read, so a screen drawing them draws again. */
let arrived = $state(0);
whenDrawnChanges(() => (arrived += 1));
const keyOf = (template: WhiteboardTemplate) => `${template.id}@${template.version}`;

/**
 * Subscribes, in the calling component, to the workspace's templates. `drawn` names the ids the
 * screen draws: only their objects are read, a template the list alone names is never read whole.
 * `fresh` reads a list already held again as the component opens: a dialog offering templates to
 * use offers none an administrator removed elsewhere meanwhile.
 */
export function ownTemplates({ drawn: shown = () => [], fresh = false }: { drawn?: () => readonly string[]; fresh?: boolean } = {}): OwnTemplates {
  const listed = resource<WhiteboardTemplateList>(templatesPath);
  // A list not held yet is read by the subscription itself; reading it here too would ask twice.
  if (fresh && listed.state.status === 'ready') void listed.refresh();
  const list = $derived(listed.state.status === 'ready' ? listed.state.data.data : []);
  $effect(() => {
    const wanted = new Set(shown());
    const read = list.filter((each) => wanted.has(each.id));
    untrack(() => {
      for (const template of read) {
        askDrawn(keyOf(template), () => whiteboardTemplates.read(template.id).then((one) => one.elements as Element[]));
      }
    });
  });
  return {
    get list() { return list; },
    get isReady() { return listed.state.status === 'ready'; },
    drawnOf: (id) => {
      void arrived;
      const template = list.find((each) => each.id === id);
      return template ? drawnAt(keyOf(template)) : [];
    },
  };
}
