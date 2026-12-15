# Live walk of the Whiteboard product — 2026-11-28

Everything below was seen in the running app (Playwright, real headless Chromium 1440×900 unless
stated) or measured in the DOM / network / server log. Opinions are marked **Opinion**.
Folder: this file's folder. Scripts in `walk/` (w01…w19, `lib.mjs`), PNGs in `shots/`, exported
files in `exports/`, test uploads in `files/`, raw script output in `w*.log`, the seed summary in
`seed.log`, the server's export error lines in `server-export-errors.log`.

## How the stack ran

- Command: `make dev` from the worktree root (scripts/dev.sh). 51 s wall time end to end; the
  pinned `pgvector/pgvector:0.8.7-pg16` image was already local, so no pull was needed.
  It starts: Compose project `hubtask-make-dev` (Postgres on 127.0.0.1:55433, own volume), the
  server binary on 127.0.0.1:18080 (ops 19090), the demo seed, and the Vite dev server on 15173.
- Web app: **http://nordlicht.localhost:15173/** (operator: http://demo.localhost:15173/).
- Users (seed): owner `owner@nordlicht.example.org` (shown as "Jana Krüger", JK), member
  `amelia.hughes@nordlicht.example.org`, viewer `clara.neumann@nordlicht.example.org`, plus the rest
  listed in docs/evidence/README.md. One password for all demo people, generated per `make dev` run
  and printed once at its end; this run's was `OI4QdWVkC1w96gvvDa` — **now invalid**, because the
  stack was torn down. A new `make dev` prints a new one.
- Seed content (seed.log): 12 hubs, 3 whiteboards (Retro Sprint 23 — 14 objects, Anmeldefluss mit
  Passkey — 7, Brainstorming IT-Expo Köln — 6), pages, entries, etc.
- Stopped with `make dev-down`: server PID 63588 and Vite PID 69158 are gone, the Compose project
  and its volume are removed, `.dev/` deleted. Nothing I started still runs. No tracked file
  changed. (`git status` shows an untracked `docs/backlog/whiteboard/` that I did not create.)
- Note: this is the Vite dev server, not the web app embedded in the server binary (different CSP
  and build). Anything CSP- or bundle-dependent was not tested.

## The three reported bugs

**(a) Resizing a text element does not change the text size — reproduced.**
TEXT "A plain text element" at 96 % zoom. Measured before: font-size 14px, rendered text box
123×18 px. Dragged the corner handle +250/+120 px: the selection handles moved out to a box ~5×
larger, the text stayed 14px / 123×18 (shots 056, 057). Then Size → Large and Size → Small from the
bar: the size button changes its letter (L), the text stays 14px / 123×18 (058). A sticky resized
the same way grew from 154 to 269 px wide, its text stayed 14px (059) — words never scale with any
object. A selected TEXT element has no outline, only the four dots and the corner square floating
around an empty area (057).

**(b) Native export ("Hubtask file") fails — reproduced.**
Board menu ⋯ → Export → "Hubtask file": `POST /api/v1/whiteboards/{id}:export` → **HTTP 500**,
body `{"code":"internal","title":"internal","status":500,...}`. The person sees a red toast
"Something went wrong on our side. Reference: 2418adf690fd7e24763d7f0050e9bba4"; no file is
saved. Server log for that request: `use_case":"ExportWhiteboard" … "error":"INTERNAL: internal
(postgres.no_transaction_in_context)"`. Because of this, import-from-file could not be tried with a
real native file either.

**(c) Picture missing from PNG/SVG/PDF export — NOT reproduced in this walk.**
A 640×400 PNG uploaded via Insert → "Picture or file" appeared on the board, and it is present in
all three exports (exports/board-export.png, .svg with one `<image href="data:image/png;base64…">`,
.pdf page 1 rendered to board-export-pdf-page1.png). Each export re-fetched
`/media/{id}:content?token=…` (200). Not tried: JPEG/GIF/WebP/SVG pictures, a picture dropped or
pasted instead of inserted, a large picture, the embedded production build (CSP), Firefox/Safari.
What the exports *do* lose compared with the screen (seen in the files): the PDF file card's first
page preview and "PDF" mark (export shows an empty white card with the file name), the sticky makers'
names ("Jana"), the highlighter colour (screen grey-brown, export pale beige), the frame (solid on
screen, dashed in export); stacking order differs (on screen the frame covers notes, in the export
the notes are on top).

