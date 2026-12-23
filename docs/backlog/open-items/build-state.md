# Open items — the build record

The memory of this run. Every worker reads it first. At the end it becomes the pull request's
description and is removed in its own commit. The concept is [`README.md`](./README.md), the
steps are [`specification/build.md`](./specification/build.md).

## 1. How this build runs

The owner's word of 2026-12-19: "Everything is approved as proposed", "Ship everything else", and
no further issue is created out of this round; whatever comes up is handled inside this run
([`README.md`](./README.md) §6, "The release").

- **CI:** the owner named no other way, so `build-concept` holds: one CI run by hand at each
  checkpoint, and CI again when the pull request leaves draft.
- **The demo:** a fresh database and server on the pushed head, after the final runs.
- **The urgent start** (point 72, route A): #1982 and #2030 are task pull requests of their own on
  `main`, before stage 1. This branch takes `main` in once both are merged; its migrations start at
  0481.
- **The page restore** (point 73): Part 1 is built in stage 5. Part 2 is built after it, once a
  review of its own has passed.
- **The skill change** to `run-concept` is not part of this run's build; the owner reads it at the
  end.

## 2. Which local checks run where

| When | Checks |
|---|---|
| Every commit | `make check` |
| The end of a server stage | `make check`; `make generate` with no diff; `make verify`; `make gate-integration`; `make gate-data`; `make gate-upgrade` |
| The end of a screen stage | the above where server code changed; the pnpm chain `build`, `lint`, `typecheck`, `test`, one at a time; the stage's `make e2e SUITES="…"`; from stage 6 on the whole `make e2e RECORD=1` and `make gate-walks` |
| Measurements | `make gate-load`; `make capacity` for every new query path, against the specification's budgets |
| After the last stage | `make verify`; `make gate-integration`; `make gate-data`; `make e2e`; `make gate-pr` |

Never two full runs at once, and nothing beside `make gate-selftest`. Each gate runs on its own
line. A long run goes to the background and is awaited by its notification. A flaky test is run
alone five times and its cause is found and recorded; it is never retried until it passes.

## 3. Rules for every worker

- Read `AGENTS.md`, the `AGENTS.md` of every directory you touch, this file, your stage file, and
  the specification sections and scenes your brief names.
- The mockups ([`mockups.html`](./mockups.html)) are the specification: every visual detail binds.
- Report only what you checked, ran or looked at. Say what did not run.
- One concern per commit, a Conventional Commit title, the trailer `Task: open-items`, pushed when
  `make check` is green on that exact tree. No amend, reset or stash.
- See each test and walk red on an assertion before its code; report each one that was not.
- A use case's *Goal*, *How to check* and *Where it ends* change only as [`README.md`](./README.md)
  §5.2 words them.
- A finding outside your step: fix it on the branch in its own commit when it is one small step.
  Otherwise write it under *Not done* in your stage file. Never open an issue.
- An item "for the owner" is only an item of `AGENTS.md`, "What you do not decide yourself". Name
  it in your report; the orchestrator triages it at once. Decide everything else and record the
  choice with its reason.
- Write only your stage file, your stage's row in §4 and §5 here. Wrap at 100 characters.
- Hand over before your context passes about 250,000 tokens: update §5, commit, push, leave the
  tree clean.

## 4. Steps

