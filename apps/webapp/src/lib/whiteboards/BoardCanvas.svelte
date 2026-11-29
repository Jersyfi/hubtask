<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A whiteboard drawn and drawn on (M4, UC-CNV-01 … UC-CNV-05): an infinite canvas of sticky
  // notes, shapes, text, connectors attached to objects, frames, cards of entries, freehand strokes
  // and web links, bound to the board's live document, so several people draw at once and see each
  // other's cursors. A reader is connected read-only: they see the drawing live and draw nothing.
  // Only what the viewport shows is drawn (`culled`).
  //
  // **A card is never a copy** (P-19): it names its entry, and what it shows is resolved for the
  // reader; ticking it completes the entry. A sticky note becomes an entry through the ordinary
  // creation of an entry, held to the type's form, and is then that entry's card in its place.
  //
  // **Votes and the timer** live in the live document beside the objects (`Facilitation`), never in
  // the saved scene; an anonymous session keeps each person's votes under a key their device minted.
  //
  // The keyboard reaches everything (research §4.7): Tab and Shift+Tab walk the objects, the
  // arrows move the chosen one, N puts a sticky note in the middle, Enter edits its words, V votes,
  // Ctrl or ⌘ with C, X, V and D copy, cut, paste and duplicate, Delete takes it off; the choice is
  // announced.

  import { tick as settled, untrack, type Snippet } from 'svelte';
  import { tokens } from '@hubtask/design-system';
  import {
    FloatingBar, Icon, IconButton, VisuallyHidden, type MenuItem,
  } from '@hubtask/design-system/components';
  import type {
    WhiteboardCommentList, WhiteboardRead,
  } from '@hubtask/sync-engine';
  import {
    bounds, box, copy,
    elementId, fit, paste, readCopied,
    strokesOf, toBoard, 
    type Element, type ElementKind, type Pen, type Point, 
  } from '@hubtask/whiteboard';

  import { announcer } from '../announce.svelte.ts';
  import { keyAct } from './keymap.ts';
  import { isLevelWithIslands } from './islands.ts';
  import { neighbourOf } from './dock.ts';
  import { BoardStore } from './store/BoardStore.svelte.ts';
  import { wheeled } from './tools/hand.ts';
  import { IDLE, handleDown, pointerDown, pointerMove, pointerUp, type RouterState } from './tools/router.ts';
  import type { CommandEffect, PointerInfo, Step, World } from './tools/types.ts';
  import { viewCentre } from './peers.ts';
  import { Presence } from './store/presence.svelte.ts';
  import { SessionState } from './store/sessionstate.svelte.ts';
  import BoardList from './BoardList.svelte';
  import { type BoardStart } from './BoardTemplates.svelte';
  import BoardSvg from './stage/BoardSvg.svelte';
  import BoardDock from './chrome/BoardDock.svelte';
  import FirstUse from './chrome/FirstUse.svelte';
  import AddressDialog from './chrome/dialogs/AddressDialog.svelte';
  import ConnectDialog from './chrome/dialogs/ConnectDialog.svelte';
  import EntryDialog from './chrome/dialogs/EntryDialog.svelte';
  import RestoreDialog from './chrome/dialogs/RestoreDialog.svelte';
  import TemplateDialog from './chrome/dialogs/TemplateDialog.svelte';
  import ViewIsland from './chrome/ViewIsland.svelte';
  import SelectionBar from './chrome/SelectionBar.svelte';
  import BoardPane from './chrome/panes/BoardPane.svelte';
  import SessionStrip from './chrome/SessionStrip.svelte';
  import StepsIsland from './chrome/StepsIsland.svelte';
  import PeopleIsland from './chrome/PeopleIsland.svelte';
  import TitleIsland from './chrome/TitleIsland.svelte';
  import type { RenderContext } from './stage/render/context.ts';
  import { actor } from '../data/account.svelte.ts';
  import { accounts } from '../data/accounts.svelte.ts';
  import { engine } from '../data/engine.ts';
  import { media } from '../data/media.svelte.ts';
  import {
    BOARD_COLOURS, boardCommentsPath, cardEntries, peerColour, 
    placeCarried, whiteboards,
  } from '../data/whiteboards.svelte.ts';
  import { toast } from '../frame/toasts.svelte.ts';
  import { viewport } from '../frame/viewport.svelte.ts';
  import { t } from '../i18n/i18n.svelte.ts';

  interface Props {
    board: WhiteboardRead;
    /** The hub's collections, offered to hold a sticky note made an entry (UC-CNV-02). */
    collections: readonly { id: string; name: string; settings?: { entry_types?: Record<string, readonly string[]> } }[];
    onnavigate: (path: string) => void;
    /** The board's name and its star, in the top-left island beside the way back. */
    heading: Snippet;
    /** Where the way back in the top-left island leads: the hub's boards. */
    back?: string;
    /** The screen's own verbs on the board (rename, the trash), at the end of the board's menu. */
    boardMenu?: { items: readonly MenuItem[]; onselect: (id: string) => void };
    /** A board just made: an empty one opens with the templates as a sheet (scene wnew). */
    isNew?: boolean;
    /** What the new board's sheet was answered with, a template or blank. */
    onbegin?: (choice: BoardStart) => void;
    /** A thread to open at once, from the home's comments to the reader (scene whome 4). */
    thread?: string;
  }

  const { board, collections, onnavigate, heading, back, boardMenu, isNew = false, onbegin, thread }: Props = $props();



  const store = new BoardStore(untrack(() => board), (path) => onnavigate(path));
  // One pane open at a time beside the canvas, closed until its control opens it; a thread asked for opens the comments.
  if (untrack(() => thread)) store.pane = 'comments';
  store.openThread = untrack(() => thread);
  const { writable, model, doc, session } = store;
  const saved = untrack(() => (board.elements ?? []) as Element[]);
  const elements = $derived(store.elements);
  const makers = $derived(store.makers);
  const pen = $derived<Pen>(store.tool === 'HIGHLIGHTER' ? 'HIGHLIGHTER' : 'PEN');
  /** A tablet: the frame's middle widths, where the dock and the corner share the foot only one above the other. */
  /** On a touch screen the pen, finger and two-finger tap are said once above the dock, until first used. */
  let hasTouched = $state(false);
  /** The session bar stands level with the top islands at the centre, below them where it would touch one (W-5). */
  const isSessionLevel = $derived.by(() => {
    const { title, people, titleWidth, peopleWidth, sessionWidth } = store.islands;
    return !title || !people || isLevelWithIslands(store.view.width, sessionWidth, [titleWidth, peopleWidth], Math.min(title.offsetLeft, people.offsetLeft));
  });
  /** The new board's sheet (scene wnew): open on a board just made and still empty. */
  store.isBeginning = untrack(() => isNew) && writable && saved.length === 0;

  const byId = $derived(store.byId);
  const shown = $derived(store.shown(store.view, 200));
  const frames = $derived(store.frames);
  const chosen = $derived(store.chosen);
  const viewBox = $derived(`${store.view.x} ${store.view.y} ${store.view.width / store.view.zoom} ${store.view.height / store.view.zoom}`);

  // A board opens showing all it holds, never larger than its own size, once the stage has been
  // measured - unless its address names a frame, which the live document's sync then opens on.
  let isFitted = false;
  $effect(() => {
    if (isFitted || store.view.width <= 1 || store.view.height <= 1) return;
    untrack(() => {
      isFitted = true;
      if (location.hash.length > 1) return;
      const first = viewport.isCompact ? elements.find((e) => e.kind === 'FRAME') : undefined;
      if (first) { store.view = fit(store.view, box(first)); return; }
      const all = bounds(elements);
      if (!all) return;
      const fitted = fit(store.view, all);
      store.view = fitted.zoom <= 1 ? fitted : { ...store.view, zoom: 1, x: (all.left + all.right) / 2 - store.view.width / 2, y: (all.top + all.bottom) / 2 - store.view.height / 2 };
    });
  });

  // --- The live document ---------------------------------------------------------------------------

  $effect(() => {
    return untrack(() => {
      const stopSession = session.observe(sessionState.changed);
      const disconnect = store.connect({
        awareness: { name: actor.account?.display_name ?? '', view: viewCentre(store.view) },
        onPeers: presence.changed,
        onSynced: () => {
          // An address naming a frame (`/whiteboards/<id>#<frame>`, a page's embed) opens on it.
          const named = decodeURIComponent(location.hash.slice(1));
          const target = named ? model.get(named) : undefined;
          if (target?.kind === 'FRAME') { store.view = fit(store.view, box(target)); store.selected = [target.id]; }
        },
      });
      return () => {
        stopSession();
        disconnect();
      };
    });
  });

  // --- Who else is here (research §4.1: cursors, presence, follow) ---------------------------------

  const presence = new Presence(() => store.connection, doc.clientID, store);

  $effect(() => {
    void store.view.x; void store.view.y; void store.view.zoom;
    untrack(() => presence.tell());
  });

  // --- Cards, resolved for the reader --------------------------------------------------------------

  const entryIds = $derived(cardEntries(elements).join(','));
  $effect(() => {
    const ids = entryIds;
    if (!ids) return;
    untrack(() => void store.resolveCards(ids.split(',')));
  });

  const makerIds = $derived([...new Set(makers.values())].sort().join(','));
  $effect(() => {
    const ids = makerIds;
    if (ids) untrack(() => accounts.resolve(ids.split(',')));
  });
  const makerName = (e: Element) => store.makerName(e);
  const cardOf = (e: Element) => store.cardOf(e);
  const tick = (e: Element) => store.tick(e);

  // --- Drawing -------------------------------------------------------------------------------------

  function centre(): Point {
    return { x: store.view.x + store.view.width / store.view.zoom / 2, y: store.view.y + store.view.height / store.view.zoom / 2 };
  }

  function put(kind: ElementKind, at: Point, extra: Partial<Element> = {}): string | undefined {
    return store.put(kind, at, extra);
  }

  const wordsOf = (e: Element) => store.wordsOf(e);

  let editor = $state<HTMLTextAreaElement | undefined>(undefined);
  const edit = (id: string) => store.edit(id);
  const commitEdit = () => store.commitEdit();

  // --- Pointer: the tools' reducers decide, this carries out what they answer (tools/router.ts) -----

  let router = $state.raw<RouterState>(IDLE);
  const gesture = $derived(router.gesture);
  const guides = $derived(gesture?.kind === 'move' ? gesture.guides : []);

  function pointOf(event: PointerEvent | WheelEvent | MouseEvent): Point {
    const rect = store.parts.surface?.getBoundingClientRect();
    return toBoard(store.view, { x: event.clientX - (rect?.x ?? 0), y: event.clientY - (rect?.y ?? 0) });
  }

  function pointerOf(event: PointerEvent): PointerInfo {
    return { id: event.pointerId, type: event.pointerType, client: { x: event.clientX, y: event.clientY }, at: pointOf(event), shift: event.shiftKey, time: performance.now() };
  }

  const world = (): World => ({
    tool: store.tool, isWritable: writable, spaceHeld: store.spaceHeld, isGridOn: store.isGridOn, view: store.view, selected: store.selected, shown, hitAt: (at) => store.hitAt(at), get: (id) => model.get(id),
  });

  function run(step: Step<RouterState>, event: Event) {
    router = step.state;
    for (const effect of step.effects) {
      if (effect.kind === 'view') store.view = effect.view;
      else if (effect.kind === 'keep-focus') event.preventDefault();
      else if (effect.kind === 'command') perform(effect);
      else if (effect.kind === 'release') { try { store.parts.surface?.releasePointerCapture(effect.pointer); } catch { /* never captured */ } }
      else if (effect.isTried) { try { store.parts.surface?.setPointerCapture(effect.pointer); } catch { /* ended already */ } }
      else store.parts.surface?.setPointerCapture(effect.pointer);
    }
  }

  function perform(effect: CommandEffect) {
    switch (effect.id) {
      case 'select.choose': store.choose([...effect.args.ids]); break;
      case 'select.set': store.selected = [...effect.args.ids]; break;
      case 'move.by': model.move(effect.args.ids, effect.args.dx, effect.args.dy); break;
      case 'resize.to': model.update(effect.args.id, { width: effect.args.width, height: effect.args.height }); break;
      case 'object.put': {
        const id = put(effect.args.kind, effect.args.at);
        if (id && (model.get(id)?.kind ?? '') !== 'FRAME') {
          edit(id);
          void settled().then(() => editor?.focus());
        }
        break;
      }
      case 'connector.add':
        if (effect.args.announce) store.connectTo(effect.args.from, effect.args.to);
        else model.add({ id: elementId(), kind: 'CONNECTOR', from: effect.args.from, to: effect.args.to, route: 'STRAIGHT', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0 });
        break;
      case 'strokes.add': {
        const strokes = strokesOf(effect.args.points, pen, () => elementId(), pen === 'HIGHLIGHTER' ? 'amber' : undefined);
        if (!model.addAll(strokes, actor.account?.id)) toast.show({ text: t('whiteboards.too_many_elements', { maximum: '5000' }), tone: 'danger' });
        break;
      }
      case 'strokes.erase': model.remove(effect.args.ids); break;
      case 'comment.place':
        store.commentAt = effect.args.at;
        store.openThread = undefined;
        void store.openPane('comments');
        break;
      case 'link.ask':
        store.linkAt = effect.args.at;
        store.linkDraft = '';
        store.isLinking = true;
        break;
      case 'history.undo': store.undo(); break;
      case 'tool.used': store.used(); break;
    }
  }

  function down(event: PointerEvent) {
    if (event.pointerType !== 'mouse') hasTouched = true;
    if (store.editing) commitEdit();
    if (presence.following !== undefined) presence.following = undefined;
    run(pointerDown(router, pointerOf(event), world()), event);
  }

  function moveTo(event: PointerEvent) {
    const pointer = pointerOf(event);
    presence.tell(pointer.at);
    run(pointerMove(router, pointer, world()), event);
  }

  function up(event: PointerEvent) {
    run(pointerUp(router, pointerOf(event), world()), event);
  }

  /** Dragging one of the chosen object's edge handles draws an arrow to where it is let go (W-4); the corner sizes it. */
  function handleStart(event: PointerEvent, e: Element) {
    event.stopPropagation();
    run(handleDown(router, pointerOf(event), 'connect', e), event);
  }

  function resizeStart(event: PointerEvent, e: Element) {
    event.stopPropagation();
    run(handleDown(router, pointerOf(event), 'resize', e), event);
  }

  /** "+" beside a note, or Tab while writing in it: the next note, the same colour, and its words. */
  function addNeighbour(of: Element) {
    const id = put(of.kind === 'SHAPE' ? 'SHAPE' : 'STICKY', neighbourOf(of), { color_token: of.color_token, width: of.width, height: of.height });
    if (id) edit(id);
  }

  function wheel(event: WheelEvent) {
    event.preventDefault();
    presence.following = undefined;
    const rect = store.parts.surface?.getBoundingClientRect();
    store.view = wheeled(store.view, { x: event.clientX - (rect?.x ?? 0), y: event.clientY - (rect?.y ?? 0) }, { deltaX: event.deltaX, deltaY: event.deltaY, zooms: event.ctrlKey || event.metaKey });
  }

  // --- Keyboard and clipboard ----------------------------------------------------------------------

  function key(event: KeyboardEvent) {
    const order = elements.filter((e) => e.kind !== 'CONNECTOR');
    const asked = keyAct(
      { key: event.key, shift: event.shiftKey, ctrl: event.ctrlKey, meta: event.metaKey, alt: event.altKey },
      { isWritable: writable, isEditing: !!store.editing, order: order.map((e) => e.id), selected: store.selected, chosen: chosen?.kind, tool: store.tool, isVoting: !!sessionState.voting?.open },
    );
    if (!asked) return;
    if (asked.prevents) event.preventDefault();
    const { act } = asked;
    switch (act.id) {
      case 'choose.next': {
        const next = byId.get(act.target);
        if (!next) break;
        store.selected = [next.id];
        store.choose([next.id]);
        const b = box(next);
        const seen = { x: store.view.x, y: store.view.y, w: store.view.width / store.view.zoom, h: store.view.height / store.view.zoom };
        if (b.left < seen.x || b.top < seen.y || b.right > seen.x + seen.w || b.bottom > seen.y + seen.h) {
          store.view = { ...store.view, x: b.left - seen.w / 4, y: b.top - seen.h / 4 };
        }
        break;
      }
      case 'escape':
        if (act.leavesBoard) (store.parts.tools ?? store.parts.zoombar)?.querySelector<HTMLElement>('button, select, input')?.focus();
        store.selected = []; store.tool = 'select'; store.held = false; presence.following = undefined; store.commentAt = undefined;
        break;
      case 'hand.hold': store.spaceHeld = true; break;
      case 'choose.all':
        store.choose(order.map((e) => e.id));
        announcer.say(t('app.whiteboards.chose_all', { count: String(store.selected.length) }));
        break;
      case 'card.open': if (chosen) store.openCard(chosen); break;
      case 'file.open': if (chosen) void store.openFile(chosen.media_id); break;
      case 'history.undo': store.undo(); break;
      case 'history.redo': store.redo(); break;
      case 'card.tick': if (chosen) void tick(chosen); break;
      case 'duplicate': store.duplicate(); break;
      case 'move.by': model.move(store.selected, act.dx, act.dy); break;
      case 'remove': store.remove(); break;
      case 'edit': if (chosen) edit(chosen.id); break;
      case 'vote': if (chosen) sessionState.vote(chosen.id); break;
      case 'note.put': { const id = put('STICKY', centre()); if (id) edit(id); break; }
      case 'tool.pick': store.pickTool(act.tool, false); break;
    }
  }

  function keyUp(event: KeyboardEvent) {
    if (event.key === ' ') store.spaceHeld = false;
  }

  const focused = () => !!store.parts.surface && document.activeElement === store.parts.surface && !store.editing;

  function copied(event: ClipboardEvent, cut: boolean) {
    if (!focused() || store.selected.length === 0 || !event.clipboardData) return;
    event.preventDefault();
    event.clipboardData.setData('text/plain', JSON.stringify(copy(elements, store.selected)));
    announcer.say(t('app.whiteboards.copied', { count: String(store.selected.length) }));
    if (cut && writable) store.remove();
  }

  function pasted(event: ClipboardEvent) {
    if (!focused() || !writable) return;
    const what = readCopied(event.clipboardData?.getData('text/plain') ?? '');
    if (!what) return;
    event.preventDefault();
    const next = paste(what, centre(), () => elementId());
    store.putAll(next, t('app.whiteboards.pasted', { count: String(next.length) }));
    void carry(next);
  }

  /** Pictures and files pasted from another board are placed on this one, or its readers read none. */
  async function carry(next: readonly Element[]) {
    const failed = await placeCarried(next, (id) => whiteboards.placeMedia(board.id, id));
    if (failed.length > 0) toast.show({ text: t('app.whiteboards.carried_unplaced', { count: String(failed.length) }), tone: 'warning' });
  }

  // --- Web links -----------------------------------------------------------------------------------


  // --- Pictures and files (UC-CNV-08) -------------------------------------------------------------

  $effect(() => {
    media.resolve(elements.filter((e) => e.kind === 'FILE' || e.kind === 'IMAGE').map((e) => e.media_id));
  });

  // A PDF card shows its first page and its page count, drawn once per file.
  $effect(() => store.readFirstPages());

  // --- Templates (research §4.3) -------------------------------------------------------------------

  // --- A sticky note made an entry; a frame of them at once; an entry put on the board (UC-CNV-02) -

  // --- Voting and the timer (research §4.2) --------------------------------------------------------

  const sessionState = new SessionState(session);
  const results = $derived(sessionState.results);

  // --- Comments pinned to objects and places (UC-CNV-09) -----------------------------------------

  $effect(() => {
    const id = board.id;
    return untrack(() =>
      engine.subscribe<WhiteboardCommentList>({ path: boardCommentsPath(id) }, (next) => {
        if (next.status === 'ready') store.comments = next.data.data;
      }),
    );
  });
  const pins = $derived(store.pins);
  /** The objects a comment is pinned to: their vote count steps aside from the pin at the same corner. */
  const pinned = $derived(new Set(pins.map((pin) => pin.thread.element_id).filter((id): id is string => !!id)));
  const voteX = (e: { id: string; x: number; width: number }) => e.x + e.width - (pinned.has(e.id) ? 36 / store.view.zoom : 0);

  const fillOf = (e: Element) =>
    e.color_token && (BOARD_COLOURS as readonly string[]).includes(e.color_token)
      ? tokens.label[e.color_token as (typeof BOARD_COLOURS)[number]].bg
      : tokens.bg.raised;
  const inkOf = (e: Element) =>
    e.color_token && (BOARD_COLOURS as readonly string[]).includes(e.color_token)
      ? tokens.label[e.color_token as (typeof BOARD_COLOURS)[number]].fg
      : tokens.text.primary;

  // --- The side sheet and the menus (user-experience.md §7.2) --------------------------------------


  // --- Following and the frames paged on a phone (W-5, §7) ----------------------------------------

  const followed = $derived(presence.followed);
  let framePage = $state(0);
  function showFrame(i: number) {
    const frame = frames[i];
    if (!frame) return;
    framePage = i;
    store.view = fit(store.view, box(frame));
  }

  const editingElement = $derived(store.editing ? byId.get(store.editing) : undefined);
  const drafting = $derived(gesture?.kind === 'draw' ? gesture.points : undefined);
  const connecting = $derived.by(() => {
    const from = gesture?.kind === 'connect' ? byId.get(gesture.from) : undefined;
    return from && gesture?.kind === 'connect' ? { from, endX: gesture.endX, endY: gesture.endY } : undefined;
  });

  // What the renderers read besides their object: one object whose members read the board as it stands.
  const chosenSet = $derived(new Set(store.selected));
  const ctx: RenderContext = {
    get byId() { return byId; },
    get chosen() { return chosenSet; },
    get editing() { return store.editing; },
    isWritable: writable,
    fillOf: (e) => fillOf(e),
    inkOf: (e) => inkOf(e),
    makerName: (e) => makerName(e),
    makerOf: (id) => makers.get(id),
    wordsOf: (e) => wordsOf(e),
    card: (e) => cardOf(e),
    personName: (account) => accounts.nameOf(account) ?? '',
    cover: (id) => media.coverUrl(id, Date.now()),
    record: (id) => media.recordOf(id),
    fileName: (id) => media.fileNameOf(id),
    firstPage: (id) => store.firstPages[id],
    fileLine: (id) => store.fileLineOf(id),
    openEntry: (id) => onnavigate(`/items/${id}`),
    tick: (e) => void tick(e),
    openFile: (id) => store.openFile(id),
  };
