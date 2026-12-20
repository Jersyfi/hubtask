# The local checks: which run where

The orchestrator runs these checks itself after every report. With the CI choice "everything
local, one CI run when the pull request leaves draft", they are the only checks until the
pull request leaves draft; with
`build-concept`'s CI run at each checkpoint, they run as well. Never two full runs at once, and
nothing beside `make gate-selftest`. Each gate runs on its own line, never piped into `tail`, and
each long run goes to the background and is awaited by its notification.

| When | Checks | Why |
|---|---|---|
| Every commit a worker makes | `make check` | the changed packages, one to two minutes, a few for a wide change |
| The end of a server stage | `make check`, `make generate` with no diff left, `make verify`, `make gate-integration`, `make gate-data`, `make gate-upgrade` | migrations, the contract and the repositories; `gate-upgrade` even without a migration, because a change without a migration can still break the upgrade, for example the configuration export |
| The end of a screen stage | the above where server code changed; the pnpm chain `build`, `lint`, `typecheck`, `test`, one at a time; the stage's `make e2e SUITES="…"`; from the first family of screens on, the whole `make e2e RECORD=1` and `make gate-walks` | a stage's own walks do not show what it breaks in the walks of earlier stages |
| Templates and words | `make check`, `make gate-docs`, the website's build | |
| Measurements | `make gate-load`, `make capacity` at 10⁶ entries for every new query path, against the budgets in the specification | a query path over its budget shows only in a measurement |
| After the last stage, before the pull request leaves draft | `make verify`, `make gate-integration`, `make gate-data`, `make e2e` (every suite), `make gate-pr BODY=<file> TITLE="<title>"` | the one full local run before CI on *Ready* |
| A feedback round | the round's walks, the pnpm chain, `make check`; the whole walk run before the demo is rebuilt | |

A flaky test is not retried until it passes. It is run alone five times, its cause is found, and
the cause is recorded.
