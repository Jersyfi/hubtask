# Who decides, and how a proposal is prepared

## The triage of every item "for the owner"

A worker marks an item "for the owner" only when it is an item of `AGENTS.md`, "What you do not
decide yourself". The orchestrator still triages every marked item at once, into one class.

| Class | When | What happens |
|---|---|---|
| **A — the owner** | The item is on that list; or it changes what a person, an administrator or an auditor observes in a use case's *Goal*, *How to check* or *Where it ends*; or it could irrecoverably delete user data. | It becomes a `decision` issue (`.agents/skills/ask-the-owner/SKILL.md`), prepared as below. The build goes on where the item does not block it; where it blocks, the build takes the option that changes no rule and records that. |
| **B — the orchestrator** | Small; nothing a rule or a use case holds changes. | The orchestrator decides after the same preparation. The decision and its reason go in one or two sentences into the stage record, and into the pull request, where the owner may overrule it. |
| **C — dropped** | It defends against a race, an edge case or a failure that no run, test, caller or measurement shows (`AGENTS.md`, "Style"). | One sentence on why it does not occur. Nothing is built. |

Each A item carries its urgency: before stage S<n> (it shapes a coming stage), before the push,
or it can wait.

## Preparing a proposal (A and B)

The orchestrator regains the context before it writes. A researcher may do the reading beside the
builder (`briefs.md`, "Researcher").

1. Read the choice and its premise in full, and the specification and concept sections it cites.
2. Read the use case it touches and the code it names, enough to know what is built today.
3. Collect the owner's earlier answers: the concept's open points, `docs/vision/`, the use cases,
   the *Decisions* in `docs/backlog/`, and the closed `decision` issues (`ask-the-owner` §2).
4. Look at how two or three comparable products behave. Name no product in the repository.
5. Work the proposal out until it works: what is built, what migrates, who sees what, what it
   costs.
6. Weigh users, administrators and operators. Leave out a group the item does not touch.

## The entry

Written to the owner in the owner's language, in plain words, with code identifiers only under
"Technical".

```
## <number> — <short title>
Class: A|B|C · Urgency: … · Stage: S<n> · Issue: #<n> (A only)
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

B and C entries are short: what it is about, the decision or the reason, and what is built.

## Several proposals on one page

When several items are open at once, the orchestrator may present them together on one private
page: an overview first (number, title, class, urgency, sorted by urgency), then each entry, with a
choice for A and a field for the owner's objection for B. The page is a presentation only:

- the record of an A item is its `decision` issue. The owner's answer is recorded on the issue at
  once and lands on `main` the same day in a documentation pull request (`ask-the-owner` §6),
  never on the concept's branch;
- before each status report, read the owner's answers on the page and in the conversation, and
  carry each into the issue, the build (a worker's brief) and the build record's *Decisions*;
- the page shows each item's state: open, decided, built. Update it with a version check, so that
  no answer of the owner is overwritten.

A proposal larger than one item — a system-wide pattern, a new model — gets a page of its own
(`briefs.md`, "Designer"). The owner releases or defers it (gate G2).
