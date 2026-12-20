// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// What a new board starts from (`specification-client.md` §12.1): nothing, one of the shipped
// templates, or one of the workspace's own, offered in that order of groups (`specification.md` §7.1).

import { TEMPLATES, type TemplateName } from '@hubtask/whiteboard';

import { fold } from './find.ts';

/** A card of the new board's sheet: blank, a shipped template, or a workspace's template by its id. */
export type Start = 'BLANK' | TemplateName | `workspace:${string}`;

/** The shipped templates added with the workspace's own, marked new on their cards (`specification.md` §7.2). */
export const NEW_TEMPLATES: readonly TemplateName[] = ['MIND_MAP', 'SWOT', 'LEAN_CANVAS', 'IMPACT_EFFORT', 'CUSTOMER_JOURNEY', 'WEEKLY_PLAN', 'TEAM_AGREEMENT', 'ICEBREAKER'];

/** Whether a card carries the chip *New*. */
export const isNewStart = (start: Start): boolean => (NEW_TEMPLATES as readonly string[]).includes(start);

/** The shipped cards the sheet draws before *Show all* (scene `empty`). */
export const SHIPPED_SHOWN = 5;

export const workspaceStart = (id: string): Start => `workspace:${id}`;

/** The workspace template a start names, or none. */
export const workspaceIdOf = (start: Start): string | undefined => (start.startsWith('workspace:') ? start.slice('workspace:'.length) : undefined);

/** The shipped template a start names, or none. */
export const shippedOf = (start: Start): TemplateName | undefined =>
  (TEMPLATES as readonly string[]).includes(start) ? (start as TemplateName) : undefined;

/** The shipped cards drawn: the first few until all are asked for, and always the one chosen. */
export function shippedShown(chosen: Start, isAll: boolean): TemplateName[] {
  if (isAll) return [...TEMPLATES];
  const first = TEMPLATES.slice(0, SHIPPED_SHOWN);
  const one = shippedOf(chosen);
  return one && !first.includes(one) ? [...first, one] : first;
}

/**
 * A start asked for by address (`?start=`), kept only where it names a card that exists. Before the
 * workspace's list is read (`undefined`) its template is kept: the sheet lets go of one that is gone.
 */
export function startAsked(asked: string | undefined, workspaceIds: readonly string[] | undefined): Start | undefined {
  if (!asked) return undefined;
  if (asked === 'BLANK' || shippedOf(asked as Start)) return asked as Start;
  const id = workspaceIdOf(asked as Start);
  return id && (workspaceIds === undefined || workspaceIds.includes(id)) ? (asked as Start) : undefined;
}

/**
 * The card a gallery holds chosen: the chosen one while it is offered or a typed search hides it;
 * otherwise - a template removed - the first card offered, where there is one.
 */
export function heldChoice(chosen: Start, offered: readonly Start[], query: string): Start {
  if (offered.includes(chosen) || query.trim() !== '' || offered.length === 0) return chosen;
  return offered[0]!;
}

/**
 * The day of an empty board's name ("28 November"), in the language the name is stored in and on
 * the person's own calendar: the time zone of their account, where it is given.
 */
export function boardDay(now: Date, locale: string, zone?: string): string {
  return new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'long', ...(zone ? { timeZone: zone } : {}) }).format(now);
}

/** Whether a title is still the empty name a board was given on the day it was made (`named` words it). */
export function isDayName(title: string, made: Date, locale: string, named: (day: string) => string, zone?: string): boolean {
  return title === named(boardDay(made, locale, zone));
}

/** Whether a template is found by what the person typed: its name or its line holds the words. */
export function templateMatches(query: string, ...texts: readonly (string | undefined)[]): boolean {
  const needle = fold(query.trim());
  return needle === '' || texts.some((text) => text !== undefined && fold(text).includes(needle));
}
