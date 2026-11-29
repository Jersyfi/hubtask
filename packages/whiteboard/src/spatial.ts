// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Which objects may lie at a point or in a box, answered from a grid of square cells instead of a
 * pass over every object (`specification-client.md` §5.9, A-6). It answers candidates: the caller
 * tests each one precisely. An object covering more cells than `LARGE_CELLS` - a large frame -
 * stands in a list of its own that every query also answers.
 */

import type { Box, Point } from './geometry.ts';

const LARGE_CELLS = 64;

export class GridIndex {
  readonly #cell: number;
  readonly #cells = new Map<string, Set<string>>();
  readonly #boxes = new Map<string, Box>();
  readonly #large = new Set<string>();

  constructor(cell = 512) {
    this.#cell = cell;
  }

  /** Puts an object at its box, in place of the box it had. */
  put(id: string, box: Box): void {
    this.delete(id);
    this.#boxes.set(id, box);
    const [c0, r0, c1, r1] = this.#span(box);
    if ((c1 - c0 + 1) * (r1 - r0 + 1) > LARGE_CELLS) {
      this.#large.add(id);
      return;
    }
    for (let c = c0; c <= c1; c++) {
      for (let r = r0; r <= r1; r++) {
        const key = `${c}:${r}`;
        const ids = this.#cells.get(key);
        if (ids) ids.add(id);
        else this.#cells.set(key, new Set([id]));
      }
    }
  }

  delete(id: string): void {
    const box = this.#boxes.get(id);
    if (!box) return;
    this.#boxes.delete(id);
    if (this.#large.delete(id)) return;
    const [c0, r0, c1, r1] = this.#span(box);
    for (let c = c0; c <= c1; c++) {
      for (let r = r0; r <= r1; r++) {
        const key = `${c}:${r}`;
        const ids = this.#cells.get(key);
        if (!ids) continue;
        ids.delete(id);
        if (ids.size === 0) this.#cells.delete(key);
      }
    }
  }

  /** The objects whose box comes within `reach` of a point, unordered. */
  at(point: Point, reach: number): readonly string[] {
    return this.within({ left: point.x - reach, top: point.y - reach, right: point.x + reach, bottom: point.y + reach });
  }

  /** The objects whose box meets a box, unordered. */
  within(area: Box): readonly string[] {
    const found = new Set<string>();
    const meets = (id: string) => {
      const b = this.#boxes.get(id);
      return !!b && b.left <= area.right && b.right >= area.left && b.top <= area.bottom && b.bottom >= area.top;
    };
    const [c0, r0, c1, r1] = this.#span(area);
    if ((c1 - c0 + 1) * (r1 - r0 + 1) > this.#cells.size) {
      for (const ids of this.#cells.values()) for (const id of ids) if (meets(id)) found.add(id);
    } else {
      for (let c = c0; c <= c1; c++) {
        for (let r = r0; r <= r1; r++) {
          const ids = this.#cells.get(`${c}:${r}`);
          if (ids) for (const id of ids) if (meets(id)) found.add(id);
        }
      }
    }
    for (const id of this.#large) if (meets(id)) found.add(id);
    return [...found];
  }

  #span(box: Box): [number, number, number, number] {
    const cell = this.#cell;
    return [Math.floor(box.left / cell), Math.floor(box.top / cell), Math.floor(box.right / cell), Math.floor(box.bottom / cell)];
  }
}
