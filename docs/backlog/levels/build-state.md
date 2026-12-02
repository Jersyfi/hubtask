# Levels — the state of the build

The working record of the build of this concept on the branch `concept/levels-and-products`. It
holds what a draft pull request's description would hold until the one pull request exists: the
steps, the premises found, the choices made, the reviews. At the end its content becomes that
description and this file and `stages/` are removed in their own commit. For the steering session
and every worker.

## How this build runs (the owner's word of 2026-11-26)

The owner accepted the concept and the specification and handed the build over whole. The
specification's cut ([`specification/build.md`](./specification/build.md)) holds, with these
changes the owner made:

- **Everything stays local until the very end.** Nothing is pushed and no pull request is opened
  while the stages run, so no CI run starts. Checkpoint step 4 of `build.md` §1 ("one CI run on
  the pushed branch, started by hand") does not run. Where `build.md` says "the draft pull
  request", read this file.
- **One CI run at the end**: after S13, the branch is pushed, one draft pull request is opened and
  CI runs once when it leaves draft, after the owner's release.
- **The local checks replace CI** where they matter (below). The steering session runs them itself
  and takes no green result from a report.
- **The demo** (S14): a fully seeded local Hubtask with hubs configured differently and sample
  content, the address and sign-in given in the conversation, then rounds of corrections until the
  owner releases it.

### Which local checks run where

| When | Check | Why |
|---|---|---|
| Every commit a worker makes | `make check` | the changed packages' gates, about a minute |
| End of each server stage S1–S4 | `make check`, `make generate` without diff, `make verify`, `make gate-integration` and `make gate-data` (Testcontainers) | migrations, contract and repositories are what CI would catch and a unit run would not |
| End of each screen stage S5–S10 | `make check`, `pnpm -r build && pnpm -r lint && pnpm -r typecheck && pnpm -r test`, the stage's `make e2e SUITES="…"`, and from S10 on the whole `make e2e RECORD=1` with `make gate-walks`; where the stage changed server code, also `make gate-integration` and `make gate-upgrade` | the walks prove the client halves of the checks; the upgrade gate found S6's export defect only at S9 (S9 premise 385); the whole walk run found 34 tests red since earlier stages only at S10 (S10 premise 413) |
| S11, S12 | `make check`, `make gate-docs`, the website builds | templates and words |
| Before the push (after S13) | `make verify`, `make gate-integration`, `make gate-data`, `make e2e` (every suite), `make gate-pr BODY=… TITLE=…` | the one full local run before the one CI run |

Never two full verification runs at once; nothing runs beside `make gate-selftest`.

### Rules for every worker

- Read `AGENTS.md`, the `AGENTS.md` of every directory you change, this file, your stage's file
  under `stages/`, and the sections of the specification your stage names. The specification is
  binding; where the code proves a premise false, correct it under *Premises* in your stage's
  file and build on the truth.
- One concern per commit, Conventional Commit title, trailer `Task: levels` and
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`; each commit builds and keeps its
  tests beside the code. `make check` green before each commit. Do not push.
- Report only what you checked or ran; name what did not run.
- Interface work orients on the Adobe (Spectrum) and Atlassian design systems and matches
  [`mockups.html`](./mockups.html) — the mockups are the specification.
- Before about 250 000 tokens of context: commit, write the next step under *Steps* below, stop.
- A choice goes "for the owner" only when it is an item of `AGENTS.md`, "What you do not decide
  yourself", or is large and changes what a person observes in a use case (the owner's word of
  2026-11-29). Everything else the worker decides, builds and records with its reason. Nothing is
  built against a race, an edge case or a failure that no run, test, caller or measurement shows
  (`AGENTS.md`, "Style"). The steering session triages every choice a worker marks for the owner
  and keeps the owner's open items on one decision page outside the repository; the answers land
  here under *Decisions*.

## Steps

| Stage | State | Commits | Notes |
|---|---|---|---|
| S0 Inventory and specification | closed (checkpoint green, review fixed) | `3dc702dc9`, `9dd947db1`, `3f5595f74`, `8bc7ddb8c`, `fb32d5a88`, `0fc0a2249`, `bcd9d57dc`; the review's fixes `99f4b5c24` to `e6fe6bc9b` and this row's commit | "Before" captures skipped by the steering session, because the mockups and the e2e walks carry the comparison; `make gate-docs` and `make check` green; three findings F-1 to F-3 |
| S1 Server: levels and hierarchy | closed (checkpoint green, review fixed) | in the record | Levels, the ladder and the hierarchy on the server: migrations 0451-0458, measured at 10⁶; the record is [`stages/s1.md`](./stages/s1.md). |
| S2 Server: views and grouping | closed (checkpoint green, review fixed) | in the record | Views and grouping on the server, cut into P1-P11; the record is [`stages/s2.md`](./stages/s2.md). |
| S3 Server: products and options | closed (checkpoint green, review fixed) | in the record | Products and options on the server, cut into P1-P11; the record is [`stages/s3.md`](./stages/s3.md). |
| S4 Server: the base | closed (checkpoint green, review fixed) | in the record | The base on the server, notes and the functions of every object, with F-2 and F-3 (choice 8), cut into P1-P17; the record is [`stages/s4.md`](./stages/s4.md). |
| S5 Design-system foundation | closed (checkpoint green, review fixed) | in the record | The design-system foundation, cut into P1-P11; the record is [`stages/s5.md`](./stages/s5.md). |
| S6 Family: structure | closed (checkpoint green, review fixed) | in the record | The structure family, scenes #s3 and #s4, cut into P1-P9; the record is [`stages/s6.md`](./stages/s6.md). |
| S7 Family: views | closed (checkpoint green, review fixed) | in the record | The views family, scenes #s5, #s6, #s6c, #s6d, #s6e, #s9, #s10c and #s10d, cut into P1-P14; the record is [`stages/s7.md`](./stages/s7.md). |
| S8 Family: parents across places | closed (checkpoint green, review fixed) | in the record | Parents across places, scenes #s7 and #s8, cut into P1-P9; the record is [`stages/s8.md`](./stages/s8.md). |
| S9 Family: products and options | closed (checkpoint green, review fixed) | in the record | Products and options, scenes #s10e (the ＋ Add sheet), #s10f, #s10g, #s10h, #s10i and #s10j, cut into P1-P11; the record is [`stages/s9.md`](./stages/s9.md). S9 draws *Drafts* and *Verification* as two options, by decision #251, where the mockups still show one switch. |
| S10 Family: the base and the start | closed (checkpoint green, review fixed) | in the record | The base and the start, scenes #s10, #s10e (Posts without the Wiki) and #s12, cut into P1-P12; the record is [`stages/s10.md`](./stages/s10.md). |
| S11 Templates | closed (checkpoint green, review fixed) | in the record | The shipped templates as bundles, scene #s13 and decision 286, cut into P1-P11; the record is [`stages/s11.md`](./stages/s11.md). |
| S12 Words | closed (checkpoint green, review fixed) | in the record | The words of concept §8, the website, the AI prompts, ADR-0117 and decision 305, cut into P1-P11; the record is [`stages/s12.md`](./stages/s12.md). |
| S13 Coherence pass | closed (checkpoint green, both reviews fixed) | in the record | The coherence pass: part A builds what earlier stages carried (A1-A9, OKR's view by goal after its own design brief), the demo content per ladder (choice 840, `make demo-ladders`), part B the fresh reviewer's walk; the record is [`stages/s13.md`](./stages/s13.md). |
| S14 Presentation | open | | |

**Next step (S14):** the final runs before the push (concept coverage; role reviews — architect,
DevOps, operations, security — each finding fixed; UI/UX with full and empty content; functional and
performance tests), then the push, one draft pull request and one CI run, then S14, as
[`specification/build.md`](./specification/build.md) §3 "S14" cuts it.

## Decisions

The owner's open items, the steering session's triage of every choice marked for the owner, and
the owner's answers once given. Each answer is carried into the stage file and the code it
governs, and named here.

**Triage of 2026-11-29** (every choice marked for the owner up to S4 P12, each checked against the
code, the specification, the concept and the use cases):

- *For the owner* (open): S9 choice 711, the product colours: seven products (Planning,
  Whiteboards, the desk, Posts, Time, Insight, Agents) draw a different colour in #s10g than in the
  navigation concept that `product.*` in tokens.json aliases. Proposed: the navigation concept's
  colours everywhere, so a product reads the same on its card and its sidebar row. On the
  decision page since 2026-11-30.
- *Decided by the steering session* on 2026-12-01: the Wiki draws Lucide `book`, Agents `bot`
  (Lucide is already a dependency); Whiteboards keeps `frame`, Workflows `git-branch`.
- *Answered by the owner* on 2026-11-29, each carried as stated:
  - S9 premise 376, answered on 2026-11-30: the proposal; design-system.md §11's D-2 holds, and
    *From this hub's products* stays a settings section of its own, not #s10j's one *Customise*
    panel; built so.
  - S4 premise 185, answered on 2026-11-30: the proposal; UC-IMP-04's *Goal* and check 4 say that
    an issue under an epic of the same project is its child and one under an epic of another
    project implements it (`decision #185`); the import was built so; the use case is `verified`
    again.
  - 337 and 349: the proposal; built as they stand (emptying the trash takes only what the
    emptier may see and write).
  - 196: the proposal, kept as built; application §3.2 and concept §7.6 gain the sentence that an
    operation which by its kind names no collection is judged at its hub or the workspace, and the
    architecture test lists those operations by name. To build in S4; built in `387d32b5c`.
  - 251: two separate options, not the proposal. The Wiki's *Drafts* and *Verification* are each
    an option; *Verification* is in the standard set and can be left out (a person's private wiki
    has no use for it), *Drafts* stays as it is; a hub that holds the joined option today keeps
    both (data §6.1). Verifying a page and its reminder ask *Verification*; publishing and drafts
    ask *Drafts*. To build in S4, test first, with the catalogue table of application §3.1; built in
    `65b1aedd9`.
  - 286: the proposal; the structure previews take the plan's new levels as known, so a template
    that creates a level and names it in a ladder applies in one step. To build in S11 after its
    own design brief.
  - 305: the proposal; UC-INS-21's *Goal* drops its list and says "product" (`decision` of
    2026-11-29). To land in S12.
  - 325: the proposal; goal, dashboard, sprint, release and time_record gain the pair
    `deleted_by_type`/`deleted_by_id` by an additive migration, written by each trash, resolved
    after an account's erasure to the erasure's marker as for pages (S4 premise 195), in the data
    catalogue; `TrashEntry.deleted_by` is answered for all five. To build in S4, test first; built
    in `5d6b8adcd`.
