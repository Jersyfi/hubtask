// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** A sentence as a message code and its parameters, put into words by the dialog. */
export interface Said {
  readonly code: string;
  readonly params: Readonly<Record<string, string>>;
}

/**
 * What *Who can see this* says of a board (C §12.5). The server reads a board by READ on its hub and
 * writes it by WRITE_ITEMS there, whatever page it lies under (`Studio.readable`): a page's
 * restriction does not reach it (UC-CNV-10, *Where it ends*), so a board under a page says so.
 */
export function whoCanSee(hubName: string, isUnderPage: boolean): Said[] {
  return [
    { code: 'app.whiteboards.who_sentence', params: { hub: hubName } },
    ...(isUnderPage ? [{ code: 'app.whiteboards.who_page', params: {} }] : []),
  ];
}

/**
 * Where the hub's people are listed, for a reader who may open the hub's settings - drawn only for
 * whoever holds STRUCTURE there, as `PlaceSettingsView` draws the page only for them (P-05).
 */
export function peopleHref(hubId: string, mayShapeHub: boolean): string | undefined {
  return mayShapeHub ? `/hubs/${hubId}/settings/people` : undefined;
}
