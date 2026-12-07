# Messages to the owner

Each template is written to the owner in the owner's language. The rules for every message:

- Lead with the state in one sentence.
- Short sentences and plain words. A code name only where the owner needs it to find something.
- A list for three or more items.
- Always a "Not checked" line when something did not run.
- Never round a state up. Mark with "by the worker's report" what you did not check yourself.
- Name commits, measurements and numbers.

## Status (after every stage or round, and when the owner asks)

```
<Stage or round> is <closed | x of y done | still open>; <the next one> runs.

**Done and committed:**
- **<Topic>:** <what it does>, proven by <test, walk or measurement>.

**Checked myself:** `make check`, <further gates> green on `<sha>`.

**Running now:** <worker or check>; its result is not seen yet.

**Next:**
1. …

**Not checked:** …

**Overall:**
| | Stages |
|---|---|
| Closed | … |
| Running | … |
| Open | … |

<Where the work is: the branch, whether it is pushed, whether CI ran.>
```

A state the owner may misread, such as "done (worker)" against "closed", is explained in one line.

## Concept presentation (phase 1)

```
<What is new, in one sentence>. Nothing is built or committed; I am waiting for your feedback.

## Your feedback and what became of it
- **<Point>:** <how it is now>.

## What the studies contributed
- **<Study>:** <the core result, with a number or a source>.

## What the reviewer found and how it is solved
<n> findings; all decided and worked in. The most important: …

## What changes for you
…

## Your decisions
| # | Question | Recommendation |
|---|---|---|

<The mockups sent; which scenes I looked at myself.>
```

## Demo presentation (phase 4 and after each feedback round)

```
The demo is ready, built fresh on `<sha>`: <new database, new server, seeds without errors>.

**Access**
| Workspace | Address | What it holds |
|---|---|---|
- Sign-in: `owner@<workspace>.example.org`; the password: <in this conversation only>.
- Roles: an administrator in another language …, a member without the right to shape …

**Checked myself in the browser:** <the paths I clicked through>.

**What changed** (grouped by finding): …

**State of the checks:** <reviews per round, walks x of y>.

**Not checked:** <browsers, defects not reproduced>.

**What you decide:**
1. …

Write me your feedback, in short points with the workspace and the place. I am waiting for your
feedback.
```

## Hand-off prompt (a topic the owner moves out of the run)

The prompt is readable and as short as it can be while complete. It holds:

- the topic in three sentences;
- the owner's standing principles that apply: the bar for the user experience, the leading design
  systems as reference, the mockups are binding, market research with sources, the orchestrator
  decides small items, report only what was checked, the concept first and then wait for the
  owner's release;
- what is known already: the research file, the triage's list of places, and the proposal page
  with its open choices;
- what the new run delivers, and that it starts with phase 1 of
  `.agents/skills/run-concept/SKILL.md`.