- *Decided by the steering session*, kept as built: 130, 211, 213, 225 with 239, 230, 262 (the
  sentence of application §3.6 is corrected to "`NEVER` stays refused"), 283, 299 with 301, 330,
  347, 354, 355, 363 and 378.
- *Decided by the steering session*, to be built before the push, each test first: 170 (the index
  as the next free migration, measured at 10⁶ before and after; kept only where it brings the
  ancestor grouping under 200 ms P95, otherwise removed and the deviation recorded with its
  measurement in `observability-reliability.md` §13.2; measured and dropped in
  `b17031a21`; measured again and built in `dca1e7c95`, migration 0465), 273 (a post's live
  document asks POSTS on the realtime door; built in `d2aefe5e1`), 290 (a form refuses a portal
  channel for a type a collection offers that leaves *Types and forms* out, `module.needed`; built
  in `5356d60a0`).
- *Dropped*: 171 (no run or caller shows two simultaneous column writes).

## Stage records

Each stage keeps its record, the premises the code proved false and the choices made in a file of
its own under [`stages/`](./stages/). A worker reads this file and the file of its own stage, and
writes premises and choices there, numbered on from the highest number in any stage file.

- [S0 Inventory and specification](./stages/s0.md)
- [S1 Server: levels and hierarchy](./stages/s1.md)
- [S2 Server: views and grouping](./stages/s2.md)
- [S3 Server: products and options](./stages/s3.md)
- [S4 Server: the base, notes and the functions of every object](./stages/s4.md)
- [S5 Design-system foundation](./stages/s5.md)
- [S6 Family: structure](./stages/s6.md)
- [S7 Family: views](./stages/s7.md)
- [S8 Family: parents across places](./stages/s8.md)
- [S9 Family: products and options](./stages/s9.md)
- [S10 Family: the base and the start](./stages/s10.md)
- [S11 Templates](./stages/s11.md)
- [S12 Words](./stages/s12.md)
- [S13 Coherence pass](./stages/s13.md)

