# Levels — the cut of the build

How the concept is built whole on one branch and enters `main` as one pull request, on the owner's
word (`AGENTS.md`, concept mode; `.agents/skills/build-concept/SKILL.md`). For the steering session
and each stage's worker. The traceability from every concept section and check to its stage and
test is in [`README.md`](./README.md) §7.

## 1. How the stages run

- **One worker at a time.** The steering session gives each stage to one fresh worker with the
  stage's sections of this specification and what "done" means for it. The steering session builds
  nothing itself. A reviewer or research agent that changes no file may run beside the worker; never
  two full local verification runs at once.
- **The checkpoint after every stage.** The steering session runs the checks itself and takes no
  green result from a report:
  1. `make check`;
  2. the stage's walks, `make e2e SUITES="<suites>"` (stages with screens);
  3. the independent review of the stage's diff by a fresh agent (`review-change`), for stages with
     screens with the comparison of [`clients.md`](./clients.md) §7;
  4. one CI run on the pushed branch, started by hand: `gh workflow run ci.yml --ref <branch>`,
     its id read once with `gh run list --workflow ci.yml --branch <branch> --event workflow_dispatch --limit 1`,
     watched in the background with `gh run watch <id> --exit-status`. The next stage starts
     meanwhile; a red run is fixed before that stage goes on.

  The first three pass before the next stage starts. Findings are fixed before the next stage.
- **Commits** are by concern, each with a Conventional Commit title and the trailer
  `Task: levels`, each building, its tests beside the code. History is rewritten only while the
  pull request is a draft.
- **Hand-over.** A worker pushes and names the next step on the draft pull request before its
  context passes about 250 000 tokens; the next worker starts from the draft's steps and
  `make check` (`resume-work`).
- **Rule 11.** `api/openapi.yaml` first, then `make generate` (no diff may remain), then the code;
  never a hand-edited generated file.
- **Documents** change in the stage that changes their rule (§4); the words of concept §8 in S12.

## 2. The order, and why server capabilities come before the design system

The skill orders a concept with screens: inventory; the design-system foundation, then the shared
server capabilities; families; a coherence pass; the presentation. Here the shared server
capabilities (S1–S4) come **before** the design-system foundation (S5), as decided (O-K). The
reason, which the draft pull request states: the measurement of progress and grouping on the
largest board in S2 decides what a group head and a card receive — progress in the same response,
or read per page of groups — and therefore the data shape of `GroupHead`, `ParentChip` and
`WorkItemCard` (concept §15 point 5: measured "before the views of stage S7 draw it"). A component
built first would be built against a shape that the measurement may change.

**The server stages are cut by area** (decided), as the skill's "shared server capabilities" split
into areas: levels and hierarchy (S1), views and grouping (S2), products and options (S3), the base
— notes and the functions of every object (S4). Each area carries its own part of the contract,
its migrations, its domain types, its use cases, its doors, its sync and its tests, so each stage
ends with an area that works through every door — never all migrations first and all endpoints
later. Two things go first because later areas need them: the **option gate** (`Descriptor.Option`,
`usecase.Field.Option` and the middleware) is built in S1, before the first operation that needs it
(`createLevel` under *Own levels*); and the **release gate**, which S1's writes and S11's templates
wait for.

**The sync and the replica.** The server's sync — the entity `level`, its walk kind, the entry's
`level` and `part_of_id`, the `setting` record's options and `collection_id`, `moduleOf` — is built
in the server stage of its area. The web app's replica (`packages/sync-engine/src/schema.ts`,
`apps/webapp/src/lib/data/replica.ts`) is built in the client stage that draws it. One line cannot
wait: `TestTheWebAppDecidesEveryWalkedEntity` (`test/architecture/syncvocabulary_test.go:15-37`)
fails a walk kind without its `case` in `apps/webapp/src/lib/data/live.ts`, so S1 adds
`case 'level':` with the walk kind, naming the reads its record makes stale.

## 3. The stages

### S0 — Inventory and specification

