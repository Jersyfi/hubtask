// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A template put on a drawn board, shipped or the workspace's own (`specification.md` §7.1): a
// workspace template is read, its files placed on the board, and its objects put under new ids,
// naming the board's own copy of each office file the template keeps.

import type { Element } from '@hubtask/whiteboard';

import { placeTemplateFiles } from '../../data/whiteboards.ts';
import { whiteboards } from '../../data/whiteboards.svelte.ts';
import { whiteboardTemplates } from '../../data/whiteboardTemplates.svelte.ts';
import { toast } from '../../frame/toasts.svelte.ts';
import { messages, t } from '../../i18n/i18n.svelte.ts';
import { renderProblem } from '../../problem.ts';
import { shippedOf, workspaceIdOf, type Start } from '../starts.ts';
import type { BoardStore } from '../store/BoardStore.svelte.ts';

/** Puts the start on the board; answers false where a workspace template could not be read. */
export async function putStart(store: BoardStore, choice: Start, name: string): Promise<boolean> {
  const shipped = shippedOf(choice);
  if (shipped) store.putTemplate(shipped);
  const id = workspaceIdOf(choice);
  if (!id) return true;
  try {
    const read = await whiteboardTemplates.read(id);
    // Its files are placed on this board first, or its readers read none; an office file is placed
    // as the board's own copy, which the objects put then name.
    const { elements, failed } = await placeTemplateFiles(read.elements as Element[], (media) => whiteboards.placeMedia(store.board.id, media));
    store.putOwnTemplate(elements, name);
    if (failed.length > 0) toast.show({ text: t('app.whiteboards.carried_unplaced', { count: String(failed.length) }), tone: 'warning' });
    return true;
  } catch (error) {
    toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
    return false;
  }
}
