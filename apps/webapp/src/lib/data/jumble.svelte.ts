// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The jumble: things arrive, and become work or do not (`automation.md` §4).
 *
 * **An entry is decided about exactly once.** `NEW` becomes `PROCESSED` or `DISMISSED` and
 * `settled_at` says when. A dismissal is a state and not a deletion — the row stays readable and
 * ages out by retention rule — so nothing here removes anything from the list.
 *
 * **The intake token is a credential in a URL.** That is why it is *minted* rather than displayed
 * on demand: `POST /jumble/intake:rotate-token` answers the whole address once, and every later
 * read says only when it was last rotated. Rotating retires the previous one, which is what makes
 * it worth a sentence at the call site.
 *
 * **AI is asked through `suggestions.svelte.ts`**, not here: `:suggest` records a proposal about the
 * entry, and accepting it is the suggestion's own operation, which converts the entry with the
 * proposed fields. This store keeps the conversion a person makes by hand.
 */

import type { ResourceState } from '@hubtask/sync-engine';

import { engine, INTENT } from './engine.ts';
import { ENTRY_LISTS } from './touches.ts';

const ENTRIES = '/jumble/entries';
const DESTINATIONS = '/jumble/destinations';
/** How many pages of destinations a picker reads: a hundred collections each, far beyond a workspace's tree. */
const DESTINATION_PAGES = 10;
const ROTATE = '/jumble/intake:rotate-token';
/** A conversion creates an entry, so the containers a board reads are stale afterwards. */
const TOUCHES = [ENTRIES, ENTRY_LISTS, '/containers'];

/** One arrival, as `JumbleEntry` answers it. */
export interface JumbleEntry {
  readonly id: string;
  readonly channel: string;
  readonly sender?: string | null;
  readonly raw_subject?: string | null;
  readonly raw_body?: string | null;
  readonly attachments: readonly string[];
  readonly status: string;
  readonly target_item_id?: string | null;
  /** The note it was filed as (UC-DOC-19 check 6). */
  readonly target_page_id?: string | null;
  readonly received_at: string;
  readonly settled_at?: string | null;
  /** The job preparing a proposal about it on arrival, while it runs or once it ended refused. */
  readonly arrival_job_id?: string | null;
  /** The place a mail was addressed to where it waits here instead (ADR-0092). */
  readonly meant_for_kind?: 'COLLECTION' | 'ITEM' | null;
  readonly meant_for_id?: string | null;
  /** Why the mail intake put it here (ADR-0094): SENDER_NOT_ALLOWED, NO_ROUTE, … */
  readonly intake_reason?: string | null;
}

interface EntryPage {
  readonly data?: readonly JumbleEntry[];
  /** Where the contract answers the walk's state (`JumbleEntryPage.page`). */
  readonly page?: { readonly next_cursor?: string | null };
}

/** The cursor of the next page, as the contract places it. */
function nextOf(page: EntryPage): string | undefined {
  return page.page?.next_cursor ?? undefined;
}

/** A collection an arrival may become work in for the reader, with its hub. */
export interface JumbleDestination {
  readonly id: string;
  readonly name: string;
  readonly hub_id: string;
  readonly hub_name: string;
  readonly hub_private: boolean;
}

interface DestinationPage {
  readonly data?: readonly JumbleDestination[];
  readonly page?: { readonly next_cursor?: string | null };
}

/** What a conversion needs: where it lands, and what it is called. */
export interface Conversion {
  readonly collectionId: string;
  readonly bucketId?: string;
  readonly title?: string;
  readonly type?: string;
}

/** The freshly minted address, for the only time it exists outside the server's hash. */
export interface IntakeToken {
  readonly token: string;
  readonly rotated_at: string;
}

/** The listing's path for a filter. Built here so the store and its callers agree on one string. */
export function entriesPath(status?: string, cursor?: string): string {
  const query = new URLSearchParams();
  if (status) query.set('status', status);
  if (cursor) query.set('cursor', cursor);
  const written = query.toString();
  return written ? `${ENTRIES}?${written}` : ENTRIES;
}

class Jumble {
  #destinations = $state<readonly JumbleDestination[] | undefined>(undefined);
  #pages = $state<Record<string, ResourceState<EntryPage>>>({});
  /** Everything read so far for one filter, in arrival order, across the pages that have landed. */
  #held = $state<Record<string, readonly JumbleEntry[]>>({});
  #cursors = $state<Record<string, string | undefined>>({});

  stateOf(status?: string): ResourceState<EntryPage> {
    return this.#pages[entriesPath(status)] ?? { status: 'idle' };
  }

  of(status?: string): readonly JumbleEntry[] {
    return this.#held[entriesPath(status)] ?? [];
  }

  /** Whether there is another page. `undefined` means the end, which is not the same as unread. */
  moreAfter(status?: string): string | undefined {
    return this.#cursors[entriesPath(status)];
  }

  /** Starts the first page. **From `untrack`**, for the reason every other store records. */
  open(status?: string): () => void {
    const key = entriesPath(status);
    return engine.subscribe<EntryPage>({ path: key }, (next) => {
      this.#pages = { ...this.#pages, [key]: next };
      if (next.status === 'ready') {
        this.#held = { ...this.#held, [key]: next.data.data ?? [] };
        this.#cursors = { ...this.#cursors, [key]: nextOf(next.data) };
      }
    });
  }

