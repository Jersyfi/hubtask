// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What this client decides about a saved view, its export and its feed. Pure, so each is tested.
 *
 * **A view is the one place this client's own words travel through the API.** The server "stores
 * the query, validates it against the same catalogue as `POST /items:query`, and interprets neither
 * the layout nor the visible fields — both are the client's vocabulary, echoed back exactly as
 * stored". So opening a view applies *both* halves: the query the server checked, and the layout
 * only a client knows what to do with. A client that applied the query alone would drop the half
 * the field was added for.
 *
 * **The stored query is a whole query document, scope included.** That is the contract's own
 * wording — "the query document of `POST /items:query`, stored as sent" — and it is not decoration:
 * `:export` *executes* the stored query on the server, and an unanchored one is refused with
 * `query.scope_required` before a single row is rendered. A view that stored only the question
 * would be a view nobody could export.
 *
 * **Applying one on screen uses the question half alone.** The list already knows which collection
 * it is looking at, so opening a view there asks its filter and its order of *those* entries. The
 * stored scope is what the export runs against; the screen's scope is what the screen runs against,
 * and the two are different questions that happen to share a filter.
 *
 * **`PUBLIC_LINK` is declared and refused.** The switcher shows all three, because one that omitted
 * it would disagree with the contract, and offers two — the third carries the server's own reason.
 */

import { truncateGraphemes } from '../i18n/text.ts';
import type { ItemExport } from '@hubtask/sync-engine';

import type { ItemsQuery } from './items.svelte.ts';

/** The three the contract's enum declares. */
export const SHARING = ['PRIVATE', 'SCOPE', 'PUBLIC_LINK'] as const;

export type Sharing = (typeof SHARING)[number];

/**
 * Why a sharing choice cannot be made, or nothing where it can.
 *
 * Both reasons are the **server's own codes**, so one fact has one sentence whether this client saw
 * the refusal coming or the server sent it.
 */
export function sharingRefusal(sharing: Sharing, scopeType: string): string | undefined {
  if (sharing === 'PUBLIC_LINK') return 'views.public_link_not_available';
  if (sharing === 'SCOPE' && scopeType === 'ACCOUNT') return 'views.account_scope_not_shareable';
  return undefined;
}

/** The scopes a view can be saved at. `ACCOUNT` is private and needs no permission. */
export const VIEW_SCOPES = ['ACCOUNT', 'COLLECTION', 'HUB', 'TENANT'] as const;

export type ViewScope = (typeof VIEW_SCOPES)[number];

/** Whether saving at this scope is shaping the workspace, and therefore asks `STRUCTURE`. */
export function needsStructure(scope: ViewScope): boolean {
  return scope !== 'ACCOUNT';
}

/**
 * The container a view saved at this scope names: the collection for `COLLECTION`, **its hub** for
 * `HUB` - the server refuses a hub-scoped view that names a collection
 * (`views.scope_container_mismatched`) - and none for `ACCOUNT` and `TENANT`. `undefined` where a
 * container scope cannot be named yet (the hub not known), so the scope is not offered.
 */
export function scopeIdOf(
  scope: ViewScope,
  at: { readonly collectionId: string; readonly hubId?: string },
): string | null | undefined {
  if (scope === 'COLLECTION') return at.collectionId;
  if (scope === 'HUB') return at.hubId;
  return null;
}

/**
 * What a view stores as its query: a whole, anchored query — in the shape the **use case** takes.
 *
 * Two things a running server settles, and neither is guessable from the schema.
 *
 * The scope has to be there: `:export` runs the stored query and refuses one without it
 * (`query.scope_required`), so a view that stored only the question is a view nobody can export.
 *
 * And the scope is **flat**. `POST /items:query` takes `scope: {container_id}` as a request body,
 * and `presentation/rest` flattens it to `scope_container_id` before the use case sees it — which
 * is the form `ExportView` reads back out of the stored document. A view storing the *body* shape
 * saves without complaint and refuses at every export, because nothing reads it until then.
 */
export function queryDocumentOf(
  query: ItemsQuery | undefined,
  collectionId: string,
): Record<string, unknown> {
  return {
    scope_container_id: collectionId,
    include_descendants: false,
    ...(query?.filter ? { filter: query.filter } : {}),
    ...(query?.sort ? { sort: query.sort } : {}),
  };
}

/**
 * The body of an export without a saved view: the collection as it is filtered on screen.
 *
 * The same question a view saved here would store — one level, anchored to this collection — so
 * that saving it first and exporting it then would hand over the same rows. The grouping is left
 * behind: a file is rows.
 */
