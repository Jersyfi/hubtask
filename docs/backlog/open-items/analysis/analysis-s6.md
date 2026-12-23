# Stage 6 — the design system, accessibility, the phone, messages, the tour, small screens

Analysed read-only at `05ba18b48` (main's HEAD). Every statement about today carries a path and line
as read on that commit. Paths are relative to the worktree root. "DS" is `packages/design-system/src`,
"WB" is `apps/webapp/src/lib/whiteboards`. "Shared" means the fix belongs in a design-system
component or a frame module every screen uses; "one screen" means one screen's own component.

Read for this stage: `AGENTS.md`, `apps/webapp/AGENTS.md`, `packages/design-system/AGENTS.md`,
`docs/architecture/user-experience.md` (§3.4, §5.12), `docs/design/design-system.md` (§4 overlays and
waves, §6 the five widths, §8 tour, §10 accessibility rows, §11.4), `docs/backlog/whiteboard/decisions.md`
D-10, D-12 to D-17, D-25, D-33, D-34, D-37, `build-plan.md` "Noted for Z1" and "What Z1 left"
(lines 878-1061), every issue body of the stage (`gh issue view`), and the scratchpad's
`today-issues.md` and `validity-clients.md`.

---

## 1. Items

Verdict: VALID (true as written), PARTLY (part true, part moved or wrong), BY DESIGN (the released
concept decided it), UNREPRODUCED. Size: S one step, M a few steps, L needs a design or a brief.

### Family M — Messages (toasts)

**#1985 Messages pile up on a phone and cover what they speak of — VALID, L (design), shared (frame).**
- The stack has no cap: `ToastModel.show` keeps every offering message (`apps/webapp/src/lib/frame/toasts.ts:122-127`),
  a plain one replaces plain ones only. Five *Undo* messages stand at once.
- Place: bottom-end corner (`apps/webapp/src/lib/frame/ToastStack.svelte:137-148`); on a board centred across
  the whole stage above the dock (`:164-171`) — across an open side pane too, which is why at 1280 the
  restore message covers the History pane's rows. Below 600 px with a sheet open it stands under the
  top islands (`:174-179`), where a seven-line message covers the sheet's heading and *Close*.
- Identical messages: the board's removal says one sentence for every object, nothing names it
  (the build-plan line, `build-plan.md:937-943`).
- Left: a rule for the stack (count, fold, place beside a pane), and messages that name their object.

**#1988 The act beside the sentence runs long in German below 600 px — VALID, S, shared (DS `Toast`).**
- `Toast` is one flex row: mark, text, action, dismiss (`DS/Toast.svelte:46-53, 56-59`); the text shrinks to
  what the act leaves (`:91`). Below 600 the act belongs under the sentence.

**#2007 One act, two sentences for undo — VALID, S, one screen (board store).**
- A message's *Undo* says `app.undo.done` "Undone." (`WB/store/BoardStore.svelte.ts:1395`, `locales/en.json:6917`);
  Ctrl/⌘ Z says `app.whiteboards.undone` "Your last change is undone." (`BoardStore.svelte.ts:1380`,
  `locales/en.json:16697`). The rest of the product says `app.undo.done` for every undo
  (`apps/webapp/src/lib/entries/undo.ts:58`, `apps/webapp/src/lib/frame/WorkspaceNav.svelte:655`).
- Left: Ctrl/⌘ Z on the board says `app.undo.done`; `app.whiteboards.undone` is then unused and
  removed from both locales; `apps/webapp/e2e/whiteboardsession.test.mjs:1634` waits for "Your last change
  is undone." and changes with it (behaviour changed on purpose, named in the description).

### Family P — The board on a phone and in small windows

**#1989 A phone cannot present — BY DESIGN (premise wrong), L if wanted, one screen.**
- The issue says scene `present` "has no phone size". False: the scene says "At 390 presenting is
  followed, not given: a phone shows the follow frame and 'Du folgst Amelia' with 'Stopp'"
  (`docs/backlog/whiteboard/mockups/scenes-together.js:65-66`), and `specification-client.md:2116-2117` says
  *Present* stands "as an icon at the tablet's widths and not on a phone (scene present: a phone
  follows, it does not present)". The code follows it: `WB/chrome/PeopleIsland.svelte:85-89` draws
  *Present* only `!viewport.isCompact`.
- UC-CNV-05 check 8 names no width. Left: nothing, unless the owner wants presenting on a phone
  (open point O-3, a design is sketched in §2.P4).

**#1990 "Covered for others" not drawn at a phone's fitted zoom — VALID (wider than stated), S, one screen.**
- Both marks are drawn only where `far === 'words'` (`WB/stage/render/Sticky.svelte:23-24`; the same in
  `Shape.svelte`, `Text.svelte` per D-25). At fitted zoom `far` is `'bars'`, so neither the maker's
  "Covered for others" nor the others' "Covered" glyph is drawn. The issue names only the first.
- Left: at `bars`, the glyph alone (`CoverMark` already draws it without words, `isWorded=false`,
  `WB/stage/render/CoverMark.svelte:15-17`), at a least size on the screen.

**#1993 A tap beside an entry card's key at fitted zoom — VALID (unmeasured), S, one screen.**
- The page and board cards' open mark loses its link under a finger below 24 px
  (`WB/stage/render/Card.svelte:36-41`, built by D-37 after 7 to 8 of 10 taps opened the page). The entry
  card's key is always a link (`Card.svelte:80-86`), with no such rule.
- Left: measure with D-37's ten taps; if any opens the entry, the key takes the same rule.

**#1995 The list view at 390 cuts words after ~20 characters — VALID, S, one screen.**
- Each row is one flex line: kind, words (`white-space: nowrap; text-overflow: ellipsis`), every meta,
  *Show* (`WB/BoardList.svelte:99-108, 138-153`). At 390 the words get what kind, meta and button leave.
- Left: below `medium` the row stacks as `user-experience.md:843-846` (§5.12) asks of a table.

**#2026 An office file's card cannot be chosen at 390 — UNREPRODUCED, S after a reproduction.**
- No cause read. It needs a document server, which `make dev` does not run (issue body). Component:
  `WB/stage/render/File.svelte`. Left: reproduce on a stack with the document server, then fix.

**#2018 A card's open mark without its link and a screen reader — VALID (untried), not built.**
- Under a finger the mark is drawn without its `<a>` below 24 px (`Card.svelte:65-71`), so it leaves a
  screen reader's link list there. The board is one Tab stop and reads objects by announcements (D-39).
- Left: a screen-reader run (VoiceOver on macOS and NVDA on Windows) on a phone width. Nothing is
  built before that run shows a loss: *Open* in the bar, Enter and the double tap remain.

**#1986 *Show everything* fits under the open import pane at 820 — VALID, S, one screen. Shared cause with #2002, #2022.**
- `fitAll()` fits `bounds(this.elements)` into the whole stage, not the room
  (`WB/store/BoardStore.svelte.ts:1595-1598`), while `room()` already ends at an open pane
  (`:1055-1080`) and `fitOpening` uses it (`:1745-1752`).

**#2002 A chosen table's "+" stands past the fit — VALID, S, one screen. Shared cause.**
- Only `fitChosen` adds the table's "+" reach (`BoardStore.svelte.ts:1600-1607`); `fitAll`, `fitOpening`,
  `fitShown` after a put (`viewAfterPut`, `:590`) and the reveal (`revealed`, `:1717`) take the boxes
  alone.

