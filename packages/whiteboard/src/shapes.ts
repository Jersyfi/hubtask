// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The twenty outlines of a shape (the concept's §5.4, `specification.md` §2.2): each as an SVG path
 * in its box, the straight-edged ones also as their corners, which a connector's end meets
 * (`specification-client.md` §6.1). The screen, the export, the thumbnail and the outline popover's
 * pictures draw the same path.
 */

import type { Point } from './geometry.ts';
import type { Element, Shape } from './scene.ts';

/** The twenty, in the order the server lists them: the fourteen basic, then the flowchart's own. */
export const OUTLINES: readonly Shape[] = [
  'RECTANGLE', 'ROUNDED', 'ELLIPSE', 'TRIANGLE', 'DIAMOND', 'PENTAGON', 'HEXAGON', 'OCTAGON', 'STAR', 'CROSS', 'ARROW_RIGHT', 'ARROW_LEFT', 'SPEECH_BUBBLE', 'CLOUD',
  'PILL', 'PARALLELOGRAM', 'DOCUMENT', 'CYLINDER', 'TRAPEZOID', 'SUBPROCESS',
];

/** The two groups the popover shows; a rectangle and a diamond stand in both (process, decision). */
export const OUTLINE_GROUPS: Readonly<Record<'basic' | 'flowchart', readonly Shape[]>> = {
  basic: OUTLINES.slice(0, 14),
  flowchart: ['RECTANGLE', 'PILL', 'DIAMOND', 'PARALLELOGRAM', 'DOCUMENT', 'CYLINDER', 'TRAPEZOID', 'SUBPROCESS'],
};

/** What the popover names an outline by within a group: the flowchart calls a rectangle a process and a diamond a decision. */
export function outlineName(shape: Shape, group: 'basic' | 'flowchart'): string {
  if (group === 'flowchart' && shape === 'RECTANGLE') return 'process';
  if (group === 'flowchart' && shape === 'DIAMOND') return 'decision';
  return shape.toLowerCase();
}

type Box = Pick<Element, 'x' | 'y' | 'width' | 'height'>;

/** A regular polygon's or a star's corners in the unit box, stretched so that they fill it. */
function ring(count: number, inner?: number): Point[] {
  const raw: Point[] = [];
  const steps = inner === undefined ? count : count * 2;
  for (let k = 0; k < steps; k++) {
    const a = -Math.PI / 2 + (k * 2 * Math.PI) / steps;
    const r = inner !== undefined && k % 2 === 1 ? inner : 1;
    raw.push({ x: r * Math.cos(a), y: r * Math.sin(a) });
  }
  const xs = raw.map((p) => p.x);
  const ys = raw.map((p) => p.y);
  const [left, right, top, bottom] = [Math.min(...xs), Math.max(...xs), Math.min(...ys), Math.max(...ys)];
  return raw.map((p) => ({ x: (p.x - left) / (right - left), y: (p.y - top) / (bottom - top) }));
}

