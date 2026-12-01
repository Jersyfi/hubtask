// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Where things are on a board: an object's box, the ends of a connector on the outlines it is
 * attached to, the path it runs, which objects a viewport shows (so a board of thousands draws
 * only what is in view), which object a point hits, and the viewport's pan and zoom.
 */

import { toSegment, touches } from './draw.ts';
import { toLocal, toWorld, turnOf, worldBox } from './rotation.ts';
import { endsOf, pointAlong, routeOf } from './route.ts';
import { edgeOf } from './shapes.ts';
import type { Element } from './scene.ts';

export interface Point { x: number; y: number }
export interface Box { left: number; top: number; right: number; bottom: number }

/** What the screen shows: the board point at its top-left corner and the scale. */
export interface Viewport { x: number; y: number; zoom: number; width: number; height: number }

export const MIN_ZOOM = 0.1;
export const MAX_ZOOM = 4;

/** An object's box on the board: a turned object's world box, round its turned corners (§5.1). */
export function box(e: Element): Box {
  if (turnOf(e) !== 0) return worldBox(e);
  return localBox(e);
}

/** An object's box unturned, in its own frame. */
export function localBox(e: Element): Box {
  return {
    left: Math.min(e.x, e.x + e.width), top: Math.min(e.y, e.y + e.height),
    right: Math.max(e.x, e.x + e.width), bottom: Math.max(e.y, e.y + e.height),
  };
}

export function center(e: Element): Point {
  return { x: e.x + e.width / 2, y: e.y + e.height / 2 };
}

/** The edge of an outline that is not its box or an ellipse, as a polygon (`edgeOf`); undefined for the rest. */
export function corners(e: Element): Point[] | undefined {
  return edgeOf(e);
}

/**
 * Where the line from an object's centre toward a point leaves its outline: the ellipse's, or the
 * edge of a shape drawn with straight or curved lines, the box's of everything else.
 */
export function outline(e: Element, toward: Point): Point {
  // A turned object is crossed in its own frame, and the crossing turned back onto the board.
  if (turnOf(e) !== 0) return toWorld(e, outline({ ...e, rotation: 0 }, toLocal(e, toward)));
  const c = center(e);
  const dx = toward.x - c.x;
  const dy = toward.y - c.y;
  if (dx === 0 && dy === 0) return c;
  const halfW = Math.abs(e.width) / 2;
  const halfH = Math.abs(e.height) / 2;
  let scale = Math.min(dx === 0 ? Infinity : halfW / Math.abs(dx), dy === 0 ? Infinity : halfH / Math.abs(dy));
  if (e.kind === 'SHAPE' && e.shape === 'ELLIPSE' && halfW > 0 && halfH > 0) {
    scale = 1 / Math.sqrt((dx / halfW) ** 2 + (dy / halfH) ** 2);
  } else {
    const points = corners(e);
    if (points) {
      // The nearest crossing of the ray c + t·d with an edge; the centre lies inside each polygon.
      let nearest = Infinity;
      for (let i = 0; i < points.length; i++) {
        const p = points[i] as Point;
        const q = points[(i + 1) % points.length] as Point;
        const ex = q.x - p.x;
        const ey = q.y - p.y;
        const denominator = dx * ey - dy * ex;
        if (denominator === 0) continue;
        const t = ((p.x - c.x) * ey - (p.y - c.y) * ex) / denominator;
        const u = ((p.x - c.x) * dy - (p.y - c.y) * dx) / denominator;
        if (t > 0 && u >= 0 && u <= 1) nearest = Math.min(nearest, t);
      }
      if (Number.isFinite(nearest)) scale = nearest;
    }
  }
  const n = (value: number) => Math.round(value * 1000) / 1000;
  return { x: n(c.x + dx * scale), y: n(c.y + dy * scale) };
}

/**
 * A connector's two ends: on the outline or the side of the object each is attached to, or the
 * free point (x, y) and (x + width, y + height) where it is attached to nothing - or to an object
 * no longer on the board.
 */
export function ends(connector: Element, byId: ReadonlyMap<string, Element>): [Point, Point] {
  const [a, b] = endsOf(connector, byId);
  return [a.at, b.at];
}

/** The SVG path a connector runs along. */
export function connectorPath(connector: Element, byId: ReadonlyMap<string, Element>): string {
  return routeOf(connector, byId).d;
}

/** Where a connector's label stands: half way along its path. */
export function labelPoint(connector: Element, byId: ReadonlyMap<string, Element>): Point {
  return pointAlong(routeOf(connector, byId), 0.5);
}

/** The box round some points. */
export function pointsBox(points: readonly Point[]): Box {
  const xs = points.map((p) => p.x);
  const ys = points.map((p) => p.y);
  return { left: Math.min(...xs), top: Math.min(...ys), right: Math.max(...xs), bottom: Math.max(...ys) };
}

function overlaps(a: Box, b: Box): boolean {
  return a.left <= b.right && a.right >= b.left && a.top <= b.bottom && a.bottom >= b.top;
}

/** The part of the board a viewport shows, in board units. */
export function visibleBox(view: Viewport): Box {
  return { left: view.x, top: view.y, right: view.x + view.width / view.zoom, bottom: view.y + view.height / view.zoom };
}

/**
 * The objects a viewport shows, in drawing order: those whose box meets it, and the connectors
 * with an end among them or running across it. Everything else is not drawn at all.
 */
