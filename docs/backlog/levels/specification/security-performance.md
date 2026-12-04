# Levels — security and performance

Who may call what, where the product and option lock sits on every path that makes something, what
must not leak and how that is tested, the threats to add to `security.md`, and the hot paths with
their budgets. For the workers of stages S1 to S4 and the reviewer of every checkpoint
([`build.md`](./build.md)). Read at `8212b2061` (2026-11-25).

## 1. Authorisation per operation (rule 2)

Every decision sits in the application layer: the descriptor's permission, the module and option
gate of the use-case registry (`core/application/usecase/Registry.go:119-123`;
`setting/Modules.go:1018-1049`), and the checks inside the use case. No adapter, repository or client
decides a permission. Token scopes follow the precedent named in the row.

| Operation | Permission and place | Gate | Scope |
|---|---|---|---|
| `listLevels` | any member (`AnyMember`, T-33); a hub's levels only with READ at that hub | — | `items:read` |
| `createLevel`, `changeLevel`, `deleteLevel`, `previewLevelChange` | STRUCTURE at the workspace, or at the level's hub | `WORKFLOWS` + `workflows.own_levels` for own levels | `workspace:manage` |
| structure writes and previews with `ladder` | STRUCTURE at the layer; a lock from above holds (`structure.setting_locked`) | `workflows.own_levels` where an own level is named | `workspace:manage` |
| `createWorkItem`, `moveWorkItem`, `changeEntryLevel` | WRITE_ITEMS on the collection (as today) | — | `items:write` |
| `setEntryPartOf` | WRITE_ITEMS on the child's collection and READ on the parent, asked as one batch; an unreadable parent is `items.not_found` before any rank or loop check | — | `items:write` |
| `clearEntryPartOf` | WRITE_ITEMS on the child's collection | — | `items:write` |
| `listEntryParts` | READ on the parent; each part filtered by READ on its collection | — | `items:read` |
| reads with `progress`, `part_of`, group heads | READ on the scope; every child or part counted and every parent shown only where readable (§3) | — | `items:read` |
| `dropItemOnGroup` | READ on the entry, then the dispatched operation's own permission | the dispatched operation's | `items:write` |
| `addColumns`, `removeColumns`, `switchBoard` | STRUCTURE at the collection | — | `workspace:manage` |
| `listModuleOptions`, `previewModuleOptionReach` | STRUCTURE or READ_CONFIGURATION at the place | — | `workspace:read` |
| `setModuleOption` | STRUCTURE at the workspace, hub or collection; installation and plan through `PUT /admin/settings` with `admin:instance` | — | `workspace:manage` |
| `setModuleStandardSet` | STRUCTURE at the workspace | — | `workspace:manage` |
| `listContainerModules` | READ at the hub | — | `items:read` |
| base note operations | READ (reads) or WRITE_ITEMS (writes) at the hub, as pages today (`knowledge/Space.go:199-221`; `Pages.go:349, 455, 656`); a restriction and a personal space's ownership always enforced | none | as today |
| `movePageToHub`, `moveWhiteboardToHub` and previews | WRITE_ITEMS at the source hub and the target hub | `WHITEBOARD` at the board's hub; the target's module checked in the use case | `items:write` |
| `copyWhiteboard`, `copyCi`, `copyGoal` | READ at the source; the create's permission at the target | the product | `items:write` |
| `exportPage`, `exportWhiteboard`, `exportTimeRecords`, `exportCis` | as today; READ at the hub for `exportCis` | none (P-03) | as today |
| `makeEntryFromNote`, `writeNoteAboutEntry`, `fileJumbleEntryAsNote` | READ on the source, WRITE_ITEMS where the new object goes | — | `items:write` |
| approvals (six) | as today | `WORKFLOWS` + `workflows.approvals` | as today |
| dashboards and digests (ten) | as today | `INSIGHT` | as today |
| business calendars (six) | READ to read; STRUCTURE at the workspace or the hub to write | none | as today |

## 2. The lock on every path that makes something

A product or an option not allowed is refused through every door (UC-WRK-50 check 9). The table
lists each path, the use case it reaches and where the gate sits. "Registry" means the gate
middleware runs on that call.

