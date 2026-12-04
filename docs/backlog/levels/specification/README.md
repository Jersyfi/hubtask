# Levels — the technical specification

The concept [`../README.md`](../README.md) analysed wherever it reaches the system, to the level the
architecture documents set, so that a builder who reads the concept and these files implements it
without asking. Every statement about today's code was read at **`8212b2061`** (`origin/main`,
2026-11-25) and names its file and line. What was not measured says in which stage it is measured.
The owner's decisions O-1 to O-16 of concept §11 are taken by the word that releases the concept;
the orchestrator's decisions of 2026-11-25 on the four analyses, the owner's feedback of the same day
included, and on the second independent review's 28 findings are carried into these files.

## 1. The files

| File | What it holds | Read by |
|---|---|---|
| this file | the index, the corrections to the concept, the choices made, what is left open, the traceability | the steering session; every worker first |
| [`data.md`](./data.md) | the tables today and after; the DDL; the migrations in order with their locks (rule 12) and their stage; the backfills with the forced-row-security patterns; the views rewrite in four places; the release gate and a new installation's floor; the indexes and the reads they serve; the rule-9 bound; no N+1; the cross-tenant tests; retention, backup, export, erasure; the budgets and how `make capacity` measures them | the workers of S1 to S4 |
| [`contract.md`](./contract.md) | every new and changed operation with its OpenAPI fragment, permission, gate, ETag and idempotency, pagination and the group bound; every problem code with status and its English and German message; compatibility C-1 to C-10; events; every door; the sync payloads | the workers of S1 to S4 |
| [`application.md`](./application.md) | the domain types and their table tests; every use case added or changed; the products, options and the gate's resolution; the Knowledge split; the three moves; the base functions of every object; the import's path; the findings fixed on the branch; audit actions and verbs | the workers of S1 to S4 |
| [`security-performance.md`](./security-performance.md) | authorisation per operation; the lock on every path that makes something; what must not leak and its tests; threats T-35 to T-37; the hot paths against the SLOs | every worker; every reviewer |
| [`clients.md`](./clients.md) | every web app screen mapped to its mockup scene and checks; stores; design-system components and stories; translation keys; the replica; the walks; the comparison per screen | the workers of S5 to S10; the reviewers |
| [`build.md`](./build.md) | the stages S0 to S14 — the server stages S1 to S4 by area — with scope, sections, checks, tests, walks, checkpoints, dependencies; the documents updated on the branch | the steering session; every worker |

## 2. The base

| | |
|---|---|
| Commit | `8212b2061` on `main`, 2026-11-25 |
| Highest migration | `0450_workspace_branding_validate.sql`; the build starts at 0451 |
| Highest ADR | ADR-0116; the build's is ADR-0117 |
| Highest threat | T-34 in `security.md`; the build adds T-35 to T-37 |
| Free use case numbers | UC-WRK-47 to 50 in `docs/usecases/work/`; UC-DOC-19 in `docs/usecases/knowledge/` |
| Translation keys | 16 661 per language |

## 3. Corrections the concept needs before the build

The concept's README and mockups were corrected on 2026-11-25 by the worker who prepared them for
the build; each correction is named under *Premises* in the pull request. The list stays as the
record of what changed.

1. **§4.3, §10.1 (row *part_of*), §10.4 (row *a parent across collections*), §14 item 9 (rule 3)**:
   the parent in another place is the column `work_item.part_of_id`, not a link of a system type —
   `entry_link.own_type` is a generated column over the six system keys
   (`db/schema.sql:1992-1994, 2009-2010`). It travels as a field of the entry's record. Nothing a
   person sees changes.
2. **§7.5** becomes the catalogue of [`application.md`](./application.md) §3.1: a *Core* column;
   Lists and Notes as two fixed products, *Always on*; the base functions of every object named
   above the table; Workflows' core statuses and steps; Planning's core Schedule and plan import,
   *Plan import and export* gone; the Wiki's core page tree and templates, its option *Comments*;
   Whiteboards ● Comments, ○ Sessions; the Service desk's core portal and catalogue and queues, the
   option *Requester organisations*; Assets' core inventory and file import; Time's core time on work
   without a collection mark; Goals' core goals and key results, ○ *Public roadmaps*
   (`goals.public_roadmaps`, a flag); Agents ● *Every act approved* only.
3. **§7.3**: export, move, copy, trash and restore, history, search, references and backlinks,
   files, the audit trail and access as the hub's are base functions of every object; export works
   while a product is off (P-03).
4. **§10.3** (row *approvals, dashboards, calendars*): business calendars are written with
   STRUCTURE at the workspace or the hub; there is no `MANAGE_SETTINGS`
   (`core/domain/service/Authorization.go:27-62`).
5. **§10.2**: progress is a new member, not `counts`; the structure setting gains `ladder[]` and
   keeps its old members (C-3); the options live under `/tenant/modules/{module}/options`; a refusal
   carries the level's key and the client shows its name (`StructureSettings.go:150-152`); the code
   list is [`contract.md`](./contract.md) §14.
6. **§10.4** (row *a lock on every door*): the file import writes through the restore's applier and
   passes no gate (`importer/Runner.go:29-35`); its path is [`application.md`](./application.md) §5.
