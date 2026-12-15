// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Hubtask's fifteen board templates (research §4.3, the *Must* rows; user-experience.md §4;
 * `specification.md` §7.2). A template is objects put on the board at a point; its
 * words come from the application in the reader's language, by the keys each template names.
 */

import type { Point } from './geometry.ts';
import type { Element } from './scene.ts';

export type TemplateName =
  | 'RETRO_START_STOP_CONTINUE' | 'RETRO_FOUR_LS' | 'RETRO_MAD_SAD_GLAD' | 'KANBAN' | 'BRAINSTORM' | 'FLOWCHART' | 'USER_STORY_MAP'
  | 'MIND_MAP' | 'SWOT' | 'LEAN_CANVAS' | 'IMPACT_EFFORT' | 'CUSTOMER_JOURNEY' | 'WEEKLY_PLAN' | 'TEAM_AGREEMENT' | 'ICEBREAKER';

/** The fifteen, in the order the galleries draw them (`specification.md` §7.2). */
export const TEMPLATES: readonly TemplateName[] = [
  'RETRO_START_STOP_CONTINUE', 'RETRO_FOUR_LS', 'RETRO_MAD_SAD_GLAD', 'KANBAN', 'BRAINSTORM', 'FLOWCHART', 'USER_STORY_MAP',
  'MIND_MAP', 'SWOT', 'LEAN_CANVAS', 'IMPACT_EFFORT', 'CUSTOMER_JOURNEY', 'WEEKLY_PLAN', 'TEAM_AGREEMENT', 'ICEBREAKER',
];

/** The word keys each template asks for, in order. */
export const TEMPLATE_WORDS: Record<TemplateName, readonly string[]> = {
  RETRO_START_STOP_CONTINUE: ['start', 'stop', 'continue'],
  RETRO_FOUR_LS: ['liked', 'learned', 'lacked', 'longed_for'],
  RETRO_MAD_SAD_GLAD: ['mad', 'sad', 'glad'],
  KANBAN: ['to_do', 'doing', 'done'],
  BRAINSTORM: ['topic', 'idea'],
  FLOWCHART: ['begin', 'step', 'decision', 'yes', 'no', 'finish'],
  USER_STORY_MAP: ['activity', 'story', 'release_first', 'release_next'],
  MIND_MAP: ['central_topic', 'branch'],
  SWOT: ['strengths', 'weaknesses', 'opportunities', 'threats'],
  LEAN_CANVAS: ['problem', 'solution', 'key_metrics', 'unique_value', 'unfair_advantage', 'channels', 'customer_segments', 'cost_structure', 'revenue_streams'],
  IMPACT_EFFORT: ['impact', 'effort', 'quick_wins', 'major_projects', 'fill_ins', 'thankless_tasks'],
  CUSTOMER_JOURNEY: ['stage_aware', 'stage_consider', 'stage_buy', 'stage_use', 'stage_recommend', 'row_doing', 'row_thinking', 'row_feeling', 'row_chances'],
  WEEKLY_PLAN: ['monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday'],
  TEAM_AGREEMENT: ['we_value', 'we_agree', 'we_avoid'],
  ICEBREAKER: ['icebreaker_question', 'answer'],
};

const COLUMN = { width: 420, height: 720, gap: 40 };
const RETRO_COLOURS = ['green', 'red', 'blue', 'amber'];

export interface TemplateInput {
  /** The board point the template is centred on. */
  at: Point;
  words: (key: string) => string;
  newId: () => string;
  /** For a Kanban board: entries put as cards into its first column. */
  entries?: readonly string[];
}

/** The objects of a template, centred on a point. */
export function template(name: TemplateName, input: TemplateInput): Element[] {
  switch (name) {
    case 'RETRO_START_STOP_CONTINUE':
    case 'RETRO_FOUR_LS':
    case 'RETRO_MAD_SAD_GLAD':
      return columns(TEMPLATE_WORDS[name], input, true);
    case 'KANBAN':
      return columns(TEMPLATE_WORDS.KANBAN, input, false);
    case 'BRAINSTORM':
      return brainstorm(input);
    case 'FLOWCHART':
      return flowchart(input);
    case 'USER_STORY_MAP':
      return storyMap(input);
    case 'MIND_MAP':
      return mindMap(input);
    case 'SWOT':
      return grid(TEMPLATE_WORDS.SWOT, 2, input);
    case 'LEAN_CANVAS':
      return leanCanvas(input);
    case 'IMPACT_EFFORT':
      return impactEffort(input);
    case 'CUSTOMER_JOURNEY':
      return customerJourney(input);
    case 'WEEKLY_PLAN':
      return row(TEMPLATE_WORDS.WEEKLY_PLAN, { width: 280, height: 560 }, input, false);
    case 'TEAM_AGREEMENT':
      return row(TEMPLATE_WORDS.TEAM_AGREEMENT, { width: 420, height: 480 }, input, true);
    case 'ICEBREAKER':
      return icebreaker(input);
  }
}

