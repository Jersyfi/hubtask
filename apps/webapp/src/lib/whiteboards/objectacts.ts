// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The acts on the chosen objects that the bar's ⋯ and the object's menu offer (the concept's
 * §6.2: a right click, a long press or Shift+F10 opens them in one list), each with its key where
 * `specification-client.md` §11.4 gives it one. One list, so the two never disagree.
 */

import type { MenuItem } from '@hubtask/design-system/components';
import { ALIGNS, MAX_COLS, MAX_ROWS, ROUTES, TURNING, hasHead, isKnownKind, linkHost, runsOf, tableShape, type Align, type Element, type Order, type TreeDirection } from '@hubtask/whiteboard';

/** A route's glyph in the object's menu. */
const ROUTE_GLYPHS = { STRAIGHT: 'move-up-right', ELBOW: 'corner-down-right', CURVED: 'spline' } as const;

import { announcer } from '../announce.svelte.ts';
import { notesInFrame } from '../data/whiteboards.ts';
import { t } from '../i18n/i18n.svelte.ts';
import { BOARD_SHORTCUTS, keyNameCode } from '../shortcuts.ts';
import type { BoardStore } from './store/BoardStore.svelte.ts';
import { copiedCount } from './store/cover.ts';
import { cardKind } from './cards.ts';

/**
 * An act's keys: its first way drawn, key by key, as the palette draws a row's key; every way in
 * `aria-keyshortcuts`. The web build does not read the platform (`shortcuts.ts`), so the list's
 * first way stands for all.
 */
export function keys(id: string): MenuItem['shortcut'] {
  const shortcut = BOARD_SHORTCUTS.find((each) => each.id === `board.${id}`);
  const [way] = shortcut?.drawn ?? [];
  if (!shortcut || !way) return undefined;
  const drawn = way.split(' ').map((key) => { const code = keyNameCode(key); return code ? t(code) : key; });
  return { drawn, aria: shortcut.aria.join(' ') };
}

/** The notes *Task from it* would turn if no cover held one back: a chosen frame's, or the chosen notes and shapes that carry words. */
function taskCandidates(store: BoardStore): Element[] {
  const { chosen, byId } = store;
  if (chosen?.kind === 'FRAME') return notesInFrame(store.elements, chosen);
  return store.selected.map((id) => byId.get(id)).filter((e): e is Element => !!e && !e.locked && (e.kind === 'STICKY' || e.kind === 'SHAPE') && !!(e.text ?? '').trim());
}

/** The notes *Task from it* turns: the candidates, another person's covered notes left out (§10.2). */
export function taskNotes(store: BoardStore): Element[] {
  return taskCandidates(store).filter((e) => !store.covered.has(e.id));
}

/** How many covered notes of someone else *Task from it* leaves out, which the dialog says (§10.2). */
export function coveredLeftOut(store: BoardStore): number {
  return taskCandidates(store).filter((e) => store.covered.has(e.id)).length;
}

/**
 * The object's acts for what is chosen now: the one list the bar's ⋯, a right click, a long press
 * and Shift+F10 open (§11.3). A locked choice keeps what still applies and nothing that would
 * change it (W-10, §5.4); `LOCKED` replaces a kind's bar, so it also replaces the newer kind's
 * *Remove*, which a locked object would refuse.
 */
/** `opening`: the menu's opening that draws them, so a waiting row keeps its place in it. */
export function actsOf(store: BoardStore, opening?: object): MenuItem[] {
  // A reader's menu holds only the acts that look.
  if (!store.writable) return openActs(store);
  const reason = store.connectingReason;
  const acts = allActsOf(store, opening);
  // Before the live document arrives every act that would change the board says why it waits (§3).
  return reason ? acts.map((item) => (LOOKS.has(item.id) || item.id.startsWith('wordlink:') ? item : { ...item, disabledReason: t(reason) })) : acts;
}

/**
 * The object's menu while the live document is awaited: the reason once, as a first row that does
 * nothing, and each waiting act disabled with an empty reason, so the sentence is not repeated.
 */
