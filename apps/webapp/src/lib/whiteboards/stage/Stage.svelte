<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The board's surface: the SVG with its layers, and the pointer, the wheel, the keys and the
  // clipboard turned into the tools' steps (tools/router.ts) and the keymap's acts (keymap.ts). Only
  // what the viewport shows is drawn. The gesture under way is the store's, for the bar.
  //
  // The keyboard reaches everything (research §4.7): Tab and Shift+Tab walk the objects, the
  // arrows move the chosen one, N puts a sticky note in the middle, Enter edits its words, + and −
  // vote during a vote,
  // Ctrl or ⌘ with C, X, V and D copy, cut, paste and duplicate, Delete takes it off; the choice is
  // announced.
  import { onDestroy, untrack } from 'svelte';
  import { tokens } from '@hubtask/design-system';
  import { VisuallyHidden, layers, type HandleId } from '@hubtask/design-system/components';
  import {
    cellAt, htmlTableOf, stepCell, tsvOf, visibleBox,
    BOX_ONLY_PX, FAR_OUT_PX, routeOf, turnOf, MAX_TEXT_SIZE, MEMBER_DEFAULTS, MIN_TEXT_SIZE, bounds, textSizeOf, box, elementId, paste, readCopied, strokesOf, toBoard,
    type Cell, type Element, type Pen, type Point,
  } from '@hubtask/whiteboard';

  import { announcer } from '../../announce.svelte.ts';
  import { device } from '../../device.svelte.ts';
  import { actor } from '../../data/account.svelte.ts';
  import { initialsOf } from '../../data/grants.ts';
  import { accounts } from '../../data/accounts.svelte.ts';
  import { media } from '../../data/media.svelte.ts';
  import { plateBases, platesOf } from '../media/plate.ts';
  import { plates } from '../media/plates.svelte.ts';
  import { peerColour } from '../../data/whiteboards.svelte.ts';
  import { BOARD_COLOURS, placeCarried, whiteboards } from '../../data/whiteboards.svelte.ts';
  import { isTextField } from '../../frame/keytarget.ts';
  import { toast } from '../../frame/toasts.svelte.ts';
  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import { palette } from '../../palette/palette.svelte.ts';
  import { ZOOM_STEP } from '../commands.ts';
  import { keyAct } from '../keymap.ts';
  import { cellKeyAct, type CellAct } from '../tablekeys.ts';
  import { clipboardValues } from '../tablepaste.ts';
  import { copiedCount } from '../store/cover.ts';
  import { eraseAsStep } from '../store/erase.ts';
  import { revealed } from '../store/reveal.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import type { Presence } from '../store/presence.svelte.ts';
  import type { SessionState } from '../store/sessionstate.svelte.ts';
  import type { Presenting } from '../store/presenting.svelte.ts';
  import { mostVoted } from '../store/votes.ts';
  import { wheeled } from '../tools/hand.ts';
  import { HOLD_MS, LONG_PRESS_MS, STILL_REACH, pressedAt, wouldMove } from '../tools/select.ts';
  import { IDLE, doubleClicked, handleDown, held, longPressed, pointerCancel, pointerDown, pointerMove, pointerUp, type LineHandle, type RouterState } from '../tools/router.ts';
  import { HANDLE_SIDE, boardSide, draftOf } from '../tools/ends.ts';
  import type { CommandEffect, PointerInfo, Step, World } from '../tools/types.ts';
  import BoardSvg from './BoardSvg.svelte';
  import { cardOfPaste, webLinksOfPaste } from '../cards.ts';
  import { actsOf } from '../objectacts.ts';
  import { Layouts, measurer } from './measure.ts';
  import { drawnTable, type RenderContext } from './render/context.ts';

  const { store, presence, sessionState, presenting }: { store: BoardStore; presence: Presence; sessionState: SessionState; presenting: Presenting } = $props();

  const elements = $derived(store.elements);
  const byId = $derived(store.byId);
  const chosen = $derived(store.chosen);
  const shown = $derived(store.shown(store.view, 200));
  const pen = $derived<Pen>(store.tool === 'HIGHLIGHTER' ? 'HIGHLIGHTER' : 'PEN');
  /** What the pen in hand draws with, kept on this device (UC-CNV-01/28); ink is no colour of its own. */
  const penOptions = $derived.by(() => {
    const { color, ...look } = device.pens[pen];
    return { ...look, ...(color === 'ink' ? {} : { color }) };
  });
  const viewBox = $derived(`${store.view.x} ${store.view.y} ${store.view.width / store.view.zoom} ${store.view.height / store.view.zoom}`);

  // A board opens showing all it holds, never larger than its own size, once the stage has been
  // measured - or on the object its address names, for a reader as for a writer.
  let isFitted = false;
  $effect(() => {
    if (isFitted || store.view.width <= 1 || store.view.height <= 1) return;
    untrack(() => {
      isFitted = true;
      // A thread asked for by the address opens the board on it, once the comments arrive (BoardCanvas);
      // a search's hit, on the first object find shows.
      if (store.isFinding && store.found.length > 0) store.showFound(0);
      else {
        // A word asked that no longer stands on the board is said, as typing it would say it.
        if (store.isFinding) store.showFound(0);
        if (!store.threadAsked && !store.fitNamed(decodeURIComponent(location.hash.slice(1)))) store.fitOpening();
      }
      store.isOpened = true;
    });
  });
  // An address whose object alone changes, on the board already open, opens the board on that object.
  $effect(() => {
    const onHash = () => store.fitNamed(decodeURIComponent(location.hash.slice(1)));
    window.addEventListener('hashchange', onHash);
    return () => window.removeEventListener('hashchange', onHash);
  });

  // --- Pointer: the tools' reducers decide, this carries out what they answer -----------------------

  let router: RouterState = IDLE;
  const gesture = $derived(store.gesture);
  /**
   * A pen, the marker or the eraser draws where it is pressed: the choice keeps its box but offers
   * no grips, a chosen table no edges, and the comments' pins and a card's tick and marks take no
   * press, so none takes a stroke's start (§5.3).
   */
  const isDrawing = $derived(store.tool === 'STROKE' || store.tool === 'HIGHLIGHTER' || store.tool === 'ERASER');
  /**
   * Notes are drawn flat below the zoom at which a note's words at the kind's default size fall
   * under the far-out size: there a shadow on thousands of notes costs frames. One zoom for the
   * whole board, so it is tied to the default and never to a note's own size.
   */
  const LIFTED_FROM = FAR_OUT_PX / Number(MEMBER_DEFAULTS.STICKY?.text_size);
  const guides = $derived(gesture?.kind === 'move' ? gesture.guides : []);
  const gaps = $derived(gesture?.kind === 'move' ? gesture.gaps ?? [] : []);
  const framing = $derived(gesture?.kind === 'size' ? gesture : undefined);
  /**
   * The line in progress as the stroke it becomes, drawn by the stroke's renderer from the captured
   * points with the pen's options (UC-CNV-01/29); the stored one is only thinned besides.
   */
  const drafting = $derived<Element | undefined>(
    gesture?.kind === 'draw' && gesture.points.length > 0
      ? {
          id: 'drafting', kind: 'STROKE', pen, x: 0, y: 0, width: 0, height: 0, points: gesture.points.flatMap((p) => [p.x, p.y]),
          ...(penOptions.color ? { color_token: penOptions.color } : {}), stroke_width: penOptions.width, ...('style' in penOptions ? { stroke_style: penOptions.style } : {}),
        }
      : undefined,
  );
  /** With Shift, the level the straight line's angle counts from, as long as the line (scene pens). */
  const baseline = $derived.by(() => {
    if (gesture?.kind !== 'draw' || !gesture.isStraight) return undefined;
    const [from, to] = gesture.points;
    return from && to ? { from, to: { x: from.x + Math.hypot(to.x - from.x, to.y - from.y), y: from.y } } : undefined;
  });
  /** Where the pointer stands on the stage while it is over the board: the eraser's ring follows it. */
  let hovering = $state<Point | undefined>();
  const eraserAt = $derived(hovering && (store.tool === 'ERASER' || gesture?.kind === 'erase') ? toBoard(store.view, hovering) : undefined);
  const erasing = $derived<ReadonlySet<string>>(new Set(gesture?.kind === 'erase' ? gesture.held : []));
  const marquee = $derived(gesture?.kind === 'box' ? gesture : undefined);
  /** The line a gesture draws while it runs, the object it would attach to, and the side (§5.8, §6.5). */
  const connecting = $derived.by(() => {
    const draft = draftOf(gesture, store.dropping, byId);
    if (!draft) return undefined;
    const from = gesture?.kind === 'connect' && draft.line.from ? byId.get(draft.line.from) : undefined;
    const route = routeOf(draft.line, byId);
    // Let go on the empty board, the line waits for the small menu as it will stand: its ends and its arrow.
    const ends = store.dropping ? [route.points[0], route.points.at(-2), route.points.at(-1)] : [];
    const [start, before, end] = ends;
    const set = start && before && end ? { start, end, angle: (Math.atan2(end.y - before.y, end.x - before.x) * 180) / Math.PI } : undefined;
    return { d: route.d, from, fromSide: draft.line.from_side, ring: draft.ring, side: draft.side, set };
  });

  function screenOf(event: PointerEvent | WheelEvent | MouseEvent): Point {
    const rect = store.parts.surface?.getBoundingClientRect();
    return { x: event.clientX - (rect?.x ?? 0), y: event.clientY - (rect?.y ?? 0) };
  }

  function pointOf(event: PointerEvent | WheelEvent | MouseEvent): Point {
    return toBoard(store.view, screenOf(event));
  }

  function pointerOf(event: PointerEvent | MouseEvent): PointerInfo {
    return {
      id: 'pointerId' in event ? event.pointerId : 0, type: 'pointerType' in event ? event.pointerType : 'mouse', client: { x: event.clientX, y: event.clientY }, screen: screenOf(event), at: pointOf(event),
      shift: event.shiftKey, ctrl: event.ctrlKey || event.metaKey, alt: event.altKey, button: event.button, buttons: event.buttons, time: performance.now(),
    };
  }

  // Before the live document arrives a writer's press only chooses and moves the view, as a reader's (§3).
  // While connecting the live document is empty and the board draws the saved scene: a press finds its objects there (D-30).
  const world = (): World => ({
    tool: store.tool, isWritable: store.writable && !store.isConnecting, spaceHeld: store.spaceHeld, isSnapOn: store.isSnapOn, view: store.view, selected: store.selected, shown,
    hitAt: (at) => store.hitAt(at), get: (id) => store.model.get(id) ?? (store.isConnecting ? store.byId.get(id) : undefined), all: () => store.elements, carried: (ids) => store.carried(ids),
  });

  // A finger held still: after the hold a drag moves the choice, after the long press the box starts or the menu opens.
  let holdTimer: ReturnType<typeof setTimeout> | undefined;
  let longTimer: ReturnType<typeof setTimeout> | undefined;
  function stopTimers() {
    clearTimeout(holdTimer);
    clearTimeout(longTimer);
    holdTimer = undefined;
    longTimer = undefined;
  }
  // A board left while a finger is held: its timers would run on a stage that is gone.
  onDestroy(stopTimers);
  // The board is drawn here while the stage stands: left, the picture reads it queued wait for nobody.
  onDestroy(media.openBoard());
  // Its files arrive with their addresses in a few pages, not one record read per picture. Asked
  // here, before the pictures drawn ask for their records, and only for a board holding a file or a
  // picture: the read leaves without holding up the first draw, and a board of none sends none.
  if (untrack(() => store.elements.some((e) => e.kind === 'FILE' || e.kind === 'IMAGE'))) media.listBoard(untrack(() => store.board.id));
  function startTimers(event: PointerEvent) {
    stopTimers();
    holdTimer = setTimeout(() => { router = held(router); store.gesture = router.gesture; }, HOLD_MS);
    longTimer = setTimeout(() => {
      stopTimers();
      const step = longPressed(router, world());
      if (step.effects.some((effect) => effect.kind === 'menu')) swallowRelease();
      run(step, event);
    }, LONG_PRESS_MS);
  }

  /**
   * The menu a long press opens comes up under the finger - on a phone a sheet over the board - and
   * the release's click would press what is there. That one click is swallowed; it, or the next
   * press or key, ends the swallowing, so neither a later tap nor a click without a press
   * (assistive technology's activation) is lost.
   */
  let stopSwallowing = () => {};
  function swallowRelease() {
    stopSwallowing();
    const swallow = (event: MouseEvent) => { event.preventDefault(); event.stopImmediatePropagation(); stop(); };
    const stop = () => {
      window.removeEventListener('click', swallow, true);
      window.removeEventListener('pointerdown', stop, true);
      window.removeEventListener('keydown', stop, true);
    };
    window.addEventListener('click', swallow, true);
    window.addEventListener('pointerdown', stop, true);
    window.addEventListener('keydown', stop, true);
    stopSwallowing = stop;
  }
  onDestroy(() => stopSwallowing());

  function run(step: Step<RouterState>, event: Event) {
    router = step.state;
    store.gesture = step.state.gesture;
    for (const effect of step.effects) {
      if (effect.kind === 'view') store.view = effect.view;
      else if (effect.kind === 'keep-focus') event.preventDefault();
      else if (effect.kind === 'command') perform(effect);
      else if (effect.kind === 'announce') announcer.say(t(effect.code, effect.params ?? {}));
      else if (effect.kind === 'menu') openMenu(effect.at, effect.target);
      else if (effect.kind === 'release') { try { store.parts.surface?.releasePointerCapture(effect.pointer); } catch { /* never captured */ } }
      else if (effect.isTried) { try { store.parts.surface?.setPointerCapture(effect.pointer); } catch { /* ended already */ } }
      else store.parts.surface?.setPointerCapture(effect.pointer);
    }
  }

  function perform(effect: CommandEffect) {
    switch (effect.id) {
      case 'select.choose': store.choose([...effect.args.ids]); break;
      case 'select.set': store.selected = [...effect.args.ids]; break;
      case 'move.by': store.model.move(effect.args.ids, effect.args.dx, effect.args.dy); break;
      case 'locked.refused': store.refuse(); break;
      case 'waiting.refused': store.refuseConnecting(); break;
      case 'resize.boxes': store.placeBoxes(effect.args.boxes.map(({ isTurned: _, ...placed }) => placed)); break;
      case 'rotate.to':
        store.model.doc.transact(() => {
          for (const { id, rotation, ...at } of effect.args.boxes) store.model.update(id, rotation === undefined ? at : { ...at, rotation: rotation === 0 ? undefined : rotation });
        });
        break;
      case 'neighbour.put': {
        // Decided on the object drawn (§5.8): a connected copy beyond the handle's side as drawn,
        // which on a turned object is the board's side nearest its turned side.
        const of = store.byId.get(effect.args.of);
        if (of && QUICK_KINDS.has(of.kind)) store.grow(of, boardSide(HANDLE_SIDE[effect.args.side], turnOf(of)));
        break;
      }
      case 'choice.copy': {
        const copies = store.copyInPlace(effect.args.ids);
        const g = router.gesture;
        if (g?.kind === 'move') router = { ...router, gesture: { ...g, anchor: copies.get(g.anchor) ?? g.anchor } };
        break;
      }
      case 'file.open': store.openFile(effect.args.mediaId); break;
      case 'card.open': { const card = byId.get(effect.args.id); if (card) store.openCard(card); break; }
      case 'object.edit': store.edit(effect.args.id); break;
      case 'object.put': {
        const id = store.put(effect.args.kind, effect.args.at, effect.args.box ?? {});
        if (id && (store.model.get(id)?.kind ?? '') !== 'FRAME') {
          store.edit(id);
        }
        break;
      }
      case 'connector.add': {
        const id = store.addLine(effect.args);
        // Drawn with the tool, the line is chosen: its bar is at hand (scene connect).
        if (id && !effect.args.announce) store.choose([id]);
        break;
      }
      case 'drop.menu': store.dropping = effect.args; break;
      case 'connector.end': store.reattach(effect.args.id, effect.args.end, effect.args.to, effect.args.side, effect.args.at); break;
      case 'strokes.add': {
        const strokes = strokesOf(effect.args.points, pen, () => elementId(), penOptions);
        if (!store.model.addAll(strokes, actor.account?.id)) toast.show({ text: store.fullText(), tone: 'danger' });
        break;
      }
      case 'strokes.erase': eraseAsStep(store.model, store.history, effect.args.ids); break;
      case 'comment.place': void store.placeComment(effect.args.at, effect.args.on); break;
      case 'link.ask': store.askLink(effect.args.at); break;
      case 'table.put': store.putTable(effect.args.at, effect.args.box); break;
      case 'history.undo': store.undo(); break;
      case 'tool.used': store.used(); break;
    }
  }

  /**
   * A press on the board that holds the focus from the keyboard keeps its ring, as the browser does
   * not judge the focus again; the press focuses it anew, as a pointer focuses (2.4.7).
   */
  function unring() {
    const surface = store.parts.surface;
    if (!surface || document.activeElement !== surface || !surface.matches(':focus-visible')) return;
    surface.blur();
    surface.focus({ preventScroll: true, focusVisible: false });
  }

  function down(event: PointerEvent) {
    unring();
    // Presenting shows; the pointer only points, and leaves its trail (§10.3, §10.5).
    if (presenting.isOn) return;
    // A link in an object's words (§4.3): a reader follows it with a click, a writer with Ctrl/⌘ and a
    // click, which chooses nothing; the board does not take the pointer, so the link gets its click.
    // A web link's ↗ is an open mark as a card's is: a plain click or one with Ctrl/⌘ opens it.
    const link = event.target instanceof Element ? event.target.closest('a[href]') : null;
    const isMark = link?.hasAttribute('data-link-open') && !event.shiftKey && !store.spaceHeld && store.tool === 'select';
    if (link && event.button === 0 && (isMark || !store.writable || event.ctrlKey || event.metaKey)) return;
    // A file card's open mark opens the file with a plain click: a board that took the pointer would
    // take the click from the mark too. With Shift, Ctrl/⌘ or a held Space the press is the board's.
    const mark = event.target instanceof Element ? event.target.closest('.file [role=button]') : null;
    if (mark && event.button === 0 && store.tool === 'select' && !store.spaceHeld && !event.shiftKey && !event.ctrlKey && !event.metaKey) return;
    if (event.pointerType !== 'mouse') store.hasTouched = true;
    if (store.editing) store.commitEdit();
    if (presence.following !== undefined) presence.following = undefined;
    store.menu = undefined;
    const pointer = pointerOf(event);
    store.lastPoint = pointer.at;
    // A press on a cell of the chosen table chooses the cell, a drag across cells a range (§7.3).
    const under = store.tool === 'select' && !store.spaceHeld && event.button === 0 && !event.ctrlKey && !event.metaKey && !event.altKey ? cellUnder(pointer.at) : undefined;
    if (under && store.selected.length === 1 && store.selected[0] === under.table.id) {
      stopTimers();
      store.chooseCell(under.table.id, under.cell, event.shiftKey);
      ranging = { id: under.table.id, pointer: event.pointerId };
      try { store.parts.surface?.setPointerCapture(event.pointerId); } catch { /* ended already */ }
      return;
    }
    // A press that would put or draw while the live document has not arrived: the board says it waits (D-30).
    if (store.isConnecting && store.writable && store.tool !== 'select' && store.tool !== 'HAND' && store.tool !== 'COMMENT' && !store.spaceHeld && event.button === 0) store.refuseConnecting();
    const pressedIn = world();
    run(pointerDown(router, pointer, pressedIn), event);
    // A press on an object with select while connecting moves nothing: said once it drags, not at a click that only
    // chooses, and not for what would not move once connected (D-30). A finger's drag moves the board: the router says its hold.
    const pressed = store.isConnecting && store.writable && store.tool === 'select' && !store.spaceHeld && event.button === 0 && event.pointerType !== 'touch' && !router.gesture ? pressedAt(pointer.at, pressedIn) : undefined;
    waitingDrag = pressed && wouldMove(pressed, pressedIn)
      ? { pointer: event.pointerId, x: event.clientX, y: event.clientY }
      : undefined;
    if (router.gesture && (router.gesture.kind === 'press' || (router.gesture.kind === 'pan' && router.gesture.still))) startTimers(event);
    else stopTimers();
  }

  function moveTo(event: PointerEvent) {
    const pointer = pointerOf(event);
    hovering = pointer.screen;
    presence.tell(pointer.at);
    if (ranging && ranging.pointer === event.pointerId) {
      const table = byId.get(ranging.id);
      const cell = table?.kind === 'TABLE' ? cellAt(table, drawnTable(ctx, table), pointer.at) : undefined;
      const now = store.chosenCells?.focus;
      if (cell && (cell.row !== now?.row || cell.col !== now?.col)) store.chooseCell(ranging.id, cell, true);
      return;
    }
    if (waitingDrag?.pointer === event.pointerId && Math.hypot(event.clientX - waitingDrag.x, event.clientY - waitingDrag.y) > STILL_REACH) {
      waitingDrag = undefined;
      store.refuseConnecting();
    }
    if (event.pointerType === 'mouse' && !router.gesture) store.lastPoint = pointer.at;
    // A line or the eraser takes every point the browser gathered into this move.
    const kind = router.gesture?.kind;
    const between = (kind === 'draw' || kind === 'erase') && 'getCoalescedEvents' in event ? event.getCoalescedEvents().slice(0, -1).map(pointOf) : [];
    run(pointerMove(router, between.length > 0 ? { ...pointer, between } : pointer, world()), event);
    const g = router.gesture;
    if (!g || (g.kind === 'pan' && !g.still) || g.kind === 'move') stopTimers();
  }

  function up(event: PointerEvent) {
    stopTimers();
    waitingDrag = undefined;
    if (ranging) { ranging = undefined; return; }
    run(pointerUp(router, pointerOf(event), world()), event);
  }

  function cancel(event: PointerEvent) {
    stopTimers();
    ranging = undefined;
    waitingDrag = undefined;
    run(pointerCancel(router, event.pointerId), event);
  }

  /** A press on an object that would drag it while connecting: where it began. */
  let waitingDrag: { pointer: number; x: number; y: number } | undefined;
  /** A drag across a chosen table's cells, choosing a range. */
  let ranging: { id: string; pointer: number } | undefined;

  /** The table and its cell at a board point, as drawn. */
  function cellUnder(at: Point): { table: Element; cell: Cell } | undefined {
    const e = store.hitAt(at);
    if (e?.kind !== 'TABLE') return undefined;
    const cell = cellAt(e, drawnTable(ctx, e), at);
    return cell ? { table: e, cell } : undefined;
  }

  /** A double click: a table's cell opens its field there (§5.3); everything else as the tools say. */
  function doubled(event: MouseEvent) {
    const under = store.writable && !store.isConnecting && store.tool === 'select' ? cellUnder(pointOf(event)) : undefined;
    if (under) { store.editCell(under.table.id, under.cell); return; }
    run({ state: router, effects: doubleClicked(pointerOf(event), world()) }, event);
  }

  /** A key's act on the chosen cells (§7.3). */
  function cellAct(act: CellAct, id: string, focus: Cell) {
    const table = byId.get(id);
    if (!table) return;
    switch (act.id) {
      case 'cell.move': store.chooseCell(id, stepCell(table, focus, act.dRow, act.dCol), act.extend); break;
      case 'cell.next': { const next = store.nextCellOf(id, focus, act.back); if (next) store.chooseCell(id, next); break; }
      case 'cell.edit': store.editCell(id, focus, act.typed); break;
      case 'cell.clear': store.clearCells(); break;
      case 'cell.leave': store.leaveCells(); store.choose([id]); break;
      case 'cell.width': store.widenBy(id, act.by); break;
      case 'cell.none': break;
    }
  }

  /** The object's menu at a point of the window: at the pointer, or at the chosen object's top end corner. */
  function openMenu(at: Point, target?: string, isByKeyboard = false) {
    if (target && !store.selected.includes(target)) store.choose([target]);
    // A reader's menu holds the acts that look; one with none opens nothing.
    if (store.selected.length === 0 || (!store.writable && actsOf(store).length === 0)) return;
    store.menu = { at, isByKeyboard };
  }

  function contextMenu(event: MouseEvent) {
    event.preventDefault();
    if (event.button !== 2) return;
    // A long press on a touch screen opens the menu by its own timer; the browser's event after it is the same act.
    if ((event as PointerEvent).pointerType === 'touch') return;
    // The empty board has no menu (§5.3), whatever is chosen.
    const target = store.hitAt(pointOf(event));
    if (target) openMenu({ x: event.clientX, y: event.clientY }, target.id);
  }

  /** A handle of the selection's box pressed: a grip sizes the choice, a quick handle draws an arrow or puts a neighbour; a connector's end re-attaches. */
  function handleStart(event: PointerEvent, handle: HandleId | LineHandle) {
    // The handle keeps its press from the board, so `down` does not see it.
    unring();
    // A grip, a turn or a line's handle pressed changes the board: while connecting, the board says it waits (D-30).
    if (store.isConnecting) { store.refuseConnecting(); return; }
    const chosenAll = store.selected.map((id) => store.model.get(id)).filter((e): e is Element => !!e);
    run(handleDown(router, pointerOf(event), handle, chosenAll), event);
  }

  function wheel(event: WheelEvent) {
    event.preventDefault();
    if (presenting.isOn) return;
    presence.following = undefined;
    const rect = store.parts.surface?.getBoundingClientRect();
    store.view = wheeled(store.view, { x: event.clientX - (rect?.x ?? 0), y: event.clientY - (rect?.y ?? 0) }, { deltaX: event.deltaX, deltaY: event.deltaY, zooms: event.ctrlKey || event.metaKey });
  }

  // --- Keyboard and clipboard ----------------------------------------------------------------------

  function key(event: KeyboardEvent) {
    if (presenting.isOn) return;
    // A link holding the focus - a card's key or open mark - follows itself on Enter, not the board's choice.
    if (event.key === 'Enter' && event.target instanceof Element && event.target.closest('a[href]')) return;
    // Tab from an element inside the canvas is the browser's: only the canvas walks its objects.
    if (event.key === 'Tab' && event.target !== store.parts.surface) return;
    const cells = store.editing ? undefined : store.chosenCells;
    const asCell = cells ? cellKeyAct({ key: event.key, code: event.code, shift: event.shiftKey, ctrl: event.ctrlKey, meta: event.metaKey, alt: event.altKey }, store.writable && !store.isConnecting) : undefined;
    if (cells && asCell) {
      event.preventDefault();
      cellAct(asCell, cells.id, cells.focus);
      return;
    }
    const order = elements.filter((e) => e.kind !== 'CONNECTOR');
    const asked = keyAct(
      { key: event.key, code: event.code, shift: event.shiftKey, ctrl: event.ctrlKey, meta: event.metaKey, alt: event.altKey },
      { isWritable: store.writable, isLooking: store.looking !== undefined && store.mayWrite, isConnecting: store.isConnecting, isEditing: !!store.editing, order: order.map((e) => e.id), selected: store.selected, chosen: chosen?.kind, tool: store.tool, isVoting: !!sessionState.voting?.open },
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
        // Never under an island or the dock (2.4.11): the view moves the least way into the room.
        const shown = revealed(store.view, box(next), store.room());
        if (shown) store.view = shown;
        break;
      }
      case 'escape':
        // Escape leaves a version looked at before it leaves the board.
        if (act.leavesBoard && store.looking) { store.backToNow(); break; }
        if (act.leavesBoard) (store.parts.tools ?? store.parts.zoombar)?.querySelector<HTMLElement>('button, select, input')?.focus();
        store.selected = []; store.tool = 'select'; store.held = false; presence.following = undefined; store.dropPendingPin();
        break;
      case 'hand.hold': store.spaceHeld = true; break;
      case 'choose.all':
        store.choose(order.map((e) => e.id));
        announcer.say(t('app.whiteboards.chose_all', { count: String(store.selected.length) }));
        break;
      case 'card.open': if (chosen) store.openCard(chosen); break;
      case 'file.open': if (chosen) void store.openFile(chosen.media_id); break;
      case 'link.open': if (chosen?.url) store.openAddress(chosen.url); break;
      case 'history.undo': store.undo(); break;
      case 'history.redo': store.redo(); break;
      case 'duplicate': store.duplicate(); break;
      case 'lock': store.lockAll(store.selected.map((id) => store.byId.get(id)).filter((e): e is Element => !!e)); break;
      case 'order': store.order(act.how); break;
      case 'group': store.group(); break;
      case 'ungroup': store.ungroup(); break;
      case 'none': break;
      case 'waits': store.refuseConnecting(); break;
      case 'move.by': store.moveChoice(act.dx, act.dy); break;
      case 'resize.by': store.resizeBy(act.dw, act.dh); break;
      case 'view.pan': store.panBy(act.dx, act.dy); break;
      case 'view.zoom_in': store.zoomBy(ZOOM_STEP); break;
      case 'view.zoom_out': store.zoomBy(1 / ZOOM_STEP); break;
      case 'view.zoom_reset': store.zoomReset(); break;
      case 'view.fit': store.fitAll(); break;
      case 'view.find': store.openFind(); break;
      case 'view.fit_chosen': store.fitChosen(); break;
      case 'menu.open': {
        // At the choice's top end corner, as the pointer is not where the keyboard acts.
        const area = bounds(store.selected.map((id) => byId.get(id)).filter((e): e is Element => !!e), byId);
        const rect = store.parts.surface?.getBoundingClientRect();
        if (area && rect) openMenu({ x: rect.x + (area.right - store.view.x) * store.view.zoom, y: rect.y + (area.top - store.view.y) * store.view.zoom }, undefined, true);
        break;
      }
      case 'remove': store.remove(); break;
      case 'edit': if (chosen) store.edit(chosen.id); break;
      case 'vote.give': if (chosen) sessionState.vote(chosen.id); break;
      case 'vote.take': if (chosen) sessionState.unvote(chosen.id); break;
      case 'note.put': { const id = store.put('STICKY', store.landing(), {}, true); if (id) store.edit(id); break; }
      case 'tool.pick': store.pickTool(act.tool, false); break;
      case 'snap':
        device.setBoardSnap(!device.boardSnap);
        announcer.say(t(device.boardSnap ? 'app.whiteboards.snap_on' : 'app.whiteboards.snap_off'));
        break;
    }
  }

  function keyUp(event: KeyboardEvent) {
    if (event.key === ' ') store.spaceHeld = false;
  }

  const focused = () => !!store.parts.surface && document.activeElement === store.parts.surface && !store.editing;

  /**
   * The board takes the focus once when it opens, so its keys and a paste act at once (§11.4);
   * never from a layer or a text field outside it that holds the focus then. The palette's closed
   * field is not one: choosing the board there leaves the focus in it.
   */
  let isFocusTaken = false;
  $effect(() => {
    const surface = store.parts.surface;
    if (!surface || isFocusTaken) return;
    isFocusTaken = true;
    untrack(() => {
      const at = document.activeElement;
      if (layers.top() === null && (!isTextField(at) || palette.isIdle(at))) surface.focus({ preventScroll: true });
    });
  });

  function copied(event: ClipboardEvent, cut: boolean) {
    if (!focused() || store.selected.length === 0 || !event.clipboardData) return;
    event.preventDefault();
    // Chosen cells go out as values: tab-separated and as an HTML table (§7.3).
    const values = store.cellValues();
    if (values) {
      event.clipboardData.setData('text/plain', tsvOf(values));
      event.clipboardData.setData('text/html', htmlTableOf(values));
      announcer.say(t('app.whiteboards.table_copied', { count: String(values.reduce((n, row) => n + row.length, 0)) }));
      if (cut && store.writable && !store.isConnecting) store.clearCells();
      return;
    }
    event.clipboardData.setData('text/plain', JSON.stringify(store.copied(store.selected)));
    // With nothing copied, only the note that covered objects were left out speaks.
    const count = copiedCount(store.chosenAll(), store.covered);
    if (count > 0) announcer.say(t('app.whiteboards.copied', { count: String(count) }));
    if (cut && store.writable && !store.isConnecting) store.remove();
  }

  /**
   * A paste on the board (§8.2), in this order: files first; then a Hubtask address alone, as its
   * card; then web addresses alone, as web links, unless they are a table's cells; then the board's
   * own format; then a spreadsheet's values (§7.5), into the chosen cell or the paste's small menu;
   * then plain text, one note per line. §8.2 reads the board's own format before the addresses; no
   * text is both, so the order between them changes nothing.
   */
  function pasted(event: ClipboardEvent) {
    if (focused() && store.writable && store.isConnecting) store.refuseConnecting();
    if (!focused() || !store.writable || store.isConnecting) return;
    const files = [...(event.clipboardData?.files ?? [])];
    if (files.length > 0) {
      event.preventDefault();
      store.putFiles(files);
      return;
    }
    const plain = event.clipboardData?.getData('text/plain') ?? '';
    // One Hubtask address alone becomes its card (§8.7, P-19).
    const card = cardOfPaste(plain, location.origin);
    if (card) {
      event.preventDefault();
      store.putCard(card);
      return;
    }
    const html = event.clipboardData?.getData('text/html') ?? '';
    const links = webLinksOfPaste(plain);
    // Cells copied from a table carry no tab when they are one cell or one column: their HTML tells them.
    if (links && !clipboardValues(html, plain)) {
      event.preventDefault();
      store.putLinks(links);
      return;
    }
    const what = readCopied(plain);
    if (!what) {
      const values = clipboardValues(html, plain);
      event.preventDefault();
      if (!values) { store.pasteLines(plain); return; }
      const at = store.landing();
      store.pasteValues(values, at, store.clientOf(at));
      return;
    }
    event.preventDefault();
    if (what.tooLong) store.refuseLength();
    const next = paste(what, store.landing(), () => elementId());
    store.putAll(next, t('app.whiteboards.pasted', { count: String(next.length) }), true);
    void carry(next);
  }

  /**
   * Pictures and files pasted from another board are placed on this one, or its readers read none;
   * an office file is placed as this board's own copy, which the pasted objects then draw.
   */
  async function carry(next: readonly Element[]) {
    const { elements, failed } = await placeCarried(next, (id) => whiteboards.placeMedia(store.board.id, id));
    store.nameCopies(elements);
    if (failed.length > 0) toast.show({ text: t('app.whiteboards.carried_unplaced', { count: String(failed.length) }), tone: 'warning' });
  }

  const laidOf = (table: Element) => drawnTable(ctx, table);
  /** The column whose line is being dragged, by its id. */
  let widening: string | undefined;

  /** A chosen table's edges (§7.4): a writer's, while it is chosen alone, unlocked and not being edited or moved. */
  const edges = $derived.by(() => {
    const table = chosen;
    // The held space bar's, the hand's or a pen's drag is the board's, wherever it starts (§2.5): no edge stands in its way.
    if (!store.writable || table?.kind !== 'TABLE' || table.locked || store.editing || (gesture && gesture.kind !== 'press') || store.spaceHeld || store.tool === 'HAND' || isDrawing) return undefined;
    return {
      table, laid: drawnTable(ctx, table), zoom: store.view.zoom, hover: store.lastPoint, hasEnds: !viewport.isCompact, focus: store.chosenCells?.id === table.id ? store.chosenCells.focus : undefined,
      oninsert: (axis: 'row' | 'col', at: number) => store.insertLine(table.id, axis, at),
      onmenu: (axis: 'row' | 'col', index: number, client: Point) => {
        // The row or column whose menu opens is chosen whole, tinted and ringed as scene table draws it.
        const last = (axis === 'row' ? laidOf(table).widths.length : laidOf(table).heights.length) - 1;
        store.chooseCell(table.id, axis === 'row' ? { row: index, col: 0 } : { row: 0, col: index });
        store.chooseCell(table.id, axis === 'row' ? { row: index, col: last } : { row: last, col: index }, true);
        const line = store.lineAt(table.id, axis, index);
        if (line) store.tableMenu = { id: table.id, axis, line, client };
      },
      onwidth: (col: number, phase: 'start' | 'move' | 'end', width: number) => {
        // The column is held by its id from the drag's start: one another person puts in before it moves it.
        if (phase === 'start') { widening = store.lineAt(table.id, 'col', col); store.history.stopCapturing(); }
        else { const at = widening ? store.lineIndex(table.id, 'col', widening) : undefined; if (at !== undefined) store.dragWidth(table.id, at, width); }
        if (phase === 'end') store.history.stopCapturing();
      },
    };
  });

  /** The kinds a quick handle grows a connected copy from (§5.8). */
  const QUICK_KINDS: ReadonlySet<string> = new Set(['STICKY', 'SHAPE', 'TEXT', 'CARD']);

  // --- What the renderers read --------------------------------------------------------------------

  const shownVotes = $derived(sessionState.shown);
  const ringed = $derived(sessionState.voting && !sessionState.voting.open ? mostVoted(sessionState.results.counts) : undefined);
  /** Find on the board's marks (§12.4): every object with a hit, and the box of the hit shown. */
  const found = $derived.by(() => {
    const hits = store.found;
    if (hits.length === 0) return undefined;
    const at = hits[store.findAt];
    return { ids: new Set(hits.map((hit) => hit.id)), at: at ? store.foundBox(at) : undefined };
  });
  const pins = $derived(store.pins);
  /** The objects a comment is pinned to: their vote count steps aside from the pin at the same corner. */
  const pinned = $derived(new Set(pins.map((pin) => pin.thread.element_id).filter((id): id is string => !!id)));
  // Chosen, the mark stands past the corner, clear of the pin too.
  const voteX = (e: Element, isChosen = false) => box(e).right - (!isChosen && pinned.has(e.id) ? 36 / store.view.zoom : 0);

  const fillOf = (e: Element) =>
    e.color_token && (BOARD_COLOURS as readonly string[]).includes(e.color_token)
      ? tokens.label[e.color_token as (typeof BOARD_COLOURS)[number]].bg
      : tokens.bg.raised;
  const inkOf = (e: Element) =>
    e.color_token && (BOARD_COLOURS as readonly string[]).includes(e.color_token)
      ? tokens.label[e.color_token as (typeof BOARD_COLOURS)[number]].fg
      : tokens.text.primary;

  // Far out (§4.7): words of a size under `wordsFrom` are drawn as bars, an object whose shorter side
  // is under `boxFrom` as its box. Whole numbers, so a zoom changes what a renderer reads only where
  // it crosses one.
  const wordsFrom = $derived(Math.min(MAX_TEXT_SIZE + 1, Math.max(MIN_TEXT_SIZE, Math.ceil(FAR_OUT_PX / store.view.zoom))));
  const boxFrom = $derived(Math.ceil(BOX_ONLY_PX / store.view.zoom));
  const layouts = new Layouts();
  // The fonts arrive after the first drawing: every layout is laid out again with them (§4.2).
  let fontEpoch = $state(measurer.epoch);
  $effect(() => {
    const again = () => { fontEpoch = measurer.epoch; };
    document.fonts.addEventListener('loadingdone', again);
    void document.fonts.ready.then(again);
    return () => document.fonts.removeEventListener('loadingdone', again);
  });

  // What leaves the board leaves its layouts behind.
  $effect(() => {
    void store.version;
    untrack(() => layouts.prune((id) => store.byId.has(id)));
  });

  // An object whose words need more height than it stores is drawn, hit and chosen at that height
  // (§4.4); the one in the field too, whose words the field lays out measured at every zoom.
  $effect(() => {
    const list = shown;
    const editing = store.editing;
    void fontEpoch; void store.namesEpoch;
    untrack(() => store.fitWords(
      list.filter((e) => (e.text || e.kind === 'TABLE') && (e.id === editing || ctx.detail(textSizeOf(e), Math.min(e.width, e.height)) === 'words')),
      (e) => layouts.layout(e, 'words', (ref) => store.chipName(ref), store.namesEpoch),
      (e) => layouts.table(e, 'words'),
    ));
  });

  // One object whose members read the board as it stands.
  const chosenSet = $derived(new Set(store.selected));
  // What the pictures stand on here, in each light (`specification-client.md` §18.1).
  const plateBasesHere = $derived(plateBases('stage', store.backgroundColor));
  const ctx: RenderContext = {
    get byId() { return byId; },
    get chosen() { return chosenSet; },
    get editing() { return store.editing; },
    get isWritable() { return store.writable; },
    get erasing() { return erasing; },
    fillOf: (e) => fillOf(e),
    inkOf: (e) => inkOf(e),
    tokenInk: (token) => (token && (BOARD_COLOURS as readonly string[]).includes(token) ? tokens.label[token as (typeof BOARD_COLOURS)[number]].fg : undefined),
    makerName: (e) => store.makerName(e),
    makerOf: (id) => store.makers.get(id),
    covered: (e) => store.covered.has(e.id),
    coveredForOthers: (e) => store.coveredForOthers.has(e.id),
    wordsOf: (e) => store.wordsOf(e),
    layout: (e, detail) => { if (detail === 'words') void fontEpoch; return layouts.layout(e, detail, (ref) => store.chipName(ref), store.namesEpoch); },
    tableLayout: (e, detail) => { if (detail === 'words') void fontEpoch; return layouts.table(e, detail); },
    // The view and 200 screen pixels round it, as `shown` draws the objects.
    seen: () => { const v = store.view; return visibleBox({ ...v, x: v.x - 200 / v.zoom, y: v.y - 200 / v.zoom, width: v.width + 400, height: v.height + 400 }); },
    // While the table is moved or scaled its cells are not drawn chosen, as its edges stand aside then.
    cells: (id) => { const at = store.chosenCells; return at && at.id === id && !store.editing && !(gesture && gesture.kind !== 'press') ? { from: at.from, to: at.to, focus: at.focus } : undefined; },
    get editingCell() { return store.editingCell; },
    detail: (size, side) => (side < boxFrom ? 'none' : size < wordsFrom ? 'bars' : 'words'),
    card: (e) => store.cardOf(e),
    fontEpoch: () => fontEpoch,
    personName: (account) => accounts.nameOf(account) ?? '',
    cover: (id, isInView) => media.pictureUrl(id, Date.now(), isInView),
    coverLoaded: (id, outcome) => {
      media.pictureLoaded(id, outcome);
      if (outcome === 'loaded') plates.drawn(id);
    },
    plate: (id) => platesOf(plates.sampleOf(id), plateBasesHere),
    coverBroken: (id) => media.isPictureBroken(id, Date.now()),
    inView: (e) => { const v = visibleBox(store.view); const b = box(e); return b.left <= v.right && b.right >= v.left && b.top <= v.bottom && b.bottom >= v.top; },
    record: (id) => media.recordOf(id),
    fileName: (id) => media.fileNameOf(id),
    firstPage: (id) => store.firstPages[id],
    fileLine: (id) => store.fileLineOf(id),
    zoom: () => store.view.zoom,
    openCard: (e) => store.openCard(e),
    tick: (e) => void store.tick(e),
    openFile: (id) => store.openFile(id),
  };