function columns(keys: readonly string[], input: TemplateInput, notes: boolean): Element[] {
  const total = keys.length * COLUMN.width + (keys.length - 1) * COLUMN.gap;
  const left = Math.round(input.at.x - total / 2);
  const top = Math.round(input.at.y - COLUMN.height / 2);
  const out: Element[] = [];
  keys.forEach((key, i) => {
    const x = left + i * (COLUMN.width + COLUMN.gap);
    out.push({ id: input.newId(), kind: 'FRAME', x, y: top, width: COLUMN.width, height: COLUMN.height, text: input.words(key) });
    if (notes) {
      out.push({ id: input.newId(), kind: 'STICKY', x: x + 40, y: top + 40, width: 160, height: 160, text: '', color_token: RETRO_COLOURS[i % RETRO_COLOURS.length] });
    }
  });
  if (!notes && input.entries) {
    const x = left + 20;
    input.entries.slice(0, 5).forEach((id, i) => {
      out.push({ id: input.newId(), kind: 'CARD', x, y: top + 40 + i * 128, width: COLUMN.width - 40, height: 112, target: { kind: 'ENTRY', id } });
    });
  }
  return out;
}

function brainstorm(input: TemplateInput): Element[] {
  const topic: Element = {
    id: input.newId(), kind: 'SHAPE', shape: 'ELLIPSE', x: Math.round(input.at.x - 120), y: Math.round(input.at.y - 70),
    width: 240, height: 140, text: input.words('topic'),
  };
  const out: Element[] = [topic];
  const radius = 360;
  for (let i = 0; i < 6; i++) {
    const angle = (i / 6) * 2 * Math.PI - Math.PI / 2;
    const note: Element = {
      id: input.newId(), kind: 'STICKY', x: Math.round(input.at.x + radius * Math.cos(angle) - 80), y: Math.round(input.at.y + radius * Math.sin(angle) - 80),
      width: 160, height: 160, text: input.words('idea'), color_token: 'amber',
    };
    out.push(note, { id: input.newId(), kind: 'CONNECTOR', from: topic.id, to: note.id, route: 'CURVED', start: 'NONE', end: 'NONE', x: 0, y: 0, width: 0, height: 0 });
  }
  return out;
}

function flowchart(input: TemplateInput): Element[] {
  const { at, words, newId } = input;
  const node = (shape: Element['shape'], dx: number, dy: number, key: string, width = 200, height = 100): Element => ({
    id: newId(), kind: 'SHAPE', shape, x: Math.round(at.x + dx - width / 2), y: Math.round(at.y + dy - height / 2), width, height, text: words(key),
  });
  const link = (from: Element, to: Element, label = '', sides: Pick<Element, 'from_side' | 'to_side'> = {}): Element => ({
    id: newId(), kind: 'CONNECTOR', from: from.id, to: to.id, route: 'ELBOW', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0, text: label, ...sides,
  });
  const begin = node('ELLIPSE', 0, -360, 'begin', 180, 90);
  const step = node('RECTANGLE', 0, -180, 'step');
  const decision = node('DIAMOND', 0, 20, 'decision', 220, 140);
  const yes = node('RECTANGLE', 0, 220, 'step');
  const finish = node('ELLIPSE', 0, 400, 'finish', 180, 90);
  const no = node('RECTANGLE', 340, 20, 'step');
  return [
    begin, step, decision, yes, finish, no,
    // The way back leaves its step at the top, so it never runs along the No arrow and its label.
    link(begin, step), link(step, decision), link(decision, yes, words('yes')), link(yes, finish), link(decision, no, words('no')), link(no, step, '', { from_side: 'TOP', to_side: 'RIGHT' }),
  ];
}