| | |
|---|---|
| Depends on | the owner's word; the concept README and `mockups.html` corrected by the worker before the build (the corrections are listed in [`README.md`](./README.md) §3) |
| Scope | **The inventory**: every view, menu, dialog, deeper page and message that names or assumes a level, a module or the five-level claim — the 58 web app files containing `'TASK'`, the selects over the three shapes (recounted: 18 or 19), the tour's steps (`lib/tour.ts:49-99`), `ModuleSwitches.svelte`, `ModulesView.svelte`, the create menu, the navigation rows — each mapped to a scene of [`clients.md`](./clients.md) §1 or to a rule; written into the draft pull request's description as a table. **"Before" captures** of each on `main` at desktop and 390×844 (shown, not committed). **The 84 wording places** of concept §8 recounted on `main` with file and line, the list beside the concept. **The use cases**: UC-WRK-47, 48, 49, 50 in `docs/usecases/work/`, UC-DOC-19 in `docs/usecases/knowledge/`, written in full in the form `docs/usecases/README.md` asks, with D1–D7, `state:` drafted; the changed ones rewritten: UC-WRK-03, UC-WRK-05 (checks 11, 13, *Where it ends*), UC-WRK-17, UC-WRK-23 (check 4), UC-WRK-24, UC-FLW-01 (lines 31, 51), UC-TIM-01 (line 18), UC-PLN-06, UC-GOL-03 (the roadmap on a level, and check 15: public roadmaps become Goals' option *Public roadmaps*), UC-GOL-04, UC-DOC-06, UC-DOC-07, UC-DOC-17, UC-DOC-18, UC-INS-21 (Goal, checks 2–14, *Where it ends*), UC-SVC-08, 09, 10, UC-CNV-05 (sessions with votes and a timer are Whiteboards' option *Sessions*), UC-CNV-09 (comments on a whiteboard are Whiteboards' option *Comments*); each change named in the description by the concept's release. **The design brief** (concept §15, with this specification's corrections) in the draft pull request. **Open items of [`README.md`](./README.md) §5 that S0 resolves**: migration 0336 on a managed database (`test/integration/managed_postgres_test.go`); whether a hub's own entry types reach every member; where the chat bot door is (`core/port/chatbot` exists; its adapter is read); which use case each intake door calls; whether goals, dashboards, sprints, releases and time records are deleted for good and which kinds keep no history; each answer written into the description, each gap that is bigger than one step opened as a `finding` issue |
| Concept | §1, §2, §8 (inventory), §9 (written), §13 (stage S0), §14, §15 |
| Checks | none proven; all written |
| Tests and walks | none |
| Checkpoint | `make gate-docs`; `make gate-pr BODY=<file> TITLE="<title>"` on the draft description; the independent review of the use case texts against the concept |

### S1 — Server: levels and hierarchy, with the option gate and the release gate

| | |
|---|---|
| Depends on | S0 |
| Scope | **Contract** for this area first (rule 11): [`contract.md`](./contract.md) §2 (levels, the bounds, `levels.hub_full`, `levels.hub_bound`), §3 (the entry's `level`, `part_of` without an id out of reach, `progress`; `changeEntryLevel`; the parent in another place; `moveWorkItem`'s `target_level`; bulk), §4 (`ladder`, `board_placing`, the old members, presets' rungs), §11, §12 (the entry's events), the codes of §14 this area names; `make generate`, `make api-client`. **Data**: migrations 0451–0457 of [`data.md`](./data.md) §3 with `db/schema.sql` (and `wi_due_open_idx`); the queries of §8.2 for levels, ladders, parents, the rank checks, progress on an entry and the board; repositories; backup export and import and the archive records of §11; the data catalogue rows. **The release gate** (data §7): the port `CompatibilityFloor`; the migrator's floor for a new installation; `test/dbtest.Migrate` running `cmd/migrate up` alone. **The option gate, first** (decided): `module.Option` and its resolution (D-13 for *Own levels*, D-14), `Descriptor.Option`, `usecase.Field.Option`, the middleware with `placeOf`, the object map complete (a sprint and an approval to their collection), every option lookup that cannot resolve closed, the architecture test of [`application.md`](./application.md) §3.2; the other options attach in S3. **Domain** D-1 to D-12 (application §1.2). **Use cases**: the hierarchy factory (§2.1); the level use cases and the structure writes with `ladder` (§2.2); the board level in two steps (§2.2); `moveContainer` and `levels.hub_bound`; `ChangeEntryLevel` and the create default (§2.3); the parent in another place, the purge's clearing and the rank both ways on every path that changes a level (§2.4); progress on an entry (§2.5); the roll-up at depth + 1 (§1.3); automation's action and condition. **Doors**: the MCP tools, `hubctl` commands and OData members of these operations; the configuration document's `levels` section and `structure.ladder`; each door of [`security-performance.md`](./security-performance.md) §2 creating on the default level. **Sync**: the entity `level` and its walk kind, the entry's `level`, `part_of_id` only to readers of the parent ([`contract.md`](./contract.md) §16); `case 'level':` in `live.ts` (§2). **Load**: the seed of `test/load` with a ladder and this area's `capacityPaths` |
| Concept | §4, §10.1 (levels, the parent, the floor), §10.3 rows of the hierarchy, §10.4 |
| Checks | WRK-47/1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16 (server halves); WRK-48/1, 2, 3 (on the entry), 4, 5 (server halves) |
| Tests | the table tests of [`application.md`](./application.md) §1.2, D-1 to D-12; migration tests: the root CHECK dropped by `conkey` on PostgreSQL 15 and 16 and a survivor failing the file, the CHECK `bucket_id IS NULL OR type='TASK'` kept, each constraint `NOT VALID` after 0455, each validation; `cmd/migrate/up_test.go` (`TestANewInstallationStartsAtItsNewestMigration`, `TestAnUpgradeKeepsTheFloorItsMigrationsSet`); `release_gate_test.go` (open on a new database, closed after `MigrateTo(450)`); `level_repository_test.go` (system rows written by the first own level, one key per move, the bounds with archived levels left out); `levels_unchanged_workspace_test.go` against a copy of today's fixtures; `levels_doors_test.go` (every door, *Own levels* off); `ladder_test.go`; `board_level_change_test.go` (inline up to 5 000, a job above, *Without column* meanwhile, a failed batch retried); `ChangeEntryLevel_test.go`; `PartOf_test.go`, `part_of_test.go` (a second reader gets no id, the rank both ways, a loop through a tree parent, the purge's history line); `progress_reader_test.go` (the entry: member, entry guest, requester, reader without the parts' collection); `CompleteWorkItem_test.go` twelve deep with a rule; `level_without_type_test.go`; `entry_type_level_key_test.go`; `structure_old_members_test.go` (C-3); `setting/ModuleGate_test.go` per input kind and closed lookup; `sync_level_test.go` (records, no id to a non-reader); one cross-tenant negative per repository method ([`data.md`](./data.md) §10); `BackupImportColumns_test.go`; `make gate-upgrade` |
| Measured | durations of 0453, 0456, 0457 on the 10⁶ database; `board_on_level`, `board_level_change`, `move_level_batch`, `complete_twelve_deep`, `level_in_use`, `parts_broken_by_rank`, `gated_call` ([`data.md`](./data.md) §9), written to `docs/evidence/` |
| Checkpoint | `make check`; `make generate` leaves no diff; `make verify`; review; CI by hand |
| Documents | `domain-model.md` §1 (the closed set of three becomes shapes), §2 (shapes, levels, ladder rules L-1 to L-9), §3.4 (`level`, `part_of_id`), §3.5 (`Level`), §3.5a (the board's level), §4 (events gain `level`, `part_of_id`), §5 (this area's use cases); `offline-sync.md` §4 (entity `level`, `part_of_id` to readers of the parent); `versioning-release.md` §4 (a new installation's floor; the scheduled contract step of the following release); `automation.md` §2 (roll-up causation); `security.md` §10 and T-36; `docs/privacy/data-catalog.md`; `backup-restore.md` §8.4; `known-traps.md` ("level" means three things in code, until the names of [`application.md`](./application.md) §1.1 hold it) |

### S2 — Server: views and grouping

| | |
|---|---|
| Depends on | S1 |
| Scope | **Contract**: [`contract.md`](./contract.md) §5 (the fields, `groups_cursor` and its order, `with_ancestors`, `rollup` and `rollup_truncated`, `expand`), §6 (`dropItemOnGroup`; `addColumns`, `removeColumns`, `switchBoard` deprecated), the presets of §4 (C-4); `make generate`. **Data**: migration 0459, the views rewrite (data §6.3); the compiler's fragments and the grouping strategies of §8.1 and §8.3, *Without <level>* as no ancestor on that level at all; `DescendantFigures` under the reader's anchor rule, at most 10 000 below. **Domain** D-5, D-15 (*This week* by the hub's own calendar, else the workspace's working hours), D-16. **Use cases**: the reads of [`application.md`](./application.md) §2.6 with group heads and their progress; `MaxGroups`; the sprint backlog and the roadmap on a level; the CSV's level name; saved views without a new refusal; §2.7. **Doors**: MCP tools and `hubctl` commands of these operations; the query language's `level:`, `parent.any:`, `ancestor.<key>`. **Sync**: nothing new — the views rewrite reaches devices on their next online open |
| Concept | §5, §7.4, §10.3 rows of the views |
| Checks | WRK-47/7 (the group head and the CSV); WRK-48/3 (group heads); WRK-49/1, 2, 3, 4, 6, 7; WRK-50/2, 3, 4 (server halves) |
| Tests | `Compiler_test.go`; `FuzzCompile` seeds for `level:` and `ancestor.<key>`; `grouping_test.go` (a hidden parent in one *Not available* group; *Without <level>* only for entries with no such ancestor, whatever page their ancestor is on; the cursor's order; 200 groups); `Rollup_test.go`; `progress_reader_test.go` (group heads; sums under the anchor rule; `rollup_truncated` above 10 000); `BoardDrop_test.go`; `DropItemOnGroup_test.go`; `AddColumns_test.go`; `Presets_test.go`; `structure_views_backfill_test.go` (exact and reordered values, under a migrator bound by forced row security, a killed run resumed); `planning/Sprints_test.go`; `goal/Roadmap_test.go`; `ExportItems_test.go` (the name column); cross-tenant: no group key of another workspace |
| **Measured** | `make capacity ITEMS=1000000 TENANTS=200` and `ITEMS=10000000 TENANTS=2000` with `HUBTASK_LOAD_EXPLAIN=1` over `list_level`, `group_by_parent`, `group_by_ancestor`, `group_by_labels`, `group_by_due`, `progress_page`, `rollup_page`, against the budgets of [`data.md`](./data.md) §9; the duration of 0459; results under `docs/evidence/` and in `observability-reliability.md` §13.2. A path over budget gets its measured-first index or bound in this stage, **before S5** |
| Checkpoint | `make check`; `make verify`; review; CI by hand |
| Documents | `api-guidelines.md` §3, §3.1 (`level:`, `ancestor.<key>`); `domain-model.md` §3.5a (columns as the list's structure), §5 (this area's use cases); `observability-reliability.md` §13.2 |

### S3 — Server: products and options

| | |
|---|---|
| Depends on | S2 |
| Scope | **Contract**: [`contract.md`](./contract.md) §7 (`INSIGHT`, the option schemas and operations, `hubs_using`), §7.4 (approvals, dashboards), §10 (bundles); the codes of this area; `make generate`. **Data**: migration 0460, the options backfill with *Types and forms* where entry types are configured and `module.insight` (data §6.1, §6.2); `CountHubsUsingModules`, `CountOptionReach`. **Domain** D-13 for every option, D-14. **Use cases**: every option of [`application.md`](./application.md) §3.1 attached to its descriptors and fields, `CreateWorkItem.entry_type` never for a system type's key; `setModuleOption`, `setModuleStandardSet`, the reach preview, pinning; the three moves (§3.4) with `TakeStep` fail closed; *Every act approved* in admission (§3.6); *Sessions* on the realtime door or the known-traps entry (§3.7); the findings of §6 on the realtime door and the alert intake, each test first; bundles `add_only`, `relevel` (the rank both ways), `adds`; `ModuleState.bundle` and the *Started from* record. **Doors**: MCP tools, `hubctl` commands; the configuration document's `modules.options` and `collection_options`. **Sync**: the `setting` record's options and `collection_id`; dashboards leave the Goals case of `moduleOf` |
| Concept | §7.1, §7.2, §7.5, §7.6, §7.8 (bundles), §10.3 rows of the modules; the owner's decisions of 2026-11-25 |
| Checks | WRK-50/5, 6, 7, 8, 9, 10, 12, 13, 15, 16, 17 (server halves) |
| Tests | `Module_test.go`; `ModuleGate_test.go` for every option; `option_lock_doors_test.go`; `TakeStep_test.go` (approval fail closed); the resolution table of [`application.md`](./application.md) §3.2 end to end; `module_options_backfill_test.go` (a migrator bound by forced row security; agents `AVAILABLE`; help articles; *Types and forms* where entry types are configured; the four flags kept); `collection_options_test.go`; `option_off_keeps_data_test.go`; `standard_set_test.go`; `config/Plan_test.go` (`add_only`); `knowledge/Posts_test.go` (a hub with Posts alone); approvals without the desk; dashboards without Goals, a workspace dashboard by the workspace's `INSIGHT`; the realtime and alert findings; `make gate-upgrade` with the option and Insight rows present |
| Measured | the duration of 0460; `hubs_using`, `option_reach` |
| Checkpoint | `make check`; `make verify`; review; CI by hand |
| Documents | `security.md` §4 (T-35, T-37); `domain-model.md` §3.11 (dashboards under Insight), §5; `configuration.md` §8 (bundles on an existing hub), §9 (options in the `modules` block); `offline-sync.md` §3.1 (the setting record with options); `known-traps.md` (whiteboard sessions where the server cannot hold them); `docs/reference/settings-matrix.md` and `docs/audit/event-matrix.md` by `make generate` |

### S4 — Server: the base — notes and the functions of every object

| | |
|---|---|
| Depends on | S3 |
| Scope | **Contract**: [`contract.md`](./contract.md) §7.4 (notes, business calendars, exports), §8 (base functions), §9 (a note and an entry); `make generate`. **Data**: no migration. **Use cases**: the Knowledge split (§3.3) with the page finder dropping its Knowledge requirement; working hours ungated (§3.5); the base functions built (§4): `ExportCis`, the two moves to another hub with their pre-checks, the three copies, export while off; note ↔ entry and the seed's note (§2.8); the import's path (§5), its re-levelling checking the rank both ways. **Doors**: MCP tools, `hubctl` commands |
| Concept | §7.3, §7.9, §10.3 rows of the base |
| Checks | WRK-48/6; DOC-19/1, 2, 3, 5, 6, 7; WRK-50/1, 18 (server halves) |
| Tests | `knowledge/Notes_test.go` (roles, private hubs off, versions, the flat list); the page finder with Knowledge off; `servicedesk/Calendars_test.go`; `export_while_off_test.go` (and a reader without READ); `move_to_hub_test.go` with the previews; `CopyWhiteboard_test.go`, `CopyCi_test.go`, `CopyGoal_test.go`; `ExportCis_test.go`; `note_entry_test.go`; `Provision_test.go`; `importer/IssueTracker_test.go` (an epic with issues) and an import of rows deeper than twelve; `ExportPage` on a post's page |
| Checkpoint | `make check`; `make verify`; review; CI by hand |
| Documents | `domain-model.md` §3.7 (business calendars base), §3.8 (notes base, the Wiki its depth), §5; `configuration.md` line 331 (`raid_item`); `offline-sync.md` §13 (notes without the Knowledge switch); `known-traps.md` (the file import passes no gate) |

### S5 — Design-system foundation

| | |
|---|---|
| Depends on | S2 (the measured data shape), S4 |
| Scope | the components of [`clients.md`](./clients.md) §3 with their stories; the replica's types in `packages/sync-engine/src/schema.ts` ([`clients.md`](./clients.md) §5) |
| Checks | none directly |
| Tests | `pnpm -r build && pnpm -r lint && pnpm -r typecheck && pnpm -r test`; each story in `make workbench` |
| Checkpoint | the review compares each story with its scenes; CI by hand |
| Documents | `docs/design/design-system.md` (each new component's rule; the breadcrumb's collapse rule at line 337) |

### S6 — Family: structure

| | |
|---|---|
| Depends on | S5 |
| Scope | scenes `#s3`, `#s4`; the level editor, under the release gate with its section message; the ladder in a hub's and a collection's settings and *Customise → Levels*; the preview with *Hide* and *Move to*; the board level change and *Without column* while it places; the presets; the replica's levels (`replica.ts` answers `GET /levels`, offers levels offline by the ladder) |
| Checks | WRK-47/2, 3, 4, 5, 6, 7 (the refusal's name), 9, 13, 15, 16 (client halves) |
| Tests | the replica test with a four-level ladder (concept §10.4): created offline on each level, synced, the same tree read back |
| Walks | `levels`, `ladder`; `boardlevels` changed |
| Checkpoint | `make check`; `make e2e SUITES="levels ladder boardlevels"`; review with the mockup comparison; CI by hand |
| Documents | `user-experience.md` (the level editor's place under *How we work*) |

### S7 — Family: views

| | |
|---|---|
| Depends on | S6 |
| Scope | scenes `#s5`, `#s6`, `#s6c`, `#s6d`, `#s6e`, `#s9`, `#s10c`, `#s10d`; the view panel's *Show*; list, tree, board by parent, board of a level, timeline and roadmap by level, sprint backlog, cards with parent chip and progress; the view bar's ＋ with every layout, *For me* and *For everyone*; the writing drop; columns as structure; the rolled-up columns |
| Checks | WRK-47/7 (group head, filter chip, CSV); WRK-49/1–7; WRK-50/2, 3, 4 (client halves) |
| Walks | `levelviews`, `boardbyparent`, `boarddrops`, `freeviews`; `board` changed; the board's timing for 200 groups recorded |
| Checkpoint | `make check`; `make e2e SUITES="levelviews boardbyparent boarddrops freeviews board"`; review with the comparison; CI by hand |

### S8 — Family: parents across places

| | |
|---|---|
| Depends on | S7 |
| Scope | scenes `#s7`, `#s8`; the field *Parent* (tree or another place, *Not available*), *Change level to <level>* in the entry's ··· menu — disabled offline with its reason —, the children as a checklist; the portfolio's lists with progress; the import of an epic and its issues in the web app's import dialog; the replica's `part_of_id` and progress offline from the rows the device holds |
| Checks | WRK-48/1–6 (client halves); WRK-47/11 (client half) |
| Walks | `parentacross`; the import walk changed |
| Checkpoint | `make check`; `make e2e SUITES="parentacross"` and the import walk; review; CI by hand |

### S9 — Family: products and options

| | |
|---|---|
| Depends on | S8 |
| Scope | scenes `#s10f`, `#s10g`, `#s10h`, `#s10i`, `#s10j`; *Administration → Products* with `hubs_using`; a hub's *Settings → Products* with *Started from*; a collection's *Customise → From this hub's products*; bundles on an existing hub; approvals without the desk; Insight's screens; Lists and Notes shown as *Always on*; the replica's `setting` record with options |
| Checks | WRK-50/6–12, 15, 16, 18 (Lists and Notes *Always on*) (client halves) |
| Walks | `products`, `bundleexisting`; `approvalsinbox`, `goalswalk`, `admingates` changed |
| Checkpoint | `make check`; `make e2e SUITES="products bundleexisting approvalsinbox goalswalk admingates"`; review with the comparison; CI by hand |
| Documents | `user-experience.md` §2.8 (the product's card), §3 (P-17 reworded) |

### S10 — Family: the base and the start

| | |
|---|---|
| Depends on | S9 |
| Scope | scenes `#s10`, `#s10e`, `#s12`; the note's gate in the client, the navigation, the one button, *My notes*, the seed's note, the starter's purposes as bundles, *More in Hubtask*, the search's offer, note ↔ entry, Posts without the Wiki, move a note or a board to another hub, copies and the export of objects in their screens; the tour checked against the base; notes in the replica read-only offline, without the Knowledge switch |
| Checks | DOC-19/1–7; WRK-50/1, 5, 18 (the base functions in their screens) (client halves) |
| Tests | the replica test of DOC-19 check 7: a hub's note read offline, a write refused offline with the notice |
| Walks | `notesbase`, `basefunctions`; `create`, `createhub`, `posts`, `producttour`, `tourstarter`, `container` changed |
| Checkpoint | `make check`; `make e2e SUITES="notesbase basefunctions create createhub posts producttour tourstarter container"`; review with the comparison; CI by hand |

### S11 — Templates

| | |
|---|---|
| Depends on | S10 |
| Scope | scene `#s13`; the 37 shipped templates (`core/application/service/config/shipped/*.json`) as bundles: the ladders of concept §6 with their entry types on their levels, the views, samples and pages; household, shopping, travel and habit stay one level and switch on no product they do not use; `classic_project` gains `raid_item`; each reworked template as a new `version` with `requires_floor`, its version from `main` kept under `shipped/previous/`, and the gallery's *The new version arrives with the next update* ([`data.md`](./data.md) §7); the template lint: no bundle switches on a product or option it does not use, every ladder valid, every view's level on the ladder, a previous version beside every file with `requires_floor` |
| Checks | WRK-49/8; WRK-50/14 |
| Tests | the template lint; a hub made from Scrum, scaled agile, portfolio and classic project shows its ladder and views without a setting touched; with the floor below 451 the gallery answers the previous versions with `update_waiting: true` |
| Checkpoint | `make check`; review; CI by hand |
| Documents | `docs/backlog/suite/configuration/standards.md` where a template now ships what it promised |

### S12 — Words

| | |
|---|---|
| Depends on | S11 |
| Scope | the 84 places of concept §8 as recounted in S0; the website (`apps/website/src/routes/+page.svelte` 135-138, the hero, the *5*, *Five levels, one shape*, the five cards, the footer, the product page, `Levels.svelte` → the three ladders); the 17 AI prompts as new versions; the documents of §4 not yet changed; the GitHub description and topics (named to the owner; changing them is a repository setting the owner does); the new ADR |
| Checks | none; `make gate-docs` |
| Checkpoint | `make check`; `make gate-docs`; the website builds; review; CI by hand; the ADR named to the owner |

### S13 — Coherence pass

| | |
|---|---|
| Depends on | S12 |
| Scope | one fresh reviewer walks the whole inventory of S0 across the families, with full and with empty content, at desktop and 390×844, light and dark, against every scene |
| Walks | `levels390` and every walk of S6–S10 |
| Checkpoint | every finding fixed; `make check`; CI by hand |

### S14 — Presentation

| | |
|---|---|
| Depends on | S13 |
| Scope | `make demo` locally against a database made fresh by `make dev-down` and `make dev`, so the release gate is open ([`data.md`](./data.md) §7): one workspace per ladder — Scrum team, scaled agile, portfolio with two team hubs, classic project — and one empty workspace (`DEMO_EMPTY=1`); the address and the sign-in are given to the owner in the conversation, never committed. The pull request leaves draft only after the owner has walked it and the close of `finish-pull-request` (template complete with *Premises* and *Review*, use cases' `state:`, `checked_by:` and *Today* moved, `make gate-pr`) |
| Checkpoint | the owner's walk; the merge waits for the owner's word |

## 4. Documents updated on the branch

| Document | What changes | Stage |
|---|---|---|
| `README.md` (root) | lines 3, 7-8, 65-66: the sentence and the model line | S12 |
| `AGENTS.md` | line 8, "a task manager with five levels" | S12 |
| `docs/vision/vision.md:10-13` | the model line — the owner's file, only by decision O-8 | S12 |
| `docs/architecture/arc42.md` | §1 (37-38, 51), §1.1, §1.2 (78), §4 (193), §5.2 and §5.3 (Level, ladder; Insight), §6 (create with a ladder, roll-up), §8.1, §8.18 (levels offline), §8.19 (level editor, Products), §9 (ADR list), §11 (import outside the gate; progress cost), §12 glossary (631-637: level, ladder, shape, product, option, bundle, note) | S1 (§5, §6, §8), S12 (the rest) |
| `docs/architecture/domain-model.md` | §1, §2, §3.4, §3.5, §3.5a, §3.7, §3.8, §3.11, §4, §5 | S1–S4 as listed in §3 |
| `docs/architecture/security.md` | §4 T-35 to T-37; §10 roll-up depth | S1 (T-36, §10), S3 (T-35, T-37) |
| `docs/architecture/observability-reliability.md` | §13.2 load results | S1, S2 |
| `docs/architecture/offline-sync.md` | §3.1 the setting record with options; §4 entity `level`, `part_of_id` to readers of the parent; §13 notes | S1 (§4), S3 (§3.1), S4 (§13) |
| `docs/architecture/automation.md` | §2 roll-up causation + 1 | S1 |
| `docs/architecture/api-guidelines.md` | §3, §3.1 `level:`, `ancestor.<key>` | S2 |
| `docs/architecture/configuration.md` | §8 bundles on an existing hub; §9 options in `modules`; line 331 `raid_item` | S3 (§8, §9), S4 (line 331), S11 |
| `docs/architecture/versioning-release.md` | §3 release notes (O-15, C-2 to C-5, C-10; a new installation has the release gate open, an existing one opens it with the following release, and until then the gallery offers the reworked templates' previous versions); §4 a new installation's floor, and the following release's floor migration with the backfills run again | S1 (§4), S12 (§3) |
| `docs/architecture/user-experience.md` | line 47; §3 P-17; §2.8 the product's card; the level editor's place under *How we work* | S6, S9, S12 |
| `docs/architecture/known-traps.md` | the import outside the gate; "level" in three meanings; whiteboard sessions where unheld | S1, S3, S4 |
| `docs/architecture/backup-restore.md` | §8.4 a restore waits for a rollout | S1 |
| `docs/design/voice-and-tone.md:72`; `docs/design/design-system.md` §4 Wave 2 (`Breadcrumb`) and new components | "any of five levels"; the breadcrumb; the components | S5, S12 |
| `docs/privacy/data-catalog.md` | rows `level`, `entry_type`, `link_type`; cells on `work_item` | S1 |
| `docs/audit/event-matrix.md`, `docs/reference/settings-matrix.md` | generated by `make generate` | S1–S4 |
| `docs/adr/ADR-0117-…md` (the next free number; the last is ADR-0116) | levels over three shapes (supersedes ADR-0006's level list); products with options (extends ADR-0109); notes and boards move to another hub through a pre-check (supersedes ADR-0100's consequence line 49-50, keeping its decision 5); named to the owner; its rules land in `domain-model.md` §2 in the same pull request | S12 (drafted in S0 with the brief) |
| `docs/usecases/…` | the new and changed use cases of S0; `state:`, `checked_by:`, *Today* at the close | S0, S14 |
| `api/openapi.yaml` | line 10 summary; three event descriptions | S12 |
| `apps/webapp/package.json`, `README.md`, `AGENTS.md`, `main.ts`; `Embed.go` | "the to-do application" → "the web app" | S12 |
| `k8s/Chart.yaml:3`; three issue forms | the sentence | S12 |
| the 17 AI prompt files | new versions saying what Hubtask is | S12 |
| `docs/backlog/levels/README.md` | marked built; premises corrected | S14 |