| Stage | State | Record |
|---|---|---|
| 0 Housekeeping on GitHub | closed (2026-12-19) | no stage file: nothing on the branch |
| U.1 Import kinds (#1982), own pull request | closed (merged 2026-12-19) | its pull request |
| U.2 Files claimed (#2030), own pull request | closed (merged 2026-12-20) | its pull request (#2035) |
| 1 Supply chain and CI | closed (2026-12-20): CI by hand green on `5747b2eb1` (run 50685535959); open with the owner: alert 153 | `stages/s1.md` |
| 2 Files, erasure and privacy | closed (2026-12-20): CI by hand green on `5747b2eb1` (run 50685535959) | `stages/s2.md` |
| 3 Audit trail, managed database, restore, recovery doors | closed (2026-12-20): CI by hand green on `5747b2eb1` (run 50685535959); open with the owner: the single mode's words, the read across gone workspaces, a guest as owner | `stages/s3.md` |
| 4 The copy on the device and the offline queue | closed (2026-12-21): CI by hand green on `0e09aa482` (run 50759855037, the Android shell job on its second attempt: the package server had refused a download); open with the owner: `:reorder` of a collection asks at its hub, queued edits after a restore that replaces a workspace | `stages/s4.md` |
| 5 Live documents and the sync engine | in progress (2026-12-21): cut; 5a built and its review answered; 5b steps 4 to 7 built, their review and its second review answered, the paths of a kept change held by tests; steps 8 to 11 built with their walks; the review of step 8 and 9 answered whole; the fifth review answered; steps 12 and 13 (part 5d) built; the sixth review answered; step 14 built (reads still owed per hub for the owner); the seventh review answered; steps 15, 16 and 17 done; the eighth, the ninth and the tenth review answered; next the checkpoint's CI result | `stages/s5.md` |
| 5p1 Page restore, Part 1 | in progress (2026-12-23): p1 to p7, the trials, done; p8 to p15 built (contract, 0489 and 0495, domain, service, doors, erasure, archive, retention), the second interim review answered, p16 (the connection) built; the release gate wired only after p18 (C-169); review a's finding 2 and p17 (the client) built, the third interim review answered; next the fourth interim review (p17), then p18 | `stages/s5.md` |
| 5p2 Page restore, Part 2, after its own review | open | `stages/s5.md` |
| 6 Design system, accessibility, phone, messages, tour | open | `stages/s6.md` |
| 7 Search, import, the inventory's speed | open | `stages/s7.md` |
| 8 Convergence | open | `stages/s8.md` |
| Final runs | open | §7 |

## 5. Next step

State on 2026-12-23:

- Stage 5 (`stages/s5.md`): the cut, 5a's steps 1 to 3 and the review of 5a answered (one more
  defect found and fixed: an upload refused by a busy server or a lapsed sign-in lost its file);
  5b's steps 4 to 7 built — the trial (second outcome), the contract's description, `102` and
  the relay's stamp, the editor's parts and final refusal; the review of 5b answered, nine
  findings, each fixed (`s5.md`, *Reviews*, C-120 to C-124). The second review of 5b answered after
  the paths of a kept change were written and held by tests (`s5.md`): eight findings fixed, C-128
  to C-133 - a removal only from its live owner, a deletion kept until a hand-out holds it, a
  quota refusal after a restaging bounded, the local refusal synced, live changes carried in runs,
  a leave's sweep in order. Step 8 built (the too-large state with *Try again* on the page and
  the board, a reader told of private mode); step 9's server half built (migration 0490, the mark,
  retention, the feature key; C-136). The sixth worker: the naming body without `name` takes the
  name away again (C-138), two scene differences fixed, step 9's web app (the mark sent with the
  name, C-139; seconds and the mark's words), step 11's four changes with unit tests (its walks
  open), the review of step 8 and 9's findings 3, 5, 6, 7, 9 answered (`s5.md`, *Reviews*).
  The seventh worker: the review's findings 1, 2, 4 and 8 answered (C-141: a quota refusal is
  the server's `capacity.media_bytes`, each wait under a new key, a file refused for quota keeps
  its bytes until sent again or dismissed, every refused file says whether it is on the device;
  two tabs keep their live records apart, and each record its count). The eighth worker: step 10
  (`unavailable_reason: TRASHED` for a reader of the trashed place, a restricted page for its
  readers; the card, chip, links list and page; C-142, P-S5-19) and step 11's walks in
  `whiteboardpeers`. The ninth worker: the fifth review (`s5.md`, *Reviews*), the path tables
  extended first (a23 to a30, c1 to c10, table (d)): a kept file offers *Dismiss*, an opening
  takes the other tabs' records over and counts each change once (C-143), *Send again* runs once,
  a lone refusal is shown, one's own drop holds a follow (C-144), records taken are sent under the
  bound, an attachment refused after its upload says the file is gone, the focus of scenes
  `live-follow-ends` and `live-restore-message`. The tenth worker: the fifth review's finding 6
  (a marked version read by its time, C-146), step 12 (reads against direct writes, isolated
  listeners, `onListenerError`; C-145) and step 13 (an embed's failed head with *Try again*,
  `LiveBlock`'s new props; C-147). The eleventh worker: the sixth review whole (`s5.md`,
  *Reviews*): a tab forgets another tab's key in one step of the store (`Storage.deleteIf`), a
  store refusing the words is said (C-148), a follow is held through a sleep or a clock jump and
  keeps its bar, a trashed card says so in the list, the panel's acts on a kept file (C-149).
  The twelfth worker: step 14 (`expand=viewer` on the hub list, `CountPagesToReviewByHub` with
  `<=` and no index, a review making the hub list stale, the sidebar, Today, the palette and a
  hub's role read from `viewer`; C-150, C-151); one read per hub stays on every screen and two
  more on home (for the owner). Step 16 in part (`checked_by` of UC-CNV-01, 05, 06).
  The thirteenth worker: the seventh review whole (`s5.md`, *Reviews*): the installed app's
  compare-and-delete is one statement of the shell (`copy_delete_if`), a read held behind a write
  that never reached the server is shown (after a timeout read again once), a read during a queued
  push is held, a failed embed's region is named by its failure, a queue listener's throw fails no
  write; `make gate-upgrade` and `make gate-compose` ran green. For the owner: a second launch of
  the installed app on Windows and Linux is a second process over the same copy.
  The fourteenth worker: step 15 (#2015 measured and its waiting state built, C-153; #2021
  measured, nothing to build), the hub list's `viewer` reaching the client at last (C-152: step 14
  had no effect on a real server), the 80-hub observation explained as the walk's own (C-154), the
  rest of step 16, step 17's budget (the proposed bound stands, C-155), and page restore Part 1
  prepared (`s5.md`, "Page restore Part 1: before the build").
  The fifteenth worker: the eighth review whole (`s5.md`, *Reviews*): an operation in two
  simultaneous pushes is applied once (C-156; `d41224501` stands alone and applies on `main`),
  *Make private* in the sidebar on every screen (C-157), the hub list named wherever `viewer`
  moves (C-158), no review count of a page its owner may not read (C-150).
  The sixteenth worker: the ninth review whole and the one red job of CI run 51216162592 (`s5.md`,
  *Reviews*): another person's page saves read the hub list at most twice a minute (C-159), the
  phone's account sheet no longer asks without end which workspaces answer (`a4569e118`; `main`
  has that loop too), a first read awaited behind a write is answered (C-160).
  The seventeenth worker: the tenth review whole (`s5.md`, *Reviews*): the question which
  workspaces answer is not asked again after a refusal, the review count is not read offline, a
  `refresh` behind a failed write or push held by tests.
  Checkpoint 5a to 5d (2026-12-23): CI run 51227930386 by hand is green in every job on
  `2958bd91e`; the orchestrator's `make check` is green on `ec2d93096`, whose five commits after
  that run change the web app, tests and documents and have not seen CI.
  Page restore Part 1, its first builder: steps p1 to p7, the seven trials (`s5.md`,
  *Measurements*, P-S5-32 to 37, C-161 to C-163). The design stands. T-2 came out with its third
  outcome, so p19 with 0496 and 0497 is to be built: the snapshot's bound 32 MiB, the narrower
  check dropped in 0496. p17 and p18 seed a read-only editor with content that brings
  its blocks' identifiers (P-S5-35, 36), and leave out an answer that holds only deletions the
  server handed out (P-S5-32).
  Its second builder: the web app's one store for an account (P-S5-37 fixed, held by walk
  `pagerestart`), then p8 to p11: the contract, migrations 0489 and 0495 with the guarded
  statements, the domain, the service (P-S5-38 to 40, C-164 to C-169). Nothing of it acts yet: the
  service's gate is not wired, the connection passes generation 0 and states nothing.
  Its third builder: `main` merged in, p12 to p15, and findings 1, 3, 6, 7 and 8 of the interim
  review (`s5.md`, *Record*, P-S5-41 to 45, C-170 to C-174). No step and none of these findings is
  left open. Next, exactly: `make verify`, `make gate-integration`, `make gate-data`, `make
  gate-upgrade`, the pnpm lanes and `make e2e SUITES="pagerestart pageseed pageopen livechanges
  meanwhile devicelist" RECORD=1`, none of which ran on this package; then p16, the adapter, which
  decides findings 4 and 5 (`s5.md`, *Not done*). The gate (`Random`, `Floor`, `GateMigration` 489
  on the one `liveDocuments` of `cmd/server/main.go`, with the announcement it brings) is wired in a
  commit of its own after p18, once the web app states and names the generation; p16 and p17 set it
  in their tests (C-169, C-171). Finding 2, the browser's store that never recovers, comes before
  p17.
  Its fourth builder: the second interim review whole (a restore brings no live document back
  without its page or board, `2fb63a18b`, which `main` needs too) and p16, the connection, with
  findings 4 and 5 (P-S5-46 to 49, C-175 to C-179).
  Its fifth builder: the first interim review's finding 2 (the browser's store opens again; the
  installed app's store leaks nothing, measured) and p17, `live.ts` (P-S5-50 to 53, C-180 to C-184,
  path rows a37 to a54). Next, exactly: p18, the page editor and the board, which take up `onMoved`,
  `after`, `onLost`, `onSeed`, `onSeedTooLarge` and `generation` as the last entry of `s5.md`,
  *Record*, lists; then the gate, wired in a commit of its own.
  Its sixth builder: the third interim review's findings 3 and 5 to 11 (C-185, C-186); p18 was read
  for and not begun (`s5.md`, "Page restore Part 1: p18, before the build"). Next, exactly,
  in the order of `s5.md`, *Reviews*, "The fourth interim review of 5p1": finding 1 (`#takeOver`
  takes `#told` before it loads); 2 and 3 (`forget` says whether it deleted, only that is told); 4
  (nothing taken in again after a told move); 6 (tests for the unheld cells); 5 (decide and
  record); then p18 with findings 7 and 8, each with a red test; 9 to 15 where touched; the
  stand-in server made to answer as `Handler.go` does. Only after 1 to 4 and p18 the gate, in its
  own commit, then p21. Beside it, the orchestrator's: the
  two pull requests to `main`, #2046 and #2047, each merged once its CI is green:
  `fix/sync-operation-applied-once` (`d41224501`, `aabdc3659`, `334f279f5`) and
  `fix/webapp-account-sheet-asks-once` (`a4569e118`, then `324b00428`); `main` merged into this
  branch since (`8dc18802c`). Open under *Not done*: the focus and the glyph on the import's *Try
  again* (stage 6), a reservation whose process died, the store rewritten per offline keystroke, the
  server storing an update it cannot apply. For the owner (`s5.md`): an awareness identifier is
  unique per process only, a refused claim is not told to its client, live words a tab closes on,
  sign-out deleting kept words unasked, and a file whose staging the server would not delete holding
  back what follows it.

