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
| S0 Inventory and specification | open | | |
| S1 Server: levels and hierarchy | open | | |
| S2 Server: views and grouping | open | | |
| S3 Server: products and options | open | | |
| S4 Server: the base | open | | |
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

## Premises

Premises of the concept or specification the code proved false, and how the build went on.

## Choices made

## Reviews

## Inventory

(S0 writes the inventory table here.)