</script>

<svelte:window onkeyup={keyUp} onblur={() => (store.spaceHeld = false)} oncopy={(event) => copied(event, false)} oncut={(event) => copied(event, true)} onpaste={pasted} />

<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
<svg
  bind:this={store.parts.surface}
  class="canvas"
  class:drawing={store.tool !== 'select' && store.tool !== 'HAND' && !store.spaceHeld}
  class:panning={store.tool === 'HAND' || store.spaceHeld}
  class:pens={isDrawing}
  data-board-colour={store.backgroundColor}
  role="application"
  aria-label={t('app.whiteboards.canvas', { title: store.title, count: String(elements.length) })}
  aria-roledescription={t('app.whiteboards.canvas_role')}
  aria-describedby="board-canvas-hint"
  tabindex="0"
  {viewBox}
  onpointerdown={down}
  onpointermove={moveTo}
  onpointerup={up}
  onpointercancel={cancel}
  onpointerleave={() => (hovering = undefined)}
  onlostpointercapture={(event) => { if (router.gesture && router.touches.size === 0) cancel(event); }}
  oncontextmenu={contextMenu}
  onwheel={wheel}
  onkeydown={key}
  ondblclick={doubled}
>
  <BoardSvg
    view={store.view}
    isLifted={store.view.zoom >= LIFTED_FROM}
    background={presenting.isOn ? 'NONE' : store.background}
    moving={gesture?.kind === 'move' && !gesture.isStill ? { ids: new Set(gesture.ids ?? store.selected), by: gesture.sent ?? { x: 0, y: 0 } } : undefined}
    {shown}
    {ctx}
    votes={shownVotes.counts}
    votesOwn={shownVotes.isOwn}
    {ringed}
    {found}
    {voteX}
    {guides}
    {gaps}
    {framing}
    {drafting}
    {baseline}
    {eraserAt}
    {marquee}
    {connecting}
    handled={store.selected.length > 0 && !store.editing && gesture?.kind !== 'move' && gesture?.kind !== 'connect' && gesture?.kind !== 'end' && !store.dropping ? store.selected : undefined}
    isWritable={store.writable && !isDrawing}
    onhandle={handleStart}
    {pins}
    pending={store.pendingPin && { ...store.pendingPin, initials: initialsOf(actor.account?.display_name ?? '') }}
    openThread={store.openThread}
    onpin={(id) => { store.openThread = id; store.pane = 'comments'; }}
    peers={presence.peers}
    trailed={presence.trailed}
    spotlight={presenting.at === undefined ? undefined : store.frames[presenting.at]}
    ownTrail={presenting.isOn ? { points: presence.ownTrail, colour: tokens.label[peerColour(store.doc.clientID)].fg } : undefined}
    {edges}
  />