**#1969 (D-33) A board's pane in a low, wide window — VALID, M, shared (DS `CanvasPane`, token) and one screen (dock).**
- The pane's rule is by width only (`DS/CanvasPane.svelte:82, 108-113`). D-33's premise "no
  `@media (height …)` exists in `apps/webapp/src`" is **false**: `WB/BoardCanvas.svelte:436` holds
  `@media (width < 905px), (height < 600px)`, and `apps/webapp/src/lib/frame/viewport.svelte.ts:45, 89`
  answers `isShort` (height below `medium`, 600). No token names a height; D-33's `low` (500) is new.
- Left: D-33's plan as decided (token `low`, `CanvasPane`, `BoardDock`, `viewport.isLow`), with the
  premise corrected in `decisions.md` D-33 and the description.

### Family D — Design-system overlays and controls

**#1977 `Menu` draws checked marks at the item's end, untinted — VALID, M, shared (DS), owner's (O-1).**
- `DS/Menu.svelte:203-206` draws the mark after the label, `.check { grid-column: 4 }` (`:430-439`); the same in
  `DS/ContextMenu.svelte:145-146` and the phone's `DS/Sheet.svelte:184-187`. `MenuItem.kind`'s doc says
  "its mark stands at the item's end" (`DS/overlay.ts:90-95`), and so does `design-system.md:400-403`
  ("a tick at the end of the chosen one", "a small `CheckMark` at the end"). The whiteboard's scene
  `background` draws it at the start, the row tinted (KP-44, KC-67, `build-plan.md:257, 337`).
- Moving the mark changes a rule of a subject document: owner's.

**#1978 A popover opened from a menu row by the pointer shows the focus ring — VALID, S, shared (DS) + one screen.**
- `Menu` calls `onselect?.(item.id)` only (`DS/Menu.svelte:37, 141-152`). `Popover` already opens without
  the ring when told it was opened by a press (`isOpenedByPress`, `DS/Popover.svelte:38, 63, 146`).
  The board menu opens the background panel in a microtask (`WB/chrome/TitleIsland.svelte:138`), and
  `BackgroundOptions` passes no `isOpenedByPress` (`WB/chrome/BackgroundOptions.svelte:24`).
- Left: `onselect(id, how)` (additive second argument) in `Menu`, `ContextMenu`, `Sheet`; the board
  passes it to the `Popover`.

**#2001 At 200 % (720 × 450) the new board's sheet shows less than one row — VALID, S, shared (DS `Dialog`).**
- A sized dialog stands at most `100% − 2 × sp.600` high (`DS/Dialog.svelte:385-389`), i.e. 450 − 96 = 354 px,
  with its head and foot kept; only below 600 px *wide* does an M or L take the whole screen and move
  its primary into the bar (`:447-470`). 720 px is wider, so the rule does not apply. The new board's
  sheet is `size="l"` (`WB/chrome/NewBoard.svelte:110`).
- Left: the same full-screen rule for a window lower than `low` (500), shared with #1969's token.

**#2003 The embed dialog leaves the focus on its heading — VALID, S, shared (DS `Dialog`).**
- `Dialog` looks for its first field once at opening (`DS/Dialog.svelte:205-213`, `firstField` `:157-166`);
  `BoardEmbedDialog` draws its radio list only once the boards arrive (`apps/webapp/src/lib/pages/BoardEmbedDialog.svelte:34, 90-91`).
  `keptFocus` then leaves it on the heading (`Dialog.svelte:216-242`).
- Left: a field that arrives while the focus still stands where the opening put it takes the focus.
  Side note: that dialog draws its own `aria-live` paragraphs (`BoardEmbedDialog.svelte:91, 100`), a
  second live region beside the frame's one (`announce.svelte.ts:13-16`); they are replaced by one
  announcement when the list arrives.

**#1966 (D-12) Modal dialogs wrap Tab — VALID, M, shared (DS).** Premise holds: `focus.ts` says
"`Dialog` needs none of this - a modal `<dialog>` is trapped by the browser" (`DS/focus.ts:150-154`);
`Sheet` and `Drawer` open with `showModal()` (`DS/Sheet.svelte:129`, `DS/Drawer.svelte:165`) and handle no
Tab. 319 `<Dialog` occurrences in `apps/` and `packages/` (counted with `git grep -c`). Left: D-12's plan.

**#1967 (D-13) `ProgressBar` stops announcing its words — VALID, M, shared (DS) + callers.**
`<span class="value" aria-live="polite">` (`DS/ProgressBar.svelte:51-52`). 32 files hold `<ProgressBar`
today (D-13 counted 29 uses). Left: D-13's plan; each running caller announces start and end once.

**#1968 (D-14) An unavailable quiet button loses its box — VALID, S, shared (DS, tokens).**
`.button[aria-disabled='true']` gives every tone the sunken box (`DS/Button.svelte:231-234`), the same in
`IconButton`. No `text.disabled` token exists (`git grep` over `tokens/` and `src/`: none). Left: D-14's
plan, and a look at the *Anonymous* switch in dark (`WB/chrome/panes/SessionPane.svelte`, not measured).

**#1971 (D-17) Each label colour's hue range in the tokens — VALID, S, shared (DS tokens, token build, `infrastructure/boardfile`).**
`LabelHues.gen.go` carries each label's ink hue, not a range start (`infrastructure/boardfile/LabelHues.gen.go:11-22`);
`nearestLabel` takes the nearest hue (`infrastructure/boardfile/Colour.go:128-140`); the format is written by
`packages/design-system/build/formats.js:267-270`. Left: D-17 plan item 4 (`from` per label: red 12°, lime 116°).
No screen changes; it is in this stage because it is a token task.

**Decision #1952 `NavLevel` takes the focus on a change from outside — VALID, S, shared (DS), owner's word (O-7).**
`NavLevel` focuses its back button on every change of `levelKey` (`DS/NavLevel.svelte:62-68`). `WorkspaceNav`
works around it by drawing the level anew when the focus is outside the column
(`apps/webapp/src/lib/frame/WorkspaceNav.svelte:228-240, 1652`); `AreaNav` does not
(`apps/webapp/src/lib/frame/AreaNav.svelte:96`). Left: the rule inside `NavLevel`; the workaround removed.

### Family A — Announcer and focus

**#1992 The announcer keeps only the last sentence of one tick — VALID, S, shared (frame).**
- `say` clears the region and sets the sentence in a microtask (`apps/webapp/src/lib/announce.svelte.ts:37-42`);
  two calls in one task queue two microtasks, and only the second's text is rendered. The one region is
  `apps/webapp/src/lib/frame/AppFrame.svelte:1142`. Three places work around it and say so:
  `toasts.ts:58-62` (`isUnsaid`), `BoardStore.svelte.ts:1444-1450` (`#saidWith`), and
  `BoardStore.svelte.ts:624, 2624`. 138 files call `announcer.say`.
- Left: the announcer joins every sentence said in one tick; the comments that state the limit are
  rewritten (the workarounds stay correct; `#saidWith` keeps its order).

**#1996 A focus ring after a sign-in ended with Enter — VALID (cause read, not run), S, one screen.**
- A board takes the focus once on opening with `surface.focus({ preventScroll: true })`
  (`WB/stage/Stage.svelte:561-569`), no `focusVisible` option, so the browser's heuristic follows the last
  key — the Enter of the sign-in — and draws the ring. `unring()` handles only a later press (`:304-309`).
- Left: the opening focus passes `focusVisible: false` unless the board was opened by a key.

