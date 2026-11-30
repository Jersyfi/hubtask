// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A board's objects in drawing order, kept up to date by the objects that changed instead of a
 * full sort per change (`specification-client.md` §5.9, A-6). The order is two layers (§3.3):
 * every frame, then every other object, each by `z`, ties broken by identifier, the last on top -
 * the order `Board.elements()` answers. A frame so lies under what it holds whenever it is drawn.
 */

import { box, type Box } from './geometry.ts';
import type { Element } from './scene.ts';

/** An object and its place in the order, as the live document holds it. */
export interface Ranked { element: Element; z: number }

/** The layer an object is drawn in: frames first. */
const layerOf = (e: Element): number => (e.kind === 'FRAME' ? 0 : 1);

/** Where an order command puts an object: on top of its layer, one step up, one down, under all. */
export type Order = 'front' | 'forward' | 'backward' | 'back';

function before(a: Ranked, b: Ranked): number {
  return layerOf(a.element) - layerOf(b.element) || a.z - b.z || (a.element.id < b.element.id ? -1 : a.element.id > b.element.id ? 1 : 0);
}

/**
 * A saved scene's objects in the order the board draws them: its array order is their `z`, as
 * `Board.seed` takes it, so frames come first and the rest keep their order. The embed and every
 * picture of a board draw by this, so none draws a frame over what it holds.
 */
export function drawingOrder(elements: readonly Element[]): readonly Element[] {
  return new SceneIndex(elements.map((element, z) => ({ element, z }))).ordered;
}

const holds = (outer: Box, inner: Box) => inner.left >= outer.left && inner.top >= outer.top && inner.right <= outer.right && inner.bottom <= outer.bottom;

/**
 * The `z` of a frame put among other frames (§3.3): over every frame that wholly holds it and under
 * every frame it wholly holds, strictly, so no tie with either is left to the identifiers;
 * undefined where it holds no frame and the top of the layer serves.
 */
export function nestedFrameZ(own: Box, frames: readonly Ranked[]): number | undefined {
  let over = Number.NEGATIVE_INFINITY;
  let under = Number.POSITIVE_INFINITY;
  for (const { element, z } of frames) {
    if (element.kind !== 'FRAME') continue;
    const b = box(element);
    if (holds(b, own)) over = Math.max(over, z);
    else if (holds(own, b)) under = Math.min(under, z);
  }
  if (!Number.isFinite(under)) return undefined;
  return Number.isFinite(over) && over < under ? (over + under) / 2 : under - 1;
}

export class SceneIndex {
  #rows: Ranked[];
  readonly #byId = new Map<string, Ranked>();
  #rank: Map<string, number> | undefined;
  #ordered: readonly Element[] | undefined;
  #attached: Map<string, string[]> | undefined;
  #elementsById: Map<string, Element> | undefined;