| Path | Reaches | Gate sits | Proven by |
|---|---|---|---|
| REST | generated doors (`presentation/rest/Doors.gen.go`) → registry | registry | `test/integration/option_lock_doors_test.go` |
| MCP | `presentation/mcp/McpServer.go` → registry | registry | same test |
| `hubctl` | REST | registry | same test |
| Sync push (offline) | `sync/PushChanges.go:486-491` → `CreateWorkItem` and the other writes | registry | same test |
| Automation actions | `ByAutomationAction` → registry | registry | same test |
| Configuration apply, templates, bundles | `config/Desk.go:732, 756` → `SetModule`, `SetModuleOption`, `CreateLevel`, the structure write | registry, per part | same test |
| Template pages | `config/TemplatePages.go:136` → `CreatePage` | registry; a nested page needs the Wiki's page tree (`Field.Option`) | same test |
| Portal, public forms | `servicedesk/Portal.go:548`, `PublicForms.go:661` → `CreateWorkItem` | registry | portal and public form tests |
| CalDAV write | `presentation/calendar/CalDavWrite.go` → `CreateWorkItem` | registry | CalDAV test |
| Mail intake, webhook intake | `presentation/intake/MailIntake.go` → `jumble/InboundMail.go:85` (`IntakeMail`); `WebhookIntake.go` → `jumble/Intake.go:186` (`IntakeJumbleEntry`) | none: each writes a jumble entry, no work item; the entry becomes work through `ConvertJumbleEntry` (`jumble/Settlements.go:119-126`) → `CreateWorkItem` in the registry, with the type the person chose or `TASK` where none was sent | a test that converting a jumble entry under a ladder Epic → Story lands on the first standalone TASK level (UC-WRK-47 check 10) |
| Addressed mail | `presentation/intake/AddressedMailIntake.go` → `jumble/MailDelivery.go:124` (`ReceiveMail`) → `CreateWorkItem`, `AddComment`, `AttachMedia` through its catalogue (`MailDelivery.go:372-416`, `type: TASK`) | registry | a test that addressed mail under a ladder Epic → Story lands on the first standalone TASK level |
| Code intake | `presentation/intake/CodeIntake.go` → `forge/Forge.go:572` (`Forge.Deliver`) | creates no entry: it keeps commits, branches and pull requests on the entries their keys name | — |
| Inventory intake | `presentation/intake/InventoryIntake.go` → `cmdb/InventoryIntake.go:36` (`DeliverInventory`) | creates no entry: it reconciles objects; the Assets gate is the alert row's finding | — |
| Alert intake | `presentation/intake/AlertIntake.go` → `cmdb/Alerts.go:77` | **today none**; the build adds `ASSETS` + `assets.discovery` (finding, [`application.md`](./application.md) §6) | alert test |
| Voice | `presentation/voice/Alexa.go` → `voice/Assistant.go:29-45` → `CreateWorkItem` (`type: TASK`, `Assistant.go:158`), `QueryItems`, `CompleteWorkItem` through the catalogue | registry | voice test |
| Chat bot | Matrix: the bot's job `chatbot/ChatBot.go:507` (`Bots.Run`); Slack, Teams, Mattermost: `presentation/rest/ChatIntakeController.go` → `Bots.Receive` (`ChatBot.go:804`); both capture through `Bots.captured` → `CreateWorkItem` (`type: TASK`, `ChatBot.go:612-617`) in the registry (`cmd/server/main.go:2341, 4158`); the ports are `core/port/chatbot`, the adapters `infrastructure/chatbot` | registry | door test |
| Suggestions | `suggestion/MakeEntries.go:242` → `CreateWorkItem` | registry | suggestion test |
| Samples and the starter | `admin/Provision.go`, the starter purposes → use cases | registry | provisioning test |
| Embed of a live view (UC-DOC-10) | the view's read use case as the reader | registry | embed test |
| Realtime live documents | `presentation/realtime/*` | **today none**; the build adds `WHITEBOARD` for a board's document (finding) | realtime test |
| File import | `importer/Runner.go:29-35` → restore applier (MERGE) | **not the registry**: `ImportEntries` checks the options for what the file brings; converters and applier hold the ladder ([`application.md`](./application.md) §5) | import tests; `known-traps.md` entry |
| Project-file import | `planning/Import.go:108` → `CreateWorkItem` | registry | import test |
| Restore | applier | not gated by design; a restored hub keeps its option rows | — |

`test/integration/option_lock_doors_test.go` (new): for each door that can write, a workspace whose
installation, plan or workspace holds `OFF` for an option, and an attempt through the door to use
it; every attempt is refused `module.option_off` and writes nothing.

## 3. What must not leak