**#1997 Tab onto the header's search opens the palette — VALID, S, one screen; it also breaks a documented rule.**
- `SearchField … onfocus={() => palette.enter()}` (`apps/webapp/src/lib/palette/Palette.svelte:755`), and
  `enter()` opens it (`apps/webapp/src/lib/palette/palette.svelte.ts:77-82`). The rows are `<button role="option">`
  with no `tabindex="-1"` (`Palette.svelte:768-772`), so Tab walks them.
- `design-system.md:1364` (§10, 3.2.1/3.2.2) says "No `onfocus` handler in either client tree"; two more
  exist (`apps/webapp/src/views/SignInView.svelte`, `DS/QueryLine.svelte`, not read here).
- Left: open on a press, on typing and on Alt+↓/↓, not on focus; rows out of the Tab order
  (`aria-activedescendant` already names the active one, `Palette.svelte:760`).

**Decision #1951 Where the board's Tab stop stands — VALID, nothing to build if kept (O-6).**

### Family U — Undo

**#2014 The undo rule's gap at 3,000 sequences of 30 acts — VALID (known), not built.**
- D-16's "As J2 built it" (`decisions.md:1180-1201`): 5 of 3,000 random sequences end with a press that
  changes nothing; "The gap is left". The replay that found it is not in the repository
  (`packages/whiteboard/test/` holds no such replay; read by file list and `grep`).
- Left: nothing to build (AGENTS.md "Style": the effect is one press that does nothing; no person has met
  it). Close the issue with the reason, and name the limit in `specification-client.md` §3.6.

### Family C — Comments

**#1979 UC-CNV-09 check 7: comments offered whether or not *Comments* is in use — VALID, M, one screen (board).**
- UC-CNV-09 `state: partial`, *Today* says check 7 is not met (`docs/usecases/whiteboard/UC-CNV-09-discuss-a-whiteboard-where-it-is-drawn.md:31, 42`).
  The option exists (`core/domain/model/module/Option.go:110`, `module.whiteboard.comments` in
  `apps/webapp/src/lib/settings/catalogue.gen.json:2259`); the server refuses with `module.option_off` per the check.
- The client draws comments unconditionally: the comment button (`WB/chrome/PeopleIsland.svelte:98`), the
  bar's `comment` act on every kind (`WB/bars.ts:20-29`), the dock's comment tool (`WB/dock.ts:11`), pins and
  the pane (`WB/BoardComments.svelte`). The model is `7ba16d63f` (Sessions): `BoardCanvas.svelte` reads
  the hub's `options_on` through `modules.here` into `store.hasSessions`.

**#2022 Comment pins near the top left sit under the title island — VALID, S, one screen. Shared cause with #1986, #2002.**
- No fit counts pins; `fitAll` takes no room (above). A pin is drawn above its anchor point, so a pin on
  an object at the board's top-left edge stands under the title island after a fit.

**#1970 (D-34) One comment field with person chips — VALID, L, structural for the entry part.**
- The board's three fields are `Textarea`s writing "@Name " text (`WB/CommentComposer.svelte`,
  `WB/BoardComments.svelte`; D-34 Why). Entry comments already use `Composer` with the pages' editor
  (`apps/webapp/src/lib/people/CommentPanel.svelte`), but their mention dialog offers entries and inventory
  objects only (`apps/webapp/src/lib/entries/MentionDialog.svelte`, per D-34; not re-read line by line).
- The server parses person mentions only for boards: `whiteboard.Mentions` (`core/domain/model/whiteboard/Comment.go:131-140`),
  told by `RecordWhiteboardMention` (`core/application/service/notification/RecordWhiteboardMention.go`).
  Entry comments tell "everybody on" the entry for `CommentCreated` (`core/application/service/notification/RecordNotifications.go:168-172, 208-227`);
  its comment says every recipient comes from a membership of the entry, so no authorisation is asked
  (`:211-216`). A mentioned person breaks that premise.
- UC-WRK-19 `state: built`; *Where it ends* promises "`@` for people and entries"
  (`docs/usecases/work/UC-WRK-19-discuss-an-entry-and-see-what-happened-to-it.md:49-50`), not built.

### Family T — The product tour

**#1981 L-12: *Next* leads to the administration — PARTLY, S (a walk, then close or fix).**
- The reader's part is fixed and held: the configure step is added only `if (reachesAdministration)`
  (`apps/webapp/src/lib/product/producttour.ts:40`), walked by `apps/webapp/e2e/producttour.test.mjs:95`.
- For an administrator *Next* leading to `/administration/modules` is the designed third step
  (`user-experience.md:427-429`). "Loses its second step": the find step points at the row in the column,
  "which only `expanded` pins; elsewhere the step is passed over" (`producttour.ts:37-38`); below 905 px
  it is skipped on purpose. Not walked here at 1280.
- Left: one walk as administrator at 1280 asserting steps 1, 2, 3 in order; close if green.

**#2004 A product's tour not answered comes back in a fresh tab — VALID, S, one screen; the as-built text of a subject document changes (O-4).**
- The product is written seen only in `#end()` (`apps/webapp/src/lib/product/producttour.svelte.ts:99-117`); a tab
  remembers it showed the mark (`#shown`, `:29, 75`), a fresh tab does not. `user-experience.md:426-433`
  says so as built; its rule above it says the mark is shown "once per person" (`:419-420`).

**#1908 The tour walk at 390 × 844 sees "Step 4 of 8" twice — UNREPRODUCED, S after a reproduction.**
- `apps/webapp/e2e/tourclick.test.mjs:87-88` still asserts the count; the base tour changed in #1927 and
  #1947 (`validity-clients.md:90-93`). Not seen in the logs read there since 2026-11-24.
- Left: by hand at 390, per `known-traps.md` "Flaky tests", at several pauses; only then a fix.

### Family S — Small screens and cards of the board

**#1994 The card dialog lists boards of one name alike — VALID, cause found, S, one screen.**
- `CardDialog` reads `each.parent_id` for a hint (`WB/chrome/dialogs/CardDialog.svelte:43-50`), but a board
  carries `parent_page_id` (`api/openapi.yaml:47459`, `Whiteboard`), and its title map holds only the
  list's own rows (boards), never pages. So a board's row never has a hint.
- Left: a board's row says the page it stands under, else when it changed and how many objects it holds.

**#2005 No drawn state for a timer sound not yet allowed — VALID, S, one screen.**
- The bell draws `bell` or `bell-off` from the person's choice alone (`WB/chrome/SessionStrip.svelte:66`); the
  sound runs only after a press primes it (`WB/store/sound.ts:78-89`), and nothing tells the strip.

**#2019 An open entry card's lozenge leaves a gap where no box is drawn — VALID, S, one screen + picture.**
- The lozenge stands at `x + 42` always (`WB/stage/render/Card.svelte:97-99`); the box is drawn only
  `if ctx.isWritable` (`:101-115`). In a picture the lozenge stands at `x + 42`
  (`packages/whiteboard/src/svg.ts:299-302`) and the box only for a ticked card (`:306-310`).

**#2020 The unnamed person's avatar shows initials of the placeholder words — VALID, M, shared (DS `Avatar`) + callers.**
- `Avatar` takes initials from its `name` (`DS/Avatar.svelte:28-40`). Callers pass
  `accounts.nameOf(id) ?? t('app.people.unnamed')` ("Somebody in this workspace", `locales/en.json:9316`);
  20 such lines in `apps/webapp/src` were listed by `git grep`. Three private `initialsOf` exist
  (`apps/webapp/src/lib/workspace/branding.ts:159`, `apps/webapp/src/lib/data/grants.ts:26`, `Palette.svelte:733`),
  and the board card uses one (`Card.svelte:93`). Which avatar J4 saw is not recorded.

