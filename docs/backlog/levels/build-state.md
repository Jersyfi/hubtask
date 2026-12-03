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
| A-1 | medium | fourteen use cases' `state:` and *Today* describe closed stages as future work | **open**, see *What is left* |
| A-2 | low | specification README §7 names twelve test files that do not exist | **open**, see *What is left* |
| A-3 | low | 0453 builds two board indexes that 0458 drops again | fixed in `075a8387b` (choice 956) |
| A-4 | low | data.md says 0460/0463 take `ROW EXCLUSIVE` only | fixed in `ad678f3b8` |
| A-5 | medium | UC-WRK-47 check 8 has no correctly cited proof, no rule reacts to a rolled-up completion | **open**, see *What is left* |
| A-6 | low | `CapabilityProfile.go` comment says `MaxDepth` governs depth | **open**, see *What is left* |
| S-1 | low | `goals` grouping and filter read goals where Goals is off | fixed in `c6b697750` |
| S-2 | medium | `GET /levels` `position` shows gaps for a private hub's own levels | fixed in `2a6af83b0` |
| S-3 | low | `levels.shape_order` / `rank_order` name another hub's level | fixed in `2a6af83b0` (`levels.order_hidden`) |
| S-4 | low | `expand=parts_in` `others` counts unreadable hubs; T-36 does not name the exception | **open**, see *What is left* |
| S-5 | low | a change of an entry's level names a part's level the writer may not read | fixed in `4aa2b47f0` (`links.parts_rank_below`) |
| S-6 | medium | the move-to-hub previews probe a target hub the caller may not write | fixed in `bfbe81b03` |
| T-1 | low | a structure write tells shape and rank of another hub's level before `levels.unknown` | fixed in `92d7bbd27` |
| T-2 | low | `ladders_broken` counts ladders of places the caller cannot read | fixed in `4aa2b47f0` |
| T-3 | medium | roll-ups take every row of a paged grouping as anchors, unmeasured | **open**, see *What is left* |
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
| D-11 | low | UC-WRK-50 links into `build-state.md`, removed when the pull request opens | **open**, see *What is left* |
| D-12 | low | the options run's evidence is cited only from `stages/s3.md` | **open**, see *What is left* |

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

### What is left (next worker)

1. **T-3 roll-up**: add the grouped worst case to `test/load/views_test.go` (`viewsPaths`):
   `group_by parent`, `limit_per_group 200`, three or four `rollup` fields, over a shape with
   up to 200 groups of 200 rows (the views seed's parents hold few children; widen it or choose a
   grouping whose groups are large), measure with `make capacity`, compare with the roll-up budget
   (`rollup_page` 40 ms database time, security-performance.md §3, observability-reliability.md
   §13.2); keep or bound (roll-ups on the page's first 200 rows, or refuse `rollup` with a paged
   grouping), record the figure.
2. **A-5**: re-cite `TestALeafTwelveDeepCompletesEveryAncestor`
   (`core/application/service/work/CompleteWorkItem_test.go`) as UC-WRK-47 check 8; add a test,
   test first, in which a rule on "completed" runs for the twelfth ancestor; fix
   `apps/webapp/e2e/levels390.test.mjs`'s "check 8" comment to the check it walks.
