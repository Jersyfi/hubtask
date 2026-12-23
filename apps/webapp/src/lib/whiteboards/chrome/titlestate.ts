// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The title island's saving state (scene states, live-too-large-board): a word, its sentence in the
// bubble, a tone and a glyph, so the words never rest on a colour alone. The first state that holds
// is said: what concerns the board now before a version looked at.

import type { IconName } from '@hubtask/design-system/icons';
import type { LiveRefusal, LiveStatus } from '@hubtask/editor';

export interface BoardSavingState {
  readonly status: LiveStatus | 'reading';
  readonly refusedFor: LiveRefusal | undefined;
  readonly mayWrite: boolean;
  readonly writable: boolean;
  readonly unsent: number;
  /** The live connection is out of reach while the rest answers (`isLiveUnreachable`). */
  readonly isUnreachable: boolean;
  /** The day of the version looked at, written out; undefined while none is. */
  readonly lookingWhen: string | undefined;
  readonly isLive: boolean;
  readonly saveFailed: boolean;
  readonly heldByNewer: boolean;
  readonly heldSaver: boolean;
  /** The device's store refused the words: they wait in this tab only. */
  readonly keepFailed: boolean;
}

interface Words {
  readonly code: string;
  readonly params?: Readonly<Record<string, string>>;
}

export interface TitleState {
  readonly word: Words;
  readonly detail?: Words;
  readonly tone?: 'warning' | 'danger';
  readonly glyph?: IconName;
  /** A final refusal the person can get past: *Try again* stands beside the word. */
  readonly isRetry?: boolean;
}

export function titleState(state: BoardSavingState): TitleState {
  if (state.status === 'refused' && state.refusedFor === 'too_large') {
    return { word: { code: 'app.whiteboards.status_failed' }, detail: { code: 'app.live.too_large' }, tone: 'danger', glyph: 'circle-alert', isRetry: true };
  }
  if (state.status === 'refused') return { word: { code: 'app.whiteboards.status_refused' } };
  if (state.mayWrite && state.unsent > 0) {
    const count = { count: String(state.unsent) };
    if (state.keepFailed) return { word: { code: 'app.whiteboards.status_unsent_short', params: count }, detail: { code: 'app.live.kept_in_tab' }, tone: 'danger', glyph: 'circle-alert' };
    return { word: { code: 'app.whiteboards.status_unsent_short', params: count }, detail: { code: 'app.whiteboards.status_unsent', params: count }, tone: 'warning', glyph: 'cloud-off' };
  }
  if (state.isUnreachable) return { word: { code: 'app.whiteboards.status_unreachable' } };
  if (state.status === 'offline') return { word: { code: 'app.whiteboards.status_offline' } };
  const failed: TitleState = { word: { code: 'app.whiteboards.status_failed' }, detail: { code: 'app.whiteboards.save_failed_detail' }, tone: 'danger', glyph: 'circle-alert' };
  if (state.lookingWhen !== undefined && !(state.mayWrite && state.saveFailed)) {
    return { word: { code: 'app.whiteboards.looking_when', params: { when: state.lookingWhen } }, detail: { code: 'app.whiteboards.looking_note' }, glyph: 'rotate-ccw-clock' };
  }
  if (state.lookingWhen !== undefined) return failed;
  if (!state.isLive) return { word: { code: 'app.whiteboards.status_connecting' } };
  if (!state.writable) return { word: { code: 'app.whiteboards.status_read_only' }, detail: { code: 'app.whiteboards.status_reading' }, glyph: 'eye' };
  if (state.saveFailed) return failed;
  // Held by a newer object: not a failure of this device, said quietly; saved where a newer writer saves (D-29).
  if (state.heldByNewer && !state.heldSaver) return { word: { code: 'app.whiteboards.status_failed' }, detail: { code: 'app.whiteboards.held_by_newer' }, glyph: 'info' };
  return { word: { code: 'app.whiteboards.status_saved' }, glyph: 'cloud-check' };
}