const UNIT: Partial<Record<Shape, readonly Point[]>> = {
  TRIANGLE: [{ x: 0.5, y: 0 }, { x: 1, y: 1 }, { x: 0, y: 1 }],
  DIAMOND: [{ x: 0.5, y: 0 }, { x: 1, y: 0.5 }, { x: 0.5, y: 1 }, { x: 0, y: 0.5 }],
  PENTAGON: ring(5),
  HEXAGON: [{ x: 0.25, y: 0 }, { x: 0.75, y: 0 }, { x: 1, y: 0.5 }, { x: 0.75, y: 1 }, { x: 0.25, y: 1 }, { x: 0, y: 0.5 }],
  OCTAGON: [{ x: 0.3, y: 0 }, { x: 0.7, y: 0 }, { x: 1, y: 0.3 }, { x: 1, y: 0.7 }, { x: 0.7, y: 1 }, { x: 0.3, y: 1 }, { x: 0, y: 0.7 }, { x: 0, y: 0.3 }],
  STAR: ring(5, 0.42),
  CROSS: [
    { x: 0.35, y: 0 }, { x: 0.65, y: 0 }, { x: 0.65, y: 0.35 }, { x: 1, y: 0.35 }, { x: 1, y: 0.65 }, { x: 0.65, y: 0.65 },
    { x: 0.65, y: 1 }, { x: 0.35, y: 1 }, { x: 0.35, y: 0.65 }, { x: 0, y: 0.65 }, { x: 0, y: 0.35 }, { x: 0.35, y: 0.35 },
  ],
  ARROW_RIGHT: [{ x: 0, y: 0.3 }, { x: 0.62, y: 0.3 }, { x: 0.62, y: 0 }, { x: 1, y: 0.5 }, { x: 0.62, y: 1 }, { x: 0.62, y: 0.7 }, { x: 0, y: 0.7 }],
  ARROW_LEFT: [{ x: 1, y: 0.3 }, { x: 0.38, y: 0.3 }, { x: 0.38, y: 0 }, { x: 0, y: 0.5 }, { x: 0.38, y: 1 }, { x: 0.38, y: 0.7 }, { x: 1, y: 0.7 }],
  TRAPEZOID: [{ x: 0, y: 0 }, { x: 1, y: 0 }, { x: 0.84, y: 1 }, { x: 0.16, y: 1 }],
};

/** The shape an object is drawn as: a shape's own outline, a rectangle for every other kind. */
export function shapeOf(e: Pick<Element, 'kind' | 'shape'>): Shape {
  return e.kind === 'SHAPE' && e.shape && (OUTLINES as readonly string[]).includes(e.shape) ? e.shape : 'RECTANGLE';
}

/** The corners of a straight-edged outline that is not its box, in drawing order, unturned; undefined for the rest. */
export function polygonOf(e: Pick<Element, 'kind' | 'shape' | 'x' | 'y' | 'width' | 'height'>): Point[] | undefined {
  const unit = unitOf(shapeOf(e), e);
  return unit?.map((p) => ({ x: e.x + p.x * e.width, y: e.y + p.y * e.height }));
}

/** A straight-edged outline's corners in the unit box; a parallelogram's slant is a share of the shorter side, as boards have drawn it. */
function unitOf(shape: Shape, b: Box): readonly Point[] | undefined {
  if (shape !== 'PARALLELOGRAM') return UNIT[shape];
  const slant = b.width > 0 ? Math.min(b.width / 4, b.height / 2) / b.width : 0;
  return [{ x: slant, y: 0 }, { x: 1, y: 0 }, { x: 1 - slant, y: 1 }, { x: 0, y: 1 }];
}

const n = (value: number) => Math.round(value * 10) / 10;

