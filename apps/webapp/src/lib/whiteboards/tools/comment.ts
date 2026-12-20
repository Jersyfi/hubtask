// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** The comment tool: a press opens the comments with a new thread on the object pressed or at the press. */

import type { Element } from '@hubtask/whiteboard';

import { command, type Gesture, type PointerInfo, type Step, type World } from './types.ts';

export function down(pointer: PointerInfo, world: World, target: Element | undefined): Step<Gesture | undefined> | undefined {
  if (world.tool !== 'COMMENT') return undefined;
  return {
    state: undefined,
    // The press keeps the focus where it is: the comments' field takes it, not the board.
    effects: [
      { kind: 'keep-focus' },
      target ? command('select.choose', { ids: [target.id] }) : command('select.set', { ids: [] }),
      command('comment.place', { at: target ? undefined : pointer.at, on: target?.id }),
      command('tool.used', {}),
    ],
  };
}
