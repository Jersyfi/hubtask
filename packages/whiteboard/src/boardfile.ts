// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What the export writes for the server to read back (`specification.md` §2.9): the package's
 * entries and the board an SVG carries in its metadata. The export pane writes these and the
 * round-trip test writes its fixtures with them, so the server's tests read the client's own output.
 */

import type { ZipEntry } from './zip.ts';

/** A file the native export names. */
export interface NativeFile { media_id: string; name?: string | null; content_type: string; byte_size: number }

/** The native document, version 2, as the server's export answers it. */
export interface NativeDocument { format: string; version: number; title: string; exported_at: string; elements: readonly unknown[]; files?: readonly NativeFile[] }

/** A file read for the package with its bytes' SHA-256 in hex; one that could not be read is not given. */
export interface PackedFile { file: NativeFile; bytes: Uint8Array; sha256: string }

/**
 * The package's entries: the document first, each file it names with its path and hash, then each
 * file's bytes once under `files/<sha256>`. A file not given is left out of the list, so an import
 * draws its place rather than reading a file the package does not hold.
 */
export function packageEntries(native: NativeDocument, packed: readonly PackedFile[], modified: Date): ZipEntry[] {
  const entries: ZipEntry[] = [];
  const files = packed.map(({ file, bytes, sha256 }) => {
    const path = `files/${sha256}`;
    if (!entries.some((e) => e.name === path)) entries.push({ name: path, bytes, modified });
    return { ...file, path, sha256 };
  });
  const document = new TextEncoder().encode(JSON.stringify({ ...native, files }, null, 2));
  return [{ name: 'hubtask-board.json', bytes: document, modified }, ...entries];
}

/** The board an SVG carries: the native document of the drawn objects, version 2 and without files, in standard base64. */
export function carriedBoard(title: string, exportedAt: string, elements: readonly unknown[]): string {
  const bytes = new TextEncoder().encode(JSON.stringify({ format: 'hubtask.whiteboard', version: 2, title, exported_at: exportedAt, elements }));
  let binary = '';
  for (let i = 0; i < bytes.length; i += 0x8000) binary += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
  return btoa(binary);
}
