# Open items — everything open on GitHub on 2026-12-15, checked against today's code

**State: a draft for the owner. Nothing is built, nothing is committed. The build starts on the
owner's word.** Drafted 2026-12-17 on `main` at `05ba18b48`.

This concept takes in every issue, pull request and security alert that was open on GitHub on
2026-12-15, except the two milestones the owner left out. Each item was checked against the code
on `main`. Each one is either built here, closed with a reason, or put to the owner as a question.
Nothing open is left without an answer.

| File | What it holds |
|---|---|
| this file | the concept, for the owner: today, the stages, the use cases, the open points |
| [`mockups.html`](./mockups.html) | every changed screen as a scene, by the scene ids of §7 |
| [`specification/README.md`](./specification/README.md) | the ledger: every name and number |
| [`specification/build.md`](./specification/build.md) | the stages in build order, with proofs |
| `specification/data.md`, `contract.md`, `application.md` | the data, the contract, the server |
| `specification/clients.md`, `security-performance.md` | the clients, the defences and budgets |
| `specification/page-restore.md` | the page-restore proposal in two parts, which point 73 puts to the owner |

Everything said about today's code was read on `main` at `05ba18b48` by six read-only analyses,
one per group of stages, and by three validity checks, and two independent reviews read it against
the code. Where two of them disagreed, or a statement looked doubtful, the code was opened again.
What was settled that way is listed in [`specification/README.md`](./specification/README.md) §5.

---

## 1. What this concept is

### 1.1 The owner's requirements

The owner gave two requirements on 2026-12-15. They are quoted as given.

On the scope:

> "Get the current version from main. Look up what is currently in the repository on GitHub with
> issues, PRs, security and vulnerability reports. Only leave milestone 2.0 and the stabilisation
> of 1.0 out of the current scope. For older issues you need to look up if it is still valid or
> would mislead in what has already been developed since."

On the concept itself:

> "I as a concept reviewer have everything in it that is necessary to know about and to see that
> the implementation is planned correctly as my requirements want it."

No other requirement is added here. Discarding unsent changes is not one: the owner never asked
for it (§2.4, P-33).

### 1.2 What it must not break

- **The fifteen rules** of `AGENTS.md`. Every migration stays forward only and safe while the
  previous release still runs beside the new one.
- **Tenant isolation.** No change lets one workspace read another's data. Every new query runs
  through the transaction that names the workspace, and each new repository method gets a test that
  another workspace sees nothing.
- **Older clients and older servers.** A phone with last month's app, or a server pod of the
  previous release during an update, keeps working. Every change to the contract, the realtime
  messages and the offline queue is an addition. An older peer ignores a new realtime message, a
  new member of an answer and a new query parameter. It refuses a new member of a request, so a new
  app sends such a member only to a server that announces it in its list of features, or, for the
  page-restore proposal's member `live_generation`, after the server's own realtime message says it
  takes it.
  Point 73 names where this does not hold with that proposal: a browser tab of an earlier release,
  left open across two releases, can no longer write a page a restore reset (O-4).
- **The device's copy.** A copy written by today's app opens in the new app. Nothing a person typed
  offline is lost by the change. Point 73 names where the page-restore proposal departs from this:
  with its Part 1 alone, a writer's unsaved words of a page restored meanwhile are lost and the
  writer is told; with Part 2 they come back as a draft, except on the paths O-3 and O-5 name.
- **What is true today in the use cases.** A check that holds today keeps holding. Where this
  concept changes the words of a check, §5 names it.
- **The released milestones and the two milestones left out.** Nothing here delivers part of
  "2.0.0 — The shells in the stores" or "1.0.0 — Stabilisation".

### 1.3 When it reaches `main`

A concept built whole is built on one branch, in one pull request. That pull request reaches
`main` only at the end: after stage 8, the role reviews, the local demo and the owner's word.
Nothing built on the branch reaches `main`, a release or the owner's installation before then.

