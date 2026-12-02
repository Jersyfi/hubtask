// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Files dragged over the board and dropped (`specification-client.md` §8.2): while they are over it
 * the whole board is the drop target and says what will land, counted by kind; the drop puts them
 * where the pointer let go. The stage and the drop outline over it both take the events.
 */

import type { BoardStore } from '../store/BoardStore.svelte.ts';
import { kindOfFile } from './place.ts';

const isFiles = (event: DragEvent) => !!event.dataTransfer && [...event.dataTransfer.types].includes('Files');

export function dragOver(store: BoardStore, event: DragEvent): void {
  if (!store.writable || !isFiles(event)) return;
  event.preventDefault();
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy';
  if (store.filesOver) return;
  // A browser names a dragged file's type before the drop, never its name.
  const kinds = [...(event.dataTransfer?.items ?? [])].filter((item) => item.kind === 'file').map((item) => kindOfFile(item.type));
  store.filesOver = { pictures: kinds.filter((k) => k === 'picture').length, pdfs: kinds.filter((k) => k === 'pdf').length, files: kinds.filter((k) => k === 'file').length };
}

/** Left the board: the target is gone. Moving onto the outline over the stage is no leaving. */
export function dragLeave(store: BoardStore, event: DragEvent): void {
  const to = event.relatedTarget as Node | null;
  if (to && (store.parts.surface?.contains(to) || (to instanceof Element && to.closest('[data-board-drop]')))) return;
  store.filesOver = undefined;
}

export function dropped(store: BoardStore, event: DragEvent): void {
  store.filesOver = undefined;
  if (!store.writable || !isFiles(event)) return;
  event.preventDefault();
  const rect = store.parts.surface?.getBoundingClientRect();
  const at = { x: store.view.x + (event.clientX - (rect?.left ?? 0)) / store.view.zoom, y: store.view.y + (event.clientY - (rect?.top ?? 0)) / store.view.zoom };
  store.putFiles([...(event.dataTransfer?.files ?? [])], at);
}
