# Levels — the state of the build

The working record of the build of this concept on the branch `concept/levels-and-products`. It
holds what a draft pull request's description would hold until the one pull request exists: the
steps, the premises found, the choices made, the reviews. At the end its content becomes that
description and this file is removed in its own commit. For the steering session and every worker.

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
| End of each screen stage S5–S10 | `make check`, `pnpm -r build && pnpm -r lint && pnpm -r typecheck && pnpm -r test`, the stage's `make e2e SUITES="…"` | the walks prove the client halves of the checks |
| S11, S12 | `make check`, `make gate-docs`, the website builds | templates and words |
| Before the push (after S13) | `make verify`, `make gate-integration`, `make gate-data`, `make e2e` (every suite), `make gate-pr BODY=… TITLE=…` | the one full local run before the one CI run |

Never two full verification runs at once; nothing runs beside `make gate-selftest`.

### Rules for every worker

- Read `AGENTS.md`, the `AGENTS.md` of every directory you change, this file, and the sections of
  the specification your stage names. The specification is binding; where the code proves a
  premise false, correct it here under *Premises* and build on the truth.
- One concern per commit, Conventional Commit title, trailer `Task: levels` and
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`; each commit builds and keeps its
  tests beside the code. `make check` green before each commit. Do not push.
- Report only what you checked or ran; name what did not run.
- Interface work orients on the Adobe (Spectrum) and Atlassian design systems and matches
  [`mockups.html`](./mockups.html) — the mockups are the specification.
- Before about 250 000 tokens of context: commit, write the next step under *Steps* below, stop.

## Steps

| Stage | State | Commits | Notes |
|---|---|---|---|
| S0 Inventory and specification | closed (checkpoint green, review fixed) | `3dc702dc9`, `9dd947db1`, `3f5595f74`, `8bc7ddb8c`, `fb32d5a88`, `0fc0a2249`, `bcd9d57dc`; the review's fixes `99f4b5c24` to `e6fe6bc9b` and this row's commit | "Before" captures skipped by the steering session, because the mockups and the e2e walks carry the comparison; `make gate-docs` and `make check` green; three findings F-1 to F-3 |
| S1 Server: levels and hierarchy | closed (checkpoint green, review fixed) | in the record | Levels, the ladder and the hierarchy on the server: migrations 0451-0458, measured at 10⁶; the record is under [S1](#s1-server-levels-and-hierarchy) below. |
| S2 Server: views and grouping | closed (checkpoint green, review fixed) | in the record | Views and grouping on the server, cut into P1-P11; the record is under [S2](#s2-server-views-and-grouping) below. |
| S3 Server: products and options | in progress | in the record | Products and options on the server, cut into P1-P11; the record is under [S3](#s3-server-products-and-options) below. |
| S4 Server: the base | open | | also closes F-2 and F-3 (choice 8): a trash with restore for goals, dashboards, sprints, releases and time records by an additive, rolling-safe migration; their history shown from the audit trail of the object where no versions exist |
| S5 Design-system foundation | open | | |
| S6 Family: structure | open | | |
| S7 Family: views | open | | |
| S8 Family: parents across places | open | | |
| S9 Family: products and options | open | | |
| S10 Family: the base and the start | open | | |
| S11 Templates | open | | |
| S12 Words | open | | |
| S13 Coherence pass | open | | |
| S14 Presentation | open | | |

**Next step (S3):** P7's next row of the [S3 record](#s3-server-products-and-options): a
template version that waits for the release gate (contract §10, data §7), test first in
`config/Plan_test.go` - `domain.Template` gains `RequiresFloor` (a shipped file's
`requires_floor`; the loader of `config/Shipped.go` reads `shipped/previous/` beside
`shipped/`), `ConfigTemplate` gains the read-only `requires_floor` and `update_waiting`,
`ListConfigTemplates` answers per key the newest version `persistence.CompatibilityFloor` reaches
(the port `work.LadderGate` asks) with `update_waiting: true` while a newer one waits, and
`PlanConfigTemplate` and `ApplyConfig` refuse a version above the floor by its key and version
`levels.release_incomplete`; then `relevel` (`[{from, to, entries}]`, each re-levelled entry
checking `links.part_of_level` both ways through `work.RankHolds`, application §2.4); then P8
(`collection_options`, the collection marks, `collection_options_test.go`). The client's half of
*Sessions*, of the moves (premise 103) and the *Started from* line go with the client stage. The
roadmap's bars through `Steward.Schedules` (choice 241) wait for the Planning rows' owner reading.
An option marked *collection* joins without its mark until P8 (choice 195), and the gate's rule for
such an option on an operation above a collection waits for the owner (choice 196). Open for the
owner from S2: choice 170, with the choices the S2 record names for the owner or the reviewer;
from S3, choices 196, 211 (built, open to overrule), 213 (built, open to overrule), 225 (built,
open to overrule, with choice 239's question), 230 and 251 (built as the table states, open to
overrule), 262 (built, open to overrule) and 273 (built as the specification reads, with a
proposal).

## Stage records

What each long stage did, measured and left open; the table above holds its state.

### S1 Server: levels and hierarchy

**Commits:** `3167abadf`, `a1c2b7649`, `3b1ccbf92`, `bc0284822`, `d2d5f1225`, `b7de71c51`,
`421998b4e`, `e592ba9ec`, `b1dce10a1`, `4d82eb9b6`, `2fa0c6ece`, `75e9999ad`, `5e6964ec2`,
`7e6e3d59a`, `b84cb93ba`, `a30face1e`, `45720e3fa`, `bd9dcd04b`, `93c4703d3`, `a999930ef`,
`43c5fdb7a`, `f9d81d651`, `44e3e90d6`, `787885a3c`, `291ca6dc2`, `cf20bbdac`, `465563e77`,
`eac2c40a0`, `69b4bedf6`, `43accb171`, `6cef3407d`, `3e6ae0e03`, `3735899ea`, `7c03b49da`,
`d8369df77`, `9eabd5ae0`, `7751dcd35`, `092c35fc2`, `a4769a14e`, `b2c5cbe37`, `9430efc91`,
`787f0c637`, `45737d0f0`, `8b89292ea`, `8ea7c1aaf`, `c1def82ef`, `8999b54da`, `54cc54f46`,
`139d93bdc`, `90dc5d191`, `367cd0e8e`, `a2c1cd23e`, `df48b75a6`, `5e67ac9e1`; the documents
`6370c6a84`, `002ad2e09`, `bc9ca9682`, `d0dc43c12`, `991f79371`, `03fa42cac`; the measurements
`b79c2c889`, `cd86d452e`; the end gates' fixes `405ec1f0c`, `debef2275`, `b76d9e072`; finding 2 and
the close `8608c2968`, `85f397f15`, `51d51709d`, `f45bad6f9`, `258b72004`, `a59351451`; the gaps
closed `65665f911`, `b8c560bdb`, `f3c3e9717`, `66d84ac0e`; the checkpoint review's fixes
`cdb534fd4`, `7b494abaa`, `db9f5ece3`, `9fc955f44`, `bd4a182eb`, `bef43ac8b`, `3c3f076c5`,
`2e220156d` and the measurement `8ef81b685`; end gates after them: `make check` green, `make
generate` with an empty `git status --short`, `make gate-integration` green (`test/integration` 434
s); the inline bound at 2 500 `6490e3651` and the board index test on its own board `efb2cd4b6`; end
gates after them: `TestTheBoardStatementsReadTheBoardLevelIndexes` alone five times green, `make
check` green, `make gate-integration` green (`test/integration` 413 s); the level as an index
condition under row-level security (choice 106) `5bae7c70c`, `cfc8e848e`, `99b3816c6`, the trap
`195961ae4` and the measurement `740a07b3c`; end gates after them:
`TestTheBoardStatementsReadTheBoardLevelIndexes` alone five times green, `make check` green, `make
generate` with an empty `git status --short`, `make gate-integration` green (`test/integration` 407
s); and the notes commits

**Done:** migrations 0451-0457 with `db/schema.sql` (and `wi_due_open_idx`) and their migration
test; level, `work_item.level`/`part_of_id`, `entry_type.level_key` in backup export/import and the
archive record; the release gate (port `CompatibilityFloor`, `db.LevelsMigration`, the migrator's
floor for a new installation, `dbtest.Migrate` = `cmd/migrate up` alone, `versioning-release.md`
§4); domain D-1, D-2, D-8, D-10, D-11 with table tests; the level repository and `ListLevels`,
`CreateLevel`, `ChangeLevel`, `DeleteLevel` through REST, MCP and `hubctl` (contract `/levels`,
`/levels/{key}`); the S1 codes of contract §14 in both locales; the walk kind `level` and `case
'level':` in `live.ts`. the option gate (application §3.2): `module.Option` with *Own levels* alone
in the catalogue, `ResolveOption` (D-13, D-14 for that option), `Descriptor.Option`,
`Descriptor.JudgedAtWorkspace`, `usecase.Field.Option`, the gate's `placeOf` to hub and collection
with every option lookup that cannot resolve closed, the object map with `sprint_id`, `approval_id`
(to their collection), `release_id`, `dashboard_id`, the architecture test
`test/architecture/optiongate_test.go`, `setting/ModuleGate_test.go`; *Own levels* on `CreateLevel`
(gate), `DeleteLevel` and `ChangeLevel` of an own level (use case, at the level's hub);
`previewLevelChange`, `levels.rank_breaks_parents` (`CountPartsBrokenByRank`, `ListLadders`), the
list's cursor, limit and ETag, `levels.bound` from `structure.max_levels`; the ladder (D-3:
`work.Level` with `Key`, `Children`, `Standalone`, `Nests`, `Board`, `validateLadder`, `ReadLadder`,
`LadderAt`, stored in the `levels` document with keys), `structure.max_ladder`
(`MaxLadderDefinition`, the bound read by `StructureResolver.Levels`/`Settings`), the contract
member `ladder` and `LadderLevel` beside the old members (C-3: both together and an old `levels`
write where the place works with own levels refused `structure.ladder_required`), `LadderGate` on
`SetWorkspaceStructure`/`SetContainerStructure` and their previews (*Own levels* at the place, the
release gate, a hub's level only in its hub); D-6/D-7 in the domain (`Hierarchy.WithLadder`,
`PlaceOn`, `MoveOn`, `DefaultLevel`, `Standalone`, `BoardLevel`, `ChangeLevel`, `MaxDepth = 12`);
the factory `work.Ladders.For` in place of the six `hierarchy()` copies (they call it without a
collection, so they still place by the profiles); D-9 `Board.Level`/`Carries`; D-12
`Envelope.RolledUp` in the roll-up (no new repository method: the ladder rides the stored `levels`
document); D-4 (`fields` and `entry_types` keyed by level - a system level by its shape, an own
level by its key -, `structure.widens` and `levels.unknown` for an own level, `Clip` keeping an own
level's fields inside its shape, lock keys `fields.<level>.<CAP>`,
`FieldsOf`/`EntryTypesOf`/`Level.SettingKey`, `LevelsAt`); `LadderLevel.fields`/`entry_types` and
the read-only `board_placing` in the contract, the use cases' input and answer and the stored
settings document (no new repository method: both ride the stored document), the old
`fields`/`entry_types` members on the three shapes alone and refused `structure.ladder_required`
where the place works with own levels; D-5 (`Preset.Offered` reads its rungs as the ladder, *List*
and *Tasks* offer every layout opening with `LIST_COLLAPSED`, `ViewsUpgrade` with its table test); a
preset's template carries the settings alone; every read of an entry carries `level` and
`part_of_id`, a create, a copy and a move's root write the level (`ItemLevels`: `SetWorkItemLevel`,
`ChildLevels`, `SubtreeShape` (choice 75), `test/integration/item_levels_test.go`); create, move,
duplicate and a template's stamp place through `Ladders.For(ctx, collection)` and `PlaceOn`/`MoveOn`
with the run of same-level ancestors (`sameLevelRun`), a place without a ladder standing on the
system levels read off the profiles; `StandsAlone` in place of `IsRoot` for a template's root;
`createWorkItem.level`, `moveWorkItem.target_level` (descendants checked `items.level_not_offered`
on a move to another collection), `changeEntryLevel` (`PUT /items/{id}/level`, MCP by descriptor,
`hubctl item level`, audit and activity `item.level_changed`, `item.updated` with
`change_set.level`, change record `level`); `data.level` on every item event,
`from_level`/`to_level` on `item.moved`; `WorkItem.level` in every answer, the REST encoder
included; the tests of what `69b4bedf6` serves (`ChangeEntryLevel_test.go`,
`test/integration/entry_level_doors_test.go` through REST and MCP, `cmd/hubctl/ItemLevel_test.go`);
`items.level_unknown` apart from `items.level_not_offered`; `levels.release_incomplete` on create,
move and change of level (`EntryGate.Release`); `links.part_of_level` both ways on a change of level
and a move that changes the level (`ItemLevels.PartLevels`, `Hierarchy.RankHolds`); an entry's
fields and entry types read by its level (`Offered.Narrow`/`EntryTypesOn`/`Hidden` by level,
`FieldsOf` in the amount and flow gates and the figures); the sync's `ITEM_CREATE` taking `level`
and refusing `part_of_id`, `ITEM_PATCH` refusing both (`sync.field_not_mergeable`); `hubctl item
create --level`; the board on its level (`Boards.Of`/`Boards.Level` read the collection's ladder,
`Board.Level` from `BoardLevel()`, the six board statements by `coalesce(wi.level, '') =
board_level` with the six `BucketStatusRepository` methods and their callers,
`TestABoardsWritesReachOnlyItsLevel` and the six methods in the cross-tenant test,
`TestABoardStandsOnItsLaddersBoardLevel`); `EntryShape.Level` read by `NarrowingOf` and the
flattener (`TestEntryShapesCarryTheirLevelAndStayInTheirTenant`, the own-level case of
`TestNarrowingNamesWhatAChangeStopsShowing`); `Place`/`Move`/`IsRoot` removed, their tests on
`PlaceOn`/`MoveOn` (choice 46). the parent in another place (`setEntryPartOf`, `clearEntryPartOf`,
`listEntryParts`, `createWorkItem.part_of_id`; `WorkItem.part_of`/`progress`, `EntryParentRef`,
`EntryProgress` in the contract; REST, MCP by descriptor, `hubctl item
part-of`/`part-of-clear`/`parts`; `ItemParts` with `Lock`, `Chain` (`PartOfChain`), `SetPartOf`,
`ChildProgress`, `PartProgress`, `ListParts`; `Hierarchy.PartOfAllowed`; audit
`item.part_of_set`/`item.part_of_cleared`, verbs
`item.part_of_set`/`item.part_of_cleared`/`item.parent_removed`; `data.part_of_id` on every item
event and `change_set.part_of_id`; the stream sending the id only to readers of the parent's
collection), progress on one entry per reader (`PartsReading`: children bounded by the reader's
reach, parts by readable collection), `ClearPartsOfPurged` on both purge paths with the history line
(`PartsCleared`); tests `PartOf_test.go`, `PartsOfPurged_test.go`,
`TestAParentInAnotherPlaceTravelsOnlyToItsReaders`,
`TestAParentInAnotherPlaceRanksOnTheWorkspacesRank`, `test/integration/item_parts_test.go`
(cross-tenant for every `ItemParts` method and `ClearPartsOfPurged`),
`test/integration/part_of_doors_test.go`. Since: the initial sync sending `part_of_id` to readers of
the parent only (`TestTheWalkSendsAParentInAnotherPlaceOnlyToItsReaders`,
`TestTheSnapshotReadsAParentsCollectionOnlyInItsTenant`, choice 55); a second reader through REST
against the database (`TestAParentInAnotherPlaceIsWithheldFromAReaderWithoutItsCollection`:
`part_of` without id, the parent not found, progress per reader); premise 27 settled by 0458 and
`TestTheBoardStatementsReadTheBoardLevelIndexes`; `createEntryType.level_key` and the key apart from
levels' (`TestATypeSitsOnALevelOfItsShapeAndNeverTakesALevelsKey`,
`test/integration/entry_type_level_key_test.go`, choice 57); `changeEntryLevel`
`entry_types.not_offered` (`TestAChangeOfLevelKeepsOnlyATypeThatSitsOnTheTarget`); bulk
`CHANGE_LEVEL`/`SET_PART_OF` (`TestABulkChangesALevelAndSetsAParentInAnotherPlace`); `moveContainer`
`levels.hub_bound` (`TestACollectionOnItsHubsOwnLevelsStaysInTheHub`,
`TestACollectionNamesItsHubsOwnLevelOnlyInItsTenant`). The board level in two steps (premise 30,
choices 60-65): `ClearBoardColumns`, `PlaceByStatusBatch`, `PlaceUnplacedBatch` and
`Structures.Boards` with their cross-tenant tests and plans
(`TestABoardLevelChangeMovesItsEntriesInBatches`,
`TestTheBoardsUnderALayerAreItsCollectionsWithAColumn`,
`TestTheBoardStatementsReadTheBoardLevelIndexes`); both structure writes answer `202` with a
`JobRef` above `limits.max_relevel_sync` (`x-hubtask-rest-alternate`, `board_placement_queued`);
`BoardPlacement`, `queue.KindBoardPlacement` and `worker.BoardPlacing`; `item.updated` with
`change_set.bucket_id` per moved entry; `test/integration/board_level_change_test.go` (inline, the
job with *Without column* meanwhile, a failed run retried, a run under another workspace) -
UC-WRK-47 check 13's server half for a collection's ladder; the hub's and the workspace's ladder run
the same code and are not yet proven against the database. The purge's history line against the
database (`test/integration/part_of_test.go`, UC-WRK-48 check 4). OData `LevelKey` and `PartOfId`
(`DataFeedEntry`, `$metadata`; the parent named only where the feed's owner may read it, choice 66;
`TestADataFeedNamesAParentInAnotherPlaceOnlyToItsReaders`,
`TestARowCarriesItsLevelKeyAndItsParentInAnotherPlace`); the configuration document's `levels`
section (workspace and hub), `structure.ladder` (workspace, hub, `collection_structure`) and
`types.level_key`, a template's hub part carrying both (choices 67-70; `config/Levels_test.go`);
`test/integration/levels_doors_test.go` (`TestLevelsAnswerTheSameThroughEveryDoor`: *Own levels* off
refused `module.option_off` over REST and MCP with nothing written, on the level listed alike by
both, an entry's level alike, the default level, no other workspace) - UC-WRK-47 checks 2 and 12 and
§4.1/§12 against the database; check 10 for REST, MCP, OData and the configuration document (hubctl
rides REST; sync by `TestTheWalkSendsAParentInAnotherPlaceOnlyToItsReaders`).

**Measured** at 10⁶ (`docs/evidence/levels-1000000-2026-11-27.md`): 0453 2.2 s, 0456 0.3 s, 0457 0.2
s; P95 `level_in_use` 2.4, `level_in_ladder` 2.4, `list_ladders` 2.4, `parts_broken_by_rank` 2.3 ms;
`gated_call` 1.1 ms over the floor; `board_level_change` 279 ms over 4 726 entries;
`move_level_batch` 60 ms; `board_on_level` 44 ms end to end - every budget met;
`complete_twelve_deep` and 10⁷ not measured (choice 74).

**The documents** of the S1 row and build.md §4.

**End gates** green: `make check`; `make generate` with an empty `git status --short`; `make
verify`; `make gate-integration`; `make gate-data`.

**The review's fixes** (choices 75-81): `ae252f2ee` (a move and a copy judge the subtree: depth,
children, nesting), `71f507404` (the new installation's mark), `286217d81` (the broken parents
counted per reader), `092609e7f` (the stream judges a parent where it stands now), `3832c88db` (the
release gate and check 14 against the database); end gates after them: `make check` green, `make
generate` with an empty `git status --short`, `make gate-integration` green (`test/integration` 395
s).

**Finding 2** (choices 82-90): UC-WRK-47 check 6's server half for a collection's ladder -
`StructureChange.removed_levels` and `StructurePreview.relevel` in the contract;
`CountLevelInCollection`, `LevelLinksInCollection`, `MoveLevelEntries` (port `LevelEntries`,
`infrastructure/postgres/LevelEntries.go`); `Hierarchy.MoveLevel`
(`TestMoveToTakesALevelsEntriesOnlyWhereTheTargetHoldsTheirLinks`); `ApplyLadderChange` inside
`SetContainerStructure` and its preview, batches of 500 inline up to `limits.max_relevel_sync`,
above it `queue.KindLevelMove` and `worker.LevelMoving`; `test/integration/ladder_change_test.go`
(the preview's counts, *Hide* keeps and the level put back shows them, the refusal writes nothing,
*Move to* inline with event, change record and history line, the job) and
`test/integration/level_entries_test.go` (the three methods and the cross-tenant negative). Choice
81 decided (88), choice 76 kept (89), the requester's progress (90).

**Measured again** at 10⁶ (the rerun in `docs/evidence/levels-1000000-2026-11-27.md`):
`move_level_batch` 61.3 ms P95 (the query), `parts_broken_by_rank` 2.4 ms P95 (the per-collection
statement).

**End gates** after them: `make check` green; `make generate` with an empty `git status --short`;
`make gate-integration` green on its second run (`test/integration` 401 s; the first failed
`TestADetachedReadLeavesTheCallersTransactionAlone` on a context deadline, which passed three times
alone and in the rerun).

**The gaps closed** (choices 91-95): the workspace's write and preview take `removed_levels`; a
hub's and the workspace's ladder change against the database; the job places the boards its moves
reach; L-5 through the whole run (`LevelRunInCollection`); end gates after them: `make check` green,
`make generate` with an empty `git status --short`, `make gate-integration` green
(`test/integration` 403 s).

**Not done:** a hub's write reads its collections up to the fan-out's ceiling (choice 91); the doors
test's OData and configuration-document legs against the database (unit tests prove both).

### S2 Server: views and grouping

**Commits:** `d9f23c4ef`, `eb962062c`, `a906df3f2`, `fa6a40605`, `52a5fa4ff`, `5dbf1ea9c`,
`17c0b1e1f`, `873521479`, `05ad41063`, `e9738cd1b`, `404553191`, `09fb07776`, `ea91264f7`,
`b81a7e1e9`, `89eefc77d`, `214dac963`, `cddce5b3d`, `6ff568f51`, `8d5b5177c`, `0a3442ae6`,
`2bbb2e090`, `6838f3c78`, `59a8de6ff`, `7116b87d4`, `bf13bf444`, `9c106b718`, `d8715d8c0`,
`36ea96dd0`, `d20c708f9`, `762512a3f`, `7354360ff`, `ae39ff013`, `bdbb569a7`, `547cf4a5f`,
`623fb19d0`, `58c9530f0`, `d67c22642`, `4bde15aab`, `9f9e41db7`, `53709b7ba`, `01ab68369`,
`20b7e88f0`, `46038d336`, `7e421dc3f`, `c0d8b9bff`, `2d3e4ebef`, `d07477509`, `bf3dde96f`,
`0704a8857`, `a9b2445e8`, `8d0b309c8`, `116d7123b`, `62a650f9c`, `8cf679f6c`, `6747963e6`, `c345c162c`, `2e15f3101`, `bc898ef9d`, `0e02333a8` and the notes commits

**The cut** (inside out; each package runs `make check`, and `make generate` with an empty `git
status --short` where it touches `api/` or `db/queries/`, `make gate-integration` where it adds or
changes a query or a migration; the contract of an operation lands with its use case, so the parity
and contract gates never see an operation without one):

- **P1** the migration numbers in the specification (premise 40, choice 107) - done.
- **P2** migration 0459 (`0459_structure_views_backfill.sql`, data §6.3; no schema change, so
  `db/schema.sql` stays) and `test/integration/structure_views_backfill_test.go` (exact old *List*
  and *Tasks* rewritten in `container`, `tenant`, `structure_preset`, `installation_preset`,
  reordered and chosen values kept, version raised, under a migrator bound by forced row security, a
  walk stopped in its second batch resumed, ledger and policies gone; the SQL literals equal
  `work.ViewsUpgrade`'s inputs and output) - done; its duration at 10⁶ is P10's.
- **P3** `level` (contract §5, data §8.1, D-16 for `level`): the catalogue field (`KindString`, EQ,
  NEQ, IN, NOT_IN, groupable, not sortable), `view.Asked` gaining the resolved levels and
  `NeedsOf`/`Answer` for a `level` leaf, the read use cases (`QueryItems`, `ListWorkItems`,
  `AggregateItems`, `ExportItems`, `ExportView`; see `work/AskedKeys.go`) resolving each key against
  the workspace's levels into (shape, stored key or `''`), the compiler leaf `(wi.type = $n AND CASE
  WHEN wi.level IS NULL THEN '' ELSE wi.level END = $m)` per key (a key no level has compiles to
  `false`; NEQ/NOT_IN as `NOT (...)`), grouping by level as `columns` over the ladder's levels, the
  query key `level:` (`view/QueryCatalogue.go`), a collection's list on a chosen level instead of
  roots (`Compiler.go` `scope`, two statements, never an optional branch), `query_fields` in
  `/meta/capabilities`, `Compiler_test.go`, `FuzzCompile` seeds, a cross-tenant test.
- **P4** grouping (data §8.3, contract §5): `parent` (tree parent else `part_of_id`) with
  `parent.any:`, `parent_id`, `ancestor.<key>` (recognised by shape, the key bound; malformed
  `query.field_unknown`), `labels` and `MULTI_SELECT` as a multi-valued strategy, `due_bucket`
  (D-15's week end), `MaxGroups = 200`, `group_by.groups_cursor` and `groups_page`, the group head
  (`EntryParentRef` with `progress`, read by `ParentSummaries`, `ChildProgress`, `PartProgress` once
  per page), *Not available* (`UNAVAILABLE`) and *Without <level>* last on the page whose `next` is
  null; contract members with it; `grouping_test.go`.
- **P5** `with_ancestors` (`matched: false`, `query.ancestors_too_many`), `rollup` with
  `DescendantFigures` (path range, the reader's anchor predicate, at most 10 000,
  `rollup_truncated`, `query.rollup_field_invalid`), `expand: [progress, part_of]` on lists (choice
  50); `Rollup_test.go`, `progress_reader_test.go` - done (choices 135-142).
- **P6** D-15 `view/BoardDrop.go` `DropWrite` with its table test, `DropItemOnGroup` (`POST
  /items/{itemId}:drop-on-group`, `board.drop_not_writable`, audit `item.group_drop`), MCP by
  descriptor, `hubctl item drop-group`; `BoardDrop_test.go`, `DropItemOnGroup_test.go` - done
  (choices 143-148).
- **P7** `AddColumns`/`RemoveColumns` out of `SwitchBoard` (`columns:add`, `columns:remove`,
  `board.columns_exist`, `board.no_columns`, audit `board.columns_added`/`_removed`), `switchBoard`
  deprecated in its description; `AddColumns_test.go` - done (choices 149-154, premise 52).
- **P8** the sprint backlog on the board's level grouped by parent (`planning/Sprints.go`), the
  roadmap on a chosen level (`goal/Roadmap.go`, S0 choice 6), the CSV's level name column (UC-WRK-47
  check 7); `Sprints_test.go`, `Roadmap_test.go`, `ExportItems_test.go` - done (choices 151
  rewritten, 155-160, premises 53-54).
- **P9** measurements at 10⁶ (`list_level`, `group_by_parent`, `group_by_ancestor`,
  `group_by_labels`, `group_by_due`, `progress_page`, `rollup_page`, the duration of 0459) with
  `HUBTASK_LOAD_EXPLAIN=1`; the seed's depth and labels (premise 34); 10⁷ run or recorded as a
  choice; a path over budget gets its index or bound here.
- **P10** the documents: `api-guidelines.md` §3, §3.1; `domain-model.md` §3.5a, §5;
  `observability-reliability.md` §13.2; the use cases' *Today* - done.
- **P11** the doors: the query's `level` and grouping through REST and MCP against the database
  (`levels_doors_test.go` wires no query use case yet), built when P4 to P10 leave room - done.

**Done:** P1, P2, P3 (choices 109-112, premises 45-46): `view.FieldLevel` in the catalogue (and so
in `query_fields`) and `level:` in `QueryKeys` and the reader keys; `view.LevelRef`, `Asked.Levels`,
`Needs.Levels`, `GroupBy.Levels`, `Spec.NeedsLevels`/`AnswerLevels`, `ChoosesLevel`;
`work.answerLevels` (one `Levels.List` in a read transaction, `hubOfAnchor`) in `QueryItems` - and
so `ExportItems`, `ExportView` and the queues -, `AggregateItems` and `SearchItems`, unwired refused
`query.key_not_here`, wired in `cmd/server/main.go` (`queryLevels`); the compiler's leaf,
`levelColumns` with `array_position` over the bound keys, the CASE column for the count and a
summary, `scope` and `skipsThrough` on a chosen level, `groupKeyOf`; tests `view/Level_test.go`,
`query/Level_test.go`, `FuzzCompile` seeds and a grouping by level per input (20 s of fuzzing
green), `work/QueryLevel_test.go`, `test/integration/query_level_test.go` (cross-tenant negative).
P4 in part (choices 113-118, premises 47-48): the contract members `group_by.groups_cursor`,
`ItemQueryResult.groups_page`, `ItemQueryGroup.head`, `EntryParentRef.progress` (`52a5fa4ff`);
`view.MaxGroups`, `GroupBy.Cursor`, `GroupBy.Paged`, `parent_id` groupable, `query.PagedGroups`
(heads in their position, `MaxGroups + 1`, the cursor's head, the entries without a parent on the
last page), `ItemQueryResult.GroupsInfo`, `groups_page` in the use case's answer and REST
(`5dbf1ea9c`); `parent` with EQ, IN, IS_NULL and `parent.any:` (`17c0b1e1f`); tests
`view/Grouping_test.go`, `query/grouping_test.go`, `FuzzCompile` seeds and a grouping by parent per
input (20 s of fuzzing green), `test/integration/query_grouping_test.go` (201 parents over two
pages, the cross-tenant negative).

Then (choices 116-117 rewritten, 119-120): `parent.any:` matches a part only for a reader of its
parent's collection (`QueryItems.readableCollections`, `Node.AnswerReadable`, `873521479`);
`ItemQueryGroup.head` with `progress` for a paged grouping (`PartsReading.Heads` over
`ItemBatch.FindMany`, one `Reader.Permitted` batch, `progressOf`; REST draws
`EntryParentRef.progress`; `05ad41063`); `parent` as a grouping with the one `UNAVAILABLE` group
before the entries without a parent (`GroupBy.Readable`, `view.GroupUnavailable`, `group_position`
read by the repository; `e9738cd1b`); tests `QueryParent_test.go`, `QueryController_test.go`,
`query/grouping_test.go`, `FuzzCompile` seeds with a grouping by the parent across places,
`test/integration/query_parent_test.go` (a reader without the parent's collection: nothing through
`parent.any:`, the part in `UNAVAILABLE` with no id, title or progress of the parent; the owner: the
part, the head with progress counted per reader; the cross-tenant negative).

Then (choices 117 and 120 rewritten, 121-123): a parent shared by item heads its group and
`parent.any:` matches it, as S1 shows it (`PartsReading.Permitted`, `view.ParentsNamed`,
`sharedParents`, the leaf binding the permitted parents; `404553191`); `ancestor.<key>` as a filter
(EQ, IN, IS_NULL as *Without <level>*) and a paged grouping with its head, `UNAVAILABLE` and the
entries without last (`view.AncestorField`, `GroupBy.Ancestor`, `Asked.Collections`,
`Spec.AnswerCollections`, `query/Ancestor.go`, `group_key` read for every paged grouping;
`09fb07776`); tests `QueryParent_test.go`, `view/Ancestor_test.go`, `query/Ancestor_test.go`,
`query/grouping_test.go`, `FuzzCompile` seeds with the ancestor family and a grouping by ancestor
per input, `test/integration/query_parent_test.go`
(`TestAParentSharedByItemHeadsItsGroupAndMatches`), `test/integration/query_ancestor_test.go`
(nearest ancestor, a reader without the parent's collection: `UNAVAILABLE`, neither matched nor
without; the cross-tenant negative).

Then (choices 124-127): the query line key `ancestor.<key>:` (`ea91264f7`); `query.key_not_here`
from the readable collections names the asking field (`Spec.CollectionsAskedBy`, `b81a7e1e9`); a
summary refuses `labels`, `parent` and `ancestor.<key>` `query.field_not_groupable` (`89eefc77d`);
`labels` as a paged grouping, an entry in each of its groups, *No label* last (`GroupBy.Headed`,
`GroupBy.Unavailable`, `214dac963`); tests `view/Ancestor_test.go`, `view/Grouping_test.go`,
`view/Aggregate_test.go`, `QueryParent_test.go`, `query/grouping_test.go`, `FuzzCompile` seeds with
a grouping by labels per input (20 s of fuzzing green), `test/integration/query_labels_test.go` (201
labels over two pages, a deleted label is none, an unworn label no group, the cross-tenant
negative).

Then (choices 128-130): a `MULTI_SELECT` field groups by its options, an entry in each
(`CustomShape.Listed`, `GroupBy.Listed`, `GroupBy.Options`, `Spec.AnswerOptions`,
`CustomFields.OptionsByKey` with the sqlc query `ListCustomFieldOptionsByKey`, `query.OptionGroups`,
`GroupBy.Keyed`; `cddce5b3d`); an exact count beside a grouping without one key per entry answers
the total and no group's count (`GroupBy.CountsGroups`, `6ff568f51`); tests
`view/CustomShape_test.go`, `view/Grouping_test.go`, `view/Aggregate_test.go`, `QueryParent_test.go`
(`TestAGroupBySeveralChoicesAsksForTheOptions`), `query/grouping_test.go`, `FuzzCompile` seeds with
a grouping by several choices per input, `test/integration/query_options_test.go` (options in the
definition's order, an entry in each, an unheld option no group, a withdrawn value among *none*, the
count once per entry, the cross-tenant negative).

Then (choices 130-131, premise 49): `due_bucket`, five `due_at` ranges cut at the reader's
midnights, completion playing no part (`view.FieldDueBucket`, `view.DueMoments`, `DueMomentsOf`,
`Spec.AnswerDue`, `GroupBy.Due`, `Asked.Due`, `calendar.WeekEnd`, `work.WeekCalendars` and
`answerDue` in `QueryItems` and `SearchItems`, `servicedesk.WeekCalendars` wired in
`cmd/server/main.go` as `queryWeeks`, the compiler's `dueBucket`, `dueColumns`, `dueOrder`,
`dueKey`, `groupKeyOf` by the grouping; data §8.3's CASE corrected; `0a3442ae6`); tests
`calendar/WeekEnd_test.go` (a holiday, a weekend, a hub with a calendar of its own and one without,
a Sunday week, a week without a working day), `view/DueBucket_test.go`, `view/Aggregate_test.go`,
`servicedesk/WeekCalendars_test.go`, `work/QueryDue_test.go`, `query/DueBucket_test.go`,
`FuzzCompile` seeds with a due-bucket leaf and a grouping by due bucket per input (20 s of fuzzing
green), `test/integration/query_due_test.go` (the five buckets in order, a completed entry due
before today in `OVERDUE`, each bucket counted, a filter by two buckets, the cross-tenant negative).

Then (choices 132-134), P4 done: a summary (`aggregateItems`) groups by `due_bucket`, `parent` and
`ancestor.<key>`, the filter and the grouping answered as a query's
(`Aggregation.Grouping`/`Answered`, `answeredGroupKey`), a shared parent counting as its own group
(`ItemAggregates.UnavailableParents`, `Aggregation.Shared`; `6838f3c78`); by `labels`, an entry in
each of its labels' rows (`59a8de6ff`); by a `MULTI_SELECT` field, an entry in each option's row
(`Aggregation.Options`; `7116b87d4`); tests `view/Aggregate_test.go`, `query/Aggregate_test.go`,
`work/AggregateItems_test.go`, `test/integration/query_summary_test.go` (an unreadable parent under
`UNAVAILABLE` and its id no group, a shared parent its own group, the ancestor on the task level,
the due bucket, labels with a deleted label among none, options with a withdrawn value among none,
the cross-tenant negative each). Tests changed on purpose: in `view/Aggregate_test.go`, *a summary
per parent across places*, *a summary per ancestor*, *a summary per due bucket*, *a summary per
label* (refused before, accepted now) and *several choices do not group a summary*, now *several
choices group a summary* (accepted); `TestADetachedReadLeavesTheCallersTransactionAlone`, its
deadline on the statement alone (Findings).

Then (choices 135-136), P5 in part: `expand: [progress, part_of]` on `listWorkItems` and
`queryItems` (`expand_progress`, `expand_part_of`, `PartsReading.Page`, `ListWorkItems.Parts` wired
in `cmd/server/main.go`; `bf13bf444`); `with_ancestors` with `WorkItem.matched` and
`query.ancestors_too_many` in both locales (`view.Spec.WithAncestors`, `view.MaxAncestors`,
`ItemQueryResult.Ancestors`, `QueryItems.ancestorsOf`, `withAncestorRows`; `9c106b718`); tests
`progress_reader_test.go` (a query and a list expanding both, a parent in a collection the reader
cannot read answering `available: false` alone, the hidden collection's part not counted, one
batched read of the parents), `QueryAncestors_test.go` (the tree above the kept rows in order, a
kept ancestor answered once, an entry scope answering nothing above its entry, a parent in another
place in a hub scope and not in a collection scope, an unreadable one not at all, more than 200
refused). No test changed on purpose.

Then (choices 137-142), P5 done: `rollup` with `rollup_truncated` and `query.rollup_field_invalid`
in both locales (`view.Rollup`, `view.ParseRollups`, `view.CheckRollupKinds`,
`QueryItems.rollupAsked`, `PartsReading.Rollups` and `AddsUp`, port `ItemFigures`, the sqlc query
`DescendantFigures`, `ItemRepository.DescendantFigures`, `PartsReading.Figures` wired in
`cmd/server/main.go`, REST's `WorkItem.rollup`; data §8.2 and contract §5 corrected; `d8715d8c0`,
the bound asked of the anchor's collection in `7354360ff`); a summary's rows by due bucket in the
buckets' order (`36ea96dd0`), by level in the ladder's rank (`d20c708f9`), by parent or ancestor
with UNAVAILABLE and none last (`762512a3f`); tests `view/Rollup_test.go`, `progress_reader_test.go`
(`TestARollupSumsOnlyWhatTheReaderReads`: a guest of the epic and one task sums that task alone; one
statement per key; a text field, an undefined key and an unwired reading refused),
`QueryController_test.go` (`TestAQueryCarriesItsRollupBothWays`), `query/Aggregate_test.go` (three
order tests), `test/integration/descendant_figures_test.go` (sums, bounds and dates below an epic,
archived and trashed and a root beside not counted, bounded to one shared child, the dates alone,
the cross-tenant negative; 10 001 below truncated to the first 10 000 in tree order, 10 000 whole;
the plan as `hubtask_app` on `wi_path_idx`), `test/integration/query_summary_order_test.go` (the
three orders against the database). No test changed on purpose.

Then (choices 143-148, premises 50-51), P6 done: a rollup's figure as a decimal string
(`DescendantFigures` in `numeric`, `DescendantFigure.Sum`/`Min`/`Max` as text, `WorkItem.rollup`
typed `[string, "null"]`; `ae39ff013`); `view.DropWrite` with `board.drop_not_writable` in both
locales (`bdbb569a7`); `DropItemOnGroup` (`POST /items/{itemId}:drop-on-group`, `dropItemOnGroup`,
MCP `drop_item_on_group` by descriptor, `hubctl item drop-group`, audit `item.group_drop`, wired in
`cmd/server/main.go` with `groupDrops`; `547cf4a5f`); tests `view/BoardDrop_test.go` (one row per
grouping, the week's end before a holiday and on the workspace's calendar, every refusal with its
`group`), `work/DropItemOnGroup_test.go` (each operation handed on with its input, the label pair in
one transaction rolled back together, the refusal audited with the field alone, READ first, a reader
refused by `SetEntryPartOf` itself through the registry), `test/integration/rollup_rest_test.go`
(`TestARollupKeepsAnAmountsDigitsThroughREST`, failing first). Tests changed on purpose: in
`progress_reader_test.go`, `TestARollupSumsOnlyWhatTheReaderReads` and its fake now spell the sum as
a decimal string; in `QueryController_test.go`, `TestAQueryCarriesItsRollupBothWays` renders a
decimal string and a moment; in `test/integration/descendant_figures_test.go`, the sums compared as
text - each because the figure is now a decimal string (choice 143)..

Then (choices 149-155, premise 52), P7 done: `AddColumns` (`POST
/containers/{containerId}/columns:add`, `board.columns_exist` in both locales, audit
`board.columns_added`, above `max_relevel_sync` the S1 board-placement job) and `RemoveColumns`
(`POST /containers/{containerId}/columns:remove`, `board.no_columns` as 409, audit
`board.columns_removed`) over `BucketWriter.changeColumns`, `SwitchBoard` mapped to both and
deprecated in its description, MCP by descriptor, `hubctl board columns-add`/`columns-remove`, wired
in `cmd/server/main.go` (`623fb19d0`); tests `AddColumns_test.go`, `RemoveColumns_test.go`,
`SwitchBoard_test.go` (`TestTheSwitchToColumnsPlacesAsAddingColumnsDoes`),
`test/integration/board_columns_test.go` (through REST: add, add again 409, remove, remove again
409, another workspace 404 both ways; above the limit the job queued and its run placing by
completion). P8 in part: the sprint backlog on the board's level grouped by parent
(`Planner.Boards`, `byParent`, `SprintBacklog.data[].group`, `ListPlanEntries` answering `type` and
the stored level; `58c9530f0`); tests `planning/Sprints_test.go`
(`TestTheBacklogOffersTheBoardsLevelGroupedByParent`), `test/integration/plan_entry_level_test.go`
(own level, system task, work package, the cross-tenant negative). No test changed on purpose.

Then (choices 151 rewritten, 156-160, premises 53-54), P8 done: `addColumns` above
`limits.max_relevel_sync` answers `202` with the board placement's `JobRef`
(`x-hubtask-rest-alternate: board_placement_queued`, `AddColumns.execute`, `boardJobOutput`;
contract §6.2; `d67c22642`); the roadmap on a chosen level (`readPortfolioRoadmap`'s `level`,
`PlanScheduleEntry.level` from `Schedule.go`; `4bde15aab`); the backlog's `groups` with each
parent's head and progress and the roadmap's bars with their progress (`Planner.Heads`,
`Steward.Heads`, both `work.PartsReading`, wired in `cmd/server/main.go`; `9f9e41db7`); the CSV's
last column `level_name` (`LevelDefinition.NameIn`, `levelNames`, `level.system.*` in both locales,
`ExportItems.Renderer`/`ExportView.Renderer` wired with the server's renderer; `53709b7ba`); saved
views keep a `level`, `parent` and `ancestor.<key>` leaf (`01ab68369`); application §2.7 checked
against the code and holding (`DropItemOnGroup`, `AddColumns`, `RemoveColumns`, `SwitchBoard` as its
rows say; `AddColumns` places inline by completion only, choice 152); tests `AddColumns_test.go`
(`TestAddingColumnsAboveTheLimitAnswersTheJob`), `test/integration/board_columns_test.go` (above the
limit `202` with the queued job), `planning/Planner_test.go` (`TestAPlansEntriesAnswerTheirLevel`),
`goal/Roadmap_test.go` (`TestARoadmapDrawsTheEntriesOfAChosenLevel`,
`TestARoadmapsBarsCarryTheirProgress`), `planning/Sprints_test.go`
(`TestTheBacklogsGroupsCarryTheirHeadsWithProgress`), `work/Level_test.go`
(`TestALevelsNameInALanguage`), `ExportItems_test.go` (`TestAnExportsRowsNameTheirLevel`),
`presentation/rest/ExportController_test.go` (`TestTheCSVExportIsAFixedShapeInTheCallersZone` reads
the last column), `SavedView_test.go` (`TestAViewKeepsALevelAParentAndAnAncestorLeaf`). Tests
changed on purpose: `TestAddingColumnsToALargeListQueuesTheBoardPlacement` expects `202` and the
job, no longer `200` (choice 151); `TestTheCSVExportIsAFixedShapeInTheCallersZone` gains the level
column and a level name on one row (choice 159); `goal/Roadmap_test.go`'s `plans` fake answers each
entry's level and one entry outside the plan, which the top-level test leaves out as before. Then,
P10 done, each document checked against the code: `api-guidelines.md` §3 and §3.1 (`a9b2445e8`: the
fields `level`, `parent`, `ancestor.<key>` and `due_bucket`, the grouping by several choices, the
groups in pages with `groups_cursor`, heads, `UNAVAILABLE` and the group without a value last,
`expand`, `with_ancestors`, `rollup`, a summary's order, the drop on a group, `columns:add` and
`columns:remove`, the values the use case binds, a paged grouping's statement, the query keys;
corrected there: `expand` served more than `labels`, `include_descendants: false` spoke of "one
level", a custom grouping by several choices was said to be refused); `observability-reliability.md`
§13.2 (`8d0b309c8`, the figures after the fixes); `domain-model.md` §3.5a and §5 (`116d7123b`:
columns as the list's structure, `SwitchBoard` deprecated, the drop on a group, what a query counts
for the reader, the permissions); the use cases' *Today* of UC-WRK-05/11 and 13, UC-WRK-17/2 and 3,
UC-WRK-23/11, UC-WRK-47/7, UC-WRK-48/3, UC-WRK-49/1, 2, 3, 6 and 7, UC-WRK-50/2, 3 and 4,
UC-PLN-06/2 and UC-GOL-03/11 (`62a650f9c`), each now naming only the web app's half and, for
UC-WRK-49 checks 1 and 2, the doors against the database; no `state:` moved, as each check still
needs its screen. No test changed.

Then, P11 done: the query's `level`, `parent`, `parent.any:` and `ancestor.<key>`, the groupings by
parent and by ancestor with their heads and `groups_cursor`, `with_ancestors`, `rollup`, `expand:
[progress, part_of]`, `dropItemOnGroup`, `addColumns` and `removeColumns` answer alike through REST
and MCP against the database (`levelsQueryCatalogueFor`, `overBothDoors`, `queryShape` in
`test/integration/levels_doors_test.go`; `bc898ef9d`, `0e02333a8`); tests
`TestTheLevelsQueryAnswersTheSameThroughRESTAndMCP` (a reader without the parent's collection:
nothing through `parent.any:`, `UNAVAILABLE` without the parent's id or title, `part_of` `available:
false`; another workspace `query.scope_not_found` through both),
`TestTheGroupsPageAlikeThroughRESTAndMCP` (201 parents in a workspace of their own),
`TestADropOnAGroupAnswersTheSameThroughRESTAndMCP` (a reader of another collection refused alike),
`TestColumnsAnswerTheSameThroughRESTAndMCP` (another workspace 404 through both). No defect found;
no test changed on purpose. The server's share of a paged grouping (choice 169): `HubsOf` names each
place once (`8cf679f6c`), the readable collections in pages of 1 000 (`6747963e6`), the heads read
each collection once (`c345c162c`); tests `TestABatchAsksAboutEachPlaceOnce`,
`TestTheReadableCollectionsAreReadInTheFewestPages`, `TestTheHeadsReadEachCollectionOnce`.

**Not done:** P4's two open points, moved to P9: data §8.3's
two phases for `ancestor.<key>` are built (choice 165); the heads of another collection after the
scope's own (choice 120) stay in `(collection_id, order_key, id)` order, as P9 did not need them;
from P9: the ancestor grouping end to end at 10⁶ (228 ms P95 with eight callers after choice 170, its statement 104.5 ms; SLO-2 asks under 200; the index of choice 170 waits for the owner's word), *Without <level>* on an ancestor
grouping's last page at 10⁶, `list_level` at a 400 000 collection (choice 168), the 10⁷ run (choice
163).

**Notes for the review:** `AddLabel` and `RemoveLabel` take no `expected_version`, so a drop's
`If-Match` does not reach the label pair (choice 145); for the review, not built now.

**Notes for P9 (rollup):** `rollup_page` measures `DescendantFigures` over a page of 50 at 10⁶, one
statement per key; a reader of shared entries binds their ids as one array.

**Notes for P9:** measure the readable-collections read - one listing of up to 2 000 collections
plus one `Permitted` batch per query grouping by `parent` or `ancestor.<key>` or filtering by
`ancestor.<key>` - beside `group_by_parent`; measure the semi-join heads of `group_by_parent` and
`group_by_ancestor` and build the scope's own collection's heads first (data §8.3), which is not
built, if it fits.

**Notes for P9 (custom keys):** the custom key's value join of `DescendantFigures` chose a hash join
over all values in a small database; measure it at 10⁶ beside `rollup_page`.

**Notes for P9 (labels):** `group_by_labels` measures the semi-join over `item_label` (choice 124).

**Measured** at 10⁶ (`docs/evidence/levels-s2-1000000-2026-11-28.md`), before the fixes (one run at
`20b7e88f0`, P95 end to end): `list_level` 32 ms, `progress_page` 29, `rollup_page` 1 829 against
`list_epics` 11, `group_by_parent` 746 (wide 922), `group_by_ancestor` cancelled by the statement
timeout, `group_by_labels` 82, `group_by_due` 15. After (three runs at `bf3dde96f`, P95 end to end,
then the slowest statement of five under auto_explain): `list_level` 22-29 ms, 13.8-23.5 ms (5-7 ms
by hand; ≤ 15, met by the database time, choice 168); `rollup_page` 36-51 against `list_epics` 11,
`DescendantFigures` 14.9-20.9 ms (≤ 40 added, met); `group_by_parent` 125-126, 29.4-41.8 ms (≤ 120,
met by the database time); `group_by_ancestor` 294-297, 122.4-137.0 ms (≤ 150, met by the database
time, twice it end to end); over 2 000 collections 404-411 and 366-506 end to end, statements 33-42
and 124-139 ms; once: `progress_page` 28 (met), `group_by_labels` 83 (met), `group_by_due` 15 (met);
0459 0.0 s over 800 containers each run; load averages 2.5-3.1 before a run, 8.4-9.2 after it. After
the call-by-call fixes (choice 169; `c345c162c`, P95 end to end): 60 statements a call where there
were 63, 61 over 2 000 collections where there were 72; at 5·10⁴ `group_by_parent` 49 (49 before),
`group_by_ancestor` 83 (86), wide 74 (86) and 121 (138); at 10⁶ one run under a load average of 9.5:
`group_by_parent` 133, `group_by_ancestor` 310, wide 163 (404-411 before) and 345 (366-506).

**End gates** after P8: `make gate-integration` green on `dc782f074` (`test/integration` 458 s; its
test binary built before the P8 edits began); `make check` green on the exact tree of each of
`d67c22642` (an earlier run on a tree with the next commit's failing tests set aside as a patch, the
tree restored and run again), `4bde15aab`, `9f9e41db7` (its first run failed on errcheck in
`Roadmap.go`, fixed before the commit), `53709b7ba` and `01ab68369`; `api/` changed in the first
three, so `make generate` ran and left `git status --short` empty beyond the commit's own files
after each; `make locales` complete after `53709b7ba`; failing first:
`TestAddingColumnsAboveTheLimitAnswersTheJob` (no `board_placement_queued`),
`TestARoadmapDrawsTheEntriesOfAChosenLevel` and `TestAPlansEntriesAnswerTheirLevel` (no level), the
heads tests (undefined `Heads`), the CSV tests (undefined `Renderer`, no column);
`TestAViewKeepsALevelAParentAndAnAncestorLeaf` passed at once (choice 160); `go test -tags
integration -run
'TestColumnsAreAddedAndRemovedThroughREST|TestAddingColumnsToALargeListQueuesTheBoardPlacement'`
green after the code, not run before it; `make gate-integration` started in the background on
`01ab68369`, its result in the worker's report.

**End gates** after P7 and P8 in part: `make check` green on the exact tree of `623fb19d0` (its
first run failed on `TestEveryMutatingWorkUseCaseWritesTheHistoryOrSaysWhyNot`, `RemoveColumns` out
of order in the exemption list, fixed before the commit) and of `58c9530f0` (its first run failed on
gofmt, fixed before the commit); `api/` changed in both and `db/queries/` in `58c9530f0`, so `make
generate` ran and left `git status --short` empty beyond the commit's own files after each;
`AddColumns_test.go`, `RemoveColumns_test.go` and the backlog test failing first (undefined use
cases and fields), then green; `go test -tags integration -run
'TestColumnsAreAddedAndRemovedThroughREST|TestAddingColumnsToALargeListQueuesTheBoardPlacement|TestAListBecomesABoardAndBack'`
green; `make gate-integration` green on `623fb19d0` (`test/integration` 410 s; the P8 edits began
after its test binary was built); `go test -tags integration -run
'TestAPlansEntriesCarryTheirLevel|TestAPlanStaysInItsWorkspace'` green on `58c9530f0`'s tree; `make
gate-integration` not run on `58c9530f0`. `SwitchBoard_test.go`'s mapping test was written after the
code and passed at once.

**End gates** after P6: `make check` green on the exact tree of each of `ae39ff013`, `bdbb569a7`
(its first run failed on `TestEveryDetailCodeAPersonCanMeetIsInTheCatalogue`, the locales added
before the commit) and `547cf4a5f` (its first run failed on the documents check,
`docs/evidence/COVERAGE-2026-09-18.md` lacking a row for `DropItemOnGroup`, added before the
commit); `api/` and `db/queries/` changed in `ae39ff013` and `api/` in `547cf4a5f`, so `make
generate` ran and left `git status --short` empty beyond the commit's own files after each; `go test
-tags integration -run TestARollupKeepsAnAmountsDigitsThroughREST ./test/integration/` failing first
(`1999999999999.9998`), then green with `TestDescendantFigures`; `BoardDrop_test.go` and
`DropItemOnGroup_test.go` failing first against stubs, then green; `make gate-integration` green on
`547cf4a5f` (`test/integration` 409 s).

**End gates** after P5: `make check` green on the exact tree of each of `d8715d8c0` (its first form
passed `make check` while the test file was untracked; the next run's documents check refused the
citation `Data.md` in a comment, amended before anything built on it), `36ea96dd0`, `d20c708f9`,
`762512a3f` and `7354360ff`; `api/` and `db/queries/` changed in `d8715d8c0` and `db/queries/` in
`7354360ff`, so `make generate` ran and left `git status --short` empty beyond the commit's own
files after each; `go test -tags integration -run TestDescendantFigures ./test/integration/` failing
first against a stub, then green; `TestASummaryByDueBucketComesInTheBucketsOrder` and
`TestASummaryByLevelComesInTheLaddersRank` failing with the order switched off, then green;
`TestASummaryByParentAnswersUnavailableAndNoneLast` green with and without the change (choice 142);
`make gate-integration` FAIL on `762512a3f` on `TestDescendantFiguresStopAtTenThousand` alone (the
plan over the bound, choice 139; `test/integration` 407 s), then green on `7354360ff`
(`test/integration` 411 s).

**End gates** after P5's first two parts: `make check` green on the exact tree of `bf13bf444` and of
`9c106b718` (the second's first run failed on gofmt of `Port.go`, fixed before the commit); `api/`
changed in both, so `make generate` ran and left `git status --short` empty after each; no new
statement, so no Testcontainers test; `make gate-integration` started in the background on the notes
commit, its result in the worker's report.

**End gates** after P4's seventh part (the summaries): `make check` green on the exact tree of each
of `2bbb2e090`, `6838f3c78`, `59a8de6ff` and `7116b87d4`; no change under `api/` or `db/queries/`,
so `make generate` did not run; `go test -tags integration -count=10 -run
TestADetachedReadLeavesTheCallersTransactionAlone ./test/integration/` green; `go test -tags
integration -run TestASummaryBy ./test/integration/` failing first (the labels and options tests
refused, the parent test not compiling), then green; `make gate-integration` green on `7116b87d4`
(`test/integration` 407 s, `TestADetachedReadLeavesTheCallersTransactionAlone` included). The
previous worker's run on `d220423b9` ended FAIL on
`TestADetachedReadLeavesTheCallersTransactionAlone` alone (`test/integration` 408 s), fixed in
`2bbb2e090`.

**End gates** after P4's sixth part (`due_bucket`): `make check` green on the exact tree of
`0a3442ae6` (the first run failed on gofmt of `Fuzz_test.go`, fixed before the commit); no change
under `api/` or `db/queries/`, so `make generate` did not run; `go test -tags integration -run
TestAGroupingByDueBucketCutsTheDueDates ./test/integration/` failing without the repository's
`groupKeyOf` change, then green; `make gate-integration` started in the background on the notes
commit, its result in the worker's report.

**End gates** after P4's fifth part: `make check` green on the exact tree of each of the three
commits and of the notes commit; `db/queries/` changed, so `make generate` ran and left `git status
--short` empty after `cddce5b3d`; `go test -tags integration -run
'TestAGroupingBySeveralChoicesShowsAGroupPerOption|TestAnExactCountBesideSeveralChoices'
./test/integration/` green (each run failing first); `make gate-integration` started in the
background on the notes commit, its result in the worker's report.

**End gates** after P4's fourth part: `make check` green before the first commit (it ran while the
second commit's edits landed), again before the second commit, and before the third and fourth on
the tree holding both; no change under `api/` or `db/queries/`, so `make generate` did not run; `go
test -tags integration -run
'TestAGroupingByLabels|TestTheAncestorOnALevel|TestAParentSharedByItem|TestAGroupByTheParentAcrossPlaces|TestAGroupingByParentPagesItsGroups|TestAGroupByParentAnswersItsHead|TestTheParentAcrossPlacesMatches'
./test/integration/` green; `make gate-integration` green (`test/integration` 401 s).

**End gates** after P4's third part: `make check` green before each of the two commits (the first on
the tree of that commit alone); no change under `api/` or `db/queries/`, so `make generate` did not
run; `go test -tags integration -run
'TestTheAncestorOnALevel|TestAParentSharedByItem|TestAGroupByTheParentAcrossPlaces|TestAGroupingByParentPagesItsGroups|TestAGroupByParentAnswersItsHead'
./test/integration/` green; `make gate-integration` green (`test/integration` 401 s).

**End gates** after P4's second part: `make check` green on each of the three commits; no change
under `api/` or `db/queries/`, so `make generate` did not run; `go test -tags integration -run
'TestAGroupByTheParentAcrossPlacesHidesAnUnreadableParent|TestAGroupByParentAnswersItsHead|TestTheParentAcrossPlacesMatches|TestAGroupingByParentPagesItsGroups|TestAParentInAnotherPlaceIsWithheld'
./test/integration/` green; `make gate-integration` green (`test/integration` 404 s).

**End gates** after P4's part: `make check` green; `make generate` with an empty `git status
--short` after `52a5fa4ff` and again after `17c0b1e1f`; `go test -tags integration -run
'TestAGroupingByParentPagesItsGroups|TestTheQueryFiltersAndGroupsByTheLevel' ./test/integration/`
green; `make gate-integration` green (`test/integration` 401 s).

**End gates** after P3: `make check` green; `go test -tags integration -run
TestTheQueryFiltersAndGroupsByTheLevel ./test/integration/` green; `make gate-integration` green
(`test/integration` 401 s); no change under `api/` or `db/queries/`, so `make generate` did not run.

**End gates** after P2: `make check` green; `go test -tags integration -run TestTheViewsBackfill
./test/integration/` green; `make gate-integration` green (`test/integration` 402 s). Then (choices
161-168), P9 done: the harness `TestViewsAtScale` (`20b7e88f0`, `46038d336`); a function under
row-level security is no index condition (`known-traps.md`): the nearest ancestor reads its path by
key (`7e421dc3f`) and `DescendantFigures`' range closes at its top (`c0d8b9bff`); `ancestor.<key>`
groups in data §8.3's two phases, each read fenced (`2d3e4ebef`, `bf3dde96f`); the parent grouping's
heads one set read by key (`d07477509`); no migration (0461 unused); tests
`test/integration/views_plan_test.go` (three plan tests as `hubtask_app`, each failing on the code
before; its seed fixed in `0704a8857`), `query/Ancestor_test.go`, `query/grouping_test.go`,
`FuzzCompile` (20 s green, twice). Tests changed on purpose: `TestAGroupingByAncestorPagesItsHeads`,
`TestAnAncestorLeafComparesTheNearestAncestorOnTheLevel`,
`TestAGroupingByTheParentAcrossPlacesKeepsAnUnreadableParentOut` (the heads' set), `assertAlphabet`
(`~`), `TestDescendantFiguresStopAtTenThousand` (tree order in `COLLATE "C"`, both ends of the range
in its plan).

**End gates** after P9: `make gate-integration` green on `0704a8857` (`test/integration` 433 s; the
two runs before it failed on the plan tests' seed and on a too broad `BitmapAnd` check, fixed in
that commit); `make check` green on the exact tree of each of `7e421dc3f`, `c0d8b9bff`, `2d3e4ebef`,
`d07477509`, `bf3dde96f`, `0704a8857`; `make generate` left `git status --short` empty beyond the
change in `c0d8b9bff`.

**End gates** after P11: `make check` green on the exact tree of each of `8cf679f6c`, `6747963e6`,
`c345c162c`, `2e15f3101`, `bc898ef9d` and `0e02333a8`; the three Part A tests failing first; no
`api/` or `db/queries/` change, so `make generate` did not run; `make gate-integration` FAIL on
`bc898ef9d` on `TestIDsAfterWalksOnlyTheCallersEntries` alone (the paging test's 402 entries in
tenant B), then green on `0e02333a8` (`test/integration` 429.7 s); `TestViewsAtScale` at 5·10⁴
before (`93d635871`) and after (`c345c162c`), and once at 10⁶ after.

**The review's fixes** (the independent review of S2, findings 1-6): a rollup over a field hidden
from the reader is refused `fields.read_restricted` as a filter over it is, in the query and so in
its exports and the saved views (`Spec.CustomKeys` names the rollup's fields; `b251d22c7`); the
sprint backlog's unavailable group is `view.GroupUnavailable` (`650b6d306`); the MCP `group_by`
description names `parent`, `parent_id`, `ancestor.<key>` and `labels` as paging at 200 groups
(`23e155ebe`); UC-WRK-49 checks 1 and 2 name the web app alone (`7d52b47c4`); a group's rows by
ancestor come whole from their statement, not read again by key (`f9b2e048e`, choice 170), measured
once at 10⁶ (`539652cc8`); the `columns:add` race recorded, not built (choice 171, `cedd7ce98`).
Tests: `TestARollupOverAHiddenFieldIsRefusedToWhoeverMayNotSeeIt` (`FieldSight_test.go`),
`TestTheKeysNameARollupsField` (`view/CustomShape_test.go`),
`TestARollupOverAHiddenFieldIsRefusedThroughREST` (`test/integration/rollup_rest_test.go`, failing
first against the old `CustomShape.go`: the reader without the field read the sum). Test changed on
purpose: `TestAGroupingByAncestorPagesItsHeads` (the rows answered whole, choice 170).

**End gates** after the review: `make check` green on the exact tree of each of `b251d22c7`,
`650b6d306`, `23e155ebe`, `7d52b47c4`, `f9b2e048e`, `539652cc8` and `cedd7ce98`; no change under
`api/` or `db/queries/`; failing first: the two unit tests above,
`TestARollupOverAHiddenFieldIsRefusedThroughREST` (200 with the sum) and
`TestAGroupingByAncestorPagesItsHeads` against the new expectation; one 10⁶ `TestViewsAtScale` run
at `f9b2e048e` (433 s); `make gate-integration` green on `cedd7ce98` (`test/integration` 429.6 s).
The checkpoint before the review: `make generate` without diff, `make verify`, `make
gate-integration` (423.5 s) and `make gate-data` green on `5da720923`.

### S3 Server: products and options

**Commits:** `3fff01d6a`, `f2c83e96c`, `fbb654ea8`, `3b43fb44f`, `b3860e3a5`, `07366834c`,
`372e8a1aa`, `0b2ae985f`, `50bfe1cee`, `7a3c8551e`, `082082775`, `c5221ffae`, `0c4720816`,
`1b8c5623a`, `2ef2ca15b`, `bb4a972d0`, `a9fd35772`, `7efb3a044`, `c7e2df7f9`, `dd9592e7a`,
`4315eef3c`, `cb8b8ef9b`, `c6fc9ebb8`, `c0a22500f`, `23707f923`, `fb4759e98`, `7f4af5d37`,
`af1bcf233`, `13e1129bd`, `29f37bc54`, `68729df4f`, `f4d380a37`, `d0236cf32`, `d2ae79187`,
`c91e10ed8`, `88b04e65e`, `c7a878664`, `0d78f59a2`, `c5f7f834a`, `ad5682c88`, `0a6a7603a`,
`2514cf4fd`, `ca3fee4b0`, `daef7a8ea`, `29d4da2ab`, `2fc3581d5`, `46612c1d3`, `30dfd5a4c`,
`b7313c975`, `d81f8d8fb`, `bc801968f`, `f4a0cdf84`, `7eef707e6`, `5fcc5f452`, `5029af1f2`,
`28c6fcf8d`, `45d029a2d`, `4553e0a95`, `f2a674875`, `0fe80395c`, `85e100ef7`, `de230e2bf`,
`a468af356`, `1a6f43600`, `12b57e792`, `4eff1aac4`, `56c71486f`, `216d842df`, `099a9c2b5`,
`73273238f`, `fb3bd07c3`, `ec5ef8171`, `205d163fc`, `91915ff96`, `e30bbe64e`, `6d03d09c4`,
`27c73753b`, `c392d211a`, `b74a77d94`, `842ee69ef`, `9a4a46ab9`, `d26d75f92`, `209be830e`,
`b12127c37`, `0a66e35d4`; the notes commits
`75ca0fed0`, `a6f3d16be`, `61f6eb0de`, `f337cc5e1`, `f684a843d` and this record's

**The cut** (inside out, as S2's; each package runs `make check`, and `make generate` with an empty
`git status --short` where it touches `api/` or `db/queries/`, `make gate-integration` where it adds
or changes a query or a migration; the contract of an operation lands with its use case, so the
parity and contract gates never see an operation without one):

- **P1** migration 0460 (`0460_module_options_backfill.sql`, data §6.1, §6.2; data only, so
  `db/schema.sql` stays) and `test/integration/module_options_backfill_test.go`: a migrator bound by
  forced row security; every `module.*` option of application §3.1 `"ON"` with the module's hold
  where `module.<m>` is stored `true` at `WORKSPACE`, `HUB`, a plan and the installation, a stored
  `false` writing nothing; `module.agents.approve_every_act` `"AVAILABLE"` at the workspace (also
  where only a hub stores Agents), a plan and the installation, never at a hub; help articles only
  where the desk resolves on for the place; *Types and forms* where a structure layer names entry
  types (`tenant`, hub, collection); the four flags written nowhere and their values kept;
  `module.insight` copied from `module.goals` at every level; a value already stored kept; a rerun
  writing nothing; `level.version` raised; the policies gone.
- **P2** the domain (D-13, D-14): `Insight`, the catalogue of application §3.1 complete with
  `Needs []OptionRef` and the four flag options (`FlagKey`, kind `FLAG`, their new levels),
  `Options(Key)`, `module.Needs` (desk → Workflows and *Types and forms*, Posts → none),
  `Unmet` over options, `Set.RequireOption`, `module.option_not_in_hub`; `Module_test.go`,
  `Option_test.go` (the resolution table of §3.2 row by row).
- **P3** the option operations (contract §7.1, §7.2): `Module` gains `INSIGHT`; `ModuleOption`,
  `ModuleOptionList`, `ModuleOptionSwitch`, `ModuleStandardSet`; `ModuleState.options`, `bundle`,
  `hubs_using`; `ModulesOn.options_on`; `listModuleOptions`, `setModuleOption` (pinning on a
  workspace ON ↔ AVAILABLE change), `setModuleStandardSet`, `previewModuleOptionReach`; `SetModule`
  pinning every option's effective value at a hub it switches on; the sqlc queries
  `CountHubsUsingModules`, `CountOptionReach` with Testcontainers and cross-tenant tests;
  `standard_set_test.go`, `collection_options_test.go`; the codes of contract §14 in both locales.
- **P4** every option attached (application §3.1) to its descriptors and `usecase.Field.Option`
  inputs, `CreateWorkItem.entry_type` never for a system type's key; the object map gains
  `timesheet_id` and `view_id`; `ModuleGate_test.go` for every option, the architecture test
  holding every option to a descriptor or field (except *Sessions*, *Every act approved*).
- **P5** the moves (application §3.3-§3.5): notes in the base (`descriptor(d, option)`, the Wiki
  core and options, `ListPages` flat with the Wiki off, `PageReach.Readable` without Knowledge);
  approvals under Workflows with `TakeStep` and the designer's step approval fail closed
  (`TakeStep_test.go`); dashboards and digests under `INSIGHT`, the goals widget alone answering
  `module.off {GOALS}`; Posts without Knowledge (`knowledge/Posts_test.go`); business calendars
  without the desk; the three exports without a module.
- **P6** *Every act approved* in admission (§3.6); *Sessions* (§3.7); the findings of application §6
  on the realtime door (a whiteboard's live document refused `module.off {WHITEBOARD}`) and the
  alert intake (Assets and *Discovery* at the connector's hub), each test first.
- **P7** bundles (contract §10): `add_only` (`state: KEPT`), `relevel` (the rank both ways),
  `adds`, `requires_floor`, `update_waiting`; `ModuleState.bundle` and the *Started from* record
  from `config_hub_template_use`; `config/Plan_test.go`.
- **P8** the doors: MCP tools and `hubctl` commands of the four operations; the configuration
  document's `modules.options` and `collection_options`; `option_lock_doors_test.go`,
  `option_off_keeps_data_test.go`.
- **P9** sync: the `setting` record's options and `collection_id` (contract §16); dashboards leave
  the Goals case of `moduleOf`.
- **P10** measurements: the duration of 0460 at 10⁶ (one statement over five seconds becomes a
  walk), `hubs_using`, `option_reach` (≤ 20 statements, 100 ms); `make gate-upgrade` with the
  option and Insight rows present.
- **P11** the documents: `security.md` §4 (T-35, T-37); `domain-model.md` §3.11, §5;
  `configuration.md` §8, §9; `offline-sync.md` §3.1; `known-traps.md`; the use cases' *Today*;
  the two matrices by `make generate`.

**Done:** P1 (choice 175): `0460_module_options_backfill.sql` and
`TestTheOptionsBackfillKeepsWhatEveryPlaceHas` (failing first on every row, green with 0460); the
0444 test migrates to 0444 alone, since 0460 raises `level.version` as well. P2 in part (choices
172-174, 176-178): `Option.Needs`, `Option.FlagKey`, `IsFlag`, `Key.Options`, a flag option
resolved by its flag, `CheckOptionWrite` with `module.option_value_invalid`,
`module.option_hub_only`, `module.option_not_in_hub` in both locales, `UnmetOption` over a
catalogue, one set of words for every option's values (`OptionRules_test.go`, `catalogue.test.ts`);
`INSIGHT` in the contract's `Module` and the domain, with its names in both locales.

P3 in part (choices 179-186, premises 59, 60): one pin statement for flags and options
(`PinHubSettingValues`, with its cross-tenant test); `listModuleOptions` and `setModuleOption`
with the schemas of contract §7.1 (`ModuleOptions_test.go`: UC-WRK-50 checks 6, 9 and 10 on the
server); `setModuleStandardSet` (`StandardSet_test.go`, check 10); `SetModule` pinning every
option's value at a hub it switches on and at each chosen hub (check 6); `module.option_unknown`
in both locales and `module.needed` naming what is switched on.

The rest of P3 (choices 187-194, premises 61, 62): `ModuleState.options` (`ModuleOptions_test.go`);
`ModuleState.hubs_using` through `CountHubsUsingModules` (`ModuleHubs_test.go`, and
`hubs_using_test.go` with its cross-tenant test); `ModulesOn.options_on`
(`ContainerModules_test.go`); `previewModuleOptionReach` through `CountOptionReach`, its first
statement `CountOwnLevelReach` (`PreviewModuleOptionReach_test.go`, UC-WRK-50 check 8 on the
server; `option_reach_test.go` with its cross-tenant test); `standard_set_test.go`, UC-WRK-50
check 10 through the registry against PostgreSQL.

P4 in part (choices 195-200, premises 63-65): *Types and forms* attached - the seven entry-type
operations through the gate, `createWorkItem.entry_type` in the use case (`requireTypesForms`,
`EntryTypeHubGate_test.go`), the desk's need (`Key.NeedsOptions`,
`TestTheDeskAddsTypesAndFormsAndKeepsIt`), its name in both locales, its row in
`ModuleGate_test.go` (`TestEveryOptionGatesTheOperationsOfItsRow`, which holds every option to the
operations of its row) and `CountTypesFormsReach` (`option_reach_test.go` with its cross-tenant
test).

P4's next rows (choices 201-208, premises 66-68), each with its operations through the gate, the
contract's descriptions, its name in both locales and its row in `optionRows`: *Releases* (the
eight release operations; `CountReleasesReach`), *Baselines and tolerances* (the eight baseline
and tolerance operations, `baseline_id` in the object map; `CountBaselinesReach`), *Estimates*
(`SetEntryEstimate`, `ClearEntryEstimate`, and `readEstimatesVsActuals.plan_id` as a field;
`CountEstimatesReach`), *Sprints* (the twelve sprint operations, needing Estimates;
`CountSprintsReach`), Whiteboards' *Comments* (the four board comment operations;
`CountWhiteboardCommentsReach`) and the desk's *Promises* (the seven SLA operations, no reach
statement yet). Each reach statement has its cross-tenant test in `option_reach_test.go`.

Then (choices 209-214, premises 69-71): *Promises*' statement `CountPromisesReach`; a board
comment's change and deletion judged at its board's hub (`comment_id` in the object map for
Whiteboards' operations alone, choice 206); the desk's *Reply templates* (the four reply template
operations; `CountReplyTemplatesReach`) and *Satisfaction* (`RateMyRequest`;
`CountSatisfactionReach`), each with its operations through the gate, the contract's descriptions,
its name in both locales and its row in `optionRows`.

Then (choices 215-220, premises 72-75): the desk's *Public forms*, the first flag row, built on
choice 213's proposal: `setting.PublicFlag`, the flag's definition with the hub only narrowing
(`TestAHubOnlyNarrowsAFlagOption` for the three flags that open something to the world, failing
first); the gate reading a flag option's own key
(`TestTheGateReadsAFlagOptionByItsFlagAndAHubOnlyNarrowsIt`); the three public form operations
through the gate; a link closed where its hub leaves the option out
(`TestAPublicFormAnswersOnlyWhileEverythingBehindItHolds`, failing first); `setModuleOption`
asking MANAGE_MEMBERS for a flag at the workspace and refusing an agent
(`TestAFlagOptionIsSwitchedByWhoMayOpenIt`, failing first); the contract's sentences, its row in
`optionRows`, and `CountPublicFormsReach` with its cross-tenant test (failing first).

Then (choices 221-225, premises 76-78): the desk's *Requester organisations* - first premise 75's
exposure closed in the use case (`Portal.Options`;
`TestTheOrganisationIsReadOnlyWhereItsOptionIsInUse`, failing first): a colleague's request read
through the organisation, the organisation named by `ListMyRequests` and its `scope=ORGANISATION`
only where the option is in use at the request's hub; then the three organisation operations through
the gate, the contract's sentences, its name in both locales, its row in `optionRows`, and
`CountRequesterOrganisationsReach` with its cross-tenant test (failing first). Then Assets'
*Discovery*: its fourteen operations through the gate, `connector_id`, `run_id`, `hold_id` and
`duplicate_id` in the object map for Assets alone, so the five operations premise 75 names are
judged at their hub; the contract's sentences, its name in both locales, its row in `optionRows`,
and `CountDiscoveryReach` with its cross-tenant test (failing first).

Then (choices 226-233, premises 79-83), each row with its operations through the gate, the
contract's sentences, its name in both locales, its row in `optionRows`, and its reach statement
with its cross-tenant test in `option_reach_test.go`, failing first: Assets' *Attestation* (the
seven campaign operations, `campaign_id` in the object map for Assets alone;
`CountAttestationReach`), *Device and licence register* (the four register operations;
`CountRegisterReach`) and *Software* (the three alias operations and `ListSoftwareProducts`;
`CountSoftwareReach`); Time's *Timesheets and approval* (the seven timesheet operations, no
`timesheet_id`; `CountTimesheetsReach`), *Capacity and absences* (the eight capacity and absence
operations; `CountCapacityReach`) and *Rates and budgets* (the nine rate and budget operations and
`ExportTimeRecords.costs`; `CountRatesBudgetsReach`); Goals' *Portfolios and roadmap* (the eight
portfolio operations, judged at the workspace; `CountPortfoliosReach`).

Then (choices 234-241, premises 84-86) P4's last row and its open items, and P5's first row:
Goals' *Public roadmaps* - `goal.PublicRoadmapsDefinition` is `setting.PublicFlag`, the option
`{Goals, "public_roadmaps", FlagKey, Needs: Portfolios}` gates the three portfolio public-link
operations at the workspace, the policy's read and write carry no `Option`, the public read asks
Portfolios at the workspace (`TestARoadmapsPublicLinkOpensItReadOnlyWhileTheWorkspaceAllowsIt`,
failing first), the contract's sentences, its row in `optionRows` (failing first), a hub's settings
page drawing the flag (`catalogue.test.ts`, failing first) and `CountPublicRoadmapsReach` with its
cross-tenant test (failing first); the catalogue held to application §3.1
(`TestTheCatalogueIsTheSpecificationsTable`) and 0460's list to it
(`TestTheBackfillsOptionsAreTheCatalogues`), so P4 is done. Then choice 211's proposal (the
satisfaction question by mail and its link asking Satisfaction at the entry's hub,
`TestTheQuestionByMailAndItsLinkAskSatisfactionAtTheEntrysHub`, failing first), choice 225's
(Discovery's scheduled pull and pushed inventory asking the option at the connector's hub,
`TestAScheduledPullAndAPushedInventoryAskDiscoveryAtTheConnectorsHub`, failing first) and choice
232's open item (a portfolio's budget through the module gate, `portfolioBudgets` in the
composition root, `TestAPortfoliosBudgetIsReadThroughTheModuleGate`, failing first). P5's first
row: the Wiki's *Translations* (the three language-variant operations at the page's hub; its name
in both locales, its row in `optionRows`, failing first; `CountTranslationsReach` with its
cross-tenant test, failing first).

Then (choices 242-248, premises 87-93): premise 86 closed test first - `ReadArticle` and
`SuggestArticles` answer a language variant only where the page's hub uses *Translations*, asked
through the space's `OptionsInUse` as the system
(`TestAnArticleIsReadInItsOwnLanguageWhereItsHubLeavesTranslationsOut`, failing first); the
Knowledge split of application §3.3 - `descriptor(d, option)`, the base operations without a
module, the Wiki's core keeping `KNOWLEDGE`, the Wiki's inputs of a note as fields naming the
product (`TestTheWikisInputsOfANoteAreRefusedWhereTheWikiIsOff`), `ListPages` flat with the Wiki
off (`TestWithTheWikiOffAHubsPagesAreAFlatList`, failing first;
`TestAFlatListOfPagesLeavesTheWikisOut` against PostgreSQL), `PageReach` without the Wiki; then
the Wiki's *Comments* (the four page comment operations at the page's hub, `comment_id` in the
object map for the Wiki's operations; its name in both locales, its row in `optionRows`, failing
first; `CountPageCommentsReach` with its cross-tenant test, failing first).

Then (choices 249-254, premises 94-97): the Wiki's *Drafts and verification* as choice 248 proposed:
the hub's own flag (`Option.HubAlone`, `setting.HubFlag`, which `knowledge.DraftsDefinition` now
is; `TestDraftsStayTheHubsOwnSwitch`, failing first), so a hub that stored true keeps its drafts;
`PublishPage`, `DiscardPageDraft` and `VerifyPage` through the gate at the page's hub; the review
reminder asking the option as the system
(`TestAReviewIsToldOnlyWhereItsHubUsesDraftsAndVerification`, failing first); `setModuleOption`
leaving it at a hub only once no draft waits (`TestDraftsLeaveAHubOnlyOnceNoDraftWaits`, failing
first); its name in both locales, its row in `optionRows` (failing first) and `CountDraftsReach`
with its cross-tenant test (failing first). Then *Sharing outside*:
`knowledge.PublicLinksDefinition` is `setting.PublicFlag`, the option gates `CreatePagePublicLink`
and `DeletePagePublicLink` at the page's hub, the public read asks it at the page's hub
(`TestAPublicLinkOpensThePageAloneWhileTheWorkspaceAllowsIt`, failing first), its name in both
locales, its row in `optionRows` (failing first) and `CountPublicLinksReach` with its cross-tenant
test (failing first).

Then (choices 255-261, premises 98-99): the Wiki's *Help articles* - the six portal operations
through the gate, each judged at the service's hub by its `collection_id`; the gate refusing an
option in use whose product is off at the place `module.off`
(`TestAnOptionNeedingAProductIsRefusedWhereThatProductIsOff`, failing first); its name in both
locales, its row in `optionRows` (failing first) and `CountHelpArticlesReach` with its
cross-tenant test (failing first). Then Approvals under Workflows - the six approval and delegation
operations gated by `module.workflows.approvals` in place of the desk; `TakeStep` refusing a step
that waits for an approval `module.option_off` before any approval opens
(`TestAStepWithAnApprovalIsNeverTakenWithoutApprovals`, failing first) and the designer refusing a
step's approval the same way (`TestAStepApprovalIsWrittenOnlyWhereApprovalsIsInUse`, failing
first), both closed without the port; its name in both locales, its row in `optionRows` (failing
first) and `CountApprovalsReach` with its cross-tenant test (failing first).

Then (choices 262-270, premises 100-104) P5's last moves, so P5 is done, and P6's first two rows:
dashboards and digests under Insight - the ten operations' `Module` is `INSIGHT`, judged at the
dashboard's hub by `dashboard_id`, and a goals widget asking Goals at the dashboard's place, alone
answering `module.off` where it is off (`TestTheDashboardOperationsAreInsights`,
`TestAGoalsWidgetAloneAnswersGoalsOffWhereGoalsIsOff`, failing first); Posts needing nothing but
the base (`TestAPostIsWrittenThroughTheBaseNotes`, `TestOnlyTheServiceDeskNeedsAnotherModule`,
`TestPostsSwitchOnAloneAndLeaveTheWikiFree`, failing first); the six business calendar operations
without the desk (`TestBusinessCalendarsAreTheBase`, failing first); `ExportWhiteboard` and
`ExportTimeRecords` without a module (`TestTheThreeExportsNeedNoProduct`, failing first); choice
259's proposal (`TestAnApprovalWaitingWhereApprovalsWentOutOfUseRemindsNobody`, failing first).
Then *Every act approved*: the option in the catalogue, admission holding every act but a read
where it is in use at the act's place (`TestTheKillSwitchStopsEveryAct`'s new rows,
`TestAnOptionIsAskedWhereAnActsInputPlacesIt`,
`TestEveryActWaitsForAPersonWhereEveryActApprovedIsInUse`, failing first), its name in both
locales, the contract's sentence on `AgentPolicy`; and *Sessions*: the option in the catalogue,
its name in both locales, and `known-traps.md`'s "an option the server cannot hold" (§3.7, premise
104's reading of `Coverage.go`).

Then (choices 271-277, premises 105-109) P6's last two rows, so P6 is done, and P7's first two:
the realtime door's product check - `realtime.Place` names its product and its hub, the
whiteboard's `Locator` answers Whiteboards at the board's hub, a page's names its hub and no
product, and `Open`, `Append` and `Compact` refuse `module.off {WHITEBOARD}` where Whiteboards is
off there (`TestAWhiteboardsLiveDocumentIsRefusedWhereWhiteboardsIsOff`, the two locator tests'
new assertions, failing first); the alert intake - `DeliverAlerts` asks Discovery at the
connector's hub before it reads the delivery
(`TestAnAlertIsRefusedWhereItsHubHasAssetsOffOrLeavesDiscoveryOut`, failing first). P7:
`ModuleState.bundle` through `config.TakenTemplates.Bundles` (`config/Plan_test.go`'s
`TestABundleNamesTheTemplateThatSwitchedAProductOnHere`,
`TestAModulesStateNamesTheBundleThatSwitchedItOnThere`, failing first) and `add_only` with
`state: KEPT` and `adds` (`TestABundleAddedOnlyAddsWhatThePlaceLacksAndKeepsTheRest`, failing
first; `TestABundleAddedOnlySwitchesOnTheProductsThePlaceLacks`, which holds what the plan did
before and so could not fail first).

**Not done:** P2's catalogue rows of application §3.1 (with P4, choice 172); of P3
`ModuleState.bundle` (P7), `collection_options_test.go` and the *collection*
marks (with P8's section, choice 195), the preview's hubs and collections reached (S9, choice 190)
and each option's own statement in `CountOptionReach` (with its row, P4); the plans of
`CountHubsUsingModules`, `CountOwnLevelReach` and `CountTypesFormsReach` read as `hubtask_app`
(P10); the hub level of `knowledge.public_links` (with its row, choice 215); a handed-in week
once Timesheets leaves use (choice 230); the roadmap's bars through the bare `Steward.Schedules`
(choice 241); the replica's and the search's reads of Assets' and
Time's records (premise 80, with P9); the reads premise 96 names; a hub's own screen for
*Sharing outside* (S9, choice 253); of P6 the client's half of *Sessions* (with the client
stage); of P7 `relevel`, `requires_floor`, `update_waiting` with `levels.release_incomplete` on an
apply above the floor, and the *Started from* line (the client stage reads `ModuleState.bundle`
and the hub's template uses); a post's live document (choice 273, for the owner); P8-P11.

**Measured:** nothing yet.

**End gates** after P1: `make check` green on the exact tree of `3fff01d6a`; `make
gate-integration` green on `3fff01d6a` (`test/integration` 427.8 s). After P2's part: `make
check` green on the exact tree of each of `f2c83e96c` and `fbb654ea8`; `make generate` and `make
api-client` leave `git status --short` empty on both. Not run: `make gate-integration` after P2
(no query or migration changed), `make verify`, `make gate-data`. After P3's part: `make check`
green on the exact tree of each of `3b43fb44f`, `b3860e3a5`, `07366834c` and `372e8a1aa`; `make
generate` and `make api-client` leave `git status --short` empty on each; `make gate-integration`
green on `3b43fb44f` (`test/integration` 431.7 s), the one commit that changed a query. Not run:
`make verify`, `make gate-data`. After P3's rest: `make check` green on the exact tree of each of
`0b2ae985f`, `50bfe1cee`, `7a3c8551e`, `082082775` and `c5221ffae`; `make generate` and `make
api-client` leave `git status --short` empty on each; the new integration tests green alone on
their commits; `make gate-integration` green on `c5221ffae` (`test/integration` 424.7 s). Not
run: `make verify`, `make gate-data`.
After P4's *Types and forms*: `make check` green on the exact tree of each of `0c4720816` and
`1b8c5623a`; `make generate` and `make api-client` leave `git status --short` empty on
`0c4720816`, `make generate` on `1b8c5623a`; the two `CountOptionReach` tests green alone on
`1b8c5623a`; `make gate-integration` green on `1b8c5623a` (`test/integration` 430.0 s). Not run:
`make verify`, `make gate-data`, `make api-client` on `1b8c5623a` (no contract change), the client
and e2e suites beyond `make check`.
After P4's next rows: `make check` green on the exact tree of each of `2ef2ca15b`, `bb4a972d0`,
`a9fd35772`, `7efb3a044`, `c7e2df7f9`, `dd9592e7a`, `4315eef3c`, `cb8b8ef9b`, `c6fc9ebb8`,
`c0a22500f` and `23707f923`; `make generate` and `make api-client` leave `git status --short`
empty on each row's commit, `make generate` on each reach commit; each new `CountOptionReach` test
green alone on its commit; `make gate-integration` green on `23707f923` (`test/integration`
433.5 s). Not run: `make verify`, `make gate-data`, the client and e2e suites beyond `make check`.
After P4's rows to *Satisfaction*: `make check` green on the exact tree of each of `fb4759e98`,
`7f4af5d37`, `af1bcf233`, `13e1129bd`, `29f37bc54`, `68729df4f` and `f4d380a37`; `make generate` and
`make api-client` leave `git status --short` empty on each row's commit and on `7f4af5d37`, `make
generate` on each reach commit; each new `CountOptionReach` test green alone on its commit (not run
red first for *Promises*; red for *Reply templates* and *Satisfaction*); `make gate-integration` red
on `68729df4f` (`TestServiceDeskBlocksStayInTheirWorkspace`: Promises' reach test had written an SLA
policy into the shared tenant B), fixed in `f4d380a37`, green on `f4d380a37` (`test/integration`
433.1 s). Not run: `make verify`, `make gate-data`, the client and e2e suites beyond `make check`.
After P4's *Public forms*: `make check` green on the exact tree of each of `d0236cf32` and
`d2ae79187`; `make generate` and `make api-client` leave `git status --short` empty on
`d0236cf32`, `make generate` on `d2ae79187`; `CountPublicFormsReach`'s test red without the
statement, green alone with it; `make gate-integration` green on `d2ae79187` (`test/integration`
432.4 s). Not run: `make verify`, `make gate-data`, the client and e2e suites beyond
`make check`.
After P4's *Requester organisations* and *Discovery*: `make check` green on the exact tree of each
of `c91e10ed8`, `88b04e65e`, `c7a878664`, `0d78f59a2` and `c5f7f834a`; `make generate` and `make
api-client` leave `git status --short` empty on `c91e10ed8`, `88b04e65e` and `0d78f59a2`, `make
generate` on each reach commit; `TestTheOrganisationIsReadOnlyWhereItsOptionIsInUse` red with the
asking taken out, green with it; each new `CountOptionReach` test red without its statement, green
alone with it; `make gate-integration` green on `c5f7f834a` (`test/integration` 431.8 s). Not run:
`make verify`, `make gate-data`, the client and e2e suites beyond `make check`.
After P4's rows from *Attestation* to *Portfolios*: `make check` green on the exact tree of each of
`ad5682c88`, `0a6a7603a`, `2514cf4fd`, `ca3fee4b0`, `daef7a8ea`, `29d4da2ab`, `2fc3581d5`,
`46612c1d3`, `30dfd5a4c`, `b7313c975`, `d81f8d8fb`, `bc801968f`, `f4a0cdf84` and `7eef707e6`;
`make generate` and `make api-client` leave `git status --short` empty on each row's commit, `make
generate` on each reach commit; `TestEveryOptionGatesTheOperationsOfItsRow` red with each row
before its operations carried the option; each new `CountOptionReach` test red without its
statement, green alone with it; `make gate-integration` green on `7eef707e6` (`test/integration`
435.9 s). Not run: `make verify`, `make gate-data`, the client and e2e suites beyond `make check`.
After P4's last row, the proposals of choices 211 and 225, choice 232 and P5's *Translations*:
`make check` green on the exact tree of each of `5fcc5f452`, `5029af1f2`, `28c6fcf8d`,
`45d029a2d`, `4553e0a95`, `f2a674875`, `0fe80395c` and `85e100ef7`; `make generate` and `make
api-client` leave `git status --short` empty on each commit that changed the contract, `make
generate` on each reach commit; each new `CountOptionReach` test red without its statement, green
alone with it; `make gate-integration` green on `85e100ef7` (`test/integration` 428.1 s). Not
run: `make verify`, `make gate-data`, the client and e2e suites beyond `make check` (the one web
app test file `catalogue.test.ts` run alone, red then green).
After premise 86, the Knowledge split and the Wiki's *Comments*: `make check` green on the exact
tree of each of `de230e2bf`, `a468af356`, `1a6f43600` and `12b57e792` (the web app's node suite,
`catalogue.test.ts` with it, inside `make check` on `1a6f43600`); `make generate` and `make
api-client` leave `git status --short` empty on each commit that changed the contract, `make
generate` on `12b57e792`; `TestAFlatListOfPagesLeavesTheWikisOut` and
`CountPageCommentsReach`'s test green alone, the latter red without its statement; `make
gate-integration` green on `12b57e792` (`test/integration` 436.4 s). Not run: `make verify`,
`make gate-data`, the e2e suites, `TestAFlatListOfPagesLeavesTheWikisOut` red without `flat`.
After *Drafts and verification* and *Sharing outside*: `make check` green on the exact tree of each
of `4eff1aac4`, `56c71486f`, `216d842df` and `099a9c2b5`; `make generate` and `make api-client`
leave `git status --short` empty on `4eff1aac4` and `216d842df`, `make generate` on each reach
commit; every new test red before its change (the domain and review tests first red by a missing
field, then red by behaviour once the field stood), each new `CountOptionReach` test red without
its statement, green alone with it; `make gate-integration` green on `099a9c2b5`
(`test/integration` 440.2 s). Not run: `make verify`, `make gate-data`, the e2e suites.
After *Help articles* and Approvals: `make check` green on the exact tree of each of
`73273238f`, `fb3bd07c3`, `ec5ef8171` and `205d163fc`; `make generate` and `make api-client`
leave `git status --short` empty on `73273238f` and `ec5ef8171`, `make generate` on each reach
commit; every new test red before its change (the catalogue's table test red without the
option, the use case tests first red by a missing field, then by behaviour once it stood), each
new `CountOptionReach` test red without its statement, green alone with it; `make
gate-integration` green on `1bcbbbdd3` (`test/integration` 429.2 s). Not run: `make verify`,
`make gate-data`, the e2e suites.
After P5's last moves, *Every act approved* and *Sessions*: `make check` green on the exact tree
of each of `91915ff96`, `e30bbe64e`, `6d03d09c4`, `27c73753b`, `c392d211a`, `b74a77d94` and
`842ee69ef`; `make generate` and `make api-client` leave `git status --short` empty on
each commit that changed the contract or the catalogue; every new test red before its change
(the dashboard, gate and reminder tests first red by a missing field or method, then by
behaviour once it stood); no query changed, so no `CountOptionReach` statement and no
integration test was added; `make gate-integration` green on `842ee69ef` (`test/integration` 433.3 s). Not run: `make verify`, `make gate-data`, the e2e
suites.
After P6's last rows, `ModuleState.bundle` and `add_only`: `make check` green on the exact tree of
each of `9a4a46ab9`, `d26d75f92`, `209be830e` and `b12127c37`, but the last left the web app's
typecheck red: `KEPT` reached the generated client, which the check of that tree did not
typecheck, and `takenFirst` knew two states; the fix is `0a66e35d4`, its test red first by the
typecheck, `make check` green on its tree with this record's edit beside it. `make generate` and `make
api-client` leave `git status --short` empty on `209be830e` and `b12127c37`; every new test red
before its change but the one named above (the realtime, locator, bundle and module state tests
first red by a missing field or method, then the realtime test by behaviour once the field stood;
the alert and `add_only` tests by behaviour); no query or migration changed; `make
gate-integration` green on `b12127c37` (`test/integration` 428.8 s). Not run: `make verify`, `make
gate-data`, the e2e suites.

## Premises

Premises of the concept or specification the code proved false, and how the build went on.

**Stage S0** (read on `main` at `2bd6184fd`):

1. *84 wording places* (concept §8): recounted, 96 in the concept's areas and ten more beside them,
   each with file and line in [`wording-places.md`](./wording-places.md). The study of 2026-11-21
   was not kept, so the difference cannot be traced place by place.
2. *17 AI prompt files* (concept §8, `build.md` S12): 18 files say "a task manager"; twelve prompts
   are in use at their newest version, and S12 writes a new version of those twelve.
3. *The selects over the three shapes, 18 or 19* (`specification/README.md` §5): 18 keys hold 20
   selects per language (`items.parent_type_invalid` and `templates.node_not_permitted` two each),
   and `entry_types.level_unknown` names the three in prose - 19 keys, as `clients.md` §4 lists
   them; `items.type_unknown` names the shape keys of `type`, which stays the shape, and keeps its
   words. `clients.md` §4 corrected.
4. *Three event descriptions* in `api/openapi.yaml` (concept §8, `contract.md` §11): no event
   description carries the claim; four schema descriptions name the three levels as all there is
   (lines 20941, 33573, 42641, 43953) and are listed instead.
5. *Line numbers*: `design-system.md:337` is now line 402; the domain model's closed set stands at
   `domain-model.md:30-32, 85-89, 345-349`.
6. *The 58 web app files containing `'TASK'`* (`build.md` S0): 58 holds, of which 35 are tests and
   the golden sentences file; 23 are source files, each in the inventory below.
7. *The chat bot door* (`security-performance.md` §2, "no `presentation/` folder for it"): the door
   is `presentation/rest/ChatIntakeController.go` → `chatbot/ChatBot.go:804` (`Bots.Receive`) for
   Slack, Teams and Mattermost, and the bot's job `Bots.Run` (`ChatBot.go:507`) for Matrix; both
   create through `CreateWorkItem` in the registry (`ChatBot.go:612-617`,
   `cmd/server/main.go:2341, 4158`). `security-performance.md` §2 corrected.
8. *The intake doors* (`security-performance.md` §2, "each reaches a use case through the
   registry"): false for four of five. The mail intake (`IntakeMail`, `jumble/InboundMail.go:85`)
   and the webhook intake (`IntakeJumbleEntry`, `jumble/Intake.go:186`) write a jumble entry, which
   becomes work through `ConvertJumbleEntry` → `CreateWorkItem` in the registry with the type the
   person chose, `TASK` where none was sent (`jumble/Settlements.go:119-126`); the code intake (`forge/Forge.go:572`) and the inventory
   intake (`cmdb/InventoryIntake.go:36`) create no entry. Only addressed mail (`ReceiveMail`,
   `jumble/MailDelivery.go:124, 372-416`) creates through the registry. Voice creates through the
   catalogue (`voice/Assistant.go:29-45, 158`). Every other door that creates sends `type: TASK`.
   `security-performance.md` §2 corrected, one row per door.
9. *Migration 0336 on a managed database* (`specification/README.md` §5): read, not run - it did
   nothing there. `container`, `saved_view` and `automation_rule` carry `FORCE ROW LEVEL SECURITY`
   (`0001_init.sql:986-992`); 0336 reads and updates them without a `_backfill` policy
   (`0336_stable_keys_backfill.sql:36-59`), and under an owner that is neither superuser nor
   `BYPASSRLS` the policy `tenant_id = current_tenant_id()` with no tenant set hides every row, so
   the walk ends at once and reports success. `test/integration/managed_postgres_test.go` migrates
   an empty database and cannot see it. Finding F-1.
10. *A hub's own entry types reach every member* (`specification/README.md` §5): no. `ListEntryTypes`
    leaves out the types of hubs the reader may not read (`workflow/EntryTypes.go:151-184`), the
    initial sync files a hub's type under its hub (`sync/InitialSync.go:806-808`) and its change
    record names the hub (`EntryTypes.go:199-202`), so the stream decides it by the hub
    (`sync/StreamChanges.go:424-431`). No finding; the comment that said a type's change names no
    container was wrong and is corrected (`8bc7ddb8c`).
11. *Deleted for good, and without history* (`specification/README.md` §5): goals, dashboards,
    sprints, releases and time records are deleted by `DELETE` without a trash
    (`db/queries/Goal.sql:94, 221`, `Sprint.sql:64`, `Release.sql:47`, `Time.sql:35`); a sprint
    and a release only while planned (`sprints.not_planned`). None of them keeps a history of its
    own: their use cases are exempt from the activity (`goal/Steward.go:338-342`,
    `planning/Sprints.go`, `planning/Releases.go`, `timekeeping/Keeper.go:447-451`), and their
    changes are in the audit trail only. A post is a page (`post.page_id`, `schema.sql:8237`): its
    body has the page's trash and versions; its own settings (audience, moment, confirmation) keep
    no history. Findings F-2 and F-3.

**Stage S1:**

12. *`entry_type_level_fkey` names the level by key alone* (`data.md` §4.4 had
    `(tenant_id, level_key, level) → level (tenant_id, key, shape)`): the archive's by-key rule
    (`TestAReferenceByKeyNamesOneRowOfAnEarlierEntity`) admits only a column that picks one row,
    and `level.shape` alone picks none. The reference is `(tenant_id, level_key) → level
    (tenant_id, key)`; the type's shape is held by the application, as `work_item.level`'s is.
    `level_key_shape_uq` is not built.
13. *The unnamed CHECK `bucket_id IS NULL OR type = 'TASK'` is `work_item_check2`* in the
    migrated schema, its sibling `work_item_check1` being the dropped root CHECK;
    `db/schema.sql` names it so, or `TestSchemaReferenceMatchesTheMigrations` fails.
14. *`InsertSystemLevels` is one statement per row* (`InsertSystemLevel`, three calls in the one
    transaction): sqlc's analyser refuses the multi-array `unnest` the batch form needs.
15. *`core/domain/model/work` cannot call `service.OrderKeyBetween`* (`service` imports `work`):
    `RankOrder.Insert` and `Move` take the key minting as a function (`work.KeyBetween`).
16. *`cmd/migrate`'s floor step tolerates a migration set without 0344* (the lock-wait test runs a
    set of its own); it then raises nothing.
17. *A changed test:* `TestTheSlimEntrysDropLeavesNothingThatNamesTheColumns` asserted the shared
    database's floor to be exactly 442; that database is now a new installation, whose floor the
    migrator raises to its newest migration, so it asserts at least 442, and
    `TestAnUpgradeKeepsTheFloorItsMigrationsSet` asserts exactly 442 after an upgrade from 0450.

18. *`#/components/parameters/Limit`* (contract §2) does not exist: `listLevels` declares `limit` inline,
    1 to 100, as the other lists do.