- Stage 4 (`stages/s4.md`): steps 1 to 9 built, P-S4-21 fixed, the interim review of steps 1 to 7
  and checkpoint 4's review of steps 8 and 9 answered, and the re-review of its fixes (*Reviews*).
  CI run 50706611598 failed `treerank` (fixed, C-113), `scrollbar` and `meanwhile`: `meanwhile`
  was a walk's wait that never waited (fixed, C-119; the refused save's words with it, C-117 and
  C-118); `scrollbar`'s hang is not found and now names itself (`s1.md`, *Record*). CI run
  50728015873 failed two tests: a walk that read clocks its own queue deleted (C-125) and a walk's
  words for *Save as template* refused offline (C-126); the local browser run found a board's seed
  counted as a waiting change (C-127). All fixed (`s4.md`, *Reviews*, *Record*); `make
  gate-upgrade` could not run here, Docker having no address pool left. Next, exactly: one CI run
  by hand. Open under *Not done*: `meanwhile`'s "a description edited again" walk, the
  waiting mark against the scene (a design-system change, for stage 6), the toast while a move
  waits (for the demo), the filing sweep after a snapshot that skipped a kind (left unbuilt).
  CI run 50742134224 failed three jobs: the stand-in of the navigation walks answered a figure
  without `today` (C-135), the image's smoke read a shipped script as binary (C-134, `s1.md`),
  and the webview's apt install timed out on the runner; the first two are fixed. For
  the owner: `:reorder` of a collection now asks `STRUCTURE` at its hub; queued edits win over a
  replace from a backup (named, not built).

