// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { formatClock, formatDateTime, formatDateTimeAmong, formatDay, formatDue, formatDueShort, formatMonth, formatPlainDay, formatRelative, formatToday } from './datetime.ts';

test('a moment is written the way the locale writes moments', () => {
  // Not the exact string — that is the platform's and it moves between ICU versions. What is
  // asserted is that the two locales disagree, which is the whole reason this goes through Intl.
  const at = '2026-09-04T15:30:00Z';
  const english = formatDateTime(at, 'en-GB');
  const german = formatDateTime(at, 'de-DE');
  assert.notEqual(english, german);
  assert.match(english, /2026/);
  assert.match(german, /2026/);
});

test('two moments of one minute are told apart by their seconds, any other keeps the minute (UC-CNV-06 check 2)', () => {
  const [latest, later, earlier] = ['2026-12-17T14:33:00Z', '2026-12-17T14:32:51Z', '2026-12-17T14:32:08Z'];
  const among = [latest, later, earlier];
  for (const locale of ['en-GB', 'de-DE']) {
    assert.match(formatDateTimeAmong(later, among, locale), /32:51/);
    assert.match(formatDateTimeAmong(earlier, among, locale), /32:08/);
    assert.equal(formatDateTimeAmong(latest, among, locale), formatDateTime(latest, locale));
  }
  assert.equal(formatDateTimeAmong('not a moment', among, 'en'), 'not a moment');
});

test('a day is written without its minute', () => {
  const day = formatDay('2026-09-04T15:30:00Z', 'en-GB');
  assert.match(day, /2026/);
  assert.doesNotMatch(day, /15:30|3:30/);
  assert.notEqual(day, formatDay('2026-09-04T15:30:00Z', 'de-DE'));
  assert.equal(formatDay('not a moment', 'en'), 'not a moment');
});

test('a calendar day is the reader\'s, never its ISO text, and never the day before', () => {
  // A plain date carries no zone: drawn on the device's clock, midnight UTC is the evening before
  // west of Greenwich. The suite runs under New York and Kiritimati as well, which is what proves it.
  assert.equal(formatPlainDay('2026-11-03', 'en-GB'), '3 Nov 2026');
  assert.equal(formatPlainDay('2026-11-03', 'de-DE'), '03.11.2026');
  assert.equal(formatPlainDay(null, 'en'), '—');
  assert.equal(formatPlainDay('not a day', 'en'), 'not a day');
});

test('a value this cannot read is shown as it arrived', () => {
  // Never a blank and never `Invalid Date`: the reader sees something they can quote.
  assert.equal(formatDateTime('not a moment', 'en'), 'not a moment');
  assert.equal(formatDateTime('', 'en'), '');
});

test('an all-day due date shows no time, in any locale', () => {
  // The flag is what says the instant is a day rather than a moment. A time drawn for one would be
  // a midnight that shifts with the viewer, which is the defect the flag exists to prevent.
  for (const locale of ['en', 'de', 'ja']) {
    const drawn = formatDue('2026-07-14T22:00:00Z', locale, 'Europe/Berlin', { allDay: true });
    assert.ok(!/\d\d:\d\d/.test(drawn), `${locale} drew a time: ${drawn}`);
  }
});

test('a timed due date is drawn on its own zone’s clock, and names it when asked', () => {
  const instant = '2026-07-15T07:00:00Z';
  // German writes a 24-hour clock, which is what makes the hour readable in an assertion. English
  // writes the same moment as "9:00 AM", and both are the locale's business rather than this
  // client's — which is the reason the formatting goes through Intl at all.
  assert.match(formatDue(instant, 'de', 'Europe/Berlin'), /09:00/);
  assert.match(formatDue(instant, 'de', 'America/Sao_Paulo'), /04:00/);
  assert.match(formatDue(instant, 'en', 'Europe/Berlin'), /9:00\s?AM/);
  // The zone is said only where it is worth saying — a date in the reader's own would be noise.
  assert.ok(formatDue(instant, 'en', 'Europe/Berlin', { showZone: true }).length >
    formatDue(instant, 'en', 'Europe/Berlin').length);
});

