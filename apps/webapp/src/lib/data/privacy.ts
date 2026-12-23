// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A right somebody exercised, as a case with a deadline.
 *
 * The pure half, for the reason `jobs.ts` is separate from its store: what a deadline *is* — past,
 * near, or comfortably away — is arithmetic, and it decides how a row is drawn.
 *
 * **A statutory deadline is a due date.** `data-protection.md` §4 gives thirty days from receipt
 * unless the caller names another, and this reads it exactly the way `lib/data/due.ts` reads an
 * entry's: by comparing instants. Inventing a second reading for it would be inventing a second
 * visual language, which is a design decision nobody took.
 *
 * **An `INSTALLATION` case is listed and never acted on here.** It crosses the tenant boundary,
 * needs the `admin:tenants` scope and is the operator's path (data-protection.md §4, UC-PRV-06):
 * the register shows it, because its deadline is this workspace's to see, and `canAct` keeps every
 * control that moves it off the row. The operator moves it through the API or `hubctl`.
 */

import type {
  ErasureLine,
  DataSubjectRequest,
  DataSubjectRequestExtension,
  DataSubjectRequestExtensionReason,
  DataSubjectRequestKind,
  DataSubjectRequestStatus,
  ErasureKept,
  ErasureMode as ContractErasureMode,
} from '@hubtask/sync-engine';

import { nextDay } from './due.ts';
import { instantOf } from '../i18n/zone.ts';

/** The six rights the contract names. */
export type Kind = DataSubjectRequestKind;

/** Every kind, in the order a picker should offer them. */
export const KINDS: readonly Kind[] = [
  'ACCESS',
  'PORTABILITY',
  'RECTIFICATION',
  'RESTRICTION',
  'OBJECTION',
  'ERASURE',
];

/**
 * The state machine: `RECEIVED → IN_PROGRESS → COMPLETED | REJECTED`, and `BLOCKED` while a case
 * waits for somebody to act on its reason.
 */
export type Status = DataSubjectRequestStatus;

/** What an erasure does to other people's content. The default is the one that preserves it. */
export type ErasureMode = ContractErasureMode;

/** Why a deadline was extended: the two reasons Art. 12(3) names. */
export type ExtensionReason = DataSubjectRequestExtensionReason;

/** Both reasons, in the order the form offers them. */
export const EXTENSION_REASONS: readonly ExtensionReason[] = ['COMPLEXITY', 'NUMBER_OF_REQUESTS'];

/** The kinds whose work produces an archive, and which therefore need a target before they start. */
export function producesArchive(kind: Kind): boolean {
  return kind === 'ACCESS' || kind === 'PORTABILITY';
}

/** One case, as the contract answers it; what each field means is said there. */
export type Request = DataSubjectRequest;

/** A message code and its parameters, which a component renders through `t`. */
export interface KeptPhrase {
  readonly code: string;
  readonly params: Readonly<Record<string, string | number>>;
}

/**
 * What one hold keeps, as a sentence's code and counts (UC-PRV-03 check 11): the confirmation says
 * it before the start, the row after. The scope's word is the caller's, because only it knows the
 * names of hubs and people.
 */
export function keptPartPhrase(part: ErasureKept, scope: string): KeptPhrase {
  return {
    code: part.account ? 'app.privacy.kept_part_account' : 'app.privacy.kept_part',
    params: {
      scope,
      comments: part.comments,
      assignments: part.assignments,
      entries: part.entries,
      intake: part.intake,
    },
  };
}

/**
 * One line of what an erasure does, kind by kind (user-experience.md §5.9): the sentence of its
 * fate, which names the kind and its count. Said before the start, from the eraser's own list.
 */
export function erasureLinePhrase(line: ErasureLine): KeptPhrase {
  return { code: `app.privacy.line_${line.fate.toLowerCase()}`, params: { kind: line.kind, count: line.count ?? 0 } };
}