19. *Every gated operation declares an input the gate resolves, or says why not* (application §3.2): 134
    of 347 gated descriptors declared neither. Each now carries `JudgedAtWorkspace` with its reason; most
    are the workspace's own or a person's own, and some name an object the gate does not locate (a
    comment, a time record, a link, a baseline, a portfolio, an asset relation, run, hold, campaign,
    group or connector, an entry type or workflow by its key), judged at the workspace as before. When
    S3 attaches an option to one of them, its object joins the map.
20. *The installation's document has fixed areas* (`admin/InstanceValues.go`): `structure.max_levels` is
    resolved from the installation's and the plan's stored rows, and nothing writes it through
    `PUT /admin/settings` or a plan's settings yet; that write joins S3's change of the same document
    (`InstanceSettings.module` taking option keys).

21. *A preset's template carried the `ladder` member as a structure block* since `a999930ef`
    (`config/Shipped.go` took every member of the preset's settings), which the configuration
    document refuses `config.key_unknown` when the template is taken; no test took a preset's
    template built from the real answer. Fixed on the branch: the template carries a block per
    setting alone (`TestAPresetsTemplateCarriesTheSettingsAlone`).
22. *D-4's "71 call sites"* need no change: the settings stay keyed by `ItemType`, and a system
    level is keyed by its shape (choice 27). They move to the entry's level with step 2's callers.
23. *No item read or write carried `work_item.level` or `part_of_id`* before `eac2c40a0`: the domain held
    `WorkItem.Level`/`PartOf`, the six item statements and the query compiler did not. Fixed there.
24. *The Steps table holds the S1 row once* (the steering session's brief named it twice): nothing to merge.
25. *`EntryType` has no `LevelKey` in the domain yet*, so `changeEntryLevel`'s `entry_types.not_offered` (a
    type sitting on another level) cannot arise until `createEntryType` takes `level_key`.
26. *`WorkItem.level` in every answer* (since `69b4bedf6`): the REST encoder (`WorkItemController.go`) left it
    out, MCP carried it. Fixed in its own commit.
27. *The board statements and the board indexes do not meet* (read, not measured): `wi_board_level_bucket_idx`
    and `_status_idx` (0453) are partial on `deleted_at IS NULL`, the six statements carry no such predicate
    (trashed entries move and count with the board), so the planner cannot serve them from those indexes as
    written. The predicate is as `data.md` §8.2 prescribes; the measurement `board_on_level` decides.
    **Settled:** the statements keep the trash (it moves with the board), so migration 0458 replaces
    both indexes with `wi_board_on_level_bucket_idx`/`_status_idx`, partial on `type = 'TASK'` alone;
    `TestTheBoardStatementsReadTheBoardLevelIndexes` plans each of the six with `EXPLAIN (GENERIC_PLAN)`
    and finds no whole scan (by status the planner may take `wi_status_idx`, not partial on `deleted_at`, as in the full run). Nothing else read 0453's two. `data.md` §5 corrected.
28. *`InsertWorkItem` does not write `part_of_id`*, and `ItemSnapshot` (the initial sync and a create's
    change record) carries no `part_of_id`: before `c1def82ef` no device ever received it. A create's
    `part_of_id` is written after the insert in the same transaction (choice 47).
29. *A create's change record is its event's payload* (`CreateWorkItem.recordChange`), so `data.part_of_id`
    on every item event would have reached every device of the collection; the stream narrows it since
    `8b89292ea` (choice 48).
30. *"`202` with `/jobs/{id}`, as `narrowing: FLATTEN` does"* (contract §4, application §2.2): FLATTEN runs
    inline in the structure write (`StructureFlatten.go`); no structure write answers `202` or enqueues a job
    today, and `BucketStatuses` has no `ClearBoardColumns` nor a batched placement. The board level's two
    steps build that path new (the job queue as `ReindexSearch` and `presentation/worker/SearchReindex.go` use it).
31. *`moveContainer` asked the entry types and workflows of the old hub*, never the levels: `levels.hub_bound`
    is new in `MoveContainer` with `LevelRepository.OfHubInCollection`.
32. *Migration 0458 is taken* by premise 27's index rebuild (`0458_board_level_indexes_with_trash.sql`), not
    by S2's views backfill as `data.md` §2 and §6.3 number it: S2's views migration takes the next free
    number (0459), and S3's options migration the one after; the S2 worker renumbers `data.md`,
    `security-performance.md`, `build.md` and the specification's README where it writes the migration.
33. *Today's board placements announce no event per entry* (`SwitchBoard.toBoard`, `SchemeBoards.Settle`,
    `StatusMover.place` record a change per moved entry only); the board level change announces
    `item.updated` with `change_set.bucket_id` per entry, as application §2.2 prescribes.