/** Activities in a row along the top; under them one frame per release, across every activity. */
function storyMap(input: TemplateInput): Element[] {
  const { at, words, newId } = input;
  const note = 160;
  const gap = 40;
  const count = 4;
  const total = count * note + (count - 1) * gap;
  const left = Math.round(at.x - total / 2);
  const top = Math.round(at.y - 360);
  const out: Element[] = [];
  for (let i = 0; i < count; i++) {
    out.push({ id: newId(), kind: 'STICKY', x: left + i * (note + gap), y: top, width: note, height: 100, text: words('activity'), color_token: 'blue' });
  }
  (['release_first', 'release_next'] as const).forEach((key, i) => {
    const y = top + 160 + i * 300;
    out.push({ id: newId(), kind: 'FRAME', x: left - gap, y, width: total + 2 * gap, height: 260, text: words(key) });
    out.push({ id: newId(), kind: 'STICKY', x: left, y: y + 40, width: note, height: note, text: words('story'), color_token: 'amber' });
  });
  return out;
}

const GAP = 40;
const NOTE = 160;

/** A central rounded shape with four branches joined by curved connectors. */
function mindMap(input: TemplateInput): Element[] {
  const { at, words, newId } = input;
  const centre: Element = { id: newId(), kind: 'SHAPE', shape: 'ROUNDED', x: Math.round(at.x - 130), y: Math.round(at.y - 60), width: 260, height: 120, text: words('central_topic'), text_size: 18 };
  const out: Element[] = [centre];
  for (const [dx, dy] of [[-420, -200], [420, -200], [-420, 200], [420, 200]] as const) {
    const branch: Element = { id: newId(), kind: 'SHAPE', shape: 'ROUNDED', x: Math.round(at.x + dx - 100), y: Math.round(at.y + dy - 40), width: 200, height: 80, text: words('branch') };
    out.push(branch, { id: newId(), kind: 'CONNECTOR', from: centre.id, to: branch.id, route: 'CURVED', start: 'NONE', end: 'NONE', x: 0, y: 0, width: 0, height: 0 });
  }
  return out;
}

/** Frames of one size in rows of `across`, each with an empty note. */
function grid(keys: readonly string[], across: number, input: TemplateInput, size = { width: 480, height: 400 }): Element[] {
  const downs = Math.ceil(keys.length / across);
  const left = Math.round(input.at.x - (across * size.width + (across - 1) * GAP) / 2);
  const top = Math.round(input.at.y - (downs * size.height + (downs - 1) * GAP) / 2);
  return keys.flatMap((key, i) => {
    const x = left + (i % across) * (size.width + GAP);
    const y = top + Math.floor(i / across) * (size.height + GAP);
    return [
      { id: input.newId(), kind: 'FRAME', x, y, width: size.width, height: size.height, text: input.words(key) },
      { id: input.newId(), kind: 'STICKY', x: x + GAP, y: y + GAP, width: NOTE, height: NOTE, text: '', color_token: RETRO_COLOURS[i % RETRO_COLOURS.length] },
    ] satisfies Element[];
  });
}

/** Frames side by side, with an empty note each where `notes`. */
function row(keys: readonly string[], size: { width: number; height: number }, input: TemplateInput, notes: boolean): Element[] {
  const left = Math.round(input.at.x - (keys.length * size.width + (keys.length - 1) * GAP) / 2);
  const top = Math.round(input.at.y - size.height / 2);
  return keys.flatMap((key, i) => {
    const x = left + i * (size.width + GAP);
    const frame: Element = { id: input.newId(), kind: 'FRAME', x, y: top, width: size.width, height: size.height, text: input.words(key) };
    return notes ? [frame, { id: input.newId(), kind: 'STICKY', x: x + GAP, y: top + GAP, width: NOTE, height: NOTE, text: '', color_token: RETRO_COLOURS[i % RETRO_COLOURS.length] }] : [frame];
  });
}

