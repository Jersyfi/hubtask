// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What the board's tools read and answer (`specification-client.md` §2.5). A tool is pure: a
 * pointer event and the world as it stands go in, the gesture's next state and the effects the
 * stage carries out come out, so every gesture is a node test.
 */

import type { Box, Element, ElementKind, Gap, Guide, Point, Side as BoardSide, Viewport } from '@hubtask/whiteboard';

import type { DockTool } from '../dock.ts';

/** Besides the dock's: *Insert*'s web link and table, each waiting for the board to be pressed. */
export type Tool = DockTool | 'LINK' | 'TABLE';

/** A resize handle by its compass point, as `HandleSet` names it. */
export type Grip = 'nw' | 'n' | 'ne' | 'e' | 'se' | 's' | 'sw' | 'w';
/** A side of an object, where a quick handle stands. */
export type Side = 'n' | 'e' | 's' | 'w';
/** A box put; a stroke's points with it, scaled as its box is. */
/**
 * `isTurned`: held at the press for a turned object, which several scaled together scale evenly (§5.2).
 * `text_size`: a note's, a shape's or a text's words at the press, which a corner scales with the box (§4.4).
 */
export interface Placed { id: string; x: number; y: number; width: number; height: number; points?: number[]; isTurned?: true; text_size?: number }

/** An object as a turn moves it: its centre, its size and its own turn at the press; `turns` where its kind turns. */
export interface Turning { id: string; cx: number; cy: number; width: number; height: number; rotation: number; turns: boolean }

/** The gesture a pointer is in, between its press and its release. */
export type Gesture =
  /** `still`: a finger on the empty board that has not moved yet, which a long press turns into a box. */
  | { kind: 'pan'; startX: number; startY: number; viewX: number; viewY: number; still?: { at: Point } }
  /** A finger on an object: a drag moves the board until the hold arms the move (design-system.md §11.9). */
  | { kind: 'press'; target: string; startX: number; startY: number; at: Point; isArmed: boolean }
  /** The selection box (W-11), from its start to the pointer on the board; `base` is kept where Shift adds. */
  | { kind: 'box'; from: Point; to: Point; base: readonly string[] }
  /** Two fingers: the board point under their start midpoint stays under their midpoint. */
  | { kind: 'pinch'; ids: readonly [number, number]; distance: number; mid: Point; view: Viewport }
  /**
   * `copies`: pressed with Alt, the first drag past the still reach puts a copy of the choice, which then moves (§5.3).
   * `ids`: what moves, taken when the drag starts - the choice and what its frames hold (§5.5). `gaps`: the equal gaps drawn.
   * `sent`: how far the moves written so far went, so each move is the pointer's distance less it.
   */
  | {
    kind: 'move'; startX: number; startY: number; anchor: string; originX: number; originY: number; guides: readonly Guide[]; copies?: true; isStill?: true;
    ids?: readonly string[]; gaps?: readonly Gap[]; sent?: Point;
  }
  /**
   * A grip dragged: the chosen boxes at the press and their common box, which the grip's opposite side holds.
   * `turn`: one turned object, sized in its own frame; `area` is then its box unturned.
   */
  | { kind: 'resize'; grip: Grip; area: Box; items: readonly Placed[]; turn?: number; least?: { width: number; height: number }; keepsRatio?: true }
  /** The turn dragged: the angle from the centre to the press, and each chosen object's centre and turn at the press. */
  | { kind: 'rotate'; centre: Point; start: number; items: readonly Turning[] }
  /** A frame drawn by dragging with its tool, from the press to the pointer (L-6). */
  | { kind: 'size'; from: Point; to: Point; startX: number; startY: number; isTable?: true }
  /**
   * A line drawn with its tool or from a quick handle: from an object, or from `fromAt` on the empty
   * board, to the pointer. `side`: the quick handle's, whose press without a drag puts the
   * neighbour there. `target` and `toSide`: what the pointer would attach the end to (§5.8, §6.5).
   */
  | {
    kind: 'connect'; from: string | undefined; fromAt: Point; endX: number; endY: number; byHandle?: boolean; side?: Side; startX?: number; startY?: number;
    target?: string; toSide?: BoardSide;
  }
  /** A chosen connector's end dragged (§6.5): where it is, and what it would attach to. */
  | { kind: 'end'; id: string; end: 'from' | 'to'; at: Point; startX: number; startY: number; target?: string; side?: BoardSide; isMoved?: true }
  /** A chosen connector's label handle pressed: a press edits the label, a drag moves a free line. */
  | { kind: 'label'; id: string; at: Point; startX: number; startY: number; isMoved?: true }
  /** A pen's line: the pointer's last points and the line drawn from them; `isStraight` while Shift holds it straight (§17.1). */
  | { kind: 'draw'; points: readonly Point[]; raw: readonly Point[]; isStraight?: true }
  /** The strokes the eraser crossed, taken off when the press ends (UC-CNV-01/31). */
  | { kind: 'erase'; held: readonly string[] };