/** An outline as an SVG path in a box: the board's, the export's and a picture's in the popover. */
export function shapePath(shape: Shape, b: Box): string {
  const { x, y, width: w, height: h } = b;
  const unit = unitOf(shape, b);
  if (unit) return `M ${unit.map((p) => `${n(x + p.x * w)} ${n(y + p.y * h)}`).join(' L ')} Z`;
  switch (shape) {
    case 'ELLIPSE': {
      const rx = w / 2;
      const ry = h / 2;
      return `M ${n(x)} ${n(y + ry)} A ${n(rx)} ${n(ry)} 0 1 0 ${n(x + w)} ${n(y + ry)} A ${n(rx)} ${n(ry)} 0 1 0 ${n(x)} ${n(y + ry)} Z`;
    }
    case 'ROUNDED':
      return rounded(b, Math.min(w, h) / 4);
    case 'PILL':
      return rounded(b, Math.min(w, h) / 2);
    case 'SPEECH_BUBBLE': {
      const body = y + h * 0.75;
      const r = Math.min(w, h * 0.75) / 6;
      return `M ${n(x + r)} ${n(y)} H ${n(x + w - r)} Q ${n(x + w)} ${n(y)} ${n(x + w)} ${n(y + r)} V ${n(body - r)} Q ${n(x + w)} ${n(body)} ${n(x + w - r)} ${n(body)} ` +
        `H ${n(x + w * 0.4)} L ${n(x + w * 0.18)} ${n(y + h)} L ${n(x + w * 0.24)} ${n(body)} H ${n(x + r)} Q ${n(x)} ${n(body)} ${n(x)} ${n(body - r)} V ${n(y + r)} Q ${n(x)} ${n(y)} ${n(x + r)} ${n(y)} Z`;
    }
    case 'CLOUD': {
      const p = (u: number, v: number) => `${n(x + u * w)} ${n(y + v * h)}`;
      return `M ${p(0.25, 1)} C ${p(0.04, 1)} ${p(0, 0.66)} ${p(0.16, 0.55)} C ${p(0.07, 0.25)} ${p(0.36, 0.08)} ${p(0.48, 0.26)} ` +
        `C ${p(0.56, 0)} ${p(0.88, 0.05)} ${p(0.85, 0.38)} C ${p(1, 0.42)} ${p(1, 0.98)} ${p(0.78, 1)} Z`;
    }
    case 'DOCUMENT': {
      const wave = h / 10;
      return `M ${n(x)} ${n(y)} H ${n(x + w)} V ${n(y + h - wave)} Q ${n(x + w * 0.75)} ${n(y + h - 3 * wave)} ${n(x + w / 2)} ${n(y + h - wave)} ` +
        `Q ${n(x + w * 0.25)} ${n(y + h + wave)} ${n(x)} ${n(y + h - wave)} Z`;
    }
    case 'CYLINDER': {
      const ry = Math.min(h / 8, w / 4);
      const rx = w / 2;
      return `M ${n(x)} ${n(y + ry)} A ${n(rx)} ${n(ry)} 0 0 1 ${n(x + w)} ${n(y + ry)} V ${n(y + h - ry)} A ${n(rx)} ${n(ry)} 0 0 1 ${n(x)} ${n(y + h - ry)} Z ` +
        `M ${n(x)} ${n(y + ry)} A ${n(rx)} ${n(ry)} 0 0 0 ${n(x + w)} ${n(y + ry)}`;
    }
    case 'SUBPROCESS': {
      const inset = Math.min(w / 10, 12);
      return `M ${n(x)} ${n(y)} H ${n(x + w)} V ${n(y + h)} H ${n(x)} Z M ${n(x + inset)} ${n(y)} V ${n(y + h)} M ${n(x + w - inset)} ${n(y)} V ${n(y + h)}`;
    }
    default:
      return `M ${n(x)} ${n(y)} H ${n(x + w)} V ${n(y + h)} H ${n(x)} Z`;
  }
}

function rounded(b: Box, r: number): string {
  const { x, y, width: w, height: h } = b;
  return `M ${n(x + r)} ${n(y)} H ${n(x + w - r)} Q ${n(x + w)} ${n(y)} ${n(x + w)} ${n(y + r)} V ${n(y + h - r)} ` +
    `Q ${n(x + w)} ${n(y + h)} ${n(x + w - r)} ${n(y + h)} H ${n(x + r)} Q ${n(x)} ${n(y + h)} ${n(x)} ${n(y + h - r)} ` +
    `V ${n(y + r)} Q ${n(x)} ${n(y)} ${n(x + r)} ${n(y)} Z`;
}

/** The outlines drawn with curves whose edge leaves the box somewhere, followed by a connector's end as a polygon. */
const CURVED: ReadonlySet<Shape> = new Set(['ROUNDED', 'PILL', 'SPEECH_BUBBLE', 'CLOUD', 'DOCUMENT', 'CYLINDER']);

/** The steps a curve of an outline is followed in. */
const CURVE_STEPS = 12;

/**
 * An outline's edge as a polygon, unturned: a straight-edged one's corners, a curved one's path
 * followed in short steps - the same path `shapePath` draws, its first figure, so a connector's
 * end meets the line a person sees (`specification-client.md` §6.1). Undefined for the box and the
 * ellipse, which are met exactly.
 */
