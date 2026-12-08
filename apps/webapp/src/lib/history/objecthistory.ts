// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The history of an object that keeps none of its own - a goal, a dashboard, a sprint, a release,
 * a time record, a post's settings (concept §7.3, *History* a base function of every object) - in
 * the reader's words.
 *
 * The server reads it from the audit trail and sends the act's code and the fields it moved, a
 * sensitive one (a name, a description) only as *changed*. This module names the act, each field
 * and each value: a status, a state or a unit by its word, a day as the reader writes it, another
 * object by the name the caller knows. A key or an identifier never reaches the reader: a code
 * this client does not know reads as a change, a value nobody can name as out of view.
 */

import type { ActivityStep } from '@hubtask/design-system/components';
import type { ActivityEntry, ObjectHistoryStep } from '@hubtask/sync-engine';

import { actorCodes, sentenceCode } from '../data/activity.ts';
import { minutesText } from '../data/time.ts';
import { formatDateTime, formatDay, formatPlainDay } from '../i18n/datetime.ts';
import type { Messages } from '../i18n/messages.ts';

/** The kinds whose history this module draws. */
export type HistoryKind = 'goal' | 'dashboard' | 'sprint' | 'release' | 'time_record' | 'post';

const PATHS: Record<HistoryKind, string> = {
  goal: 'goals',
  dashboard: 'dashboards',
  sprint: 'sprints',
  release: 'releases',
  time_record: 'time-records',
  post: 'posts',
};

/** The history's operation for one object (`listGoalHistory` and its five siblings). */
export function historyPath(kind: HistoryKind, id: string): string {
  return `/${PATHS[kind]}/${id}/history`;
}

/**
 * How a value is written. `figure` is a number a step reports rather than sets (the entries a
 * sprint started with), so it stands alone where another value reads "set to".
 */
type ValueKind = 'day' | 'instant' | 'moment' | 'figure' | 'minutes' | 'confidence' | 'yes_no' | 'enum' | 'reference' | 'text';

interface FieldShape {
  readonly word: string;
  readonly value: ValueKind;
  /** An enum's word is this prefix and the value. */
  readonly words?: string;
}

/** Every field the six histories record, with its word and how its value is written. */
export const HISTORY_FIELDS: Readonly<Record<string, FieldShape>> = {
  name: { word: 'app.history.field.name', value: 'text' },
  goal: { word: 'app.history.field.goal', value: 'text' },
  description: { word: 'app.history.field.description', value: 'text' },
  collection_id: { word: 'app.history.field.collection_id', value: 'reference' },
  hub_id: { word: 'app.history.field.hub_id', value: 'reference' },
  start_on: { word: 'app.history.field.start_on', value: 'day' },
  end_on: { word: 'app.history.field.end_on', value: 'day' },
  unit: { word: 'app.history.field.unit', value: 'enum', words: 'app.sprints.unit_' },
  entries: { word: 'app.history.field.entries', value: 'figure' },
  committed_count: { word: 'app.history.field.committed_count', value: 'figure' },
  committed_value: { word: 'app.history.field.committed_value', value: 'figure' },
  completed_count: { word: 'app.history.field.completed_count', value: 'figure' },
  completed_value: { word: 'app.history.field.completed_value', value: 'figure' },
  carried: { word: 'app.history.field.carried', value: 'figure' },
  returned: { word: 'app.history.field.returned', value: 'figure' },
  release_on: { word: 'app.history.field.release_on', value: 'day' },
  state: { word: 'app.history.field.state', value: 'enum', words: 'app.releases.badge_' },
  open_entries: { word: 'app.history.field.open_entries', value: 'figure' },
  carry_to: { word: 'app.history.field.carry_to', value: 'reference' },
  notes_page_id: { word: 'app.history.field.notes_page_id', value: 'reference' },
  status: { word: 'app.history.field.status', value: 'enum', words: 'app.goals.status_' },
  confidence: { word: 'app.history.field.confidence', value: 'confidence' },
  source: { word: 'app.history.field.source', value: 'reference' },
  day: { word: 'app.history.field.day', value: 'day' },
  minutes: { word: 'app.history.field.minutes', value: 'minutes' },
  work_type: { word: 'app.history.field.work_type', value: 'reference' },
  billable: { word: 'app.history.field.billable', value: 'yes_no' },
  entry_id: { word: 'app.history.field.entry_id', value: 'reference' },
  corrects: { word: 'app.history.field.corrects', value: 'reference' },
  publish_at: { word: 'app.history.field.publish_at', value: 'instant' },
  audience: { word: 'app.history.field.audience', value: 'enum', words: 'app.history.audience_' },
  featured_until: { word: 'app.history.field.featured_until', value: 'moment' },
  confirm_by: { word: 'app.history.field.confirm_by', value: 'moment' },
};

