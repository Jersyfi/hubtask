# Levels — the domain and the application layer

The domain types, the use cases, the products and options with their gate, the base functions of
every object and the findings fixed on the branch, for the workers of the server stages S1 to S4
([`build.md`](./build.md)). Read at `8212b2061` (2026-11-25); statements about today cite the file
and line. The operations are in [`contract.md`](./contract.md), the queries in
[`data.md`](./data.md), the authorisation and leakage in
[`security-performance.md`](./security-performance.md).

## 0. Premises that do not hold as the concept states them

Each was corrected in the concept on 2026-11-25 and is named under *Premises* in the pull
request.

| # | The concept says | The code says | What the build does |
|---|---|---|---|
| P-A | `part_of` is a system link type, no migration (§10.1) | `entry_link.own_type` is a generated column over the six system keys with a reference on it (`db/schema.sql:1992-1994, 2009-2010`) | a column `work_item.part_of_id` ([`data.md`](./data.md) §4.3); nothing a person sees changes |
| P-B | templates and imports call use cases, so the lock holds on every door (§10.4) | templates, the configuration document and the sync push call the registry (`config/Desk.go:732, 756`; `config/TemplatePages.go:136`; `sync/PushChanges.go:486-491`; `planning/Import.go:108`); **the file import does not**: `importer.Runner` writes through the restore's applier in MERGE mode (`core/application/service/importer/Runner.go:29-35`); only `ImportEntries` passes the gate (`importer/ImportEntries.go:304-306`) | §5 |
| P-C | the gate judges at the place the input names (§7.6) | `ModuleGate.hubOf` resolves `hub_id`, `collection_id`, `container_id`, `plan_id`, `item_id`, `entry_id` (`setting/Modules.go:801-808`) and the object map `page_id`, `source_page_id`, `whiteboard_id`, `ci_id`, `goal_id` (`cmd/server/main.go:6200-6222`); anything else, and every lookup error, is judged at the workspace (`Modules.go:811-858`) | §3.2; a sprint, release or dashboard operation is held at its hub |
| P-D | approvals sit in the desk and move (§7.5) | an approval is opened inside `TakeStep`, a Workflows use case, without a desk check (`work/TakeStep.go:124-133, 320`); deciding it is a desk use case (`servicedesk/Desk.go:146-148`; `Approvals.go:29-34`) | `TakeStep` checks the option *Approvals* where the step carries one (§3.4) |
| P-E | "level" is one new word | the code has three: the structure rung `work.Level{Type, Name, DoneName}` (`StructureSettings.go:153-160`), the board's L0/L1/L2 (`SwitchBoard.go:60, 102`; codes `board.level_unknown`, `board.level_unchanged`), `EntryType.Level` as the shape (`EntryType.go:405-419`) | the names of §1.1 |
| P-F | business calendars are written under `MANAGE_SETTINGS` (§10.3) | no such permission (`core/domain/service/Authorization.go:27-62`) | STRUCTURE at the workspace or the hub (§3.5) |

Other places found: the capability topology is built in six places, each with its own
`hierarchy()` — `work/CreateWorkItem.go:767-776`, `work/MoveWorkItem.go:790-799`,
`work/DuplicateWorkItem.go:1137-1146`, `work/InstantiateTemplate.go:184`, `work/Items.go:172` — and
`IsRoot` is called in `suggestion/Template.go:149, 228`, `work/Template.go:178` and
`infrastructure/importer/IssueTracker.go`. 18 application and infrastructure files name
`work.ItemTask` outside tests, among them the portal and the public forms
(`servicedesk/Portal.go:548`; `PublicForms.go:661`) and the suggestion maker
(`suggestion/MakeEntries.go:242`).

## 1. Domain

### 1.1 Names