## Screenshot index (shots/)

Shell and home
- 001 Today page after sign-in, sidebar with PRODUCTS (Whiteboards among 9) and HUBS.
- 002 Whiteboards product home, "For you" tab, with the product tour bubble "Step 1 of 3 — Start here".
- 003 Same, tour step 1 close-up state.
- 004 / 005 Pressing the tour's "Next" jumps to Administration → Modules; no step 2/3 bubble is visible there (checked again after 5 s).
- 006 Home again: the tour bubble returns (it showed on every visit until "Got it" was pressed).
- 007 "More ways: New whiteboard" split menu on the home: a list of 12 hubs to create in.
- 008 "New whiteboard" pressed: board created at once ("Unbenanntes Whiteboard") with the "What do you start with?" template dialog; the tour bubble still floats over it top-left.
- 009 Home after "Got it"; 010 "All" tab (recent boards + "In your hubs" with "10 open", "7 open"… counts); 011 "Templates" tab (8 templates).
- 012 Hub Produktentwicklung overview; 013 hub "All contents" (pages and boards mixed); 014 `/hubs/:id/whiteboards` → redirects to Contents filtered "Show: Whiteboards".
- 015 Global "Create" dialog in a hub: only Entry and Log time, plus From template / Import — no whiteboard.
- 016 Hub settings (General).

Board (Retro Sprint 23, seeded)
- 017 Board opened: title island (back, name, star, ✓ status, Surface/List, ⋯), people island (Moderate, comments 1, history), undo/redo, dock, zoom island (Frame, −, 87 %, +, fit, map).
- 018–022 Dock with Sticky, Shape (with the shape fan: Rectangle, Rounded, Ellipse, Decision, Data, Triangle — words only), Pen, Comment, Select active (bottom crop).
- 023 Insert menu: Web link, Picture or file, Put an entry on the board, Put a template on the board…
- 024 Title ⋯ menu: Put a template…, Frames, Pointing here, Export, Show the grid, Rename, Put in the trash.
- 025 Sticky selected: bar with 10 colour swatches, size "T M", arrow, comment, lock, "Task from it", ⋯; four edge dots, corner square, "+" neighbour button. The bar covers the frame title "Was lief gut".
- 026 Size menu (Small/Medium/Large); 027 ⋯ menu (Edit the words, Connect to, Add to the selection, Duplicate, To the front, To the back, Take off).
- 028 "Task from it" popover: collection select and the entry-type radio row run far beyond the popover's right edge, off screen (22 types, German names, "Lieferergebnis" twice).
- 029 Right click on a sticky: no context menu (0 menus).
- 030 / 031 Two stickies shift-selected: bar "Several chosen · 2", align top, arrange grid, "2 tasks"; ⋯ adds Group.
- 032 Frames sheet (3 frames with counts); 033 Comments sheet (one thread by Sofia Rossi; composer says "Pinned to the chosen object (Frame)"); 034 "Voting, timer and who is here" sheet; 035 History sheet (one version).
- 036 List mode: notes grouped by frame, "Outside a frame" rows wider than the others; the first heading sits right under the title island; zoom island still shown in list mode.

Templates and a new board
- 037 Template dialog on a new board.
- 038 Blank: "An empty board — N Sticky note · Double click Note at the spot · Space hold to move" + "Put a template on the board…".
- 039–045 Each template applied: Start/stop/continue (6 objects), Liked/learned/lacked/longed (8), Mad/sad/glad (6), Kanban sketch (3), Brainstorm (13), Flowchart (12), User story map (8). After applying, every placed object stays selected and the selection bar is pushed below, overlapping the dock at the bottom edge (043, 045). Board titles become German ("Brainstorming", "User-Story-Map", "Start, Stop, Weiter", "Kanban-Skizze") while the objects' words are English ("An idea", "Our topic", "First release", "A story").