</svg>
<!-- The keys the person has, then how this device moves around: a finger speaks of no mouse. -->
<VisuallyHidden><span id="board-canvas-hint">{t(store.writable ? 'app.whiteboards.canvas_keys' : 'app.whiteboards.canvas_keys_read')} {t(viewport.isCoarse ? 'app.whiteboards.canvas_touch' : 'app.whiteboards.hint_read')}</span></VisuallyHidden>

<style>
  /* Choosing never selects the words drawn on the board as the page's text. */
  .canvas { display: block; inline-size: 100%; block-size: 100%; touch-action: none; cursor: grab; user-select: none; }
  .canvas.drawing { cursor: crosshair; }
  .canvas.panning { cursor: grab; }
  .canvas.pens :global(.pin), .canvas.pens :global(.card .tick), .canvas.pens :global(.card a), .canvas.pens :global(.card a *) { pointer-events: none; }
  .canvas:focus { outline: none; }
  /* Inside the board a frame's field, a label's pill and the veil round a presented frame take the
     board's colour (UC-CNV-01/36); forced colours draw the system's (D-73). */
  @media (forced-colors: none) {
    .canvas[data-board-colour='AMBER'] { --bg-canvas: var(--board-paper-amber); }
    .canvas[data-board-colour='BLUE'] { --bg-canvas: var(--board-paper-blue); }
    .canvas[data-board-colour='GREEN'] { --bg-canvas: var(--board-paper-green); }
    .canvas[data-board-colour='VIOLET'] { --bg-canvas: var(--board-paper-violet); }
  }
  .canvas:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: calc(-1 * var(--bw-ring)); }
</style>
