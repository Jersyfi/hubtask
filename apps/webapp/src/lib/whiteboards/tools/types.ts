// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What the board's tools read and answer (`specification-client.md` §2.5). A tool is pure: a
 * pointer event and the world as it stands go in, the gesture's next state and the effects the
 * stage carries out come out, so every gesture is a node test.
 */

import type { Element, ElementKind, Guide, Point, Viewport } from '@hubtask/whiteboard';

import type { DockTool } from '../dock.ts';

export type Tool = DockTool | 'LINK';

/** The gesture a pointer is in, between its press and its release. */
export type Gesture =
  | { kind: 'pan'; startX: number; startY: number; viewX: number; viewY: number }
  | { kind: 'move'; startX: number; startY: number; anchor: string; originX: number; originY: number; guides: readonly Guide[] }
  | { kind: 'resize'; id: string; originX: number; originY: number }
  | { kind: 'connect'; from: string; endX: number; endY: number; byHandle?: boolean }
  | { kind: 'draw'; points: Point[] }
  | { kind: 'erase' };

/** A pointer event as the tools read it: where on the screen and on the board, and by what. */
export interface PointerInfo {
  id: number;
  type: string;
  /** Where on the screen, in client pixels. */
  client: Point;
  /** Where on the board. */
  at: Point;
  shift: boolean;
  /** When, in milliseconds of the page's clock. */
  time: number;
}

/** The board as it stands, read-only. */
export interface World {
  tool: Tool;
  isWritable: boolean;
  spaceHeld: boolean;
  isGridOn: boolean;
  view: Viewport;
  selected: readonly string[];
  /** The objects the viewport shows, in drawing order. */
  shown: readonly Element[];
  hitAt(point: Point): Element | undefined;
  get(id: string): Element | undefined;
}

/** What the board's store is asked to do. */
export interface CommandArgs {
  /** Chooses objects with their groups, and says one. */
  'select.choose': { ids: readonly string[] };
  /** Sets the choice as it is, saying nothing. */
  'select.set': { ids: readonly string[] };
  'move.by': { ids: readonly string[]; dx: number; dy: number };
  'resize.to': { id: string; width: number; height: number };
  /** An object of a kind put at a board point, its words then edited. */
  'object.put': { kind: ElementKind; at: Point };
  /** A connector the tool drew; `announce` where it came from a handle's drag. */
  'connector.add': { from: string; to: string; announce: boolean };
  'strokes.add': { points: readonly Point[] };
  'strokes.erase': { ids: readonly string[] };
  /** The comments open with a new thread at a board point, or at the chosen object. */
  'comment.place': { at: Point | undefined };
  'link.ask': { at: Point };
  'history.undo': Record<string, never>;
  /** The tool after one use (W-3). */
  'tool.used': Record<string, never>;
}

export type CommandEffect = { [K in keyof CommandArgs]: { kind: 'command'; id: K; args: CommandArgs[K] } }[keyof CommandArgs];

export type Effect =
  | CommandEffect
  | { kind: 'view'; view: Viewport }
  | { kind: 'capture' | 'release'; pointer: number; isTried: boolean }
  /** The press keeps the focus where it is: on the words of the note just placed. */
  | { kind: 'keep-focus' };

export interface Step<S> { state: S; effects: readonly Effect[] }

export const command = <K extends keyof CommandArgs>(id: K, args: CommandArgs[K]): CommandEffect => ({ kind: 'command', id, args }) as CommandEffect;
