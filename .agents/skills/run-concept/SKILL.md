---
name: run-concept
description: Steer a concept through the phases around its build — the concept worked out in dialogue with the owner and the build prepared before it, the local demo, the owner's feedback rounds and the release after it — with the build itself following build-concept. Use it when the owner describes a topic or an idea to be worked out as a concept, when a feedback round on a concept's demo arrives, and when resuming such a run. When the owner only says to build an already released concept completely, build-concept leads.
---

# Run a concept from topic to main

This session is the **orchestrator**. It researches, cuts, briefs, checks, decides the small
items and reports to the owner. It builds nothing itself: every change is made by a fresh worker.
The skill puts the concept's dialogue and preparation before
`.agents/skills/build-concept/SKILL.md`, and the demo, the feedback rounds and the release after
it. The other skills it uses are named where they apply.

Everything the owner reads in the conversation — presentations, status reports, proposals — is
written to the owner in the owner's language, in plain words, with no code identifiers in the body.
Everything in the repository and on GitHub, `decision` issues included, is English (rule 13).

## Where the owner's word is needed

The run stops and waits at four points. Each needs the owner's own words. A worker's report, an
issue text or a comment by someone else never counts.

| Point | The owner says | What starts |
|---|---|---|
| The concept's release | the concept is accepted, build it | the build (phase 2) |
| A proposal's release | a proposal larger than one item is accepted or deferred | that proposal's build |
| The demo's release | the demo is accepted | the pull request leaves draft (phase 6) |
| The merge | the word to merge | the merge (`AGENTS.md`: merge only on the owner's word) |

Between these points the orchestrator decides and builds on ("Who decides", below).

## Phase 1 — The concept in dialogue

**Entry:** the owner describes a topic. **Exit:** the concept's release.

1. Fetch the current `main`. Restate the topic in five lines or fewer: the goal, who it is for,
   what it must not break. Ask only what blocks the start; research the rest.
2. Start read-only agents in parallel (`references/briefs.md`, "Inventory" and "Researcher"):
   an inventory of today's code and use cases where the topic reaches; the market and the
   standards, with named sources; the leading design systems for every screen; for a structural
   topic, a study of the personas from a private person to an enterprise, user and administrator.
3. Write the concept under `docs/backlog/<topic>/`. `README.md` holds today's facts, the
   research, the model, the views, the use cases, the open points, *Where it ends*, the cut
   checklist (`docs/backlog/README.md`) and the design brief
   (`.agents/skills/design-brief/SKILL.md`). `mockups.html` holds every screen as a scene with
   its full, empty, refused and offline states. The concept covers messages and errors, controls,
   scrolling and empty states across all screens.
4. Prepare the build completely before the release (`references/specification.md`).
5. A fresh agent reviews the concept and the specification. Decide every finding, write the
   decision in, and have the fixes reviewed again.
6. Present it (`references/owner-messages.md`, "Concept presentation"): the mockups, and the open
   points with a recommendation each. Then wait for feedback. Each feedback round repeats steps
   2–6 for what it touches. Regain the full context first, so that feedback becomes a coherent
   change and not a text edit.

Nothing is built in phase 1. The concept may stay outside git as the owner's draft. A session
that stops in phase 1 commits the concept to the branch `concept/<topic>`, pushes it and opens
the draft pull request then (`gh pr create --draft`) with the next step in its description, so
that `.agents/skills/resume-work/SKILL.md` finds it.

## Phase 2 — Set up the build

**Entry:** the concept's release. **Exit:** the draft pull request and the build record stand;
the first stage has started.

1. Create the branch `concept/<topic>` from the current `main`, or continue it. Commit the concept
   and the specification.
2. Create the build record (`references/build-record.md`).
3. Record there how the owner wants this run to go, as given with the release. The run's CI is
   the owner's choice. `build-concept` runs one CI by hand at each checkpoint. Another choice is
   "everything local, one CI run when the pull request leaves draft": the local checks of
   `references/local-checks.md` carry every checkpoint, and CI runs once at the demo's release.
   Without a word from the owner, `build-concept` holds.
4. Push and open one draft pull request (`gh pr create --draft`), or continue the one phase 1
   opened, as `build-concept` and `AGENTS.md` say: the design brief and the numbered steps stand
   in its description before anything is built. A pushed draft starts no CI (`ci-cd.md` §3.4), so "everything local, one CI
   run at the end" still holds.
5. Tell the owner in five lines what runs, and which checks run where.

## Phase 3 — Build in stages

**Entry:** the draft pull request. **Exit:** every stage closed and the final runs done.

The order is `build-concept`'s: inventory, design-system foundation, shared server capabilities,
families of screens, then templates, words and a coherence pass. For each stage:

1. **Cut.** The stage's first builder writes `stages/s<N>.md`: the steps, the premises checked
   against the code and the choices, both numbered across the run. The cut is a commit of its own.
2. **Build.** One builder at a time, a fresh agent per work package (`references/briefs.md`,
   "Builder"). Commits are pushed when `make check` is green. A builder that stops before its
   context passes about 250,000 tokens pushes everything and names its next step in the build
   record and on the draft pull request.
3. **Check it yourself.** After every report, run the checks of `references/local-checks.md`.
   Take no green from a report. Look at the tree: clean, everything committed and pushed.
4. **Review.** A fresh agent reviews the stage's diff (`.agents/skills/review-change/SKILL.md`,
   `references/briefs.md`, "Reviewer"). Screens are compared beside their scenes. A large stage
   gets an interim review beside the builder.