test('how far away it is comes from Intl, not from a phrase assembled here', () => {
  const now = Date.parse('2026-07-15T12:00:00Z');
  assert.match(formatRelative('2026-07-18T12:00:00Z', 'en', now), /3 days/);
  assert.match(formatRelative('2026-07-15T10:00:00Z', 'en', now), /2 hours ago/);
  // A different language words it differently, which is the whole reason it goes through Intl.
  assert.notEqual(
    formatRelative('2026-07-18T12:00:00Z', 'de', now),
    formatRelative('2026-07-18T12:00:00Z', 'en', now),
  );
});

test('a value that is not an instant is shown as it arrived', () => {
  assert.equal(formatDue('not an instant', 'en', 'UTC'), 'not an instant');
  assert.equal(formatRelative('not an instant', 'en'), 'not an instant');
});

test('today is the reader’s day on their own clock, not the device’s', () => {
  // 23:30 in Greenwich on the 23rd is already the 24th in Auckland.
  const late = Date.parse('2026-10-23T23:30:00Z');
  assert.equal(formatToday('en-GB', 'UTC', late), 'Friday 23 October');
  assert.equal(formatToday('en-GB', 'Pacific/Auckland', late), 'Saturday 24 October');
  assert.equal(formatToday('de', 'Europe/Berlin', late), 'Samstag, 24. Oktober');
  assert.equal(formatToday('en-GB', 'Not/AZone', late).length > 0, true, 'an unknown zone draws a day all the same');
});

test('a short due names the neighbouring days, the coming week by weekday and the rest by date', () => {
  const now = Date.parse('2026-10-24T08:00:00Z');
  const short = (iso: string, options = {}) => formatDueShort(iso, 'en', 'UTC', { now, ...options });
  assert.equal(short('2026-10-24T15:00:00Z'), 'today 3:00 PM');
  assert.equal(short('2026-10-25T10:00:00Z'), 'tomorrow 10:00 AM');
  assert.equal(short('2026-10-23T10:00:00Z', { allDay: true }), 'yesterday');
  assert.equal(short('2026-10-28T10:00:00Z', { allDay: true }), 'Wed');
  assert.equal(short('2026-11-12T10:00:00Z', { allDay: true }), 'Nov 12');
  assert.equal(short('2027-02-01T10:00:00Z', { allDay: true }), 'Feb 1, 2027');
  assert.equal(formatDueShort('2026-10-25T10:00:00Z', 'de', 'UTC', { now }), 'morgen 10:00');
});

test('a short due counts days in the zone it is read in, not in UTC', () => {
  // 23:30 in Berlin on the 24th is still "today" there, though it is the 24th 21:30 UTC.
  const now = Date.parse('2026-10-24T06:00:00Z');
  assert.equal(formatDueShort('2026-10-24T21:30:00Z', 'en', 'Europe/Berlin', { now }), 'today 11:30 PM');
});

test('a month heading names the month and its year, whichever way it is given', () => {
  assert.equal(formatMonth('2026-11', 'en'), 'November 2026');
  assert.equal(formatMonth('2026-11', 'de'), 'November 2026');
  assert.equal(formatMonth('2026-03-01T08:00:00Z', 'de'), 'März 2026');
  assert.equal(formatMonth('soon', 'en'), 'soon');
});

test('a clock time is read on the zone given, the hour as the locale writes it', () => {
  assert.equal(formatClock('2026-11-13T00:37:00Z', 'de-DE', 'Europe/Berlin'), '01:37');
  assert.equal(formatClock('2026-11-13T00:37:00Z', 'en', 'Europe/Berlin'), '1:37 AM');
  assert.equal(formatClock('not a time', 'de-DE', 'Europe/Berlin'), 'not a time');
});