- Stage 3 is built (`stages/s3.md`, *Record*). Steps 1 to 12 are built or measured; #1584
  builds no index and no rewrite in this run (C-76). Step 13 is built: #1407 in the web app
  without the two `ask_yourself` keys and the keys of P-S3-28, which wait for the owner (`s3.md`,
  *For the owner*, C-80). The interim review of steps 1 to 10, checkpoint 3's review and its
  re-review are answered (*Reviews*). Next, exactly: a green CI run; run 50679008669 failed two
  browser tests, `adminreasons` and `whiteboardwork`, fixed in this package (`s2.md` and `s3.md`,
  *Record*). Two more questions wait on the owner there: the read across gone workspaces where
  the owner bypasses row level security, and whom the machine may name owner. If the owner
  declines the read, `multi-tenancy.md` §2.1's paragraph on it and the code it describes go out
  together; the concept's pull request does not leave draft before that answer.
- The browser job's hang (the owner's finding from stages 1 and 2's CI run) is fixed in
  `2e8678b06`: each walk bound at ten minutes, the shard ends with its last test (`s1.md`,
  P-S1-10, C-77). The next CI run shows it on the runner.

- Stage 1 is done by the worker: point 25 is built as the owner decided (`98ff64699` the storm
  paced, `f957c6903` the nightly's storm reports and does not fail it; C-60, C-61), measured in
  `stages/s1.md`, *Point 25 built*. The paced storm does not go red reliably with the tenant share
  switched off: a question for the owner with §8's concept (*Not done*).
- Next: the orchestrator's check; then one CI run for stages 1 and 2 together; then stage 2's
  cut.
- Alert 153 waits on the owner (`stages/s1.md`, *Not done*).
- Stage 2 is done by the worker: the fourth fix review and the third's leftovers are answered in
  `stages/s2.md`, *Reviews* (`f7b82da29` to `fd6660d31`); the final gates ran green on
  `fd6660d31` (*Record*). The fifth fix review is answered (`42dbd79b0` to `fbfbd217f`, C-62,
  P-S2-27); the final gates ran green on `fbfbd217f`. The sixth fix review is answered
  (`524a2528b` to the record, `stages/s2.md`, *Reviews*). Next: the orchestrator's check, then
  one CI run for stages 1 and 2.
- For stage 6: the design system's `Banner` gives its warning tone `role="alert"`; the privacy
  case's waiting banner needs a status read in the page's order (`clients.md` §2). A `role` (or
  `live`) property on `Banner` that leaves today's users as they are, with its story and test, then
  `PrivacyCaseView.svelte`'s banner passes it.
- Also for stage 6: `UploadField`'s refusal differs from the scene `pictures-refused` (the target
  drawn red, no warning icon, no upload icon on the button; `s2.md`, *Not done*). And
  `UploadField` needs a polite live region for its `error`: `PictureField` and `DeskLogoPanel`
  have the refusal said only by moving the focus to the upload, so a refusal that arrives while
  the focus is already there is not said again. The walks `settings` and `container` hold the
  focus and the description; the announcement is for the component's own test.

