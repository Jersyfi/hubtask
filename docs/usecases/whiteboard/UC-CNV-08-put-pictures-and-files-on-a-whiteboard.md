---
id: UC-CNV-08
title: Put pictures and files on a whiteboard
context: whiteboard
actors: [PE-member]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-05, P-19]
state: built
tasks: []
checked_by: [apps/webapp/e2e/fileviewer.test.mjs, apps/webapp/e2e/whiteboardmedia.test.mjs, apps/webapp/e2e/whiteboardimport.test.mjs, apps/webapp/src/lib/data/whiteboards.test.ts, apps/webapp/src/lib/whiteboards/media/place.test.ts, core/domain/model/whiteboard/Scene_test.go, core/application/service/whiteboard/Files_test.go, core/application/service/media/ReadMedia_test.go, core/application/service/media/Wopi_test.go, test/integration/whiteboard_repository_test.go, packages/whiteboard/test/geometry.test.ts, packages/whiteboard/test/scene.test.ts, test/integration/whiteboard_save_files_test.go, test/integration/erasure_shown_pictures_test.go, apps/webapp/src/lib/whiteboards/media/plate.test.ts, apps/webapp/e2e/whiteboardplate.test.mjs]
---

# Put pictures and files on a whiteboard

## Goal

A board holds the screenshots, photos and documents a workshop needs, so that everyone drawing on it sees the pictures and opens the files without hunting for them elsewhere.

## Story

Emil drops the photo of last week's whiteboard and the PDF of the brief onto the retro board. The photo is drawn in place for everyone; the brief is a card that opens the file. Fatima copies the photo onto her own board.

## How to check

1. Whoever may draw on a board uploads a picture or a file onto it: a PNG, JPEG, GIF, WebP or SVG picture is drawn as itself, anything else as a card with the file's mark, name and size - a PDF with its first page -, and both move, group and copy like any other object.
2. Only an upload of their own, or one that a board they may read already holds, can be placed on a board; anything else is answered as not existing, and somebody who may only read the board places nothing. An office file placed on a board by a person who may write none of the places that hold it becomes the board's own copy; an edit of it reaches no other board or page.
3. Whoever may read the board reads its pictures and opens its files - a double click opens the one viewer (UC-MED-05) with every file of the board at its foot, and a one-time hint says so; somebody who may not read the board's hub is told they do not exist.
4. Another workspace neither places a file on the board nor finds which boards hold one.
5. Whoever may draw on a board drops pictures and files on it, pastes them from the clipboard, or
   chooses several at once; each lands where it was dropped, or beside the one before.
6. A picture is placed in its own proportions and keeps them when resized.
7. A PDF is placed as its card or as its pages, each page a picture in a frame of its own, in a row.
8. A save of the board places the files of the saver's own that its objects name, and answers the
   others it names that are not placed (`unplaced_media`).
9. On the *Whiteboard* screen a picture with see-through areas stays visible to everyone in either
   appearance: where its drawn pixels would stand under 3:1 against the board a person sees, it
   stands for that person on a plate of its own box in the other light; a photo and a picture that
   stands out stay as placed, and no picture's colours change.

## Where it ends

* At most 500 files per board; the bytes count towards the workspace's storage ceiling at the upload.
* A file stays with the board as long as the board exists, even after its object is taken off - a version brought back draws it again.
* A picture whose bytes the page may not read back — a storage of another origin that does not
  allow it — is named in the export's message.