export function edgeOf(e: Pick<Element, 'kind' | 'shape' | 'x' | 'y' | 'width' | 'height'>): Point[] | undefined {
  const shape = shapeOf(e);
  if (!CURVED.has(shape)) return polygonOf(e);
  return flatten(shapePath(shape, e));
}

/** The first figure of a path of M, L, H, V, Q, C, A and Z, as points along it. */
function flatten(d: string): Point[] {
  const tokens = d.match(/[MLHVQCAZ]|-?[\d.]+(?:e-?\d+)?/giu) ?? [];
  const out: Point[] = [];
  let at: Point = { x: 0, y: 0 };
  let i = 0;
  const num = () => Number(tokens[i++]);
  const curve = (point: (t: number) => Point) => {
    for (let k = 1; k <= CURVE_STEPS; k++) out.push(point(k / CURVE_STEPS));
  };
  while (i < tokens.length) {
    const command = tokens[i++];
    if (command === 'Z' || (command === 'M' && out.length > 0)) break;
    if (command === 'M' || command === 'L') at = { x: num(), y: num() };
    else if (command === 'H') at = { x: num(), y: at.y };
    else if (command === 'V') at = { x: at.x, y: num() };
    else if (command === 'Q') {
      const from = at;
      const c = { x: num(), y: num() };
      const to = { x: num(), y: num() };
      curve((t) => ({ x: (1 - t) ** 2 * from.x + 2 * (1 - t) * t * c.x + t * t * to.x, y: (1 - t) ** 2 * from.y + 2 * (1 - t) * t * c.y + t * t * to.y }));
      at = to;
      continue;
    } else if (command === 'C') {
      const from = at;
      const c1 = { x: num(), y: num() };
      const c2 = { x: num(), y: num() };
      const to = { x: num(), y: num() };
      curve((t) => {
        const u = 1 - t;
        return { x: u ** 3 * from.x + 3 * u * u * t * c1.x + 3 * u * t * t * c2.x + t ** 3 * to.x, y: u ** 3 * from.y + 3 * u * u * t * c1.y + 3 * u * t * t * c2.y + t ** 3 * to.y };
      });
      at = to;
      continue;
    } else if (command === 'A') {
      const [rx, ry] = [num(), num()];
      i += 1;
      const [large, sweep] = [num(), num()];
      const to = { x: num(), y: num() };
      curve(arc(at, to, rx, ry, large === 1, sweep === 1));
      at = to;
      continue;
    }
    out.push(at);
  }
  return out;
}

/** An unturned elliptical arc as a function of its share, by the endpoint form of SVG's arc (rx, ry large enough). */
function arc(from: Point, to: Point, rx: number, ry: number, large: boolean, sweep: boolean): (t: number) => Point {
  const mx = (from.x - to.x) / 2;
  const my = (from.y - to.y) / 2;
  const scale = Math.max(1, Math.sqrt((mx * mx) / (rx * rx) + (my * my) / (ry * ry)));
  const [ax, ay] = [rx * scale, ry * scale];
  const root = Math.sqrt(Math.max(0, (ax * ax * ay * ay - ax * ax * my * my - ay * ay * mx * mx) / (ax * ax * my * my + ay * ay * mx * mx))) * (large === sweep ? -1 : 1);
  const cx = (from.x + to.x) / 2 + (root * ax * my) / ay;
  const cy = (from.y + to.y) / 2 - (root * ay * mx) / ax;
  const start = Math.atan2((from.y - cy) / ay, (from.x - cx) / ax);
  let span = Math.atan2((to.y - cy) / ay, (to.x - cx) / ax) - start;
  if (sweep && span < 0) span += 2 * Math.PI;
  if (!sweep && span > 0) span -= 2 * Math.PI;
  return (t) => ({ x: cx + ax * Math.cos(start + span * t), y: cy + ay * Math.sin(start + span * t) });
}

/** A box inside a box: the share of the width and the height each edge stands at, and a margin in units. */
interface Inner { left: number; top: number; right: number; bottom: number; margin?: number }

