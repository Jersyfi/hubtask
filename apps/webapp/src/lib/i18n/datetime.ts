// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A moment, written the way the reader's locale writes moments.
 *
 * Not part of `format.ts`, and that is deliberate. The ICU subset there implements simple
 * arguments, `plural` and `select` and **refuses what it does not implement by name** — a `date`
 * argument type included — so a catalogue message cannot format a date and `catalogue.test.ts`
 * would turn red if one tried. A date reaches a message as text that was formatted here first,
 * which keeps the renderer's refusal honest.
 *
 * The **zone is a parameter now**, and `formatDateTime` keeps the device's only because a
 * timestamp with no zone of its own — an activity's `occurred_at`, a comment's `created_at` — is a
 * moment, and a moment is read on the clock of whoever is reading it. A *due date* is not that: it
 * carries its own zone, and `formatDue` is what draws one.
 */

/** The reader's rendering of an instant, or the raw text when it is not one. */
export function formatDateTime(iso: string, locale: string): string {
  const at = Date.parse(iso);
  // Never a blank and never `Invalid Date`: a value this cannot read is shown as it arrived, so
  // the reader sees something they can quote rather than nothing.
  if (Number.isNaN(at)) return iso;
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' }).format(at);
}

/** As `formatDateTime`, with seconds where another moment of `among` reads the same minute. */
export function formatDateTimeAmong(iso: string, among: readonly string[], locale: string): string {
  const shown = formatDateTime(iso, locale);
  const at = Date.parse(iso);
  if (Number.isNaN(at) || !among.some((other) => other !== iso && formatDateTime(other, locale) === shown)) return shown;
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'medium' }).format(at);
}

/** The reader's day of an instant - when a thing was added, not the minute - or the raw text. */
export function formatDay(iso: string, locale: string): string {
  const at = Date.parse(iso);
  if (Number.isNaN(at)) return iso;
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium' }).format(at);
}

/** The reader's time of day of an instant - "14:32" - where the day is plain from the context. */
export function formatTime(iso: string, locale: string): string {
  const at = Date.parse(iso);
  if (Number.isNaN(at)) return iso;
  return new Intl.DateTimeFormat(locale, { timeStyle: 'short' }).format(at);
}

/** The time of day of an instant on a zone's clock, as the locale writes it short - "09:40", "9:40 AM". */
export function formatClock(iso: string, locale: string, zone: string): string {
  const at = Date.parse(iso);
  if (Number.isNaN(at)) return iso;
  return new Intl.DateTimeFormat(locale, { timeZone: zone, timeStyle: 'short' }).format(at);
}

/** The reader's day of an instant in full - "14 October 2026" - where a sentence names the day. */
export function formatLongDay(iso: string, locale: string): string {
  const at = Date.parse(iso);
  if (Number.isNaN(at)) return iso;
  return new Intl.DateTimeFormat(locale, { dateStyle: 'long' }).format(at);
}

/** A month as a heading names it - "November 2026" - from a month (`2026-11`) or an instant. */
export function formatMonth(month: string, locale: string): string {
  const at = Date.parse(month.length === 7 ? `${month}-15T12:00:00Z` : month);
  if (Number.isNaN(at)) return month;
  return new Intl.DateTimeFormat(locale, { month: 'long', year: 'numeric', timeZone: 'UTC' }).format(at);
}

/**
 * A calendar day (`2026-11-03`) as the reader writes one, or `—` for none. A plain date has no
 * zone, so it is read on UTC's clock: on the device's, its midnight is the day before west of
 * Greenwich. No ISO text reaches a person (user-experience.md §5.10).
 */
export function formatPlainDay(date: string | null | undefined, locale: string): string {
  if (!date) return '—';
  const at = Date.parse(`${date}T00:00:00Z`);
  if (Number.isNaN(at)) return date;
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeZone: 'UTC' }).format(at);
}

/** A calendar day as a short line says it - "Nov 21" -, without its year; read on UTC's clock as `formatPlainDay`. */
/** A plain date's weekday, short - "Mo" -, for a week's columns. */
export function formatWeekdayShort(date: string, locale: string): string {
  const at = Date.parse(`${date}T00:00:00Z`);
  if (Number.isNaN(at)) return date;
  return new Intl.DateTimeFormat(locale, { weekday: 'short', timeZone: 'UTC' }).format(at).replace(/\.$/u, '');
}

/** An instant's day and month on the reader's clock - "12 Jan" - or the raw text. */
export function formatShortMoment(iso: string, locale: string): string {
  const at = Date.parse(iso);
  if (Number.isNaN(at)) return iso;
  return new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'short' }).format(at);
}

export function formatShortDay(date: string, locale: string): string {
  const at = Date.parse(`${date}T00:00:00Z`);
  if (Number.isNaN(at)) return date;
  return new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'short', timeZone: 'UTC' }).format(at);
}

/**
 * The reader's day as a heading says it - "Friday, 23 October" - on the clock of their own zone,
 * which is where *Today* is today. A zone the platform does not know falls back to the device's.
 */