## 6. Decisions

Every owner's point of [`README.md`](./README.md) §6.1 is decided as its recommendation says, on
2026-12-19, by the release. No `decision` issue is opened for a point that had none; the record is
the release paragraph of §6 and reaches `main` with this pull request.

| Point | Answer | Built in |
|---|---|---|
| 72 | route A: two task pull requests first | U.1, U.2 |
| 2 | a wrongly marked file comes back, from one release after the counting ships | U.2 (#2035) |
| 6 | release v0.11.0 now, apart from the concept | after U.1 and U.2 merge |
| 73 | Part 1 now, Part 2 later with its own review | 5p1, 5p2 |
| 1 | the count is the owner's to run | stage 0 asks |
| all others | as recommended | the stage each point names |
| — | 2026-12-20: the third review of stage 1 found ten things; 4 to 10 are fixed (`b1a381014`, `c128a311b`, `500d6ff1d`, `7f2d25873`, `e742d84b8`, `f67a3ec97`, `98c094449`, the record); 1 to 3, the storm's bound near its limit and never run on CI and the second storm's floor never run, keep stage 1 in progress | stage 1 |
| 6 | 2026-12-20: found while preparing v0.11.0 and handled as own pull requests against `main` before the tag, no issue opened: #2038 (the dompurify override, the same hunk as this branch's), #2039 (a client that reads a board through an older server neither seeds nor saves it); the notes of #2031 brought to `main` at `ed6f794e9`. The tag waits for these three | before the tag |
| 6 | 2026-12-20, the owner: the step from v0.10.2 to v0.11.0 is stop-then-start, not a rolling update, and the notes say so (#2031). #2039 is closed unmerged. The rule that a release runs beside the one before does not change | before the tag |
| C-62 | 2026-12-20, the orchestrator: an older installed app against a new server leaves the copy a person removed until they remove it again after the next pull; the app's update is the remedy. The server-side removal of a copy stays rejected for C-62's reason. The owner may overrule it | stage 2 (`stages/s2.md`, brief item 7) |
| 25 | 2026-12-20, the owner: the proposal is accepted to get #1762 running — factor 2 stays and the storm's clients are paced. Load tests do not belong in CI: they run on the integration server, which stands and is not built up for every run. Until §8's concept moves them there, the nightly's storm reports its numbers and does not fail the nightly (the orchestrator's reading of the two sentences together; the owner may overrule it). Built in `98ff64699`, `f957c6903` (`stages/s1.md` C-60, C-61) | stage 1 |

## 7. Final runs

Empty until the last stage is closed.

## 8. After everything else: the owner's task of 2026-12-20

The owner asked on 2026-12-20 for a second concept, worked out with `run-concept` once everything
else of this run is done. It is recorded here so that a worker who resumes finds it. Nothing of it
is built before its own concept is released.

The topic, in the owner's sense:

- A complete study of the storm test behind #1762: the test, the changes made to it and around
  it, what went wrong since, and what is learned from it. Measured on 2026-12-20
  (`stages/s1.md`, *Point 25 built*): the paced storm holds the neighbour within factor 2, and it
  does not go red reliably with the tenant share switched off. The one quiet native run with the
  share off went 24 -> 50 ms, over factor 2, and stayed green only by the 50 ms floor; it is one
  run. That four workers hold at most four bulks in flight against a share of two is the
  hypothesis for why, not measured: a storm with more workers was not built. Whether the storm
  gets more paced workers than the share admits, so that a missing share turns it red, is this
  concept's question.
- Which tests run where. Load tests, and every other kind of test for which it makes sense, run
  on the integration server: a real environment that stands, is checked constantly and is learned
  from, instead of one built up anew for each run. How it is configured today is to be read, not
  assumed. #1309 (the review of the merge flow) belongs to the topic.
- Only tests that pay: what a real scenario shows. No test against a concurrency problem nobody
  has shown, and no test that costs time and brings nothing.
- What the repository documents today about how a test, a CI job, a walk or a load test is
  written and where it runs, whether that knowledge is decided anew each time, and whether a
  skill makes sense for it.
- A study of this run itself — why its checks, reviews and fixes went as they did — for what it
  teaches.
- The aim: development that is as safe as it can be (the independent review by a fresh agent
  before every merge among it) with a CI that is as safe and as short as it can be; the balance
  between the two is the concept's question.

How it is to be done: every finding and every plan is proven by what was read, run or measured;
nothing is guessed. The concept presents its architecture as diagrams in its mockups, and its
review is a short report that reads easily.
