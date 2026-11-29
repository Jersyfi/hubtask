// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The acts on the chosen objects that the bar's ⋯ and the object's menu offer (the concept's
 * §6.2: a right click, a long press or Shift+F10 opens them in one list), each with its key where
 * `specification-client.md` §11.4 gives it one. One list, so the two never disagree.
 */

import type { MenuItem } from '@hubtask/design-system/components';
import { ROUTES, SHAPES, copy, isKnownKind, type Element, type Shape } from '@hubtask/whiteboard';

import { announcer } from '../announce.svelte.ts';
import { notesInFrame } from '../data/whiteboards.ts';
import { t } from '../i18n/i18n.svelte.ts';
import { BOARD_SHORTCUTS, keyNameCode } from '../shortcuts.ts';
import type { BoardStore } from './store/BoardStore.svelte.ts';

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

/** The notes *Task from it* turns: a chosen frame's, or the chosen notes and shapes that carry words. */
export function taskNotes(store: BoardStore): Element[] {
  const { chosen, byId } = store;
  if (chosen?.kind === 'FRAME') return notesInFrame(store.elements, chosen);
  return store.selected.map((id) => byId.get(id)).filter((e): e is Element => !!e && !e.locked && (e.kind === 'STICKY' || e.kind === 'SHAPE') && !!(e.text ?? '').trim());
}

/** The menu's acts for what is chosen now; the object's menu adds the bar's own in front (`withBar`). */
export function actsOf(store: BoardStore, withBar: boolean): MenuItem[] {
  const { chosen, byId } = store;
  const all = store.selected.map((id) => byId.get(id)).filter((e): e is Element => !!e);
  const isGrouped = all.some((e) => !!e.group);
  const allLocked = all.length > 0 && all.every((e) => e.locked);
  // A locked choice keeps what still applies, and nothing that would change it (W-10, §5.4).
  if (allLocked) {
    return [
      ...(withBar ? [{ id: 'lock', label: t('app.whiteboards.unlock'), icon: 'lock-open' as const, shortcut: keys('lock') }] : []),
      { id: 'copy', label: t('app.whiteboards.copy'), icon: 'copy', shortcut: keys('clipboard.copy') },
      ...(chosen && isKnown(chosen) && chosen.kind !== 'CONNECTOR' ? [{ id: 'connect', label: t('app.whiteboards.connect_to'), icon: 'move-up-right' as const }] : []),
      { id: 'comment', label: t('app.whiteboards.comment_here'), icon: 'message-circle' },
    ];
  }
  return [
    ...(withBar ? [
      { id: 'copy', label: t('app.whiteboards.copy'), icon: 'copy' as const, shortcut: keys('clipboard.copy') },
      { id: 'duplicate', label: t('app.whiteboards.duplicate'), icon: 'copy' as const, shortcut: keys('duplicate') },
      ...(taskNotes(store).length > 0 ? [{ id: 'task', label: taskWords(store), icon: 'square-check' as const, hasSeparatorBefore: true }] : []),
      { id: 'comment', label: t('app.whiteboards.comment_here'), icon: 'message-circle' as const, hasSeparatorBefore: taskNotes(store).length === 0 },
    ] : []),
    ...(chosen && chosen.kind !== 'CARD' && chosen.kind !== 'CONNECTOR' && chosen.kind !== 'STROKE' && chosen.kind !== 'LINK' && isKnown(chosen) ? [{ id: 'edit', label: t('app.whiteboards.edit_words'), icon: 'pencil' as const, shortcut: keys('edit') }] : []),
    ...(chosen?.kind === 'CARD' && store.cardOf(chosen)?.available ? [{ id: 'open', label: t('app.whiteboards.card_open_entry'), icon: 'arrow-right' as const, shortcut: keys('edit') }] : []),
    ...(chosen?.kind === 'FILE' ? [{ id: 'file', label: t('app.whiteboards.file_open_button'), icon: 'file-text' as const, shortcut: keys('edit') }] : []),
    ...(chosen?.kind === 'SHAPE' ? SHAPES.map((each) => ({ id: `shape:${each}`, label: t(`app.whiteboards.shape_${each.toLowerCase()}`), icon: 'shapes' as const })) : []),
    ...(chosen?.kind === 'CONNECTOR' ? ROUTES.map((each) => ({ id: `route:${each}`, label: t(`app.whiteboards.route_${each.toLowerCase()}`), icon: 'move-up-right' as const })) : []),
    ...(chosen?.kind === 'LINK' ? [{ id: 'address', label: t('app.whiteboards.link_address'), icon: 'link' as const }] : []),
    ...(chosen?.kind === 'CONNECTOR' || (chosen && !isKnown(chosen)) ? [] : [{ id: 'connect', label: t('app.whiteboards.connect_to'), icon: 'move-up-right' as const, hasSeparatorBefore: true }]),
    { id: 'add', label: t('app.whiteboards.add_to_selection'), icon: 'plus' },
    ...(all.length > 1 ? [{ id: 'grid', label: t('app.whiteboards.arrange'), icon: 'layout-grid' as const }] : []),
    ...(isGrouped ? [{ id: 'ungroup', label: t('app.whiteboards.ungroup'), icon: 'group' as const }] : all.length > 1 ? [{ id: 'group', label: t('app.whiteboards.group'), icon: 'group' as const }] : []),
    ...(withBar ? [] : [{ id: 'duplicate', label: t('app.whiteboards.duplicate'), icon: 'copy' as const, shortcut: keys('duplicate') }]),
    ...(chosen ? [{ id: 'front', label: t('app.whiteboards.front'), icon: 'layers' as const }, { id: 'back', label: t('app.whiteboards.back'), icon: 'layers' as const }] : []),
    ...(withBar ? [{ id: 'lock', label: t('app.whiteboards.lock'), icon: 'lock' as const, hasSeparatorBefore: true, shortcut: keys('lock') }] : []),
    { id: 'remove', label: t('app.whiteboards.remove'), icon: 'trash', isDestructive: true, hasSeparatorBefore: true, shortcut: keys('remove') },
  ];
}

