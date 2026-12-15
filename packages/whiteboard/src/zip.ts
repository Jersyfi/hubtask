// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The native package (`specification-client.md` §9.5): a ZIP (PKWARE APPNOTE 6.3) written by hand,
 * every entry stored without compression - pictures are compressed already - its names in UTF-8
 * (general purpose flag bit 11), without ZIP64.
 */

export interface ZipEntry { name: string; bytes: Uint8Array; modified: Date }

/** What a ZIP without ZIP64 holds at most: offsets and sizes are four bytes. */
export const ZIP_LIMIT = 0xffff_ffff;

/** A package past ZIP_LIMIT, or of more entries than a ZIP without ZIP64 counts. */
export class ZipTooLargeError extends Error {
  constructor() {
    super('zip too large');
    this.name = 'ZipTooLargeError';
  }
}

const CRC_TABLE = (() => {
  const table = new Uint32Array(256);
  for (let n = 0; n < 256; n++) {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    table[n] = c >>> 0;
  }
  return table;
})();

/** CRC-32 (ISO 3309) by the table method. */
export function crc32(bytes: Uint8Array): number {
  let c = 0xffffffff;
  for (const byte of bytes) c = (CRC_TABLE[(c ^ byte) & 0xff] as number) ^ (c >>> 8);
  return (c ^ 0xffffffff) >>> 0;
}

/** A date as MS-DOS keeps it: two-second steps, years from 1980. */
function dosTime(at: Date): { time: number; date: number } {
  const year = Math.min(Math.max(at.getFullYear(), 1980), 2107);
  return {
    time: (at.getHours() << 11) | (at.getMinutes() << 5) | Math.floor(at.getSeconds() / 2),
    date: ((year - 1980) << 9) | ((at.getMonth() + 1) << 5) | at.getDate(),
  };
}

/** The entries as one stored ZIP, in their order. */
export function zipStore(files: readonly ZipEntry[]): Uint8Array {
  const encoder = new TextEncoder();
  const raws = files.map((f) => encoder.encode(f.name));
  const locals = files.reduce((sum, f, i) => sum + 30 + (raws[i] as Uint8Array).length + f.bytes.length, 0);
  const central = raws.reduce((sum, raw) => sum + 46 + raw.length, 0);
  if (files.length > 0xffff || locals + central + 22 > ZIP_LIMIT) throw new ZipTooLargeError();
  const named = files.map((f, i) => ({ ...f, raw: raws[i] as Uint8Array, crc: crc32(f.bytes), ...dosTime(f.modified) }));
  const out = new Uint8Array(locals + central + 22);
  const view = new DataView(out.buffer);
  let at = 0;
  const u16 = (value: number) => { view.setUint16(at, value, true); at += 2; };
  const u32 = (value: number) => { view.setUint32(at, value >>> 0, true); at += 4; };
  const bytes = (value: Uint8Array) => { out.set(value, at); at += value.length; };
  const offsets: number[] = [];
  for (const f of named) {
    offsets.push(at);
    u32(0x04034b50); u16(20); u16(0x0800); u16(0); u16(f.time); u16(f.date);
    u32(f.crc); u32(f.bytes.length); u32(f.bytes.length); u16(f.raw.length); u16(0);
    bytes(f.raw); bytes(f.bytes);
  }
  const start = at;
  named.forEach((f, i) => {
    u32(0x02014b50); u16(20); u16(20); u16(0x0800); u16(0); u16(f.time); u16(f.date);
    u32(f.crc); u32(f.bytes.length); u32(f.bytes.length); u16(f.raw.length); u16(0); u16(0); u16(0); u16(0); u32(0);
    u32(offsets[i] as number);
    bytes(f.raw);
  });
  const size = at - start;
  u32(0x06054b50); u16(0); u16(0); u16(named.length); u16(named.length); u32(size); u32(start); u16(0);
  return out;
}