34. *The load seed gains a ladder in `test/load/seed/main.go`* (`data.md` §9): the ladder is written
    by SQL after the seed instead (`test/load/levels_test.go`), on the seed's own tree, so the nightly
    baseline's rows stay as they were; the seed has no sub-task under a story at depth 4, no nesting
    level and no labels, so the measured shapes are depth 2 and the paths of S2 (grouping, labels)
    need the seed's depth when S2 measures them.
35. *`MoveLevelEntries` is a query of S1* (`data.md` §8.2, §9): it is not in `db/queries`; the
    measured statement is the specification's text.
36. *`build.md` S1 "Tests" names `progress_reader_test.go`, `release_gate_test.go` and
    `level_without_type_test.go`*: none exists; their checks stand in the tests choice 80 names.
37. *`data.md` §11 counts a level's name as configuration*: the code (`work/Level.go:51`) and
    `data-catalog.md` keep it `PERSONAL_CONTENT`, and the documents follow the code.
38. *The archive carries `level` and the person's export decided nothing about it*: `make verify`
    (`TestPG3EveryArchivedTableIsDecidedForTheExport`) was red; `SubjectSource.go` names it the
    workspace's, naming nobody (`b76d9e072`).
39. *`core/application/service/level` and `…/work` were under the 75 % coverage bound* (60.0 and
    74.5 %): `make check` does not hold it, `make verify` does; tests lifted them to 89.4 and 76.4 %.