/** The lean canvas's nine boxes: five columns, the second and fourth split in two, over two wide boxes. */
function leanCanvas(input: TemplateInput): Element[] {
  const { at, words, newId } = input;
  const width = 280;
  const tall = 560;
  const half = (tall - GAP) / 2;
  const low = 240;
  const total = 5 * width + 4 * GAP;
  const left = Math.round(at.x - total / 2);
  const top = Math.round(at.y - (tall + GAP + low) / 2);
  const frame = (key: string, column: number, y: number, height: number, span = 1): Element => ({
    id: newId(), kind: 'FRAME', x: left + column * (width + GAP), y, width: span * width + (span - 1) * GAP, height, text: words(key),
  });
  const bottom = top + tall + GAP;
  const wide = (total - GAP) / 2;
  return [
    frame('problem', 0, top, tall),
    frame('solution', 1, top, half), frame('key_metrics', 1, top + half + GAP, half),
    frame('unique_value', 2, top, tall),
    frame('unfair_advantage', 3, top, half), frame('channels', 3, top + half + GAP, half),
    frame('customer_segments', 4, top, tall),
    { id: newId(), kind: 'FRAME', x: left, y: bottom, width: wide, height: low, text: words('cost_structure') },
    { id: newId(), kind: 'FRAME', x: left + wide + GAP, y: bottom, width: wide, height: low, text: words('revenue_streams') },
  ];
}

/** One frame with its two axes named and a quadrant's name in each corner. */
function impactEffort(input: TemplateInput): Element[] {
  const { at, words, newId } = input;
  const size = 880;
  const x = Math.round(at.x - size / 2);
  const y = Math.round(at.y - size / 2);
  const mid = size / 2;
  const text = (key: string, dx: number, dy: number, width = 320, align?: 'CENTER'): Element => ({ id: newId(), kind: 'TEXT', x: x + dx, y: y + dy, width, height: 40, text: words(key), text_size: 18, ...(align ? { text_align: align } : {}) });
  // An axis attached to nothing: its start at (x, y), its arrow at (x + width, y + height).
  const axis = (fromX: number, fromY: number, toX: number, toY: number): Element => ({
    id: newId(), kind: 'CONNECTOR', from: null, to: null, route: 'STRAIGHT', start: 'NONE', end: 'ARROW',
    x: x + fromX, y: y + fromY, width: toX - fromX, height: toY - fromY,
  });
  // Impact grows upwards and effort to the right, so quick wins stand top left.
  return [
    { id: newId(), kind: 'FRAME', x, y, width: size, height: size, text: '' },
    axis(mid, size - GAP, mid, 2 * GAP), axis(GAP, mid, size - 4 * GAP, mid),
    text('impact', mid - 80, GAP / 2, 160, 'CENTER'), text('effort', size - 4 * GAP + 12, mid - 20, 4 * GAP - 20),
    text('quick_wins', GAP, 2 * GAP), text('major_projects', mid + GAP, 2 * GAP),
    text('fill_ins', GAP, mid + GAP), text('thankless_tasks', mid + GAP, mid + GAP),
  ];
}

/** A table of the journey's five stages across and four rows down, the head row naming the stages. */
function customerJourney(input: TemplateInput): Element[] {
  const { at, words, newId } = input;
  const stages = ['stage_aware', 'stage_consider', 'stage_buy', 'stage_use', 'stage_recommend'];
  const rows = ['row_doing', 'row_thinking', 'row_feeling', 'row_chances'];
  const widths = [200, ...stages.map(() => 240)];
  const width = widths.reduce((sum, each) => sum + each, 0);
  const height = (rows.length + 1) * 80;
  const cells = [['', ...stages.map(words)], ...rows.map((key) => [words(key), ...stages.map(() => '')])];
  return [{
    id: newId(), kind: 'TABLE', x: Math.round(at.x - width / 2), y: Math.round(at.y - height / 2), width, height,
    rows: rows.length + 1, cols: widths.length, col_widths: widths, cells,
  }];
}

/** A question in large words over six notes in a ring, each waiting for an answer. */
function icebreaker(input: TemplateInput): Element[] {
  const { at, words, newId } = input;
  const out: Element[] = [{ id: newId(), kind: 'TEXT', x: Math.round(at.x - 300), y: Math.round(at.y - 30), width: 600, height: 60, text: words('icebreaker_question'), text_size: 28, text_align: 'CENTER' }];
  const radius = 380;
  for (let i = 0; i < 6; i++) {
    const angle = (i / 6) * 2 * Math.PI - Math.PI / 2;
    out.push({
      id: newId(), kind: 'STICKY', x: Math.round(at.x + radius * Math.cos(angle) - NOTE / 2), y: Math.round(at.y + radius * Math.sin(angle) - NOTE / 2),
      width: NOTE, height: NOTE, text: words('answer'), color_token: RETRO_COLOURS[i % RETRO_COLOURS.length],
    });
  }
  return out;
}
