# OI-S4 — the removal of a lost hub on a 60 MB copy

**When:** 2026-12-20 · **Branch:** `concept/open-items`, stage 4, step 1
(`docs/backlog/open-items/stages/s4.md`).
**Kind:** a measurement. The probe is
[`OI-S4-removal-2026-12-20/probe.mjs`](./OI-S4-removal-2026-12-20/probe.mjs), run from the
repository root with the lost hub's share of the entries as its argument.

**What it does.** It fills the engine's browser store (`IndexedDbStorage`, the layout the engine
writes) with 66,867 entries of about 900 bytes each (`offline-sync.md` SY-B: 60 MB) under ten hubs,
and 400 pages, 400 boards, 400 board comments, 50 entry types and 50 workflows beside them: 68,187
records, 61.7 MB as JSON. Then it applies one `ACCESS_REVOKED` of one hub through the engine's own
`Replica`, as today's code removes it, and reads the whole time and the main thread's long tasks
(Chromium's `longtask` entries), with a timer asking to run every millisecond as a second witness
(the longest gap between two of its turns).

**Where.** Chromium 160 headless through the web app's Playwright, on an Apple M4 Max with 36 GB.
Firefox and WebKit are not installed on this machine and did not run.

| The lost hub's share | Runs | The whole removal | Long tasks over 50 ms | The longest gap |
|---|---|---|---|---|
| 10 % (6,687 entries) | 5 | 1.36 to 1.40 s | one of 52 ms in one run, none in four | 45 to 56 ms |
| 50 % | 3 | 2.60 to 2.67 s | none | 49 to 52 ms |
| 90 % | 4 | 3.87 to 3.93 s | none | 48 to 52 ms |

**What it shows.** The removal is slow in total, but it is many short tasks: the store answers each
read and each deletion asynchronously, so the screen keeps answering. The longest gap stands at
the 50 ms threshold whatever the share, so it does not come from the deletions; which read causes
it was not traced. On this machine the removal is within the budget in eleven of twelve runs and
one task over it by 2 ms in the twelfth.

**The outcome for stage 4.** Within the budget: the removal stays one walk as designed. Slicing the
deletions would not shorten a gap that does not scale with them. A slower device was not measured.
