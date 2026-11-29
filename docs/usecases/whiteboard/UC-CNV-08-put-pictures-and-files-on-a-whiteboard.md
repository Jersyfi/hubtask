---
id: UC-CNV-08
title: Put pictures and files on a whiteboard
context: whiteboard
actors: [PE-member]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-05, P-19]
state: partial
tasks: []
checked_by: [apps/webapp/e2e/fileviewer.test.mjs, core/domain/model/whiteboard/Scene_test.go, core/application/service/whiteboard/Files_test.go, core/application/service/media/ReadMedia_test.go, test/integration/whiteboard_repository_test.go, packages/whiteboard/test/geometry.test.ts, packages/whiteboard/test/scene.test.ts]
---

# Put pictures and files on a whiteboard

## Goal

A board holds the screenshots, photos and documents a workshop needs, so that everyone drawing on it sees the pictures and opens the files without hunting for them elsewhere.

## Story

Emil drops the photo of last week's whiteboard and the PDF of the brief onto the retro board. The photo is drawn in place for everyone; the brief is a card that opens the file. Fatima copies the photo onto her own board.

## How to check

1. Whoever may draw on a board uploads a picture or a file onto it: a PNG, JPEG, GIF, WebP or SVG picture is drawn as itself, anything else as a card with the file's mark, name and size - a PDF with its first page -, and both move, group and copy like any other object.
2. Only an upload of their own, or one that a board they may read already holds, can be placed on a board; anything else is answered as not existing, and somebody who may only read the board places nothing.
3. Whoever may read the board reads its pictures and opens its files - a double click opens the one viewer (UC-MED-05) with every file of the board at its foot, and a one-time hint says so; somebody who may not read the board's hub is told they do not exist.
4. Another workspace neither places a file on the board nor finds which boards hold one.
5. Whoever may draw on a board drops pictures and files on it, pastes them from the clipboard, or
   chooses several at once; each lands where it was dropped, or beside the one before.
6. A picture is placed in its own proportions and keeps them when resized.
7. A PDF is placed as its card or as its pages, each page a picture in a frame of its own, in a row.
8. A save of the board places the files of the saver's own that its objects name, and answers the
   others it names that are not placed (`unplaced_media`).

## Where it ends

* At most 500 files per board; the bytes count towards the workspace's storage ceiling at the upload.
* A file stays with the board as long as the board exists, even after its object is taken off - a version brought back draws it again.
* A picture whose bytes the page may not read back — a storage of another origin that does not
  allow it — is named in the export's message.

## Today

* Check 5: not met — pictures and files are not put by drag and drop; the whiteboard concept builds it in stage E.1 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 6: not met — the placing of this check is not built; the whiteboard concept builds it in stage E.1 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 7: not met — a PDF is placed as its card only; the whiteboard concept builds it in stage E.1 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 8: not met — a save answers no `unplaced_media`; the whiteboard concept builds it in stage F1 (`docs/backlog/whiteboard/build-plan.md` §4).