interface ActShape {
  /** The sentence, `{actor}` in it; its `_you` form where the reader acted. */
  readonly sentence: string;
  /** The field whose figure the sentence names as `{count}`, so it is not listed again. */
  readonly counts?: string;
  /** The sentence is the whole step: to the trash and back names no field. */
  readonly isWhole?: boolean;
}

/** Every act the six histories hold, by the trail's code. */
export const HISTORY_ACTS: Readonly<Record<string, ActShape>> = {
  'goal.created': { sentence: 'app.history.goal_created' },
  'goal.copied': { sentence: 'app.history.goal_copied' },
  'goal.updated': { sentence: 'app.history.goal_updated' },
  'goal.deleted': { sentence: 'app.history.goal_deleted', isWhole: true },
  'goal.restored': { sentence: 'app.history.goal_restored', isWhole: true },
  'goal.entries_linked': { sentence: 'app.history.goal_entries_linked' },
  'goal.entry_unlinked': { sentence: 'app.history.goal_entry_unlinked' },
  'goal.checked_in': { sentence: 'app.history.goal_checked_in' },
  'dashboard.created': { sentence: 'app.history.dashboard_created' },
  'dashboard.updated': { sentence: 'app.history.dashboard_updated' },
  'dashboard.deleted': { sentence: 'app.history.dashboard_deleted', isWhole: true },
  'dashboard.restored': { sentence: 'app.history.dashboard_restored', isWhole: true },
  'sprint.created': { sentence: 'app.history.sprint_created' },
  'sprint.updated': { sentence: 'app.history.sprint_updated' },
  'sprint.deleted': { sentence: 'app.history.sprint_deleted', isWhole: true },
  'sprint.restored': { sentence: 'app.history.sprint_restored', isWhole: true },
  'sprint.started': { sentence: 'app.history.sprint_started' },
  'sprint.closed': { sentence: 'app.history.sprint_closed' },
  'sprint.entries_added': { sentence: 'app.history.sprint_entries_added', counts: 'entries' },
  'sprint.entries_removed': { sentence: 'app.history.sprint_entries_removed', counts: 'entries' },
  'release.created': { sentence: 'app.history.release_created' },
  'release.updated': { sentence: 'app.history.release_updated' },
  'release.deleted': { sentence: 'app.history.release_deleted', isWhole: true },
  'release.restored': { sentence: 'app.history.release_restored', isWhole: true },
  'release.published': { sentence: 'app.history.release_published' },
  'release.entries_added': { sentence: 'app.history.release_entries_added', counts: 'entries' },
  'release.entries_removed': { sentence: 'app.history.release_entries_removed', counts: 'entries' },
  'time_record.logged': { sentence: 'app.history.time_record_logged' },
  'time_record.updated': { sentence: 'app.history.time_record_updated' },
  'time_record.deleted': { sentence: 'app.history.time_record_deleted', isWhole: true },
  'time_record.restored': { sentence: 'app.history.time_record_restored', isWhole: true },
  'time_record.corrected': { sentence: 'app.history.time_record_corrected' },
  'post.created': { sentence: 'app.history.post_created' },
  'post.changed': { sentence: 'app.history.post_changed' },
  'post.published': { sentence: 'app.history.post_published' },
};

