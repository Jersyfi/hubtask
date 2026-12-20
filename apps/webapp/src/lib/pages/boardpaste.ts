// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A board's address pasted in a page (`specification-client.md` §12.5): `hubtask:whiteboard/<id>`
 * or this installation's own `/whiteboards/<id>`, each with a frame after `#`, is the live board.
 * Anything else, another installation's link included, is no board.
 */

import { parseAddress, type ReferenceAttrs } from '@hubtask/editor';

const BOARD_PATH = /^\/whiteboards\/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})\/?$/u;
const FRAME = /^[A-Za-z0-9_-]{1,64}$/u;

export function boardOfPaste(text: string, origin: string): ReferenceAttrs | undefined {
  const words = text.trim();
  if (words === '' || /\s/u.test(words)) return undefined;
  if (words.startsWith('hubtask:')) {
    const ref = parseAddress(words);
    return ref?.kind === 'whiteboard' ? ref : undefined;
  }
  let url: URL;
  try { url = new URL(words); } catch { return undefined; }
  if (url.origin !== origin) return undefined;
  const id = BOARD_PATH.exec(url.pathname)?.[1];
  if (!id) return undefined;
  const frame = url.hash.slice(1);
  if (frame !== '' && !FRAME.test(frame)) return undefined;
  return { kind: 'whiteboard', id: id.toLowerCase(), anchor: frame || null };
}