7. **§7.6**: an option lookup that cannot resolve refuses; sprint and approval operations are
   judged at their collection, release and dashboard operations at their hub, a workspace's own
   dashboard by the workspace's Insight — not all at the workspace (`setting/Modules.go:801-858`).
8. **§13** follows [`build.md`](./build.md): the server capabilities before the design-system
   foundation (O-K), with its reason.

## 4. Choices made

Where an analysis and the decisions differed, the decisions were taken. Where two analyses differed
and no decision settled it, the option that changes no rule, gate or use case was taken:

1. **The `part_of` codes keep the `links.` prefix** the concept and UC-WRK-48 give them, although the
   storage is a column. A second parent is refused `links.cardinality`, never replaced silently. A
   parent in the same collection is refused `links.part_of_same_collection` (new).
2. **A parent out of reach** shows `available: false` and no id, on the entry and in its sync
   record, which carries `part_of_id` only to readers of the parent (decided on the second
   review); a group of entries under hidden parents is one group without id (O-F). Title, level,
   state and place never travel.
3. **A parent in another place waits for the release gate** (`levels.release_incomplete`): an older
   binary moving such an entry under a tree parent would break the row's CHECK.
4. **`levels.maxItems` stays 16**; the bound of eight sits on `ladder`. C-6 does not arise.
5. **A ladder's order is the workspace's rank order**, and a level's `children` point downwards only
   (`levels.rank_order`, new). A re-rank that would make a parent in another place or a ladder's
   child point upwards is refused `levels.rank_breaks_parents` after `previewLevelChange`; every
   other path that changes an entry's level checks `links.part_of_level` both ways.
6. **`nests` is 0 to 11** in table and contract (the depth is twelve); a level row's `children` hold
   up to 30, a ladder rung's up to 8.
7. **A level is archived or deleted**: archived only while no ladder names it (`levels.in_ladder`,
   O-E), deleted only while nothing names it — no entry, type, ladder or saved view
   (`levels.in_use`). An archived level does not count toward the thirty.
8. **The option's resolution** follows [`application.md`](./application.md) §3.2 steps 1 to 7; at
   the workspace an option is in use when allowed; switching a product on and changing a standard
   set pin the effective values on hubs, so a standard set reaches new hubs only.
9. **The standard set is saved by its own operation** `setModuleStandardSet` — one Save, one audit
   entry.
10. **The four flag options are not backfilled**; they keep their stored values and defaults.
11. **Agents' *Every act approved* is backfilled `AVAILABLE` at the workspace**, never `ON` at a
    hub, so each workspace's agent policies keep deciding as before (UC-WRK-50 check 13, reworded
    so; [`data.md`](./data.md) §6.1). New hubs of a workspace without a stored value get it `ON`
    from Hubtask's standard set; an existing workspace adds it to its standard set by one checkbox
    (§6).
12. **Whiteboard *Sessions*** are held on the realtime door if the server can tell their updates
    apart, else recorded in `known-traps.md` (S4).
13. **Dashboards leave the Goals case of the sync's `moduleOf`**
    (`service/sync/StreamChanges.go:691-696`), and Insight narrows no copy (`NarrowsReplica` stays
    Goals only). This is how "Insight is not replicated offline" is read: no replica rule of its own
    (§6).
14. **The writing drop asks READ** on the entry and leaves every write permission to the operation it
    dispatches to.
15. **Notes and boards move to another hub through new operations with a pre-check**
    (`movePageToHub`, `moveWhiteboardToHub`): ADR-0100 decision 5 requires the pre-check and does
    not forbid the move; its consequence line "pages and boards still cannot move to another hub" is
    superseded by ADR-0117. A post's page does not move alone (`pages.move_is_post`).
16. **A level's icon is checked by pattern only**, as an entry type's is: `core/` knows no
    frontend icon set (rule 14).
17. **The API names a level's rank as an integer**, its position among the levels the reader may
    read, computed at read; the table stores a fractional rank key `rank_key` compared
    `COLLATE "C"`, so an insert or a move writes only the row that moves.
18. From the contract analysis' open questions, taken as proposed: `type` stays required on create
    (Q-3); a level change of an entry whose type is bound to the old level is refused
    `entry_types.not_offered` (Q-4); a move whose descendants' level the target lacks is refused
    `items.level_not_offered` (Q-7); a board level change under a workflow places by status (Q-8);
    above 5 000 entries a re-levelling runs as a job (Q-9); no sort by level (Q-10); `parent:` keeps
    meaning `parent_id`, `parent.any:` is new (Q-11); the tree is `LIST_EXPANDED` with
    `with_ancestors` (Q-12); `levels.release_incomplete` is 409 (Q-15); a settled jumble entry is
    refused `jumble.entry_already_settled` (Q-16).
19. **The index names avoid `wi_level_`**, which `wi_level_order_idx` already uses for one rung of
    the tree.
20. **A dashboard widget whose source is goals** answers `module.off {GOALS}` for that widget alone
    where Goals is off; the dashboard itself is Insight's.
21. **The second review's 28 findings** were decided on 2026-11-25 by the orchestrator; each is
    written where it governs and traced in §7.5. Two decisions met the code and are carried out as
    the code allows: a new installation's floor is set by the migrator, which alone knows that the
    database was empty, and `test/dbtest.Migrate` runs the migrator alone so tests start as a new
    installation does ([`data.md`](./data.md) §7); and the replica stays in the client stages
    except the one `case 'level':` in `live.ts`, which an architecture test requires with the walk
    kind ([`build.md`](./build.md) §2). The migrations were renumbered by area: the backfills the
    decision named 0456 and 0457 are 0460 (options) and 0459 (views), the root CHECK's drop is 0454; 0458 rebuilds the board's
    level indexes (S1).

