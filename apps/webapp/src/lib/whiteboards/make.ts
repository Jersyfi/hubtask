// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A new board is made and opened (`specification-client.md` §12.1): blank, it opens with the new
// board's sheet, or with its title open once the sheet was answered; from a template, with the
// template on it and the template's name.

import { elementId } from '@hubtask/whiteboard';

import { actor } from '../data/account.svelte.ts';
import { newBoardPath, whiteboards } from '../data/whiteboards.svelte.ts';
import { whiteboardTemplates } from '../data/whiteboardTemplates.svelte.ts';
import { naming, t } from '../i18n/i18n.svelte.ts';
import { startElements } from './BoardTemplates.svelte';
import { boardDay, isDayName, shippedOf, workspaceIdOf, type Start } from './starts.ts';

/**
 * Where an empty board opens whose sheet was already answered: its title ready to be typed over
 * (`name`), or a file asked for (`import`).
 */
export const answeredBoardPath = (boardId: string, then: 'name' | 'import') => `/whiteboards/${boardId}?new=${then}`;

/**
 * An empty board's name, the day in it: stored in the account's language, else the workspace's
 * (`naming.ts`) - as far as that language is read; `emptyBoardName` waits for it. The day is the
 * account's, in its time zone.
 */
export function dayBoardName(now: Date = new Date()): string {
  return naming.t('app.whiteboards.default_name', { day: boardDay(now, naming.locale, actor.zone) });
}

/** An empty board's name once the language it is stored in is read. */
export async function emptyBoardName(now: Date = new Date()): Promise<string> {
  await naming.ready;
  return dayBoardName(now);
}

/** Whether a board still has the name it was made with when empty, on the day it was made. */
export function isEmptyBoardName(title: string, made: Date): boolean {
  return isDayName(title, made, naming.locale, (day) => naming.t('app.whiteboards.default_name', { day }), actor.zone);
}

interface Making {
  readonly parentPageId?: string;
  /** The sheet was answered before the board was made: an empty board does not ask again. */
  readonly then?: 'name' | 'import';
  /** A workspace template's own name, which the board takes. */
  readonly templateName?: string;
}

/** Makes a board in the hub and answers where it opens. */
export async function makeBoard(hubId: string, choice: Start = 'BLANK', making: Making = {}): Promise<string> {
  const parent = making.parentPageId ? { parent_page_id: making.parentPageId } : {};
  const workspaceId = workspaceIdOf(choice);
  if (workspaceId) {
    // The server copies the template's objects and places its files (`specification.md` §7.1).
    const title = making.templateName ?? (await emptyBoardName());
    const made = await whiteboards.create(hubId, { title, template_id: workspaceId, ...parent }).catch(async (error: unknown) => {
      await whiteboardTemplates.rereadWhenGone(error);
      throw error;
    });
    return `/whiteboards/${made.id}`;
  }
  const shipped = shippedOf(choice);
  if (shipped) {
    const elements = startElements(shipped, (key) => t(`app.whiteboards.word_${key}`), elementId);
    await naming.ready;
    const made = await whiteboards.create(hubId, { title: naming.t(`app.whiteboards.start_${shipped.toLowerCase()}`), ...parent, elements: elements as never });
    return `/whiteboards/${made.id}`;
  }
  const made = await whiteboards.create(hubId, { title: await emptyBoardName(), ...parent });
  return making.then ? answeredBoardPath(made.id, making.then) : newBoardPath(made.id);
}
