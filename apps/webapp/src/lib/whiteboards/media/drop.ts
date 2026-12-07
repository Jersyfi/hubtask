// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Files dragged over the board and dropped (`specification-client.md` §8.2): while they are over it
 * the whole board is the drop target and says what will land, counted by kind; the drop puts them
 * where the pointer let go. The board's frame takes the events, so a drop on an island or the pane
 * lands on the board too and never opens the file in the tab.
 */

import type { BoardStore } from '../store/BoardStore.svelte.ts';
import { kindOfFile } from './place.ts';

const isFiles = (event: DragEvent) => !!event.dataTransfer && [...event.dataTransfer.types].includes('Files');

export function dragOver(store: BoardStore, event: DragEvent): void {
  if (!isFiles(event)) return;
  // Taken from a reader too, who puts nothing: a file let go on the board never opens in the tab.
  event.preventDefault();
  const takes = store.writable && !store.isConnecting;
  if (event.dataTransfer) event.dataTransfer.dropEffect = takes ? 'copy' : 'none';
  if (!takes) return;
  if (store.filesOver) return;
  // A browser names a dragged file's type before the drop, never its name.
  const kinds = [...(event.dataTransfer?.items ?? [])].filter((item) => item.kind === 'file').map((item) => kindOfFile(item.type));
  store.filesOver = { pictures: kinds.filter((k) => k === 'picture').length, pdfs: kinds.filter((k) => k === 'pdf').length, files: kinds.filter((k) => k === 'file').length };
}

/** Left the board: the target is gone. Moving onto anything inside the board's frame is no leaving. */
export function dragLeave(store: BoardStore, event: DragEvent): void {
  const to = event.relatedTarget as Node | null;
  if (to && event.currentTarget instanceof Node && event.currentTarget.contains(to)) return;
  store.filesOver = undefined;
}

export function dropped(store: BoardStore, event: DragEvent): void {
  store.filesOver = undefined;
  if (!isFiles(event)) return;
  event.preventDefault();
  if (store.writable && store.isConnecting) store.refuseConnecting();
  if (!store.writable || store.isConnecting) return;
  const rect = store.parts.surface?.getBoundingClientRect();
  const at = { x: store.view.x + (event.clientX - (rect?.left ?? 0)) / store.view.zoom, y: store.view.y + (event.clientY - (rect?.top ?? 0)) / store.view.zoom };
  store.putFiles([...(event.dataTransfer?.files ?? [])], at, true);
}
