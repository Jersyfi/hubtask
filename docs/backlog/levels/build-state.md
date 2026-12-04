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

**Next step (S14):** the open items of *Final runs*, "What is left", below; then the rest of the final runs before the push (concept coverage; role reviews — architect,
DevOps, operations, security — each finding fixed; UI/UX with full and empty content; functional and
performance tests), then the push, one draft pull request and one CI run, then S14, as
[`specification/build.md`](./specification/build.md) §3 "S14" cuts it.

## Final runs

After S13, before the push. Four read-only role reviews of `8082009fc` found 27 findings, none
high: architect and concept coverage (A-1 to A-6), security (S-1 to S-6), security, second half
(T-1 to T-3), DevOps and operations (D-1 to D-12). `make gate-load` and `make capacity` (10⁶
entries, 200 workspaces) ran green on `8082009fc` beforehand.

| # | Weight | Finding | Answer |
|---|---|---|---|
| A-1 | medium | fourteen use cases' `state:` and *Today* describe closed stages as future work | fixed in `a589cf736`: ten `verified`, the rest `partial` with a *Today* that names no stage (premises 962-964, 966) |
| A-2 | low | specification README §7 names twelve test files that do not exist | fixed in `bd5e0ff75` |
| A-3 | low | 0453 builds two board indexes that 0458 drops again | fixed in `075a8387b` (choice 956) |
| A-4 | low | data.md says 0460/0463 take `ROW EXCLUSIVE` only | fixed in `ad678f3b8` |
| A-5 | medium | UC-WRK-47 check 8 has no correctly cited proof, no rule reacts to a rolled-up completion | fixed in `f468d6a61` (premise 961) |
| A-6 | low | `CapabilityProfile.go` comment says `MaxDepth` governs depth | fixed in `bd2ee5c12` |
| S-1 | low | `goals` grouping and filter read goals where Goals is off | fixed in `c6b697750` |
| S-2 | medium | `GET /levels` `position` shows gaps for a private hub's own levels | fixed in `2a6af83b0` |
| S-3 | low | `levels.shape_order` / `rank_order` name another hub's level | fixed in `2a6af83b0` (`levels.order_hidden`) |
| S-4 | low | `expand=parts_in` `others` counts unreadable hubs; T-36 does not name the exception | fixed in `f0256256d`: named as decided |
| S-5 | low | a change of an entry's level names a part's level the writer may not read | fixed in `4aa2b47f0` (`links.parts_rank_below`) |
| S-6 | medium | the move-to-hub previews probe a target hub the caller may not write | fixed in `bfbe81b03` |
| T-1 | low | a structure write tells shape and rank of another hub's level before `levels.unknown` | fixed in `92d7bbd27` |
| T-2 | low | `ladders_broken` counts ladders of places the caller cannot read | fixed in `4aa2b47f0` |
| T-3 | medium | roll-ups take every row of a paged grouping as anchors, unmeasured | measured in `972ddbd9f`; one statement for every key in `25134b0eb`, re-measured: still far over budget, **not bounded, for the owner** (choice 960, premises 967-970) |
| D-1 | medium | `INSIGHT` in a person's product lists breaks preference writes on an old pod | fixed in `0ab84f19c` (choice 957) |
| D-2 | low | old pods do not filter the new trash of five kinds | fixed in `134c43548` (release notes paragraph) |
| D-3 | low | 0466 without `lock_timeout` | fixed in `00d64386b` |
| D-4 | low | the following release "replaces the floor with 0451" would lower a new installation's | fixed in `ad678f3b8` |
| D-5 | medium | `queue.LevelMove`'s dedupe key grows past the btree tuple bound | fixed in `f50d16e71` |
| D-6 | low | nothing ties the templates' `requires_floor` to the gate's number | fixed in `48739c354` |
| D-7 | low | deployment.md §5 does not say a fresh installation cannot roll back | fixed in `134c43548` |
| D-8 | low | CONTRIBUTING lacks the second checkout, the demo password, `make demo-ladders` | fixed in `0b7ab04a1` |
| D-9 | low | = A-3 | fixed in `075a8387b` |
| D-10 | low | backup-restore.md §8.4 gives the wait to the operator, lists the wrong columns | fixed in `134c43548` |
| D-11 | low | UC-WRK-50 links into `build-state.md`, removed when the pull request opens | fixed in `4efc5853b` (choice 963) |
| D-12 | low | the options run's evidence is cited only from `stages/s3.md` | fixed in `fbd7da16b` |