export function waitingOnce(acts: readonly MenuItem[], reason: string | undefined): MenuItem[] {
  if (!reason) return [...acts];
  const said = t(reason);
  const waiting = acts.map((item) => (item.disabledReason === said ? { ...item, disabledReason: '' } : item));
  return [{ id: 'waits', label: said, icon: 'info', disabledReason: '' }, ...waiting.map((item, i) => (i === 0 ? { ...item, hasSeparatorBefore: true } : item))];
}

/** The acts that change nothing on the board: they stay while the live document is awaited. */
const LOOKS: ReadonlySet<string> = new Set(['copy', 'comment', 'add', 'open', 'file', 'link']);

/** The most links of an object's words its menu lists, the first in reading order. */
const WORD_LINKS_LISTED = 5;

/** The addresses of the links in an object's words, each once, in reading order. */
export function wordLinks(text: string | undefined): string[] {
  const out: string[] = [];
  for (const paragraph of runsOf(text ?? '')) for (const run of paragraph.runs) if (run.href && !out.includes(run.href)) out.push(run.href);
  return out.slice(0, WORD_LINKS_LISTED);
}

/** The acts that only look: a card, a file or a web link opened, and the links in its words. */
function openActs(store: BoardStore): MenuItem[] {
  const { chosen } = store;
  if (!chosen || store.selected.length !== 1) return [];
  return [
    ...(chosen.kind === 'CARD' && store.cardOf(chosen)?.available ? [{ id: 'open', label: cardKind(chosen) === 'ENTRY' ? t('app.whiteboards.card_open_entry') : t('app.whiteboards.card_open', { title: store.cardOf(chosen)?.title ?? '' }), icon: 'external-link' as const, shortcut: keys('edit') }] : []),
    ...(chosen.kind === 'FILE' ? [{ id: 'file', label: t('app.whiteboards.file_open_button'), icon: 'external-link' as const, shortcut: keys('edit') }] : []),
    ...(chosen.kind === 'LINK' && chosen.url ? [{ id: 'link', label: t('app.whiteboards.link_open_button'), icon: 'external-link' as const, shortcut: keys('edit') }] : []),
    // Covered words name no link to this person (§10.2).
    ...(store.covered.has(chosen.id) ? [] : wordLinks(chosen.text).map((href, i) => ({ id: `wordlink:${i}`, label: t('app.whiteboards.words_link_open', { host: linkHost(href) }), icon: 'external-link' as const }))),
  ];
}

