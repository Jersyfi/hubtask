// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Workflows as the client reads them (UC-FLW-02 … 05): which one runs where, a status's name and
 * category, a board's columns, and the designer's draft edits. Pure functions, tested beside.
 */

import type { LadderLevel, StateMode, Workflow, WorkflowList, WorkflowShape, WorkflowStatus, WorkflowStep } from '@hubtask/sync-engine';

import { humanise } from '../i18n/messages.ts';

/** The four categories, in the order a process runs through them. */
export const CATEGORIES = ['BACKLOG', 'TODO', 'IN_PROGRESS', 'DONE'] as const;
export type Category = (typeof CATEGORIES)[number];

/** The shipped workflow's key. */
export const SYSTEM_WORKFLOW = 'default';

/**
 * The workflow in force for an entry type in a collection under a hub: the collection's row for
 * the type, then for every type, then the hub's - as the server resolves it (work.ResolveWorkflow).
 */
export function workflowFor(
  list: WorkflowList | undefined,
  collectionId: string,
  hubId: string | undefined,
  entryType: string,
): Workflow | undefined {
  if (!list) return undefined;
  for (const container of [collectionId, hubId]) {
    if (!container) continue;
    for (const wanted of [entryType, null]) {
      const row = list.scheme.find((scheme) => scheme.container_id === container && (scheme.entry_type ?? null) === wanted);
      if (row) return list.data.find((workflow) => workflow.key === row.workflow);
    }
  }
  return undefined;
}

/**
 * Whether an entry stands on the ladder's board level, read as the server reads it: an entry
 * without a level - none, or the empty one a system level is stored as - stands on its shape's
 * system level (`EffectiveLevel`). A ladder without a board level has every entry on it.
 */
export function standsOnBoardLevel(boardRung: string | undefined, entryLevel: string | null | undefined, shape: string): boolean {
  return boardRung === undefined || (entryLevel || shape.toLowerCase()) === boardRung;
}

/**
 * An entry type's own level and workflow in a collection (UC-WRK-05 check 11): the server's answer
 * per type, else - a type it does not list, an archived one or one no level offers any more - the
 * collection's on the board level, as the entry's head reads it, and elsewhere its own workflow
 * where one runs, else a list. Under a workflow the type's own shape comes along, never another
 * type's. Undefined while the levels are unread, and where the type takes the collection's own
 * level without a workflow.
 */
export function typeLevelIn(
  list: WorkflowList | undefined,
  collectionId: string,
  hubId: string | undefined,
  modes: Readonly<Record<string, StateMode>> | undefined,
  collectionMode: StateMode | undefined,
  entryType: string,
  isOnBoardLevel = false,
): { readonly mode: StateMode; readonly workflow: WorkflowShape | undefined } | undefined {
  if (!modes) return undefined;
  const own = workflowFor(list, collectionId, hubId, entryType)?.published ?? undefined;
  const mode = modes[entryType] ?? (isOnBoardLevel && collectionMode ? collectionMode : own ? 'WORKFLOW' : 'NONE');
  if (mode === collectionMode && mode !== 'WORKFLOW') return undefined;
  return { mode, workflow: mode === 'WORKFLOW' ? own : undefined };
}

/**
 * Every workflow a type runs in a collection, each once: the collection's row for a type before
 * its hub's, as `workflowFor`. Templates map their own types (story, bug) and not `task`, so
 * asking for one type's workflow finds none there.
 */
export function workflowsIn(list: WorkflowList | undefined, collectionId: string, hubId: string | undefined, types?: readonly string[]): readonly Workflow[] {
  if (!list) return [];
  const chosen = new Map<string, string>();
  for (const container of [collectionId, hubId]) {
    for (const row of list.scheme) {
      const type = row.entry_type ?? '';
      if (types && type !== '' && !types.includes(type)) continue;
      if (container && row.container_id === container && !chosen.has(type)) chosen.set(type, row.workflow);
    }
  }
  return [...new Set(chosen.values())]
    .map((key) => list.data.find((workflow) => workflow.key === key))
    .filter((workflow): workflow is Workflow => workflow !== undefined);
}