### Premises and choices

- **956** (choice): 0458 keeps its two `DROP INDEX CONCURRENTLY IF EXISTS` though 0453 no longer
  builds the indexes, against the steering word "and their drop from 0458": a development
  database migrated from an earlier draft of 0453 (the demo stack among them) still holds them,
  and everywhere else the two statements find nothing. The comment says so.
- **957** (choice): while the levels' release gate is closed, `UpdateAccountPreferences` stores the
  three product lists without `INSIGHT`. The effect a person sees until the following release:
  Insight's first-visit mark can show again, and Insight's place in a reordered sidebar is not
  kept. `scripts/upgrade-session.sh` cannot carry the case: neither release's `hubctl` writes
  preferences. `TestInsightWaitsInThePreferenceListsForTheReleaseGate` proves both sides.
- **958** (premise): the move-to-hub previews were the only place that planned against a target
  the caller may not write; the real moves ask the target first and are unchanged.
- **959** (choice): a refusal of the rank order that would name another hub's own level answers
  `levels.order_hidden` naming only the level written; a create's and a move's `position` now
  count the levels `GET /levels?hub_id=<the level's hub>` answers, so `position` equals `rank` for
  a level in use. Tests changed on purpose: `TestAHubsOwnLevelIsListedToItsReaders` asserted the
  gap (position 1), now 0; `PartOf_test.go`'s two "downwards" cases now expect
  `links.parts_rank_below`, as do `HierarchyLadder_test.go`'s two "every part must rank below" cases.

- **960** (choice, for the owner): T-3 is measured and not bounded. `group_by_parent_200`
  (`test/load/views_test.go`): 200 epics of 200 stories, four number fields on every story and
  sub-task, eight callers. Without `rollup` P95 5 127 ms end to end, the grouping's statement
  572 ms; with four `rollup` figures P95 8 738 ms, `DescendantFigures` 479 ms a statement under
  auto_explain, four statements a call - against 40 ms for the roll-up and 120 ms for the grouping.
  Neither bound the steering named is built: the web app's list grouped by parent asks exactly
  this shape (`ContainerView.svelte:1252`, `limit_per_group: 200`; `listview.ts` `rollupsAsked`),
  so refusing `rollup` with a paged grouping, or answering it for the first 200 rows only, takes
  figures a person sees in UC-WRK-49 check 7 and the group heads of #s6 a (`AGENTS.md`, "What you
  do not decide yourself"); and the 200 heads, each with its subtree, stay anchors under both, so
  neither would meet 40 ms. The grouping without `rollup` misses SLO-2 by itself. Options for the
  owner: one statement for every key; a page size for grouped answers with figures; or a smaller
  `limit_per_group` in the web app's grouped list.
- **961** (premise): A-5's new test, `TestARuleOnCompletionRunsForTheTwelfthAncestor`, passed on its
  first run: the behaviour was there, its proof was missing.
- **962** (premise): the research's "delete UC-WRK-17/3" was false: `AddViewMenu.svelte` offers
  `ADDABLE_LAYOUTS` unfiltered, so a layout the workspace or the hub took out is still offered.
  UC-WRK-17 check 3 and UC-WRK-23 check 11 stay `partial` and say so.
- **963** (choice): the build's inventory moved from this file to `specification/clients.md` §8, the
  specification lasting beyond this record; UC-WRK-50 check 13 links there. No other lasting
  document links into this file or `stages/`.
- **964** (premise): UC-WRK-05's *Today* line for check 11 described an older text of the check; the
  check is proven by `boardlevels`, `freeviews` and `AddColumns_test.go`, now cited.
- **965** (finding, not fixed): `docs/evidence/COVERAGE-2026-09-18.md` (lines 412-861) still says of
  about thirty operations that their screen "is stage Sn of the levels build"; each needs its
  screen checked before the line changes.
