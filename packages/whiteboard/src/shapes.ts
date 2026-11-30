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

/** The outline of a sticky note, a shape, a frame or a card, as an SVG path. */
export function outlinePath(e: Element): string {
  return shapePath(shapeOf(e), e);
}