/**
 * The entry types a collection's ladder names, for `workflowsIn`: a collection of the log level
 * alone runs its risks' workflows, not the phases' of its hub. Undefined where the ladder is empty
 * or a rung names none, which then takes every type of its shape.
 */
export function ladderTypes(ladder: readonly LadderLevel[]): readonly string[] | undefined {
  if (ladder.length === 0 || ladder.some((rung) => !rung.entry_types || rung.entry_types.length === 0)) return undefined;
  return [...new Set(ladder.flatMap((rung) => rung.entry_types ?? []))];
}

/**
 * A board's columns where its collection runs workflows (UC-FLW-03 check 2): every status of every
 * workflow of `workflowsIn`, each key once, in the order of the four categories. A board of one
 * level names its types, so the epics' statuses are no columns of a board of stories (#s5).
 */
export function boardShapeIn(list: WorkflowList | undefined, collectionId: string, hubId: string | undefined, types?: readonly string[]): WorkflowShape | undefined {
  const shapes = workflowsIn(list, collectionId, hubId, types)
    .map((workflow) => workflow.published)
    .filter((shape): shape is WorkflowShape => shape !== undefined && shape !== null);
  const [first] = shapes;
  if (!first) return undefined;
  const statuses = new Map<string, WorkflowStatus>();
  for (const shape of shapes) for (const status of shape.statuses) if (!statuses.has(status.key)) statuses.set(status.key, status);
  const rank = (status: WorkflowStatus) => CATEGORIES.indexOf(status.category as Category);
  return { ...first, statuses: [...statuses.values()].sort((a, b) => rank(a) - rank(b)) };
}

/**
 * A hub's settings: the workflows shared with it, read-only there, and its own (UC-FLW-02 check
 * 9) - never another hub's, which the hub may not run (`Workflows.Within`).
 */
export function workflowsAtHub(list: readonly Workflow[], hub: string): { readonly shared: readonly Workflow[]; readonly own: readonly Workflow[] } {
  return { shared: list.filter((workflow) => !workflow.hub_id), own: list.filter((workflow) => workflow.hub_id === hub) };
}

/** A key free in the workspace for a copy of the workflow: `<key>_copy`, then `_2`, `_3`, … */
export function workflowCopyKey(list: readonly Pick<Workflow, 'key'>[], key: string): string {
  const taken = new Set(list.map((workflow) => workflow.key));
  const stem = `${key}_copy`.slice(0, 44);
  if (!taken.has(stem)) return stem;
  for (let n = 2; ; n++) {
    const candidate = `${stem}_${n}`;
    if (!taken.has(candidate)) return candidate;
  }
}

/**
 * The shipped workflow's shape with the client's words for its statuses: the server holds none
 * for it (rule 8), and a hub's own copy needs names, so it is added as a new workflow with these.
 */
export function shippedCopy(shape: WorkflowShape, t: (code: string) => string): WorkflowShape {
  return { ...shape, statuses: shape.statuses.map((status) => ({ ...status, name: statusLabel(status, t) })) };
}

/** The scheme row a container holds for a type (`null` for every type), if any. */
export function schemeOf(list: WorkflowList | undefined, containerId: string, entryType: string | null): string | undefined {
  return list?.scheme.find((row) => row.container_id === containerId && (row.entry_type ?? null) === entryType)?.workflow;
}

/**
 * The message code of a status the workspace did not name: the shipped workflow's statuses are
 * named by the client (rule 8), any other by its category.
 */
export function statusCode(status: Pick<WorkflowStatus, 'key' | 'category'>): string {
  if (status.key === 'todo' || status.key === 'in_progress' || status.key === 'done') return `workflows.status.${status.key}`;
  return `workflows.category.${status.category.toLowerCase()}`;
}

/** A status's label: its name, else the client's own word. */
export function statusLabel(status: Pick<WorkflowStatus, 'key' | 'name' | 'category'>, t: (code: string) => string): string {
  return status.name ?? t(statusCode(status));
}