| Word | Go | Contract | Why |
|---|---|---|---|
| a level (the workspace's row) | `work.LevelDefinition`, new file `core/domain/model/work/Level.go` | `Level`, `/levels` | the existing `work.Level` stays the rung of a ladder (decided) |
| a rung of a ladder | `work.Level`, widened with `Key`, `Children []string`, `Standalone bool`, `Nests int`, `Board bool` | `LadderLevel` | the setting `levels` is the ladder (concept §4.2) |
| a ladder | `work.Ladder`: the resolved rungs plus the workspace's definitions and rank | `ladder[]` | |
| a shape | `work.ItemType`, unchanged, documented as the shape | `ItemType` | concept §4.1 |
| the board's level | `Level.Board` | `board` | never "board level" in code: L0/L1/L2 own that phrase (`SwitchBoard.go:60`); the code stays `structure.board_level_invalid` |
| a product | `module.Key` | `Module` | the keys stay (`Module.go:26-35`) |
| an option | `module.Option` | `ModuleOption` | |

### 1.2 Types, invariants and their table tests

| # | File | Adds or changes | Invariants | Table tests |
|---|---|---|---|---|
| D-1 | `core/domain/model/work/Level.go` (new) | `LevelDefinition{ID, TenantID, HubID, Key, Name, PluralName, Translations, Icon, Shape ItemType, Rank string, Children []string, Standalone, Nests int, Board, ArchivedAt, Version}`; `NewLevelDefinition`, `Changed`, `SystemLevels()` (keys `task`, `work_package`, `activity`, no row) | key pattern `^[a-z][a-z0-9_]{0,49}$` (`levels.key_malformed`); system keys reserved (`levels.key_reserved`); name 1–60 characters, one line (`MaxLevelNameLength`, `StructureSettings.go:150`); icon pattern; `Board` only on shape `TASK`; no `Children` on shape `ACTIVITY`; `Nests` 0–11; a name is content (rule 10); `Rank` is a fractional order key | each refusal; a system level without a row reads its defaults; the three system rows `SystemLevels()` gives the first `CreateLevel` to write |
| D-2 | same | `RankOrder`: levels ordered by rank key; `Insert(at)` and `Move(key, to)` give the moving level a key between its new neighbours' (`service.OrderKeyBetween`, `core/domain/service/Ordering.go:52`) and change no other; `Above(a, b) bool`; `Position(key, readable)` counts only the levels the reader may read | L-2 over the rank: no `TASK` level below a `WORK_PACKAGE` level, no `WORK_PACKAGE` below an `ACTIVITY` (`levels.shape_order`); a system level moves only within its shape's group (`levels.system_rank`); ≤ 30 levels not archived (`levels.workspace_full`; an archived level does not count) and ≤ the installation's bound (`levels.bound`); ≤ 10 own levels a hub (`levels.hub_full`) | insert above, between, below writes one key; shape order refused; the 31st refused, an archived one not counted; the 11th of a hub refused; a bound under 30; a position with a hub's level the reader cannot read left out |
| D-3 | `StructureSettings.go` | `Level` widened; `validateLevels` (`StructureSettings.go:745-790`) checks L-1, L-2, L-4 to L-6 and the rank instead of "closed under the profile" | 1 ≤ rungs ≤ 8 (`levels.ladder_too_long`); exactly one `Board`, of shape `TASK` (`structure.board_level_invalid`); `Children` of equal or smaller shape, none under `ACTIVITY` (`levels.shape_order`); `Children` ranked below the level (`levels.rank_order`); at least one `Standalone`; a key once per ladder; rungs in rank order; an old value `{Type, Name}` without `Key` reads as the system level of `Type` | each refusal; old JSON reads unchanged; preset round trip |
| D-4 | `StructureSettings.go` | `Fields map[ItemType]LevelFields` keyed by level key; the keys `TASK`, `WORK_PACKAGE`, `ACTIVITY` read as the system levels' (71 call sites) | a level's capabilities ⊆ its shape's profile (P-07, narrowing only) | old lock keys resolve; a widening refused (`structure.widens`) |
| D-5 | `Presets.go:117-178` | *List* and *Tasks* `Views.Offered` = all five layouts, `Default` `LIST_COLLAPSED`; every preset names `Key`, `Board`, `Standalone` on its rungs; `ViewsUpgrade(old) (new, changed bool)` | *Flow* keeps `Default KANBAN`; `ViewsUpgrade` changes exactly the old *List* and *Tasks* values (array order counts) | preset values; `ViewsUpgrade` on the two old values, a reordered value, a custom value |
| D-6 | `core/domain/service/Hierarchy.go` | `NewHierarchy(ladder Ladder, profiles []CapabilityProfile)`; `Place(parent *WorkItem, level string, shape ItemType)`; `Move`; `DefaultLevel(parent *WorkItem, shape) (string, error)`; `IsRoot` replaced by `Standalone(level)`; `const MaxDepth = 12` | L-3 real depth `parent.Depth+1 ≤ 12` (`items.depth_exceeded`); L-4 (`items.parent_type_invalid`); L-5 (`items.parent_item_required`, `items.nesting_too_deep`, counted as consecutive same-level ancestors from `Path`); a level the ladder does not offer (`items.level_not_offered` on create, `items.level_hidden` kept on existing); `items.parent_has_part_of` where the entry carries `PartOf`; capabilities still from the profile; no switch over the three names (`Hierarchy.go:13-19`) | 4-level agile ladder; classic ladder with `nests`; skipping (activity under task, decision #1627); standalone `WORK_PACKAGE`; depth 12 allowed, 13 refused; nesting one deep and two deep; default with and without parent; an old client's `type=TASK` lands on the first standalone `TASK` level; `items.level_required` where none fits |
| D-7 | `Hierarchy.go` | `ChangeLevel(item WorkItem, to string, parent *WorkItem, childLevels []string, partOf *Level, partLevels []string)` | same shape only (`items.level_shape_differs`); the parent allows `to`; `to` allows every child's level (`items.level_refuses_children`); the standalone rule; the rank both ways: `to` ranks below the parent in another place and above every part naming the entry (`links.part_of_level`, decided) | each refusal; parent, children, type kept; a part's rank checked upwards and downwards |
| D-8 | `work/Item.go` | `WorkItem.Level string` (empty = the shape's system level); `WorkItem.PartOf shared.ID`; `EffectiveLevel()` | a change of `Type` empties `Level` | effective level of a legacy row |
| D-9 | `work/Board.go` | `Arrived`, `Place*` read the ladder's board level instead of `item.Type != ItemTask` (`Board.go:159-164`) | a column only on an entry of the board level; the CHECK `bucket_id IS NULL OR type='TASK'` still holds because L-6 forces `TASK` | a board level below the root; same-level children in the columns (L-6) |
| D-10 | `work/PartOf.go` (new) | `PartOfAllowed(child, parent WorkItem, rank RankOrder, chain []shared.ID, ended bool)`; `RankHolds(level string, partOf *Level, parts []string, rank RankOrder)` for every re-levelling path | parent's level ranks strictly higher (`links.part_of_level`); child has no tree parent (`links.part_of_has_parent`); different collections (`links.part_of_same_collection`); no loop in `chain`, which follows the tree parent and the parent in another place together, at most 30 steps, and a chain not `ended` by then counts as a loop (`links.cycle`); another parent already set (`links.cardinality`) | each refusal; a loop across three collections; a loop through a tree parent; a chain of 31 |
| D-11 | `work/Progress.go` (new) | `Progress{Done, Total int}`, `Combine(tree, parts Progress)` | pure; inputs are already filtered for the reader | sums; zero total |
| D-12 | `core/domain/event/Envelope.go` | `Cause.RolledUp()` keeps the first event's id and depth + 1; `MaxCausationDepth = 5` unchanged (`Envelope.go:13-16, 109-114`) | a roll-up over n ancestors stays at the first event's depth + 1; a rule reacting to it counts from there; `ABORTED_LOOP` unchanged (`automation.md` §2) | twelve ancestors complete with depth ≤ 1 plus the rule chain |
| D-13 | `core/domain/model/module/Module.go` | `Insight Key = "INSIGHT"`; `Option{Module Key; Key string; Standard bool; Collection bool; Needs []OptionRef; FlagKey setting.Key}`; `Options(Key) []Option`; `(Option).SettingKey()`; `(Option).Definition()` (`KindChoice`, `setting/Setting.go:72`, at instance, plan, workspace with `ON`, `AVAILABLE`, `OFF`; `ON`/`OFF` at hub and, where `Collection`, collection; `MayTighten` from the hub); the four flag options keep `KindFlag` and gain their levels | `Needs`: `SERVICE_DESK → WORKFLOWS + workflows.types_forms`; `POSTS` → none (today `POSTS → KNOWLEDGE`, `Module.go:102-110`); `planning.sprints → planning.estimates`; `knowledge.help_articles → SERVICE_DESK`; `goals.public_roadmaps → goals.portfolios`; `INSIGHT` → none; `NarrowsReplica` stays Goals only (`Module.go:97`) | the catalogue complete (§3.1); every key valid in the settings catalogue; definitions' levels; `Unmet` over options |
| D-14 | `module/Module.go` | `Resolve(option, levels) OptionState` (§3.2); `Set.RequireOption(Option)` → `module.option_off {module, option}` | an option needs its product on; a collection only narrows (`module.option_not_in_hub`) | the resolution table of §3.2, row by row |
| D-15 | `view/BoardDrop.go` (new) | `DropWrite(grouping, from, to, workingHours, today) (Change, error)` — the table of concept §7.4 | `OVERDUE`, `LATER`, `UNAVAILABLE` and unwritable fields → `board.drop_not_writable`; labels add the target, remove the source; *This week* = the week's last working day by the hub's own business calendar where the hub has one, else by the workspace's working hours (decided) | one row per grouping; the week's end on a holiday and on a weekend; a hub with a calendar of its own and one without |
| D-16 | `core/domain/model/view/Field.go` | `parent`, `parent_id`, `labels`, `due_bucket`, `SELECT`/`MULTI_SELECT` fields, `level`, `ancestor.<key>` groupable (`Field.go:240-243, 330-332` today not) | the level key validated against the workspace's levels and bound as a parameter (rule 9, T-06); a key no level has matches nothing; a malformed `ancestor.` key is `query.field_unknown` | parse and validate `ancestor.epic`; unknown key |

### 1.3 The roll-up

`CompletionWriter.rollUp` walks parent by parent and causes each step by the one before
(`work/CompleteWorkItem.go:340-395`, `because.CausedBy()`), so the sixth ancestor fails
`events.causation_too_deep` (`Envelope.go:109-114`). It keeps `first := because` and passes
`first.RolledUp()` to every `write`. Per step it reads the parent, the child completion count and
the collection and writes (`CompleteWorkItem.go:344-389`): up to 12 × 4 statements in the write
transaction, measured in S1 against SLO-3 (budget in [`data.md`](./data.md) §9).

## 2. Use cases

Columns: **Gate** = `Descriptor.Module` / `Descriptor.Option`; **Permission** =
`Descriptor.Permission` and place; **Audit** = the action in `docs/audit/event-matrix.md`
(generated); **Activity** = the verb of `core/domain/model/activity/Entry.go` or *exempt*;
**Event** = the domain event; **Sync** = the change record.

### 2.1 One hierarchy factory

`work.Ladders.For(ctx, collectionID) (service.Hierarchy, error)` replaces the six `hierarchy()`
copies of §0. It resolves the setting `levels` for the collection through the layers installation →
workspace → hub → collection, reads the workspace's `LevelDefinition`s, the rank and the capability
profiles, and caches per transaction only. Create, move, duplicate, template instantiation, the
item list, the suggestions, the importer's converters, the portal and the public forms (through
`CreateWorkItem`) and the board use it. One factory per collection (decided).

### 2.2 Levels and ladders

| Use case | Gate | Permission | Input → output | Refusals | Audit | Activity | Event | Sync |
|---|---|---|---|---|---|---|---|---|
| `ListLevels` (new) | — | any member (`AnyMember`, T-33); a hub's levels with READ at the hub | `hub_id?`, `include_archived`, cursor → levels in rank order, `rank` the position among the levels the reader may read; paged where archived ones are included | — | `level.read` when refused | exempt | — | `level` in the snapshot |
| `CreateLevel` (new) | `WORKFLOWS` + `workflows.own_levels` | STRUCTURE at the workspace, or at `hub_id` | key, names, translations, icon, shape, position, children, standalone, nests, board → level; the workspace's first also writes the three system rows (`InsertSystemLevels`) | the create codes of [`contract.md`](./contract.md) §2, `levels.hub_full` among them | `level.created` | exempt (configuration, as `workflow/EntryTypes.go:43-45`) | none | `level` |
| `ChangeLevel` (new) | as create; none for a system level's names, icon and position | as create | key, changes, expected version → level | the change codes of contract §2 | `level.changed` (`level.archived` when `archived` turns true) | exempt | none | `level` (a move in the rank writes only the moved level) |
| `PreviewLevelChange` (new, read) | as `ChangeLevel` | as create | key, changes → parents and ladders broken (`CountPartsBrokenByRank`, `ListLadders`, [`data.md`](./data.md) §8.2) | — | `level.read` when refused | exempt | — | — |
| `DeleteLevel` (new) | as create | as create | key | `levels.in_use` (an entry, a type, a ladder or a saved view names it — `LevelInUse`), `levels.system_not_deletable` | `level.deleted` | exempt | none | `level` DELETE |
| `SetWorkspaceStructure`, `SetContainerStructure` (changed) | none for system levels and presets; `workflows.own_levels` in use at the place for a ladder naming an own level | STRUCTURE at the layer, as today | ladder (or the old members while only system levels) | contract §4 | existing structure actions | existing | — | `setting` |
| `PreviewStructure` (changed) | as above | as above | proposed ladder → per removed level entries and children; board leaving and entering | — | existing | exempt | — | — |
| `ApplyLadderChange` (inside the structure write; *Hide* or *Move to*; the board level) | as above | STRUCTURE | `removed_levels`, new board level; *Move to* checks the rank of each moved entry's parts and parent in another place (`PartsRankCheck`) | `levels.move_refuses_children`, `links.part_of_level`, `structure.board_level_invalid` | `structure.ladder_applied` | `item.level_changed` per moved entry, batched | `item.updated` with `change_set.level` or `change_set.bucket_id` per entry | `work_item` |

Every write of a level takes the workspace's vocabulary lock first ([`data.md`](./data.md) §4.1).
Writes that an older binary cannot read wait for the release gate: a level of the workspace's own,
a `TASK` level under a `TASK` level, a standalone `WORK_PACKAGE` level, a parent in another place,
and a flag option at a level it gains (`levels.release_incomplete`, [`data.md`](./data.md) §7). A
new installation has the gate open from its first start; an existing one opens it with the
following release. Until then the template gallery offers each reworked template's previous
version ([`data.md`](./data.md) §7).

**A move of a collection carrying a hub's own level** to another hub (`MoveContainer`) is refused
`levels.hub_bound` where an entry of the collection or its ladder names a level of the old hub's
own (decided): that level does not exist in the target hub.

**The board level changes in two steps** (decided). The structure write commits the ladder with the
board marked placing (`board_placing`, [`contract.md`](./contract.md) §4) and a job
`structure.board_placement`: over a cursor in batches of 500, `ClearBoardColumns` on the old
level, then `PlaceUnplaced` or `PlaceByStatus` on the new one, each batch its own transaction,
retried on failure from the cursor; the last batch clears the mark. Until then the board shows the
new level's unplaced entries in *Without column*. A change that reaches at most 2 500 entries runs
the same batches inline in the request and answers with the mark already cleared, within SLO-3 —
measured in stage S1 (`board_level_change`); above that the request answers `202` with the job.

### 2.3 An entry's level

| Use case | Gate | Permission | Change | Refusals | Audit | Activity | Event | Sync |
|---|---|---|---|---|---|---|---|---|
| `CreateWorkItem` (changed) | — | as today | `level`, `part_of_id` optional; the default rule of concept §4.2 | contract §3.1 | `item.created` | as today | `item.created` + `level`, `part_of_id` | `work_item` + `level`, `part_of_id` |
| `MoveWorkItem` (changed) | — | as today | `target_level`; each descendant checked against the target ladder; a changed level checks the rank both ways (D-10 `RankHolds`) | contract §3.1 | as today | as today | `item.moved` + `from_level`, `to_level` | `work_item` |
| `DuplicateWorkItem`, `InstantiateTemplate`, `ApplyTemplate` (changed) | — | as today | a level per node, through the factory | as Place | as today | as today | + `level` | + `level` |
| `ChangeEntryLevel` (new) | — | WRITE_ITEMS on the entry's collection | level, expected version; the rank both ways (D-7, `PartsRankCheck`) | contract §3.3 | `item.level_changed` | `item.level_changed` (new verb) | `item.updated` with `change_set.level` | `work_item.level`; online only (decided) |
| `CompleteWorkItem` (changed) | — | as today | the roll-up of §1.3 | — | as today | the roll-up line `cause=rolled_up` (`CompleteWorkItem.go:498-500`) | `item.completed`, depth + 1 from the first | as today |

### 2.4 The parent in another place

| Use case | Gate | Permission | Refusals | Audit | Activity | Event | Sync |
|---|---|---|---|---|---|---|---|
| `SetEntryPartOf` (new) | — | WRITE_ITEMS on the child's collection and READ on the parent, one batch; an unreadable parent is `items.not_found` first | contract §3.4 | `item.part_of_set` | `item.part_of_set` on the child | `item.updated` with `change_set.part_of_id` | `work_item.part_of_id` |
| `ClearEntryPartOf` (new) | — | WRITE_ITEMS on the child's collection | — | `item.part_of_cleared` | `item.part_of_cleared` on the child | as above | as above |
| `ListEntryParts` (new, read) | — | READ on the parent; each part filtered by its collection | — | `item.read` when refused | exempt | — | — |
| `PurgeWorkItems` (changed; trash empty and retention) | — | as today | — | as today | `item.parent_removed` on every part (UC-WRK-48 check 4) | `item.updated` per part | `work_item` per part |

`SetEntryPartOf` locks the child (`SELECT … FOR UPDATE`), reads the parent and its `PartOfChain`
— tree parents and parents in other places together, at most 30 steps — under that lock, checks
D-10 and writes. **Every path that changes an entry's level** checks `links.part_of_level` both
ways through `RankHolds` (decided): `ChangeEntryLevel`, `MoveWorkItem` with `target_level`,
*Move to* of L-8 (`ApplyLadderChange`, `MoveLevelEntries` per batch), a bundle's `relevel`, the
import's re-levelling (§5) and a change of rank (`ChangeLevel`, refused
`levels.rank_breaks_parents`). Moving the parent to another collection or hub keeps the
column. Trashing the parent keeps it; the part reads the parent with `trashed: true`. A parent on a
hidden level keeps it and reads with `hidden: true`.

### 2.5 Progress and figures

Progress is computed at read (concept §4.4) by the read use cases that answer an entry or a group
head: `ReadWorkItem`, `ListWorkItems`, `QueryWorkItems`, `AggregateWorkItems`, `ListEntryParts`,
the sprint backlog and the roadmap. For a page of parents it runs `ChildProgress` and
`PartProgress` once ([`data.md`](./data.md) §8.2) and authorises in one batch, as
`goal/Progress.go:122-161` does. Rules (decided):

- archived and trashed children and parts are left out;
- a part counts only where the reader may read its collection;
- for a guest of one entry, tree children count only where that reader's list of children would
  show them: the item query's anchor rule (`Compiler.go:788-845`, `AnchorItem` /
  `AnchorCollections`); `ChildProgress` then takes the readable ids as a bound array;
