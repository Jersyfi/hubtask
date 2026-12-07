# The build record

The build record is the run's memory in the repository. It lets the run survive a compacted
context, a usage limit, a restart or a new orchestrator. At the end it becomes the pull request's
description and is removed in its own commit.

## `docs/backlog/<topic>/build-state.md`

The lean entry that every worker reads, about 15 KB:

1. **How this build runs.** The owner's word of <date> for this run: the CI choice (`SKILL.md`,
   phase 2) and the demo.
2. **Which local checks run where.** The table from `local-checks.md`.
3. **Rules for every worker.** What to read, the commit rules, "report only what you checked",
   the mockups are binding, the hand-over limit, and the triage rule for "for the owner".
4. **Steps.** One short row per stage: the stage, its state (`open`, `in progress`,
   `done (worker)`, `closed (checkpoint green, review fixed)`) and a link to `stages/s<N>.md`.
   One line per cell, no pipe characters.
5. **Next step.** One paragraph for the running stage, always current. A worker that stops also
   names it on the draft pull request.
6. **Decisions.** The owner's answers built on this branch: the `decision` issue, the date, and
   where it is built. The answer itself is recorded on the issue and on `main`.
7. **Final runs.** The findings of the role reviews, in one table.

## `docs/backlog/<topic>/stages/s<N>.md`

One per stage: a title, an introduction, *Record* (commits, done, not done, measured, the last
checks), *Premises* (numbered across the run), *Choices made* (numbered across the run, those for
the owner marked) and *Reviews* (a table of findings and answers with their commits).

## Who writes

- The builder of a stage writes only its own stage file, its row and "Next step".
- While a builder runs, nobody else writes the record. A reviewer's findings come back in its
  report, and the orchestrator enters them.
- Wrap at 100 characters. A long note goes into the stage file, never into a table cell.