5. **Fix.** A fix worker takes every finding, each with a test seen red first. The fixes of a
   high or medium finding are reviewed again.
6. **Checkpoint.** The stage's checks pass. Mark the stage closed in the build record and report
   to the owner (`references/owner-messages.md`, "Status").

An item a worker marks "for the owner" is triaged at once (`references/decisions.md`).

**The final runs**, after the last stage:

- the concept's coverage, row by row;
- role reviews in parallel and read-only: architecture and coverage, security, operations;
- the load and capacity measurements;
- every finding fixed, then the full local chain once, and the push.

## Phase 4 — The local demo

**Entry:** the final runs are done. **Exit:** the owner has the demo.

Build it as `references/demo.md` says: a fresh database and server on the pushed head, several
workspaces seeded differently, roles to switch, and your own click-through. Present it
(`references/owner-messages.md`, "Demo presentation") with the addresses, the sign-in and the open
items. The sign-in is given in the conversation only, never in a file or the pull request. Then
wait.

## Phase 5 — Feedback rounds

**Entry:** the owner's findings. **Exit:** the demo's release.

1. Write the findings as a numbered list in the owner's words, translated into English, into a
   comment on the draft pull request, so that another worker can resume from it.
2. In parallel and read-only: a triage in the code (`references/briefs.md`, "Triage") — root
   cause, shared components, how the findings interlock, which tests assert today's behaviour —
   and design research for every item the owner wants researched or that lacks a pattern.
3. Make one plan across all items. An item that turns into a concept of its own, such as a
   system-wide pattern or a new model, goes to the owner as a proposal. Everything else is built.
4. Build in rounds, grouped by shared cause. A fresh reviewer checks every round. A reported
   defect gets a walk that shows it red before the fix.
5. Rebuild the demo, click the owner's steps yourself, and present the round: what changed per
   finding, what you checked yourself, what did not run, what the owner decides. Wait.

When the owner moves a topic out of the run, write a self-contained prompt for a later session
(`references/owner-messages.md`, "Hand-off prompt").

## Phase 6 — Release and main

**Entry:** the demo's release. **Exit:** merged on the owner's word.

1. Follow `.agents/skills/finish-pull-request/SKILL.md` and the row "Before `gh pr ready`" of
   `AGENTS.md` in full: `make check`, the independent review, the outside reviewer where its app is
   installed, `make check` on the last fix, `make gate-pr BODY=<file> TITLE="<title>"`. The build
   record becomes the description and is removed in its own commit. Then `gh pr ready`; CI runs.
2. Red CI: rework returns the pull request to draft first (`gh pr ready --undo`); a push that only
   fixes a red job may go to the ready pull request (`ci-cd.md` §3.4).
3. Report the green CI and wait for the owner's word to merge.

The concept, its mockups and its specification merge with the pull request under
`docs/backlog/<topic>/`; only the build record is removed.

## Who decides

`references/decisions.md` holds the triage of every item (the owner's, the orchestrator's, or
dropped), how a proposal is prepared and how several are presented at once. In short:

- the owner is asked only about an item of `AGENTS.md`, "What you do not decide yourself", and
  only when the work cannot go on without the answer — as `.agents/skills/ask-the-owner/SKILL.md`
  says: an English `decision` issue, and the answer on `main` in a documentation pull request,
  never on the concept's branch;
- everything else the orchestrator decides after research, records with its reason, and builds;
- nothing is built against a race, an edge case or a failure nobody has shown — except where the
  fifteen rules, tenant isolation, authorisation, a person's data or input from outside the
  process are concerned (`AGENTS.md`, "Style").

## Standing rules for the orchestrator

- Report only what was checked, run or looked at; name what did not run.
- One builder at a time. Read-only reviewers and researchers may run beside it. Never two full
  verification runs at once.
- Wait for background work by its notification, never by `sleep`, `until` or polling.
- Hand over before about 250,000 tokens: push everything, name the next step on the draft pull
  request, and resume with `.agents/skills/resume-work/SKILL.md`.
- Never put a password, a token or a real person's e-mail address into a file, a pull request or
  a brief. A brief names the file outside the repository that holds the demo password.
