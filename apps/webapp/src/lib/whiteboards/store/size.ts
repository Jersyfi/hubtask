// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * How large and how full the scene is (`specification-client.md` §3.5, W-14). The size is a sum
 * kept per object: a change re-measures only the objects it touched, so the whole scene is never
 * encoded between saves. Each save's answer sets the sum to the server's measure. The fullness
 * message and the save's pause read it.
 */

import { wire, type Element } from '@hubtask/whiteboard';

const encoder = new TextEncoder();

/** An object's length in compact JSON, in UTF-8 bytes, as the saved scene carries it. */
export function bytesOf(e: Element): number {
  return encoder.encode(JSON.stringify(wire(e))).length;
}

export class SceneSize {
  readonly #bytes = new Map<string, number>();
  #sum = 0;
  /** The server's measure, until the next change. */
  #told: number | undefined;

  constructor(elements: readonly Element[] = []) {
    this.reset(elements);
  }

  /** Measures every object anew. */
  reset(elements: readonly Element[]): void {
    this.#bytes.clear();
    this.#sum = 0;
    for (const e of elements) this.#put(e.id, bytesOf(e));
    this.#told = undefined;
  }

  /** The objects a change touched: each re-measured, or dropped where `get` no longer finds it. */
  apply(ids: Iterable<string>, get: (id: string) => Element | undefined): void {
    for (const id of ids) {
      const e = get(id);
      this.#sum -= this.#bytes.get(id) ?? 0;
      this.#bytes.delete(id);
      if (e) this.#put(id, bytesOf(e));
    }
    this.#told = undefined;
  }

  /** Sets the size to what the server measured for the scene it stored. */
  tell(bytes: number): void {
    this.#told = bytes;
  }

  /** The scene's bytes as a JSON array: the objects, the commas between them and the brackets. */
  get bytes(): number {
    if (this.#told !== undefined) return this.#told;
    return this.#sum + Math.max(0, this.#bytes.size - 1) + 2;
  }

  get count(): number {
    return this.#bytes.size;
  }

  #put(id: string, bytes: number): void {
    this.#bytes.set(id, bytes);
    this.#sum += bytes;
  }
}

/** The board's limits as the capabilities name them. */
export interface BoardLimits { elements?: number; bytes?: number; files?: number }

export interface Fullness {
  /** The limit nearest to being reached. */
  of: 'elements' | 'bytes' | 'files';
  /** How full, in whole percent, rounded down. */
  percent: number;
  used: number;
  maximum: number;
}

/** From four fifths of a limit on (W-14). */
export const FULL_FROM = 0.8;

/** How full the board is by its nearest limit, from four fifths on; undefined below. */
export function fullnessOf(limits: BoardLimits, used: { elements: number; bytes: number; files: number }): Fullness | undefined {
  let nearest: Fullness | undefined;
  for (const limit of ['elements', 'bytes', 'files'] as const) {
    const maximum = limits[limit];
    if (!maximum || maximum <= 0) continue;
    const share = used[limit] / maximum;
    if (share < FULL_FROM || (nearest && share <= nearest.used / nearest.maximum)) continue;
    nearest = { of: limit, percent: Math.floor(share * 100), used: used[limit], maximum };
  }
  return nearest;
}

/** The board's limits from the capabilities' `limits`. */
export function limitsOf(limits: Record<string, unknown> | undefined): BoardLimits {
  const number = (key: string) => (typeof limits?.[key] === 'number' ? (limits[key] as number) : undefined);
  return { elements: number('max_board_elements'), bytes: number('max_board_scene_bytes'), files: number('max_board_files') };
}
