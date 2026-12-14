---
id: UC-CNV-01
title: Draw on a whiteboard together
context: whiteboard
actors: [PE-member, PE-person]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-01, P-05, P-18, P-19]
state: partial
tasks: []
checked_by: [core/domain/model/whiteboard/Scene_test.go, packages/whiteboard/test/tools.test.ts, core/application/service/whiteboard/Boards_test.go, test/integration/whiteboard_repository_test.go, packages/whiteboard/test/scene.test.ts, packages/whiteboard/test/geometry.test.ts, core/application/service/whiteboard/Changes_test.go, core/application/service/sync/InitialSyncWhiteboards_test.go, apps/webapp/src/lib/data/replica.test.ts, apps/webapp/e2e/whiteboardframes.test.mjs, apps/webapp/e2e/whiteboardwork.test.mjs, apps/webapp/e2e/whiteboardscreen.test.mjs, apps/webapp/src/lib/whiteboards/dock.test.ts, apps/webapp/src/lib/whiteboards/list.test.ts, core/application/service/realtime/Documents_test.go, presentation/realtime/Handler_test.go, presentation/rest/BoardSaveBound_test.go, packages/whiteboard/test/fullness.test.ts, core/application/service/meta/GetCapabilities_test.go, infrastructure/postgres/WhiteboardSceneSizer_test.go, core/domain/model/whiteboard/SceneVersion_test.go, core/application/service/whiteboard/SceneVersion_test.go, test/integration/whiteboard_scene_version_test.go, apps/webapp/e2e/whiteboardchoose.test.mjs, apps/webapp/e2e/whiteboardtouch.test.mjs, apps/webapp/src/lib/whiteboards/tools/select.test.ts, apps/webapp/src/lib/whiteboards/tools/router.test.ts, packages/whiteboard/test/rotation.test.ts, packages/whiteboard/test/text.test.ts, apps/webapp/e2e/whiteboardtext.test.mjs, apps/webapp/e2e/whiteboardconnect.test.mjs, infrastructure/postgres/WhiteboardScene_test.go, apps/webapp/e2e/whiteboardtable.test.mjs, packages/whiteboard/test/table.test.ts, apps/webapp/e2e/whiteboardkeys.test.mjs, apps/webapp/e2e/whiteboardnew.test.mjs, apps/webapp/src/lib/whiteboards/keymap.test.ts, apps/webapp/src/lib/whiteboards/find.test.ts, apps/webapp/e2e/whiteboardfind.test.mjs, core/application/service/whiteboard/Found_test.go, test/integration/whiteboard_search_words_test.go, apps/webapp/src/lib/whiteboards/findasked.test.ts, apps/webapp/e2e/whiteboardcards.test.mjs, test/integration/whiteboard_words_test.go, apps/webapp/e2e/whiteboardsession.test.mjs, apps/webapp/src/lib/whiteboards/store/placing.test.ts, apps/webapp/src/lib/whiteboards/store/size.test.ts, packages/whiteboard/test/lines.test.ts, apps/webapp/src/lib/pens.test.ts, apps/webapp/e2e/whiteboardpens.test.mjs, packages/whiteboard/test/capture.test.ts, packages/whiteboard/test/background.test.ts, core/domain/model/whiteboard/Board_test.go, apps/webapp/src/lib/whiteboards/scene.test.ts, apps/webapp/src/lib/data/whiteboards.test.ts, apps/webapp/src/lib/whiteboards/store/erase.test.ts, apps/webapp/e2e/whiteboardbackground.test.mjs, presentation/mcp/BackgroundTool_test.go, presentation/rest/BoardBackgroundDoor_test.go, apps/webapp/src/lib/fullscreen.test.ts, apps/webapp/e2e/whiteboardfocus.test.mjs]
---

# Draw on a whiteboard together

## Goal

A team thinks on a whiteboard of its hub - sticky notes, shapes, text, connectors and frames - several people at once, and finds the board again as they left it.

## Story

The team's retrospective runs on a board in the team's hub. Anna draws three frames, "Keep", "Stop" and "Try"; while she names them, Bert and Carla put amber and blue sticky notes in them, and Bert connects two notes with an arrow. A week later the board is where they left it.

## How to check

