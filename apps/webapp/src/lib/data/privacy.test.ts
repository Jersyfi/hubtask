// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The deadline, which is the column that matters, and the ordering that follows from it.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

import { format } from '../i18n/format.ts';

import {
  byDeadline,
  canAct,
  canExtend,
  canRestart,
  canStart,
  confirmsStart,
  deadlineOfDay,
  deadlinePhrase,
  earliestDeadline,
  receiptOf,
  extensionPayload,
  extensionPhrase,
  erasureLinePhrase,
  keptPartPhrase,
  integrationList,
  isOpen,
  keptPhrase,
  producesArchive,
  refusalPhrase,
  standingOf,
  stateFilterFor,
  KINDS,
  SOON_MS,
  type Request,
  type Wording,
} from './privacy.ts';

/** Words that name their code, for the tests that read only which sentence is chosen. */
const WORDS: Wording = { t: (code) => code, list: (parts) => parts.join(', ') };

const NOW = Date.UTC(2026, 8, 11, 12, 0, 0);

function aCase(over: Partial<Request> = {}): Request {
  return {
    id: 'r1',
    kind: 'ACCESS',
    status: 'RECEIVED',
    received_at: new Date(NOW).toISOString(),
    due_at: new Date(NOW + 30 * 24 * 3600 * 1000).toISOString(),
    ...over,
  };
}

const MANAGER = { mayManage: true, mayDestroy: false } as const;
const OWNER = { mayManage: true, mayDestroy: true } as const;

// UC-PRV-01 check 4: the register marks overdue cases and lists open ones soonest deadline first.
test('a deadline that has passed is overdue', () => {
  const standing = standingOf(aCase({ due_at: new Date(NOW - 1000).toISOString() }), NOW);
  assert.equal(standing, 'overdue');
});

test('the moment the deadline falls is already overdue', () => {
  // A statutory period is answered *by* the date, so the instant itself is not still ahead.
  assert.equal(standingOf(aCase({ due_at: new Date(NOW).toISOString() }), NOW), 'overdue');
});

test('a deadline inside the near window is near, and one beyond it is not', () => {
  assert.equal(standingOf(aCase({ due_at: new Date(NOW + SOON_MS - 1).toISOString() }), NOW), 'soon');
  assert.equal(standingOf(aCase({ due_at: new Date(NOW + SOON_MS + 1).toISOString() }), NOW), 'ahead');
});

test('a case that is closed reports no standing', () => {
  // A deadline that has been answered is not a deadline. An overdue mark on a completed case would
  // be the list telling somebody to act on something that is finished.
  for (const status of ['COMPLETED', 'REJECTED'] as const) {
    const closed = aCase({ status, due_at: new Date(NOW - 90 * 24 * 3600 * 1000).toISOString() });
    assert.equal(standingOf(closed, NOW), undefined, status);
  }
});

test('a deadline nobody can read reports no standing rather than "overdue"', () => {
  assert.equal(standingOf(aCase({ due_at: 'not a date' }), NOW), undefined);
});

// UC-PRV-01 check 4.
test('the list is ordered by what is closest to its deadline', () => {
  const far = aCase({ id: 'far', due_at: new Date(NOW + 20 * 24 * 3600 * 1000).toISOString() });
  const near = aCase({ id: 'near', due_at: new Date(NOW + 1 * 24 * 3600 * 1000).toISOString() });
  const past = aCase({ id: 'past', due_at: new Date(NOW - 5 * 24 * 3600 * 1000).toISOString() });
  assert.deepEqual(byDeadline([far, near, past]).map((each) => each.id), ['past', 'near', 'far']);
});

test('closed cases go last, whatever their deadline was', () => {
  const done = aCase({
    id: 'done',
    status: 'COMPLETED',
    due_at: new Date(NOW - 90 * 24 * 3600 * 1000).toISOString(),
  });
  const open = aCase({ id: 'open', due_at: new Date(NOW + 25 * 24 * 3600 * 1000).toISOString() });
  assert.deepEqual(byDeadline([done, open]).map((each) => each.id), ['open', 'done']);
});

test('ordering does not disturb the list it was given', () => {
  const cases = [aCase({ id: 'b', due_at: new Date(NOW + 2000).toISOString() }), aCase({ id: 'a' })];
  byDeadline(cases);
  assert.deepEqual(cases.map((each) => each.id), ['b', 'a']);
});