Building every element kind (board "Unbenanntes Whiteboard", 01a222ab-2912…)
- 047 Five stickies in Amber/Green/Blue/Magenta/Teal; 048 the six shapes; 049 text, frame, pen, highlighter. The frame drawn by drag (1000,520→1250,700) came out much larger and in another place, covering the stickies and shapes with its translucent fill (notes look faded under it).
- 050 Connectors: "Arrow from here" then a click on another note made no connector; dragging with the Connector tool made one.
- 051 / 052 Web link tool → a click on the board opens the dialog "Put a web link on the whiteboard" (Enter in the field did not submit; the button did — 061 link card).
- 053 Picture and PDF inserted: both land on the same spot in the middle of the view, on top of each other and of shapes; a "Dropping a file" hint panel covers the bottom-left.
- 054 / 062 / 072 Entry picker: empty until you type; results then; 073 entry card placed — again on the same middle spot, over the picture and PDF card. The card shows one or two title lines cut mid-sentence.
- 055 / 063 "Show everything".
- 056–059 Bug (a), see above. 060 Dragging a shape: 2 alignment guides measured.
- 064–066 Group made; one click selects both ("Several chosen · 2"); lock toggled (aria-pressed true).
- 067 Grid on; 068 minimap (dark blocks; its frame overlaps the board's edge); 069 zoomed out to 39 %.
- 070 Export sheet: SVG, PNG, PDF, Hubtask file, "Exports the whole whiteboard."; 071 after "Hubtask file" (the toast had already gone in this shot; its text was read from the DOM).
- 074 / 075 Comment tool, click at (420,250): composer says "Pinned in the middle of the view"; the pin ("1") landed in the middle of the view on the entry card, not where I clicked.
- 076–078 Voting: started with 3 votes per person; V on a chosen note voted (one of my two attempts counted: "2 of 3 votes left · 1 voted"); session bar at top centre covers the stickies; results "1 people voted. 1 · Blue note".
- 079 Timer running (4:58) beside the closed vote in the session bar.
- 080–082 History: a single version for the whole session; ⋯ → Bring back / Name; confirm dialog "Bring this version back for everyone?".
- 083 "Pointing here" (backlinks): "Nothing you can see points at this board."

Presence, reader
- 084 Owner sees Amelia's cursor with name and her avatar in the people island; 085 "Here now · 2" popover with Follow; 086 Amelia's own view; 087 a sticky Amelia adds appears live for the owner (Amelia then undid it).
- 089–092 Viewer Clara (UI in German — her account's language): dock has only select, hand, comment; no Insert, no undo; status "Du kannst dir dieses Whiteboard ansehen."; a click on a sticky shows no bar; the board ⋯ menu offers Frames, Pointing here, Export, Show the grid; "Moderieren" button still shown; ticks on cards hidden.

Mobile 390×844 (touch) and dark
- 093 Home on phone; 094 board: top bar with hub back link, title, cloud, star; separate "⋯" and comments islands as large empty-looking tiles; frame pager "Was lief gut · 1/3"; zoom island; dock with select, sticky, text, comment, ⋯. 095 phone Insert menu folds Hand, Shape, Connector, Frame, Pen, Marker, Eraser, Redo, link, file, entry. 096 phone board menu (adds Show as a list, Moderate, History; still lists "Put a template on the board…"). 097 tapped sticky (properties button appears in dock). 098 phone list.
- 099–102 Dark mode (follows the system): home, Retro, Brainstorm, the all-kinds board.

Import, embed, modules, comparison
- 103 Hub Contents "More ways" menu: "From an exported whiteboard…"; 104 / 105 that opens a different "New whiteboard" dialog (Title field, template tiles with "Choose" buttons, a folded "Start from an exported whiteboard"). No file was imported (no native file exists because of bug b; the fold did not open in my scripted click).
- 106–112 Embedding a board in a page: the "/" menu has no whiteboard item ("No block matches" for "/whiteb"); a typed board address stays a plain link; "/embed" takes only https and refused the local http address ("That block was not added: an embed needs an https address…"). I did not find a way to embed a board in a page. New page default title is German "Ohne Titel".
- 113 Hub settings → Products: Whiteboards "Set by the workspace" with a switch; 114 switching asks "Switch Whiteboards off? … 9 people are left without it here." 120–123 switched off for the hub: Contents shows "No whiteboard here yet." with all 8 template tiles; a board address shows "This part of Hubtask is switched off here… Reference: …" (API 403); then switched back on (verified on).
- 004 Workspace Administration → Modules: "Whiteboards — A canvas to sketch and sort ideas together." with switch.
- 117 Administration → Retention and holds: no mention of whiteboards or board history (0 rules).
- 118 A page (Team-Rituale) and 119 a collection board (Team Atlas) for visual comparison.

## Rough edges (observation, then opinion)

Observations
1. Product tour: "Next" on step 1 navigates to Administration → Modules with no visible step 2; the tour reappears on every visit until "Got it"; it stays on screen over a newly opened board (008).
2. "New whiteboard" creates the board immediately in a hub chosen for you (Produktentwicklung) with the German title "Unbenanntes Whiteboard"; the sidebar fills with identical "Unbenanntes Whiteboard" rows. The import path shows a second, different creation dialog with a Title field.
3. Template-made boards get German titles, English contents; seeded boards are German.
4. Global Create (015) offers no whiteboard.
5. Hub Contents filters say "Search the pages" and "Only pages I wrote" while showing whiteboards.
6. "All" tab's "In your hubs" counts ("10 open") are not board counts (Produktentwicklung has 3 boards at that time).
7. Inserted pictures, files, entry cards and comments all land at the centre of the view, on top of each other.
8. A new frame covers existing objects (drawn in front with a translucent fill); drag size/position was not honoured.
9. Selection bar overlaps frame titles (025) and, after a template, the dock (043/045).
10. "Task from it" popover overflows off screen (028).
11. Right click does nothing; no context menu.
12. Text never scales (bug a), selected text has no outline.
13. Shape fan is words only; dock key letters sit as tiny subscripts under icons.
14. Brainstorm template connectors show small hooks/kinks where they meet notes (043).
15. Task cards cut the title after one line (017).
16. List mode: content starts under the title island; zoom controls remain; rows of different widths.
17. History holds one version for a whole editing session (080).
18. Phone: the two top islands are large near-empty tiles (094).
19. Comment tool ignores the click position (074/075).
20. Voting text "1 people voted."
21. Module off for a hub: Contents still invites to start a board with 8 templates (121).
22. Retention administration has nothing about board history.
23. No way found to embed a board in a page.

Opinion
- The board chrome (floating islands, dock, popovers) is consistent within itself and with the
  design system's buttons/menus, but it reads as a separate app compared with a page (118) or a
  collection board (119): different headers, no breadcrumb, and three creation flows that look
  different (template sheet 008, "New whiteboard" dialog 105, template tiles on the home 011).
- A newcomer would not discover connect-by-dragging an edge dot, Group (only under ⋯), the list
  mode's purpose, or voting/timer behind "Moderate".

## What did not run or was not checked
- Bug (c) only with one PNG via Insert on the Vite dev server (see above).
- Native import (blocked by bug b). Offline indication: not tried. Tablet width: not tried.
- Following another person (button seen, not pressed). Naming a version, restoring (dialog opened, cancelled). Comment reply/resolve not pressed.
- Turning a note into a task was opened and cancelled, never created.
- Workspace-level module switch: seen, not toggled (only the hub-level switch was toggled and restored).