1. Whoever may write a hub makes a whiteboard there from the hub's *Whiteboards* screen and puts on it sticky notes in the ten label colours, shapes (rectangle, rounded, ellipse, decision, data, triangle), text, frames with a name, and connectors attached to two objects; reading the board back answers every object as drawn, in drawing order.
2. Moving an object keeps every connector attached to it attached at its new place.
3. A reader of the hub who may not write there sees the board and is offered no drawing; a person who may not read the hub does not find the board, and its live document is refused alike.
4. Two people drawing on the same board at the same time both keep their objects and their changes, and the board's saved objects follow what was drawn together.
5. A board holds at most 5,000 objects; a board of more is refused with `whiteboards.too_many_elements`.
6. A board put in the hub's trash is not listed or opened, and comes back from the trash with every object.
7. On the *Whiteboard* screen, Tab walks the objects and the chosen one is announced with its words, the arrows move it, N puts a sticky note in the middle and Delete takes the chosen object off.
8. Whoever may write the board draws freehand strokes with the pen or the highlighter, puts web links (http or https) drawn as their card, and groups objects; reading the board back answers each stroke's line, each link's address and each group as drawn, and a link to anything but a web address is refused with `whiteboards.link_url_invalid`.
9. A reader of the hub reads its boards and their objects while the server is away, a board they never opened included, and draws nothing on one read from the copy; a board in a hub they may not read never reaches their device.
10. A board of 5,000 objects opens with its objects drawn in less than 3 seconds, and is carried and zoomed in the browser at 50 frames a second or more in the middle of the gesture, at its own size and zoomed out as far as the view goes, with none of the slowest twentieth of its frames over a tenth of a second.
11. On the board the tools stand in a dock at its foot, grouped move · create · draw ·
    conversation · *Insert*, each showing its key (V, H, N, R, T, L, F, P, M, E, C) in its tooltip;
    a placing tool springs back to select after one object, a double click holds it, the pen stays
    after a stroke, and Esc leads back to select. Ctrl or ⌘ with + and − zoom and with 0 shows 100 %,
    Shift+1 fits the board and Shift+2 the chosen objects; Ctrl or ⌘ with F finds on the board, with
    G groups, with Shift+G ungroups and with Shift+L locks; `]` and `[` bring forward and send
    backward, with Shift to the front and to the back; Alt with the arrows resizes; while a vote
    runs, + and − give and take back a vote on the chosen object; and Shift+F10 opens the chosen
    object's menu; *Help and shortcuts* lists every one.
12. A board made from the *Create* button, the home or the hub's *Whiteboards* screen opens at once; an empty one offers the templates as a sheet and the keys of the first use, a template card puts its template, and *Leave empty* closes the sheet.
13. The board reads as a list by frame in reading order, each frame with the objects in it.
14. A sticky note put on the board names at its foot the person who put it there, on every device that draws it.
15. Whoever may write the board rotates a note, a shape, a text or a picture, in steps of 15° with
    Shift held and by *Rotate by 90°*; reading the board back answers each `rotation` as drawn.
16. Whoever may write the board gives a shape, a connector, a pen's stroke and a frame a line
    width (thin, medium, thick) and style (solid, dashed, dotted), and a marker's stroke a line
    width, a marker being drawn solid; a shape an outline colour and a fill of a label colour,
    paper or none; and a connector, a stroke and a frame their one colour; reading the board back
    answers each as drawn.
17. The shape tool offers twenty outlines in two groups, basic and flowchart, drawn as outlines;
    a shape's outline is changed in the bar, and reading the board back answers each.
18. Whoever may write the board puts a table of up to 20 columns and 100 rows, writes in its cells,
    moves between them with Tab and the arrows, adds and removes rows and columns and switches the
    head row; a table of 21 columns is refused with `whiteboards.table_shape_invalid`.
19. A note, a shape, a text and a table have a text size, a whole number from 12 to 144, and an
    alignment; their words can be bold, italic, struck through and a link, and lines a bulleted or
    a numbered list of one level; reading the board back answers the size and the words as
    Markdown.
20. Words are never cut: a note, a shape and a text whose words outgrow them grow downwards, and
    every word typed is drawn and exported.
21. On the *Whiteboard* screen, dragging on the empty board draws a selection box that chooses
    every object wholly inside it, and with Ctrl or ⌘ held every object it touches; the board
    moves with the wheel, the held space bar, the middle button and the hand.
