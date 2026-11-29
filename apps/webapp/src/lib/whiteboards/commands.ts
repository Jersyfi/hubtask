// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The board's commands that the chrome offers (`specification-client.md` §2.3): each with its
 * name, glyph, keys and whether it is offered now, so the dock, the islands, their menus and the
 * tooltips read one list. The keys come from the one list of keys (`lib/shortcuts.ts`, scope
 * `board`); the canvas's keydown (`keymap.ts`) acts on them. A family that adds an act adds its
 * command here. Pure over a `CommandHost`, so it is tested without a screen.
 */

import type { IconName } from '@hubtask/design-system/icons';

import { BOARD_SHORTCUTS } from '../shortcuts.ts';
import { DOCK, type DockTool } from './dock.ts';

/** What a command acts on: the part of the board store the chrome's commands need. */
export interface CommandHost {
  readonly writable: boolean;
  readonly canUndo: boolean;
  readonly canRedo: boolean;
  readonly isMapShown: boolean;
  pickTool(tool: DockTool, byKeyboard: boolean, hold?: boolean): void;
  undo(): void;
  redo(): void;
  zoomBy(factor: number): void;
  zoomReset(): void;
  fitAll(): void;
  toggleMap(): void;
}

/** How a command was started: a press, a double press that holds a tool, or the keyboard. */
export type How = 'once' | 'hold' | 'keyboard';

export interface Command {
  readonly id: string;
  /** Its name, a message code. */
  readonly label: string;
  /** A few words on what it does, a message code: a tool's tooltip. */
  readonly detail?: string;
  readonly icon: IconName;
  /** Its keys as drawn, and as `aria-keyshortcuts` writes them; none where it has no key. */
  readonly keys: readonly string[];
  readonly aria: string | undefined;
  /** Whether it is offered at all (absent where false, P-05). */
  applies(s: CommandHost): boolean;
  /** Offered but not now: why, a message code. */
  reason?(s: CommandHost): string | undefined;
  run(s: CommandHost, how?: How): void;
}

/** How far one press of *Zoom in* or *Zoom out* zooms. */
export const ZOOM_STEP = 1.25;

const ICONS: Record<DockTool, IconName> = {
  select: 'mouse-pointer-2', HAND: 'hand', STICKY: 'sticky-note', SHAPE: 'shapes', TEXT: 'type', CONNECTOR: 'move-up-right',
  FRAME: 'frame', STROKE: 'pencil', HIGHLIGHTER: 'highlighter', ERASER: 'eraser', COMMENT: 'message-circle',
};

function keysOf(id: string): Pick<Command, 'keys' | 'aria'> {
  const shortcut = BOARD_SHORTCUTS.find((each) => each.id === `board.${id}`);
  return { keys: shortcut?.drawn ?? [], aria: shortcut ? shortcut.aria.join(' ') : undefined };
}

/** A tool's command id: `tool.sticky` for the note tool. */
export const toolCommand = (tool: DockTool): string => `tool.${tool.toLowerCase()}`;

const TOOLS: readonly Command[] = DOCK.flatMap((group) => group.tools).map(({ tool }) => ({
  id: toolCommand(tool),
  label: `app.whiteboards.tool_${tool.toLowerCase()}`,
  detail: `app.whiteboards.tool_${tool.toLowerCase()}_detail`,
  icon: ICONS[tool],
  ...keysOf(toolCommand(tool)),
  // A reader keeps what only looks: select and hand. A comment needs the right to write entries.
  applies: (s: CommandHost) => s.writable || tool === 'select' || tool === 'HAND',
  run: (s: CommandHost, how: How = 'once') => s.pickTool(tool, how === 'keyboard', how === 'hold'),
}));

export const COMMANDS: readonly Command[] = [
  ...TOOLS,
  {
    id: 'history.undo', label: 'app.whiteboards.undo', icon: 'undo-2', ...keysOf('history.undo'),
    applies: (s) => s.writable, reason: (s) => (s.canUndo ? undefined : 'app.whiteboards.nothing_to_undo'), run: (s) => s.undo(),
  },
  {
    id: 'history.redo', label: 'app.whiteboards.redo', icon: 'redo-2', ...keysOf('history.redo'),
    applies: (s) => s.writable, reason: (s) => (s.canRedo ? undefined : 'app.whiteboards.nothing_to_redo'), run: (s) => s.redo(),
  },
  { id: 'view.zoom_in', label: 'app.whiteboards.zoom_in', icon: 'plus', keys: [], aria: undefined, applies: () => true, run: (s) => s.zoomBy(ZOOM_STEP) },
  { id: 'view.zoom_out', label: 'app.whiteboards.zoom_out', icon: 'minus', keys: [], aria: undefined, applies: () => true, run: (s) => s.zoomBy(1 / ZOOM_STEP) },
  { id: 'view.zoom_reset', label: 'app.whiteboards.zoom_reset', icon: 'search', keys: [], aria: undefined, applies: () => true, run: (s) => s.zoomReset() },
  { id: 'view.fit', label: 'app.whiteboards.fit', icon: 'maximize-2', keys: [], aria: undefined, applies: () => true, run: (s) => s.fitAll() },
  { id: 'view.map', label: 'app.whiteboards.minimap', icon: 'map', keys: [], aria: undefined, applies: () => true, run: (s) => s.toggleMap() },
];

/** The command of this id; every id the chrome names is in the list, so a missing one is a slip. */
export function command(id: string): Command {
  const found = COMMANDS.find((each) => each.id === id);
  if (!found) throw new Error(`no board command ${id}`);
  return found;
}