/** What the history's panel knows besides the catalogue. */
export interface HistoryWords {
  readonly messages: Messages;
  /** The reader's own account: their steps read "You". */
  readonly selfId?: string;
  /** A person's name, where it has arrived. */
  readonly personOf: (id: string) => string | undefined;
  /** Another object's name as the screen knows it: a hub, a collection, a kind of work, an entry. */
  readonly nameOf: (field: string, value: string) => string | undefined;
}

const NO_ID = /^0{8}-0{4}-0{4}-0{4}-0{12}$/;

/** A value as the trail keeps it, or nothing: empty, null and the zero identifier say "none". */
function textOf(value: unknown): string | undefined {
  if (typeof value === 'number' || typeof value === 'boolean') return String(value);
  if (typeof value !== 'string' || value === '' || NO_ID.test(value)) return undefined;
  return value;
}

function valueWords(field: string, value: string, words: HistoryWords): string {
  const { messages } = words;
  const shape = HISTORY_FIELDS[field];
  const known = words.nameOf(field, value);
  if (known !== undefined) return known;
  switch (shape?.value) {
    case 'day': return formatPlainDay(value, messages.locale);
    case 'instant': return formatDateTime(value, messages.locale);
    case 'moment': return formatDay(value, messages.locale);
    case 'figure': return Number.isFinite(Number(value)) ? new Intl.NumberFormat(messages.locale).format(Number(value)) : value;
    case 'minutes': return Number.isFinite(Number(value)) ? minutesText(Number(value)) : value;
    case 'confidence': return messages.t('app.goals.confidence_of', { value });
    case 'yes_no': return messages.t(value === 'true' ? 'app.history.yes' : 'app.history.no');
    case 'enum': return messages.t(`${shape.words ?? ''}${value}`);
    case 'reference': return messages.t('app.history.out_of_view');
    default: return value;
  }
}

/** One step of an object's history, in the reader's words. */
export function historyStep(step: ObjectHistoryStep, words: HistoryWords): ActivityStep {
  const { messages } = words;
  const act = HISTORY_ACTS[step.action];
  const who = actorCodes(step as unknown as ActivityEntry, words.selfId).find((code) => messages.has(code));
  const isReader = who === 'app.activity.actor_you';
  const actor = isReader ? messages.t('app.activity.actor_you') : (step.actor.id ? words.personOf(step.actor.id) : undefined) ?? messages.t(who ?? 'app.activity.actor_someone');
  const counted = act?.counts ? textOf(step.changes.find((each) => each.field === act.counts)?.to) : undefined;
  const code = act?.sentence ?? 'app.history.acted';
  const sentence = messages.t(sentenceCode(code, isReader, (each) => messages.has(each)), { actor, count: counted ?? '0' });

  const changes = act?.isWhole ? [] : step.changes.flatMap((change) => {
    if (change.field === act?.counts) return [];
    const from = textOf(change.from);
    const to = textOf(change.to);
    if (!change.changed && from === undefined && to === undefined) return [];
    const shape = HISTORY_FIELDS[change.field];
    const field = messages.t(shape?.word ?? `app.history.field.${change.field}`);
    const fromWords = from === undefined ? undefined : valueWords(change.field, from, words);
    const toWords = to === undefined ? undefined : valueWords(change.field, to, words);
    const detail = change.changed ? messages.t('app.activity.changed')
      : fromWords && toWords ? messages.t('app.activity.from_to', { from: fromWords, to: toWords })
        : toWords ? (shape?.value === 'figure' ? toWords : messages.t('app.activity.set_to', { to: toWords }))
          : messages.t('app.activity.cleared_from', { from: fromWords ?? '' });
    return [{ field, detail }];
  });

  return { id: step.id, sentence, when: formatDateTime(step.occurred_at, messages.locale), at: step.occurred_at, changes };
}

/** The people a page of steps names, each once: what the panel asks the accounts for. */
export function peopleOf(steps: readonly ObjectHistoryStep[]): readonly string[] {
  return [...new Set(steps.flatMap((step) => (step.actor.type === 'USER' && step.actor.id ? [step.actor.id] : [])))];
}
