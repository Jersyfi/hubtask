---
id: UC-GOL-03
title: Keep a portfolio of projects and its health in one place
context: goal
actors: [PE-planner, PE-owner, PE-admin, PE-integrator, PE-agent]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-05, P-11, P-18]
state: partial
tasks: []
checked_by: [core/domain/model/goal/Goal_test.go, core/application/service/goal/Goal_test.go, test/integration/goal_repository_test.go, apps/webapp/src/lib/data/goals.test.ts, core/application/service/goal/Roadmap_test.go, core/application/service/goal/RoadmapLink_test.go, core/domain/model/integration/RoadmapLinkToken_test.go, presentation/rest/PublicRoadmapController_test.go, test/integration/portfolio_public_link_test.go, apps/webapp/src/lib/data/roadmap.test.ts, apps/webapp/e2e/roadmap.test.mjs, apps/webapp/src/lib/data/replica.test.ts, test/architecture/doorsalike_test.go, apps/webapp/e2e/goalswalk.test.mjs]
---

# Keep a portfolio of projects and its health in one place

## Goal

Leadership keeps hubs and collections together as a portfolio with an owner, dates and a health per
project, sees each project's progress as a table that agrees with the project's own list, nests
portfolios, and writes status updates whose health becomes the portfolio's.

## Story

*Programme* holds the *Launch* collection, on track from October to December, and the *Merger*
collection. Ana reads *Launch* with 4 entries, 3 completed, and the programme at 75 %. Ben, who may
not read the board's hub, sees only *Launch*; when he changes the programme, *Merger* stays in it.
Ana's update "late, at risk" makes the programme at risk.

## How to check

1. A portfolio holds at most 200 hubs and collections, each once, with optional dates and a health;
   creating, changing and deleting it needs `WRITE_ITEMS` at the workspace, and a project added is one
   the writer may read.
2. Read alone, each project shows how many entries it holds and how many are completed, as
   `POST /items:aggregate` counts them for the reader, and the portfolio its progress over them.
3. A project the reader may not read is not shown, and a writer who replaces the projects keeps the
   ones they may not read.
4. Portfolios nest at most six deep, never inside themselves; deleting one moves its portfolios up to
   its parent and leaves its hubs and collections as they are.
5. A status update gives on track, at risk or off track and a summary; it is kept as history and its
   health becomes the portfolio's.
6. Portfolios, their projects and updates stay in their workspace and join its archive.
7. REST, MCP and hubctl keep portfolios and their updates alike.
8. The web app shows a portfolio as a table with each project's dates, health and progress, and its
   updates.
9. For a reader who manages costs at a project (`MANAGE_COSTS`, or `MANAGE_MEMBERS`), the portfolio
   read alone shows the project's budget and burn as the time module answers them, and their sum -
   money only while every budget is in one currency; nobody else sees a budget.
10. The portfolio's roadmap (`GET /portfolios/{id}/roadmap`) draws one lane per hub, each project the
    reader may read in its hub's lane with the dates the portfolio plans it for and its health; a
    project or a lane the reader may not read is not shown, and a hub the reader may not read names
    no lane.
11. Each project carries a bar per entry of the level the roadmap is drawn at - chosen in the
    roadmap's view settings by a person who may edit that view; until one is chosen, a bar per
    entry without a parent, as before - with the start and finish its own plan schedules
    for the reader, marked milestone, done and critical, so the roadmap shows no entry or date the
    project's *Plan* screen would not.
12. The roadmap is read only: it needs `READ` at the workspace, moves no bar, and a press on a lane,
    a project or a bar opens the hub, the project's plan or the entry.
13. The roadmap is read online: offline it waits for the server rather than drawing a guess from
    the copy.
14. The web app draws the roadmap as a timeline and beside it as a table of the same rows, the
    keyboard and screen-reader path.
15. Where Goals' option *Public roadmaps* is in use (the setting `goals.public_roadmaps`, off by
    default, lockable by the installation and the plan), somebody who manages the workspace's members makes a
    portfolio's public link; whoever holds it reads the roadmap read-only without an account
    (`GET /public/roadmaps/{token}`), as the link's maker reads it at that moment. Only the
    token's hash is kept; making, replacing and taking the link away are audited, and a replaced
    or removed link, the option or the Goals product off, a deleted portfolio and a maker who may no
    longer read the workspace all answer the same not found. By the owner's decision (accepted.md,
    "The owner's fourth answers", item 9).

## Where it ends

* No workload view; a bar is moved on its project's *Plan* screen, not on the roadmap.
* No scheduled status reports and no intake of proposals into projects.

## Today

* Check 11: not met — the roadmap draws the entries without a parent; a chosen level is built by the levels concept, stages S2 and S7.
* Check 15: not met — public roadmaps are a workspace setting, not yet an option of Goals; built by the levels concept, stages S3 and S9.