export function itemExportOf(
  query: ItemsQuery | undefined,
  collectionId: string,
  format: ExportFormat,
  timeZone: string | undefined,
  everyDepth = false,
): ItemExport {
  return {
    format,
    ...(timeZone ? { time_zone: timeZone } : {}),
    query: {
      // A list that shows everything as a tree is exported at every depth, each row named by its
      // level (UC-WRK-47 check 7); any other list as the level it reads.
      scope: { container_id: collectionId, include_descendants: everyDepth },
      ...(query?.filter ? { filter: query.filter } : {}),
      ...(query?.sort ? { sort: query.sort } : {}),
      // The defaults the contract declares are the server's to fill; the generated type calls
      // them required only because they have one.
    } as ItemExport['query'],
  };
}

/**
 * …and back — the question half, which is what a screen applies.
 *
 * The stored scope is deliberately left behind: the list is already looking at a collection, and
 * re-anchoring it to the one the view was saved in would make opening a view a navigation nobody
 * asked for.
 */
export function queryOf(
  stored: Record<string, unknown> | undefined,
  grouping: Record<string, unknown> | undefined,
): ItemsQuery {
  const group = grouping?.['field'] ? (grouping as ItemsQuery['group']) : undefined;
  return {
    ...(stored?.['filter'] ? { filter: stored['filter'] as ItemsQuery['filter'] } : {}),
    ...(stored?.['sort'] ? { sort: stored['sort'] as ItemsQuery['sort'] } : {}),
    ...(group ? { group } : {}),
  };
}

/**
 * The read of a saved view living in a page (S-4): its own stored question, at its own stored scope,
 * as `POST /items:query` takes it - the collection page's read, anchored where the view was saved
 * rather than where the reader stands. The server answers only what the reader may see.
 * `undefined` where the stored document names no scope: such a view has no rows to show.
 */
export function liveViewReadOf(stored: Record<string, unknown> | undefined, size: number): Record<string, unknown> | undefined {
  const container = stored?.['scope_container_id'];
  if (typeof container !== 'string' || container === '') return undefined;
  return {
    scope: { container_id: container, include_descendants: stored?.['include_descendants'] === true },
    ...(stored?.['filter'] ? { filter: stored['filter'] } : {}),
    ...(stored?.['sort'] ? { sort: stored['sort'] } : {}),
    page: { size },
  };
}

// --- the export ---------------------------------------------------------------------------------

export const EXPORT_FORMATS = ['CSV', 'JSON', 'ICS'] as const;

export type ExportFormat = (typeof EXPORT_FORMATS)[number];

const EXTENSIONS: Record<ExportFormat, string> = { CSV: 'csv', JSON: 'json', ICS: 'ics' };

/**
 * What to call the file.
 *
 * The view's name, made safe for a file system, and the extension of the format. The server names
 * one in `Content-Disposition` where it can, and this is what is used when it does not — a
 * download called `export` tells somebody nothing about which of their six views it is.
 */
export function exportFileName(name: string, format: ExportFormat): string {
  const safe = name
    .trim()
    .replace(/[\\/:*?"<>|]/g, '-')
    .replace(/\s+/g, '-')
    // A run of separators is one separator: "Q3 / planning" is `Q3-planning`, not `Q3---planning`.
    .replace(/-+/g, '-')
    .replace(/^-|-$/g, '');
  // Eighty graphemes, never a partial one: a name that ends in a flag is not cut in the middle of
  // it (i18n-l10n.md §6 line 8).
  const cut = truncateGraphemes(safe, 80);
  return `${cut === '' ? 'view' : cut}.${EXTENSIONS[format]}`;
}

/**
 * Whether the answer is the first page of a larger one.
 *
 * The header is the whole of the honesty here: a result that reached `max_export_rows` is answered
 * whole *up to the cap*, and a client that handed the file over without saying so would hand over
 * something that looks complete. Any value but a plain `false` counts as true — a header that is
 * present at all is the server saying something happened.
 */
export function isTruncated(headers: ReadonlyMap<string, string>): boolean {
  const said = headers.get('export-truncated');
  return said !== undefined && said.toLowerCase() !== 'false';
}

// --- the feed -----------------------------------------------------------------------------------

/** Where a feed stands: serving, revoked, or serving nothing because its view is gone. */
export type FeedState = 'active' | 'revoked' | 'orphaned';

/**
 * A feed's state, in the order the questions matter.
 *
 * Revoked first: a revoked feed over a deleted view is revoked, and saying "it serves nothing"
 * about a token that already stopped working would be answering a question nobody asked.
 */
export function feedStateOf(feed: { revoked_at?: string | null; view_id?: string | null }): FeedState {
  if (feed.revoked_at) return 'revoked';
  return feed.view_id ? 'active' : 'orphaned';
}

/**
 * The feed as a CalDAV calendar: `/caldav/calendars/<account>/<feed>/` at the
 * origin that serves the API - the tree is mounted beside `/api/v1`, not under it. No credential
 * travels in it: a calendar client presents a personal access token as the Basic password.
 */
export function caldavAddressOf(origin: string, accountId: string, feedId: string): string {
  return `${origin.replace(/\/+$/, '')}/caldav/calendars/${accountId}/${feedId}/`;
}