function allActsOf(store: BoardStore, opening: object | undefined): MenuItem[] {
  const { chosen, byId } = store;
  const all = store.selected.map((id) => byId.get(id)).filter((e): e is Element => !!e);
  const isGrouped = all.some((e) => !!e.group);
  const allLocked = all.length > 0 && all.every((e) => e.locked);
  /** What align and distribute lay out: the chosen apart from connectors, which follow their ends. */
  const laidOut = all.filter((e) => e.kind !== 'CONNECTOR').length;
  if (allLocked) {
    return [
      { id: 'lock', label: t('app.whiteboards.unlock'), icon: 'lock-open' as const, shortcut: keys('lock') },
      { id: 'copy', label: t('app.whiteboards.copy'), icon: 'copy', shortcut: keys('clipboard.copy') },
      ...(chosen && isKnown(chosen) && chosen.kind !== 'CONNECTOR' ? [{ id: 'connect', label: t('app.whiteboards.connect_to_act'), icon: 'move-up-right' as const }] : []),
      { id: 'comment', label: t('app.whiteboards.comment_here'), icon: 'message-circle' },
    ];
  }
  if (all.length === 1 && chosen && !isKnown(chosen)) return [{ id: 'remove', label: t('app.whiteboards.remove_unknown'), icon: 'trash', isDestructive: true }];
  // The scene's order (`arrange`): copy, duplicate | task, comment, connect | order, turn, lock | delete.
  // Add to the choice (§5.2's alternative) closes the second group; the kind's own acts, which the
  // scene's note does not have, stand in a group of their own before the order.
  const groups: MenuItem[][] = [
    [
      { id: 'copy', label: t('app.whiteboards.copy'), icon: 'copy', shortcut: keys('clipboard.copy') },
      { id: 'duplicate', label: t('app.whiteboards.duplicate'), icon: 'copy', shortcut: keys('duplicate') },
    ],
    [
      ...(taskNotes(store).length > 0 ? [{ id: 'task', label: taskWords(store), icon: 'square-check' as const }] : []),
      { id: 'comment', label: t('app.whiteboards.comment_here'), icon: 'message-circle' },
      ...(chosen?.kind === 'CONNECTOR' || (chosen && !isKnown(chosen)) ? [] : [{ id: 'connect', label: t('app.whiteboards.connect_to_act'), icon: 'move-up-right' as const }]),
      { id: 'add', label: t('app.whiteboards.add_to_selection'), icon: 'plus' },
    ],
    [
      ...(chosen && chosen.kind !== 'CARD' && chosen.kind !== 'STROKE' && chosen.kind !== 'LINK' && isKnown(chosen)
        ? [{ id: 'edit', label: t(chosen.kind === 'CONNECTOR' ? 'app.whiteboards.connector_label_edit' : 'app.whiteboards.edit_words'), icon: 'pencil' as const, shortcut: keys('edit') }] : []),
      ...openActs(store),
      ...(chosen?.kind === 'LINK' ? [{ id: 'address', label: t('app.whiteboards.link_address'), icon: 'link' as const }] : []),
      // The twenty outlines are pictures in the bar's popover (L-8): the menu opens it rather than listing them.
      ...(chosen?.kind === 'SHAPE' ? [{ id: 'outline', label: t('app.whiteboards.outline_pick'), icon: 'shapes' as const }] : []),
      // Each route by its own glyph, the one the line takes ticked.
      ...(chosen?.kind === 'CONNECTOR' ? ROUTES.map((each) => ({ id: `route:${each}`, label: t(`app.whiteboards.route_${each.toLowerCase()}`), icon: ROUTE_GLYPHS[each], isChecked: each === (chosen.route ?? 'STRAIGHT') })) : []),
      // Between two entry cards, for whoever may write the start's entry (§11.6, UC-CNV-02 check 13).
      ...(chosen?.kind === 'CONNECTOR' ? dependencyActs(store, chosen, opening) : []),
      ...(chosen?.kind === 'CONNECTOR' ? [
        { id: 'sides.auto', label: t('app.whiteboards.connector_sides_auto'), icon: 'move-up-right' as const },
        { id: 'swap', label: t('app.whiteboards.connector_swap'), icon: 'move-up-right' as const },
      ] : []),
      // A table's rows and columns (§7.4): around the chosen cell, else at the ends; none has a key.
      ...(chosen?.kind === 'TABLE' ? tableActs(store, chosen) : []),
      // Tidy as tree, in three directions, where the object holds a tree (§5.6); it has no key.
      ...(chosen && chosen.kind !== 'CONNECTOR' && isKnown(chosen) && store.elements.some((e) => e.kind === 'CONNECTOR' && (e.from === chosen.id || e.to === chosen.id))
        ? TREE_DIRECTIONS.map((how) => ({ id: `tree:${how}`, label: t(`app.whiteboards.tree_${how.toLowerCase()}`), icon: 'git-branch' as const })) : []),
      ...(laidOut > 1 ? ALIGNS.map((how) => ({ id: `align:${how}`, label: t(`app.whiteboards.align_${how}`), icon: ALIGN_ICONS[how] })) : []),
      ...(laidOut > 2 ? (['x', 'y'] as const).map((axis) => ({ id: `distribute:${axis}`, label: t(`app.whiteboards.distribute_${axis}`), icon: DISTRIBUTE_ICONS[axis] })) : []),
      ...(all.length > 1 ? [{ id: 'grid', label: t('app.whiteboards.arrange'), icon: 'layout-grid' as const }] : []),
      ...(isGrouped ? [{ id: 'ungroup', label: t('app.whiteboards.ungroup'), icon: 'group' as const, shortcut: keys('ungroup') }]
        : all.length > 1 ? [{ id: 'group', label: t('app.whiteboards.group'), icon: 'group' as const, shortcut: keys('group') }] : []),
    ],
    [
      ...ORDERS.map((how) => ({ id: `order:${how}`, label: t(`app.whiteboards.order_${how}`), icon: 'layers' as const, shortcut: keys(`order.${how}`) })),
      ...(all.some((e) => TURNING.has(e.kind)) ? [{ id: 'rotate', label: t('app.whiteboards.rotate_90'), icon: 'rotate-cw' as const }] : []),
      { id: 'lock', label: t('app.whiteboards.lock'), icon: 'lock', shortcut: keys('lock') },
    ],
    [{ id: 'remove', label: t('app.whiteboards.remove'), icon: 'trash', isDestructive: true, shortcut: keys('remove') }],
  ];
  return groups.filter((group) => group.length > 0).flatMap((group, i) => group.map((item, k) => (k === 0 && i > 0 ? { ...item, hasSeparatorBefore: true } : item)));
}

