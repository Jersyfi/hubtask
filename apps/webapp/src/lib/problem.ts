// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A problem document, turned into something a person can read and act on.
 *
 * RFC 9457 with this API's four additions (ADR-0025, `api-guidelines.md` §3): `code` is the
 * category, `detail_code` is what actually happened, `params` fills the sentence, `field_errors[]`
 * says which input is wrong, and `request_id` is what a support request is answered by. This
 * module is where those become one sentence, a message per field, and a reference to quote.
 *
 * Three decisions live here rather than in a component.
 *
 * **The specific code wins, if there is a message for it.** `validation_failed` is true and
 * useless; `items.title_too_long` is the same failure said usefully. But a `detail_code` the
 * catalogue has never heard of is worse than the category, so the choice is made by asking the
 * catalogue rather than by preferring blindly.
 *
 * **A field error belongs under its field.** The server sends a `path`; a form that showed the
 * five sentences in one list at the top would make the reader match them to twelve inputs by hand.
 *
 * **The sentence carries the reference only where the reader may need to quote it**: a server
 * fault or no answer, a 403 (the administrator finds it in the audit log), a code this build
 * cannot word. A refusal the app words says what to do next and nothing else; its reference is
 * handed beside it for a fold (user-experience.md §5.8) and kept for *Help › Copy details*.
 */

import type { TransportError } from '@hubtask/sync-engine';

import { formatFileSize } from './i18n/bytes.ts';
import { formatDateTime, formatRelative } from './i18n/datetime.ts';
import type { MessageParams } from './i18n/format.ts';
import type { Messages } from './i18n/messages.ts';
import { rememberReference } from './support.ts';

export interface RenderedProblem {
  /** The one sentence to show. Never empty: every branch below ends in a message. */
  readonly message: string;
  /**
   * The reason without the reference: for a screen that folds the reference behind *Details for
   * support* (`FailureNote`, user-experience.md §5.8) rather than saying it in the sentence.
   */
  readonly sentence?: string;
  /** The catalogue code the sentence was chosen by, for the same fold. */
  readonly code?: string;
  /** Path from `field_errors[]` to the sentence for it, for a form to put beside its inputs. */
  readonly fields: ReadonlyMap<string, string>;
  /**
   * The sentences of field errors that name no field - a step's failing checks - each one, in the
   * server's order: they are about the whole, and dropping them would hide what is still missing.
   */
  readonly wholes?: readonly string[];
  /**
   * The request id, when there is one that is not already in the sentence. Shown where a person
   * can copy it - an internal error without its reference is a support thread nobody can trace.
   */
  readonly reference?: string;
  /** The request id whenever there is one, in the sentence or not: what a copy control copies. */
  readonly requestId?: string;
  /** Whether this is the server's fault. What decides whether a retry is offered as the answer. */
  readonly isServerFault: boolean;
}

/**
 * What a failure that never reached the server says. These are conditions of the client's own
 * making, so they have no server code - and they are codes in the one catalogue rather than
 * sentences written here (ADR-0011).
 */
const KIND_CODES = {
  timeout: 'app.request_timed_out',
  offline: 'app.offline',
  malformed: 'app.answer_unreadable',
} as const;

/**
 * Refusals whose parameters are sizes in bytes: the server's sentence names the unit, so the web
 * app says them in its own words, the sizes written as a file's size is.
 */
const IN_BYTES: Readonly<Record<string, { code: string; params: readonly string[]; over?: readonly [size: string, maximum: string] }>> = {
  // The two sizes lie a few kilobytes apart and read alike at one decimal: the sentence says the
  // limit and the excess, `over`.
  'whiteboards.scene_too_large': { code: 'app.whiteboards.scene_too_large', params: ['maximum', 'size', 'over'], over: ['size', 'maximum'] },
  'media.too_large': { code: 'app.media.too_large', params: ['limit_bytes'] },
  'whiteboards.convert_file_too_large': { code: 'app.whiteboards.convert_file_too_large', params: ['maximum'] },
  'whiteboards.convert_too_large': { code: 'app.whiteboards.convert_too_large', params: ['maximum'] },
};

/** Refusals whose parameters are counts: written as the reader's locale writes numbers (7,412; 7.412). */
const IN_COUNTS: Readonly<Record<string, readonly string[]>> = {
  'whiteboards.convert_too_many_elements': ['found', 'room', 'maximum'],
  'whiteboards.convert_too_many_files': ['found', 'maximum'],
  'whiteboards.convert_too_many_parts': ['maximum'],
  'whiteboards.convert_table_too_large': ['rows', 'cols', 'max_rows', 'max_cols'],
  'media.picture_too_large': ['max_side', 'max_pixels'],
};