/** A step's label: its name, else the status it leads to. */
export function stepLabel(step: Pick<WorkflowStep, 'name' | 'to'>, shape: WorkflowShape, t: (code: string) => string): string {
  if (step.name) return step.name;
  const target = shape.statuses.find((status) => status.key === step.to);
  return target ? statusLabel(target, t) : step.to;
}

/**
 * The published shapes that may name an entry's status or step: its own workflow first, then
 * every other, since a status the own workflow no longer holds was named by one.
 */
export function shapesFor(list: WorkflowList | undefined, collectionId: string | undefined, hubId: string | undefined, entryType: string): WorkflowShape[] {
  const own = collectionId ? workflowFor(list, collectionId, hubId, entryType) : undefined;
  return [own, ...(list?.data ?? [])].flatMap((workflow) => (workflow?.published ? [workflow.published] : []));
}

/** A status kept by its key, by its name in the first shape that holds it; never the key itself. */
export function statusNamed(key: string, shapes: readonly WorkflowShape[], t: (code: string) => string): string {
  for (const shape of shapes) {
    const status = shape.statuses.find((candidate) => candidate.key === key);
    if (status) return statusLabel(status, t);
  }
  if (key === 'todo' || key === 'in_progress' || key === 'done') return t(`workflows.status.${key}`);
  return humanise(key);
}

/** A step kept by its key, by its label in the first shape that holds it; never the key itself. */
export function stepNamed(key: string, shapes: readonly WorkflowShape[], t: (code: string) => string): string {
  for (const shape of shapes) {
    const step = shape.steps.find((candidate) => candidate.key === key);
    if (step) return stepLabel(step, shape, t);
  }
  return humanise(key);
}

/** Whether entering a status completes the entry (UC-FLW-03 check 4). */
export function completes(shape: WorkflowShape, key: string | null | undefined): boolean {
  return shape.statuses.find((status) => status.key === key)?.category === 'DONE';
}

/**
 * Where an entry stands: its status where the shape knows it on the same side of done, else where
 * entering the shape puts it - as the server answers (work.WorkflowShape.Entering).
 */
export function standing(shape: WorkflowShape, status: string | null | undefined, completed: boolean): string {
  const known = shape.statuses.find((candidate) => candidate.key === status);
  if (known && (known.category === 'DONE') === completed) return known.key;
  if (completed) return shape.statuses.find((candidate) => candidate.category === 'DONE')?.key ?? '';
  return shape.initial ?? shape.statuses.find((candidate) => candidate.category !== 'DONE')?.key ?? '';
}

/** The steps that leave a status, in the workflow's order. */
export function stepsFrom(shape: WorkflowShape, status: string): readonly WorkflowStep[] {
  return shape.steps.filter((step) => step.to !== status && (!step.from?.length || step.from.includes(status)));
}

/**
 * The draft a designer starts from: the workflow's draft, else a copy of what is in force. A JSON
 * copy, not `structuredClone`: the workflow is a store's reactive proxy, which cannot be cloned.
 */
export function startingDraft(workflow: Workflow): WorkflowShape {
  const source = (workflow.draft as WorkflowShape | null | undefined) ?? workflow.published;
  return JSON.parse(JSON.stringify(source)) as WorkflowShape;
}

/** A key from a name: small letters, digits and underscores, starting with a letter. */
export function keyOf(name: string, taken: readonly string[]): string {
  const base =
    name
      .normalize('NFKD')
      .replace(/[̀-ͯ]/g, '')
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '_')
      .replace(/^[^a-z]+|_+$/g, '')
      .slice(0, 40) || 'status';
  let key = base;
  for (let n = 2; taken.includes(key); n++) key = `${base}_${n}`;
  return key;
}

/** Adds a status to a draft in a category. */
export function addStatus(shape: WorkflowShape, name: string, category: Category): WorkflowShape {
  const key = keyOf(name, shape.statuses.map((status) => status.key));
  return { ...shape, statuses: [...shape.statuses, { key, name, category, color_token: category === 'DONE' ? 'green' : 'slate' }] };
}