## Reviews

Each stage's reviews stand under *Reviews* in its file under [`stages/`](./stages/).

## Inventory

Every view, menu, dialog, deeper page and message of `apps/webapp/src` that names or assumes a
level, a module or the five-level claim, read at `2bd6184fd`, with the scene of
[`specification/clients.md`](./specification/clients.md) §1 or the rule it is held to. A scene
named `#sN` is a scene of [`mockups.html`](./mockups.html).

**The 23 source files containing `'TASK'`:**

| File | What | Scene or rule |
|---|---|---|
| `lib/entries/EntryList.svelte:284, 299` | the state mark only on `TASK` rows; `rootTypes` at 423-429 | `#s6`, `#s9`; the board's level, not `TASK` |
| `lib/entries/Board.svelte:1102` | the column chip only on `TASK` cards | `#s5`, `#s6e`; the board's level |
| `lib/entries/EntryStatus.svelte:93` | `isTask` decides the status control | `#s7`; the board's level |
| `lib/entries/BulkBar.svelte:183` | bulk create with `type: 'TASK'` | WRK-47/12: no level, the default level |
| `lib/entries/TemplatesSection.svelte:114, 126-127` | a template's root `'TASK'` or `rootTypes()[0]` | `#s13`; the ladder's standalone levels |
| `lib/entries/TemplatesDialog.svelte:82, 120, 158` | the same in the dialog | `#s13` |
| `lib/pages/PageEditor.svelte:203` | a line of a page becomes a `TASK` | `#s12`; WRK-47/12 |
| `lib/whiteboards/BoardCanvas.svelte:923` | a sticky note's types at `TASK` | WRK-47/12; rule: the default level |
| `lib/data/whiteboards.ts:142, 146` | a note made an entry with `type: 'TASK'` | WRK-47/12 |
| `lib/portal/portal.ts:164, 174` | the portal offers `TASK` types | rule: a portal channel's type, WRK-50/16 |
| `lib/workspace/PlaceViews.svelte:61` | `actsAsDesk` from `TASK` types | `#s10j`; *Types and forms* |
| `lib/frame/WorkspaceNav.svelte:262` | the same in the navigation | `#s10e`; *Types and forms* |
| `views/ContainerView.svelte:934` | the same on a collection | `#s10`; *Types and forms* |
| `views/PlaceSettingsView.svelte:90` | the same in settings | `#s4`, `#s10f` |
| `views/ItemView.svelte:401` | the same on an entry | `#s7` |
| `views/ServiceDeskView.svelte:265` | the desk's types are `level === 'TASK'` | rule: a type's `level_key`, contract §3.2 |
| `lib/automation/RuleEditor.svelte:584` | a new condition `item.type == 'TASK'` | rule: `level` as a condition (concept §15, 2.8) |
| `lib/automation/model.ts:708` | the default sentence "type is TASK" | as above |
| `lib/automation/SentenceRow.svelte:33` | a type sentence falls back to `TASK` | as above |
| `lib/data/figureOffer.ts:50, 52` | number fields of `TASK` for a figure | WRK-49/7; fields apply by shape (concept §12) |
| `lib/data/entrytypes.ts:101, 109-110, 176` | `TYPE_LEVELS`, the level below, the order of types | `#s3`; type ↔ `level_key` |
| `lib/data/replica.ts:855` | the three levels offline | `#s4`; the replica's levels (`clients.md` §5) |
| `lib/data/searchquery.ts:174-175` | `task:`, `work_package:` in the search grammar | rule: `level:` in the query language (S2) |

