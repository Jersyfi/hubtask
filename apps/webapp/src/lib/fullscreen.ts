// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The browser's full screen, for presenting and for Focus (`specification-client.md` §17.3):
 * presenting asks it for the board's element, Focus for the page's root. Plain functions over the
 * document, so a test hands in its own.
 */

/** The part of a document full screen needs. */
export interface FullScreenDocument extends EventTarget {
  readonly fullscreenEnabled: boolean;
  readonly fullscreenElement: Element | null;
  exitFullscreen(): Promise<void>;
}

/** Asks full screen for `element`; answers whether the browser took it. Most phones offer none. */
export async function enterFullScreen(element: Element, doc: FullScreenDocument = document): Promise<boolean> {
  if (!doc.fullscreenEnabled || typeof element.requestFullscreen !== 'function') return false;
  try {
    await element.requestFullscreen();
    return true;
  } catch {
    return false;
  }
}

/** Leaves the element on top of full screen; nothing while none is. */
export function leaveFullScreen(doc: FullScreenDocument = document): void {
  if (doc.fullscreenElement) void doc.exitFullscreen().catch(() => {});
}

/** Calls `gone` each time the browser leaves full screen entirely, until the returned stop runs. */
export function onFullScreenGone(gone: () => void, doc: FullScreenDocument = document): () => void {
  const changed = () => { if (!doc.fullscreenElement) gone(); };
  doc.addEventListener('fullscreenchange', changed);
  return () => doc.removeEventListener('fullscreenchange', changed);
}