/** Removes a status and every step into it; a step from it loses that origin. */
export function removeStatus(shape: WorkflowShape, key: string): WorkflowShape {
  const steps = shape.steps.flatMap((step) => {
    if (step.to === key) return [];
    if (!step.from?.includes(key)) return [step];
    const from = step.from.filter((origin) => origin !== key);
    // A step that left only from the removed status goes with it; "from any" stays.
    return from.length > 0 ? [{ ...step, from }] : [];
  });
  const statuses = shape.statuses.filter((status) => status.key !== key);
  const initial = shape.initial === key ? statuses.find((status) => status.category !== 'DONE')?.key : shape.initial;
  return { ...shape, statuses, steps, ...(initial ? { initial } : {}) };
}

/** Moves a status one place up or down. */
export function moveStatus(shape: WorkflowShape, key: string, by: -1 | 1): WorkflowShape {
  const at = shape.statuses.findIndex((status) => status.key === key);
  const to = at + by;
  if (at < 0 || to < 0 || to >= shape.statuses.length) return shape;
  const statuses = [...shape.statuses];
  [statuses[at], statuses[to]] = [statuses[to] as WorkflowStatus, statuses[at] as WorkflowStatus];
  return { ...shape, statuses };
}

/** Moves a status to a place in the order, as a block dragged or moved by the keys asks. */
export function moveStatusTo(shape: WorkflowShape, key: string, to: number): WorkflowShape {
  const at = shape.statuses.findIndex((status) => status.key === key);
  if (at < 0) return shape;
  const statuses = shape.statuses.filter((status) => status.key !== key);
  statuses.splice(Math.max(0, Math.min(to, statuses.length)), 0, shape.statuses[at] as WorkflowStatus);
  return { ...shape, statuses };
}

/**
 * How many statuses and steps a draft adds, removes or changes against what is in force, and
 * whether it starts new entries elsewhere: the draft bar's *n changes* (page-system §7.4). A
 * status moved in the order counts once.
 */
export function changesBetween(draft: WorkflowShape, published: WorkflowShape): number {
  const count = <T extends { readonly key: string }>(mine: readonly T[], theirs: readonly T[]) => {
    const before = new Map(theirs.map((each) => [each.key, JSON.stringify(each)]));
    const after = new Set(mine.map((each) => each.key));
    const changed = mine.filter((each) => before.get(each.key) !== JSON.stringify(each)).length;
    return changed + theirs.filter((each) => !after.has(each.key)).length;
  };
  const order = (statuses: readonly WorkflowStatus[]) => statuses.map((status) => status.key);
  const shared = (list: readonly string[], other: readonly string[]) => list.filter((key) => other.includes(key));
  const ours = shared(order(draft.statuses), order(published.statuses));
  const theirs = shared(order(published.statuses), order(draft.statuses));
  const moved = ours.filter((key, index) => theirs[index] !== key).length > 0 ? 1 : 0;
  const initial = (draft.initial ?? null) !== (published.initial ?? null) ? 1 : 0;
  return count(draft.statuses, published.statuses) + count(draft.steps, published.steps) + moved + initial;
}

/** Adds a step from some statuses - none for any - to one. */
export function addStep(shape: WorkflowShape, from: readonly string[], to: string, name = ''): WorkflowShape {
  const key = keyOf(name || `to_${to}`, shape.steps.map((step) => step.key));
  return { ...shape, steps: [...shape.steps, { key, name: name || null, from: [...from], to }] };
}

/** Replaces one step. */
export function changeStep(shape: WorkflowShape, key: string, change: Partial<WorkflowStep>): WorkflowShape {
  return { ...shape, steps: shape.steps.map((step) => (step.key === key ? { ...step, ...change, key: step.key } : step)) };
}

/**
 * What an empty *Who may take it* says, as a message code. "Anyone" only where the step limits
 * nobody - roles, person fields, groups and condition all empty, as the server's `StepWho.IsOpen`
 * reads it; otherwise what limits it. Roles or groups named but not drawn yet are "some people".
 */
