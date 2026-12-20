// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What a package may hold so that it can be brought in again (`specification.md` §2.9): the
 * conversion reads at most `max_package_entries` entries and `max_package_bytes` bytes unpacked,
 * and the package arrives as an upload of at most `max_upload_bytes`. The installation names all
 * three in `/meta/capabilities`; one it does not name bounds nothing here.
 */

export interface PackageLimits { entries?: number; bytes?: number; upload?: number }

/** A package that could not be read back: by its entries, or by its bytes against the smaller bound. */
export interface PackageRefusal { kind: 'entries' | 'bytes'; limit: number; found: number }

const positive = (limits: Record<string, unknown> | undefined, key: string) => {
  const value = limits?.[key];
  return typeof value === 'number' && Number.isFinite(value) && value > 0 ? value : undefined;
};

/** The bounds from the capabilities' `limits`. */
export function packageLimitsOf(limits: Record<string, unknown> | undefined): PackageLimits {
  return { entries: positive(limits, 'max_package_entries'), bytes: positive(limits, 'max_package_bytes'), upload: positive(limits, 'max_upload_bytes') };
}

/**
 * Whether a package of `entries` entries whose entries hold `unpacked` bytes, and whose file is
 * `packed` bytes where it is written already, would be refused when read back; the refusal names
 * the bound it passes. Before the files are read, `unpacked` is their records' sizes and stands for
 * the file as well.
 */
export function packageRefusal(limits: PackageLimits, { entries, unpacked, packed = unpacked }: { entries: number; unpacked: number; packed?: number }): PackageRefusal | undefined {
  if (limits.entries !== undefined && entries > limits.entries) return { kind: 'entries', limit: limits.entries, found: entries };
  const bounds = [
    ...(limits.bytes !== undefined ? [{ limit: limits.bytes, found: unpacked }] : []),
    ...(limits.upload !== undefined ? [{ limit: limits.upload, found: packed }] : []),
  ].filter(({ limit, found }) => found > limit);
  if (bounds.length === 0) return undefined;
  const smallest = bounds.reduce((a, b) => (b.limit < a.limit ? b : a));
  return { kind: 'bytes', ...smallest };
}
