// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What the readers of the hub list take from each hub's `viewer` (`expand=viewer`) instead of a
 * read per hub. `viewers` is `undefined` where a server of the release before answered without
 * it: each reader then reads per hub as before.
 */

import type { Container } from '@hubtask/sync-engine';

type Viewers = ReadonlyMap<string, NonNullable<Container['viewer']>> | undefined;

/** The reader's pages to review across the hubs named. */
export const pagesToReviewIn = (viewers: NonNullable<Viewers>, hubIds: readonly string[]): number =>
  hubIds.reduce((sum, id) => sum + (viewers.get(id)?.pages_to_review ?? 0), 0);

/** The hubs named that hold a page for the reader to review: the only ones whose pages are read. */
export const hubsToReview = (viewers: NonNullable<Viewers>, hubIds: readonly string[]): string[] =>
  hubIds.filter((id) => (viewers.get(id)?.pages_to_review ?? 0) > 0);

/**
 * The hubs whose memberships are still read for the reader's role: those whose viewer names no
 * role of the ladder - a custom role is read from the memberships - and every hub without viewer.
 */
export const hubsReadAlone = (viewers: Viewers, hubIds: readonly string[]): string[] =>
  viewers ? hubIds.filter((id) => !viewers.get(id)?.role) : [...hubIds];

/** The reader's role at a hub as its viewer names it; `undefined` where it names none. */
export const roleFromViewer = (viewers: Viewers, hubId: string): string | undefined => viewers?.get(hubId)?.role ?? undefined;
