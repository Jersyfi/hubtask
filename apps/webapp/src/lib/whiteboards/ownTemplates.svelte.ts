// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The workspace's own templates as a screen offers them (`specification.md` §7.1): the list, and
// the objects of those a screen draws, each read once for the whole app, by its id and version.

import type { WhiteboardTemplate, WhiteboardTemplateList } from '@hubtask/sync-engine';
import type { Element } from '@hubtask/whiteboard';
import { untrack } from 'svelte';

import { resource } from '../data/resource.svelte.ts';
import { templatesPath, whiteboardTemplates } from '../data/whiteboardTemplates.svelte.ts';

export interface OwnTemplates {
  readonly list: readonly WhiteboardTemplate[];
  /** The objects a template's card draws; none until they are read. */
  drawnOf(id: string): readonly Element[];
}

/** A template's objects by `id@version`, shared by every gallery: two on one screen read once. */
let drawn = $state<Record<string, readonly Element[]>>({});
const asked = new Set<string>();
const keyOf = (template: WhiteboardTemplate) => `${template.id}@${template.version}`;

/**
 * Subscribes, in the calling component, to the workspace's templates. `drawn` names the ids the
 * screen draws: only their objects are read, a template the list alone names is never read whole.
 */
export function ownTemplates({ drawn: shown = () => [] }: { drawn?: () => readonly string[] } = {}): OwnTemplates {
  const listed = resource<WhiteboardTemplateList>(templatesPath);
  const list = $derived(listed.state.status === 'ready' ? listed.state.data.data : []);
  $effect(() => {
    const wanted = new Set(shown());
    const read = list.filter((each) => wanted.has(each.id));
    untrack(() => {
      for (const template of read) {
        const key = keyOf(template);
        if (asked.has(key)) continue;
        asked.add(key);
        void whiteboardTemplates.read(template.id).then(
          (one) => (drawn = { ...drawn, [key]: one.elements as Element[] }),
          () => asked.delete(key),
        );
      }
    });
  });
  return {
    get list() { return list; },
    drawnOf: (id) => {
      const template = list.find((each) => each.id === id);
      return (template && drawn[keyOf(template)]) || [];
    },
  };
}
