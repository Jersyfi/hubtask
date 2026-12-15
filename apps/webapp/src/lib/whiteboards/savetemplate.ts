// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// What *Save as template* keeps (`specification.md` §7.1): the whole board, or one frame where
// exactly one frame is chosen. The server cuts the frame with `Scene.Within`; `withinFrame` agrees.
// What private mode covers for the person saving is left out by the server (`Scene.Uncovered`);
// `leftOut` agrees, so the picture and the count show what is kept.

import { withinFrame, type Element } from '@hubtask/whiteboard';

import { leftOut } from './store/cover.ts';

/** The one frame chosen, where the choice is exactly one frame. */
export function chosenFrame(elements: readonly Element[], selected: readonly string[]): Element | undefined {
  if (selected.length !== 1) return undefined;
  const one = elements.find((each) => each.id === selected[0]);
  return one?.kind === 'FRAME' ? one : undefined;
}

/**
 * The objects the template keeps: the board's, or the frame's with what lies wholly in it, without
 * what is covered for this person and the connectors tied to it.
 */
export function keptOf(elements: readonly Element[], frame: Element | undefined, covered: ReadonlySet<string> = new Set()): readonly Element[] {
  return leftOut(frame ? withinFrame(elements, frame) : elements, covered);
}

/**
 * Whether only what is covered for the person would make the template: nothing kept, or of a frame
 * only the frame itself, while covered notes are left out. Then nothing is saved until *Reveal*.
 */
export function keepsOnlyCovered(isFrame: boolean, kept: number, away: number): boolean {
  return away > 0 && kept <= (isFrame ? 1 : 0);
}

/**
 * What the dialog says comes along: everything, everything else where covered notes are left out,
 * and no sentence where nothing is kept, which the button's reason says.
 */
export function keepsSentence(isFrame: boolean, kept: number, away: number): string | undefined {
  if (kept === 0 || keepsOnlyCovered(isFrame, kept, away)) return undefined;
  if (away > 0) return isFrame ? 'app.whiteboards.save_template_keeps_frame_rest' : 'app.whiteboards.save_template_keeps_board_rest';
  return isFrame ? 'app.whiteboards.save_template_keeps_frame' : 'app.whiteboards.save_template_keeps_board';
}

/**
 * What the dialog says of what is covered for the person: that nothing else is kept, where only
 * covered content would be; otherwise how many covered notes are left out; nothing where none is.
 */
export function coveredSentence(isFrame: boolean, kept: number, away: number): string | undefined {
  if (keepsOnlyCovered(isFrame, kept, away)) return 'app.whiteboards.save_template_only_covered';
  return away > 0 ? 'app.whiteboards.save_template_covered_left_out' : undefined;
}

/** How many objects covered for this person the template leaves out: what the dialog says. */
export function coveredAway(elements: readonly Element[], frame: Element | undefined, covered: ReadonlySet<string>): number {
  return (frame ? withinFrame(elements, frame) : elements).filter((e) => covered.has(e.id)).length;
}