test('the two kinds that produce an archive are the two that need a target', () => {
  assert.ok(producesArchive('ACCESS'));
  assert.ok(producesArchive('PORTABILITY'));
  for (const kind of ['ERASURE', 'RESTRICTION', 'OBJECTION', 'RECTIFICATION'] as const) {
    assert.ok(!producesArchive(kind), kind);
  }
});

test('every kind the contract names is offered, and erasure is last', () => {
  assert.equal(KINDS.length, 6);
  assert.equal(KINDS.at(-1), 'ERASURE', 'the one that removes things is not the first choice');
});

// The extension (UC-PRV-01 checks 9 and 10): offered where the server says it can succeed, both
// dates on the row, the reason as a sentence, and three facts in the payload.

const DAY_MS = 24 * 3600 * 1000;

test('the extension is offered exactly while the case answers a bound', () => {
  assert.equal(canExtend(aCase({ extendable_until: '2026-12-11' }), MANAGER), true);
  // Extended, closed, overdue: the server answers no bound, and the screen offers nothing.
  assert.equal(canExtend(aCase(), MANAGER), false);
  assert.equal(canExtend(aCase({ extendable_until: '' }), MANAGER), false);
});

test('an installation-wide case is never extended from this screen', () => {
  // The operator's, through the API or hubctl (UC-PRV-06), even where the server answers a bound.
  assert.equal(canExtend(aCase({ scope: 'INSTALLATION', extendable_until: '2026-12-11' }), MANAGER), false);
});

test('an extended case names both dates, the one in force first', () => {
  const extended = aCase({
    due_at: '2026-12-11T22:59:59Z',
    original_due_at: '2026-10-11T12:00:00Z',
  });
  assert.deepEqual(deadlinePhrase(extended, (iso) => `<${iso}>`), {
    code: 'app.privacy.due_extended',
    params: { at: '<2026-12-11T22:59:59Z>', original: '<2026-10-11T12:00:00Z>' },
  });
  assert.deepEqual(deadlinePhrase(aCase(), (iso) => iso), {
    code: 'app.privacy.due',
    params: { at: aCase().due_at },
  });
});

test('the reason reads as a sentence with the day the person was told', () => {
  for (const reason of ['COMPLEXITY', 'NUMBER_OF_REQUESTS'] as const) {
    const extended = aCase({ extension_reason: reason, informed_on: '2026-09-12' });
    assert.deepEqual(extensionPhrase(extended, (day) => `[${day}]`), {
      code: `app.privacy.extended_${reason.toLowerCase()}`,
      params: { informed: '[2026-09-12]' },
    });
  }
  assert.equal(extensionPhrase(aCase(), (day) => day), undefined);
});

test('owed soon reads the extended deadline, not the original', () => {
  // Past the original deadline and well before the extended one: neither overdue nor soon.
  const extended = aCase({
    original_due_at: new Date(NOW - DAY_MS).toISOString(),
    due_at: new Date(NOW + 30 * DAY_MS).toISOString(),
  });
  assert.equal(standingOf(extended, NOW), 'ahead');
});

test('the payload carries three facts, each required, both days as days', () => {
  assert.deepEqual(
    extensionPayload({ dueOn: '2026-12-11', reason: 'NUMBER_OF_REQUESTS', informedOn: '2026-09-11' }),
    { due_on: '2026-12-11', reason: 'NUMBER_OF_REQUESTS', informed_on: '2026-09-11' },
  );
  for (const draft of [
    { dueOn: '', reason: 'COMPLEXITY', informedOn: '2026-09-11' },
    { dueOn: '2026-12-11', reason: '', informedOn: '2026-09-11' },
    { dueOn: '2026-12-11', reason: 'HOLIDAYS', informedOn: '2026-09-11' },
    { dueOn: '2026-12-11', reason: 'COMPLEXITY', informedOn: '' },
    { dueOn: '11.12.2026', reason: 'COMPLEXITY', informedOn: '2026-09-11' },
  ]) {
    assert.equal(extensionPayload(draft), undefined, JSON.stringify(draft));
  }
});

