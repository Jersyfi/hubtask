# Build plan — the whiteboard, grown up

How the concept ([`README.md`](./README.md)) is built: what is checked before the build, the
inventory, the stages in order, what closes a stage, and where each part of the concept lands.
The rules are `docs/backlog/README.md`, "A concept built whole", and
`.agents/skills/build-concept/SKILL.md`. This file holds what is particular to this concept.

**State:** released by the owner on 2026-11-29 with D-1 to D-11 as proposed. F1, F2, F3 and F4
are closed; the foundation stands. A.1 is closed. A.2 is closed. B is closed. C is closed. **D is built; its two reviews are answered in part (2026-12-01).** Fixed: the field, a range's corners, a row's menu and a dragged column held by row and column ids (two-page walks of each case and of two rows added at 99); pastes read to 5,000 rows and 1,000 columns, spans cut there; the space bar on a chosen cell the hand; on a phone the grips' menus open at a tap and the ends draw no "+"; Shift+2 leaves a table's ends room; a table larger than a seed's part seeded in parts (the live socket had closed with `realtime.update_too_large`); HTML cells keep their lines; TSV's byte order mark; Yjs's warnings on a table put; a pasted table's long cell counted; a chosen cell said by its start; `table_put`'s plural; the list view's table names; the export's rounded corners; the paste menu's reason once and its counts grouped. **D is closed (2026-12-02): three fix rounds, rechecked by the steering session (`make check` green; the full walk run with only the thirteen overlay-scrollbar failures of this machine; opening 482–548 ms). Open for Z1: the walk of keys typed at once into a field just opened fails now and then under load, one Shift+← lost inside the focused field. Next: E.1.** The third round answered the review of the first two: a seed in parts marks the live document with its seeder's client id from its first part to its last, so no writer saves a half-seeded board over the saved scene, and the saver seeds the saved scene again once the seeder is known gone (`specification-client.md` §3.5, As D built it; shown failing first in `table.test.ts` and a walk of `whiteboardwork`); a blank line where a paste's read stops at its bound no longer hides that it was cut; a row or column added at the limit is forgotten at the first settle, so a later removal is not said lost; a field closed over a row past the limit says the limit only for words, once; a cell chosen or opened before the live document arrives keeps its field; the paste menu's heading says "more than" past the bound, its counts grouped; a paste past the bound reads no cell's length and counts no notes; a pasted HTML table is taken only to the bound; a nested table's cells keep a space between them; `formatCount`'s comment. On its last commit: `make check` green; the full walk run 1,705 of 1,719 passed, the 13 failing those of `scrollbar`, `bubbleplace` and `kompassfit` where the system draws overlay scrollbars (one skipped); `whiteboardtable` passed three times (26 of 26); `whiteboardframes` opened in 489 ms as a reader and 486 ms as a writer, every step at median 16.7 ms and 95th percentile 16.7-16.8 ms but for the zoomed-out pan at 33.3 ms. Left open, as before: a seeder that reconnects mid-seed sends what was unsent as one update, which can pass 1 MiB (reported, not built against). The second round fixed: far out a press chooses the cell drawn there (the grid and the hit from one layout, `drawnTable`; a walk failing before); the ends' "+" a space step clear of the edge; the grips as scene table's pad in the hovered tone, the bar clear of the column grip; at the limit the "+" and the bar's *Row* and *Column* disabled with their reason as their bubble (§7.4, walked); a corner grip scaling the table (the last column's line had covered the corners) and no chosen cell drawn meanwhile, the rows still following their words (§7.1, walked); the paste menu opening with *Als Tabelle* ringed. Answered in §8: the cell words' 14 px (`specification.md` §2.1's M), the row menu's width and *Kopfzeile*'s tick, the paste menu's rows, the bar's one seam (§11.3), the object menu's *Text bearbeiten* on a table. Not reproduced: the `state_proxy_equality_mismatch` warning (two scripted sessions with the console collected: a table put, cells, range, copy, field and Tab, row and column menus, head row, object menu, pastes into a cell and on the board, undo and redo, a width drag, the list view; and two writers at once). Open, named plainly: at 390 a chosen table's corner grips stand about 20 px outside it; the board's words are drawn at `fw-text` (450), the scene's cells at 400. a plain-text paste is §8.2's one note per line, E.1's. The fast-typing walk of `whiteboardtext` fails about 1 in 10 under load: a Shift+← inside the focused field is lost (an event log shows every key in the field), not a key before the focus. A table's cells are kept in the live document by stable row and column ids, not by their places, so two people changing one table's shape and words at once lose nothing (`specification-client.md` §3.2). D's second worker: a table drawn by dragging a rectangle (rows and columns as it holds, `tableInBox`), *Insert* → *Table* waiting for a press, the palette putting it at once; Alt+Shift+←/→ on a cell by 40, Alt+↑/↓ doing nothing on a cell; *Help* lists the cell's keys; the held space bar's drag over a chosen table moves the board (it dragged a column); a chosen table's edges as scene table draws them (corners only, grips at the hovered and the chosen row and column, the ends' "+" in the middle with their word, the row of an open menu chosen whole); each cell's layout kept and only the cells in view drawn (a pan across 20 × 100 cells had its 95th percentile at 83-100 ms, now 16.7 ms); walks: the cell keys (`whiteboardkeys`), a table's bar, a cell's, ⋯ as the right click's menu, a locked table, a reader (`whiteboardchoose`), a drag-drawn table, the text size and a bold cell, the limits said before a write, 15 s of a reload writing nothing, the hand over a column line (`whiteboardtable`); two people changing shape and words at once (`table.test.ts`, run with two and three devices in both orders: words typed below a row put in stay with their row, two rows put in at one place both stand, a width stays with its column, two rows added at 99 leave a saved table of 100, §3.2); the version-2 refusal over a board holding only a table (`SceneVersion_test.go`); UC-CNV-01 checks 18, 19 and UC-CNV-04 check 9 met; the stage's main assertions shown failing against broken builds. `whiteboardframes` with 50 tables of 5 × 8 and three of 20 × 100 (words in every cell), a pan across one and typing in a cell, three runs on the final commit: opened 489-495 ms as a reader and 484-520 ms as a writer (459-481 and 456-474 before the tables), every step at median 16.7 ms and 95th percentile 16.7-16.8 ms but for the zoomed-out pan of 2,710 groups at 33.3-33.4 ms in two runs of three (16.8 in the third; 16.7-16.8 before the tables) - not profiled further. **Open, named plainly:** the comparison was made with scene `table` at 1440 only, light and dark; 820 and 390 were rendered from the scene but not captured from the app; the overlay of a cell's field against the drawn cell and the ten minutes of free use (two writers in two browsers, spreadsheet clipboards from a real spreadsheet, export, thumbnail, live region, the viewer) were not done - the worker stopped there for its context; the reader's embed of a table is not walked. C closed last (2026-11-30): L2's room (`ContextMenu` takes a `room` and stays inside it, `pointWithin`; the board passes the room between its islands, ending at the dock's top, to the object's menu and the small menu), L4 (the line waiting for the small menu solid, with its arrow and its ends), L5 (no rule above *Swap ends*; §8 names the connector's and the frame's one seam), L7 (quick handles on a phone too, §5.8; the scenes' disagreement in §8), L8 (a quick handle's centre `layout.quick` beyond its side, clear of an arrowhead ending there; its plus upright on a turned box; the turn over a connector leaving the top kept, §8), L10 (one line default per kind, `lineLook`; the export, the embed and the thumbnail draw a frame's and a stroke's width and style, a shape without fill unfilled), L11 (the overlays' sizes, `HEAD_VIEW` and the export's widths from the tokens), and P1: the drag at 48 % dropped a frame in twenty because fitting the shown objects' words looked each up in the 5,000 saved ones by a linear search through the reactive proxy, about 30 ms in one pointer move (now a map: 95th percentile 16.7–16.8 ms); a reader no longer takes the saved scene's key and size sum at opening; `normal.ts` costs nothing measurable at opening and every connector is in view there, so routing all 900 is no waste. `whiteboardframes` on the closing commit: opened 459–481 ms as a reader and 456–474 ms as a writer (503–568 and 504–569 before these fixes, the same day), every step at median 16.7 ms and 95th percentile 16.7–16.8 ms. The full walk run passed but for the 13 tests of `scrollbar`, `bubbleplace` and `kompassfit` that fail where the system draws overlay scrollbars. Not looked at by hand: the thumbnail of a shape without fill and the export (unit tests hold both); a small shape's centre drag (its walk holds it). C's review fixed (2026-11-30): every object written in the server's stored form (`normal.ts`, a property test against Scene.go's rules), a connector's place within 100,000 (S1, S2); a connector's box as its drawn route (S3); angled and curved routes kept out of their end objects (R1, R2); a curve hit where drawn, the reach in screen pixels (R4); curved outlines' ends on the line drawn (R5); a tree's connectors facing along it (R3); every outline's inner box (O1); a locked node in *Tidy as tree* (U2); a connector to a locked object drawn everywhere, as §5.4 says (U3); a locked line's freed end said (U4); a shape announced by its outline (U5); the embed's marker ids (L9); leftovers (L12). Answered: O2 (a word wider than an outline's inner box breaks, §4; growth adds height, never width). C's second fix round (2026-11-30), checked in the running app: the twenty outlines at 160 × 100 and 100 × 64 with a short and a long sentence keep every glyph inside, drawn, in the field and in the SVG export (a pill grown taller lays its words out again; a cross keeps them off its arms' ends; a shape whose field is open far out is drawn as tall as its words); facing sides closer than two stubs meet with one bend half way, as scene connect's elbow; *Tidy as tree* lays no sibling on top of a locked one; a reload writes nothing; *Swap ends* far apart saves; Shift+2 frames a connector's route; a press at 97 % of a long curve chooses it. Fixed: U1 (a box too small for its grips keeps its corners outside it, `handles.ts`), U6 and U7 (§6.4, As C built it), U8 (a field just opened takes every key typed at once: it opens with the object in the model and takes the focus in the same flush, not a frame later; walk *before the next frame*), L1 but the double ring (scene dock's second ring is the focus ring, `.fr`), L2 but its room, L3. Answered: L6 (§6.5 gives a chosen connector a handle at its label's place; scene connect's free line draws none - §6.5 kept). C built: `sides.ts`, `route.ts` (the three routes, §6.2's table, a free end, the label half way, the six heads, a route kept until an end object changes), `shapes.ts`, `tree.ts`; a chosen connector's handles at each end and at its label's place, an end re-attached (ringed within 24 screen px, its side within 12, the side's name in a chip, Ctrl/⌘ free, a lock refuses) and a free line dragged by its middle (`tools/ends.ts`); the line tool from an object or the empty board, a quick handle's drag to the empty board opening the small menu (*Note*, *Shape*, *Text*, *Copy of this*, *Just the line*, `DropMenu`, `ContextMenu`'s head and descriptions); the quick handles' bubble; a turned object's copy on the board's side its handle faces; the bar's heads as pictures with *Swap ends*, the line popover's segments, `pen-line`, `spline` and `captions`; a label edited on its pill; the embed drawing connectors and shapes by the board's renderers (the rest of the embed is E.1's); the export's widths, styles and label pills; `SwatchGroup`'s ink; the object's menu with one *Outline …* row; UC-CNV-01 checks 16, 17 and UC-CNV-04 check 10 met. `whiteboardframes` holds 900 routed, labelled connectors and a writer's drag of an object carrying nine: opened 493–538 ms (432 ms on the board before), every step at median 16.7 ms, the 95th percentile 16.7–16.8 ms but for the drag at 48 % at 33.3–33.4 ms, as before. **Open, named plainly:** the comparison's free use was cut short - connecting by handle, tool and *Connect to…*, re-attaching to a side, the empty board and with Ctrl/⌘, a turned end object and the three tidies were used; label formats at the limit, delete of an end object, copy and paste of a connected group, locks, undo and redo of each act, the viewer, a reload and the export were not walked by hand (the walks cover re-attach, free ends, the line tool, the small menu, locks, a reader, undo of a tidy and of a re-attach); the 820 px outline fan's left edge looked clipped in one capture and was not looked at again; scene `dock` at 820 did not render in the capture tool. B's review fixed: a board's words keep every character written (`_` no mark, a backslash escapes only §2.4's characters, numbers and a link's parentheses kept, an unchanged line stored as written), words past 2,000 characters refused before writing and said, an object stored smaller than its words drawn, hit and chosen at their height, the field's lines, markers and colour as the board's, the field never scrolling the page and writing its words when taken away, a text's bar above it, the size popover's rows, links followed by a reader's click and a writer's Ctrl/⌘ and click, the export's link colour and weights, the read-only view's layout and chip names, a layout cache that forgets what left. B closed last: a held note tool opens a field on every note it places (the field's teardown wrote and closed the next note's field under `{#key}`); a live document that leaves sends the removal of its awareness before its socket closes, so the others see it leave and the next writer saves at once (on main too it was never sent); leaving a board inside the app saves within the pause, as the saver and as a writer that is not, and closes the socket (a walk holds it); a closed tab and the tab's one full page load for a newer release (`frame/release.ts`, also in `make dev`, where the server's build differs from Vite's) run no teardown, as on main; the too-large save walk on the page's clock (M8); the format bar's pitch, chevron and keyed tooltips as scene `text` draws them (L2; every tooltip with keys gains the least width `layout.tooltip.keyed`); a popover opened by a press focuses its first row without the keyboard's ring (design system); a floating toolbar stands on its asked-for side again wherever its box moves, where the browser had kept the fallback it last took (L1: a text's or a shape's bar stayed below after one near the top). M9: `whiteboardframes` on the closing commit opened in 445, 451 and 471 ms (428–434 earlier the same day; 428 and 483 on the build before these fixes), every step at median 16.7 ms, the 95th percentile 16.7–16.8 ms but for the drag at 48 % at 33.3–33.4 ms, which the build before these fixes shows too; the opening's profile gives B's layout about 10 ms (`text.ts`, bars by estimate), and `sceneKey` and the size sum about 25 ms for a reader that never saves (F's store, not B); `document.fonts.ready` resolves before any face is asked for, so waiting for it removes no layout and is not built (`C` §4, As B built it). Left to its stage: M7 (an emoji alone from *Insert* at size 48, E.1). Found for the steering session (M10): a scene saved through the API on a board with a live document is overwritten by the live document's saver at the next opening; `specification.md` promises nothing either way, and 4ef5b1b9a did the same. B's second pass fixed: editing a note's words keeps what they held (a mention's label, a code span, a date, a picture, a link to another scheme, as one piece in the field); bold and italic closing at one place read back as both (`parseInline`, a page's too); far-out bars laid out by an estimate, so the opening measures nothing for them and lays nothing out again when the fonts arrive; the format bar anchored above the field (it stood below the board), with keys in its tooltips and ⋯ on a phone; the size popover as scene select draws it; a side drag stops at a kind's least box (§4.4). Compared with scenes `text` and `select` at 1440, 820 and 390, light and dark, and used (`b-compare` in the worker's notes; the differences kept are §8's). Open, named plainly: the exported picture is drawn in a fallback face until E.2 embeds the fonts, so a bold run can touch the next word in a PNG although its place is the screen's; scene `text` has no phone drawing, so the 390 format bar was judged against §4.5 alone; the board's words on a dark note are drawn in the primary text colour, as before B. B built: a text's size as a whole number and its alignment, the formats of `S` §2.4 read, drawn, edited and stored, one measurer for the screen, the read-only view and the export, nothing cut (a note, a shape and a text grow), editing in place on TipTap (`createTextEditor`), turned and scaled with the object, far-out bars, the size popover, bold, italic, list and alignment on the bar, a corner scaling the words (`C` §4, As B built it). The performance walk's opening, three runs each on one machine: before B 395–408 ms, after B's first pass 456–471 ms (the canvas measuring every far-out object and laying them all out again when the fonts arrived mid-opening), after the second 414–440 ms; `whiteboardframes` after it opened in 430–436 ms in three runs, every step at median 16.7 ms and 95th percentile 16.7–16.8 ms. `whiteboardwork` failed once in four runs: its saver walk spoke on the live socket before it had connected; the walk now waits for it. A.2 built (D1–D14, O1–O4, W1–W9): turn, order
and group keys, the lock's rules, frames that carry and are drawn by dragging, the frames pane's
order by a row's grip (mouse and finger), *Move up*, *Move down* and Alt+↑/↓, align, distribute,
equal gaps, tidy in a grid; each pane's head carries its scene's glyph (`CanvasPane`'s `icon`).
The performance walk's 300 turned objects cost nothing measurable: three runs each opened in
394–418 ms without them and 400–417 ms with them (budget 3 s), every gesture at median 16.7 ms. Compared in the running app at 1440 light and dark, 820 and 390 after the review's fixes; fixed then: a frame renamed in the pane takes the focus into its field, and what a drag carries lifts higher than a resting note (`shadow.lift.carried`). Closed last: the lock mark's bubble as the design system's `Tooltip` (L1); the unknown kind's place as scene select draws it, on the board, in the embed and in the export (L2); `DrawnIcon` for the glyphs inside the board's SVG, `HandleSet`'s turn and plus and a frame's glyph before its name (T4, L4); the phone's foot bar as wide as its targets and an open menu's control pressed (L8); the view's corner on a tablet and a phone as scene board draws it (L9); a refused save names the excess (D8); a frame's colour in the export, the thumbnail and the embed (L10). Built: the selection box on the empty board and a
frame's body, a frame taken by its name or edge band, the middle button's pan, the touch rules of
`C` §5.3 with Alt and a drag putting a copy and a double click on the empty board a note; the zoom,
fit and view keys, Alt+arrows resizing and Shift+F10 of `C` §11.4; Tab keeping the chosen object
out from under an island (2.4.11, `store/reveal.ts`); the scene's size as a sum, `pauseFor` and the
longest wait; the fullness message (W-14), on a phone in the bar's line, and a save refused as too
large said on the screen; `ContextMenu` and the object's menu (`objectacts.ts`); §8.1's placement
(`store/placing.ts`); `SwatchGroup`, `HandleSet` (its outline a space step outside the box) and
`FloatingToolbar`'s `room` and overflow; `bars.ts` and the bar on `FloatingToolbar`, clear of the
quick handles, which stand on a note and a shape only; on a phone the bar at the foot after
*Properties*, glyphs on thumb targets folding under ⋯, and the dock by `phoneDock(writable)`; the
touch hint as a `CanvasIsland`; *Task from it* as a `Dialog` S, also in the object's menu. Closed after
the first comparison with the scenes: the lock mark and the bar's *Unlock*; a stroke's grips; a chosen
connector's head in the accent (its end handles are C's); a text's colour; the title island's unsent
count, its failed save with *Try again* and a reader's *Read only*; the fullness note on one line;
the menu's keys drawn once and Ctrl/⌘ Shift+L; the ticked size, outline and route; the colour
popover's heading and order; the carets; the count of several; the palette's board rows (`C` §11.4,
chrome left by F4). F4 built `Dock`, `CanvasIsland`, `CanvasPane`,
`BarSeam`, `Tooltip`'s keys, `MenuItem`'s shortcut, `IconButton`'s count, `ChoiceCards`' picture
(#1910) and the lift shadow in the design system; the board's frame on them, the phone's top in the
frame's bar; `whiteboards/commands.ts`; the board's keys of today in `shortcuts.ts`, *Help and
shortcuts* and the walk `whiteboardkeys`; and its review's findings fixed. Left to their stages:
`SessionBar` (G). What the board
draws apart from a scene on purpose is §8. The screen's state, the panes' reads, the bar's acts and
the gesture under way live in `store/BoardStore.svelte.ts`; `stage/Stage.svelte` holds the SVG and
routes the pointer, wheel, keys and clipboard; `chrome/` holds every island, the dock, the selection
bar, the editing field, the frame pager, the follow note, the file and touch hints, `panes/*` and
`dialogs/*`. A `$bindable` with a default, such as `FloatingBar`'s `element`, refuses a binding that
starts `undefined`: start it `null`. A large saved scene seeds its live document in parts under the
update bound (`specification.md` §2.6). Open from F1, for the owner: a sync step 2 or a 1008 close
past that bound (`specification.md` §12.3).

## 1. The cut checklist

Items 1–7, 9 and 10 of `docs/backlog/README.md`, "Cutting a milestone".

| # | Item | State |
|---|---|---|
| 1 | What it delivers | The new checks of UC-CNV-01…09 and the new UC-CNV-11 and UC-CNV-12 are written out in `specification.md` §9, walked through D1–D7. They enter `docs/usecases/` in the first commit of the build |
| 2 | Principles | Checked against each "Broken when" line in `specification.md` §9. P-03 and P-11: W-8, W-13, W-14. P-05: *Save as template* absent for whoever may not shape the workspace. P-08 and P-18: the conversion is one use case behind every door. P-09: the native file carries its pictures; no importer calls out. P-14: no AI. P-17: L-9 and S-17 are repaired. P-19: page and board cards |
| 3 | The matrix | Door × capability is `specification.md` §5. No new kind of account and no new state of a board. A reader, a writer and whoever shapes the workspace are the three roles a check names |
| 4 | The premise | Every statement about today's system is checked in `specification.md` §1 and `specification-client.md` §1. The false ones are corrected in the concept |
| 5 | Decisions | D-1 to D-11 of the concept are the owner's. Everything else is decided in the two specifications, each with its reason |
| 6 | The rules | The sections of `domain-model.md` §3.9, `offline-sync.md` §13, `design-system.md`, `user-experience.md` §7.2, `security.md` §9 and `work-surface/README.md` §6.7 that change are named per stage below and change in the stage's commits. An ADR records A-2, A-4, A-8 and A-10 and is named to the owner |
| 7 | Findings | #1919, #1920, #1921, #1922 and #1910 are taken in. #1905 by D-6. #1897 and #1810 stay out by D-7, each with its reason on the issue |
| 9 | The standing rules | Rule 11: the contract first in every stage that touches it. Rule 12: the scene's new members are accepted by the server one step before a client writes them (`specification.md` §2, the order of shipping). Rule 15: every new colour, width and tone is a token. Rule 8 and 10: the import report is codes and counts; the audit entry of a conversion holds no word of the file. `known-traps.md`: a write outside the unit of work (#1920) is the first repair |
| 10 | A look before the build | [`mockups/index.html`](./mockups/index.html), 26 scenes, shown to the owner with the concept. Where a scene and the specifications differ, the specifications hold until the scene is redrawn |

## 2. How this build runs

The owner's word for this concept, 2026-11-28, changes four things of the usual order:

* **One branch, no pull request until the owner has seen the result.** Workers commit one after
  another to `claude/whiteboard-product-improvement-32a0c3`. The design brief is the two
  specifications; it enters the pull request's description when the pull request is opened.
* **No run on GitHub during the build.** The checkpoint's fourth check, the CI run started by
  hand, is left out. Its place is taken by `make verify` at the end of the foundation and before
  the presentation.
* **Local checks only where they prove something.** A stage runs `make check` and its own walks.
  Never more than one full local run at a time.
* **The presentation comes before the pull request.** The app runs locally with the demo content;
  the owner receives the address and the credentials in the conversation and gives feedback.
  Feedback is part of the build. The one pull request and its CI run follow the owner's release.

One session steers. It builds nothing. Each stage goes to one fresh worker; the session runs the
stage's checks itself; a reviewer that is not the builder reads the stage's diff and compares each
screen with its rendered scene at the same width, region by region. A difference from a scene
stays only with a reason the owner accepts. Nothing is reported that was not run or read.

## 3. The inventory

Every view, menu, dialog and deeper page in scope, each mapped to a scene or a rule. The captures
of today are taken from `main` in stage F0 at 1440, 820 and 390 px, light and dark, and are kept
outside the repository (`docs/evidence/README.md`). *Where* names where each part lives since F3
cut the editor apart; the paths under `chrome/`, `stage/` and `store/` are relative to
`apps/webapp/src/lib/whiteboards/`.

| # | Today | Where | Becomes | Scene or rule |
|---|---|---|---|---|
| I-1 | The board: four islands, dock | `BoardCanvas.svelte` (the shell), `chrome/*Island.svelte`, `stage/` | The same frame from design-system components | `board`, `dark` |
| I-2 | Dock, shape fan, *Insert* menu | `chrome/BoardDock.svelte`, `dock.ts` | Dock, outline popover, *Insert* with import | `dock` |
| I-3 | Selection bar, size menu, ⋯ menu | `chrome/SelectionBar.svelte` | The bar per kind, its popovers | `select` |
| I-4 | *Task from it* pop-out | `chrome/SelectionBar.svelte` | A `Dialog` of size S (G6: a dialog creates), one select of the entry types, fits every width | `select`, `cards` |
| I-5 | Words edited in a field | `chrome/TextEditor.svelte` | Editing in place with formats | `text` |
| I-6 | Edge dots, connector tool, *Connect to…* | `stage/render/Handles.svelte`, `tools/connect.ts`, `chrome/dialogs/ConnectDialog.svelte` | Handles, sides, heads, label | `connect` |
| I-7 | — | — | Table | `table` |
| I-8 | The neighbour "+" | `stage/render/Handles.svelte`, `store/BoardStore.svelte.ts` | Tree keys, *Tidy as tree* | `tree` |
| I-9 | Frames sheet, phone's frame pager | `chrome/panes/FramesPane.svelte`, `chrome/FramePager.svelte` | Frames pane, frames carry content | `frames` |
| I-10 | *Picture or file*, the file hint | `chrome/BoardDock.svelte`, `chrome/FileHint.svelte`, `store/BoardStore.svelte.ts` | Drop, paste, several, PDF as pages | `media` |
| I-11 | Guides, *Align top*, *Arrange in a grid* | `stage/render/Overlays.svelte`, `chrome/SelectionBar.svelte`, `guides.ts` | Selection box, align, distribute, equal gaps, object menu | `arrange` |
| I-12 | — | — | Find on the board | `find` |
| I-13 | Import of the native file in *Contents* | `ContentsView.svelte` | The import dialog, everywhere a board is made | `import` |
| I-14 | Export sheet | `chrome/panes/ExportPane.svelte` | Export pane with options | `export` |
| I-15 | Session sheet, session bar | `chrome/panes/SessionPane.svelte`, `chrome/SessionStrip.svelte`, `store/sessionstate.svelte.ts`, `islands.ts` | Session pane and bar, votes at the end, private mode | `session` |
| I-16 | — | — | Presenting, *Bring everyone to me* | `present` |
| I-17 | Comments sheet, pins | `BoardComments.svelte` | The pane, a comment rewritten | `comments` |
| I-18 | History sheet, restore dialog | `chrome/panes/HistoryPane.svelte`, `chrome/dialogs/RestoreDialog.svelte`, `restore.ts` | A version looked at | `history` |
| I-19 | Entry card, entry picker | `stage/render/Card.svelte`, `chrome/dialogs/EntryDialog.svelte` | Entry, page and board cards, several entries, dependency | `cards` |
| I-20 | Template dialog, template tiles, *Put a template* | `BoardTemplates.svelte` | One sheet, choice cards with pictures, *Save as template* | `templates`, `empty` |
| I-21 | Three ways to make a board | `make.ts`, `ContentsView.svelte`, `BoardsForYou.svelte` | One way | `empty`, `home` |
| I-22 | Whiteboards' home: *For you · All · Templates* | `ProductHomeView.svelte`, `BoardsForYou.svelte` | The same, with the workspace's templates and *Import…* | `home` |
| I-23 | Board card, thumbnail | `BoardCard.svelte`, `BoardThumbnail.svelte` | Thumbnails draw the new kinds | W-7 |
| I-24 | List view of a board | `BoardList.svelte` | Reads tables as tables | `specification-client.md` §13 |
| I-25 | Reader's board, offline status, refusals | `chrome/TitleIsland.svelte`, `store/BoardStore.svelte.ts` | The states, with fullness | `states` |
| I-26 | A board in a page | `LiveEmbed.svelte`, `BoardView.svelte` | Draws every kind; "/" offers it | `embed` |
| I-27 | *Pointing here* sheet | `chrome/panes/PointingPane.svelte` | In the pane, unchanged in content | `board` (pane) |
| I-28 | Board menu | `chrome/TitleIsland.svelte`, `WhiteboardsView.svelte` | Gains *Who can see this*, *Save as template*, *Surface · List* | `export`, `states` |
| I-29 | Minimap, zoom bar | `chrome/ViewIsland.svelte` | Zoom menu, map taking the arrows | `board` |
| I-30 | *Help and shortcuts* | `shortcuts.ts` | The board's keys listed | `keys` |
| I-31 | Administration → Modules; hub settings → Products | settings views | The module's page with four rows | `admin` |
| I-32 | Search results | search views | A board found by its words | `specification-client.md` §12 |
| I-33 | *Contents* with the module off | `ContentsView.svelte` | Nothing of whiteboards (L-9) | P-17 |
| I-34 | *Create* | `kinds.ts` | Offers *Whiteboard* | `empty` |

## 4. The stages

The order follows the rule for a concept with screens: the inventory, the foundation, the shared
server capability, then families of screens, each built whole. `S` is `specification.md`, `C` is
`specification-client.md`. The suites are the files of `apps/webapp/e2e/`, named without
`.test.mjs`: the five that exist today are `whiteboardwork`, `whiteboardscreen`,
`whiteboardpeers`, `whiteboardtemplate` and `whiteboardframes`; the new ones are those of `C`
§15.2. A stage runs the suites it names at its checkpoint (§5).

| Stage | What is built | From | Scenes | Suites | Closed when |
|---|---|---|---|---|---|
| **F0 Inventory** | The captures of §3 from `main`. The use-case texts of `S` §9 enter `docs/usecases/`: the changed checks in their use cases, and UC-CNV-11 and UC-CNV-12 with `state: specified` | §3, `S` §9 | — | — | Every row of §3 has its captures; `make gate-docs` green. On 2026-11-28 it names 29 problems in this folder: the checks and use cases cited before they exist, which this stage adds, and eleven `hubtask:` addresses written as links, which this stage rewrites as code |
| **F1 Repairs and limits** | #1920 with its integration test. The live document's door asks the module switch. The save's own request bound (8 MiB) and the scene's size limit (4 MiB), with `scene_bytes`, `file_count` and the capabilities' `limits` in the contract; `TestAFullSceneFitsTheLiveDocument` run, and `S` §2.6's rule applied if it fails. A save places its files. #1905 (D-6). L-9 | `S` §1, §2.6, §4.2, §5.3–§5.6, §8.5 | — | `whiteboardwork` | `make check`; the integration tests of `S` §10; the suite |
| **F2 The scene, version 2** | Server: the contract, `CheckScene`, `Scene.Version()`, the repository's encoding, the three migrations of `S` §3, the native file version 2, `scene_version` and its refusal (D-10). Client: it keeps what it does not know — unknown members and kinds survive `read`, `seed`, `replace` and paste — draws an unknown kind as its place, and sends `scene_version: 2` (`C` §3.4) | `S` §2, §3, §4.1–§4.2; `C` §3.3–§3.4 | — | `whiteboardwork`, `whiteboardscreen` | `make generate` leaves no diff; table tests per rule; the cross-tenant tests; a version-1 scene reads and saves unchanged; `scene.test.ts` "keeps members it does not know" |
| **F3 The editor cut apart** | The board store, renderers, tools and helpers of `C` §2, in the order of `C` §2.7. No behaviour changes | `C` §2 | — | `whiteboardwork`, `whiteboardscreen`, `whiteboardpeers`, `whiteboardtemplate` at every commit; `whiteboardframes` at the end | The suites green at every commit; the unit tests of `C` §15 for each module; `BoardCanvas.svelte` holds no state of its own |
| **F4 The chrome** | The design-system components of `C` §11 with their stories. The board's frame moved onto them. The keys of `C` §11.4 that exist today, in `shortcuts.ts`. #1910 | `C` §11, W-15 | `board`, `dock`, `dark`, `keys` | the five of today; `whiteboardkeys` (new) | The scenes compared; the thirteen points of `research/design.md` §1.13 each gone or answered; `make verify` (the end of the foundation) |
| **A.1 Choosing and the bar** | W-11, touch (pinch, two fingers, the long press's selection box and menu), the zoom and fit keys, the selection box with handles, the bar's placement and its rows' rules (the locked bar, the unknown kind's bar), the object's menu, the phone's dock, where things land, the scene's size sum with the fullness message (W-14) and the save's pause that grows with it. Today, kept by F4: Alt+arrows move the choice as the arrows do; `C` §11.4 makes them resize, with `HandleSet`'s keyboard way | `C` §2.5, §3.5, §5.2–§5.3, §8.1, §11.2–§11.3, §11.5–§11.6 | `select`, `arrange` (box, menu), `states` | `whiteboardchoose` (new), `whiteboardtouch` (new), `whiteboardwork`, `whiteboardpeers`, `whiteboardframes` | Checkpoint (§5) |
| **A.2 Arranging** | Rotation, order, lock, frames that carry, the frames pane with *Move up*, *Move down* and Alt+↑/↓, align, distribute, equal gaps, tidy in a grid | `C` §5.1, §5.4–§5.7, §10.3 (the pane) | `arrange`, `frames`, `states` | `whiteboardchoose`, `whiteboardkeys` | Checkpoint |
| **B Text** | Size as an integer, alignment, formats of `S` §2.4, measured lines, nothing cut, editing in place, far-out drawing. #1919. Today, kept by F3: N, and Enter on a chosen object, open its field without focusing it, so typing goes to the board's keys; editing in place puts it right. Open from A.2: the editing field on a turned note, which editing in place turns with the note. Today, kept by A.1: the bar's size menu holds S, M and L of the box with the one that holds ticked; the `select` scene's "Aa" drawn at each size, XL, the title steps and *Larger*, *Smaller* come with the size as an integer (`C` §4.4) | `C` §4 | `text` | `whiteboardtext` (new), `whiteboardframes` (performance, after the stage) | Checkpoint |
| **C Connectors, outlines, trees** | Sides, routes, heads, labels, free ends, re-attaching, the handles on a chosen object, *Connect to…*, the twenty outlines, line and fill, tree keys, *Tidy as tree*. Today, kept by F4: `Dock` takes a tool's `key?` and `hasFan`; `C` §11.1's `keys[]` and `fan` snippet come with the outline popover. Today, kept by A.1: a chosen connector draws its line and its head in the accent and has no handle; the handle at each end and at the label's place, and dragging an end, are `C` §6.5's, with one marker per head kind and colour (§6.3) | `C` §5.6, §5.8, §6 | `connect`, `dock` (outlines), `tree` | `whiteboardconnect` (new) | Checkpoint |
| **D Tables** | The kind, its cells, paste from a spreadsheet in three ways, the list view | `C` §7 | `table` | `whiteboardtable` (new), `whiteboardframes` (performance, after the stage) | Checkpoint |
| **E.1 Pictures, files, the embed** | Drop, paste, several, proportions, a PDF as its pages, the embed draws every kind, "/" and a pasted address in a page (L-10) | `C` §8, §12.5 | `media`, `embed` | `whiteboardmedia` (new), `pagewhiteboard` (new) | Checkpoint |
| **E.2 Export** | Pictures in every export (#1921), the options, a page per frame, the native package, the SVG that carries its board, notes as values, copy as picture | `C` §9.2–§9.6 | `export` | `whiteboardexport` (new) | Checkpoint |
| **F-1 The conversion** | The use case `ConvertWhiteboardFile` and its four doors, the bounds, detection, the native file and package, Hubtask's SVG, plain text, values, the outlines (Markdown, OPML, FreeMind, XMind) with `LayOutTree`, pictures and PDF as cards, the hue table; `hubctl whiteboard import` end to end | `S` §4.3, §5.8, §6.1–§6.3, §6.4.0–§6.4.2, §6.4.7–§6.4.10, §6.5–§6.7 | — | — (server tests) | The table, fuzz and hostile tests of `S` §6.8 for these formats; `hubctl` imports a file end to end |
| **F-2 Diagram formats** | Excalidraw and its clipboard, draw.io, tldraw, JSON Canvas, with `Html.go` | `S` §6.4.3–§6.4.6 | — | — (server tests) | Their table and fuzz tests (`S` §10.3) |
| **F-3 The import on the screen** | The import dialog, the preview, the report on the screen and in the pane; pictures and PDFs handed to the board's placing | `C` §9.1 | `import` | `whiteboardimport` (new) | Checkpoint |
| **G Sessions** | The pane and bar, votes at the end, voting by the bar and by + and −, private mode, presenting, *Bring everyone to me*, the trail, the sound and its token. Today, kept by F4: V votes during a vote and Space ticks a chosen card, keys §11.4's table does not hold; a reader sees *Moderate*, as `PeopleIsland` draws it without asking `writable` (`C` §11.6) | `C` §10 | `session`, `present` | `whiteboardsession` (new) | Checkpoint |
| **H Cards, comments, history** | Page and board cards, an address pasted, several entries, *Make it a dependency*, a comment rewritten, a version looked at. Today, kept by F3: a card's key link cannot be clicked, as `.card .key` carries `pointer-events: none` | `C` §8.7, §11.6, §12; `S` §5 | `cards`, `comments`, `history` | `whiteboardcards` (new) | Checkpoint |
| **I Making, finding, governing** | One way to make a board, the fifteen templates, the workspace's templates, the home, find on the board, search by a board's words, *Who can see this*, the administration's rows | `S` §3.3–§3.4, §4.4, §7; `C` §12 | `templates`, `empty`, `home`, `find`, `admin` | `whiteboardnew` (new), `whiteboardfind` (new), `whiteboardtemplate`, `whiteboardscreen` | Checkpoint |
| **Z1 Coherence** | One fresh reviewer walks the whole inventory at three widths, light and dark, as a reader, a writer and an administrator, and as a newcomer | §3 | all | — | Every finding fixed or answered |
| **Z2 Close** | `make verify`; the performance walk of `C` §15.3; the use cases' `state`, `checked_by` and *Today*; the subject documents; the ADR; the before-and-after captures | — | — | `whiteboardframes` (`test:performance`) | Green, and every budget of the concept's §11.2 measured |
| **Z3 Presentation** | `make dev`; the address and the credentials handed to the owner in the conversation; feedback built in | §2 | — | — | The owner's release. Then one pull request, its CI, the merge on the owner's word |

Each of F2 to I is one worker's context; A, E and F are split so that each part is. F0 to F4 are the foundation; F-1 to F-3 are the import's three stages. A stage that
outgrows it is handed over at a commit, with the next step named in this file's *State* line.

## 5. A family's checkpoint

1. `make check`.
2. The family's walks: `make e2e SUITES="<the suites the stage names>"`. They always include
   `fileviewer`, `livechanges`, `privatehubs`, `pageopen` and `create` beside the suites its row
   names, because these walk a board too.
3. The independent review of the family's diff (`.agents/skills/review-change/SKILL.md`), with
   each screen compared to its scene at 1440 px, and at 820 and 390 px where the scene is drawn
   there.
4. The steering session reruns 1 and 2 itself and reads the review. Findings are fixed before the
   next family starts.

## 6. Where each part of the concept lands

| Concept | Stage |
|---|---|
| §5.1 rotation, order, lock | A.2 |
| §5.1 line and fill | C |
| §5.2 text | B |
| §5.3 connectors and lines | C |
| §5.4 outlines | C |
| §5.5 tables | D |
| §5.6 trees | C |
| §5.7 frames | A.2 |
| §5.8 pictures, files, pages | E.1 |
| §5.9 cards | H |
| §6.1 the frame of the board | F4 |
| §6.2 moving, zooming, choosing | A.1 (box, touch, zoom, menu); A.2 (align, distribute, equal gaps) |
| §6.3 the bar at the selection | A.1 (the bar, its rules, the locked and unknown bars), then each family adds its kind's row; the vote's acts in G |
| §6.4 the first minute | I |
| §6.5 finding | I |
| §6.6 frames pane | A.2 |
| §6.7 comments | H |
| §6.8 who can see this | I |
| §6.9 history | H |
| §6.10 devices | A.1 (touch, the phone's dock), then each family at its widths |
| §6.11 without a mouse | F4 (the keys of today), then each family its own keys of `C` §11.4; the focused object kept out from under an island in A.1 |
| §7.1–§7.3 import | F-1 (the conversion and its doors), F-2 (the diagram formats), F-3 (the dialog) |
| §7.4 export | E.2 |
| §8 sessions | G |
| §9.1 templates | I |
| §9.2 administration | I |
| §10 doors | F1, F2, F-1, F-2, I |
| §11 A-1, A-6, A-7 | F3, B |
| §11 A-2, A-3, A-9 | F1 |
| §11 A-4 | F3 (the saver), A.1 (the pause that grows with the scene, from the size sum the fullness message reads) |
| §11 A-5 | F3 |
| §11 A-8 | F-1 |
| §11 A-10 | F2, the server's refusal and the client's keeping of what it does not know |
| §11 A-11 | every stage |
| §11.2 budgets | Z2, each also in the stage that builds it |
| §12 issues | F1 (#1920, #1905), B (#1919), E.2 (#1921), F-1 to F-3 (#1922), F4 (#1910) |
| §15 D-10 | F2 |
| §15 D-11 | I |
| W-8 | B, E.1, E.2, F-1 to F-3 |
| W-9 | B |
| W-10 | A.2 (the rules), A.1 (the locked bar) |
| W-11 | A.1 |
| W-12 | F4, then each family |
| W-13 | F-1, F-3 |
| W-14 | F1 (the server's answer), A.1 (the message) |
| W-15 | F4 |
| L-1, L-2 | E.2 |
| L-3, L-4, L-9 | I (L-9's server part in F1) |
| L-5, L-6, L-7, L-8 | A.1 (L-5, L-7), A.2 (L-6), C (L-8: the handles, *Connect to…* and the outline pictures) |
| L-10 | E.1 |
| L-11 | F4 |
| L-12 | Named in the pull request as a side finding; not built here |

## 7. What can go wrong, and what holds it

| Risk | What holds it |
|---|---|
| Cutting the editor apart changes behaviour | F3 changes nothing a walk can see, and the five walks run at every commit |
| A build that drifts from the scenes | The reviewer compares rendered scenes with the running app, per family; shared looks are fixed in the design system, not on the board |
| An older client saves over new content | The rule of `S` §2; a test that saves a version-1 scene over a version-2 board |
| A hostile file | The bounds and tests of `S` §6; every converter is fuzzed to refuse rather than fail |
| The text's lines differ between screen and export | One measurer for both (`C` §4.2); a test that compares the lines |
| A full board that is slow | The extended performance walk in Z2 and after B and D, the two families that add drawing cost |
| A save that writes too much on a large board | The pause that grows with the scene (`C` §3.5); `S` §11.2 counts it; `TestAFullBoardSavesInTime` |
| The build spends its budget on bookkeeping | This file's *State* line and the stage table are the only record; no per-step documents |

## 8. Differences from the scenes, for the owner

Where the built board differs from a binding scene on purpose, with the reason. The owner may
overrule each; a worker does not add one without a reason a rule gives.

| Scene | What differs | Why |
|---|---|---|
| `board`, `states` | The saved state's cloud and word stand in the secondary tone; the scene colours the cloud with the success status colour | The design system's lint refuses a status colour without its surface ("Status is a surface, not a text colour", `docs/design/design-system.md` §1); a green glyph on the raised island would break it |
| `keys` | The board's part of *Help and shortcuts* stands in two columns where two fit, at 1440 and 820, with the writing field's under the tools', and in one on a phone; the scene draws three at 1440 in a dialog 1260 px wide | *Help and shortcuts* is a Dialog L (800 px), too narrow for three, and the dialog ladder ends at L (`docs/backlog/page-system/README.md` §5.1); a wider dialog is a change of that ladder, the owner's to decide |
| `keys` | *Delete* lists Delete and Backspace; the scene draws Delete alone | `specification-client.md` §11.4's table holds both, and the keymap runs both |
| `keys` | *Redo* lists ⌘ Y and Ctrl Y beside ⌘ Shift Z and Ctrl Shift Z; the scene draws the Shift Z ways only | `specification-client.md` §11.4's table holds Ctrl/⌘ Y for redo, and the keymap runs it |
| `board` | A note is drawn flat, without its shadow, where the board is zoomed out so far that a note's words at the default size stand under 6 screen pixels (below 43 %); the scene draws every note lifted | On 5,000 objects zoomed out the shadow cost the slowest twentieth of frames: 95th percentile 66.6 ms against 16.8 ms (`whiteboardframes`). While the view is dragged a note keeps its shadow: on 5,000 objects at 116 % and at 48 %, the farthest step that lifts, the drag measured median 16.7 ms and 95th percentile 16.8 ms, as without the shadow |
| `board` (phone) | The bar's way back names the level above and the bar keeps the frame's connection mark; the scene draws a bare chevron and no mark | The phone's bar is the frame's on every deeper screen (`PhoneBar`), and the connection mark says offline on each of them |
| `select` | Near the top the bar goes below the selection wherever the top islands' band lies above it, also where no island stands over the object; the scene keeps it above where the board above is free | `specification-client.md` §11.2 lays the bar's room between the top islands' band and the dock's band across the whole width |
| `select` (phone) | The selection's bar stands at the foot once the dock's *Properties* asks for it, and *Properties* closes it again; the scene draws the bar as soon as a note is chosen and no *Properties* | `specification-client.md` §11.2 keeps the build's *Properties* on a phone: the bar would otherwise cover a third of a small board at every tap that chooses |
| `select`, `states` | The lock mark's glyph stands in the subtle text tone; the scene draws it in the secondary tone | `specification-client.md` §5.4 names `text.subtle` for the mark |
| `states` | The failed save's note says "the next change tries again" and holds *Try again* under its words; the scene says Hubtask keeps trying and draws the button at the row's end | `specification-client.md` §3.5 retries a failed save with the next change and names no timed retry; the note is the design system's `Banner`, whose action stands under its words (`design-system.md` §4) |
| `states` | The offline bubble says the changes wait on this device and go out once connected, without the hour the connection was lost | The live document reports no time of loss (`packages/editor/src/live.ts`); the bubble keeps the sentence `app.whiteboards.status_unsent` already said |
| `arrange` | The object's menu draws the Shift key as the word "Shift"; the scene draws ⇧ | The menu draws its keys from the one table `shortcuts.ts` holds, as *Help and shortcuts* does, and both the `keys` scene and *Help* write the word; the two would disagree otherwise |
| `arrange` | The object's menu holds four order acts, *To the very front* and *To the very back* beside the scene's one layer forward and back | `specification-client.md` §11.4 binds all four keys and the concept's §5.1 names all four acts; the menu holds every act with its key |
| `frames` | A row's ⋯ holds no *Ab hier präsentieren*, and the pane no button at its foot | Presenting is stage G's (`specification-client.md` §10.3); the pane's order is A.2's |
| `arrange` | The align and distribute panel holds its controls a space step 200 from its edge; the scene draws 150. Its width, 260 with its border, is the scene's | The panel is the design system's `Popover`, whose padding is its own for every popover (§7: shared looks are fixed in the design system) |
| `frames` | A row's disabled *Nach unten* (the last row) shows the design system's ⓘ with its reason instead of its key | `MenuItem` draws `disabledReason` so (`design-system.md` §4: what cannot be done now says why) |
| `states` | The fullness and failed-save notes are the design system's `Banner`, with its border and its padding; the scene draws a borderless banner | Shared looks are fixed in the design system, not on the board (§7) |
| `text` | The format bar holds a numbered list beside the bulleted one | `specification-client.md` §11.4 binds Ctrl/⌘ Shift+7 to numbers in the field; every act with a key is also in a bar or a menu (W-12) |
| `text` | At 390 px the format bar stands above the field, as at every width; the scene puts it above the keyboard | `specification-client.md` §4.5 anchors the format bar to the field's box (`FloatingToolbar`) and names no other place |
| `select` | The size control is a popover with buttons (the samples drawn at their sizes); the scene draws it as a menu | The design system's `MenuItem` draws no sample of its own size; a popover holds them without a change to a shared component (§7) |
| `text` | A mention is drawn as every chip is, its name on the sunken pill; the scene draws a person's in the brand's tint and tone, and an entry's with its type's glyph and its key in the monospaced face | `specification-client.md` §4.3 draws a chip as a rect in `bg.surface-sunken` with its name, as wide as the name and 0.8 sizes, measured in the board's one family (§4.2); a glyph or a second face would change the layout the screen, the field and the export share |
| `text` | A list in a shape whose words are centred centres each line, its marker before it; the scene draws the list as a block at the start of its lines, the block in the middle | `specification-client.md` §4.3 places each line by the alignment; a shape's words are centred unless its alignment says otherwise (`specification.md` §2.2) |
| `text` (and every scene with words) | `_` is no mark on a board: `_words_` and `__words__` are drawn with their underscores, italic is written with `*` only, and a backslash before a character `specification.md` §2.4 does not list is drawn | The steering session's decision after B's review: the released §2.4 read a board's words with a page's reader, which dropped characters people wrote (`snake_case_name` drawn `snakecasename`, `C:\Users\me` `C:Usersme`) and lost them on an edit; a person's words never change by being drawn (`specification-client.md` §4, "As B built it") |
| `select` | The bars of a note, a shape, a text, a connector, a frame and a table hold one seam, before *Comment*; the scene draws seams between the size, the marks, the alignment and the colour, between a connector's route and its heads, before a frame's *n tasks*, and between a table's size and its *Zeile* | `specification-client.md` §11.3 holds the bars as data with one `'\|'`; a seam between the rows before it is a change of that registry |
| `tree` | *Tidy as tree* stands in the object's menu as three rows, one per direction; the scene draws one row that opens a submenu of the three | The design system's `Menu` and `ContextMenu` have no submenu; a submenu is a new shared component, a design-system task of its own (`packages/design-system/AGENTS.md`) |
| `tree` | After *Tidy as tree* each connector keeps its route, and its sides are set for the direction (the parent's toward its children, the child's toward its parent, §5.6's "sides facing"), so the tree reads as a bracket; the scene draws the tidied trees with angled connectors where the tree before them had straight ones | `specification-client.md` §5.6 lays out the objects and names no change of a connector's route; a tidy that rewrote routes would change what a person drew |
| `tree` | After *Tidy as tree* the children of one parent stand in the order they stood across the tree before it; the scene draws them in the order they were made | `specification-client.md` §5.6 names no order for a tidy; the board keeps no order of making, and the order on the board is what a person arranged |
| `connect` | The small menu at a line's free end draws *Form* and *Kopie davon* with the design system's glyphs; the scene draws the last outline and the object's outline as pictures | A menu item's glyph is an `IconName` of the design system (`MenuItem`); a picture in a row is a change of the shared menu |
| `connect` | A chosen note or shape has three quick handles, right, bottom and left; the scene's first panel draws four on a step | `specification-client.md` §5.8: an object that turns has three, its top side's middle belongs to the turn handle; a shape turns (§5.1). The scene names it an open point |
| `connect` | A label's field carries the field's whole format bar - strike, lists, alignment and emoji too; the scene draws size, bold, italic and link | `specification-client.md` §4.5 gives every field one format bar; a label is laid out by the same rules as any words (§6.4) |
| `connect`, `select` | A chosen connector shows a handle at its label's place - a small grip on a connector without a label, the pill ringed in the accent on one with a label; the scenes draw the end handles only | `specification-client.md` §6.5 gives a chosen connector a handle at each end and one at the label's place; a press on it opens the label's field |
| `connect` | An item's quieter line in the small menu stands a row step under its label; the scene draws it tight | `ContextMenu` draws the line as `Menu` does, so every menu of the product reads alike (§7: shared looks are fixed in the design system) |
| `select` (phone), `tree`, `connect` | At 390 px a chosen note, shape or text carries its quick handles, their presses a thumb's target; scene `select` draws none on the phone, scene `tree` says the side handles put a connected copy at 390, and scene `connect` says a connector is drawn there with *Connect to …* | The three scenes disagree; `specification-client.md` §5.8 gives the quick handles to every chosen note, shape, text and card with one rule for both pointers ("a touch screen has no hover"), and §13 (2.5.8) sizes a handle's press for a coarse pointer. *Connect to …* stays in the object's menu as the other way |
| `connect` | A connector that leaves a chosen object's top side runs under the object's turn handle | `specification-client.md` §5.1 places the turn `24 screen px` beyond the top side's middle, where §6.1 attaches a connector's end; the turn is drawn over the line, which stays visible past it and is chosen beyond it |
| `table` | The paste's small menu ends with a row *Nichts einfügen*; the scene draws a caption "Esc fügt nichts ein" | The design system's `ContextMenu` draws items, no caption row; Escape still pastes nothing, and the row says it to a pointer and a screen reader |
| `table` | A press on a chosen table chooses a cell; the scene does not say how a chosen table moves | `specification-client.md` §7.3 gives a press on a chosen table's cell the cell; the table moves by a drag before it is chosen and by the arrows |
| `table` | While a cell's field is open the format bar stands above the cell, over the rows above it, and the table's grips and "+" are not drawn; the scene draws the field with its caret alone and the "+" beside it | `specification-client.md` §4.5 gives every field one format bar anchored to its box; the edges stand aside while a field is open so a press near the cell writes in it |
| `table` | A range is tinted and the cell the keys move is ringed; the scene rings the whole row whose menu is open | The ring marks where typing goes (§7.3); a row chosen by its menu is the range, tinted |
| `table`, `board` | Shift+1 and Shift+2 fit what they show into the whole stage, so at 820 and 390 the last rows of a tall table can stand under the dock or a toast; the scenes do not draw a fit | `fit` (`packages/whiteboard/src/geometry.ts`) centres in the stage for every kind since before D, as the board opens and a frame is shown; fitting into the room the islands and the dock leave (`BoardStore.room`) is one change for every caller, not a table's. Shift+2 on a chosen table does leave room for its ends' "+" |
| `table` | A cell's words stand at the table's text size, M by default: 14 board units, 14 px at 100 %; the scene draws them 13 px (`fs-090`) | `specification.md` §2.1 gives `text_size` 14 (M) to every kind that carries it, TABLE included, and `specification-client.md` §7.1 draws a cell at the table's `text_size`; 13 is no step of the size control (S 12, M 14, L 18), so a table at M would read smaller than every other object at M |
| `table` | A row's or a column's menu is as wide as its longest item, about 190 px in German; the scene draws it 260 px wide | The menu is the design system's `ContextMenu`, which sizes to its items; a set width is a change of the shared component, a design-system task of its own (`packages/design-system/AGENTS.md`) |
| `table` | *Kopfzeile*, while on, is drawn plain with a tick at its end; the scene tints the row in the accent | `ContextMenu` draws a checked item with its tick, as every menu of the product does; a tinted checked row is a change of the shared menu |
| `table` | The paste's small menu draws an item's description a row step under its label, each item about 60 px tall against the scene's 45, and *Als Tabelle* is ringed at the opening where the scene tints it | `ContextMenu` draws a description as `Menu` does (see `connect` above); a paste is a key, so the menu opens as a key opens it, its first item in the keyboard's ring (`isByKeyboard`) |
| `table`, `arrange` | A table's object menu holds *Text bearbeiten* with Enter, which chooses the table's first cell; no scene draws a table's object menu | `specification-client.md` §11.4 binds Enter on a chosen table to its first cell under the one act a chosen object's Enter is (`objectacts.ts`, `edit`); neither the specification nor a scene names that row for a table |

## 9. Use-case wordings corrected during the build

Each is a `correction` in the pull request — the use case had copied a wording that
`specification-client.md` and the concept do not hold — unless its row says it is decided by the
concept's release.

| Check | Was | Now | Reason |
|---|---|---|---|
| UC-CNV-01 check 21 | the selection box "chooses every object it touches" | it chooses every object wholly inside it, and with Ctrl or ⌘ held every object it touches | `specification-client.md` §5.2 chooses what lies wholly inside and what the box touches only with Ctrl/⌘; the `arrange` scene's note says "what lies in it is chosen"; the concept's §6.2 names no other rule. The same sentence in `specification.md` §9 is corrected with it. It changes what a person observes, so it is no plain `correction`: the pull request names it as decided by the owner's release of the concept (2026-11-29), which released `specification-client.md` §5.2 |

## 10. Built differently from the released specification, for the owner

Where the build departs from the specification the owner released, with what that text said. The
pull request names each; the owner may overrule it.

| Released text | What it said | What is built | Why |
|---|---|---|---|
| `specification.md` §2.4 | A board's words are read with the page's reader, as a page's Markdown: `_` marks emphasis as `*` does, and a backslash escapes the character after it | `_` is no mark on a board, italic is written with `*` only, and a backslash before a character §2.4 does not list is drawn; §2.4 now says so (`specification-client.md` §4, "As B built it") | The steering session's decision after B's review: the page's reader dropped characters people wrote (`snake_case_name` drawn `snakecasename`, `C:\Users\me` `C:Usersme`) and lost them on an edit |
| `specification-client.md` §3.2 | A table's cells keyed by their place `"r:c"`; a row put in re-keys the cells after it, and words typed at the same moment land beside the wrong row or are lost, accepted and not built against | Rows and columns keep stable ids in the live document, cells are keyed `"<row id>:<column id>"` and widths by column id; the saved scene is unchanged; two rows added at once past the limit are kept unsaved and said (§3.2 as corrected) | The steering session's decision during D: two people in one table is the ordinary use of a board, and the stage's builder measured words landing beside the wrong row and one person's words lost |