**Levels, the ladder and the five-level claim:**

| File | What | Scene or rule |
|---|---|---|
| `lib/data/levels.ts:10-94` | level names, `app.level.*`, refusals naming a level | P-12; refusals carry the level's key (contract F-1) |
| `lib/data/capability.ts`, `capability.svelte.ts:31, 94` | `rootTypes`, `childTypes`, level words | the ladder's standalone levels and `children` |
| `lib/data/offer.ts`, `templates.ts`, `buckets.svelte.ts` | what a collection offers per level | `#s4` |
| `lib/workspace/StructurePanel.svelte:36, 282-308, 640, 766-784` | the levels of a place, their names, fields per level | `#s4`, `#s10j` |
| `lib/workspace/structureDraft.ts` | the structure draft by the three levels | `#s4` |
| `lib/workspace/NarrowingDialog.svelte:43-50` | the preview naming levels and counts | `#s4`, *Hide* / *Move to* |
| `lib/workspace/UnusedColumnsHint.svelte` | columns where no board is offered | `#s10d`; WRK-05/13 |
| `lib/entries/BoardLevelDialog.svelte`, `boardlevel.ts` | the board's level change | `#s4`, `#s10d` |
| `lib/entrytypes/NewTypeDialog.svelte:14, 29, 85` | the level select over `TYPE_LEVELS` | `#s3`; a type on any level |
| `lib/entrytypes/TypeDialog.svelte:70-71, 157, 165` | a type's level name | `#s3` |
| `views/EntryTypesView.svelte:27, 50-55, 182` | types grouped by the three levels | `#s3` |
| `views/EntryTypeView.svelte:51-60` | a type's level | `#s3` |
| `lib/entries/TemplateEditor.svelte`, `capture/CaptureDialog.svelte` | `rootTypes()` callers | `#s13`; WRK-47/12 |
| `lib/palette/sources.ts:22, 156` | "New <level> in <place>" | P-12; the level's name |
| `views/InstanceTemplatesView.svelte`, `views/WorkspaceSettingsView.svelte` | levels in templates and the workspace's structure | `#s13`, `#s3` |
| `lib/tour.ts:49-99` | the step `levels` (73-81), "one level deeper" (`app.tour.hubs_browse.body`) | rule: the level step only where levels exist (concept §7.8) |
| `views/ItemView.svelte`, `lib/entries/DetailRow.svelte`, `MoveDialog.svelte`, `LinksSection.svelte` | an entry's children, parent, move | `#s7` |
| `views/BacklogView.svelte`, `lib/workspace/placeViews.ts` (`backlog`) | the sprint backlog over the top level | `#s6d` |
| `views/PortfolioView.svelte` | initiatives with progress | `#s8` |
| `views/CollectionTimeline.svelte` | bars of the top level | WRK-49/5 |
| `lib/data/items.svelte.ts:60-122` | loads roots, children per opened row | `#s6`; a level instead of roots |
| `locales/*.json`, 19 keys | the selects over three shapes ([`wording-places.md`](./wording-places.md) 78-96) | P-12; stage S12 |