/** *Task from it* in words: one task, or as many as the notes it turns. */
export function taskWords(store: BoardStore): string {
  const notes = taskNotes(store);
  return notes.length > 1 || store.chosen?.kind === 'FRAME' ? t('app.whiteboards.make_entries', { count: String(notes.length) }) : t('app.whiteboards.make_entry');
}

/** The menu of an object from a newer Hubtask: it is kept whole, and only taken off (§11.3). */
export function unknownActs(): MenuItem[] {
  return [{ id: 'remove', label: t('app.whiteboards.remove'), icon: 'trash', isDestructive: true }];
}

const isKnown = (e: Element) => isKnownKind(e.kind);

/** Runs an act of the list on what is chosen. */
export function runAct(store: BoardStore, id: string): void {
  const one = store.chosen;
  const { model } = store;
  if (id === 'copy') {
    const text = JSON.stringify(copy(store.elements, store.selected));
    void navigator.clipboard?.writeText(text).then(() => announcer.say(t('app.whiteboards.copied', { count: String(store.selected.length) })));
  } else if (id === 'comment') store.commentHere();
  else if (id === 'lock') store.lockAll(store.selected.map((each) => store.byId.get(each)).filter((e): e is Element => !!e));
  else if (id === 'edit' && one) store.edit(one.id);
  else if (id === 'open' && one) store.openCard(one);
  else if (id === 'file' && one) void store.openFile(one.media_id);
  else if (id.startsWith('shape:') && one) model.update(one.id, { shape: id.slice(6) as Shape });
  else if (id.startsWith('route:') && one) model.update(one.id, { route: id.slice(6) as Element['route'] });
  else if (id === 'connect' || id === 'add' || id === 'address') { store.picking = id; store.pickedId = id === 'address' ? one?.url ?? '' : ''; }
  else if (id === 'group') store.group();
  else if (id === 'grid') store.arrangeGrid(store.selected.map((each) => store.byId.get(each)).filter((e): e is Element => !!e));
  else if (id === 'ungroup') store.ungroup();
  else if (id === 'duplicate') store.duplicate();
  else if (id === 'front' && one) model.front(one.id);
  else if (id === 'back' && one) model.back(one.id);
  else if (id === 'remove') store.remove();
}