/** A table's acts in its menu: the head row, a row and a column put in or taken out (§7.4, §11.3). */
function tableActs(store: BoardStore, table: Element): MenuItem[] {
  const cells = store.chosenCells?.id === table.id ? store.chosenCells : undefined;
  const { rows, cols } = tableShape(table);
  const rowsFull = rows >= MAX_ROWS ? t('app.whiteboards.table_rows_full', { maximum: String(MAX_ROWS) }) : undefined;
  const colsFull = cols >= MAX_COLS ? t('app.whiteboards.table_cols_full', { maximum: String(MAX_COLS) }) : undefined;
  const head: MenuItem = { id: 'table:head', label: t('app.whiteboards.table_head'), icon: 'table', isChecked: hasHead(table) };
  if (!cells) {
    return [
      head,
      { id: 'table:row.end', label: t('app.whiteboards.table_row_add_hint'), icon: 'plus', disabledReason: rowsFull },
      { id: 'table:col.end', label: t('app.whiteboards.table_col_add_hint'), icon: 'plus', disabledReason: colsFull },
    ];
  }
  return [
    head,
    { id: 'table:row.above', label: t('app.whiteboards.table_row_above'), icon: 'chevron-up', disabledReason: rowsFull },
    { id: 'table:row.below', label: t('app.whiteboards.table_row_below'), icon: 'chevron-down', disabledReason: rowsFull },
    { id: 'table:col.left', label: t('app.whiteboards.table_col_left'), icon: 'chevron-left', disabledReason: colsFull },
    { id: 'table:col.right', label: t('app.whiteboards.table_col_right'), icon: 'chevron-right', disabledReason: colsFull },
    { id: 'table:row.remove', label: t('app.whiteboards.table_row_remove'), icon: 'trash', isDestructive: true, disabledReason: rows <= 1 ? t('app.whiteboards.table_least') : undefined },
    { id: 'table:col.remove', label: t('app.whiteboards.table_col_remove'), icon: 'trash', isDestructive: true, disabledReason: cols <= 1 ? t('app.whiteboards.table_least') : undefined },
  ];
}

/** Runs a table's act of the menu on its chosen cell's row and column, or at its ends. */
function runTableAct(store: BoardStore, table: Element, act: string): void {
  const cells = store.chosenCells?.id === table.id ? store.chosenCells : undefined;
  const { rows, cols } = tableShape(table);
  const row = cells?.focus.row ?? rows - 1;
  const col = cells?.focus.col ?? cols - 1;
  if (act === 'head') store.toggleHead(table.id);
  else if (act === 'row.end') store.insertLine(table.id, 'row', rows);
  else if (act === 'col.end') store.insertLine(table.id, 'col', cols);
  else if (act === 'row.above') store.insertLine(table.id, 'row', row);
  else if (act === 'row.below') store.insertLine(table.id, 'row', row + 1);
  else if (act === 'col.left') store.insertLine(table.id, 'col', col);
  else if (act === 'col.right') store.insertLine(table.id, 'col', col + 1);
  else if (act === 'row.remove') store.removeLine(table.id, 'row', row);
  else if (act === 'col.remove') store.removeLine(table.id, 'col', col);
}

/** *Task from it* in words: one task, or as many as the notes it turns. */
export function taskWords(store: BoardStore): string {
  const notes = taskNotes(store);
  return notes.length > 1 || store.chosen?.kind === 'FRAME' ? t('app.whiteboards.make_entries', { count: String(notes.length) }) : t('app.whiteboards.make_entry');
}

const isKnown = (e: Element) => isKnownKind(e.kind);

/** *Tidy as tree*'s three directions, in the scene's order. */
const TREE_DIRECTIONS: readonly TreeDirection[] = ['RIGHT', 'DOWN', 'BOTH'];