  constructor(entries: readonly Ranked[]) {
    this.#rows = [...entries].sort(before);
    for (const row of this.#rows) this.#byId.set(row.element.id, row);
  }

  /**
   * Takes the changed objects in: an object answers its new state, `undefined` that it is gone. An
   * object whose `z` stays keeps its place; any other change moves only that object.
   */
  apply(changed: ReadonlyMap<string, Ranked | undefined>): void {
    if (changed.size === 0) return;
    const rows = this.#rows.slice();
    const moving = new Set<string>();
    const inserts: Ranked[] = [];
    for (const [id, next] of changed) {
      const was = this.#byId.get(id);
      if (next && was && next.z === was.z && layerOf(next.element) === layerOf(was.element)) {
        rows[this.#rankOf(id)] = next;
        this.#byId.set(id, next);
        continue;
      }
      if (was) moving.add(id);
      if (next) {
        inserts.push(next);
        this.#byId.set(id, next);
      } else this.#byId.delete(id);
    }
    let kept = moving.size === 0 ? rows : rows.filter((row) => !moving.has(row.element.id));
    for (const row of inserts) {
      if (kept === rows) kept = rows.slice();
      let low = 0;
      let high = kept.length;
      while (low < high) {
        const mid = (low + high) >> 1;
        if (before(kept[mid] as Ranked, row) < 0) low = mid + 1;
        else high = mid;
      }
      kept.splice(low, 0, row);
    }
    this.#rows = kept;
    if (moving.size > 0 || inserts.length > 0) this.#rank = undefined;
    this.#ordered = undefined;
    this.#attached = undefined;
    this.#elementsById = undefined;
  }

  /** Every object in drawing order, the last on top: a new array after every change that was applied. */
  get ordered(): readonly Element[] {
    return (this.#ordered ??= this.#rows.map((row) => row.element));
  }

  get size(): number {
    return this.#rows.length;
  }

  /** Every object by its identifier: a new map after every change that was applied. */
  get byId(): ReadonlyMap<string, Element> {
    return (this.#elementsById ??= new Map(this.#rows.map((row) => [row.element.id, row.element])));
  }

  get(id: string): Element | undefined {
    return this.#byId.get(id)?.element;
  }

  /** The object's position in `ordered`; -1 for one not on the board. */
  rankOf(id: string): number {
    return this.#byId.has(id) ? this.#rankOf(id) : -1;
  }

  /** The connectors one of whose ends is attached to the object. */
  connectorsOf(id: string): readonly string[] {
    if (!this.#attached) {
      const attached = new Map<string, string[]>();
      for (const { element } of this.#rows) {
        if (element.kind !== 'CONNECTOR') continue;
        for (const end of [element.from, element.to]) {
          if (!end) continue;
          const list = attached.get(end);
          if (list) list.push(element.id);
          else attached.set(end, [element.id]);
        }
      }
      this.#attached = attached;
    }
    return this.#attached.get(id) ?? [];
  }

  /** The frames whose box wholly holds a box, in drawing order: the frames an object lies in (§5.5). */
  framesHolding(area: Box): readonly Element[] {
    const held: Element[] = [];
    for (const { element } of this.#rows) {
      if (element.kind !== 'FRAME') break;
      const b = box(element);
      if (area.left >= b.left && area.top >= b.top && area.right <= b.right && area.bottom <= b.bottom) held.push(element);
    }
    return held;
  }

  /**
   * The `z` an order command gives an object, among the objects of its layer (§5.6); undefined
   * where it already stands so. *Forward* puts it just above the next object above it whose box
   * overlaps it, *Backward* just under the next one below; objects with that one's `z` are passed
   * with it, as no `z` lies between equal ones.
   */
  zFor(id: string, how: Order): number | undefined {
    const row = this.#byId.get(id);
    if (!row) return undefined;
    const layer = this.#rows.filter((each) => layerOf(each.element) === layerOf(row.element));
    const at = layer.indexOf(row);
    const top = layer.at(-1) as Ranked;
    const low = layer[0] as Ranked;
    if (how === 'front') return top === row ? undefined : top.z + 1;
    if (how === 'back') return low === row ? undefined : low.z - 1;
    const own = box(row.element);
    const meets = (other: Ranked) => {
      const b = box(other.element);
      return b.left <= own.right && b.right >= own.left && b.top <= own.bottom && b.bottom >= own.top;
    };
    const step = how === 'forward' ? 1 : -1;
    for (let k = at + step; k >= 0 && k < layer.length; k += step) {
      const next = layer[k] as Ranked;
      if (!meets(next)) continue;
      // Past the next one and the objects tied with it: between equal `z` no value lies.
      let j = k + step;
      while (j >= 0 && j < layer.length && (layer[j] as Ranked).z === next.z) j += step;
      const after = layer[j];
      return after ? (next.z + after.z) / 2 : next.z + step;
    }
    return undefined;
  }

  #rankOf(id: string): number {
    if (!this.#rank) {
      const rank = new Map<string, number>();
      this.#rows.forEach((row, i) => rank.set(row.element.id, i));
      this.#rank = rank;
    }
    return this.#rank.get(id) ?? -1;
  }
}
