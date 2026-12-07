// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The workspace's own templates as a screen offers them (`specification.md` §7.1): the list, and
// each one's objects for its drawing, read once as it is offered.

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

/** Subscribes, in the calling component, to the workspace's templates; `isDrawn` reads their objects too. */
export function ownTemplates({ isDrawn = true }: { isDrawn?: boolean } = {}): OwnTemplates {
  const listed = resource<WhiteboardTemplateList>(templatesPath);
  const list = $derived(listed.state.status === 'ready' ? listed.state.data.data : []);
  let drawn = $state<Record<string, Element[]>>({});
  $effect(() => {
    if (!isDrawn) return;
    const ids = list.map((each) => each.id);
    untrack(() => {
      for (const id of ids) {
        if (drawn[id]) continue;
        drawn = { ...drawn, [id]: [] };
        void whiteboardTemplates.read(id).then((read) => (drawn = { ...drawn, [id]: read.elements as Element[] }), () => undefined);
      }
    });
  });
  return {
    get list() { return list; },
    drawnOf: (id) => drawn[id] ?? [],
  };
}
