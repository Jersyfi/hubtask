// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The page's status line under its text (scene live-too-large-page): one state of its live
// document and its saving, as a message code. A change too large to send is the one state with an
// act: *Try again*, after the person made it smaller.

import type { LiveRefusal, LiveStatus } from '@hubtask/editor';

export interface PageLiveState {
  readonly writable: boolean;
  readonly status: LiveStatus | 'reading';
  readonly refusedFor: LiveRefusal | undefined;
  readonly isLive: boolean;
  readonly isSaving: boolean;
  readonly unsent: number;
  /** The live connection is out of reach while the rest answers (`isLiveUnreachable`). */
  readonly isUnreachable: boolean;
  /** The device's store refused the words: they wait in this tab only. */
  readonly keepFailed: boolean;
}

export interface PageStatus {
  readonly code: string;
  readonly params?: Readonly<Record<string, string>>;
  /** A final refusal the person can get past: the line says it in the danger tone, with *Try again*. */
  readonly isRetry?: boolean;
  /** Said in the danger tone with no act: words the device would not store. */
  readonly isDanger?: boolean;
}

export function pageStatus(state: PageLiveState): PageStatus {
  if (!state.writable) return { code: 'app.pages.status_reading' };
  if (state.status === 'connected' && state.isLive) return { code: state.isSaving ? 'app.pages.status_saving' : 'app.pages.status_live' };
  if (state.status === 'refused' && state.refusedFor === 'too_large') return { code: 'app.live.too_large', isRetry: true };
  if (state.status === 'refused') return { code: 'app.pages.status_refused' };
  if (state.keepFailed && state.unsent > 0) return { code: 'app.live.kept_in_tab', isDanger: true };
  if (state.unsent > 0) return { code: 'app.pages.status_unsent', params: { count: String(state.unsent) } };
  if (state.isUnreachable) return { code: 'app.pages.status_unreachable' };
  if (state.status === 'offline') return { code: 'app.pages.status_offline' };
  return { code: 'app.pages.status_connecting' };
}
