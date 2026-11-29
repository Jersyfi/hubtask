---
id: UC-CNV-04
title: Arrange a whiteboard quickly
context: whiteboard
actors: [PE-member]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-01, P-05, P-18]
state: partial
tasks: []
checked_by: [packages/whiteboard/test/tools.test.ts, core/application/service/whiteboard/Boards_test.go, apps/webapp/e2e/whiteboardtemplate.test.mjs, apps/webapp/e2e/whiteboardwork.test.mjs]
---

# Arrange a whiteboard quickly

## Goal

A person lays out a board quickly and tidily: drawing by hand, lining objects up, finding their way on a large board, reusing what is already drawn, and starting from a template rather than an empty board.

## Story

Anna starts the team's retro from the "Start, stop, continue" template, circles two notes with the highlighter and drags a third until its edge snaps to its neighbour. She copies the "Actions" frame with its notes and pastes it on the planning board. On the large planning board she clicks the map in the corner to jump to the far end.

## How to check

1. Whoever may write the board draws with the pen or the highlighter; the line is kept as one or more strokes, each within its own box, and the eraser takes off a stroke it touches.
2. Moving objects, an edge or centre that comes near another object's snaps to it and the guide is drawn; with the grid on, objects land on the grid instead.
3. The map of the board shows every object and the part of the board on the screen; clicking it moves the screen there.
4. Objects grouped are chosen, moved and copied together; copied objects - with the connectors between them - paste on the same or another board under new identifiers, the connectors attached to the copies, the group a new one; Ctrl or ⌘ with C, X, V and D copy, cut, paste and duplicate.
5. The templates "Retrospective: start, stop, continue", "Retrospective: liked, learned, lacked, longed for", "Retrospective: mad, sad, glad", "Kanban board", "Brainstorm", "Flowchart" and "User story map" put their frames, notes, shapes and connectors on the board in the reader's language.
6. A chosen object carries a bar above it in a fixed order: colour, size, arrow, comment, lock, task from it, more.
7. On a tablet the pen draws whatever tool is chosen and a finger moves the board.
8. Several chosen objects are aligned (left, centre, right, top, middle, bottom) and distributed
   (across, down); moving one shows equal gaps between three objects.
9. A right click, a long press or Shift+F10 opens the chosen object's menu with every act of its
   bar and of ⋯, each with its key.
10. *Tidy as tree* lays out everything connected to the chosen object to the right, downwards or
    to both sides; on a chosen note or shape, Tab in its editing field puts a connected child and
    Ctrl or ⌘ Enter a connected sibling.
11. A frame dragged by its name or edge carries what lies wholly in it; a frame lies under what it
    holds and keeps the size it was dragged to.
12. A locked object is not moved, changed, cut or deleted, by key or menu, and shows its lock.
13. The templates "Mind map", "SWOT", "Lean canvas", "Impact and effort", "Customer journey",
    "Weekly plan", "Team agreement" and "Icebreaker" put their objects in the reader's language,
    besides the seven of check 5.
14. The template gallery shows the workspace's own templates (UC-CNV-12) before the shipped ones.

## Where it ends

* No shape libraries, icon sets or diagram types beyond the twenty outlines - the research's *Should* rows.

## Today

* Check 8: not met — objects are not aligned or distributed, and no equal gaps are shown; the whiteboard concept builds it in stage A.2 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 9: not met — a right click, a long press and Shift+F10 open the object's menu with its keys (`whiteboardchoose`, `whiteboardtouch`), and the bar's ⋯ opens the same list; the bar's rows of `specification-client.md` §11.3 it must also hold that are not built yet — text formats, a connector's heads and label, a table's rows — come with the whiteboard concept's stages B, C and D (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 10: not met — there is no *Tidy as tree* and no tree key; the whiteboard concept builds it in stage C (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 11: not met — a frame cannot be dragged, and it leaves what it holds behind; the whiteboard concept builds it in stage A.2 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 12: not met — the Delete key deletes a locked object; the whiteboard concept builds it in stage A.2 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 13: not met — the eight templates are not shipped; the whiteboard concept builds it in stage I (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 14: not met — a workspace keeps no templates of its own; the whiteboard concept builds it in stage I (`docs/backlog/whiteboard/build-plan.md` §4).
