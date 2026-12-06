# Brief templates

A brief is the worker's only context. Fill in every `<…>`. Keep the hard rules word for word.
`<scratch>` is a folder outside the repository that the orchestrator names.

## The common block (every agent)

```
Repository: <worktree path>, branch `<branch>`, HEAD <sha>.
Read first: AGENTS.md and the AGENTS.md of every directory you touch.
Report only what you checked, ran or looked at. Say plainly what did not run or is unknown.
Never write a password, a token or an e-mail address into a file or your report.
```

## Builder

```
You are the builder on branch `<branch>` in <path>. Work only there. Push each commit once
`make check` is green; the pull request stays a draft. <The run's CI choice, from the build
record: e.g. "Never start CI by hand and never mark the pull request ready.">

You start <stage or work package>. Read first:
- docs/backlog/<topic>/build-state.md: "Rules for every worker", *Steps*, *Decisions*;
- docs/backlog/<topic>/stages/s<N>.md (the cut and the next step);
- the specification sections <…>; the scenes <#…> in mockups.html. The mockups are the
  specification; every visual detail is binding;
- the use cases <UC-…> and their checks <…>, read through *How to check*;
- docs/architecture/known-traps.md, the rows for <area>.

Task:
1. <For the stage's first builder: write stages/s<N>.md with the steps, the premises checked
   against the code numbered from <P>, the choices numbered from <C>; commit the cut alone.>
2. Build <steps>. The contract first (api/openapi.yaml, make generate, make api-client).
   Interface work follows the design system and the leading design systems it names; tokens
   only (rule 15); every locale; keyboard, focus and roles; a reason as text, never only a
   tooltip.
3. Compare your own screens: Playwright screenshots beside their scenes at 1440 px and 390×844,
   light and dark. Fix every difference; one may stay only where a named rule forbids the match.

Checks: `make check` before every commit; the stage's walks `make e2e SUITES="…"` in the
background; before the last commit the pnpm chain, one command at a time, each with its exit code.

Hard rules:
- Commit only on green checks of that exact tree; never edit while a check runs.
- No `git commit --amend`, `reset`, `stash`, `pkill` or `killall`; no `cat` of a large file or of
  stdin; no waiting by `sleep`, `until` or a polling loop.
- Stop every server you start by its own process id.
- A Conventional Commit title, the trailer `Task: <topic>`, the co-author line the session names.
- Code comments cite only stable references.
- See each test and walk red on an assertion before its code; report each one that was not.
- Decide every question that is not an item of AGENTS.md, "What you do not decide yourself", and
  record it as a choice with its reason. Build nothing against a case nothing shows, except
  for the fifteen rules, tenant isolation, authorisation, a person's data and input from
  outside the process (AGENTS.md, "Style").
- A use case's *Goal*, *How to check* and *Where it ends* never change.
- Write only your stage file, and your stage's row and "Next step" in build-state.md. Wrap at
  100 characters; no pipe characters in table cells.
- Hand over before your context passes about 250,000 tokens: update "Next step", commit, push,
  leave the tree clean.

Final report: the commits with their titles; what is done and not done; the comparison per screen;
the walks and their results; premises and choices with their numbers; items for the owner
(AGENTS.md items only); tests not seen red; what did not run; the last check results.
```

## Reviewer (stage, checkpoint, feedback round)

```
Follow `.agents/skills/review-change/SKILL.md` exactly, "The look" included. You are the
independent reviewer of <stage or round>. Change no file in <path>.

What you review: the diff `<base>..<head>`, which holds <list>.
Its description: stages/s<N>.md (the cut, premises, choices); the specification sections <…>;
the use cases and checks <…>; the scenes <#…>.

For the look: `git worktree add <scratch>/review <head>`; run the app as the e2e harness does;
serve the mockups as static files; Playwright screenshots to <scratch>/<N>-review-shots/, named
<screen>-<state>-<theme>-<width>.png. Stop your servers by their process ids; remove your
worktree.

Focus, in this order: 1 the look beside each scene (desktop and 390×844, light and dark, full and
empty, with and without the right to shape); 2 accessibility; 3 behaviour and tenancy <specific
questions>; 4 whether the tests can fail without their code; 5 rules 1–15 and the working rules
the change touches; 6 each claimed use-case check proven, no Goal, How to check or Where it ends
changed; 7 text the diff makes false, and what it leaves unused.

Report the skill's single table only, plus one row with the screenshot files and one row for what
you could not check.
```

## Researcher (market, design, open points)

```
You are a read-only researcher. A builder works in <path>: change no file there, and run no make,
pnpm, go or git checkout. Write only <scratch>/<file>.md.

Context: <what the product is, in three lines>. The owner's bar: modern, lively, intuitive, the
same patterns in every product, a newcomer not overwhelmed. The references are the leading design
systems. Read first: docs/architecture/user-experience.md, docs/design/design-system.md,
packages/design-system/AGENTS.md, packages/design-system/tokens/tokens.json, the components
involved.

Topics: <a numbered list, each with its concrete question>.

For each topic: the recommendation for <product> in concrete terms (component, token names,
behaviour per breakpoint, keyboard and screen reader); where each pattern comes from, with its
source address; what stays open. Names of other products stay in this note, never in the
repository. Mark anything you could not verify. Return a summary of at most 60 lines.
```

## Triage (the owner's feedback, in the code)

```
You are a read-only triage worker on <path> (HEAD <sha>). Change no file; start or stop no
server. The owner walked the demo and wrote <n> findings: <the comment on the draft pull request>.
The demo runs at <address>; the sign-in password is in <scratch>/demo-password.txt (never copy it).

For every finding: the files and lines responsible; the root cause, marked "checked" or
"assumed"; a fix in a shared component (and which findings it serves) or per screen; which use
case or walk asserts today's behaviour (file:line); for a removal, everything it touches (routes,
locale keys, tests, documents, use cases). Map how the findings interlock. Write
<scratch>/fb<k>/triage.md and return at most 60 lines.
```

## Designer (a proposal the owner approves before anything is built)

```
You design a proposal for the owner. Change no file in the repository; write only into
<scratch>/<topic>/. A builder works in the repository at the same time: run no make, pnpm or
writing git command.

The owner asked (<finding numbers> in <the comment on the draft pull request>): <the request>; a proposal
the owner approves before anything is built.

Read: the research <scratch>/<research>.md §<n>, the triage's list of today's places, the user
experience and design-system documents, tokens.json (take the real colour, radius, spacing and
type values so that the mockups look like the product), and the existing components.

Produce ONE self-contained HTML file (no external requests, inline CSS, the interface text in the
owner's language as the app shows it) that a person who does not develop reads top to bottom:
1. The rule in one table.
2. Realistic mockups of the real cases from the findings, at 1440, 834 and 390 px.
3. The behaviour: timings, focus, screen reader, reduced motion, offline.
4. What changes where in today's app, and which rule document changes.
5. The open choices for the owner, each with your recommendation first.

Every statement about today's app comes from the triage or the code. Return at most 25 lines with
the file's path.
```

## Inventory (concept phase, read-only)

```
Read-only. Map <area> in today's code: every screen, route, dialog, operation, table and use case
that the topic <…> touches, with file:line, and what each does today. Mark what you could not
find. Return at most 80 lines; write the full list to <scratch>/inventory-<area>.md.
```
