<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Entries on a time axis: a span where both dates exist, a point where only one does.
  //
  // **It is a schedule, not a list with a bar in it.** The axis is ruled by dated gridlines at the
  // scale the caller chose and today is marked across every row, so a bar can be read against a
  // date rather than counted along from an edge (ADR-0063 decision 12).
  //
  // **What it cannot place, it trays.** An entry with no dates is shown beside the axis rather than
  // dropped — a timeline that hid the undated would be a filter nobody chose — and the tray folds,
  // because a plan that has not been scheduled yet is mostly tray and the axis is what the reader
  // came for. Carried onto the axis, an undated entry is asking for its first dates.
  //
  // **A drag names columns, never dates.** This component knows the grid and nothing about
  // calendars: it answers which column a gesture began on and which it ended on, and what that
  // means for a start and a due date is the application's (`lib/data/schedule.ts`). The same split
  // `reorder.ts` makes for a rank — the arithmetic out where `node --test` can reach it, and only
  // the events and the measuring left in here.
  //
  // **The bar redraws where it would land rather than being carried.** Nothing translates, so
  // there is no motion to reduce and no transform over a layout: while a drag is live the span is
  // simply computed at the candidate columns, which is also the clearest possible preview.
  //
  // **The pointer rules are design-system.md §11.9's, and they are the drag helper's.** A fine pointer begins
  // on movement past `hasLeftTheHandle`, a coarse one on `HOLD_MS` of stillness — a finger that
  // moves is scrolling the axis. The single-pointer alternative SC 2.5.7 asks for is the row
  // itself: it opens the entry, where the dates have a form.
  //
  // **No inline style, so no arithmetic in the markup.** ADR-0028's policy is `style-src 'self'`,
  // which refuses a `style="grid-column: 4 / 9"` — so the track is one cell per column and the
  // cells a span covers are *marked* rather than positioned. The column width is a step of the
  // space scale (rule 15), one per scale, which is what makes the scale a token rather than a
  // number somebody picked.
  //
  // **The axis marks are the caller's.** A gridline is a date and a phrase, already worded: which
  // granularity to mark, where a week starts, and how a month is spelled are all questions this
  // package answers in no language (ADR-0011).
  //
  // **A dependency is an arrow from the end of the entry waited for to the start of the waiting
  // one** (UC-PLN-01 check 6), measured off the cells it joins rather than computed, so it lands on
  // the bars at every scale and direction. An arrow is not readable: each is also said in words,
  // and one whose waiting entry starts too early is dashed as well as tinted (rule 3).
  //
  // **As a Gantt chart (UC-PLN-02 check 7) a row says what kind of bar it is**: a milestone is a
  // diamond, a summary a thin bar over its children's span, a critical bar is tinted and also said
  // by the caller's table, and a baseline is a second, thin lane under the bar. A dependency is
  // drawn by dragging from the knob after a bar's end onto the waiting row; the keyboard path to
  // the same link is the caller's table, as the row is for the dates.

  import { tick, untrack, type Snippet } from 'svelte';

  import { HOLD_MS, columnAt, hasLeftTheHandle } from './reorder.ts';
  import VisuallyHidden from './VisuallyHidden.svelte';
  import Icon from './Icon.svelte';
  import ProductTile from './ProductTile.svelte';
  import { rovingIndex } from './focus.ts';
  import type { IconName } from './icons/index.ts';

  /** One entry on the axis. Both dates absent means it cannot be placed and is trayed instead. */
  export interface TimelineRow {
    readonly id: string;
    /** What the entry is called. Content, drawn as it is. */
    readonly title: string;
    /** `YYYY-MM-DD`. With a due date it makes a span; without one the entry is undated. */
    readonly start?: string;
    /** `YYYY-MM-DD`. Alone it makes a point. */
    readonly due?: string;
    /**
     * Whether the reader may not move it. A locked row draws no ends and takes no drag, on the axis
     * or in the tray; its title still opens it. The caller decides from the reader's role, because
     * a bar that can be dragged is a promise the server will accept the dates.
     */
    readonly isLocked?: boolean;
    /** A milestone is a date without a duration; a summary spans its children. */
    readonly kind?: 'milestone' | 'summary';
    /** Whether it is on the chain that decides the end. Tinted; the caller says it in words too. */
    readonly isCritical?: boolean;
    /** The dates an agreed plan held, drawn as a thin lane under the bar. */
    readonly baseline?: { readonly start?: string; readonly due?: string };
    /** How deep the row sits under its parents, for the indent; 0 is the top. */
    readonly depth?: number;
    /** Done: drawn in the success tone as well as said in `note`. */
    readonly isDone?: boolean;
    /** The last day the entry may end without moving the plan's end (its slack), `YYYY-MM-DD`. */
    readonly slack?: string;
    /** A few words after the bar: *done*, *critical · 3 d. late*, a milestone's date. Already worded. */
    readonly note?: string;
    /** A colour of the chart's categorical palette (1-7), when bars are coloured by a field. */
    readonly tone?: number;
    /**
     * The row's outline number - "1.1.2", `outlineNumber` in structure.ts - in a column before
     * the indent, where the tree is numbered (scene #s9).
     */
    readonly outlineNumber?: string;
    /** The level's symbol before the title, in a tile of `colorToken` where one is given. */
    readonly icon?: IconName;
    /**
     * One of the ten label tokens: the level's colour, for the tile and, in the light look, the
     * bar, unless `tone` colours the bar by a field.
     */
    readonly colorToken?: string;
    /** A title drawn bold, as #s9 draws a phase's. */
    readonly hasStrongTitle?: boolean;
    /**
     * Whether the row's parts are shown under it. Absent, the row has no parts and draws no twist;
     * the caller hides the folded rows, since it knows the tree.
     */
    readonly isOpen?: boolean;
    /** The twist's name, already worded: *Parts of Preparation*. */
    readonly foldLabel?: string;
    /** A few words after the title, as #s9 marks a phase in a phase. Already worded. */
    readonly tag?: string;
    /**
     * The place a row stands in, where it is not the chart's own (#s8: a part's hub): its symbol
     * in a small tile after the title, the name said to a screen reader and on hover.
     */
    readonly place?: { readonly name: string; readonly icon: IconName; readonly colorToken?: string };
  }

  /** One outline column left of the axis (a Gantt's start, end, duration): its id and its head. */
  export interface TimelineColumn {
    readonly id: string;
    readonly label: string;
    /** Narrow: a person's initials rather than a date or a number. */
    readonly isNarrow?: boolean;
  }

  /** One mark on the axis: where it sits, and what it says. */
  export interface TimelineTick {
    readonly at: string;
    readonly label: string;
  }

  /** One entry waiting for another, which the axis draws as an arrow between the two rows. */
  export interface TimelineDependency {
    readonly id: string;
    /** The row waited for: the arrow leaves its end. */
    readonly from: string;
    /** The waiting row: the arrow reaches its start. */
    readonly to: string;
    /** Whether the waiting entry starts before the other is due. */
    readonly isEarly?: boolean;
    /** The dependency in words, already worded by the caller. */
    readonly label: string;
  }

  /** A dependency drawn by dragging: the row waited for, and the row that waits. */
  export interface TimelineLink {
    readonly from: string;
    readonly to: string;
  }

  /** What a drag took hold of, and the columns it went from and to. */
  export interface TimelineCarry {
    readonly id: string;
    /** `bar` moves both dates, an end moves one, `place` gives an undated entry its first. */
    readonly grab: 'bar' | 'start' | 'due' | 'place';
    readonly from: number;
    readonly to: number;
  }

  interface Props {
    /** What the timeline is called, for a reader who arrives by keyboard. */
    label: string;
    /** The window drawn, inclusive at both ends, as `YYYY-MM-DD`. */
    from: string;
    to: string;
    /** How finely the axis is ruled. It decides the column width and nothing else. */
    scale?: 'day' | 'week' | 'month' | 'quarter' | 'year';
    rows: readonly TimelineRow[];
    /** The dated gridlines, already worded. */
    gridlines?: readonly TimelineTick[];
    /** The day to mark across every row, where it falls inside the window. */
    today?: string;
    /** What that mark is called, for a reader who cannot see it. */
    todayLabel?: string;
    /**
     * A word on the today line itself ("Heute"), as a plan's Gantt draws it: then nothing stands
     * under the picture - the sentence and the arrows in words are kept for a screen reader only.
     */
    todayMark?: string;
    /** What the tray of entries that cannot be placed is called. */
    undatedLabel: string;
    /**
     * Whether the tray opens folded, under the axis as one line that names its count: where the
     * plan is mostly dated, the tray is a remainder, not the page.
     */
    isTrayFolded?: boolean;
    /** What a timeline with nothing on it says. */
    emptyLabel: string;
    /** What a reader is told a bar's ends are for. */
    startHandleLabel?: string;
    dueHandleLabel?: string;
    onSelect?: (id: string) => void;
    /** Where a drag ended. Called once, and only when it ended somewhere else. */
    onCarry?: (carry: TimelineCarry) => void;
    /** The entry open beside the timeline: its row is announced as current, not only tinted. */
    currentId?: string;
    /**
     * What a row carries at the end of its title - the entry's menu. Drawn on the axis and in the
     * tray alike, in a place the title keeps for it, so titles do not shift when it appears.
     */
    rowAction?: Snippet<[string]>;
    /**
     * A coarse pointer held still on a row and lifted without moving (design-system.md §11.9): what
     * a mouse has the right click for. A hold that moves drags instead; the click the lift would
     * otherwise send is not delivered, so the row does not also open.
     */
    onHold?: (id: string) => void;
    /** Which rows wait for which. Drawn where both rows are on the axis. */
    dependencies?: readonly TimelineDependency[];
    /** What the list of dependencies in words is called. */
    dependenciesLabel?: string;
    /** A dependency drawn from one bar's knob onto another row. Without it no knob is drawn. */
    onLink?: (link: TimelineLink) => void;
    /** What the knob after a bar is called. */
    linkHandleLabel?: string;
    /** What a critical row adds to its title's name, so the chain is heard as well as seen. */
    criticalLabel?: string;
    /** What the grip between the titles and the axis is called. Without it no grip is drawn. */
    resizeLabel?: string;
    /**
     * How the bars are drawn: `gantt` filled, critical hatched, done in the success tone; `light`
     * outlined and calm, for the timeline presentation (work-surface concept E-16).
     */
    look?: 'light' | 'gantt';
    /** The head over the titles (*Entry*, *Task*); without it the titles have none. */
    titleHead?: string;
    /** The head over the outline numbers (*No.*), where the rows carry them. */
    numberHead?: string;
    /**
     * A twist pressed, or the arrow key that opens or folds pressed on the row's title, on a row
     * with `isOpen`. Without it no twist is drawn.
     */
    onFold?: (id: string) => void;
    /** Outline columns between the titles and the axis; their cells are `outlineCell`'s. */
    outline?: readonly TimelineColumn[];
    outlineCell?: Snippet<[string, string]>;
    /** Whether Saturdays and Sundays are shaded, where a day is a column wide enough to see. */
    hasWeekends?: boolean;
  }

  const {
    label,
    from,
    to,
    scale = 'week',
    rows,
    gridlines = [],
    today,
    todayLabel,
    todayMark,
    undatedLabel,
    isTrayFolded = false,
    emptyLabel,
    startHandleLabel,
    dueHandleLabel,
    onSelect,
    onCarry,
    currentId,
    rowAction,
    onHold,
    dependencies = [],
    dependenciesLabel,
    onLink,
    linkHandleLabel,
    criticalLabel,
    resizeLabel,
    look = 'gantt',
    titleHead,
    numberHead,
    onFold,
    outline = [],
    outlineCell,
    hasWeekends = false,
  }: Props = $props();
  const wide = $derived(outline.filter((each) => !each.isNarrow).length);
  const narrow = $derived(outline.length - wide);

  const uid = $props.id();
  /** The steps the title column takes, as `data-title` values the stylesheet maps to tokens. */
  const TITLE_STEPS = 4;
  let titleStep = $state(1);
  /** Whether the reader set the title column's width; until then it takes the room the chart leaves. */
  let isTitleSet = false;
  let section = $state<HTMLElement | null>(null);
  /** The row under the pointer or the focus: its dependencies are drawn and said more strongly. */
  let lit = $state<string | undefined>(undefined);

  const DAY = 86_400_000;

  let list = $state<HTMLElement | null>(null);
  let axis = $state<HTMLElement | null>(null);
  let active = $state(0);

  /** The drag in progress, in columns. `null` between drags, which is most of the time. */
  let carry = $state<TimelineCarry | null>(null);
  /** The dependency being drawn: from which row, and the row under the pointer now. */
  let linking = $state<{ from: string; over?: string } | null>(null);

  /** UTC, deliberately: a day index must not move because the machine is west of Greenwich. */
  const dayOf = (date: string) => Date.parse(`${date}T00:00:00Z`);
  const columnOf = (date: string) => Math.round((dayOf(date) - dayOf(from)) / DAY);

  const days = $derived(Math.max(1, Math.round((dayOf(to) - dayOf(from)) / DAY) + 1));
  const columns = $derived([...Array(days).keys()]);
  /** The columns that fall on a Saturday or a Sunday (UTC, as every day index here). */
  const weekendColumns = $derived(
    hasWeekends && (scale === 'day' || scale === 'week')
      ? new Set(columns.filter((column) => [0, 6].includes(new Date(dayOf(from) + column * DAY).getUTCDay())))
      : new Set<number>(),
  );

  /** Where a row sits, in day columns, clamped to the window rather than dropped at its edge. */
  function placement(row: TimelineRow): { first: number; last: number } | undefined {
    const end = row.due ?? row.start;
    const begin = row.start ?? row.due;
    if (!end || !begin) return undefined;
    const first = columnOf(begin);
    const last = columnOf(end);
    if (Number.isNaN(first) || Number.isNaN(last)) return undefined;
    if (last < 0 || first > days - 1) return undefined;
    return { first: Math.max(0, Math.min(first, last)), last: Math.min(days - 1, Math.max(first, last)) };
  }

  /** Where a row's baseline lies, in the same columns, or nothing. */
  function kept(row: TimelineRow): { first: number; last: number } | undefined {
    return row.baseline ? placement({ id: row.id, title: row.title, ...row.baseline }) : undefined;
  }

  /** The columns after the bar its slack covers, or nothing. */
  function slackOf(row: TimelineRow, at: { first: number; last: number }): number | undefined {
    if (!row.slack) return undefined;
    const last = Math.min(days - 1, columnOf(row.slack));
    return Number.isNaN(last) || last <= at.last ? undefined : last;
  }

  /** A tree numbered anywhere is numbered in a column on every row, so the titles line up. */
  const isNumbered = $derived(rows.some((row) => row.outlineNumber !== undefined));
  /** A tree with a twist anywhere keeps the twist's place on every row, so the titles line up. */
  const hasTwists = $derived(onFold !== undefined && rows.some((row) => row.isOpen !== undefined));
  /** The indent step a depth is drawn at; deeper than four is drawn as four. */
  const depthOf = (row: TimelineRow) => String(Math.min(4, Math.max(0, row.depth ?? 0)));

  /**
   * Where a row would be while it is being dragged.
   *
   * The preview, not a transform: what a reader wants to see is the span they would get, and a bar
   * translated by a pointer's travel is the old span drawn somewhere it does not belong.
   */
  function previewed(row: TimelineRow, at: { first: number; last: number }): { first: number; last: number } {
    if (carry?.id !== row.id || carry.grab === 'place') return at;
    const moved = carry.to - carry.from;
    if (carry.grab === 'bar') return { first: at.first + moved, last: at.last + moved };
    if (carry.grab === 'start') return { first: Math.min(at.first + moved, at.last), last: at.last };
    return { first: at.first, last: Math.max(at.last + moved, at.first) };
  }

  const placed = $derived(
    rows
      .map((row) => ({ row, at: placement(row) }))
      .filter((entry): entry is { row: TimelineRow; at: { first: number; last: number } } => entry.at !== undefined)
      .map((entry) => ({ row: entry.row, at: previewed(entry.row, entry.at), kept: kept(entry.row), slack: slackOf(entry.row, entry.at) })),
  );
  const undated = $derived(rows.filter((row) => placement(row) === undefined));

  /**
   * Whether a bar has two ends worth taking hold of separately.
   *
   * One column wide, it has not: the same cell would be both ends, so the whole bar would answer
   * to whichever handle was drawn on top of it and a drag of the bar could never move both dates.
   * A one-day span is dragged as a bar, which is the only reading it has.
   */
  const hasEnds = (at: { first: number; last: number }) => at.last > at.first;

  /** The undated entry being carried onto the axis, and the span it would be given. */
  const placing = $derived.by(() => {
    const held = carry;
    if (held?.grab !== 'place') return undefined;
    return {
      row: undated.find((row) => row.id === held.id),
      first: Math.min(held.from, held.to),
      last: Math.max(held.from, held.to),
    };
  });

  /** The arrows as drawn, in the scroller's own pixels; re-measured whenever what they join moves. */
  let arrows = $state<{ id: string; from: string; to: string; d: string; isEarly: boolean }[]>([]);
  let canvas = $state<SVGSVGElement | null>(null);

  const drawn = $derived(
    dependencies.filter(
      (dependency) =>
        placed.some((entry) => entry.row.id === dependency.from) && placed.some((entry) => entry.row.id === dependency.to),
    ),
  );

  function measure() {
    const box = canvas?.getBoundingClientRect();
    if (!box || !list) {
      arrows = [];
      return;
    }
    const isRtl = canvas !== null && getComputedStyle(canvas).direction === 'rtl';
    const bar = (id: string) => {
      const cells = list?.querySelectorAll<HTMLElement>(`[data-row="${CSS.escape(id)}"] .cell[data-filled]`);
      const head = cells?.item(0);
      const tail = cells?.item(cells.length - 1);
      if (!head || !tail) return undefined;
      return { first: head.getBoundingClientRect(), last: tail.getBoundingClientRect() };
    };
    const next: { id: string; from: string; to: string; d: string; isEarly: boolean }[] = [];
    for (const dependency of drawn) {
      const from = bar(dependency.from);
      const to = bar(dependency.to);
      if (!from || !to) continue;
      // A bounding box is in screen coordinates: the side is chosen by isRtl, not by the stylesheet.
      const x1 = (isRtl ? from.last.left : from.last.right) - box.left; // design-system-lint-ignore: screen coordinates.
      const y1 = from.last.top + from.last.height / 2 - box.top;
      const x2 = (isRtl ? to.first.right : to.first.left) - box.left; // design-system-lint-ignore: screen coordinates.
      const y2 = to.first.top + to.first.height / 2 - box.top;
      // The bend is as deep as a bar is tall, so the curve scales with the row and no length is
      // invented here.
      const bend = (isRtl ? -1 : 1) * Math.max(from.last.height, to.first.height) * 2;
      next.push({ id: dependency.id, from: dependency.from, to: dependency.to, d: `M ${x1} ${y1} C ${x1 + bend} ${y1}, ${x2 - bend} ${y2}, ${x2} ${y2}`, isEarly: dependency.isEarly === true });
    }
    arrows = next;
  }

  $effect(() => {
    // Read so the effect runs again when the bars or the arrows asked for change.
    void placed;
    void drawn;
    void scale;
    let isLive = true;
    void tick().then(() => {
      if (isLive) measure();
    });
    const observed = list;
    const observer = typeof ResizeObserver === 'undefined' || !observed ? undefined : new ResizeObserver(() => measure());
    if (observed) observer?.observe(observed);
    return () => {
      isLive = false;
      observer?.disconnect();
    };
  });

  const lineColumns = $derived(
    new Map(
      gridlines
        .map((tick) => [columnOf(tick.at), tick.label] as const)
        .filter(([column]) => column >= 0 && column < days),
    ),
  );
  const todayColumn = $derived(today === undefined ? -1 : columnOf(today));

  // On the rows themselves rather than on the list: a `<ul>` is not interactive, and a keyboard
  // listener on one is a control a screen reader never announces as such.
  function onKeydown(event: KeyboardEvent) {
    // The tree's keys on a title (WAI-ARIA's tree pattern): the arrow towards the reading
    // direction opens a folded row, the one against it folds an open one.
    // The title pressed, not the roving index: focus can arrive by a press or a script.
    const at = event.currentTarget instanceof HTMLElement ? Number(event.currentTarget.dataset.index) : active;
    const row = placed[at]?.row;
    if (onFold && row?.isOpen !== undefined && event.currentTarget instanceof HTMLElement) {
      const isRtl = getComputedStyle(event.currentTarget).direction === 'rtl';
      const opens = isRtl ? 'ArrowLeft' : 'ArrowRight';
      const folds = isRtl ? 'ArrowRight' : 'ArrowLeft';
      if (event.key === opens ? row.isOpen === false : event.key === folds && row.isOpen === true) {
        event.preventDefault();
        onFold(row.id);
        return;
      }
    }
    const next = rovingIndex(event.key, active, placed.length, { orientation: 'vertical' });
    if (next === null) return;
    event.preventDefault();
    active = next;
    list?.querySelector<HTMLElement>(`[data-index="${next}"]`)?.focus();
  }

  /**
   * One drag, from `pointerdown` to `pointerup`.
   *
   * The moves are listened for on the window rather than through `setPointerCapture`, for the
   * reason the board's drag gives: a capture taken on `pointerdown` retargets the `click` that
   * follows, and the row's own button would never receive it.
   */
  /**
   * The one listener a drag needs, delegated from the section.
   *
   * Added in an effect rather than written on the track, for the reason the list's own drag gives:
   * a `<div>` with an `onpointerdown` is a static element with an interaction, and a handler there
   * would be a control a screen reader never announces as one. What can be pressed here is the
   * row's title and a bar's ends, and those are real buttons.
   */
  function attach(node: HTMLElement) {
    const onPointerDown = (event: PointerEvent) => {
      const target = event.target as Element | null;
      // The row's action is a control of its own, and a press on it is that control's.
      if (target?.closest?.('[data-action]')) return;
      const knob = target?.closest?.('[data-knob]');
      if (knob instanceof HTMLElement) {
        const from = knob.closest<HTMLElement>('[data-row]')?.dataset.row;
        if (from !== undefined) beginLink(event, from);
        return;
      }
      const end = target?.closest?.('[data-end]');
      const surface =
        end ?? target?.closest?.('[data-track]') ?? target?.closest?.('[data-tray]') ?? target?.closest?.('[data-hold]');
      if (!(surface instanceof HTMLElement)) return;
      const id = surface.closest<HTMLElement>('[data-row]')?.dataset.row;
      if (id === undefined) return;
      // A locked row, and a title, take no drag - but a finger held on either still asks for the
      // entry's menu.
      const isHoldOnly = rows.find((row) => row.id === id)?.isLocked === true || surface.hasAttribute('data-hold');
      // `hasAttribute`, not the dataset value: `data-track` carries no value, and `''` is falsy -
      // read as a truth test it made every bar drag look like a tray entry being placed.
      const grab = (
        end instanceof HTMLElement ? end.dataset.end : surface.hasAttribute('data-track') ? 'bar' : 'place'
      ) as TimelineCarry['grab'] | undefined;
      if (grab === undefined) return;
      begin(event, id, grab, isHoldOnly);
    };
    node.addEventListener('pointerdown', onPointerDown);
    return () => node.removeEventListener('pointerdown', onPointerDown);
  }

  /** Swallows the one click a lifted hold sends, so the row it was on does not also open. */
  function swallowNextClick() {
    const swallow = (click: MouseEvent) => {
      click.preventDefault();
      click.stopPropagation();
    };
    window.addEventListener('click', swallow, { capture: true, once: true });
    // A lift that sends no click (the finger left the row) must not eat the next real one.
    setTimeout(() => window.removeEventListener('click', swallow, { capture: true }), HOLD_MS);
  }

  /** Drawing a dependency: the knob is followed to the row it is let go over. */
  function beginLink(event: PointerEvent, id: string) {
    if (event.button !== 0 || !onLink) return;
    event.preventDefault();
    const rowAt = (x: number, y: number) =>
      document.elementFromPoint(x, y)?.closest?.('[data-row]')?.getAttribute('data-row') ?? undefined;
    linking = { from: id };
    const onMove = (move: PointerEvent) => {
      const over = rowAt(move.clientX, move.clientY);
      linking = { from: id, over: over === id ? undefined : over };
    };
    const finish = () => {
      window.removeEventListener('pointermove', onMove);
      window.removeEventListener('pointerup', finish);
      window.removeEventListener('pointercancel', finish);
      const to = linking?.over;
      linking = null;
      if (to !== undefined && to !== id) onLink({ from: id, to });
    };
    window.addEventListener('pointermove', onMove);
    window.addEventListener('pointerup', finish);
    window.addEventListener('pointercancel', finish);
  }

  /** The ids of the words that say a row's dependencies, for its title's description. */
  const saidOf = (id: string) =>
    drawn.filter((dependency) => dependency.from === id || dependency.to === id).map((dependency) => `${uid}-dep-${dependency.id}`).join(' ') ||
    undefined;

  function stepBy(delta: number) {
    isTitleSet = true;
    titleStep = Math.min(TITLE_STEPS - 1, Math.max(0, titleStep + delta));
  }

  /*
   * The titles take the room the chart leaves: the widest step at which the chart still does not
   * scroll, never narrower than the default, until the reader sets the column. Measured by drawing
   * each step, as the grip does, because only the layout knows the steps' pixels. A numbered tree
   * opens at the widest step, as scene #s9's entry column: its number, twist and indent would
   * otherwise leave a title a few letters, and the chart scrolls instead.
   */
  $effect(() => {
    void [placed.length, undated.length, from, to, scale, isNumbered];
    const root = section;
    if (!root || isTitleSet) return;
    const scroller = root.querySelector<HTMLElement>('.scroller');
    if (!scroller) return;
    let fitting = isNumbered ? TITLE_STEPS - 1 : 1;
    for (let step = TITLE_STEPS - 1; step > fitting; step -= 1) {
      root.dataset.title = String(step);
      if (scroller.scrollWidth <= scroller.clientWidth) {
        fitting = step;
        break;
      }
    }
    root.dataset.title = String(untrack(() => titleStep));
    titleStep = fitting;
  });

  function onResizeKey(event: KeyboardEvent) {
    const isRtl = section !== null && getComputedStyle(section).direction === 'rtl';
    const wider = isRtl ? 'ArrowLeft' : 'ArrowRight';
    const narrower = isRtl ? 'ArrowRight' : 'ArrowLeft';
    if (event.key === wider || event.key === 'ArrowUp') stepBy(1);
    else if (event.key === narrower || event.key === 'ArrowDown') stepBy(-1);
    else if (event.key === 'Home') { isTitleSet = true; titleStep = 0; }
    else if (event.key === 'End') { isTitleSet = true; titleStep = TITLE_STEPS - 1; }
    else return;
    event.preventDefault();
  }

  /**
   * The grip carried: the column snaps to the step nearest the pointer. Each step's width is read
   * once, on the press, by drawing it - the steps are tokens, and only the layout knows their pixels.
   */
  function beginResize(event: PointerEvent) {
    if (event.button !== 0 || !section) return;
    const root = section;
    const lead = root.querySelector<HTMLElement>('.lead');
    if (!lead) return;
    const isRtl = getComputedStyle(root).direction === 'rtl';
    const was = titleStep;
    const edges: number[] = [];
    for (let step = 0; step < TITLE_STEPS; step += 1) {
      root.dataset.title = String(step);
      const box = lead.getBoundingClientRect();
      edges.push(isRtl ? box.left : box.right); // design-system-lint-ignore: screen coordinates.
    }
    root.dataset.title = String(was);
    event.preventDefault();
    const onMove = (move: PointerEvent) => {
      let nearest = 0;
      for (let step = 1; step < TITLE_STEPS; step += 1) {
        if (Math.abs((edges[step] ?? 0) - move.clientX) < Math.abs((edges[nearest] ?? 0) - move.clientX)) nearest = step;
      }
      isTitleSet = true;
      titleStep = nearest;
    };
    const finish = () => {
      window.removeEventListener('pointermove', onMove);
      window.removeEventListener('pointerup', finish);
      window.removeEventListener('pointercancel', finish);
    };
    window.addEventListener('pointermove', onMove);
    window.addEventListener('pointerup', finish);
    window.addEventListener('pointercancel', finish);
  }

  function begin(event: PointerEvent, id: string, grab: TimelineCarry['grab'], isHoldOnly = false) {
    if (event.button !== 0) return;
    const isCoarse = event.pointerType !== 'mouse';
    // A mouse on a row that takes no drag has nothing to begin: its click is the title's.
    if (isHoldOnly && !isCoarse) return;
    const box = axis?.getBoundingClientRect();
    if (!box) return;
    const width = box.width / days;
    const startColumn = columnAt(event.clientX, box.left, width, days);
    const origin = { x: event.clientX, y: event.clientY };

    let hasBegun = false;
    let mayBegin = !isCoarse && !isHoldOnly;
    /** Whether the finger stayed still for the whole hold: lifted now, it asks for the menu. */
    let isHeldStill = false;
    let held: ReturnType<typeof setTimeout> | undefined = isCoarse
      ? setTimeout(() => {
          held = undefined;
          isHeldStill = true;
          mayBegin = !isHoldOnly;
        }, HOLD_MS)
      : undefined;
    let landed = startColumn;

    const onMove = (move: PointerEvent) => {
      if (!hasBegun) {
        if (!hasLeftTheHandle(origin, { x: move.clientX, y: move.clientY })) return;
        // A finger that moved before the hold was up is scrolling the axis, and one on a row that
        // takes no drag is too. Let the gesture go entirely rather than taking it.
        isHeldStill = false;
        if (!mayBegin) {
          finish();
          return;
        }
        hasBegun = true;
      }
      landed = columnAt(move.clientX, box.left, box.width / days, days);
      carry = { id, grab, from: startColumn, to: landed };
    };

    const finish = () => {
      if (held !== undefined) {
        clearTimeout(held);
        held = undefined;
      }
      window.removeEventListener('pointermove', onMove);
      window.removeEventListener('pointerup', finish);
      window.removeEventListener('pointercancel', finish);
      const moved = hasBegun && (landed !== startColumn || grab === 'place');
      carry = null;
      // Decided on the lift, not when the timer fired, so the same hold could still become a drag.
      if (isHeldStill && !hasBegun && onHold) {
        swallowNextClick();
        onHold(id);
        return;
      }
      // A drag that ends where it began writes nothing: it is the ordinary outcome of thinking
      // better of it. An undated entry is the exception - carried anywhere on the axis it is
      // asking for a date, and one column is a day.
      if (moved) onCarry?.({ id, grab, from: startColumn, to: landed });
    };

    window.addEventListener('pointermove', onMove);
    window.addEventListener('pointerup', finish);
    window.addEventListener('pointercancel', finish);
  }