3. **A-1**: move the use cases, per the read-only research of this pass (gate rules in
   `tools/checkdocs/usecases.go`: `verified` needs every check cited by a file in its own
   `checked_by`; `built`/`verified` have no *Today*; `built` counts uncited checks against the
   ratchet `uncitedBuiltAtMost`, so a use case goes to `verified` or stays `partial`):
   - UC-WRK-47 → verified: add to `checked_by` LadderGate_test.go, level_repository_test.go,
     levels_doors_test.go, e2e/levels.test.mjs, src/lib/data/levelorder.test.ts,
     ladder_change_test.go, board_level_change_test.go, level/Preview_test.go,
     cmd/hubctl/ItemLevel_test.go, config/Levels_test.go, work/Level_test.go, work/Ladder_test.go,
     work/CompleteWorkItem_test.go; cite "UC-WRK-47 check 3" in Ladder_test.go (:48/56), "check 9"
     at Level_test.go:222/230/324, Ladder_test.go:48-49/:181, level_repository_test.go:142;
     levels_doors_test.go:163 to "UC-WRK-47 checks 2, 10, 12 and 14"; delete the 14 *Today* lines.
     Check 9's server-side lock of the `levels` setting has no test of its own (only `views`,
     container_structure_test.go:367) — add one or keep the line.
   - UC-WRK-48 → verified (all six cited). UC-PLN-06, UC-FLW-01 → verified (cited; delete the
     *Today* line; cite PLN-06/2 in levelviews.test.mjs:678 and Sprints_test.go:499, FLW-01/1 in
     EntryTypeLevelKey_test.go:38, entry_type_level_key_test.go:25, levels.test.mjs:273).
   - UC-DOC-17, UC-DOC-18 → verified: cite "UC-DOC-17 check 8, UC-DOC-18 check 7" at
     e2e/posts.test.mjs:26.
   - UC-SVC-09 → verified: cite check 7 in approvalsinbox.test.mjs and navigation.test.ts:134,
     add navigation.test.ts to `checked_by`. UC-GOL-04 → verified: cite check 24 at
     goalswalk.test.mjs:202 and Insight_test.go:45. UC-DOC-07 → verified: add
     setting/ModuleGate_test.go (:413) and e2e/notesbase.test.mjs (:201-222) with check 6.
   - Stay partial, *Today* reworded without a stage: UC-WRK-50/13 (web half; add
     e2e/moduleswitch.test.mjs to `checked_by`), UC-DOC-19/7 (portal requester), UC-SVC-08/7
     (StepDialog.svelte offers an approval regardless of *Approvals*), UC-SVC-10/3
     (ProfileView.svelte offers delegation only with the desk), UC-CNV-05/5, UC-CNV-09/7
     (BoardCanvas.svelte has no option check), UC-GOL-03/11 (roadmap has no level choice),
     UC-WRK-23/11 (AddViewMenu offers every layout), UC-WRK-05/2, 9; delete UC-WRK-05/11, 13 and
     UC-WRK-17/2, 3 (proofs: boardlevels.test.mjs, freeviews.test.mjs, placeViews.test.ts,
     boarddrops.test.mjs), keep UC-WRK-17/6.
   Each line checked against the code before it moves; the research did not run the gate.
4. **A-2**: specification README §7 (lines ~193-380): point each "Proven by" at the file that
   exists (s1.md premise 80 and s4.md:43-62, 468, 1006 name eight; `ladder_change_test.go`,
   `config/Plan_test.go:266-289`, `level_repository_test.go:31`, `config/Levels_test.go:232-243`
   for the other four, found by the architect).
5. **A-6**: `core/domain/model/work/CapabilityProfile.go:64` to "stored and answered for API
   compatibility, not read for placement (L-3)".
6. **S-4**: name the `expand=parts_in` `others` count as a decided exception in security.md T-36
   and security-performance.md §3.
7. **D-11**: move what UC-WRK-50 needs of the inventory into the use case or the specification,
   repoint `UC-WRK-50…md:69`; grep every link from lasting documents into `docs/backlog/levels/`
   that `build-state.md`'s removal or `stages/`'s would break.
8. **D-12**: one sentence in observability-reliability.md §13.2 for the options run
   (`docs/evidence/levels-s3-1000000-2026-11-29.md`: 0460 in 0.3 s, `hubs_using` P95 23 ms, P99
   1 121 ms) and the `8082009fc` figures above.
9. Then, one after another in the background: `make gate-integration` (the changed
   `ListLadders` repository method is covered by `test/integration/level_repository_test.go`,
   not yet run), `make gate-data`, `make gate-upgrade`, the roll-up load path.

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
