# "Open items" — analysis of stages 1, 7 and 8

Read-only analysis at `main` 05ba18b48 (2026-12-15), done 2026-12-17. Every statement about
today names file:line, a GitHub object read with `gh`, or a public registry read. Nothing was
built, run or tested; no `make`, `pnpm`, `go test`. Where something is assumed, it says so.

Earlier notes this builds on, re-verified where used: `validity-ci-security.md`,
`validity-clients.md`, `validity-core.md`, `today-issues.md` (all in the scratchpad). Two of their
premises are corrected below (marked **Correction**).

---

# Stage 1 — Supply chain and CI

## 1.1 Items

### Supply chain

**Dependabot alert #28 / #29 (dompurify medium and high), #30 (minimatch low)** — VALID, one step.
- Read today through the API (`gh api …/dependabot/alerts`): #28 GHSA-qm7q-q8h9-jg8q fix 3.4.18,
  #29 GHSA-hrxw-jjj6-2g2j fix 3.5.0, #30 GHSA-3924-r96c-gp9w fix 11.0.10. Exactly three open.
- dompurify 3.4.17 enters only through `mermaid@12.3.0` (`pnpm-lock.yaml:4080`), which
  `packages/editor/package.json:35` pins; mermaid is loaded lazily with `securityLevel: 'strict'`
  (`packages/editor/src/code.ts:85,96`, `libraries.ts:12`). No first-party use of DOMPurify
  (`git grep` in apps/ packages/ sdk/ finds none).
- #1941 does not fix it (validity-ci-security.md:32; the PR's lockfile keeps 3.4.17 — not
  re-read).
- minimatch 11.0.9 (`pnpm-lock.yaml:2048`); the override `minimatch@>=7.0.0 <11.0.1: ^11.0.1`
  stands at `pnpm-workspace.yaml:21`.
- Left: two overrides in `pnpm-workspace.yaml` (`dompurify@<3.5.0: ^3.5.0`,
  `minimatch@>=11.0.0 <11.0.10: ^11.0.10`), with the reason line in the comment block above
  them, `pnpm install`, the lockfile committed. Not checked: whether mermaid 12.3's own
  `dependencies` range admits 3.5.0 (node_modules is not installed in this checkout); if it pins
  `3.4.x`, the override still applies but a mermaid test must run (diagram rendering walk).

**RUSTSEC-2026-0649, -0650, -0659 (serde_json)** — VALID, one step plus one choice.
- `apps/webapp/src-tauri/Cargo.lock:3609-3610` serde_json 1.0.154; `Cargo.toml:34`
  `serde_json = "1"`, so `cargo update -p serde_json` (to ≥1.0.157) needs no manifest change.
- `.github/dependabot.yml` has five ecosystems (gomod, docker-compose, github-actions, npm,
  docker) and no `cargo`: no PR and no alert will ever come for the shell's crates.
- CI checks the crates with `cargo deny --locked check licenses bans sources`
  (`.github/workflows/ci.yml:1236`) — **not** `advisories`, so nothing in the repository reports a
  Rust advisory either. Scorecard (#81) is the only place they show.
- Left: the lock update; and a `cargo` entry in `dependabot.yml` (directory
  `/apps/webapp/src-tauri`, weekly, monday, `patch-and-minor` group, prefix `chore(deps)`),
  which `security.md:359` ("Dependency updates: Dependabot … grouped version updates weekly")
  already asks for of every dependency. Recommended: yes (§1.4 O-1.6).

### Open pull requests

| PR | Today (read 2026-12-17) | Left |
|---|---|---|
| #1941 npm patch-and-minor, 28 updates | red: `Workspace (design-system)`, `CI required`. The icon `bike` is mapped at `packages/design-system/build/icons.js:178` and offered at `apps/webapp/src/lib/workspace/look.ts:33`; lucide-static's newer release no longer has a `bike` icon. | On its branch: map the product's `bike` to lucide's new name (the new name not checked; read the lucide-static release notes or its `icons/` list), keep the product's name `bike` (it is a stored look value, `look.ts:33`), regenerate `src/icons/base.ts`. Then `make check`, CI. Merge is the owner's word. |
| #1940 pgvector 0.8.7-pg16 → 1.0.0-pg16 (3 compose files) | red: `Security gates` — stale, the run predates go1.27.5. | See "what must be tested" below. |
| #1939 Go patch-and-minor, 15 updates | red: `Licences` (`THIRD-PARTY-LICENSES.md is out of date`, validity-ci-security.md:34). | `make licenses` on its branch, commit; adds the indirect module `github.com/pandatix/go-abnf` (a new third-party dependency, indirect — named to the owner in the merge). |
| #1938 Docker base images (node digest, alpine 3.24 → 3.25) | no failed check, none pending. | Ready for the owner's merge word. |
| #1929 Actions, 7 updates | red: `Security gates` — stale (Go 1.27.4 base). | Rebase, CI. |
| #1926 pdfjs-dist 4.10.38 → 6.5.438 | red: `Workspace (webapp)` (svelte-check, 5 errors), `Shell (Windows)`, `The API client still generates`. | A major; see below. |
| #2032 (owner's draft) go-licenses GOROOT | draft, MERGEABLE, no check (draft). | Owner's own: `make check`, review, ready. Not this concept's to build; named because #1939's `make licenses` on a machine with an older installed Go needs it. |
| #2031 (owner's draft) v0.11.0 notes | draft. Its body: "The owner wants another round before the release; this draft stays open until that round is on `main`". | The release notes must carry whatever of this concept lands before the v0.11.0 tag (§1.4 O-1.7). |

**#1940 pgvector 1.0.0 — what must be tested.** Read on Docker Hub (public tags API): `pg16`
and `1.0.0-pg16` are one digest (`sha256:e6d8e5e3…`, pushed 2026-12-08) and equal to
`1.0.0-pg16-trixie`; the pinned `0.8.7-pg16` digest `484e8380…` equals `0.8.7-pg16-bookworm`. So:
1. **The fresh path is already exercised.** `test/dbtest/Postgres.go:77`,
   `test/load/stack_test.go:196`, `test/resilience/postgres_setup_test.go:83`,
   `cmd/migrate/up_test.go:56,115` use the floating `pgvector/pgvector:pg16`; nightly
   `matrix-postgres` uses `pg17` (`nightly.yml:152`). Since 2026-12-08 they run pgvector 1.0.0;
   CI `Integration (PostgreSQL)` was green on 05ba18b48 (run 49606360638). So every migration
   (0075 creates the extension conditionally, `0075_item_embedding.sql:35`; the HNSW index
   `:96-100`) applies on 1.0.0 from empty.
2. **Not tested: an existing volume moved from 0.8.7/bookworm to 1.0.0/trixie** — what the
   owner's installation and every Compose user does on `docker compose pull`:
   - the extension's catalog version stays 0.8.7 until `ALTER EXTENSION vector UPDATE`; no
     migration runs it (`git grep "ALTER EXTENSION" db/migrations` — none for vector). Whether
     1.0's library serves a 0.8.7 catalog entry is unknown;
   - an HNSW index built by 0.8.7 must be read by 1.0.0 (on-disk format) — unknown;
   - the base image changes Debian 12 → 13, so glibc and its collation version change:
     PostgreSQL warns of a collation version mismatch and text indexes (`hubtask_name`
     collation, trigram and text indexes) may need `REINDEX` and
     `ALTER DATABASE … REFRESH COLLATION VERSION`. This is the larger risk.
   The test to run: an integration test (or a `scripts/` drill) that starts `0.8.7-pg16`
   (the pinned digest), migrates to head, writes embeddings and named rows, stops, starts
   `1.0.0-pg16` on the same volume, and asserts: the server starts, semantic search answers,
   `pg_database.datcollversion` against `pg_collation_actual_version` (record the warning),
   `amcheck`'s `bt_index_check` on the text indexes. Its outcome decides whether the bump needs an
   operator step in `deploy/docker/README`/`deployment.md` (and the owner's installation, see
   memory note "production is his own instance" — not in this repository).
   Alternative: pin `1.0.0-pg16-bookworm` (digest `074426f8…`), which changes the extension only
   and keeps glibc; recommended as the first step, trixie later on its own.

**#1926 pdfjs-dist 6 — every call site.** `apps/webapp/package.json:38` pins 4.10.38. Uses:
- `apps/webapp/src/lib/files/pdf.ts:18` `GlobalWorkerOptions.workerSrc` →
  `pdfjs-dist/build/pdf.worker.min.mjs`; `:29-35` `getDocument({ data, isEvalSupported: false,
  disableAutoFetch: true, useSystemFonts: true })`; `:54` `page.render({ canvasContext, viewport })`;
  `:55` `page.cleanup()`.
- `apps/webapp/src/lib/files/FileViewer.svelte:14,62` (type), `:123` `document.destroy()`,
  `:133,150` `openPdf`.
- `apps/webapp/src/lib/files/FilePreview.svelte:13,50` `openPdf`, `:55` `document.destroy()`.
- `apps/webapp/src/lib/files/firstPage.ts:13,50` `openPdf`, `:57` `document.destroy()`.
- `apps/webapp/src/lib/whiteboards/media/uploads.svelte.ts:21,75,390` (type), `:392` `openPdf`,
  `:210,225,229,398,452,494` `doc.destroy()`.
- Walks that open PDFs: `apps/webapp/e2e/fileviewer.test.mjs`, `entry.test.mjs`,
  `entryintegrations.test.mjs`, `whiteboardmedia.test.mjs`, `whiteboardexport.test.mjs`,
  `whiteboardimport.test.mjs` (`git grep "application/pdf\|\.pdf'"`).
- `docs/architecture/security.md:298` names `isEvalSupported: false` as the reason the CSP needs
  no `'unsafe-eval'`; `presentation/webui/Handler.go:36` and `apps/webapp/src-tauri/tauri.conf.json:24`
  hold `script-src 'self'` without `'wasm-unsafe-eval'`.
What changes (from the PR's failed typecheck, validity-ci-security.md:37, and — **assumed, not
read** — pdf.js's 5.0 notes): `isEvalSupported` is gone; `render` takes `canvas` (the context
form is deprecated or removed); `PDFDocumentProxy.destroy` is gone (teardown through the loading
task); the image decoders for JPEG 2000 and JBIG2 may come as WebAssembly with a `wasmUrl`
option, which the CSP refuses. Left: either (a) port the four files and `security.md:298`, with
the wasm decoders off (if pdf.js 6 offers that switch — unknown), or (b) stay on 4.10.38 and
close #1926 with the reason. If (a) needs `'wasm-unsafe-eval'`, that changes the rule of
`security.md:298` — the owner's (§1.4 O-1.5). `Shell (Windows)` on this PR failed with
`cannot connect to microsoft edge at 127.0.0.1:9333` (job 141989275712, read); the same failure
hit the npm group PR of that day (run 46454926260), so it is not pdf.js's; cause unknown.

### Issues

**#1762 Nightly `deep` red** — VALID; **cause found**. Size: one design step, structural? no.
- The job fails only at `TestTheAutomationStormDoesNotStarveTheTenantNextDoor`
  (`test/load/storm_test.go:131-134`: quiet P95 during the storm > 2 × before and > 50 ms).
- Same commit c4273e2b8 was green on 2026-11-04 and 11-05 and red on 11-06 at
  "15 → 51 ms … 28 bulk accepted, **0 shed**" — the margin was one millisecond over the 50 ms floor.
- From 2026-11-07 (8c0ca5c81, after #1793 5d4ca68f3) every run reads like "8 bulk accepted,
  **28 273 shed** … 25 → 106 ms" (11-07: 6/33 735, 31→155; 11-10: 12/27 961; 11-20: 10/24 119;
  11-30: 15/31 579; 12-05: 16/33 321; 12-17: 8/28 273, 25→106; logs of the `Load, resilience`
  jobs read with `gh api …/jobs/<id>/logs`).
- What #1793 added: `rest.TenantShedding` (`git log -S TenantShedding` → 5d4ca68f3). It caps one
  workspace's deferrable calls at `Limit / TenantShare` (`infrastructure/resilience/LoadShedder.go:119-125`;
  a quarter, `cmd/server/main.go:4770-4771`), i.e. 2 with the test's `shedLimit = 8`
  (`test/load/stack_test.go:57`). The storm runs 4 unpaced workers (`storm_test.go:194-208`), so
  two run and two get an immediate 503 and loop — about 470 refusals a second.
