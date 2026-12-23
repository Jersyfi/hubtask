<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A whiteboard drawn and drawn on (M4, UC-CNV-01 … UC-CNV-05): an infinite canvas of sticky
  // notes, shapes, text, connectors attached to objects, frames, cards of entries, freehand strokes
  // and web links, bound to the board's live document, so several people draw at once and see each
  // other's cursors. A reader is connected read-only: they see the drawing live and draw nothing.
  // The shell composes the store, the stage and the chrome (`specification-client.md` §2.1).
  //
  // **A card is never a copy** (P-19): it names its entry, and what it shows is resolved for the
  // reader; ticking it completes the entry. A sticky note becomes an entry through the ordinary
  // creation of an entry, held to the type's form, and is then that entry's card in its place.
  //
  // **Votes and the timer** live in the live document beside the objects (`Facilitation`), never in
  // the saved scene; an anonymous session keeps each person's votes under a key their device minted.

  import { tick, untrack, type Snippet } from 'svelte';
  import { tokens } from '@hubtask/design-system';
  import type { MenuItem } from '@hubtask/design-system/components';
  import type { WhiteboardCommentList, WhiteboardRead } from '@hubtask/sync-engine';
  import { box, fit, type Element } from '@hubtask/whiteboard';

  import { isLevelWithIslands } from './islands.ts';
  import { boardRows, menuActs, offeredActs } from './commands.ts';
  import { actsOf, runAct } from './objectacts.ts';
  import { palette } from '../palette/palette.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import { announcer } from '../announce.svelte.ts';
  import { BoardStore } from './store/BoardStore.svelte.ts';
  import { viewCentre } from './peers.ts';
  import { Presence } from './store/presence.svelte.ts';
  import { Presenting } from './store/presenting.svelte.ts';
  import { Focus } from './store/focus.svelte.ts';
  import { isFocusKey } from './keymap.ts';
  import PresentBar from './chrome/PresentBar.svelte';
  import { SessionState } from './store/sessionstate.svelte.ts';
  import BoardList from './BoardList.svelte';
  import type { Start } from './starts.ts';
  import Stage from './stage/Stage.svelte';
  import BoardDock from './chrome/BoardDock.svelte';
  import FileHint from './chrome/FileHint.svelte';
  import FirstUse from './chrome/FirstUse.svelte';
  import FollowNote from './chrome/FollowNote.svelte';
  import BoardNotes from './chrome/BoardNotes.svelte';
  import DropMenu from './chrome/DropMenu.svelte';
  import PasteMenu from './chrome/PasteMenu.svelte';
  import TableMenu from './chrome/TableMenu.svelte';
  import ObjectMenu from './chrome/ObjectMenu.svelte';
  import FramePager from './chrome/FramePager.svelte';
  import AddressDialog from './chrome/dialogs/AddressDialog.svelte';
  import ConnectDialog from './chrome/dialogs/ConnectDialog.svelte';
  import CardDialog from './chrome/dialogs/CardDialog.svelte';
  import EntryDialog from './chrome/dialogs/EntryDialog.svelte';
  import RestoreDialog from './chrome/dialogs/RestoreDialog.svelte';
  import TemplateDialog from './chrome/dialogs/TemplateDialog.svelte';
  import SaveTemplateDialog from './chrome/dialogs/SaveTemplateDialog.svelte';
  import WhoCanSeeDialog from './chrome/dialogs/WhoCanSeeDialog.svelte';
  import EmojiDialog from './chrome/dialogs/EmojiDialog.svelte';
  import ImportDialog from './chrome/dialogs/ImportDialog.svelte';
  import MediaLayer from './chrome/MediaLayer.svelte';
  import DropOutline from './chrome/DropOutline.svelte';
  import { dragLeave, dragOver, dropped } from './media/drop.ts';
  import ViewIsland from './chrome/ViewIsland.svelte';
  import FindBar from './chrome/FindBar.svelte';
  import { findDone, takeFind } from './findasked.ts';
  import LockTips from './chrome/LockTips.svelte';
  import SelectionBar from './chrome/SelectionBar.svelte';
  import BoardPane from './chrome/panes/BoardPane.svelte';
  import SessionStrip from './chrome/SessionStrip.svelte';
  import StepsIsland from './chrome/StepsIsland.svelte';
  import PeopleIsland from './chrome/PeopleIsland.svelte';
  import LookingBand from './chrome/LookingBand.svelte';
  import TitleIsland from './chrome/TitleIsland.svelte';
  import TextEditor from './chrome/TextEditor.svelte';
  import { measurer } from './stage/measure.ts';
  import TouchHint from './chrome/TouchHint.svelte';
  import { actor } from '../data/account.svelte.ts';
  import { accounts } from '../data/accounts.svelte.ts';
  import { containers } from '../data/containers.svelte.ts';
  import { engine } from '../data/engine.ts';
  import { media } from '../data/media.svelte.ts';
  import { modules } from '../data/modules.svelte.ts';
  import { boardCommentsPath, peerColour } from '../data/whiteboards.svelte.ts';
  import { people } from '../data/people.svelte.ts';
  import { viewport } from '../frame/viewport.svelte.ts';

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
    /** A board just made for a file: it opens with the import asking for it. */
    isImportAsked?: boolean;
    /** What the new board's sheet was answered with, a template or blank, and the name it brings. */
    onbegin?: (choice: Start, name: string) => void;
    /** A thread to open at once, from the home's comments to the reader (scene whome 4). */
    thread?: string;
  }

  const { board, collections, onnavigate, heading, back, boardMenu, isNew = false, isImportAsked = false, onbegin, thread }: Props = $props();

  const store = new BoardStore(untrack(() => board), (path) => onnavigate(path), measurer);
  $effect(() => { store.title = board.title; });
  // One pane open at a time beside the canvas, closed until its control opens it; a thread asked for opens the comments.
  if (untrack(() => thread)) store.pane = 'comments';
  store.openThread = untrack(() => thread);
  store.threadAsked = untrack(() => thread);
  // A search's hit for the board's words opens find on the word its passage marks (§12.4).
  const askedFind = takeFind(untrack(() => board.id));
  if (askedFind) {
    store.isFinding = true;
    store.findWords = askedFind;
  }
  $effect(() => {
    if (askedFind && store.isOpened) untrack(findDone);
  });
  const { doc, session } = store;
  // The palette lists the board's commands that apply now and, with something chosen, the
  // selection's acts (§11.4); *Insert* and the board's menu add theirs where they are drawn.
  $effect(() => palette.provide('whiteboard', {
    rows: (words) => boardRows([
      ...offeredActs(store, t),
      ...(store.frames.length > 0 && !viewport.isCompact && !store.looking ? [{ id: 'present', label: t('app.whiteboards.present'), icon: 'presentation' as const, run: () => void presenting.start(boardElement) }] : []),
      ...(store.writable && store.selected.length > 0 ? menuActs(actsOf(store), (id) => runAct(store, id)) : []),
    ], words, t('app.whiteboards.palette_heading')),
  }));
  const saved = untrack(() => (board.elements ?? []) as Element[]);
  const elements = $derived(store.elements);
  /** The session bar stands level with the top islands at the centre, below them where it would touch one (W-5). */
  const isSessionLevel = $derived.by(() => {
    const { title, people, titleWidth, peopleWidth, sessionWidth } = store.islands;
    // A phone's bar spans the width: it clears no island.
    if (viewport.isCompact) return false;
    return !title || !people || isLevelWithIslands(store.view.width, sessionWidth, [titleWidth, peopleWidth], Math.min(title.offsetLeft, people.offsetLeft));
  });
  const isSessionBeside = $derived(!!store.pane && store.pane !== 'frames' && !viewport.isCompact);
  let sessionRoom = $state(0);
  /** Where the session bar ends, from the board's top: what stands under it starts there. */
  let sessionEnd = $state(0);
  /** Where *You follow …* ends, from the board's top. */
  let followEnd = $state(0);
  /** Where the selection's room starts: below the session bar and the follow note where they stand lower than the islands (§11.2). */
  const roomStart = $derived(Math.max(sessionEnd, followEnd));
  /** Where the top islands end, from the board's top, while the list is shown. */
  let islandsEnd = $state(0);
  $effect(() => {
    const { title, people } = store.islands;
    if (store.mode !== 'list' || !title) { islandsEnd = 0; return; }
    const measure = () => {
      const top = title.offsetParent?.getBoundingClientRect().top ?? 0;
      islandsEnd = Math.max(...[title, people].map((each) => (each ? each.getBoundingClientRect().bottom - top : 0)));
    };
    const observer = new ResizeObserver(measure);
    for (const each of [title, people, title.offsetParent]) if (each) observer.observe(each);
    measure();
    return () => observer.disconnect();
  });
  /** Where the list starts: below everything that stands above it - the islands, the session bar, *You follow …*. */
  const listStart = $derived(Math.max(roomStart, islandsEnd));
  /** The new board's sheet (scene wnew): open on a board just made and still empty. */
  store.isBeginning = untrack(() => isNew) && store.writable && saved.length === 0;
  store.isImporting = untrack(() => isImportAsked) && store.writable;

  // --- The live document ---------------------------------------------------------------------------

  $effect(() => {
    return untrack(() => {
      const stopSession = session.observe(sessionState.changed);
      const disconnect = store.connect({
        // The account lists one person once however many tabs they have (D-22); it may come later.
        awareness: { ...(actor.account ? { account: actor.account.id } : {}), name: actor.account?.display_name ?? '', view: viewCentre(store.view) },
        onPeers: presence.changed,
        onHeard: presence.heard,
      });
      return () => {
        stopSession();
        disconnect();
        sessionState.sound.close();
      };
    });
  });

  // --- Who else is here (research §4.1: cursors, presence, follow) ---------------------------------

  // The act of the message that another person brought a version back: the history, opened.
  const presence = new Presence(() => store.connection, doc.clientID, store, (version) => void showVersion(version), (restore) => store.restoredVersion(restore), () => sessionState.othersRevealed());
  /** The history, opened from the message that another person brought a version back, the focus on that version. */
  async function showVersion(version: number | undefined): Promise<void> {
    if (store.pane !== 'history') await store.togglePane('history');
    await store.historyRead;
    await tick();
    if (version !== undefined) document.querySelector<HTMLElement>(`[data-board-versions] [data-board-version="${version}"]`)?.focus();
  }
  store.onRestored = (at, version) => presence.restored(at, version);
  // One's own drop holds a follow until the board is heard again (UC-CNV-05 check 3).
  $effect(() => {
    const status = store.status;
    untrack(() => presence.connection(status));
  });
  $effect(() => () => presence.destroy());
  store.onRestoreUndone = () => presence.restoreUndone();
  // An account that arrives after the live document is told then, its name with it.
  $effect(() => {
    const account = actor.account;
    // A read of the account that ended without one lets the starts of presenting held for it be said (D-21).
    if (!account && actor.state.status !== 'loading') untrack(() => presence.changed());
    if (!account) return;
    untrack(() => {
      const awareness = store.connection?.awareness;
      if (!awareness || awareness.getLocalState()?.account === account.id) return;
      awareness.setLocalStateField('account', account.id);
      awareness.setLocalStateField('name', account.display_name ?? '');
    });
  });
  const presenting = new Presenting(store, presence);
  let boardElement = $state<HTMLElement | null>(null);
  $effect(() => () => presenting.end());
  const focus = new Focus(store);
  // Never remembered: Focus ends with the board's view (UC-CNV-01/34).
  $effect(() => () => focus.destroy());
  /** Ctrl or ⌘ with . from anywhere on the board: the canvas, an island, a field. */
  function boardKey(event: KeyboardEvent) {
    if (!isFocusKey({ key: event.key, shift: event.shiftKey, ctrl: event.ctrlKey, meta: event.metaKey, alt: event.altKey, repeat: event.repeat })) return;
    event.preventDefault();
    focus.toggle();
  }
  const followed = $derived(presence.followed);

  $effect(() => {
    void store.view.x; void store.view.y; void store.view.zoom;
    untrack(() => presence.tell());
  });

  // --- Cards, resolved for the reader --------------------------------------------------------------

  const referenced = $derived(JSON.stringify(store.references()));
  $effect(() => {
    const refs = JSON.parse(referenced) as ReturnType<BoardStore['references']>;
    // After the opening view is taken, so the first request holds the cards it shows.
    if (refs.length === 0 || !store.isOpened) return;
    untrack(() => void store.resolveCards(refs));
  });

  // *Make it a dependency* asks the reader's role along the start entry's path (§11.6): read while such a connector is chosen.
  const dependencyPath = $derived(JSON.stringify(store.dependencyPath ?? null));
  $effect(() => {
    const path = JSON.parse(dependencyPath) as { hubId?: string; collectionId?: string } | null;
    if (path) return untrack(() => people.open(path));
  });
  // Its hub comes from the start entry's collection, read here where the app's lists lack it.
  const dependencyCollection = $derived(store.dependencyCollection);
  $effect(() => {
    const id = dependencyCollection;
    if (id) return untrack(() => containers.openSingle(id));
  });

  const makerIds = $derived([...new Set(store.makers.values())].sort().join(','));
  $effect(() => {
    const ids = makerIds;
    if (ids) untrack(() => accounts.resolve(ids.split(',')));
  });

  // --- Pictures and files (UC-CNV-08) -------------------------------------------------------------

  // A file card's record is read at once for its name and kind; a picture's when its turn to load
  // comes, so its address is fresh when used (`PictureQueue`).
  $effect(() => {
    media.resolve(elements.filter((e) => e.kind === 'FILE').map((e) => e.media_id));
  });

  // A PDF card shows its first page and its page count, drawn once per file.
  $effect(() => store.readFirstPages());

  // --- Voting and the timer (research §4.2) --------------------------------------------------------

  const sessionState = new SessionState(session, { isLive: () => store.isLive, isHandedOut: () => store.connection?.isHandedOut ?? false, isSavedPrivate: () => store.isSavedPrivate, hasSessions: () => store.hasSessions, revealed: () => presence.revealed() });

  // Votes and the timer are the option *Sessions* of the board's hub (UC-CNV-05 check 5).
  $effect(() => {
    const hub = board.hub_id;
    store.hasSessions = false;
    return untrack(() => modules.here(hub, (next) => {
      if (next.status === 'ready') store.hasSessions = (next.data.options_on ?? []).includes('whiteboard.sessions');
    }));
  });

  // --- Comments pinned to objects and places (UC-CNV-09) -----------------------------------------

  $effect(() => {
    const id = board.id;
    return untrack(() =>
      engine.subscribe<WhiteboardCommentList>({ path: boardCommentsPath(id) }, (next) => {
        if (next.status === 'failed') store.commentsFailed = renderProblem(next.error as never, messages);
        if (next.status !== 'ready') return;
        store.comments = next.data.data;
        store.hasComments = true;
        store.commentsFailed = undefined;
      }),
    );
  });

  // The thread the address asked for, shown in the room the sheet or the pane leaves, once its
  // comments and the stage's size are known: shown sooner, at 390 it stood under the sheet.
  // One the comments do not hold - taken back, or of another board - is said in the pane, and the
  // board opens as it would without it.
  // A read that failed keeps the thread asked for: once *Try again* reads the comments, it is shown.
  let isOpenedWithout = false;
  $effect(() => {
    const asked = store.threadAsked;
    const comment = asked ? store.comments.find((each) => each.id === asked) : undefined;
    if (!asked || store.view.width <= 1 || (!comment && !store.hasComments && !store.commentsFailed)) return;
    untrack(() => {
      // The comments could not be read: the pane says so, and the board opens as it would without the thread.
      if (!comment && !store.hasComments) {
        if (!isOpenedWithout) store.fitOpening();
        isOpenedWithout = true;
        return;
      }
      store.threadAsked = undefined;
      if (comment) void tick().then(() => store.showThread(comment, () => (presence.following = undefined)));
      else {
        store.openThread = undefined;
        store.isThreadGone = true;
        announcer.say(t('app.comments.address_gone'));
        store.fitOpening();
      }
    });
  });

  /** A row of the list shown on the surface: chosen, and the view fitted to it with room around. */
  function showListed(id: string) {
    store.mode = 'surface';
    const e = store.byId.get(id);
    if (!e) return;
    store.choose([id]);
    store.view = fit(store.view, box(e.kind === 'FRAME' ? e : { ...e, x: e.x - 200, y: e.y - 200, width: e.width + 400, height: e.height + 400 }));
  }
  let menuRoom = $state<HTMLElement | null>(null);
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="board" data-board data-page-kind="work" data-presenting={presenting.isOn ? '' : undefined} data-focus={focus.isOn ? '' : undefined} bind:this={boardElement} onkeydown={boardKey} style:--session-end={sessionEnd > 0 ? `${sessionEnd}px` : undefined} style:--room-start={roomStart > 0 ? `${roomStart}px` : undefined} style:--list-start={listStart > 0 ? `${listStart}px` : undefined} style:--people-width={store.islands.peopleWidth > 0 ? `${store.islands.peopleWidth}px` : undefined}>
  <LookingBand {store} />
  <!-- The drag's events on the whole frame, so a file let go on an island lands on the board (§8.2). -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="stage"
    class:following={followed !== undefined}
    style:--follow={followed ? tokens.label[peerColour(followed.id)].fg : undefined}
    data-sheet={store.pane ? '' : undefined}
    data-mode={store.mode}
    data-board-colour={store.backgroundColor}
    bind:clientWidth={store.view.width}
    bind:clientHeight={store.view.height}
    ondragover={(event) => dragOver(store, event)}
    ondragleave={(event) => dragLeave(store, event)}
    ondrop={(event) => dropped(store, event)}
    onpointerdowncapture={() => sessionState.sound.prime(sessionState.isSoundOn ? sessionState.timer?.endsAt : undefined)}
    onkeydowncapture={() => sessionState.sound.prime(sessionState.isSoundOn ? sessionState.timer?.endsAt : undefined)}
  >
    <Stage {store} {presence} {sessionState} {presenting} />
    {#if presenting.isOn}
      <!-- Presenting: the board without its chrome (§10.3). -->
      <PresentBar {store} {presenting} />
    {:else}
    <SelectionBar {store} {collections} {sessionState} />
    <!-- The room between the top islands' band and the dock's band, as the bar's (§11.2): the object's
         menu and the small menu stay inside it, never over an island. -->
    <div class="menu-room" bind:this={menuRoom} aria-hidden="true" data-beside-pane={store.pane === undefined ? undefined : ''}></div>
    <ObjectMenu {store} room={menuRoom} />
    <DropMenu {store} room={menuRoom} />
    <TableMenu {store} room={menuRoom} />
    <PasteMenu {store} room={menuRoom} />
    <MediaLayer {store} room={menuRoom} />
    <TextEditor {store} />
    <FirstUse {store} {onbegin} />

    {#if store.mode === 'list'}
      <BoardList {elements} frames={store.frames} cardOf={(e) => store.cardOf(e)} votes={sessionState.shown.counts} isOwnVotes={sessionState.shown.isOwn} pins={store.pins} writable={store.writable} wordsOf={(e) => store.wordsOf(e)} chipName={(ref) => store.chipName(ref)}
        onshow={showListed} ontick={(e) => void store.tick(e)} />
    {/if}

    <!-- The four islands and the dock (W-1): no head above the board. -->
    <TitleIsland {store} {focus} {heading} {back} {onnavigate} {boardMenu} />

    <PeopleIsland {store} {focus} {presence} {sessionState} onpresent={() => void presenting.start(boardElement)} />

    <FollowNote {presence} bind:end={followEnd} isAfterSession={!isSessionLevel && (!!sessionState.remaining || !!sessionState.voting || sessionState.isPrivate)} />

    <BoardNotes {store} />

    <FramePager {store} />

    <!-- The width the session bar may take where it stands: beside an open pane, or across the board. -->
    <div class="session-room" bind:clientWidth={sessionRoom} aria-hidden="true" data-beside-pane={isSessionBeside && !isSessionLevel ? '' : undefined}></div>
    <SessionStrip {store} {sessionState} {presence} isBeside={isSessionBeside} isLevel={isSessionLevel} room={sessionRoom} bind:width={store.islands.sessionWidth} bind:end={sessionEnd} />

    {#if store.isFinding && store.mode === 'surface'}<FindBar {store} />{/if}

    <FileHint {store} />
    {#if store.writable}<StepsIsland {store} />{/if}

    {#if store.mode === 'surface'}<BoardDock {store} />{/if}

    <TouchHint {store} />

    <!-- The list has no view to zoom, fit or map: the corner stands down with the dock. -->
    {#if store.mode === 'surface'}<ViewIsland {store} {presence} />{/if}

    <LockTips {store} />

    <BoardPane {store} {sessionState} {presence} onpresent={(from) => void presenting.start(boardElement, from)} />
    <DropOutline {store} />
    {/if}
  </div>
</div>

{#if store.isPickingEntry}<EntryDialog {store} />{/if}
{#if store.isPickingCard}<CardDialog {store} />{/if}
{#if store.restoring && store.isRestoreAsked}<RestoreDialog {store} asked={store.restoring} />{/if}
{#if store.isTemplating}<TemplateDialog {store} />{/if}
{#if store.isSavingTemplate}<SaveTemplateDialog {store} title={board.title} />{/if}
{#if store.isShowingWho}<WhoCanSeeDialog {store} />{/if}
{#if store.isPickingEmoji}<EmojiDialog {store} />{/if}
{#if store.isImporting}<ImportDialog {store} />{/if}
{#if store.picking}<ConnectDialog {store} picking={store.picking} />{/if}
{#if store.isLinking}<AddressDialog {store} />{/if}

<style>
  /* The board is the screen and belongs to its content (W-1): no head above it; the controls are
     islands in the four corners and a dock at the foot. Below `expanded` the frame gives the page
     no height of its own, so the board takes the window's less the app bar: no bottom bar stands
     under it, a phone hiding it on a board (`AppFrame`). */
  .board { position: relative; display: flex; flex-direction: column; block-size: 100%; min-block-size: 0; }
  /* Presenting where the browser grants no full screen: the board fills the window (§10.3). */
  .board[data-presenting] { position: fixed; inset: 0; z-index: var(--z-dialog); block-size: auto; }
  /* Where the frame does not bound the page - narrower than `expanded`, or lower than `medium` - the
     board takes the window below the app bar itself; at 100% of an unbounded region it had no height.
     The bar is its token high plus its hairline, so the page does not scroll by that hairline. */
  /* design-system-lint-ignore: `primitive.breakpoint.expanded` (905px) and `medium` (600px); a media query cannot read a custom property. */
  @media (width < 905px), (height < 600px) {
    .board { block-size: calc(100dvh - var(--layout-appbar-height) - var(--bw-hairline)); }
    /* In Focus no app bar stands above it (UC-CNV-01/34). */
    .board[data-focus] { block-size: 100dvh; }
  }
  /* Clipped, not hidden: nothing in it - a tall field's caret - scrolls the board's frame away. */
  /* Under the band of a version looked at, the board and its islands stand lower (scene history). */
  .stage { position: relative; flex: 1 1 0; min-block-size: 0; overflow: clip; background: var(--bg-canvas); }
  /* The board's colour (UC-CNV-01/36): the stage's own background only - its islands, panes and
     dialogs keep the canvas. Forced colours draw the system's (D-73). */
  @media (forced-colors: none) {
    .stage[data-board-colour='AMBER'] { background: var(--board-paper-amber); }
    .stage[data-board-colour='BLUE'] { background: var(--board-paper-blue); }
    .stage[data-board-colour='GREEN'] { background: var(--board-paper-green); }
    .stage[data-board-colour='VIOLET'] { background: var(--board-paper-violet); }
  }
  /* Its foot is the dock's top, where the dock's fan stands (BoardDock): the dock is taller than a control. */
  .menu-room {
    position: absolute;
    inset-inline: var(--sp-100);
    inset-block-start: max(calc(var(--sp-200) + var(--density-control-md-min)), var(--room-start, calc(var(--sp-200) + var(--density-control-md-min))));
    inset-block-end: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-300));
    pointer-events: none;
  }
  .menu-room[data-beside-pane] { inset-inline-end: calc(var(--sp-200) + min(var(--layout-pane-width), 100% - 2 * var(--sp-200)) + var(--sp-100)); }
  .session-room { position: absolute; inset-inline: var(--sp-200); block-size: 0; pointer-events: none; }
  .session-room[data-beside-pane] { inset-inline-end: calc(3 * var(--sp-200) + min(var(--layout-pane-width), calc(100% - 2 * var(--sp-200)))); }
  /* An open pane stands over the list's end: its rows and their *Show* end before it. */
  .stage[data-sheet] :global([data-board-list]) { padding-inline-end: calc(var(--sp-200) + min(var(--layout-pane-width), 100% - 2 * var(--sp-200)) + var(--sp-300)); }
  /* Following someone: a frame in their colour round the board (W-5). */
  .stage.following { box-shadow: inset 0 0 0 var(--bw-ring) var(--follow); }

  .board :global(.file-hint) { inset-inline-start: var(--sp-200); inset-block-end: calc(var(--sp-1000) + var(--sp-200)); align-items: start; max-inline-size: min(calc(var(--sp-1600) * 5), calc(100% - 2 * var(--sp-200))); box-sizing: border-box; padding: var(--sp-150); }
  .board :global(.file-hint p) { margin: var(--sp-050) 0 0; color: var(--text-secondary); font-size: var(--fs-090); }
  /* The islands and the phone's pager are CanvasIslands, placed by their corners; the bar and the
     hints are FloatingBars placed here. */
  .board :global(.island) { position: absolute; }
  .board :global(.top-left) { max-inline-size: calc(50% - var(--sp-300)); }
  /* In the islands' row the bar is as high as an island with its small controls: it stands level with them. */
  .board :global(.canvas-island.session-bar:not([data-below], [data-stacked])) { min-block-size: calc(var(--density-control-sm-min) + 2 * (var(--sp-050) + var(--bw-hairline))); }
  /* Below the islands an open pane stands at the same height: the bar centres in the room beside it. */
  .board :global(.session-bar.beside) {
    inset-inline-end: calc(var(--sp-200) + min(var(--layout-pane-width), calc(100% - 2 * var(--sp-200))) + var(--sp-200));
    max-inline-size: calc(100% - min(var(--layout-pane-width), calc(100% - 2 * var(--sp-200))) - 4 * var(--sp-200));
  }


  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .session-room { inset-inline: var(--sp-100); }
    /* The frames pager ends before the island of who is here; the frame's name is cut first. */
    .board :global(.canvas-island.pager) { max-inline-size: calc(100% - var(--people-width, var(--sp-1600)) - 3 * var(--sp-100)); }
    /* In Focus the focus island holds the top start; the pager stands under it. */
    .board[data-focus] :global(.canvas-island.pager) { inset-block-start: calc(2 * var(--sp-100) + var(--density-control-md-min) + 2 * (var(--sp-050) + var(--bw-hairline))); }
    /* A phone's pane is a sheet from the foot: the list keeps its width. */
    .stage[data-sheet] :global([data-board-list]) { padding-inline-end: var(--sp-300); }
    .board :global(.top-left) { max-inline-size: calc(100% - 2 * var(--sp-100) - var(--sp-1600)); }
    .board :global(.bottom-left) { display: none; }
  }
</style>