- an unreadable parent answers `available: false` and no id, on the entry, in a group and in the
  sync record (decided; [`contract.md`](./contract.md) §3.1, §16);
- offline, a device counts what it holds and claims no completeness.

The sums and dates of concept §4.4 are `ItemQuery.rollup`, computed by `DescendantFigures` under
the same anchor rule (decided): a guest of one entry sums only what their list shows. They
aggregate at most 10 000 descendants per entry; above, the entry answers
`rollup_truncated: true` and the client says the figure covers the first 10 000 (decided).
`progress_reader_test.go` holds both.
The collection's figure keeps counting roots (`wi_figure_open_idx`).

### 2.6 Views and grouping

| Use case | Gate | Permission | Change | Refusals |
|---|---|---|---|---|
| `ListWorkItems`, `QueryWorkItems`, `AggregateWorkItems`, `ExportItems`, `ExportView` | — | READ | `level` and `level:`; `parent`, `parent_id`, `ancestor.<key>`, `labels`, `due_bucket`, choice fields groupable; group heads with progress; `with_ancestors`; `rollup`; `MaxGroups` and `groups_cursor`; a list loads a chosen level instead of roots (`Compiler.go:791-796`); CSV writes the level's name column from the ladder (UC-WRK-47 check 7) | contract §5 |
| `CreateSavedView`, `UpdateSavedView` | — | own view: any member; `SCOPE`: STRUCTURE (`SavedView.go:509-514`) | a `level` leaf; a saved view keeps any layout, as today; `structure.views.offered` governs only what the view bar's ＋ offers (decided) | no new code |
| `ReadSprintBacklog` (changed) | `PLANNING` + `planning.sprints` | READ | the board's level grouped by parent (`planning/Sprints.go:1290-1298`) | — |
| `ReadPortfolioRoadmap`, the roadmap (changed) | `GOALS` + `goals.portfolios` | READ | a chosen level instead of "no parent" (`goal/Roadmap.go:140-163`) | — |

