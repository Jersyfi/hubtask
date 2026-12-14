---
id: UC-CNV-03
title: Take a whiteboard out again
context: whiteboard
actors: [PE-member, PE-person]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-03, P-18]
state: partial
tasks: []
checked_by: [core/application/service/whiteboard/Boards_test.go, apps/webapp/e2e/pagewhiteboard.test.mjs, apps/webapp/e2e/whiteboardexport.test.mjs, packages/whiteboard/test/tools.test.ts, packages/whiteboard/test/geometry.test.ts, apps/webapp/src/lib/data/whiteboards.test.ts, core/application/archive/Carried_test.go, test/integration/whiteboard_export_test.go, core/application/service/whiteboard/SceneVersion_test.go, test/integration/whiteboard_scene_version_test.go, infrastructure/boardfile/Converter_test.go, packages/whiteboard/test/boardfile.test.ts, test/integration/whiteboard_convert_test.go, cmd/hubctl/WhiteboardPackage_test.go, packages/whiteboard/test/svg-background.test.ts, packages/whiteboard/test/svg-plate.test.ts]
---

# Take a whiteboard out again

## Goal

A board leaves Hubtask whole - as a picture to show and as a file Hubtask reads back - and the workspace's export carries every board.

## Story

Carla needs the flowchart of the onboarding board in a slide, so she saves its "Flow" frame as a PNG. Before the team moves the board to another hub she saves it as a Hubtask file and makes a new board from the file there.

## How to check

1. A reader of the hub exports the board, or one of its frames, as the native file (`hubtask.whiteboard`, version 2 — version 1 is read as before); making a board from that file gives a board of the same objects.
2. The *Whiteboard* screen saves the whole board, the chosen frame or the chosen objects as an SVG picture and as a PNG picture, its words escaped and each card drawn with what the reader sees of its entry.
3. Every export through the API is recorded in the audit trail.
4. The workspace's archive holds every board with its objects and its history, and a restore brings them back (tenant-export.md §6).
5. The *Whiteboard* screen saves the whole board, the chosen frame or the chosen objects as a PDF of one page holding its picture.
6. A page that embeds a board as a block (an image of a link to `hubtask:whiteboard/<id>`, on a line of its own), or one frame of it (`#<frame>`), draws it live, as people draw on it, for a reader of the board's hub, and opens the board on that frame; anybody else sees why it is not shown.
7. The *Whiteboard* screen's SVG, PNG and PDF carry every picture of the board in its own
   encoding; a picture that cannot be read is named in a message, and nothing is replaced silently.
8. The export pane offers the whole board, the chosen frame, the chosen objects or every frame;
   scale 1, 2 or 4; a light, a dark or no background.
9. The *Whiteboard* screen saves a PDF with one page per frame, in the frames' order.
10. The native file with its pictures is saved as one package (`.whiteboard.zip`), and
    `convertWhiteboardFile` in another workspace makes the same board with its pictures from it.
11. An SVG saved by the *Whiteboard* screen is read back by `convertWhiteboardFile` as the board it
    was drawn from.
12. The *Whiteboard* screen saves the notes as values (CSV): each note's words, colour and frame,
    the facts `exportWhiteboard` answers through every door.
13. Every export through the API is recorded in the audit trail, and the native export answers
    whenever the reader may read the board (#1920).
14. No picture the *Whiteboard* screen saves of a board — SVG, PNG, PDF or *Copy as picture* —
    draws the board's pattern; on the *Light* or *Dark* background a board whose colour is not
    *Default* is drawn on that colour's tone of that light, and a *Default* board on the light or
    dark surface.
15. A picture the *Whiteboard* screen saves on the *Light* or *Dark* background draws a plate
    behind each picture of the board by the board's rule, measured against the export's
    background; one on *None* draws no plate.

## Where it ends

* A PDF's pages are pictures, not selectable words.
* A card exports the identifier of the entry it names, not the entry's words.

## Today

* Check 14: not met — a picture is drawn on the light or dark surface whatever the board's colour; tracked in `docs/backlog/whiteboard/build-plan.md`, step B4.
