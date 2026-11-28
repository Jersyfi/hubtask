---
id: UC-WRK-48
title: Give an entry a parent in another place
context: work
actors: [PE-planner, PE-member, PE-guest, PE-agent, PE-scripter, PE-integrator]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-01, P-03, P-05, P-08, P-12, P-19]
state: specified
tasks: []
checked_by: []
---

# Give an entry a parent in another place

## Goal

An initiative holds the epics of several teams: an entry takes one parent in another collection or
hub, the parent counts what it holds, and nobody learns more about a parent than they may read.

## Story

The portfolio hub holds the initiative "Self-service portal". The web team's epic "New sign-in" and
the platform team's epic "Single sign-on" each name it as their parent. The portfolio lead opens
the initiative and reads "5 of 8" parts done, each with its team's hub. A web developer who cannot
read the portfolio hub sees "Not available" where the epic's parent stands, and nothing else.

## How to check

1. An entry without a parent in its collection takes one parent in another collection or hub whose
   level ranks strictly higher in the workspace; no ladder is consulted. A second parent
   (`links.cardinality`), a loop (`links.cycle`) and a level not higher (`links.part_of_level`) are
   refused.
2. Who cannot see the parent reads "not available" and learns nothing else.
3. The parent shows its parts with their place, and its progress counts them; progress counts only
   the children and parts the reader may read, so two readers may read "5 of 8" and "3 of 5" on the
   same entry.
4. Trashing the parent keeps the part's parent, and the part reads it as trashed; restored, it
   reads as before. A hard delete of the parent clears the part's parent and leaves a history line
   on the part. Moving the parent to another collection or hub keeps it. A parent on a hidden level
   keeps it and reads with the hidden mark.
5. An entry with a parent in its collection is refused a parent in another place
   (`links.part_of_has_parent`); an entry with a parent in another place is refused a parent in its
   collection (`items.parent_has_part_of`).
6. An imported epic and its issues arrive as parent and children, not as two linked top-level
   entries.

## Where it ends

* One parent per entry: a parent in its collection or one in another place, never both; anything
  else is a link.
* A parent in another *workspace* does not exist (P-01).
* The parent does not take its parts along: moving, trashing or archiving it changes no part's
  place, and access to a part is decided by the part's own hub.
* Progress is computed for the reader when it is read; nothing is stored that a second reader could
  read.

## Today

* Check 1: not met — the parent in another place is built by the levels concept, stages S1 (server) and S8 (web app).
* Check 2: not met — "not available" for a parent out of reach, stages S1 and S8.
* Check 3: not met — the parent's parts with their place and its progress in the web app, stage S8.
* Check 4: not met — trash, delete, move and hide of the parent, stages S1 and S8.
* Check 5: not met — the two kinds of parent exclude each other, stages S1 and S8.
* Check 6: not met — the importer links an epic and its issues today, stages S4 and S8.
