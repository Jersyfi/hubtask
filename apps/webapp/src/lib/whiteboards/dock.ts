// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The board's dock (W-2, W-3): its groups, every tool's shortcut, and what a tool does after one
 * use. Pure, so the decisions are tested without a canvas.
 */

import type { PenColour, Pens } from '../pens.ts';

/** A tool of the dock: the hand and the comment are the dock's own, the others an object's kind. */
export type DockTool =
  | 'select' | 'HAND' | 'STICKY' | 'SHAPE' | 'TEXT' | 'CONNECTOR' | 'FRAME' | 'STROKE' | 'HIGHLIGHTER' | 'ERASER' | 'COMMENT';

export type DockGroup = 'move' | 'create' | 'draw' | 'conversation';

/** The dock in its order: move · create · draw · conversation; *insert* closes it as a menu. */
export const DOCK: readonly { group: DockGroup; tools: readonly { tool: DockTool; key: string }[] }[] = [
  { group: 'move', tools: [{ tool: 'select', key: 'V' }, { tool: 'HAND', key: 'H' }] },
  {
    group: 'create',
    tools: [
      { tool: 'STICKY', key: 'N' }, { tool: 'SHAPE', key: 'R' }, { tool: 'TEXT', key: 'T' },
      { tool: 'CONNECTOR', key: 'L' }, { tool: 'FRAME', key: 'F' },
    ],
  },
  { group: 'draw', tools: [{ tool: 'STROKE', key: 'P' }, { tool: 'HIGHLIGHTER', key: 'M' }, { tool: 'ERASER', key: 'E' }] },
  { group: 'conversation', tools: [{ tool: 'COMMENT', key: 'C' }] },
];

/**
 * On a phone a writer's dock holds these and ＋ the rest (§7 Whiteboard); a reader's holds select
 * and the hand, the two tools a reader keeps (`specification-client.md` §11.6).
 */
export function phoneDock(writable: boolean, chosen?: string): readonly DockTool[] {
  if (!writable) return ['select', 'HAND'];
  // The chosen pen, marker or eraser stands after select, so its colour shows and a second press
  // reaches its options (UC-CNV-01/28); the pens stay under *Insert* as well.
  const drawing = DRAWING.find((tool) => tool === chosen);
  return ['select', ...(drawing ? [drawing] : []), 'STICKY', 'TEXT', 'COMMENT'];
}

const DRAWING: readonly DockTool[] = ['STROKE', 'HIGHLIGHTER', 'ERASER'];

/** The dock's groups as drawn: the whole dock, or on a phone `phoneDock`'s tools, a drawing tool in select's group. */
export function dockGroups(isCompact: boolean, writable: boolean, chosen: string): { group: DockGroup; tools: { tool: DockTool; key: string }[] }[] {
  if (!isCompact) return DOCK.map((group) => ({ group: group.group, tools: [...group.tools] }));
  const phone = phoneDock(writable, chosen);
  const all = DOCK.flatMap((group) => group.tools.map((each) => ({ ...each, group: DRAWING.includes(each.tool) ? 'move' : group.group })));
  return DOCK.map((group) => ({
    group: group.group,
    tools: phone.flatMap((tool) => all.filter((each) => each.tool === tool && each.group === group.group).map(({ tool: id, key }) => ({ tool: id, key }))),
  }));
}

/** A second press of the chosen pen or marker opens its options (UC-CNV-01/28); a double click's second press holds instead. */
export function opensOptions(chosen: string, picked: string, hold: boolean): boolean {
  return !hold && picked === chosen && (picked === 'STROKE' || picked === 'HIGHLIGHTER');
}

/** A pen's or the marker's look in the dock: its colour as a tone, the options mark, its colour and width in words. */
export function penTool(tool: 'STROKE' | 'HIGHLIGHTER', pens: Pens, t: (code: string, params?: Readonly<Record<string, string>>) => string): { hasFan: boolean; tone: { colour: PenColour; isSeeThrough: boolean }; detail: string; summary: string } {
  const isMarker = tool === 'HIGHLIGHTER';
  const choice = isMarker ? pens.HIGHLIGHTER : pens.PEN;
  const colour = t(`app.colour.${choice.color}`);
  const width = t(`app.whiteboards.line_width_${choice.width.toLowerCase()}`);
  return {
    hasFan: true,
    tone: { colour: choice.color, isSeeThrough: isMarker },
    detail: t(isMarker ? 'app.whiteboards.tool_detail_marker' : 'app.whiteboards.tool_detail_pen', { colour, width: width.toLocaleLowerCase() }),
    summary: isMarker
      ? t('app.whiteboards.marker_summary', { colour, width })
      : t('app.whiteboards.pen_summary', { colour, width, style: t(`app.whiteboards.line_style_${pens.PEN.style.toLowerCase()}`) }),
  };
}

/** The tool a single key chooses, or `undefined`: a key with a modifier is never a tool. */
export function toolOfKey(key: string, modified: boolean): DockTool | undefined {
  if (modified || key.length !== 1) return undefined;
  const upper = key.toUpperCase();
  for (const group of DOCK) for (const each of group.tools) if (each.key === upper) return each.tool;
  return undefined;
}

/**
 * The tool after one use (W-3): a placing tool springs back to select unless it is held (a double
 * click held it); the hand, the pens and the eraser stay, as one stroke is rarely all.
 */
export function afterUse(tool: DockTool, held: boolean): DockTool {
  if (held) return tool;
  return tool === 'HAND' || tool === 'STROKE' || tool === 'HIGHLIGHTER' || tool === 'ERASER' ? tool : 'select';
}