/**
 * The row's line for a case a hold kept part of: partly completed with how many holds and the legal
 * basis, waiting with why, or the rest erased - and nothing where no hold kept anything (P-11).
 */
export function keptPhrase(request: Request, words: Wording): KeptPhrase | undefined {
  const parts = request.kept ?? [];
  if (parts.length === 0) return undefined;
  const pending = parts.filter((part) => !part.erased_at);
  if (pending.length === 0) {
    const last = parts.map((part) => part.erased_at ?? '').sort().at(-1) ?? '';
    return { code: 'app.privacy.kept_rest_erased', params: { at: last } };
  }
  const blocked = pending.find((part) => part.blocked);
  if (blocked?.blocked?.code === 'privacy.erasure_blocked_by_integration') {
    return { code: 'app.privacy.kept_waits_integration', params: { list: integrationList(blocked.blocked.params, words) } };
  }
  if (blocked?.blocked?.code === 'memberships.last_owner') {
    return { code: 'app.privacy.kept_waits_owner', params: { holds: pending.length } };
  }
  if (blocked?.blocked) {
    return { code: 'app.privacy.kept_waits', params: { holds: pending.length, rules: blocked.blocked.params?.rules ?? '' } };
  }
  return { code: 'app.privacy.kept_partly', params: { holds: pending.length } };
}

/**
 * How a deadline stands, in the product's own three states.
 *
 * The same three `DueMark` draws, and for the same reason: a reader who has learned what an overdue
 * task looks like has already learned what an overdue case looks like.
 */
export type Standing = 'overdue' | 'soon' | 'ahead';

/**
 * How near counts as near: seven days, the moment the installation's deadline watch starts warning
 * (alert A-19, `WarningWindow` in the server's privacy service). The register and the alert say
 * *owed soon* at the same moment (UC-PRV-01 check 5); two windows would be two answers to one
 * question.
 */
export const SOON_MS = 7 * 24 * 60 * 60 * 1000;

/** Where a case's deadline stands at a given moment. A closed case has no standing to report. */
export function standingOf(request: Request, now: number): Standing | undefined {
  if (request.status === 'COMPLETED' || request.status === 'REJECTED') return undefined;
  const due = new Date(request.due_at).getTime();
  if (!Number.isFinite(due)) return undefined;
  if (due <= now) return 'overdue';
  return due - now <= SOON_MS ? 'soon' : 'ahead';
}

/**
 * The cases in the order the list has to be in: closest to its deadline first.
 *
 * The deadline is the column that matters, and a list ordered by anything else would put the case
 * somebody has two days for underneath the one they have three weeks for. Closed cases go last,
 * whatever their deadline was: a deadline that has been answered is not a deadline any more.
 */
export function byDeadline(requests: readonly Request[]): readonly Request[] {
  const closed = (request: Request) =>
    request.status === 'COMPLETED' || request.status === 'REJECTED';
  return [...requests].sort((left, right) => {
    if (closed(left) !== closed(right)) return closed(left) ? 1 : -1;
    return new Date(left.due_at).getTime() - new Date(right.due_at).getTime();
  });
}

/** A message code and its parameters: a sentence the view renders without composing it. */
export interface Phrase {
  readonly code: string;
  readonly params: Readonly<Record<string, string>>;
}

/**
 * What the reader holds on the workspace, as the server asks it of a case's steps: `MANAGE_MEMBERS`
 * for every step, the owner's `DELETE_CONTAINER` for starting an erasure (data-protection.md §4).
 * A prediction from the manifest; the server decides (rule 2).
 */
export interface Reader {
  readonly mayManage: boolean;
  readonly mayDestroy: boolean;
}

/**
 * Whether the row offers any control that moves the case: start, complete, refuse, the erasure
 * mode, the extension. Not on an installation-wide case, which is the operator's (UC-PRV-06/6):
 * a control the server refuses without `admin:tenants` is a control that cannot succeed (P-05).
 * Nor for a reader without `MANAGE_MEMBERS`, for the same reason.
 */
