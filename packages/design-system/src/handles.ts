// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Where a selection box's resize grips stand (`HandleSet`), and which one a press reaches. Pure, so
 * the order a press is decided in is tested without a layout engine; the set reads a grip's target
 * from the space scale and hands it in.
 */

/** A grip by its compass point. */
export type GripId = 'nw' | 'n' | 'ne' | 'e' | 'se' | 's' | 'sw' | 'w';

/** A grip's middle, in the box's units (the screen's pixels). */
export interface Grip { readonly id: GripId; readonly x: number; readonly y: number }

/** A box on the screen. */
export interface GripBox { readonly x: number; readonly y: number; readonly width: number; readonly height: number }

/**
 * The grips of a box. `target` is the side of a grip's square target. A box whose side is shorter
 * than three targets has no middle left that a press could move it by: it keeps its four corner
 * grips only, each half a target beyond its corner on both axes, so a press anywhere inside the box
 * moves it.
 */
export function gripsOf(box: GripBox, target: number, kinds: { corners: boolean; sides: boolean }): { grips: Grip[]; isSmall: boolean } {
  const { x, y, width: w, height: h } = box;
  const isSmall = w < 3 * target || h < 3 * target;
  if (isSmall) {
    const o = target / 2;
    return {
      isSmall,
      grips: kinds.corners || kinds.sides
        ? [{ id: 'nw', x: x - o, y: y - o }, { id: 'ne', x: x + w + o, y: y - o }, { id: 'se', x: x + w + o, y: y + h + o }, { id: 'sw', x: x - o, y: y + h + o }]
        : [],
    };
  }
  return {
    isSmall,
    grips: [
      ...(kinds.corners ? [{ id: 'nw', x, y }, { id: 'ne', x: x + w, y }, { id: 'se', x: x + w, y: y + h }, { id: 'sw', x, y: y + h }] as Grip[] : []),
      ...(kinds.sides ? [{ id: 'n', x: x + w / 2, y }, { id: 'e', x: x + w, y: y + h / 2 }, { id: 's', x: x + w / 2, y: y + h }, { id: 'w', x, y: y + h / 2 }] as Grip[] : []),
    ],
  };
}

/** The grip whose target a press lands in, the one drawn last first; none where the box itself is pressed. */
export function gripAt(grips: readonly Grip[], target: number, at: { x: number; y: number }): GripId | undefined {
  for (let i = grips.length - 1; i >= 0; i--) {
    const grip = grips[i] as Grip;
    if (Math.abs(at.x - grip.x) <= target / 2 && Math.abs(at.y - grip.y) <= target / 2) return grip.id;
  }
  return undefined;
}