</script>

<svelte:window onkeyup={keyUp} onblur={() => (store.spaceHeld = false)} oncopy={(event) => copied(event, false)} oncut={(event) => copied(event, true)} onpaste={pasted} />

<div class="board" data-board data-page-kind="work">
  <div
    class="stage"
    class:following={followed !== undefined}
    style:--follow={followed ? tokens.label[peerColour(followed.id)].fg : undefined}
    data-sheet={store.pane ? '' : undefined}
    data-mode={store.mode}
    bind:clientWidth={store.view.width}
    bind:clientHeight={store.view.height}
  >
    <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
    <svg
      bind:this={store.parts.surface}
      class="canvas"
      class:drawing={store.tool !== 'select' && store.tool !== 'HAND' && !store.spaceHeld}
      class:panning={store.tool === 'HAND' || store.spaceHeld}
      role="application"
      aria-label={t('app.whiteboards.canvas', { title: board.title, count: String(elements.length) })}
      aria-roledescription={t('app.whiteboards.canvas_role')}
      aria-describedby="board-canvas-hint"
      tabindex="0"
      {viewBox}
      onpointerdown={down}
      onpointermove={moveTo}
      onpointerup={up}
      onwheel={wheel}
      onkeydown={key}
      ondblclick={(event) => {
        const target = store.hitAt(pointOf(event));
        if (target && (target.kind === 'FILE' || target.kind === 'IMAGE')) store.openFile(target.media_id);
        else if (target) edit(target.id);
      }}
    >
      <BoardSvg
        view={store.view}
        isGridOn={store.isGridOn}
        {shown}
        {ctx}
        votes={results.counts}
        {voteX}
        {guides}
        {drafting}
        {pen}
        connecting={connecting}
        handled={writable && chosen && chosen.kind !== 'CONNECTOR' && chosen.kind !== 'STROKE' && !chosen.locked ? chosen : undefined}
        onconnect={handleStart}
        onresize={resizeStart}
        onneighbour={addNeighbour}
        {pins}
        openThread={store.openThread}
        onpin={(id) => { store.openThread = id; store.pane = 'comments'; }}
        peers={presence.peers}
      />
    </svg>
    <SelectionBar {store} {collections} isGesturing={gesture?.kind === 'move' || gesture?.kind === 'resize'} />
    {#if editingElement}
      <textarea
        class="editor"
        bind:this={editor}
        aria-label={t('app.whiteboards.words')}
        style:inset-inline-start={`${(editingElement.x - store.view.x) * store.view.zoom}px`}
        style:inset-block-start={`${(editingElement.y - store.view.y) * store.view.zoom}px`}
        style:inline-size={`${editingElement.width * store.view.zoom}px`}
        style:block-size={`${editingElement.height * store.view.zoom}px`}
        bind:value={store.draft}
        onblur={commitEdit}
        onkeydown={(event) => {
          if (event.key === 'Escape') { event.preventDefault(); commitEdit(); store.parts.surface?.focus(); }
          else if (event.key === 'Tab' && !event.shiftKey && (editingElement.kind === 'STICKY' || editingElement.kind === 'SHAPE')) {
            event.preventDefault();
            const from = editingElement;
            commitEdit();
            addNeighbour(model.get(from.id) ?? from);
          }
        }}
        maxlength="2000"
      ></textarea>
    {/if}
    <VisuallyHidden><span id="board-canvas-hint">{t(writable ? 'app.whiteboards.hint_write' : 'app.whiteboards.hint_read')}</span></VisuallyHidden>
    <FirstUse {store} {onbegin} />

    {#if store.mode === 'list'}
      <BoardList {elements} {frames} cardOf={cardOf} votes={results.counts} {pins} {writable} {wordsOf}
        onshow={(id) => { store.mode = 'surface'; const e = byId.get(id); if (e) { store.choose([id]); store.view = fit(store.view, box(e.kind === 'FRAME' ? e : { ...e, x: e.x - 200, y: e.y - 200, width: e.width + 400, height: e.height + 400 })); } }}
        ontick={(e) => void tick(e)} />
    {/if}

    <!-- The four islands and the dock (W-1): no head above the board. -->
    <TitleIsland {store} {heading} {back} {onnavigate} {boardMenu} />

    <PeopleIsland {store} {presence} {sessionState} />

    {#if followed}
      <p class="follow-note" data-board-following>{t('app.whiteboards.following_note', { name: followed.name })}</p>
    {/if}

    {#if viewport.isCompact && frames.length > 1 && store.mode === 'surface'}
      <!-- On a phone the frames are paged at the top (§7). -->
      <FloatingBar class="island pager" role="group" aria-label={t('app.whiteboards.frames')} data-board-pager>
        <IconButton size="sm" icon="chevron-left" label={t('app.whiteboards.frame_previous')} disabledReason={framePage > 0 ? undefined : t('app.whiteboards.frame_first')} onclick={() => showFrame(framePage - 1)} />
        <span class="pager-name">{frames[framePage]?.text || t('app.whiteboards.kind_frame')} · {framePage + 1}/{frames.length}</span>
        <IconButton size="sm" icon="chevron-right" label={t('app.whiteboards.frame_next')} disabledReason={framePage < frames.length - 1 ? undefined : t('app.whiteboards.frame_last')} onclick={() => showFrame(framePage + 1)} />
      </FloatingBar>
    {/if}

    <SessionStrip {sessionState} {writable} isBeside={!!store.pane && store.pane !== 'frames' && !viewport.isCompact} isLevel={isSessionLevel} bind:width={store.islands.sessionWidth} />

    {#if store.isFileHintShown}
      <FloatingBar class="island file-hint" role="status" data-board-file-hint>
        <div><strong>{t('app.whiteboards.file_hint_title')}</strong><p>{t('app.whiteboards.file_hint')}</p></div>
        <IconButton icon="x" size="sm" tone="subtle" label={t('app.whiteboards.file_hint_close')} onclick={() => (store.isFileHintShown = false)} />
      </FloatingBar>
    {/if}
    {#if writable}<StepsIsland {store} />{/if}

    {#if store.mode === 'surface'}<BoardDock {store} />{/if}

    {#if viewport.isCoarse && !viewport.isCompact && writable && store.mode === 'surface' && !hasTouched}
      <p class="touch-hint" data-board-touch-hint><Icon name="pencil" size="sm" />{t('app.whiteboards.touch_hint')}</p>
    {/if}

    <ViewIsland {store} {presence} />

    <BoardPane {store} {sessionState} {presence} />
  </div>
</div>

{#if store.isPickingEntry}<EntryDialog {store} />{/if}
{#if store.restoring && store.isRestoreAsked}<RestoreDialog {store} asked={store.restoring} />{/if}
{#if store.isTemplating}<TemplateDialog {store} />{/if}
{#if store.picking}<ConnectDialog {store} picking={store.picking} />{/if}
{#if store.isLinking}<AddressDialog {store} />{/if}

<style>
  /* The board is the screen and belongs to its content (W-1): no head above it; the controls are
     islands in the four corners and a dock at the foot. Below `expanded` the frame gives the page
     no height of its own, so the board takes the window's less the app bar: no bottom bar stands
     under it, a phone hiding it on a board (`AppFrame`). */
  .board { position: relative; block-size: 100%; min-block-size: 0; }
  /* design-system-lint-ignore: `primitive.breakpoint.expanded` (905px); a media query cannot read a custom property. */
  @media (width < 905px) {
    .board { block-size: calc(100dvh - var(--layout-appbar-height)); }
  }
  .stage { position: relative; block-size: 100%; min-block-size: 0; overflow: hidden; background: var(--bg-surface-sunken); }
  /* Following someone: a frame in their colour round the board (W-5). */
  .stage.following { box-shadow: inset 0 0 0 var(--bw-ring) var(--follow); }

  .board :global(.file-hint) { inset-inline-start: var(--sp-200); inset-block-end: calc(var(--sp-1000) + var(--sp-200)); align-items: start; max-inline-size: calc(var(--sp-1600) * 5); padding: var(--sp-150); }
  .board :global(.file-hint p) { margin: var(--sp-050) 0 0; color: var(--text-secondary); font-size: var(--fs-090); }
  /* The islands and the selection bar are the one FloatingBar; here only where they stand. */
  .board :global(:is(.island, .selbar)) { position: absolute; }
  .board :global(.top-left) { inset-block-start: var(--sp-200); inset-inline-start: var(--sp-200); max-inline-size: calc(50% - var(--sp-300)); }
  .board :global(.top-right) { inset-block-start: var(--sp-200); inset-inline-end: var(--sp-200); }
  .board :global(.bottom-left) { inset-block-end: var(--sp-200); inset-inline-start: var(--sp-200); }
  .follow-note {
    position: absolute;
    inset-block-start: 0;
    inset-inline: 0;
    margin: 0 auto;
    inline-size: fit-content;
    padding: var(--sp-025) var(--sp-150);
    border-radius: 0 0 var(--r-md) var(--r-md);
    background: var(--follow);
    color: var(--text-inverse);
    font-size: var(--fs-075);
    font-weight: var(--fw-semibold);
  }
  .board :global(.session-bar) {
    inset-block-start: var(--sp-200);
    inset-inline: 0;
    margin-inline: auto;
    inline-size: fit-content;
    max-inline-size: calc(100% - 2 * var(--sp-200));
    gap: var(--sp-100);
    padding-inline: var(--sp-150);
  }
  .board :global(.session-bar.below) { inset-block-start: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-200)); }
  /* Below the islands an open sheet stands at the same height: the bar centres in the room beside it. */
  .board :global(.session-bar.beside) {
    inset-inline-end: calc(var(--sp-200) + min(var(--layout-pane-width), calc(100% - 2 * var(--sp-200))) + var(--sp-200));
    max-inline-size: calc(100% - min(var(--layout-pane-width), calc(100% - 2 * var(--sp-200))) - 4 * var(--sp-200));
  }
  .board :global(.pager) { inset-block-start: calc(var(--sp-100) + var(--density-control-md-min) + var(--sp-200)); inset-inline: 0; margin-inline: auto; inline-size: fit-content; }
  .pager-name { font-size: var(--fs-075); padding-inline: var(--sp-050); }

  .touch-hint {
    position: absolute;
    inset-block-end: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-300));
    inset-inline: 0;
    display: flex;
    align-items: center;
    gap: var(--sp-050);
    inline-size: fit-content;
    margin: 0 auto;
    padding: var(--sp-050) var(--sp-150);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-full);
    background: var(--bg-raised);
    color: var(--text-secondary);
    font-size: var(--fs-075);
    pointer-events: none;
  }


  /* The bar above the selection (W-4), its foot on the selection's top edge. */
  .board :global(.selbar) { translate: -50% -100%; z-index: 1; white-space: nowrap; }
  .board :global(.selbar.below) { translate: -50% 0; }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .board :global(.top-left) { inset-block-start: var(--sp-100); inset-inline-start: var(--sp-100); max-inline-size: calc(100% - 2 * var(--sp-100) - var(--sp-1600)); }
    .board :global(.top-right) { inset-block-start: var(--sp-100); inset-inline-end: var(--sp-100); }
    .board :global(.bottom-left) { display: none; }
  }
  .canvas { display: block; inline-size: 100%; block-size: 100%; touch-action: none; cursor: grab; }
  .canvas.drawing { cursor: crosshair; }
  .canvas.panning { cursor: grab; }
  .canvas:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: calc(-1 * var(--bw-ring)); }
  .editor {
    position: absolute;
    box-sizing: border-box;
    padding: var(--sp-100);
    border: var(--bw-hairline) solid var(--accent-primary);
    background: var(--bg-raised);
    color: var(--text-primary);
    font: inherit;
    resize: none;
  }
</style>