**Modules (products) in menus, navigation and views:**

| File | What | Scene or rule |
|---|---|---|
| `lib/navigation.ts:99, 186-195, 280-297, 503, 726-730` | product rows, `pages` behind `KNOWLEDGE`, `approvals` behind `SERVICE_DESK`, admin `modules`, `entry-types` | `#s10e`, `#s10h`; `clients.md` §2 |
| `lib/frame/moduleroute.ts:15-45` | route → module (`approvals`, `notes`, `hub-goals-dashboards`) | `clients.md` §2; options in `routeOff` |
| `lib/frame/ModuleOff.svelte` | "this product is off" page | WRK-50/8; options |
| `lib/frame/WorkspaceNav.svelte` | the sidebar's product rows | `#s10e` |
| `lib/create/kinds.ts:46-58`, `CreateMenu.svelte` | the create menu; `page` behind `KNOWLEDGE`, `dashboard` behind `GOALS` | `#s10`; DOC-19/1 |
| `lib/workspace/ModuleSwitches.svelte` | a hub's module switches | `#s10f` |
| `views/ModulesView.svelte` | *Administration → Modules* | `#s10h` |
| `lib/workspace/ModuleOnQuestion.svelte`, `workflowsoff.ts` | the needs and the switch-off question | `#s10f`, `#s10j` |
| `lib/workspace/HubProductLines.svelte`, `HubActivity.svelte` | a hub's products and activity | `#s10f`; P-05 |
| `lib/workspace/PlaceViews.svelte`, `placeViews.ts:89-115` | the layouts a collection offers, product views | `#s10c` |
| `lib/product/home.ts`, `guide.ts`, `switchedon.ts`, `templates.ts`, `frame.svelte.ts`; `views/ProductHomeView.svelte` | product homes, the guide, what a product switched on brings | `#s10e`; the product's card |
| `lib/today.ts`, `views/TodayView.svelte` | Today's sections by module; *More in Hubtask* | rule: concept §7.8 |
| `lib/search/everything.ts`, `HitRow.svelte`, `palette/Palette.svelte` | search sources by module | rule: the search's offer (concept §7.8) |
| `lib/data/modulereads.svelte.ts`, `modules.ts`, `modules.svelte.ts` | module states read | `clients.md` §2; option states |
| `views/NotesView.svelte`, `PagesView.svelte`, `lib/pages/PageEditor.svelte`, `data/reviews.svelte.ts`, `views/ContentsView.svelte`, `App.svelte` | notes and pages behind `KNOWLEDGE` | `#s12`; DOC-19 |
| `views/PostsView.svelte`, `PostView.svelte` | posts (Knowledge needed) | `#s10e` |
| `views/ApprovalsView.svelte`, `PortalApprovalsView.svelte`, `lib/servicedesk/DeskHome.svelte`, `views/ProfileView.svelte` | approvals and delegations under the desk | rule: approvals under Workflows, WRK-50/15 |
| `views/DashboardView.svelte`, `GoalsView.svelte`, `lib/goals/WidgetEditor.svelte`, `data/goals.ts` | dashboards under Goals | rule: Insight, WRK-50/15 |
| `views/GoalView.svelte`, `GoalResultsView.svelte` | a goal | rule: copy of a goal (base functions) |
| `views/WhiteboardsView.svelte`, `TrashView.svelte`, `lib/phone.ts`, `data/lifecycle.ts`, `data/links.ts`, `pages/LiveEmbed.svelte` | boards as objects | rule: copy and move of a board; *Sessions*, *Comments* |
| `views/CmdbView.svelte`, `AssetClassesView.svelte`, `AssetSourcesView.svelte`, `lib/assets/Inventory.svelte`, `CiDetail.svelte`, `entries/MentionDialog.svelte` | objects | rule: export and copy of an object |
| `views/SprintView.svelte`, `BacklogView.svelte` | sprints (Planning) | `#s6d`; *Sprints* option |
| `views/TimeView.svelte`, `TimeSettingsView.svelte` | time | rule: export of time records while off |
| `views/AgentsView.svelte`, `AgentsSettingsView.svelte` | agents | *Every act approved* (WRK-50/13) |
| `views/ChangesView.svelte`, `data/workflows.svelte.ts`, `entries/entrysteps.ts`, `data/entrytypes.svelte.ts` | workflows and types behind `WORKFLOWS` | `#s10j`; *Types and forms* |
| `views/AdministrationOverviewView.svelte`, `WorkspaceSettingsView.svelte` | the overview's module lines; working hours under the desk | `#s10h`; working hours base (concept §7.3) |
| `views/ServiceDeskView.svelte`, `PlaceSettingsView.svelte`, `ItemView.svelte` | desk parts of a hub and an entry | `#s10f`, `#s7` |