- **967** (choice 960's answer, part 1): `DescendantFigures` reads each entry's subtree once for
  the dates and every key asked (`GROUPING SETS ((), (key))`), in `25134b0eb`;
  `TestDescendantFiguresAddUpWhatLiesBelow` adds two keys at once. Re-measured on the same seed
  (`fde4d1659`, eight callers, load average 5 to 13 on 14 vCPUs): `group_by_parent_200_rollup`
  P95 8 738 → 6 872 ms end to end, `DescendantFigures` one statement of 718 ms a call where four of
  479 ms ran. Still eighteen times the 40 ms budget: the statement runs one path range per anchor,
  40 200 anchors (40 000 rows and 200 heads), about two rows and seven value reads each.
- **968** (premise, part 2): the grouping's 572 ms has no wrong plan. Its auto_explain plan
  (`group_by_parent_200`) walks indexes at every step - `wi_board_on_level_status_idx` for the
  heads, `wi_parent_idx` per head, `work_item_pkey` per row -, and its cost is the 40 000 wide rows
  it answers: 40 000 lookups of the row, of its retention and of its visible custom fields, a final
  sort of 16 MB spilled to disk, 323 236 buffers. No index is added. Re-measured 531 ms, P95 5 134 ms
  end to end; where the rest of the end-to-end time goes is not measured call by call.
- **969** (premise, false; part 3 not done): the web app's list grouped by parent has no per-group
  *show more*. It pages the groups (*Show more groups*, `items.loadMoreGroups`); a board's column
  pages its cards (`items.loadMoreColumn`); a group of the list does not. Asking 50 rows a group
  would put rows 51 to 200 of every group out of reach, which is a change of what a person sees,
  so `limit_per_group: 200` stays (`ContainerView.svelte:1252`). Measured for the decision
  (`group_by_parent_50`, `group_by_parent_50_rollup`): P95 474 ms (statement 196 ms) and 1 579 ms
  (`DescendantFigures` 541 ms) - the roll-up stays over its budget because the 200 heads' subtrees
  and the 10 000 rows remain anchors. Already today a group of more than 200 rows shows its first
  200 with no way to the rest; its head's progress and figures are whole (the server's), and the
  estimate sum says *of those shown*. For the owner: a per-group *show more* in the list, then a
  smaller first page. Built by the steering's word: choices 973 and 974.
- **970** (finding, not fixed, by reading the code): the rows of groups read by *Show more groups*
  are not drawn. `EntryList` groups `items.inCollection`, which reads only the first answer's
  groups (`rowsOf`), while the later pages' groups sit in `#groupPages`; their heads arrive, their
  rows do not. Reachable only past 200 parents; no walk covers it; not run in the browser. Fixed:
  premise 972.