/** The refusal's parameters with its excess, `over`, where its entry names one. */
function withExcess(params: Readonly<Record<string, string>> | undefined, detailCode: string | undefined): Readonly<Record<string, string>> | undefined {
  const over = detailCode ? IN_BYTES[detailCode]?.over : undefined;
  if (!over || !params) return params;
  const excess = Number(params[over[0]]) - Number(params[over[1]]);
  return Number.isFinite(excess) && excess > 0 ? { ...params, over: String(excess) } : params;
}

/** The codes to try, most specific first. */
function candidates(error: TransportError): string[] {
  const out: string[] = [];
  const own = error.detailCode ? IN_BYTES[error.detailCode] : undefined;
  if (own) out.push(own.code);
  if (error.detailCode) out.push(error.detailCode);
  if (error.code) {
    // The contract's codes are bare - `validation_failed` - and the catalogue keys them under
    // `errors.`; a code that already carries its group is left alone.
    out.push(error.code.includes('.') ? error.code : `errors.${error.code}`);
  }
  if (error.kind !== 'problem') out.push(KIND_CODES[error.kind]);
  // The floor, and which floor depends on whether there is a reference to quote. `errors.internal`
  // is the server's sentence and it *contains* the request id - offering it without one puts a
  // literal `{request_id}` on the screen, which is what a gateway answering 502 with an empty body
  // does. That case gets a sentence of its own instead.
  out.push(error.requestId ? 'errors.internal' : 'app.something_went_wrong');
  return out;
}

/**
 * The parameters as a reader reads them. A parameter named `*_at` is a moment - a spent AI budget's
 * `renews_at`, a running access's `ends_at` - and a message cannot format one, so it is written in
 * the reader's locale here, before the sentence takes it. A `permission` is named as the role editor
 * names it, a rate limit's `level` by what it guards (user-experience.md §5.8), a product's `option`
 * as the products' settings name it; a key this build has
 * no name for stays as it arrived, which is still truer than nothing.
 */
function readable(params: Readonly<Record<string, string>> | undefined, messages: Messages, bytes: readonly string[] = [], counts: readonly string[] = []): MessageParams {
  const out: Record<string, string | number> = {};
  for (const [name, value] of Object.entries(params ?? {})) {
    out[name] = bytes.includes(name) && Number.isFinite(Number(value)) ? formatFileSize(Number(value), messages.locale, (code, p) => messages.t(code, p))
      : counts.includes(name) && value.trim() !== '' && Number.isFinite(Number(value)) ? Number(value)
      : name.endsWith('_at') ? formatDateTime(value, messages.locale)
      : name === 'permission' ? named(messages, `app.permissions.name.${value.toLowerCase()}`, value)
      : name === 'level' ? named(messages, `app.limit_level.${value}`, value)
      : name === 'option' && params?.['module'] ? named(messages, `app.products.${params['module'].toLowerCase()}.${value}`, value)
      : value;
  }
  return out;
}

/** A conversion's `format` (`DRAWIO`, `XMIND_8`) said by its name, as the import dialog names it. */
function formatNamed(error: TransportError, messages: Messages): { format?: string } {
  const format = error.params?.format;
  if (!format || !error.detailCode?.startsWith('whiteboards.convert_')) return {};
  const code = `app.whiteboards.import_format_${format.toLowerCase()}`;
  return messages.has(code) ? { format: messages.t(code) } : {};
}

function named(messages: Messages, code: string, fallback: string): string {
  return messages.has(code) ? messages.t(code) : fallback;
}

/**
 * When to try again, from `Retry-After`: "in 2 minutes", or "in a moment" for a wait under a minute
 * or none named - a sentence that asks the reader to wait carries `{retry_at}` and must never show it.
 */
function retryAt(error: TransportError, messages: Messages, now: number): string {
  if (error.retryAfterMs === undefined || error.retryAfterMs < 60_000) return messages.t('app.retry_soon');
  return formatRelative(new Date(now + error.retryAfterMs).toISOString(), messages.locale, now);
}

/**
 * Whether the reference belongs in the sentence: a refusal audited as denied (403), a server fault
 * or no answer, or a code this build cannot word - the floor, or the category for a detail code
 * the catalogue does not know.
 */