export function whoWhenEmpty(who: WorkflowStep['who']): string {
  const fields = (who?.person_fields?.length ?? 0) > 0;
  const condition = (who?.condition ?? '').trim() !== '';
  if ((who?.roles?.length ?? 0) > 0 || (who?.groups?.length ?? 0) > 0) return 'app.workflow_designer.who_limited';
  if (fields && condition) return 'app.workflow_designer.who_fields_condition';
  if (fields) return 'app.workflow_designer.who_fields_only';
  if (condition) return 'app.workflow_designer.who_condition_only';
  return 'app.workflow_designer.who_anyone';
}

/** The stored values a list does not offer, in their stored order: kept on screen, not dropped unseen. */
export function notOffered(stored: readonly string[] | undefined, offered: readonly string[]): readonly string[] {
  return (stored ?? []).filter((value) => !offered.includes(value));
}

/**
 * The step's limit after the one choice of roles and groups changed. A value is a group where the
 * group list offers it - `offered.groups`, or a group the step named when the dialog opened
 * (`offered.opened`) that the workspace no longer has - otherwise a role, so unticking and ticking a gone group again
 * keeps it a group. Only the list that changed is written: a step that named no groups names none.
 */
export function chooseWho(
  who: WorkflowStep['who'],
  next: readonly string[],
  offered: { readonly groups: readonly string[]; readonly opened: WorkflowStep['who']; readonly roles: readonly string[] },
): WorkflowStep['who'] {
  const groupIds = new Set([...offered.groups, ...(offered.opened?.groups ?? []), ...(who?.groups ?? [])]);
  const shippedRoles = offered.roles;
  const chosenGroups = next.filter((value) => groupIds.has(value));
  const roles = new Set(next.filter((value) => !groupIds.has(value)));
  const rolesBefore = who?.roles ?? [];
  const groupsBefore = who?.groups ?? [];
  let after = { ...who };
  if (roles.size !== rolesBefore.length || rolesBefore.some((role) => !roles.has(role))) {
    // The shipped roles in their order, then the workspace's own keys the step already names.
    const ordered = [...shippedRoles.filter((one) => roles.has(one)), ...[...roles].filter((one) => !shippedRoles.includes(one))];
    after = { ...after, roles: ordered as never };
  }
  if (chosenGroups.length !== groupsBefore.length || chosenGroups.some((group, at) => group !== groupsBefore[at])) after = { ...after, groups: chosenGroups };
  return after;
}

/** Removes one step. */
export function removeStep(shape: WorkflowShape, key: string): WorkflowShape {
  return { ...shape, steps: shape.steps.filter((step) => step.key !== key) };
}

/** Replaces one status. */
export function changeStatus(shape: WorkflowShape, key: string, change: Partial<WorkflowStatus>): WorkflowShape {
  return { ...shape, statuses: shape.statuses.map((status) => (status.key === key ? { ...status, ...change, key: status.key } : status)) };
}

/**
 * Where the diagram draws each status: one column per category, statuses stacked in their order.
 * Positions in grid cells, so the component scales them by its tokens.
 */
export function layout(shape: WorkflowShape): ReadonlyMap<string, { readonly column: number; readonly row: number }> {
  const out = new Map<string, { column: number; row: number }>();
  const rows = new Map<string, number>();
  for (const status of shape.statuses) {
    const column = CATEGORIES.indexOf(status.category as Category);
    const row = rows.get(status.category) ?? 0;
    rows.set(status.category, row + 1);
    out.set(status.key, { column: Math.max(column, 0), row });
  }
  return out;
}

/** The statuses a draft removes that entries are in, from a publish preview. */
export function removedOf(preview: { readonly removed: readonly { readonly status: string; readonly count: number }[] } | undefined) {
  return preview?.removed ?? [];
}

/**
 * The workflows a rule on a step may name, each with its steps (UC-FLW-04 check 4): what is in
 * force and what the draft adds, so a rule can be written for a step before it is published.
 */
