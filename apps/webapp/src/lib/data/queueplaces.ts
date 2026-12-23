// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Where each entity a change can be queued for is shown (offline-sync.md §4.4, user-experience.md
 * §5.11): the replica's collection its name is read from, and the screen a queued or refused
 * change of it opens. A `Record` over every queueable entity, so a new one does not typecheck
 * until it has its place; its words are `app.sync.what.entity.<entity>.write` and `.delete`.
 */

import type { RefusedField, RejectedMutation, VocabularyEntity } from '@hubtask/sync-engine';

export interface EntityPlace {
  /** The replica's collection the entity's name is read from; none for one shown by its entry. */
  readonly collection?: string;
  /** The screen it opens; `undefined` for a link, which opens the entry it is drawn from. */
  readonly href?: string;
}

export const ENTITY_PLACES: Readonly<Record<VocabularyEntity, EntityPlace>> = {
  entry_type: { collection: 'entry_types', href: '/administration/types' },
  link_type: { collection: 'link_types', href: '/administration/link-types' },
  workflow: { collection: 'workflows', href: '/administration/workflows' },
  custom_role: { collection: 'custom_roles', href: '/administration/people?tab=permissions' },
  entry_link: {},
  time_timer: { href: '/time' },
  time_record: { href: '/time' },
};

/** Where a moved page, board or container is read from and opened (§4.2's hierarchy row). */
export interface MovedPlace {
  readonly collection: string;
  readonly nameOf: (document: Readonly<Record<string, unknown>>) => string | undefined;
  readonly hrefOf: (id: string, document: Readonly<Record<string, unknown>>) => string;
}

const text = (value: unknown): string | undefined => (typeof value === 'string' ? value : undefined);

/** The three place kinds; their words are `app.sync.what.<kind>`. */
export const PLACE_KINDS: Readonly<Record<'PAGE_MOVE' | 'WHITEBOARD_MOVE' | 'CONTAINER_REORDER', MovedPlace>> = {
  PAGE_MOVE: { collection: 'pages', nameOf: (row) => text(row.title), hrefOf: (id) => `/pages/${id}` },
  WHITEBOARD_MOVE: { collection: 'whiteboards', nameOf: (row) => text(row.title), hrefOf: (id) => `/whiteboards/${id}` },
  CONTAINER_REORDER: {
    collection: 'containers',
    nameOf: (row) => text(row.name),
    hrefOf: (id, row) => `/${row.type === 'HUB' ? 'hubs' : 'collections'}/${id}`,
  },
};

const isPlaceKind = (kind: string): boolean => Object.hasOwn(PLACE_KINDS, kind);

/**
 * Whether a refused change opens as a draft: one that kept its mutation and whose subject the copy
 * holds (`href`), never a move - it carries no text to edit, and sent again it would be refused for
 * the same reason (the scene `sync-queue-panel` offers only *Dismiss*).
 */
export function opensAsDraft(record: Pick<RejectedMutation, 'kind' | 'mutation'>, href: string): boolean {
  return Boolean(record.mutation) && href !== '' && !isPlaceKind(record.kind);
}

/** A captured file refused with its bytes kept (the workspace's storage full): sent again, not drafted. */
export function sendsFileAgain(record: Pick<RejectedMutation, 'kind' | 'file'>): boolean {
  return record.kind === 'ATTACHMENT_CAPTURE' && record.file !== undefined;
}

/**
 * What the panel offers on a refused change (scene `sync-queue-panel`): a file kept for a full
 * workspace is sent again or dismissed, which deletes it from the device; a change that opens as a
 * draft is resolved there; any other is dismissed.
 */
export function refusalActs(
  record: Pick<RejectedMutation, 'kind' | 'file' | 'mutation'>,
  href: string,
): { resolve?: 'send_again' | 'open_as_draft'; dismiss: boolean } {
  if (sendsFileAgain(record)) return { resolve: 'send_again', dismiss: true };
  if (opensAsDraft(record, href)) return { resolve: 'open_as_draft', dismiss: false };
  return { dismiss: true };
}

/** What the panel's row of a refused change is given: its resolve, and whether *Dismiss* stands beside it. */
export interface RefusedRowActs {
  readonly resolveLabel?: string;
  readonly onResolve?: () => void;
  readonly isResolving?: boolean;
  readonly dismissible?: boolean;
  readonly dismissDisabledReason?: string;
}

/**
 * The row's acts from `refusalActs`: a kept file being sent again cannot be dismissed meanwhile,
 * as its capture is already under way.
 */
