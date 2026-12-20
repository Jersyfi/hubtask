// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A board's live document and what the screen asks of it, without a screen: the objects in
 * drawing order, kept from the objects each change touched (`SceneIndex`), and which of them lie
 * at a point or in view (`GridIndex`), so a press and the culling test the objects near them and
 * not every object (`specification-client.md` §2.3, §5.9). The board store holds one; a test
 * drives one against a `Doc` without a socket.
 */

import {
  Board, CONNECTOR_REACH, Doc, Facilitation, GridIndex, PEN_WIDTH, SceneIndex, box, connectorPoints, culled, hit, visibleBox,
  type Box, type Element, type Order, type Point, type Ranked, type Viewport,
} from '@hubtask/whiteboard';

/** How far from its box a press may still hit an object: a stroke's reach or a connector's. */
const REACH = Math.max(CONNECTOR_REACH, 6 + Math.max(...Object.values(PEN_WIDTH)) / 2);

export class LiveScene {
  readonly doc = new Doc();
  readonly model = new Board(this.doc);
  /** This device's own changes only: another participant's are never undone here. */
  readonly history = this.model.history();
  readonly session = new Facilitation(this.doc);
  readonly #saved: readonly Element[];
  /** Each saved object's place in the saved scene: a shown object's lookup is not a pass over every object. */
  readonly #savedAt = new Map<string, number>();
  readonly #showsSaved: boolean;
  #index: SceneIndex;
  #grid = new GridIndex();
  /**
   * Objects whose words need more height than they store (a script's save, a long list in a small
   * note): drawn, hit and chosen at the height their words need, written only by an edit (§4.4).
   */
  readonly #fits = new Map<string, number>();
  /**
   * What the index holds: the saved scene; the saved scene with the live document's own entries on
   * top (a writer's board before the live document arrived, `before` keeping each entry); or the live document.
   */
  #holds: 'saved' | 'before' | 'live' = 'saved';
  #before = new Map<string, Ranked>();
  /** Whether the live document has arrived: a writer's board draws it alone from then on. */
  #hasArrived = false;
  /** Whether the server's hand-out has begun: until it has arrived, a writer's board stays as drawn. */
  #isHandingOut = false;

  /**
   * `showsSaved`: a reader whose board has no live document yet sees the scene as last saved.
   */
  constructor(saved: readonly Element[], showsSaved: boolean) {
    this.#saved = saved;
    saved.forEach((e, z) => this.#savedAt.set(e.id, z));
    this.#showsSaved = showsSaved;
    this.#index = new SceneIndex(saved.map((element, z) => ({ element, z })));
    this.#rebuildGrid();
  }

  /** An entry at the height its words need, where that is more than it stores. */
  #fitted(entry: Ranked | undefined): Ranked | undefined {
    const height = entry ? this.#fits.get(entry.element.id) : undefined;
    return entry && height !== undefined && height > entry.element.height ? { ...entry, element: { ...entry.element, height } } : entry;
  }