22. On a touch screen two fingers move and zoom the board, one finger on the empty board moves it,
    and a cancelled touch leaves no gesture open.
23. Find on the board (Ctrl or ⌘ + F, or its button in the bottom-right island) finds the objects
    whose words hold what is typed — a table's cells, a connector's label, a frame's name and a
    caption included, the comments not — counts them and moves the board to each in turn.
24. From four fifths of a board's limits — 4,000 objects, 3.2 MiB of objects, 400 files — the
    board says in words how full it is; a save past 4 MiB is refused with
    `whiteboards.scene_too_large` and the board says so; a board of 5,000 typical notes or 5,000
    typical strokes saves in one request.
25. Search finds a board by the words on its objects and in its tables' cells, for a reader of its
    hub, with the passage that holds them; a reader who may not read the hub finds nothing.
26. With the module off at a hub, its *Contents*, the *Create* menu and the whiteboards' home offer
    nothing of whiteboards, its boards are refused `module.off`, and their live documents are
    refused alike, at the opening and on the next update of an open one.
27. A save that does not name `scene_version` 2 is refused `whiteboards.scene_version_old` while
    the board's saved objects hold anything of version 2, and they keep every member as the last
    version-2 save wrote them; once nothing of version 2 is left, such a save is accepted again.
28. On the *Whiteboard* screen, whoever may write the board presses the chosen pen or the marker
    again (a click, its key or Enter) and chooses its colour (ink or a label colour), its width
    (thin, medium, thick) and, for the pen, its style; the next stroke of that pen reads back with
    them, and after a reload on the same device the pen offers them again.
29. While a stroke is drawn, the line in progress has the colour, width, style and see-through the
    stroke has once it is let go.
30. With Shift held, the pen and the marker draw a straight line from where the stroke started,
    at an angle in steps of 15°.
31. The eraser shows its reach as a ring; it takes off a stroke it touches anywhere within the
    stroke's drawn width, takes off everything of one press when the press ends as one undo step,
    and says how many drawings it erased; a pen's eraser end erases whichever tool is chosen.
32. Whoever may write the board sets its background to dots, lines or none in the board menu;
    everyone who opens the board, or has it open, sees it without a reload; a reader of the hub sees
    it and is not offered the choice; reading the board back answers `background`.
33. *Snap to the grid* is switched for one person on their device, in the board menu and by Ctrl
    or ⌘ with '; it stays on over a reload, and while it is on, placing, moving and sizing go in
    steps of 20 whatever the background; *Help and shortcuts* lists its key.
34. *Focus* — the button at the end of the top-right island, the board menu, or Ctrl or ⌘ with . —
    hides the app bar and the sidebar, on a phone the top bar, keeps every tool of the board and
    asks the browser for full screen where it allows it; the same button, the same key, the board
    menu and the browser's Esc leave it, and it ends on a reload and when the person leaves the
    board; *Help and shortcuts* lists its key.
35. On the *Whiteboard* screen, what one person draws, writes or colours is visible to everyone in
    either appearance: ink is dark on a light board and light on a dark board, and each colour
    keeps its name and hue in the tone of each person's appearance, at 4.5:1 or more against the
    board that person sees.
36. Whoever may write the board sets its colour — Default, Amber, Blue, Green or Violet — beside
    its pattern under *Background …* in the board menu; everyone who opens the board, or has it
    open, sees it without a reload, in the light or dark tone of their own appearance; a reader of
    the hub sees it and is not offered the choice; reading the board back answers
    `background_color`.

## Where it ends

* Pictures and files on a board are UC-CNV-08, comments pinned to its objects UC-CNV-09.
* A web link is drawn as its card; the board never loads the page (no frame of another origin).
* Offline, an open board keeps being drawn on and merges when the connection is back; a board read from the copy is read only, and the trash is read online.
* The limits are 5,000 objects, 4 MiB of objects and 500 files a board; past them nothing is cut,
  the change is refused.

## Today

* Check 35: not met — no test proves what is drawn in both appearances; tracked in `docs/backlog/whiteboard/build-plan.md`, step A4.
* Check 36: not met — a board has no colour; tracked in `docs/backlog/whiteboard/build-plan.md`, steps B1 to B5.
