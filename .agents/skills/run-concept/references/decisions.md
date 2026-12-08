# Who decides, and how a proposal is prepared

## The triage of every item "for the owner"

A worker marks an item "for the owner" only when it is an item of `AGENTS.md`, "What you do not
decide yourself". The orchestrator still triages every marked item at once, into one of three
classes.

| Class | When | What happens |
|---|---|---|
| **The owner's** | The item is on that list — a change to what a person, an administrator or an auditor observes in a use case's *Goal*, *How to check* or *Where it ends*, or anything that could irrecoverably delete user data, among others — and the work cannot go on without the answer. | It becomes an English `decision` issue (`.agents/skills/ask-the-owner/SKILL.md`), prepared as below, and is put to the owner in the conversation. The build goes on where the item does not block it. |
| **The orchestrator's** | Every other item, including one on that list the work can go on without: the build takes the option that changes no rule, gate or use case. | The orchestrator decides after the same preparation. The decision and its reason go in one or two sentences into the stage record and the pull request, where the owner may overrule it. |
| **Dropped** | It defends against a race, an edge case or a failure that no run, test, caller or measurement shows — never where the fifteen rules, tenant isolation, authorisation, a person's data or input from outside the process are concerned (`AGENTS.md`, "Style"). | One sentence on why it does not occur. Nothing is built. |

Each of the owner's items carries its urgency: before a named stage (it shapes a coming stage),
before the pull request leaves draft, or it can wait.

## Preparing a proposal

The orchestrator regains the context before it writes, for the owner's items and its own alike. A
researcher may do the reading beside the builder (`briefs.md`, "Researcher").

1. Read the choice and its premise in full, and the specification and concept sections it cites.
2. Read the use case it touches and the code it names, enough to know what is built today.
3. Collect the owner's earlier answers: the concept's open points, `docs/vision/`, the use cases,
   the *Decisions* in `docs/backlog/`, and the closed `decision` issues (`ask-the-owner` §2).
4. Look at how two or three comparable products behave. Name no product in the repository.
5. Work the proposal out until it works: what is built, what migrates, who sees what, what it
   costs.
6. Weigh users, administrators and operators. Leave out a group the item does not touch.

## The entry

The `decision` issue follows its English form (`.github/ISSUE_TEMPLATE/05-decision.yml`). What the
owner reads in the conversation or on a page is written to the owner in the owner's language, in
plain words, with code identifiers only under "Technical":

```
## <number> — <short title>
Class: the owner's | the orchestrator's | dropped · Urgency: … · Stage: <n> · Issue: #<n>
**What it is about:** two or three sentences.
**What a person notices:** who, in which situation, what happens today as built.
**Options:**
1. … — consequence, effort
2. … — consequence, effort
**Proposal:** the recommended option, worked out so that it works; why it fits (earlier answers,
the use case, the market); what users, administrators and operators notice.
**Built today:** … · **Effort of a change:** small, medium or large, in one sentence.
**Market:** one sentence, optional.
**Technical:** choice N, premise M, file and section.
```

An entry of the orchestrator's or a dropped one is short: what it is about, the decision or the
reason, and what is built.

## Several proposals on one page

When several items are open at once, the orchestrator may present them together on one private
page: an overview first (number, title, class, urgency, sorted by urgency), then each entry, with a
choice for each of the owner's items and a field for an objection to each of the orchestrator's.
The page is a presentation only:

- the record of the owner's item is its `decision` issue. The answer is recorded on the issue at
  once and lands on `main` the same day in a documentation pull request (`ask-the-owner` §6),
  never on the concept's branch;
- before each status report, read the owner's answers on the page and in the conversation, and
  carry each into the issue, the build (a worker's brief) and the build record's *Decisions*;
- the page shows each item's state: open, decided, built. Update it with a version check, so that
  no answer of the owner is overwritten.

A proposal larger than one item — a system-wide pattern, a new model — gets a page of its own
(`briefs.md`, "Designer"). The owner releases or defers it.