**#2024 The administration's *Templates* row with many templates — VALID, S, one screen.**
- `SettingRow` centres its two columns (`DS/SettingRow.svelte:86-87`); the board settings put the whole
  template list into one row's control (`apps/webapp/src/views/WhiteboardSettingsView.svelte:92-96`).

**#2025 An emptied title shows no placeholder in the dialog of a board under a page — VALID per the review, S; component not located.**
- The board's rename dialog keeps the old name for an empty title and gives no new one
  (`apps/webapp/src/views/WhiteboardsView.svelte:92-97, 214-217`), so it is not the dialog meant ("names the
  name the board then gets"). The dialog of a board under a page was not found by search; the builder
  finds it by walking *Contents* › a page › a board's dialog.

**#2027 *Make a task from it* lists a type twice — UNREPRODUCED, S.**
- The list is `offeredTypes(entryTypes.all, 'TASK', offered, hub)` (`WB/chrome/dialogs/TaskDialog.svelte:28-33`).
  Two ways to a double read in the code: an `offered` list naming a key twice yields it twice
  (`apps/webapp/src/lib/data/entrytypes.ts:43`, `flatMap` without de-duplication); or a workspace type and a
  hub type of one name. Which one the demo met is unknown.

**#1999 A customer journey's rows are as tall as their words — BY DESIGN of the specification, owner's (O-2).**
- The template gives 80 units a row (`packages/whiteboard/src/templates.ts:259-269`); the layout makes a
  row as tall as its tallest cell (`packages/whiteboard/src/table.ts:105-125`). The released specification
  says "A table's row heights are not stored: rows grow with their words"
  (`docs/backlog/whiteboard/specification.md:160-161`) and `specification-client.md:1386-1388` (§7.1).
  The template contradicts the specification, not the other way round.

**Decision #1948 UC-CNV-04 check 6 names one fixed order — VALID, owner's (O-5).**
`docs/usecases/whiteboard/UC-CNV-04-arrange-a-whiteboard-quickly.md:30` against the bar per kind (`WB/bars.ts:20-29`).

**Decision #1960 *New whiteboard* makes the board before its sheet — VALID, nothing to build if kept (O-8).**

### Older ones

**#1811 View-bar tabs cannot be dragged into order — PARTLY (the drag is drawn), M, structural.**
- `ViewBar` draws the pointer drag and calls `onreorder(id, to)`, the first tab fixed
  (`DS/ViewBar.svelte:27, 54, 208-241`); no keyboard reorder (the arrow walk `:173-188` only moves focus).
  No caller passes `onreorder` (`git grep onreorder apps/webapp/src`: none). Views are ordered
  `ORDER BY created_at, id` (`db/queries/View.sql:44, 60`); `saved_view` has `queue_position` only
  (`db/migrations/0391_saved_view_queue.sql:9`). The last migration is `0475_whiteboard_background_color.sql`.

**#1898 The rail's peek opens under the pointer — PARTLY, S after the design choice below, shared (DS).**
- The 300 ms delay and the press that cancels it are fixed (`DS/navtree.ts:333-373`, #1895). Once the peek
  is open its rows stand lower than the rail's marks (128 → 164 px at 905, issue body; not re-measured).

**#1861 The entry view crashes after Enter + a switch — UNREPRODUCED, not built.**
- The failure page now logs its reference and content-free details (`apps/webapp/src/lib/frame/crash.ts:84`,
  `ViewFailed.svelte:12`). The owner's comment (2026-11-21) says the named cause does not hold and a
  stubbed walk passed in every variant. The suspected block has moved and changed
  (`apps/webapp/src/views/ItemView.svelte:1921`, conflict path `:1401, 1525-1540, 1754`).

---

## 2. The design

### D1 The frame's messages: one stack rule (#1985, #1988, #2007, and the announcer #1992)

One cause: the stack has no rule for how many, where beside a pane, and how a message's act sits on a
narrow screen; and the announcer drops sentences, so screens avoid saying two things.

**Stack (frame, `toasts.ts` and `ToastStack.svelte`):**
1. **At most three shown at `medium` and up, one below `medium`.** Older messages fold into a last row
   "{count} more" (`app.toast.more`, en "{count} more", de "{count} weitere") that opens the stack on press
   or focus; folded ones keep their timers and their *Undo* (toasts.ts' rule "never pushed out" holds:
   folded is not pushed out). `Cmd/Ctrl+Z` still takes the newest (`latestUndo`, `toasts.ts:89-90`).
   The model gains `shown(limit)` and `folded(limit)` (pure, `node --test`).
2. **Beside a pane, never across it.** On a board with a side pane open (`[data-board-side]`, width ≥ 600)
   the stack is centred in the room between the stage's start and the pane's start: `inset-inline-end`
   becomes `calc(var(--layout-pane-width) + 2 * var(--sp-200))`. Below 600 with a sheet open it keeps
   today's place under the top islands, now one message tall.
3. **A message names its object** where several of one kind can stand: the board's removal, *Put back*
   and restore messages take the object's first words (`text` resolved by the caller; a covered note is
   named by its kind only, never its words). New codes: `app.whiteboards.removed_named`
   (en "“{words}” taken off the whiteboard.", de "„{words}“ vom Whiteboard genommen."); the builder
   lists every board message that can repeat by grep of `toast.show(` under `WB/` and names each.

**Toast (DS, `Toast.svelte`):** below `medium` the act stands under the sentence, at its end:
`.toast { flex-wrap: wrap }`, `.action { flex-basis: 100%; justify-content: flex-end }` under
`@media (width < 600px)` with the lint-ignore comment the file family uses. A story at 390 in German.

**Undo's sentence (#2007):** Ctrl/⌘ Z says `app.undo.done`; `app.whiteboards.undone` removed.

**Announcer (#1992, frame):** `say` collects the sentences of one tick: the first call of a tick clears
the region and queues one microtask; every call pushes its sentence unless the same sentence is already
pending; the microtask sets the region to the pending sentences joined by a space, then empties the list.
Split as `toasts.ts` is: a pure `Utterances` class in `apps/webapp/src/lib/announce.ts` (tested with
`node --test`), the reactive half stays `announce.svelte.ts`. The three comments that state the limit
(`toasts.ts:58-62`, `BoardStore.svelte.ts:1444-1447`, and `isUnsaid`'s doc) are rewritten.

Contract, migration, sync, audit, privacy: none. Budget: one microtask a tick; no effect on the board's
500 ms opening.

### D2 The board's room: what a fit counts (#1986, #2002, #2022)

One cause: the fits take the objects' boxes in the whole stage, while what is drawn reaches further
(a chosen table's "+", comment pins) and the stage is partly covered (islands, pane, dock).
- `BoardStore` gains `#reach(elements)`: `bounds(elements)` grown by the chosen table's ends
  (`#tableEndsReach`, already `:1609`) and by every drawn pin's box (pins are known to the store through
  the comments read; the pin's size is the 44 px hit, `specification-client.md` §13).
- `fitAll` becomes `fitShown(this.view, reach, this.room())` (as `fitOpening` already does, `:1752`);
  `fitOpening`, the put's `viewAfterPut` and `revealed` take `#reach`.
- No contract, no store format. Budget: one pass over the pins at a fit.

### D3 One height bound, `low` (#1969 D-33, #2001)

`primitive.breakpoint` gains `low` 500px (D-33 plan 1). Two users:
- `CanvasPane` (D-33 plan 2-5) and `BoardDock` (plan 3), `viewport.isLow` (plan 4). `isShort` (height <
  600, `viewport.svelte.ts:89`) stays for the kanban (`ContainerView.svelte:1292`): it answers a
  different question (a page's head cut off), named in the token's description.
- `Dialog`: an M or L in a window lower than `low` takes the whole height and width as it does below
  `medium`, its primary in the bar, its foot gone (`Dialog.svelte:447-470` extended with
  `, (height < 500px)` and the lint-ignore comment naming `low`). An S stays a card with margins of
  `sp.200`. The new board's sheet at 720 × 450 then has about 394 px of body (450 less a bar of about
  56; computed from the tokens, not measured).
- `design-system.md` §6 "The five widths" gains the height bound (D-33 "Rules that change").

### D4 Dialog focus, Tab and late fields (#1966 D-12, #2003)

In `Dialog`, `Sheet`, `Drawer`: D-12's plan (`wrapTarget`, `tabbables`, keydown on the `<dialog>`).
In `Dialog` also: the MutationObserver already running (`Dialog.svelte:243-245`) calls `keep()`; it gains
one case — while the focus is on the heading or on the dialog itself because no field was there at
opening (`isOnFallback` or the opening's own fallback), the first field that appears is focused, once.
A field arriving after the person moved the focus is left alone. `BoardEmbedDialog`'s two live
paragraphs become one `announcer.say` when the list arrives.

### D5 Menus: where a choice's mark stands, and how a row was chosen (#1977, #1978)

- If the owner says yes (O-1): `Menu`, `ContextMenu` and `Sheet` draw a choice's mark in a column at the
  item's start (before the icon), the checked row tinted `accent.primary-subtle` (the pressed look's
  tint, `Button.svelte:222-229`), and a locked choice keeps its ⓘ at the end. `overlay.ts`' doc and
  `design-system.md:400-403` change with it. Stories: `Menu` "Choices, checked" in light, dark, RTL.
- `onselect(id: string, how: { isPressed: boolean })` in `Menu` (from the click's `event.detail > 0`, as
  `Popover.svelte:103` reads it), `ContextMenu` (`isByKeyboard` already known) and `Sheet`. Additive:
  existing callers ignore the second argument. `TitleIsland` stores it; `BackgroundOptions` passes
  `isOpenedByPress`.

### D6 The board's opening focus and the palette (#1996, #1997)

- `Stage.svelte:567`: `surface.focus({ preventScroll: true, focusVisible: openedByKey })`, where
  `openedByKey` is true only when the route change came from a key (the palette's Enter, a link's
  Enter). The frame records the last pointerdown or keydown before a navigation in one module
  (`apps/webapp/src/lib/frame/modality.ts`, new, one listener each in the capture phase on `window`);
  nothing of it is stored.
- `Palette.svelte`: no `onfocus`; `onclick`, `oninput` and ↓ / Alt+↓ open; rows `tabindex="-1"`.
  The rule of `design-system.md:1364` then holds for the palette.

### D7 Comments follow the hub's option (#1979)

`BoardCanvas.svelte`'s `modules.here` effect (from `7ba16d63f`) sets `store.hasComments` beside
`hasSessions`, from `options_on` including `whiteboard.comments`, false until read. Gated by it: the
comment button and pane (`PeopleIsland.svelte:98`), the dock's comment tool and its key `C`, the bar's
`comment` act (`bars.ts` filters it), the pins layer, the object menu's comment row, the palette's
comment command. A pane open when the option goes off closes. Kept comments stay on the server and
return with the option (check 7). No contract change (the server refuses already).

### D8 One comment field with person chips (#1970, D-34) — structural, needs its own design brief

Client part, D-34 plan 1-7 and 9 as decided (count old comments first; `markdown.ts` reads a labelled
person link; chip insert keeps the space and the undo history; `PersonPicker` tells two people of one
name apart; `Composer` with `RichText` for all three board fields and the read view in one step; the
compact composer on a phone; `mentionsBack` and `rewritable` removed in their own commit).

Entry part (D-34 plan 8), structural because it spans work and notification and asks authorisation:
- **Data:** none stored new. The body stays Markdown; a person is a Markdown link to `hubtask:person/<id>`.
- **Domain:** the person-link parser moves from `whiteboard.Mentions` (`Comment.go:131-140`) to one place
  both contexts read (`core/domain/model/shared`, as a pure function; rule 1 holds).
- **Application (rule 2):** `AddComment` and `ChangeComment` (`core/application/service/work/`) put the
  mentioned account ids into the `CommentCreated` event's payload (ids only, rule 10), and for a rewrite
  only the newly named ones (as UC-CNV-09 check 2). `RecordNotifications.recipients` adds them to
  `everybodyOn`; because they are not members of the entry, each is checked by the work context's read
  authorisation for that entry before a record is written — not by `reachable` alone, whose place-level
  answer may admit someone a private entry refuses (not checked; the brief settles it).
- **Rolling update:** an older dispatcher ignores the extra payload field (JSON); mentioned people are
  not told while old pods dispatch. Older clients read the body as today (a link).
- **Contract:** none (body is a string; `COMMENT` exists). **Privacy:** the record names the entry and
  the writer, as today; `docs/privacy/data-catalog.md` is checked for the notification row's purpose
  wording ("people on the entry" becomes "people on the entry or named in it").
- **Client:** `MentionDialog.svelte` offers people beside entries and inventory objects.

### D9 Tours: seen when shown (#2004)

`producttour.svelte.ts`: `start()` writes the module into `products_seen` when the first step's element
arrives (not at `#end`); `#end` writes nothing more. A failed write keeps today's honest outcome (the
mark once more). `user-experience.md` §3.4's as-built paragraph and the module's head comment
(`producttour.svelte.ts:4-10`) change. *Help* and the first empty state still offer the tour.

### D10 View order (#1811) — structural

- **Data today:** `saved_view(... queue_position integer NULL, CHECK saved_view_queue_check)`; order by
  `created_at, id`.
- **Target, migration `0476_saved_view_position.sql`:**
  `ALTER TABLE saved_view ADD COLUMN IF NOT EXISTS position integer;`
  `ALTER TABLE saved_view ADD CONSTRAINT saved_view_position_check CHECK (position IS NULL OR position BETWEEN 1 AND 1000) NOT VALID;`
  then `0477_saved_view_position_validate.sql`: `VALIDATE CONSTRAINT`. Safe on a rolling update: a
  nullable column the previous release neither reads nor writes, the bound `NOT VALID` so no scan
  under the lock (the pattern of 0391/0392). Forward-only Down as 0391.
- **Queries (`db/queries/View.sql`, `BackupExport.sql`, `BackupImport.sql`):** `position` in every column
  list; the list order `ORDER BY position NULLS LAST, created_at, id`. A backup without the column
  imports as null.
- **Contract:** `SavedView.position` and `SavedViewPatch.position` (integer, 1-1000, optional), additive;
  nothing renamed or removed. A move of one view writes its new position; the server renumbers the
  place's shared views in the same transaction (as queue placement does, `ChangeSavedView.go:96-102, 493`).
- **Who:** a holder of `STRUCTURE` on the place, judged in `ChangeSavedView` (rule 2); a personal view is
  not in the bar's shared order (to confirm against §5.1 when building).
- **Client:** `PlaceViews.svelte:120-133` passes `onreorder`; `placeViews.ts` sorts by position;
  `ViewBar` gains Alt+←/→ (RTL-aware, first tab fixed) and announces the new place through the caller.
- **Sync:** whether `SavedView` changes go through the offline queue was not checked; if they do, a
  move offline is a patch like any other (no new mutation kind).

### D11 The rail's peek (#1898)

Choice (worker's, `validity-clients.md:269-273`): the peek keeps the hovered mark's row where the mark
stood — on opening, its list is scrolled so that row's top equals the mark's top; where the list cannot
scroll that far, a spacer at its end allows it. The *Hubs* fold button then never lands under the
pointer. In `DS/navtree.ts` (positions) and the frame's peek in `AppFrame.svelte`.

### P4 Presenting on a phone (#1989), only if the owner wants it (O-3)

*Present* in the board menu's ⋯ on a phone; presenting takes the whole screen in either orientation,
the counter bar at the foot with ‹ and › at `layout.target`, a swipe sideways steps, a tap shows and
hides the bar, *End* in the bar replaces Esc; the trail is drawn under the finger. A new scene
`present` at 390 portrait and 844 × 390 landscape is drawn first.

---

## 3. Use cases

| Item | Use case and check | Effect |
|---|---|---|
| #1979 | UC-CNV-09 check 7 | makes it true; `state: partial` → `built` (or `verified` with the walk), *Today* line `:42` removed |
| #1970 | UC-WRK-19 *Where it ends* "`@` for people" | makes it true; UC-WRK-19 *Today* names entry mentions of people; UC-CNV-09 check 2 unchanged |
| #1948 | UC-CNV-04 check 6 | **owner's decision**: from "A chosen object carries a bar above it in a fixed order: colour, size, arrow, comment, lock, task from it, more." to "A chosen object carries a bar above it with the acts its kind has, in the order `specification-client.md` §11.3 gives each kind." |
| #2007, #2014 | UC-CNV-11 check 3 | unchanged, stays true |
| #1990, #1993, #2018 | UC-CNV-05 check 7, UC-CNV-02 | touched, no wording change |
| #1989 | UC-CNV-05 check 8 | unchanged (names no width) |
| #1811 | none (the issue says no check names it); `UC-WRK-17` touched (saved views) | — |
| D-12, D-13, D-14, #1977, #1997 | `design-system.md` §4, §10 rows 2.4.3, 4.1.3, 3.2.1 | subject-document rules; D-12/13/14 decided; #1977 owner's |
| #2004 | `user-experience.md` §3.4 as built | rewritten (O-4) |

No other *Goal*, *How to check* or *Where it ends* changes.

---

## 4. Open points

Searched first: `docs/backlog/whiteboard/decisions.md`, `build-plan.md` §8, §10, §11, the scenes, the
use cases above, and the decision issues of this stage (#1948, #1951, #1952, #1960 are open, unanswered).

| # | Question | Whose | Options | Recommendation and reason | Urgency |
|---|---|---|---|---|---|
| O-1 | Does a menu's choice mark move to the item's start, its row tinted (#1977)? | Owner: a deviation from a rule in `design-system.md` §4 (`:400-403`), and a component change (`packages/design-system/AGENTS.md` [owner]) | a) start and tint in `Menu`, `ContextMenu`, `Sheet` (23 callers); b) keep the end, record the scene's difference as built | a) — one look with the scene the owner released and with the platforms' own menus, which put the tick before the label; cost: three components, one sentence of §4 | before the DS step |
| O-2 | Does a table store its row heights (#1999)? | Owner: deviation from `specification.md` §2.1 ("row heights are not stored") | a) keep the rule; the template's `height` follows its laid rows and #1999 closes; b) add `row_heights` (additive contract, domain check, live document, export, native file, scene version) | a) — the released rule stands, no contract change; b) is a format change for one template | low |
| O-3 | Does a phone present (#1989)? | Owner: changes the released scene `present` ("followed, not given") | a) keep, close by design; b) build P4 after a new scene | a) — the issue's premise is wrong; a new capability waits for a scene the owner releases | low |
| O-4 | Is a product's tour written seen when its first step shows (#2004)? | Orchestrator: it moves the as-built paragraph toward the rule above it ("once per person"); no listed item. Named to the owner as a UI change | a) seen on show; b) keep, close | a) — matches "once per person"; *Help* offers it again | normal |
| O-5 | UC-CNV-04 check 6 reworded (#1948)? | Owner: a *How to check* | a) reword as above; b) one fixed bar for every kind | a) — the check follows what was built and released | low, nothing waits |
| O-6 | The board's Tab stop before the islands (#1951)? | Owner (asked) | keep / islands first | keep — no rule changes; moving it reorders every island | none |
| O-7 | `NavLevel` moves the focus only from inside the navigation (#1952)? | Owner's word for a DS change | yes / keep | yes — the workaround in `WorkspaceNav` is removed and `AreaNav` is fixed with it | normal |
| O-8 | *Cancel* keeps the empty board (#1960)? | Owner (asked) | keep / trash an untouched one on *Cancel* / make on confirm | keep — no rule changes; the alternatives change §12.1 and a trashed board surprises | none |
| O-9 | The owner's word for the design-system changes of this stage | Owner (`packages/design-system/AGENTS.md` [owner]) | one list released with the concept | release: `Toast` act below 600, `Dialog` low window and late field, `Menu` `onselect` detail, `NavLevel`, `Avatar` unnamed, `ViewBar` Alt keys, peek alignment; D-12/13/14/17/33 already decided | before the DS step |
| O-10 | #2014 built? | Orchestrator | build / close with the limit named | close — Style: one press that changes nothing, met by no person | none |
| O-11 | #1861's crash endpoint | Orchestrator (a new door; not in this concept) | build / leave | leave until a crash's console output names the expression | none |
| O-12 | #2018 built? | Orchestrator | build / screen-reader run first | run first; build only for what the run shows | low |

---

## 5. The build

Inside out; each step names the test that is red first. DS steps first, because screens build on them.

**Stage 6a — design system (one DS step each; `pnpm --filter @hubtask/design-system test`, workbench story)**
1. Tokens: `text.disabled` (D-14), `primitive.breakpoint.low` (D-33), label `from` hues (D-17). Red:
   `contrast.test.js` role `inactive`; `formats.js` output test; `Colour_test.go` "every hue has exactly one label".
   `make tokens`; `LabelHues.gen.go` regenerated.
2. `Button`/`IconButton` subtle unavailable (D-14). Red: conventions source check.
3. `focus.ts` `wrapTarget`/`tabbables`; `Dialog`/`Sheet`/`Drawer` wrap Tab (D-12). Red: `focus.test.js`
   table; walk `apps/webapp/e2e/dialogtab.test.mjs` (new).
4. `Dialog` late field (#2003) and low window (#2001). Red: a story with a field drawn after 300 ms,
   asserted by a walk that the field holds the focus; a walk at 720 × 450 that the new board's sheet
   shows one whole row of cards.
5. `ProgressBar` silent words (D-13). Red: source check "no `aria-live`".
6. `Menu`/`ContextMenu`/`Sheet`: `onselect` detail (#1978); mark at the start if O-1 is yes (#1977).
   Red: a unit test of the pressed flag; story snapshot of a checked row.
7. `NavLevel` focus from inside only (#1952). Red: a story test that a `levelKey` change while the
   focus is outside leaves it there.
8. `Toast` act below the sentence under 600 (#1988). Red: workbench-layout walk at 390 that the act's
   top is below the text's bottom.
9. `Avatar` `isUnnamed` → the `user` glyph, the name still the accessible name (#2020). Red: story test.
10. `CanvasPane` low (D-33 plan 2). Red: story at 667 × 375.
11. `ViewBar` Alt+←/→ (#1811 client half). Red: unit test of the reorder key.
12. Peek alignment (#1898). Red: a walk at 905: rest on a hub's mark, press; the hub opens (fails today,
    `shell.test.mjs` hover case).

**Stage 6b — frame**
13. Announcer joins one tick (#1992). Red: `announce.test.ts`, two sentences in one tick both present.
    Rewrite the three comments.
14. Stack rule (#1985): `toasts.ts` `shown/folded`, `ToastStack` fold row and pane-aware place. Red:
    `toasts.test.ts` (four offering messages → three shown and one folded at width ≥ 600, one shown
    below); a walk at 390 and 1280 with the History pane open: no toast box meets the pane's or the
    sheet's heading box.
15. Palette (#1997). Red: a walk: Tab onto the bar's field leaves the palette closed; Tab again leaves
    the field.
16. Opening focus (#1996). Red: a walk: sign in with Enter, open a board by mouse; the surface is focused
    and not `:focus-visible`.

**Stage 6c — the board on small screens**
17. `#reach` and room-aware fits (#1986, #2002, #2022). Red: walks at 820 with the import pane open
    (*Show everything* keeps every object left of the pane), at 1280 after putting the customer journey
    (the "+" inside the window), and a pin at the top-left not under the title island.
18. Covered glyph at `bars` (#1990). Red: `whiteboardsession` at 390 fitted: own note holds
    `[data-board-covered="own"]`.
19. Entry key under a finger (#1993): the ten-tap walk of D-37 on an entry card first; the rule only if
    any tap opens the entry.
20. List view stacked below `medium` (#1995). Red: a walk at 390, a 60-character note's words are not
    cut before 40 characters and meta stands on its own line.
21. Low window: `viewport.isLow`, `BoardDock` cap (D-33 plan 3-4). Red: D-33's walk at 844 × 390 and
    667 × 375, seven panes.
22. Lozenge at the start where no box is drawn (#2019), on the screen and in `svg.ts`. Red: a
    `svg.test` case and a reader's walk.
23. Card dialog hint for boards (#1994). Red: a walk with two boards of one name under two pages.
24. Timer sound waiting state (#2005): `TimerSound.isRunning` read by `SessionStrip`; the bell shows
    `bell` with the reason `app.whiteboards.timer_sound_waits` (en "Sound plays after your first press on
    the board.", de "Der Ton spielt nach deinem ersten Tippen aufs Board."), and its own press primes it.
    Red: `sound.test.ts` (no context → not running); a walk that the bell carries the reason before a press.
25. Ctrl/⌘ Z says "Undone." (#2007). Red: `whiteboardsession.test.mjs:1634` changed first.

**Stage 6d — comments**
26. `hasComments` gate (#1979). Red: `whiteboardcards`, a hub without *Comments*: no pin, no comment
    button, no `C` tool, no bar act; with it, all there.
27. D-34 client (#1970 plan 1-7, 9). Red: `packages/editor/test/markdown.test.ts`; the five
    `whiteboardcards` walks rewritten first.
28. D-34 entry part, after its design brief: shared mention parser; `CommentCreated` payload;
    recipients with read authorisation. Red: `RecordNotifications_test.go` — a mentioned reader is told,
    a mentioned non-reader is not (cross-tenant negative included); `AddComment_test.go` payload.

**Stage 6e — tours and small items**
29. Seen on show (#2004). Red: `producttour.test.mjs`: open the mark, close the tab, a fresh context
    meets no mark.
30. Admin tour walk at 1280 (#1981); close if green.
31. Templates as their own section in the board settings (#2024). Red: a walk with 30 templates, the
    label within the first screen.
32. Placeholder in the emptied title (#2025), after locating the dialog.
33. #2027 and #2026 and #1908: reproduce first; a fix with its test only after.

**Stage 6f — older**
34. #1811 server half: contract → `make generate` → migrations 0476/0477 → sqlc → domain/application →
    wiring `onreorder`. Red: `test/integration` saved-view order test, a cross-tenant negative test for
    the new update path, a walk dragging a tab.

**Not built, because nothing shows the case (AGENTS.md "Style"):** #2014's gap; #2018 before a
screen-reader run; the entry key's rule if no tap of step 19 opens the entry; #1861 before a
reproduction; a crash endpoint; `row_heights` (O-2 a).

---

## 6. Screens — the inventory for the mockup scenes

Each screen with the states to draw. Widths: 1280 (desktop) and 390 × 844 (phone) always; extra sizes
named. "Offline" is drawn where the screen writes. Families are built and drawn together.

### Family 1 — Messages (frame) — scenes `toasts-*`
| Screen | Component today | States to draw | What changes |
|---|---|---|---|
| Toast stack, any page | `apps/webapp/src/lib/frame/ToastStack.svelte`, `toasts.ts` | one; three; five folded ("2 more") opened and closed; offline (*Undo* with reason); German | cap and fold; act under sentence at 390 |
| Toast stack on a board with a side pane | same, `WB/chrome/panes/HistoryPane.svelte` | 1280 History open + restore message; 820 import pane + import message | stands left of the pane |
| Toast stack over a phone sheet | same | 390 History sheet + "words offered back" (lasting) + private bar's *Reveal* | one message, under the islands, sheet heading and *Close* free |
| Single toast | `DS/Toast.svelte` | success, warning, danger; with *Undo*, with action, with link; 390 de | act below text under 600 |
| Removal message naming its object | `WB/store/BoardStore.svelte.ts` (`remove`) | two notes removed one after another; a covered note removed | names first words / kind |

### Family 2 — The board on a phone and in small windows — scenes `phone-board-*`
| Screen | Component today | States | What changes |
|---|---|---|---|
| Board fitted at 390 with covered notes | `WB/stage/render/Sticky.svelte`, `Shape.svelte`, `Text.svelte`, `CoverMark.svelte` | maker's view, other's view, after *Reveal*; light and dark | glyph at bars zoom |
| Entry card at fitted zoom | `WB/stage/render/Card.svelte` | writer, reader, picture export; ticked and not | key under a finger (if measured), lozenge position |
| List view | `WB/BoardList.svelte` | 390 with long words, votes, comments, a table row; empty board (`blank_read`); reader | stacked rows below 600 |
| Board in a low window | `DS/CanvasPane.svelte`, `WB/chrome/BoardDock.svelte`, `WB/chrome/panes/BoardPane.svelte` | 844 × 390 and 667 × 375, each of the seven panes; 390 × 380 sheet unchanged | pane to the foot, dock capped |
| *Show everything* with import pane | `WB/store/BoardStore.svelte.ts` (`fitAll`), `WB/chrome/panes/ImportPane.svelte` | 820 with the pane open, 1280 | fit in the room |
| Customer journey put, table chosen | `WB/stage/render/TableEdges.svelte` | 1280 after the put; 390 | "+" inside the window |
| Pins at the top-left | `WB/BoardComments.svelte`, `WB/chrome/TitleIsland.svelte` | after the opening fit; after *Show everything* | below the title island |
| Office file card | `WB/stage/render/File.svelte` | 390 fitted, chosen | after reproduction |
| Presenting on a phone (only if O-3 b) | `WB/chrome/PresentBar.svelte`, `WB/chrome/PeopleIsland.svelte:85` | portrait, landscape, bar hidden, last frame | new |

### Family 3 — Design-system overlays and controls — workbench stories + scenes `ds-*`
| Screen | Component today | States | What changes |
|---|---|---|---|
| Menu with choices | `DS/Menu.svelte`, `DS/ContextMenu.svelte`, `DS/Sheet.svelte` (phone) | radio checked, checkbox on/off, locked choice, RTL, dark; 390 sheet | mark at start + tint (O-1) |
| Board menu → *Background …* panel | `WB/chrome/TitleIsland.svelte:83-138`, `WB/chrome/BackgroundOptions.svelte` | opened by pointer (no ring), by key (ring); 390 sheet | ring by modality |
| New board sheet at 200 % | `WB/chrome/NewBoard.svelte:110`, `DS/Dialog.svelte` | 720 × 450, 1280 × 800, 390; with templates and none | low-window full height |
| Embed a board dialog | `apps/webapp/src/lib/pages/BoardEmbedDialog.svelte` | loading, list arrived (focus in the list), no boards, failed | focus to the first field on arrival |
| Any modal: Tab round | `DS/Dialog.svelte`, `DS/Sheet.svelte`, `DS/Drawer.svelte` | *Help and shortcuts*; import dialog failed; a `Sheet` at 390 | Tab wraps |
| Progress | `DS/ProgressBar.svelte`, callers (`WB/chrome/dialogs/ImportDialog.svelte`, `apps/webapp/src/lib/entries/ImportDialog.svelte`, `apps/webapp/src/lib/backup/JobProgress.svelte`, `apps/webapp/src/views/RestoreView.svelte`, `apps/webapp/src/lib/audit/ExportDialog.svelte`, `DS/UploadField.svelte`) | running, indeterminate, done, failed | nothing visible; silent words |
| Quiet unavailable buttons | `DS/Button.svelte`, `DS/IconButton.svelte`; *Present* in `PeopleIsland.svelte:86` | default, pressed, unavailable side by side; light, dark; on island | no box, `text.disabled` |
| Session pane *Anonymous* switch | `WB/chrome/panes/SessionPane.svelte`, `DS/Switch.svelte` | off/on in dark | look only (D-14 note) |
| Avatar of an unnamed person | `DS/Avatar.svelte`, `DS/AvatarGroup.svelte`; callers listed by `git grep "app.people.unnamed"` | named, unnamed, with picture; group of five | glyph, no initials |
| Section sidebar level change | `DS/NavLevel.svelte`, `apps/webapp/src/lib/frame/AreaNav.svelte`, `WorkspaceNav.svelte` | change from the sidebar (focus to back), from outside (focus stays) | focus rule |
| View bar reorder | `DS/ViewBar.svelte`, `apps/webapp/src/lib/workspace/PlaceViews.svelte` | mid-drag, first tab fixed, Alt+→ announced, a reader (no drag), offline | wired, keyboard |
| Rail peek | `DS/navtree.ts`, `apps/webapp/src/lib/frame/AppFrame.svelte` | 905: rail, peek open over a hub's mark | rows aligned to marks |

### Family 4 — Announcer and focus — sequence picture + scenes `focus-*`
| Screen | Component today | States | What changes |
|---|---|---|---|
| The live region | `apps/webapp/src/lib/announce.svelte.ts`, `AppFrame.svelte:1142` | two sentences in one tick (before: one; after: both) | picture, not a screen |
| Header search | `apps/webapp/src/lib/palette/Palette.svelte:745-764` | Tab onto it (closed), typing (open), ↓ (open), Tab out | no open on focus |
| Board opened after sign-in | `apps/webapp/src/views/SignInView.svelte`, `WB/stage/Stage.svelte:561-569` | by mouse (no ring), by palette Enter (ring) | modality |

### Family 5 — Comments — scenes `comments-*`
| Screen | Component today | States | What changes |
|---|---|---|---|
| Board in a hub without *Comments* | `WB/BoardCanvas.svelte`, `PeopleIsland.svelte:98`, `WB/bars.ts`, `WB/dock.ts`, `WB/BoardComments.svelte` | without and with the option; reader; 390 | nothing of comments offered |
| Comment field with person chips | `WB/CommentComposer.svelte`, `WB/BoardComments.svelte`, `DS/Composer.svelte`, `apps/webapp/src/lib/entries/RichText.svelte` | new comment, reply, rewrite; two people of one name; 1440 pane, 820, 390 compact; old comment with `_`/`*` | chips |
| Person picker | `apps/webapp/src/lib/people/PersonPicker.svelte` | two people of one name told apart; empty; unnamed person | second line |
| Entry comment mention | `apps/webapp/src/lib/people/CommentPanel.svelte`, `apps/webapp/src/lib/entries/MentionDialog.svelte` | people beside entries; a person who cannot read the entry (offered, not told — to decide in the brief) | people offered |

### Family 6 — Tours — scene sequence `tour-*`
| Screen | Component today | States | What changes |
|---|---|---|---|
| Product tour | `apps/webapp/src/lib/frame/ProductTourGuide.svelte`, `apps/webapp/src/lib/product/producttour*.ts`, `DS/CoachMark.svelte` | administrator steps 1-3 at 1280; reader steps 1-2; 820 (find step passed over); a fresh tab after the first mark | written seen on show |
| Base tour at 390 | `apps/webapp/src/lib/frame/TourGuide.svelte`, `apps/webapp/src/lib/tour.ts`, `tour.svelte.ts` | each step's count | after reproduction only |

### Family 7 — Small items of the board and the administration — scenes `small-*`
| Screen | Component today | States | What changes |
|---|---|---|---|
| Card dialog, boards | `WB/chrome/dialogs/CardDialog.svelte` | two boards of one name (under pages / not), loading, empty, more arrived | hint line |
| Timer bell | `WB/chrome/SessionStrip.svelte:66`, `WB/store/sound.ts` | on and allowed, on and waiting, off | waiting state |
| Entry card lozenge | `WB/stage/render/Card.svelte:97-115`, `packages/whiteboard/src/svg.ts:299-310` | writer, reader, picture ticked/unticked | lozenge at start without a box |
| Board settings *Templates* | `apps/webapp/src/views/WhiteboardSettingsView.svelte:92-96`, `WB/WorkspaceTemplates.svelte`, `DS/SettingRow.svelte` | none, three, thirty; locked by the instance | own section |
| Dialog of a board under a page | not located | emptied title | placeholder names the given name |
| *Make a task from it* | `WB/chrome/dialogs/TaskDialog.svelte` | one type, four (radios), many (select) | after reproduction |
| Customer journey (O-2 a) | `packages/whiteboard/src/templates.ts:259-269` | as put | the template's height honest |

---

## 7. Not checked

- No `make`, `pnpm`, `go` command, walk or test was run; nothing was measured on a running app. Sizes
  computed from tokens (the 394 px body at 720 × 450) are arithmetic, not measured.
- #2026, #2027, #1908, #1861, #1996 (the cause read, not run), #2025's dialog (not located).
- Whether `reachable` in `RecordNotifications` already refuses a reader a private entry denies (D8).
- Whether saved views go through the offline queue (D10), and §5.1's rule for personal views in the bar.
- `SignInView.svelte`'s and `QueryLine.svelte`'s `onfocus` handlers (named, not read).
- Which avatar J4 saw with placeholder initials (#2020); the *Anonymous* switch in dark.
- The full list of board messages that can repeat (D1 item 3); the builder greps them.
- `MentionDialog.svelte` was not re-read line by line; D-34's statement about it is taken as written.
- No screen reader, no real phone, no Firefox or WebKit.