**Stage S2:**

40. *The views backfill is 0459, not 0458* (premise 32): `data.md` §3 and §6.3, `security-performance.md`,
    `build.md` and the specification's README named it 0458 and S3's options backfill 0459. Renumbered
    there (choice 107); `domain-model.md` and `versioning-release.md` name 0451-0458 as S1's, which holds.
41. *`SwitchBoard` sets no layout today* (application §2.7 cites `SwitchBoard.go:164-168` for "no longer sets
    a layout"): `core/application/service/work/SwitchBoard.go` writes columns and places entries, and names
    no view or layout; only the deprecation and the split into `AddColumns`/`RemoveColumns` remain.
42. *A `SELECT` custom field groups today* (contract §5, "today refused `query.field_not_groupable` by
    `Spec.Shaped`"): `CustomShape.groups()` (`view/CustomShape.go:103`) refuses only a set (`MULTI_SELECT`),
    an ambiguous key and prose; `MULTI_SELECT` is what P4 makes groupable.
43. *The contract's line numbers moved*: `queryItems` is at `api/openapi.yaml:21109`, `aggregateItems` at
    21146, `switchBoard` at 21445, `ItemQuery` at 41128, `ItemQueryGroup` at 41305, `SavedView` at 38222.
44. *Nothing of S2's read side exists yet*: no `level` field or `level:` key, no `MaxGroups` or group cursor
    (`MaxGroupSize = 200` bounds a group's rows, `view/QuerySpec.go:124`), `parent_id` and `labels` not
    groupable (`view/Field.go`), a collection's list reads roots (`Compiler.go:790-796`).
45. *`ListWorkItems` takes no filter* (application §2.6 names it beside the query's use cases):
    `ListWorkItemsQuery` is a collection, a parent, a cursor and a size (`ReadWorkItems.go`), so it has no
    `level` to resolve; a list on a chosen level is `QueryItems` with a `level` leaf. `SearchItems`, which
    the cut does not name, takes a filter and resolves `level` as the query does.
46. *data §8.1's output column is a COALESCE*: `coalesce(wi.level, CASE wi.type …)`. The compiler spells
    it `CASE WHEN wi.level IS NULL THEN lower(wi.type::text) ELSE wi.level END` (choice 111), which
    answers the same keys.
47. *S1 has no `ParentSummaries`* (data §8.4, the S2 cut): `PartsReading.parentsOf` reads each distinct
    parent by `Items.Find` and authorises them in one `Reader.Permitted` batch; `ChildProgress` and
    `PartProgress` exist on `ItemParts`. A group's heads need one batched read of the heads beside them.
48. *`wi_entry_type_idx` is on the plain column* (0217): `(tenant_id, entry_type) WHERE entry_type IS NOT
    NULL`, no expression index; see Findings.
49. *data §8.3's due-bucket CASE asked `NOT is_completed` for `OVERDUE`*, so a completed entry due
    before today fell into `TODAY`, against its own strategy ("each a `due_at` range"). Corrected in
    data §8.3: the five buckets are pure `due_at` ranges and completion plays no part (choice 130).
50. *application §2.7 named `SetLabels` and `SetCustomFieldValue`*, which do not exist: a label is put
    on by `AddLabel` and taken off by `RemoveLabel`, a custom field is written by `SetCustomField`,
    and unassigning and clearing a due date are `UnassignWorkItem` and `ClearDueDate`. Corrected in
    application §2.7 (choice 145).
51. *D-15 named `work/BoardDrop.go`*, but `view` imports `work` and the grouping's fields and the due
    buckets are `view`'s; `DropWrite` stands in `core/domain/model/view/BoardDrop.go`. D-15 corrected
    (choice 144).
52. *`SwitchBoard` never set a layout on the server*: application §2.7 and contract C-10 cited
    `SwitchBoard.go:164-168` for it, but those lines read the board's level and place the entries;
    no server code writes a view when a list gains or loses columns. Application §2.7 corrected; the
    deprecated description says it sets no layout (choice 149).
53. *Application §2.5 names the roadmap among the reads that answer an entry or a group head*, but
    the roadmap groups by hub and project, never by parent: it has no group head. Its bars are
    entries, so each bar answers its progress (choice 158); the sprint backlog, which groups by
    parent, answers heads (choice 157).
54. *Contract §6.2 said `addColumns` answers the `Container`* and nothing of the job above
    `limits.max_relevel_sync`: it now answers `202` with the `JobRef` there, as a structure write
    does (§4); §6.2 says so (choice 151 rewritten).

**Stage S3** (read at `75ca0fed0`):

55. *Line references* in the specification: the gate's `Wrap` is `setting/Modules.go:1018-1049`
    (`placeOf` 859-903), wired at `cmd/server/main.go:2580`; Posts' need is `Module.go:106-107`;
    the goals descriptor `goal/Steward.go:335-337`; `config_hub_template_use` is
    `schema.sql:7647-7657`; `ConfigTemplatePlanRequest` and `ConfigTemplate` are
    `openapi.yaml:35762` and `35682`; `listModules` is under `/tenant/modules` at 20186. Corrected
    in `application.md`, `contract.md` and `security-performance.md`.
56. *The object map* (application §3.2) already holds `sprint_id` (the sprint's collection),
    `approval_id` (its entry's collection), `release_id` and `dashboard_id` (the hub; a dashboard
    without one is the workspace's) since S1 (`cmd/server/main.go` `moduleObjects`); `item_id` and
    `entry_id` resolve as place fields to the collection. `timesheet_id` and `view_id` are not
    mapped: P4 adds them.
57. *"The alert use case"* (application §6): there is none. `Connectors.DeliverAlerts`
    (`cmdb/Alerts.go:77`) is a service method the intake calls directly, so the gate meets an alert
    only at the `CreateEntry` it invokes. The fix asks the option at the connector's hub inside
    `DeliverAlerts`; application §6 says so.
58. *Whiteboard sessions* (application §3.7): `realtime/Documents.go` names no module, and an update
    is opaque bytes (`domain.CheckUpdate`, `core/domain/model/realtime/Document.go:85`, checks only
    emptiness and size), so the server cannot tell an update of `facilitation` or `votes` from the
    rest. §3.7's second branch holds: `known-traps.md` records it (P6, P11).
59. *`setModuleStandardSet`'s `If-Match`, "the module area's version"* (contract §7.2): the module
    area has no version. `setting_value` keeps one row per key with its `updated_at`, and of the
    operations over settings only the installation's `writeInstanceSettings` takes `If-Match`. The
    operation is built without it (choice 186).
60. *`listContainerModules` answers `options_on` "for a collection with `collection_id`"* (contract
    §7.2): the operation names its place by the path's `containerId`, a hub or a collection, so a
    collection is named there and no `collection_id` is needed.
61. *`ModuleReach` answers `previewModuleOptionReach`* (contract §7.2): the schema has no field for
    an option or the objects it holds. It gains `option`, `collection_id` and `objects` (choice
    190).
62. *An adapter implements a port of the application's repositories, never a service's
    interface*: `infrastructure/postgres` imports no `core/application/service` package, so the
    counts' ports are `settingrepo.HubCounts` and `settingrepo.OptionReach`.
63. *"Types and forms, whose commit brings `collection_options_test.go`"* (the next step's brief):
    an option marked *collection* has a definition at `COLLECTION`, which
    `TestEveryHubAndCollectionSettingIsInTheHubsDocument` refuses until the hub's document has a
    section for it (P8's `collection_options`, choice 172). So *Types and forms* joins without its
    mark (choice 195), and `collection_options_test.go` comes with the mark in P8.
64. *The entry-type operations name no collection*: `ListEntryTypes`, `ChangeEntryType`,
    `DeleteEntryType` and `SetEntryTypeForm` are judged at the workspace (`JudgedAtWorkspace`),
    `CreateEntryType` and `CopyEntryTypeHere` name a hub alone. Under application §3.2's closed
    rule ("an option marked *collection* whose call names no collection" refuses, `optionIn`) and
    `TestEveryOptionOfACollectionIsLocatedAtACollection`, the six would be refused always once
    *Types and forms* carries its mark (choice 196).
65. *`createWorkItem.entry_type` as a `usecase.Field.Option`* (contract §7.3): a create may name
    only `parent_id`, its collection then the parent's, and the gate does not locate `parent_id`
    (it names a page in `createPage`), so the gate would judge such a create at the workspace; and
    the gate has no way to spare a system type's key. The use case asks it instead (choice 197).
66. *`ReadEstimatesVsActuals (Time)` gated by Estimates* (application §3.1): the operation's
    `Module` is `TIME`, and the registry refuses a descriptor whose `Option` belongs to another
    module (`Registry.go`, `TestTheRegistryRefusesAnOptionOfAnotherModule`). So it carries the
    option on its input `plan_id` (choice 203).
67. *`CompareBaseline` and `DeleteBaseline`* were `JudgedAtWorkspace`, since the gate did not
    locate a baseline: under a per-hub option a hub that left baselines out could still compare and
    delete one. The object map gains `baseline_id`, resolved to its plan (choice 202).
68. *The SLA operations' names* in application §3.1 (`ListSLAPolicies` ... `ReportSLA`): the
    catalogue spells them `ListSlaPolicies`, `DefineSlaPolicy`, `DeleteSlaPolicy`,
    `CopySlaPolicyHere`, `ReadEntrySla`, `ReportSla`. Corrected in `application.md`.
69. *"A `whiteboard_comment_id` lookup"* (choice 206 as it stood): the operations name the comment
    `comment_id`, a field the Wiki's page comments (`ChangePageComment`, `DeletePageComment`) and an
    entry's comments (`ChangeComment`) name as well, so the object map, keyed by the field's name
    alone, could not hold it without looking a page comment up as a board's.
70. *Public forms as the concept gates it*: `ReadPublicFormsPolicy` and `SetPublicFormsPolicy` are
    the flag's own reader and writer at the workspace; carrying the flag as their `Option`, the
    gate refuses `SetPublicFormsPolicy` while the flag is false, so it could never switch it on.
    The flag's definition (`servicedesk.PublicFormsDefinition`) has the installation, the plan and
    the workspace, `MayReplace`, written with MANAGE_MEMBERS; contract §7.2 gives it the hub. Under
    `MayReplace` and `resolveFlag` (the nearest layer storing it wins, choice 178), a hub storing
    true would open public forms where the workspace keeps them closed, against "public only where
    the workspace allows it" (`PublicForm.go`). Not built (choice 213).
71. *`ListMyRequests.scope=ORGANISATION` as a field* (the next step's brief): a
    `usecase.Field.Option` is asked where the field is present, whatever its value
    (`ModuleGate.Wrap`), so `scope=MINE` would be refused as well. The value is asked in the use
    case, as choice 197 does for an entry type.
72. *Public forms' name `app.products.service_desk.public_forms`* (the next step's brief): the
    client names an option by its setting key (`labelCode`), and a flag's key draws under the
    flag's own code (`OWN_CODES`: `app.admin.public_forms`), so that name would be read by
    nothing; it is not added. The hub's screen of the flag is its products' screen
    (`PLACE.servicedesk` in `settings/catalogue.ts`), since `catalogue.test.ts` holds every level of
    a setting to a screen.
73. *`setModuleOption` asked STRUCTURE alone*: once a flag is an option, a holder of STRUCTURE or
    an agent could open public forms at the workspace through it, where `SetPublicFormsPolicy`
    asks MANAGE_MEMBERS and refuses an agent (choice 216).
74. *An open public form asked the workspace alone* (`PublicForms.open`, `allowed`), so a hub's
    narrowing would not have closed its links; it now resolves at the collection's hub (choice
    218).
75. *What the next rows meet* (read in the descriptors, not built): the organisations are read
    beyond the three operations - `Portal.colleague` lets a requester read a colleague's request
    (`ReadMyRequest` through `request`), `ListMyRequests` names the caller's organisation in every
    answer, `EntryRequester` names it to the team, and an SLA policy may be for organisations
    (`Clocks.go`). Discovery's `SetCiConnectorCredential`, `RunCiConnector`, `ReadCiRun`,
    `DismissCiHold`, `ResolveCiDuplicate` and Attestation's `ReadCiCampaign`, `RemindCiCampaign`,
    `CloseCiCampaign` are `JudgedAtWorkspace`, as the gate does not locate their object. Every
    portfolio operation is judged at the workspace: a portfolio is the workspace's
    (`CreatePortfolio` names no hub).
76. *`timesheet_id` in the object map* (premise 56, the next step's brief): no operation names a
    timesheet. The seven timesheet operations name a person and a week (`decisionInput`,
    `dayField`), and a week's entries lie in several hubs, so each is `JudgedAtWorkspace` and no
    key is added - an entry for no operation would be unused.
77. *The objects premise 75 names for Assets*: a connector, a run, a hold, a duplicate and a
    campaign each carry `hub_id` (`cmdb_connector`, `cmdb_run`, `cmdb_hold`, `cmdb_duplicate`,
    `cmdb_campaign`), so the gate can locate them; `run_id` and `hold_id` also name automation's
    and backup's runs and a legal hold.
78. *Discovery outside the registry*: `Connectors.RunScheduled` (a connector's scheduled pull) and
    `Connectors.DeliverInventory` (an agent's pushed inventory) are service methods the worker and
    the intake call directly, so the gate never meets them; like `DeliverAlerts` (premise 57) they
    go on where a hub leaves Discovery out.
79. *The campaign operations as they stand* (the next step's brief): `cmdb_campaign.hub_id` and
    `CmdbAssuranceRepository.FindCampaign` hold, so the gate locates a campaign. `ConfirmCi` names
    no campaign: it confirms an object and answers its pending question, so it is judged at the
    object's hub (`ci_id`); `AttestCi` names both, and the gate reads the first declared input, the
    campaign.
80. *Assets' and Time's records outside the registry*: the sync's `moduleOf` narrows Goals' kinds
    alone, so register records, campaigns, timesheets, capacities, absences, cost rates and
    budgets reach a replica whatever Assets, Time or their options (`SnapshotCmdbAssets`,
    `InitialSync.go:55`); the search of names reads a register record's tag (`SearchCiNames`).
81. *A handed-in week stays locked* (`Policy.MayWrite`, `time.week_not_open`): a week SUBMITTED or
    APPROVED refuses changes to its records whether or not Timesheets is in use, so once the
    option leaves use a week handed in can be neither taken back nor decided.
82. *Rates read beyond the nine operations*: `ExportTimeRecords` with `costs` answers each
    record's cost rate and billing rate (`Reports.go`), and `ReadPortfolio` answers a project's
    budget and burn to who manages costs there, through `ReadBudget`'s bare handler
    (`Steward.Budgets`, `cmd/server/main.go`), which the gate never wraps. The roadmap reads the
    plan schedule the same way (`Steward.Schedules`).
83. *The public roadmap asks Goals and its flag, not Portfolios* (`ReadPublicRoadmap.Execute`,
    `RoadmapLink.go`): with Portfolios out of use at the workspace, a link made before still
    answers its roadmap. *Public roadmaps* needs Portfolios (application §3.1), which its row
    brings.
84. *Public roadmaps' name and screen* (the next step's brief): its name was there already,
    `app.admin.public_roadmaps` in both locales through `OWN_CODES` (`catalogue.ts`), so the row
    adds no locale key; a hub's own pages drew no `goals` area (`PLACE`), so the flag at the hub
    had no screen until the row added it.
85. *Two reads beyond the gated operations, asked with their rows* (choices 211, 225): the
    resolution's satisfaction mail and its link (`SendSatisfactionQuestion`,
    `AnswerSatisfactionLink`) and a connector's scheduled pull and pushed inventory
    (`RunScheduled`, `DeliverInventory`) had no port to ask an option; each gains `OptionsInUse`,
    served by `setting.Modules.RequireOption`, and the satisfaction pair a `Containers` to find the
    entry's hub.
86. *The portal reads a language variant beyond Translations' operations*
    (`Space.inLanguageOf`, `LanguageVariants.go`): `ReadArticle` answers a reader the variant in
    their language whether or not the page's hub uses Translations. Closed in `de230e2bf`.
87. *The suggestions read variants as well* (`SuggestArticles`, `Articles.go`): beyond
    `inLanguageOf`, the search offered each article in the reader's language through
    `languagesOf`; closed with premise 86.
88. *A field could name only an option*: `Registry` refused a field reference without an option
    and `optionAt` looked every reference up in the catalogue, so a part of a base operation could
    not be the Wiki's core; the gate now refuses such a field `module.off` (choice 243).
89. *The space's list already left posts' pages out* (`ListHubPages`); templates and language
    variants needed the argument `flat`, as `knowledge.Page` carries no language source.
90. *Two base reads were judged at the workspace*: `ReadPersonalSpace` and `OpenDailyNote`
    declared `JudgedAtWorkspace` for the Wiki; as the base they declare none.
91. *A page comment's change and deletion were judged at the workspace*: `comment_id` resolved
    for Whiteboards alone (choice 206), so the two declared `JudgedAtWorkspace`; the Comments row
    locates them at the page's hub.
92. *Every flag option resolves as a public flag* (`Option.Definition`, `setting.PublicFlag`):
    the workspace is false by default and a hub only narrows; `knowledge.drafts` is stored at the
    hub alone (`DraftsDefinition`, `MayReplace`), so attaching *Drafts* as the other three flags
    would turn drafts off in every hub that stores true, against data §6.2 ("a value stored
    before this release is in force").
93. *A hub switches drafts on by `SetSpaceDrafts`*: gated by the drafts flag itself, it could
    never be switched on.
94. *Verification needs no drafts today* (`VerifyPage.Execute`, `PageReviewElapsed`, UC-DOC-12):
    a page is verified and its owner reminded in any hub, so the table's *Drafts and
    verification*, which a hub storing nothing resolves out of use, takes verification and its
    reminders from every hub that verifies pages without drafts (choice 251).
95. *`setModuleOption` would pass by `SetSpaceDrafts`' wait*: with `knowledge.drafts` in the
    catalogue, a hub's `OFF` through the option write left the drafts waiting unseen, which
    `SetSpaceDrafts` refuses (`pages.drafts_pending`); closed by choice 249.
96. *Reads beyond the two rows' operations*: `ReadPage` answers a page's `verified_until` and
    `due_for_review` (`Space.go:353-355`) whatever Drafts and verification; `ReadPageAccess`
    answers the workspace's switch of public links alone (`Access.go:320`), not a hub's narrowing;
    a public page's mention names another page's title where that page has a link, whatever that
    page's hub keeps of Sharing outside. Not narrowed here.
97. *The concept gives the drafts flag levels above the hub* (concept §7.5, the flags' levels):
    `knowledge.drafts` gains the installation, the plan and the workspace there, while
    choice 248 keeps it the hub's alone, so no level above can lock drafts on or off yet.
98. *No switch keeps an option's need of a product*: `refuseUnmet` (`setting/Modules.go`) holds
    only a module's needs (`module.Unmet`), and `refuseUnmetOption` only an option's write, so
    the desk can be switched off at a hub or the workspace where *Help articles* is in use, and
    the gate's resolution (`ResolveOption`) never read `Needs`; closed by choice 255.
99. *The approval use cases are the desk's approval service*: the six descriptors are methods of
    `servicedesk.Approvals` with the desk's approval repository, timers and notifiers
    (`Approvals.go`, `Delegation.go`, `ApprovalReminders.go`), so their move to
    `workflow/Approvals.go` (application §3.4) carries that service across packages (choice 256).
100. *`exportPage` carried no product already*: the Knowledge split left `ExportPage` among the
    base's operations, so of contract §7.4's three exports only `ExportWhiteboard` (Whiteboards)
    and `ExportTimeRecords` (Time) were refused `module.off` (`TestTheThreeExportsNeedNoProduct`
    red on those two alone).
101. *Business calendars' writes asked STRUCTURE already*: the desk's `descriptor` gives a write
    `PermissionStructure`, and a hub's calendar asks it at the hub (`Desk.hub`), so §3.5's
    permissions hold unchanged; the workspace's three declared `JudgedAtWorkspace`, which
    `TestEveryGatedOperationIsLocatedOrJudgedAtTheWorkspace` refuses on an operation nothing gates,
    so they lost it.
102. *A dashboard was located at its hub already*: `dashboard_id` stands in the gate's object map
    (`setting/Modules.go`) and the composition root resolves it to the dashboard's hub, an empty
    hub being the workspace. Contract §7.4's ten operations are the seven of `Dashboards.go` and
    the three of `Digests.go`; `DashboardFilter.go` declares none.
103. *The web app mirrors what the server changed*: it files dashboards under Goals
    (`navigation.ts`, `frame/moduleroute.ts`, `search/everything.ts`) and keeps Posts' need of the
    Wiki (`frame/moduleroute.ts`, `NEEDS`); both are the client stage's, as the client's offer of a
    session is.
104. *The realtime service cannot tell a session's update from the rest*: `Coverage.go` reads an
    update as ranges of identifiers; an item with an origin names no parent, and a deletion names
    only identifiers, so which of the live document's maps an update touches needs the merged
    document. §3.7's second branch applies: `known-traps.md` records the option the server cannot
    hold.
105. *The realtime door checked no product*, as application §6 says: `realtime.Documents` held no
     module reference and `Place` only the path, the two permissions, `On` and `PresenceOnly`;
     `Compact` goes through the same `authorizeWrite` as `Append`.
106. *A pushed inventory asked Discovery already, an alert did not*: `DeliverInventory` calls
     `discoveryAt` (choice 225) after the intake is trusted; `DeliverAlerts` wrote its alerts, its
     entries and its record without asking anything.
107. *One question answers both of §6's refusals*: `Modules.RequireOption` with `Discovery`
     resolves the option with its product's state (`optionIn`, `module.ResolveOption`), so Assets
     off answers `module.off`, Discovery out of use `module.option_off`; a reference naming a
     product alone answers `module.off` where it is off (`optionAt`).
108. *A recorded template use holds the products it switches*: `config_hub_template_use` and the
     workspace's use keep the taken document, whose `modules` section is keyed by the product's
     key in lower case with its `switch` (`Sections.go`, `HubScope.go`); `TemplateUses` answers a
     hub's with its identifier and the workspace's with none.
109. *A hub's product it stores nothing for reads INHERIT* in its document (`HubScope.go`), so a
     bundle switching a product on there is a `CHANGE`, never an `ADD`.

**Stage S0:**

1. *The state of the five new use cases* is `specified`, not "drafted": `docs/usecases/README.md`
   knows no state "drafted", and `docs/usecases/AGENTS.md` admits a new use case only as
   `specified`.
2. *The changed use cases*, each by the owner's word of 2026-11-26 releasing this concept (concept
   release): UC-WRK-03 (the ladder in the Goal, checks 1-2, *Where it ends*), UC-WRK-05 (checks 11,
   13, *Where it ends*), UC-WRK-17 (checks 2, 3), UC-WRK-23 (check 2, check 4, new check 11, *Where
   it ends*), UC-WRK-24 (checks 1, 2, *Where it ends*), UC-FLW-01 (check 1, *Where it ends* line
   51), UC-TIM-01 (Goal, line 18), UC-PLN-06 (check 2), UC-GOL-03 (checks 11, 15), UC-GOL-04 (Goal,
   new check 24), UC-DOC-06 (Goal, *Where it ends*), UC-DOC-07 (new check 6), UC-DOC-17 (new check
   8), UC-DOC-18 (new check 7), UC-INS-21 (title, Goal, checks 2-14 say *product*, *Where it
   ends*), UC-SVC-08 (new check 7), UC-SVC-09 (new check 7), UC-SVC-10 (new check 3), UC-CNV-05
   (new check 5), UC-CNV-09 (new check 7). Each change not yet built is a line in its *Today*, and a
   `verified` use case with one moved to `partial`.
3. *A check of the closed milestone UX stays true.* `make gate-docs` refuses a *Today* line for a
   check a closed milestone delivered (UC-WRK-03 check 1, UC-WRK-23 checks 1-9, UC-WRK-24 checks
   1-8). Those checks are reworded so they hold today and after the build - a ladder over the
   three system levels is today's levels setting -, and the new behaviour is a new check
   (UC-WRK-23 check 11) or stays in the new use cases (the depth of twelve and
   `items.nesting_too_deep` in UC-WRK-47 checks 4 and 8).
4. *UC-WRK-03 and UC-DOC-06 stay `built`.* A new check there would move a built use case to
   `partial`, which lowers the count `uncitedBuiltAtMost` holds and asks for the bound in
   `tools/checkdocs/usecases.go` to be lowered. Their new behaviour stands in UC-WRK-47 and in
   UC-DOC-19 check 3, which they name.
5. *ADR-0117 is drafted as `proposed` now.* The specification cites it and `make gate-docs`
   refuses a citation of an ADR that does not exist; `build.md` §4 has it drafted in S0. Its rule
   lands in `domain-model.md` §2 in S12, where it is named to the owner.
6. *The roadmap's level* (UC-GOL-03 check 11) is chosen in the roadmap's view settings by a
   person who may edit that view; until one is chosen, the roadmap draws what it draws today, the
   entries without a parent (decided by the steering session after the review of S0).
7. *The design brief* is concept §15, which already carries the specification's corrections
   (`specification/README.md` §3); it goes into the pull request's description from there.
8. *F-2 and F-3 are closed in this build, in stage S4* (decided by the steering session after the
   review of S0): concept §7.3 makes trash and restore and history base functions of every object.
   S4 adds a trash - a soft delete with restore, by an additive migration safe for a rolling
   update - for goals, dashboards, sprints, releases and time records, and shows their history
   from the audit trail of the object where no versions exist. F-1 stays a finding, opened as an
   issue when the branch is pushed.

**Stage S1:**

9. *The level use cases live in `core/application/service/level`*, a package of their own: no
   gate for the read, `WORKFLOWS` for the writes, so neither the workflow package nor `work`.
10. *A system level's first change writes the workspace's three system rows*, as the first own
    level does, so the rank is never half implicit.
11. *`levels.version_conflict`* is the conflict's detail code (the catalogue test wants a
    namespaced code; contract §2 says `version_conflict`).
12. *`ListLevels` is any member's* and raises `undeclaredPermissionsAtMost` to 222, with its
    reason beside the others.
13. *`ListLevels` without `hub_id` answers the workspace's levels only*; with `hub_id`, that
    hub's own as well where the caller may read it (contract §2 read so).

14. *The option catalogue holds *Own levels* alone in S1*, in the form S3 extends: `module.Option{Module,
    Key, Standard, Collection}`, `Definition()` (CHOICE `ON`/`AVAILABLE`/`OFF` at installation, plan,
    workspace and hub, the collection where marked), `ResolveOption`, the gate judging an option at a
    hub or a collection. S3 adds the other options, `Needs`, the flag options' levels, `setModuleOption`
    and its screens, the backfill. Its words: the name `app.products.workflows.own_levels` (the
    `app.products.*` family of `clients.md` §4), the choices `app.instance.choice.module.workflows.own_levels.*`.
15. *`ChangeLevel` and `DeleteLevel` ask for *Own levels* in the use case* (port `level.Options`, served by
    `setting.Modules.RequireOption`) at the level's own hub, since their input names the level by its key,
    which the gate does not locate. `CreateLevel` and `DeleteLevel` carry `Descriptor.Option`; `ChangeLevel`
    carries none, as a system level's names, icon and position need no option.
16. *The gate's object map answers the container an object is in*: a sprint and an approval their
    collection, a release and a dashboard their hub. `view_id` and `timesheet_id` are not in it: no gated
    operation names a view, and a timesheet is named by its week.
17. *The levels list pages in memory* over the workspace's rows, which every write reads whole already
    (at most 30 in use plus the archived): an opaque cursor of rank key and id, unsigned as
    `listMyApprovals`'s; 50 a page by default, at most 100; the ETag a SHA-256 over the page's levels (id,
    key, version, position, archived) and the next cursor, carried to the header as the output member
    `etag` (`x-hubtask-rest-etag: etag`) and absent from the body.
18. *`structure.max_levels` alone*: at least the three system levels, at most and by default 30, a plan
    only lowering. `structure.max_ladder` comes with the ladder it bounds (next step 1).
19. *`previewLevelChange` counts the ladders the change breaks*, not those broken before it; a stored
    rung without a key reads as its shape's system level. `changeLevel` refuses
    `levels.rank_breaks_parents` only, as the contract says, never a ladder.
20. *`CountPartsBrokenByRank` binds each pair as one text* `type:level>type:level` (premise 14's
    analyser), a system level under both spellings, empty and its key.
21. *A ladder's rung that leaves `children` out takes its level's children among the ladder's levels*; where no rung
    stands alone, the first does; `board` is never defaulted (`structure.board_level_invalid`). A shape a rung states
    against its level's is `levels.fixed`, a level twice `structure.setting_invalid`.
22. *An old-member write is stored as before, without keys*; `ReadLadder` reads it as the system levels (whose
    placement never changes). A ladder write is stored with keys in the same `levels` document, which
    `LevelInLadder` and `ListLadders` read. The answer carries `ladder` beside every old member; `levels` lists the
    ladder's system levels only.
23. *Only the old `levels` member is refused `structure.ladder_required` once a place works with own levels*;
    `fields` and `entry_types` stay writable until D-4 keys them by level.
24. *The structure writes take the release gate* for an own level, a TASK level under a TASK level (a child or
    `nests`) and a standalone WORK_PACKAGE level, as the level writes do.
25. *The domain keeps `Place`/`Move` beside `PlaceOn`/`MoveOn`* while the callers move over in step 2; `PlaceOn` takes
    the run of same-level ancestors from the caller, which reads it from the path.
26. *A changed test:* `TestEveryItemTheRollUpChangesIsAnnouncedInAChain` asserted each roll-up step caused by the one
    below at depth 1, 2; D-12 makes every step caused by the first at depth 1. `TestThePresetsAnswerEightSettingsEach`
    and `TestAContainerReadAnswersItsStructure` count the `ladder` member beside the settings (C-3).

27. *The fields and entry types stay keyed by `ItemType`* (D-4): a system level by its shape, a level of
    the workspace's own by its key; the two spellings cannot meet (upper and lower case). Every stored
    value, lock key and call site reads unchanged. A system level spelled by its key (`task`) is refused
    `levels.unknown` (and `structure.lock_unknown` in a lock), so one level has one spelling.
28. *An own level a value leaves out of the fields carries its shape's system level's fields there*
    (`FieldsOf`, narrowing only); its entry types never take its shape's list, which names the system
    level's types.
29. *The old `fields` and `entry_types` members take and show the three shapes alone* (a lower-case key
    is `structure.setting_invalid`); an own level's are written in its rung. Where the place works with
    own levels they are refused `structure.ladder_required`, as the old `levels` is - choice 23 no
    longer holds.
30. *A ladder write decides the fields, or the entry types, only where a rung names them*, and then for
    those rungs; a level left out of a set map takes the bound's default, as a shape left out of
    `fields` does today. The answer names `fields` on every rung where the value decides the fields, so
    a read sent back keeps them.
31. *`board_placing` rides the levels setting* (`StructureValues.BoardPlacing`, `board_placing` in the
    stored settings document beside `levels`): the layer whose ladder is in force carries it, a ladder
    written clears it, and a write that sends it is ignored (read-only). Nothing sets it yet.
32. *A preset's rungs are named where it is offered*: `Preset.Offered` clips the rungs by shape first, so
    that the installation's topology still leaves out a level nothing can hold
    (`TestTasksOffersStepsOnlyWhereATaskHoldsThem`), then reads them as the ladder; `BuiltInPresets`
    keeps its rungs by shape.
33. *`ViewsUpgrade` in S1 is the function and its table test alone* (D-5). Nothing applies it yet: a
    stored layer keeps its old views until migration 0458 rewrites them, and the test that the SQL
    literals equal its inputs and output comes with 0458 in S2.
34. *Changed tests (C-4):* `TestAListOffersATitleAndNothingElse` asserted a list offers no board or
    timeline; it now asserts every layout, opening with the list. `TestAPreviewOfAHubNamesWhatWouldNoLongerBeShownAndWhoKeepsItsOwn`
    asserted that switching to *List* loses `KANBAN`; it now asserts no view is lost.
    `TestAPreviewOfAWideningNarrowsNothing` starts from a list stored before C-4, whose views are a
    subset of *Project*'s. `TestThePresetsAnswerEightSettingsEach` and `TestAContainerReadAnswersItsStructure`
    count `board_placing` beside `ladder`.

35. *A place without a ladder* (no collection named, or the structure resolver unwired) *stands on the system
    levels read off the profiles*: children from the profiles in force, standing alone where the system's
    topology makes a root, the board on the task - so `NewHierarchy` alone answers `PlaceOn` as `Place` did.
36. *An empty level where none of the shape fits takes the ladder's first level of the shape*, so
    `PlaceOn` names why (`items.parent_item_required` for a work package without a task, as before);
    `items.level_required` only where the ladder holds no level of the shape.
37. *A move, a copy and a stamp ask the collection's offer before the ladder*, so a hidden shape keeps
    answering `items.level_hidden`. A moved or copied root keeps its level where the destination's ladder
    holds it, else takes the default; the entries below keep theirs (a move checks them against the
    target ladder, a copy does not yet).
38. *A change of level alone runs the move's subtree statement* (`reparents` counts it), which bumps the
    descendants' versions without changing them; one statement, as a move within one collection.
39. *Changed test:* `TestEveryForbiddenCombinationIsRefusedWithItsReason` asserted an activity under an
    activity `items.parent_type_invalid`; on the ladder it is the same level, which does not nest (L-5):
    `items.nesting_too_deep`; `TestEveryForbiddenPlacementIsRefusedAgainstTheDatabase` likewise for a work package in a work package. `TestTheFactoryReadsTheCollectionsLadder` asserted no ladder without a
    collection; it now asserts the three system levels (choice 35).
40. *`items.level_unknown` is judged against the workspace's rank*: a key that is no system level and not in the
    rank (`Hierarchy.notOffered`); a level the workspace holds that the ladder leaves out, another hub's level
    included, is `items.level_not_offered`.
41. *The entry writes ask the release gate for the level the request names*, before the transaction
    (`EntryGate.levelReleased`): a create's `level`, a move's `target_level` and a change of level where it
    differs from the entry's own. A default is not asked: before the floor no ladder holds an own level, as the
    ladder writes take the gate. An unwired `EntryGate.Release` refuses, as `LadderGate` does.
42. *`ItemLevels.PartLevels` reads one entry*; the batched `PartsRankCheck` of `data.md` §8.2 comes with *Move
    to* (`ApplyLadderChange`). A move checks the rank only where it changes the level.
43. *`NarrowingOf` and `StructureFlatten` read by level* since `a4769a14e`: the shapes query reads `level`,
    `EntryShape` carries it. `FieldNarrowing` still names the shape, so an own level's hidden values count
    under its shape in the preview (no contract change).
44. *`OfferedTaskTypes` (the portal's catalogue) and `StateModes` read the system level's entry types*: the
    portal creates on the default level, and `EntryType` has no `level_key` yet (premise 25).
45. *The board level is a parameter of each of the six `BucketStatuses` methods*, stored form (empty for the
    system task). `Boards.Of` reads the ladder only where the board has columns; `toBoard` and `settleDone`
    ask `Boards.Level` themselves. Unwired `Containers`/`Ladders` stand on the system task, as before.
46. *`Hierarchy_test.go` and `Move_test.go` on `PlaceOn`/`MoveOn`* (`Place`/`Move`/`IsRoot` removed):
    changed - `TestEveryForbiddenPlacementIsRefusedWithItsOwnReason`: a work package, a task, an activity under
    its own level is `items.nesting_too_deep` (L-5, as choice 39), a work package under an activity keeps
    `items.parent_type_invalid`, the two cases without a parent name their level (the empty level's fallback
    is the application's `defaultLevel`, choice 36); `TestTheDepthBudgetCatchesWhatThePermittedChildrenCannot`:
    the profile's `max_depth` is no longer read for placement (C-5), so it asserts the self-nesting profile
    refused by L-5 and the bound at `MaxDepth` with its `maximum` (L-3; UC-WRK-03 check 2, UC-WRK-06 check 3);
    `TestTheRootTypesAreDerivedFromTheProfilesRatherThanNamed` asks `StandsAlone`, and its half placing an
    `EPIC` profile at the top is removed - a level above the task is an own level (D-3), asserted by
    `TestALadderDecidesWhereAnEntryStands` ("an epic alone"). Deleted - `TestATypeWithNoRoomForItselfCannotBePlaced`:
    a profile with `max_depth` 0 refused every placement; removed on purpose with C-5. `Move_test.go` keeps
    every expectation.

47. *A create's `part_of_id` is a second write in the create's transaction* (`SetPartOf` after `Insert`,
    as the completion an entry created into the done column is): the created entry answers version 2 and
    its one `item.created` carries `part_of_id`. `InsertWorkItem` keeps its columns, so a copy and a
    template's stamp never carry a parent in another place unjudged.
48. *The stream judges `part_of_id` by the collection the record names beside it*
    (`PartOfCollectionKey`, as `LinkTargetCollectionKey`): a reader of it gets the id, another
    `part_of: {available: false}`, and an event snapshot naming the id without its collection loses it.
    The initial sync's snapshot still carries none (premise 28): sending it to readers, with
    `sync_level_test.go`, is left to the next worker.
49. *`EntryParentRef` carries `available`, `id`, `title`, `collection_id`, `hub_id`, `type`, `level`,
    `status`, `is_completed`, `trashed`*; its `hidden` and `progress` come with the group heads (S2),
    where a client first draws them (additive).
50. *`part_of` and `progress` stand on a read of one entry (`GetWorkItem`), on the parts of
    `listEntryParts`, and `part_of` on the answer of `setEntryPartOf`*; on `listWorkItems`/`queryItems`
    they come with `expand: ["part_of", "progress"]` in S2 (contract §5). The sums and dates
    (`rollup`, `rollup_truncated`, `DescendantFigures`, the 10 000 bound) are `ItemQuery.rollup`
    (application §2.5) and S2's (build.md), not built here.
51. *`listEntryParts` leaves archived parts out* as progress does, and reads the parts' collections off
    `PartProgress`, so a page is filtered by readable collection in the statement, never shortened after.
52. *A parent the writer may not read* is asked with `Permits` (no refusal written) after the
    WRITE_ITEMS check on the entry, as `linkEntries` asks its target: one question each, not one batch.
53. *The guest's tree progress is bounded by `ReachInto(...).Shared`*, the entries shared with them,
    which is what their list of the collection shows (`ListWorkItems.RestrictTo`); the compiler's
    anchor predicate is S2's with the sums.
54. *`item.updated`'s `change_set.part_of_id` names no parent as the empty string* (`FieldChange` is
    text), as `change_set.level` does; the history lines name no entry.
55. *The initial sync reads the parents' collections in a second statement per page*
    (`Snapshot.PartOfCollections`, `SnapshotPartOfCollections`), so `SnapshotWorkItems` keeps the
    columns `itemFrom` converts; the walk then names the collection beside `part_of_id` and the stream's
    `partOfNarrowed` judges it, as for a change. A parent in another tenant or purged is absent, so the
    id is dropped.
56. *The board's level indexes take in the trash* (0458, premise 27): the six statements keep moving
    and counting trashed entries, so the index loses its `deleted_at IS NULL` rather than the
    statements gaining it; 0453 stays as merged history of this branch.
57. *`createEntryType.level_key`*: a system level's key, a key no level holds, and another hub's level
    are `levels.unknown` (`/level_key`); a level of another shape `entry_types.level_key_shape`. The
    create and the copy take the vocabulary lock and refuse a key a level holds `entry_types.key_taken`
    (the kept code). A copy keeps its source's `level_key` (the source is the workspace's or the hub's).
    `level_key` is left out of the answer when empty, as `hub_id` is, so configuration documents stay
    as they were; the configuration document's `types.level_key` (fixed) is step (2)'s.
58. *`changeEntryLevel` refuses `entry_types.not_offered` at `/level`* when the entry's type names
    another level (premise 25 closed); a type that cannot be found is not judged (as `entryTypeKeyOf`).
59. *`levels.hub_bound` judges the collection's entries (trashed ones included) and its own stored
    ladder*; an inherited ladder moves with the hub it comes from, so it is not asked.
60. *The batches' cursor is their predicate*: a batch takes at most 500 entries that still need their
    change, and what it moved no longer matches, so the next batch and a retried one start where the last
    committed one ended. `ClearBoardColumns` clears every task in a column on a level other than the board
    level (`<> board_level`, not `= old`), which needs no former level and serves a second change before
    the first is placed; `data.md` §8.2 corrected. The job's payload keeps no id cursor.
61. *The job runs in the runner's transaction* (`FieldFill`'s shape, not detached): a batch per run, the run
    repeating until the boards are placed, so a failed run leaves nothing and the next attempt goes on;
    the last run clears `board_placing` on the layer and records the structure of the layer and of each
    placed board for offline clients.
62. *Inline is the write's own transaction*: up to the bound the batches run after the layer is written and
    the mark is never set. The bound counts the former level's entries in a column and all the new level's
    (`Cells`, trashed ones included, as they move).
63. *One job per layer* (dedupe `tenant/layer`, the workspace as `workspace`), not per collection: the mark
    rides the written layer's ladder, and a second change there joins the running walk, which reads each
    board's level as it stands. A layer that leaves its ladder to the one above (a reset) is placed without
    the mark.
64. *The boards a hub's or the workspace's write reaches* are `Structures.Boards` (live collections with a
    live column, unbounded), not `Heirs`, whose ceiling of 1 000 would leave boards with the old level's
    entries in their columns.
65. *The audit* of the board level change is two changes on the structure write's own entry
    (`boards_moved`, `board_placement` `INLINE`/`QUEUED`); `structure.ladder_applied` stays with *Hide* and
    *Move to*. No activity line per entry: the board's other placements (`SwitchBoard`, the workflow's)
    write none, and application §2.2 names the activity for *Move to* alone.
66. *The data feed's `PartOfId` is judged in the application layer* (`ReadCalendarFeed.readableParents`
    through `PartsReading.parentsOf`, as the feed's owner): `ExportedView.PartOf` holds only the parents
    the owner may read, and the OData adapter renders it. `LevelKey` is `EffectiveLevel()` (the system
    level's key where the entry stands on one).
67. *The configuration document's `levels` section lists the levels in use* (no `archived`
    attribute; `ListLevels` with `limit: 100`, no paging, as choice 17 bounds them), each block's
    `position` read from its `rank`. The workspace's document holds the workspace's levels (the system
    ones changed, never removed); a hub's document holds that hub's own, and only its create carries
    `hub_id` (a new `section.createScope`): `ChangeLevel` and `DeleteLevel` find a level by its
    workspace-wide key. So `hub_id` is no attribute, and `fixed` is `shape` alone. The refusal path of a
    shape change is `/levels/<key>/shape` `config.attribute_fixed` (contract §13 writes it
    `levels.epic.shape`).
68. *`structure.ladder` stands in place of `levels`, `fields` and `entry_types`* where the ladder says
    more than the old members (`saidByOldMembers`: the old `levels` member read back through
    `ReadLadder` gives another ladder); a ladder the old members say whole keeps the old blocks, so the
    document of a workspace that changed nothing stays as it was. A ladder block writes
    `settings.ladder`; its removal resets `levels`, `fields` and `entry_types`. The same at the hub and in
    `collection_structure`. A template's hub part carries both through the same sections; its plan's
    `adds` (`workflows.own_levels`) is contract §10's bundle work (S3), and `requires_floor` is S11's
    (`data.md` §7).
69. *`types.level_key`* is an attribute, fixed, left out of a block where empty (choice 57).
70. *The configuration apply scope `config:apply:levels`* takes the consent sentence of its siblings
    in both locales.
71. *The levels' run has a container of its own*, seeded at migration 0450 and upgraded one
    migration at a time (`goose up-to`), so the capacity run's stack stays a new installation.
72. *Statements are held by pgbench inside the container* as `hubtask_app` with the workspace set,
    the way the package stays free of a database driver; reads by eight callers, writes by one
    ending in a rollback (a board's change and a move's batch run one after another);
    `transaction_floor` (`SELECT 1`) is the wrapper alone, and `gated_call`'s "added" is its P95 less
    the floor's.
73. *`board_on_level` is the web app's board request* through the real binary over the ladder
    collection, end to end: an upper bound of the database time the budget names.
74. *`complete_twelve_deep` is not measured* (the roll-up runs through a rule after the write
    commits; the harness holds no such chain), nor the 10⁷ dataset (the release tier's, about 12 GB
    and an hour of seed).

**The S1 review's fixes** (the independent review of the S1 checkpoint, findings 1-6):

75. *A move judged only its root* (finding 1): the subtree moved by its depth delta unchecked, a
    `target_level` was not held to the children's levels and a run of the level reaching down was not
    counted. `SubtreeShape` (in place of `SubtreeLevels`) reads the shape below the entry in one
    recursive walk, at most twelve steps deep (L-3), its rows the kinds of link (parent level, child
    level, whether the parent is the entry, whether a run reaches the entry) with the longest run and
    the deepest depth; `Hierarchy.Carries` judges it: the depth always (`items.depth_exceeded`), a
    changed level's direct children (`items.level_refuses_children`, ChangeLevel's test), a run
    reaching the entry with the destination's run added (`items.nesting_too_deep`), and on another
    collection's ladder every link (`items.level_not_offered`, `items.parent_type_invalid`). The walk
    reads the whole subtree, as the move's path rewrite does. Bulk `MOVE_ITEM` runs `MoveWorkItem`, so
    it is covered; a template's stamp places every node through `PlaceOn` already.
76. *A copy judges its subtree within one ladder* (choice): `DuplicateWorkItem` reads the shape off
    the entries it copies (`work.SubtreeOf`) and asks `Carries` with `otherLadder` false, so a copy into
    a narrower collection keeps a hidden level below, marked (UC-WRK-24 check 3,
    `TestACopyIntoANarrowerCollectionKeepsEveryValue`), while the depth, a changed root level's
    children and the runs are held. Tests: `TestWhatMovesWithAnEntryIsJudged`,
    `TestTheShapeBelowAnEntryIsReadFromItsDescendants`, `MoveSubtree_test.go`,
    `TestACopiedSubtreeStaysWithinTheDepth`, `TestItemLevelsAnswerOnlyTheCallersEntries` (the walk
    against the database and the cross-tenant negative).
77. *A new installation is marked, not read off the ledger alone* (finding 3, choice): the first run
    creates the table `hubtask_new_installation` before its first migration and drops it once the
    floor is raised, so a run repeated after a failed first one still raises it
    (`TestANewInstallationInterruptedOnItsFirstRunStillStartsAtItsNewest`). "No tenant row" cannot tell
    it: `tenant` forces row level security, which hides every row from a migrator without
    `BYPASSRLS` (0001's `hubtask_migrator`).
78. *`levels.rank_breaks_parents` counts only what the writer may read* (finding 4, choice; T-36):
    `CountPartsBrokenByRank` answers per collection with its hub; `Registry.partsBroken` sums the
    collections the caller may READ (`Visibility.Permitted`, one batch) for the refusal's `count` and
    the preview's `parents_broken`. The contract needs the number (contract §14 words `{count, plural}`),
    so it is kept and restricted, not dropped. A change that breaks only entries the caller cannot
    read is still refused, with `count` 0: the refusal itself cannot be withheld without breaking a
    parent. Applied to every change, not only a hub's: a workspace's writer may not read every place
    either. `TestAChangeOfRankCountsOnlyTheEntriesItsWriterMayRead`. The measured
    `parts_broken_by_rank` (2.3 ms) was of the statement before the join and the grouping; the
    new statement measures 2.4 ms P95 (the rerun in `docs/evidence/levels-1000000-2026-11-27.md`).
79. *The stream judged a parent in another place by the collection its record named* (finding 5,
    real): the record that set `part_of_id` names the parent's collection then, so after the parent
    moved, a catching-up reader of the old collection who cannot read the new one was sent the id.
    `StreamChanges.Parents` (`SnapshotRepository.PartOfCollections`, one statement per page) judges
    by where the parent stands now; a parent no longer there sends no id
    (`TestAMovedParentInAnotherPlaceTravelsOnlyToItsNewReaders`). The initial sync's walk reads the
    collections as they stand, so it passes none.
80. *Premise 36 corrected* (finding 6): the S1 row's three files do not exist; their checks stand in
    these tests. `release_gate_test.go` - open on a new database, an own level made there through the
    database's own floor, closed after `MigrateTo(450)` and `Migrate`, a system level's name changed
    before the floor: `TestTheReleaseGateIsClosedOnAnUpgradedInstallation` (the own level on the new
    installation added); the presets before the floor: `TestALadderOfSystemLevelsIsUngated` (unit,
    not against the database). `progress_reader_test.go` (S1: the entry) - a member, a guest of the
    entry and a reader without the parts' collection: `TestAReaderSeesOnlyWhatTheyMayReadOfTheParentAndTheProgress`
    (unit) and `TestAParentInAnotherPlaceIsWithheldFromAReaderWithoutItsCollection` (database); a
    requester: no test asserts it, not written. `level_without_type_test.go` (UC-WRK-47 check 14):
    `TestLevelsAnswerTheSameThroughEveryDoor`, an entry on an own level and one on the system task
    created without a type, both stored without one.
81. *An entry on an own level without a type answers `entry_type: "task"`* (finding 6): every door
    answers an entry without a type of its own by its shape's system type key (`entryTypeKeyOf`), on an
    own level as on a system level. Check 14 says "kept without a type"; the storage holds that, the
    answer names the shape's key. Whether an own level's entry should answer no key is a contract
    question (an existing operation's answer), not decided here; the test asserts today's answer.

**Finding 2 and the S1 close** (UC-WRK-47 check 6's server half):

82. *`ApplyLadderChange` runs inside the structure write* (`SetContainerStructure` and its preview,
    under their STRUCTURE check, application.md §2.2): it is no use case of its own in the
    catalogue. `removed_levels` names per level `HIDE` or a target key; a level not named is
    hidden. A key that names no level the change leaves out, or a target outside the new ladder, is
    refused `levels.unknown` (the contract §4 code list holds no other for it).
83. *A Move to is judged over the whole level before anything moves* (choice): one
    `LevelLinksInCollection` per removed level and collection reads what its live entries are
    linked to - children, tree parents, standing alone, parents in other places, parts - and
    `Hierarchy.MoveLevel` judges it; data §8.2's `PartsRankCheck` per batch is folded into that one
    statement, so a refusal writes nothing. The target must also stand under every parent's level
    and alone where one stands alone, and nest where an entry of the level stands under another
    (one deep: a longer run is not counted); each of these is refused
    `levels.move_refuses_children` as well, the code contract §4 names for a target that does not
    take the entries.
84. *Live entries only* (choice): `MoveLevelEntries` moves the live entries, as the measured
    statement and `wi_by_level_idx` (live rows) do; a trashed entry keeps its level and comes back
    hidden. The preview's `children` is data §8.2's count: entries that have a live entry below.
85. *Above `limits.max_relevel_sync` a job of its own* (`queue.KindLevelMove`,
    `structure.level_move`, `worker.LevelMoving`), deduplicated per layer and levels moved; the
    answer is `202` with its job (the board's job first where both are queued, through
    `board_placement_queued`). Until it ends the entries not yet moved stay hidden.
86. *`structure.ladder_applied` is recorded on the write's own entry* (choice): as changes
    `ladder_applied.moved`, `.hidden`, `.placing` of `container.structure_updated`, as the board's
    change is (`boards_moved`): the event matrix is generated from the descriptors, and a second
    action written beside one would be missing from it. Per moved entry: `item.updated` with
    `change_set.level`, the change record `level`, the history line `item.level_changed`.
87. *A move into or out of the board's level places that board* after the inline move
    (`BoardPlacement.place` on that collection). Above the bound the moved entries are not placed
    by that job; they stand in *Without column* until the next placement (not done).
88. *Choice 81 decided by the specification*: concept §4 ("Levels and entry types") says an entry
    on an own level may carry no type and is stored with a null `work_item.entry_type`; the
    contract says nothing about the answer, and `WorkItem.entry_type` is a string every answer
    carries. Answering null or leaving it out would change an existing field's answer (a contract
    decision), so the answer stays the shape's system type key and its description says so.
89. *Choice 76 kept*: a copy keeps a hidden level below its root, marked, because UC-WRK-24 check 3
    keeps every value a copy into a narrower collection carries and L-8 keeps a hidden level's
    entries; application.md §2.3's "refusals as Place" holds for the root, which `PlaceOn` places
    (`TestACopyIsNotPlacedOnAHiddenLevel`).
90. *A requester's progress* (choice 80's open case): a requester holds REQUEST without READ, so
    their reach into the collection is refused and `progressOf` fails closed instead of counting
    (`TestAReaderSeesOnlyWhatTheyMayReadOfTheParentAndTheProgress`, unit; not against the
    database). The portal's answer of a request carries no progress.

**The S1 gaps closed** (after finding 2):

91. *The workspace's write takes `removed_levels`* (contract `WorkspaceStructureChange`):
    `SetWorkspaceStructure` and its preview run `ApplyLadderChange` over every collection that
    follows the workspace, through its hub or by itself, as the collection's write does
    (`TestAWorkspacesLadderChangeHidesOrMovesARemovedLevelsEntries`). The write reads the collections
    without the fan-out's ceiling (choice): a collection past it would keep a removed level's entries
    where Move to was asked. The preview counts over the first containers, as its other counts do;
    a hub's write still reads its collections up to that ceiling (`afterByCollection`, shared with
    the flatten).
92. *A hub's and the workspace's ladder change against the database*: one workspace of its own per
    test (`seedLayerLadderFixture`), since the shared tenants hold more containers than the ceiling;
    the preview's counts for Hide and Move to, Hide keeping the entries, Move to in the write with
    each entry's history (`TestAHubsLadderChangeHidesOrMovesARemovedLevelsEntries`). The job's path
    is the collection's (`TestMoveToAboveTheBoundIsDoneByItsJob`); it is not repeated per layer.
93. *The job places the boards its moves reach* (choice 87 closed): `queue.LevelMoveStep.Board`
    carries the move's board flag; once its moves are done, `structure.level_move` runs
    `BoardPlacement.place` on those collections with what is left of the batch, repeating until
    they are placed, so the job ends in the board the write leaves after an inline move
    (`TestEntriesMovedOntoTheBoardsLevelArePlacedAlikeInlineAndByTheJob`). No `board_placing` mark
    while the job runs: the moved entries stand hidden, then in *Without column*, until it ends.
94. *L-5 through the whole run* (choice 83's open case closed): `LevelRunInCollection` (port
    `LevelEntries`) reads in one recursive walk, at most twelve steps deep, the longest chain of live
    entries standing on the target once the change moved them, among the chains holding a moved
    entry; `Hierarchy.MoveLevel` refuses a run longer than the target nests
    (`levels.move_refuses_children`; `TestMoveToHoldsTheTargetsNestingThroughTheWholeRun`,
    `TestMoveToHoldsTheTargetsNestingThroughARunOfThree`, the method in
    `TestLevelEntriesAnswerOnlyTheCallersEntries` with its cross-tenant negative). `SubtreeShape`
    and `Carries` do not fit: they read below one entry, so a level's entries would cost one walk
    each.
95. *Not measured*: `LevelRunInCollection` at 10⁶ (its walk reads only the target's and the moved
    levels' entries of one collection, as `LevelLinksInCollection` does).

**The S1 checkpoint review's fixes** (findings 1-6 of the review after choice 95):

96. *L-5 has one meaning* (finding 1, real): `Nests` is how many times an entry may stand under its
    own level (`Level.go`, README §6). `allowsUnder` (Place, Move, Carries, ChangeLevel) refused at
    `run >= Nests`, so a level nesting once nested not at all; Move to of L-8 counted `Run-1 > Nests`.
    Both ask `work.Level.NestsUnder` now (`TestARungNestsAsOftenAsItsNestsSay`); a same-level parent
    counts at least once. The SQL counts already meant it: `SubtreeShape`'s run is the same-level
    ancestors within the subtree, the parent included; `LevelRunInCollection` the chain's length,
    which `MoveLevel` takes less one. Tests changed because they encoded the wrong meaning:
    `TestALadderDecidesWhereAnEntryStands` "a phase two deep in phases" (nests twice) now stands, a
    new "three deep" is refused; `TestWhatMovesWithAnEntryIsJudged` "a phase in a phase under a
    phase" now stands, a new "under two phases" is refused; `TestAMovedSubtreeKeepsItsNestingWithinTheRung`
    puts the phase on nests 1, so the inner phase twice under its level is refused and once is taken.
97. *The level move job re-reads the ladder* (finding 2, real): each run reads each collection's
    ladder once and skips a move whose level is offered again or whose target no longer is (or is of
    another shape); a collection gone moves nothing. The dedupe key names each move's shape and
    target (`TestALevelMoveToAnotherTargetIsAnotherJob`,
    `TestALevelMoveJobSkipsALevelPutBackAndMovesItOnceRemovedAgain`).
98. *One job per write* (finding 3, real; choice): where both the board's placement and a Move to are
    above the bound, the level move's job carries the boards (`queue.LevelMove(..., boards)`, payload
    `layer`, `boards`) and places them after its moves, its last run clearing `board_placing`; no
    contract change. `StructureResult.Job` and `WorkspaceStructureResult.Job` replace the two fields
    (`TestABoardLevelChangeAndAMoveToAboveTheBoundAreOneJob`).
99. *A queued Move to onto or off a board's level marks `board_placing`* (finding 6): the collection's
    write judges the removed levels before it stores the ladder, so the mark rides that write; the
    workspace's did already (`TestEntriesMovedOntoTheBoardsLevelArePlacedAlikeInlineAndByTheJob`).
    Choice 93's "no `board_placing` mark" is replaced by this.
100. *A preview counts only what its caller reads* (finding 4, real; T-36): `PreviewContainerStructure`
    takes a `Reader` (refused unwired without one) as `PreviewWorkspaceStructure` does; both read the
    reached containers' READ in one batch (`readableContainers`) and keep the unread ones out of
    `relevel`, the narrowing counts, `flatten` and `keeping`. Every collection is still judged
    (`ladderStep.uncounted`), so a refusal stays the write's. The workspace preview's counts leaked
    likewise and are filtered too (`TestARelevelCountsOnlyTheCollectionsItsCallerReads`,
    `TestAPreviewOfAHubCountsOnlyWhatItsCallerReads`, `TestAPreviewOfTheWorkspaceCountsOnlyWhatItsCallerReads`).
    The new tests did not compile against the code before (the fields are new), so their failing
    first was not run.
101. *A reorder reads no subtree* (finding 5): `carriesUnchanged` skips `SubtreeShape` where the move
    keeps the collection, the level, goes no deeper and keeps its parent or takes one off the level
    (`TestAReorderDoesNotReadTheSubtree`).
102. *Nits* (finding 6): `SubtreeShape` and `ChildLevels` name `tenant_id = current_tenant_id()`;
    a restore by hand into a database still holding `hubtask_new_installation` drops it first
    (`backup-restore.md`, the smaller choice: `restore.sh` creates the database empty, so no mark
    survives it).
103. *Measured* (finding 5): at 10⁶, `subtree_shape` 2.3 ms P95 (the floor), `level_run_in_collection`
    34.0 ms P95 over 48 563 stories (the second rerun in `docs/evidence/levels-1000000-2026-11-27.md`);
    no budget names either. The same run measured `board_level_change` at 315.5 ms P95, over its
    300 ms budget (279.0 and 280.9 before, the statement unchanged): open, for the steering session.
104. *The inline bound is 2 500* (choice 103's open point): `work.MaxRelevelSync`, and with it
    `limits.max_relevel_sync`, goes from 5 000 to 2 500; the statement scales with the entries it
    moves, and no measured cause showed a cheaper statement. Three runs at 10⁶ measured
    `board_level_change` at 159.3, 150.5 and 158.5 ms P95 (the section in
    `docs/evidence/levels-1000000-2026-11-27.md`); the budget stays < 300 ms. *Move to* (L-8)
    takes the same bound. The harness reads the bound from the constant.
105. *The board index test seeds its own board*: `TestTheBoardStatementsReadTheBoardLevelIndexes`
    failed alone - on a near-empty table the planner took `work_item_number_idx` for the
    statements - and passed in the suite only on what the tests before had written. It now seeds two
    workspaces of 4 000 tasks each over five levels, four columns and three statuses, runs
    `ANALYZE work_item, bucket`, plans as the application's role and fails on a whole scan of
    `work_item` or a plan without a board-level index or `wi_status_idx`. Found doing so: under
    row-level security `coalesce(level, '') = $n` is not an index condition (a COALESCE counts as
    leaky, so it waits behind the tenant policy); each plan reads its index by tenant, collection
    and, where given, status or column, and filters the level. Settled by choice 106: the cause is
    the COALESCE node itself, not the operator or the parameter.
106. *The level is keyed by a CASE* (choice 105's open point): reproduced with `EXPLAIN
    (GENERIC_PLAN)` as `hubtask_app` with sequential scans off, on PostgreSQL 16.16.
    `coalesce(level, '') = $2` and `coalesce(level, '') = 'story'` are both a `Filter` behind the
    tenant policy, so neither the parameter's type nor a mismatch with the index expression is the
    cause (as superuser the same statement reads `wi_board_on_level_status_idx` with the COALESCE in
    its `Index Cond`). `texteq`, `textne` and `uuid_eq` are `proleakproof`, and
    `CASE WHEN level IS NULL THEN '' ELSE level END = $2` over the same operator is an `Index Cond`
    as `hubtask_app`: PostgreSQL counts the COALESCE as leaky, and a leaky condition waits behind the
    policy. The CASE keeps one statement per write and the system level's `''`; the plain column
    (option a) needs two forms of every statement, and on the test's board the planner took
    `wi_level_key_idx` for `level = $2` (cost 349) where the CASE index read 24. 0458's two indexes
    and the nine board statements key the level as the CASE (0458 is not merged, so it changes in
    place); a database that applied the earlier 0458 keeps the COALESCE indexes and is rebuilt.
    `TestTheBoardStatementsReadTheBoardLevelIndexes` asserts the level in a board-level index's
    `Index Cond` for eight statements; `ClearBoardColumnsBatch` asks for every other level, and `<>`
    is no B-tree condition, so it is held to a scan of a board-level index alone. The same trap held
    `wi_by_level_idx` (0453, not merged): `MoveLevelEntries` read the whole tenant by
    `work_item_tenant_id_uq` and filtered; the index and the level predicates of `MoveLevelEntries`,
    `LevelLinksInCollection` and `LevelRunInCollection` take the CASE, and
    `TestTheLevelStatementsReadTheLevelIndexByTheLevel` holds `LevelLinksInCollection` to it. Its
    generic plans choose the other two by cost: `MoveLevelEntries` may walk the tenant in id order
    for its `ORDER BY id LIMIT`, and `LevelRunInCollection`'s `= ANY` over an array of unknown
    length narrows nothing in the estimate. At 10⁶ the CASE alone read the collection's 44 829
    stories, estimated at 24 rows, by a plain index scan (31 089 buffers against 4 016;
    `level_run_in_collection` 86.2 ms P95): every index on the level is partial, and PostgreSQL
    takes an expression's statistics only from a non-partial index. 0458 adds `wi_level_key_stat`
    (`CREATE STATISTICS` on the CASE), and the scan is a bitmap scan again. Measured at 10⁶ in three
    runs (the section in `docs/evidence/levels-1000000-2026-11-27.md`; two loaded runs left out):
    `board_level_change` 145.1, 149.7, 144.6 ms P95; `move_level_batch` 64.5, 65.4, 64.2;
    `board_on_level` 57, 54, 53 end to end; `level_run_in_collection` 27.8, 28.6, 28.8 - every
    budget met. In this dataset a level is most of its collection, so the index condition saves
    little; a level that is a small part of its collection is not measured. The trap is in
    `known-traps.md`.

**Stage S2:**

107. *The views backfill is `0459_structure_views_backfill.sql`, S3's options backfill `0460`*
     (premise 40): 0458 is S1's rebuild of the board's level indexes, which is not merged and keeps
     its number. The cursors are `0459_views_containers` and `0459_views_workspaces`.
108. *0459 walks only the matching rows*: each batch selects the next 500 hubs and collections by
     `(created_at, id)` whose views are exactly an old value, so a workspace without one costs one
     scan of `container` and no write; the `UPDATE` repeats the match, so a value changed between
     the select and the write stays. No ledger table is created: `migration_cursor` exists since 0219.

109. *A key no level has matches nothing, it is not refused*: `data.md` §8.1 and contract §5 say so
     ("a key no level has matches nothing"), so `items.level_unknown` stays the writes' code. The
     compiler writes `false` for such a key; `FuzzCompile`'s scrub keeps whether a key is known, which
     is the use case's answer, never a byte of the request. A door without the level reader refuses
     the key `query.key_not_here`, as `plan.critical` is refused.
110. *A grouping by level reads the levels its scope can hold*: the workspace's and the scope's hub's
     own (`hubOfAnchor`), in rank order, one `UNION ALL` branch per level, ordered by
     `array_position` over the bound keys. A leaf looks its keys up in every level of the workspace.
     A summary (`AggregateItems`) groups by the column and answers only the filter's levels.
111. *The level column is a CASE*: grouping, the count and a summary key an entry by
     `CASE WHEN wi.level IS NULL THEN lower(wi.type::text) ELSE wi.level END` (premise 46), the leaf by
     `(wi.type = $n::item_type AND CASE WHEN wi.level IS NULL THEN '' ELSE wi.level END = $m::text)`
     per key, as `wi_by_level_idx` is built; no level expression in `infrastructure/postgres/query` is
     a COALESCE.
112. *A filter chooses a level* when it is a `level` leaf with EQ or IN, alone or a direct child of
     AND (`view.ChoosesLevel`). A collection's list without descendants then drops
     `wi.parent_id IS NULL` - a second statement text, no optional branch - and a board's grouping
     by column or status no longer skips through the top entries' index (`skipsThrough`).
113. *The groups' cursor holds the last head's id*, signed by the page codec; the next page reads that
     head's position `(collection_id, order_key COLLATE "C", id)` inside the statement. A head purged
     between two pages ends the walk early; no snapshot is promised (contract §5).
114. *A grouping without pages ignores `groups_cursor`* (no new code), and only a paged grouping
     answers `groups_page`.
115. *One head more than the page*: the statement reads `MaxGroups + 1` heads, the repository drops the
     last group's rows and answers `groups_page.next_cursor`; the entries without a parent are read
     only when at most `MaxGroups` heads remain (`(SELECT count(*) FROM k) <= $n`), so they come once,
     on the page whose `next` is null.
116. *`parent_id` and `parent` group in pages* (`GroupBy.Paged`); `labels`, `MULTI_SELECT`,
     `ancestor.<key>` and `due_bucket` stay refused as before. Both answer `head` (choice 119).
117. *`parent` compares both columns*: the tree parent and the parent in another place, never their
     coalesce, so each keeps its index. The parent in another place matches only where the use case
     answered it readable - first by the readable collections, since choice 122 by the parents the
     leaf names, asked per entry. The search and a summary do not answer the leaf, so a part matches
     nothing there; a `QueryItems` without the reading refuses `parent` `query.key_not_here`.
118. *The heads are a semi-join over the scope* (`h.id IN (SELECT wi.parent_id ...)`); data §8.3's skip
     through `wi_level_order_idx` is not built. P9 measured it (choice 166): across places the heads
     are one set read by key, and neither the skip nor data §5's parent grouping index is needed.
119. *The group heads are read by `ItemBatch.FindMany`* (premise 47: data §8.4's `ParentSummaries` is
     that method, which exists with its cross-tenant test `TestFindManyAnswersOnlyTheCallersEntries`),
     so no repository method is added: `PartsReading.Heads` reads a page's heads in one statement,
     their collections, asks one `Reader.Permitted` batch over the heads' item paths and counts the
     permitted heads' progress with `progressOf` (`ChildProgress` per collection, one `PartProgress`).
     A paged grouping answers `head` on every group, null for the entries without a parent, for a head
     out of reach and where `QueryItems.Parts` is unwired; `EntryParentRef.progress` is drawn by REST
     (`TestAGroupByParentAnswersItsHeadWithTheReadersProgress`).
120. *`parent` as a grouping* keys a row by its tree parent, else its parent in another place - the
     coalesce of data §8.3, computed from the row (`groupKeyOf`), never written into a condition. The
     heads are `h.id IN (tree parents UNION ALL the parents in another place in a collection of
     $readable)` (choice 166), `$readable` the use case's readable collections (`GroupBy.Readable`:
     `QueryItems.readableCollections`, `Collections.InOrder` with private and archived ones and one
     `Reader.Permitted` batch, at most `MaxSummaryCollections`, above it `query.workspace_too_large`;
     unanswered none); a group's rows `wi.parent_id = k.g OR (wi.parent_id IS NULL AND
     wi.part_of_id = k.g)`. The parts whose parent is out of reach form one group at position
     `MaxGroups + 2`, keyed `UNAVAILABLE` (`view.GroupUnavailable`) by the repository, which reads
     `group_position` for a paged grouping; the entries with neither parent follow at `MaxGroups + 3`.
     Both come only on the page whose `next` is null, and `UNAVAILABLE` counts as no keyed group for
     the page's bound (`TestAGroupByTheParentAcrossPlacesHidesAnUnreadableParent`). The heads keep
     data §8.3's order by `(collection_id, order_key, id)` without first placing the scope's own
     collection; P9 measures the statement.
121. *A parent shared by item heads its group* as S1 shows it: `QueryItems.headsOf` reads the
     page's heads and the parents of the `UNAVAILABLE` group's parts in one `PartsReading.Heads`
     call, so one `Reader.Permitted` batch over their item paths asks them all; `sharedParents` moves
     the parts of each permitted parent into that parent's group before `UNAVAILABLE`, which stays
     only for what is left (or with `has_more`). Bounded by the page: such a group holds the
     unavailable group's rows on this page; where that group has more, the parent's group says
     `has_more` and carries no cursor, and `parent.any: <id>` (choice 122) reads it whole. Its `count`
     is not set, as no group of a grouping by `parent` is counted today (`Count` has no key column
     for `parent`; P9 or P11 decides whether to add one)
     (`TestSharedParentsMovesThePermittedPartsOutOfTheUnavailableGroup`,
     `TestAParentSharedByItemHeadsItsGroupAndMatches`).
122. *`parent.any:` asks the parents it names*, per entry as S1 asks: the use case reads the leaf's
     values (`view.ParentsNamed`, bounded by the grammar's list) with `PartsReading.Permitted` - one
     `ItemBatch.FindMany`, one `Reader.Permitted` batch over the item paths - and binds the
     permitted ones (`Asked.Readable`). The leaf compiles `(wi.parent_id <cmp> OR (wi.parent_id IS NULL
     AND wi.part_of_id = ANY($permitted)))`: exact, no `EXISTS` and no readable-collections read for
     the filter. This replaces choice 117's filter half; the grouping keeps choice 120's readable
     collections, since its heads are data. A door whose `PartsReading` cannot read
     (`PartsReading.Reads`) refuses the leaf `query.key_not_here`.
123. *`ancestor.<key>` is one key expression, the nearest ancestor's id*: `view.AncestorField` recognises
     `ancestor.[a-z][a-z0-9_]{0,49}` (a malformed name stays `query.field_unknown`), the field is
     `KindID` with EQ, IN and IS_NULL, groupable and paged (`GroupBy.Paged`, `GroupBy.Ancestor`).
     The use case answers the leaf with the workspace's levels (`Spec.AnswerLevels`, so the key is
     bound as shape and stored key, a key no level has compares `NULL`) and with the readable
     collections (`Asked.Collections`, `Spec.AnswerCollections`, the read of choice 120). The key
     (`query/Ancestor.go`) is, for a part (`parent_id IS NULL AND part_of_id IS NOT NULL`), the deepest
     entry on that level on its parent's path, the parent included, for a parent in a readable
     collection; otherwise the deepest on its own path, itself excluded - so with a nesting level the
     nearest decides. Every level condition is `a.type = $s AND CASE WHEN a.level IS NULL THEN '' ELSE
     a.level END = $k AND a.deleted_at IS NULL`. *Without <level>* is data §8.3's `NOT EXISTS` over the
     path, and for a part the same over its readable parent's path; a part whose parent is out of
     reach is neither matched nor without, it stands in `UNAVAILABLE` (closed: a parent shared by
     item alone stays there, since its ancestors are not asked per entry). A part follows one hop
     only: an entry under a part keeps its own path. The grouping reuses `PagedGroups` with data §8.3's two phases (choice 165), then `UNAVAILABLE`
     and the entries without; every row carries `group_key`, which the repository now reads for
     every paged grouping. No query line key (`ancestor.epic:`) yet (`QueryKeys`); the REST and MCP leg is P11's
     (`query/Ancestor_test.go`, `view/Ancestor_test.go`, `FuzzCompile` seeds and a grouping by
     ancestor per input, `TestTheAncestorOnALevelFiltersAndGroupsForItsReader`).
124. *`labels` groups over the labels the kept entries carry, read in the statement*: the heads are
     a semi-join (`h.id IN (SELECT il.label_id FROM item_label il JOIN work_item wi ...)`, live
     labels only), as choice 118 reads parents, not a list bound by the use case: a hub or workspace
     scope would need one `Labels.List` per collection, and a bound list needs the same semi-join to
     keep empty labels off the page. The order is `Labels.List`'s within a collection,
     `(collection_id, name COLLATE hubtask_name, id)`, which orders a hub scope's labels by their
     collection first; the cursor holds the last label's id. A group's rows are
     `wi.id IN (SELECT il.item_id ... il.label_id = k.g)`; *No label* is `NOT EXISTS` over live
     labels at `MaxGroups + 2`, so a deleted label is none. No head (`GroupBy.Headed`) and no
     `UNAVAILABLE` (`GroupBy.Unavailable`, which the repository now asks for that position). No
     group is counted, as for `parent` (choice 121). P9's `group_by_labels` measures the statement.
125. *A summary does not group by `labels`, `parent` or `ancestor.<key>`*: `ParseAggregation`
     refuses every paged grouping but `parent_id` `query.field_not_groupable`; before, `parent` and
     `ancestor.<key>` reached the compiler and failed as an internal error. Contract §5 says
     `aggregateItems` takes the new groupable fields: `due_bucket`, `parent` and `ancestor.<key>`
     since choice 132, `labels` since choice 133, a `MULTI_SELECT` field since choice 134.
126. *The readable collections' refusal names its asker*: `Spec.CollectionsAskedBy` answers the
     grouping's field where it asks, else the first `ancestor.<key>` leaf (`Needs.CollectionsFor`).
127. *`ancestor.<key>:` is a query line key*: `resolveKey` recognises the family by
     `view.AncestorField`; the catalogue serves it as the family key `ancestor.` (field
     `ancestor.`, as `cf.`); `none` reads as IS_NULL and the line is written back as typed.
128. *A `MULTI_SELECT` field groups by its options, without pages*: a definition offers at most
     `work.MaxCustomFieldOptions` = 200 = `MaxGroups`, so the groups are the options, not data
     without a bound, and need no text cursor. The use case reads the option lists of the live
     MULTI_SELECT definitions under the key in the scope (`CustomFields.OptionsByKey`, the scope as
     `KindsByKey` reaches it, the widest definition first, then by container and id) and
     `Spec.AnswerOptions` keeps each option once in that order; definitions offering more than
     `MaxGroups` together (a hub or workspace scope) are refused `query.field_not_groupable`. The
     statement (`query.OptionGroups`) binds the options as one array, `unnest ... WITH ORDINALITY`,
     each group `EXISTS (... efv.text = k.g)` over `customDefinitionJoin`; an option no kept entry
     holds is no group. *None* is `NOT EXISTS (... efv.text = ANY($options))`: an entry holding only
     a value an option no longer offers stands there, so every kept entry stands in a group. A key
     whose definitions mix MULTI_SELECT and another set kind (`LABEL`) is no option list
     (`CustomShape.Listed` false) and stays refused. A summary groups by it since choice 134.
129. *An exact count beside a grouping without one key per entry answers the total*: grouped by
     labels, several choices, `parent` or `ancestor.<key>`, the count is one `count(*)` and no group
     answers `count` (`GroupBy.CountsGroups`); before, the repository read that statement as keyed
     and failed, and a MULTI_SELECT grouping's count did not compile. A count per option, per label
     or per parent is not built; a board that needs it asks P11.
130. *`due_bucket`'s week end and its buckets* (decided by the steering session, shown to the owner
     in the feedback round): (a) *This week* ends on the week's last working day by the hub's
     business calendar under the key its collection's SLA policy names, else by the workspace's
     calendar of the first key, else Monday to Friday in the reader's zone. Nothing names a hub's
     working week or the workspace's working hours (`servicedesk.Calendars`, `HubCalendars`), so the
     SLA's calendar stands for both. Built: `calendar.WeekEnd(today, weekStart, own, workspace)`
     (the first calendar built, else Monday to Friday; the day may lie before today, a week without
     a working day has none), which P6's `DropWrite` reuses; `servicedesk.WeekCalendars` reads the
     first enabled requester policy (no `AssigneeGroup`) measuring the hub (its `HubID` the hub or
     none) with a calendar key, the hub's own calendar under it, and the workspace's first calendar
     by key (`ListCalendars` orders by key; the installation's calendars are no rows and do not
     count). "The workspace's calendar of the first key" is read as the workspace's first key, not
     the policy's key: the owner may overrule it. A collection's hub is its parent; a hub scope is
     the hub; a search without a place reads no policy. (b) The five buckets are pure `due_at`
     ranges, as data §8.3's strategy says: `NONE` (no date), `OVERDUE` (before today), `TODAY`,
     `THIS_WEEK` (tomorrow up to the midnight after the week's end, empty once the week's end is
     past), `LATER`; completion plays no part, so a completed entry due before today is `OVERDUE`
     (premise 49). The moments are the reader's midnights (`actor.TimeZone`, UTC where unknown, the
     week from `actor.WeekStart`), bound by `QueryItems` and `SearchItems` from the `Clock` port
     (`answerDue`, `view.DueMomentsOf`); a grouping's groups come in the enum's order, each counted.
131. *A summary refuses `due_bucket` until it answers the moments*: `ParseAggregation` refuses it
     `query.field_not_groupable`, as `labels`, `parent` and `ancestor.<key>` (choice 125); before, a
     summary by it would have reached the compiler unanswered and failed as an internal error. Choice
     132 answers them.
132. *A summary groups by `due_bucket`, `parent` and `ancestor.<key>`, one key per entry*:
     `AggregateItems` answers the filter and the grouping as `QueryItems` answers a query's
     (`Aggregation.Grouping`/`Answered` over `answerLevels`, `answerDue`, `answerReadable`), so a
     summary's filter leaves on `parent`, `ancestor.<key>` and `due_bucket` are answered too, which
     they were not before; `answerDue` needed no split. The key is a CASE in SELECT and GROUP BY
     (`answeredGroupKey`): the bucket as `dueKey`; the tree parent, else a shared parent, else
     `UNAVAILABLE` where the parent's collection is unreadable, else `part_of_id`; the ancestor, else
     `UNAVAILABLE`. Choice 122 holds in a summary: the use case reads the distinct parents out of
     reach of the kept parts (`ItemAggregates.UnavailableParents`, at most `MaxGroups`, in id order)
     and binds those `PartsReading.Permitted` answers (`Aggregation.Shared`); their parts count under
     them. Past `MaxGroups` such parents, the rest count under `UNAVAILABLE` - closed, never leaking;
     the query, too, moves only the parts of one page. Rows keep `ORDER BY 1`: the bucket keys
     and `UNAVAILABLE` sort as text, not in a board's order.
133. *A summary groups by `labels`, an entry in each of its labels' rows*: the statement `LEFT JOIN`s
     `item_label` to the live labels and keys a row by `il.label_id`; an entry wearing none, or only
     deleted labels, counts once under the null key (*No label*), and a label no kept entry wears is
     no row. The labels are data without a bound, so the rows are held by `MaxAggregateRows` and
     `Truncated`, not by `MaxGroups`. A sum counts an entry's measure in each of its labels' rows.
134. *A summary groups by a `MULTI_SELECT` field, an entry in each option's row*: `Aggregation.Shaped`
     keeps a set refused unless it is an option list (`GroupBy.Listed`); `shapeAggregation` reads
     the options as the query does (`CustomFields.OptionsByKey`, `Spec.AnswerOptions`, at most
     `MaxGroups`, more refused `query.field_not_groupable`) into `Aggregation.Options`. The statement
     binds them as one array, `LEFT JOIN LATERAL` over `unnest` with `EXISTS (... efv.text = k.g)`,
     and keys a row by the option; an entry holding none of the options - nothing, or a value no
     option offers - counts once under the null key, as *none* stands last in the query.

135. *`expand: [progress, part_of]` reads a page at once*: `PartsReading.Page` reads the page's
     parents in another place by `ItemBatch.FindMany` and one `Reader.Permitted` batch, as `Heads`
     does, and the progress by `progressOf` (`ChildProgress` once per collection of the page,
     `PartProgress` once). A row without such a parent answers no `part_of`, as a read of one
     entry; `progress` stands on every row, zeros where nothing is held. Unwired (`Reads` false),
     neither member is answered. `GetWorkItem` keeps its one-entry read.
136. *`with_ancestors` answers the tree ancestors inside the scope and a root's parent in another
     place one hop*: the use case reads them after the statement (`QueryItems.ancestorsOf`), never
     in it. The tree ancestors (`PathIDs` of each kept row, below the scope's entry for an entry
     scope) stand in the kept row's collection, which the reader reads since READ was asked of the
     scope; one `FindMany` reads them. A root's `part_of_id`, kept or read, is followed one hop
     through `PartsReading.permitted` (per entry, as S1 asks it) and answered only where its
     collection is the scope's collection or lies in the scope's hub, never for an entry scope;
     the parent's own ancestors are not followed, as `ancestor.<key>` follows one hop. Out of sight
     or scope nothing of it is answered. Archived and trashed ancestors follow the query's
     `include_archived` and `include_trashed`; `EntryGate.narrow` and the field lens apply. The
     bound counts candidates before each read, so more than 200 is refused before a row is read.
     Each ancestor stands before the first kept row below it, root first, a root's parent before
     the root, in `data` and in each group; every row answers `matched` only when asked. Unwired
     reading refuses `query.key_not_here` with `field: with_ancestors`.
137. *`rollup` is parsed in the domain and checked by the definitions in the use case*: `view.Rollup`
     in `view.Spec.Rollup`, `view.ParseRollups` (at most `MaxRollups = 4`; SUM, MIN, MAX; `start_at`
     and `due_at` MIN and MAX only; `custom_fields.<key>` all three; any other field refused).
     Every refusal is `query.rollup_field_invalid`, the one new code contract §5 names, at the
     path of what cannot be added up (`/rollup/4` for a fifth entry, `/rollup/i/function`,
     `/rollup/i/field`). `view.CheckRollupKinds` runs in the read transaction before a row is read
     (`QueryItems.rollupAsked` in `search`): every kind `KindsByKey` answers for the key in the
     scope is NUMBER, MONEY or DURATION; a key nothing defines is refused alike. Unwired
     (`PartsReading.AddsUp` false), `query.key_not_here` with `field: rollup`. Each row of a query
     that asks answers `rollup` (`FUNCTION:field` to a decimal string, a moment or null, choice
     143) and `rollup_truncated`. Only `queryItems` takes it, as contract §5 puts it on
     `ItemQuery`; an export ignores it.
138. *Which descendants count*: concept §4.4 (`README.md`) says the sums count "by the same
     reader's rule as progress", contract §5 says nothing of archived entries, so neither archived
     nor trashed descendants count, as progress counts, and a head's progress and its sums count
     the same entries. Data §8.2's `DescendantFigures` row (the task named §8.4; the row stands in
     §8.2) gains `d.archived_at IS NULL`.
139. *The reader's bound is two arrays, one statement per key a page*: `PartsReading.Rollups` asks
     `readableChildren` once per collection of the page and binds the collections the reader
     reaches whole as `whole` and the entries shared with them as `readable`; the statement keeps
     `a.collection_id = ANY(whole) OR d.id = ANY(readable)`, as `AnchorCollections` compiles a
     reader's sight. The collection is asked of the anchor `a`, whose subtree lies in its own
     collection: asked of `d`, the first full `make gate-integration` planned a BitmapOr over
     `wi_completion_idx` and the ids - every entry of the collection read per anchor - in place of
     the path range (`TestDescendantFiguresStopAtTenThousand` failed there, green alone). One `readable` array with null for all, as `ChildProgress` takes it, would
     need a statement per collection of the page. The key is bound as text and joined to its live
     definitions in the descendant's collection or workspace-wide (`customDefinitionJoin`'s
     visibility) in place of the definitions' ids read first: no second read. The dates are read
     beside the first key; without a custom key one statement without one (`key <> ''` turns the
     value join off). Data §8.2 corrected to say so. Port `ItemFigures.DescendantFigures`, its own
     interface beside `ItemParts`, wired as `PartsReading.Figures`.
140. *`DescendantFigures`' shape*: one `LATERAL` per page id over the path range, `ORDER BY d.path
     LIMIT 10001`, numbered by `row_number()` after the limit so the window never runs over more
     than 10 001 rows; `max(n)` is how many lie below (not `count(*)`: two definitions under one key
     may join an entry twice), more than 10 000 is `Truncated`; the sums and bounds `FILTER (WHERE
     n <= 10000)`; `count(v.num)` as `valued`, the sums `coalesce(…, 0)::numeric` (choice 143) in the SELECT list
     with `valued = 0` read as none, since sqlc reads a cast as never null (no COALESCE in a WHERE).
     The plan, read as `hubtask_app` with sequential scans off, reads `wi_path_idx` with
     `path ~>=~` in the Index Cond (`TestDescendantFiguresStopAtTenThousand`). The domain's table
     test is `core/domain/model/view/Rollup_test.go`, not the specification's
     `infrastructure/postgres/query/Rollup_test.go`: the statement is sqlc's, not the compiler's;
     its half is `test/integration/descendant_figures_test.go`.
141. *A summary's rows come in its grouping's order* (choice 132's `ORDER BY 1` replaced): where the
     grouping has an order of its own, the statement is wrapped as `SELECT s.g, s.p, s.n, s.v FROM
     (…) s(g, p, n, v)` and sorts over its own columns, so the grouped key is never written twice;
     every other summary keeps `ORDER BY 1 ASC NULLS LAST, 2 ASC NULLS LAST`. `due_bucket` sorts by
     `array_position` over `view.DueBuckets()` bound as one array; `level` over the answered
     levels' keys in rank order, a key the ladder no longer names after them by its text.
142. *UNAVAILABLE and none last in a summary by `parent` or `ancestor.<key>`*: `s.g = 'UNAVAILABLE'
     ASC NULLS LAST, s.g ASC NULLS LAST` - the keyed rows by id, then UNAVAILABLE, then the rows
     without one, as the query's groups stand. Before, it held only by the database's collation:
     `TestASummaryByParentAnswersUnavailableAndNoneLast` (a parent id beginning with `f`) was green
     before the change too, under the test database's collation; the compiler's test failed first.
143. *A rollup's figure keeps its digits*: `DescendantFigures` answers its sums and bounds as
     `numeric`, `DescendantFigure.Sum`, `Min` and `Max` are the decimal as the database spells it
     (`decimalOf`), and `WorkItem.rollup` answers a custom field's figure as a decimal string, as
     `aggregateItems` answers its sums; a date stays a moment. Before, the sum was cast to `float8`
     and answered as a JSON number, so a MONEY sum of 1 999 999 999 999.9997 (twenty amounts of
     99 999 999 999.9999 and one of 0.0017) came out 1 999 999 999 999.9998
     (`TestARollupKeepsAnAmountsDigitsThroughREST`, failing first). `additionalProperties` is
     `type: [string, "null"]`, which oapi-codegen takes; contract §5 corrected.
144. *`DropWrite` is `view`'s* (premise 51): `view.DropWrite(grouping, from, to, week, today)` over
     `view.DropGrouping` (the field; a custom field's kind and what a MULTI_SELECT holds; whether a
     parent dropped on lies in the entry's collection; whether the entry has a tree parent) and
     `view.WorkingWeek` (`actor.WeekStart`, the hub's calendar and the workspace's), answering a
     `view.DropChange` named by the operation it means. The table of concept §7.4 has no row for
     `level`, `ancestor.<key>`, `status`, `bucket_id` or any other field, so each refuses
     `board.drop_not_writable` with the field as `group`, as a custom field that is no SELECT or
     MULTI_SELECT, or one nothing defines; `OVERDUE`, `LATER` and `UNAVAILABLE` refuse with
     themselves as `group`. `is_completed` takes the group keys the query answers, `true` and
     `false`; a null `to` on `due_bucket` is `NONE`.
145. *What the drop hands on* (premise 50): `CompleteWorkItem`/`ReopenWorkItem`,
     `AssignWorkItem`/`UnassignWorkItem`, `AddLabel` then `RemoveLabel` inside one
     `UnitOfWork.Within` the two join (a failed removal takes the label back), `SetDueDate` with
     `due_date_only` at the date's midnight in the reader's zone and that zone as `due_time_zone`
     (none for UTC), `ClearDueDate`, `SetCustomField` (a SELECT's value or null; a MULTI_SELECT's
     options without the source's and with the target's, null when none is left), `MoveWorkItem`
     (under a parent of the collection, or to its top), `SetEntryPartOf`, `ClearEntryPartOf`,
     `SetItemEntryType`, each through `EntryOperations`, the registry (`deferredCatalogue` in
     `cmd/server/main.go`). `If-Match` travels as `expected_version` to every operation that declares
     it; `AddLabel` and `RemoveLabel` declare none. The answer is `GetWorkItem`'s, read through the
     registry after the write, since the operations answer different shapes (`moveResultAnswer`,
     the labels' ids). A parent the reader cannot find is handed on as one in another place, whose
     `SetEntryPartOf` answers it not found as for any other reader.
146. *Which drops write nothing or are refused at the server*: a drop on the group it came from
     (`from` equal to `to`) writes nothing and answers the entry; a drop that does not say where it
     came from is never one. `THIS_WEEK` is refused once the week's last working day is today or past
     - `DueMomentsOf` holds no `THIS_WEEK` then, and the date would stand in another group - and in
     a week without a working day.
147. *The refusal's audit*: READ is asked with the action `item.group_drop` and the token scope
     `items:write` (security-performance.md's row), so a reader the collection refuses is audited
     DENIED by the authorisation service; a group that takes no drop writes `item.group_drop`
     FAILED in a transaction of its own, naming the field alone - a custom field as
     `custom_fields.*` - never the group, which may be an option's text (rule 10). A refusal of the
     operation handed to is that operation's own, audited by it.
148. *No Testcontainers test for the drop*: it adds and changes no statement (`Items.Find`,
     `CustomFields.FindInScope`, `WeekCalendars.Week` and the operations' own), so the drop is proven
     by `DropItemOnGroup_test.go` against the real `SetEntryPartOf` through the registry, and its
     REST and MCP doors by the generated mapping and the parity gates; the walk through the
     database is P11's or S7's (`boarddrops`).

149. *One path for columns* (premise 52): `AddColumns`, `RemoveColumns` and the deprecated
     `SwitchBoard` share `BucketWriter.changeColumns` (STRUCTURE asked with the operation's action,
     then in one transaction an editable collection, `board.workflow_runs`, the board read);
     `SwitchBoard` calls `AddColumns.add` and `RemoveColumns.remove` and keeps its dry run,
     `board.level_unchanged` and its audit `board.switched`. Its description and the descriptor's
     summary say "Deprecated: use columns:add and columns:remove" and that it sets no layout;
     `deprecated: true` is not set, so the contract gates are untouched.
150. *Above the limit, the S1 job*: with a queue wired, `AddColumns` counts the board level's
     entries (`Statuses.Cells`, trashed ones included, as `BoardPlacement.changed` counts) and above
     `BoardPlacement.inlineUpTo()` (`domain.MaxRelevelSync`) enqueues
     `queue.BoardPlacement(tenant, collection, [collection])`, whose run places by status mapping,
     then completion (`PlaceUnplacedBatch`). No `board_placing` mark is written: the mark rides a
     ladder a structure write writes, and `AddColumns` writes none - as the structure write places a
     layer that inherits its ladder without one. The job's last run then finds no mark and clears
     nothing.
151. *The answer names the job above the limit* (contract §6.2, rewritten in P8): up to
     `limits.max_relevel_sync` entries the answer is the `Container` (200); above, the columns are
     made in the request and the answer is `202` with the `JobRef` of the board placement
     (`x-hubtask-rest-alternate: board_placement_queued`, `boardPlacementResponse`), as S1's
     structure writes answer, so that a client learns the placing runs. No `board_placing` mark
     (choice 150): nothing reads it to show *Without column*, an unplaced entry stands there by
     itself. The audit says `board_placement: QUEUED` and `entries_placed` the entries the job
     places. `SwitchBoard` keeps its answer.
152. *Inline placing is by completion*: `PlaceUnplaced` into the done and the open column, as
     `SwitchBoard` did. A new board has no status mapping, so `PlaceByStatus` has no row to place
     by; an entry with a status stays without a column until a mapping places it.
153. *Refusals*: `board.columns_exist` and `board.no_columns` are conflicts (409); a hub stays
     `board.no_columns` as a validation error, as `SwitchBoard` answered it. `board.columns_exist`
     is new in both locales.
154. *Audit and doors*: `board.columns_added` carries `columns_created`, `entries_placed`,
     `board_placement`; `board.columns_removed` carries `columns_removed`, `entries_unplaced` -
     counts only (rule 10). Both use cases are exempt from the history (a collection's columns are
     its structure). `hubctl board columns-add` and `board columns-remove` by `x-hubtask-cli`, MCP by
     descriptor, both wired in `cmd/server/main.go` with `boardPlacement`.
155. *The sprint backlog on the board's level* (UC-WRK-49 check 6): `Planner.Boards`
     (`BoardLevels`, wired with `work.Boards`) answers the collection's board level; the backlog
     then offers the open entries of type TASK on that stored level, grouped by parent - groups in
     the parents' order in the plan's read (`ListPlanEntries`, by depth and order key), entries in
     theirs, a parent the reader cannot read or outside the read as the one `UNAVAILABLE` group,
     the entries without a parent last. Each entry answers `group` (the parent's id, `UNAVAILABLE`
     or null). Unwired, the backlog is the top level as before. `ListPlanEntries` answers `type` and
     the stored level (`PlanEntry.Type`, `Level`).
156. *The roadmap on a chosen level* (S0 choice 6, UC-GOL-03 check 11): `readPortfolioRoadmap`
     takes an optional `level` (a level's key, query parameter and descriptor input); the bars are
     the plan's entries whose `PlanScheduleEntry.level` is that key, whatever their parent; an
     entry outside the plan is never a bar. Without one, the entries without a parent, as before.
     `PlanScheduleEntry.level` is the entry's effective level (`WorkItem.EffectiveLevel` over
     `PlanEntry.Type` and `Level`), null for an entry outside the plan. A key no level has draws no
     bars and is not refused: the roadmap is a read, and its view settings choose the key. The
     public link reads without a level.
157. *The backlog's group heads* (application §2.5): `SprintBacklog.groups` lists the groups in the
     backlog's order on the board's level - each parent's key with its `head` (`EntryParentRef`
     with `progress`), then `UNAVAILABLE` without a head; the entries without a parent form no
     group. The heads come from `Planner.Heads` (`GroupHeads`, wired with `work.PartsReading`),
     one batch per read, counted for the reader; a head the batch does not answer stays a group
     without a head. Unwired, the groups carry no heads.
158. *The roadmap's bars answer progress* (premise 53): each bar carries its entry's `progress`
     from `Steward.Heads` (`EntryHeads`, wired with `work.PartsReading`), one batch over every
     bar of the roadmap in the lanes' order; a bar the batch does not answer has none. The public
     link counts as the link's maker reads, as its bars do.
159. *The CSV's level name* (UC-WRK-47 check 7): `ExportItems` and `ExportView` rows carry
     `level_name`, the entry's level named in the reader's language (`LevelDefinition.NameIn`: the
     language's translation, else its base language's, else the name); a system level nobody
     named is its word from the catalogue (`level.system.task`, `level.system.work_package`,
     `level.system.activity`, both locales), through `Renderer` (wired with the server's
     renderer; nil writes the key). The levels are read once per export (`levelNames`, the
     workspace's rows over the system levels'). `exportColumns` gains `level_name` as its last
     column, so that no column before it moves - a change of the fixed shape, named here; the
     cell goes through `spreadsheetText` like a title. The JSON export is unchanged: `WorkItem`
     names the level by its key.
160. *Saved views need no code* (application §2.6): a `level`, `parent` (`parent.any:`) and
     `ancestor.<key>` leaf, and a grouping by `ancestor.<key>`, are saved as sent and kept through
     an update - `ValidatedViewQuery` already passes them; `TestAViewKeepsALevelAParentAndAnAncestorLeaf`
     proves it.

161. *The views' seed has no nesting phase level* (data.md §9 asks for one to depth 6): `seedViews`
     (`test/load/views_test.go`) gives the largest collection epics, stories and sub-tasks to depth
     4 (`subtask` nests twice) over the seed's own rows; the nearest-ancestor choice with a nesting
     level is proven by `TestTheAncestorOnALevelFiltersAndGroupsForItsReader`, its cost at depth 6
     is not measured. The views are measured in `TestViewsAtScale`, a container of its own, so the
     S1 statements of `TestLevelsAtScale` keep their seed.
162. *The view paths are measured end to end* through the binary, not by pgbench: the query DSL
     compiles each statement per request with bound parameters, so the real statement is the one
     the server sends. A figure is an upper bound of the database time a budget names; each
     statement's own time and plan come from auto_explain over five calls per path after the
     measuring. `progress_page` and `rollup_page` stand beside the same page without them
     (`list_level`, `list_epics`), since their budgets are what they add.
163. *The 10⁷ run is not made in P9*: the 10⁶ seed and run take about eleven minutes here; the 10⁷
     dataset is the release tier's (choice 74: about 12 GB and an hour of seed), and three paths
     already miss their budgets at 10⁶, so a 10⁷ figure would only measure statements that change.

164. *A function under row-level security is no index condition* (`known-traps.md`, a new row beside
     the COALESCE one): the plans of the 10⁶ run's slow paths showed it twice. The nearest ancestor
     (`query/Ancestor.go`) compared `a.id = ANY(work_item_path_ids(wi.path))`, a filter over every
     entry on the level for each entry asked; it now joins the path's identifiers by key
     (`pathAncestors`, `unnest(...) AS pa(id) JOIN work_item a ON a.id = pa.id`, `7e421dc3f`).
     `DescendantFigures` computed its range's top `left(a.path, -1) || '0'` in the condition, so the
     range ran to the workspace's last path; the page's paths and tops are now a `MATERIALIZED` CTE
     (`c0d8b9bff`). The hash join over the key's values seen in the trial runs was not the cost.
     Plan tests as `hubtask_app`: `test/integration/views_plan_test.go`,
     `TestDescendantFiguresStopAtTenThousand` (both ends of the range in the Index Cond).
165. *`ancestor.<key>` groups in data §8.3's two phases* (`2d3e4ebef`, `bf3dde96f`): `k` holds the
     heads - the entries on the level in the scope's collections (`headRegion`: a superset per
     anchor, the collection, the hub's collections, the listed collections and those of the shared
     entries, or the workspace) and the nearest ancestors of the scope's parts - each kept where its
     group holds a row (`EXISTS`), with its path `p` and its range's top `e`. A group's rows
     (`ancestorRows`) are the head's subtree by the path range and the parts whose parent in a
     readable collection lies in it, each read fenced by `OFFSET 0` with the filter above it:
     unfenced, the planner ANDed the filter's collection index to the range (56 745 index entries a
     probe at 10⁶, 1.5 s a page). The entries between head and row are asked only where the subtree
     holds another entry on the level, a question of the head that PostgreSQL asks once a group
     (an InitPlan). *Without <level>* and `UNAVAILABLE` keep their statements. The compiler writes
     the range's top as `concat(rtrim(h.path, chr(47)), '0')` and the fuzz alphabet gains `~`
     (`~>=~`, `~<~`): `FuzzCompile` refuses `-`, `/` and `|` in a statement. Tests changed on
     purpose: `TestAGroupingByAncestorPagesItsHeads` (the two phases in place of the semi-join),
     `TestAnAncestorLeafComparesTheNearestAncestorOnTheLevel` (the path joined by key), and
     `assertAlphabet` (`~`). *Without <level>* on the last page still asks each entry of the scope:
     at 50 000 entries 13.9 ms of the statement; at 10⁶ not measured, as the measured page is the
     first of three. In the full integration run its part-parent probe (`p.collection_id =
     ANY($readable)`) was planned as a hashed subplan over a `BitmapAnd` of every readable
     collection's entries - a read to measure with that page.
166. *The parent grouping's heads are one set read by key* (`d07477509`): `h.id IN (tree parents)
     OR (readable AND h.id IN (parents in another place))` was planned as a scan of the whole
     collection in its manual order, each entry probed against both; the two are now one
     `UNION ALL`, the heads read by `work_item_pkey`
     (`TestAGroupingByTheParentReadsItsHeadsByKey`, which shows the old plan at 9 000 entries). No
     index is built: migration 0461 and data §5's parent grouping index stay unbuilt, as the plan
     does not ask for them (choice 118).
167. *A rollup's tree order is the paths' bytes* (`COLLATE "C"`), in which an entry stands before its
     subtree; the database's collation (`en_US.utf8`) ignores `/` at its first level and sorted
     slower (0.3 ms a page entry). Test changed on purpose: `TestDescendantFiguresStopAtTenThousand`
     reads its first 10 000 in the same order.
168. *`list_level` is not changed in P9*: its statement reads all 11 349 stories through
     `wi_board_on_level_status_idx` and sorts the top 51, as the planner reckons 56 rows for the
     level in the collection (the frequencies of `wi_level_key_stat` are the workspace's, not the
     collection's). Its database time at 10⁶ is 5-7 ms by hand as `hubtask_app` (jit off, warm) and
     23.5 ms the slowest of five under auto_explain's instrumentation, so the budget of 15 ms is met
     as measured; the 23 ms end to end is the server's. At data §9's 400 000 collection the sort
     grows with the level; a statistics object over the collection and the level (`CREATE
     STATISTICS ... (mcv) ON collection_id, (CASE ...)`, migration 0461) is the measured-first next
     step if a run at that size misses the budget.
169. *The server's share of a paged grouping is fixed where a call repeated a read, and left where
     it is the statement* (`8cf679f6c`, `6747963e6`, `c345c162c`): counted per call from
     `paths[].statements`, a grouping by parent or ancestor ran 63 statements (72 over 2 000
     collections) and runs 60 (61). `HubsOf` names each place once; the readable collections are
     read in pages of 1 000, the adapter's ceiling (`maxPageProbe`), so 2 000 collections are two
     statements; the heads' progress reuses the collections read to ask READ on the heads. Not
     changed: the four authorisation resolutions of a call (the anchor, the readable collections,
     the heads, the reach into their collection) are four questions, and folding them into one
     would be a cache across questions; `privacyOf` still names the collections beside their hub, as
     a path whose hub and collection disagreed would otherwise be judged by the hub alone. The
     ancestor grouping's 310 ms P95 at 10⁶ against its 122-135 ms statement is that statement held by
     eight callers at once; its next lever is the statement, not the call. `AggregateItems` reads its
     collections 200 at a time as before: it is not on a measured path.
170. *A group's rows by ancestor come whole from their statement, and the ancestor grouping stays over
     SLO-2 end to end - for the owner* (the S2 review, finding 2; `f9b2e048e`). The page of each
     group matched the rows' ids back to `work_item` and read each candidate again by its key
     (15 879 reads a call at 10⁶); the rows' statement now answers the rows and the page orders
     them (`ancestorRows`' `columns`, `TestAGroupingByAncestorPagesItsHeads` changed on purpose for
     it). One 10⁶ run (`docs/evidence/levels-s2-1000000-2026-11-28.md`, "After the review"):
     `group_by_ancestor` 228 ms P95 end to end where it was 310, its statement 104.5 ms where it
     was 135.1, 177 251 buffers where 240 767; `group_by_ancestor_wide` 406 ms P95, its statement
     107.7. SLO-2 asks under 200 ms for `:query`; data §9's 150 ms of database time is met. Not
     met end to end, and no budget or SLO changed. The rest of the statement is two reads:
     whether a head's subtree holds another entry on the level (67 368 buffers, 100 heap rows a
     head, asked of 567 heads in the first phase and 201 in the second) and the parts below the
     subtree's entries (40 200, one `wi_part_of_idx` probe for each of 20 100 entries). The
     proposal, for the owner's word as it adds an index beyond data §5's two: migration
     `CREATE INDEX CONCURRENTLY wi_on_level_path_idx ON work_item (tenant_id, type, (CASE WHEN
     level IS NULL THEN '' ELSE level END), path text_pattern_ops) INCLUDE (id) WHERE deleted_at IS
     NULL`, which answers the first read from the index by the level and the path range in a few
     pages a head instead of 100 heap rows. What it would save end to end is not measured; the
     buffers say at most about a third of the statement. What it costs: one more index on the
     largest table, kept by every insert and every change of an entry's path, level, type or
     trash (its size at 10⁶ not measured), and its number: goose refuses a database that holds
     0461 when 0460 arrives later, so it lands with S3's 0460 or after it. The other levers change
     what a client sees and are the owner's too: fewer groups a page for an ancestor grouping than
     `MaxGroups` (200).
171. *`columns:add` takes no lock against a second `columns:add`* (the S2 review, finding 6):
     `changeColumns` reads the collection and its board inside the write transaction without `FOR
     UPDATE`, and `AddColumns` refuses `board.columns_exist` only on what it read, so two calls at
     once under READ COMMITTED could each add the open and the done column. Not built: no run,
     test or caller has shown it (AGENTS.md "Style"). Once one does, the fix is a `FOR UPDATE` on
     the collection's row in `changeColumns`, which `RemoveColumns` and `SwitchBoard` share.

**Stage S3:**

172. *The catalogue's rows join with their gates, not in P2*: `TestEveryOptionGatesAnOperationOrAField`
     (`test/architecture/optiongate_test.go`) holds every option to a descriptor or field, and
     `TestEveryHubAndCollectionSettingIsInTheHubsDocument` (`config/Coverage_test.go`) every option
     marked *collection* to a section of the hub's document (P8's `collection_options`). So P2
     lands the types and rules over the one option S1 attached, and each row of application §3.1
     joins `module.options` in the commit of P4 that attaches it, an option marked *collection*
     with its mark once P8's section exists. The table test of the whole catalogue and the test
     holding 0460's option list to it (drafted, not committed) land with the last row of P4.
173. *The refusals of an option's write*: `module.option_value_invalid` (at `/value`) and
     `module.option_hub_only` (at `/collection_id`) are validation; `module.option_not_in_hub` is
     a conflict (409), since the request is well formed and the hub's state refuses it.
174. *An option's words*: every option says its three values with one set of words
     (`app.products.option.ON|AVAILABLE|OFF`, `choiceWords` in `settings/control.ts`) and its name
     as `app.products.<module>.<option>` (`labelCode` in `settings/catalogue.ts`), so the three
     choice keys of own levels and its `OWN_CODES` row are removed; each option's name lands in
     both locales with its row (P4). Insight is *Insight* and, until S12 settles the words,
     *Einblicke* in German.
175. *0460's rows of Every act approved*: the workspace's row carries no `set_by` and the newest
     `updated_at` of the Agents rows it follows from; the hold `SET`, a plan's `locked` false and
     the installation's `lock_origin` `OPEN`, so nothing above a workspace locks the option.
176. *No `Set.RequireOption`* (D-14): `OptionState.Require` (S1) refuses with `module.option_off`,
     and a `Set` holds the products on, not an option's state.
177. *Posts keep needing Knowledge until P5*: before notes are base, a post's page is written
     through operations gated by Knowledge, so a hub with Posts alone would be refused them; the
     need goes with P5's move.
178. *A flag option resolves by its flag* in `ResolveOption`: the nearest layer that stores it, a
     lock above the hubs winning, false where none stores it, its product on. The gate reads only
     `module.%` (`Modules.layers`), so P4 adds the flag's key to that read where it attaches a flag
     option.
179. *One pin statement for flags and options*: `PinHubSettingFlags` becomes
     `PinHubSettingValues`, writing the jsonb value it is handed (`HubPin.Value`), so an option's
     `ON` or `OFF` is kept at the hubs by the statement that keeps a module's flag; a hub storing
     true under `on_where` still gets true.
180. *An option's pin follows every turn, as `keepHubs`*: a workspace's write pins wherever what a
     hub storing nothing resolves to turns - `ON` ↔ `AVAILABLE`, and `OFF` ↔ allowed - with the
     value such a hub had, at the hubs that use the product (`HubsWithout` and one `At` read,
     resolved in Go: two statements whatever the number of hubs). A hub without the product gets
     nothing: switching the product on pins its options then (`pinOptions`).
181. *No `module.off` at the workspace*: `setModuleOption` and `setModuleStandardSet` write at the
     workspace whether or not the product is on there, since the administration sets the allowance
     and the standard set before a product is added; at a hub and a collection the product off
     refuses `module.off`.
182. *`hub_ids` with `ON` or `AVAILABLE`*: a workspace's write adds the option `ON` in each hub
     named with either value (allowed, in the standard set or not); otherwise
     `module.hubs_with_on_only`.
183. *A collection naming a hub, or a hub that is not its own*, is refused `usecase.input_invalid`
     at `/collection_id`; the code exists and says the request is malformed.
184. *A flag option's write* goes through the option's own entry today: no flag option is in the
     catalogue (choice 172), so P4 gives a flag option its flag's own definition when it attaches
     the first. Pins and the standard set skip flags, which are never in a standard set.
185. *No change record from the option operations yet*: the `setting` record carries modules only
     until P9 adds options and `collection_id` (contract §16).
186. *`setModuleStandardSet` takes no `If-Match`* (premise 59): one save writes every option named,
     under the workspace's configuration hold, so two saves are ordered, and each names the whole
     set.
187. *`hubs_using` counts the live hubs*: an archived or trashed hub uses nothing.
     `CountHubsUsingModules` counts per key what the live hubs store (true, false, and how many
     hubs), and Go resolves each of a stored true, a stored false and nothing through the layers
     above the hubs, so a lock above them counts as it decides for one hub: one statement for
     every module, whatever the number of hubs. The port is `settingrepo.HubCounts`, beside
     `Settings`, so its ten fakes stay as they are.
188. *`ListModules.Execute` keeps answering states*; `Rows` answers each module with its options
     and, at the workspace, `hubs_using`, from the one read of the layers. `setModule`'s answer
     carries neither (both are optional in `ModuleState`); a client reads them with `listModules`.
189. *`options_on` at a collection* names the options in use at the collection itself: an option
     not marked *collection* answers its hub's state there, one marked *collection* the
     collection's (application §3.2, step 6). A product off names none of its options.
190. *`previewModuleOptionReach` answers `ModuleReach`* (premise 61) with `option`,
     `collection_id` and `objects` (`kind`, `count`) added; `people` is the hub's - for a
     collection its hub's, for the workspace everyone's - while the option is in use at the place,
     and nothing where it is out of use; `rules` is not counted. *The hubs and collections
     reached* (contract §7.2) are not answered yet: a workspace's `ON` ↔ `AVAILABLE` changes no hub
     (pinning) and its `OFF` reaches every hub using the product, which `hubs_using` counts; the
     count lands with the question *Hide <option>* in S9, where its words are drawn.
191. *`CountOptionReach` is the port's method* (`settingrepo.OptionReach`); the adapter runs one
     statement per option that holds objects, and each row of P4 adds its own. The first is
     `CountOwnLevelReach`: at the workspace every own level not archived and every entry outside
     the trash at an own level; at a hub the hub's own levels and the entries in its collections
     at an own level in force there, the workspace's or the hub's. An option without a statement
     answers no objects.
192. *A collection named for an option chosen per hub* is refused `module.option_hub_only` by the
     preview, as by `setModuleOption`.
193. *The preview is asked as `listModuleOptions`*: STRUCTURE or READ_CONFIGURATION at the place,
     `workspace:read` (`security-performance.md`, the operations' table); a refusal is recorded
     under `module.option_reach_previewed` (application §7).
194. *`standard_set_test.go` asks with a permissive authoriser*: it proves the statements - the
     hold, the layers, the pins - against PostgreSQL through the registry; who may save the set is
     held by `StandardSet_test.go` and `ModuleOptions_test.go`.
195. *Types and forms joins without its collection mark until P8* (premise 63, choice 172): it is
     `module.workflows.types_forms`, in the standard set, chosen per hub for now; the mark, the
     collection's refusal of check 16 (types with a portal channel while the desk is on) and
     `collection_options_test.go` land together with P8's section.
196. *For the owner: an option marked collection on an operation above a collection* (premise 64).
     Proposal: such an option is judged at the collection where the operation declares an input
     that locates one - closed where the call names none, as decided -, and at the hub or the
     workspace where the operation declares no such input (§3.2 steps 4, 5 and 7); the
     architecture test names those operations instead of refusing them. Built so far: nothing, as
     the mark is not on (choice 195). The option that changes no rule otherwise is to take the
     entry-type definitions out of *Types and forms*' row, which changes the catalogue.
197. *`createWorkItem.entry_type` is asked in the use case* (premise 65): `requireTypesForms`
     (`work/EntryTypeGate.go`) after the collection is resolved, through `CreateWorkItem.Options`
     (the port `LadderOptions`, served by `Modules`), refused `module.option_off` at `/entry_type`
     as contract C-2 says; a system type's key is never asked, and without the port a type of an
     entry's own is refused. A hub with Workflows off now refuses such a type `module.off`, as
     its option's product is off - before, a hub could give an entry a type the workspace's
     Workflows defined while its own Workflows was off.
198. *The desk's need of Types and forms* (`Key.NeedsOptions`): `UnmetOption` names, after the
     options, a product on whose needed option is out of use, as a reference without an option,
     which `OptionRef.String` spells as the product's key (`needed_by: SERVICE_DESK`). Switching
     the desk on writes the option `ON` at each hub it is switched on in, over a stored `OFF`, and
     is refused `module.option_off` where the workspace or a level above does not allow it.
199. *`ModuleGate_test.go` holds each option to its row*: `optionRows` is application §3.1's last
     column for every option attached, held against the catalogue's descriptors both ways, and
     each operation is refused `module.option_off` through the gate where the option is not
     allowed. An option asked in the use case (own levels' `ChangeLevel`, a type of an entry's
     own) is proven by its use case's test.
200. *`CountOptionReach` for Types and forms* is `CountTypesFormsReach`: the types of the place's
     own not archived (at a hub, the hub's own) and the entries outside the trash of a type of the
     workspace's own or the hub's in the hub's collections, `types` and `entries`; the entries by
     `wi_entry_type_idx` over the plain column, so no COALESCE and no function stands in the
     condition.
201. *Planning's four options are off until added*: a hub with Planning on that stores nothing
     leaves Releases, Baselines, Estimates and Sprints out (§3.2 step 5); 0460 keeps every place
     that had Planning before. The e2e walks answer from a stub, so no walk changes. The unit tests
     that took Planning for a product without options take Posts and Insight.
202. *`baseline_id` in the object map* (premise 67): resolved to the baseline's plan, a hub or a
     collection, so comparing and deleting a baseline is judged where it was taken; the module's
     own judgement of the two moves there as well.
203. *Estimates on `readEstimatesVsActuals.plan_id`* (premise 66): a `usecase.Field.Option`, so
     the read needs Planning on and Estimates in use at the plan (`module.off` or
     `module.option_off` at `/plan_id`). Before, a hub with Time and without Planning could read
     its actuals against estimates only Planning writes. `optionRows` holds such a field as
     `Operation.field`, invoked with the field present.
204. *What each reach statement counts*: Releases `releases` and the `entries` outside the trash
     in them; Baselines `baselines` of the hub's plan and its collections' (a tolerance is a
     setting, kept, not counted); Estimates `estimates` of entries outside the trash; Sprints
     `sprints` and the `entries` in them now; Whiteboards' Comments `comments` not deleted on
     boards outside the trash. Each by `tenant_id = current_tenant_id()` and plain columns.
205. *The workspace-wide operations of a per-hub option* (`ListMyRunningSprints`, the workspace's
     tolerance, `ListSlaPolicies`, `DeleteSlaPolicy`, `ReportSla`, `ReadMyDeadlinesKept`) are
     judged at the workspace: the option allowed there (§3.2 step 7).
206. *`ChangeWhiteboardComment` and `DeleteWhiteboardComment` are judged at the board's hub*: the
     object map gains `comment_id` for Whiteboards' operations alone (`GateObjectKey`,
     `WHITEBOARD.comment_id`), resolved through the comment's board to its hub, so a hub that
     leaves Comments out refuses them `module.option_off`. A page comment, named by the same field,
     is not looked up as a board's; `GateFields` answers per module, and the architecture tests ask
     it so (`TestTheGateLocatesAModulesOwnObjectForItsOperationsOnly`).
207. *Sprints needs Estimates* (`Option.Needs`), so `module.needed` refuses Sprints in use without
     Estimates, as `UnmetOption` decides for every option.
208. *Estimates and Sprints are chosen per hub until P8* (choice 195): the collection mark, and
     `AddSprintEntries` asking the option per distinct collection (§3.2), come with it.
209. *What Promises' reach counts* (`CountPromisesReach`): `policies`, every SLA policy at the
     workspace and the hub's own at a hub, and `entries`, those outside the trash with a goal armed,
     each once, at a hub those in its collections. A workspace's policy measuring a hub's entries
     is counted at the workspace only.
210. *Reply templates' reach at a hub counts the workspace's templates*
     (`CountReplyTemplatesReach`): no hub has templates of its own, and leaving the option out at
     a hub takes all of them from its desk. Another workspace naming the hub counts its own.
211. *For the owner: the satisfaction question by mail and its link are not gated.* Satisfaction
     gates `RateMyRequest`, the one operation application §3.1 names; `SatisfactionQuestions`
     (the resolution's mail to a requester without an account) and `AnswerSatisfactionLink` are
     not registry operations, so a hub that leaves Satisfaction out still mails the question and
     records a score given by its link. Proposal: both ask the option at the entry's hub (the port
     `Modules.RequireOption`), as premise 57 does for the alert intake, test first.
212. *What Satisfaction's reach counts* (`CountSatisfactionReach`): `ratings` of entries outside
     the trash, at a hub those in its collections.
213. *For the owner: Public forms* (premise 70). Proposal: the flag option
     `{ServiceDesk, "public_forms", FlagKey: servicedesk.PublicFormsKey}` gates
     `CreatePublicForm`, `ReadPublicForm` and `DeletePublicForm`, judged at the collection's hub;
     the two policy operations carry no `Option`, being the flag's own reading and writing; the
     flag gains the hub with STRUCTURE, a hub only narrowing (`MayTighten` from the hub: false
     always, true only where the layers above resolve true), and `resolveFlag` answers false where
     a layer above the hub resolves false whatever the hub stores - the same for
     `knowledge.public_links` and `goals.public_roadmaps`. `Option.Definition()` answers a flag's
     own definition (choice 184), and the gate's read adds the flag's key (choice 178) only for an
     operation whose option is a flag, so the other gated calls keep their one prefix read. Built
     in `d0236cf32` and `d2ae79187` (choices 215-220); still open for the owner to overrule.
214. *An object field of one module* (choice 206): `objectFields` names a module where the field's
     name is shared with another module's objects; its key in the object map is
     `GateObjectKey(module, field)`, read before the bare name, and `GateFields(module)` answers
     the fields that locate an operation of that module, which the architecture tests ask per
     descriptor.
215. *A flag that opens something to the world is `setting.PublicFlag`*: off by default; the
     installation and a plan set and lock it, the workspace switches it inside that
     (MANAGE_MEMBERS), a hub only narrows it (STRUCTURE; `MayTighten` from the hub, a hub's true
     admitted only over true). `servicedesk.PublicFormsDefinition` is it, and `Option.Definition()`
     answers it for every flag option, so `resolveFlag` and `optionResolution` resolve through
     `setting.Resolve`: a workspace off and a hub on resolves off. `TestAHubOnlyNarrowsAFlagOption`
     holds `knowledge.public_links` and `goals.public_roadmaps` to it as well; their own
     definitions gain the hub with their rows (P5, Goals), so no hub can store them before then.
216. *A flag option written through `setModuleOption`* asks MANAGE_MEMBERS at the workspace beside
     STRUCTURE, and refuses an agent or a call on someone's behalf at every level with
     `module.agent_decides_flag_not` (both locales), as the flags' policy operations do.
217. *The gate reads a flag's key only where it is asked*: `Modules.layers` reads the module area
     and each flag named, two statements more per flag - `flagsAsked` for a gated call whose
     option or field is a flag, `flagsOf` for the option reads, `ListModules` and
     `listContainerModules`. Every other gated call keeps its one prefix read.
218. *A public form answers nothing where its hub leaves Public forms out*: `PublicForms.allowed`
     resolves at the collection's hub for `open` and `CreatePublicForm`; the policy operations stay
     the workspace's, without `Option` (choice 213).
219. *What Public forms' reach counts* (`CountPublicFormsReach`): `forms`, the collections' public
     forms, at a hub those of its collections.
220. *The hub's document holds a flag option in its modules section*
     (`TestEveryHubAndCollectionSettingIsInTheHubsDocument` maps a flag option's key to `modules`),
     as it holds the other options until P8 writes `modules.options`.
221. *A requester's reads through an organisation are asked in the use case* (premises 71, 75):
     `Portal.Options` (the port `OptionsInUse`, served by `Modules.RequireOption`) asks Requester
     organisations at the collection's hub. Out of use, a colleague's request is not found, the
     caller's own list names no organisation and `scope=ORGANISATION` is refused
     `module.option_off` at `/scope`; without the port nothing is read through an organisation.
222. *The team's view of an organisation is not narrowed per hub*: `EntryRequester` naming the
     requester's organisation to the team and an SLA policy chosen for an organisation
     (`SLAClocks.choose`) stay as they are, as the next step's brief names only the requester's
     reads: the team already reads the requester's address, whose mail domain names the
     organisation, and a policy for organisations is defined by who holds STRUCTURE.
223. *What Requester organisations' reach counts* (`CountRequesterOrganisationsReach`):
     `organisations`, the workspace's, at the workspace and at a hub alike, as no hub has
     organisations of its own (as choice 210).
224. *Assets' objects are keyed per module*: `connector_id`, `run_id`, `hold_id`, `duplicate_id`
     and `campaign_id` enter the object map as `GateObjectKey(ASSETS, field)` (choice 214), since
     `run_id` and `hold_id` name other modules' objects; the five operations premise 75 names are
     then judged at their object's hub and lose `JudgedAtWorkspace`.
225. *For the owner: Discovery outside the registry* (premise 78). Proposal: `RunScheduled` and
     `DeliverInventory` ask Discovery at the connector's hub (the port `Modules.RequireOption`) and
     skip or refuse where it is out of use, test first, with the alert intake in P6. Not built.
226. *Attestation's campaigns are judged at their hub* (premise 79, choice 224): `campaign_id`
     enters the object map as `GateObjectKey(ASSETS, "campaign_id")`, resolved through
     `FindCampaign`, so `ReadCiCampaign`, `RemindCiCampaign` and `CloseCiCampaign` lose
     `JudgedAtWorkspace`; `ConfirmCi` is in the row, as application §3.1 counts seven, at its
     object's hub. What its reach counts (`CountAttestationReach`): `campaigns` and of them `open`,
     at a hub the hub's.
227. *What the register's reach counts* (`CountRegisterReach`): `records`, at a hub the hub's. The
     sync's streams and the search's tag (premise 80) wait for P9, which brings the options to the
     change record and the replica; nothing is built there now.
228. *Software's aliases are the workspace's*: the three alias operations keep
     `JudgedAtWorkspace` (the option allowed there), `ListSoftwareProducts` is judged at its hub.
     What its reach counts (`CountSoftwareReach`): `aliases`, the workspace's at the workspace and
     at a hub alike, as choice 210 does.
229. *Timesheets are judged at the workspace* (premise 76): the seven operations keep
     `JudgedAtWorkspace`, and the object map gains no `timesheet_id`. What its reach counts
     (`CountTimesheetsReach`): `timesheets`, the workspace's at both levels.
230. *For the owner: a week handed in when Timesheets leaves use* (premise 81). Proposal: kept as
     built - the week's records stay as handed in until the option is in use again and the week is
     decided or taken back; no record changes and nothing is deleted. The other reading, lifting
     the lock while the option is out of use, would let an approved week's records change.
231. *Capacity's operations*: the seven over a person's capacity and absences keep
     `JudgedAtWorkspace`, `ReadWorkload` is judged at its plan. What its reach counts
     (`CountCapacityReach`): `capacities` and `absences`, the workspace's at both levels.
232. *Rates and budgets*: the billing rates and budgets are judged at their plan, the cost rates at
     the workspace; `ExportTimeRecords.costs` carries the option as a field (premise 82), since the
     export answers a person's rate with it, and a field is asked only where present: the web app
     sends `costs` only when true (`exportBody`), so no export asked without costs is refused. What
     its reach counts (`CountRatesBudgetsReach`): `cost_rates` at the workspace, `billing_rates` and
     `budgets` of the plans, at a hub the hub's and its collections'. A portfolio's budget through
     `Steward.Budgets` (premise 82) is not narrowed yet: the bare handler would need the gate's
     wrap in the composition root with a wiring test, named under *Not done*.
233. *Portfolios are judged at the workspace* (premise 75): the eight operations keep
     `JudgedAtWorkspace`, the option allowed there; it is in the standard set (●), so a workspace
     storing nothing keeps its portfolios. What its reach counts (`CountPortfoliosReach`):
     `portfolios`, the workspace's at both levels. The public read (premise 83) is asked with
     *Public roadmaps*' row.
234. *Public roadmaps is `setting.PublicFlag`* (choice 215): the hub joins its levels, so a hub
     may store false; its operations and the public read stay the workspace's
     (`JudgedAtWorkspace`), as a portfolio spans hubs, so a hub's false narrows nothing they
     answer today. The policy's read and write carry no `Option` (choice 213).
235. *The public read asks Portfolios through `OptionsInUse`*: `goal.ModuleStates` (`On`) served
     only `ReadPublicRoadmap`, and becomes `OptionsInUse`; `RequireOption(Portfolios)` at the
     workspace answers Goals off as well (`module.off`), and any refusal answers
     `portfolios.link_not_found`, as an unknown token does (T-21).
236. *What Public roadmaps' reach counts* (`CountPublicRoadmapsReach`): `links`, the workspace's
     roadmap links at both levels; a portfolio without a link counts nothing.
237. *The catalogue's table test* (choice 172): `catalogueRows` is application §3.1 row by row; a
     row that joins with P5 or P6 is named so and must be absent until then, and the collection
     marks of *Types and forms*, *Estimates* and *Sprints* wait for P8 (choice 195). 0460's list
     is held to the rows that are no flag, but for *Help articles* and *Every act approved*,
     which 0460 writes by rules of their own.
238. *Satisfaction by mail* (choice 211's proposal, built): the option is asked at the entry's
     collection's hub as the system; where it is out of use no question is mailed (done, not
     failed) and a link answers `satisfaction.link_not_found`, recording no score and staying
     unspent, so it rates once the hub uses the option again within the link's life. Without the
     port neither runs. Choice 211 stays open for the owner to overrule.
239. *Discovery outside the registry* (choice 225's proposal, built): out of use at the
     connector's hub, a scheduled pull pulls and records nothing and is owed again one period
     later, so the job keeps its duty; a pushed inventory is refused `cmdb.intake_not_found`,
     writing nothing, not even the connector's last outcome. Without the port neither runs.
     *For the owner:* whether a refused post should leave a failed run on the connector for its
     administrator, as a refused run-as does; the safer, built reading writes nothing while the
     option is out of use. Choice 225 stays open to overrule.
240. *A portfolio's budget through the gate* (choice 232): `portfolioBudgets` hands the steward
     `ReadBudget` wrapped by the module gate alone (not the entitlement gate or the observer, which
     the outer `ReadPortfolio` passes), so a project whose hub leaves Rates and budgets out shows
     no budget or burn; one `moduleGate` serves the registry and the steward.
241. *The roadmap's bars stay bare*: `Steward.Schedules` (`ReadPlanSchedule`, Planning's core,
     no option) is not wrapped by this row, so a project whose hub has Planning off still draws
     its bars (premise 82); named under *Not done*.
242. *The Wiki's inputs of a note*: `CreatePage.parent_id`, `.template`, `.template_id`,
     `.with_subpages`, `.subpages`, `UpdatePage.template`, `.cover`, `MovePage.parent_id` and
     `ListPages.templates`; beyond contract §7.3's list the template mark and `with_subpages`, as
     page templates are the Wiki's core. A present `parent_id`, even empty, is refused with the
     Wiki off, so a client then sends none (S6).
243. *A field naming a product alone* (`OptionRef{Module}`): the registry admits it for a known
     product, and the gate refuses it `module.off` at its path where the product is off, as a
     module and not as an option.
244. *The flat list*: `ListHubPages`' `flat` leaves out templates and language variants, the use
     case clears each parent and keeps the tree's order; the Wiki is asked at the hub as the
     system, and without the port the list is flat.
245. *The portal without Translations*: asked as the system, as choice 238; without the port the
     page itself. A suggestion only the variant's words found is dropped: a second, plain search
     runs only where a hub leaves the option out.
246. *`PageReach` asks nothing*: its `Modules` and the interface `ModulesOn` are removed, unused.
     Its test reads the reach with the Wiki off everywhere.
247. *What Comments' reach counts* (`CountPageCommentsReach`): `comments`, those not taken back on
     pages outside the trash, and `open`, the threads among them unresolved.
248. *The Drafts row, proposed* (premises 92, 93; not built): the option carries a hub-alone flag
     definition equal to `knowledge.DraftsDefinition` (held so by a test), so a stored true stays
     in force; `ReadSpaceDrafts` and `SetSpaceDrafts` carry no option, as choice 213 does for a
     policy; `PublishPage`, `DiscardPageDraft` and `VerifyPage` carry it, and the review reminders
     ask it through `OptionsInUse` when their timer fires.
249. *A hub leaves Drafts and verification only once no draft waits* (premise 95):
     `Modules.Drafts` (the port `PendingDrafts`, served by the page draft repository) counts the
     drafts as `SetSpaceDrafts` does, published pages' alone; `OFF` or `INHERIT` at a hub with any
     waiting is refused `pages.drafts_pending`, and without the port `pages.drafts_unavailable`.
250. *Drafts and verification, built as choice 248*: `Option.HubAlone` makes a flag option's entry
     `setting.HubFlag` (the hub alone, `MayReplace`, false by default); the workspace never stores
     it (`setting.Check` refuses the level). A review falling due tells its owner only where the
     page's hub uses the option, asked as the system; a leg not yet due is armed again whatever
     the option, and without the port nobody is told. An agent never switches it through
     `setModuleOption`, as every flag option (choice 216). Its name is the setting's,
     `app.instance.setting.knowledge.drafts`, now "Drafts and verification".
251. *For the owner: verification in a hub without drafts* (premise 94). Built as application §3.1
     states: out of use, `VerifyPage` is refused `module.option_off` and no reminder is sent; a
     page keeps its date and owner, nothing is deleted. Proposal: verification becomes the Wiki's
     core (a page known to be right is document control, not publishing), so no hub loses it, and
     the option is *Drafts* alone.
252. *What Drafts and verification's reach counts* (`CountDraftsReach`): `drafts`, those waiting
     on pages outside the trash, a page never published among them, and `verified`, the pages
     outside the trash with a verification.
253. *Sharing outside is `setting.PublicFlag`* (choice 215): the hub joins its levels, so a value
     stored above stays in force and a hub may only narrow it; the two link operations are judged
     at the page's hub, the policy's read and write carry no `Option` (choice 213), and the public
     read asks it as the link's maker at the page's hub, any refusal answering
     `pages.link_not_found` (T-21). `PublicLinking.Modules` becomes `OptionsInUse`. Its name is the
     setting's, `app.instance.setting.knowledge.public_links`, now "Sharing outside". The hub's
     pages screen (`PLACE.knowledge`) draws drafts alone, so the flag at a hub has no screen until
     S9.
254. *What Sharing outside's reach counts* (`CountPublicLinksReach`): `links`, the public links of
     pages outside the trash.
255. *Help articles at the service's hub, and its need held by the gate* (premise 98): the six
     operations are judged where `collection_id` places them, which the gate reads before
     `page_id`, so publishing a page of another hub is judged at the service's hub. `optionIn`
     refuses an option resolved in use `module.off` naming a product it needs that is off at the
     place; *Help articles* is the one such option. Its German name is "Hilfeartikel".
256. *The approval use cases stay in the desk's files* (premise 99): `approvalDescriptor`
     (`servicedesk/Desk.go`) gives the six descriptors `WORKFLOWS` and the option where they
     are; the move to `workflow/` changes no behaviour and is left to a tidy pass, for the
     reviewer.
257. *Approvals joins without its collection mark until P8* (choice 195): chosen per hub.
     `DecideApproval` and `ReadEntryApprovals` are judged at the entry's hub (`approval_id`,
     `item_id`), `ListMyApprovals` and the three delegation operations at the workspace, where an
     option is in use while it is allowed (§3.2 step 7). `TakeStep.Options` (the port
     `LadderOptions`, served by `Modules`) is asked at the entry's collection and its hub; a step
     taken by its decision (`TakenByApproval`) is not asked again. Its German name is "Freigaben",
     the word the designer and the trail already use.
258. *The designer refuses every step approval it writes out of use*: `CreateWorkflow` and
     `SaveWorkflowDraft` ask `Desk.Options` at the workflow's hub, or the workspace for its own,
     and refuse at `/shape/steps/<i>/approval`; without the port they refuse. A copy
     (`CopyWorkflowHere`) and publishing a draft saved before are not asked: such a step is still
     never taken, as `TakeStep` refuses it. A hub that left Approvals out edits a workflow with an
     approval only by taking the approval out.
259. *Reminders of an approval waiting where Approvals went out of use* are not asked:
     `ApprovalReminders.go` keeps its timers and reminds approvers who can no longer decide
     (`DecideApproval` refused). Proposal: as the drafts' review reminder (choice 250), a reminder
     falling due asks the option at the entry's hub as the system and tells nobody where it is out
     of use. Built: `c392d211a`, as choice 267 states.
260. *What Help articles' reach counts* (`CountHelpArticlesReach`): `articles`, the publications
     of pages outside the trash, and `ratings`, theirs; at a hub those published to its services,
     wherever the page lives.
261. *What Approvals' reach counts* (`CountApprovalsReach`): `approvals`, those of entries outside
     the trash, and `pending`, those still waiting; at a hub those of entries in its collections.
262. *For the owner: Every act approved keeps NEVER refused*. Application §3.6 holds every non-read
     act "whatever the policy says"; read literally, a write the policy sets `NEVER` would wait for
     a person who could then apply what the policy forbids. Built as G11 does for a shipped agent:
     the option turns `ALLOW` and `NOTIFY` into `APPROVAL`, and `NEVER` stays refused. Proposal:
     keep it; open to overrule.
263. *An act of the workspace uses the standard set*: the gate judges an operation of the
     workspace by what is allowed there (`ResolveOption` without a hub layer), which would hold
     every workspace act of an agent where 0460 wrote `AVAILABLE`, against the concept's
     criterion 13 (agents keep their policy). `ModuleGate.OptionAtPlace` judges an act of the
     workspace as a hub storing nothing would: in use only where the option is in the workspace's
     standard set.
264. *An act's place is its input, read as the gate reads it* (`ModuleGate.OptionAtPlace`, the agent
     desk's `Products`): its hub, its entry's collection or its object's container. A place nobody
     can find holds the act, and so does a desk without the port: holding is the closed side.
     A shipped agent's job start (`MayStart`) asks nothing, as G11 holds its writes already.
265. *Every act approved and Sessions hold no objects*: neither gets a `CountOptionReach` statement
     (the reach answers none), and neither a row in `optionRows`, since no operation carries either;
     the architecture test names both as asked elsewhere.
266. *The goals widget asks Goals at the dashboard's place* through `Steward.Products`
     (`RequireOption` with Goals alone, so a product off answers `module.off`); where Goals is off
     its goals are not read, and the widget's row carries `module.off` while the others draw. With
     nothing to ask it is off.
267. *A reminder asks Approvals at the entry's collection and its hub*, as `TakeStep` does, rather
     than at the hub alone as choice 259's proposal said; until the option has its collection mark
     (choice 257) both read the same. An entry or a collection gone, or no port, reminds nobody.
268. *Business calendars keep their token scopes* (`items:read`, `workspace:manage`): §3.5 changes
     the product, not the scopes, and neither scope is the desk's own.
269. *Two tests asserting the old behaviour are rewritten*, as the behaviour changed on purpose:
     `TestOnlyTheServiceDeskAndPostsNeedAnotherModule` and `TestPostsSwitchKnowledgeOnAndKeepItOn`
     become `TestOnlyTheServiceDeskNeedsAnotherModule` and
     `TestPostsSwitchOnAloneAndLeaveTheWikiFree`; `ExportTimeRecords` leaves
     `TestEveryTimeUseCaseIsInTheTimeModule`'s list. The desk's need of Workflows keeps its own
     tests.
270. *Names of the two options*: "Every act approved" / "Jede Handlung freigegeben" and "Sessions -
     votes and a timer" / "Sitzungen - Abstimmungen und ein Timer", the specification's names.
271. *The realtime door asks the product before the permission*, as the module gate runs before a
     handler's own check; `Compact` is refused with `Append`. `Since` asks no product: a
     connection open while Whiteboards is switched off reads on until it reconnects, and no
     update can land meanwhile.
272. *Without the port a product's document is refused* (`module.off`), as `discoveryAt` refuses
     without its port; a note's document asks nothing.
273. *A post's live document asks no product* (for the owner): §6 names whiteboards alone and a
     post is a page of the base's notes. `ReadPost` and the other post operations ask Posts at
     the post's hub, so with Posts off there the post's words stay open through its live
     document. Proposal: the page `Locator` names `POSTS` where the page is a post (it reads the
     post already, `hidePosts`), one more realtime test; built is the specification's reading.
274. *A refused alert answers `cmdb.intake_not_found`*, as a refused inventory does (choice 225):
     a sender learns nothing of the hub's products. The question comes after the intake is
     trusted and before the body is read; a signed delivery's digest is recorded before it, as
     replay protection, which is no alert.
275. *`ModuleState.bundle` is the latest applied use that switches the product `ON`*, by its
     applied time, answered only while the product is on at the place read; at the workspace it
     reads the workspace's uses. A switch `OFF` or `INHERIT` in a use names nothing.
276. *`add_only` works per attribute*: an attribute the place has with another value goes back to
     the place's own and its block is answered `KEPT` (`base` null, `ours` the place's block,
     `theirs` the template's); an attribute the place lacks is added; a removal is left out and
     answered `KEPT` with `removed: true`; a product switched `ON` stays, since the place lacks it
     (concept §7.8, "adds only what is missing"), and a switch to `OFF` or `INHERIT` is `KEPT`.
277. *`adds` names whole blocks*, the plan's `ADD` changes, on every template plan, with or
     without `add_only`; an attribute added to a block the place has is a `CHANGE` in `changes`.

## Reviews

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