/** The gap kept between words and an outline's line, in board units. */
const WORDS_GAP = 4;

/**
 * The largest sensible rectangle inside each straight-edged or curved outline, as shares of its
 * box (`specification-client.md` §2.1): the words are laid out in it, so no glyph stands outside
 * the line drawn. The box, the rounded box, the ellipse, the speech bubble, the document, the
 * cylinder, the pill and the subprocess, whose inner box depends on more than a share, are given
 * in `innerBox` itself.
 */
const INNER: Partial<Record<Shape, Inner>> = {
  TRIANGLE: { left: 0.25, top: 0.5, right: 0.75, bottom: 1 },
  DIAMOND: { left: 0.25, top: 0.25, right: 0.75, bottom: 0.75 },
  PENTAGON: { left: 0.19, top: 0.25, right: 0.81, bottom: 1 },
  HEXAGON: { left: 0.2, top: 0.1, right: 0.8, bottom: 0.9 },
  OCTAGON: { left: 0.15, top: 0.15, right: 0.85, bottom: 0.85 },
  STAR: { left: 0.31, top: 0.375, right: 0.69, bottom: 0.62, margin: 1 },
  CROSS: { left: 0.04, top: 0.35, right: 0.96, bottom: 0.65 },
  ARROW_RIGHT: { left: 0, top: 0.3, right: 0.84, bottom: 0.7 },
  ARROW_LEFT: { left: 0.16, top: 0.3, right: 1, bottom: 0.7 },
  TRAPEZOID: { left: 0.16, top: 0, right: 0.84, bottom: 1 },
  CLOUD: { left: 0.2, top: 0.38, right: 0.84, bottom: 0.9 },
};

/** The box an outline's words are laid out in, unturned, in board units. */
export function innerBox(shape: Shape, b: Box): { left: number; top: number; width: number; height: number } {
  const { x, y, width: w, height: h } = b;
  const inset = (left: number, top: number, right: number, bottom: number) => ({ left: x + left, top: y + top, width: w - left - right, height: h - top - bottom });
  const share = INNER[shape];
  if (share) {
    const m = share.margin ?? WORDS_GAP;
    return { left: x + share.left * w + m, top: y + share.top * h + m, width: (share.right - share.left) * w - 2 * m, height: (share.bottom - share.top) * h - 2 * m };
  }
  switch (shape) {
    case 'ELLIPSE':
      return { left: x + (w - w / Math.SQRT2) / 2 + WORDS_GAP, top: y + (h - h / Math.SQRT2) / 2, width: w / Math.SQRT2 - 2 * WORDS_GAP, height: h / Math.SQRT2 };
    case 'PARALLELOGRAM': {
      const slant = Math.min(w / 4, h / 2);
      return inset(slant + WORDS_GAP, 6, slant + WORDS_GAP, 6);
    }
    case 'PILL': {
      const r = Math.min(w, h) / 2;
      return inset(r * (1 - Math.SQRT1_2) + WORDS_GAP, r * (1 - Math.SQRT1_2) + WORDS_GAP / 2, r * (1 - Math.SQRT1_2) + WORDS_GAP, r * (1 - Math.SQRT1_2) + WORDS_GAP / 2);
    }
    case 'SPEECH_BUBBLE':
      return inset(12, 6, 12, h * 0.25 + 6);
    case 'DOCUMENT':
      return inset(12, 6, 12, h * 0.2 + 2);
    case 'CYLINDER': {
      const ry = Math.min(h / 8, w / 4);
      return inset(8, 2 * ry + WORDS_GAP, 8, ry + WORDS_GAP);
    }
    case 'SUBPROCESS': {
      const bar = Math.min(w / 10, 12);
      return inset(bar + 8, 6, bar + 8, 6);
    }
    default:
      return inset(12, 6, 12, 6);
  }
}

/** The outline of a sticky note, a shape, a frame or a card, as an SVG path. */
export function outlinePath(e: Element): string {
  return shapePath(shapeOf(e), e);
}