test('a row acts on this workspace\'s cases and on no installation-wide one', () => {
  // The operator's (UC-PRV-06/6): start, refuse, the mode and the extension all stay off the row.
  assert.equal(canAct(aCase(), MANAGER), true);
  assert.equal(canAct(aCase({ scope: 'TENANT' }), MANAGER), true);
  assert.equal(canAct(aCase({ scope: 'INSTALLATION' }), MANAGER), false);
});

test('a reader without the permission to manage people is offered no step on any case', () => {
  // The server refuses each of them without MANAGE_MEMBERS (rule 2); a control that cannot
  // succeed is not offered (P-05).
  const reader = { mayManage: false, mayDestroy: true };
  assert.equal(canAct(aCase(), reader), false);
  assert.equal(canStart(aCase(), reader), false);
  assert.equal(canExtend(aCase({ extendable_until: '2026-12-11' }), reader), false);
});

test('an erasure is started only by whom the server lets start it, and only after a confirmation', () => {
  // UC-PRV-03 checks 1 and 8, P-05: the owner's DELETE_CONTAINER, asked of an erasure alone.
  const erasure = aCase({ kind: 'ERASURE' });
  assert.equal(canStart(erasure, OWNER), true);
  assert.equal(canStart(erasure, MANAGER), false);
  assert.equal(canStart(aCase(), MANAGER), true);
  assert.equal(canStart(aCase({ status: 'IN_PROGRESS' }), OWNER), false);
  assert.equal(canStart(aCase({ kind: 'ERASURE', scope: 'INSTALLATION' }), OWNER), false);
  assert.equal(confirmsStart(erasure), true);
  assert.equal(confirmsStart(aCase()), false);
});

test('a case a hold kept part of says so, and says when the rest went', () => {
  // UC-PRV-03 checks 11 and 12: partly completed while a hold keeps a part, the rest's day after.
  const part = {
    hold_id: 'h1', hold_scope: { kind: 'CONTAINER' as const }, account: false,
    entries: 1, comments: 2, assignments: 3, intake: 0,
  };
  assert.equal(keptPhrase(aCase(), WORDS), undefined);
  assert.deepEqual(keptPhrase(aCase({ kept: [part] }), WORDS), { code: 'app.privacy.kept_partly', params: { holds: 1 } });
  assert.deepEqual(
    keptPhrase(aCase({ kept: [{ ...part, blocked: { code: 'privacy.erasure_blocked_by_rule', params: { rules: '1' } } }] }), WORDS),
    { code: 'app.privacy.kept_waits', params: { holds: 1, rules: '1' } },
  );
  // UC-PRV-03 check 14: a rest that waits for another owner says so, not a count of rules.
  assert.deepEqual(
    keptPhrase(aCase({ kept: [{ ...part, blocked: { code: 'memberships.last_owner' } }] }), WORDS),
    { code: 'app.privacy.kept_waits_owner', params: { holds: 1 } },
  );
  assert.deepEqual(
    keptPhrase(aCase({ kept: [{ ...part, erased_at: '2026-09-02T10:00:00Z' }, { ...part, hold_id: 'h2', erased_at: '2026-09-03T10:00:00Z' }] }), WORDS),
    { code: 'app.privacy.kept_rest_erased', params: { at: '2026-09-03T10:00:00Z' } },
  );
  assert.equal(keptPartPhrase(part, 'a hub').code, 'app.privacy.kept_part');
  assert.equal(keptPartPhrase({ ...part, account: true }, 'this person').code, 'app.privacy.kept_part_account');
  assert.deepEqual(keptPartPhrase(part, 'a hub').params, { scope: 'a hub', comments: 2, assignments: 3, entries: 1, intake: 0 });
});

test('owed soon starts seven days before the deadline, when the watch starts warning', () => {
  // UC-PRV-01 check 5: the same moment as the server's WarningWindow, written out by hand here
  // rather than read from SOON_MS, so that the constant cannot agree with itself.
  const day = 24 * 3600 * 1000;
  assert.equal(standingOf(aCase({ due_at: new Date(NOW + 7 * day).toISOString() }), NOW), 'soon');
  assert.equal(standingOf(aCase({ due_at: new Date(NOW + 6 * day).toISOString() }), NOW), 'soon');
  assert.equal(standingOf(aCase({ due_at: new Date(NOW + 7 * day + 1000).toISOString() }), NOW), 'ahead');
});