  /**
   * Reads the next page and appends it.
   *
   * Cursor pagination, never page numbers: the API has none, so nothing here may imply them. The
   * appended page is held beside the first rather than replacing it, because "load more" is what
   * the reader asked for.
   */
  async more(status?: string): Promise<void> {
    const key = entriesPath(status);
    const cursor = this.#cursors[key];
    if (!cursor) return;
    const next = await engine.refresh<EntryPage>({ path: entriesPath(status, cursor) });
    // A page that failed is thrown rather than dropped: the screen says it beside the button.
    // `failed` is the only other answer a settled read gives, offline included.
    if (next.status === 'failed') throw next.error;
    if (next.status !== 'ready') return;
    this.#held = { ...this.#held, [key]: [...(this.#held[key] ?? []), ...(next.data.data ?? [])] };
    this.#cursors = { ...this.#cursors, [key]: nextOf(next.data) };
  }

  /**
   * Where the reader may turn an arrival into work: the server's answer, so the picker offers no
   * collection a conversion would refuse (P-05). `undefined` until read.
   */
  get destinations(): readonly JumbleDestination[] | undefined {
    return this.#destinations;
  }

  /** Reads the destinations, every page up to a bound; a page that fails ends the walk with what came. */
  async loadDestinations(): Promise<void> {
    const all: JumbleDestination[] = [];
    let cursor: string | undefined;
    for (let round = 0; round < DESTINATION_PAGES; round += 1) {
      const path = cursor ? `${DESTINATIONS}?cursor=${encodeURIComponent(cursor)}` : DESTINATIONS;
      const read = await engine.refresh<DestinationPage>({ path });
      if (read.status !== 'ready') break;
      all.push(...(read.data.data ?? []));
      cursor = read.data.page?.next_cursor ?? undefined;
      if (!cursor) break;
    }
    this.#destinations = all;
  }

  /**
   * Quick capture from inside the product. Answers the entry, which the capture field links to and
   * dismisses again when its *Undo* is pressed. The key is the caller's where a retry of one
   * capture must not make two.
   */
  async capture(subject: string, body: string, idempotencyKey: string = crypto.randomUUID()): Promise<JumbleEntry> {
    return engine.mutate<JumbleEntry>('POST', ENTRIES, {
      channel: 'QUICK_CAPTURE',
      ...(subject ? { raw_subject: subject } : {}),
      ...(body ? { raw_body: body } : {}),
    }, { idempotencyKey, invalidates: [ENTRIES] });
  }

  /** Turns one into work, and answers what it produced so the screen can link to it. */
  async convert(entryId: string, into: Conversion): Promise<JumbleEntry> {
    return engine.mutate<JumbleEntry>('POST', `${ENTRIES}/${entryId}:convert`, {
      collection_id: into.collectionId,
      ...(into.bucketId ? { bucket_id: into.bucketId } : {}),
      ...(into.title ? { title: into.title } : {}),
      ...(into.type ? { type: into.type } : {}),
    }, { idempotencyKey: INTENT, invalidates: TOUCHES });
  }

  /** Files it as a note in a hub (UC-DOC-19 check 6); the note is titled as the arrival unless named. */
  async fileAsNote(entryId: string, hubId: string, title?: string): Promise<JumbleEntry> {
    return engine.mutate<JumbleEntry>('POST', `${ENTRIES}/${entryId}:file-as-note`, {
      hub_id: hubId,
      ...(title ? { title } : {}),
    }, { idempotencyKey: INTENT, invalidates: [ENTRIES, `/hubs/${hubId}/pages`] });
  }

  /**
   * What one arrival became, read by its identifier. What a screen asks after an acceptance
   * converted an entry, so that it can go to what was made rather than leave the reader to find
   * it - and an entry behind the first page of the processed listing is found as well.
   */
  async whatBecameOf(entryId: string): Promise<JumbleEntry | undefined> {
    const read = await engine.refresh<JumbleEntry>({ path: `${ENTRIES}/${entryId}` });
    return read.status === 'ready' ? read.data : undefined;
  }

  /** Answers an entry with it: a comment by the reader, the files on that entry (ADR-0092). */
  async comment(entryId: string, itemId?: string): Promise<JumbleEntry> {
    return engine.mutate<JumbleEntry>('POST', `${ENTRIES}/${entryId}:comment`,
      itemId ? { item_id: itemId } : {},
      { idempotencyKey: INTENT, invalidates: TOUCHES });
  }

  /** Decides against one. It stays readable and ages out by retention rule. */
  async dismiss(entryId: string): Promise<void> {
    await engine.mutate('POST', `${ENTRIES}/${entryId}:dismiss`, {}, {
      idempotencyKey: INTENT,
      invalidates: [ENTRIES],
    });
  }

  /**
   * Mints a new intake address and answers it once.
   *
   * The caller shows it and drops it; this keeps no copy. Whatever posts to the old address stops
   * working at this moment, which is the sentence the screen owes before the button.
   */
  async rotateIntake(): Promise<IntakeToken> {
    return engine.mutate<IntakeToken>('POST', ROTATE, {}, { idempotencyKey: crypto.randomUUID() });
  }
}

export const jumble = new Jumble();