/** The order acts in the scene's order: one layer at a time first, then to either end. */
const ORDERS: readonly Order[] = ['forward', 'backward', 'front', 'back'];

/** Each way to align by the glyph that draws it (scene arrange). */
export const ALIGN_ICONS = {
  left: 'align-start-vertical', center: 'align-center-vertical', right: 'align-end-vertical',
  top: 'align-start-horizontal', middle: 'align-center-horizontal', bottom: 'align-end-horizontal',
} as const satisfies Record<Align, string>;
export const DISTRIBUTE_ICONS = { x: 'align-horizontal-distribute-center', y: 'align-vertical-distribute-center' } as const;

/**
 * *Make it a dependency*, its description naming which entry blocks which. Disabled while the
 * reader's role is read, where it could not be checked, and where it was refused, each with its
 * reason: the quieter line then is the menu's reason line, of the description's height, so the row
 * and those below keep their places.
 */
function dependencyActs(store: BoardStore, connector: Element, opening: object | undefined): MenuItem[] {
  const row = store.dependencyRow(connector, opening);
  if (!row) return [];
  const joined = store.dependencyOf(connector);
  const names = { start: joined?.start.key ?? joined?.start.title ?? '', end: joined?.end.key ?? joined?.end.title ?? '' };
  const act: MenuItem = { id: 'dependency', label: t('app.whiteboards.dependency_make'), icon: 'git-branch', description: t('app.whiteboards.dependency_says', names) };
  if (row === 'offered') return [act];
  const reason = row === 'waiting' ? 'app.whiteboards.dependency_waiting' : row === 'unchecked' ? 'app.whiteboards.dependency_unchecked' : 'app.whiteboards.dependency_refused';
  return [{ ...act, description: undefined, disabledReason: t(reason, { start: names.start }) }];
}

/** Runs an act of the list on what is chosen. */
export function runAct(store: BoardStore, id: string): void {
  const one = store.chosen;
  if (id === 'copy') {
    const text = JSON.stringify(store.copied(store.selected));
    const count = copiedCount(store.chosenAll(), store.covered);
    void navigator.clipboard?.writeText(text).then(() => { if (count > 0) announcer.say(t('app.whiteboards.copied', { count: String(count) })); });
  } else if (id === 'comment') void store.commentHere();
  else if (id === 'lock') store.lockAll(store.selected.map((each) => store.byId.get(each)).filter((e): e is Element => !!e));
  else if (id === 'edit' && one) store.edit(one.id);
  else if (id === 'open' && one) store.openCard(one);
  else if (id === 'file' && one) void store.openFile(one.media_id);
  else if (id === 'link' && one?.url) store.openAddress(one.url);
  else if (id.startsWith('wordlink:') && one) { const href = wordLinks(one.text)[Number(id.slice(9))]; if (href) store.openAddress(href); }
  else if (id === 'outline') store.asked = 'shape.outline';
  else if (id.startsWith('route:') && one) store.restyle({ route: id.slice(6) as Element['route'] });
  else if (id === 'sides.auto') store.restyle({ from_side: null, to_side: null });
  else if (id === 'swap' && one) store.swapEnds(one);
  else if (id === 'dependency' && one) void store.makeDependency(one);
  else if (id.startsWith('tree:')) store.tidyTree(id.slice(5) as TreeDirection);
  else if (id === 'connect' || id === 'add' || id === 'address') { store.picking = id; store.pickedId = id === 'address' ? one?.url ?? '' : ''; }
  else if (id === 'group') store.group();
  else if (id === 'grid') store.tidyGrid();
  else if (id.startsWith('align:')) store.align(id.slice(6) as Align);
  else if (id.startsWith('distribute:')) store.distributeAll(id.slice(11) as 'x' | 'y');
  else if (id.startsWith('order:')) store.order(id.slice(6) as Order);
  else if (id === 'rotate') store.turnBy(90);
  else if (id === 'ungroup') store.ungroup();
  else if (id === 'duplicate') store.duplicate();
  else if (id === 'remove') store.remove();
  else if (id.startsWith('table:') && one?.kind === 'TABLE') runTableAct(store, one, id.slice(6));
}
