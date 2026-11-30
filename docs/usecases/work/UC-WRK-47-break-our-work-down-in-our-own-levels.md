---
id: UC-WRK-47
title: Break our work down in our own levels
context: work
actors: [PE-admin, PE-member, PE-planner, PE-person, PE-agent, PE-scripter, PE-integrator]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-03, P-05, P-06, P-07, P-08, P-12, P-17]
state: specified
tasks: []
checked_by: [apps/webapp/e2e/levelviews.test.mjs, apps/webapp/e2e/ladder.test.mjs, core/application/service/work/ExportItems_test.go, presentation/rest/ExportController_test.go, apps/webapp/e2e/parentacross.test.mjs, test/integration/entry_level_doors_test.go]
---

# Break our work down in our own levels

## Goal

A team names the levels its work has - an initiative, an epic, a story, a sub-task, a phase - and
works in them everywhere: each hub or collection takes the ladder of levels it needs, from one for a
shopping list to eight for a scaled programme, and a workspace that changes nothing works as before.

## Story

The product team's workspace uses Workflows with *Own levels*. Its administrator adds *Initiative*
and *Epic* above the task level and renames the task level *Story* for the team's hub; the
household's hub next door keeps its one-level list. The team's backlog groups stories by epic, the
refusal "A story cannot stand alone here" names the level by the team's word, and a script creates
an epic through the API by its key.

## How to check

1. A workspace that changes nothing has task, work package and activity as its levels - named
   rows, each with its key, its shape and its rank, which every door lists (`GET /levels`) - and
   every entry made before stands on the level of its type, where it stood.
2. Where Workflows' option *Own levels* is in use, a person with the right to shape adds a level
   with a name, an icon and a shape, above, between or below the existing ones - for the workspace
   with `STRUCTURE` at the workspace, for a hub with `STRUCTURE` at the hub. Where it is not in
   use, the level editor is not offered and a level is refused `module.option_off`; the system
   levels and the presets' ladders work.
3. A ladder with a ninth level, with a *Work* level under a *Part* level, or with children under a
   *Step* level is refused (`levels.ladder_too_long`, `levels.shape_order`), and the refusal names
   the rule.
4. An entry is created on a level only under a level its ladder allows, alone only where the level
   stands alone, under its own level only where it nests (`items.parent_type_invalid`,
   `items.parent_item_required`, `items.nesting_too_deep`); each refusal carries the level's key,
   and the web app names the level by its own name.
5. A hub or a collection chooses its ladder from a preset, a template or the workspace's levels;
   another hub's ladder does not change. A ladder names a level for its place: *task* reads "Story"
   in one collection and "Task" in the next.
6. Removing a level from a collection with entries shows first how many entries and children it
   reaches, then hides them or moves them to the level the person names; a move to a level that
   does not allow their children is refused (`levels.move_refuses_children`). Put back, hidden
   entries reappear.
7. A level's name appears in the list's group head, the filter chip, the refusal message, the
   history line and the CSV export; the API names it by its key.
8. Completing the last open child completes the parent twelve levels up where the collection rolls
   up, and a rule that reacts to the parent's completion runs.
9. An administrator locks the ladder for the workspace; an installation bounds how many levels a
   workspace may keep and how many a ladder may have, never above thirty and eight
   (`levels.bound`, `levels.workspace_full`).
10. Every door - web app, REST, MCP, `hubctl`, automation, import, the configuration document -
    creates, moves and reads entries on any level.
11. An entry moves to another level of the same shape and keeps its parent, children, type and
    history; a move to a level of another shape is refused (`items.level_shape_differs`).
12. A create that names no level lands on the first level the ladder allows under the parent for
    the shape sent, or without a parent on the ladder's first standalone level of that shape - an
    old client's `type=TASK` lands there; where none fits it is refused (`items.level_required`).
13. One level of a ladder stands in the columns; a second one, or one that is not of the shape
    *Work*, is refused (`structure.board_level_invalid`). Changing it previews; afterwards the old
    level's entries have no column and keep their completion and status, and the new level's
    entries stand in the column of their completion, or of their status under a workflow.
14. An entry on a level of the workspace's own is created and kept without a type; an entry on a
    system level without one has the system type, as today.
15. The keys `task`, `work_package` and `activity` and a key another level or entry type holds are
    refused for a new level; a new level is inserted at a position in the rank order; a system
    level moves only within the group of its shape.
16. Until no older binary can run, a level of the workspace's own, a *Work* level under a *Work*
    level and a standalone *Part* level are refused (`levels.release_incomplete`), the system
    levels and the presets work as before, and the level editor says so in a message at its top. A
    new installation has them from its first start; one that existed before this release has them
    with the following release.

## Where it ends

* A level is not a place: it carries no access of its own; hubs and collections keep deciding who
  sees what.
* One parent per entry; anything else is a link. A parent in another collection or hub is
  [UC-WRK-48](./UC-WRK-48-give-an-entry-a-parent-in-another-place.md).
* A collection has one set of columns and one level in them.
* Sprint, release, milestone, stage, goal and team are not levels; they stay objects of their own
  that cut across the tree.
* Custom fields keep applying by shape; an entry type's form says which of them its level shows.
* Seeing work by level and by parent is [UC-WRK-49](./UC-WRK-49-see-our-work-by-level-and-by-parent.md).

## Today

* Check 1: not met — no door lists levels as rows today; they are built by the levels concept, stage S1.
* Check 2: not met — the level editor and *Own levels*, stages S1 (server) and S6 (web app).
* Check 3: not met — the ladder's rules, stages S1 and S6.
* Check 4: not met — the ladder decides placement and the refusals carry the level, stages S1 and S6.
* Check 5: not met — a ladder per hub or collection, stages S1 and S6.
* Check 6: not met — the preview with *Hide* and *Move to*, stages S1 and S6.
* Check 7: not met — the level's name in the web app's history line, S7 premise 302.
* Check 8: not met — the roll-up twelve levels up, stage S1.
* Check 9: not met — the lock and the bounds, stages S1 and S6.
* Check 10: not met — every door on any level, stage S1.
* Check 12: not met — the default level on create, stage S1.
* Check 13: not met — the board's level on a ladder, stages S1 and S6.
* Check 14: not met — an entry without a type on an own level, stage S1.
* Check 15: not met — the keys and the rank order, stages S1 and S6.
* Check 16: not met — the release gate, stages S1 and S6.
