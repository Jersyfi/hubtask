<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A whiteboard, or one frame of it, drawn live where a page embeds it (`![](hubtask:whiteboard/<id>#<frame>)`,
  // research §4.5): connected to the board's live document read-only, so what people draw shows
  // as they draw it. A reader who may not read the board sees why, never the board. Drawing happens
  // on the board itself, which the view opens.

  import { onDestroy, untrack } from 'svelte';
  import { tokens } from '@hubtask/design-system';
  import { Button } from '@hubtask/design-system/components';
  import { LiveDocument, type LiveSocket } from '@hubtask/editor';
  import type { ReferenceTarget, WhiteboardRead } from '@hubtask/sync-engine';
  import { Board, Doc, SIZED_KINDS, backgroundColorIn, backgroundIn, drawnBackground, drawnBackgroundColor, observeBackground, type Background, type BackgroundColor, tableText, bounds, drawingOrder, linkHost, plainOf, withinFrame, type Chip, type Element, type Viewport } from '@hubtask/whiteboard';

  import { accounts } from '../data/accounts.svelte.ts';
  import { actor } from '../data/account.svelte.ts';
  import { media } from '../data/media.svelte.ts';
  import { plateBases, platesOf } from './media/plate.ts';
  import { plates } from './media/plates.svelte.ts';
  import { firstPageOf, type FirstPage } from '../files/firstPage.ts';
  import { viewOf as fileViewOf } from '../files/viewing.ts';
  import { formatFileSize } from '../i18n/bytes.ts';
  import { resolveAll } from '../data/links.svelte.ts';
  import { resource } from '../data/resource.svelte.ts';
  import { cardReferences, cardState } from './cards.ts';
  import { BOARD_COLOURS, boardInWords, boardPath, chipEntries, chipLabel, whiteboards } from '../data/whiteboards.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import { Layouts, measurer } from './stage/measure.ts';
  import BoardSvg from './stage/BoardSvg.svelte';
  import { coveredFor, savedCovers } from './store/cover.ts';
  import type { RenderContext } from './stage/render/context.ts';

  interface Props {
    boardId: string;
    /** One frame of the board, by its identifier; the whole board without. */
    frame?: string | null;
    onopen: (path: string) => void;
    /** Drawn under a page's live block head (S-4), which names the board and opens it. */
    isUnderHead?: boolean;
    /** Told whether the board was refused: not found, or not the reader's. */
    isRefused?: boolean;
  }

  let { boardId, frame, onopen, isUnderHead = false, isRefused = $bindable(false) }: Props = $props();

  const read = untrack(() => resource<WhiteboardRead>(boardPath(boardId)));
  const board = $derived(read.state.status === 'ready' ? read.state.data : undefined);
  const refusal = $derived(read.state.status === 'failed' ? renderProblem(read.state.error, messages).message : undefined);
  $effect(() => { isRefused = refusal !== undefined; });

  /** The embed chooses nothing and counts no votes. */
  const NONE_CHOSEN = { chosen: new Set<string>() };
  const NO_VOTES: ReadonlyMap<string, number> = new Map();

  const doc = new Doc();
  const model = new Board(doc);
  let live = $state<Element[] | undefined>(undefined);
  /** The board's background as its live document holds it, else its read's (UC-CNV-01/32). */
  let liveBackground = $state<Background | undefined>(undefined);
  const background = $derived(drawnBackground(liveBackground, board?.background));
  /** Its colour likewise (UC-CNV-01/36, D-72). */
  let liveColour = $state<BackgroundColor | undefined>(undefined);
  const boardColour = $derived(drawnBackgroundColor(liveColour, board?.background_color));
  let cards = $state<Map<string, ReferenceTarget>>(new Map());

  $effect(() => {
    const id = board?.id;
    if (!id) return;
    return untrack(() => {
      const stop = model.observe(() => (live = model.size > 0 ? model.elements() : undefined));
      const stopBackground = observeBackground(doc, () => {
        liveBackground = backgroundIn(doc);
        liveColour = backgroundColorIn(doc);
      });
      const connection = new LiveDocument(doc, {
        open: (stated) => whiteboards.liveSocket(id, stated) as unknown as LiveSocket,
        writable: false,
        onSynced: () => (live = model.size > 0 ? model.elements() : undefined),
      });
      return () => {
        stop();
        stopBackground();
        connection.destroy();
      };
    });
  });
  $effect(() => () => doc.destroy());

  // The saved scene drawn as the board draws it: frames first (§3.3, §8.6).
  const all = $derived(live ?? drawingOrder((board?.elements ?? []) as Element[]));
  const frameElement = $derived(frame ? all.find((e) => e.id === frame && e.kind === 'FRAME') : undefined);
  const elements = $derived(frameElement ? withinFrame(all, frameElement) : all);
  const byId = $derived(new Map(elements.map((e) => [e.id, e])));
  const area = $derived(bounds(elements));
  /** The drawing fitted to what it shows, with room for a frame's name above (§8.6). */
  const view = $derived<Viewport>(area ? { x: area.left - 24, y: area.top - 40, width: area.right - area.left + 48, height: area.bottom - area.top + 64, zoom: 1 } : { x: 0, y: 0, width: 400, height: 200, zoom: 1 });
  const viewBox = $derived(`${view.x} ${view.y} ${view.width} ${view.height}`);

  // Pictures and files as the board asks for them (§8.6): their records, and each PDF card's first page.
  // The board is drawn here while the view stands; the last board drawn gives the picture queue up.
  onDestroy(media.openBoard());
  const mediaIds = $derived(elements.filter((e) => e.kind === 'FILE' || e.kind === 'IMAGE').map((e) => e.media_id).join(','));
  $effect(() => {
    const ids = mediaIds;
    // The board's list brings the records with their addresses; what it does not hold is read alone.
    if (ids) untrack(() => { media.listBoard(boardId); media.resolve(ids.split(',')); });
  });
  let firstPages = $state<Record<string, FirstPage>>({});
  $effect(() => {
    for (const e of elements) {
      const record = e.kind === 'FILE' ? media.recordOf(e.media_id) : undefined;
      if (!record || untrack(() => record.id in firstPages) || fileViewOf(record) !== 'pdf') continue;
      void firstPageOf(record.id, record.size).then((page) => { if (page) firstPages = { ...firstPages, [record.id]: page }; });
    }
  });

  const referenced = $derived(JSON.stringify(cardReferences(elements, chipEntries)));
  $effect(() => {
    const refs = JSON.parse(referenced) as ReturnType<typeof cardReferences>;
    if (refs.length === 0) return;
    let isStale = false;
    untrack(() => void resolveAll(refs, (targets) => {
      const next = new Map(cards);
      for (const target of targets) next.set(target.id.toLowerCase(), target);
      cards = next;
    }, () => isStale));
    return () => { isStale = true; };
  });

  // The board's layout service (§4.2): kept per object, named chips, laid out again when the fonts arrive.
  const layouts = new Layouts();
  let fontEpoch = $state(measurer.epoch);
  $effect(() => {
    const again = () => { fontEpoch = measurer.epoch; };
    document.fonts.addEventListener('loadingdone', again);
    void document.fonts.ready.then(again);
    return () => document.fonts.removeEventListener('loadingdone', again);
  });
  /** Rises when the cards' names arrive, so a chip is laid out with its name. */
  const namesEpoch = $derived(cards.size);
  const chipName = (ref: Chip) => chipLabel(ref, (id) => cards.get(id), (id) => accounts.nameOf(id), t('app.whiteboards.card_unavailable'));
  const laidOut = (e: Element) => { void fontEpoch; return layouts.layout(e, 'words', chipName, namesEpoch); };
  $effect(() => {
    const present = byId;
    untrack(() => layouts.prune((id) => present.has(id)));
  });

  /**
   * What the board's own renderers read here: a connector and a shape are drawn by them, so the
   * embed draws their routes, heads, lines, labels and outlines as the board does (§8.6). Nothing
   * is chosen, edited or opened; every word is drawn.
   */
  // Two embeds of one board may stand on one page; each names its own markers.
  const instance = $props.id();
  const markerScope = `-${instance}`;
  // What the pictures stand on here, in each light (`specification-client.md` §18.1).
  const plateBasesHere = $derived(plateBases('embed', boardColour));
  const ctx: RenderContext = {
    get byId() { return byId; },
    markerScope,
    chosen: NONE_CHOSEN.chosen,
    editing: undefined,
    isWritable: false,
    fillOf: (e) => colour(e, 'bg') ?? tokens.bg.raised,
    inkOf: (e) => colour(e, 'fg') ?? tokens.text.primary,
    tokenInk: (token) => (token && (BOARD_COLOURS as readonly string[]).includes(token) ? tokens.label[token as (typeof BOARD_COLOURS)[number]].fg : undefined),
    makerName: () => '',
    makerOf: () => undefined,
    covered: (e) => isCovered(e),
    wordsOf: (e) => wordsOf(e),
    layout: (e) => laidOut(e),
    tableLayout: (e) => { void fontEpoch; return layouts.table(e, 'words'); },
    cells: () => undefined,
    editingCell: undefined,
    detail: () => 'words',
    card: (e) => (e.target ? cards.get(e.target.id.toLowerCase()) : undefined),
    fontEpoch: () => fontEpoch,
    personName: (account) => accounts.nameOf(account) ?? '',
    isInteractive: false,
    cover: (id) => media.pictureUrl(id, Date.now()),
    coverLoaded: (id, outcome) => {
      media.pictureLoaded(id, outcome);
      if (outcome === 'loaded') plates.drawn(id);
    },
    plate: (id) => platesOf(plates.sampleOf(id), plateBasesHere),
    coverBroken: (id) => media.isPictureBroken(id, Date.now()),
    record: (id) => media.recordOf(id),
    fileName: (id) => media.fileNameOf(id),
    firstPage: (id) => firstPages[id],
    fileLine: (id) => {
      const record = media.recordOf(id);
      if (!record) return '';
      const size = formatFileSize(record.size, messages.locale, t);
      const pages = firstPages[record.id]?.pages;
      return pages ? `${t('app.whiteboards.file_pages', { count: String(pages) })} · ${size}` : size;
    },
    openCard: () => {},
    tick: () => {},
    openFile: () => {},
  };

  const colour = (e: Element, part: 'bg' | 'fg') =>
    e.color_token && (BOARD_COLOURS as readonly string[]).includes(e.color_token) ? tokens.label[e.color_token as (typeof BOARD_COLOURS)[number]][part] : undefined;
  const path = $derived(frameElement ? `/whiteboards/${boardId}#${frameElement.id}` : `/whiteboards/${boardId}`);

  // The picture's words as text (SC 1.1.1, 1.3.1, 1.4.4): drawn at the board's scale they are
  // unreadably small on a large board and hidden from a screen reader inside role="img".
  /**
   * Private mode covers the words of what someone else put meanwhile, here as on the board (§10.2):
   * from the live document, or from the saved scene while it is drawn.
   */
  const covered = $derived(coveredFor(all, live ? model : savedCovers((board?.elements ?? []) as Element[]), actor.account?.id));
  const isCovered = (e: Element) => covered.has(e.id);
  const wordsOf = (e: Element) => {
    if (isCovered(e)) return t('app.whiteboards.covered');
    if (e.kind === 'CARD') {
      const target = e.target ? cards.get(e.target.id.toLowerCase()) : undefined;
      // Not resolved yet: no words, never "not available".
      if (!target) return '—';
      if (cardState(target) === 'trashed') return t('app.whiteboards.card_trashed');
      return (target.available ? target.title : undefined) ?? t('app.whiteboards.card_unavailable');
    }
    if (e.kind === 'LINK') return linkHost(e.url ?? '');
    if (e.kind === 'TABLE') return tableText(e, chipName);
    // A picture and a file are said by their kind and their file's name, as the list view says them.
    if (e.kind === 'IMAGE' || e.kind === 'FILE') {
      const kind = t(`app.whiteboards.kind_${e.kind.toLowerCase()}`);
      const name = media.fileNameOf(e.media_id);
      return name ? `${kind}: ${name}` : kind;
    }
    return SIZED_KINDS.has(e.kind) ? plainOf(e.text ?? '', chipName) : e.text ?? '';
  };
  const said = $derived(boardInWords(elements, wordsOf));
  const wordsId = $derived(`board-words-${boardId}${frameElement ? `-${frameElement.id}` : ''}`);
</script>

<figure class="view" data-board-colour={boardColour}>
  {#if refusal}
    <p class="quiet">{refusal}</p>
  {:else if !board}
    <p class="quiet">{t('app.whiteboards.loading')}</p>
  {:else}
    {#if !isUnderHead}<figcaption class="head">
      <span class="name">{frameElement?.text ? `${board.title} · ${frameElement.text}` : board.title}</span>
      <Button size="sm" tone="subtle" icon="external-link" onclick={() => onopen(path)}>{t('app.whiteboards.open_board')}</Button>
    </figcaption>{/if}
    {#if frame && !frameElement}
      <p class="quiet">{t('whiteboards.frame_not_found')}</p>
    {:else}
      <svg class="picture" {viewBox} role="img" aria-label={t('app.whiteboards.canvas_live', { title: board.title, count: String(elements.length) })} aria-describedby={said.length > 0 ? wordsId : undefined}>
        <!-- The board's own drawing, every kind by its renderer, nothing chosen or overlaid (§8.6, S-14). -->
        <BoardSvg {view} isLifted {background} shown={elements} {ctx} votes={NO_VOTES} voteX={() => 0} guides={[]} gaps={[]} moving={undefined} framing={undefined} drafting={undefined}
          marquee={undefined} connecting={undefined} handled={undefined} isWritable={false} onhandle={() => {}} pins={[]} openThread={undefined} onpin={() => {}} peers={[]} edges={undefined} />
      </svg>
      {#if said.length > 0}
        <details class="said" id={wordsId} data-board-words>
          <summary>{t('app.whiteboards.board_in_words')}</summary>
          {#each said as part (part.key)}
            {#if part.frame !== undefined}<p class="part">{part.frame || t('app.whiteboards.kind_frame')}</p>{:else if said.length > 1}<p class="part">{t('app.whiteboards.list_loose')}</p>{/if}
            {#if part.words.length > 0}
              <ul class="said-list">{#each part.words as words, i (i)}<li>{words}</li>{/each}</ul>
            {/if}
          {/each}
        </details>
      {/if}
    {/if}
  {/if}
</figure>

<style>
  .view { margin: 0; display: grid; gap: var(--sp-050); padding: var(--sp-100); border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-md); background: var(--bg-surface-sunken); }
  /* A colour other than Default is the embed's ground and its board's canvas (D-72); Default keeps
     the sunken surface. Forced colours draw the system's (D-73). */
  @media (forced-colors: none) {
    .view[data-board-colour='AMBER'] { background: var(--board-paper-amber); --bg-canvas: var(--board-paper-amber); }
    .view[data-board-colour='BLUE'] { background: var(--board-paper-blue); --bg-canvas: var(--board-paper-blue); }
    .view[data-board-colour='GREEN'] { background: var(--board-paper-green); --bg-canvas: var(--board-paper-green); }
    .view[data-board-colour='VIOLET'] { background: var(--board-paper-violet); --bg-canvas: var(--board-paper-violet); }
  }
  .head { display: flex; justify-content: space-between; align-items: center; gap: var(--sp-100); }
  .name { font-weight: var(--fw-semibold); }
  .quiet { margin: 0; color: var(--text-secondary); }
  .picture { inline-size: 100%; max-block-size: calc(var(--sp-1600) * 4); }
  .said { font-size: var(--fs-075); color: var(--text-secondary); }
  .said summary { cursor: pointer; }
  .part { margin: var(--sp-100) 0 0; font-size: var(--fs-075); font-weight: var(--fw-semibold); color: var(--text-primary); }
  .said-list { margin: var(--sp-025) 0 0; padding-inline-start: var(--sp-200); display: grid; gap: var(--sp-025); color: var(--text-primary); }
</style>