test('a deadline named as a day ends at the last second of that day in the workspace', () => {
  // UC-PRV-01 check 6, written out by hand: Berlin on both sides of the change to summer time,
  // and a workspace that counts in UTC.
  assert.equal(deadlineOfDay('2027-03-27', 'Europe/Berlin'), '2027-03-27T22:59:59.000Z');
  assert.equal(deadlineOfDay('2027-03-28', 'Europe/Berlin'), '2027-03-28T21:59:59.000Z');
  assert.equal(deadlineOfDay('2026-12-01', 'UTC'), '2026-12-01T23:59:59.000Z');
  assert.equal(deadlineOfDay('', 'UTC'), undefined);
  assert.equal(deadlineOfDay('1.12.2026', 'UTC'), undefined);
});

test('the day of receipt is sent only when named, and never after today', () => {
  // UC-PRV-01 check 2: empty means today in the workspace's zone, which the server decides.
  assert.deepEqual(receiptOf('', '2026-10-15'), {});
  assert.deepEqual(receiptOf('2026-08-20', '2026-10-15'), { received_on: '2026-08-20' });
  assert.deepEqual(receiptOf('2026-10-15', '2026-10-15'), { received_on: '2026-10-15' });
  assert.deepEqual(receiptOf('2026-10-16', '2026-10-15'), {});
  assert.deepEqual(receiptOf('20.08.2026', '2026-10-15'), {});
});

test('the earliest deadline offered is the day of receipt, today without one', () => {
  assert.equal(earliestDeadline('2026-08-20', '2026-10-15'), '2026-08-20');
  assert.equal(earliestDeadline('', '2026-10-15'), '2026-10-15');
});

// user-experience.md §5.9: every line the eraser's preview answers reads as its own sentence in
// both languages - none falls to the catch-all a kind without words would get.
test('every line of what an erasure does has its own words', () => {
  const lines: Record<string, readonly string[]> = {
    DELETED: ['ACCOUNT', 'CREDENTIALS', 'PERSONAL_RULES', 'NOTIFICATIONS', 'AI_DRAFTS', 'KUDOS', 'ARRANGEMENTS', 'MEDIA', 'INTAKE',
      'COMMENTS', 'PAGE_COMMENTS', 'WHITEBOARD_COMMENTS', 'GOAL_CHECK_INS', 'PORTFOLIO_UPDATES', 'PAGE_DRAFTS', 'POST_REPLIES'],
    ANONYMISED: ['ACCOUNT', 'TIME', 'INTAKE', 'COMMENTS', 'PAGE_COMMENTS', 'WHITEBOARD_COMMENTS', 'GOAL_CHECK_INS',
      'PORTFOLIO_UPDATES', 'PAGE_DRAFTS', 'POST_REPLIES', 'ENTRIES'],
    KEPT: ['ACCOUNT', 'INTAKE', 'ASSIGNMENTS', 'COMMENTS', 'PAGE_COMMENTS', 'WHITEBOARD_COMMENTS', 'GOAL_CHECK_INS',
      'PORTFOLIO_UPDATES', 'PAGE_DRAFTS', 'POST_REPLIES', 'ENTRIES'],
    RELEASED: ['ASSIGNMENTS'],
  };
  for (const language of ['en', 'de']) {
    const catalogue = JSON.parse(readFileSync(new URL(`../../../../../locales/${language}.json`, import.meta.url), 'utf8')) as Record<string, string>;
    for (const [fate, kinds] of Object.entries(lines)) {
      const code = erasureLinePhrase({ kind: 'ACCOUNT', fate, count: null } as never).code;
      const fallback = format(catalogue[code]!, { kind: 'NONE', count: 0 }, language);
      for (const kind of kinds) {
        const phrase = erasureLinePhrase({ kind, fate, count: 12 } as never);
        const said = format(catalogue[phrase.code]!, phrase.params, language);
        assert.notEqual(said, fallback, `${language} ${fate} ${kind}`);
      }
    }
  }
  const counted = erasureLinePhrase({ kind: 'COMMENTS', fate: 'DELETED', count: 12 });
  assert.equal(counted.code, 'app.privacy.line_deleted');
  assert.equal(counted.params.count, 12);
});