| Surface | Risk | Mitigation | Test |
|---|---|---|---|
| Progress "5 of 8" | counts a child or part the reader cannot read; a count that differs tells of its existence | computed per reader at read, never stored (concept §4.4); parts counted per `(parent, collection)` and summed over readable collections only; for a guest of one entry, tree children counted by the item query's anchor rule (`Compiler.go:788-845`); archived and trashed left out | `test/integration/progress_reader_test.go`: a member reads 5 of 8, a guest of one entry reads only the children their list shows, a reader without the parts' collection reads 3 of 5 |
| Group keys by `parent`, `ancestor.<key>` | a group per unreadable parent tells how many hidden parents there are and their ids | one group `UNAVAILABLE`, no id, no head, last before *Without <level>* (decided) | the same file: a grouped query by a reader without the portfolio's collection has no group keyed by a hidden id |
| `part_of` on an entry | tells that a parent exists, and which | answers `available: false` and nothing else — no id (decided) — identical for "not there", "trashed and not yours" and "another hub". The sync record carries `part_of_id` only to a device whose account may read the parent's collection, decided when the record is sent, as the REST read decides; others get `part_of: {available: false}` ([`contract.md`](./contract.md) §16). Title, level, state and place never travel. That a parent exists is meant to be visible (UC-WRK-48 check 2: "not available") | `parentacross` walk; `test/integration/part_of_test.go` with a second reader over REST and `test/integration/sync_level_test.go` over the initial sync and the stream: no id reaches them |
| Sums and dates (`rollup`) | a sum over descendants the reader cannot read | `DescendantFigures` takes the reader's anchor predicate, as progress does; at most 10 000 descendants, `rollup_truncated` above (decided) | `progress_reader_test.go`: a guest of one entry sums only what their list shows |
| A level's position and key | a hub's own level the reader cannot read shows as a gap in `rank`, or its key through `levels.key_taken` | `rank` is a place among the levels the reader may read (decided), `position` the number a change of that level counts, among its own hub's and the workspace's levels; neither counts another hub's own level, and a create's and a move's position count as `position` does, and a refusal of the rank order that would name another hub's level answers `levels.order_hidden`. `levels.key_taken` still tells that a key exists somewhere in the workspace: the disclosure entry types make today (`entry_type_key_uq`), accepted for both (decided) | `ListLevels` test with a member outside the hub: positions without gaps; `TestAPositionCountsOnlyTheLevelsTheWriterSees`; the `key_taken` case named in the test as accepted |
| `parts_in` on an entry (`expand=parts_in`) | names the hubs an entry's parts stand in | a hub is named only where the reader may read a collection there holding a part; the further hubs are counted in `others` and never named (decided: the count is answered, an exception to T-36's rule that a count across places tells nothing) | `progress_reader_test.go`: a hub out of reach is counted, its name absent |
| `setEntryPartOf` refusals | probing ranks or loops of unseen entries | the parent's readability is checked first; `links.part_of_level` and `links.cycle` come after and name no entry (`Links.go:328-331`) | integration test: an unreadable parent answers `items.not_found` whatever its rank |
| `with_ancestors` | an ancestor the reader cannot read | left out, not marked | integration test |
| Notes now visible with the Wiki off | pages were refused to everybody while Knowledge was off | nothing was hidden from an authorised reader by the module alone; restrictions and personal spaces are enforced on every base read; a device's copy already holds a hub's pages (finding #1897, outside this area) | a note restricted to one person is not read by another member with the Wiki off |
| Guests of a collection or an entry | read the hub's notes | `Space` asks READ at the **hub**; such a guest holds none there | a test per role (UC-DOC-19 check 7) |
| Portal requesters | read notes, levels, option states | REQUEST only: base reads ask READ; help articles only through their option; `listLevels` asks `AnyMember` (T-33, as entry types); `listContainerModules` asks READ at the hub | requester test |
| A hub's own levels | a private hub's level name reaches members who cannot read it | read only by the hub's readers and filed under the hub for sync (decided). If a hub's own entry types reach every member today, that is a `finding` for entry types; stage S0 checks it | `ListLevels` and sync tests with a member outside the hub |
| `level:` and `ancestor.<key>` | injection; mass extraction | the key is checked against the workspace's levels and bound as a parameter (rule 9; T-05, T-06; `api-guidelines.md` §3.1); `FuzzCompile` gains both shapes | `infrastructure/postgres/query/Fuzz_test.go` |
| Level names | content in logs or the audit trail | never logged, never a problem parameter, hashed in the audit trail (rule 10; `StructureSettings.go:150-152`) | `make gate-privacy` |
| Option switched off | a control is bypassed by hiding it | a control whose option is off refuses the act it guards: a step carrying an approval refuses with *Approvals* off (fail closed) | `work/TakeStep_test.go` |
| Export while a product is off | an export reveals what the reader may not read | the export keeps its permission; only the module gate goes | export tests per kind with the product off and a reader without READ |
| Moving a note or board to another hub | access widens or narrows unseen | the pre-check names who loses access and which restriction drops before the move | preview tests |

## 4. Threats to add to `security.md` §4

The highest threat id today is T-34. Three are added — T-36 in stage S1, T-35 and T-37 in stage S3;
each names its mitigation and
test in the document.

| Id | Threat | Mitigation | Test |
|---|---|---|---|
| T-35 | Elevation: an operation reaches a product or option that is off at its hub or collection through a door or an input the gate does not resolve — an object id, the file import, a lookup error | one gate resolving hub and collection; the object map complete, a sprint and an approval resolved to their collection; every option lookup that cannot resolve closed; the architecture test of [`application.md`](./application.md) §3.2; the import's converters and applier hold the ladder and options | `setting/ModuleGate_test.go` per input kind; `test/integration/option_lock_doors_test.go` |
| T-36 | Information disclosure: a count, a sum, a group key or a parent field across places tells a reader that an entry exists, which, or how many | progress, sums and group heads per reader; one *Not available* group; `available: false` without an id, identical for missing and forbidden, over REST and in the sync | `test/integration/progress_reader_test.go`, guest and requester variants |
| T-37 | Tampering: switching an option off bypasses the control it holds (approvals, verification) | a control whose option is off refuses the act it guards | `work/TakeStep_test.go` |

`security.md` §10 (automation) gains the roll-up's causation rule: every completion of a roll-up is
caused by the first event at depth + 1.

## 5. Hot paths, budgets, measurements

The SLOs: SLO-2 read P95 < 200 ms (`GET`, `:query`), SLO-3 write P95 < 300 ms
(`observability-reliability.md:31-32`). The budgets per read and write, the seed with a ladder, the
new `capacityPaths` and how `make capacity` runs are in [`data.md`](./data.md) §9. This section
names the paths and where each is measured.

| Hot path | Today | What changes | Budget | Measured |
|---|---|---|---|---|
| A collection's list | roots: `wi.collection_id = $1 AND wi.parent_id IS NULL` (`Compiler.go:791-796`) | a chosen level through `wi_by_level_idx`; two compiled statements, never one optional branch (`known-traps.md`, "A generic plan keeps every branch") | ≤ 15 ms | S2, `list_level` |
| The board | `wi_board_bucket_idx`, `wi_board_status_idx` with `parent_id IS NULL` (`schema.sql:1329-1332`) | the board's level, children of the same level included | ≤ 60 ms | S1, `board_on_level` |
| Progress and parent chips | none for entries | +2 queries and +1 authorisation batch per page | ≤ 15 ms added | S2, `progress_page` — **before stage S5 builds and S7 draws group heads** (concept §15 point 5) |
| Grouping by `parent`, `ancestor.<key>`, labels, due | not groupable | §8.3 of [`data.md`](./data.md); at most 200 groups | ≤ 120 / 150 ms | S2 |
| Sums and dates | `Aggregate.go` | subtree by path range, the reader's anchor rule, at most 10 000 below an entry | ≤ 40 ms added | S2, `rollup_page` |
| A board level change | `SwitchBoard` places inline | a job over a cursor, batches of 500; inline up to 2 500 entries | within SLO-3 inline | S1, `board_level_change` |
| Create, move | one `hierarchy()` read | + ladder and level rows, cached per transaction | within SLO-3 | S1 |
| Twelve-deep completion | five ancestors at most today | up to 48 statements in the write | ≤ 150 ms | S1, `complete_twelve_deep` |
| Module and option gate | one read-only transaction (`Modules.go:860-879`) | + options, + the collection layer, still one read | ≤ 2 ms added | S1, `gated_call` |
| Sync snapshot | entry types are vocabulary | + `level` rows (≤ 30 plus hubs'), `work_item.level`, `part_of_id` | no measurable change | S1, `InitialSync` test |
| Backfills | — | `0459` (views), `0460` (options) | `0460` under five seconds a statement, else batched | S2, S3 on the 10⁶ and 10⁷ databases |
| Web app board with group heads | the board of 47 ms (`observability-reliability.md:404`) | `GroupHead` per group, `ParentChip` per card; the data arrive in one response with heads and progress | no client budget is written down today; the S7 walk records the time from request to the last group drawn for 200 groups × 20 cards, at 390×844 and on desktop, into `docs/evidence/` | S7, measured, not yet bounded |

If progress on the largest board does not fit, it is read in one batched query per page of the
board, as `readableEntries` reads a goal's (`goal/Progress.go:90`) — which is the design already;
the covering index of [`data.md`](./data.md) §5 is the next step, built only on a measured need.