- **971** (finding 965's answer): the 38 rows of `docs/evidence/COVERAGE-2026-09-18.md` that named a
  stage of the levels build, or pointed to one, now name the screen and control (26 rows) or say
  that no screen sends the operation and which door serves it (12: `DeleteLevel`, the restore and
  history of releases, sprints, time records, goals and dashboards, `ListPostHistory`), in
  `d79a0b277`. Answered row by row in choice 975. The six history rows are now reached (choice
  977): `38f570808`, `d4a103e05`, `8db2432c3`, `fee5b962e`.
- **972** (premise, finding 970 corrected): the groups a *Show more groups* page brought were
  drawn with neither their heads nor their rows: the list draws a group from its rows, and the rows
  came from the first answer's groups alone. Fixed in `135772483`: the collection's rows are those
  of every page of groups read; the walk *beyond 200 epics* (`levelviews`, a fixture of 202 epics
  paged at 200 as the server pages them) fails on the build before the fix and passes after it.
- **973** (choice, premise 969's part 3): a group of the list grouped by the server pages its own
  rows, in `c6338d22c`: *Show more in <group> - n shown* under the group's rows reads the same
  question without the grouping, the group's key as a filter and its cursor as the cursor, 50 rows
  a page - `items.loadMoreColumn`'s machinery, shared (`#continueGroup`); no endpoint was added.
  A parent's group is named by `parent`/`ancestor.<key>` `EQ`, the group without one by `IS_NULL`,
  a goal's by `CONTAINS`. *Not available* and the entries serving no goal are named by no filter,
  so those two groups offer no *Show more*. `TestAGroupByTheParentIsContinuedByTheParentAndItsCursor`
  proves the continuation against the database for a parent's children and its parts in another
  place. The head's progress and figures stay the server's; a head that counts its rows (a level
  above, *Without <level>*) says *n stories shown* while more follow (`app.view.group_count_shown`);
  the estimate sum keeps *of those shown*.
- **974** (choice): the list grouped by a parent or a level above asks `limit_per_group: 50`
  (`ContainerView.svelte`), in `d7fc8b4b7`; grouped by goals it keeps 200, since
  the entries serving no goal cannot be continued. One thing a person sees changes: *Not
  available* shows its first 50 entries where it showed 200, with no way to the rest, because no
  filter names a parent the reader may not read. The load paths were not re-run: no server code
  changed, so `group_by_parent_50` and `group_by_parent_50_rollup` (premise 969) stand.
- **975** (choice, finding 971 answered row by row): concept §7.3 and UC-LIF-01's *Goal* ("whatever
  a person deletes waits in the trash ... put it back with one action") ask the restore, and the
  trash already listed the five kinds with a disabled *Restore*. Built in `73da69ea5`: *Restore* on a goal's, a
  dashboard's, a sprint's, a release's and a time record's row of `/trash`, each through its own
  `:restore` (`trash.restoreObject`), the kind filter offering the five; walk `trash`, UC-LIF-01
  check 6. The other seven are answered "no use case or scene asks for it; the operation serves
  the API and agents": `DeleteLevel` (scene #s3 draws no delete, only that archived levels do not
  count; UC-WRK-47 has no check for it; concept §4.2 states the server's rule `levels.in_use`), and
  `ListReleaseHistory`, `ListSprintHistory`, `ListTimeRecordHistory`, `ListGoalHistory`,
  `ListDashboardHistory`, `ListPostHistory` (concept §7.3 names *History* a base function of every
  object, but no use case check and no scene asks a screen for it; UC-LIF-01 ends with "No version
  history"; `hubctl` and MCP serve it). For the owner, if *History* in §7.3 is meant as a screen:
  six history panels, one per kind, as `CiHistoryPart` draws an object's. **Revised** by the
  steering decision of 2026-12-04: §7.3's *History* is a screen for every object, so the six
  histories are built (choices 976-979); `DeleteLevel` stays as answered.
- **976** (premise, false; fixed): the six histories said a field had changed when an update
  had only recorded it as it stood. An update records every field of a sprint, a release or a time
  record before and after, and `HistoryOutput` passed them all on: a sprint whose end moved read
  "name changed, goal changed". Fixed in `84d58a715`: a field whose open values agree, or whose
  sensitive fingerprints agree (both absent: empty before and after), is left out;
  `TestAnObjectsHistoryNamesOnlyTheFieldsThatMoved` fails before the fix. `hubctl` and MCP answer
  the same, shorter pages.
- **977** (choice, the steering decision of 2026-12-04): one pattern for the six kinds. *History* in
  the object's ⋯ opens `ObjectHistory` (`lib/history/`): a panel at the side, a sheet on a phone,
  the history read only while it is open, as `CiHistoryPart` reads it, so offline it says the
  read's failure as that part does. The ⋯ of a goal and a release, a writer's alone before, is
  every reader's now; the server refuses whoever may not read the object, and the client asks for
  nothing else. A post's ⋯ already held *History*, its words' versions, so its settings history is
  *Settings history* beside it. A time record's is its row's ⋯ in the week's table, offered also
  for a record that can no longer be changed; a phone's day lines carry no ⋯, so each has a
  *History* button.
- **978** (choice): the words. Every act the server records on these kinds has a sentence with a
  *You* form, every field a word, in both catalogues (`objecthistory.test.ts` reads the Go
  sources). A status, a release's state, a sprint's unit and a post's audience are named by their
  words, days as the reader writes them, minutes as h:mm, a collection, a hub, a kind of work, an
  entry, the goal a copy came from, the release open entries moved to and a corrected record by
  what the screen knows, anything else as "something you cannot see"; a name, a goal or a
  description only as changed. Entries moved are counted in the sentence; a step to the trash and
  back names no field. A post's change keeps only its four settings as they now stand (the trail
  keeps no earlier value), so the step lists them as set.
- **979** (choice): UC-WRK-50 check 19 is added by the steering decision's word, under the
  concept's base functions: the six histories from their ⋯ for whoever may read them. Proven by
  the walks `goalswalk`, `sprints`, `timewalk` and `posts` (each asks for a ⋯ item no build before
  its commit draws; not run against those builds) and,
  for the reading rights, by the server's history tests and
  `test/integration/object_history_refusal_test.go`; the use case stays `partial` (check 13).
- **966** (premise): UC-DOC-07 check 6 is cited by `notesbase`'s *My notes* walk, which runs with
  Planning on and the Wiki off, and by `ModuleGate_test.go`, which holds the notes' operations to
  no product; no walk runs with every product off.

The independent review since S13 (`e0940cbfe`..`21f4ab313`) found four low findings; answered:

- **980** (finding 1, premise false; fixed): with `?hub_id=H`, `ListLevels` answered a workspace
  level's `position` counting H's own levels, while its change counts the workspace's alone
  (`writerSees("")`); sent back unchanged, a workspace level moved below H's level, or was refused.
  And `RankOrder.Seen` moved a level sent to the position it already held past an unseen level
  next to it. Now the list answers each level's `position` as its change counts it, and a level
  sent to its own position keeps its place, in `4e586aa5f`; `TestAListedPositionSentBackLeavesTheLevelInPlace`
  and two new cases of `TestAPositionAmongTheSeenLevels` fail before the fix.
  `TestAPositionCountsOnlyTheLevelsTheWriterSees` changed on purpose: it asserted `position` equal
  to the list's index for a hub's list, now the change's number. The openapi text says when
  `levels.order_hidden` is refused: only where the shape order or a level's children would break
  against another hub's level. The comment on `placedByLadder` said a workspace level's create
  counts hubs' own levels; it does not.
- **981** (finding 2): the `DeleteLevel` row of `docs/evidence/COVERAGE-2026-09-18.md` gives
  decision 16's reason, *omitted — no human surface*, with choice 975's ground: no use case check
  and no scene asks for it, in `3a13ee5bd`.
- **982** (finding 3, not changed): the per-hub `RequireOption` calls in the goals grouping are
  theoretical; no run or measurement shows their cost, so nothing is built against it
  (`AGENTS.md`, "Style"). A batched read of the Goals module state is the answer if one does.
- **983** (finding 4): choice 974 (*Not available* shows its first 50 entries where it showed 200)
  stands under *Premises* of the pull request's description for the owner.

### Load and capacity on `8082009fc`

End to end through the binary at 10⁶ entries, 200 workspaces, P95 in ms, measured beside the
machine's other load (load average about 10 on 14 vCPUs); the budgets are database time, so an
end-to-end figure is an upper bound: views `list_level` 33, `progress_page` 43, `list_epics` 13,
`rollup_page` 53, `group_by_parent` 141, `group_by_ancestor` 199, `group_by_labels` 204,
`group_by_due` 27, `group_by_parent_wide` 279, `group_by_ancestor_wide` 268; levels
`board_on_level` 54; options `hubs_using` 25, `option_reach_*` 4-6. No path refused, no server
error. Raw JSON: kept by the steering session (scratchpad `final/cap/`).

### Gates of this pass

`make check` green on `075a8387b`..`ad678f3b8` (one run on the three), `f50d16e71`, `2a6af83b0`
and on the tree of `92d7bbd27`..`4aa2b47f0` (one run; its first run found two domain-service tests expecting the old code, updated in `4aa2b47f0`); `make generate` without diff; `make locales`
complete. Not run yet: `make gate-integration`, `make gate-data`, `make gate-upgrade`, the new
roll-up load path, `make gate-docs` separately (part of `make check`).

Second fixer: `make check` green on the tree of `fbd7da16b` (one run over `bd2ee5c12`..`fbd7da16b`;
the commits before it differ from it only in documents and test comments); `make gate-docs` green
(part of `make check`, and `go run ./tools/checkdocs` after each use case moved); `go test` of the
two new tests green, the lock's failing when the lock was taken away by hand;
`TestViewsAtScale` at 10⁶ with `HUBTASK_LOAD_VIEWS_PATHS=group_by_parent_200,group_by_parent_200_rollup`
and `HUBTASK_LOAD_EXPLAIN=1`, exit 0 (raw JSON in the steering session's scratchpad,
`final/rollup/`).
`make gate-integration` (with `level_repository_test.go`'s `ListLadders` and its cross-tenant test),
`make gate-data` and `make gate-upgrade` (v0.10.2 to `fbd7da16b` with this file edited, and back),
one after another, each exit 0; `make generate` without diff.

Third fixer (`25134b0eb`..`fde4d1659`): `make check` green on `25134b0eb` and on `fde4d1659`;
`make generate` without diff; `make gate-docs` green; `make gate-integration` exit 0;
`TestViewsAtScale` at 10⁶ with the four grouped paths and `HUBTASK_LOAD_EXPLAIN=1`, exit 0 (raw
JSON in the steering session's scratchpad, `final/after/`). Not run: the web app's checks and walks
(no web file changed), `make gate-data` and `make gate-upgrade` (no migration).

Fourth fixer (`135772483`..`73da69ea5`): `make check` green on the tree of `73da69ea5` (one run
over the four commits); `make locales` complete; `make e2e` of `levelviews`, `listrows`,
`levels390`, `boardbyparent`, `parentacross`, `freeviews`, `levels` and `goalgroups` on the tree
of `d7fc8b4b7`, and of `trash` and `levelviews` with `RECORD=1` and `make gate-walks` on
`73da69ea5`, each green; the two new walks fail on the build before the change;
`TestAGroupByTheParentIsContinuedByTheParentAndItsCursor` and `TestAGroupsCursorContinuesThatGroup`
against the database, green. Live on the demo at 1440 and 390: *Backlog nach Epic* asks
`limit_per_group: 50`; with the read rewritten in flight to one row a group, the real server's
cursors page each group (*Show more in <epic> - 1 shown* brings its two other stories, through
`parent EQ` and the cursor) and the page does not scroll sideways; the trash's filter offers the
five kinds. Not run: the whole `make gate-integration` (no server code changed; the new test ran
alone), `make gate-data`, `make gate-upgrade`, the load paths (choice 974).

Fifth fixer, the six histories (`84d58a715`..`fee5b962e` and this record): `make check` green on
the tree of this record (one run over the six commits; its first run found an unchecked type
assertion, folded into `84d58a715`); `make generate` without diff; `make locales` complete
(`app.history` 117 of 117); `make gate-docs` green; the web app's `pnpm test` (three time zones),
`lint` and `typecheck` green; `make e2e` of `sprints`, `goalswalk`, `timewalk` and `posts`, and
with `RECORD=1` then `make gate-walks`, each exit 0 (7, 26, 15 and 23 walks). Live on the demo (vite on this tree, the
server not rebuilt, so without premise 976's fix) at 1440 and 390, light, and dark sampled for the
goal, the sprint and the time record: *History* from the ⋯ of a goal and a dashboard (`nordlicht`),
a sprint and a release (`scrum`), and a time record (`nordlicht`, on a phone from its day line)
reads the history (200), draws who, when and the fields by their words, and scrolls nothing
sideways. Not run: a post's settings history live (no demo workspace holds a post, and none was
written); the panel offline; `make gate-integration`, `make gate-data`, `make gate-upgrade` (the
server change is one function with its unit test); the walks against the builds before each
commit.

The review's answers (`4e586aa5f`, `3a13ee5bd` and this record): `make check` green on the tree of
`3a13ee5bd` with this record; `make generate` and `make api-client` without a diff after the
contract text; `make e2e SUITES="levels levelviews levels390"` exit 0 (58 walks, none failed);
`make gate-integration` exit 0. Not run: `make gate-data` and `make gate-upgrade` (no migration),
the load paths (the list's `position` is computed, nothing read more).

### Next step

The steering session's full checkpoint, then the push. For the owner: choice 960 - the grouped
list at its bounds (one collection of 200 epics × 200 stories in a database of 10⁶ entries) stays
over budget after the three steps; ordinary sizes are within budget (gate-load baseline green);
fewer roll-up anchors would be a design change. Also choice 974 (*Not available* shows 50); choice
975's history half is decided by the steering session and built (choices 976-979).

## Decisions

The owner's open items, the steering session's triage of every choice marked for the owner, and
the owner's answers once given. Each answer is carried into the stage file and the code it
governs, and named here.

**Triage of 2026-11-29** (every choice marked for the owner up to S4 P12, each checked against the
code, the specification, the concept and the use cases):

- *Decided by the steering session* on 2026-12-01: the Wiki draws Lucide `book`, Agents `bot`
  (Lucide is already a dependency); Whiteboards keeps `frame`, Workflows `git-branch`.
- *Answered by the owner* on 2026-11-29, each carried as stated:
  - S9 choice 711, the product colours, answered on 2026-12-01 (decision page): the proposal,
    the navigation concept's colours everywhere, so a product has one colour on its row, its card,
    its head band and every tile. Landed in `879172ff7`, `333a97963`, `5958981ec` and `fbc8318fb`;
    s9.md choice 711 names what changed.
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

Moved to [`specification/clients.md`](./specification/clients.md) §8, where it lasts beyond this record.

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