## 5. Open items, each with the stage that resolves it

| Item | Resolved in | How |
|---|---|---|
| Migration 0336 on a managed database (`0336_stable_keys_backfill.sql:52-60`) | S0 | `test/integration/managed_postgres_test.go`; if it did nothing, a `finding` outside this concept |
| Whether a hub's own entry types reach every member | S0 | read `service/sync/InitialSync.go:799-808`; if so, a `finding` for entry types |
| The chat bot door's place; the use case each intake door calls | S0 | read and add to [`security-performance.md`](./security-performance.md) §2 |
| Goals, dashboards, sprints, releases and time records deleted for good; posts, dashboards, sprints and releases without history | S0 | read their delete queries; each gap a `finding` (a trash per kind needs a migration) |
| The selects over the three shapes: 18 or 19 | S0 | recount on `main` |
| The root CHECK found by its columns on PostgreSQL 15 and 16 | S1 | the migration test on both |
| Whether the configuration export and the admin settings reader ignore option keys | S3 | `make gate-upgrade` with the rows present |
| The retention purge through `PurgeWorkItems` | S1 | an integration test |
| The migrations' durations; the budgets of every new read | S1, S2, S3 | `make capacity` at 10⁶ and 10⁷, each stage its own paths |
| A board level change of 5 000 entries inline within SLO-3 | S1 | `board_level_change` |
| `ExportPage` on a post's page | S4 | a test; widened if refused |
| Whether the realtime service can tell a session's update apart | S3 | read `service/realtime/Documents.go`; refuse, or a `known-traps.md` entry |
| The client's time for a board of 200 groups | S7 | recorded by the walk; no budget exists to hold it to |
| The GitHub description and topics | S12 | a repository setting the owner changes; the worker gives the words |

## 6. Contradictions settled here, for the owner to see

- **UC-WRK-50 check 13 and agents' behaviour** — settled on 2026-11-25. Writing every option `ON`
  where a product is on would hold acts of the workspace's own agents for approval that ran or
  notified before. The backfill writes *Every act approved* `AVAILABLE` at the workspace instead,
  and check 13 now says that each hub works as before: every option on, except that agents keep
  their policy (choice 11).
- **"Insight is not replicated offline"** — confirmed on 2026-11-25 as "Insight has no offline-copy
  rule of its own; dashboards are read online as today" (choice 13). `moduleOf` loses the
  dashboards' Goals case and `NarrowsReplica` stays Goals only.

## 7. Traceability

Every concept section, every check of the new use cases, every changed use case and each decision
of 2026-11-25 → where this specification answers it → the stage that delivers it → the test that
proves it. Test paths are new files unless an existing one is named; walks are under
`apps/webapp/e2e/`.

### 7.1 The concept's sections