export function canAct(request: Request, reader: Reader): boolean {
  return reader.mayManage && request.scope !== 'INSTALLATION';
}

/**
 * Whether the row offers *Start answering it* (P-05). Starting an erasure destroys work that belongs
 * to the workspace as much as to the person, so the server asks the owner's `DELETE_CONTAINER` for
 * it (data-protection.md §4) - and a reader without it is not offered a start that is refused.
 */
export function canStart(request: Request, reader: Reader): boolean {
  return canAct(request, reader) && request.status === 'RECEIVED' && (request.kind !== 'ERASURE' || reader.mayDestroy);
}

/**
 * Whether starting this case asks for a confirmation first: an erasure does (P-04, UC-PRV-03
 * check 8) - it is the one start that cannot be undone.
 */
export function confirmsStart(request: Request): boolean {
  return request.kind === 'ERASURE';
}

/**
 * Whether the row offers *Extend the deadline* (P-05: only where it can succeed).
 *
 * The server says when: `extendable_until` is answered while the case is open, not yet extended
 * and before its deadline. And only where the row may act at all.
 */
export function canExtend(request: Request, reader: Reader): boolean {
  return canAct(request, reader) && typeof request.extendable_until === 'string' &&
    request.extendable_until !== '';
}

/**
 * The row's deadline line. An extended case names both dates, the one in force and the one it
 * replaced, so nobody reads the extension as the deadline the case always had (P-11).
 */
export function deadlinePhrase(request: Request, format: (iso: string) => string): Phrase {
  if (request.original_due_at) {
    return {
      code: 'app.privacy.due_extended',
      params: { at: format(request.due_at), original: format(request.original_due_at) },
    };
  }
  return { code: 'app.privacy.due', params: { at: format(request.due_at) } };
}

/** Why the deadline was extended, as a sentence, with the day the person was told (P-12). */
export function extensionPhrase(
  request: Request,
  formatDay: (day: string) => string,
): Phrase | undefined {
  if (!request.extension_reason || !request.informed_on) return undefined;
  return {
    code: `app.privacy.extended_${request.extension_reason.toLowerCase()}`,
    params: { informed: formatDay(request.informed_on) },
  };
}

/** What the form sends: three facts, each required, both days as YYYY-MM-DD. */
export type Extension = DataSubjectRequestExtension;

const DAY = /^\d{4}-\d{2}-\d{2}$/;

/**
 * The form's payload, or nothing while one of the three facts is missing.
 *
 * Only the shape is checked here. Whether the day lies inside the bound, or the informed day
 * between receipt and today, is the server's to say in the workspace's own zone, and the screen
 * renders its refusal rather than guessing at it.
 */
export function extensionPayload(draft: {
  dueOn: string;
  reason: string;
  informedOn: string;
}): Extension | undefined {
  const dueOn = draft.dueOn.trim();
  const informedOn = draft.informedOn.trim();
  if (!DAY.test(dueOn) || !DAY.test(informedOn)) return undefined;
  if (!EXTENSION_REASONS.includes(draft.reason as ExtensionReason)) return undefined;
  return { due_on: dueOn, reason: draft.reason as ExtensionReason, informed_on: informedOn };
}

/**
 * A deadline named as a day, as the instant the contract takes: the last second of that day in the
 * workspace's zone (UC-PRV-01 checks 2 and 6). The workspace's, not the reader's: a case is owed
 * by the workspace, and an administrator travelling does not move it. Undefined for a day that is
 * not one.
 */
export function deadlineOfDay(day: string, zone: string): string | undefined {
  if (!DAY.test(day.trim())) return undefined;
  const midnight = instantOf(nextDay(day.trim()), '00:00', zone);
  if (midnight === undefined) return undefined;
  return new Date(Date.parse(midnight) - 1000).toISOString();
}

/**
 * The day of receipt as the record form sends it (UC-PRV-01 check 2): nothing when the field is
 * empty, which the server reads as today in the workspace's zone, and nothing for a day that is not
 * one or lies after `today` - the form's own bound, which the server holds too.
 */
