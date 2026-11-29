---
id: UC-CNV-12
title: Keep the workspace's templates
context: whiteboard
actors: [PE-admin, PE-member, PE-agent, PE-scripter]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-04, P-05, P-06, P-18]
state: specified
tasks: []
checked_by: []
---

# Keep the workspace's templates

## Goal

A workspace keeps the boards it starts from again and again as its own templates, and everyone
who makes a board finds them first.

## Story

Jonas runs the team's workspace. After a good planning session he saves its board as the template
"Sprint planning", with a line saying what it is for. Next week Mia makes a board from it in her
hub; its frames, notes and logo are there. When the team changes its ritual, Jonas renames it, and
later removes the old one.

## How to check

1. Whoever may change the workspace's shape saves a board or one of its frames as a template from
   the board's menu, with a name and a description; a template's objects and pictures are those of
   the board or frame as it stood.
2. Every member who makes a board finds the workspace's templates before the shipped ones, as
   pictures with their names; a board made from one holds its objects and draws its pictures, in
   any hub where whiteboards are on.
3. Somebody who may not change the workspace's shape is offered no *Save as template*, no rename
   and no *Remove*, and the API refuses them.
4. The module's page in the administration lists the templates with their name, who made it and
   when, and *Remove* for whoever may change the workspace's shape; removing asks first and names
   the template, and boards made from it keep everything.
5. A workspace holds at most 200 templates; the 201st is refused `whiteboards.templates_full`, and
   a second template of a living one's name `whiteboards.template_name_taken`.
6. Templates are listed, read, saved, renamed and removed through REST, MCP, `hubctl` and a rule's
   action alike, and each save, rename and removal is recorded in the audit trail.
7. Another workspace neither lists, reads nor uses a template or its pictures, and the templates
   travel in the workspace's archive and a person's copy of their data.
8. A template removed while a legal hold covers the workspace is no longer offered and is kept
   until the hold ends.

## Where it ends

* A template belongs to the workspace; a hub keeps none of its own, and no template is shared
  between workspaces.
* No approval of templates before they are offered.
* A template is changed by saving a new one; its objects are not edited in place.

## Today

* Check 1: not met — a workspace keeps no templates of its own; the whiteboard concept builds it in stage I (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 2: not met — a workspace keeps no templates of its own; the whiteboard concept builds it in stage I (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 3: not met — there is no *Save as template*; the whiteboard concept builds it in stage I (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 4: not met — the module's page lists no templates; the whiteboard concept builds it in stage I (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 5: not met — a workspace keeps no templates of its own; the whiteboard concept builds it in stage I (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 6: not met — there is no template operation at any door; the whiteboard concept builds it in stage I (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 7: not met — a workspace keeps no templates of its own; the whiteboard concept builds it in stage I (`docs/backlog/whiteboard/build-plan.md` §4).
* Check 8: not met — a workspace keeps no templates of its own; the whiteboard concept builds it in stage I (`docs/backlog/whiteboard/build-plan.md` §4).