</script>

<section class="timeline" aria-label={label} data-scale={scale} data-title={String(titleStep)} data-look={look} data-wide={String(wide)} data-narrow={String(narrow)} data-numbered={isNumbered ? '' : undefined} bind:this={section} {@attach attach}>
  {#if placed.length === 0 && undated.length === 0}
    <p class="empty">{emptyLabel}</p>
  {:else}
    <!-- The scroller is what a left or right arrow moves through, and it scrolls in the writing
         direction by itself: `overflow-x` follows `direction`, so a right-to-left timeline starts
         at its own beginning without a second rule. It takes focus, so a keyboard reaches what
         is scrolled out of view where no bar inside is a control (WCAG 2.1.1). -->
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div class="scroller" tabindex="0">
      {#if drawn.length > 0}
        <!-- Unsized and overflowing: it draws in the scroller's coordinates from its own corner. -->
        <svg class="arrows" bind:this={canvas} aria-hidden="true" focusable="false">
          <defs>
            <marker id="timeline-arrow" class="head" viewBox="0 0 10 10" refX="10" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
              <path d="M 0 0 L 10 5 L 0 10 z" />
            </marker>
            <marker id="timeline-arrow-early" class="head" data-early viewBox="0 0 10 10" refX="10" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
              <path d="M 0 0 L 10 5 L 0 10 z" />
            </marker>
          </defs>
          {#each arrows as arrow (arrow.id)}
            <path
              class="arrow"
              data-dependency={arrow.id}
              data-early={arrow.isEarly ? '' : undefined}
              data-lit={lit !== undefined && (arrow.from === lit || arrow.to === lit) ? '' : undefined}
              d={arrow.d}
              marker-end={arrow.isEarly ? 'url(#timeline-arrow-early)' : 'url(#timeline-arrow)'}
            />
          {/each}
        </svg>
      {/if}
      {#if resizeLabel}
        <!-- The keyboard's way is the arrows on the focused grip; a press carried snaps to a step.
             A focusable separator is a widget in WAI-ARIA, which the compiler's list does not know. -->
        <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
        <div
          class="grip"
          role="separator"
          tabindex="0"
          aria-label={resizeLabel}
          aria-orientation="vertical"
          aria-valuemin={0}
          aria-valuemax={TITLE_STEPS - 1}
          aria-valuenow={titleStep}
          data-grip
          onkeydown={onResizeKey}
          onpointerdown={beginResize}
        ></div>
      {/if}
      {#if titleHead || outline.length > 0}
        <!-- The heads of the titles and the outline columns, in the axis's margin: the axis keeps
             its columns where the tracks have them. -->
        <div class="heads" aria-hidden="true">
          <span class="head-title">{#if numberHead && isNumbered}<span class="head-number">{numberHead}</span>{/if}{titleHead ?? ''}</span>
          {#each outline as column (column.id)}<span class="outline-cell" data-narrow={column.isNarrow ? '' : undefined}>{column.label}</span>{/each}
        </div>
      {/if}
      <div class="axis" bind:this={axis} data-marked={todayMark ? '' : undefined}>
        {#each columns as column (column)}
          <span
            class="tick"
            data-line={lineColumns.has(column) ? '' : undefined}
            data-today={column === todayColumn ? '' : undefined}
          >
            {lineColumns.get(column) ?? ''}{#if todayMark && column === todayColumn}<span class="today-mark" aria-hidden="true">{todayMark}</span>{/if}
          </span>
        {/each}
      </div>

      <ul class="rows" bind:this={list}>
        {#each placed as entry, index (entry.row.id)}
          <li
            class="row"
            data-row={entry.row.id}
            data-kind={entry.row.kind}
            data-carrying={carry?.id === entry.row.id ? '' : undefined}
            data-locked={entry.row.isLocked ? '' : undefined}
            data-link-target={linking?.over === entry.row.id ? '' : undefined}
            onpointerenter={() => (lit = entry.row.id)}
            onpointerleave={() => { if (lit === entry.row.id) lit = undefined; }}
            onfocusin={() => (lit = entry.row.id)}
            onfocusout={() => { if (lit === entry.row.id) lit = undefined; }}
          >
            <span class="lead" data-depth={depthOf(entry.row)} data-numbered={isNumbered ? '' : undefined}>
              {#if isNumbered}<span class="number" title={entry.row.outlineNumber}>{entry.row.outlineNumber ?? ''}</span>{/if}
              {#if hasTwists}<span class="twist">{#if entry.row.isOpen !== undefined}<button type="button" class="fold" tabindex="-1" aria-label={entry.row.foldLabel} aria-expanded={entry.row.isOpen} onclick={() => onFold?.(entry.row.id)}><Icon name={entry.row.isOpen ? 'chevron-down' : 'chevron-right'} size="sm" /></button>{/if}</span>{/if}
              {#if entry.row.icon}<span class="tile" aria-hidden="true"><ProductTile icon={entry.row.icon} color={entry.row.colorToken} size="sm" /></span>{/if}
              <button
                type="button"
                class="title"
                data-strong={entry.row.hasStrongTitle ? '' : undefined}
                data-index={index}
                data-hold
                data-current={entry.row.id === currentId ? '' : undefined}
                aria-current={entry.row.id === currentId ? 'true' : undefined}
                aria-describedby={saidOf(entry.row.id)}
                tabindex={index === active ? 0 : -1}
                onkeydown={onKeydown}
                onclick={() => {
                  active = index;
                  onSelect?.(entry.row.id);
                }}
              >
                {entry.row.title}{#if entry.row.isCritical && criticalLabel}<VisuallyHidden>, {criticalLabel}</VisuallyHidden>{/if}
              </button>
              {#if entry.row.tag}<span class="tag">{entry.row.tag}</span>{/if}
              {#if entry.row.place}<span class="place" title={entry.row.place.name}><ProductTile icon={entry.row.place.icon} color={entry.row.place.colorToken ?? 'slate'} size="sm" /><VisuallyHidden>{entry.row.place.name}</VisuallyHidden></span>{/if}
              {#if rowAction}<span class="action" data-action>{@render rowAction(entry.row.id)}</span>{/if}
            </span>
            {#if outline.length > 0}
              <span class="outline" data-outline>
                {#each outline as column (column.id)}<span class="outline-cell" data-narrow={column.isNarrow ? '' : undefined} data-column={column.id}>{@render outlineCell?.(entry.row.id, column.id)}</span>{/each}
              </span>
            {/if}
            <!-- The track is the drag surface and not a control: the row's control is its title,
                 which opens the entry and is where a keyboard reaches the dates. -->
            <div class="lanes">
            <div class="track" data-track>
              {#each columns as column (column)}
                {@const isFilled = column >= entry.at.first && column <= entry.at.last}
                <!-- A point rather than a one-day span when only the due date exists: the two
                     are different statements, and drawing a bar for a date with no beginning
                     would invent one. -->
                <span
                  class="cell"
                  data-today={column === todayColumn ? '' : undefined}
                  data-filled={isFilled ? '' : undefined}
                  data-first={isFilled && column === entry.at.first ? '' : undefined}
                  data-last={isFilled && column === entry.at.last ? '' : undefined}
                  data-point={entry.at.first === entry.at.last && column === entry.at.first && !entry.row.start
                    ? ''
                    : undefined}
                  data-milestone={isFilled && entry.row.kind === 'milestone' ? '' : undefined}
                  data-summary={isFilled && entry.row.kind === 'summary' ? '' : undefined}
                  data-critical={isFilled && entry.row.isCritical ? '' : undefined}
                  data-done={isFilled && entry.row.isDone ? '' : undefined}
                  data-tone={isFilled && entry.row.tone ? String(entry.row.tone) : undefined}
                  data-color={isFilled && !entry.row.tone && entry.row.colorToken ? entry.row.colorToken : undefined}
                  data-weekend={weekendColumns.has(column) ? '' : undefined}
                  data-slack={entry.slack !== undefined && column > entry.at.last && column <= entry.slack ? '' : undefined}
                >
                  {#if entry.row.note && column === entry.at.last}<span class="note" data-note>{entry.row.note}</span>{/if}
                  {#if !entry.row.isLocked && hasEnds(entry.at) && isFilled && entry.row.start && column === entry.at.first && startHandleLabel}
                    <!-- `tabindex="-1"`: the keyboard path to a date is the entry's own editor, not
                         a handle that would have to invent key bindings for a calendar. -->
                    <button type="button" class="end" data-end="start" aria-label={startHandleLabel} tabindex="-1"
                    ></button>
                  {/if}
                  {#if !entry.row.isLocked && hasEnds(entry.at) && isFilled && entry.row.due && column === entry.at.last && dueHandleLabel}
                    <button type="button" class="end" data-end="due" aria-label={dueHandleLabel} tabindex="-1"
                    ></button>
                  {/if}
                  {#if onLink && linkHandleLabel && !entry.row.isLocked && column === entry.at.last + 1}
                    <!-- `tabindex="-1"` for the reason the ends give: the keyboard path to a
                         dependency is the caller's table, not a knob with key bindings of its own. -->
                    <button type="button" class="knob" data-knob aria-label={linkHandleLabel} tabindex="-1"></button>
                  {/if}
                </span>
              {/each}
            </div>
            {#if entry.kept}
              {@const baseline = entry.kept}
              <div class="track kept" aria-hidden="true">
                {#each columns as column (column)}
                  <span class="lane" data-kept={column >= baseline.first && column <= baseline.last ? '' : undefined}></span>
                {/each}
              </div>
            {/if}
            </div>
          </li>
        {/each}

        {#if placing?.row}
          <!-- The undated entry while it is being carried: where it would land, drawn on the axis
               it is being given to. -->
          <li class="row" data-carrying>
            <span class="lead"><span class="title">{placing.row.title}</span></span>
            <div class="track">
              {#each columns as column (column)}
                <span
                  class="cell"
                  data-filled={column >= placing.first && column <= placing.last ? '' : undefined}
                ></span>
              {/each}
            </div>
          </li>
        {/if}
      </ul>
    </div>

    {#if undated.length > 0}
      <details class="undated" open={!isTrayFolded} data-folded={isTrayFolded ? '' : undefined}>
        <summary class="name">{undatedLabel}</summary>
        <ul class="plain">
          {#each undated as row (row.id)}
            <li class="trayed" data-row={row.id} data-locked={row.isLocked ? '' : undefined}>
              <button
                type="button"
                class="entry"
                data-tray
                data-current={row.id === currentId ? '' : undefined}
                aria-current={row.id === currentId ? 'true' : undefined}
                onclick={() => onSelect?.(row.id)}
              >
                {row.title}
              </button>
              {#if rowAction}<span class="action" data-action>{@render rowAction(row.id)}</span>{/if}
            </li>
          {/each}
        </ul>
      </details>
    {/if}
  {/if}
  {#if drawn.length > 0}
    <!-- The arrows in words: the picture is for the eye, this is what it says. -->
    <ul class="dependencies" class:unseen={todayMark !== undefined} aria-label={dependenciesLabel}>
      {#each drawn as dependency (dependency.id)}
        <li
          id={`${uid}-dep-${dependency.id}`}
          data-dependency-said={dependency.id}
          data-early={dependency.isEarly ? '' : undefined}
          data-lit={lit !== undefined && (dependency.from === lit || dependency.to === lit) ? '' : undefined}
        >{dependency.label}</li>
      {/each}
    </ul>
  {/if}
  {#if today !== undefined && todayLabel !== undefined && todayColumn >= 0 && todayColumn < days}
    <!-- The mark is a line, and a line is not readable. The day it stands on is said once. -->
    <p class="said" class:unseen={todayMark !== undefined}>{todayLabel}</p>
  {/if}
</section>

<style>
  .timeline {
    display: flex;
    flex-direction: column;
    gap: var(--sp-150);
    min-width: 0;
    /* The scale, as a step of the space scale rather than a number somebody picked (rule 15): a
       fortnight is read day by day, half a year is not. */
    --column: var(--sp-100);
    --title: var(--sp-1600);
  }

  /* The title column's steps, carried by the grip. */
  .timeline[data-title='0'] { --title: var(--sp-1000); }
  .timeline[data-title='1'] { --title: var(--sp-1600); }
  .timeline[data-title='2'] { --title: calc(var(--sp-1600) + var(--sp-800)); }
  .timeline[data-title='3'] { --title: calc(var(--sp-1600) + var(--sp-1600)); }
  /* A numbered tree (scene #s9) keeps each step's room for the title: the number's column and the
     twist come on top, as the scene's wide entry column holds them. */
  .timeline[data-numbered][data-title='0'] { --title: calc(var(--sp-1000) + var(--layout-level-number) + var(--sp-300)); }
  .timeline[data-numbered][data-title='1'] { --title: calc(var(--sp-1600) + var(--layout-level-number) + var(--sp-300)); }
  .timeline[data-numbered][data-title='2'] { --title: calc(var(--sp-1600) + var(--sp-800) + var(--layout-level-number) + var(--sp-300)); }
  .timeline[data-numbered][data-title='3'] { --title: calc(var(--sp-1600) + var(--sp-1600) + var(--layout-level-number) + var(--sp-300)); }

  .timeline[data-scale='day'] { --column: var(--sp-300); }
  .timeline[data-scale='week'] { --column: var(--sp-100); }
  .timeline[data-scale='month'] { --column: var(--sp-050); }
  .timeline[data-scale='quarter'] { --column: var(--sp-025); }
  .timeline[data-scale='year'] { --column: var(--bw-hairline); }

  /* Positioned, so it is the containing block of what it scrolls: an absolutely positioned
     descendant of an unpositioned scroller overflows the page instead. */
  /* The chart stands on its own surface, its rows ruled, as a table does. */
  .scroller {
    position: relative;
    overflow-x: auto;
    padding: var(--sp-100) var(--sp-150);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-surface);
    container-type: inline-size;
  }
  .scroller:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }

  /* `max-content`, so the box is exactly as wide as the columns in it. A grid that filled its
     container would leave the tracks at their own width inside a wider box, and every measurement
     taken of it - which is how a drag finds its column - would be of the wrong thing.

     The margin clears the titles *and* the gap after them, so a column on the axis and the same
     column in a track are the same column. Without the gap in it the whole axis sits one gap to
     the left of the bars it rules, which at the day scale is a third of a day. */
  .axis {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: var(--column);
    inline-size: max-content;
    margin-inline-start: calc(var(--title) + var(--sp-100));
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
  }

  .tick {
    padding-block: var(--sp-025);
    color: var(--text-subtle);
    font-size: var(--fs-075);
    text-align: start;
    white-space: nowrap;
  }

  .tick[data-line] { border-inline-start: var(--bw-hairline) solid var(--border-subtle); }

  /* Today is the one mark that runs through the whole picture, so that a bar is read against it
     without counting columns. Rule 3: it is drawn on the axis and said in words below. */
  .tick[data-today] { position: relative; border-inline-start: var(--bw-ring) solid var(--accent-primary); }
  /* The word on the today line keeps a line of the axis to itself, under the ticks' labels: on the
     labels' line it ran into the next tick's label wherever columns are narrow. */
  .axis[data-marked] .tick { padding-block-end: calc(var(--sp-025) + var(--fs-075) * var(--lh-normal)); }
  .today-mark {
    position: absolute;
    inset-block-end: var(--sp-025);
    inset-inline-start: var(--sp-050);
    color: var(--accent-primary);
    font-size: var(--fs-075);
    font-weight: var(--fw-semibold);
    white-space: nowrap;
  }
  /* Said for a screen reader only, as VisuallyHidden's clip pattern does it. */
  .unseen {
    position: absolute;
    /* design-system-lint-ignore */
    width: 1px;
    /* design-system-lint-ignore */
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }

  /* In a track the mark is drawn over the cell rather than as its border: a border is taken out of
     the column, and on today's column - where bars most often start - a bar end would lose the
     ring's width and fall under the target floor. Drawn at the same inline start as the tick's
     border, so the line still runs straight through axis and rows; it takes no pointer. */
  .cell[data-today] { position: relative; }

  .cell[data-today]::after {
    content: '';
    position: absolute;
    inset-block: 0;
    inset-inline-start: 0;
    inline-size: var(--bw-ring);
    background: var(--accent-primary);
    pointer-events: none;
  }

  .rows,
  .plain {
    display: flex;
    flex-direction: column;
    gap: var(--sp-025);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .row { display: flex; align-items: center; gap: var(--sp-100); border-block-end: var(--bw-hairline) solid var(--border-subtle); }
  .row:last-child { border-block-end: none; }

  .row[data-carrying] { opacity: 0.7; }

  /* The title and the row's action share the title's width, so the axis rules the same columns
     with or without an action: the action's place is taken from the title, never added to the row. */
  .lead {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--sp-050);
    /* The step the scale gained for this: at the widest step it had, every entry truncated to
       three words, which makes the axis readable and the rows useless. A value that does not
       exist goes into tokens.json or is not needed (ADR-0029), so it went in. */
    inline-size: var(--title);
  }

  .action { display: inline-flex; flex: none; }

  /* A thumb's target (§7): a row and its title are layout.target tall where the pointer is coarse. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (pointer: coarse), (width < 600px) {
    .row { min-block-size: var(--layout-target); }
    .lead,
    .lead .title { align-self: stretch; }
    .lead > .title { min-block-size: var(--layout-target); }
  }

  /* A row's menu alone shows where the pointer or the keyboard is, as a list row's tools do: over
     the title's end, so the title keeps its width and the row its height. Never out of reach - in
     the reading order and focusable, so Tab brings it into view. An act with words stays drawn. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (hover: hover) and (width >= 600px) {
    .lead:has(.action) { position: relative; }
    .action:not(:has(button:not([aria-haspopup]))) {
      position: absolute;
      inset-block: 0;
      inset-inline-end: 0;
      align-items: center;
      padding-inline-start: var(--sp-100);
      background: var(--bg-surface);
    }
    .row[data-kind='summary'] .action { background: var(--bg-surface-sunken); }
    .row:not(:hover, :focus-within, :has(.action [aria-expanded='true'])) .action:not(:has(button:not([aria-haspopup]))) {
      inline-size: var(--sp-025);
      block-size: var(--sp-025);
      padding: 0;
      overflow: hidden;
      clip-path: inset(50%);
      white-space: nowrap;
    }
  }

  /* A child is indented under its parent, out of the title's width, so the axis keeps its columns. */
  .lead[data-depth='1'] { padding-inline-start: var(--sp-150); }
  .lead[data-depth='2'] { padding-inline-start: var(--sp-300); }
  .lead[data-depth='3'] { padding-inline-start: var(--sp-400); }
  .lead[data-depth='4'] { padding-inline-start: var(--sp-500); }

  /* A numbered tree (scene #s9): the number stands before the indent, so the titles of a level
     line up however long their numbers grow; the indent is the space after the number. */
  .lead[data-numbered] { padding-inline-start: 0; }
  .number,
  .head-number {
    flex: none;
    box-sizing: border-box;
    inline-size: var(--layout-level-number);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .head-number { display: inline-block; overflow: visible; }
  .number {
    color: var(--text-subtle);
    font-family: var(--font-mono);
    font-size: var(--fs-050);
    font-weight: var(--fw-semibold);
    font-variant-numeric: tabular-nums;
  }
  .lead[data-numbered][data-depth='1'] .number { margin-inline-end: var(--sp-150); }
  .lead[data-numbered][data-depth='2'] .number { margin-inline-end: var(--sp-300); }
  .lead[data-numbered][data-depth='3'] .number { margin-inline-end: var(--sp-400); }
  .lead[data-numbered][data-depth='4'] .number { margin-inline-end: var(--sp-500); }
  .tile { display: inline-flex; flex: none; }
  /* The twist's place, kept on a row without parts. Out of the tab order: the title's arrow keys
     are the keyboard's way, so a tree of many rows is not a tab stop per row twice. */
  .twist { display: inline-flex; flex: none; inline-size: var(--sp-300); justify-content: center; }
  .fold {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    inline-size: var(--sp-300);
    block-size: var(--sp-300);
    padding: 0;
    border: 0;
    border-radius: var(--r-sm);
    background: transparent;
    color: var(--text-subtle);
    font: inherit;
    cursor: pointer;
  }
  .fold:hover { background: var(--bg-surface-hover); color: var(--text-primary); }
  .fold:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  /* A tag gives way before the title: it grows from nothing up to its own width into what the
     title leaves. */
  .title:has(+ .tag) { flex: 0 1 auto; }
  .place { display: inline-flex; flex: none; }
  .tag {
    flex: 1 1 0;
    max-inline-size: max-content;
    min-inline-size: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    padding-inline: var(--sp-050);
    border-radius: var(--r-xs);
    background: var(--status-neutral-surface);
    color: var(--status-neutral-text);
    font-family: var(--font-mono);
    font-size: var(--fs-050);
    font-weight: var(--fw-medium);
    text-transform: uppercase;
    white-space: nowrap;
  }
  .title[data-strong] { font-weight: var(--fw-semibold); }

  .lanes { display: flex; flex-direction: column; }

  /* The baseline: a thin lane under the bar, the agreed dates against today's. */
  .lane { block-size: var(--sp-050); }
  .lane[data-kept] { background: var(--border-strong); }

  /* A summary spans its children: thinner and darker, so it does not read as one more task. */
  .cell[data-filled][data-summary] { block-size: var(--sp-050); background: var(--text-secondary); }

  /* The chain that decides the end, by more than its tint (SC 1.4.1, 1.4.11): a hatch of the
     surface's colour across the bar, and "critical" in the row's name. */
  .cell[data-filled][data-critical] {
    background-color: var(--status-danger-accent);
    background-image: repeating-linear-gradient(
      135deg,
      transparent 0 var(--sp-050),
      var(--bg-surface) var(--sp-050) var(--sp-100)
    );
  }

  /* A milestone is a diamond on its day, not a one-day bar: a date without a duration. */
  .cell[data-filled][data-milestone] {
    justify-content: center;
    overflow: visible;
    background: transparent;
  }

  .cell[data-filled][data-milestone]::before {
    content: '';
    flex: none;
    inline-size: var(--sp-150);
    block-size: var(--sp-150);
    background: var(--text-primary);
    rotate: 45deg;
  }

  .cell[data-filled][data-milestone][data-critical]::before { background: var(--status-danger-accent); }

  /* The knob after a bar's end, which a dependency is drawn from. */
  .knob {
    display: flex;
    align-items: center;
    justify-content: center;
    inline-size: var(--sp-300);
    block-size: var(--sp-300);
    border: 0;
    padding: 0;
    background: transparent;
    cursor: crosshair;
  }

  .knob::before {
    content: '';
    inline-size: var(--sp-100);
    block-size: var(--sp-100);
    border: var(--bw-ring) solid var(--accent-primary);
    border-radius: var(--r-full);
    background: var(--bg-surface);
  }

  .knob:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  /* The row a dependency would be drawn onto, outlined as well as tinted. */
  .row[data-link-target] {
    outline: var(--bw-ring) dashed var(--accent-primary);
    background: var(--bg-surface-hover);
  }

  .title {
    flex: 1 1 auto;
    min-inline-size: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    border: 0;
    border-radius: var(--r-md);
    padding: 0;
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    text-align: start;
  }

  button.title { cursor: pointer; }

  button.title:hover { background: var(--bg-surface-hover); }

  /* Rule 3, as a list row marks it: the open entry carries the rail as well as the tint. */
  .title[data-current],
  .entry[data-current] {
    background: var(--bg-surface-pressed);
    box-shadow: inset var(--bw-thick) 0 0 0 var(--accent-primary);
  }

  :global([dir='rtl']) .title[data-current],
  :global([dir='rtl']) .entry[data-current] {
    box-shadow: inset calc(var(--bw-thick) * -1) 0 0 0 var(--accent-primary);
  }

  .trayed { display: flex; align-items: center; gap: var(--sp-050); }

  button.title:focus-visible,
  .entry:focus-visible,
  .end:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  .track {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: var(--column);
    inline-size: max-content;
    touch-action: pan-y;
  }

  .cell { block-size: var(--sp-300); }

  /* A span is a bar; a point is a mark. Rule 3 keeps the two distinguishable without colour: the
     point is round and inset, the bar runs the width of every day it covers. */
  .cell[data-filled] {
    display: flex;
    align-items: center;
    justify-content: space-between;
    align-self: center;
    block-size: var(--sp-150);
    background: var(--accent-primary);
    cursor: grab;
  }

  /* The handle is taller than the bar it sits on, so that the target reaches the floor without the
     bar getting thicker. It overflows into the row's own `--sp-300` and no further. */
  .cell[data-filled]:has(.end) { overflow: visible; }

  .cell[data-point] { border-radius: var(--r-full); }

  /* The ends of a bar, which are what a drag of one date takes hold of.
     **The target is the cell; the mark is what is drawn in it.** A cell is `--sp-300` on the block
     axis at every scale and one column on the inline one, so at the day scale the target is
     24 x 24 - exactly where design-system.md §6 rule 1 puts the floor (WCAG 2.2 SC 2.5.8). At the
     week and month scales the column is narrower and cannot be widened: 24 px on a 4 px column
     would cover six days of the picture it exists to edit. That is SC 2.5.8's **Equivalent**
     exception, and the equivalent is real - the row's title opens the entry, where
     `DueDateControl` sets both dates with fields that do meet the floor (§11, 2.5.7 and 2.5.8).

     Taller than the bar it sits on, deliberately: the target reaches the floor without the bar
     getting thicker, and it overflows into the row's own `--sp-300` and no further. */
  .end {
    display: flex;
    font: inherit;
    align-items: center;
    inline-size: var(--column);
    block-size: var(--sp-300);
    border: 0;
    padding: 0;
    background: transparent;
    cursor: ew-resize;
  }

  /* Each end's mark sits at the bar's outer edge, so it reads as the end rather than as a notch
     somewhere inside the last day. */
  .end[data-end='start'] { justify-content: start; }
  .end[data-end='due'] { justify-content: end; }

  .end::before {
    content: '';
    inline-size: var(--sp-050);
    block-size: var(--sp-150);
    background: var(--accent-primary-pressed);
  }

  .undated { display: flex; flex-direction: column; gap: var(--sp-050); }

  .name {
    margin: 0;
    color: var(--text-primary);
    font-size: var(--fs-075);
    font-weight: var(--fw-medium);
    cursor: pointer;
  }

  .entry {
    border: 0;
    border-radius: var(--r-md);
    padding-block: var(--density-row-block);
    padding-inline: var(--sp-100);
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    text-align: start;
    cursor: grab;
    touch-action: pan-y;
  }

  .entry:hover { background: var(--bg-surface-hover); }

  /* A row the reader may not move offers no grip: the cursor says what a press does, which is
     open the entry. */
  .row[data-locked] .cell[data-filled] { cursor: default; }
  [data-locked] > .entry { cursor: pointer; }

  .said { margin: 0; color: var(--text-subtle); font-size: var(--fs-075); }

  /* Above the rows and taking no pointer, so a bar under an arrow still drags. */
  .arrows {
    position: absolute;
    inset-block-start: 0;
    inset-inline-start: 0;
    inline-size: 100%;
    block-size: 100%;
    overflow: visible;
    pointer-events: none;
  }

  .arrow {
    fill: none;
    stroke: var(--text-secondary);
    stroke-width: var(--bw-thick);
  }

  /* An arrow is a line with no surface to stand on, so its dashes say "too early" and its tint only
     strengthens them; the danger status is drawn in the words below (design-system.md §6 rule 3). */
  .arrow[data-early] {
    stroke: var(--text-primary);
    stroke-dasharray: var(--sp-050) var(--sp-025);
  }

  /* The dependencies of the row under the pointer or the focus, drawn and said more strongly. */
  .arrow[data-lit] { stroke: var(--accent-primary); stroke-width: var(--bw-ring); }
  .dependencies [data-lit] { color: var(--text-primary); }

  /* The grip: a target as wide as the floor (SC 2.5.8) over the gap between titles and axis. */
  .grip {
    position: absolute;
    z-index: 1;
    inset-block-start: 0;
    inset-inline-start: calc(var(--title) + var(--sp-050) - var(--sp-150));
    inline-size: var(--sp-300);
    block-size: var(--sp-300);
    cursor: col-resize;
    touch-action: none;
  }

  .grip::after {
    content: '';
    position: absolute;
    inset-block: 0;
    inset-inline-start: calc(50% - var(--bw-hairline));
    inline-size: var(--bw-thick);
    border-radius: var(--r-sm);
    background: var(--border-strong);
  }

  .grip:hover::after,
  .grip:focus-visible::after { background: var(--accent-primary); }

  .grip:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--bw-hairline); }

  .head path { fill: var(--text-secondary); }
  .head[data-early] path { fill: var(--text-primary); }

  .dependencies {
    display: flex;
    flex-direction: column;
    gap: var(--sp-025);
    margin: 0;
    padding: 0;
    list-style: none;
    color: var(--text-subtle);
    font-size: var(--fs-075);
  }

  .dependencies [data-early] {
    align-self: flex-start;
    padding: 0 var(--sp-050);
    border-radius: var(--r-sm);
    background: var(--status-danger-surface);
    color: var(--status-danger-text);
  }

  .empty { margin: 0; padding: var(--sp-150); color: var(--text-subtle); font-size: var(--fs-075); }

  /* Outline columns (a Gantt's start, end, duration, person) between the titles and the axis. The
     count comes as data attributes, so the width is a sum of space steps, never a number (rule 15). */
  .timeline { --wide-n: 0; --narrow-n: 0; --outline: calc(var(--wide-n) * var(--sp-800) + var(--narrow-n) * var(--sp-400)); }
  .timeline:not([data-wide='0']) .axis,
  .timeline:not([data-narrow='0']) .axis { margin-inline-start: calc(var(--title) + var(--sp-200) + var(--outline)); }
  .timeline[data-wide='1'] { --wide-n: 1; }
  .timeline[data-wide='2'] { --wide-n: 2; }
  .timeline[data-wide='3'] { --wide-n: 3; }
  .timeline[data-wide='4'] { --wide-n: 4; }
  .timeline[data-wide='5'] { --wide-n: 5; }
  .timeline[data-wide='6'] { --wide-n: 6; }
  .timeline[data-narrow='1'] { --narrow-n: 1; }
  .timeline[data-narrow='2'] { --narrow-n: 2; }
  .heads {
    position: absolute;
    inset-block-start: var(--sp-100);
    inset-inline-start: var(--sp-150);
    display: flex;
    gap: var(--sp-100);
    align-items: end;
    padding-block: var(--sp-025);
    color: var(--text-secondary);
    font-size: var(--fs-075);
    font-weight: var(--fw-medium);
  }
  .head-title { flex: none; inline-size: var(--title); }
  .outline { display: flex; flex: none; inline-size: var(--outline); color: var(--text-secondary); font-size: var(--fs-075); font-variant-numeric: tabular-nums; }
  .outline-cell { flex: none; overflow: hidden; inline-size: var(--sp-800); white-space: nowrap; text-overflow: ellipsis; }
  .outline-cell[data-narrow] { inline-size: var(--sp-400); }
  .heads .outline-cell { overflow: visible; }

  /* A phase (a summary) is a band across the row, so the outline reads in sections. */
  .timeline[data-look='gantt'] .row[data-kind='summary'] { background: var(--bg-surface-sunken); font-weight: var(--fw-medium); }

  /* A few words after the bar; they overflow into the free columns and take no pointer. */
  .cell[data-filled]:has(.note) { position: relative; overflow: visible; }
  .note {
    position: absolute;
    inset-inline-start: calc(100% + var(--sp-300));
    color: var(--text-secondary);
    font-size: var(--fs-075);
    white-space: nowrap;
    pointer-events: none;
  }
  /* From the diamond's middle: a one-day cell is narrower than the diamond drawn on it. */
  .cell[data-milestone] .note { inset-inline-start: calc(50% + var(--sp-150)); }

  /* Done in the success tone, beside the word *done* after it (rule 3). */
  .cell[data-filled][data-done]:not([data-milestone]) { background: var(--status-success-accent); }

  /* Weekends shaded, so a bar's working days are read against them. */
  .cell[data-weekend]:not([data-filled]) { background: var(--bg-surface-sunken); }

  /* Coloured by a field: the chart's categorical palette, never a status colour (WB-2). */
  .cell[data-filled][data-tone='1'] { background: var(--chart-categorical-1); }
  .cell[data-filled][data-tone='2'] { background: var(--chart-categorical-2); }
  .cell[data-filled][data-tone='3'] { background: var(--chart-categorical-3); }
  .cell[data-filled][data-tone='4'] { background: var(--chart-categorical-4); }
  .cell[data-filled][data-tone='5'] { background: var(--chart-categorical-5); }
  .cell[data-filled][data-tone='6'] { background: var(--chart-categorical-6); }
  .cell[data-filled][data-tone='7'] { background: var(--chart-categorical-7); }

  /* Slack: a thin line after the bar up to the last day it may end. */
  .cell[data-slack] { position: relative; }
  .cell[data-slack]::before {
    content: '';
    position: absolute;
    inset-inline: 0;
    inset-block-start: 50%;
    block-size: var(--bw-hairline);
    background: var(--text-secondary);
  }

  /* The light timeline: bars outlined and calm; the critical hatch is the Gantt's (E-16). */
  .timeline[data-look='light'] .cell[data-filled]:not([data-summary]):not([data-milestone]) {
    background: var(--accent-primary-subtle);
    background-image: none;
    box-shadow: inset 0 var(--bw-hairline) var(--accent-primary), inset 0 calc(-1 * var(--bw-hairline)) var(--accent-primary);
  }
  .timeline[data-look='light'] .cell[data-filled][data-first]:not([data-summary]):not([data-milestone]) {
    box-shadow: inset var(--bw-hairline) 0 var(--accent-primary), inset 0 var(--bw-hairline) var(--accent-primary), inset 0 calc(-1 * var(--bw-hairline)) var(--accent-primary);
  }
  .timeline[data-look='light'] .cell[data-filled][data-last]:not([data-summary]):not([data-milestone]) {
    box-shadow: inset calc(-1 * var(--bw-hairline)) 0 var(--accent-primary), inset 0 var(--bw-hairline) var(--accent-primary), inset 0 calc(-1 * var(--bw-hairline)) var(--accent-primary);
  }
  .timeline[data-look='light'] .cell[data-filled][data-first][data-last]:not([data-summary]):not([data-milestone]) {
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--accent-primary);
  }
  .timeline[data-look='light'] .cell[data-filled][data-summary] { background: var(--text-primary); }

  /* In the light look a bar takes its level's colour (scene #s9); a parent without dates of its
     own spans what is below as a hatched, dashed band, so it does not read as dates set. */
  .cell[data-color='slate'] { --bar-bg: var(--label-slate-bg); --bar-fg: var(--label-slate-fg); }
  .cell[data-color='blue'] { --bar-bg: var(--label-blue-bg); --bar-fg: var(--label-blue-fg); }
  .cell[data-color='teal'] { --bar-bg: var(--label-teal-bg); --bar-fg: var(--label-teal-fg); }
  .cell[data-color='green'] { --bar-bg: var(--label-green-bg); --bar-fg: var(--label-green-fg); }
  .cell[data-color='lime'] { --bar-bg: var(--label-lime-bg); --bar-fg: var(--label-lime-fg); }
  .cell[data-color='amber'] { --bar-bg: var(--label-amber-bg); --bar-fg: var(--label-amber-fg); }
  .cell[data-color='orange'] { --bar-bg: var(--label-orange-bg); --bar-fg: var(--label-orange-fg); }
  .cell[data-color='red'] { --bar-bg: var(--label-red-bg); --bar-fg: var(--label-red-fg); }
  .cell[data-color='magenta'] { --bar-bg: var(--label-magenta-bg); --bar-fg: var(--label-magenta-fg); }
  .cell[data-color='violet'] { --bar-bg: var(--label-violet-bg); --bar-fg: var(--label-violet-fg); }
  .timeline[data-look='light'] .cell[data-filled][data-color]:not([data-summary]):not([data-milestone]):not([data-done]):not([data-point]) {
    background: var(--bar-fg);
    box-shadow: none;
  }
  /* A bar in its level's colour is drawn whole, as #s9 draws it; its ends mark themselves only
     under the pointer, in the surface's colour so they read on every level's colour. */
  .timeline[data-look='light'] .cell[data-filled][data-color] .end::before { background: var(--bg-surface); visibility: hidden; }
  .timeline[data-look='light'] .cell[data-filled][data-color]:hover .end::before { visibility: visible; }
  /* A point is a ring in its level's colour, filled once done, as #s9 draws an activity's date;
     as specific as the outlined one-day bar, which it would otherwise lose to. */
  .timeline[data-look='light'] .cell[data-filled][data-color][data-point] { justify-self: center; inline-size: var(--sp-150); }
  .timeline[data-look='light'] .cell[data-filled][data-first][data-last][data-color][data-point]:not([data-done]) { background: var(--bg-surface); box-shadow: inset 0 0 0 var(--bw-thick) var(--bar-fg); }
  .timeline[data-look='light'] .cell[data-filled][data-first][data-last][data-color][data-point][data-done] { background: var(--bar-fg); box-shadow: none; }
  .timeline[data-look='light'] .cell[data-filled][data-summary][data-color] {
    box-sizing: border-box;
    block-size: var(--sp-150);
    background: repeating-linear-gradient(135deg, var(--bar-bg) 0 var(--sp-050), transparent var(--sp-050) var(--sp-100));
    border-block: var(--bw-thick) dashed var(--bar-fg);
  }
  .timeline[data-look='light'] .cell[data-filled][data-summary][data-color][data-first] { border-inline-start: var(--bw-thick) dashed var(--bar-fg); border-start-start-radius: var(--r-sm); border-end-start-radius: var(--r-sm); }
  .timeline[data-look='light'] .cell[data-filled][data-summary][data-color][data-last] { border-inline-end: var(--bw-thick) dashed var(--bar-fg); border-start-end-radius: var(--r-sm); border-end-end-radius: var(--r-sm); }

  /* A bar's ends are rounded, so a run of day cells reads as one bar. */
  .cell[data-filled][data-first]:not([data-milestone]):not([data-summary]) { border-start-start-radius: var(--r-sm); border-end-start-radius: var(--r-sm); }
  .cell[data-filled][data-last]:not([data-milestone]):not([data-summary]) { border-start-end-radius: var(--r-sm); border-end-end-radius: var(--r-sm); }

  /* On a phone the chart comes first (user-experience.md §7.5): a column of titles would leave the
     bars a sliver, so each title stands on its own line above its bar, as wide as what is visible
     and kept in view while the chart scrolls within itself. By the viewport, not the container: a
     chart narrowed by a pane beside it keeps its columns and scrolls sideways instead. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .axis,
    .timeline:not([data-wide='0']) .axis,
    .timeline:not([data-narrow='0']) .axis { margin-inline-start: 0; }
    .heads, .outline, .note { display: none; }
    .rows { inline-size: max-content; min-inline-size: 100%; }
    .row { flex-direction: column; align-items: flex-start; gap: 0; }
    .lead {
      position: sticky;
      inset-inline-start: 0;
      z-index: 1;
      box-sizing: border-box;
      inline-size: 100cqi;
      background: var(--bg-canvas);
    }
    .lanes { flex: none; }
    .grip { display: none; }
    /* The title stands on its own line here: a number of a fixed width and the indent would leave
       a deep title a few letters. A numbered row says its depth by its number, so it drops the
       indent; an unnumbered one is indented by smaller steps. */
    .lead[data-numbered] .number { inline-size: auto; margin-inline-end: var(--sp-100); }
    .lead[data-depth='1'] { padding-inline-start: var(--sp-100); }
    .lead[data-depth='2'] { padding-inline-start: var(--sp-150); }
    .lead[data-depth='3'] { padding-inline-start: var(--sp-200); }
    .lead[data-depth='4'] { padding-inline-start: var(--sp-300); }
    .lead[data-numbered][data-depth] { padding-inline-start: 0; }
    .lead[data-numbered][data-depth] .number { margin-inline-end: var(--sp-100); }
  }
</style>