Two fixes are too urgent to wait that long: every import of a Markdown, HTML, Word or Excel file
fails (#1982), and the file clean-up can delete files for good (#2030). Point 72 asks the owner to
ship them first, as two task pull requests of their own on `main`.

---

## 2. Today

### 2.1 The version

- The latest release is **v0.10.2** of 2026-11-21.
- `main` stands **32 commits** past it, at `05ba18b48`, the merge of the whiteboard concept on
  2026-12-15.
- The notes of **v0.11.0** are written (`docs/releases/v0.11.0.md`, the owner's draft pull request
  #2031), and no v0.11.0 tag exists. The owner wants another round before that release.
- The published server image is still v0.10.2. The image scan raises 20 high-severity alerts on
  it, for six distinct vulnerabilities: each of the six is in Go's standard library 1.27.4 in the
  server, migration and restore-drill programs (18 alerts), and two of the same six are in Go's
  network library 0.62.0 in the server program (2 alerts). `main` already pins the fixed versions,
  so the next published image closes them.

### 2.2 The inventory

| Kind | In scope | Left out |
|---|---|---|
| Issues opened before 2026-12-15, open that day | 53 | #1354 to #1357 (2.0); #1363 (1.0) |
| Issues opened on 2026-12-15 | 88 | — |
| Issues opened since 2026-12-15 | 0 | — |
| Open pull requests | 8 | — |
| Dependency alerts | 3 | — |
| Code scanning alerts | 21 | — |
| Secret scanning alerts, draft security advisories | 0 | — |
| **Together** | **173** | 5 |

The list was read again on 2026-12-17 with `gh issue list --state open` and compared with the issues
closed since 2026-12-14. On 2026-12-17, 132 issues of the scope were open: 44 older ones and the 88
of 2026-12-15. Nine more were open on 2026-12-15 and closed by 2026-12-17: six at 17:45 that day by
the whiteboard's merge (#1947) — #1905, #1910, #1919, #1920, #1921, #1922 —, #64 and #246 at 21:44,
and #1825 on 2026-12-17. The nightly reporter reopened #1825 afterwards; it is open on 2026-12-19.
They stay in the tables, because they were open on the day the owner named. No issue was opened
after 2026-12-15. The 8 pull requests, the 3 dependency alerts and the 21 code
scanning alerts are the same today.

Two problems that have no issue were found by the analyses and are taken in too: the nightly run
has cancelled one job every night since 2026-11-06 without telling anybody (stage 1), and emptying
the device's copy deletes the bytes of a captured file (stage 4). Four more defects without an
issue, R-1 to R-4, were found beside #1819 while it was prepared; they are listed in §2.3 after the
alerts, counted apart from the 173, and wait with point 73.

**Outcome by stage.** "Built" means this concept builds what closes it. "Closed" means it closes
with a reason and nothing is built, or only a sentence is written. "Owner" means the outcome waits
on one of the owner's open points (§6). "Not built" means it stays open, or waits for a measurement
or a reproduction first, for the reason given.

| Stage | Items | Built | Closed | Owner | Not built |
|---|---|---|---|---|---|
| 0 Housekeeping | 21 | 0 | 19 | 1 | 1 |
| 1 Supply chain and CI | 40 | 8 | 0 | 32 | 0 |
| 2 Files, erasure, privacy | 11 | 5 | 2 | 4 | 0 |
| 3 Audit, managed database, restore | 13 | 7 | 0 | 5 | 1 |
| 4 The copy on the device | 4 | 4 | 0 | 0 | 0 |
| 5 Live documents, sync engine | 26 | 17 | 3 | 3 | 3 |
| 6 Design system, phone, messages | 45 | 30 | 5 | 3 | 7 |
| 7 Search, import, inventory | 10 | 9 | 1 | 0 | 0 |
| 8 Convergence | 3 | 0 | 0 | 3 | 0 |
| **Together** | **173** | **80** | **30** | **51** | **12** |

Stage 1 has 32 items with the owner: the 20 image-scan alerts close only with a release, 8 pull
requests merge only on the owner's word, and four issues wait on points 20, 21 and 37. Stage 3's
#1513 waits on point 48. Stage 5's #1819 waits on point 73, the page-restore proposal, and #1796
and #1973 wait on points 73, 8 and 9.

### 2.3 Every item

The verdicts: **valid** (true as written), **wider** (true, and more is wrong than it says),
**partly** (part is done or the premise moved), **fixed** (done on `main`), **by design** (the
released concept decided it), **misleading** (a builder following the text would do the wrong
thing), **unreproduced** (no cause found yet). A "P-" number points to the correction in §2.4.

**Issues**

| # | In a few words | Verdict | Stage | What happens |
|---|---|---|---|---|
| 64 | Nightly vulnerabilities failing | fixed, closed 12-15 | 0 | closed by the reporter |
| 246 | Nightly arm64 failing | fixed, closed 12-15 | 0 | closed by the reporter |
| 1134 | Drop the stored offer count | partly, P-30 | 3 | built |
| 1309 | Review the merge flow | valid, overdue | 1 | owner, point 20 |
| 1353 | Download page offers the apps | misleading, P-57 | 8 | owner, point 7 |
| 1362 | Cut milestone 0.9.5 | misleading, P-58 | 8 | owner, point 22 |
| 1396 | Person without mail gets back in | partly, P-29 | 3 | built: wording, decided |
| 1407 | Operator words where D1 has none | valid, P-28 | 3 | owner, point 17 |
| 1413 | main accepts a direct push | fixed, P-3 | 0 | closed |
| 1491 | A search embeds its words per request | fixed, P-4 | 0 | closed |
| 1505 | Two restores share a slug | partly, P-26 | 3 | built |
| 1507 | UC-ID-10 names a missing tool | valid | 3 | owner, point 18 |
| 1513 | Stray trail entries never move | partly, P-21 | 3 | owner, point 48 |
| 1515 | Recovery loses privacy cases | valid | 2 | owner, point 12 |
| 1534 | Managed database keeps the trail | valid, P-22 | 3 | owner, point 3 |
| 1545 | Erasure leaves second factor | wider, P-15 | 2 | built, point 4 |
| 1546 | schema.sql shows an old table | fixed, P-5 | 0 | closed |
| 1577 | Two tests fail when the host sleeps | partly, P-32 | 3 | built |
| 1583 | Restore moves the version back | wider, P-25 | 3 | built |
| 1584 | Retention reads have no index | partly, P-31 | 3 | not built until measured |
| 1615 | Refused erasure stays in progress | valid | 2 | built |
| 1616 | No door names an owner | valid, P-27 | 3 | owner, point 16 |
| 1695 | After-CI sweep runs hours apart | wider, P-9 | 1 | built: documents |
| 1762 | Nightly deep failing | valid, P-11 | 1 | built |
| 1794 | Stale offline timer stop refused | valid, P-35 | 4 | built |
| 1795 | Inventory views over budget | valid, P-56 | 7 | built after measurement |
| 1796 | Page opened offline not editable | valid, P-36 | 5 | owner, points 73, 8 and 9 |
| 1810 | Offline move refused | valid, P-34 | 4 | built |
| 1811 | View tabs cannot be reordered | partly, P-48 | 6 | built |
| 1812 | UC-WRK-06 checks cited by no test | fixed, P-6 | 0 | closed |
| 1818 | Adopt Open Commons Maintenance | valid, P-59 | 8 | owner, point 23 |
| 1819 | Restore leaves live document stale | wider, P-38 | 5 | owner, point 73 |
| 1825 | Nightly fuzz failing | valid, P-7 | 1 | built (open again) |
| 1861 | Entry view crash | unreproduced, P-50 | 6 | not built until reproduced |
| 1873 | Read published after a save | valid | 5 | built |
| 1877 | Flow report thread | a standing record | 0 | not built: stays open |
| 1878 | Pull request runs failed % | partly, P-8 | 1 | owner, point 21 |
| 1879 | main second attempt % | partly, P-8 | 1 | owner, point 21 |
| 1882 | Earlier text stays in change log | partly, P-16 | 2 | owner, point 14 |
| 1894 | Offline patch shows partial entry | valid | 4 | built |
| 1897 | Revoked hub stays on the device | wider, P-33 | 4 | built |
| 1898 | Rail peek under the pointer | partly, P-49 | 6 | built |
| 1902 | Address notices leave no entry | valid, P-24 | 3 | built |
| 1903 | No pixel bound on pictures | partly, P-17 | 2 | built |
| 1904 | Avatar accepts video and audio | valid, P-18 | 2 | built |
| 1905 | Erasure removes a file a board shows | fixed, closed 12-15 | 0 | closed by #1947; the rest in #2030 |
| 1908 | Tour step count repeats at 390 | unreproduced, P-52 | 6 | not built until reproduced |
| 1910 | Template gallery drawn as cards | fixed, closed 12-15 | 0 | closed by #1947 |
| 1919 | Text size not changed with the box | fixed, closed 12-15 | 0 | closed by #1947 |
| 1920 | Board export in its own format fails | fixed, closed 12-15 | 0 | closed by #1947 |
| 1921 | Pictures missing from a board export | fixed, closed 12-15 | 0 | closed by #1947 |
| 1922 | Bring a board from another tool | fixed, closed 12-15 | 0 | closed by #1947 |
| 1928 | Migration 0336 did nothing managed | valid, P-23 | 3 | built |
| 1942 | Record: whiteboard concept released | fixed | 0 | closed |
| 1943 | Record: D-42 and D-43 | fixed, P-64 | 0 | closed |
| 1944 | Record: feedback round 1 | fixed | 0 | closed |
| 1945 | Record: feedback round 2 | fixed, P-64 | 0 | closed, point 26 |
| 1946 | Record: demo released | fixed, P-64 | 0 | closed |
| 1948 | UC-CNV-04 check 6 fixed order | valid | 6 | owner, point 19 |
| 1949 | Concept labels as references | valid | 0 | closed, point 34 |
| 1950 | Reader not told of private mode | valid | 5 | built, point 35 |
| 1951 | Board's Tab stop | valid | 6 | closed, point 32 |
| 1952 | Sidebar takes focus from outside | valid | 6 | owner, point 10 |
| 1953 | Undo after Reveal covers again | valid | 5 | closed, point 29 |
| 1954 | A covered note moved during *Reveal* shows | valid | 5 | closed, point 30 |
| 1955 | Count boards before the rule ships | misleading, P-1 | 0 | owner, point 1 |
| 1956 | Media link answers on any host | valid | 2 | closed, point 27 |
| 1957 | Invented sign-in tokens are not limited | valid | 1 | owner, point 37 |
| 1958 | Live message past 1 MiB loops | valid | 5 | built, point 36, without point 73 |
| 1959 | Byte route on the API origin | valid, P-19 | 2 | closed, point 28 |
| 1960 | New whiteboard made before sheet | valid | 6 | closed, point 33 |
| 1961 | API background overwritten | valid | 5 | closed, point 31, without point 73 |
| 1962 | Erasure leaves covered_by | valid, P-20 | 2 | owner, point 15 |
| 1963 | Reader edits a copied office file | valid, P-66 | 2 | owner, point 13 |
| 1964 | A trashed thing's card says so | valid, P-39 | 5 | built |
| 1965 | Mark the version kept before a restore | valid | 5 | built |
| 1966 | Dialogs wrap Tab at their ends | valid | 6 | built |
| 1967 | Progress bar stops reading every change | valid | 6 | built |
| 1968 | Unavailable quiet button loses its box | valid | 6 | built |
| 1969 | Board pane in a low window | valid, P-45 | 6 | built |
| 1970 | One comment field, person chips | valid | 6 | built |
| 1971 | Label colours' hue ranges in the tokens | valid | 6 | built |
| 1972 | A board reader can pose as a writer | valid | 5 | built |
| 1973 | Device keeps boards' live document | valid, P-36 | 5 | owner, points 73, 8 and 9 |
| 1974 | Page load reads grow with the hubs | valid | 5 | built |
| 1975 | gate-security red | fixed, P-2 | 0 | closed |
| 1976 | Two picture reads overlap after a refusal | valid, unshown | 5 | not built: nothing shows it |
| 1977 | Menu mark at the item's end | valid | 6 | owner, point 11 |
| 1978 | Popover by pointer shows ring | valid | 6 | built |
| 1979 | Comments offered when not in use | valid | 6 | built |
| 1980 | A throwing listener fails a read | valid | 5 | built |
| 1981 | Tour's Next leads to administration | partly, P-51 | 6 | not built: walked first |
| 1982 | Import check allows six kinds | valid, P-55 | 7 | built first |
| 1983 | JSON readers past 8 bytes a byte | valid | 7 | built |
| 1984 | Outline node height counts markup | valid | 7 | built |
| 1985 | Messages pile up on a phone | valid | 6 | built |
| 1986 | Show everything under the pane | valid | 6 | built |
| 1987 | Two versions of one minute | valid | 5 | built |
| 1988 | Message act long in German | valid | 6 | built |
| 1989 | A phone cannot present | by design, P-43 | 6 | closed, point 57 |
| 1990 | Covered mark not drawn on a phone | wider, P-44 | 6 | built |
| 1991 | Following outlasts presenting | valid | 5 | built |
| 1992 | Announcer keeps one sentence | valid | 6 | built |
| 1993 | Tap beside a card's key | valid, unmeasured | 6 | not built until measured |
| 1994 | Card dialog lists boards alike | valid | 6 | built |
| 1995 | List view cuts words at 390 | valid | 6 | built |
| 1996 | Focus ring after sign-in | valid | 6 | built |
| 1997 | Tab onto search opens palette | valid, P-46 | 6 | built |
| 1998 | Contents searches pages only | valid, P-53 | 7 | built |
| 1999 | Journey rows as tall as words | by design, P-47 | 6 | closed, point 56 |
| 2000 | Find folds ß and ss | as specified, P-54 | 7 | closed, point 67 |
| 2001 | Sheet at 200 % shows no row | valid | 6 | built |
| 2002 | Table's plus past the fit | valid | 6 | built |
| 2003 | Embed dialog focus on heading | valid | 6 | built |
| 2004 | Tour comes back in a fresh tab | valid | 6 | built, point 58 |
| 2005 | Timer sound not yet allowed | valid | 6 | built |
| 2006 | Rename refused after a save | valid | 5 | built |
| 2007 | Two sentences for undo | valid | 6 | built |
| 2008 | UC-CNV-10 check 7 not met | valid, P-67 | 7 | built |
| 2009 | Upload in a push without session | valid | 5 | built |
| 2010 | Next account joins last push | valid | 5 | built |
| 2011 | Another account gets my stored answer | valid, P-42 | 5 | built |
| 2012 | hubctl prints raw bytes | valid | 7 | built |
| 2013 | Split list mark not escaped | valid | 7 | built |
| 2014 | Undo rule's gap | valid, known | 6 | closed, point 59 |
| 2015 | No pending state on refused reads | valid, P-40 | 5 | not built until measured |
| 2016 | Import refused on Try again | valid, P-41 | 5 | built |
| 2017 | Two held writers both save | valid | 5 | built |
| 2018 | Open mark and a screen reader | valid, untried | 6 | not built until a run shows it |
| 2019 | Lozenge gap on a card | valid | 6 | built |
| 2020 | Unnamed avatar shows initials | valid | 6 | built |
| 2021 | Comment pins took 8 s | valid, unmeasured | 5 | not built until measured |
| 2022 | Pins under the title island | valid | 6 | built |
| 2023 | Board search page reads all words | valid | 7 | built |
| 2024 | Templates row with many templates | valid | 6 | built |
| 2025 | Emptied title shows no placeholder | valid | 6 | built |
| 2026 | Office file card at 390 | unreproduced | 6 | not built until reproduced |
| 2027 | Task dialog lists a type twice | unreproduced | 6 | not built until reproduced |
| 2028 | Embed header stays at "…" | valid | 5 | built |
| 2029 | check.sh runs without -race | valid | 1 | built |
| 2030 | Reclaim discards held bytes | wider, P-14 | 2 | built first, point 2 |

**Pull requests**

| # | In a few words | Today | What happens |
|---|---|---|---|
| 1926 | pdf.js 4 to 6 | red: the API changed | owner, point 24: recommended close |
| 1929 | GitHub Actions, 7 updates | red from an old base | owner, point 5: rebase, merge |
| 1938 | Docker base images | green | owner, point 5: merge |
| 1939 | Go, 15 updates | red: licence file | owner, point 5: fix on its branch, merge |
| 1940 | pgvector 1.0 | red from an old base, P-13 | owner, point 5: volume test first |
| 1941 | npm, 28 updates | red: an icon renamed, P-12 | owner, point 5: fix on its branch, merge |
| 2031 | v0.11.0 notes (owner's draft) | draft | owner, point 6 |
| 2032 | go-licenses reads Go's root (owner's draft) | draft | owner's own: finished by the owner |

**Alerts**

| # | What | What happens |
|---|---|---|
| 28, 29 | dompurify, medium and high, via the diagram library | built: raised, stage 1 |
| 30 | minimatch, low, build time only | built: version raised, stage 1 |
| 81 | Scorecard: the three above and three in serde_json | built: stage 1 |
| 114 to 133 | Image scan: 20 high-severity alerts on the published v0.10.2 image, for six distinct vulnerabilities (18 alerts in Go's standard library across three programs, 2 in its network library) | owner, point 6: closed by the next release |

**Defects found beside #1819, without an issue** (counted apart from the 173; named R-1 to R-4 in
`specification/page-restore.md` §1.3 and §11)

| Defect | In a few words | Stage | What happens |
|---|---|---|---|
| R-1 | An archive restored with *merge* and *overwrite* locks a page's live document | 5 | owner, point 73: Part 1, its release |
| R-2 | An archive restored with *merge* and *skip* mixes two texts and locks it | 5 | owner, point 73: Part 1, its release |
| R-3 | A writer connected during an erasure writes the erased line back (privacy) | 5 | owner, point 73: Part 1, the release after, when its gate opens |
| R-4 | Two tabs overwrite each other's kept unsent words | 5 | owner, point 73: Part 2, its release, no gate |

### 2.4 What the issue texts get wrong

A builder who followed these texts as written would build the wrong thing or nothing. Each
correction is written on its issue in stage 0. The code behind each is in
[`specification/README.md`](./specification/README.md) §5 under the same number.

- **P-1 #1955.** It says it waits for the whiteboard merge. The merge happened on 2026-12-15, so the
  address rule is on `main` and the count is due before the next deploy.
- **P-2 #1975.** `main` already pins the fixed Go version and network library.
- **P-3 #1413.** `main` now needs a pull request and holds administrators to it. The ADR's
  sentence saying otherwise is history and is not edited.
- **P-4 #1491.** A search's words are embedded once per workspace, model and words since
  2026-11-19. The memory is per server process.
- **P-5 #1546.** Fixed in PK-01; a test now compares the schema reference's columns.
- **P-6 #1812.** Each of the three checks is cited by a test.
- **P-7 #1825.** The reporter closed it after one green night and reopened it later. Two real
  defects remain in the view query's reading and writing. One reaches a person through the query from
  words.
- **P-8 #1878, #1879.** The November causes are fixed. December's are the Go advisories and three
  Dependabot pull requests. #1879's one re-run came from a job time limit, since cut.
- **P-9 #1695.** Worse than reported. Measured on 2026-12-19: the last 12 scheduled sweeps started
  3 to 7 hours apart, and the nightly started between 07:05 and 20:55 UTC.
- **P-10 (no issue).** One nightly job has been cancelled every night since 2026-11-06, because
  GitHub retired its macOS runner. The reporter skips cancelled jobs, so nobody was told.
- **P-11 #1762.** The issue names no cause. Every refused bulk request first runs a full sign-in
  check against the database, about 470 a second in the test, and that slows the quiet workspace.
- **P-12 #1941, #1939.** #1941 does not fix the dompurify alerts. Each of the two brings one new
  indirect dependency.
- **P-13 #1940.** A fresh database already runs pgvector 1.0. Upgrading an existing volume, and the
  change of the image's operating system under it, is untested.
- **P-14 #2030.** Wider: for boards, templates, pages, inventory files, versions and workspace
  pictures the race deletes the bytes and the reference silently, and nothing fails. Boards, pages
  and templates never count their files, so their uploader can delete a file a board still shows.
  An erasure has a path of its own: it deletes a file the person attached to an intake entry the
  erasure keeps, and an earlier version the person saved of a colleague's file. #1905, closed by
  the whiteboard's merge, fixed this path for boards, pages and inventory objects only.
- **P-15 #1545.** The credentials go even for an account a legal hold keeps, so a person who signs
  in only by passkey is shut out, against UC-PRV-03 check 13. Wider: an erasure leaves the person's
  connection to their own file server, with its stored app password or refresh token.
- **P-16 #1882.** The catalogue's path is `docs/privacy/data-catalog.md`. Its whiteboard row
  already says it for board comments.
- **P-17 #1903.** The server already reads the size of PNG, JPEG and GIF pictures. WebP needs a
  reader of about forty lines of our own, no new dependency.
- **P-18 #1904.** The messages and UC-SVC-05 check 9 already promise four picture types, so this
  is a defect, not a new rule.
- **P-19 #1959.** The documentation the issue asks for exists already.
- **P-20 #1962.** The catalogue already says the identifier stays after an erasure.
- **P-21 #1513.** The issue's way is not possible in PostgreSQL. The runbook's way works, but only
  for an all-powerful database owner, so on a managed database it does nothing.
- **P-22 #1534.** Beside it: on a managed database the stream's monthly drop reports zero rows.
- **P-23 #1928.** The known-traps row saying no test runs as the migrator role is false.
- **P-24 #1902.** No port change is needed: the entry is written every time, as the event matrix
  says.
- **P-25 #1583.** Wider: a restore in place also writes the archive's address, state and deletion
  marks over the live workspace, and a restore into a new workspace sends no "created" event. A
  restore in place cannot start in a workspace that is pending deletion or suspended: the code
  refuses it already.
- **P-26 #1505.** Fixed in the code; a test workaround and a false comment are left.
- **P-27 #1616.** The reset command it refers to now exists as `hubtask account reset-link`.
- **P-28 #1407.** The issue's own proposed words use a word D1 forbids too.
- **P-29 #1396.** Decided by the owner and built. UC-ID-04 *Where it ends* is false in three of
  four bullets.
- **P-30 #1134.** "No diff after generation" is false. A policy, a subtest and a sentence in
  `identity.md` are missing from its list. The rule it cites is `AGENTS.md` rule 12 now.
- **P-31 #1584.** Its numbers were measured before the entry table changed. One of its four reads
  is already served by an index.
- **P-32 #1577.** The fairness test's queue orders by the planned time, so a clock jump decides it.
- **P-33 #1897.** Wider: also a hub's entry types, levels, workflows, templates, inventory items
  and settings stay, and a stored conflict keeps another person's text. Discarding unsent changes
  is not part of the fix: the owner never asked for it.
- **P-34 #1810.** No new kind for moving a collection to another hub: that stays online. No
  protocol version exists or is needed. The rule is "the latest change wins", not "the first".
- **P-35 #1794.** The stop is listed as refused, not stuck. The same happens when no timer runs.
- **P-36 #1796, #1973.** One mechanism serves both. The device storage it may take is decided
  nowhere.
- **P-37 (no issue).** Emptying the device's copy reaches a captured file's bytes in three cases,
  and the resulting refusal has no words. Read again in stage 4 (`stages/s4.md`, P-S4-18): the
  bytes' records carry no identifier, so in memory they stayed by accident, and in the installed
  apps the shell refuses the deletion and emptying the copy fails.
- **P-38 #1819.** Wider: the restore is also undone by the next writer who opens the page later,
  by a restore of a draft, and by any open editor that saves its older text after the restore.
  Boards have no server restore, so they have no such gap.
- **P-39 #1964.** Pages and boards of a hub in the trash carry no trash mark of their own; the
  planned query would miss them.
- **P-40 #2015.** The cause is the reads per hub (#1974); a waiting state is owed only for what
  still waits after that.
- **P-41 #2016.** The app can only tell "the server still works on it". A crashed attempt keeps its
  reservation for a day.
- **P-42 #2011.** A second account sending the same key and body gets the first account's stored
  answer: a leak inside the workspace.
- **P-43 #1989.** The released scene says a phone follows a presentation and does not give one.
- **P-44 #1990.** The others' "covered" sign is missing too, not only the maker's words.
- **P-45 #1969.** D-33 says no height rule exists in the app; one does.
- **P-46 #1997.** The header search is the palette's own field. It also breaks a written rule of
  the design system, and two more screens break it.
- **P-47 #1999.** The specification says row heights are not stored; the template contradicts the
  specification, not the other way round.
- **P-48 #1811.** The design system already draws the drag; no screen uses it, and no order is
  stored. The keys `Alt+Left` and `Alt+Right` are the browser's back and forward.
- **P-49 #1898.** The delay and the cancelling press are fixed; the rows still stand lower than
  their marks.
- **P-50 #1861.** Crash logging is built. The owner found that the named cause does not hold, and
  the code it names has moved.
- **P-51 #1981.** A reader's part is fixed and walked. For an administrator the third step leading
  to the administration is the design.
- **P-52 #1908.** Not seen in any failed run since 2026-11-24; the tour changed twice since.
- **P-53 #1998.** It is the hub's *Contents* screen, not the sidebar.
- **P-54 #2000.** The board's find works as specified. The workspace search folds neither accents
  nor ß, so the difference is wider than ß.
- **P-55 #1982.** UC-IMP-05 is marked verified, but its tests never write those import kinds into
  the database.
- **P-56 #1795.** Two measurements exist; the issue quotes the second. Its proposal would keep a
  judged result that depends on the day and the reader's time zone.
- **P-57 #1353.** The apps are released files since v0.10.2, so UC-SYN-07 check 1 is met although
  its *Today* says not. The download page also says the server is complete "through 0.9" and that
  the web app "needs the network today".
- **P-58 #1362.** A version 0.9.5 cannot follow 0.10.2.
- **P-59 #1818.** Counting active days per account is new processing of personal data, and an ADR
  forbids metering today.
- **P-64 #1943, #1945, #1946.** #1943 names §8 for two sentences; one stands in `security.md` §7,
  the other in §8. #1945 asks the owner to confirm one reading (D-78). #1946's state line in the
  build plan is stale.
- **P-66 #1963.** The answer already names the placed copy; the app honours it only for templates.
- **P-67 #2008.** The server sends a board's real parent page to every reader. Only the server knows
  the nearest page a reader may read.

---

## 3. The order of the build, and why

The stages are built in the order 0 to 8, with two items taken out and built first. The whole
concept reaches `main` only at its end (§1.3).

1. **Stage 0** comes first because it changes no code. It closes what is done, writes the
   corrections of §2.4 onto the issues, and asks the owner for the count of #1955, which is due
   before the next deploy to the owner's installation.
2. **#1982 is built before anything else.** Since 2026-11-07 every import of a Markdown, HTML, Word
   or Excel file fails when it is written to the database, for every person. The fix is two small
   migrations that only widen a check, so it cannot harm anything else.
3. **#2030 follows at once.** The file clean-up can delete the bytes of a file that an entry, a
   board or a page still shows. That loss cannot be undone, and for most kinds of place nothing
   reports it. The claim and the filter of the clean-up are built before the owner's answer on
   reviving a marked file (point 2); only the revival waits for it.
   Point 72 recommends shipping #1982 and #2030 as two task pull requests of their own, before the
   concept's branch exists, so that they reach `main` and a release in days, not at the concept's
   end. The concept's branch then starts from `main` with both in. If the owner chooses otherwise,
   they are the branch's first steps and reach `main` with the whole concept.
4. **Stage 1** follows, because two later stages rely on a trustworthy nightly run and a race check
   in `make check`, and because one alert is high.
5. **Stages 2 and 3** come next because they hold a person's data: erasure, the trail's retention
   period, restores.
6. **Stage 4** fixes a privacy leak on the device (#1897) before it adds offline moves.
7. **Stage 5** fixes a leak between accounts on a shared device (#2009 to #2011) first inside the
   stage, then the live-document protocol, the sessions and versions and the reads. Then the
   page-restore proposal as the owner releases it by point 73: Part 1 as one block, Part 2 as
   another. The stage ends with keeping a page's or a board's live document on the device for
   offline writing (#1796, #1973), because a kept document states the generation of its live
   document, which Part 1 brings.
8. **Stage 6** follows the order of a concept with screens: the design-system foundation first,
   then the families of screens.
9. **Stage 7** holds the rest of search and import. Its measurement (#1795) runs early in the stage
   so its outcome can shape the design.
10. **Stage 8** is mostly the owner's: the website, the convergence milestone and the maintenance
    declaration.

Inside every stage the order is: what loses or leaks data first, then what is broken for every
person, then the rest. The steps are in [`specification/build.md`](./specification/build.md).

---

## 4. The stages

Each stage names its goal, its items, what a person, an administrator or an operator notices, and
what it leaves out. A line headed *Technical* names the parts for the specification's writers.

### 4.0 Stage 0 — Housekeeping

**Goal.** Close every item that is done, recorded or overtaken, and correct the issue texts that
would mislead a builder. No code changes.

**Items.** #64, #246, #1413, #1491, #1546, #1812, #1975 (fixed); #1905, #1910, #1919, #1920,
#1921, #1922 (closed by the whiteboard's merge on 2026-12-15); #1942 to #1946 (records);
#1949 (concept labels); #1955 (the count); #1877 (the weekly flow report, which stays open as a
record). Also the corrections P-1 to P-67, written as a comment on each issue that stays open.

**What is noticed.** The open list shrinks to what is really open. The owner is asked once for the
count of boards whose link address holds an invisible character (#1955). If the count is zero,
nothing more happens. If it is above zero, the owner tells those boards' writers before the next
deploy, because such a board can no longer be saved.

**Done on 2026-12-19.** Closed #1413, #1491, #1546, #1812, #1975, #1942 to #1946 (#1945 on the
owner's release, point 26) and #1949, and by their decided points #1951, #1953, #1954, #1959,
#1960, #1961 and #1989. 52 correction comments are posted. #1956, #1999, #2000 and #2014 close with
the commit that brings their change. #1878, #2015 and #1990 got no comment, because their
correction did not hold when checked. #1825 is open again (P-7). Point 1's count is still asked of
the owner.

**Leaves out.** Every change to code. The one sentence of `docs/backlog/whiteboard/build-plan.md`
whose state line is stale (#1946) is corrected in stage 8's documentation commit.

*Technical:* closing comments cite the commit or file where the item stands; nothing on the
concept's branch.

### 4.1 Stage 1 — Supply chain and CI

**Goal.** No known vulnerable package stays in the lockfiles, and the nightly run says what it did
not run. The nightly load test's failure is fixed at its cause, not by loosening its bound.

**Items.** Alerts #28, #29, #30, #81; pull requests #1926, #1929, #1938, #1939, #1940, #1941,
#2031, #2032; issues #1309, #1695, #1762, #1825, #1878, #1879, #1957, #2029; the code scanning
alerts #114 to #133; the cancelled nightly job (P-10).

**What is noticed.**
- *An operator* sees the dependency alerts close. The desktop shell's Rust packages get weekly
  update pull requests like every other package.
- *An operator* reading the nightly run sees a job that did not run to its end reported like a
  failure. The macOS command-line tool is tested again on a current runner.
- *A person* who asks a query in words with a backslash in a quoted phrase gets a query back that
  reads again.
- *A workspace* next to one that floods the server with bulk requests is no longer slowed: a
  refused request no longer costs a database round trip.
- *Somebody* who sends random strings as sign-in tokens is limited as today: each invented token
  costs one database lookup and gets a rate-limit counter of its own. Whether to limit them per
  address is the owner's point 37; nothing changes for them unless the owner chooses it.
- `make check` runs the Go tests with the race detector, as CI does.
- The CI document says how often GitHub really starts the sweep.

**The pull requests from Dependabot** are fixed on their own branches, not on the concept's
branch, and each merges on the owner's word (point 5). pgvector 1.0 is first pinned on the image
that keeps the current operating system; the volume upgrade is tested before the merge. pdf.js 6
is recommended for closing (point 24).

**Leaves out.** A cache of sign-ins (it would delay a revoked token), a Rust advisory check in the
security gates (a change to the gates is the owner's), a gate on runner labels, and any loosening
of the storm test's bound.

*Technical:* overrides in `pnpm-workspace.yaml`; `cargo update -p serde_json`; a `cargo` entry in
`.github/dependabot.yml`; `nightly.yml` runner and reporter; `scripts/check.sh`; the refused-bearer
memory in `presentation/rest`; two round-trip fixes in `core/domain/model/view`; `ci-cd.md` §2,
§3.5, §9. A failed token is not charged to its address afterwards: that would refuse nothing,
because before the sign-in check only a counter per token exists (point 37).

### 4.2 Stage 2 — Files, erasure and privacy

**Goal.** A file that something still shows is never deleted, and an erasure says what happened and
removes every way the person signed in. The three kinds of picture follow one rule.

**Items.** #2030 (first, §3), #1615, #1545, #1882, #1515, #1962, #1903, #1904, #1956, #1959,
#1963.

**What is noticed.**
- *Files.* Placing a file anywhere claims it, and the clean-up never deletes a file that any place
  still names. A file a board, page or template shows can no longer be deleted by hand while it is
  shown; the refusal says that the file is still shown and is removed once nothing shows it. A
  file marked for deletion while it is still shown is never deleted for good; if the owner agrees
  (point 2), one marked after every server counts this way is brought back, and none a person
  deleted by hand. Nobody sees a change except that files stop disappearing.
- *An erasure* removes a person's files only where nothing kept still shows them. A file attached
  to an intake entry the erasure keeps, or an earlier version the person saved of a colleague's
  file, stays; it no longer names the person as its uploader.
- *A privacy case that cannot go on* now shows *Waiting for you* with the reason: the person still
  runs automation rules, still holds an integration, is the last owner, or the system gave up after
  several attempts. An owner sees *Start again*; an administrator sees that only an owner can start
  it again. *Mark it answered* is not offered while it waits. The audit trail shows *Privacy
  request stopped*.
- *After an erasure* that anonymises or deletes a person, nothing they signed in with is left: no
  earlier password, second factor, recovery code, passkey, single sign-on link, open session or app
  they allowed. Every erasure, a held account's included, also ends the person's connections to
  their own file server. What a legal hold keeps is the owner's point 4.
- *Pictures.* A person's picture and a service desk's logo accept only PNG, JPEG, GIF and WebP, as
  the workspace pictures already do. A picture wider or higher than 10,000 pixels, or larger than
  50 million pixels, is refused with a reason, and so is a picture whose size cannot be read. The
  size is read once, when the upload is confirmed.
- *After a point-in-time recovery,* if the owner agrees (point 12), the operator writes the privacy
  cases of the rewound period back in their latest state. A restriction the person asked for holds
  again. A workspace whose deletion was asked for in that period is named to the operator.
- *An office file* that a person places on a board or a page, where they may write none of the
  places that hold it, becomes that board's or page's own copy, if the owner agrees (point 13), so
  they cannot edit the original. Editing an office file asks the right to write the place the
  person opened it from; an older app, which names no place, is asked only at the place the file
  was first put and otherwise opens the file read only until it is updated.
- *Documents* say that an earlier version of a text stays in the change log for its period (and,
  per point 14, what is removed), that a media link opens on any workspace's address but only what
  it was made for, and that an erased account's identifier stays in a board's covered notes.

**Leaves out.** A check that the storage bucket allows downloads, a clean-up of video pictures that
may already be stored, a route for picture bytes through the server, host-bound media links,
clearing `covered_by` (unless point 15 says so), and a button to retry a refused remainder (it
retries itself). A writer who has a page open during an erasure can write the erased line back
(R-3); that is closed only by Part 1 of point 73.

*Technical:* the claim on `media_object`; the take and the erasure's file list that leave out
referenced rows; a case state `BLOCKED` with a refusal reason; the erasure's sign-in step with the
file stores; `replaceCases` and its `hubctl` command; `drawablePicture` and the upload guard's
`Measure` at confirmation; one "may write a holder" rule for `AttachWhiteboardMedia`,
`AttachPageMedia` and the office editor; `placed_media_id` on a page, `holder` on the editing door;
`media_object.first_holder`, the place a file was first put. Migrations 0481 and 0494.

### 4.3 Stage 3 — The audit trail, the managed database, restore and the recovery doors

**Goal.** The trail's retention period holds on every database, and stray entries move into their
month, by the server or by an operator's command as point 48 decides. Restores keep a workspace's
version rising and tell a connected platform, the machine can name an owner where none counts, and
false sentences in the use cases are corrected.

**Items.** #1505, #1577, #1902, #1134, #1928, #1534, #1513, #1583, #1616, #1584, #1396, #1507,
#1407.

**What is noticed.**
- *An operator* of a managed database sees aged months of the trail dropped and each workspace's
  removal recorded, as on a self-hosted database (how is point 3). Entries that landed in the
  catch-all partition are moved into their month, by the server or by a command (point 48); the
  runbook's hand-written SQL is no longer needed. While a month moves, every audit write of every
  workspace waits; how long is measured first. Entries of a workspace that no longer exists stop
  their month's move without deleting anything; that month is recorded as left over and not tried
  again, the later months still move, and the alert stays up for the operator.
- *An operator* of a managed database finds the stable keys of hubs, views and rules filled in.
- *A platform* receiving the installation's events gets one "restored" event per restore in place
  and a "created" event for a restore into a new workspace. A restore keeps the live workspace's
  address and state and never lowers its version. A restore in place starts only in an active
  workspace, as today: whoever wants to restore a workspace pending deletion cancels the deletion
  first.
- *An operator* can make an existing member the owner of a workspace that has no owner who counts,
  with `hubtask workspace grant-owner`, if the owner agrees (point 16). It is refused while an owner
  who counts exists.
- *An administrator's trail* shows when a person acknowledged the address-change notices.
- *A person in a single-workspace installation* no longer reads "installation" or "operator" (point
  17).
- *The retention sweep* gets new indexes only if a measurement shows it needs them.
- *Two tests* stop failing when the build machine sleeps.

**Leaves out.** A way to disconnect one provider from one account (#1507, unless point 18 says
so), an SQL helper beside the server's own move, events for a whole-installation restore, any
index the measurement does not ask for, a gate on declared audit entries, and German text for the
server's command line where it has none today. An archive restored with *merge* can lock a page's
live document (R-1, R-2); that is closed only by Part 1 of point 73.

*Technical:* migrations 0482 to 0487 (0484 by point 3, 0485 by point 48, 0486 and 0487 by the
measurement); the function `move_audit_default_month`; the port method
`TrailRetention.MoveDefaultMonth`; the event `workspace.restored.v1`; the use case
`GrantOwnerFromMachine`.

### 4.4 Stage 4 — The copy on the device and the offline queue

**Goal.** The device's copy keeps nothing of a hub the person lost and never loses a captured
file's bytes, and moves made offline wait and are sent.

**Items.** #1897 (first), #1894, #1810, #1794; the deleted captured bytes (P-37). Keeping a page's
or a board's live document on the device (#1796, #1973) is built at the end of stage 5 (§4.5).

**What is noticed.**
- *A person who loses access to a hub* finds every page, board, board comment and the hub's other
  records gone from the device, and any stored conflict that held another person's words. A change
  of theirs that the server then refuses is listed with "no longer available to you". An answer of
  the server that arrives after the access ended does not bring a record back. What belongs to the
  whole workspace, such as entry types and workflows, stays.
- *A captured file* waiting to upload survives a resynchronisation, a session that ended, and a
  narrowed copy.
- *Moving a page, a board, or a hub's or collection's place in the sidebar* while offline shows the
  new place at once with *Waiting to be sent*, and is sent when the device is back. A refused move
  returns the row to where it was and says why. Moving a collection to another hub stays online.
- *A timer stop* made offline on one device, after a newer timer started on another, is settled
  silently instead of standing as a refusal.
- *An offline change to an entry the device does not hold* says it needs a connection, instead of
  showing half an entry.

**Leaves out.** A "held" state for a server rolled back after a move was queued, a protocol
version, discarding unsent changes, a notice for a settled timer stop, a skeleton for partial
entries, moving a collection to another hub offline, and the kept live documents (stage 5).

*Technical:* `containerId` on each stored record (a container, `null` for the whole workspace, or
absent for not yet filed); `files` among the device's own collections; three sync kinds
`PAGE_MOVE`, `WHITEBOARD_MOVE`, `CONTAINER_REORDER`; the feature key `offline_moves`; the settled
timer stop. No migration: the server changes code and contract only. The removal's time on a 60
MB copy is measured in the stage's first step.

### 4.5 Stage 5 — Live documents and the sync engine

**Goal.** No live-document message can loop forever or be forged by a reader. The sync engine
shows no stale answer, keeps one account's push and upload apart from the next account's, and the
sidebar's reads stop growing with the number of hubs. If the owner releases Part 1 of the
page-restore proposal (point 73), a restore, a discarded draft, an archive restore and an erasure
reach every writer of a page, through every door; with Part 2, what a writer had not saved comes
back as a draft. A page or board this device opened before can be written offline, if the owner
agrees (points 73, 8 and 9).

**Items, in build order.** First the account and request group: #2009, #2010, #2011, #2016. Then
the live-document protocol: #1958, #1972, #1950, with #1953, #1954 and #1961 kept as they are.
Then sessions and versions: #1987, #1991, #2006, #2017, #1965, #1964. Then the reads: #1980,
#1873, #2028, #1974, and afterwards the measurements of #2015 and #2021. Then, only as the owner
releases point 73, the page-restore proposal: Part 1, #1819 with R-1 to R-3, as one block; Part 2,
with R-4, as another, in this branch or as its own later step with its own review. Last, after
Part 1: the kept live documents, #1796 and #1973 (points 8 and 9). #1976 is not built.

**What is noticed.**
- *On a shared device,* after one person signs out and another signs in, the last person's file is
  never uploaded as the next person's, and their sending never mixes.
- *Inside a workspace,* a second account that repeats another account's request key is refused, and
  never gets the other account's stored answer.
- *An import whose first attempt timed out* says the server still works on it and offers *Try
  again*, which then gets the finished answer.
- *With Part 1 of point 73, a page brought back to an earlier version, its draft thrown away,
  restored from a backup or stripped by an erasure* — through any door — reaches every writer: each
  open editor says why and opens again on the new text. What a writer had on screen and not yet
  saved is lost and told with Part 1 alone, and kept on that device as a draft with Part 2. Point 73
  says it in full. Without point 73 the gap of #1819 stays.
- *A large board or page* that cannot send one change says so with *Try again*, instead of
  reconnecting forever. Large unsent work is sent in parts.
- *A reader of a board* can no longer pretend to be a writer: they cannot call everybody, reveal,
  or stop the saving. A reader is told when private mode goes on.
- *The history* tells two versions of one minute apart by seconds, names the exact version a
  colleague brought back, and marks the version kept before a restore in each reader's language.
- *Following* ends when the presentation it began in ends, and says so.
- *A rename* after another writer saved goes through when the title was not changed meanwhile.
- *Two held writers* of one release no longer both try to save.
- *A card of something in the trash* says *In the trash* to whoever could read it before.
- *An embedded board's header* that could not be read says so with *Try again*, not "…".
- *Every page load* makes the same number of requests whether the workspace has 10 hubs or 60.
- *A page or board this device opened before* can be written offline and merges when the device is
  back (points 73, 8 and 9). One never opened stays read only offline and says so. Older documents
  leave the device first when the bound is reached. If the page was brought back to another text on
  the server meanwhile, the kept copy is deleted unseen; the person's unsent words of it are lost
  and told with Part 1 alone, and become the draft with Part 2.

**Leaves out.** #1976, #2021 beyond its measurement, the three kept decisions, taking over a
crashed attempt's reservation, applying a script's page body write to the live document (named as
a finding), a waiting state for anything #1974 already fixed, and keeping documents never opened.
Without Part 1 of point 73: #1819, R-1 to R-4, and the kept live documents; without Part 2: R-4
and the drafts.

*Technical:* realtime message `102`, the hand-out's end, inside `hubtask.v1`; the relay's stamp of
`writes` and `account`; step 2 in parts, its cut tried first; migrations 0488 and 0490;
`expand=viewer` on `GET /containers`; `ReferenceTarget.unavailable_reason`;
`WhiteboardVersion.before_restore_of`; the feature key `whiteboard_restore_marker`; the device's
collection `live_state` with each document's generation, the bound's numbers measured first in the
kept documents' step. With point 73, everything `specification/page-restore.md` lists "For the
ledger": for Part 1 migrations 0489 and 0495 (0496 and 0497 only with T-2's third outcome),
messages `103` to `106`, the closes `4409` and `4403`, `live_generation` on page and board saves;
for Part 2 migrations 0498 and 0499, the erasure count, the device's drafts.

### 4.6 Stage 6 — The design system, accessibility, the phone, messages and the tour

**Goal.** Shared components get the fixes once, for every screen: dialogs, menus, messages, the
announcer, focus. The board works on a phone and in small windows, comments follow the hub's
option, and the tour is shown once.

**Items, by family.**
- *Design-system foundation:* #1966, #1967, #1968, #1971, #1977, #1978, #1952, #1988, #2001,
  #2003, #2020, #1969, #1811 (keys), #1898.
- *Messages and the announcer:* #1985, #2007, #1992.
- *Focus in the app:* #1996, #1997, #1951.
- *The board on a phone and in small windows:* #1986, #2002, #2022, #1990, #1993, #1995, #2019,
  #2026, #2018, #1989.
- *Comments:* #1979, #1970.
- *Tours:* #2004, #1981, #1908.
- *Small items:* #1994, #2005, #2024, #2025, #2027, #1999, #1948, #1960, #2014.
- *Older:* #1811 (stored order), #1861.

**What is noticed.**
- *Messages:* at most three stand at once on a wide screen and one on a phone; older ones fold into
  "2 more", which opens them, and each keeps its *Undo*. On a board with a side pane open, messages
  stand beside the pane, not across it. On a phone the act stands under the sentence. A board's
  removal message names the object. Every undo says "Undone.".
- *A screen reader* hears every sentence said at once, not only the last; a progress bar no longer
  reads every change of its words; a dialog wraps Tab at its ends; a dialog whose list arrives late
  puts the focus into the list.
- *Focus:* moving onto the header's search with Tab no longer opens the palette. A board opened by
  mouse after a sign-in with Enter draws no focus ring. The sidebar no longer takes the focus when
  the section changes from outside it (point 10).
- *Menus:* a chosen item's mark stands at the start, the row tinted, if the owner agrees (point
  11). A panel opened from a menu row by the pointer draws no focus ring.
- *An unavailable quiet button* has no box; disabled text has a token of its own.
- *Small windows:* a window lower than 500 pixels gets the board's panes at the foot, a capped dock,
  and full-height dialogs. At 200 % zoom the new board's sheet shows whole rows.
- *The board on a phone:* *Show everything* fits into the room beside an open pane and keeps the
  table's "+" and the comment pins inside; covered notes show their sign at fitted zoom; the list
  view stacks its rows; the card's status stands where no box is drawn.
- *Comments* are offered only where the hub uses *Comments*. One comment field with person chips
  serves the board, and people can be named in an entry's comments too; a person named who cannot
  read the entry is not told.
- *The tour* counts as seen when it is shown, so a fresh tab does not show it again.
- *Small items:* boards of one name are told apart in the card dialog; the timer bell says sound
  waits for a first press; the board settings give templates a section of their own; an emptied
  title in the dialog for a new board under a page shows the name the board will get; an unnamed
  person's avatar shows a person sign instead of letters of "Somebody in this workspace".
- *View tabs* can be dragged into an order that is stored for everybody in the place, and moved by
  the tab's menu from the keyboard. Changing the order needs a connection. *The rail's peek* opens
  with each row where its mark stood.

**Leaves out.** Presenting from a phone (#1989, by design), row heights stored in a table (#1999,
by the specification), the undo gap nobody met (#2014), anything for #2018, #1993, #2026, #2027,
#1908 or #1861 before a run, a measurement or a reproduction shows it, and a crash endpoint.

*Technical:* tokens `primitive.breakpoint.low` and `text.disabled`; label hue starts; the
components `Toast`, `Dialog`, `Sheet`, `Drawer`, `Menu`, `ContextMenu`, `ProgressBar`, `Button`,
`IconButton`, `NavLevel`, `Avatar`, `CanvasPane`, `ViewBar`; the frame's announcer and message
stack; `SavedView.position`, the feature key `saved_view_order` and migrations 0491 and 0492;
mentions in `CommentCreated`, each checked against the entry's read right.

### 4.7 Stage 7 — Search, import and the inventory's speed

**Goal.** Every import kind can be written, board files are read within their memory bounds and
escaped correctly, and search finds boards where it shows them. The inventory's large views are
measured, then made to meet their budget.

**Items.** #1982 (built first, §3), #1983, #2013, #1984, #2012, #2023, #2008, #1998, #2000,
#1795.

**What is noticed.**
- *An import* of Markdown, HTML, Word or Excel files works again.
- *A board file* read from JSON stays within its memory bound; a list mark split over two runs of
  text is escaped; an outline node's height counts only the letters drawn.
- `hubctl` says a size bound in bytes.
- *A page of 25 boards found by their words* answers within 200 milliseconds.
- *A reader kept from a page* sees a board under the nearest page above it they may read, not at
  the top of *Contents*. Offline it stays at the top.
- *Contents under Show: Whiteboards* searches boards, and the hits link to the boards.
- *An administrator of a large inventory* gets the health, software and map views within the
  budget, after the measurement, the stage's first step, says which design does it.

**Leaves out.** A cache before the measurement, accent folding for the board search, and the
reader's view of a board's place offline.

*Technical:* migrations 0476 and 0477 are on `main` with #2034, not built here;
`Whiteboard.shown_under_page_id`; a port method `ReadableAncestors`; the passage window in
`WhiteboardWordPassages`; migration 0493 reserved for #1795.

### 4.8 Stage 8 — Convergence

**Goal.** The website and the roadmap say what is released, and the convergence milestone gets a
version that can be released. The maintenance declaration waits for the owner.

**Items.** #1353, #1362, #1818.

**What is noticed.**
- *A visitor of hubtask.eu* finds the desktop and phone apps as direct downloads with their
  checksums and keys, the note that they are in no store before 2.0, and the warning an unsigned
  installer brings (point 7). The page no longer says the server is complete "through 0.9". The
  checksums come from the site's own content, written after each release; the site asks nothing
  of anybody when it is built.
- *The roadmap* names what runs and what is released, and calls convergence by a version that can
  follow v0.11.0 (point 22).
- *The maintenance declaration* (#1818) is built only if the owner adopts it (point 23).

**Leaves out.** Any counting of active accounts, and any request the site's build would make.

*Technical:* `apps/website/src/routes/download/+page.svelte`, `roadmap/+page.svelte`, a data file
in the site's content and the release workflow's step that writes it, `docs/roadmap.md`,
`apps/website/AGENTS.md` (an owner's rule), UC-SYN-07 *Today*.

---

## 5. The use cases

### 5.1 Checks this concept makes true or touches

| Use case and check | Stage | Effect |
|---|---|---|
| UC-MED-03 *Goal*, checks 2, 3, 7 | 2 | made true, proven against the races |
| UC-MED-01 checks 5, 8; UC-MED-06 checks 2, 6 | 2 | touched |
| UC-CNV-08 checks 2, 8 | 2 | touched; check 2 changed by point 13 |
| UC-DOC-14 new check 5 | 2 | added by point 13 |
| UC-PRV-03 *Story* (media nobody else uses) | 2 | made true; *Today* corrected |
| UC-PRV-03 checks 3, 5, 9, 13, 14, new 15 | 2 | made true; words changed (§5.2) |
| UC-PRV-01 checks 3, 4, 5, 9 | 2 | words changed (§5.2) |
| UC-BAK-08 check 3 | 2 | extended (point 12) |
| UC-SVC-05 check 9 | 2 | made true |
| UC-INS-22 check 2 | 2 | extended (§5.2) |
| UC-AUD-07 checks 3, 4 | 3 | made true on every database |
| UC-INS-19 check 8 | 3 | touched: the acknowledgement is audited |
| UC-INS-14 check 2 | 3 | made true for restores |
| UC-BAK-05 checks 5, 6 | 3 | read, unchanged |
| UC-INS-03 | 3 | new check 6 (point 16) |
| UC-INS-11 check 5 | 3 | unchanged |
| UC-LIF-04 | 3 | touched: the sweep's cost |
| UC-ID-04, UC-ID-10, UC-INS-09, UC-INS-12 | 3 | words changed (§5.2) |
| UC-SYN-04 checks 1, 3, 4 | 4 | check 1 made true for every record |
| UC-WRK-38 checks 7, 8 | 4 | check 8 made true |
| UC-SYN-01 checks 3, 6 | 4 | check 6 made true |
| UC-TIM-01 check 9 | 4 | touched |
| UC-DOC-02 check 3; UC-DOC-19 check 7 | 5 | words changed (point 9; check 3 also point 73) |
| UC-CNV-01 check 9 and *Where it ends* | 5 | words changed (point 9) |
| UC-DOC-06 *Goal*, check 4; UC-DOC-02 *Goal* | 5, point 73 | made true through every door; words per part (§5.2) |
| UC-DOC-15 check 3; UC-PRV-01 check 13 | 5, point 73 | words per part; check 13 made true against an open editor |
| UC-BAK-06 *Where it ends* | 5, point 73 Part 1 | a new item |
| UC-CNV-05 checks 3, 7, 8, 9 | 5, 6 | touched |
| UC-CNV-06 checks 2, 3 | 5 | touched |
| UC-CNV-01 check 4 | 5 | kept true after a reconnect |
| UC-CNV-01 checks 32, 36 | 5 | unchanged (point 31) |
| UC-PLN-01 check 4 | 5 | unchanged |
| UC-CNV-09 check 7 | 6 | made true |
| UC-WRK-19 *Where it ends* ("@ for people") | 6 | made true |
| UC-CNV-04 check 6 | 6 | words changed (point 19) |
| UC-CNV-11 check 3; UC-CNV-02 | 6 | unchanged |
| UC-WRK-17 | 6 | touched: saved views get an order |
| UC-IMP-05 checks 6, 7; UC-IMP-01 check 10 | 7 | made true in the database |
| UC-CNV-10 check 7 | 7 | made true online |
| UC-CNV-01 check 25; UC-DOC-01 check 9 | 7 | touched |
| UC-CNV-11 | 7 | its checks served by #1983, #1984, #2012, #2013 |
| UC-AST-06, UC-AST-11 | 7 | budgets only |
| UC-SYN-07 check 1 | 8 | *Today* corrected to met |
| UC-SYN-07 check 2 | 8 | made true (point 7) |

The analyses did not read the sync use cases check by check for #2009 to #2011, nor the numbers
of UC-CNV-11's checks; the specification names them.

### 5.2 Changes to a *Goal*, *How to check* or *Where it ends*

Each change is marked **the owner's decision** (decided by releasing this concept, or by the
`decision` issue named) or **correction** (a wrong statement or reference set right).

**UC-PRV-03** (stage 2) — the owner's decision.
- Check 3, after "their sessions and tokens are ended": "; nothing they signed in with is left — no
  earlier password, second factor, recovery code, passkey, single-sign-on link or app they
  allowed;"
- Check 5 becomes: "*Delete in full* for a person who still runs automation rules is refused with
  `privacy.erasure_blocked_by_rule`, naming what to do first; the case waits with that reason,
  nothing is erased, and the owner starts it again on the same case."
- Check 14, appended: "; the case waits with that reason."
- New check 15: "An erasure that failed until the system stopped trying waits with that reason; it
  is not shown as being answered and cannot be marked answered."
- Check 13, only if point 4 is answered with a kept sign-in, appended: "the account keeps its
  password and passkeys."

**UC-PRV-01** (stage 2) — the owner's decision. Check 3: the moves gain "in progress → waiting (by
the job only), waiting → in progress or rejected". Checks 4, 5 and 9 gain: "a waiting case counts
as open".

**UC-BAK-08 check 3** (stage 2, point 12) — the owner's decision. It becomes: "Before traffic is
admitted after a point-in-time recovery, the legal holds placed after the restore point are placed
again, then the data subject cases of the rewound period are written again in their latest state —
a completed restriction restricts the account again —, and then the erasures completed after it are
re-applied; a workspace whose deletion was requested in the rewound period is named to the
operator; a hold released after the restore point stays in force until its owner releases it
again."

**UC-INS-22 check 2** (stage 2) — the owner's decision. It becomes: "A file that is not a PNG,
JPEG, GIF or WebP image - an SVG included -, that is larger than 5 MB, or that is wider or higher
than 10,000 pixels or larger than 50 million pixels, is refused with a stated reason, and the
workspace's pictures stay as they were."

**UC-CNV-08 check 2** (stage 2, point 13) — the owner's decision, `decision #1963`. Appended: "An
office file placed on a board by a person who may write none of the places that hold it becomes
the board's own copy; an edit of it reaches no other board or page."

**UC-DOC-14** (`docs/usecases/knowledge/UC-DOC-14-put-pictures-and-files-on-a-page.md`; stage 2,
point 13) — the owner's decision, `decision #1963`. Its checks 1 to 4 stay. New check 5: "An
office file placed on a page by a person who may write none of the places that hold it becomes the
page's own copy; an edit of it reaches no other page or board."

**UC-INS-03** (stage 3, point 16) — the owner's decision.
- New check 6: "Where a workspace has no owner who counts, `hubtask workspace grant-owner
  --workspace <short name> --email <address>` makes one of its active members its owner, records it
  in the workspace's trail and the instance journal as the machine's, and refuses while the
  workspace still has an owner who counts."
- *Where it ends*, a new bullet: "The machine names an owner only among the workspace's own active
  members, never an account of another workspace or a new one, and never while an owner who counts
  remains."

**UC-ID-10 *Where it ends*** (stage 3, point 18) — the owner's decision. From "Disconnecting a
provider from an account is an administrator's tool today and is not required here." to
"Disconnecting one provider from one account is not offered; removing the provider disconnects
everybody connected through it, and each is told (UC-ID-04 check 9)."

**UC-INS-12 check 2 and UC-INS-09 check 5** (stage 3, point 17) — the owner's decision, `decision
#1407`.
- UC-INS-12 check 2, from "including "you are the operator because this installation has one
  workspace" when the register is empty" to "including, when the register is empty, a sentence
  that the workspace's owner runs it; in single mode the sentence names neither an installation nor
  an operator".
- UC-INS-09 check 5, from "as "set by the installation" where locked" to "as set for every
  workspace where locked — in single mode as "applies to every workspace", never naming an
  installation —".

**UC-ID-04 *Where it ends*** (stage 3) — decided by the owner already ("fifth answers" 5 and 6),
marked `decision #1396`. Bullets 1, 2 and 4 become:
- "No reset by an administrator in the web app. Where no mail goes out, `hubtask account reset-link
  --workspace <short name> --email <address>` on the server's machine prints the reset link the
  mail would carry."
- "No reset that skips the second factor: somebody who lost both the authenticator and the recovery
  codes asks an administrator to reset their second factor, and enrols again."
- Bullet 4 is deleted: the command above is the local recovery.

**UC-DOC-02, UC-DOC-19, UC-CNV-01** (stage 5, point 9) — the owner's decision.
- UC-DOC-02 check 3: "Words typed offline join the page when the device is back - in a page open
  when the connection went, and in one opened offline that this device kept from an earlier
  opening."
- UC-DOC-19 check 7: "… a portal requester reads only help articles; offline a note this device
  opened before is written and joins when the device is back, and one it never opened is read, not
  written, and says so."
- UC-DOC-19 *Where it ends*, replacing the bullet on offline writing: "A note this device never
  opened is written online; offline it says that it waits for a connection."
- UC-CNV-01 check 9: "… a board they never opened included, draws on one this device opened and
  kept, and draws nothing on one read from the copy only; a board in a hub they may not read never
  reaches their device."
- UC-CNV-01 *Where it ends*, replacing the bullet on offline drawing: "Offline, an open board, and
  one this device opened and kept, keeps being drawn on and merges when the connection is back; a
  board read from the copy only is read only, and the trash is read online."

**UC-DOC-02 *Goal* and check 3, UC-DOC-06 *Goal* and check 4, UC-DOC-15 check 3, UC-PRV-01 check
13, UC-BAK-06 *Where it ends*** (stage 5, point 73) — the owner's decision. Which sentence stands
depends on what point 73 releases: Part 1 alone (option 1, until Part 2 follows), Parts 1 and 2
(option 2, or option 1 once Part 2 is built), or nothing (option 3, every sentence as today). The
words are those of `specification/page-restore.md` §7 and §16.
- **UC-DOC-02 *Goal*.** Today: "Several people write one page at the same moment and each sees the
  others' words arrive, without one overwriting another, and an edit made offline merges when the
  device is back." Part 1 alone: "Several people write one page at the same moment and each sees
  the others' words arrive, without one overwriting another, and an edit made offline merges when
  the device is back, unless the page was brought back to another text meanwhile." Parts 1 and 2:
  "Several people write one page at the same moment and each sees the others' words arrive, without
  one overwriting another, and an edit made offline merges when the device is back; when the page
  was brought back to another text meanwhile, the edit is kept on that device and offered to its
  writer instead."
- **UC-DOC-02 check 3.** Today: "Words typed offline in an open page join it when the device is
  back."
  - Part 1 alone: "Words typed offline in an open page join it when the device is back; when the
    page was restored, its draft thrown away, restored from a backup or stripped of personal data
    meanwhile, they are not kept, and their writer is told."
  - Part 1 with point 9: "Words typed offline join the page when the device is back - in a page
    open when the connection went, and in one opened offline that this device kept from an earlier
    opening; when the page was restored, its draft thrown away, restored from a backup or stripped
    of personal data meanwhile, they are not kept, and their writer is told."
  - Parts 1 and 2: "Words typed offline in an open page join it when the device is back; when the
    page was restored, its draft thrown away or restored from a backup meanwhile, they are kept on
    that device and offered to their writer, and when personal data was erased from it, they are
    not kept."
  - Parts 1 and 2 with point 9: "Words typed offline join the page when the device is back - in a
    page open when the connection went, and in one opened offline that this device kept from an
    earlier opening; when the page was restored, its draft thrown away or restored from a backup
    meanwhile, they are kept on that device and offered to their writer, and when personal data was
    erased from it, they are not kept."
  - Point 9's own sentence (above) needs no point 73 in its words, but point 9 is built only with
    Part 1 (point 8), so one of the two sentences with point 9 is the one that stands.
- **UC-DOC-06 *Goal*.** Today: "Every page keeps its history, a person compares two of its versions
  and brings an older one back without losing anything written since." Part 1 alone: "Every page
  keeps its history, a person compares two of its versions and brings an older one back without
  losing anything saved since; what a writer had on screen and not yet saved is not kept, and that
  writer is told." Parts 1 and 2: "Every page keeps its history, a person compares two of its
  versions and brings an older one back without losing anything written since: what was saved stays
  in the history, and what a writer had on screen and not yet saved is kept on that writer's
  device."
- **UC-DOC-06 check 4.** Today: "Bringing an older version back makes it the page's newest version
  and keeps every version in between." Part 1 alone: "Bringing an older version back makes it the
  page's newest version and keeps every version in between; whoever has the page open continues
  from the version brought back, through every door." Parts 1 and 2: "Bringing an older version
  back makes it the page's newest version and keeps every version in between; whoever has the page
  open continues from the version brought back, through every door, and what they had not saved is
  offered back to them on their device."
- **UC-DOC-15 check 3.** Today: "A writer publishes a draft - it becomes the page and a version of
  its history - or throws it away, the page staying as published; a page with nothing waiting is
  refused (`pages.nothing_to_publish`)." Part 1 alone: "A writer publishes a draft - it becomes the
  page and a version of its history - or throws it away, the page staying as published and every
  open editor continuing from it; a page with nothing waiting is refused
  (`pages.nothing_to_publish`)." Parts 1 and 2: "A writer publishes a draft - it becomes the page
  and a version of its history - or throws it away, the page staying as published and every open
  editor continuing from it, what a writer had not saved offered back to them; a page with nothing
  waiting is refused (`pages.nothing_to_publish`)."
- **UC-PRV-01 check 13.** Today: "The intake's first line *From: name <address>* is also removed
  from a page that carries it - from its body, its draft and every version that opens with it, the
  rest of each text kept - and the page's live document is rebuilt from the stripped body, on the
  case and on `REQUESTER` expiry alike; a hold on the workspace keeps it all (decision: the owner's
  sixth answers 11)." Part 1 alone: "The intake's first line *From: name <address>* is also removed
  from a page that carries it - from its body, its draft and every version that opens with it, the
  rest of each text kept - and the page's live document is rebuilt from the stripped body: whoever
  has the page open continues from it, no save or update written before the removal is stored after
  it, and what they had not saved is not kept; on the case and on `REQUESTER` expiry alike; a hold
  on the workspace keeps it all (decision: the owner's sixth answers 11)." Parts 1 and 2: "The
  intake's first line *From: name <address>* is also removed from a page that carries it - from its
  body, its draft and every version that opens with it, the rest of each text kept - and the page's
  live document is rebuilt from the stripped body: whoever has the page open continues from it, no
  save or update written before the removal is stored after it, what they had not saved is not
  kept, and no device shows or offers text of the page from before the removal - a device that kept
  some deletes it when it next opens the page; on the case and on `REQUESTER` expiry alike; a hold
  on the workspace keeps it all (decision: the owner's sixth answers 11)."
- **UC-BAK-06 *Where it ends***, a new item with Part 1: "A page or a whiteboard comes back with its
  text; the history of its live document comes back only with a replace or a new workspace."

**UC-CNV-04 check 6** (stage 6, point 19) — the owner's decision, `decision #1948`. From "A chosen
object carries a bar above it in a fixed order: colour, size, arrow, comment, lock, task from it,
more." to "A chosen object carries a bar above it with the acts its kind has, in the order
`specification-client.md` §11.3 gives each kind."

**UC-SYN-07 check 2** (stage 8, point 7) — only if the owner chooses the page that links the
checksum file instead of naming each checksum: the owner's decision. "The download page names each
file, links the release's signed checksum file, says that the apps are in no store before `2.0`,
and explains the operating system's warning about an installer without a commercial signature."
With the recommended option (d), and with (a), the words do not change.

**Corrections of *Today*, not of a check:** UC-SYN-07 check 1 is met since v0.10.2; UC-SYN-04 is
marked built while its check 1 is not met for pages and boards; UC-IMP-05 is marked verified on
tests that never wrote those kinds; UC-WRK-38 *Today* for check 8; UC-PRV-03, whose *Story* says
"media nobody else uses is removed", records that the erasure now keeps a file a kept entry or a
colleague's version holds. Each is set right in its stage. No sentence of a use case changes
because of the data, contract and application designs beyond §5.2.

---

## 6. The open points

One list for the whole concept. Its numbers are never changed: a new point takes the next free
number, and a point moved to the owner keeps its number. The owner's points come first; then the
points decided here, each with its reason, which the owner may overrule at the release.

**Read the owner's points in this order, by urgency:** 1 and 72 (before anything is built or
deployed), 2, 6, 3; then 4, 12 and 13 (before stage 2); 5 and 7; 73, which closes a privacy
defect, then 8 and 9, which wait on it, and 10 and 11 (before stages 5 and 6); 14, 15, 37 and 48
(can wait); 16 to 26 (low).

"Whose" names the item of `AGENTS.md`, "What you do not decide yourself", that makes a point the
owner's, or the rule that does.

**The release, 2026-12-19.** The owner released the concept with the words "Everything is approved
as proposed", "Ship everything else", and: no further issue is created out of this round; whatever
comes up is handled inside this run. So:

- every owner's point below is decided as its *Recommendation* says. Point 72 is option (a), on
  the existing issues #1982 and #2030. Point 73 is "Part 1 now": Part 2 is built later in this
  run, after a review of its own.
- every point of §6.2 stands as decided there.
- where a point says "No `decision` issue yet", none is opened. This section is the record of the
  answer, and it reaches `main` with the pull request that builds the point.
- a finding outside the step at hand is fixed on the branch or recorded in the build record, never
  filed as a new issue.
- the change to the `run-concept` skill is kept for the end of the run and is not part of this
  release.
- point 1's count is still the owner's to run: only the owner holds the installation's database.

### 6.1 The owner's points

**1. How many boards hold an invisible character in a link's address?** Urgent: before the next
deploy or release to the owner's installation. `decision #1955`.
- *What a person notices:* since the merge, a board whose link address holds such a character can
  no longer be saved at all.
- *Options:* run the count; zero ships as built; above zero, tell those boards' writers first.
  Alternatively keep a stored address the rule would refuse, which departs from the decided rule
  D-06.
- *Recommendation:* run the count. Only the owner can, because only the owner holds the
  installation's database.
- *Whose:* the owner's: the installation's data, and the alternative is a deviation from a rule.

**72. Ship #1982 and #2030 first, as task pull requests of their own?** Urgent: before anything
of this concept is built. No `decision` issue yet; #1982, #2030.
- *What a person notices:* every import of a Markdown, HTML, Word or Excel file fails today, for
  every person (#1982), and the file clean-up can delete a shown file for good (#2030). Built on
  the concept's branch, both fixes reach `main`, a release and the owner's installation only when
  the whole concept merges, after stage 8 and the demo.
- *Options:* (a) two task pull requests on `main` before the concept's branch, each with its own
  issue, tests, design brief (#2030), independent review and merge on the owner's word; #1982
  takes migrations 0476 and 0477, #2030 needs none; (b) build them as the branch's first steps and
  accept that they reach `main` with the whole concept.
- *Recommendation:* (a). The concept's branch then starts from `main` with both in, and every later
  migration number stays. Point 2's answer goes into #2030's pull request; without it, the revival
  waits for stage 2 and the claim and the filter ship alone. A release then carries both (point 6).
- *Whose:* the owner's: a merge is only on the owner's word, and the concept-mode word covers one
  pull request, not two more.

**2. A file marked for deletion that something still shows: bring it back, or keep it marked?**
Urgent: the clean-up's design is built first (point 72). No `decision` issue yet; it belongs to
#2030.
- *The premise:* with #2030, boards, pages and templates count their files as entries do. A
  person's *Delete* of a file something shows is then refused ("This file is still shown on an
  entry, a board or a page, so it is not deleted. It is removed once nothing shows it any more."),
  and the file goes once nothing shows it. Before every server counts this way, a marked file that
  something still shows can come from a person's *Delete*: one made before the build, while a board
  had placed the file and the next recount had not yet counted it, or one made through a server of
  the previous release during the update. It can also come from the race #2030 closes, or from a
  clean-up before the build. Nothing in the row tells these apart.
- *The bound:* so no person's *Delete* is ever undone, only a file marked after a fixed moment can
  come back: the end of the first recount that a server runs once no server of the previous
  release is left. A server cannot see the others, so the clean-up writes one record in the
  instance journal at the first recount of each release. The moment is the first such record of
  the release that follows the one that brought the counting: a release runs only beside the one
  before it, so by then every server counts. A file marked before that moment, or by an older
  server, stays marked under both options.
- *What a person notices:* with either option, a file shown on a board can no longer be deleted by
  hand while the board exists, and a shown file is never deleted for good while it is shown. A file
  marked before the moment stays visible on its board as a file nobody can open, and an operator
  is told how many there are. With "bring back", a file marked after the moment while something
  shows it comes back with its bytes; once every server counts, no known path marks such a file,
  so this is a safety net. With "keep marked", such a file stays unopenable too, and is counted.
- *Options:* (1) bring back a file marked after the moment, and count every marked shown file; (2)
  leave every marked file marked, skip it, count it for an operator.
- *Recommendation:* (1). It undoes no person's choice and costs one statement; if a path nobody
  knows today marks a shown file, the file comes back with its bytes instead of staying
  unopenable.
- *Whose:* the owner's: "anything that could irrecoverably delete user data", and it changes the
  sentence "marking cannot be undone" in `data-protection.md` §5.

**3. How may the server read the trail's months on a managed database?** High: it blocks the
managed half of stage 3. No `decision` issue yet; #1534.
- *What an operator notices:* today a managed database keeps the trail beyond its period. With any
  option but the last, it drops aged months like a self-hosted one.
- *Options:* A, a standing read for the owner role on every month of the trail; B, the drop
  function reads each workspace as that workspace, one after another, with no new policy; C,
  accept it and say so in the support matrix.
- *Recommendation:* B. It adds no standing read across workspaces on the most sensitive table, needs
  no policy per month, and runs the same code on every database.
- *What B departs from:* its two database functions are the first to set the workspace setting
  themselves, one workspace after another, instead of through the one wrapper rule 3 names
  (ADR-0010, as `test/architecture/layers_test.go:159-161` quotes it). The exception is bounded to
  these two functions, which read one workspace at a time, and is written into `multi-tenancy.md`
  §4.3.
- *How it combines with point 48:* the function that moves a month of the trail (point 48, options
  (1) and (2)) sets the workspace itself in the same way, whatever this point chooses. So the
  exception to rule 3's wrapper ships with option B here, or with option (1) or (2) of point 48, or
  with both; it ships with neither only when this point chooses A or C and point 48 chooses (3).
  Each function that ships it is named in `multi-tenancy.md` §4.3 and in the gate's comment.
- *Whose:* the owner's: the retention safeguards, the tenant boundary and an exception to rule 3's
  wrapper.

**4. Under a legal hold, does an account keep its passkeys?** Before stage 2's erasure step. No
`decision` issue yet; #1545.
- *What a person notices:* today a held account loses its passkeys and tokens, so a person who
  signs in only by passkey is shut out, although UC-PRV-03 check 13 promises sign-in.
- *Options:* (1) passkeys stay, tokens, feeds and devices go; (2) passkeys and tokens stay; (3)
  keep the rule and change check 13.
- *Recommendation:* (1). A passkey is a way to sign in; a token is a machine's credential, which
  the rule rightly removes.
- *Whose:* the owner's: a deviation from `data-protection.md` §4.1, and check 13's words.

**5. Merging the Dependabot pull requests, with two new indirect dependencies.** Medium.
#1926, #1929, #1938, #1939, #1940, #1941.
- *What an operator notices:* current packages; the alerts close.
- *Options and recommendation:* #1938 now; #1941 after its icon is renamed on its branch; #1939
  after its licence file is regenerated; #1929 after a rebase; #1940 after the volume test, first on
  the image that keeps the operating system; #1926 per point 24. #1939 brings the indirect module
  `go-abnf`; #1941 brings a small Windows-only package.
- *Whose:* the owner's: "a new third-party dependency", and the merge is only on the owner's word.

**6. Release v0.11.0 now, apart from this concept?** Urgent. #2031.
- *What an operator notices:* the image scan raises 20 high-severity alerts on the published v0.10.2
  image, for six distinct vulnerabilities in Go's standard library 1.27.4 (in three programs) and,
  for two of them, in Go's network library 0.62.0. `main` pins the fixed versions; the alerts close
  only when a newer image is published and scanned.
- *Options:* (a) release v0.11.0 from `main` as soon as the owner's round on its notes allows,
  with #1982 and #2030 in it if point 72's pull requests merged before, else in a patch release
  from `main` after them; (b) wait for this concept.
- *Recommendation:* (a). This concept reaches a release only after its one pull request merges
  (§1.3), which is weeks away; the image should not wait for it.
- *Whose:* the owner's: a release and a merge are only on the owner's word.

**7. May the website offer the apps now, and how does it name the checksums?** Medium: the page
states a falsehood today. #1353.
- *What a visitor notices:* the apps as direct downloads, with checksums, keys and the warning
  about an unsigned installer.
- *Options:* (a) yes, now, and the site reads the release's checksum file when it is built — a
  request at build time, which the website's rule "No API call" (`apps/website/AGENTS.md:8-9`)
  names as its open case; (b) yes, and the page links the checksum file, which changes check 2's
  words; (c) wait for convergence; (d) yes, now, and after each release the release workflow
  opens a pull request that writes the file names and checksums into the site's own content; the
  site's build reads only its own files, and check 2 keeps its words.
- *Recommendation:* (d). The releases carry the apps since v0.10.2, and (d) needs no request at
  build time. The checksums exist only after the release's build, so they follow the release
  notes in a pull request of their own, merged on the owner's word.
- *Whose:* the owner's: the website's `AGENTS.md` holds the owner's rule that ties this to 0.9.5
  and the rule "No API call"; option (b) changes a *How to check*.

**8. How much device storage may kept live documents take?** Before stage 5's kept-state step.
#1973, #1796. Waits with Part 1 of point 73: a kept document states the generation of its live
document, which only that part brings; while Part 1 is deferred, this point does not arise.
- *What a person notices:* how many pages and boards open offline for writing.
- *Options:* a count only; bytes only; both.
- *Recommendation:* both: the 20 most recently opened pages and boards per account, at most 32 MiB
  together, nothing over 8 MiB kept, the least recently opened leaves first. A large board is about
  1.3 MiB. These numbers are a proposal: the first step of stage 5's kept documents measures how
  long a 1.3 MiB kept state takes to apply before the board is drawn (against the 3 seconds a board
  may take to open) and the browser's storage quota, and the bound that ships is the measured one.
- *Whose:* the owner's: decision D-30 of the whiteboard concept names it the owner's.

**9. Is a page or board opened offline from a kept state writable?** Before stage 5's writing step.
#1796, #1973. Waits with Part 1 of point 73, as point 8 does.
- *What a person notices:* offline writing in documents this device opened before.
- *Options:* (a) writable where kept; (b) kept for reading speed only.
- *Recommendation:* (a). The whiteboard concept's probe showed the merge holds with a kept copy and
  loses work without one, so documents never opened stay read only.
- *Whose:* the owner's: the *How to check* and *Where it ends* words of §5.2.

**10. The design-system changes of stage 6, released as tasks of their own inside this concept.**
Before stage 6. Includes `decision #1952`.
- *What is noticed:* the changes of §4.6 in every screen that uses these components.
- *The list:* `Toast`'s act below the sentence on a phone; `Dialog` in a low window and with a
  late field; `Dialog`, `Sheet`, `Drawer` wrapping Tab; `ProgressBar` silent; `Button` and
  `IconButton` unavailable without a box; `Menu`, `ContextMenu`, `Sheet` telling a press from a key;
  `NavLevel` taking the focus only from inside; `Avatar` for an unnamed person; `CanvasPane` low;
  `ViewBar`'s reorder from the tab's menu; the rail's peek aligned. Tokens `low` and
  `text.disabled`.
- *Recommendation:* release the list with the concept. D-12, D-13, D-14, D-17 and D-33 are decided
  already.
- *Whose:* the owner's: `packages/design-system/AGENTS.md` holds the owner's rule that a component
  changes only as a design-system task of its own. No item of the root list.

**11. Does a menu's chosen mark move to the start of the item, its row tinted?** Before stage 6.
#1977.
- *Options:* (a) start and tint in the three menu components; (b) keep the end and record the
  scene's difference.
- *Recommendation:* (a). It matches the scene the owner released and the platforms' own menus.
- *Whose:* the owner's: a deviation from `design-system.md` §4.

**12. After a point-in-time recovery: write the privacy cases back, or document their loss?**
Before stage 2's last step. #1515.
- *What an operator notices:* one more command in the recovery procedure.
- *Options:* (1) build the replacement of cases; (2) document the loss.
- *Recommendation:* (1). A restriction that silently stops holding breaks a principle (P-03).
- *Whose:* the owner's: UC-BAK-08 check 3's words (§5.2); option (2) changes a rule in
  `backup-restore.md` §8.5.

**13. A reader who places an office file on a board or a page: its own copy?** Before stage 2 is
built. `decision #1963`.
- *What a person notices:* today a reader of a board or a page in one hub can place its office
  file on a board or a page of another hub they write, and then edit the original. With (1) they
  edit their own copy, and the original is edited only by those who may write a place that holds
  it.
- *Where the right is asked, with (1):* at the place the person opened the file from, which the
  app names. Where the app names no place, only at the place the file was first put, which the
  server records for every placement after the build. An older app names no place, so it opens a file read only wherever
  that is not the file's first place, until it is updated; the web app is updated at its next load
  after the release.
- *Files a reader placed before the build:* nothing is copied or deleted for them. Such a file has
  more than one place and no recorded first place, so an older app opens it read only everywhere.
  From a board or a page, a person who writes that board or page edits it through the app that
  names the place, as for every file the rule admits; that includes the reader who placed it
  there. Only a new placement makes a copy.
- *Options:* (1) the board's or page's own copy when the placer may write none of the places that
  hold an office file, and the right to edit asked as above; (2) keep; (3) refuse placing.
- *Recommendation:* (1). The copy path exists for boards and pages, and "may write a place that
  holds it" becomes one rule for placing and editing.
- *Whose:* the owner's: authorisation, and the words of UC-CNV-08 check 2 and UC-DOC-14's new
  check 5 (§5.2).

**14. An earlier version of a text in the change log.** Can wait; the documentation is written in
any case. #1882.
- *Options:* (1) document that it stays for its period; (2) (1), and when a text-bearing record is
  deleted, its earlier change records go too; (3) (1), and an erasure removes the records of what it
  deletes.
- *Recommendation:* (2). One rule covers a taken-back comment and a full deletion, without a
  protocol change; devices tolerate gaps in the log.
- *Whose:* the owner's: the retention safeguards.

**15. Does an erasure clear `covered_by` in a board's scene and versions?** Can wait. `decision
#1962`.
- *Options:* (1) clear it; (2) keep it, as the catalogue already says.
- *Recommendation:* (2). It is a bare identifier like every anonymised authorship.
- *Whose:* the owner's: the retention safeguards.

**16. May the server's command line make an existing member a workspace's owner?** Low. #1616.
- *Options:* (a) yes, members only, only when no owner counts; (b) any account of the installation;
  (c) no door, a runbook with SQL.
- *Recommendation:* (a). It leaves the only state nobody can leave without SQL, and it touches no
  content.
- *Whose:* the owner's: a new check in UC-INS-03 and an operator's power over roles.

**17. The words of UC-INS-12 check 2 and UC-INS-09 check 5 in single mode.** Low. `decision
#1407`.
- *Recommendation:* the words of §5.2, which avoid both "installation" and "operator".
- *Whose:* the owner's: *How to check*, and `docs/vision/deployments.md` (D1).

**18. UC-ID-10: correct the sentence, or build a disconnect?** Low. #1507.
- *Recommendation:* correct it (§5.2). A disconnect is a new door and a concept of its own.
- *Whose:* the owner's: *Where it ends*.

**19. UC-CNV-04 check 6 follows the bar per kind.** Low. `decision #1948`.
- *Recommendation:* reword as in §5.2; the released concept built a bar per kind.
- *Whose:* the owner's: *How to check*.

**20. Keep, adjust or revert the merge flow.** Overdue since 2026-11-05; blocks nothing. #1309.
- *Data prepared* (read again on 2026-12-17): from 2026-10-23 to the whiteboard's merge on
  2026-12-15, 106 CI runs on `main`: 95 green (25 of them on a later attempt), 10 red, 1
  cancelled; 106 merged pull requests; two "main is red" issues.
- *Recommendation:* keep, with the corrected sweep cadence of stage 1.
- *Whose:* the owner's: the flow was accepted on the owner's word (ADR-0083).

**21. Flow thresholds over small samples.** Low. #1878, #1879.
- *Options:* (a) keep; (b) a measure breaches only from 10 runs on.
- *Recommendation:* (b). Today two findings stay open on one re-run each.
- *Whose:* the owner's: `ci-cd.md` §11 makes the thresholds the owner's.

**22. Convergence's version and when it opens.** Low; needed before the cut. #1362.
- *Options:* (a) a milestone named "Convergence", its version set when it opens; (b) name it now,
  for example 0.12.0.
- *Recommendation:* (a), opened after this concept and any concept the owner still wants first.
- *Whose:* the owner's: what a milestone delivers and the scope window.

**23. Adopt Open Commons Maintenance?** Low. `decision #1818`, with its DCO and tier questions.
- *Options:* (a) the declaration only; (b) with the usage measurement; (c) not now.
- *Recommendation:* (c) for this concept; (a) when the owner wants it. The measurement keeps a
  per-account history of active days, which has no use until an attestation exists. Take #1818 out
  of the convergence milestone. If adopted, the guarantee words "via DCO" are reworded to the
  licence's own inbound terms, and tier values wait for data.
- *Whose:* the owner's: the licence's ADR, the website's owner rule on maintenance promises, and
  new personal data.

**24. pdf.js 6.** Low. #1926.
- *Recommendation:* stay on 4.10 and close #1926 with the reason, with an ignore for the major
  until pdf.js 6 runs without WebAssembly evaluation.
- *Whose:* the owner's only if version 6 needs `'wasm-unsafe-eval'`: a deviation from
  `security.md`; closing the pull request is the owner's word too.

**25. The storm test's bound, only if stage 1's fix does not hold it.** Low. #1762.
- *Recommendation:* build the fix and measure first; bring a looser bound only with the measured
  pool wait.
- *Whose:* the owner's. No subject document names the factor 2 or the 50 ms floor: they are
  `fairnessFactor` and its floor in `test/load/storm_test.go` alone (corrected 2026-12-20:
  `multi-tenancy.md` §4 says neither).

**26. Confirm one reading of feedback round 2.** Low. `decision #1945`.
- The whiteboard's D-78 read "Option 1 as proposed" as including the board's colour. One line from
  the owner confirms it, and the record closes.
- *Whose:* the owner's: the owner's own words.

**37. Invented sign-in tokens: limit them per address?** Can wait; it has its decision issue.
`decision #1957`.
- *Today:* before the sign-in check, the only counter a token request meets is one per token. An
  invented token is new each time, so it always gets a fresh counter and costs one database
  lookup. Charging a failed token to its address afterwards would refuse nothing, because the
  next invented token meets only its own fresh counter, so it is not built.
- *What a person notices:* with (a), nothing. With (b), everybody behind one shared address — an
  office, a mobile network's shared address — is refused for a while once one of them, or an
  attacker among them, has sent that many failed tokens.
- *Options:* (a) keep today's behaviour and write down why in `security.md`; (b) a counter of
  failed tokens per address, read for every token request from that address before the lookup.
- *Recommendation:* (a), until a measurement shows the lookup's cost matters. Stage 1's fix for
  #1762 already makes a refused token cheap where the load test measured it.
- *Whose:* the owner's: a security control, and (b) refuses people who did nothing wrong.

**48. Who moves stray trail entries into their month?** Can wait: the alert and RB-A34 stay the
safety net. #1513.
- *Today:* entries that landed in the trail's catch-all partition stay there for ever; the runbook's
  hand-written SQL moves them, and on a managed database it sees no row.
- *What changes:* a database function moves one month. It deletes audit entries from the
  application's own database role and becomes the second writer of the marker that today only the
  workspace purge sets; the trail's documents say such entries are never dropped. While it runs,
  it holds the lock that every audit write of every workspace waits on. It reads and moves each
  workspace's entries as that workspace, setting the workspace itself inside the database, as
  point 3's option B does: an exception to the one wrapper rule 3 names (ADR-0010,
  `test/architecture/layers_test.go:159-161`). Its bound: one workspace at a time, the caller's
  setting restored before it returns, every statement also naming the workspace.
- *Entries of a workspace that no longer exists:* they stop the move of their month. Nothing is
  moved or deleted for that month; the instance journal records it as left over, and later passes
  skip it, so they take no lock for it again and the later months still move. The existing gauge,
  its alert and RB-A34 tell the operator, who handles that month by hand.
- *Options:* (1) the server's leader calls it, one month per hourly pass; (2) an operator's
  command calls it, RB-A34's procedure on every database; (3) keep RB-A34's manual procedure and
  fix only its managed-database half; no function is written.
- *How it combines with point 3:* options (1) and (2) ship the exception to rule 3's wrapper
  whatever point 3 chooses; option (3) ships none. With point 3's option B as well, three functions
  carry the exception; with A or C and option (3) here, none does.
- *Recommendation:* (1) if the measured lock stays under about a second, else (2). Stage 3's first
  step measures it with 10,000 entries.
- *Whose:* the owner's: a retention and immutability safeguard, a departure from `audit.md` and
  `data-retention.md:101`, and, with (1) or (2), an exception to rule 3's wrapper.

**73. Release the page-restore proposal: Part 1 now and Part 2 as its own step, both together, or
neither?** Before stage 5's blocks 5p1 and 5p2. Not low: one of the defects it closes, R-3, is a
privacy defect of today's code. No `decision` issue yet; #1819 and four defects without an issue
(§2.3). The design is [`specification/page-restore.md`](./specification/page-restore.md), in two
parts the owner releases apart from the rest of stage 5.
- *What a person notices today:* when a page is brought back to an earlier version through the API,
  a script, MCP or `hubctl`, or its draft is thrown away, the people who have the page open keep
  the earlier text on screen; their next keystroke or save writes it back over the restored text,
  and so does a writer who opens the page later. The web app's own restore reaches only the editor
  of the person who made it. After an archive restored with *merge*, a page's live document can
  lock, so that nobody can write the page live again, and with *skip* the archive's words join
  today's text (R-1, R-2). After a personal-data erasure removes an intake's first line, *From:
  name <address>*, from a page, a writer who had the page open writes the line back with the next
  keystroke and save (R-3). Two tabs of one person keep their unsent words of a page in one place,
  so the last tab's words replace the other's (R-4).
- *The two parts.* **Part 1, the server core:** every restore, discarded draft, archive restore and
  erasure starts the page's live document afresh from the page's saved text, through every door.
  Each open editor says why, shows "Opening the page as it now stands…" for a moment and opens again
  on the new text; the web app's own restore does the same instead of merging into the open
  editors. A board's writers start again the same way after an archive restore. An archive restored
  with *merge* or *selective* brings back a page's and a board's text but not their live documents'
  history (O-6). Two migrations, 0489 and 0495. **Part 2, drafts and kept words on the device, and
  the erasure count:** what a writer had on screen and not yet saved is kept on that device as a
  draft, with *Show*, *Copy text*, *Keep as a new page* and *Discard*, listed under *Kept texts* in
  the account menu; each tab keeps its own words (R-4); a page counts its erasures, so that no
  device ever shows text of a page from before an erasure. Two more migrations, 0498 and 0499.
- *Option (1), Part 1 now, Part 2 as its own step with its own review.* A restore always reaches
  every open editor and every later opener. A writer whose page is restored loses, until Part 2:
  what it typed after its last save went out — up to the last 1.5 seconds before the restore, and
  whatever it typed before its editor learns of it, which takes the server's ring, at most 30
  seconds if a ring is lost; what it typed into a page whose save was then refused; what its device
  kept unsent for the page from before the restore (typed offline, or in a tab closed before it was
  answered); on a board, what it drew since the last save. The words saved before stay in the
  page's history. The person is told in every case (`app.pages.live_moved_lost`) but one: a writer
  who left the page in the moment before its editor learned of the restore is told nothing. So the
  requirement that no words are dropped silently stays unmet until Part 2. The use-case sentences
  "Part 1 alone" of §5.2 hold meanwhile.
- *Option (2), both together.* Nothing is lost that O-3 does not name, and the person gets the
  words back as a draft. The corrections of Part 2's last review round are not reviewed again; a
  defect found after the release would sit in the device's store, where other people's words are.
  The sentences "Parts 1 and 2" of §5.2 hold.
- *Option (3), defer both.* Today stays: a restore through a script, MCP or `hubctl`, a discard and
  an archive restore are undone by the next writer's save; R-1 and R-2 keep locking live documents;
  R-3 keeps writing an erased name and address back into a page, its versions and its live
  document, so the erasure is undone, against UC-PRV-01 check 13; R-4 keeps dropping one tab's
  words. Each is written as a `finding` issue so that none stays without a record. Everything that
  depends on the proposal waits too: the kept live documents (#1796, #1973; points 8 and 9), the
  use-case sentences of §5.2, the scenes of §7 marked "point 73", and the migration numbers 0489 and
  0495 to 0499, which stay unused. #1958 and #1961 do not wait: #1958 is built on today's protocol,
  and #1961 stays decided as kept (point 31).
- *When each defect closes.* R-1 and R-2: with Part 1, at the release that ships it, for every
  archive restore its servers run, the gate closed too; a restore job a server of the release
  before takes keeps them. R-3: with Part 1, at the next release, whose first migration opens the
  gate. R-4: with Part 2, at the release that ships it; it needs no gate. Part 2's erasure count
  works once the release after Part 2's opens its own gate.
- *For operators:* Part 1 ships with the release gate closed; the next release's first migration
  opens it (O-1). New counters: closes by code, seeds by outcome with an alert when a seed is too
  large, resets by cause. A page whose live state grows above 16 MiB stays readable and says so
  (`app.pages.status_too_large`).
- *Part 1's questions.* **O-1, the release gate:** (1) a gate, so that no older server misreads a
  write, while the restore gap and R-3 stay until the next release; (2) no gate, live at once, while
  during each rollout an older server hands out earlier text beside the new and refuses newer
  clients' saves. Recommendation (1). **O-2, open editors start again:** (1) as designed; (2) no
  generation, which keeps today's gap; merging open editors' words into the restored text is not
  possible in this design. Recommendation (1). **O-4, browser tabs of an earlier release:** a tab
  left open across two releases without reloading becomes read only on nearly every page edited
  since, its saves are refused and its unsaved words are lost when it is left — the one exception to
  §1.2's older-clients rule. (1) accept; (2) keep the gate closed one release longer; (3) tell such
  tabs to reload, which what they ship cannot do. Recommendation (1). **O-6, merge and selective
  archive restores:** (1) the text comes back, the live document's history does not; (2) bring the
  archive's history into a new generation, more import code for a history nobody reads.
  Recommendation (1).
- *Part 2's questions.* **O-3, where words still leave a person's reach:** every end of a session
  deletes the device's store with its drafts and kept words — a sign-out always, and an end nobody
  chose (an expiry, an administrator's revocation, a refused credential, a replaced workspace)
  in the usual case. The device cannot tell an end that left the person's access from one that took
  it. (a) Delete them at every end nobody chose, and say so: in the sign-out dialog
  (`app.live.drafts_kept_hint`) and at the next sign-in where anything was removed
  (`app.live.drafts_removed_session`); (b) let the server tell the device which kind of end it
  was, so drafts survive an expiry — which would tell whoever holds a token whether it was revoked,
  expired or unknown, a change to what sign-in reveals and a security decision of the owner's.
  Recommendation (a). The other paths: a tab that dies within 1.5 seconds of its last keystroke
  (10 seconds on a board) — accept, rather than one store write per keystroke; words an older app
  kept for a page reset since — say `app.live.draft_unplaced` and delete them, rather than placing
  fragments or deleting silently; a browser that refuses a store, a device that never opens the
  page again, a lost page, board or hub — accept. **O-5, an erasure keeps no draft:** (1) the
  person's unsaved text of an erased page is not kept and `app.pages.live_moved_erasure` says so;
  (2) keep it, the erased line in it, until the person discards it. Recommendation (1).
- *The use-case sentences that change*, today and per option, word for word: §5.2.
- *Tried before it is built* (`specification/build.md` §5p1, §5p2). Before Part 1: T-1, the bytes
  an empty document encodes to; T-2, how large the seed of a page of 1 MiB of text grows, in five
  shapes, against 16 MiB; T-3 and T-4, whether the editor writes a seed into the document at once
  and while read only; T-5, whether browsers send the connection's extra name and the server
  accepts it; T-6, that an editor torn down and built 50 times leaves nothing behind; T-7, that the
  client reads numbers up to 2^53 − 1 exactly. Before Part 2: T-6b, how long a board's 4 MiB mirror
  takes to write every 10 seconds; T-9, whether a late write recreates a deleted store; T-10, that a
  tab's lock tells a duplicated tab apart. Each outcome has its design written first.
- *How far the design is checked:* the server core held in three review rounds; the device part
  changed in every round; the corrections of the last round are not reviewed again. Not verified:
  the editors' library's behaviour (T-1, T-3, T-4, T-7); the seed's size (T-2); R-1 to R-4, read in
  the code and not reproduced; T-9 and T-10; how a tab of an earlier release shows a problem code it
  has no words for; whether a restore job's deletion journal re-applies an intake-line erasure after
  a workspace is replaced from an archive older than it. Nothing was run.
- *Recommendation:* (1), with the recommendations of O-1 to O-6. An undone restore and R-3 are
  worse than a told loss of the last unsaved moment, and Part 2 is the part that needs another
  review.
- *Whose:* the owner's: the *Goal* and *How to check* of UC-DOC-02, UC-DOC-06, UC-DOC-15 and
  UC-PRV-01 and the *Where it ends* of UC-BAK-06; a person's unsaved words not kept (option 1, O-3,
  O-5); the exception to §1.2's older-clients rule (O-4); and, with O-3 (b), what sign-in reveals.

### 6.2 Points decided here

Each is decided by the option that changes no rule, gate or use case, with its reason.

27. **#1956, media links on any workspace's address.** Keep, and write one sentence in
    `security.md`. The link opens only what it was made for. Closes `decision #1956`.
28. **#1959, a byte route.** Keep and close: the documentation exists, and the route would depart
    from `arc42.md` §8.4.
29. **#1953, undo after *Reveal*.** Keep: an undo the person did not make does not show their
    words. Closes `decision #1953`.
30. **#1954, a covered note across a *Reveal*.** Keep: nobody showed it, and the alternative
    changes how covers merge.
31. **#1961, a background set through the API.** Keep; the contract already says so. Making such
    a write reach an open board would need a door that starts the board's live document afresh,
    which ends every open writer's session (point 73); it is not proposed.
32. **#1951, the board's Tab stop.** Keep before the islands.
33. **#1960, *Cancel* on the new board's sheet.** Keep the board.
34. **#1949, concept labels as references.** D-numbers are existing identifiers under today's rule,
    so they stay. The A-labels, which share their letter with the alerts, are not cited in new
    text. ADR-0118 is not edited.
35. **#1950, end of the hand-out.** Build the message: a realtime message an older peer ignores.
36. **#1958, large live messages.** Both: send in parts, and stop on a final refusal.
37. **#1957.** Moved to the owner's list (§6.1): the planned defence refused nothing.
38. **#1819.** Moved to the owner's list as point 73 (§6.1): the design changes what writers
    notice and the words of five use cases.
39. **D-20's cap on `writes`.** Cap at the scene version the server saves; an older writer steps
    aside as D-29 already does.
40. **#1974, the hub list's shape.** An `expand=viewer` on the existing hub list.
41. **#2011, another account's key.** Refuse it; no change of the table's key. For the minutes of
    an update both halves stay open: a new server serves an old server's record to any account of
    the workspace, and an old server replays a new server's record to another account.
42. **#1991, which follow ends.** Only one begun while presenting; UC-CNV-05 check 3 ends a follow
    by the follower's own move.
43. **#1615, the rollout window.** Accept that an old pod does not list a waiting case for the
    minutes of an update.
44. **#1903, the pixel bound.** 10,000 pixels a side and 50 million pixels: phone photos pass,
    picture bombs do not.
45. **#1534, the old answer `unreadable`.** Kept in the code for one release, because a pod of the
    previous release may meet it.
46. **#1583, what a restore writes.** The live address, state and deletion marks stay; the archive
    brings only content. A restore in place starts only in an active workspace (read in the code),
    so keeping the live state never leaves a scheduled purge over restored data.
47. **#1902, the acknowledgement's entry.** Written every time, as the event matrix says.
48. **#1513.** Moved to the owner's list (§6.1): it changes a retention and immutability
    safeguard.
49. **#1897, unsent changes of a lost hub.** As today: sent, refused, listed with the person's own
    words. The owner is asked only if discarding is wanted.
50. **Offline moves.** The latest change wins, on the place's own clock, as the rule already says.
51. **How an app knows what the server takes.** A key in the existing open feature map:
    `offline_moves`, and for the new request members `whiteboard_restore_marker` and
    `saved_view_order`, because an older server refuses a member it does not know. Point 73's
    member `live_generation` needs no key: the app sends it only after the server's own realtime
    message `103`, which comes only once every server runs that release.
52. **A refused move.** The server answers the place as it stands, so the copy returns too.
53. **#1894.** Refuse offline what the copy does not hold, as the vocabulary and timers already do.
54. **Existing copies.** One snapshot over the copy fills the new filing; the copy stays usable.
    A record of the whole workspace is filed as such and never swept; only a record the snapshot
    should have rewritten and did not is removed.
55. **A stale timer stop.** Settled silently, as a stale move is.
56. **#1999.** The specification's rule stands; the template's stored height follows its rows.
57. **#1989.** A phone follows a presentation; close by design.
58. **#2004.** A tour counts as seen when it is shown, as the rule "once per person" asks.
59. **#2014.** Close with the limit written into `specification-client.md` §3.6.
60. **#1861.** Leave open until a crash's console output names the cause.
61. **#2018.** A screen-reader run first; build only what it shows.
62. **The message stack on a phone.** Fold older messages instead of queueing them, so every *Undo*
    stays reachable; keep today's place under the top islands.
63. **The view bar's keys.** No `Alt+Left` or `Alt+Right`, which are the browser's back and forward;
    the tab's menu offers *Move left*, *Move right*, *Move to start*, *Move to end*.
64. **pgvector 1.0.** Pin the image that keeps the operating system first; the operating system's
    change follows on its own, with a collation note.
65. **Rust packages.** A `cargo` entry in `dependabot.yml`, which `security.md` already asks for.
66. **#2008 offline.** The board stands at the top offline; named in UC-CNV-10 *Today*.
67. **#2000.** Keep the board's find as specified; one sentence names the difference.
68. **#2008, the stored parent.** A restricted page's identifier stays in `parent_page_id`;
    nothing new is said of it.
69. **#2012.** The server's sentence names "bytes", like its three siblings.
70. **#1795.** The measurement first. If it shows the reads as the cost: one read of the inputs
    in flight per hub, shared by the readers who wait for it, each reader judged on its own in its
    own time zone; the rest by the measurement.
71. **The order.** If #1982 and #2030 stay on the concept's branch (point 72), they are built
    before stage 1 (§3).

---

## 7. The views

Every changed screen is drawn as a scene in [`mockups.html`](./mockups.html), by the id below. Each
scene shows the states full, empty, refused and offline at 1440 wide and at 390 x 844, unless a
line names other states or sizes. A screen with no visible change has no scene. A scene that draws
what an owner's point decides says "waits for point N". Where today's screen could not be
established from the code, the scene draws no "Today" frame and says so.

**Stage 2 — privacy and pictures**
- `privacy-list` — the case list with a waiting case, its reason and the *State* filter.
- `privacy-case-owner` — a waiting case for an owner, one state per reason, with *Start again*.
- `privacy-case-admin` — the same case for an administrator, without the button.
- `privacy-restart` — the *Start again* confirmation; refused at once for the last owner.
- `privacy-trail-entry` — the trail entry *Privacy request stopped*, in today's columns.
- `pictures-refused` — a person's picture, a desk logo and a workspace picture refused for type
  and for size.

**Stage 3 — single mode** (only after point 17)
- `instance-operators-single` — the installation overview's operators tile, register empty.
- `settings-source-single` — a locked setting's source line in single mode and multi mode.

**Stage 4 — the device's copy**
- `sync-move-offline` — the sidebar: a move waiting, sent, refused; an older server's sentence.
- `sync-queue-panel` — the sync line's list: a waiting move, a refused move, a change refused after
  access ended, a lost capture.
- `sync-entry-not-held` — an entry write offline that needs a connection; no "Today" frame.
- `sync-hub-revoked` — the sidebar after a hub's access ended; an open page of that hub, without a
  "Today" frame for the page.

**Stage 5 — live documents**
- `live-too-large-page`, `live-too-large-board` — a change too large, with *Try again*; on a
  phone's board "Not saved" under the title, the sentence and *Try again* where the title's
  details stand.
- `live-reader-private` — a reader told that private mode is on.
- `live-follow-ends` — following ended with the presentation, and when the person left.
- `live-restore-message` — the others' message naming the exact version.
- `live-history-pane` — versions of one minute with seconds; the marker before a restore, English
  and German.
- `live-trashed-card` — *In the trash* on a board card, a chip, the links list, an embedded card.
- `live-embed-failed` — an embedded board's header that could not be read.
- `live-import-working` — the import dialog while the server still works.
- `live-sidebar-loading` — drawn only if the measurement after #1974 shows a bare section; no
  "Today" frame.
- Part 1 of point 73 (`specification/page-restore.md` §6), each scene "waits for point 73":
  - `live-reopening` — a page and a board opening again, read only, with
    `app.pages.status_reopening` or `app.whiteboards.status_reopening`; the sentence said for each
    cause (`app.pages.live_moved_restore`, `_discard`, `_import`, `_erasure`), and
    `app.pages.live_moved_lost` where unsaved text went.
  - `live-erasure` — the erasure's sentence, with no banner.
  - `live-older-tab` — a tab of an earlier release: today's `app.pages.status_refused` and a failed
    save.
  - `live-too-large` — a page only: read only, `app.pages.status_too_large` in its status line; a
    board has no such state.
- Part 2 of point 73 (`specification/page-restore.md` §14), each scene "waits for point 73":
  - `live-draft` — the draft's banner on a page, a note and a board, with one kept text and with two
    from two tabs (`app.live.draft_title` with its count, `draft_body`, `draft_from`); *Show* open
    with *Copy text*; *Keep as a new page* (or whiteboard) done, titled `draft_kept_title`;
    *Discard* asking `draft_discard_confirm`.
  - `live-unplaced` — `app.live.draft_unplaced`, words an older app kept that could not be placed.
  - `live-drafts-removed` — `app.live.drafts_removed_access` beside the copy's notice;
    `app.live.drafts_removed_session` at the next sign-in.
  - `live-kept-texts` — *Kept texts* (`app.live.drafts_waiting`) in the account menu, its list.
  - `signout-kept-hint` — the sign-out dialog's added line `app.live.drafts_kept_hint`.
- Built last in the stage, the kept live documents (#1796, #1973), waiting with Part 1 of point 73
  and with points 8 and 9:
  - `sync-page-offline` — a page opened offline from a kept state, refused on reconnect, never kept
    ("Not connected. This device never opened this page before…"), reset on the server meanwhile:
    the kept copy deleted unseen and `app.pages.live_moved_lost` with Part 1, the draft of
    `live-draft` with Part 2.
  - `sync-note-offline` — the same for a note.
  - `sync-board-offline` — a kept board offline, a never-kept board, connecting.
- The placeholder notes in `live-too-large-page`, `sync-page-offline` and `sync-note-offline` give
  way to these scenes.

**Stage 6 — messages** (also in German)
- `toasts-stack` — one, three, five with "2 more" opened and closed; offline *Undo*.
- `toasts-board-pane` — at 1280 with the history pane open; at 820 with the import pane.
- `toasts-phone-sheet` — at 390 over the history sheet, its heading and *Close* free.
- `toasts-single` — success, warning, danger, with *Undo* or an act.
- `toasts-removal-named` — two notes removed one after another; a shape removed, named by its
  kind; a covered note removed, named "A covered note".

**Stage 6 — the board on a phone and in small windows**
- `phone-board-covered` — fitted zoom with covered notes, the maker's and the others' view, light
  and dark.
- `phone-board-card` — an entry card for a writer, a reader and in a picture; the status position.
- `phone-board-list` — the list view stacked, long words; an empty board; a reader.
- `phone-board-low` — 844 x 390 and 667 x 375, each of the seven panes.
- `phone-board-fit-import` — *Show everything* with the import pane, at 820 and 1280.
- `phone-board-table-put` — the customer journey put, the table's "+" inside.
- `phone-board-pins` — pins near the top left after the opening fit.
- `phone-board-file` — an office file's card, after a reproduction.

**Stage 6 — design-system overlays and controls**
- `ds-menu-choices` — radio and checkbox items checked, a locked choice, right to left, dark; the
  phone's sheet.
- `ds-background-panel` — the board's background panel opened by pointer and by key; today's
  focus ring is not drawn.
- `ds-new-board-200` — the new board's sheet at 720 x 450, 1280 x 800 and 390.
- `ds-embed-dialog` — loading, the list arrived with the focus in it, none, failed.
- `ds-modal-tab` — Tab wrapping in a dialog, a sheet and a drawer.
- `ds-progress` — running, without end, done, failed; nothing visible changes.
- `ds-quiet-unavailable` — default, pressed and unavailable quiet buttons, light and dark.
- `ds-anonymous-switch` — the session pane's *Anonymous* switch in dark.
- `ds-avatar-unnamed` — named, unnamed, with a picture; a group of five.
- `ds-navlevel` — a section change from the sidebar and from outside.
- `ds-viewbar-reorder` — mid-drag, first tab fixed with its reason, the tab's move menu, a
  reader, offline (needs a connection).
- `ds-rail-peek` — at 905, the peek over a hub's mark, rows aligned; no "Today" frame.

**Stage 6 — focus, comments, tours, small items**
- `focus-live-region` — a picture of two sentences said at once, before and after.
- `focus-header-search` — Tab onto it, typing, the down arrow, Tab out.
- `focus-board-opening` — a board opened by mouse and by the palette's Enter.
- `comments-off` — a board in a hub without *Comments*, and with it; a reader.
- `comments-chips` — the comment field with person chips: new, reply, rewrite; two people of one
  name; at 1440, 820 and 390.
- `comments-person-picker` — two people of one name told apart; empty; unnamed.
- `comments-entry-mention` — people offered in an entry's comments.
- `tour-product` — an administrator's three steps at 1280, a reader's two, 820, a fresh tab.
- `tour-base-390` — after a reproduction only.
- `small-card-dialog` — two boards of one name under two pages; a board under no page with when
  it changed and how many objects it holds.
- `small-timer-bell` — on and allowed, on and waiting, off.
- `small-card-lozenge` — the status where no box is drawn, on screen and in a picture.
- `small-templates-row` — none, three and thirty templates; locked by the installation.
- `small-board-title` — the dialog for a new board under a page, its emptied title showing the
  name the board will get ("Whiteboard, {day}"); Today: the same dialog with an empty title field
  and no placeholder (`apps/webapp/src/lib/product/CreateDialog.svelte:46`).
- `small-task-types` — one, four and many types, after a reproduction.
- `small-customer-journey` — the template as put.

**Stage 7 — search**
- `contents-search` — *Contents* with page and board hits; *Show: Whiteboards*; a label under
  *Whiteboards*, empty by rule.
- `contents-tree` — a board under a hidden page, for a reader kept out and for a writer; offline.

**Stage 8 — the website** (light and dark; no empty, refused or offline state)
- `site-download` — the download page with the apps.
- `site-roadmap` — the roadmap page.
- `site-licence` — only if point 23 adopts the declaration.

Terminal output (#1616's command, #2012's sentence) has no scene; the specification gives the text.

---

## 8. Where it ends

- Nothing of "2.0.0 — The shells in the stores" or "1.0.0 — Stabilisation".
- No feature that no open item asks for.
- No counting of active accounts, and no maintenance declaration unless point 23 adopts it.
- No route for picture bytes through the server, and no host-bound media links.
- No way to disconnect one sign-in provider from one account.
- No presenting from a phone, and no stored row heights in a board's table.
- No moving a collection to another hub offline, and no offline writing in documents the device
  never opened.
- No server restore of a board version, and no merge of open editors' unsaved words into a
  restored text; with point 73, no live-document history brought back by an archive restored with
  *merge* or *selective* (O-6).
- No sign-in cache and no new security gate; no limit on invented sign-in tokens per address
  unless point 37 chooses it.
- No request from the website's build.
- No index, cache or skeleton before a measurement shows the need; no fix for #1861, #1908,
  #2026, #2027 before a reproduction, nor for #2018 before a screen-reader run.
- No merge of a Dependabot pull request on the concept's branch.

---

## 9. The cut checklist

The checklist of `docs/backlog/README.md`, items 1–7, 9 and 10, for a concept built whole.

1. **What it delivers.** The checks of §5.1. Open: the walk of each changed check through the
   deployments D1 to D7 is written only where the analyses did it (D1 for #1407 and #1396; the
   managed database for #1534 and #1928; D4 to D7 for #1957). The specification walks the rest.
2. **Principles.** P-03 (a restriction holds) for #1515 and P-01 for #1616 were checked. Open: the
   other principles' "Broken when" lines against each stage.
3. **The matrix.** Open in part. Done: a waiting privacy case across the web app, REST, MCP,
   `hubctl` and the worker, for owner, administrator, member and auditor. Open: the matrix for the
   offline moves and for `grant-owner`.
4. **The premise.** Checked against the code at `05ba18b48` by six analyses; the corrections are
   §2.4, and what was settled again is in the specification's §5.
5. **Decisions.** Every point of §6 has its decider. Open: the owner's points 1 to 26, 37, 48, 72
   and 73.
6. **The rules.** The subject-document sections that change are named per stage in
   [`specification/README.md`](./specification/README.md) §6. Open: their drafted text. An ADR is
   a candidate for point 3's way of reading the trail; with point 73 an ADR records why a new
   generation and not an applied update (`specification/page-restore.md` §8). The builder applies
   the tests of `docs/adr/README.md`.
7. **Findings.** Every open `finding` issue in scope is taken in or closed with a reason (§2.3).
   #1513, a `finding`, waits for point 48.
9. **The standing rules.** Rules 2, 3, 4, 5, 8, 10, 11, 12, 13 and 15 are read against the stages
   in the design brief below. The known traps touched are named in the specification.
10. **A look before the build.** Open: the owner looks at `mockups.html` before the release.

---

## 10. The design brief

### 10.1 What changes for a person

The checks of §5.1, and the word changes of §5.2.

### 10.2 The impact map

1. *Bounded context and aggregate:* touched — media, privacy, audit, identity, backup, sync,
   realtime, knowledge, whiteboard, work, cmdb, importer; each stage names its aggregates.
2. *Use cases:* touched — §5.
3. *API impact:* touched, additive only — new operation `replaceCases`; new fields
   `DataSubjectRequest.refusal`, `WhiteboardVersion.before_restore_of`,
   `Whiteboard.shown_under_page_id`, `SavedView.position`, `PageMediaAttachment.placed_media_id`,
   the hub's `viewer`, `ReferenceTarget.unavailable_reason`; the editing door's `holder`; new enum
   values `BLOCKED` and three sync kinds; three feature keys; new problem codes. With point 73,
   `live_generation` on `PageChange` and `WhiteboardChange`, and the value `client_build` of the
   existing extension `x-hubtask-rest-request`.
   Nothing renamed or removed; `nameWhiteboardVersion`'s request body gets a schema of its own that
   every earlier body fits.
4. *Domain events:* touched — installation event `workspace.restored.v1`; `CommentCreated` gains
   mentioned ids; additive, older receivers ignore them.
5. *Permissions:* touched — `MANAGE_MEMBERS` and `DELETE_CONTAINER` for waiting cases;
   `admin:tenants` for `replaceCases`; with point 73, write rights for a seed and the door's own
   right for a reset; read rights for mentions,
   the shown-under page and trashed cards; `STRUCTURE` for view order; the machine's system scope
   for `grant-owner`. All in the application layer (rule 2).
6. *Message codes:* touched — new problem codes and locale keys listed in the specification; no
   display text in the backend (rule 8).
7. *Tenant path and row security:* touched — every new query of the application runs through the
   transaction wrapper that sets the workspace (rule 3). With point 3's option B the trail's two
   drop functions, and with point 48's option (1) or (2) the move of a month, whatever point 3
   chooses, set the workspace themselves, one
   workspace at a time, inside the database: the first functions to do so, an exception to rule
   3's wrapper bounded to them and written into `multi-tenancy.md` §4.3. A cross-workspace
   negative test per new repository method.
8. *Automation:* not touched — no new action or trigger; `replaceCases` is an operator's door.
9. *Migrations:* touched — 0481 to 0494 (0476 to 0480 are on `main` with #2034 and #2035), and
   with point 73 0495 to 0499, each additive or a function, except 0482, the one contract step,
   which drops a column, a function and a policy that no released version since v0.9.0 uses.
   With point 73, 0489 (Part 1) and 0498 (Part 2) are release gates' migrations: the first
   migration of the release after each raises the floor to it. Each is safe beside the previous
   release (rule 12); `NOT VALID` then `VALIDATE` for widened checks.
10. *Acceptance:* touched — every step's test is seen red first (`build.md`).
11. *Security:* touched — refused bearers, the relay's stamp, the idempotency leak; with point 73
    the erased line a connected writer writes back (R-3), and with Part 2 no device showing text of
    a page from before an erasure; the copy of
    an office file on boards and pages, the editing right at the place a file was opened from, the
    upload after a session, a picture's size read before it is accepted; invented tokens per
    address are point 37; threats checked in `security-performance.md`.
12. *Failure behaviour:* touched — the clean-up stops deleting on a reference, the move of a month
    holds the trail's lock (measured first), step 2 in parts; with point 73, a door's new
    generation in its own transaction and a seed stored exactly once, with every outcome in
    `specification/page-restore.md` §4.
13. *Data protection:* touched — the erasure's sign-in step, waiting cases, the device's kept
    documents, mentions; new catalogue rows for the device's copy and the case's reason; with point
    73 the erasure's reset of a live document, and with its Part 2 the device's drafts and the
    page's erasure count.
14. *Audit:* touched — `dsr.blocked`, `dsr.case_replaced`, `dsr.erased` counts,
    `account.address_notices_acknowledged` written, `instance.owner_granted` in the journal.
15. *Sync:* touched — three new kinds under "the latest wins"; the stale stop merged; filing by
    the envelope, the whole workspace's records filed as such; realtime message 102; with point 73
    the generation of a live document, messages 103 to 105, the close 4409 and a reason on 4403,
    and the kept live state with its generation; no protocol version.
16. *Client availability:* touched — offline moves and offline writing change the capability
    matrix's offline column; no new restriction.
17. *No other product's name:* not touched — no product name enters code, words or the
    specification; import formats keep their names.

### 10.3 The precedent

- Widening a check: migrations 0262 and 0335.
- A backfill on a managed database: migration 0459.
- A self-only audited write: `ClearOwnMailUndeliverable`.
- A machine's door without a route: `RecoverWorkspace`, `IssueResetLink`.
- Re-applying after a recovery: `reapplyErasures` (CP-06).
- A merge rule on a clock: the entry's own `MOVE` in `core/application/service/sync/Move.go`.
- The board's own copy: decision D-42 for templates.
- A refusal before authentication: `rest.Shedding`.
- A feature key for newer clients: `sign_in_rules` in the capabilities.
- A release gate on the compatibility floor: the levels' (`LadderGate`), for point 73.

### 10.4 One alternative, and why not

A milestone with one task per issue. It was not taken because many items share one cause (the
realtime protocol, the device's filing, the media count, the trail's partitions), and a task each
would change the same code several times under separate briefs. The concept builds each shared
cause once, in one stage.

### 10.5 What is unknown, and how it is settled before anything builds on it

Settled by reading the code: a mentioned person who cannot read an entry passes
today's reach check, so the entry's read check is built; saved views do not go through the
offline queue, so a view's move offline needs a connection; a restore in place cannot start in a
workspace that is not active; the dialog of #2025 is the one *Contents* opens for a new board
under a page; pages share #1963's gap.

Tried or measured as the first step of its stage, with the design for each outcome written in
[`specification/build.md`](./specification/build.md):
- The races of #2030 are read in code, not reproduced: the first step's tests reproduce them.
- Whether the trail's immutability trigger fires on a detached partition: the function's body is
  the same either way. How long the detach holds its lock: up to about a second keeps point 48's
  recommendation (1), longer turns it to (2).
- Whether the editor's merge library can cut an update by writer: if not, the person's unsent
  updates are sent one by one as recorded.
- How long the filing's removal takes on a 60 MB copy: within the budget it runs as designed;
  above it, it runs in batches between frames, and the snapshot of existing copies files and
  sweeps in the same batches (`specification/build.md` §4 step 1).
- The kept documents' apply time and the browser's quota, first in stage 5's kept documents: the
  bound of point 8 shrinks to what they allow.
- The cost of the retention reads (#1584), the inventory views (#1795), the comment pins (#2021),
  the bare sidebar sections (#2015) and the taps beside a card's key (#1993): an index, a design or
  a rule only where the numbers ask for it; otherwise the issue closes with the numbers.
- Whether pgvector 1.0 reads an existing volume: the volume test before #1940 merges.
- With point 73, the trials T-1 to T-7 before Part 1 is built: the editors' library, the seed's
  size, the offered name of the connection and a clean restart; and T-6b, T-9 and T-10 before Part
  2: a board's mirror, a deleted store, the tab lock (`specification/build.md` §5p1, §5p2).
- Whether pdf.js 6 runs without WebAssembly evaluation: read in its release before point 24.

### 10.6 The order of the build

Stage 0; #1982 and #2030, as task pull requests first by point 72 or as the branch's first steps;
stages 1 to 8 (§3); inside stage 5 each part of point 73 is built whole or left out whole. Each
stage closes at a checkpoint: [`specification/build.md`](./specification/build.md).

---

## 11. Not checked

Gathered from the analyses and the review. Nothing was run for this concept: no test, gate, walk,
migration, query plan or measurement. Stage 0 checked the corrections against `main` at
`05ba18b48` on 2026-12-19 and measured P-9's figures; the claims it could not confirm are marked
"not confirmed on 2026-12-19" in `specification/README.md` §5.1.
What a stage measures or tries first is in §10.5.

- **Stage 1:** whether the refused-bearer fix alone holds the storm's bound; the database pool
  wait under the storm; whether every nightly storm run fails since 2026-11-07; lucide's new name
  for the `bike` icon; whether the diagram library accepts dompurify 3.5; pdf.js 5 and 6's
  interface and WebAssembly switch; `macos-15` as the right runner; pgvector 1.0 on an existing
  volume and the operating system's collation change; the cause of the Windows shell walk
  failures; secret scanning beyond an empty list.
- **Stage 2:** no race reproduced; whether an installation holds a marked file still referenced or
  a video picture; whether an app-grant revoke statement exists; the privacy sweep test's lines;
  whether comments reach devices through the change log; whether a workspace's hard deletion in
  the rewound period can be told from the temporary database alone; the MCP door's handling of
  the new members; how the web app shows a case state it does not know; whether the access export
  holds privacy cases; `hubctl` and the MCP tool for `replaceCases`, not traced.
- **Stage 3:** the immutability trigger on a detached partition and the lock's length (§10.5);
  which error a refused attach raises; whether any installation holds trail rows of a workspace
  that no longer exists, or rows in the catch-all partition at all; the managed test's exact
  lines; the per-workspace loop's time at 10,000 workspaces; whole-installation restores and the
  platform event tables; the retention reads' cost; German for the new command-line keys.
- **Stage 4:** the removal's time on a 60 MB copy, the push's latency;
  which hub-filed records carry their own collection field; the online moves' input names and
  whether their records can carry a field; whether a purge removes the clocks of pages, boards and
  containers; whether a refused file attach leaves an orphan; whether a refused prediction is read
  again; whether the online reads' output has the shape the copy's record has.
- **Stage 5:** #2006, #2017 and #2028 read in code, not reproduced; how the merge library cuts an
  update; whether starred collections carry their names; where a board's background is written with
  a version check; which actors reach the idempotency guard without an account; the relay's decoding
  cost; `hubctl` for the restore marker; #2021's cause and #2015's remaining pieces; a kept state's
  apply time and the browser's storage quota. With point 73: the editors' library's behaviour (T-1,
  T-3, T-4, T-7), the seed's size (T-2), R-1 to R-4 (read in the code, not reproduced), T-9, T-10,
  whether a session ended by replacing a workspace deletes the device's store, and how a tab of an
  earlier release shows a problem code it has no words for.
- **Stage 6:** #2026, #2027, #1908, #1861 unreproduced; #1996 read, not run; the rule for personal
  views in the bar; two more `onfocus` handlers not read; the *Anonymous* switch in dark; the full
  list of repeating board messages; how a board's title details are reached on a phone; the label
  single mode gives the installation's area; no screen reader, real phone, Firefox or WebKit.
- **Stage 7:** the passage window's speed; whether the client tidies an imported outline; whether
  the cross-kind search answers offline and its hit fields; #1795's phase split, which is the
  measurement.
- **Stage 8:** whether the release workflow may open a pull request with its own token; whether
  v0.11.0 is released before convergence; the maintenance declaration's draft repository; the
  legal reading of an assurance contract under the Cyber Resilience Act.
