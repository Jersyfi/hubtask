// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Which sections an entry's rail draws (ET-1, ET-6): each only where it can hold something here,
 * so no section opens onto nothing (the owner's finding F22 of the first feedback round). A section
 * whose component draws nothing without content - deadlines, the requester, approvals, goals, code,
 * the origin of values - stands only once its read has answered with something; a section that
 * holds a control of its own - the timer - stands wherever its product is on. Pure, so the rule is
 * tested without a page.
 */

/** What the page knows about the entry and its place, for the rail. */
export interface RailFacts {
  /** A ticket of the service desk: its deadlines and its requester come first. */
  readonly isDeskEntry: boolean;
  /** The triage fields the type carries here. */
  readonly triageRows: number;
  /** Whether *Details* holds a row. */
  readonly holdsDetails: boolean;
  /** The type's form sections that hold a set field, in the form's order. */
  readonly formGroups: readonly { readonly key: string; readonly name: string }[];
  /** The fields with nothing set the reader may fill. */
  readonly emptyFields: number;
  /** The products on at the entry's place. */
  readonly modulesOn: readonly string[];
  /** The ticket's deadlines, as read; `undefined` while unread or not asked. */
  readonly deadlines?: number;
  /** Whether the ticket names a requester, as read. */
  readonly hasRequester: boolean;
  /** How many each list holds, as read ("20+" for a longer one); `undefined` while unread. */
  readonly approvals?: string;
  readonly goals?: string;
  readonly code?: string;
  /** Whether any value of the entry came from AI. */
  readonly hasOrigin: boolean;
}

export type RailSectionId = 'deadlines' | 'triage' | 'details' | `form:${string}` | 'requester' | 'approvals' | 'time' | 'goals' | 'more-fields' | 'code' | 'origin';

export interface RailPlace {
  readonly id: RailSectionId;
  /** The form section's own name; the others are named by the page. */
  readonly name?: string;
  readonly count?: string;
  readonly isFolded?: boolean;
}

const holds = (count: string | undefined): count is string => count !== undefined && count !== '0';

/** The rail's sections in their order, each only where it holds something. */
export function railSectionsOf(facts: RailFacts): RailPlace[] {
  const out: RailPlace[] = [];
  if (facts.isDeskEntry && (facts.deadlines ?? 0) > 0) out.push({ id: 'deadlines' });
  if (facts.triageRows > 0) out.push({ id: 'triage' });
  if (facts.holdsDetails) out.push({ id: 'details' });
  for (const group of facts.formGroups) out.push({ id: `form:${group.key}`, name: group.name });
  if (facts.isDeskEntry && facts.hasRequester) out.push({ id: 'requester' });
  if (facts.modulesOn.includes('SERVICE_DESK') && holds(facts.approvals)) out.push({ id: 'approvals', count: facts.approvals, isFolded: !facts.isDeskEntry });
  if (facts.modulesOn.includes('TIME')) out.push({ id: 'time' });
  if (facts.modulesOn.includes('GOALS') && holds(facts.goals)) out.push({ id: 'goals', count: facts.goals, isFolded: true });
  if (facts.emptyFields > 0) out.push({ id: 'more-fields', count: String(facts.emptyFields), isFolded: true });
  // A code link exists only where a forge is hooked to the entry's hub and named the entry's key.
  if (holds(facts.code)) out.push({ id: 'code', count: facts.code, isFolded: true });
  if (facts.hasOrigin) out.push({ id: 'origin', isFolded: true });
  return out;
}