| Concept | Specification | Stage | Proven by |
|---|---|---|---|
| §1.1 the model today | application §0; data §2 | S0 | the inventory in the draft description |
| §1.2 the views today | application §0, §2.6 | S0 | inventory |
| §1.3 the templates today | build S11 | S0, S11 | template lint `core/application/service/config/ShippedLint_test.go` |
| §1.4 the start today | application §3.3; clients §1 | S0 | inventory; `Provision_test.go:576` stays green |
| §2 the research | — (carried by the concept) | S0 | — |
| §3 the idea | contract §11 (descriptions) | S12 | `make gate-docs` |
| §4.1 a level and its shape | data §4.1, §4.2, §4.4; application D-1, D-2, D-8 | S1 | `core/domain/model/work/Level_test.go`; `test/integration/level_repository_test.go` |
| §4.1 system levels without rows | data §4.1; application D-1 | S1 | `Level_test.go`; `level_repository_test.go` (the first own level writes the three; nothing written before) |
| §4.1 rank order | data §4.1; application D-2 | S1 | `Level_test.go` (rank cases); `level_repository_test.go` (one key per move) |
| §4.1 levels and entry types | data §4.4; contract §3.2 | S1 | `test/integration/entry_type_level_key_test.go` |
| §4.1 who defines levels | contract §2; security §1 | S1 | `test/integration/levels_doors_test.go` (option off) |
| §4.2 a ladder, L-1 to L-9 | application D-3, D-6; contract §4 | S1 | `StructureSettings_test.go`; `core/domain/service/Hierarchy_test.go` |
| §4.2 `ChangeEntryLevel` | contract §3.3; application D-7, §2.3 | S1 | `Hierarchy_test.go`; `core/application/service/work/ChangeEntryLevel_test.go` |
| §4.2 the default level | application D-6 | S1 | `Hierarchy_test.go` (old client `type=TASK`) |
| §4.2 changing the board level | data §8.2; contract §4; application §2.2 | S1, S6 | `test/integration/board_level_change_test.go`; `ladder` walk |
| §4.2 rolling out | data §7; application §2.2 | S1, S6, S11 | `level_repository_test.go` (`TestTheReleaseGateIsClosedOnAnUpgradedInstallation`); `cmd/migrate/up_test.go`; `levels` walk (section message); `ShippedLint_test.go` |
| §4.3 a parent in another collection | data §4.3; contract §3.4; application D-10, §2.4 | S1, S8 | `core/domain/model/work/PartOf_test.go`; `test/integration/part_of_test.go`; `parentacross` walk |
| §4.4 completion at any depth | application §1.3, D-12 | S1 | `CompleteWorkItem_test.go` (twelve deep) |
| §4.4 progress | application §2.5; security §3 | S1, S2 | `test/integration/progress_reader_test.go` |
| §4.4 sums and dates | data §8.2 `DescendantFigures`; contract §5 `rollup` | S2, S7 | `infrastructure/postgres/query/Rollup_test.go`; `progress_reader_test.go` (anchor, truncated) |
| §4.5 not a level | — (no build) | S12 | `make gate-docs` (domain-model §2 says so) |
| §5 a view lists a level | contract §5; data §8.1 | S2, S7 | `Compiler_test.go`; `levelviews` walk |
| §5 group by parent, ancestor, parent elsewhere | data §8.3; contract §5 | S2, S7 | `test/integration/grouping_test.go`; `boardbyparent` walk |
| §5 the tree | contract §5 `with_ancestors` | S2, S7 | `grouping_test.go`; `levelviews` walk |
| §5 cards, timeline, roadmap, sprint backlog, board of a level | application §2.6; clients §1 | S2, S7 | `levelviews`, `boardbyparent` walks |
| §6 presets | application D-5 | S2 | `Presets_test.go` |
| §6 method templates | build S11; data §7 (template versions) | S11 | `ShippedLint_test.go`; `config/Plan_test.go` (`TestATemplateVersionWaitsForTheReleaseGate`) |
| §6 household templates stop switching Workflows on | build S11 | S11 | `ShippedLint_test.go` |
| §6 found beside the hierarchy (O-9) | — (a following concept) | — | — |
| §7.1 couplings found | application §3 | S3, S4 | the tests of §7.5 and §7.4 rows |
| §7.2 base, products, options, views; B-1 to B-4 | application §3.1, §3.2 | S3, S9 | `Module_test.go`; `products` walk |
| §7.3 Lists and Notes | application §3.3; contract §7.4 | S4, S10 | `core/application/service/knowledge/Notes_test.go`; `notesbase` walk |
| §7.3 who reads and writes a note | security §1, §3 | S4 | `Notes_test.go` (roles) |
| §7.3 working hours | application §3.5 | S4 | `servicedesk/WorkingHours_test.go` (`TestBusinessCalendarsAreTheBase`) |
| §7.4 every layout on every collection | data §6.3; application D-5 | S2, S7 | `test/integration/structure_views_backfill_test.go`; `freeviews` walk |
| §7.4 a layout added is a saved view | application §2.6 | S7 | `freeviews` walk |
| §7.4 a board groups by what is there | data §8.3; application D-16 | S2, S7 | `grouping_test.go` |
| §7.4 a drop writes the field | contract §6.1; application D-15, §2.7 | S2, S7 | `BoardDrop_test.go`; `DropItemOnGroup_test.go`; `boarddrops` walk |
| §7.4 columns are the list's own | contract §6.2; application §2.7 | S2, S7 | `AddColumns_test.go`; `freeviews` walk |
| §7.5 the catalogue | application §3.1 | S1, S3, S9 | `Module_test.go`; `ModuleGate_test.go` |
| §7.5 the Service desk's need | application D-13 | S3 | `Module_test.go` (`Needs`) |
| §7.5 keys | contract §7.2; data §6.1 | S3 | `Module_test.go` (keys valid); `module_options_backfill_test.go` |
| §7.5 three moves | application §3.4 | S3, S9, S10 | `TakeStep_test.go`; `approvalsinbox`, `goalswalk`, `posts` walks |
| §7.6 allowed and in use | application §3.2 | S1, S3 | `ModuleGate_test.go`; `option_lock_doors_test.go` |
| §7.6 in use at a collection | application §3.2 step 6 | S3, S9 | `ModuleGate_test.go` (collection rows); `products` walk |
| §7.6 leaving out what a collection uses | application §3.1; clients §1 scene 22 | S3, S9 | `test/integration/collection_options_test.go` |
| §7.7 the screens | clients §1 scenes 18–22 | S9 | `products`, `bundleexisting` walks |
| §7.8 overwhelm, finding, every hub differs | clients §1; contract §10 | S9, S10 | `products`, `notesbase`, `bundleexisting` walks |
| §7.9 the seed | application §2.8 | S4, S10 | `Provision_test.go`; `notesbase` walk |
| §7.9 note and entry | contract §9; application §2.8 | S4, S10 | `test/integration/note_entry_test.go`; `notesbase` walk |
| §7.9 the starter as bundles | build S10, S11 | S10, S11 | `tourstarter`, `createhub` walks |
| §7.10 what the owner decides | the changed use cases of §7.3 below | S0 | `make gate-pr` (each named) |
| §8 the sentence, the model line, the 84 places, the name | build S0, S12 | S0, S12 | `make gate-docs`; the website build |
| §9 the use cases | §7.2, §7.3 below | S0 (written), S1–S11 (proven) | per check |
| §10.1 data | data §3–§7 | S1, S2, S3 | migration tests; `make gate-upgrade` |
| §10.1 sync | contract §16; clients §5 | S1, S3, S5–S10 | `sync/StreamChanges_test.go`, `sync/InitialSync_test.go` (a parent in another place only to its readers); `test/architecture/syncvocabulary_test.go`; the replica tests |
| §10.2 contract | contract §2–§12 | S1–S4 | `make generate` leaves no diff |
| §10.2 refusal codes | contract §14 | S1–S4 | `make locales`; each code by its use case test |
| §10.2 O-15 | contract §15 C-1 | S12 | release notes |
| §10.3 code by place | application §1, §2, §3 | S1–S4 | the tests of each row |
| §10.4 the proof | build S1, S6 | S1, S6 | twelve-deep, unchanged-workspace, board under two shapes, every door; the replica test with four levels |
| §10.5 principles | security §1, §3 | S1–S4 | the leakage tests |
| §11 owner decisions | this file §4, §6 | S0 | the owner's word |
| §12 where it ends | application §2.4, §3.1; contract §3.4 | S1 | `part_of_test.go` (one parent); `levels_doors_test.go` (no other workspace) |
| §13 the build | build §3 | all | the checkpoints |
| §14 the cut checklist and findings | application §6 | S0, S3, S4, S11 | the tests of application §6 |
| §15 the design brief | build S0 | S0 | the draft description |