  /**
   * The heights the words of shown objects need (`undefined` where what they store suffices): the
   * objects whose answer changed are drawn, hit and chosen anew. Answers whether any changed.
   */
  fit(needs: ReadonlyMap<string, number | undefined>): boolean {
    const changed = new Map<string, Ranked | undefined>();
    for (const [id, height] of needs) {
      if (this.#fits.get(id) === height) continue;
      if (height === undefined) this.#fits.delete(id);
      else this.#fits.set(id, height);
      const entry = this.#entry(id);
      if (entry) changed.set(id, this.#fitted(entry));
    }
    if (changed.size === 0) return false;
    this.#index.apply(changed);
    for (const id of changed.keys()) this.#place(id);
    return true;
  }

  /** An object as stored, before any height its words need. */
  stored(id: string): Element | undefined {
    return this.#entry(id)?.element;
  }

  #entry(id: string): Ranked | undefined {
    if (this.#holds === 'saved') return this.#savedEntry(id);
    return this.#holds === 'before' ? this.#before.get(id) : this.model.entry(id);
  }

  #savedEntry(id: string): Ranked | undefined {
    const z = this.#savedAt.get(id);
    const element = z === undefined ? undefined : this.#saved[z];
    return element && z !== undefined ? { element, z } : undefined;
  }

  /** Whether what is drawn is the saved scene: the live document has not filled it yet. */
  get holdsSaved(): boolean {
    return this.#holds === 'saved';
  }

  /**
   * The server's hand-out has begun: what it applies before the document has arrived - a snapshot
   * and each logged change, one message each - is read once, whole, at the arrival, not once per
   * message; the saved scene and this device's kept entries stay drawn meanwhile.
   */
  handingOut(): void {
    this.#isHandingOut = true;
  }

  /** Whether what is drawn is the live document alone: neither the saved scene nor kept entries on it. */
  get holdsLive(): boolean {
    return this.#holds === 'live';
  }

  /** The live document has arrived: the next refresh reads it whole, and a writer's board draws it alone. */
  arrived(): void {
    this.#hasArrived = true;
  }

  /** The objects in drawing order, the last on top: a new array after every change taken in. */
  get elements(): readonly Element[] {
    return this.#index.ordered;
  }

  get byId(): ReadonlyMap<string, Element> {
    return this.#index.byId;
  }

  /**
   * Takes a change of the live document in: the objects it touched are read again. Before the live
   * document holds anything, a reader keeps the saved scene. Before it has arrived, a writer's board
   * is the saved scene with the document's own entries on top - unsent changes kept from an earlier
   * visit - so none of them hides the scene (§3); what the server hands out is not drawn until it
   * has arrived. Otherwise the first change reads the document whole. Answers whether anything drawn
   * may have changed.
   */
  refresh(ids?: ReadonlySet<string>): boolean {
    if (this.#showsSaved && this.model.size === 0) {
      if (this.#holds !== 'saved') this.#hold('saved', this.#saved.map((element, z) => this.#fitted({ element, z }) as Ranked));
      return true;
    }
    if (!this.#showsSaved && !this.#hasArrived) {
      if (this.#isHandingOut) return false;
      if (this.model.size > 0 || this.#holds !== 'saved') this.#hold('before', this.#beforeLive());
      return true;
    }
    if (this.#holds !== 'live' || !ids) {
      this.#hold('live', this.model.entries().map((entry) => this.#fitted(entry) as Ranked));
      return true;
    }
    const changed = new Map<string, Ranked | undefined>();
    for (const id of ids) changed.set(id, this.#fitted(this.model.entry(id)));
    this.#index.apply(changed);
    const placed = new Set(ids);
    for (const id of ids) for (const line of this.#index.connectorsOf(id)) placed.add(line);
    for (const id of placed) this.#place(id);
    return true;
  }

  /**
   * The object a press at a board point hits, a connector within `reach` board units: the same
   * answer `hit` gives over every object.
   */
  hitAt(point: Point, reach = CONNECTOR_REACH): Element | undefined {
    return hit(this.#ranked(this.#grid.at(point, Math.max(REACH, reach))), point, this.byId, reach);
  }

  /** The objects a viewport shows with a margin around it: the same answer `culled` gives over every object. */
  shown(view: Viewport, margin = 0): Element[] {
    const seen = visibleBox(view);
    const area = { left: seen.left - margin, top: seen.top - margin, right: seen.right + margin, bottom: seen.bottom + margin };
    return culled(this.#ranked(this.#grid.within(area)), view, margin, this.byId);
  }

  /** The `z` an order command gives an object within its layer (§5.6). */
  zFor(id: string, how: Order): number | undefined {
    return this.#index.zFor(id, how);
  }

  /**
   * What moves with objects (§5.5): each of them, and what a frame among them holds - every
   * object whose box lies wholly in it, nested frames and theirs included, and a connector with
   * a free end there whose other end is held or free there too.
   */
  carried(ids: readonly string[]): string[] {
    const out = new Set(ids);
    for (const id of ids) {
      const frame = this.#index.get(id);
      // A locked frame carries nothing: what it holds stays with it (§5.4).
      if (frame?.kind !== 'FRAME' || frame.locked) continue;
      const area = box(frame);
      const lines: Element[] = [];
      for (const each of this.#grid.within(area)) {
        const e = this.#index.get(each);
        if (!e || out.has(each)) continue;
        if (e.kind === 'CONNECTOR') lines.push(e);
        else if (this.#index.framesHolding(box(e)).includes(frame)) out.add(each);
      }
      const inArea = (x: number, y: number) => x >= area.left && x <= area.right && y >= area.top && y <= area.bottom;
      for (const line of lines) {
        const start = line.from ? out.has(line.from) : inArea(line.x, line.y);
        const end = line.to ? out.has(line.to) : inArea(line.x + line.width, line.y + line.height);
        // A line attached at both ends follows its objects without being moved itself.
        if (start && end && (!line.from || !line.to)) out.add(line.id);
      }
    }
    return [...out];
  }

  #ranked(ids: readonly string[]): Element[] {
    return ids
      .map((id) => ({ id, rank: this.#index.rankOf(id) }))
      .filter((each) => each.rank >= 0)
      .sort((a, b) => a.rank - b.rank)
      .map((each) => this.#index.get(each.id) as Element);
  }

  #hold(what: 'saved' | 'before' | 'live', entries: Ranked[]): void {
    this.#holds = what;
    this.#index = new SceneIndex(entries);
    this.#rebuildGrid();
  }

  /** The saved scene, each object the document holds as the document has it, and the document's others on top. */
  #beforeLive(): Ranked[] {
    const own = new Map(this.model.entries().map((entry) => [entry.element.id, entry.element]));
    this.#before = new Map();
    const take = (element: Element, z: number) => this.#before.set(element.id, { element, z });
    this.#saved.forEach((e, z) => take(own.get(e.id) ?? e, z));
    let z = this.#saved.length;
    for (const element of own.values()) if (!this.#savedAt.has(element.id)) take(element, z++);
    return [...this.#before.values()].map((entry) => this.#fitted(entry) as Ranked);
  }

  #rebuildGrid(): void {
    this.#grid = new GridIndex();
    for (const e of this.#index.ordered) this.#place(e.id);
  }

  /** Puts an object in the grid at the box it may be found in: a connector's at its line's. */
  #place(id: string): void {
    const e = this.#index.get(id);
    if (!e) this.#grid.delete(id);
    else this.#grid.put(id, e.kind === 'CONNECTOR' ? lineBox(connectorPoints(e, this.byId)) : box(e));
  }

  destroy(): void {
    this.history.destroy();
    this.doc.destroy();
  }
}

function lineBox(points: readonly Point[]): Box {
  let left = Number.POSITIVE_INFINITY;
  let top = Number.POSITIVE_INFINITY;
  let right = Number.NEGATIVE_INFINITY;
  let bottom = Number.NEGATIVE_INFINITY;
  for (const p of points) {
    left = Math.min(left, p.x);
    top = Math.min(top, p.y);
    right = Math.max(right, p.x);
    bottom = Math.max(bottom, p.y);
  }
  return { left, top, right, bottom };
}