export function culled(
  elements: readonly Element[], view: Viewport, margin = 0, byId: ReadonlyMap<string, Element> = new Map(elements.map((e) => [e.id, e])),
): Element[] {
  const seen = visibleBox(view);
  const area = { left: seen.left - margin, top: seen.top - margin, right: seen.right + margin, bottom: seen.bottom + margin };
  return elements.filter((e) => {
    if (e.kind !== 'CONNECTOR') return overlaps(box(e), area);
    return overlaps(pointsBox(connectorPoints(e, byId)), area);
  });
}

/** The points a connector's line runs through: its route's corners, a curve sampled. */
export function connectorPoints(connector: Element, byId: ReadonlyMap<string, Element>): Point[] {
  return routeOf(connector, byId).points;
}

/** How near a press must come to a connector's line to take it, in screen pixels: a fine pointer's and a finger's (§6.5). */
export const CONNECTOR_REACH = 8;
export const CONNECTOR_REACH_COARSE = 22;

/**
 * The top-most object under a point; else a connector whose line the point lies within `reach`
 * board units of, so an object keeps its edge where a connector leaves it; a frame only where
 * nothing else is. The caller gives the reach as `CONNECTOR_REACH` screen pixels at its zoom.
 */
export function hit(
  elements: readonly Element[], point: Point, byId: ReadonlyMap<string, Element> = new Map(elements.map((each) => [each.id, each])), reach = CONNECTOR_REACH,
): Element | undefined {
  const object = objectAt(elements, point);
  if (object && object.kind !== 'FRAME') return object;
  for (let i = elements.length - 1; i >= 0; i--) {
    const e = elements[i];
    if (e?.kind !== 'CONNECTOR') continue;
    const line = connectorPoints(e, byId);
    for (let k = 1; k < line.length; k++) {
      if (toSegment(point, line[k - 1] as Point, line[k] as Point) <= reach) return e;
    }
  }
  return object;
}

function objectAt(elements: readonly Element[], point: Point): Element | undefined {
  let frame: Element | undefined;
  for (let i = elements.length - 1; i >= 0; i--) {
    const e = elements[i];
    if (!e || e.kind === 'CONNECTOR') continue;
    if (e.kind === 'STROKE') {
      if (touches(e, point, 6)) return e;
      continue;
    }
    // A turned object is hit in its own frame: its turned corners are not its.
    const p = toLocal(e, point);
    const b = localBox(e);
    if (p.x < b.left || p.x > b.right || p.y < b.top || p.y > b.bottom) continue;
    if (e.kind !== 'FRAME') return e;
    frame ??= e;
  }
  return frame;
}

/** The objects wholly inside a box - a frame's, or a selection's rectangle. */
export function inside(elements: readonly Element[], area: Box): Element[] {
  return elements.filter((e) => {
    if (e.kind === 'CONNECTOR') return false;
    const b = box(e);
    return b.left >= area.left && b.top >= area.top && b.right <= area.right && b.bottom <= area.bottom;
  });
}

/**
 * The objects a frame holds - itself and what lies wholly in it - and the connectors whose ends
 * it holds: attached to one of those, or free at a point inside it. The server's Within agrees.
 */
export function withinFrame(elements: readonly Element[], frame: Element): Element[] {
  const area = box(frame);
  const ids = new Set([frame.id, ...inside(elements, area).map((e) => e.id)]);
  const holds = (x: number, y: number) => x >= area.left && y >= area.top && x <= area.right && y <= area.bottom;
  const end = (attached: string | null | undefined, x: number, y: number) => (attached ? ids.has(attached) : holds(x, y));
  return elements.filter((e) =>
    e.kind === 'CONNECTOR' ? end(e.from, e.x, e.y) && end(e.to, e.x + e.width, e.y + e.height) : ids.has(e.id),
  );
}

/**
 * The box around objects, a connector by the route it is drawn along; undefined for none. `byId`
 * holds the board's objects, where a connector's end objects are not among those asked about.
 */
export function bounds(elements: readonly Element[], byId: ReadonlyMap<string, Element> = new Map(elements.map((e) => [e.id, e]))): Box | undefined {
  let out: Box | undefined;
  for (const e of elements) {
    let b = box(e);
    if (e.kind === 'CONNECTOR') {
      b = pointsBox(connectorPoints(e, byId));
    }
    out = out
      ? { left: Math.min(out.left, b.left), top: Math.min(out.top, b.top), right: Math.max(out.right, b.right), bottom: Math.max(out.bottom, b.bottom) }
      : b;
  }
  return out;
}

export function toBoard(view: Viewport, screen: Point): Point {
  return { x: view.x + screen.x / view.zoom, y: view.y + screen.y / view.zoom };
}

/** The viewport zoomed by a factor around a screen point, which stays where it is. */
export function zoomAt(view: Viewport, screen: Point, factor: number): Viewport {
  const zoom = Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, view.zoom * factor));
  const at = toBoard(view, screen);
  return { ...view, zoom, x: at.x - screen.x / zoom, y: at.y - screen.y / zoom };
}

/** The margin `fit` leaves around what it shows, in screen units. */
export const FIT_MARGIN = 48;

/** The viewport that shows a box whole, centred, with a margin of screen units. */
export function fit(view: Viewport, area: Box, margin = FIT_MARGIN): Viewport {
  const w = Math.max(1, area.right - area.left);
  const h = Math.max(1, area.bottom - area.top);
  const zoom = Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, Math.min((view.width - 2 * margin) / w, (view.height - 2 * margin) / h)));
  return {
    ...view, zoom,
    x: area.left - (view.width / zoom - w) / 2,
    y: area.top - (view.height / zoom - h) / 2,
  };
}

/** A value snapped to the grid. */
export function snap(value: number, grid: number): number {
  return grid > 0 ? Math.round(value / grid) * grid : value;
}