### 7.2 The new use cases' checks

| Check | Specification | Stage | Proven by |
|---|---|---|---|
| UC-WRK-47/1 unchanged workspace | data §4.2, §6; application D-8 | S1 | `level_repository_test.go`; `LadderGate_test.go` |
| UC-WRK-47/2 own levels, option gate | contract §2; application §2.2, §3.2 | S1, S6 | `levels_doors_test.go`; `ModuleGate_test.go`; `levels` walk |
| UC-WRK-47/3 ladder refusals | application D-3 | S1, S6 | `StructureSettings_test.go`; `levels` walk |
| UC-WRK-47/4 placement refusals name the level | application D-6; contract §14 | S1, S6 | `Hierarchy_test.go`; `levels` walk (name shown) |
| UC-WRK-47/5 a ladder per place, a name per place | contract §4 | S1, S6 | `ladder` walk; `container_structure_test.go` (a rung's own plural) |
| UC-WRK-47/6 removing a level: preview, hide, move | contract §4; data §8.2 | S1, S6 | `ladder_change_test.go`; `ladder` walk |
| UC-WRK-47/7 the name in group head, chip, refusal, history, CSV | application §2.6, §7; clients §1 | S2, S6, S7 | `ExportItems_test.go` (name column); `levels`, `levelviews` walks |
| UC-WRK-47/8 completion twelve up | application §1.3 | S1 | `CompleteWorkItem_test.go` |
| UC-WRK-47/9 locks and bounds | contract §2 bounds; application D-2 | S1, S6 | `SetContainerStructure_test.go` (lock); `Level_test.go`, `Ladder_test.go`, `level_repository_test.go` (bounds) |
| UC-WRK-47/10 every door | security §2 | S1 | `levels_doors_test.go` |
| UC-WRK-47/11 change level, same shape | application D-7, §2.3 | S1, S8 | `ChangeEntryLevel_test.go`; `parentacross` walk |
| UC-WRK-47/12 default level | application D-6 | S1 | `Hierarchy_test.go`; `levels_doors_test.go` |
| UC-WRK-47/13 one board level | application D-3, D-9, §2.2 | S1, S6 | `StructureSettings_test.go`; `board_level_change_test.go`; `ladder` walk |
| UC-WRK-47/14 own level without type | data §4.2; application D-8 | S1 | `levels_doors_test.go` (`TestLevelsAnswerTheSameThroughEveryDoor`) |
| UC-WRK-47/15 reserved and taken keys, position | application D-1, D-2 | S1, S6 | `Level_test.go`; `level_repository_test.go` (vocabulary lock); `levels` walk |
| UC-WRK-47/16 release gate | data §7 | S1, S6 | `level_repository_test.go` (`TestTheReleaseGateIsClosedOnAnUpgradedInstallation`); `LadderGate_test.go`; `levels` walk (the section message) |
| UC-WRK-48/1 parent elsewhere, refusals | application D-10, §2.4 | S1, S8 | `PartOf_test.go`; `part_of_test.go`; `parentacross` walk |
| UC-WRK-48/2 not available | security §3; contract §16 | S1, S8 | `part_of_test.go` (second reader, no id); `sync/StreamChanges_test.go`, `sync/InitialSync_test.go`; `parentacross` walk |
| UC-WRK-48/3 parts and progress per reader | application §2.5 | S1, S2, S8 | `progress_reader_test.go`; `parentacross` walk |
| UC-WRK-48/4 trash, purge, move, hidden | data §4.3; application §2.4 | S1, S8 | `part_of_test.go` (purge history line); `parentacross` walk |
| UC-WRK-48/5 one parent of either kind | data §4.3 CHECK; application D-6, D-10 | S1, S8 | `PartOf_test.go`; migration test; `parentacross` walk |
| UC-WRK-48/6 imported epic and issues | application §5 | S4, S8 | `infrastructure/importer/IssueTracker_test.go`; the import walk |
| UC-WRK-49/1 a view lists a level or a tree | contract §5 | S2, S7 | `Compiler_test.go`; `levelviews` walk |
| UC-WRK-49/2 grouped by parent, ancestor, elsewhere | data §8.3 | S2, S7 | `grouping_test.go`; `boardbyparent` walk |
| UC-WRK-49/3 tree keeps ancestors, grouped | contract §5 | S2, S7 | `grouping_test.go`; `levelviews` walk |
| UC-WRK-49/4 a card's parent and count | application §2.5; clients §3 | S2, S7 | `progress_reader_test.go`; `boardbyparent` walk |
| UC-WRK-49/5 timeline nests | clients §1 | S7 | `levelviews` walk |
| UC-WRK-49/6 sprint backlog by parent | application §2.6 | S2, S7 | `planning/Sprints_test.go`; `levelviews` walk |
| UC-WRK-49/7 sums and dates | data §8.2 | S2, S7 | `Rollup_test.go`; `levelviews` walk |
| UC-WRK-49/8 templates bring ladder and views | build S11; data §7 | S11 | `config/Plan_test.go` (`TestATemplateVersionWaitsForTheReleaseGate`); `createhub` walk; `ShippedLint_test.go` (versions) |
| UC-DOC-19/1 a note in a new workspace | application §2.8, §3.3 | S4, S10 | `Notes_test.go`; `notesbase` walk |
| UC-DOC-19/2 hub or own notes | application §3.3 | S4, S10 | `Notes_test.go` (private hubs off); `notesbase` walk |
| UC-DOC-19/3 versions without the Wiki | application §3.3 | S4, S10 | `Notes_test.go`; `notesbase` walk |
| UC-DOC-19/4 no Wiki word | clients §1 scene 23 | S10 | `notesbase` walk |
| UC-DOC-19/5 Wiki on and off | application §3.3 | S4, S10 | `Notes_test.go` (flat list); `notesbase` walk |
| UC-DOC-19/6 note and entry | contract §9 | S4, S10 | `note_entry_test.go`; `notesbase` walk |
| UC-DOC-19/7 who reads; offline | security §3; clients §5 | S4, S10 | `Notes_test.go` (roles); the replica test of DOC-19 check 7 |
| UC-WRK-50/1 seed | application §2.8 | S4, S10 | `Provision_test.go`; `notesbase` walk |
| UC-WRK-50/2 every layout; rewrite | data §6.3 | S2, S7 | `structure_views_backfill_test.go`; `freeviews` walk |
| UC-WRK-50/3 drops | application D-15, §2.7 | S2, S7 | `BoardDrop_test.go`; `DropItemOnGroup_test.go`; `boarddrops` walk |
| UC-WRK-50/4 columns added and removed | contract §6.2 | S2, S7 | `AddColumns_test.go`; `freeviews` walk |
| UC-WRK-50/5 Posts alone | application §3.4 | S3, S10 | `knowledge/Posts_test.go`; `posts` walk |
| UC-WRK-50/6 Settings → Products, options, needs | application §3.1, §3.2 | S3, S9 | `Module_test.go`; `products` walk |
| UC-WRK-50/7 a collection leaves out | application §3.2 step 6 | S3, S9 | `collection_options_test.go`; `products` walk |
| UC-WRK-50/8 off hides, asks first | contract §7.2 reach; clients §1 scene 18 | S3, S9 | `test/integration/option_off_keeps_data_test.go`; `products` walk |
| UC-WRK-50/9 allowed and locked through every door | security §2 | S3, S9 | `option_lock_doors_test.go`; `admingates` walk |
| UC-WRK-50/10 standard set | contract §7.2; application §3.2 pinning | S3, S9 | `test/integration/standard_set_test.go`; `products` walk |
| UC-WRK-50/11 no shaping, nothing shown | clients §1 | S9 | `products` walk (second person) |
| UC-WRK-50/12 bundle on an existing hub | contract §10 | S3, S9 | `config/Plan_test.go` (`add_only`); `bundleexisting` walk |
| UC-WRK-50/13 existing hubs work as before, agents keep their policy | data §6.1, §6.2 | S3 | `test/integration/module_options_backfill_test.go` |
| UC-WRK-50/14 bundles switch on only what they use | build S11 | S11 | `ShippedLint_test.go` |
| UC-WRK-50/15 approvals without desk, dashboards without Goals | application §3.4 | S3, S9 | `TakeStep_test.go`; `approvalsinbox`, `goalswalk` walks |
| UC-WRK-50/16 stopping a workflow, leaving out Types and forms | application §3.1; clients §1 scene 22 | S3, S9 | `collection_options_test.go`; `products` walk |
| UC-WRK-50/17 the four flags keep their values | data §6.1 | S3 | `module_options_backfill_test.go` |
| UC-WRK-50/18 Lists and Notes *Always on*; base functions; export while off | application §3.1, §4; contract §8; clients §1 scenes 17, 18, 20, 23 | S4, S9, S10 | `test/architecture/optiongate_test.go` (`TestTheExportsNeedNoProduct`); `page_move_to_hub_test.go`, `whiteboard_move_to_hub_test.go`; `products`, `basefunctions` walks |

### 7.3 The existing use cases this concept changes

| Use case | Specification | Stage | Proven by |
|---|---|---|---|
| UC-WRK-03 break a task down | application D-6 | S0 (text), S1 | `Hierarchy_test.go` |
| UC-WRK-05 board, checks 11, 13, *Where it ends* | contract §6.2; application §2.7 | S0, S2, S7 | `AddColumns_test.go`; `board` walk |
| UC-WRK-17 a drop writes | contract §6.1 | S0, S2, S7 | `boarddrops` walk |
| UC-WRK-23 check 4, presets are ladders | application D-5 | S0, S2, S7 | `Presets_test.go`; `freeviews` walk |
| UC-WRK-24 a collection adds levels | contract §4 | S0, S1, S6 | `ladder_change_test.go`; `boardlevels` walk |
| UC-FLW-01 lines 31, 51 | contract §3.2 | S0, S1 | `entry_type_level_key_test.go` |
| UC-TIM-01 line 18 | — (wording) | S0, S12 | `make gate-docs` |
| UC-PLN-06 sprint backlog | application §2.6 | S0, S2, S7 | `planning/Sprints_test.go` |
| UC-GOL-03 roadmap on a level | application §2.6 | S0, S2, S7 | `goal/Roadmap_test.go` |
| UC-GOL-03 check 15, public roadmaps as Goals' option | application §3.1 (`goals.public_roadmaps`, needs Portfolios) | S0, S3, S9 | `ModuleGate_test.go` (the flag at the hub); `module_options_backfill_test.go` (a stored value kept); `goalswalk` walk |
| UC-GOL-04 dashboards in Insight | application §3.4 | S0, S3, S9 | `goalswalk` walk |
| UC-DOC-06 versions are base | application §3.3 | S0, S4 | `Notes_test.go` |
| UC-DOC-07 personal notes without Knowledge | application §3.3 | S0, S4, S10 | `Notes_test.go` |
| UC-DOC-17, UC-DOC-18 Posts need no Wiki | application §3.4 | S0, S3 | `Posts_test.go`; `posts` walk |
| UC-INS-21 products with options | application §3.1, §3.2 | S0, S3, S9 | `ModuleGate_test.go`; `products` walk |
| UC-SVC-08, 09, 10 approvals under Workflows | application §3.4 | S0, S3, S9 | `TakeStep_test.go`; `approvalsinbox` walk |
| UC-CNV-05 sessions as Whiteboards' option *Sessions* | application §3.1, §3.7 | S0, S3 | `realtime/Documents_test.go` where the server holds it, else the `known-traps.md` entry named in the description |
| UC-CNV-09 comments as Whiteboards' option *Comments* | application §3.1 | S0, S3 | `ModuleGate_test.go` (`Add/List/Change/DeleteWhiteboardComment` with *Comments* off) |
| UC-WRK-31 check 1 stays | — | — | `Provision_test.go:576` |

### 7.4 The decisions of 2026-11-25 on the four analyses

| Decision | Specification | Stage | Proven by |
|---|---|---|---|
| a product's core is never an option; the Core column | application §3.1 | S3, S9 | `Module_test.go` |
| base functions of every object | application §4 | S4, S10 | `basefunctions` walk |
| export works while a product is off | application §4 | S4 | `test/architecture/optiongate_test.go` (`TestTheExportsNeedNoProduct`); each kind's export test refuses a reader without READ |
| notes and boards move across hubs | contract §8 | S4, S10 | `test/integration/page_move_to_hub_test.go`, `whiteboard_move_to_hub_test.go`; `basefunctions` walk |
| copy of boards, objects, goals | contract §8 | S4, S10 | `whiteboard/Copy_test.go`, `CopyCi_test.go`, `goal/Copy_test.go` |
| export of objects | contract §8 | S4, S10 | `ExportCis_test.go` |
| Comments as an option of the Wiki and Whiteboards | application §3.1 | S3 | `ModuleGate_test.go` |
| Lists and Notes shown *Always on* | clients §1 scenes 18, 20 | S9 | `products` walk |
| the realtime path's gate | application §6 | S3 | `realtime/Documents_test.go` |
| the alert intake's gate | application §6 | S3 | `presentation/intake/AlertIntake_test.go` |
| sprint, release, dashboard ids judged at their place | application §3.2, §6 | S1 | `ModuleGate_test.go` |
| O-A to O-L | data §4.3; application §2–§5 | S1–S4 | the tests of the rows above |
| C-3 no break | contract §4 | S1 | `config/Levels_test.go` (`TestALadderWithOwnLevelsIsOneBlockOfTheStructure`) |
| `MaxGroups` and `groups_cursor` | data §8.3; contract §5 | S2 | `grouping_test.go` |
| `dropItemOnGroup` server-side | contract §6.1 | S2 | `DropItemOnGroup_test.go` |
| views rewrite in four places, devices on next open | data §6.3 | S2 | `structure_views_backfill_test.go` |
| forced-RLS backfill patterns | data §1, §6 | S2, S3 | `structure_views_backfill_test.go` and `module_options_backfill_test.go` under a bound migrator |
| Q-14 managed database | data §11 | S0 | `managed_postgres_test.go` |
| small findings: `wi_due_open_idx`, catalogue rows | data §3, §11 | S1 | `make generate`; `make gate-privacy` |

### 7.5 The decisions of 2026-11-25 on the second review

| # | Decision | Specification | Stage | Proven by |
|---|---|---|---|---|
| 1a | a new installation has the release gate open | data §7 | S1 | `cmd/migrate/up_test.go`; `level_repository_test.go` (`TestTheReleaseGateIsClosedOnAnUpgradedInstallation`) |
| 1b | an existing installation opens it with the following release | data §3, §7; build §4 (`versioning-release.md` §4) | S1 | `level_repository_test.go` (`TestTheReleaseGateIsClosedOnAnUpgradedInstallation`, closed after `MigrateTo(450)`); the following release's `make gate-upgrade` |
| 1c | reworked templates wait for the floor; the previous version is offered meanwhile | data §7; contract §10 | S11 | `ShippedLint_test.go`; `config/Plan_test.go` (`TestATemplateVersionWaitsForTheReleaseGate`, floor below 451) |
| 1d | release notes, UC-WRK-49 check 8, the section message under the gate | build §4; clients §1 scene 03 | S0, S6, S12 | `levels` walk |
| 2, 3 | the reference indexes first; one `ALTER` per table and file | data §1, §3 | S1 | `test/architecture/migrationlocks_test.go`; the migration tests |
| 4 | the following release runs the backfills again | data §3, §6.1 | S1 (written in `versioning-release.md` §4) | the following release's `make gate-upgrade` |
| 5 | a sprint and an approval resolve to their collection | application §3.2 | S1 | the architecture test of application §3.2; `ModuleGate_test.go` |
| 6 | the rank both ways on every re-levelling path; the walk over both parents, bound 30 | data §4.3, §8.2; application D-7, D-10, §2.4 | S1 | `PartOf_test.go`; `part_of_test.go`; `ChangeEntryLevel_test.go` |
| 7 | an unreadable parent travels without an id | contract §3.1, §16; security §3 | S1 | `part_of_test.go`; `sync/StreamChanges_test.go`, `sync/InitialSync_test.go` |
| 8 | sums and dates under the reader's anchor rule | data §8.2; application §2.5 | S2 | `progress_reader_test.go` |
| 9 | *Without <level>*: no ancestor on that level at all; the cursor's order | data §8.3; contract §5 | S2 | `grouping_test.go` |
| 10 | `hubs_using`; every listed read named and budgeted; saved views in `levels.in_use` | data §8.2, §9; contract §7.1 | S1, S3 | `level_repository_test.go`; `make capacity` |
| 11 | at most 10 000 descendants summed, `rollup_truncated` | data §8.2; contract §5 | S2, S7 | `progress_reader_test.go`; `levelviews` walk |
| 12 | the option gate in S1; each stage's checks complete | build §2, §3 | S1–S4 | the checkpoints |
| 13 | server sync in the server stages, the replica in the client stages | build §2; clients §5 | S1, S3, S5–S10 | `sync/StreamChanges_test.go`, `sync/InitialSync_test.go`; `syncvocabulary_test.go`; the replica tests |
| 14 | UC-CNV-05, UC-CNV-09, UC-GOL-03 check 15 | §7.3 above; build S0 | S0, S3 | the rows of §7.3 |
| 15 | *Types and forms*: a system type never gated; the backfill; C-2 | application §3.1; data §6.1; contract §15 | S3 | `module_options_backfill_test.go`; `ModuleGate_test.go` |
| 16 | no new refusal of a saved view's layout | application §2.6; contract §5 | S2 | `freeviews` walk (a saved board on a list that offers none) |
| 17 | the root CHECK found by its columns, a survivor fails | data §4.2 | S1 | the migration test on PostgreSQL 15 and 16 |
| 18 | system rows written lazily; a fractional rank key | data §4.1; application D-1, D-2 | S1 | `level_repository_test.go`; `Level_test.go` |
| 19 | archived levels do not count; `LevelList` paged | contract §2, §14 | S1 | `Level_test.go`; `level_repository_test.go` |
| 20 | ten own levels a hub; keys across the workspace; rank over readable levels; `levels.hub_bound` | data §4.1; contract §2; security §3 | S1 | `Level_test.go`; `levels_doors_test.go`; `ListLevels` test with a member outside the hub |
| 21 | every unresolved option lookup closed; a workspace dashboard by the workspace's `INSIGHT` | application §3.2 | S1, S3 | `ModuleGate_test.go` |
| 22 | the board level placed by a job, inline up to 5 000 | application §2.2; contract §4 | S1, S6 | `board_level_change_test.go`; `ladder` walk |
| 23 | the screens' states and small contradictions | clients §1; `../mockups.html` | S6, S8, S9, S11 | the walks of those stages with the comparison of clients §7 |
| 24 | C-10 and C-2 | contract §15 | S2, S3, S12 | `core/application/service/work/SwitchBoard_test.go` (no layout set); release notes |
| 25 | the server stages by area | build §2, §3 | S1–S4 | the checkpoints |
| 26 | the two backfill safeguards | data §1, §6 | S2, S3 | the backfill tests under a bound migrator |
| 27 | the page finder drops its Knowledge requirement | application §3.3, §6 | S4 | the page finder test with Knowledge off |
| 28 | O-1 to O-16 | this file, line 7 | — | — |

The tables hold 67 rows for the concept's sections, 55 for the new use cases' checks, 19 for the
changed use cases, 19 for the decisions on the four analyses and 30 for the decisions on the
second review: 190 rows. Every row leads to a stage and to what proves it, except four marked "—"
that need no build: concept §2 (the research) and §6 O-9 (a following concept), UC-WRK-31 check 1
(already true and kept green) and decision 28 (this file's line 7).