/** A pointer event as the tools read it: where on the screen and on the board, and by what. */
export interface PointerInfo {
  id: number;
  type: string;
  /** Where on the screen, in client pixels. */
  client: Point;
  /** Where on the board. */
  at: Point;
  /** Where on the stage, in pixels from its corner. */
  screen: Point;
  shift: boolean;
  /** Ctrl or ⌘. */
  ctrl: boolean;
  alt: boolean;
  /** The button pressed: 0 the main one, 1 the middle, 2 the secondary. */
  button: number;
  /** The buttons held, as a bit mask: 32 is a pen's eraser end. */
  buttons: number;
  /** The board points the browser gathered into this move before `at` (its coalesced events). */
  between?: readonly Point[];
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
  /** Every object, in drawing order: what a selection box chooses from. */
  all(): readonly Element[];
  /** What moves with objects: a frame among them carries what it holds (§5.5). */
  carried(ids: readonly string[]): readonly string[];
}

/** What the board's store is asked to do. */
export interface CommandArgs {
  /** Chooses objects with their groups, and says one. */
  'select.choose': { ids: readonly string[] };
  /** Sets the choice as it is, saying nothing. */
  'select.set': { ids: readonly string[] };
  'move.by': { ids: readonly string[]; dx: number; dy: number };
  /** A drag on a locked object: nothing moves, and the person is told (W-10, §5.4). */
  'locked.refused': Record<string, never>;
  /** A finger held on an object and dragged where the board takes no change: said where it waits for its live document (D-30). */
  'waiting.refused': Record<string, never>;
  /** The chosen objects' boxes after a grip's drag, written as one step. */
  'resize.boxes': { boxes: readonly Placed[] };
  /** The chosen objects' places and turns after the turn's drag; no `rotation` where an object does not turn. */
  'rotate.to': { boxes: readonly { id: string; x: number; y: number; rotation?: number }[] };
  /** A quick handle pressed and let go: the object's neighbour on that side. */
  'neighbour.put': { of: string; side: Side };
  /** The choice copied where it stands, the copies chosen; the move under way then carries them. */
  'choice.copy': { ids: readonly string[] };
  /** A double click on a picture or a file: the viewer on its file. */
  'file.open': { mediaId: string };
  /** A double click on a card: what it names opened. */
  'card.open': { id: string };
  /** A double click on any other object: its words edited. */
  'object.edit': { id: string };
  /** An object of a kind put at a board point, its words then edited; `box` where it was drawn by dragging. */
  'object.put': { kind: ElementKind; at: Point; box?: { x: number; y: number; width: number; height: number } };
  /**
   * A line the tool or a quick handle drew: each end an object (with the side it keeps, or none
   * for the automatic one) or free at its point; `announce` where it came from a handle's drag.
   */
  'connector.add': { from: string | null; fromSide: BoardSide | null; fromAt: Point; to: string | null; toSide: BoardSide | null; toAt: Point; announce: boolean };
  /** A quick handle's drag let go on the empty board: the small menu of what to put there (§5.8). */
  'drop.menu': { from: string; fromSide: BoardSide; at: Point; client: Point };
  /** A chosen connector's end let go: attached to `to` with its side, or free at `at` (§6.5). */
  'connector.end': { id: string; end: 'from' | 'to'; to: string | null; side: BoardSide | null; at: Point };
  'strokes.add': { points: readonly Point[] };
  'strokes.erase': { ids: readonly string[] };
  /** The comments open with a new thread at a board point, or at the object pressed (`on`). */
  'comment.place': { at: Point | undefined; on: string | undefined };
  'link.ask': { at: Point };
  'table.put': { at: Point; box?: { x: number; y: number; width: number; height: number } };
  'history.undo': Record<string, never>;
  /** The tool after one use (W-3). */
  'tool.used': Record<string, never>;
}

export type CommandEffect = { [K in keyof CommandArgs]: { kind: 'command'; id: K; args: CommandArgs[K] } }[keyof CommandArgs];

export type Effect =
  | CommandEffect
  | { kind: 'view'; view: Viewport }
  | { kind: 'capture' | 'release'; pointer: number; isTried: boolean }
  /** The object's menu at a point of the screen (client pixels), on the object pressed if any. */
  | { kind: 'menu'; at: Point; target?: string }
  | { kind: 'announce'; code: string; params?: Record<string, string> }
  /** The press keeps the focus where it is: on the words of the note just placed. */
  | { kind: 'keep-focus' };

export interface Step<S> { state: S; effects: readonly Effect[] }

export const command = <K extends keyof CommandArgs>(id: K, args: CommandArgs[K]): CommandEffect => ({ kind: 'command', id, args }) as CommandEffect;