A parent the reader cannot read is never a group of its own: its entries stand in one group with
key `UNAVAILABLE`, no id and no head, last before *Without <level>* (decided).

### 2.7 A board beside a list

| Use case | Gate | Permission | Change | Audit |
|---|---|---|---|---|
| `DropItemOnGroup` (new) | — (each inner use case keeps its own) | READ on the entry; then the inner use case's own | D-15 decides the change; dispatched through `registry.Invoke` to `CompleteWorkItem`, `ReopenWorkItem`, `AssignWorkItem`, `UnassignWorkItem`, `AddLabel` and `RemoveLabel`, `SetDueDate`, `ClearDueDate`, `SetCustomField`, `MoveWorkItem`, `SetEntryPartOf`, `ClearEntryPartOf`, `SetItemEntryType`; the label pair in one transaction | `item.group_drop` when refused; the inner use case audits the write |
| `AddColumns` (new, out of `SwitchBoard`) | — | STRUCTURE at the collection | makes columns on a list, places entries by completion or status (`PlaceUnplaced`, `PlaceByStatus`); never touches views | `board.columns_added` |
| `RemoveColumns` (new, the L1→L0 path of `SwitchBoard`) | — | STRUCTURE | clears `bucket_id`, keeps completion and status; views stay | `board.columns_removed` |
| `SwitchBoard` (kept, deprecated) | — | STRUCTURE | L0↔L1 maps to `AddColumns` / `RemoveColumns`; it sets no layout (it never did on the server: `SwitchBoard.go:164-168` read the board's level and place the entries, premise 52) | as today |

### 2.8 A note and an entry; the seed

| Use case | Gate | Permission | Change | Audit |
|---|---|---|---|---|
| `ProvisionWorkspace` (`admin/Provision.go:425-479`) | — | system | one note in the seeded hub, title and body from locale codes `app.notes.seed_title`, `app.notes.seed_body` | `workspace.provisioned`, `page.created` |
| `MakeEntryFromNote` (new) | — | READ on the note's hub; the create's own check at the collection | an entry with the note's title and its text as description; references both ways (`entry_reference`, `page_reference`); the note stays | `item.created` |
| `WriteNoteAboutEntry` (new) | — | READ on the entry; WRITE_ITEMS on the hub | a note whose first line references the entry; the entry lists it among its backlinks | `page.created` |
| `FileJumbleEntryAsNote` (new) | — | the jumble's owner rule; WRITE_ITEMS on the hub | a captured line becomes a note; `JumbleEntry.target_page_id` | `page.created`, `jumble.filed`; event `jumble.entry.filed.v1` |

### 2.9 Bundles

| Use case | Gate | Permission | Change | Audit |
|---|---|---|---|---|
| `PlanConfigTemplate` (changed) | — | as today | `add_only`; `relevel`; `adds` | as today |
| `ApplyConfig` (changed) | — | STRUCTURE at the hub | each part invokes its own use case (`SetModule`, `SetModuleOption`, `CreateLevel`, the structure write); a locked part refuses with its own code; records `config_hub_template_use` (`schema.sql:7647-7657`) | `config.applied` |

There is no act that takes a bundle off (concept §7.8). `ModuleState.bundle` reads the template that
switched a product on from `config_hub_template_use` (`schema.sql:7647-7657`); a hub's
*Settings → Products* reads its *Started from* line from the same applied-template record, and the
changes since from the three-way comparison of `configuration.md` §8. A bundle's `relevel`
checks the rank both ways (§2.4).

## 3. Products and options

### 3.1 The catalogue

Decided on 2026-11-25. A product has a **core** that is never an option. The **base** — Lists and
Notes — is shown as two fixed products marked *Always on*, without a switch, in the concept's
table, *Administration → Products* and a hub's *Settings → Products* (owner's decision, feedback round 1, 2026-12-04: the hub's ＋ Add is gone). ● is in Hubtask's standard set, ○ is off until added; *collection* marks an option a
collection may leave out.

| Product (key) | Core — never an option | Option | Key | ● / ○ | Collection | Needs | Operations it gates |
|---|---|---|---|---|---|---|---|
| **Lists** (base) | entries and levels, dates, reminders, repeats, people, labels, own fields, comments (the collection's capability `COMMENTS`), columns, every view, capture and inbox, routine templates, rules, notifications, import, offline, links and dependencies, working hours | — | — | — | — | — | — |
| **Notes** (base) | a note with its body, history, labels, files, backlinks, export, move and copy; *My notes* and today's note; a line into an entry; entry ↔ note | — | — | — | — | — | — |
| **Workflows** (`WORKFLOWS`) | statuses and steps; a collection runs none by naming no scheme (`work/Workflow.go:922-933`) | Types and forms | `module.workflows.types_forms` | ● | yes | — | `ListEntryTypes`, `CreateEntryType`, `ChangeEntryType`, `DeleteEntryType`, `CopyEntryTypeHere`, `SetEntryTypeForm`, `SetItemEntryType`; field `CreateWorkItem.entry_type` — a system type's key is never gated (decided) |
| | | Approvals | `module.workflows.approvals` | ○ | yes | — | `DecideApproval`, `ListMyApprovals`, `ReadEntryApprovals`, `SetApprovalDelegation`, `ReadApprovalDelegation`, `EndApprovalDelegation`; `TakeStep` where the step carries an approval; a workflow's step approval written (`workflow/Workflows.go:535-536`) |
| | | Own levels | `module.workflows.own_levels` | ○ | no | — | `CreateLevel`, `ChangeLevel`, `DeleteLevel` of own levels; a ladder naming an own level |
| **Planning** (`PLANNING`) | Schedule — Gantt, critical path, milestones, dependency timing (`ReadPlanSchedule`, `ApplyPlanSchedule`, `SetDependencyTiming`, `SetEntryScheduling`); plan import (`ImportPlan`) | Estimates | `module.planning.estimates` | ○ | yes | — | `SetEntryEstimate`, `ClearEntryEstimate`; `ReadEstimatesVsActuals` (Time) |
| | | Sprints | `module.planning.sprints` | ○ | yes | Estimates | the twelve sprint operations (`CreateSprint` … `ReadVelocity`) |
| | | Releases | `module.planning.releases` | ○ | no | — | the eight release operations |
| | | Baselines and tolerances | `module.planning.baselines` | ○ | no | — | `TakeBaseline`, `ListBaselines`, `CompareBaseline`, `DeleteBaseline`, `Read/SetPlanTolerance`, `Read/SetWorkspaceTolerance` |
| **Wiki** (`KNOWLEDGE`) | page tree and templates: the tree inputs of `CreatePage`, `MovePage`, `ListPages`; page templates; sharing a page with a person and restricting it (`SharePage`, `UnsharePage`, `ListSharedPages`, `RestrictPage`, `ReadPageAccess`); cover images (`Read/SetCoverImagesPolicy`, `SearchCoverImages`, `FetchCoverImage`, field `UpdatePage.cover`); `MoveWhiteboard.parent_page_id` | Comments — on a page and on a passage | `module.knowledge.comments` | ● | no | — | `AddPageComment`, `ListPageComments`, `ChangePageComment`, `DeletePageComment` |
| | | Drafts | `knowledge.drafts` (flag) | ○ | no | — | `PublishPage`, `DiscardPageDraft`; `ReadSpaceDrafts` and `SetSpaceDrafts` read and write the flag itself |
| | | Verification | `module.knowledge.verification` | ● | no | — | `VerifyPage`, the review reminders |
| | | Sharing outside | `knowledge.public_links` (flag) | ○ | no | — | `Read/SetPublicLinksPolicy`, `Create/DeletePagePublicLink`; the public read (`PublicLink.go:561-566`) |
| | | Translations | `module.knowledge.translations` | ○ | no | — | `List/Link/UnlinkPageLanguageVariant` |
| | | Help articles | `module.knowledge.help_articles` | ○ | no | `SERVICE_DESK` | `PublishPageToPortal`, `UnpublishPageFromPortal`, `SuggestArticles`, `ReadArticle`, `RateArticle`, `ListPortalKnowledge` |
| **Posts** (`POSTS`) | the product whole; discussion and confirmation per post (`SetPostSettings`, `knowledge/Posts.go:269, 355, 588`) | — | — | — | — | nothing but the base's notes | the sixteen post operations |
| **Whiteboards** (`WHITEBOARD`) | boards, templates, history, export, files, backlinks; the live canvas | Comments | `module.whiteboard.comments` | ● | no | — | `Add/List/Change/DeleteWhiteboardComment` |
| | | Sessions — votes and a timer | `module.whiteboard.sessions` | ○ | no | — | the facilitation of a live board (§3.7) |
| **Service desk** (`SERVICE_DESK`) | portal and catalogue (the department directory inside it, SVC-14); queues | Promises | `module.service_desk.promises` | ● | no | — | `ListSlaPolicies`, `DefineSlaPolicy`, `DeleteSlaPolicy`, `CopySlaPolicyHere`, `ReadEntrySla`, `ReportSla`, `ReadMyDeadlinesKept` |
| | | Reply templates | `module.service_desk.reply_templates` | ● | no | — | `List/Define/Delete/RenderReplyTemplate` |
| | | Satisfaction | `module.service_desk.satisfaction` | ● | no | — | `RateMyRequest` |
| | | Public forms | `servicedesk.public_forms` (flag) | ○ | no | — | `Read/SetPublicFormsPolicy`, `Create/Read/DeletePublicForm` |
| | | Requester organisations | `module.service_desk.organisations` | ○ | no | — | `List/Define/DeleteRequesterOrganisation`; field `ListMyRequests.scope=ORGANISATION` |
| **Assets** (`ASSETS`) | inventory — types, objects, relations, groups, service map, impact, health, objects on work; file import (`ImportCiFile`) | Discovery | `module.assets.discovery` | ○ | no | — | sources, connectors, alerts, reconcile, runs, holds, duplicates (fourteen operations); the alert door (§6) |
| | | Attestation | `module.assets.attestation` | ○ | no | — | the seven campaign operations |
| | | Device and licence register | `module.assets.register` | ○ | no | — | `ListCiAssets`, `ReadCiAsset`, `RegisterCiAsset`, `MoveCiAsset` |
| | | Software | `module.assets.software` | ○ | no | — | `List/Define/RemoveSoftwareAlias`, `ListSoftwareProducts` |
| **Time** (`TIME`) | time on work — timer, records, reports, work types (no collection mark: a collection cannot leave out a product's core) | Timesheets and approval | `module.time.timesheets` | ○ | no | — | the seven timesheet operations |
| | | Capacity and absences | `module.time.capacity` | ○ | no | — | the eight capacity and absence operations |
| | | Rates and budgets | `module.time.rates_budgets` | ○ | no | — | the nine rate and budget operations |
| **Goals** (`GOALS`) | goals and key results, check-ins | Portfolios and roadmap | `module.goals.portfolios` | ● | no | — | the eight portfolio operations |
| | | Public roadmaps | `goals.public_roadmaps` (flag) | ○ | no | Portfolios | `Read/SetPublicRoadmapsPolicy`, `Read/Create/DeletePortfolioPublicLink`; the public read (`goal/RoadmapLink.go:418`) |
| **Insight** (`INSIGHT`, new) | the product whole: dashboards, digests, figures over saved views | — | — | — | — | — | the ten dashboard and digest operations |
| **Agents** (`AGENTS`) | registry, policy, budget, halt, models, evaluation, ledger | Every act approved | `module.agents.approve_every_act` | ● | no | — | admission (§3.6) |

*Plan import and export* is no option: import is Planning's core, export is base. The four flag
options are never in a standard set: each exposes something outside the hub or changes how pages
publish, so a hub adds it by a deliberate act.

### 3.2 Resolution and the gate

**The value at each level** (decided, concept §7.6):

| Level | Values | Meaning |
|---|---|---|
| installation, plan, workspace | `ON`, `AVAILABLE`, `OFF`, hold `SET` or `LOCK` | `ON` allowed and in the standard set; `AVAILABLE` allowed, not in it; `OFF` not allowed. `ON` locked: every hub using the product has it; `OFF` locked: none does |
| hub, collection | `ON`, `OFF` | narrows only |
| flag options | `true`, `false` at their levels | allowed or not; never in a standard set |

**The resolution at a place**, in this order:

1. The product is off at the place → the option is not in use (`module.off`).
2. A level above holds `OFF` → not allowed: not in use (`module.option_off`).
3. A level above holds `ON` with `LOCK` → in use.
4. The hub stores `ON` or `OFF` → that.
5. Otherwise the nearest of workspace, plan, installation that stores a value decides: `ON` → in
   use, `AVAILABLE` → not; with none stored, Hubtask's default (● in use, ○ not).
6. At a collection, for an option marked *collection*: not in use at the hub → not in use
   (a stored `ON` is refused `module.option_not_in_hub` when written); the collection stores `OFF`
   → not in use; otherwise the hub's answer.
7. At the workspace itself (a workspace level, a workspace-wide operation), an option is in use when
   it is allowed (step 2 passes) and the product is allowed.

**Pinning.** Switching a product on at a hub writes every option's effective value at the hub
(`ON` or `OFF`), as `keepHubs` writes a hub's state (`setting/Modules.go:373-405`). A workspace
write that changes `ON` ↔ `AVAILABLE` pins the old effective value on every hub that uses the
product and stores nothing for the option (`PinHubSettingValues`, `SettingValue.sql:37-57`). So a
standard-set change reaches new hubs only (UC-WRK-50 check 10).

**The gate** is `ModuleGate.Wrap` around every descriptor (`cmd/server/main.go:2580`), the one
entry `Registry.Invoke` for REST, MCP, CalDAV writes, the sync push, automation actions and the
configuration document. It changes so:

- `hubOf` becomes `placeOf`, returning hub and collection;
- the object map gains `sprint_id` resolved to the sprint's collection (`sprint.collection_id`,
  `schema.sql:6341`), `approval_id` to its entry's collection (`approval.item_id`,
  `schema.sql:7464`), `entry_id` / `item_id` to the collection, and `release_id`,
  `dashboard_id`, `timesheet_id`, `view_id` each to its hub (decided);
- **every option lookup that cannot resolve refuses** `module.option_off` (closed, decided): an
  unknown object, a lookup error, an option marked *collection* whose call names no collection. An
  operation which by its kind names no collection - a workspace's or a hub's types, a person's
  approvals and delegations across hubs, the sprints running anywhere, a plan's estimates over its
  collections - is judged at its hub or the workspace (the owner's word of 2026-11-29). A module
  without an option keeps today's rule. A dashboard of the workspace, which has no hub, is
  judged by the workspace's value of `INSIGHT` (decided);
- one read: the prefix read of `module.%` for workspace, hub and collection (`Modules.go:146-155`)
  returns modules and options together, once per call;
- `Descriptor.Option` and `usecase.Field.Option` (contract §7.3);
- an operation whose subjects lie in several collections (`AddSprintEntries`, bulk) asks the port
  `OptionInUse(collection, option)` for each distinct collection in the use case.

An architecture test asserts that every descriptor with `Module` or `Option` declares an input the
gate resolves, or `JudgedAt: workspace` with a reason; that every descriptor or field carrying an
option marked *collection* declares an input the object map resolves **to a collection** — never
to a hub alone (decided), except the operations that by their kind name no collection, which it
lists by name (`aboveTheCollections`) and holds both ways; and that every option of §3.1 gates at
least one descriptor or field, except *Sessions* and *Every act approved*, which are read in the
use case (§3.6, §3.7). It is built with the gate in stage S1 and holds every descriptor the later
stages add.

### 3.3 Notes in the base: the Knowledge split

Today one helper sets `Module: KNOWLEDGE` on all page use cases (`knowledge/Space.go:421-428`). It
becomes `descriptor(d, option)` with an empty option meaning base.

| Group | Use cases | Gate after |
|---|---|---|
| **Base** | `CreatePage` (without the tree and template inputs), `ReadPage`, `ListPages` (flat), `UpdatePage` (title, body, icon, language, archived), `TrashPage`, `RestorePage`, `ListTrashedPages`, `SearchPages`, `AttachPageMedia`, `ListPageVersions`, `ReadPageVersion`, `RestorePageVersion`, `NamePageVersion`, `OpenDailyNote`, `ReadPersonalSpace`, `ListPageBacklinks`, `ExportPage`, `CopyPage`, `MovePage` (reordering), `MovePageToHub`, `PreviewPageMoveToHub`, `ListPageLabels`, `SetPageLabels`, `ListSpaceLabels`, the realtime co-editing of a note's body | none |
| Wiki core | the inputs `CreatePage.parent_id`, `.template_id`, `.subpages`, `MovePage.parent_id`, `ListPages` tree and templates, `UpdatePage.cover`; page templates; `SharePage`, `UnsharePage`, `ListSharedPages`, `RestrictPage`, `ReadPageAccess`; cover image operations | `KNOWLEDGE` |
| Wiki options | as §3.1 | `KNOWLEDGE` + option |

A restriction and the ownership of a personal space are enforced on every base read, whatever the
Wiki's state (decided). With the Wiki off, `ListPages` answers a hub's pages as a flat list, leaving
out posts' pages (`post.page_id`), templates (`page.template`) and language variants
(`page.language_source_id`). `PageReach.Readable` requires Knowledge at the workspace today
(`knowledge/Find.go:505-511`) and already checks the reader per hub (`Find.go:512-519`,
`readableHubs`). What changes is that it drops the Knowledge requirement: notes are base. Its test
proves the removal — with Knowledge off at the workspace, the finder answers a readable hub's
pages and still none of a hub the reader cannot read (concept §14 item 7).

### 3.4 The three moves

| What | Today | After | Files |
|---|---|---|---|
| Approvals | `Module: SERVICE_DESK` (`servicedesk/Desk.go:146-148`; `Approvals.go:29-34`) | `Module: WORKFLOWS`, `Option: workflows.approvals`; audit actions `approval.*` unchanged | the six descriptors move to `core/application/service/workflow/Approvals.go`; `TakeStep.go:124-133` refuses `module.option_off` before `Approvals.Open` where the step carries an approval and the option is out of use at the entry's collection — never taken without approval (fail closed, decided); the workflow designer's write of `step.Approval` (`workflow/Workflows.go:535-536`) is refused the same way |
| Dashboards | `Module: GOALS` (`goal/Steward.go:335-337`) | `Module: INSIGHT`; actions `dashboard.*` unchanged | `goal/Dashboards.go`, `Digests.go`, `DashboardFilter.go` take `descriptorInsight`; `dashboard_id` joins the object map. A widget whose source is goals (`domain.WidgetGoals`, `Digests.go:408`) reads Goals' data and answers `module.off {GOALS}` for that widget alone where Goals is off |
| Posts | `Module: POSTS`, `Needs Knowledge` (`Module.go:106-107`) | `Needs` none; a post's page is written through the base note operations | a post counts toward the hub's 5 000 pages (`pages.space_full`), unchanged |

### 3.5 Working hours in the base

`ListBusinessCalendars`, `DefineBusinessCalendar`, `DeleteBusinessCalendar`, `ListHubCalendars`,
`DefineHubCalendar`, `DeleteHubCalendar` (`servicedesk/Calendars.go:25-27`; `HubCalendars.go`)
lose the desk's gate. Reads ask READ as today; writes ask STRUCTURE at the workspace or the hub
(P-F). The desk's promises, Time's capacity and the drop on *This week* read them.

### 3.6 Agents: *Every act approved*

Admission decides an act by the agent's policy, and a shipped agent's write is always held (G11,
`core/domain/model/agent/Admission.go:55-82`). With `module.agents.approve_every_act` in use at the
hub, admission treats every non-read act as `RuleApproval` — held for a person — whatever the
policy says; `Situation` gains `EveryActApproved bool`, filled by the use case. Off, the policy
decides as today.

### 3.7 Whiteboards: *Sessions*

Votes and the timer live in the live document's `facilitation` and `votes` maps
(`packages/whiteboard/src/facilitation.ts:1-60`; `BoardCanvas.svelte:968-1002`), not in saved
objects (UC-CNV-05, *Where it ends*). No server operation exists to gate. With the option out of
use, the client offers no session. Stage S3 reads whether `core/application/service/realtime/Documents.go`
can tell an update of those two maps from the rest; if it can, the realtime door refuses such an
update with `module.option_off`; if it cannot, `known-traps.md` records "an option the server
cannot hold: whiteboard sessions" until a gate holds it, and the pull request names it.

## 4. Base functions of every object

Decided: **export, move, copy, trash and restore, history, search, references and backlinks,
files, the audit trail, access as the hub's** — never an option anywhere. Comments stay a choice
where people work alone: entries through the capability `COMMENTS`
(`core/domain/model/work/CapabilityProfile.go:29-47`; enforced at `Comment.go:244`), the Wiki's
and the Whiteboards' ● Comments.

| Function | Entry | Note | Post | Board | Object (CI) | Goal | Dashboard | Sprint, release | Time record |
|---|---|---|---|---|---|---|---|---|---|
| Export | `ExportItems`, `ExportView` | `ExportPage` — **ungated** | through `ExportPage` (S4 proves it takes a post's page; if not, it is widened) | `ExportWhiteboard` — **ungated**; SVG, PNG, PDF in the client | **`ExportCis` new** | table CSV in the client | digest CSV (`goal/Digests.go:384-418`) | release notes published | `ExportTimeRecords` — **ungated** |
| Move | `MoveWorkItem`, `MoveContainer` | `MovePage` in the hub; **`MovePageToHub` new** | with its hub | `MoveWhiteboard` in the hub; **`MoveWhiteboardToHub` new** | — (no place below a hub) | — | — | — | — |
| Copy | `DuplicateWorkItem` | `CopyPage` | — | **`CopyWhiteboard` new** | **`CopyCi` new** | **`CopyGoal` new** | — | — | `CopyTimesheetWeek` |
| Trash, restore | yes | yes | through its page | yes | retired, never deleted (UC-AST-01) | `DeleteGoal` | `DeleteDashboard` | `DeleteSprint`, `DeleteRelease` | `DeleteTimeRecord` |
| History | `ListActivity` | four version operations | — | three version operations | `ListCiHistory` | check-ins | — | — | `CorrectTimeRecord` |
| Search | `SearchAll` covers every kind but time records (`search/Search.go:450-460`) | | | | | | | | |
| References, backlinks | links, references | `ListPageBacklinks` | — | `ListWhiteboardBacklinks` | `ListCiBacklinks` | `ListEntryGoals` | — | — | — |
| Files | `AttachMedia` | `AttachPageMedia` | through its page | `AttachWhiteboardMedia` | `AttachCiMedia` | — | — | — | — |
| Audit | every operation declares an action or the registry refuses to start | | | | | | | | |

**Built in this concept** (decided): `ExportCis`; `MovePageToHub` and `MoveWhiteboardToHub`, each
with its pre-check (ADR-0100 decision 5 requires the pre-check; it does not forbid the move);
`CopyWhiteboard`, `CopyCi`, `CopyGoal`; export while the product is off. The operations are in
[`contract.md`](./contract.md) §8.

**Export while a product is off** (P-03, decided): `ExportPage`, `ExportWhiteboard`,
`ExportTimeRecords` and `ExportCis` carry no `Module`. They read data the product hides, for the
reader's own export within the reader's rights: READ at the hub for pages, boards and objects; the
caller's own time records, or those the caller approves (`openapi.yaml:2571`). The architecture
test of §3.2 lists them as exceptions with the reason "export, P-03".

**Not built here, settled in stage S0:** whether `DeleteGoal`, `DeleteDashboard`, `DeleteSprint`,
`DeleteRelease` and `DeleteTimeRecord` delete for good, and that posts, dashboards, sprints and
releases keep no history of their own. Each kind without trash or history is a `finding` issue: a
trash needs a migration per kind, clearly bigger than one step. A copy of a goal leaves its
check-ins and linked entries; a copy of an object leaves its relations.

## 5. The import's path

The file import keeps the restore applier (decided). Its converters
(`infrastructure/importer/*`, six importers, and `IssueTracker.go:33`, which today makes an epic
and its issue two top-level entries joined by `implements`) produce ladder-valid rows through the
one hierarchy factory: depth maps to the ladder's levels, an epic and its issues arrive as parent
and children (UC-WRK-48 check 6). The applier re-levels every row deeper than 12 or on a level
outside the ladder to the default level (`DefaultLevel`) and names each re-levelled row in the
import report. Pages with a parent arrive flat where the Wiki's page tree is not in use.
`ImportEntries` asks `Option` for what the file brings: sprints → `planning.sprints`, estimates →
`planning.estimates`, types → `workflows.types_forms`; a part the place does not use is left out and
named in the report. The project-file import (`planning/Import.go:108, 168-187`) calls
`CreateWorkItem` and maps depth to the ladder. `known-traps.md` gains: "The file import writes
through the restore's applier and passes no gate; its converters and the applier hold the ladder
and the options" — until a gate holds it.

## 6. Findings fixed on the branch

Each is fixed where found, test first, in its own commit, and named under *Premises*.

| Finding | Where | Fix | Test |
|---|---|---|---|
| The realtime path checks no module | `presentation/realtime/*.go`; `core/application/service/realtime/Documents.go` (no module reference) | opening a live document of a whiteboard refuses `module.off {WHITEBOARD}` where Whiteboards is off at the board's hub, and a post's `module.off {POSTS}` where Posts is off at its hub; a note's document is base | a realtime test per kind with the module off |
| Monitoring alerts reach Assets without a module check | `presentation/intake/AlertIntake.go`; `core/application/service/cmdb/Alerts.go:77`; `Connectors.go` | `Connectors.DeliverAlerts` (`Alerts.go:77`) is a service method, not a descriptor, so the gate never meets it; it asks whether Assets and `assets.discovery` are in use at the connector's hub (`Connector.HubID`) before it writes anything | an alert into a hub with Assets off, and with Discovery out of use, is refused and nothing is written |
| Sprint, release and dashboard operations are judged at the workspace | `setting/Modules.go:801-858` | the object map of §3.2 | a hub with Planning off refuses `ReadSprint` by `sprint_id`; the same for a release and a dashboard |
| The page finder requires Knowledge, which notes no longer need | `knowledge/Find.go:505-511` | drop the Knowledge requirement; the reader check per hub stays (`Find.go:512-519`) | with Knowledge off, a readable hub's page is found and a page of a hub the reader cannot read is not |
| `classic_project` lacks the shared record type `raid_item` | `configuration.md:331`; `config/shipped/classic_project.json` | the template carries it, as `client_project` and `hybrid_project` do | the template lint (stage S11) |
| `db/schema.sql` lacks `wi_due_open_idx` | [`data.md`](./data.md) §3 | regenerate | `make generate` leaves no diff |
| The data catalogue lacks `entry_type`, `link_type`, `level` | `docs/privacy/data-catalog.md` | three rows | `make gate-privacy` |

## 7. Audit actions and activity verbs

New audit actions (each lands in `docs/audit/event-matrix.md` by `make generate`): `level.read`,
`level.created`, `level.changed`, `level.archived`, `level.deleted`, `structure.ladder_applied`,
`item.level_changed`, `item.part_of_set`, `item.part_of_cleared`, `item.group_drop`,
`board.columns_added`, `board.columns_removed`, `module.option_switched`,
`module.standard_set_changed`, `module.option_reach_previewed`, `ci.exported`, `ci.copied`,
`goal.copied`, `whiteboard.copied`, `page.moved_to_hub`, `whiteboard.moved_to_hub`,
`jumble.filed`. A level's name is hashed in the audit trail, never logged (rule 10).

New activity verbs (`core/domain/model/activity/Entry.go`): `item.level_changed`,
`item.part_of_set`, `item.part_of_cleared`, `item.parent_removed`. The history line names the
level by key; the client shows the name (UC-WRK-47 check 7).

Automation: action `CHANGE_ENTRY_LEVEL` (derived from the descriptor, `Registry.go:144`); a
condition on `item.level`; a roll-up completion is a trigger counted from depth + 1.
