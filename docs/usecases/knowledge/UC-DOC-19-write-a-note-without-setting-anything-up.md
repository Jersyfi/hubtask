---
id: UC-DOC-19
title: Write a note without setting anything up
context: knowledge
actors: [PE-person, PE-member, PE-admin, PE-guest, PE-requester]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-03, P-05, P-10, P-17, P-19]
state: partial
tasks: []
checked_by: [core/application/service/knowledge/Notes_test.go, core/application/service/knowledge/NoteEntry_test.go, core/application/service/jumble/Filing_test.go, test/integration/note_entry_test.go]
---

# Write a note without setting anything up

## Goal

A person writes something down in a workspace that has switched nothing on: a note beside the
lists, found again, kept with its versions, and grown into a wiki only when the hub adds one.

## Story

Lena presses the one button in her new workspace and picks *Note*. She writes down the plumber's
quote, finds it a week later by searching "plumber", and turns its last line into an entry "Call
the plumber". Her brother's team writes meeting notes in its hub without a wiki; when the team adds
the Wiki, every note is a page in its tree where it stood, and nothing was lost.

## How to check

1. In a new workspace the one button offers *Note* beside *Entry*; the note is written, found by
   search, trashed and restored.
2. A note lives in a hub beside its collections, or in the person's own notes where private hubs
   are allowed; where they are not, the person's own notes are not offered and nothing fails.
3. A note keeps its earlier versions, which its writer reads and restores, in a hub without the
   Wiki.
4. In a hub that does not use the Wiki, the navigation, the create menu, the hub's settings, the
   note's screen and the entry panel name no page tree, template, page comment or wiki - except the
   offer *Add a page below - adds the Wiki*, shown only to a person who may shape the hub.
5. Switching the Wiki on gives every note of the hub its options where it stands; switching it off
   keeps every page readable as a note and loses nothing.
6. A line of a note becomes an entry; *Make an entry from a note* creates an entry with the note's
   title and text and keeps the note; *Write a note about an entry* creates a note whose first line
   points at the entry, which lists it among its backlinks; a captured line is filed as a note.
   Each leaves a reference both ways, and neither object turns into the other.
7. A hub's notes are read by whoever may read the hub and written by whoever may write its
   entries; a guest of one collection or one entry does not see them; a portal requester reads only
   help articles; offline a note is read, not written, and says so.

## Where it ends

* A note and an entry point at each other; neither turns into the other.
* A note is written online; writing one offline is a following concept, and until then the note
  says that it waits for a connection.
* The page tree and templates are the Wiki's core, and page comments, sharing outside and drafts
  its options; a note without the Wiki has none of them.
* Writing together at the same time, covers and pictures on a page are the Wiki's use cases
  ([UC-DOC-02](./UC-DOC-02-write-a-page-together-at-the-same-time.md),
  [UC-DOC-14](./UC-DOC-14-put-pictures-and-files-on-a-page.md)).

## Today

* Check 1: not met — the one button offering *Note* beside *Entry* in the web app, built by the levels concept, stage S10.
* Check 2: not met — the person's own notes offered or not in the web app, stage S10.
* Check 3: not met — a note's versions in the web app in a hub without the Wiki, stage S10.
* Check 4: not met — the screens of a hub without the Wiki, stage S10.
* Check 5: not met — switching the Wiki on and off in the web app, stage S10.
* Check 6: not met — a note from an entry and an entry from a note in the web app, stage S10.
* Check 7: not met — a note read offline and not written, saying so, in the web app, stage S10; a portal requester reading only help articles has no proving test yet.
