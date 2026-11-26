---
id: UC-WRK-05
title: Run a collection as a board
context: work
actors: [PE-member, PE-person, PE-admin, PE-integrator]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-05, P-06, P-08, P-11, P-13]
state: partial
tasks: [B-09, F2-11, F2-12, F9-07, F10-11]
checked_by: [test/integration/structure_test.go, core/domain/model/work/Bucket_test.go, apps/webapp/e2e/board.test.mjs, apps/webapp/e2e/container.test.mjs, apps/webapp/e2e/entrybyrole.test.mjs, apps/webapp/e2e/boardlevels.test.mjs, apps/webapp/src/lib/entries/boardlevel.test.ts, apps/webapp/e2e/entryhead.test.mjs, apps/webapp/e2e/viewpanel.test.mjs, apps/webapp/src/lib/workspace/unusedColumns.test.ts, core/application/service/work/SwitchBoard_test.go, core/application/service/work/WorkflowsOffBoard_test.go, apps/webapp/src/lib/entries/statechip.test.ts]
---

# Run a collection as a board

## Goal

A team sees its work as columns ("To do", "Doing", "Done"), moves a card from one column to the
next by hand or by keyboard, sees when a column holds more than agreed, and sets the columns up
itself.

## Story

The club's committee switches the "Summer fair" collection to the board. Whoever shapes the
collection adds the columns, gives "Doing" a limit of three and marks "Done" as the finishing
column. Members carry cards across; a fourth card in "Doing" turns the column's count into a
warning, and the card still lands. A card dropped in "Done" is completed. Somebody using the
keyboard moves a card with the arrow keys or the card's menu; on a phone the board shows one
column at a time.

## How to check

1. A person who may change the collection's shape creates, renames and deletes columns, sets a
   work-in-progress limit and marks one column as the done column; deleting a column asks first
   and says that its cards are not deleted but fall into the first column.
2. The same person changes the order of the columns, and the new order is what every member sees.
3. A card is carried with the pointer within a column and to another column; the move is kept
   after a reload and appears on other members' boards without a reload.
4. Every drag has a single-pointer and keyboard alternative: arrow keys rank a card, Shift with an
   arrow sends it to the top or the bottom, and the card's menu offers *Move to column …*.
5. A column holding more cards than its limit shows the count as a warning; the drop is **not**
   refused.
6. A card moved into the done column - by a drop, the API, a sync push or a rule - is completed,
   and moved out of it is reopened; completing a card moves it into the done column and reopening
   moves it out into the first column. The server keeps column and completion together through
   every door, and each change is in the card's history. A board without a workflow has exactly
   one done column (owner's decision of 2026-11-12).
7. A member without the right to change the shape is not offered to create, edit or delete
   columns.
8. At phone width the board shows one column at a time, switched by a strip or a swipe, and the
   page never scrolls sideways.
9. On a board under a workflow each column shows one or more statuses; a person who may change
   the shape maps them, and the statuses no column shows are in a folded column *Ohne Spalte*
   that accepts drops (owner's decision of 2026-11-12).
10. Under a workflow a card dropped on a column takes the one step that reaches it; where several
    do, the person picks one in a picker and nothing changes until they do; where none does, the
    drop is refused and the card shows why (owner's decision of 2026-11-12).
11. An entry's state is changed by one control, the same on the list row, the card, the entry head
    and the phone sheet: one round mark in the same place on every level - one press completes, an
    arrow where the next step of a workflow does not complete the entry -, alone without columns,
    followed by the column chip on a board without a workflow and by the status chip where a
    workflow runs (owner's decision of 2026-11-22). A board beside a list is a view added from the
    view bar's ＋ ([UC-WRK-50](./UC-WRK-50-start-with-lists-and-notes-and-add-the-products-we-need.md)
    check 2): it makes no columns and opens grouped by *Open / Done*. A person who may change the
    collection's shape gives the list columns with *Give this list columns*, after a preview: an
    open and a done column, completed cards in the done one; the list and every view stay. Columns
    are not given while a workflow runs for the board's level (levels concept release,
    2026-11-26).
12. A board may be drawn in lanes by a second field - a person, a label's or a custom field's
    value -, each lane a row of the same columns with its count, the cards without a value in the
    last lane; the lanes are saved with the view as `grouping.lanes_by`, held to the grouping's
    rule (E-21).
13. A collection that has columns offers *Remove columns* in the board's panel and in
    *Customise*, while no workflow runs for the board's level; the confirmation says how many
    columns go, that every entry keeps whether it is done, and that it cannot be undone; after
    confirming the collection has no columns, no entry changed its completion, and the list and
    every view stay (levels concept release, 2026-11-26).

## Where it ends

* The columns hold the entries of one level of the collection's ladder, the board's level
  ([UC-WRK-47](./UC-WRK-47-break-our-work-down-in-our-own-levels.md) check 13); the other levels
  live under their parent ([domain model §2](../../architecture/domain-model.md), capability
  `BUCKET`). A board of another level, grouped by a field instead of columns, is a view
  ([UC-WRK-49](./UC-WRK-49-see-our-work-by-level-and-by-parent.md)).
* A limit is advice, not a lock — by design (`core/domain/model/work/Bucket.go`).
* Column and completion are one fact on a board without a workflow: taking a card out of the done
  column reopens it, and the server couples them through every door
  ([domain model §3.5a](../../architecture/domain-model.md), owner's decision of 2026-11-12).
* Swimlanes, and grouping a board by something other than its columns, are the saved view's
  grouping ([UC-WRK-17](./UC-WRK-17-filter-sort-and-save-a-view-of-my-work.md)).

## Today

* Check 2: not met in the web app — the board never reorders columns; they stay in creation order unless reordered through the API.
* Check 9: partly met — each column names its statuses and *Ohne Spalte* stands folded and takes drops; the mapping is changed per status in the scheme change's preview, not yet walked on screen, and not on the board itself.
* Check 11: not met — a list is shown as a board from the ⋯ menu, which makes columns; the board view without columns and *Give this list columns* are built by the levels concept, stages S2 and S7.
* Check 13: not met — *Remove columns* is offered only where no board is offered; built by the levels concept, stages S2 and S7.