- **The refusal is not free.** `TenantShedding` sits *behind* `rest.Authenticated`
  (`cmd/server/main.go:4930-4946`), so every refused bulk first runs `AuthenticateToken.Execute`
  — a read-write transaction with the token lookup, the account, the tenant status and the host
  check (`core/application/service/identity/AuthenticateToken.go:118-175`). `LoadShed.go:65-67`
  states the rule the first stage keeps and the second breaks: "a refusal must cost nothing — a
  shed request that had already spent a database lookup resolving its actor would be load".
  ~470 authentication transactions a second against the same PostgreSQL and pool are what the
  quiet tenant's P95 pays. (The database-pool wait was not measured; it is the hypothesis the
  test below confirms or refutes.)
- The quiet tenant's interactive calls are never shed (test assertion 4 passes in the logs read).
- Loosening `fairnessFactor` or the 50 ms floor weakens the claim of `multi-tenancy.md` §4 and
  `observability-reliability.md:181` ("one workspace's flood cannot shed every other workspace's
  searches and exports") — the owner's. Not proposed.
- Left: the design in §1.2 D-1.1.

**#1825 Nightly `fuzz`** — VALID defects, issue **closed by the reporter on 2026-12-17** (the
night's fuzz passed). Two real round-trip defects in `core/domain/model/view`; each fuzz run is a
coin toss whether it finds them again. Size: two small steps.
1. `FuzzParseQuery` (failed 12-06, -07, -10, -12, -14): input `"\\"` (a quoted text holding one
   backslash) reads as the free-word piece `phrase("\")` = `"\"` (`Query.go:423,432,438`),
   `freeWord` accepts it (`Query.go:1165-1169`), `FormatQuery` writes it raw, and `lexQuery`
   reads `\"` as an escaped quote (`Query.go:180-184`) → unclosed → `query.line_malformed`
   (`Query_test.go:50`, fuzz.log line 234).
2. `FuzzParseLine` (failed 12-11): a line within `MaxLineLength` = 4000 (`Line.go:22,32`) is
   written longer by `FormatLine` (`Line.go:469`) and refused on reading (`Line_test.go:127-141`,
   `:164`). The crashing input was not kept here (artefact not downloaded).
- `FormatLine` has no caller outside tests (`git grep "FormatLine("`); `FormatQuery` has one,
  `core/application/service/work/AskQuery.go:171` (the query from words) — so defect 1 reaches a
  person: a query from words with a backslash in a phrase can come back unreadable.

**#2029 `check.sh` without `-race`** — VALID, one step. `scripts/check.sh:83` `go test $plain_pkgs`;
`Makefile:66` exports `CGO_ENABLED := 0`, `Makefile:482-484` gate-unit sets `CGO_ENABLED = 1` and
`-race -covermode=atomic`. `known-traps.md:89` holds the trap. Left: `CGO_ENABLED=1 go test -race
$plain_pkgs` in check.sh, and the known-traps row's "the stages ran `make check`, which tests
without `-race`" rewritten (the trap stays for the coverage mode and `GOMAXPROCS`).

**#1695 After CI sweep cadence** — VALID, worse than reported. Cron `7,22,37,52 * * * *`
(`.github/workflows/after-ci.yml:20`); the last 40 scheduled runs (2026-11-29 … 12-17) start
5 to 17 hours apart. `ci-cd.md:28` and `:316` say "every 15 minutes"; ADR-0083:55 too (an ADR is
not edited, `docs/adr/README.md` "How an ADR is kept"). The nightly's `0 2 * * *` starts between
07:50 and 20:55 UTC — the same throttling. Left: correct `ci-cd.md` §3.5 and the §2 table to what
GitHub does; and stop relying on the sweep (§1.2 D-1.3).

**#1878 PR runs failed % (57 % on n = 7 in the 12-07…12-13 window)** — PARTLY. The November
causes are fixed (its own comments). The December causes, from the flow report of 2026-12-14:
`Security gates` 4 (Go 1.27.4 — fixed by 05ba18b48), `Licences` 2 (#1939's licence file),
`Workspace (design-system)` 2 (#1941's icon), all on Dependabot PRs; `Shell (Windows)` 4 of 7 in
the window before (cause above: msedgedriver cannot reach WebView2; unknown). Left: the PR fixes
of this stage; the threshold and its sample size are the owner's (O-1.2).

**#1879 main second attempt % (25 % on n = 4)** — PARTLY; **cause found**: the one main run with a
second attempt is 47795612055 (478360e74, #1931), whose `The gates catch their own violations`
job hit its 25-minute limit (annotation read). #1933 (eb6dd48a6) cut the selftest; the job took
10 min on 12-07 13:27 and 12 min on 05ba18b48. Left: nothing to build; the measure closes itself
when under the threshold.

**#1309 Review of ADR-0083's merge flow** — VALID, overdue since 2026-11-05; milestone
`0.9.5 — Convergence`. Prepared data (read 2026-12-17):
- Branch protection on `main`: `strict: false`, required check `CI required`, a pull request
  required (0 approvals), `enforce_admins: true`, no force push.
- `ci.yml` push runs on `main` 2026-10-23 … 12-17: 100; 89 success (22 of them on a second
  attempt), 10 failure (all after a second attempt), 1 cancelled.
- "CI: main is red" issues: #1387 (2026-10-13 → 11-21, 100 comments), #1884 (11-22 → 11-25).
- Merged PRs 2026-10-23 … 12-17: 106 (105 the owner's account, 1 Dependabot).
- Sweep cadence: #1695 above. Small samples in the weekly report: #1878/#1879.
- To run for the review (owner's machine for the sessions table, `ci-cd.md` §11):
  `make flowstats SINCE=2026-10-23 UNTIL=2026-12-16` beside the baseline comment of 2026-10-22.
Left: the report on #1309 with keep / adjust / revert; the recommendation is the owner's to take
(O-1.3).

**#1877 Flow report** — a standing record (weekly comment). Not work; leave open.

**Nightly ends `cancelled` every night — cause found.** Every nightly since 2026-11-06 (34 runs)
ends `cancelled` or `failure`. The job `Support matrix - hubctl on macOS arm64` is cancelled at
its start (started = completed, no steps), with the annotation **"The configuration
'macos-14-arm64-us-default' is not supported"** (check-run annotations of jobs 154137937461 and
of runs 42189010223, 48833837209). The last success was 2026-11-05 (annotation then: "jobs
targeting macOS arm64 runners may experience longer queue times"). `nightly.yml:221-222` still
names `runner: macos-14`. Consequences:
- `support-matrix.md:62` ("macOS arm64 `supported`, proven by `nightly.yml:matrix-hubctl`") has
  rested on nothing for six weeks; the website claims Apple silicon "built and tested by the
  support matrix" (`apps/website/src/routes/download/+page.svelte:95`).
- **The reporter is blind to it.** The `report` job files only `failure` and closes only on
  `success`; `cancelled` is skipped (`nightly.yml:422,458-460`). A matrix job with one cancelled
  leg reports `cancelled`, so no "Nightly: matrix-hubctl is failing" issue was ever filed —
  exactly the silence `nightly.yml:361-364` says the watch list exists to prevent. A job that
  passes its `timeout-minutes` also ends `cancelled` (seen on the CI selftest job above), so a
  hanging nightly job is silent too.
- Left: D-1.2.

**Close only (premises checked):**
- #64 and #246 — already closed by the reporter on 2026-12-15 (run 49645228733 on 05ba18b48).
  Nothing to do.
- #1975 — open; its premise ("main pins the same") is false: `go.mod` has go1.27.5 and x/net
  v0.64.0 since 05ba18b48, and CI `Security gates` was green on that commit. Close with that.
- #1413 — open; branch protection now requires a PR and holds administrators (read above).
  ADR-0083:100 ("`enforce_admins` is off") was true when written; ADRs are not edited
  (`docs/adr/README.md`, "Not edited once accepted"), and `ci-cd.md:379-380` already states the
  current rule. **Correction** of the brief's "ADR-0083 line 100 now false": it is history, not a
  rule; nothing to edit. Close with that.

## 1.2 The design

**D-1.1 — A refusal behind authentication costs one lookup per bearer, not per request (#1762).**
Today each refused deferrable call re-authenticates. Target: when `TenantShedding` refuses, the
bearer's fingerprint is remembered for the refusal's `Retry-After`; a request bearing it is
refused in front of authentication by the same 503 with the remaining `Retry-After`, until the
time passes. The fingerprint is the one the credential bucket already keys a bearer by
(`rest.CredentialBucket`, `presentation/rest/RateLimit.go:225`) — so a stranger cannot get
someone else refused without that person's token. Bounded memory: entries expire with the
refusal (seconds), map bounded by the distinct bearers refused in that time.
- Where: `presentation/rest` (a `RefusedBearers` held by the composition root, consulted by the
  first-stage `Shedding` for deferrable routes, written by `TenantShedding` on refusal). No
  authorisation decision (rule 2): it is admission control, as `Shedding` is.
- Only deferrable routes: an interactive call from the same token is never refused by it
  (`LoadShed.go:20-25`'s rule that interactive is never shed holds).
- Precedent: `rest.Shedding` in front of auth (`LoadShed.go:61-112`).
- Alternative not taken: an authentication cache (a token resolved once per N seconds) — wider:
  revocation latency is a security property (T-01/SG-11), and it would change every request,
  not the refused ones.
- Alternative not taken: the storm client honouring `Retry-After` — it would weaken the test's
  hostile client, a test weakened without the behaviour changing (AGENTS.md).
- Budget: the test's own bound (factor 2, 50 ms floor) is the target; if it is still red with
  the fix, the next measurement is the pool wait and PostgreSQL CPU during the storm (the
  `load-evidence` artefact's `storm-latest.json` holds only latencies today).
- Structural: no (no contract, no migration, no port; a middleware). The 503 and its
  `Retry-After` are unchanged for the client.

**D-1.2 — The nightly names what did not run (macOS runner, cancelled jobs).**
1. `nightly.yml:222` `runner: macos-15` (GitHub's arm64 macOS image; the label not verified here
   — the dispatch below proves it). `support-matrix.md:62` keeps its row once the job is green.
2. The reporter treats `cancelled` as not proven: `report` runs only when the run was not
   cancelled (`nightly.yml:370`), so a `cancelled` job there was cancelled by GitHub (runner
   refused, timeout). File it on the job's thread like a failure, with the sentence "did not run
   to its end (cancelled)". `ci-cd.md` §9 gains that sentence.
3. Optional, recommended: `tools/checkdocs/matrix.go` already reconciles names; nothing reads
   runner labels — no gate added (nothing has shown a second retired label yet).

**D-1.3 — `CI required` does not depend on the sweep (#1695).** The sweep's job is the backstop
for a missed `workflow_run`. `scripts/ci/main-green.sh` already reads `main`'s newest deciding run
on every pull request (`ci-cd.md:299-302`), so the hold does not need the sweep; what needs it
is the *release* of held PRs and the "main is red" issue after a re-run GitHub does not report.
Target: say in `ci-cd.md` §2 and §3.5 that the schedule asks every 15 minutes and GitHub starts it
hours apart (measured 5–17 h, 2026-11-29…12-17), so a re-run's end that GitHub reports to no
workflow (its own token caused it) is picked up hours late; keep the cron (it costs nothing). No change to the flow itself; the ADR-0083 review (#1309)
decides whether more is needed.

**D-1.4 — Supply-chain pass.** One commit per concern: npm overrides (dompurify, minimatch);
cargo lock (serde_json); `dependabot.yml` cargo entry. Dependabot PRs are fixed on their own
branches (#1941 icon, #1939 licence file) or rebased (#1929, #1940 after the volume test), and
merged on the owner's word — they are not part of the concept's branch.

**D-1.5 — The view query's two round trips (#1825).** (1) A phrase piece is written with its
backslashes doubled — one helper used where `freeWord` lets a phrase through (`Query.go:1158-1169`)
and where pieces are joined in `FormatQuery`; the lexer reads `\\` as `\`, and `phrase()` gives the
same piece back. (2) `FormatLine` answers `ok = false` when what it writes is longer than
`MaxLineLength` ("a document no line spells", its own contract at `Line.go:466-468`), and the fuzz
property becomes "written back, or longer than the bound when written" — a test changed because
the behaviour changed on purpose; named in the PR.

Privacy, audit, retention: nothing in stage 1 stores or logs a person's data. The remembered
bearer fingerprint (D-1.1) is a hash held in memory for seconds; it is not logged (rule 10).

## 1.3 Use cases

No use case check changes wording. Touched:
- `support-matrix.md` rows (not use cases): macOS arm64 hubctl (`:62`), PostgreSQL with pgvector
  (`:46`) — #1940.
- The query from words (`AskQuery.go:171`, UC-WRK-43's parser family) — D-1.5 (1) makes its
  canonical form readable for a phrase with a backslash; check numbers not looked up.
- UC-SYN-07 check 9 (Windows smoke walk) — the `Shell (Windows)` failure, cause unknown.
- arc42 QS-29 (`arc42.md:609`) is the job-queue side of fairness; the storm is the HTTP side.

## 1.4 Open points

| # | Point | Whose | Options and recommendation | Urgency |
|---|---|---|---|---|
| O-1.1 | If D-1.1 does not bring the storm within factor 2 / 50 ms | **Owner's** — a deviation from a rule in a subject document (`multi-tenancy.md` §4, `observability-reliability.md:181`) | (a) build D-1.1 and measure first; (b) loosen the bound. Recommend (a); bring (b) only with the measured pool wait. | Low; the nightly is red until then |
| O-1.2 | Flow thresholds over small samples (n = 4, 7) | **Owner's** (`ci-cd.md` §11: "Changing one is the owner's decision") | (a) keep; (b) a minimum n (say 10) before a percent measure breaches. Recommend (b): two findings stay open on one re-run each. | Low |
| O-1.3 | #1309: keep, adjust or revert the merge flow | **Owner's** (the flow was accepted at the owner's word, ADR-0083) | Recommend keep, with D-1.3's correction; the figures above show no merge that broke `main` unseen. | Overdue since 11-05, but blocks nothing |
| O-1.4 | pgvector 1.0 on the owner's installation | Orchestrator's for the repository; the owner runs his installation | Pin `1.0.0-pg16-bookworm` first (extension only), volume test, then trixie with a collation note. | Medium: Compose users pulling the floating tag get trixie today only if they changed the pin |
| O-1.5 | pdf.js 6 needs `'wasm-unsafe-eval'`? | **Owner's if yes** — a deviation from `security.md:298` | Recommend: stay on 4.10.38 unless 6 runs with wasm off; close #1926 with the reason and an `ignore` for the major in `dependabot.yml` until then. | Low |
| O-1.6 | `cargo` in `dependabot.yml` | Orchestrator's (`security.md:359` already says Dependabot updates the dependencies) | Add, grouped weekly. `cargo deny … advisories` in the nightly would be a new check beside SG-1 — a change to the security gates is the owner's; not proposed. | Medium |
| O-1.7 | v0.11.0 and this concept | **Owner's** (merge and release on the owner's word; #2031 waits for "another round") | Release v0.11.0 before the concept's big stages land, so the Trivy alerts (code scanning, 20 of 21 open) close; this stage's fixes go in a later patch. | Medium |
| O-1.8 | Merging the Dependabot PRs | **Owner's** (merge only on the owner's word) | #1938 now; #1941, #1939, #1929 after their one-step fixes; #1940 after the volume test; #1926 per O-1.5. | — |

Earlier answers searched: no closed `decision` issue on the storm bound, the flow thresholds or
pgvector majors was found (`gh issue list --label decision --state closed` not exhaustively read —
only titles searched for "storm", "threshold", "pgvector").

## 1.5 The build

1. **Nightly reporter and runner (D-1.2).** Test first: a unit test of the reporter's outcome
   mapping is not possible in YAML; prove by a `workflow_dispatch` of `nightly.yml` on the branch
   (`gh workflow run nightly.yml --ref <branch>`), red first: on main the macOS leg is
   `cancelled` with the annotation. After: the leg green, and a deliberately cancelled job
   (not needed — the old run already shows the case) filed. `ci-cd.md` §9 sentence.
2. **check.sh `-race` (#2029).** Seen red first: the known-traps.md:89 case (a memory test green
   without `-race`) — run `make check` on a branch that touches `infrastructure/boardfile`
   before and after; record the time it adds.
3. **View query (D-1.5).** Red first: commit the corpus file `testdata/fuzz/FuzzParseQuery/<id>`
   with `"\\"` (Go's fuzz corpus runs as a regression test) and a table test
   `TestAPhraseWithABackslashReadsBack`; then the line bound: a table test of a line just under
   4000 whose canonical form is longer, red today.
4. **D-1.1 refused bearers.** Red first: a unit test in `presentation/rest` — a refused deferrable
   call by `TenantShedding`, then the same bearer again: today `Authenticator` is called twice
   (a counting fake), after the fix once, and the second answer carries the remaining
   `Retry-After`; an interactive call by the same bearer passes. Then the nightly storm
   (`make gate-load` on the branch by dispatch) — the proof the owner's bound holds.
5. **Supply chain (D-1.4).** `pnpm install` with the overrides — proof: `pnpm why dompurify`
   shows ≥3.5.0, the editor's diagram walk green; `cargo update -p serde_json` — proof: the
   `shell` lane green (cargo-deny, Rust tests); `dependabot.yml` cargo entry.
6. **ci-cd.md §2/§3.5 (D-1.3)** and the close comments (#1975, #1413).
Not built (nothing shows the case): a gate on runner labels; an auth cache; `cargo deny
advisories`.

## 1.6 Screens

None. (The website's Apple-silicon claim is stage 8.)

## 1.7 Not checked

- No test ran: the storm hypothesis (database pool wait) is read from code and logs, not
  measured. Whether D-1.1 alone brings the factor under 2 is unknown.
- lucide's new name for `bike`; mermaid's dompurify range; pdf.js 5/6 API and wasm details (from
  the PR's typecheck errors and memory, not from pdf.js's notes); `macos-15` as the right label.
- pgvector 0.8.7 → 1.0.0 in-place behaviour and the trixie collation change on a real volume.
- The `Shell (Windows)` cause; whether the Trivy alerts close after v0.11.0 (needs the release
  and a nightly scan).
- Secret scanning (no access in the flow report; not tried here).

---

# Stage 7 — Search, import and the inventory's speed

## 7.1 Items

**#1998 *Contents* under *Show: Whiteboards* searches pages only** — VALID; client step, not
structural. **Correction** of the issue's place: it is the hub's *Contents* screen
(`apps/webapp/src/views/ContentsView.svelte`), not the sidebar. Its rows honour the kind
(`:101-109`), but a search — words, a label or *own only* — calls `pages.search` only
(`:164-181`, `/pages:search`) and the hits table links `/pages/{id}` only (rendered at
`:357-361`, `hits !== undefined`). Under *Show: Whiteboards* the result is pages. The sidebar's
filter (`WorkspaceNav.svelte:1184-1188`) filters titles of both kinds and is not the issue.
The server already searches boards by words, hub-narrowed: `POST /search:all` with
`kinds: [WHITEBOARD]`, `hub_id` (`api/openapi.yaml` `SearchAllRequest`; `SearchWhiteboardWords`,
`db/queries/SearchKinds.sql:22-32`). Left: D-7.1.

**#2000 Find on the board folds ß and ss** — VALID as a difference, but **as specified**:
`find.ts:26-28` folds case, accents and ß→ss, and `specification-client.md:2453` asks for
"case and accents folded (`localeCompare` base …)". The workspace's board search uses `'simple'`
without `unaccent` (`0469_whiteboard_words.sql:45`), so it folds neither accents nor ß — the
difference is wider than ß. Left: a decision (O-7.2); recommended: keep, and say the difference
in the spec's §12.4 in one sentence. One step.

**#2023 A page of 25 boards found by their words: 231 ms** — VALID; one step. The candidates take
5 ms; `WhiteboardWordPassages` runs `ts_headline` over the whole `search_words` of each board
(`SearchKinds.sql:34-40`), about 10 ms each at 60 000 characters (`build-plan.md:1360`). The
test measures a page of 25 and binds it to nothing (`test/integration/whiteboard_search_words_test.go:259-262`,
bound 0). SLO-2 is 200 ms (`observability-reliability.md:31`). Left: D-7.2.

**#2008 UC-CNV-10 check 7 not met** — VALID; **structural** (a contract change to an existing
operation, additive). `contentsTree` puts a board whose parent page the reader does not hold at
the top (`apps/webapp/src/lib/sidebar.ts:258-263,278-281`). The server answers the board's
`parent_page_id` as stored, for every reader (`ListWhiteboards`,
`core/application/service/whiteboard/Boards.go:307-341`; `ListHubWhiteboardsTree`,
`db/queries/Whiteboard.sql:66-75`). A restriction reaches every page below it
(`PageChainRestrictions`, `db/queries/Page.sql:292-307`; `openapi.yaml` `restrictPage`: "the page
and the pages under it"), so the reader's nearest readable ancestor is above the highest
restricted page that does not admit them — only the server knows it. UC-CNV-10 `state: partial`,
*Today* names check 7. Offline, the board list is answered from the device's copy
(`apps/webapp/src/lib/data/replica.ts:972-979`), whose documents are the workspace's, not the
reader's. Left: D-7.3. Side note: the stored `parent_page_id` of a restricted page reaches readers
the page is hidden from (an identifier, no title) — today; not changed (O-7.3).

**#1982 The import run's kind check allows six of ten kinds** — VALID, **live defect since
2026-11-07**; structural (a migration on an existing table). `0262_import_kinds.sql:6-8`
(`CSV, TRELLO, GOOGLE_TASKS, MICROSOFT_TODO, JIRA, CONFLUENCE`, `NOT VALID`), validated at
`0335_released_table_indexes_and_validation.sql:94`; no later migration names it
(`git grep import_run_kind db/migrations`). `core/domain/model/importer/Import.go:33-41` adds
`MARKDOWN, HTML, DOCX, XLSX` (in 5d4ca68f3, #1793); the contract's enum has all ten
(`api/openapi.yaml:44899`). So UC-IMP-05 checks 6 and 7 (`UC-IMP-05-…md:41,47`, `state: verified`)
and UC-IMP-01 check 10 (`UC-IMP-01-…md:51`, `built`) are cited by tests that never insert a run
into PostgreSQL for those kinds. Left: D-7.4. Most urgent of the stage.

**#1983 Two JSON readers past 8 bytes a byte** — VALID; one step. Detection decodes each
top-level member's value whole (`infrastructure/boardfile/Converter.go:195-231`,
`decoder.Decode(into)` at `:228`), and the reader decodes it again; the doubling buffer makes JSON
Canvas "files an edge names, read twice" 9.42 and "a note's words" 8.94 bytes a byte just past
8 MiB (`Memory_test.go:789-793`). Those two shapes are measured at 1.75/7 MiB only
(`Memory_test.go:623,629`), not `pastDoubling`. Left: detection walks the top level without
decoding member values (D-7.5).

**#1984 An outline node's height counts its markup** — VALID; one step.
`core/domain/model/whiteboard/Tree.go:149-153` counts `utf8.RuneCountInString(words)` of the
words as written, marks (`**`, `_`, `` ` ``, a link, `\`) included; `specification.md:1806`
says "runes". Whether the client runs *Tidy as tree* after putting a tree in (as
`specification.md:1807-1808` says) was not checked; the issue says the node stands two lines tall
until it does. Left: count the runes as drawn (a pure domain helper with table tests, cases taken
from `packages/whiteboard/src/text.ts:355` `plainOf`).

**#2012 `hubctl` prints `convert_too_large`'s bound as raw bytes** — VALID; one step.
`hubctl` words a problem from the catalogue itself (`cmd/hubctl/Problem.go:86-87`) and makes only
`_at` parameters readable (`:142-154`). The server catalogue's sentence has no unit:
`locales/en.json:18136` "comes to more than {maximum} once unpacked"; de.json:18136 the same. Its
siblings name the unit ("{maximum} bytes", `en.json:18127`, `:12860`, `:889`). The web app words
the four byte refusals itself (`apps/webapp/src/lib/problem.ts:79-86`, `IN_BYTES`). Left: D-7.6.

**#2013 A list's mark split across tldraw runs is not escaped** — VALID; one step.
`infrastructure/boardfile/RichText.go:193,198` escape each run with `domain.PlainWords`; a
line's list mark is decided per run. `domain.PlainWordsAmong` exists for exactly this ("Each line
is escaped whole", `core/domain/model/whiteboard/Conversion.go:305-309`) and `Html.go:148,181`
uses it with a plain-byte mask. Left: the rich-text reader keeps a mask beside its text and
escapes once per line.

**#1795 The CMDB views at the hub's ceiling** — VALID; design after a measurement (below).
`core/application/service/cmdb/Views.go:27-36` `hubCIs` reads the whole inventory (20 pages of
1 000); health also reads all relations, up to 1 000 duplicates and the latest 20 runs one by one
(`recentRuns`, `:62-79`, 21 queries), then `domain.Judge` (`core/domain/model/cmdb/Health.go:271`)
with `Clock.Now()` in the reader's zone (`Views.go:134`). **Correction** of the issue's figures:
two runs exist — C1 alone (`docs/evidence/cmdb-ceiling-2026-11-05.md`: P95 health 257, software
171, map 583 ms; peak 753 MiB, under 768) and C1 inside the second round
(`docs/evidence/second-round-2026-11-05.md:64-68`: 248 / 152 / 390 ms; 796 MiB, over). The issue
quotes the second; `support-matrix.md:165` too. The issue's proposal (keep the judged set per hub,
invalidated by a change feed) misses that the judgement depends on the day and the reader's
zone (stale and overdue are dates).

## 7.2 The design

**D-7.1 — *Contents* searches the kind it shows (#1998).** Client only, no contract change.
- Words asked, kind *All* or *Whiteboards*: beside `pages.search`, `POST /search:all` with
  `{ q: words, kinds: ['WHITEBOARD'], hub_id, size: 20 }`; the hits of both stand in one table
  with the kind column the rows already have (`ContentsView.svelte:111-115`), each linking to its
  own route; kind *Pages* asks pages only, *Whiteboards* boards only.
- Narrowings that boards do not carry: a label (boards have none) → no board hits under a label;
  *own only* → board hits whose `created_by` is the reader (from `boardList`, which the screen
  already holds, `:104`); *changed within* → `updated_at` from the same list. No words but a
  narrowing → boards from `boardList` filtered, newest first (as pages without words are).
- The passage: `search:all` answers each board hit's passage (UC-CNV-01 check 25), drawn in the
  excerpt column as for pages.
- Offline: `search:all` is not answered by the device's copy (not checked; assumed, since
  `replica.ts` answers named paths only) — the screen says what it says today for a failed page
  search (`hits = []`, `:178`).
- Locale keys: none new expected (`app.nav.kind_*`, `app.nav.contents_excerpt` exist); if a
  combined count sentence is needed, one key in en and de.
- Budget: a board search page of 20 is D-7.2's case.

**D-7.2 — A passage reads a window, not the board (#2023).** `WhiteboardWordPassages` gives
`ts_headline` a window of `search_words` round the first place a term starts a word — e.g.
`substr(search_words, greatest(p - 300, 1), 900)` with `p` the position of the first term at a
word start (`regexp_instr(search_words, '\m' || <escaped term>, 1, 1, 0, 'i')`, PostgreSQL ≥15;
the supported versions are 16 and 17, `support-matrix.md:46`), and the whole text where no
position is found. No migration; a query change and `make generate`. Bound: the test's third
case gets 200 ms (red first at 231 ms on the machine that measured it — machine-dependent; the
test already judges the best of three).

**D-7.3 — The board stands under the reader's nearest page (#2008).** Structural: a contract
change to an existing operation (additive), authorisation-adjacent (what a reader may know of a
restricted page). Brief required (`design-brief`).
- Contract: `Whiteboard` gains read-only `shown_under_page_id` (uuid, nullable, `readOnly: true`):
  "The page this reader sees the board under in the content tree: its parent page where they may
  read it, else the nearest page above it they may read; null at the top of the space." Answered
  by `GET /hubs/{hubId}/whiteboards` (both orders) and `GET /whiteboards/{id}`. Nothing renamed or
  removed; `parent_page_id` keeps its meaning (moving still names the real parent).
- Application (rule 2): `ListWhiteboards.Execute` (`Boards.go:307`) computes it per reader in the
  application layer: for the distinct `parent_page_id`s of the answer, one call of the knowledge
  side's chain read (`PageChainRestrictions` already answers "every restricted page on its way
  up, with the people it names") plus the ancestors (`PageAncestors`, `Page.sql:74-86`). A new
  method on the port the whiteboard service uses for its content place
  (`repository.Contents`, `Studio.go:69-71`), e.g. `ReadableAncestors(ctx, actor, pages []ID)
  map[ID]ID` — **a changed port**, implemented in `infrastructure/postgres`, with the
  cross-tenant negative test the loop asks for (AGENTS.md step 5).
- Two contexts (whiteboard reading knowledge's restrictions) — the existing
  `Contents` port already crosses this line.
- Client: `contentsTree` (`sidebar.ts:265`) places a board by `shown_under_page_id ??
  parent_page_id`; a board lifted out of its real parent has no comparable `order_key` there and
  stands after the keyed siblings by title (the existing rule for keyless boards, `:284-287`).
  Drag and drop keeps sending the real parent rules (`kompassmove`).
- Offline: the device's copy answers the list from workspace documents (`replica.ts:972-979`),
  which carry no reader's view; offline the board stands at the top as today. O-7.1.
- Privacy / audit: nothing stored; the read audit is unchanged. The field names only pages the
  reader may read.
- Budget: one more query per list read (the chain for at most the distinct parents); list read
  stays a `GET` under SLO-2 — measure with the existing `Place_test`/integration fixtures.
- Older client / server: an older client ignores the field (tolerant reader, roadmap.md:121); an
  older server omits it and the client falls back to `parent_page_id` (today's behaviour).

**D-7.4 — The import kinds, expand only (#1982).** Data today: `import_run.kind text` with
`import_run_kind_check CHECK (kind IN (6 kinds))`, validated. Target: the same check with the ten
kinds.
- Migration A (next free number): `ALTER TABLE import_run DROP CONSTRAINT IF EXISTS
  import_run_kind_check; ALTER TABLE import_run ADD CONSTRAINT import_run_kind_check CHECK (kind IN
  ('CSV','TRELLO','GOOGLE_TASKS','MICROSOFT_TODO','JIRA','CONFLUENCE','MARKDOWN','HTML','DOCX','XLSX'))
  NOT VALID;` in one transaction — the `ACCESS EXCLUSIVE` lock is momentary (no scan).
  Migration B (the following number): `VALIDATE CONSTRAINT` (`SHARE UPDATE EXCLUSIVE`, reads the
  table, writers go on). Precedent: 0262 + 0335.
- Rolling update (rule 12): an old pod (v0.10.x, which already knows the ten kinds) writes the four
  kinds and now succeeds; nothing an old pod writes is refused that was accepted before. Forward
  only; the down block raises like 0262's.
- Backup/restore: `import_run` rows restore under the wider check; an archive from a pod that wrote
  none of the four changes nothing. Not checked whether `import_run` is in the archive at all.
- No contract, port or client change.

**D-7.5 — Detection reads the top level without decoding values (#1983).** In `detectJSON`
(`Converter.go:195-231`), after each key, skip the member's value with a byte walker over `data`
(strings with escapes, nested brackets bounded by `domain.MaxNesting`) instead of
`decoder.Decode`, reading only what detection judges (`format`, `type` as a string;
`nodes`/`edges` as "starts a list", which `startsList` already does at `:252-255`). A fresh
`json.Decoder` is not needed after the skip: detection holds `data` whole already. Malformed
input past the top level is the reader's to refuse, as now (`:201-202`).

**D-7.6 — The byte bound names its unit (#2012).** Recommended: the server catalogue sentence
`whiteboards.convert_too_large` says "{maximum} bytes" in en and de, like its three siblings; the
web app keeps its own wording (`problem.ts:85`). Alternative not taken: an `IN_BYTES` table in
`hubctl` mirroring the web app's with `byteSize` (`cmd/hubctl/Backup.go:449-466`) — it would print
"64.0 MiB bytes" for the three siblings whose sentence already says "bytes", so it needs its own
sentences: more for the same result. O-7.4.

**D-7.7 — The inventory views: measure first (#1795).** Do not build the issue's cache before
this measurement. The build runs C1 as it ran (`HUBTASK_LOAD_CAPACITY=1 go test -tags=load -run
'^TestCmdbViewsAtTheHubCeiling$' -timeout=30m -v ./test/load/`, `test/load/cmdb_test.go:57`,
`test/load/PLAN.md:51`), extended to record per request, for each of the three views:
1. time in each phase — `hubCIs` (the 20 pages), `HubRelations`, `Duplicates`, `recentRuns` (21
   queries), `Judge`/`Normalise`/the map's walk, and the JSON encoding;
2. the response's size in bytes (health lists every CI found wanting and why);
3. allocations per request and the live heap at the peak (a heap profile of the server under the
   eight callers), and whether the peak equals about eight copies of one inventory;
4. the same at one caller, to separate the request's own cost from contention.
What follows from each outcome:
- **Reads dominate** → one query per view with only the columns the judgement reads (a CI's
  attributes JSON is likely the bulk), runs and their decisions in one query instead of 21.
  No migration.
- **The judgement dominates** → keep each hub's *inputs* (CIs, relations, duplicates, runs)
  between requests, keyed by a per-hub change number written by trigger in the writing
  transaction (the pattern of `0299_collection_figure_kept.sql:1-25`, row per transaction folded
  by a job), and judge per request against the reader's day — not the judged result, which
  depends on `now` and the zone. Migration (new tables, additive) → structural.
- **The response dominates** → the wanting lists come in pages (an additive `limit`/cursor on
  the three reads) — a contract change to existing operations → structural, brief.
- **Memory = concurrency × inventory** → one read in flight per hub and view, the others waiting
  for its answer (single flight), independent of the other outcomes and cheapest; it bounds the
  peak to one copy per hub.
Budget: SLO-2 (P95 < 200 ms) for health and the map at 20 000 CIs; peak under `GOMEMLIMIT`
768 MiB with eight callers. UC-AST-06 (`state: built`) and UC-AST-11 (`verified`) gain no check.

## 7.3 Use cases

- **UC-CNV-10 check 7** made true by D-7.3 (online). *Today* rewritten; `state:` from `partial`
  to `built` or `verified` once every check is cited. If the owner wants the offline case met too,
  that is not in the check's words today — no wording change proposed.
- **UC-IMP-05 checks 6, 7** and **UC-IMP-01 check 10** — made *really* true by D-7.4; their
  `checked_by` gains the integration test. **Correction**: UC-IMP-05 is `verified` with checks a
  real database refuses; *Today* is not wrong in words but its state rested on unit tests.
- **UC-CNV-01 check 25** (search finds a board by its words with its passage) — D-7.1 and D-7.2
  serve it; no wording change.
- **UC-DOC-01 check 9** (the space's search narrows to a label, own pages, recently changed) —
  `ContentsView`'s search is its screen; D-7.1 adds boards beside pages without changing the
  check.
- **UC-CNV-11** (a board from a file) — #1983, #1984, #2013, #2012 serve its existing checks
  (check numbers not looked up).
- **UC-AST-06, UC-AST-11** — #1795, budgets only.
No *Goal*, *How to check* or *Where it ends* changes.

## 7.4 Open points

| # | Point | Whose | Options and recommendation | Urgency |
|---|---|---|---|---|
| O-7.1 | #2008 offline: the board at the top | Orchestrator's | (a) accept, name it in UC-CNV-10 *Today*; (b) keep the last online answer's field in the device's copy. Recommend (a): no case shown. | Low |
| O-7.2 | #2000: align find and search? | Orchestrator's (a released specification, no list item) | (a) keep; (b) find stops folding ß; (c) the board search gains `unaccent` (migration and backfill of `search_document` on every board). Recommend (a) + one sentence in `specification-client.md` §12.4; close #2000. | Low |
| O-7.3 | A restricted page's id in `parent_page_id` for readers it is hidden from | Orchestrator's; owner's only if the field's meaning changed for some readers (not proposed) | Keep as is; open a `finding` if a review weighs it. | Low |
| O-7.4 | #2012: unit in the sentence vs a CLI size | Orchestrator's | Recommend the sentence (D-7.6). | Low |
| O-7.5 | #1795: which design | Orchestrator's after the measurement | Single flight first in any case; the rest by outcome. | Medium (an administrator of a large inventory waits; memory) |

No owner's point in stage 7. Searched: `docs/backlog/whiteboard/decisions.md` (D-07/D-08 for
#2008's neighbours — none on hidden ancestors), `build-plan.md` "What Z1 left" (`:930-1010`, the
source of #1998, #2000, #2008, #1983), `final-runs-leftovers.md` for #1795.

## 7.5 The build

1. **#1982 first (live defect).** Red first: an integration test in `test/integration/import_test.go`
   that inserts a run of *every* kind of the contract's enum (from the generated `openapi`
   type, so a kind added later is covered) — red for the four. Then migrations A and B,
   `make generate` (no diff expected), the test green; UC-IMP-05/-01 `checked_by`.
2. **#1983.** Red first: `pastDoubling` on the two shapes at `Memory_test.go:623,629`. Then D-7.5.
3. **#2013.** Red first: a tldraw text whose list mark `- ` is split over two runs reads back as a
   list today. Then the mask and `PlainWordsAmong`.
4. **#1984.** Red first: a table test of `nodeHeight` for `**twenty-one letters**` (21 drawn
   runes → 56). Then the drawn-runes helper.
5. **#2012.** Red first: a `hubctl` problem test for `whiteboards.convert_too_large` asserting
   "bytes"; then en/de sentences; `make gate-architecture` (locales).
6. **#2023.** Red first: bind the third case of `TestTheWordsSearchAnswersInTime` at 200 ms;
   then D-7.2's query, `make generate`.
7. **#2008 (brief in the PR first).** Contract `shown_under_page_id` → `make generate`,
   `make api-client`; the port method + postgres + cross-tenant negative test; `ListWhiteboards`
   and `GetWhiteboard` fill it (application test with a restricted parent two levels up, a
   reader admitted and one not); `contentsTree` unit test in `navigation.test.ts` (today's test at
   `:609-614` asserts the top — that assertion changes on purpose, named in the PR); a walk:
   a reader kept from a page sees the board under the page above it.
8. **#1998.** Red first: a walk on *Contents* with *Show: Whiteboards* and words a board holds —
   today no board hit. Then D-7.1; a unit test of the merge of the two hit lists and the
   narrowings.
9. **#2000.** The spec sentence; close.
10. **#1795.** The measurement (D-7.7) with its evidence document under `docs/evidence/`, then the
    design its outcome names, then C1 again; `support-matrix.md:165` updated.
Not built: a cache before the measurement; `unaccent` for boards; an offline shown-under.

## 7.6 Screens

| Screen | Component | Changes | States to draw |
|---|---|---|---|
| The hub's *Contents* screen, search results | `apps/webapp/src/views/ContentsView.svelte` (hits table at `:357-361`) | board hits beside page hits, kind column, board link; kind filter respected | full (pages and boards), *Show: Whiteboards* with words, empty ("no hits"), a label chosen under *Whiteboards* (empty by rule), offline/refused (the failed search as today), desktop 1280 and 390x844 (the table's narrow form) |
| Sidebar *Contents* tree | `apps/webapp/src/lib/frame/WorkspaceNav.svelte:449`, `sidebar.ts:265` | a board under a hidden page stands under the nearest readable page | reader kept from a page (board under the page above), writer of the restricted page (board under its real parent), offline (top), 390 drill-down step |
| `hubctl` refusal text | `cmd/hubctl/Problem.go` | "… more than 67108864 bytes once unpacked" | en, de |
No new dialog.

## 7.7 Not checked

- D-7.2's speed: `regexp_instr` cost on 60 000 characters is assumed far below
  `ts_headline`'s; not measured.
- Whether `import_run` is in the backup archive; whether the client runs *Tidy as tree* after an
  outline import.
- Whether `search:all` is answered offline; the `search:all` board hit's exact fields (passage
  key) for the table — read only the request schema.
- #1795's phase split is unknown by design: that is the measurement.

---

# Stage 8 — Convergence

## 8.1 Items

**#1353 The download page offers the apps** — VALID; premise moved; **the owner's word needed**.
- The releases already carry the apps: v0.10.2's assets (`gh release view v0.10.2`):
  `hubtask-0.10.2-windows-x64-setup.exe`, `-linux-amd64.deb`, `-linux-x86_64.AppImage`,
  `-android-universal.apk`, each with `.sig`, plus `SHA256SUMS`, `latest.json`, `update.json`.
  No `hubctl` binary is published.
- The page says the opposite: `apps/website/src/routes/download/+page.svelte:74` "The installed
  applications for desktop and mobile are being built"; `:104-107` "Not here yet: the installed
  applications … They are not released, so there is nothing to download". Also false or stale
  there: `:25` "The server is complete through milestone `0.9`" (releases v0.10.0–v0.10.2 and the
  suite are out); `:95` "Apple silicon … built and tested by the support matrix" (the macOS leg
  has not run since 2026-11-06, stage 1); `:90` "It needs the network today" (the browser keeps a
  copy and works offline within it — `offline-sync.md:30`; the "best-effort cache" half of the
  sentence is right).
- **Correction** of validity-clients.md:108: the web row's "best-effort cache rather than full
  offline work" is consistent with `offline-sync.md:6,30`; only "needs the network today" is false.
- The rule that holds the page back: `apps/website/AGENTS.md:43-45` "What comes with convergence
  is said in the future tense until `0.9.5` makes it true: the desktop and mobile clients with
  their installers …" — tagged `[owner]`; `milestone-F7.md:59-61` Decision 8; `roadmap.md:105,146`.
- UC-SYN-07: check 2 *Today* (`UC-SYN-07-…md:69`) "not met … offers them with `0.9.5` (#1353)";
  **Correction**: check 1's *Today* (`:68`) "not met until a release runs … the first release with
  the apps is the acceptance's run" is false — v0.10.2 (2026-11-21) offers the installer, AppImage,
  `.deb` and APK with one checksum file and names no store. Check 1 is met.
- `versioning-release.md:348` "The download page shows the same values (milestone `0.9.5`)" — the
  values are the recorded keys of `:326-330` (APK certificate SHA-256, update key and its ID),
  which are static.
- Size: one page and three documents. Left: D-8.1, after O-8.1.

**#1362 Cut milestone "0.9.5 — Convergence"** — VALID as a need; its number cannot be released.
- GitHub milestone 32 "0.9.5 — Convergence" open with 4 issues (#1309, #1353, #1362, #1818), 0
  closed. Released versions: v0.9.1, v0.10.0, v0.10.1, v0.10.2 (`gh release list`); v0.11.0 notes
  drafted (`docs/releases/v0.11.0.md`, #2031). SemVer orders 0.9.5 below 0.10.2, so a tag
  `v0.9.5` after them is not a successor; `versioning-release.md` ties the convergence to "the
  maturity stage goes to `stable`, the scope window closes" (`:296-297`), not to a number.
- No `docs/backlog/milestone-0.9.5*` exists; nothing is cut.
- **Every reference to 0.9.5 in docs/, ADRs and the website** (`git grep 0\.9\.5`, docs/archive
  left out): 
  - `docs/roadmap.md:14, 40, 105, 135, 146, 184, 194, 202, 262, 264`
  - `docs/architecture/versioning-release.md:348`
  - `docs/usecases/sync/UC-SYN-07-…md:69`
  - `docs/evidence/COVERAGE-2026-09-18.md:5`
  - `docs/backlog/milestone-F7.md:59, 60, 61, 289`
  - `docs/backlog/suite/accepted.md:372, 373, 374`; `docs/backlog/suite/decisions.md:41`
  - `docs/adr/ADR-0048-browser-job-driver.md:148`; `ADR-0084-…md:5` (its `Rule lives in` line —
    editable), `:13`; `ADR-0098-the-suite-and-its-foundation.md:48, 52`
  - `apps/website/AGENTS.md:43`; `apps/website/src/routes/roadmap/+page.svelte:119`
  ADR bodies are not edited (`docs/adr/README.md`); only ADR-0084's `Rule lives in` line may move.
  The backlog files are records of their time; `suite/accepted.md` and `decisions.md` hold the
  owner's words as given — not rewritten.
- **Sentences of `docs/roadmap.md` false today:**
  - `:14` "Both meet in `0.9.5`" — the number cannot be released.
  - `:19-23` "Running now: CL — A clean slate …" — milestone CL is closed (GitHub 26, 107 closed).
  - `:25-40` "Then, in this order … CP, PK and PL, CD, F7, then `0.9.5` and `1.0.0`" — all closed;
    since then the suite (released as v0.10.0), the levels (v0.11.0 notes) and the whiteboard
    (merged 05ba18b48) ran, none named here; `:35` CD's file is `backlog/milestone-CD.md` though
    closed (not moved to `archive/`).
  - `:105` "The download page offers the apps with `0.9.5`" — tied to a number that cannot come.
  - `:146-149` "What switches on at `0.9.5` … the Windows, Linux and Android clients as direct
    downloads" — they are direct downloads since v0.10.2 on GitHub.
  - `:184` "The window closes when `0.9.5` opens" — the rule stands, its number does not.
  - `:202` heading `### 0.9.5 Convergence`; `:194` "Phase 4 … (`0.9.5` – `1.0.0`)".
  - `:216-218` "the shells cut release candidates and their direct downloads are published for
    testing" — releases already publish them (not candidates).
  - `:250-264` "`0.9.2`: the suite … **It enters `main` as `0.9.2`**" — it entered and was released
    as v0.10.0 (tags; `versioning-release.md:191` "The suite's release, v0.10.0").
  - `:3-4` "what runs now is in backlog/" — true in form; `backlog/` holds the levels, whiteboard,
    work-surface, page-system, navigation folders, which the roadmap does not name.
  - `:59-60` maturity `preview` "where the web app is now" — true (`docs/releases/v0.11.0.md:46`).
  - `:292` "nothing about maintenance or continuation is promised" — true today; false the day
    #1818 is adopted.
- **The website's roadmap page** (`apps/website/src/routes/roadmap/+page.svelte`) is stale too:
  `:110-116` "Next: Passkeys, plans, domains … the installed desktop and mobile apps, once their
  signing certificates exist" (all done; keys recorded 2026-10-31); `:119-125` "0.9.5 Convergence
  … store submissions" (stores are `2.0`'s, ADR-0084; `roadmap.md:217-218`); no suite, levels or
  whiteboard rail entry.
- Size: a documentation pull request plus the cut (the cut checklist, `docs/backlog/README.md:28-52`)
  once the owner answers O-8.2.

**#1818 Adopt Open Commons Maintenance (OCM 1.0)** — a `decision` issue, nothing done
(`MAINTENANCE.md` and `ocm.yml` absent). What adopting means, file by file (all read today):

| File | Today | What adopting changes |
|---|---|---|
| `MAINTENANCE.md`, `ocm.yml` (new) | absent | the declaration and its machine-readable twin; values provisional by the issue's own words |
| `.github/FUNDING.yml:1-2` | "Donations fund the work … Nothing is sold, and a sponsorship buys no consideration in return" | the issue's text; links a merchant of record and the declaration |
| `README.md:212` | "Donations fund the work" | the issue's section (its draft has emoji headings, `README.md` voice per `docs/README.md` "How to write" — rewrite) |
| `docs/architecture/licensing-editions.md:62-68` §5 | "funded by donations … no maintenance commitment and may be archived" | rewritten to point to `MAINTENANCE.md`; §6 and §7's "Retired" notes stay |
| `docs/adr/ADR-0080-hubtask-is-apache-2-0.md` | decision 3 (`:33-34`) "no CLA and no DCO requirement"; decision 4 (`:35-37`) "no metering for billing"; decision 6 (`:46-47`) "Funding is by donation only"; consequence (`:70-72`) "Hubtask is not monetised … Should a paid offering ever appear, that assessment is made again" | a new ADR superseding decisions 4 and 6 in part (and 3 if DCO is taken); ADR-0080 is not edited |
| `CONTRIBUTING.md:47` ("No time is promised") and its inbound=outbound section (no sign-off, validity-clients.md:121 cites `:237`) | no DCO | the draft's guarantee 2 says "via DCO": either reword the guarantee or add sign-off (and a check for it) |
| `SECURITY.md:54` | "the project makes no maintenance commitment and may be archived" | rewritten |
| `docs/architecture/versioning-release.md:236` | "fixes are best effort, and the project may be archived at any time" | rewritten or kept (OCM does not promise a support period by itself) |
| `docs/architecture/data-protection.md:378` (CRA row) | "The project is no manufacturer: Apache-2.0, not monetised, donations buy nothing" | re-assessed: an assurance contract (the draft's "Assurance") is a paid offering → the CRA status must be judged again before it is offered (ADR-0080 `:71-72` says so) |
| `docs/roadmap.md:291-298` | "nothing about maintenance or continuation is promised"; the item "Sponsorship tiers that offer no consideration in return" | rewritten |
| `apps/website/AGENTS.md:46-47` | "Deliberately absent: a price or a paid edition … and any maintenance or support commitment" `[owner]` | the site may not show the tiers or the declaration until the owner changes this rule |
| `apps/website/src/routes/licence/+page.svelte:51-52, 69` | "no support period and no maintenance commitment … may be archived"; "Funded by donations that buy nothing in return" | rewritten |
| `apps/website/src/routes/+layout.svelte:113` | "Sponsor the work" link | unchanged or a link to the declaration |
| `docs/privacy/data-catalog.md` | §2 has the token's last use (90 days, abuse detection) and sessions; `usage_record` is `NON_PERSONAL` aggregates (`:234`); "The vendor / the project — none — No telemetry exists" (`:272`) | a new row for the usage measurement (below) |
| `LICENSE`, `NOTICE`, `TRADEMARK.md` | Apache-2.0 | unchanged (the issue's acceptance) |

**The usage measurement is new processing of personal data.** "A human account active on at
least 3 days in a month counts as 1 AUE" needs, per account, the days it was active in a month.
Nothing keeps that today: `access_token` holds one last-use time per token at 5-minute resolution
(`AuthenticateToken.go:25-28,145-153`; data-catalog "Last token use … abuse detection, 90 days"),
sessions one last-seen time — a single latest value, not a history. Counting active days needs a
per-account, per-day record (or a per-account month bitmap): a person's activity pattern, a new
purpose ("the installation's contribution tier"), a legal basis (legitimate interest of the
operator, with an objection right), a retention (the month, then only the aggregate), an erasure
path (the account's erasure removes it), and a data-catalogue row; `ADR-0080` decision 4 ("no
metering for billing") forbids it until superseded. An aggregate-only alternative — count each day
the distinct active accounts without keeping who — cannot answer "active on 3 days" per account; a
privacy-preserving variant (a daily salted hash, discarded monthly) is still personal data under
the GDPR as long as the salt exists. The fair-use band (requests per month) can be counted from
`usage_record` (already `NON_PERSONAL`, 13 months). "Nothing is transmitted" holds only if the
attestation export is local; the in-app panel is a new feature (the issue's follow-up).

## 8.2 The design

**D-8.1 — The download page says what is released (#1353), after O-8.1.**
- Static page, no script (the site loads none, `roadmap.md:157-158`). Content: the three systems'
  files by pattern (`hubtask-<version>-windows-x64-setup.exe`, `-linux-x86_64.AppImage`,
  `-linux-amd64.deb`, `-android-universal.apk`), a link to the latest release and to its
  `SHA256SUMS` and the `.sig` files, the recorded keys from `versioning-release.md:326-330` (APK
  certificate SHA-256, update key ID) — "the same values" of `:348` —, that the apps are in no
  store before `2.0`, the operating system's warning for an installer without a commercial
  signature explained, and the note that the `.deb` and Android tell of a new release and the
  Windows app and AppImage update themselves (UC-SYN-07 checks 5, 6).
- UC-SYN-07 check 2 says "names each file with its checksum". A static page cannot hold a
  checksum that changes per release. Two ways: (a) `website.yml` also runs on `release:
  published` and the site's build reads the latest release's `SHA256SUMS` (public, unauthenticated)
  into the page at build time — the check's words hold; (b) the page names each file and links the
  signed `SHA256SUMS` — the check's words change ("names each file and where its checksum
  stands"), the owner's. Recommend (a): small, keeps the check.
- The other false sentences on the page (`:25`, `:90`, `:95`) are corrected in the same commit;
  `:95` depends on stage 1's macOS fix (say "Apple silicon" only once the leg is green again).
- `apps/website/AGENTS.md:43-45` rewritten by the owner's word (O-8.1); `roadmap.md:105,146`,
  `versioning-release.md:348`, `milestone-F7.md` stays a record.

**D-8.2 — Convergence without a number (#1362), after O-8.2.**
- The GitHub milestone renamed to "Convergence" (no number) and the roadmap's Phase 4 to
  "Convergence and stabilisation (the last `0.x` minor – `1.0.0`)"; the version is set when the
  window opens: the next free minor at that day (`0.12.0` if v0.11.0 is the last before it).
- `roadmap.md` rewritten where §8.1 lists it false: "Running now" names what runs (this concept,
  v0.11.0's release), the closed list goes to one line pointing at `archive/backlog/`, the suite
  section says "entered `main` as v0.10.0", the download sentences move to "released with
  v0.10.2". `ADR-0084`'s `Rule lives in` keeps `roadmap.md` (its section anchors only).
- The website's roadmap page rewritten to match (`:110-125`, a rail entry for the suite, levels
  and whiteboard as released).
- The cut itself (`docs/backlog/milestone-convergence.md`, the checklist of
  `docs/backlog/README.md:28-52`) is a separate step, after the open concepts the owner names.

**D-8.3 — OCM (#1818): a decision brief, not a build.** Nothing is built in this concept unless
the owner decides. If the owner adopts: (1) a new ADR superseding ADR-0080 decisions 4 and 6 in
part (and 3 if DCO), with the CRA re-assessment of `data-protection.md:378`; (2) the declaration
files and the documents of the table above, in one documentation pull request; (3) the
measurement as its own concept later, with its data-catalogue row, retention and erasure first —
structural (new table, likely a new installation-level door for the attestation).

## 8.3 Use cases

- **UC-SYN-07 check 1** — *Today* corrected to met (v0.10.2) — a correction of a *Today*, no
  decision needed. `state:` stays `partial` (checks 2, 3, 6–9 have open parts).
- **UC-SYN-07 check 2** — made true by D-8.1. If option (b) is taken, the check's words change:
  today "The download page names each file with its checksum, says that the apps are in no store
  before `2.0`, and explains the operating system's warning about an installer without a commercial
  signature." → proposed "The download page names each file, links the release's signed checksum
  file, says …" — **needs the owner's decision** (*How to check*). With (a), no wording change.
- UC-SYN-07 *Where it ends* unchanged.
- #1362 and #1818 touch no use case. If OCM's measurement is built later, it would need a new use
  case (an operator reads their installation's tier) — the owner's to ask for.

## 8.4 Open points

| # | Point | Whose | Options and recommendation | Urgency |
|---|---|---|---|---|
| O-8.1 | May the site offer the apps now, before convergence? | **Owner's** — `apps/website/AGENTS.md:43-45` is an `[owner]` rule, and F7 Decision 8 tied it to `0.9.5` | (a) yes, now: releases carry them since v0.10.2 and "only what is true today" (`:36-38`) then asks for it; (b) wait for convergence. Recommend (a). | Medium: the page states a falsehood today |
| O-8.2 | Convergence's version, and when it opens | **Owner's** — what a milestone delivers and the scope window (`roadmap.md:184-190`) | (a) a numberless "Convergence" milestone, the version set at opening; (b) name it now (e.g. `0.12.0`). Recommend (a), opened after the "Open items" concept and any concept the owner still wants before the window. | Low; needed before the cut |
| O-8.3 | UC-SYN-07 check 2's words | **Owner's** only with D-8.1 (b) | Recommend (a): build-time read of the release, no wording change. | With O-8.1 |
| O-8.4 | Adopt OCM 1.0 at all | **Owner's** — licence-adjacent (ADR-0080's decisions), the website's `[owner]` "no maintenance commitment" rule, the CRA status, and new processing of personal data | (a) adopt the declaration only (no measurement): supersede ADR-0080 decision 6 and the "no commitment" sentences, keep "no metering"; (b) adopt with measurement: also decision 4, a data-catalogue row and a privacy design; (c) not now. Recommend (c) for this concept, and (a) when the owner wants it: the measurement's personal-data cost has no use until an attestation exists. Also take #1818 out of the convergence milestone (it is no convergence work). | Low |
| O-8.5 | DCO (guarantee 2) | **Owner's** (ADR-0080 decision 3) | Reword the guarantee to Apache-2.0 §5 inbound = outbound, no DCO. | With O-8.4 |
| O-8.6 | Tier values | **Owner's** (the issue says so) | Not before data exist. | — |

Earlier answers searched: `milestone-F7.md` Decision 8 (the page waits for 0.9.5); `suite/accepted.md:372-374`
(the suite before the 0.9.5 window, the owner's word of 2026-11-06); no closed `decision` issue
on the convergence number or OCM found by title search.

## 8.5 The build

1. **Corrections that need no owner** (one docs commit): UC-SYN-07 check 1 *Today*; roadmap.md
   sentences that are plainly false and carry no rule (`:19-40` running now and the closed list,
   `:250-264` "0.9.2" → v0.10.0); the website roadmap page's "Next" rail (`:110-116`). Proof:
   `make gate-docs`; `make website` builds.
2. **After O-8.1:** D-8.1 — `apps/website/AGENTS.md`, the download page, `roadmap.md:105,146`,
   `versioning-release.md:348`, UC-SYN-07 check 2 *Today* and `checked_by` (a website test that the
   page names each file pattern, the keys and the no-store sentence — the site's own test lane;
   red first: the test asserts "being built" is gone). With (a): `website.yml` on `release`, the
   build's read of `SHA256SUMS`, a unit test of the reader against a fixture file.
3. **After O-8.2:** D-8.2 — milestone renamed on GitHub (a repository write: the owner's word),
   roadmap Phase 4, the website's rail; then the cut as its own pull request.
4. **After O-8.4 = adopt:** the ADR and the documents of §8.1's table; the measurement as its
   own concept.
Not built: any usage counting; a checksum on the page without the build-time read.

## 8.6 Screens

| Screen | Component | Changes | States |
|---|---|---|---|
| hubtask.eu `/download/` | `apps/website/src/routes/download/+page.svelte` | the apps as direct downloads (files, checksums, keys, store and warning sentences); `:25`, `:90`, `:95` corrected; the callout `:102-108` removed | desktop and 390x844, light and dark (the site's colour mode), the table's scroll on a phone; no empty or refused state (static) |
| hubtask.eu `/roadmap/` | `apps/website/src/routes/roadmap/+page.svelte` | rails `:110-125` rewritten; released concepts added | desktop and 390x844 |
| (if OCM adopted) `/licence/` | `apps/website/src/routes/licence/+page.svelte:51-52,69` | funding sentences | desktop and 390x844 |

## 8.7 Not checked

- Whether the website build may reach GitHub's API at build time (website.yml not read in full;
  network egress of that job not checked).
- Whether v0.11.0 will be released before the convergence opens (owner).
- The draft OCM repository linked in #1818 was not read (outside this repository); the legal
  assessment of OCM's "assurance" under the CRA is not a reading of the law, only of what
  `data-protection.md:378` and ADR-0080 say.
- `CONTRIBUTING.md:237` (cited by validity-clients.md for "no sign-off") was not re-read.
