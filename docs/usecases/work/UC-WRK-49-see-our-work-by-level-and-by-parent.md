---
id: UC-WRK-49
title: See our work by level and by parent
context: work
actors: [PE-member, PE-planner, PE-person, PE-agent, PE-scripter]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-05, P-08, P-12, P-13, P-19]
state: specified
tasks: []
checked_by: []
---

# See our work by level and by parent

## Goal

A person looks at stories by epic, epics by initiative, and the whole as a tree - on a list, a
board, a timeline and a sprint backlog - and each group says how far it is.

## Story

The product owner opens the backlog: one level, *Story*, grouped by epic, each epic's head with
"3 of 7" done. On the board the team works in lanes by epic. Before the review she opens the tree,
filters for "blocked" and still sees each blocked story under its epic and initiative. A template
for scaled agile brought these views with the hub; she set nothing up.

## How to check

1. A view lists one chosen level, or everything as a tree.
2. A list and a board are grouped and laned by parent, by any level above, and by the parent in
   another place; the group's head is the parent with its progress.
3. The tree keeps the ancestors of the entries a filter finds, and can be grouped at the same time.
4. A card shows its parent and the count of its children done that the reader may read.
5. The timeline nests bars by level; a parent without dates spans its children.
6. The sprint backlog offers the board's level grouped by parent.
7. A view's columns show the sum of a number field and the earliest and latest date of what is
   below.
8. The shipped templates bring their ladder and their views, and a hub made from one shows them
   without a setting touched: *Scrum team* Epic → Story → Sub-task with *Board by epic*, *Backlog
   by epic*, *Epics as a roadmap* and *Sprint board*; *Scaled agile* Epic → Capability → Feature →
   Story → Sub-task with *Programme board by feature*, *Features by epic* and *Roadmap*;
   *Portfolio* Initiative, with the teams' epics as parts, with *Initiatives with progress* and
   *Roadmap by initiative*; *Classic project* Phase, nesting, → Work package → Activity with *Tree
   with numbers*, *Timeline* and *By phase*. Where the
   levels of [UC-WRK-47](./UC-WRK-47-break-our-work-down-in-our-own-levels.md) check 16 still wait
   for the next update, the gallery offers each template's previous version and says *The new
   version arrives with the next update*.

## Where it ends

* A view groups by one field and lanes by a second; a third grouping is not built.
* A group head counts what the reader may read; a parent the reader may not read is one group
  *Not available*, without its title.
* A view does not change a level or a parent by itself; a drop that writes a parent is
  [UC-WRK-50](./UC-WRK-50-start-with-lists-and-notes-and-add-the-products-we-need.md) check 3.
* No sort by level.

## Today

* Check 1: not met — a view of one level and the tree in the web app, stage S7; the query's `level` through REST and MCP against the database, stage S2.
* Check 2: not met — grouping and lanes by parent and by a level above in the web app, stage S7; the groupings through REST and MCP against the database, stage S2.
* Check 3: not met — the tree with its ancestors and a grouping in the web app, stage S7.
* Check 4: not met — the parent chip and progress on a card, stages S5 and S7.
* Check 5: not met — the timeline by level, stage S7.
* Check 6: not met — the web app's sprint backlog on the board's level grouped by parent, stage S7.
* Check 7: not met — a view's columns with the sums and dates of what is below, stage S7.
* Check 8: not met — the templates as ladders with views, stage S11.
