---
id: UC-CNV-11
title: Bring a board in from a file
context: whiteboard
actors: [PE-member, PE-agent, PE-scripter]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-03, P-08, P-09, P-11, P-18]
state: specified
tasks: []
checked_by: []
---

# Bring a board in from a file

## Goal

A board made elsewhere arrives in Hubtask as objects that can be drawn on further, through every
door, and the person is told what arrived as it was, what was approximated and what was left out.

## Story

Lena's team kept its flowchart in draw.io and its retro notes in a spreadsheet. She chooses
*Import…*, drops the diagram, and sees it drawn small with "2 outlines became rectangles, 4
connectors lost their bends". She makes the board. The notes she pastes as one note per row. Her
colleague's script brings in the team's Excalidraw sketches overnight with `hubctl whiteboard import`.

## How to check

1. Whoever may write a hub chooses *Import…* on *New whiteboard*, on the whiteboards' home or in a
   board's *Insert*, drops or chooses a file, and sees the objects drawn small with their number
   by kind and the report — approximated and left out, each with a count and a sentence — before
   anything is made. Pictures and a PDF chosen there are put as UC-CNV-08 puts them.
2. `convertWhiteboardFile` reads, recognised from the content and not the file's name: the native
   file of version 1 and 2 and its package with pictures, an Excalidraw file and its clipboard, a
   draw.io file compressed or not, a tldraw file, a JSON Canvas, a Markdown list, OPML, FreeMind,
   XMind, CSV, TSV, a spreadsheet's clipboard, plain text, Hubtask's own SVG, a picture and a PDF;
   anything else is refused `whiteboards.convert_format_unknown`.
3. Making a board of the objects, or putting them on an open board as one step *Undo* takes back,
   gives the objects the answer named, with their connectors attached and their pictures drawn.
4. Values become a table, one note per row or one note per cell, as the person chooses; an
   outline becomes a tree of shapes joined by connectors, laid out to the right, through every
   door.
5. A file that makes more than 5,000 objects, or more than the open board has room for, is refused
   with `whiteboards.convert_too_many_elements` and the number it holds; nothing is cut.
6. Words over 2,000 characters are shortened and named in the report; an outline, colour, head or
   font the board lacks is named as approximated; a picture behind an address, an embed or a file
   outside the upload is named as left out; the report never claims what was not brought in.
7. Nothing is fetched from another service while a file is read; an XML file with a `DOCTYPE` is
   refused `whiteboards.convert_file_unsafe`, an archive is bounded by what it yields, and a
   picture is accepted by its bytes alone.
8. Pictures a file carried become uploads of the person who brought it in, placed on the board
   they make or open; pictures of a result that is never used are gone within a day.
9. A conversion through REST, MCP (as text), `hubctl` and a rule's action answers the same objects
   and report for the same file, and every conversion is recorded in the audit trail with its
   format and counts and no word of the file.
10. Somebody who may only read the hub is offered no *Import…* and is refused; another workspace's
    upload is answered as not existing.
11. A file of 5,000 objects is converted in under 5 seconds.

## Where it ends

* No import from another service's API, and no other vendor's closed backup file.
* A PDF arrives as pictures of its pages on the screen, as its card through every other door; its
  words are not made editable, and no board is rebuilt from another tool's PDF.
* Another SVG arrives as a picture; it is not made editable.
* No diagram from text (Mermaid and others); outlines are laid out as trees only.
* Comments, votes and authors of the source are not brought in.

## Today

* Check 1: not met — there is no *Import…*; the whiteboard concept builds it in stage F-3 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 2: not met — there is no `convertWhiteboardFile`; the whiteboard concept builds it in stages F-1 and F-2 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 3: not met — no file of another kind is converted into objects; the whiteboard concept builds it in stages F-1 and F-3 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 4: not met — no values or outline are converted; the whiteboard concept builds it in stages F-1 and D (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 5: not met — there is no `convertWhiteboardFile`; the whiteboard concept builds it in stage F-1 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 6: not met — there is no `convertWhiteboardFile`, so nothing is reported; the whiteboard concept builds it in stage F-1 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 7: not met — there is no `convertWhiteboardFile`; the whiteboard concept builds it in stage F-1 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 8: not met — there is no `convertWhiteboardFile`; the whiteboard concept builds it in stage F-1 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 9: not met — there is no `convertWhiteboardFile` at any door; the whiteboard concept builds it in stage F-1 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 10: not met — there is no `convertWhiteboardFile`; the whiteboard concept builds it in stages F-1 and F-3 (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 11: not met — there is no `convertWhiteboardFile` to measure; the whiteboard concept builds it in stages F-1 and F-2 (`docs/backlog/whiteboard/build-plan.md` §4).