## Findings

Gaps found in S0 that are bigger than one step. Kept here instead of issues while the build is
local. F-1 is outside this concept and becomes a `finding` issue when the branch is pushed; F-2 and
F-3 are closed in stage S4 (choice 8).

* **The `entry_type` filter cannot use `wi_entry_type_idx`** (premise 48), and a CASE form would not
  either: the index is on the plain column, so only a bare `wi.entry_type = $k` reads it, which needs
  the use case to resolve a system key as `level` does (choice 111). Not changed; P9 measures it.

* **F-1 Migration 0336 did nothing on a managed database.** Where the migrator is neither
  superuser nor `BYPASSRLS` and hubs, saved views or rules existed before 0293, those rows still
  have no handle or key (premise 9). The fix is a new batched migration with the `_backfill`
  policy (`specification/data.md` §1) and a test in `managed_postgres_test.go` that seeds rows
  before 0293 - a data migration, so not a step of this build.
* **F-2 Goals, dashboards, sprints, releases and time records are deleted for good.** No trash and
  no restore (premise 11), against "trash and restore" as a base function of every object
  (concept §7.3). Closed in this build, stage S4 (choice 8): a trash with restore per kind.
* **F-3 Goals, dashboards, sprints, releases, time records and a post's own settings keep no
  history of their own** (premise 11), against "history" as a base function of every object
  (concept §7.3); their changes are in the audit trail only. Closed in this build, stage S4
  (choice 8): their history shown from the audit trail of the object.
* **`TestADetachedReadLeavesTheCallersTransactionAlone` failed under load** (fixed in S2): its 50 ms
  deadline covered the whole detached read - acquiring a connection and `SELECT pg_backend_pid()` -,
  so in a full `make gate-integration` it fired before the statement it means to cancel (twice on
  this branch, once in S1). The read now opens with 10 s and the 50 ms bound only the `pg_sleep(1)`,
  which the test also asserts is cut; green alone with `-count=10`.