function quotable(error: TransportError, code: string): boolean {
  if (error.status === 403 || (error.status ?? 0) >= 500 || error.kind !== 'problem') return true;
  if (code === 'errors.internal' || code === 'app.something_went_wrong') return true;
  return error.detailCode !== undefined && error.code !== undefined && code === (error.code.includes('.') ? error.code : `errors.${error.code}`);
}

export function renderProblem(error: TransportError, messages: Messages, now: number = Date.now()): RenderedProblem {
  // Screens hand every caught error here, and one their own code threw is no transport failure:
  // it is said as the floor rather than read for fields it does not have.
  if (!Array.isArray((error as Partial<TransportError> | undefined)?.fieldErrors)) {
    const message = messages.t('app.something_went_wrong');
    return { message, sentence: message, code: 'app.something_went_wrong', fields: new Map(), wholes: [], isServerFault: true };
  }
  // The request id travels as a parameter as well as a field, because `errors.internal` renders it
  // inside its own sentence. Where it does, showing it again beneath would say it twice.
  const params: MessageParams = {
    retry_at: retryAt(error, messages, now),
    ...readable(withExcess(error.params, error.detailCode), messages, (error.detailCode ? IN_BYTES[error.detailCode]?.params : undefined) ?? [], (error.detailCode ? IN_COUNTS[error.detailCode] : undefined) ?? []),
    ...(error.requestId ? { request_id: error.requestId } : {}),
    ...formatNamed(error, messages),
  };

  const code = candidates(error).find((candidate) => messages.has(candidate)) ?? 'errors.internal';
  let message = messages.t(code, params);
  // `errors.internal` says its reference inside its own sentence; the fold says it instead.
  const sentence = code === 'errors.internal' ? messages.t('app.something_went_wrong') : message;
  // Where the reader may need to quote it, the reference is in the sentence, so a screen that
  // cannot fold - a toast - shows it too; elsewhere it is handed beside it as `reference`.
  if (error.requestId && quotable(error, code) && !message.includes(error.requestId)) {
    message = messages.t('app.problem_with_reference', { message, request_id: error.requestId });
  }

  const fields = new Map<string, string>();
  const wholes: string[] = [];
  for (const field of error.fieldErrors) {
    const fieldCode = field.code ?? 'usecase.input_invalid';
    if (!field.path) {
      if (field.code) wholes.push(messages.t(fieldCode, field.params ?? {}));
      continue;
    }
    fields.set(field.path, messages.t(fieldCode, field.params ?? {}));
  }

  const isServerFault = error.kind !== 'problem' || (error.status ?? 0) >= 500;
  // Kept for *Help*'s *Copy details*: the reference a support thread is traced by.
  rememberReference(error.requestId);
  const reference = error.requestId && !message.includes(error.requestId) ? error.requestId : undefined;

  return { message, sentence, code, fields, wholes, reference, requestId: error.requestId, isServerFault };
}

/** A refusal a job ended with: the code and parameters `GET /jobs/{id}` answers. */
export interface Refusal {
  readonly code: string;
  readonly params?: Readonly<Record<string, string>>;
}

/**
 * The sentence of a refusal a job met after it was accepted - a spent AI budget, AI switched off.
 * The same catalogue and the same rule for moments as a refusal on a request, so a budget spent
 * before the job ran reads exactly as one spent before the ask: what is used up, and when it renews.
 */
export function renderRefusal(refusal: Refusal, messages: Messages): string {
  const code = messages.has(refusal.code) ? refusal.code : 'app.something_went_wrong';
  return messages.t(code, readable(refusal.params, messages));
}

/**
 * Whether a read failed because the address names no object: the server's not-found, or a
 * parameter in no id's shape (`request.parameter_invalid`). A screen shows that as "not here",
 * with a way back - never as an answer this build cannot read.
 */
export function isNoSuchObject(error: TransportError): boolean {
  return error.kind === 'problem' && (error.status === 404 || error.detailCode === 'request.parameter_invalid');
}

/**
 * Whether a write failed for want of a connection: the server unreachable, or a write the device
 * keeps no queue for refused (`sync.needs_connection`). A screen that knows what was asked says
 * why in its own words.
 */
export function needsConnection(error: TransportError): boolean {
  return error.kind === 'offline';
}

const OBJECT_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/iu;

/** Whether an address's id has an object id's shape, so a screen need not ask the server first. */
export function isObjectId(id: string): boolean {
  return OBJECT_ID.test(id);
}