// A case that waits says why, in both languages, with counts read from strings; the list of
// integrations names only the kinds that still act as the person.
test('a waiting case says why, and the integration list leaves out a count of zero', () => {
  for (const language of ['en', 'de']) {
    const catalogue = JSON.parse(readFileSync(new URL(`../../../../../locales/${language}.json`, import.meta.url), 'utf8')) as Record<string, string>;
    const words: Wording = {
      t: (code, params) => format(catalogue[code]!, params ?? {}, language),
      list: (parts) => new Intl.ListFormat(language, { type: 'conjunction' }).format(parts),
    };
    const at = '2027-01-09T14:02:00Z';
    const say = (code: string, params: Record<string, string>) => {
      const phrase = refusalPhrase({ code, params, at }, words);
      assert.ok(phrase, `${language} ${code}`);
      return words.t(phrase.code, phrase.params);
    };
    const integration = say('privacy.erasure_blocked_by_integration', { connectors: '2', hooks: '0', agents: '1' });
    assert.match(integration, language === 'en' ? /\(2 inventory connectors and 1 agent\)/ : /\(2 Inventar-Connectoren und 1 Agent\)/);
    assert.doesNotMatch(integration, /hook/i);
    assert.match(say('privacy.erasure_blocked_by_rule', { rules: '3' }), /\(3\)/);
    assert.match(say('privacy.erasure_gave_up', { attempts: '1' }), language === 'en' ? /after 1 attempt,/ : /nach 1 Versuch /);
    const export_ = say('privacy.export_gave_up', { attempts: '5' });
    assert.match(export_, language === 'en' ? /after 5 attempts,/ : /nach 5 Versuchen /);
    assert.doesNotMatch(export_, language === 'en' ? /erasure/i : /Löschung/);
    assert.doesNotMatch(say('memberships.last_owner', {}), /\{/);
    // A reason this build has no sentence for is worded as any refusal, by the caller.
    assert.equal(refusalPhrase({ code: 'privacy.something_new', params: {}, at }, words), undefined);
  }
  assert.equal(integrationList({ connectors: '0', hooks: 'x', agents: '0' }, WORDS), '');
});

test('a waiting case is open, and only the owner may start a waiting erasure again', () => {
  const waiting = aCase({ kind: 'ERASURE', status: 'BLOCKED' });
  assert.equal(isOpen(waiting), true);
  assert.equal(isOpen(aCase({ status: 'COMPLETED' })), false);
  assert.equal(canRestart(waiting, { mayManage: true, mayDestroy: true }), true);
  assert.equal(canRestart(waiting, { mayManage: true, mayDestroy: false }), false);
  assert.equal(canRestart(aCase({ kind: 'ERASURE', status: 'IN_PROGRESS' }), { mayManage: true, mayDestroy: true }), false);
  assert.equal(canRestart({ ...waiting, scope: 'INSTALLATION' }, { mayManage: true, mayDestroy: true }), false);
  // A copy the queue gave up on waits too, and whoever manages the cases starts it again.
  assert.equal(canRestart(aCase({ kind: 'ACCESS', status: 'BLOCKED' }), { mayManage: true, mayDestroy: false }), true);
  assert.equal(canRestart(aCase({ kind: 'PORTABILITY', status: 'BLOCKED' }), { mayManage: true, mayDestroy: false }), true);
});

test('a rest that waits for integrations says which', () => {
  const words: Wording = { t: (code, params) => `${code}:${JSON.stringify(params ?? {})}`, list: (parts) => parts.join('+') };
  const request = aCase({
    kind: 'ERASURE', status: 'COMPLETED',
    kept: [{ hold_id: 'h1', hold_scope: { kind: 'ACCOUNT' }, account: true, entries: 0, comments: 0, assignments: 0, intake: 0, blocked: { code: 'privacy.erasure_blocked_by_integration', params: { connectors: '0', hooks: '2', agents: '0' } } }],
  } as never);
  const phrase = keptPhrase(request, words);
  assert.equal(phrase?.code, 'app.privacy.kept_waits_integration');
  assert.equal(phrase?.params.list, 'app.privacy.integration_hooks:{"count":2}');
});

test('back to open cases only, a closed state filter is cleared and an open one kept', () => {
  assert.equal(stateFilterFor('COMPLETED', false), '');
  assert.equal(stateFilterFor('REJECTED', false), '');
  assert.equal(stateFilterFor('BLOCKED', false), 'BLOCKED');
  assert.equal(stateFilterFor('COMPLETED', true), 'COMPLETED');
  assert.equal(stateFilterFor('', false), '');
});