export function refusedRowActs(
  acts: ReturnType<typeof refusalActs>,
  isSending: boolean,
  words: { readonly sendAgain: string; readonly openAsDraft: string; readonly dismissWhileSending: string },
  on: { readonly sendAgain: () => void; readonly openAsDraft: () => void },
): RefusedRowActs {
  if (acts.resolve === 'send_again') {
    return {
      resolveLabel: words.sendAgain, onResolve: on.sendAgain, isResolving: isSending, dismissible: acts.dismiss,
      ...(isSending ? { dismissDisabledReason: words.dismissWhileSending } : {}),
    };
  }
  if (acts.resolve === 'open_as_draft') return { resolveLabel: words.openAsDraft, onResolve: on.openAsDraft, dismissible: acts.dismiss };
  return {};
}

/**
 * The words of a refused file, which say whether it is still on this device: only a refusal for
 * the workspace's storage keeps the bytes, and one recorded before that kept nothing. Any other
 * refused file is gone, so its words never say "kept"; an attachment refused after its upload too,
 * since the upload took its bytes. `reason` is the server's own code where the catalogue words it
 * (`known`). Undefined for a change that is not a file.
 */
export function fileRefusalWords(
  record: Pick<RejectedMutation, 'kind' | 'messageCode' | 'file'> & { readonly mutation?: { readonly set?: string | null } },
  known: (code: string) => boolean,
): { code: string; reason?: string } | undefined {
  if (record.kind === 'SET_ADD' && record.mutation?.set === 'attachments') return { code: 'app.sync.refused.file_other' };
  if (record.kind !== 'ATTACHMENT_CAPTURE') return undefined;
  if (record.messageCode === 'capacity.media_bytes') {
    return { code: record.file ? 'app.sync.refused.media_bytes' : 'app.sync.refused.media_bytes_lost' };
  }
  if (record.messageCode && known(record.messageCode)) return { code: 'app.sync.refused.file_named', reason: record.messageCode };
  return { code: 'app.sync.refused.file_other' };
}

/**
 * The sentence for a move an older server refused as an unknown kind during a rolling update, not
 * the wire name of the kind. Not `app.nav.move_offline`: the person is online when it arrives.
 */
export function placeRefusalCode(kind: string, code: string): string | undefined {
  return isPlaceKind(kind) && code === 'sync.kind_unknown' ? 'app.nav.move_server_behind' : undefined;
}

/** What `refusedMovesToSay` reads of a listed refusal. */
interface SaidRefusal {
  readonly id: string;
  readonly reason: string;
  readonly record: { readonly kind: string; readonly at: number };
}

/**
 * The refused moves to say now and the one sentence that says them: each once, and only one
 * refused at or after `since`. One sentence, since the announcer reads only the last of several
 * said in one turn.
 */
export function refusedMovesToSay(
  refused: readonly SaidRefusal[],
  said: ReadonlySet<string>,
  since: number,
): { ids: string[]; sentence: string } {
  const due = refused.filter((change) => !said.has(change.id) && isPlaceKind(change.record.kind) && change.record.at >= since);
  return { ids: due.map((change) => change.id), sentence: due.map((change) => change.reason).join(' ') };
}

/** Every queueable entity, for the catalogue's test and nothing else. */
export const QUEUEABLE_ENTITIES = Object.keys(ENTITY_PLACES) as VocabularyEntity[];

/** The fields of a refused change a person can edit in its draft: its text, by field. */
export function draftFields(local: unknown): Record<string, string> {
  if (!local || typeof local !== 'object' || Array.isArray(local)) return {};
  const fields: Record<string, string> = {};
  for (const [field, value] of Object.entries(local as Record<string, unknown>)) {
    if (typeof value === 'string' && ['title', 'notes', 'note', 'name', 'description', 'body'].includes(field)) fields[field] = value;
  }
  return fields;
}

/** One draft field's reason, as a message code and its values. */
export interface FieldRefusal {
  readonly code: string;
  readonly params: Readonly<Record<string, string>>;
}

/**
 * The draft fields a refusal names, keyed by field: a JSON Pointer of one segment (`/title`) is a
 * field of the change's values; a deeper or empty one is about something a draft does not show and
 * stays with the refusal's own reason.
 */
export function fieldRefusals(fields: readonly RefusedField[] | undefined): Record<string, FieldRefusal> {
  const refusals: Record<string, FieldRefusal> = {};
  for (const field of fields ?? []) {
    const segments = field.path.split('/');
    if (segments.length !== 2 || segments[0] !== '' || segments[1] === '') continue;
    const name = segments[1]!.replaceAll('~1', '/').replaceAll('~0', '~');
    refusals[name] ??= { code: field.code, params: field.params ?? {} };
  }
  return refusals;
}
