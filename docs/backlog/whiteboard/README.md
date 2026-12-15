# Concept — the whiteboard, grown up

**State:** draft, shown to the owner on 2026-11-28. Nothing is built. The build starts on the
owner's word, in concept mode, on one branch.

The whiteboard draws ten kinds of objects and runs a retrospective. This concept makes it a board
a team can move to from another tool: its basics hold, its objects say more, boards come in from
files and from the tools people use today, sessions run well, and the surface looks and behaves
like the rest of Hubtask.

| Part | File |
|---|---|
| The concept: why, what, the rules, the decisions | this file |
| The build-ready specification: data, contract, application, clients, security, budgets | [`specification.md`](./specification.md) |
| The cut: inventory, stages, families, traceability | [`build-plan.md`](./build-plan.md) |
| Every screen, drawn | [`mockups/index.html`](./mockups/index.html) |
| What the market does, what its users report, the file formats | [`research/`](./research/) |

## 1. Why

Three things were found, by the owner and in the issues of 2026-11-22 to 2026-11-26.

1. **Basics fail.** A text's size does not follow its box (#1919). The native export answers 500
   (#1920). Pictures are missing from every exported picture (#1921). A locked object is deleted by
   the Delete key. A frame cannot be dragged, and it leaves its content behind.
2. **The board says too little.** One text size, no bold word, six shapes, arrows whose label and
   heads cannot be edited, no table, no rotation, no selection by dragging, no picture by drag and
   drop, no zoom on a touch screen.
3. **Nothing comes in.** Only Hubtask's own file is read (#1922). A team that has its boards
   elsewhere starts empty.

The vision asks for more than a repair. A board is "yours to run" (P-09) only if what is put in can
be taken out and what was made elsewhere can be brought in. "Nothing is lost" (P-03) fails where
words are cut silently and a picture drops out of an export without a word. "Every door can do
everything" (P-08) fails where an import exists only on a screen.

## 2. What is there today — the survey

The survey read the code, the contract and the running app. The full inventories are in
[`research/`](./research/); this section holds what the concept builds on.

### 2.1 What is built and stays

| Area | Today |
|---|---|
| Objects | Ten kinds: sticky note, shape (six outlines), text, connector, frame, entry card, stroke, web link, picture, file. At most 5,000 a board, 2,000 characters a text, 500 files |
| Drawing together | A Yjs document per board; the server keeps the update log and never merges. Cursors, names, follow. An open board keeps being drawn on offline |
| Saved scene | One JSON array on the board's row, saved whole by every writing client 1.2 seconds after the drawing rests. History, references, search, export, archive and the device's copy read it |
| Sessions | Voting (open or anonymous), a timer, both in the live document |
| Connected work | A note or a shape becomes an entry and stays as its live card; a frame's notes become entries at once; an entry knows its boards; a page embeds a board or a frame live |
| History | One version per ten-minute session, named versions, restore |
| Comments | Threads pinned to an object or a place, mentions, resolve |
| Out | SVG, PNG, PDF (one page, a picture), the native file |
| Place | Boards stand in the hub's *Contents* beside the pages (UC-CNV-10) |
| Doors | Seventeen use cases, each reachable through REST, MCP, `hubctl` and automation |
| Administration | The module switch at installation, plan, workspace and hub; the `WHITEBOARD_HISTORY` retention rule. No other setting |

### 2.2 What is wrong or fragile, as read in the code

| # | Finding | Where |
|---|---|---|
| S-1 | Every text is drawn at 14 units. No field holds a size. Resizing changes the box only (#1919) | `BoardCanvas.svelte`, `.words`; `svg.ts` |
| S-2 | Lines are wrapped by counting characters, not by measuring them. Words that do not fit are cut without a mark | `svg.ts`, `lines` |
| S-3 | The editing field does not scale with the zoom, so the words wrap differently while typed | `BoardCanvas.svelte` |
| S-4 | The native export writes its audit entry outside a transaction and fails every time (#1920) | `Boards.go`, `ExportWhiteboard` |
| S-5 | An exported picture reads each image back through a canvas and swallows every failure (#1921). A pen stroke exports in a lighter colour than drawn | `BoardCanvas.svelte`, `inlined` |
| S-6 | Delete and cut remove locked objects. Nothing shows that an object is locked | `scene.ts`, `remove` |
| S-7 | A frame cannot be dragged, and moving it leaves its content behind | `BoardCanvas.svelte` |
| S-8 | Dragging on the empty board pans. Objects are chosen one click at a time | — |
| S-9 | A touch screen has no pinch zoom and no two-finger pan. A cancelled touch leaves a gesture open | — |
| S-10 | A connector's label and heads cannot be edited. A connector cannot be dragged or re-attached. Its ends jump, because they have no side | `geometry.ts` |
| S-11 | A picture is placed in a fixed 320 × 200 box. No drag and drop, no paste from the clipboard, one file at a time. The hint "Dropping a file" promises what is not built | — |
| S-12 | The first-use hint promises a note on double click. Nothing happens | — |
| S-13 | While a vote runs, V votes instead of choosing the select tool | — |
| S-14 | A page's embed draws pictures and files as empty outlines | `BoardView.svelte` |
| S-15 | Every JSON request is bounded at 1 MiB. A board of 5,000 notes with words is larger. No test saves a full board (inference, to be measured in stage F1) | `Request.go` |
| S-16 | Every writing client saves the whole scene. Ten people in a retrospective are ten saves of the same scene, each written three times (row, version, change record) | `Boards.go`, `Studio.go` |
| S-17 | The live document's door does not ask the module switch | `Locator.go`, `Handler.go` |
| S-18 | A scene may name a file that was never placed on the board | `Scene.go` |
| S-19 | Every change re-sorts the whole scene; every press tests every object | `BoardCanvas.svelte` |
| S-20 | The editor is one component of 2,684 lines with about sixty states and no component test | `BoardCanvas.svelte` |
| S-21 | The board's chrome copies design-system styles instead of using the components: a hand-made dock, two hand-made switches, focus rings without offset, 16 px colour targets, no tooltip, keys missing from *Help and shortcuts* | [`research/design.md`](./research/design.md) §1.13 |
| S-22 | Search finds a board by its title, its files and its comments, not by the words on it | `SearchKinds.sql` |
| S-23 | The template gallery is a choice drawn as `TemplateCard`s (#1910) | `BoardTemplates.svelte` |

### 2.3 What the running app shows

The demo workspace was walked on 2026-11-28 in Chromium at 1440 and 390 px, light and dark, as an
owner, a member and a reader. The walk with its 123 captures is
[`research/walk.md`](./research/walk.md). Not walked: a tablet width, the offline state, the
installed apps.

| # | Seen | 
|---|---|
| L-1 | #1919 and #1920 happen as reported. #1921 did not happen with a PNG on local storage; its trigger is a storage that answers a read without permission for the page to read it back (S-5), which the local stack does not have |
| L-2 | An export also loses the first page of a PDF's card, the makers' names and the marker's colour; a frame is exported dashed; the order of objects differs from the screen |
| L-3 | A board is made in three ways that look different (a dialog of templates, a dialog with a title, tiles on the home), and *Create* offers none. Every new board is called "Unbenanntes Whiteboard", so the sidebar fills with equal rows |
| L-4 | A template's title follows the reader's language; its words do not |
| L-5 | Pictures, files, cards and comment pins all land in the middle of the view, on top of each other. The comment tool ignores where it was clicked |
| L-6 | A new frame is drawn over the notes it encloses. The frame did not keep the size it was dragged to |
| L-7 | The selection bar covers frame names, overlaps the dock after a template is put, and its *Task from it* part runs off the screen with 22 entry types |
| L-8 | A right click does nothing. The outline chooser shows words, no outlines. The bar's arrow act followed by a click makes no connector |
| L-9 | With the module off at a hub, *Contents* still offers the templates, and the board answers 403 (P-17) |
| L-10 | A page draws an embedded board live, but offers no way to put one in: "/" has no entry for it and a pasted board address stays a link |
| L-11 | The board's chrome reads as a neighbour of the product, not as part of it: notes are flat fields without depth, the dock's keys are 11 px letters that touch their icons, a chosen text has no outline, and the phone's top islands are large, nearly empty tiles |
| L-12 | The product tour's *Next* leads to the administration and loses its second step. It is not the whiteboard's; it is named in the pull request as a side finding |

## 3. The references

Fifteen whiteboard products were read from their documentation, their users' reports from forums,
review sites and issue trackers, and the file formats from their specifications. Nothing was tried
hands-on, and some sources could not be fetched; each research file says which. The files name the
products; this concept names a product only where a file format carries its name
(`engineering-guidelines.md` §2, item 17).

**What every leading board has** (three products or more): one-letter tools; connectors that stay
attached, straight, angled or curved, with a label; a new object from the edge of the chosen one;
frames that are also slides; a timer, a vote, follow, a private mode; a note that becomes a ticket;
pictures of the board out, and notes as a table of values; a text that becomes a diagram.

**What their users report, most often first:**

| What is reported | What Hubtask does about it |
|---|---|
| Large boards lag | A published limit, a board that says how full it is, and a measured budget (§11) |
| Boards are capped or locked by a plan | No licence key switches anything off (P-09). Nothing to do but keep it |
| Newcomers do not know where to click | Few tools in the dock, one bar at the selection, the same patterns as every Hubtask screen, hints that are true (§6) |
| Exports lose things; a board cannot leave | Pictures are in every export or the export says which are not; the native file carries its pictures; an exported SVG can be read back (§7) |
| Importers drop connectors, comments and rotation without a word | Every import ends with a report: brought in, approximated, left out (§7.3) |
| Work is lost; restore is weak | History exists. A version can be looked at before it is brought back (§6.9) |
| Text shrinks or is cut unpredictably | A text has a size a person sets. Nothing shrinks by itself and nothing is cut (§5.2) |
| Connectors jump and are drawn by accident | An end keeps its side once set; a connector is drawn only from a handle or with its tool (§5.3) |
| Pen and touch fail on tablets | Pinch, two-finger pan and a cancelled touch are part of the foundation (§6.2) |
| The link to the tracker goes stale | A card *is* the entry, not a copy. This is built and stays |
| AI is pushed on people | This concept adds no AI (P-14) |
| No screen reader, no keyboard | The list view and the keyboard walk exist. Every new act gets a key and a menu entry (§6.11) |

**Design.** Two public design systems were read for canvas applications. What is taken from them,
in Hubtask's own tokens: the bar of acts stands at the selection, hides while the selection moves,
and holds at most one row with the rest under ⋯; a tooltip names the act and its key; every drag has
a second way through a menu or a key (WCAG 2.5.7); a target is 24 px, 44 px for a finger (2.5.8); a
focused object is never under a floating control (2.4.11); surfaces stay opaque, glass is for
overlays only.

## 4. The rules

W-1 to W-7 (`docs/backlog/work-surface/README.md` §6.7) stay. These are added.

| # | Rule |
|---|---|
| W-8 | **Nothing on a board is cut, shrunk or dropped without a word.** A text that grows makes its object grow. An export, an import and a paste say what they could not carry. |
| W-9 | **A person sets a size; the board keeps it.** Text has a size of its own. Dragging a corner scales an object with its text; dragging a side changes its width. |
| W-10 | **Locked means locked.** A locked object is not moved, changed, cut or deleted, and it shows its lock. |
| W-11 | **One way to choose.** Dragging on the empty board draws a selection box. The board is moved with the wheel, two fingers, the held space bar, the middle button or the hand. |
| W-12 | **Every act has a key or a menu entry.** What a drag does, a menu does too. The keys are listed in *Help and shortcuts* and shown in every tooltip. |
| W-13 | **What comes in is told.** An import shows what it will make before it makes it, and ends with a report. |
| W-14 | **The board says how full it is.** From four fifths of a limit the board says so, in words, before the limit refuses. |
| W-15 | **The board's chrome is the design system's.** Dock, islands, bars, panes, menus and tooltips are components of `packages/design-system`; the board styles only what is drawn on it. |

## 5. The objects

The scene stays one array of objects. Every addition is a new member or a new value; nothing is
renamed or removed (rule 11, the owner's list). The native file becomes version 2 and reads
version 1. The exact members, bounds and codes are in [`specification.md`](./specification.md) §2.

### 5.1 What every object gains

| Gain | For | Rule |
|---|---|---|
| Rotation | note, shape, text, picture | Degrees, in steps of 15 with the handle held to Shift, free otherwise; *Rotate by 90°* in the menu |
| Line | shape, connector, stroke, frame | A shape has an outline colour (a label colour or the ink) beside its fill. A connector, a stroke and a frame have one colour, which is also their line's. All four have a width (thin · medium · thick) and a style (solid · dashed · dotted) |
| Fill | shape | A label colour, paper, or none |
| Order | all | *To front*, *Forward*, *Backward*, *To back* |
| Lock | all | W-10 |

Colours stay the ten label colours and the ink (rule 15). There is no free colour picker and no
opacity.

### 5.2 Text

* A text has a **size**, a whole number from 12 to 144: S 12, M 14, L 18, XL 24, and larger steps
  for titles. M is what every object has today, a connector's label and a frame's name included,
  so an existing board looks as it did.
* A text has an **alignment**: left, centre, right.
* Inside a text, words can be **bold**, *italic*, struck through and a link; lines can be a
  bulleted or a numbered list of one level. It is stored as Markdown, and a mention or a
  `hubtask:` reference inside it is drawn as its chip. The exact grammar is
  [`specification.md`](./specification.md) §2.4.
* Lines are wrapped by measuring them. **Nothing is cut:** a note, a shape and a text grow
  downwards with their words. Nothing shrinks by itself.
* A **text object** scales with its corner (the words grow) and re-wraps with its side (the words
  keep their size). This is what #1919 expects.
* The editing field draws the words at the size, wrap and place the board draws them, at every
  zoom. Ctrl/⌘ + B, I and K format; a small bar above the field offers the same.
* An emoji is text. The emoji picker the pages use is offered in the editing bar and under
  *Insert*; a single emoji placed from *Insert* is a text at size 48.

### 5.3 Connectors and lines

* An end is **attached** to an object or **free**. The line tool draws a line with two free ends.
* An attached end keeps the **side** it was dropped on (top, right, bottom, left) or stays
  *automatic*. An angled connector leaves and enters at right angles to its sides.
* **Heads** at each end: none, arrow, triangle, circle, diamond, bar.
* The **label** is edited like any text: double click, or Enter on the chosen connector.
* A connector is chosen, dragged at an end to re-attach it, and deleted.
* **A new object from the chosen one:** the four handles at its sides. They stand on a chosen
  object, not under the pointer, because a touch screen has no hover. A click puts a copy of the
  object in that direction, connected. A drag draws a connector to another object, or to the empty
  board, where a small menu offers what to put there.
* *Connect to…* in the object's menu joins it to another object chosen from a list.

### 5.4 Shapes

Twenty outlines in two groups, chosen from a popover at the tool and changed afterwards in the bar.

| Group | Outlines |
|---|---|
| Basic | rectangle, rounded, ellipse, triangle, diamond, pentagon, hexagon, octagon, star, cross, arrow right, arrow left, speech bubble, cloud |
| Flowchart | process (rectangle), start or end (pill), decision (diamond), data (parallelogram), document, store (cylinder), manual step (trapezoid), sub-process |

Outlines for further diagram kinds (BPMN, UML, entity relations, networks) are not in this concept
(§13).

### 5.5 Tables

A new kind. A table has up to 20 columns and 100 rows, a head row that can be switched off, and a
text in each cell with the formatting of §5.2. Tab and the arrows move between cells; a row or a
column is added from its edge and removed from its menu; a column is widened by its line. Values
pasted from a spreadsheet become a table, one note per row or one note per cell, as the person
chooses in the paste's own small menu. Escape in that menu pastes nothing.

### 5.6 Trees: mind maps and outlines

No new kind. A tree is shapes joined by connectors.

* While a note's or a shape's words are typed, **Tab** puts a connected child and **Ctrl/⌘ +
  Enter** a connected sibling, each ready for typing. In a text's field Tab is not bound: it
  leaves the field and the words are kept. On a chosen object outside its field, Tab walks the
  objects and Enter opens its words.
* ***Tidy as tree*** lays out everything connected to the chosen object: to the right, downwards,
  or to both sides. It runs when asked, not by itself.
* An outline brought in from a file (§7) is laid out with the same act.

### 5.7 Frames

* A frame is dragged by its name or its edge, and **carries what lies wholly in it**.
* A frame lies under what it holds, whenever it is drawn, and keeps the size it was dragged to
  (L-6).
* A frame has a colour.
* Frames are the slides of a presentation (§8.4), in reading order unless the frames pane orders
  them.

### 5.8 Pictures, files and pages of a document

* Pictures and files are **dropped** on the board, **pasted** from the clipboard, or chosen,
  several at once. A picture is placed in its own proportions and keeps them when resized.
* A PDF is placed as its card, as today, or **as its pages**: each page a picture in a frame of its
  own, in a row. The pages are drawn in the browser with the reader the file viewer already uses.
* A page's embed draws pictures and file cards (S-14).

### 5.9 Cards

* A card names an entry, a **page** or another **whiteboard** (a frame of it where the address
  names one). A Hubtask address pasted on the board becomes its card (P-19).
* A page's card shows the page's icon and title. A board's card shows the board's glyph, its title
  and how many objects it holds: that is what the server answers for a board today. It shows no
  picture of the board and no frame's name, because nothing answers them.
* *Put entries* takes several entries at once and lays them out in a grid.
* Between two entry cards, a connector's menu offers ***Make it a dependency*** to whoever may
  write the start's entry and read the end's. It creates the link *blocks* between the two entries and says so with
  *Undo*. The connector stays a line; the board draws no dependency of its own.

## 6. The surface

Every area below is drawn in the mockups; §16 lists the scenes.

### 6.1 The frame of the board

Four islands and a dock, as W-1 says, built from design-system components (W-15).

* **Top left:** back, the title with its star, the state of saving in a word and a glyph, the
  board's menu.
* **Top right:** who is here, *Present*, *Session*, *Comments*, *History*.
* **Dock:** move (select V, hand H) · create (note N, shape R, text T, line L, frame F) · draw
  (pen P, marker M, eraser E) · conversation (comment C) · *Insert* (table, picture or file, web
  link, entry, page or board, emoji, template, *Import…*).
* **Bottom left:** undo, redo. **Bottom right:** find, frames, zoom with *Fit*, the map, *Help and
  shortcuts*.
* A pane on the right holds one of: comments, history, frames, session, *Pointing here*, export,
  the import report. On a phone it is a sheet from the foot.

### 6.2 Moving, zooming, choosing

* W-11. On a touch screen one finger on the empty board moves it, two fingers move and zoom, a
  long press starts the selection box. A pen draws, as today.
* Keys: Ctrl/⌘ with + and − zoom, with 0 goes to 100 %; Shift+1 fits the board, Shift+2 the
  selection. With nothing chosen the arrows move the board.
* A selection of several objects has one box with eight handles and the rotate handle.
* Moving shows the guides of today and, between three objects, **equal gaps**.
* The bar for several objects offers *Align* (six ways), *Distribute* (two ways) and *Group*; its ⋯
  holds *Tidy in a grid* and *Tidy as tree*.
* A right click, a long press or Shift+F10 opens the object's menu: the acts of the bar and of ⋯
  in one list, each with its key where it has one. The board's keys are one table,
  [`specification-client.md`](./specification-client.md) §11.4.

### 6.3 The bar at the selection

One row, in a fixed order, the rest under ⋯ (W-4). What it holds depends on what is chosen:

| Chosen | The bar, in order |
|---|---|
| Note | colour · text size · bold, italic, list · align · comment · lock · *Task from it* · ⋯ |
| Shape | outline · fill · line (outline colour, width, style) · text size · bold, italic · align · comment · lock · *Task from it* · ⋯ |
| Text | text size · bold, italic, list · align · colour · comment · lock · ⋯ |
| Connector, line | line (colour, width, style) · route · head at the start · head at the end · label · comment · lock · ⋯ |
| Frame | colour · line (width, style) · *n tasks from it* · comment · lock · ⋯ |
| Table | head row · text size · add row · add column · comment · lock · ⋯ |
| Picture | *Replace* · caption · comment · lock · ⋯ |
| File | *Open* · caption · comment · lock · ⋯ |
| Web link | *Address* · comment · lock · ⋯ |
| Card | *Open* · comment · lock · ⋯ |
| Stroke | colour · line (width, style) · comment · lock · ⋯ |
| Several | *n chosen* · colour · align · distribute · group · *n tasks from it* where notes or shapes with words are chosen · comment · lock · ⋯ |
| A locked object | *Unlock* · comment · ⋯ |
| An object from a newer Hubtask | lock · ⋯ with *Remove* only |

An object of a kind this release does not know is an object from a newer Hubtask: the board draws
its place and keeps everything it holds. While a vote runs, the bar of a chosen object starts with
*Vote* (＋) and, where the person has votes on it, *Take back* (−).

### 6.4 The first minute

* **A board is made one way.** *Create*, the whiteboards' home, *Contents* and ＋ on a page all
  open the same sheet: the templates as pictures, *Leave empty*, *Import…*. The board is made in
  the hub the person stands in, or the hub they choose where they stand in none. It is named after
  its template, an empty one after the day ("Whiteboard, 28 November"), and the name is ready to be
  typed over (L-3).
* A template's words are in the language of the person who puts it (L-4).
* With the module off, nothing of whiteboards is offered anywhere, *Contents* included (L-9).
* What is put on the board lands where the person pointed: at the click, at the drop, or beside
  what was put before, never on top of it (L-5). A comment's pin stands where the comment tool
  was clicked.
* In a page, "/" offers *Whiteboard*, and a board's address pasted on a line of its own becomes
  the live board (L-10).
* An empty board offers the templates as a sheet and three true hints: the dock's keys, "drop a
  picture or a file", "double click for a note". A double click on the empty board puts a note.
* The dock's tooltips name the tool, what it does in a few words, and its key.
* The whiteboards' home keeps *For you · All · Templates*. *Templates* shows the shipped templates
  and the workspace's own.

### 6.5 Finding

* **Find on the board** (Ctrl/⌘ + F, or its button in the bottom-right island): the field opens
  at the top centre. It searches the words on the objects — a table's cells, a connector's label,
  a frame's name and a caption included — and not the comments. The hits are counted and stepped
  through, and the board moves to each.
* **Search** finds a board by the words on it (S-22).

### 6.6 Frames pane

The frames in order, each with its picture, renamed in place, *Present from here*. The order is
changed by dragging a row, by *Move up* and *Move down* in each row's ⋯, or by Alt+↑ and Alt+↓ on
the focused row (WCAG 2.5.7).

### 6.7 Comments

As built. Added: the author rewrites a comment in place (the door exists, the screen did not offer
it).

### 6.8 Who can see this board

The board's menu holds *Who can see this*. It says, in a sentence, that the board is read by
everyone who reads its hub, and links to the hub's people. There is no sharing of a single board
(§13).

### 6.9 History

As built. Added: a version is **looked at** before it is brought back — the board draws it, read
only, with *Bring this back* and *Back to now*.

### 6.10 Devices

The table of `work-surface/README.md` §7 stays. Added on a tablet and a phone: pinch and two-finger
pan; pictures from the camera and the photos through the file chooser. A phone still offers no
export and no templates on a board.

### 6.11 Reaching everything without a mouse

Every act of the bar and the menus has a key or is in the menu that Shift+F10 opens. Alt with the
arrows resizes, Ctrl/⌘ with G groups, `]` and `[` order. A connector is drawn with *Connect to…* as
today. The map takes the arrows. The board moves so that the focused object is never under an
island. The list view reads a table as a table. No motion beyond the design system's roles;
reduced motion removes the zoom's glide.

## 7. In and out

### 7.1 Where the files are read

The server reads them. One use case converts a file a person uploaded into objects and a report;
making a board from them is the use case that exists. So the web app, REST, MCP, `hubctl` and a
rule import alike (P-08, P-18). The converters use the standard library only. No importer fetches
anything from another service (NG-phone-home).

A board that is open is drawn on by its clients. So for an open board the server converts the
file, and the client puts the objects it answers, in one step that *Undo* takes back. Pictures and
PDFs chosen in the import dialog are not sent to the conversion: the dialog hands them to the
board's own placing (§5.8), which draws a PDF's pages in the browser.

### 7.2 What is read

| Source | Becomes | Left out or approximated (always in the report) |
|---|---|---|
| The native file, version 1 and 2, with its pictures | the same board | — |
| Excalidraw file (`.excalidraw`) and its clipboard | shapes, text, lines and arrows with their ends, frames, groups, pictures, strokes | the hand-drawn look; fonts |
| draw.io file (`.drawio`, `.xml`, compressed or not) | shapes by their style, text, connectors with labels and heads, groups; one frame per page | outlines beyond §5.4 become rectangles; layers; waypoints |
| tldraw file (`.tldr`) | notes, shapes, text, arrows with their ends, frames, groups, pictures, strokes | outlines beyond §5.4; embeds |
| JSON Canvas (`.canvas`) | text cards as notes, links as web links, groups as frames, edges as connectors | files of a vault that are not in the upload |
| Outlines: Markdown list, OPML, FreeMind (`.mm`), XMind (`.xmind`) | a tree (§5.6) | icons, notes on nodes |
| Values: CSV, TSV, a spreadsheet's clipboard | a table, one note per row, or one note per cell | — |
| Plain text | one note per line | — |
| Pictures, several | pictures; on the screen placed by the board itself (§5.8) | — |
| PDF | on the screen, its pages as pictures in frames, or its card (§5.8); through every other door, its card | the words are not selectable; through the other doors the pages are left out, and the report says so |
| SVG exported by Hubtask | the board it was exported from | — |
| Another SVG | a picture | it is not made editable |

### 7.3 The import, as a person meets it

*Import…* stands in *Insert*, on *New whiteboard* and on the whiteboards' home.

1. **Where does the board come from?** Tiles for a file and for the tools people leave. A tool
   without an open file format shows the honest way: which export to take there (a PDF for the
   look, the notes as values for the words), and what arrives.
2. **The file.** Dropped or chosen. Its kind is recognised from its content.
3. **The preview.** The objects drawn small, their number by kind, and the report: *brought in*,
   *approximated*, *left out*, each with a count and a sentence. A choice where the kind asks one
   (a table, one note per row or one note per cell; a new board or this board).
4. **Done.** The board opens, fitted to what came in. The report stays in the pane until closed.

A file that holds more than a board holds is not cut: the import says the number and stops.

### 7.4 What goes out

* **Pictures in every export** (#1921). The bytes are read through the same door the board reads
  them, kept in their own encoding. A picture that cannot be read is named in a message, not
  silently replaced.
* **Options:** the whole board, the chosen frame, the selection, or every frame; scale 1, 2 or 4;
  a light, a dark or no background.
* **PDF with one page per frame.**
* **The native file with its pictures**, as one package, read back on another workspace.
* **An SVG carries the board** it was drawn from, so it can be read back.
* **Notes as values** (CSV): each note's words, colour and frame. Like the pictures, it is a
  rendering of the native export, made on the screen, so every door reads the same facts from the
  export. It names no author: the saved scene does not hold who put an object.
* **Copy as picture** to the clipboard.

## 8. Sessions

### 8.1 The session, in one place

*Session* in the top right opens the pane: timer, vote, private mode, *Bring everyone to me*. It is
offered to whoever may write the board. What runs stands in the bar at the top centre for
everyone, readers included (W-5).

### 8.2 The vote

As built. Added: **votes are shown at the end** — a switch at the start, on by default. While the
vote runs each person sees their own votes and how many people have voted; an object's vote mark
shows the person's own count. A vote is given on a chosen object with + or the bar's *Vote*, and
taken back with − or *Take back*; V stays the select tool (S-13).

### 8.3 Private mode

Whoever may write the board switches it on. From then each person's new notes show their words to
that person only; everyone else sees the note with its words covered. *Reveal* shows all at once.
It is a courtesy of the screen, not a secret: the words are in the live document every participant
holds, and the pane says so.

### 8.4 Presenting

*Present* shows the board without its chrome, frame by frame, with the arrows, the space bar and a
frame counter; Esc ends it. *Bring everyone to me* asks every participant's board to follow the
caller; each may leave by moving their board. While presenting, the pointer leaves a short trail
everyone sees.

### 8.5 The timer

As built. Added: a short sound when the time is up, which each person can mute.

## 9. Templates and administration

### 9.1 Templates

* Shipped templates are added: mind map, SWOT, lean canvas, impact and effort, customer journey,
  weekly plan, team agreement, icebreaker. With the seven of today there are fifteen.
* **A workspace keeps templates of its own.** Whoever may shape the workspace saves a board or a
  frame as a template, names it, describes it, and removes it. A template keeps everything of the
  board or frame as it stood, its words included. Everyone who makes a board finds the
  workspace's templates before the shipped ones. Whoever may not shape the workspace sees no
  *Save as template* and no way to manage templates (P-05).
* Removing a template asks first and names it (P-04). The template is then deleted at once; the
  boards made from it keep everything (D-11).
* The gallery is a choice with pictures: `ChoiceCards` gets a picture, and the exception for board
  templates in `design-system.md` goes (#1910).

### 9.2 Administration

Whiteboards have one place in the administration, on the module's own page (P-06):

| Row | What it shows |
|---|---|
| The switch | On or off at this level, and who decided where it is locked (P-07), in words, with a link to *Administration › Products*, where the switch is changed |
| History | The retention rule in force for board versions (90 days where the workspace set none), linked to its one place |
| Templates | The workspace's templates: name, who made it, when; *Remove* |
| Limits | The limits in force, as sentences: 5,000 objects, 4 MiB of saved objects and 500 files a board, and the largest file the installation accepts (64 MiB unless the operator set another) |

No new setting is added. An import is not a setting: it is an act of whoever may write the hub,
and it is recorded in the audit trail.

## 10. What an agent and a script can do

Everything of §5 is data in the scene, so every door writes it. The conversion (§7.1), the
templates and the search are use cases with all four doors. Live drawing, votes, the timer and
exported pictures stay with the screen, as today (`specification.md` §5 holds the parity table).

## 11. Architecture and performance

### 11.1 Decisions

| # | Decision | Why |
|---|---|---|
| A-1 | The board stays drawn as SVG. | A board of 5,000 objects is held to 50 frames a second by its walk (QS-32). A second renderer would be a rewrite without a measured need. |
| A-2 | The limit stays 5,000 objects. A second limit is added: the saved scene's size. The board shows both (W-14). | 5,000 is published and measured. Today the request bound refuses a full board first, without a sentence (S-15). |
| A-3 | The saved scene is limited to 4 MiB, measured as it is stored. 8 MiB is not a limit of the scene: it is the bound of the save's request, twice the scene's limit, because a request carries more than what is stored. | S-15: 5,000 ordinary notes are 0.94 MiB stored, 5,000 ordinary strokes 2.63 MiB |
| A-4 | One client saves. Among the writers present, the one with the lowest live identifier saves; the others save only when they leave with unsaved changes. The larger the scene, the longer the saver waits for a pause: 1.2 seconds up to 1 MiB, rising evenly to 10 seconds at 4 MiB, and never more than 10 seconds after the first unsaved change. | S-16. It happens in every session with more than one person. |
| A-5 | The editor is cut into a board store, one renderer per kind, one state machine per tool, and chrome from the design system. The first stage changes no behaviour and is held by the existing walks. | S-20. Twenty new capabilities do not fit one component. |
| A-6 | Order, lookup and hit-testing are kept incrementally; the changes of one frame are drawn once. | S-19 |
| A-7 | Far out, words are drawn as bars and pictures at reduced size. | It keeps a full board readable in motion with tables and formatted text. |
| A-8 | Files are converted on the server, synchronously, within bounds (§7.1). | P-08; the pattern of the plan's import. |
| A-9 | The live document's door asks the module switch. A save checks that every file it names is on the board, and places the caller's own. | S-17, S-18 |
| A-10 | The server accepts the new members before any client writes them. A save names the version of the scene its client knows. A save that does not name version 2 is refused while the board's saved scene holds anything of version 2, and the live document keeps everything (D-10). From this build on a client keeps what it does not know and draws its place. | Rule 12. Today's client drops every member it does not know when it saves, so a tab left open over an update would strip a board. |
| A-11 | No new third-party dependency. | The owner's list. PDF pages use the reader the web app ships; archives and XML use the platform and the standard library. |

### 11.2 Budgets, each proven by a test

| Budget | Value |
|---|---|
| A board of 5,000 objects with tables and formatted text opens | under 3 seconds (as UC-CNV-01 check 10) |
| Carried and zoomed | 50 frames a second or more, none of the slowest twentieth over 100 ms (as today) |
| A press finds its object | under 4 ms at 5,000 objects |
| A full board saves | one request, inside its bound |
| A file of 5,000 objects is converted | under 5 seconds on the reference machine, inside a deadline (rule 7) |
| An untrusted file | bounded by what it yields, not by what it declares (`backup-restore.md` §9); no entity is expanded; no address is fetched |

## 12. Issues taken in

| Issue | In this concept |
|---|---|
| #1919 text size | §5.2 |
| #1920 native export answers 500 | Stage F1, with an integration test against the real audit sink |
| #1921 pictures missing in exports | §7.4 |
| #1922 a board from another tool | §7 |
| #1910 the template gallery | §9.1 |
| #1905 an erasure may remove a file a board still shows | Proposed to be taken in: one query, test first; it makes an erasure remove less. It is on the owner's list (D-6) |
| #1897 a device's copy after access is revoked | Not taken in: it changes the replica's stored format for every product (D-7) |
| #1810 a move made offline | Not taken in: it changes the sync protocol for pages, boards and collections (D-7) |

## 13. What stays out, and why

| Left out | Why |
|---|---|
| Visitors by a link, sharing one board | It is a new door into a workspace; it needs its own concept on identity and authorisation (P-02) |
| An importer that reads another service through its API | It calls a service the operator did not choose (NG-phone-home) and needs an application registered there |
| Reading other vendors' closed backup files | Undocumented formats whose terms forbid reading them |
| Rebuilding objects from another tool's PDF | It is fragile by the vendors' own account; the PDF arrives as pictures |
| A diagram from text (Mermaid and others) | It needs a graph layout beyond a tree |
| AI: clustering, summaries, generation | P-14; a concept of its own once the board is whole |
| Outlines for BPMN, UML, entity relations, networks; icon sets | Libraries of their own; the twenty outlines carry flowcharts |
| A live view of entries on a board (a query as a frame) | P-19 asks for it; it is the view block in a new frame and deserves its own cut |
| Columns that set a status; arrows that draw existing dependencies | The same |
| Reactions, polls, breakout areas, music | Not asked for by the findings |
| Cropping a picture, opacity, a free colour | Rule 15 for colour; the rest later |
| More than 5,000 objects | A-2 |
| Comparing two versions | UC-CNV-06 keeps its end |

## 14. Use cases

The owner's word on this concept decides the changes below (`AGENTS.md`, concept mode); D-1 asks
for it. The texts are in [`specification.md`](./specification.md) §9. Each change is marked
*decision* (released with D-1) or *correction* (a wrong statement made right, with the reason).

| Use case | Change | Mark |
|---|---|---|
| UC-CNV-01 | Check 11 replaced: the dock's groups and keys, the zoom, fit, find, group and order keys, Shift+F10, *Help and shortcuts* lists every one | decision |
| UC-CNV-01 | New checks 15–25: rotation; line and fill; the twenty outlines; tables; text size, alignment and formatting; nothing cut; the selection box; touch; find on the board; how full a board is and the size refusal; search by the words on a board | decision |
| UC-CNV-01 | New check 26: with the module off nothing of whiteboards is offered, and the live document is refused too | decision |
| UC-CNV-01 | New check 27: a save that does not name the scene's version is refused once the board holds new content (D-10) | decision |
| UC-CNV-01 | *Where it ends* gains a bullet: the limits are 5,000 objects, 4 MiB of objects and 500 files; past them the change is refused, nothing is cut | decision |
| UC-CNV-02 | New checks 10–13: a page and a board as a card; an address pasted; several entries at once; *Make it a dependency* | decision |
| UC-CNV-02 | *Where it ends*, third bullet rewritten: a connector between two cards stays a line, and *Make it a dependency* links the entries | decision |
| UC-CNV-03 | Check 1 rewritten: the native file is version 2, and version 1 is read as before | decision |
| UC-CNV-03 | Check 6 reworded: the block is an image of a link to the address `hubtask:whiteboard/<id>`, not the address on a line of its own | correction: the check names a grammar the page editor does not have (`packages/editor/src/markdown.ts:9-11`); what a person sees is unchanged |
| UC-CNV-03 | New checks 7–13: pictures in every export; the options; a page per frame; the native file with its pictures; the SVG read back; notes as values; the native export answers and is recorded (#1920) | decision |
| UC-CNV-03 | *Where it ends*, first bullet replaced: a PDF's pages are pictures; "no import of other tools' boards … and no CSV of notes" is gone | decision |
| UC-CNV-04 | New checks 8–14: align and distribute with equal gaps; the object's menu; *Tidy as tree* and the tree keys; frames carry their content; locked means locked; the eight new templates; the workspace's templates first | decision |
| UC-CNV-04 | *Where it ends*: "tables, mind-map nodes with automatic layout" and "no template a workspace makes and governs itself" are gone; the first bullet is replaced by "no shape libraries, icon sets or diagram types beyond the twenty outlines" | decision |
| UC-CNV-05 | New checks 6–10: votes shown at the end; private mode; presenting; *Bring everyone to me*; the timer's sound | decision |
| UC-CNV-05 | *Where it ends*, first bullet replaced: no visitors by link, reactions or polls; private mode is a courtesy of the screen | decision |
| UC-CNV-06 | New check 6: a version is looked at before it is brought back | decision |
| UC-CNV-08 | New checks 5–8: drop, paste and several files; proportions; a PDF as its pages; a save places the saver's own files | decision |
| UC-CNV-08 | *Where it ends*, third bullet replaced: a picture the page may not read back is named in the export's message | decision |
| UC-CNV-09 | New check 8: the author rewrites a comment on the screen | decision |
| UC-CNV-11 (new) | Bring a board in from a file: §7 | decision |
| UC-CNV-12 (new) | Keep the workspace's templates: §9.1 | decision |

## 15. Decisions for the owner

| # | Question | Proposal |
|---|---|---|
| D-1 | Are the use-case changes of §14 released with the concept? | Yes |
| D-2 | Dragging on the empty board draws a selection box instead of moving the board (W-11). | Yes; it is what every board people come from does |
| D-3 | While typing, Tab puts a *connected* child instead of an unconnected neighbour (§5.6). | Yes |
| D-4 | The limit stays 5,000 objects; a size limit of the saved scene is added (A-2). | Yes |
| D-5 | Private mode is a courtesy of the screen and says so (§8.3). | Yes |
| D-6 | #1905 is fixed on this branch. | Yes |
| D-7 | #1897 and #1810 stay out and are built as tasks of their own. | Yes |
| D-8 | What §13 leaves out. | As listed |
| D-9 | No AI on the board in this concept. | Yes |
| D-10 | A save through the API that does not name the scene version it knows is refused once a board holds new content; older scripts get a clear refusal instead of silently stripping the board. A script written before this build keeps saving every board whose saved scene holds nothing of version 2; on any other board its save is refused with `whiteboards.scene_version_old` (409) and stores nothing, until it sends `scene_version: 2` with the members it read (`specification.md` §2.10). | Yes. The alternative is that the server carries forward the members a save leaves out. It is not proposed: absence would have to mean "unknown" for new members only, every save would need a merge per object, and a card's target kind would need a rule of its own — while the refusal is one comparison and loses nothing, because the live document holds the drawing |
| D-11 | Removing a workspace template deletes it at once, after a confirmation that names it (P-04); the board it was made from, and every board made from it, are untouched. | Yes, as entry templates are removed today: no trash, deleted at once with a journal entry and a tombstone, or kept unreadable under a legal hold until the hold ends (`core/application/service/work/ChangeTemplate.go:73-93`, `docs/architecture/data-retention.md:118-121`) |

## 16. Every scene

The mockups are the specification of how the board looks (`docs/backlog/README.md`, "A concept
built whole"). Each scene is drawn at 1440 px; a scene whose arrangement changes is drawn at 820
and 390 px too.

| Scene | Shows | Concept |
|---|---|---|
| `board` | The whole surface with every kind of object | §6.1 |
| `dock` | The dock, the outline popover, *Insert*, a tooltip | §6.1, §5.4 |
| `select` | The selection box, the handles, the bar for every kind of §6.3 | §6.2, §6.3 |
| `text` | Editing in place, the sizes, the formats, a note that grew | §5.2 |
| `connect` | Handles on a chosen object, sides, heads, a label, a line with free ends, the menu on the empty board | §5.3 |
| `table` | A table, its cells, its edges, the paste menu | §5.5 |
| `tree` | Tab and Ctrl/⌘ + Enter, *Tidy as tree* in three directions | §5.6 |
| `frames` | A frame dragged with its content, the frames pane | §5.7, §6.6 |
| `media` | Dropping files, pictures in proportion, a PDF as its pages | §5.8 |
| `arrange` | The selection box being drawn, align, distribute, equal gaps, the object's menu | §6.2 |
| `find` | Find on the board | §6.5 |
| `import` | The four steps of §7.3, with a report | §7.3 |
| `export` | The export pane with its options, the message for a picture that could not be read | §7.4 |
| `session` | The pane, the bar, a vote shown at the end, private mode covered and revealed | §8 |
| `present` | Presenting, *Bring everyone to me* | §8.4 |
| `comments` | Pins, the pane, a comment rewritten | §6.7 |
| `history` | A version looked at | §6.9 |
| `cards` | Entry, page and board cards, several entries, *Task from it*, *Make it a dependency* | §5.9 |
| `templates` | The gallery, *Save as template* | §9.1 |
| `admin` | The module's page in the administration | §9.2 |
| `home` | The whiteboards' home, *For you* and *Templates* | §6.4 |
| `empty` | A new board | §6.4 |
| `states` | Read only, locked objects, offline with unsent changes, nearly full, a refused save | W-10, W-14 |
| `embed` | A board in a page | §5.8 |
| `keys` | The board's part of *Help and shortcuts* | W-12 |
| `dark` | The surface in the dark theme | — |
| `pens` | The pen chosen with its options open, the two panels, the line while drawing and let go, Shift and the eraser's ring, the phone's sheet | §18.3 |
| `penbar` | The bar at a pen's stroke and at a marker's stroke | §18.3 |
| `background` | Dots, lines and none; three zoom levels; the board menu with *Background*, *Snap to the grid* and *Focus*; a reader's menu | §18.3 |
| `focus` | The board before Focus and in it, on a phone too | §18.3 |
| `colour` | The menu's row *Background …* and its panel with *Colour* and *Pattern*; each colour in light and in dark; a reader; the row while a version is looked at, while the board connects and offline; the phone's sheet | §19.3 |
| `plate` | Dark line art in dark and light line art in light, each on its plate, a photo untouched, the same pictures in the other light without a plate; an export on *Dark* and on *None*; a coloured board | §19.3 |

## 17. Before the build

The cut checklist of `docs/backlog/README.md` (items 1–7, 9, 10) is run in
[`build-plan.md`](./build-plan.md) §1, with what is open. The order of the build is there too:
the inventory and the captures of today; the foundation (the three repairs, the design-system
blocks, the scene's new members on the server, the editor cut apart); then the families of §5 to
§9, each built whole and reviewed by an agent that did not build it; a coherence pass; the
presentation to the owner in the app running locally.

## 18. Feedback round 1 — pen and marker, the background, Focus

The owner walked the demo and asked for a concept round on three topics (findings F7, F8 and F9,
`build-plan.md`, "Feedback round 1"). The proposal with its eighteen choices was released on
2026-12-09 as proposed: D-44 to D-61 in [`decisions.md`](./decisions.md). The build-ready text is
`specification.md` §13 (the server's part of the background) and `specification-client.md` §17;
the steps are K1 to K3 in `build-plan.md`. Every statement below about today was checked in the
code at `38aba5cb6` (premises KP-1 to KP-24 in `build-plan.md`).

### 18.1 What was there before the round

The state read at `38aba5cb6`, before the round was built; the build changed each point below.

* **Pen and marker.** The dock's draw group holds the pen (P), the marker (M) and the eraser (E);
  all three stay chosen after use. Nothing is chosen before drawing: the pen draws in ink, the
  marker in amber at 40 % see-through, both at the medium width. Colour, width and the pen's style
  are changed afterwards, in the bar at the chosen stroke. The marker has no style (D-61).
* **The line in progress** is a polyline through the raw points, in ink, at the pen's base width,
  not smoothed. The marker's is see-through but grey-black, and turns amber when let go.
* **Capture.** One point is read per pointer event; the browser's in-between points are not asked
  for. A stroke is thinned (tolerance 1.5 board units) and drawn as curves through the midpoints
  when it is stored; a line of more than 1,000 points becomes several strokes.
* **The eraser** takes off unlocked strokes in view as soon as it touches them, at each move. Its
  reach adds half the pen's base width, not the stroke's own width, so a thick line is hard to
  erase at its edge. Its removals merge into one undo step only when they come less than half a
  second apart. It says nothing.
* **Pen devices.** A pen draws while select or the hand is chosen; under another tool it uses that
  tool. Nothing rejects a palm, and a pen's eraser end does nothing of its own.
* **The background.** Every board shows dots every 20 board units in the border colour at 60 %.
  *Show the grid* in the board menu draws them fully and snaps placing, moving and sizing to the
  20-unit step. It is forgotten at a reload, has no key, and is offered to a reader too. Exports
  draw no dots; presenting draws them.
* **The frame.** Presenting asks full screen for the board's element and hides the tools. The
  sidebar folds to a rail (Ctrl or ⌘ with [); the app bar always stays. On a phone the bottom bar
  is hidden on a board; the top bar holds the title and the board menu. Nothing else asks for full
  screen.

### 18.2 The model

* **A pen's options** are colour (ink or one of the ten label colours), width (thin, medium,
  thick) and, for the pen, style (solid, dashed, dotted). They are a preference of the device, one
  set per pen, and never reach the server (D-47). A stroke keeps exactly the members it stores
  today; nothing is added to a stroke, the scene or the native file.
* **The marker's look** is the deep tone of its colour at one fixed see-through, a design token
  (D-45).
* **The board's background** is a member of the board, beside its title: `DOTS` (the default),
  `LINES` or `NONE` (D-51, D-52). It is the same for everyone. Whoever may write the board changes
  it; it travels live and offline in the board's live document and is stored with the board
  (§18.6).
* **Snap to the grid** is a preference of the person's device, one switch for every board (D-54).
* **Focus** is a state of one browser tab while one board is open. It is never stored (D-59).

### 18.3 What a person sees

* **Pen and marker.** A second press of the chosen pen opens its options at the pen: *Colour*,
  *Width* and, for the pen, *Style*. The dock shows each pen's colour as a dot on its button; the
  tooltip says the colour and width in words and that a second press opens the options. The line
  in progress is drawn as it will be stored. With Shift held the line is straight, in steps of
  15°. The eraser shows its reach as a ring; what it touches goes faint and is taken off when the
  press ends, as one undo step, and the board says how many drawings were erased. A pen's eraser
  end erases. While a pen touches the screen, fingers are ignored. On a phone the chosen pen
  stands in the dock beside select, and its options open as a sheet.
* **The background.** The board menu holds *Background* with *Dots*, *Lines* and *None* for
  whoever may write the board, and *Snap to the grid* with its key Ctrl or ⌘ with '. Both replace
  *Show the grid*. A reader sees the pattern and neither item. The pattern thins out far out (only
  every fifth step is drawn when a step is under 10 screen pixels), follows light and dark, is
  stronger under more contrast, is not drawn under forced colours, is hidden while presenting and
  is never exported.
* **Focus.** A button at the end of the top-right island, the board menu's *Focus* and Ctrl or ⌘
  with . hide the app bar and the sidebar and ask the browser for full screen. Every tool of the
  board stays. The same button (*Leave focus*), the key, the menu and the browser's Esc leave it;
  a reload and leaving the board end it. On a phone Focus hides the top bar, and a small island at
  the top start holds *Leave focus*, the title and the board menu.

The scenes are `pens`, `penbar`, `background` and `focus` (§16).

### 18.4 Use cases

The owner's release of this proposal decides the new checks; the pull request names each
`decision #<issue>`, the issue opened at the release.

| Use case | Change | Mark |
|---|---|---|
| UC-CNV-01 | New check 28: a pen's options chosen before drawing, kept per pen on the device | decision |
| UC-CNV-01 | New check 29: the line in progress drawn as it is stored | decision |
| UC-CNV-01 | New check 30: Shift draws a straight line in steps of 15° | decision |
| UC-CNV-01 | New check 31: the eraser's ring and reach, one undo step a press, its count said, a pen's eraser end | decision |
| UC-CNV-01 | New check 32: the board's background, set by whoever may write it, seen by everyone | decision |
| UC-CNV-01 | New check 33: snap to the grid per person and device, with its key, kept over a reload | decision |
| UC-CNV-01 | New check 34: Focus, its ways in and out, and its end on reload and on leaving the board | decision |
| UC-CNV-03 | New check 14: no picture of a board draws its background | decision |

No existing check changes its meaning in this round. Check 16 changed with F6 (D-61). UC-CNV-05
check 8 (presenting) stays as it is.

### 18.5 Where it ends

* No partial eraser that cuts a line; the eraser takes whole strokes.
* No variable width from speed or pressure (D-49); it waits for a width per point on a stroke.
* No laser pointer (D-50); it comes as a tool of presenting.
* No shape recognition and no lasso.
* No saved pen presets, no free colour, no opacity slider, no fourth width (D-46).
* No pattern beyond dots, lines and none (D-52); no grid size to type. The board's colour is §19
  (D-78 replaces D-53).
* No second level of Focus that also hides the islands (D-58); Focus is not remembered (D-59).
* No menu on the empty board (D-55).

### 18.6 Design brief — the board's background

Structural: a migration on an existing table (`whiteboard`) and a contract change to an existing
operation (`updateWhiteboard`, and the board's read).

1. **What changes for a person.** UC-CNV-01 check 32 becomes true: whoever may write the board
   sets dots, lines or none; everyone who opens it or has it open sees it; a reader sees it and is
   not offered the choice; reading the board back answers `background`. UC-CNV-03 check 14 holds
   that no picture draws it.
2. **The impact map** (`engineering-guidelines.md` §2).
   1. touched: the whiteboard context, the aggregate `Board`.
   2. touched: UC-CNV-01 check 32, UC-CNV-03 check 14.
   3. touched: `Whiteboard` gains `background` (answered always), `WhiteboardChange` gains an
      optional `background`; the enumeration `DOTS`, `LINES`, `NONE`; the refusal
      `whiteboards.background_invalid`. Additive; no ADR.
   4. touched: the change log's `whiteboard` upsert carries the member; no new event.
   5. not touched: a change is a write of the board, `WRITE_ITEMS` at the hub, as the title.
   6. touched: one message code, translated in both locales.
   7. not touched: a column on a table already under row-level security.
   8. not touched: no automation reads or sets a background.
   9. touched: `0474_whiteboard_background.sql`, a column with a constant default and no check,
      expand only (rule 12); the domain's `ParseBackground` holds the value to the three.
   10. touched: the tests of `specification.md` §13.7 and `specification-client.md` §17.6.
   11. not touched: three known values; no new input reaches SQL text.
   12. not touched: no new dependency; a refused background save leaves the board as it was.
   13. not touched: a board setting is no personal data.
   14. not touched: the board's update is audited as today.
   15. touched: the live document gains the map `board` with the key `background`; of two changes
       made at once one wins, the same on every device, as for any member of the live document
       (`offline-sync.md` §13). The existing saver saves it with the objects.
   16. touched: the web app; the API gets the field through the contract, the MCP door through the
       use case's descriptor, whose `Input` gains `background`.
   17. not touched.
3. **The precedent.** The title: `whiteboard.title`, `updateWhiteboard`, `Board.Changed`
   (`core/domain/model/whiteboard/Board.go:126-140`). Board state in the live document: the
   session's map `facilitation` (`packages/whiteboard/src/facilitation.ts:69`).
4. **The alternative not taken.** The background written by its own request only, as the title is.
   A title reaches another person's open board only when it is read again
   (`apps/webapp/src/lib/data/live.ts:122-133`), and a board's request is not queued offline
   (`apps/webapp/src/lib/data/replica.ts`, `mutationFor`): the background would neither travel live
   nor be set offline, which the released proposal says it does. Not taken either: a save of the
   background of its own beside the objects' saver, with the saved value and version kept in the
   map. It answers concurrency that does not occur in practical use, and the owner's word is to
   build nothing against such problems.
5. **What is unknown, and what is accepted.** The map `board` holds the key `background` only; the
   existing saver adds it to its key and to its save's body when the map holds one, and observes
   the map, so that a change of background alone is saved. The board draws the map's value, else the
   read's, else `DOTS`. Accepted and so written: during a rolling update an older server instance
   refuses a save that names the member (`usecase.field_unknown`, `presentation/rest/Door.go`); the
   saver schedules no retry, so the next save comes with the next change, a change of who is on the
   board, a reconnection, *Try again* or leaving the board, the objects' save waiting along. A
   background set through the API or the MCP door holds only on a board whose live document never
   had one chosen: the live document is kept on the server, its map keeps a background chosen in
   the app, the board draws the map's value before the read's, and the next writer's save sends it
   back. A background
   change makes a rename elsewhere meet a version conflict, as a save of the objects does today; a
   background not yet saved is not copied, as objects are not. A background change makes no version
   (`specification.md` §13.6). Whether the Fullscreen API answers in the walks' headless Chromium:
   the first K3 walk finds out before the rest is built on it.
6. **The order of the build.** Contract and migration with `make generate`; the domain member and
   its parse; the queries and the repository; the use case's change, its descriptor and the copy;
   the server's tests; then the client: the live map, the saver's key and body, the canvas's
   patterns, the board menu, snap and its key.

## 19. Feedback round 2 — the board's colour and pictures in either light

The owner asked where the board's colour is changed (finding F11), and then for a study of one
board that people see in light and in dark (F12). On 2026-12-14 the owner chose the study's first
option "as proposed": D-62 to D-82 in [`decisions.md`](./decisions.md), with the orchestrator's
reading that the colour is part of it, which the owner may overrule. The build-ready text is
`specification.md` §14 (the server's part of the colour) and `specification-client.md` §18; the
packages are A (the plate) and B (the colour) in `build-plan.md`, "Feedback round 2". Every
statement below about today was checked in the code at `84fa0e14f` (premises FP-1 to FP-22 in
`build-plan.md`).

### 19.1 What was there before the round

The state read at `84fa0e14f`, before the round is built.

* **Colours on the board are names.** Ink stores no colour and is drawn in each person's
  `text.primary`; pens, notes, shapes, connectors and frames store one of ten label names, drawn in
  the light or dark value of each person's appearance. The importer maps every colour to a name or
  to ink (`infrastructure/boardfile/Colour.go`). Nobody's appearance is stored.
* **Pictures keep their own pixels.** A PNG, GIF, WebP or SVG with see-through areas is drawn as
  it is, with nothing behind it (`render/Picture.svelte`). Dark line art on the dark board measures
  1.18 : 1, light line art on the light board 1.08 : 1. An imported board brings its pictures as
  pictures.
* **The canvas** is `bg.canvas` in both themes (`BoardCanvas.svelte`, `.stage`). Three things on
  the board are painted in it too: a frame's field, a connector's label pill and the veil round a
  presented frame. The pattern is chosen in the board menu's group *Background* with three radio
  rows (D-55); there is no colour (D-53).
* **Exports** draw on `bg.surface` of the light or dark values, or on nothing (*None*); pictures
  as they are; never the pattern.

### 19.2 The model

* **Colours stay names** that each person sees in their own light or dark tone (D-75). The
  appearance stays the device's: System, Light or Dark (D-79).
* **The plate** is drawn, for one person, behind a picture with see-through areas whose drawn
  pixels average under 3:1 against the board that person sees: a rectangle of the picture's box
  in the other light, the token `board.picture-plate` (D-76). It is decided per picture and per
  person, from the picture's pixels read once on the device, and stored nowhere. An export draws it
  by the same rule against its own background (D-77); a transparent export draws none (D-81).
* **The board's colour** is a member of the board beside its background: `background_color`,
  `DEFAULT` (the default), `AMBER`, `BLUE`, `GREEN` or `VIOLET` (D-62, D-66, D-67). It is the same
  for everyone; each person sees its light or dark tone (D-63, D-64). Whoever may write the board
  changes it; it travels live and offline in the live document's map `board` and is stored with
  the board (§19.6).

### 19.3 What a person sees

* **The plate.** On the dark board, dark line art stands on a light plate of its own box; on the
  light board, light line art stands on a dark one. Each person sees the plate only where they
  would otherwise lose the picture: the same picture has no plate for a person in the other light.
  A photo, an opaque picture and a picture that stands out stay as placed. A picture that has not
  loaded, or whose pixels cannot be read, has no plate and looks as it does today.
* **The board's colour.** The board menu holds one row, *Background …*, for whoever may write the
  board, with the board's colour and pattern as its value (*Amber · Lines*). It opens a panel at the
  menu's button — on a phone a sheet — with *Colour* (five swatches, each named) and *Pattern*
  (*Dots*, *Lines*, *None*). A choice shows at once for everyone who has the board open. A reader
  sees the colour and has no row. In the dark theme each colour is a dark tone of its hue.
  Presenting keeps the colour; an embedded board draws it; thumbnails, the minimap and the frames
  pane do not. Under forced colours the board takes the system's colours. An export on *Light* or
  *Dark* of a board whose colour is not *Default* is drawn on that colour's tone of that light, and
  a frame's field in it too; a *Default* board's export is drawn on the light or dark surface, as
  before the round.

The scenes are `colour` and `plate` (§16).

### 19.4 Use cases

The owner's choice of 2026-12-14 decides the new and changed checks; the pull request names each
`decision #<issue>`, the issue opened at the release.

| Use case | Change | Mark |
|---|---|---|
| UC-CNV-08 | New check 9: a see-through picture that would vanish for a person stands on a plate for that person; a photo stays as placed; no picture's colours change | decision |
| UC-CNV-01 | New check 35: what one person draws, writes or colours is visible to everyone in either appearance; ink, pen strokes and words are measured at 4.5:1 or more against the board, note fills and the marker are not (they are below that by design) | decision |
| UC-CNV-01 | New check 36: the board's colour, set by whoever may write it under *Background …*, seen by everyone in their own tone | decision |
| UC-CNV-03 | Check 14 changed: no picture draws the pattern; one on *Light* or *Dark* of a board whose colour is not *Default* is drawn on that colour's tone of that light, a *Default* board's on the light or dark surface | decision |
| UC-CNV-03 | New check 15: an export on *Light* or *Dark* draws a plate behind each picture by the board's rule, measured against the export's background; *None* draws none | decision |

Both drafts named their check of UC-CNV-01 "35"; the plate's study is built first, so its check is
35 and the colour's 36 (a correction of a number, choice FC-1). UC-CNV-01 check 32 keeps its words:
*Background …* is in the board menu.

### 19.5 Where it ends

* No free colour, no white or black board, no brand colour (D-62); no colour per person or device
  (D-51, D-66).
* No personal light or dark per board (D-79) and no appearance chosen per board.
* No plate choice per picture (D-82); no picture's pixels changed, inverted or dimmed.
* The colour is not drawn on thumbnails, the minimap or the frames pane (D-72), and not carried by
  a template, a version or the native file (D-74).
* No outline round a note of the board's colour (D-65).
* No floor that re-maps colours at run time (D-80); an export on *None* stays as it is (D-81).

### 19.6 Design brief — the board's colour

Structural: a migration on an existing table (`whiteboard`) and a contract change to an existing
operation (`updateWhiteboard`, and the board's read). The plate is not structural: no migration,
no contract, no port; its brief is not needed.

1. **What changes for a person.** UC-CNV-01 check 36 becomes true; UC-CNV-03 check 14 changes:
   an export on *Light* or *Dark* of a board whose colour is not *Default* is drawn on that colour's
   tone of that light; a *Default* board's export is drawn on the light or dark surface as before.
2. **The impact map** (`engineering-guidelines.md` §2).
   1. touched: the whiteboard context, the aggregate `Board`.
   2. touched: UC-CNV-01 check 36, UC-CNV-03 check 14.
   3. touched: `Whiteboard` gains `background_color` (answered always), `WhiteboardChange` gains an
      optional `background_color`; the enumeration `DEFAULT`, `AMBER`, `BLUE`, `GREEN`, `VIOLET`;
      the refusal `whiteboards.background_color_invalid`. Additive; no ADR.
   4. touched: the change log's `whiteboard` upsert carries the member; no new event.
   5. not touched: a change is a write of the board, `WRITE_ITEMS` at the hub, as the background.
   6. touched: one message code, in both locales.
   7. not touched: a column on a table already under row-level security.
   8. not touched: no automation reads or sets the colour.
   9. touched: `0475_whiteboard_background_color.sql`, a column with a constant default and no
      check, expand only (rule 12); the domain's `ParseBackgroundColor` holds the five values.
   10. touched: the tests of `specification.md` §14.7 and `specification-client.md` §18.5.
   11. not touched: five known values; no new input reaches SQL text.
   12. not touched: no new dependency; a refused save leaves the board as it was.
   13. not touched: a board setting is no personal data.
   14. not touched: the board's update is audited as today.
   15. touched: the live document's map `board` gains the key `background_color`; of two changes
       made at once one wins, the same on every device (`offline-sync.md` §13). The existing saver
       saves it with the objects and the background.
   16. touched: the web app; the API gets the field through the contract, `hubctl` from the
       contract, the MCP door through the use case's descriptor, whose `Input` gains
       `background_color`.
   17. not touched.
3. **The precedent.** The background of feedback round 1: `whiteboard.background`, migration
   0474, `ParseBackground` and `Change.Background` (`core/domain/model/whiteboard/Board.go:121-175`),
   the descriptor's input (`core/application/service/whiteboard/Boards.go:483-513`), the map `board`
   (`packages/whiteboard/src/background.ts`), the saver's key and body
   (`apps/webapp/src/lib/data/whiteboards.ts:23`).
4. **The alternative not taken.** New values of `background` that carry the colour (D-66): fifteen
   values, and an older client meets values its enumeration does not hold. Not taken either: the
   column added to migration 0474 (D-68), which a database that ran 0474 never gets.
5. **What is unknown, and what is accepted.** As for the background (§18.6 item 5): during a
   rolling update an older server instance refuses a save that names `background_color`
   (`usecase.field_unknown`), and the next save comes with the next change; a colour set through the
   API or the MCP door holds only on a board whose live document never had one chosen in the app.
   Whether anything inside the stage other than the frame's field, the label pill and the veil
   reads `--bg-canvas` was checked: the frames pane's pictures and the import preview read it, and
   neither may take the colour, so the colour is set on the board's SVG and the stage's own
   background, not on the stage's whole subtree (`specification-client.md` §18.2).
6. **The order of the build.** Tokens; contract and migration with `make generate`; the domain
   member and its parse; the queries and the repository; the use case's change, its descriptor and
   the copy; the server's tests; then the client: the live map's key, the saver's key and body, the
   stage, the panel, the embed and the exports.