export function workflowChoices(
  list: readonly Workflow[],
  t: (code: string) => string,
): { value: string; label: string; steps: { value: string; label: string }[] }[] {
  return list.map((workflow) => {
    const steps = new Map<string, string>();
    for (const shape of [workflow.published, workflow.draft ?? undefined]) {
      if (!shape) continue;
      for (const step of shape.steps) if (!steps.has(step.key)) steps.set(step.key, stepLabel(step, shape, t));
    }
    return {
      value: workflow.key,
      label: workflow.name ?? t('workflows.default_name'),
      steps: [...steps].map(([value, label]) => ({ value, label })),
    };
  });
}

/** The shipped messages a check may pick (work.StepCheckMessageCodes). */
export const CHECK_MESSAGE_CODES = [
  'fill_required', 'attach_evidence', 'needs_approval', 'amount_positive', 'dates_in_order', 'needs_assignee',
] as const;

interface CheckWords {
  readonly key: string;
  readonly message?: string | null;
  readonly messages?: Readonly<Record<string, string>>;
  readonly message_code?: string | null;
}

/**
 * A check's message in the reader's language (UC-FLW-04 check 2): the team's words for the locale,
 * then for its language alone (`pt` for `pt-BR`), then its one text, then the picked shipped
 * message, then the check's key.
 */
export function checkMessage(check: CheckWords, locale: string, t: (code: string) => string): string {
  const words = check.messages ?? {};
  const own = words[locale] ?? words[locale.split('-')[0] ?? locale];
  if (own) return own;
  if (check.message) return check.message;
  if (check.message_code) return t(`workflows.check_message.${check.message_code}`);
  return check.key;
}

/** A step's approval as the shape carries it (UC-SVC-08 check 1). */
export type StepApproval = NonNullable<WorkflowStep['approval']>;
export type ApprovalLevel = StepApproval['levels'][number];

/** The rules a level may pass by, in the order the designer offers them. */
export const APPROVAL_RULES = ['ANY', 'ALL', 'N_OF', 'MAJORITY'] as const;

/** Makes a step wait for one level of anybody's yes, or moves it at once again. */
export function toggleApproval(shape: WorkflowShape, key: string, isOn: boolean): WorkflowShape {
  return changeStep(shape, key, { approval: isOn ? { levels: [{ rule: 'ANY' }], decline_to: null, due_hours: 0 } : null });
}

/** Replaces the step's approval in part; a step without one is left as it is. */
export function changeApproval(shape: WorkflowShape, key: string, change: Partial<StepApproval>): WorkflowShape {
  const step = shape.steps.find((each) => each.key === key);
  if (!step?.approval) return shape;
  return changeStep(shape, key, { approval: { ...step.approval, ...change } });
}

/**
 * Replaces one level. A rule other than `N_OF` drops its count, and `ALL` or `MAJORITY` drops the
 * roles - the server refuses both (a role is held when somebody decides, so it has no fixed size).
 */
export function changeApprovalLevel(shape: WorkflowShape, key: string, index: number, change: Partial<ApprovalLevel>): WorkflowShape {
  const step = shape.steps.find((each) => each.key === key);
  if (!step?.approval) return shape;
  const levels = step.approval.levels.map((level, at) => {
    if (at !== index) return level;
    const next: ApprovalLevel = { ...level, ...change };
    if (next.rule !== 'N_OF') delete next.count;
    else if (next.count === undefined) next.count = 1;
    if (next.rule === 'ALL' || next.rule === 'MAJORITY') delete next.roles;
    return next;
  });
  return changeApproval(shape, key, { levels });
}

/** Adds a level after the last, at most five (the contract's bound). */
export function addApprovalLevel(shape: WorkflowShape, key: string): WorkflowShape {
  const step = shape.steps.find((each) => each.key === key);
  if (!step?.approval || step.approval.levels.length >= 5) return shape;
  return changeApproval(shape, key, { levels: [...step.approval.levels, { rule: 'ANY' }] });
}

/** Removes a level; the last one cannot go - the approval is switched off instead. */
export function removeApprovalLevel(shape: WorkflowShape, key: string, index: number): WorkflowShape {
  const step = shape.steps.find((each) => each.key === key);
  if (!step?.approval || step.approval.levels.length <= 1) return shape;
  return changeApproval(shape, key, { levels: step.approval.levels.filter((_, at) => at !== index) });
}