export function formatToday(locale: string, zone: string, now: number = Date.now()): string {
  const options: Intl.DateTimeFormatOptions = { weekday: 'long', day: 'numeric', month: 'long' };
  try {
    return new Intl.DateTimeFormat(locale, { ...options, timeZone: zone }).format(now);
  } catch {
    return new Intl.DateTimeFormat(locale, options).format(now);
  }
}

/**
 * A due date, drawn as what it is.
 *
 * An all-day date gets **no time in any locale**, which is the whole point of the flag: rendering
 * one would be showing a midnight that shifts with the viewer (`i18n-l10n.md` §4). A timed date is
 * drawn on the clock of the zone it was set in, and names that zone when it is not the reader's —
 * a date set in Berlin and read in São Paulo says which.
 */
export function formatDue(
  iso: string,
  locale: string,
  zone: string,
  options: { allDay?: boolean; showZone?: boolean } = {},
): string {
  const at = Date.parse(iso);
  if (Number.isNaN(at)) return iso;

  // The zone is named only where it is worth saying: on every date it would be noise on the
  // ninety-nine that are in the reader's own.
  const namesZone = !options.allDay && options.showZone === true;

  // `dateStyle`/`timeStyle` and `timeZoneName` cannot be combined — `Intl` throws "Invalid option"
  // rather than ignoring one, which is how this was found. So the variant that names the zone
  // spells its components out, and the two that do not keep the styles, which are what let each
  // locale choose its own order and separators.
  return new Intl.DateTimeFormat(
    locale,
    namesZone
      ? {
          timeZone: zone,
          year: 'numeric',
          month: 'short',
          day: 'numeric',
          hour: 'numeric',
          minute: '2-digit',
          timeZoneName: 'short',
        }
      : {
          timeZone: zone,
          dateStyle: 'medium',
          ...(options.allDay ? {} : { timeStyle: 'short' }),
        },
  ).format(at);
}

/** The calendar day an instant falls on in a zone, as a day number, for counting days between. */
function dayNumber(at: number, zone: string): number {
  const parts = new Intl.DateTimeFormat('en-CA', { timeZone: zone, year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(at);
  const part = (type: string) => Number(parts.find((each) => each.type === type)?.value);
  return Date.UTC(part('year'), part('month') - 1, part('day')) / 86_400_000;
}

/**
 * When an entry is wanted, in the few characters a row or a card has - "tomorrow 10:00",
 * "Fri 10:00", "24 Oct", the concept's chips. Still a day and never only a distance: the
 * neighbouring days by name, the coming week by weekday, the rest by date, with the year only
 * when it is not this one. The full date is `formatDue`'s, for the entry itself.
 */
export function formatDueShort(
  iso: string,
  locale: string,
  zone: string,
  options: { allDay?: boolean; showZone?: boolean; now?: number } = {},
): string {
  const at = Date.parse(iso);
  if (Number.isNaN(at)) return iso;
  const now = options.now ?? Date.now();

  const days = dayNumber(at, zone) - dayNumber(now, zone);
  const time = options.allDay
    ? ''
    : new Intl.DateTimeFormat(locale, {
        timeZone: zone,
        hour: 'numeric',
        minute: '2-digit',
        ...(options.showZone ? { timeZoneName: 'short' } : {}),
      }).format(at);

  let day: string;
  if (Math.abs(days) <= 1) {
    day = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' }).format(days, 'day');
  } else if (days > 1 && days < 7) {
    day = new Intl.DateTimeFormat(locale, { timeZone: zone, weekday: 'short' }).format(at);
  } else {
    const sameYear = new Date(at).getUTCFullYear() === new Date(now).getUTCFullYear();
    day = new Intl.DateTimeFormat(locale, {
      timeZone: zone,
      day: 'numeric',
      month: 'short',
      ...(sameYear ? {} : { year: 'numeric' }),
    }).format(at);
  }
  return time ? `${day} ${time}` : day;
}

/** The units a relative phrase is built from, largest first. */
const UNITS: readonly [Intl.RelativeTimeFormatUnit, number][] = [
  ['year', 365 * 86_400_000],
  ['month', 30 * 86_400_000],
  ['week', 7 * 86_400_000],
  ['day', 86_400_000],
  ['hour', 3_600_000],
  ['minute', 60_000],
];

/**
 * How far away it is, in the reader's language — "in 3 days", "2 hours ago".
 *
 * Through `Intl.RelativeTimeFormat`, which knows the plural rules and the wording of every locale
 * the platform has. A phrase assembled from a number and a word here would be right in English and
 * wrong in Polish, which is the reason none of this client's sentences are assembled.
 *
 * It is an **addition to the date, never a replacement**: "in 3 days" does not say which day, and
 * somebody planning needs the date. The caller draws both.
 */
export function formatRelative(iso: string, locale: string, now: number = Date.now()): string {
  const at = Date.parse(iso);
  if (Number.isNaN(at)) return iso;

  const difference = at - now;
  const format = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' });
  for (const [unit, size] of UNITS) {
    if (Math.abs(difference) >= size) {
      return format.format(Math.round(difference / size), unit);
    }
  }
  return format.format(Math.round(difference / 1000), 'second');
}