export function receiptOf(day: string, today: string): { received_on?: string } {
  const trimmed = day.trim();
  if (!DAY.test(trimmed) || trimmed > today) return {};
  return { received_on: trimmed };
}

/**
 * The earliest deadline the form offers: the day of receipt, or today when none was named. A
 * deadline that has passed is recorded and overdue; one before the request arrived is refused.
 */
export function earliestDeadline(receivedOn: string, today: string): string {
  return DAY.test(receivedOn.trim()) ? receivedOn.trim() : today;
}

/** Why a case waits, as the contract answers it: a code and its counts, written as strings. */
export type Refusal = NonNullable<Request['refusal']>;

/** The state filter once the list's scope changes: a closed state is cleared with the closed cases. */
export function stateFilterFor(state: string, includeClosed: boolean): string {
  return includeClosed || (state !== 'COMPLETED' && state !== 'REJECTED') ? state : '';
}

/**
 * Whether a case is still owed: recorded, being answered, or waiting for somebody to act on its
 * reason. A waiting case is open: its deadline still runs (UC-PRV-01 check 4).
 */
export function isOpen(request: Request): boolean {
  return request.status === 'RECEIVED' || request.status === 'IN_PROGRESS' || request.status === 'BLOCKED';
}

/** How a phrase's parts are said: the catalogue, and the reader's language's way of listing. */
export interface Wording {
  readonly t: (code: string, params?: Record<string, string | number>) => string;
  readonly list: (parts: readonly string[]) => string;
}

/** The integrations a refusal counts, each with the words of its kind. */
const INTEGRATIONS: readonly (readonly [string, string])[] = [
  ['connectors', 'app.privacy.integration_connectors'],
  ['hooks', 'app.privacy.integration_hooks'],
  ['agents', 'app.privacy.integration_agents'],
];

/** A count a refusal carries as a string, read as a number; nothing readable counts as none. */
function countOf(params: Readonly<Record<string, string>> | undefined, key: string): number {
  const count = Number(params?.[key] ?? 0);
  return Number.isInteger(count) && count > 0 ? count : 0;
}

/** The integrations that still act as the person, only the kinds with a count above zero. */
export function integrationList(params: Readonly<Record<string, string>> | undefined, words: Wording): string {
  return words.list(INTEGRATIONS.flatMap(([key, code]) => {
    const count = countOf(params, key);
    return count > 0 ? [words.t(code, { count })] : [];
  }));
}

/**
 * Why a case waits, as a sentence's code and parameters: one per reason the server sets. A code
 * this build has no sentence for answers nothing, and the caller words it as any refusal.
 */
export function refusalPhrase(refusal: Refusal, words: Wording): KeptPhrase | undefined {
  switch (refusal.code) {
    case 'privacy.erasure_blocked_by_rule':
      return { code: 'app.privacy.blocked_rule', params: { rules: countOf(refusal.params, 'rules') } };
    case 'privacy.erasure_blocked_by_integration':
      return { code: 'app.privacy.blocked_integration', params: { list: integrationList(refusal.params, words) } };
    case 'memberships.last_owner':
      return { code: 'app.privacy.blocked_owner', params: {} };
    case 'privacy.erasure_gave_up':
      return { code: 'app.privacy.blocked_gave_up', params: { attempts: countOf(refusal.params, 'attempts') } };
    case 'privacy.export_gave_up':
      return { code: 'app.privacy.blocked_export_gave_up', params: { attempts: countOf(refusal.params, 'attempts') } };
    default:
      return undefined;
  }
}

/**
 * Whether a waiting case offers *Start again*: where its first start would be offered, so an
 * erasure asks for the owner's line again (data-protection.md §4).
 */
export function canRestart(request: Request, reader: Reader): boolean {
  return canAct(request, reader) && request.status === 'BLOCKED' && (request.kind !== 'ERASURE' || reader.mayDestroy);
}
