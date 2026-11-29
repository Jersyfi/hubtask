# Levels — work breaks down the way a team says it does, and Hubtask starts as a list and a note

**State: a draft for the owner. Nothing is built, nothing is committed. The build starts on the
owner's word.** Drafted 2026-11-21.

Three things the owner asked for on 2026-11-21, worked out as one concept because they are one
question — *how much structure does this piece of work need, and who decides*:

1. The sentence "a task manager with five levels" no longer says what Hubtask is. It is replaced
   everywhere it stands (§8).
2. The three levels of an entry — task, work package, activity — become the *shipped default* of a
   configurable breakdown: a workspace names its own levels, and a place works with a ladder of
   one to eight of them (§4), every view can list one level and group by the one above (§5), and the shipped method
   templates use them (§6).
3. Hubtask without anything added is **lists and notes** in every hub. On top stand eleven
   products, each a job with a core that is always there and options in a standard set, switched
   on per hub and allowed per workspace; views are free everywhere; nothing converts what is there
   (§7).

| File | What it holds |
|---|---|
| this file | the concept: findings, the model, the views, the templates, the start, the wording, the use cases, the changes to contract and data, the proof, the owner's decisions, the build plan |
| [`mockups.html`](./mockups.html) | the pictures: the model, the level editor, the board by epic, the tree, the portfolio, the first start, the products and their options |
| [`specification/`](./specification/README.md) | the technical specification: the data, the contract and every door, the domain and the application layer, security and performance, the clients, the cut of the build in stages S0 to S14, read at `8212b2061` |
| [`research/market-2026-11.md`](./research/market-2026-11.md) | how 25 products model levels, views and the simple start, a URL per claim, 20 requirements |
| [`research/personas-2026-11.md`](./research/personas-2026-11.md) | twelve situations from a private person to a provider: what each switches on, leaves out and must not meet |
| [`research/inventory-work-2026-11.md`](./research/inventory-work-2026-11.md), [`research/inventory-suite-2026-11.md`](./research/inventory-suite-2026-11.md) | every product, use case and configuration option as it stands on `main` |
| [`research/marketplace-2026-11.md`](./research/marketplace-2026-11.md) | what the leading marketplace's customers buy as add-ons, and what its community complains about most |
| [`research/standards-baseline-2026-11.md`](./research/standards-baseline-2026-11.md) | what standards and law require of each product, and the market's minimum |
| [`research/design-systems-2026-11.md`](./research/design-systems-2026-11.md) | the two design systems' rules for switching, adding and administering, 24 rules for these screens |
| [`research/composition-2026-11.md`](./research/composition-2026-11.md) | how other products let a space compose views, tools and capabilities, what fails, a URL per claim, 20 requirements |
| [`research/methods-2026-11.md`](./research/methods-2026-11.md) | what Scrum, Kanban, SAFe, PRINCE2, PMI/ISO/DIN, HERMES, V-Modell XT, OKR, Shape Up, ITIL and regulated engineering define, a URL per claim, 18 requirements, what could not be confirmed |

Everything said about today's code below was read in the code on `origin/main` at `3ad30f7a9`
(2026-11-23), with the place named. The concept was drafted on an earlier `main`; every place was
read again at this base after the independent review of 2026-11-23, whose 36 findings and the
orchestrator's six further points are written into the sections they govern. The specification
read the system again at `8212b2061` (2026-11-25); the corrections it found, the owner's feedback
of 2026-11-25 and the decisions on it are written into this file too.

---

## 1. What is true today

### 1.1 The model

| Fact | Where |
|---|---|
| An entry is one of three item types in a closed set: a Postgres enum `item_type`, a Go array, the contract's `ItemType`. | `db/migrations/0001_init.sql:219`; `core/domain/model/work/Item.go:17`; `api/openapi.yaml:26791` |
| A root is a task and only a root is a task; only a task stands in a column. | `db/schema.sql:1292-1293`, two unnamed CHECKs |
| What may stand under what is data, not code: `Hierarchy.Place` reads profile rows and has no switch over the three names. The profile rows are `item_capability_profile` with `capabilities`, `allowed_child_types` and `max_depth`; `Hierarchy.IsRoot` answers which type stands alone. | `core/domain/service/Hierarchy.go:111, 118-185`; `schema.sql:1122-1130` |
| The depth budget is per type (3/2/1), so a type can never stand under itself. | `Hierarchy.go:171-178` |
| A workspace already names its own *entry types* (story, bug, incident), each on one of the three levels, per workspace or per hub. A system type has no row until the workspace changes it; a key is unique in the workspace, its hubs included; one system row per level. | `core/domain/model/work/EntryType.go:45-88`; `entry_type.level` CHECK, `schema.sql:1158`; `entry_type_key_uq`, `entry_type_system_uq`, `schema.sql:1187, 1194` |
| A collection already chooses which of the three levels it offers and what each is called, in layers installation → workspace → hub → collection, with locks, a preview, and *hide, never delete*. A level may not appear twice. | `StructureSettings.go:150-159, 760`; `domain-model.md` §2 |
| The subject document says the levels are "a closed set of three that no workspace configures"; the README, the website and arc42 say a new level is "configuration, not a migration". Both cannot be true. | `domain-model.md:85-89, 345-349` against `README.md:66`, `arc42.md:78, 193`, `apps/website/src/routes/+page.svelte:135-138` |
| A parent in another collection is refused. Links between entries cross collections, with a cardinality and a cycle rule enforced under a lock. | `core/application/service/work/CreateWorkItem.go:792-800`; `core/application/service/work/Links.go:260-338` |
| A link's system type is held by a generated column over the six system keys, with a reference on it; a seventh system type needs a table rewrite. | `entry_link.own_type`, `db/schema.sql:1992-1994, 2009-2010` |
| A chain of events that cause each other is cut at depth five; a roll-up step is such an event. | `core/domain/event/Envelope.go:16, 109`; `automation.md` §2 (`ABORTED_LOOP`) |
| A goal's progress counts only the child goals and linked entries the reader may read. | `core/application/service/goal/Progress.go:20-21, 26, 90` (`readableEntries`) |

### 1.2 The views

| Fact | Where |
|---|---|
| A list and a board load the roots of a collection; children are loaded per opened row. | `infrastructure/postgres/query/Compiler.go:794-796`; `apps/webapp/src/lib/data/items.svelte.ts:60-122` |
| A view cannot be grouped or laned by its parent. `parent_id`, the links, the labels and the sprint are not groupable. | `core/domain/model/view/Field.go:240-243, 330-332, 361-405` |
| The board holds top-level tasks only; under a workflow the column is still stored on the entry. | `db/queries/Structure.sql:382-459`; `core/domain/model/work/Board.go:159-164` |
| A saved view is `PRIVATE` to its owner or shared with its scope (`SCOPE`); an account's view stays private. | `core/domain/model/view/SavedView.go:112-122, 388` |
| The sprint backlog offers the collection's top level; a sprint itself may hold any entry. | `planning/Sprints.go:1290-1298, 849-856` |
| The roadmap draws one bar per entry without a parent — "the epics of a hub". | `goal/Roadmap.go:140-163` |

### 1.3 The templates

All 37 shipped templates were read (`core/application/service/config/shipped/*.json`).

* **Every entry type in every template sits on the top level.** None uses a level below, none says
  which types may stand under it.
* **Scrum** (`scrum_team@3`) brings two types, *story* and *bug*, both on the top level, five
  statuses and the board as the default layout. It has no epic, no task below a story, no saved
  view, no sprint, none of the pages `docs/backlog/suite/configuration/standards.md:36` promises.
* **Scaled agile** brings *feature* and *story* as siblings. **Portfolio** and **OKR** bring an
  *initiative* as a top-level type. **Classic project** has no phases or stages.
* Only the service desk template ships saved views. The template format can carry views with a
  grouping, sample entries and pages (`config/Furniture.go:157`); the method templates use none.
* An epic exists nowhere. The importer turns an imported epic and its issue into two top-level
  entries joined by an `implements` link, "because both are top-level work here"
  (`infrastructure/importer/IssueTracker.go:33`).
* The suite's binding research lists as *must*: "Hierarchy configuration (epic → story → sub-task)"
  and "Hierarchy above projects (initiative → project → item)"
  (`docs/backlog/suite/research/products-2026-10.md:52, 128`). Neither is met.

### 1.4 The start

| Fact | Where |
|---|---|
| A new workspace has every module off. | `core/domain/model/module/Module.go:78-80`; UC-INS-21 check 1 |
| It is seeded with a hub, a collection *Getting started* and four labels. Since 698d358ac the collection has **no columns** under the default structure, which opens the list; columns are seeded only where the structure in force opens the board. The seed already opens as a list. | `core/application/service/admin/Provision.go:425-427, 457-479`, pinned by `Provision_test.go:576` (UC-WRK-31 check 1); `locales/en.json:2538` |
| A page, a note and the personal space exist, and **every one of their use cases is refused while Knowledge is off**; so are the route, the navigation row and the create menu. | `core/application/service/knowledge/Space.go:421-428`; `apps/webapp/src/lib/frame/moduleroute.ts:25`; `apps/webapp/src/lib/navigation.ts:188`; `apps/webapp/src/lib/create/kinds.ts:46-58` |
| A hub's pages are read with READ and written with WRITE_ITEMS on the hub. | `knowledge/Space.go:199-221`; `knowledge/Pages.go:349, 455, 656` |
| A page's body can be written plainly; the same editor already serves an entry's description without live editing. | `knowledge/Pages.go:563-672`; `apps/webapp/src/lib/entries/RichText.svelte:84-89` |
| A line of a page becomes an entry (UC-DOC-03). Nothing turns an entry into a page, a page into an entry, or a captured line into a page. What an entry's text and a page's text point at are kept as projections, which backlinks read. | `apps/webapp/src/lib/pages/PageEditor.svelte:198-206`; `entry_reference`, `page_reference`, `schema.sql:2018, 1717`; `domain-model.md:759` |
| Pages are read-only offline. | `apps/webapp/src/lib/data/replica.ts:564-600`; `offline-sync.md` §13 |
| 32 of the 37 shipped templates switch Workflows on, *Shopping* among them; the five that do not are the three goal sets and the two kinds of work. | `core/application/service/config/shipped/*.json` |
| A hub made from a template records the template and its version; the update is a three-way comparison. | `config_hub_template_use`, `schema.sql:7561-7571`; `configuration.md` §8 |
| The tour has at most eleven steps, one of them on levels. | `apps/webapp/src/lib/tour.ts:49-99` |

---

## 2. What the research says

Both studies are in `research/`; this is what the concept takes from them.

**The market** (25 products). Six patterns recur: a fixed base with levels added on top only; types
mapped to levels; a free parent–child tree; a handful of fixed named levels; containers as the
upper hierarchy; strategy as a separate, linked object. The documented pains are the opening:

* The two largest suites let an administrator add levels **only at the top** — never between or
  below — and one warns that changing the hierarchy breaks existing parent links and "cannot be
  undone".
* The hierarchy is global (or per process) there, so one team's wish changes everybody's model.
* Roll-ups are planning-only or stop at the project's border; one open-source suite offers
  hierarchy or grouping in a table, not both; several show two levels at most on a board.
* **No studied product combines** typed levels, a start as a plain list and a note that stays
  where it is when products are added, and switches that are reversible per scope.

**The methods.** One level must work (the Scrum Guide's backlog item, a Kanban card, a personal
list). Three or four are common. The largest agile framework needs five. A work breakdown
structure (PMI, ISO 21511, DIN 69901) needs one level that nests in itself, to six or eight in
practice. Levels are skipped and entries stand without a parent in every agile method. Parents
across teams are required by every scaled method and by portfolios. And a list of things are
**not** levels: sprint, PI, release, stage, gate, milestone, goal, class of service, team — they
cut across the tree. Hubtask already models sprints, releases, milestones and goals that way.

Two cautions the concept keeps: the Scrum Guide defines no epic and no story, so a template named
*Scrum* says "as teams commonly run it"; and no template claims compliance with a standard
(`standards.md:48-56` already says so). Twenty method details could not be confirmed from a primary
source; they are listed in the study and none carries a decision here.

---

## 3. The idea in one picture

```text
PLACES — where things live and who may see them          (unchanged)
  Workspace ─ Hub ─ Collection

THINGS — what lives there
  Entry (work)      Note / Page (writing)      Board, Object, Goal, …   (the products)

BREAKDOWN — how an entry is taken apart                   (new: configuration)
  a ladder of named levels, 1 to 8, chosen per workspace, hub or collection

      List            Hubtask's default        Agile                 Classic project
      ─────           ─────────────────        ─────                 ───────────────
      Item            Task                     Initiative ┐ another  Phase ⟲
                      └ Work package           Epic       ┘ place    └ Work package
                        └ Activity             └ Story                 └ Activity
                                                 └ Sub-task
```

Hubtask stops counting levels in its claim. Places are three and fixed, because they carry access.
The breakdown is as deep as the work.

---

## 4. The model

### 4.1 A level and its shape

**A level** is a named step of a breakdown: *Initiative*, *Epic*, *Story*, *Phase*,
*Arbeitspaket*. A workspace keeps its levels as rows, as it keeps its entry types and workflows
today: a stable key, a name in singular and plural with translations, an icon, a rank, and a
**shape**. A hub may have levels of its own, as it may have types of its own.

**A shape** is what an entry of that level can carry at most. There are three, and they are today's
three item types under the name of what they always were:

| Shape | Stored as | Carries at most | Today's level |
|---|---|---|---|
| **Work** | `TASK` | everything: notes, comments, people, labels, files, fields, a column, a cover, a series | Task |
| **Part** | `WORK_PACKAGE` | the same without column, cover and series | Work package |
| **Step** | `ACTIVITY` | done, a date, a reminder, one person | Activity |

This is the decision that makes the concept buildable. The enum and every capability gate that
reads it stay as they are; `work_item.type` is not rewritten (the reason `domain-model.md:85-89`
gives for the closed set). What changes is that **several levels may share one shape**:
*Initiative*, *Epic* and *Story* are three levels of the shape *Work*.

**A level narrows its shape's capabilities; where it may stand is the ladder's.** The rows of
`item_capability_profile` keep one job: their `capabilities` stay the installation's bound of what
each shape may carry, and a workspace's rows keep narrowing capabilities only — the rule every
setting in Hubtask already follows (P-07). Their `allowed_child_types` and `max_depth` are no
longer read for placement: the ladder's `children`, `standalone` and `nests` (§4.2) and the real
depth (L-3) replace them, and `Hierarchy.IsRoot` becomes the ladder's `standalone`. The columns
stay, unread, so an older binary still reads what it reads (rule 12).

**The system levels.** The keys `task`, `work_package` and `activity` are reserved. A system level
is never deleted and keeps its key; it has no row until the workspace makes its first level of its
own, which writes the three system rows with it — as a system entry type has none until the
workspace changes it (`EntryType.go:53`). A workspace that changes nothing has exactly today's
model. An entry records its level by key; an entry
without one stands on the system level of its shape, so no existing entry is touched.

**The rank order** is one list per workspace that holds every level, the system levels among
them — by default *task*, *work package*, *activity* in that order. A new level is inserted at a
position; a system level may be moved within the group of its shape. An insert or a move changes
only the level that moves: the order is kept as a fractional key, as entries keep theirs, and the
position a person sees is counted among the levels they may read. Level keys are unique across the
workspace and its hubs, as entry types' keys are (`entry_type_key_uq`) — so a key taken in a hub a
person cannot read is refused to them as taken, the disclosure entry types already make. A ladder may give any
level a name for its place — the existing `Level.Name` (`StructureSettings.go:153-159`) — so
*task* may read "Story" in one collection.

**Levels and entry types.** An entry type keeps its column `entry_type.level`, which names the
shape (`TASK`, `WORK_PACKAGE`, `ACTIVITY`) with its CHECK; a new nullable column
`entry_type.level_key` names the level (§10.1). The one system type per shape stays unchanged. A
level of the workspace's own has no system type: an entry on it may carry no type, so a null
`work_item.entry_type` (`schema.sql:1313`) means "no type" on a workspace level and "the system
type" on a system level.

**Who defines levels.** Hubtask's three system levels and the presets' ladders, with a name per
place, are part of the base. Defining levels of one's own needs Workflows' option *Own levels*
(§7.5): workspace levels with `STRUCTURE` at the workspace in *Administration → How we work →
Levels*, a hub's own levels with `STRUCTURE` at the hub — as entry types are written today
(`workflow/EntryTypes.go:469`). A hub keeps at most ten levels of its own; a collection that works
with one cannot move to another hub (`levels.hub_bound`).

### 4.2 A ladder

**A ladder** is the ordered choice of levels a place works with. It is the existing structure
setting `levels` — today "which of the three, and their names" — widened to "which levels, in which
order". It keeps everything that setting has: the layers installation → workspace → hub →
collection, the locks, the presets, the preview before a change, *hide, never delete*.

Each level says the following. The level's row holds the workspace's answer; a ladder may
decide differently for its place, as every structure setting may:

| It says | Meaning | Default |
|---|---|---|
| `children` | the levels allowed directly under it | the next level |
| `standalone` | an entry of it may stand without a parent | the top level only |
| `nests` | it may stand under its own level, and how deep | no |
| `board` | its entries stand in the collection's columns | the top level |

The rules, each enforced by the server through every door, each with the code its refusal
carries:

* **L-1 One to eight levels.** A ladder has at least one level and at most eight
  (`levels.ladder_too_long`). A workspace keeps at most thirty levels in use, so that an agile and
  a classic hub each have their own (`levels.workspace_full`); an archived level does not count. A
  hub keeps at most ten of its own (`levels.hub_full`). An installation may set lower numbers,
  never above these (`levels.bound`).
* **L-2 Shapes only get smaller downwards.** *Work* above *Part* above *Step*; a *Step* level has
  no children (`levels.shape_order`). The workspace's rank order holds the same rule, so every
  ladder chosen from it is valid and "higher" means the same in every hub.
* **L-3 The depth is real.** An entry may stand at most twelve deep in its collection (a page tree
  has the same bound, `core/domain/model/knowledge/Page.go:37`). The per-type depth budget goes;
  the real depth is what is checked (`items.depth_exceeded`, kept).
* **L-4 Skipping is a choice.** A level names every level allowed under it
  (`items.parent_type_invalid`, kept). *Activity directly under a task* (decision #1627) is this
  rule's first case; *a story without a feature* is another.
* **L-5 Standing alone is a choice.** A story without an epic is allowed where the ladder says so
  (`items.parent_item_required`, kept). A level that `nests` stands under its own level to the
  depth it names (`items.nesting_too_deep`).
* **L-6 The board carries one level.** Exactly one level of a ladder carries `board`, and it is of
  the shape *Work* — a column is stored on the entry (§1.2). A second board level or one of
  another shape is refused (`structure.board_level_invalid`). Entries of the board level that
  stand under another entry of the same level stand in the columns too. Other levels are shown by
  status or completion in a view (§5).
* **L-7 A type sits on a level.** As today; an entry changes its type only within its level, and a
  type says which types may stand under it.
* **L-8 Changing a ladder never breaks a link.** Adding, inserting, renaming and reordering are
  immediate. Removing a level from a collection with entries previews first how many entries and
  children it reaches, and offers per removed level *Hide* (the entries and their children stay,
  marked) or *Move to <level>*. Nothing is deleted; a removed level can be put back and its entries
  reappear (P-03). *Move* is offered only to a level of the same shape that allows the children the
  entries have; otherwise it is refused (`levels.move_refuses_children`) and the choice is *Hide*.
* **L-9 A level can be inserted anywhere** — above, between and below — because a parent link names
  an entry, not a level.

**Moving an entry to another level.** A new operation `ChangeEntryLevel` moves one entry to
another level of the same shape: it writes `work_item.level` and nothing else, and the ladder's
rules for parent and children are checked as for a create. Across shapes it is refused
(`items.level_shape_differs`); a change of shape stays what it is today. It runs online only, as
the level rows do: a device does not change an entry's level offline.

**A level a ladder names is not archived** (`levels.in_ladder`); a level is deleted only while
nothing names it (`levels.in_use`). *Move to <level>* of L-8,
and a bundle on an existing hub (§7.8), use the same preview — "Existing tasks become: Story".

**Which level an entry gets when a door names none.** With a parent: the first level the ladder
allows under the parent for the shape sent. Without a parent: the ladder's first standalone level
of the shape sent — so an old client's `type=TASK` lands there. Where none fits, the create is
refused (`items.level_required`).

**Changing the board level.** The preview says how many entries leave the columns and how many
come in. The change is saved at once, the board marked as placing; then `bucket_id` is cleared on
the old level's entries — their completion and status stay — and the new level's entries are
placed by completion, or by status under a workflow, through the existing placement
(`PlaceUnplaced`, `PlaceByStatus`; `core/application/repository/work/Port.go:830-844`, the
queries `Structure.sql:382-421`), in batches of 500 that a failure resumes. Until the last batch,
the board shows the entries not yet placed in *Without column*. Up to 5 000 entries this happens
within the request.

**Rolling out.** A level of the workspace's own, a *Work* level under a *Work* level and a
standalone *Part* level write rows an older binary cannot read right. They are written only once
no older binary can run: the level editor and the ladder setting refuse them with
`levels.release_incomplete` until `schema_compatibility_floor()` (migration 0344,
`versioning-release.md` §4) is at least the first migration of this release.

* **A new installation** has them from its first start: its first migration run sets the floor to
  its newest migration, because on an empty database no older binary can exist.
* **An existing installation** has them with the following release, whose first migration runs
  this release's backfills again — for what an older binary wrote during the rollout — and raises
  the floor, as 0445 raised it to 0442; a binary below the floor refuses to start. Until then the
  three system levels and the presets work as today, and the level editor says so in a message at
  its top (scene 03).
* **The reworked templates** (§6) wait for the same floor. Each ships as a new version that names
  the floor it needs; before it, the template gallery offers the previous version and says *The
  new version arrives with the next update*.

The release notes say all three.

### 4.3 A parent in another collection

Inside a collection the breakdown is a **tree**: a child belongs to its parent, moves with it, goes
to the trash and comes back with it, and completes it where the collection rolls up. That stays.

Across collections — an initiative in a portfolio's collection, its epics in three teams' hubs —
the parent is a **parent in another place**, held in a new nullable column `work_item.part_of_id`
with a reference to the parent. It is not a link: a link's system type is a generated column over
six keys (§1.1), and a seventh would rewrite the table. One column holds one parent by
construction; a second parent is refused, never replaced silently (`links.cardinality`). No loops
(`links.cycle`, walked upwards under a row lock on the child); it goes from an entry that has no
parent in its own collection to an entry of a higher-ranked level (`links.part_of_level`) in
another collection (`links.part_of_same_collection`). The codes keep the `links.` prefix people and
integrations know from links. Setting it needs the right to change the child and to see the
parent, as drawing a link does (§1.1); a parent out of reach reads as "not available", carries no
id and never tells whether it exists. It is set and cleared by `SetEntryPartOf` and
`ClearEntryPartOf`, online only, and travels to devices as a field of the entry's record — to a
device whose person may read the parent; any other reads "not available". Nothing a person sees
depends on how it is stored.

**Only the rank decides.** The parent's level must rank strictly higher in the workspace's rank
order; no ladder of either collection is consulted. Every change of an entry's level keeps it so,
both ways: it still ranks below its parent in another place and above every part that names it
(`links.part_of_level`). A loop is looked for over both kinds of parent together, at most thirty
steps up. A level's rank is the workspace's, so "higher"
means the same in every hub. A collection works with a slice of the workspace's levels: the
portfolio's collection with *Initiative*, a team's with *Epic → Story → Sub-task*.

**One parent of either kind.** An entry with a tree parent is refused a parent in another place
(`links.part_of_has_parent`); an entry with a parent in another place is refused a tree parent
(`items.parent_has_part_of`). A CHECK on the row holds the same.

**What happens to it.** It survives the parent's trash and comes back with it; a hard delete clears
it and leaves a history line on the part. The parent moving anywhere — another collection, another
hub — keeps it. A parent on a hidden level keeps it and reads with the hidden mark. Setting one
waits for the release gate of §4.2, because an older binary could give such an entry a tree parent
as well.

For a person it is one field, **Parent**, whichever of the two it is. The difference is said where
it matters and only there: trashing or moving an initiative does not take another collection's
epics along — they stay where they are, and their parent stays theirs.

### 4.4 What is counted upwards

* **Completion** rolls up inside the tree only, as today (I-W5), at any depth. Today the chain
  fails beyond five ancestors because each step is an event caused by the one before
  (`core/domain/event/Envelope.go:16, 109`). The roll-up is changed so that every completion of the
  walk is caused by the first event with causation depth +1, not +n; a rule that reacts to a
  roll-up completion counts its own depth from there, and `ABORTED_LOOP` stays as `automation.md`
  §2 says. A test completes a leaf twelve deep.
* **Progress** — how many of an entry's children are done, "5 of 8" — counts the children in the
  tree **and** the parts in other places (`part_of_id`), one level down. It is **not stored**: it
  is computed when it is read, counting only the children and parts the reader may read, so "5 of
  8" never counts what the reader cannot see and reveals nothing (P-19, §4.3). For a guest of one
  entry it counts exactly what that reader's list of children shows. Archived and trashed children
  and parts are left out. The server computes it by the same rule for every door and answers it as
  a new member `progress`; the existing `counts` stays as it is. Offline a device counts what it
  holds and claims no completeness. The precedent is a goal's progress (`goal/Progress.go:20-21,
  26, 90`, `readableEntries`).
* **Sums and dates** — the sum of a number field, the earliest start and the latest due date of
  what is below — are offered per level as a view's columns, computed by the server by the same
  reader's rule as progress. They add up at most 10 000 entries below one entry; beyond that the
  answer says so, and so does the column.

### 4.5 What is deliberately not a level

Sprint, release, milestone, stage, goal, team. Hubtask has sprints, releases, milestones and goals
as their own objects and keeps them so. A *phase* may be a level (the classic project ladder) —
that is the dual nature the methods study describes.

---

## 5. The views

One addition to a view, three to grouping, and the tree.

* **A view lists a level.** A saved view names the level it lists — *Stories* — instead of "the
  roots". Without one it lists the collection's top level, as today. In the view panel it is the
  first choice: *Show: Epics · Stories · Sub-tasks · Everything as a tree*.
* **Group and lane by parent.** `parent` becomes groupable: the board by epic, the list by
  initiative. A group's head is the parent itself — its type icon, title, status and progress —
  and opens it. Entries without a parent stand in *Without Epic*, last. Entries whose parent the
  reader cannot read stand in one group *Not available*, without id or head, just before it. An
  answer holds at most 200 groups; a cursor continues them.
* **Group by any level above.** `ancestor.<level>` groups by the entry at that level above —
  sub-tasks by epic — read from the path the entry already carries. *Without <level>* holds the
  entries that have no ancestor on that level at all. The level key, in
  `ancestor.<level>` as in `level:epic`, is checked against the workspace's levels and bound as a
  parameter, never spliced into SQL — as `custom_fields.<key>` is (`api-guidelines.md` §3, §3.1).
  A key no level has matches nothing.
* **Group by the parent in another place.** The same two groupings follow the parent in another
  place (§4.3), so a team's epics group by the portfolio's initiative. Where a level nests, the
  nearest ancestor on that level groups an entry.
* **The tree** keeps the ancestors of whatever the filter finds, and can be grouped at the same
  time — the combination the studied open-source suite does not offer.
* **On a card:** the parent as a chip, the children as a count and a bar; opened, the children as a
  checklist that can be ticked.
* **Timeline and roadmap:** bars nest by level; a parent's bar spans its children where it has no
  dates of its own, and says so. The roadmap draws the level a person picks instead of "what has
  no parent".
* **Sprint backlog:** offers the collection's board level — the stories — grouped by parent, not
  the roots.
* **Board of another level:** a view of *Epics* laid out as a board groups by status; it has no
  columns of its own (L-6).

Every one of these is a saved view, so a template ships them and a person changes them.

---

## 6. The templates

**Presets.** Hubtask's four structure presets stay and gain nothing a newcomer has to read: *List*
(one level), *Tasks* (task → activity), *Project* (task → work package → activity), *Flow* (one
level, board). They are the first four ladders.

**Ladders shipped with the method templates** — every template below is reworked to use its
levels, to say which type stands under which, and to ship its views, samples and pages:

A level in the table is of the shape *Work* unless marked: ᴾ is *Part*, ˢ is *Step*. Words in
brackets are the entry types on a level.

| Template | Ladder | Views it ships |
|---|---|---|
| Scrum team (as commonly run) | Epic → Story (story, bug) → Sub-task ᴾ | Board by epic · Backlog by epic · Epics as a roadmap · Sprint board |
| Scrum by the guide | Backlog item → Sub-task ᴾ | Backlog · Sprint board |
| Kanban team | Card (typed), optional parent | Board by type · Board by parent |
| Scaled agile | Epic → Capability (may be skipped) → Feature → Story → Sub-task ᴾ | Programme board by feature · Features by epic · Roadmap |
| Portfolio | Initiative, with the teams' epics as parts | Initiatives with progress · Roadmap by initiative |
| Classic project | Phase (nests) → Work package ᴾ → Activity ˢ | Tree with numbers · Timeline · By phase |
| Projektstrukturplan (de) | Teilprojekt → Teilaufgabe (nests) → Arbeitspaket ᴾ → Vorgang ˢ | as classic project |
| Stage-gate project | Deliverable → Work package ᴾ → Activity ˢ; stages stay milestones | Timeline · By milestone |
| Shaped work | Project → Scope → Sub-task ᴾ | By scope |
| OKR | Objective and key results stay goals; initiatives link to them | unchanged, plus by goal |
| Service desk | Ticket (incident, request, problem, change) → Sub-task ᴾ; an incident under an incident | Queues, unchanged · Children of a major incident |
| Hybrid, client project, bug tracking, content, event | each its two or three levels | by parent |

The household, shopping, travel and habit templates stay one level and stop switching Workflows on
where they run no workflow.

A template that brings levels of its own — *Epic*, *Phase*, *Initiative* — adds Workflows with its
option *Own levels* (§4.1, §7.5) and says so before it is applied. A template that only names the
system levels for its place — *task* read as "Card" — adds nothing for it.

**Found beside the hierarchy, not part of this concept** (each is a method element the standards
mapping promises and no template brings; they need their own decision, §11 O-9): Definition of
Done as the checks of a step, WIP limits per person, classes of service, management stages with
tolerances, a time box above the sprint, the retrospective and planning pages.

---

## 7. Lists and notes for everyone, products for every job

*Rewritten on 2026-11-22 after the owner's review.* The first draft drew a growth **path** — list →
board → workflow, note → page tree → posts. The owner refused it: a path costs freedom. Two things
it made impossible: a board beside a plain list, and posts in a hub that needs no pages. Both were
checked in the code and in the market (`research/composition-2026-11.md`), and both turned out to
be couplings somebody decided, not couplings the data needs.

### 7.1 What the analysis found

| Coupling today | Decided or needed? | Where |
|---|---|---|
| *Show as board* turns the collection into a column board; it does not add a view. | Decided. The board view draws any groupable field; with no columns it shows every entry in one lane. | `core/application/service/work/SwitchBoard.go:164-168`; `apps/webapp/src/lib/entries/Board.svelte:240-256` |
| A *List* or *Tasks* collection offers no board tab. | Decided, by the preset's `views` value (`structure.views`); whether columns exist plays no part. | `core/domain/model/work/Presets.go:123, 141-143`; `apps/webapp/src/lib/workspace/placeViews.ts:97` |
| Dragging a card on a board grouped by anything but columns changes nothing. | Decided, in the client. | `Board.svelte:720-731` |
| A saved view may already carry any layout; the server never holds it to the offered ones. | — the freedom is half there. | `core/application/service/work/SavedView.go:509-514` |
| Posts need Knowledge. | Decided. A post needs one `page` row for its words and nothing else of Knowledge: not the tree (a post is excluded from it), not templates, versions or comments. The switch rule exists because the words are read and written through two page operations that sit behind Knowledge. | `schema.sql:8237-8254`; `db/queries/Page.sql:57-58`; `knowledge/Posts.go:606-675`; `core/domain/model/module/Module.go:99-110`; `apps/webapp/src/views/PostView.svelte` |
| A module is switched for a hub, never for a collection, and never in part. | Decided (UC-INS-21, *Where it ends*). The settings catalogue has a collection level and one setting of a module already uses it. | `module/Module.go:78`; `setting/Modules.go:127` (`module.hub_only`); `docs/reference/settings-matrix.md:233-235` |
| Four settings already switch a part of a module: `knowledge.public_links` (installation, plan, workspace), `knowledge.drafts` (hub), `servicedesk.public_forms` and `goals.public_roadmaps` (installation, plan, workspace). | — the options exist in part, under other keys. | `settings-matrix.md:220-232` |
| Entry types can be offered by a base setting but defined only with Workflows on. | Decided. | `navigation.ts:290` |
| Approvals, business calendars, reply templates and requester organisations sit in the service desk. | Decided; none of them reads anything of a desk. | `core/application/service/servicedesk/Approvals.go`; `config/Sections.go:199` |
| A module on at the workspace is *allowed* there and the default for new hubs; each hub decides for itself (ADR-0109, 2026-11-22). | — the split of *allowed* and *in use* exists for whole modules. | UC-INS-21 checks 3, 13; `core/application/service/setting/Modules.go:373-405` (`keepHubs`) |
| Dashboards sit in Goals; time on work needs Time; a note, versions and *My notes* need Knowledge. | Decided. | `goal/Steward.go:333-334`; `timekeeping/Keeper.go:442-443`; `knowledge/Space.go:422-423` |
| The service desk needs types, forms and statuses. | **Needed**: the portal is a form on a type; a deadline pauses by status; an approval hangs on a step. | `servicedesk/Portal.go:298, 480`; `servicedesk/Clocks.go:236`; `Module.go:104-105` |
| Goals read the plan's bars and time's budgets; time reads the plan's estimates. | Needed for that figure only, and already built to answer without it. | `goal/Roadmap.go:145-157`; `timekeeping/Reports.go:285-334` |
| A module switch travels to other devices as the `setting` change record, which carries each module and whether it is on. | — | ADR-0108; `offline-sync.md` §3.1 |

The market agrees with the owner on both examples. A board beside a list is the norm wherever a
view is a lens on the same data; the one product that made *list or board* a kind of project had
to replace its data model to undo it. News without a wiki is the norm wherever a space switches
its tools one by one. The same study names what goes wrong with fine switches — overwhelm, things
nobody finds, spaces that all differ — and §7.8 answers each.

### 7.2 The idea: a base, products, options — and views that are free

*Reworked on 2026-11-23 after the owner's second review.* The first rework cut the ten modules into
about forty loose blocks in thirteen families. The owner did not like the catalogue nor the base
drawn as two families. The study of twelve situations from a private person to a provider
(`research/personas-2026-11.md`) shows why: a person switches on a **job** — a service desk, a
plan, a wiki —, and only then wants to leave out a detail of it. Forty loose blocks make every
hub a puzzle; ten fixed modules make every hub take parts it does not want. Hubtask has three
layers:

```text
 VIEWS        list · board · timeline · calendar · tree             free, everywhere, for me or for all
 ─────────────────────────────────────────────────────────────────────────────────────────────
 PRODUCTS     Workflows  Planning  Wiki  Posts  Whiteboards  Service desk                       switched on per hub,
              Assets  Time  Goals  Insight  Agents                                              allowed per workspace
   OPTIONS    each product's parts: on in its standard set, or left out / added per hub
 ─────────────────────────────────────────────────────────────────────────────────────────────
 BASE         Lists · Notes                                         in every hub, never switched off
```

| Layer | What it is | Where a person changes it | Who |
|---|---|---|---|
| **Base** | **Lists** and **Notes**, whole, in every hub; shown in the catalogue as two products marked *Always on*, so a person sees what the others build on | nowhere — it is always there; a list's own structure (fields, levels, columns) in *Customise* | — |
| **Product** | a job with its own things and screens, and a standard it answers; its **core** comes with it and is never an option | the hub's **＋ Add**, the hub's *Settings → Products* | the right to shape the hub, inside what the workspace allows |
| **Option** | a part of a product that some leave out and others add | the product's card in *Settings → Products*; a collection's *Customise* for the options a collection uses | the right to shape the hub or the collection |
| **View** | a way to look at entries | the view bar's **＋** | anyone for themselves; for everyone with the right to shape |

The four rules of the first rework hold for all three layers above the base: **B-1** a switch adds
and never converts; **B-2** any order; **B-3** a product or option needs data, never another
product — where it truly reads another's data, adding it adds that one, says so, and the needed
one is not taken away while used; **B-4** off hides and never deletes (P-03).

### 7.3 The base: Lists and Notes

What all twelve situations use, and what the market's free tiers and the standards study put in
the minimum. A person meets exactly these two in a new workspace. Neither has a switch.

**Lists** — everything that is base today (97 of 112 use cases of the work area,
`research/inventory-work-2026-11.md` §2), with the views made free (§7.4):

| Part | Today |
|---|---|
| Entries with done and undone, steps below, the ladder of levels (§4) with Hubtask's presets | WRK-03, 04, 23–25 |
| Dates, reminders, repeats; people; labels; own fields; comments; files; history | WRK-09–15, 19 |
| Links and dependencies between entries | PLN-01 (base in code) |
| Columns of one's own, one meaning done | WRK-05 |
| Views of every layout, saved for me or for everyone | WRK-17 and §7.4 |
| Capture, the inbox, mail into a place | WRK-26, JUM-01 … 12 |
| Routine templates, rules, automatic assignment | WRK-11, 16; AUT-01 … 10 |
| Notifications, search, the palette, Today | NOT-01 … 06; WRK-18, 20, 27, 34 |
| Import, export, offline | IMP-01 … 07; SYN-01 … 07 |

**Notes** — a page in its simplest form, never behind a switch:

| Part | Today |
|---|---|
| A note in a hub beside its lists: a title and a body with headings, check lines, tables, pictures, files, links to entries and notes | DOC-01, 14 behind Knowledge |
| Its history: earlier versions read and restored | DOC-06 behind Knowledge |
| Search, trash, restore; labels, backlinks, export, copy; reordering in the hub and moving to another hub | DOC-01, 09 behind Knowledge; moving to another hub new |
| A line into an entry; an entry made from a note; a note written about an entry | DOC-03 behind Knowledge; the rest new (§7.9) |
| *My notes*: one's own notes and today's note, where private hubs are allowed | DOC-07 behind Knowledge |
| Shared as the hub is shared | as every object of a hub |

A note's history is base and not an option: a note that loses its last version breaks P-03.

**Base functions of every object.** Whatever a person makes in Hubtask — an entry, a note, a post,
a board, an object, a goal, a dashboard, a sprint, a time record — has the same functions where it
has a body to carry them: **export, move, copy, trash and restore, history, search, references and
backlinks, files, the audit trail, and access as the hub's**. None of them is ever an option, in
any product. **Export works while a product is off**: a person may always take their data out
(P-03), so `ExportPage`, `ExportWhiteboard`, `ExportTimeRecords` and the new export of objects are
not refused because the product is off; they read what the product hides, within the reader's
rights. Today some kinds lack a function; the build adds the export of objects, moving notes and
boards to another hub — each with the move's pre-check of ADR-0100 decision 5 —, and the copy of
boards, objects and goals. Which kinds lack a trash or a history of their own is settled at the
build's start (`specification/application.md` §4).

**Comments are a choice.** Comments are the one function of an object a place may leave out, for
people who work alone: on entries by the collection's capability `COMMENTS`, as today
(`core/domain/model/work/CapabilityProfile.go:29-47`, enforced at `Comment.go:244`); in the Wiki and
Whiteboards by their option *Comments* (§7.5).

**Who reads and writes a note.** A hub's notes are read by whoever may read the hub (READ) and
written with WRITE_ITEMS, as pages are today (§1.4). A guest of one collection or one entry does
not read the hub's notes. A portal requester reads only help articles. Offline a note is read and
not written, as a page today (O-10).

**Working hours** move from the service desk into the administration's base settings: business
calendars are read by the desk's promises, the capacity of Time and due dates counted in working
days, and none of these is a reason to own them (`research/inventory-suite-2026-11.md`). They are
read with READ and written with `STRUCTURE` at the workspace or the hub; Hubtask has no permission
`MANAGE_SETTINGS` (`core/domain/service/Authorization.go:27-62`).

### 7.4 Views: a lens, never a mode

* **Every layout can be added to every collection.** The view bar's ＋ offers list, board,
  timeline, calendar and tree, on a plain list too. `structure.views` keeps its meaning — `offered`
  is what the view bar's ＋ offers, a lock as today; a saved view keeps any layout, as today, and no
  new refusal is added — and Hubtask's presets *List* and *Tasks* now offer every
  layout (`LIST_COLLAPSED`, `LIST_EXPANDED`, `KANBAN`, `TIMELINE`, `CALENDAR`) with `default`
  `LIST_COLLAPSED`. A data migration, in batches, rewrites each stored `structure.views` value that
  equals exactly the old *List* or *Tasks* value (`Presets.go:123, 141-143`) to the new one; any
  other stored value stays. What a collection *opens with* is the `default`. An administrator can
  still take a layout out for a workspace or a hub; that stays a lock.
* **A layout added is a saved view.** One added from the view bar's ＋ *for me* is an account's
  view, `PRIVATE`; *for everyone* is a view of the collection shared with its scope, `SCOPE`, and
  needs the right to shape, as a shared view does today (§1.2). No new data shape.
* **A board groups by what is there.** On a collection without columns the board opens grouped by
  *Open / Done*, and the panel offers the person, the due date, a label, any choice field, the
  parent (§5), and the type where the collection uses types. No columns are made. The server's
  catalogue (`core/domain/model/view/Field.go`) makes groupable what it does not group today:
  `labels`, the due date in groups, `SELECT` and `MULTI_SELECT` fields, and `parent`.
* **A drop writes the field**, through the same operation the entry's own panel uses, so every
  rule and every refusal is the same. One new base operation, `dropItemOnGroup`, decides on the
  server what a drop writes and hands it to the entry's own operation; it asks only READ, and the
  operation it hands to asks its own right. `dropItemOnColumn` stays Workflows':

  | Grouped by | A card stands in | A drop |
  |---|---|---|
  | done | *Open* or *Done* | completes or reopens |
  | person | the person, or *No one* | assigns or unassigns |
  | labels | every group of its labels, and *No label* | adds the target's label and removes the label of the group it came from |
  | due date | *Overdue · Today · This week · Later · No date* | on *Today* sets today; on *This week* the week's last working day by the hub's own calendar where it has one, else by the workspace's working hours; on *No date* clears; *Overdue* and *Later* take no drop |
  | a `SELECT` field | its value, or none | sets the value |
  | a `MULTI_SELECT` field | as labels | as labels |
  | parent | the parent, or *Without <level>* | re-parents through the existing move inside the collection; onto a parent in another collection sets the parent in another place (§4.3); onto *Without <level>* clears the parent, refused `items.parent_item_required` where the level does not stand alone |

  A group that takes no drop refuses with `board.drop_not_writable` and says why while the card is
  carried. *One source of done* (ADR-0103) holds: done is the entry's completion, and the board
  only shows it.
* **Columns are the list's own structure, not a view.** *Give this list columns* is offered in the
  board's panel and in *Customise*: stages of the team's own with one of them meaning done, as
  today (§3.5a of the domain model). The list stays beside the board before and after.
* **For me or for everyone.** A view a person adds is theirs; *Show to everyone* needs the right to
  shape, as a saved view does today.

### 7.5 The products and their options

*Reworked on 2026-11-25 after the owner's feedback.* Every product has a **core**: the part
without which it does nothing. The core comes with the product and is never an option. The
product's **options** are the parts some leave out and others add. Each option carries its own Hubtask
default: **●** on — in the **standard set**, on when the product is switched on —, **○** off until
somebody adds it. *Collection* marks an option a collection may leave out by itself (§7.6);
*needs* names what adding it adds as well. Everything named exists today unless marked *moved* or
*new*. The operations each option gates are listed in `specification/application.md` §3.1.

**The base — always on, shown so a person sees what the others build on.** Lists and Notes stand
first in every catalogue, as two products marked *Always on*, without a switch (§7.3):

| Product | What it holds |
|---|---|
| **Lists** *(always on)* | entries and their levels, dates, reminders, repeats, people, labels, own fields, comments, columns, every view, capture and the inbox, routine templates, rules, notifications, import, offline, links and dependencies, working hours |
| **Notes** *(always on)* | a note with its body, its history, labels, files and backlinks; *My notes* and today's note; a line into an entry; an entry made from a note and a note written about an entry; export, move and copy as every object |

**Base functions of every object** — never an option, in any product (§7.3):

| Function | What a person can do | Added by this build |
|---|---|---|
| Export | take any object out in a file, also while its product is off (P-03) | the export of objects (Assets) |
| Move | reorder it in its place; entries, collections, notes and boards also move to another hub, after the move's pre-check | notes and boards to another hub (ADR-0100 decision 5's pre-check) |
| Copy | make a copy of it | boards, objects, goals |
| Trash and restore | throw it away and take it back | — |
| History | read earlier states | — |
| Search | find it | — |
| References and backlinks | point at it and see what points at it | — |
| Files | attach files where it has a body | — |
| Audit trail | every act on it is recorded | — |
| Access | shared as its hub is shared | — |

**The products.** Eleven, each switched on per hub:

| Product | For | Answers | Core — always with the product | Options — ● / ○, *collection*, *needs* |
|---|---|---|---|---|
| **Workflows** | teams with their own kinds of work and rules of moving it (S5–S9) | Kanban's explicit policies; ITIL request models | statuses and steps, what a step needs, where an entry can go; a collection runs no workflow by naming no scheme | ● **Types and forms** *(collection)* · ○ **Approvals** *(collection)* — *moved from the desk* · ○ **Own levels** — the level editor of §4 |
| **Planning** | projects with dates, sprints or both (S4–S6) | PMBOK schedule management; ISO 21502; Scrum's sprint | **Schedule** — Gantt, critical path, milestones, the timing of dependencies; plan import | ○ **Estimates** *(collection)* · ○ **Sprints** *(collection; needs Estimates)* · ○ **Releases** · ○ **Baselines and tolerances** |
| **Wiki** | teams that keep knowledge, statutes, documentation (S3, S5–S9) | ISO 9001 §7.5 document control; ISO 30401 | **page tree and templates** — pages and boards below pages, page templates; sharing a page with a person and restricting it; cover images | ● **Comments** — on a whole page and on a passage · ○ **Drafts** — changes prepared before readers see them · ● **Verification** — an owner and a review date, which a person's private wiki leaves out · ○ **Sharing outside** — public read-only links · ○ **Translations** · ○ **Help articles** *(needs the Service desk)* |
| **Posts** | announcements people confirm they read (S2, S3, S9) | policy acknowledgement | the product whole: posts, replies, reactions, read confirmations, scheduling — discussion and confirmation are chosen per post | none; *needs nothing but the base's notes* |
| **Whiteboards** | drawing, retrospectives, workshops (S1, S2, S5) | — | **boards** — the live canvas, drawing together, templates, entry cards; history, export, files, backlinks | ● **Comments** — where it is drawn · ○ **Sessions** — votes and a timer |
| **Service desk** — *needs Workflows with Types and forms* | anyone answering requests (S4, S7, S8) | ITIL 4, ISO/IEC 20000-1 | **portal and catalogue**, with every department in one place; **queues** | ● **Promises** — on the working hours · ● **Reply templates** · ● **Satisfaction** · ○ **Public forms** · ○ **Requester organisations** |
| **Assets** | IT, facilities, anyone keeping an inventory (S7, S9) | ISO/IEC 27001 A.5.9; ISO/IEC 19770 | **inventory** — types, objects, relations, groups, service map, impact, health, objects on work; file import | ○ **Discovery** — sources, connectors, alerts, reconciling, duplicates · ○ **Attestation** · ○ **Device and licence register** · ○ **Software** |
| **Time** | anyone recording time on work (S4, S6) | GoBD's locked periods | **time on work** — timer, records, reports, work types | ○ **Timesheets and approval** · ○ **Capacity and absences** · ○ **Rates and budgets** |
| **Goals** | management, teams with outcomes (S6, S10) | OKR; portfolio management | **goals and key results**, check-ins | ● **Portfolios and roadmap** · ○ **Public roadmaps** *(needs Portfolios)* — *new as an option* |
| **Insight** | anyone who reports (S5–S10) | — | the product whole: dashboards, digests, figures over saved views — *moved from Goals* | none |
| **Agents** | workspaces that let AI act (S5, S7, S11) | EU AI Act Art. 26, 50; ISO/IEC 42001 | registry, policy, budget, halt, models, evaluation, ledger | ● **Every act approved** — an agent proposes, a person decides. Which agents a hub lets act is a list in the hub's agent settings, not an option. |

A collection cannot leave out a product's core: a product is a hub's (ADR-0100), so Time on work
carries no *collection* mark. *Plan import and export* is no longer an option: import is Planning's
core, export is a base function. In the Wiki, moving, labels, backlinks and export left the option
for the base; *Comments* is one option for a whole page and a passage, as it is one operation today
(`AddPageComment` with an anchor and a quote, UC-DOC-11). Posts and Insight stay whole: a post's
discussion and confirmation are already settings of each post (`SetPostSettings`,
`knowledge/Posts.go:269, 355`).

**What the situations needed and Hubtask does not have** — named so the catalogue leaves no false
promise; each is a concept of its own, none is built here: ITIL practices beyond the four types
(major incident, change calendar, freeze windows); legal working time apart from time on work
(CJEU C-55/18; Germany's BAG 1 ABR 22/21); test management; a public site of pages; an approval
step for a page. They are the first candidates for new options of the products above.

**The Service desk's need.** The portal is a form on a type (§7.1), so the desk as a product needs
Workflows with *Types and forms*. Adding the desk adds them and says so before it acts (B-3,
R-11); the tile in *＋ Add* says "Also adds Workflows". While the desk is on, Workflows and *Types
and forms* cannot be taken away (`module.needed`, kept).

**Keys.** The modules keep their keys; *Wiki* and *Whiteboards* are display names of `KNOWLEDGE`
and `WHITEBOARD` (`Module.go:26-35`). `INSIGHT` is new and needs nothing; Posts need nothing. An
existing setting becomes the key of its option, so nothing is held twice. These four keep their
kind, a flag: *true* is allowed, *false* is not; they are never part of a standard set — each
exposes something outside the hub (a public link, a public form, a public roadmap) or changes how
pages publish, so a hub adds it by a deliberate act — and an old binary reads them as it reads
them today. Writes at a level a key gains wait for the release gate of §4.2
(`levels.release_incomplete`):

| Option | Key | Levels it gains |
|---|---|---|
| Wiki · *Sharing outside* | `knowledge.public_links` | the hub |
| Wiki · *Drafts* | `knowledge.drafts` | the installation, the plan, the workspace |
| Service desk · *Public forms* | `servicedesk.public_forms` | the hub |
| Goals · *Public roadmaps* | `goals.public_roadmaps` | the hub |
| every other option | `module.<module>.<option>` with today's module key in lower case — `module.workflows.approvals`, `module.planning.sprints`, `module.knowledge.comments`, `module.knowledge.verification`, `module.whiteboard.sessions`, `module.service_desk.organisations`, `module.agents.approve_every_act` | — |

**Three moves**, each because a situation needs the part without its old product:
**Approvals** from the desk into Workflows (a club approves an expense without a desk);
**dashboards** from Goals into Insight (a software team reports without goals);
**Posts** stop needing the Wiki (a household posts without a page tree).

### 7.6 Allowed and in use, for products and options

The split UC-INS-21 and ADR-0109 made for modules on 2026-11-22 stays and is carried one step
further.

* **Allowed.** The installation, a provider's plan and the workspace allow or lock a **product**
  and each of its **options**. Without a plan everything is allowed (D-03). A lock holds through
  every door that can make something — the web app, the API, MCP, `hubctl`, a template, a bundle,
  an embed, an import — because it is one gate in the application layer (rule 2, P-18) — R-24 of
  the design-systems study, a gap it finds in the market's products.
* **An option's setting** is a choice of three at the installation, the plan and the workspace:
  `ON` — allowed and in the standard set, so a hub switching the product on gets it; `AVAILABLE` —
  allowed, not in the standard set; `OFF` — not allowed. A lock is the setting's existing hold
  `LOCK` (`setting/Setting.go:88-90`): `ON` locked means every hub using the product has the
  option, `OFF` locked means none does. At a hub and a collection the value is `ON` or `OFF`, and
  it only narrows. Without a stored value the option's Hubtask default of §7.5 applies. The four
  options whose key is an existing flag (§7.5, *Keys*) know only allowed and not allowed, and are
  never in a standard set.
* **The standard set.** The workspace's administrator changes which options a product brings when
  a hub switches it on, by writing `ON` or `AVAILABLE`. Hubtask's standard set is the ● column
  above. A new hub starts from the standard sets plus the template chosen on `/hubs/new`.
  Switching a product on at a hub writes each option's effective value there, and a change of the
  standard set pins the old value on every hub that uses the product, so a changed standard set
  reaches new hubs only.
* **In use at the hub.** A hub switches a product on (with the workspace's standard set) and adds or
  leaves out options, inside what is allowed — today's mechanism of ADR-0109, unchanged for
  products, the same for options. An option the hub does not allow is refused
  `module.option_off`, with the option's key, so the refusal says what to switch on.
* **In use at a collection.** An option marked *collection* may be left out by a collection of a
  hub that uses it — a team's backlog with sprints beside a support list without. A collection
  only narrows: it never uses what its hub does not (`module.option_not_in_hub`). This is the one
  place where a switch reaches a collection; a product itself stays a hub's (ADR-0100: a hub's
  shape is recognisable). Where the gate cannot tell which collection a call reaches, an option
  marked *collection* is refused, never judged at the workspace. An operation that by its kind
  names no collection - a workspace's or a hub's types, a person's approvals across hubs, the
  sprints running anywhere - is judged at its hub or the workspace.
* **Where the gate judges.** At the place the call names: a hub, a collection, an entry, and also a
  sprint and an approval, each resolved to its collection, and a release and a dashboard, each
  resolved to its hub — today those are judged at the workspace (`setting/Modules.go:801-858`), a
  finding the build fixes. A dashboard of the workspace itself is judged by the workspace's
  Insight. Where an option's place cannot be resolved, the call is refused. A step that carries an
  approval is refused while *Approvals* is out of use, never taken without the approval.
* **Leaving out what a collection already uses.** Statuses and steps are Workflows' core, not an
  option: a collection runs no workflow by naming no scheme. A collection that stops running its
  workflow takes the existing path from a workflow back to columns, with its preview (`domain-model.md` §3.5a,
  "L2 → L1"; UC-INS-21 check 14). A collection that leaves out *Types and forms* keeps every
  entry's type, marked hidden; new entries take the system type. A collection whose types carry a
  portal channel cannot leave out *Types and forms* while the desk is on (`module.needed`).
* **Who sees what.** A person meets only what is in use where they are (P-17). The administration
  shows every product and option with its state and the level that decided it, also the locked
  ones, each with its reason beside it (P-07). Lists and Notes stand first, *Always on*.

### 7.7 The screens

Each screen takes its pattern from the design-systems study (`research/design-systems-2026-11.md`;
its synthesis rule numbers in brackets, R-n).

* **The base first.** *Administration → Products* and a hub's *Settings → Products* open with
  Lists and Notes: two cards with a lozenge *Always on*, no switch, and one line each on what they
  hold, so a person sees what every product builds on. The ＋ Add sheet does not list them.
* **The core above the options.** Each product's card names its core in one line, *Core: …*, above
  its options; the core has no switch.
* **Administration → Products** replaces *Modules*. One card per product in a grid: its symbol, its
  name, one line on what it is for, a **switch** *Allowed* that acts at once (a switch never needs
  a Save — both design systems agree, R-1), its one line under it (R-3), the number of hubs using
  it (counted by the server), and a lozenge where a level above locked it, with the reason as text beside it, never in a tooltip (R-9, R-13). *Options*
  unfolds the card into two blocks. First each option as a row with its own *Allowed* switch,
  which acts at once like every switch. Below it, under its own heading **Standard set for new
  hubs**, the allowed options as checkboxes with their own *Save* — checkboxes, because a Save
  follows, and no switch stands inside the block that is saved (R-1). A checkbox writes `ON`,
  cleared it writes `AVAILABLE` (§7.6). Allowing a product where hubs exist asks *Switch on in which
  existing hubs?* as today (UC-INS-21 check 13).
* **A hub's Settings → Products**: the same card, the switch now *On in this hub*; the options
  under it as switches; a lozenge *Standard set* or *2 changes*, and *Back to the standard set*.
  Above the cards, *Started from <template>*, read from the record of the template applied to the
  hub (§7.8).
  An option the workspace does not allow stands greyed with its reason (R-9). A switch that would
  hide what people use — the last product with entries, an option holding data — asks first with
  the verb as its button, *Hide Sprints*, and says that nothing is deleted (R-4).
* **The hub's ＋ Add** (the last row of the hub's level in the sidebar, for holders of the right):
  a sheet of the products not yet in use as tiles — symbol, name, one line, what it adds to the
  sidebar, what it also adds (*Also adds Workflows* on the Service desk) — a search above them,
  *Add* on each tile as an explicit button, never the whole tile (R-14). *Most used* is Hubtask's
  fixed order — Posts, Whiteboards, Planning — not a measurement.
  Added, the product's §2.8 card follows: *Find it here*, *Start with…*, the one setting it still
  needs. A product in use is one row in the sidebar, its tool on the hub's level (UX-1).
* **A collection's Customise**: one panel, the same sections on every collection — *Fields*,
  *Levels*, *Columns*, *Views*, and *From this hub's products*: the workflow the collection runs,
  where Workflows is in use, and the hub's options marked *collection*, each a switch. A dependency is an inline message before the switch acts (*Sprints
  also adds Estimates*, R-11).
* **The view bar's ＋**: list, board, timeline, calendar, tree; *For me* or *For everyone*.
* **What a person who may not shape sees**: no ＋ Add, no switches, no greyed offers — nothing they
  cannot act on (P-05). Locked items are shown only to those who could ask about them.
* **Not taken:** R-18's personal arrangement of the sidebar; ADR-0100 decision 4 keeps a hub's
  tools in one order for everyone, and this concept does not change that.
* **Words.** A switch's label is the product's or option's name, the same in both states (R-2);
  no "Turn on". A refusal says who decided and what to do (UX-5).
* **Not taken: R-21's "Remove".** The verb for switching off is *Hide <option>*, not *Remove*:
  off hides and never deletes (B-4, R-4), and "Remove" would promise the reverse of what happens.
  R-21's "Delete" stays reserved for data loss, which no switch causes.

### 7.8 Simple for a newcomer, the same in every hub

| Risk | Answer |
|---|---|
| **Overwhelm** | A newcomer meets one list, one note and one ＋. The ＋ Add sheet shows eleven products, not forty parts, each with its core; options stay folded in the product's card until somebody opens it. No wizard, nothing to decide before the first entry (P-17). No spotlight tour beyond the existing tour (`tour.ts:49-99`, at most eleven steps), whose steps the inventory of stage S0 (§13) checks against the base (R-17). |
| **Nobody finds it** | A product is offered where the need shows, and only to a person who may shape the hub: a note offers *Add a page below — adds the Wiki*; where Workflows is allowed, an entry with many steps offers levels; the search answers "sprints" with *Add Planning with Sprints to …*; *More in Hubtask* on Today. |
| **Every hub differs** | A **bundle** is a named set of products and options with their settings — every template and preset is one. A bundle is added to a new hub or to an existing one: it shows what it adds as a list of its parts (R-15), adds only what is missing, overwrites nothing, and previews what it changes on existing entries ("Existing tasks become: Story", §4.2). Where it came from is the applied template's record that exists (`config_hub_template_use`, `template@version`, the three-way comparison of `configuration.md` §8). There is no act that takes a bundle off: each product and option it added is switched off on its own (B-4), and a hub's *Settings → Products* names, per product, the bundle it came from. A workspace may lock products and options so every hub has them or none does (§7.6). |

The fixed places stay fixed: a product's tool has one place in a hub's sidebar and one order
(ADR-0100); a view bar is one row; *Customise* is one panel with the same sections everywhere.

### 7.9 The start

* **The seed.** A new workspace holds one hub with one list and one note. The seed already opens
  as a list without columns under the default structure (§1.4); the concept adds one note to it.
  The labels stay. No product is in use.
* **What a note is.** A page (`page`), unchanged, with the operations of the *Notes* table open in
  the base. The Wiki's core and options add depth to it where it stands; taken away, a hub's pages
  read as a flat list of notes and the tree sleeps. A restriction on a page holds on every read,
  whatever the Wiki's state.
* **Between a note and an entry.** Each goes through the existing references (`Reference`, the
  projections `entry_reference` and `page_reference`, §1.4) — no new table:
  * *A line of a note becomes an entry* (UC-DOC-03, as today).
  * *Make an entry from a note* creates an entry with the note's title, the note's text as its
    description, and a reference both ways; the note stays.
  * *Write a note about an entry* creates a note whose first line references the entry; the entry
    lists it among its backlinks.
  * *A captured line is filed as a note.*

  A note and an entry stay two objects that point at each other; neither turns into the other
  (P-19, §12).
* **The starter.** The four purposes of the starter and every shipped template become bundles; a
  purpose adds its lists, its notes, its products and options, and a person changes any of it
  afterwards. *For myself* and *Our household* add no product.
* **The smallest and the largest.** D1 never reads *level*, *type*, *module*, *product* or
  *option*: there is a ＋, and what it offers has plain names. D2's parent adds nothing, or Posts
  for the family. D3 picks a bundle. D4 sets the standard sets and locks what must be the same. D5–D7 allow products and
  options by plan and ship bundles with the installation.

### 7.10 What this changes that is the owner's to decide

| Today | Becomes |
|---|---|
| P-17: "a module switched on per workspace, and where it makes sense per hub" | a product is allowed per workspace and switched on per hub, with options; Lists and Notes are the base |
| UC-INS-21, *Where it ends*: "No partial module", never for one collection | a product has options; an option marked *collection* may be left out by a collection |
| UC-WRK-23 check 4: a *List* "offers no board or timeline" | a *List* opens with the list alone; every view can be added |
| UC-WRK-05 check 11 (a list shown as a board and back, from the ⋯ menu, with columns made and taken), check 13 (*Remove columns* where no board is offered), UC-WRK-24: *Show as board* makes columns | a board view is added; columns are the list's own structure, added and removed on their own (§7.4) |
| UC-WRK-17: grouping a board by another field shows it | and a drop writes it |
| Posts need Knowledge (`module.Needs`) | Posts need the base's notes |
| Pages, a personal note and versions behind Knowledge | Notes with their history are base; the Wiki adds the rest |
| Approvals in the desk; dashboards in Goals; business calendars in the desk | Approvals an option of Workflows; Insight a product; working hours a base setting |
| A page, a board and time records are exported only while their module is on; notes and boards move only inside their hub; boards, objects and goals have no copy; objects no export | export, move, copy, trash and restore, history, search, references, files, the audit trail and access are base functions of every object; export works while a product is off (§7.3) |
| UX-1: one row per product that is switched on, one place in a hub | unchanged: one sidebar row per product a hub uses, the product's tool on the hub's level; a product's row under *Products* appears where a hub in reach uses it |
| API v1: an entry of type `TASK` has no parent; one of type `WORK_PACKAGE` has one | `type` keeps meaning the shape; a `TASK` entry may now have a parent and a `WORK_PACKAGE` entry may stand without one — a semantic widening for an integration that assumed "a task is a root" (O-15, §10.2) |

---

## 8. What Hubtask says it is

**The sentence.** Proposed for the README, the repository description, the website and the
documents:

> **Hubtask is the work suite that is genuinely yours.** It starts as a list and a note. Add what
> you need, where you need it — boards, plans, a wiki, a service desk — in one product, for one
> person, a household, a team, or a provider running it for thousands.

**The model in one line**, where the five levels stood:

> Hubs and collections hold your things. Inside them, work breaks down into as many levels as it
> needs — one for a shopping list, three out of the box, your own names for an initiative, an epic
> and a story.

**The inventory.** 84 places outside the archive carry the old claim; the full list with file and
line is the first study of 2026-11-21, kept beside this file at the build's start:

| Area | Places | What changes |
|---|---|---|
| GitHub | description, topic `task-management` | the sentence; topics `work-management`, `project-management` |
| Root | `README.md:3, 7-8, 65-66`; `AGENTS.md:8` | sentence, model line; "new levels are configuration" becomes true |
| Vision | `docs/vision/vision.md:10-13` | the model line — **the owner's file** |
| Architecture | `arc42.md:37-38, 51, 78, 193, 631-637`; `domain-model.md` §1, §2, §3.4; `user-experience.md:47` | goal, hierarchy row, quality goal, the generalisation row, glossary, the model |
| Design | `docs/design/voice-and-tone.md:72`; `docs/design/design-system.md` §4 Wave 2 (`Breadcrumb`) | "any of five levels"; the breadcrumb's collapse rule |
| Use cases | UC-FLW-01:31, 51; UC-TIM-01:18 | §9 |
| ADRs | 0006, 0027, 0028, 0030, 0015 | a new ADR supersedes 0006's level list; the old ones stay as history |
| Website | home (title, description, hero, the *5* figure, "Five levels, one shape", the five cards), footer, product page, `Levels.svelte` | rewritten around "a list and a note, then what you need, where you need it"; the chips become the three ladders |
| Web app | `package.json`, `README.md`, `AGENTS.md`, `main.ts`, `Embed.go` | "the to-do application" → "the web app" |
| Contract | `api/openapi.yaml:10` summary; three event descriptions | the sentence |
| Deployment | `k8s/Chart.yaml:3`; three issue forms | the sentence |
| AI prompts | 17 prompt files saying "a task manager" | new versions of the prompts, as the house rule for prompts requires |
| Locales | `entry_types.level_unknown` and 19 selects over the three names | the level's own name |

**The name.** *Hubtask* keeps "task" in it. Recommendation: **keep it**. The hub is the half of the
name that now carries the model; a rename touches the domain, the event namespace `de.hubtask.*`, the package and
application identifiers and the store listings, and it needs a trademark search no worker can do.
It is the owner's decision (§11 O-7) and nothing in this concept depends on it.

---

## 9. The use cases

New ones, in the form `docs/usecases/README.md` asks for, written in full on the branch. The checks
below are the ones the build proves by a test each.

**UC-WRK-47 — Break our work down in our own levels.** *Goal:* a team names the levels its work
has and works in them everywhere.
1. A workspace that changes nothing has task, work package and activity, and every entry made
   before stands where it stood.
2. Where Workflows' option *Own levels* is in use, a person with the right to shape adds a level
   with a name, an icon and a shape, above, between or below the existing ones — for the workspace
   with `STRUCTURE` at the workspace, for a hub with `STRUCTURE` at the hub. Where it is not in
   use, the level editor is not offered and a level is refused `module.option_off`; the system
   levels and the presets' ladders work.
3. A ladder with a ninth level, with a *Work* level under a *Part* level, or with children under a
   *Step* level is refused (`levels.ladder_too_long`, `levels.shape_order`), and the refusal names
   the rule.
4. An entry is created on a level only under a level its ladder allows, alone only where the level
   stands alone, under its own level only where it nests (`items.parent_type_invalid`,
   `items.parent_item_required`, `items.nesting_too_deep`); each refusal carries the level's key,
   and the web app names the level by its own name.
5. A hub or a collection chooses its ladder from a preset, a template or the workspace's levels;
   another hub's ladder does not change. A ladder names a level for its place: *task* reads "Story"
   in one collection and "Task" in the next.
6. Removing a level from a collection with entries shows first how many entries and children it
   reaches, then hides them or moves them to the level the person names; a move to a level that
   does not allow their children is refused (`levels.move_refuses_children`). Put back, hidden
   entries reappear.
7. A level's name appears in the list's group head, the filter chip, the refusal message, the
   history line and the CSV export; the API names it by its key.
8. Completing the last open child completes the parent twelve levels up where the collection rolls
   up, and a rule that reacts to the parent's completion runs.
9. An administrator locks the ladder for the workspace; an installation bounds how many levels a
   workspace may keep and how many a ladder may have, never above thirty and eight
   (`levels.bound`, `levels.workspace_full`).
10. Every door — web app, REST, MCP, `hubctl`, automation, import, the configuration document —
    creates, moves and reads entries on any level.
11. An entry moves to another level of the same shape and keeps its parent, children, type and
    history; a move to a level of another shape is refused (`items.level_shape_differs`).
12. A create that names no level lands on the first level the ladder allows under the parent for
    the shape sent, or without a parent on the ladder's first standalone level of that shape — an
    old client's `type=TASK` lands there; where none fits it is refused (`items.level_required`).
13. One level of a ladder stands in the columns; a second one, or one that is not of the shape
    *Work*, is refused (`structure.board_level_invalid`). Changing it previews; afterwards the old
    level's entries have no column and keep their completion and status, and the new level's
    entries stand in the column of their completion, or of their status under a workflow.
14. An entry on a level of the workspace's own is created and kept without a type; an entry on a
    system level without one has the system type, as today.
15. The keys `task`, `work_package` and `activity` and a key another level or entry type holds are
    refused for a new level; a new level is inserted at a position in the rank order; a system
    level moves only within the group of its shape.
16. Until no older binary can run, a level of the workspace's own, a *Work* level under a *Work*
    level and a standalone *Part* level are refused (`levels.release_incomplete`), the system
    levels and the presets work as before, and the level editor says so in a message at its top. A
    new installation has them from its first start; one that existed before this release has them
    with the following release.

**UC-WRK-48 — Give an entry a parent in another place.** *Goal:* an initiative holds the epics of
several teams.
1. An entry without a parent in its collection takes one parent in another collection or hub whose
   level ranks strictly higher in the workspace; no ladder is consulted. A second parent
   (`links.cardinality`), a loop (`links.cycle`) and a level not higher (`links.part_of_level`) are
   refused.
2. Who cannot see the parent reads "not available" and learns nothing else.
3. The parent shows its parts with their place, and its progress counts them; progress counts only
   the children and parts the reader may read, so two readers may read "5 of 8" and "3 of 5" on the
   same entry.
4. Trashing the parent keeps the part's parent, and the part reads it as trashed; restored, it
   reads as before. A hard delete of the parent clears the part's parent and leaves a history line
   on the part. Moving the parent to another collection or hub keeps it. A parent on a hidden level
   keeps it and reads with the hidden mark.
5. An entry with a parent in its collection is refused a parent in another place
   (`links.part_of_has_parent`); an entry with a parent in another place is refused a parent in its
   collection (`items.parent_has_part_of`).
6. An imported epic and its issues arrive as parent and children, not as two linked top-level
   entries.

**UC-WRK-49 — See our work by level and by parent.** *Goal:* a person looks at stories by epic,
epics by initiative, and the whole as a tree.
1. A view lists one chosen level, or everything as a tree.
2. A list and a board are grouped and laned by parent, by any level above, and by the parent in
   another place; the group's head is the parent with its progress.
3. The tree keeps the ancestors of the entries a filter finds, and can be grouped at the same time.
4. A card shows its parent and the count of its children done that the reader may read.
5. The timeline nests bars by level; a parent without dates spans its children.
6. The sprint backlog offers the board's level grouped by parent.
7. A view's columns show the sum of a number field and the earliest and latest date of what is
   below.
8. The shipped Scrum, scaled agile, portfolio and classic project templates each bring their
   ladder and the views of §6, and a hub made from one shows them without a setting touched. Where
   the levels of check 16 still wait for the next update, the gallery offers each template's
   previous version and says *The new version arrives with the next update*.

**UC-DOC-19 — Write a note without setting anything up.** *Goal:* a person writes something down
in a workspace that has switched nothing on.
1. In a new workspace the one button offers *Note* beside *Entry*; the note is written, found by
   search, trashed and restored.
2. A note lives in a hub beside its collections, or in the person's own notes where private hubs
   are allowed; where they are not, the person's own notes are not offered and nothing fails.
3. A note keeps its earlier versions, which its writer reads and restores, in a hub without the
   Wiki.
4. In a hub that does not use the Wiki, the navigation, the create menu, the hub's settings, the
   note's screen and the entry panel name no page tree, template, page comment or wiki —
   except the offer *Add a page below — adds the Wiki*, shown only to a person who may shape the
   hub.
5. Switching the Wiki on gives every note of the hub its options where it stands; switching it off
   keeps every page readable as a note and loses nothing.
6. A line of a note becomes an entry; *Make an entry from a note* creates an entry with the note's
   title and text and keeps the note; *Write a note about an entry* creates a note whose first line
   points at the entry, which lists it among its backlinks; a captured line is filed as a note.
   Each leaves a reference both ways, and neither object turns into the other.
7. A hub's notes are read by whoever may read the hub and written by whoever may write its
   entries; a guest of one collection or one entry does not see them; a portal requester reads only
   help articles; offline a note is read, not written, and says so.

**UC-WRK-50 — Start with lists and notes, and add the products we need.** *Goal:* every hub has
lists and notes; a hub takes the products its work needs, each with the parts it wants, in any
order, and loses nothing by leaving one out.
1. A new workspace holds one hub, one list without columns, four labels and one note, and no
   product is in use.
2. Every layout is added to any collection from the view bar, for the person or, with the right to
   shape, for everyone; a plain list gets a board beside it and keeps no columns. A collection that
   stored exactly the old *List* or *Tasks* views offers every layout after the upgrade and opens
   as before; any other stored value is unchanged.
3. A board groups by done, person, due date, label, type, a choice field or the parent. A drop
   completes or reopens, assigns, adds the target's label and removes the source group's, sets
   today, the week's last working day or no date, sets a choice, or re-parents — each through the
   entry's own operation; *Overdue*, *Later* and every group that cannot be written refuse a drop
   (`board.drop_not_writable`) and say why.
4. Columns are added to a collection and taken away again; the list and every other view stay.
5. A hub adds Posts and nothing else, and the posts are written, published, read, confirmed and
   answered.
6. A hub adds a product from *＋ Add* and gets the workspace's standard set of its options; it adds
   or leaves out each option in *Settings → Products*; an option or product that needs another
   adds that one and says so first — the Service desk's tile says "Also adds Workflows" —, and the
   needed one is not taken away while used (`module.needed`).
7. A collection leaves out an option marked *collection* that its hub uses, and never uses one its
   hub does not (`module.option_not_in_hub`).
8. Switching a product or option off hides what it held and deletes nothing, and asks first with
   *Hide <option>* where people use it; switched on again, all of it is there.
9. The installation, a plan and the workspace allow or lock each product and each option; what is
   not allowed is not offered in a hub and is refused through every door (`module.option_off`);
   the administration names the level that decided it, and the lock holds through every door, a
   template, a bundle, an embed and an import.
10. The workspace's administrator changes a product's standard set in the block *Standard set for
    new hubs* and saves it; the *Allowed* switches above it act at once. A hub switching the
    product on afterwards gets the changed set; no hub using it changes.
11. A person without the right to shape a place sees, for it, no *＋ Add*, no switch in *Settings
    → Products*, no *For everyone* under the view bar's ＋ and no *Customise*, and no product or
    option greyed.
12. A bundle added to an existing hub lists what it adds, adds only what is missing and overwrites
    nothing; afterwards *Settings → Products* names the bundle each product came from.
13. A hub or a workspace that had a module on before this release works afterwards as before: every
    option of that product is on — *Help articles* only where the desk is on —, except that agents
    keep deciding by their policy, as *Every act approved* is available there and not on; the
    screens of the inventory of stage S0 (§13) keep every control; a hub that used Goals also uses
    Insight.
14. No shipped bundle switches on a product or option it does not use.
15. Approvals work in a hub without the Service desk; dashboards in a hub without Goals.
16. A collection that stops running its workflow is shown the way back to columns first; one that leaves out *Types and forms* keeps every entry's type, marked hidden,
    and gives new entries the system type; where its types carry a portal channel and the desk is
    on, leaving out *Types and forms* is refused (`module.needed`).
17. *Sharing outside*, *Drafts*, *Public forms* and *Public roadmaps* are the settings
    `knowledge.public_links`, `knowledge.drafts`, `servicedesk.public_forms` and
    `goals.public_roadmaps`, and *Verification* is an option of its own; a value stored before this
    release is in force afterwards, and a hub that held *Drafts and verification* holds both.
18. *Administration → Products* and *Settings → Products* show Lists and Notes first, *Always on*,
    without a switch, and the ＋ Add sheet does not list them. A note and a board are exported,
    copied and moved to another hub after a pre-check that names what would change; an object is
    exported and copied, a goal copied; an export of notes, boards, objects and time records works
    while their product is off, within the reader's rights.

**Existing use cases this concept changes** — each is the owner's decision, made by the word that
releases the concept (`AGENTS.md`, concept mode):

| Use case | What changes |
|---|---|
| UC-WRK-03 break a task down | "three levels" → the place's ladder |
| UC-WRK-05 board, checks 11 and 13 and *Where it ends* | "tasks only" → the board's level; *Show as board* adds a view; columns are added and removed on their own (§7.10) |
| UC-WRK-23, UC-WRK-24 levels of a collection | the presets are ladders; a collection adds levels to its ladder |
| UC-FLW-01 line 51, *Where it ends* | "no new level is created by a type" stays true; "the existing five levels" goes |
| UC-PLN-06 sprint backlog | the board's level, not the top level |
| UC-GOL-03 roadmap | a chosen level, not "entries without a parent" |
| UC-DOC-07 personal notes | the personal space without Knowledge; the daily note stays with it |
| UC-INS-21 | the Goal and checks 2–14 say *product*; *Where it ends*: a product has options, and an option marked *collection* reaches a collection (§7.10) |
| UC-SVC-08 … 10 approvals | an option of Workflows, no longer of the desk |
| UC-GOL-04 dashboards | the product Insight |
| UC-DOC-06, 07, 17, 18 | versions and personal notes are base; Posts need no Wiki |
| UC-CNV-05, UC-CNV-09 | sessions with votes and a timer, and comments on a whiteboard, are the Whiteboards' options *Sessions* (○) and *Comments* (●) |
| UC-GOL-03 check 15 | public roadmaps are the Goals' option *Public roadmaps* (○), the flag `goals.public_roadmaps` |
| UC-WRK-17, UC-WRK-23 check 4 | every view can be added; a drop on a group writes the field (§7.4) |

The seed's one note is proven by UC-WRK-50 check 1. UC-WRK-31 check 1 — no columns under the
default structure, `Provision_test.go:576` — is already true and stays.

---

## 10. What changes in the contract, the data and the code — and why it holds

This section says what changes and why it holds. The specification holds the detail, read at
`8212b2061`: [`specification/data.md`](./specification/data.md) the tables, the DDL, the migrations
in order and the backfills; [`specification/contract.md`](./specification/contract.md) every
operation, the problem codes (§14), compatibility (§15) and sync (§16);
[`specification/application.md`](./specification/application.md) the domain types, the use cases,
the options and the gate; [`specification/security-performance.md`](./specification/security-performance.md)
authorisation, leakage and the budgets. Where this section and the specification differ, the
specification is right and this section is corrected.

### 10.1 Data, each step safe for a rolling update (rule 12)

Every step is an expand step; nothing is dropped that an old binary reads. The highest migration on
`main` is 0450 (2026-11-25); the build numbers its own from the next free one.

| Change | Why it is safe |
|---|---|
| a table `level` (workspace, optional hub, key, names, icon, shape, rank), with row security as `entry_type` | a new table |
| `work_item.level`, nullable, no inline constraint | a nullable column is a catalogue change (`versioning-release.md` §4) |
| the CHECK "a root is a task" dropped, found by its definition; "a column only on a task" stays | dropping widens: no row an old binary writes breaks it |
| `work_item.part_of_id`, nullable, a reference to the parent `ON DELETE SET NULL` and a CHECK "a tree parent or a parent in another place, never both", each added `NOT VALID` and validated in a file of its own | the pattern of migrations 0432/0433; setting one waits for the release gate (§4.3) |
| `entry_type.level_key`, nullable, its reference validated apart; `entry_type.level` keeps the shape | an old binary reads `level` as today |
| indexes for the board's level and the levels' reads, built concurrently | `CREATE INDEX CONCURRENTLY` |
| backfills: `module.insight` where `module.goals` is stored; each option `ON` where its module is stored on — *Help articles* only where the desk is on, *Every act approved* `AVAILABLE` at the workspace instead (*Agents* below); the four flags untouched; the views of exactly the old *List* and *Tasks* rewritten in the four places they are stored | new keys in the settings tables; idempotent; on tables with forced row security a transactional backfill takes migration 0444's safeguard, a batched one 0235's |
| a new installation: its first migration run sets `schema_compatibility_floor()` to its newest migration | no older binary can exist on an empty database; the release gate of §4.2 is open from the start |
| following release: `schema_compatibility_floor()` raised to the first migration of this release, after this release's backfills run again | the release gate of §4.2; what an older binary wrote during the rollout is carried over |
| none: progress, options as columns, `item_type`, `work_item.type`, the capability profile rows | progress is computed at read; options are settings |

**Agents.** Writing *Every act approved* `ON` for existing hubs would hold acts that a workspace's
agent policy lets run or notify today. So the backfill writes it `AVAILABLE` at each workspace that
uses Agents in the workspace or in a hub — allowed, not in the standard set —, and at the plan and
the installation where they store Agents on; it writes nothing at a hub. Each hub then works as
before: the agent's policy decides. A workspace's administrator adds the option to the standard
set with one checkbox, and a hub switches it on. A workspace without a stored value — every new
one — has it in Hubtask's standard set, so its hubs get it with Agents.

**Sync** (`offline-sync.md` §4; an additive change of the sync protocol). The `level` rows are a
new change-record entity `level`, filed as entry types are; a hub's own levels are filed under the
hub. `work_item.level` and `work_item.part_of_id` are fields of the entry's record — the parent's
id only on a device whose person may read the parent; neither is set by a push, and both change
online only. Option switches travel in the existing `setting` record,
which gains the options beside each module (ADR-0108). **Insight has no offline-copy rule of its
own**: dashboards leave the Goals case of the copy and are read online, as today; Goals alone still
narrows the copy. A client that does not know `level` ignores it and reads the entry's shape as
today.

### 10.2 Contract (`api/openapi.yaml` first, rule 11)

Nothing is renamed or removed; no required request member is added. Added: `Level` and `/levels`;
`level` on an entry, on a view and in the query language (`level:epic`), groupable; `parent`,
`labels`, the due date's groups, the `SELECT` and `MULTI_SELECT` fields and `ancestor.<level>`
groupable, at most 200 groups an answer with a cursor for more (§5, §7.4); the parent in another
place on an entry's read and the operations `setEntryPartOf`, `clearEntryPartOf`, `listEntryParts`;
**progress as a new member** `progress`, computed at read, beside the existing `counts`, which stays
as it is (§4.4); the operation `changeEntryLevel` (§4.2); `dropItemOnGroup` (§7.4); `addColumns`
and `removeColumns`, with `switchBoard` kept and deprecated; the base functions' new operations
(§7.3): `exportCis`, `movePageToHub`, `moveWhiteboardToHub` with their previews, `copyWhiteboard`,
`copyCi`, `copyGoal`. `EntryType.level` keeps its values `TASK`, `WORK_PACKAGE`, `ACTIVITY` — the
shape — and a new `level_key` names the level. `ItemType` stays and is described as the shape.

**The structure setting keeps its old members (C-3).** `levels`, `fields` and `entry_types` stay
keyed by the three shapes and are filled from the place's system levels, so a workspace that
changed nothing reads exactly today's answer. The full ladder is a new member `ladder[]` (per level:
key, shape, name, children, standalone, nests, board, fields, entry types). A write with the old
members is accepted while the place's ladder holds only system levels; once it holds levels of the
workspace's own, it is refused `structure.ladder_required`.

**A refusal carries the level's key, never its name**: a level's name is a person's content
(`StructureSettings.go:150-152`, rule 10). The web app resolves the key to the name through the
levels and the ladder in force and puts the name into the message; MCP and `hubctl` show the key.

**What an API client observes (O-15).** `type` keeps meaning the shape. An entry of shape `TASK`
may now have a parent, and an entry of shape `WORK_PACKAGE` may stand without one — a semantic
widening for an integration that assumed "a task is a root". A create without `level` takes the
default of §4.2, so an old client's `type=TASK` keeps working. The structure setting's old members
keep their meaning (C-3). Some refusals change for the same request: notes are no longer refused
`module.off`, approvals answer `module.option_off`, dashboards `module.off {INSIGHT}`, an entry
created with a type of the workspace's own answers `module.option_off` where *Types and forms* is
out of use — a system type never, and the option is written on wherever entry types are configured
today —, and exports are no longer refused while their product is off. `switchBoard`, kept and
deprecated, no longer sets a layout. The web app is embedded and ships with the
server (ADR-0028), so it never meets an older server. Each is named in the release notes
(`versioning-release.md` §3).

For the products: `Module` gains `INSIGHT`; `ModuleOption` and `/tenant/modules/{module}/options`
read and switch options — at the installation, a plan and the workspace with `ON`, `AVAILABLE`,
`OFF` and the hold `LOCK`; at a hub and a collection with `ON`, `OFF` and `INHERIT` (§7.6);
`hub_ids` as a module's switch has it. The standard set is saved by its own operation,
`setModuleStandardSet`, and `previewModuleOptionReach` says what *Hide <option>* hides. A module's
read lists its options with their state, source and lock; the configuration document's `modules`
block and a template's take options.

**Refusal codes.** Every code with its status and its English and German message is in
[`specification/contract.md`](./specification/contract.md) §14. The new ones the use cases of §9
name: `levels.ladder_too_long`, `levels.workspace_full`, `levels.bound`, `levels.shape_order`,
`levels.key_reserved`, `levels.key_taken`, `levels.release_incomplete`,
`levels.move_refuses_children`, `levels.in_ladder`, `levels.in_use`, `items.nesting_too_deep`,
`items.level_shape_differs`, `items.level_required`, `structure.board_level_invalid`,
`structure.ladder_required`, `links.part_of_level`, `links.part_of_has_parent`,
`links.part_of_same_collection`, `items.parent_has_part_of`, `module.option_off`,
`module.option_not_in_hub`, `board.drop_not_writable`; kept: `items.depth_exceeded`,
`items.parent_type_invalid`, `items.parent_item_required`, `links.cardinality`, `links.cycle`,
`module.needed`.

### 10.3 Code, by the places the inventory found

[`specification/application.md`](./specification/application.md) §0–§6 names every place with its
file and line. In short:

| Place | Becomes |
|---|---|
| `Hierarchy.Place` / `Move` / `IsRoot` and the six copies of `hierarchy()` | one hierarchy factory per collection; the ladder's `children`, `standalone`, `nests`; the real depth |
| the roll-up of completion | each completion caused by the first event, depth + 1 (§4.4) |
| progress | computed at read over the readable children and parts, as `goal/Progress.go` does |
| the board, figures, the intake doors (mail, portal, voice, chat bot, alerts), samples, importers, sprint backlog, roadmap | the board's level, the ladder's levels, a chosen level instead of "a top-level task" or "the roots" |
| views (`Field.go`, `Compiler.go`) | §5, §7.4; the level key bound as a parameter (rule 9) |
| the web app's three names (`TYPE_LEVELS`, `rootTypes`, the selects) | levels from the server; a parent's title as a lane's name |
| knowledge: one `descriptor()` gate | the base note's use cases ungated; the Wiki's core and options gated; the page finder drops its Knowledge requirement |
| modules | eleven products; `Descriptor.Option` beside `Descriptor.Module`, one gate in the use-case registry (rule 2), judging sprints, releases and dashboards at their hub; `Needs` per product and option |
| approvals, dashboards, working hours | `module.workflows.approvals`; `module.insight`; business calendars ungated, written with `STRUCTURE` at the workspace or the hub |
| exports | `ExportPage`, `ExportWhiteboard`, `ExportTimeRecords` and the new `ExportCis` carry no module (P-03) |
| the file import | it writes through the restore's applier, which passes no gate; its converters produce ladder-valid rows through the hierarchy factory and leave out what the place does not use, naming it in the report; `known-traps.md` records the applier until a gate holds it |
| the realtime door; alert intake | both gain the module check they lack today (findings fixed on the branch) |
| the seed | one note more |

### 10.4 The proof

| The concept needs | Verdict | Evidence |
|---|---|---|
| levels without rewriting the largest table | holds | the enum and the column stay; one nullable column and one dropped CHECK |
| placement by configuration | holds with the change of §10.3 | `Hierarchy` is data-driven; the depth budget and the CHECK are the two blockers and both are named |
| a workspace that changes nothing is unchanged | holds | system levels have no row; an entry without a level stands on its shape's level |
| roll-up at any depth | holds with change | the walk is type-free; the causation limit of five is the one blocker |
| deep trees in the clients and the sync | holds | no parent-before-child order is assumed; walk guards at 16; path unbounded |
| a stored column for the board's level | holds within L-6 | `bucket_id` stays on *Work* entries; the type and root guards move to the level |
| a workflow on any level | holds today | `StateModeOf` answers WORKFLOW for any level |
| a sprint holding non-root entries | holds today | `AddSprintEntries` has no root check |
| a parent across collections | holds with change | a new nullable column holds one parent by construction; loops are walked under a row lock; permissions and "not available" exist for links and are reused; a link type would need a table rewrite (§1.1) |
| grouping by parent | holds with change | the groupable flag, the group key and the lane names are the three places |
| a board beside a plain list | holds with change | the board already draws any groupable field and a saved view any layout; the preset's `views` and the drop are the two places |
| posts without pages | holds with change | a post needs one page row and two page operations, which the base note opens; the tree already excludes posts |
| options per collection | holds with change | the settings catalogue has the collection level and the gate already resolves a collection's hub; `module.hub_only` is a decision and stays for products |
| existing hubs unchanged | holds | every option of a module that is on is written `ON` by a backfill, *Every act approved* `AVAILABLE` so agents keep their policy; Insight is backfilled where Goals is set |
| a lock on every door | holds with change | the gate is the use-case registry's middleware, which REST, MCP, CalDAV, the sync push, automation, templates and the configuration document pass (`core/application/usecase/Registry.go:119-123`); the file import writes through the restore's applier and passes no gate, so its converters hold the ladder and the options (§10.3); the realtime door and alert intake gain the check they lack |
| notes without Knowledge | holds with change | one gate, a plain body write, one editor that already runs without live editing |
| the migration rules | holds | every step is an expand step in the house pattern; the highest migration is 0450; new writes an older binary cannot read wait for the floor (§4.2) |
| progress that reveals nothing | holds | computed at read for the reader, as a goal's progress is (`goal/Progress.go:20-21, 90`) |

What only the build proves, each by the test named: the twelve-deep completion (UC-WRK-47/8), the
unchanged workspace (UC-WRK-47/1, against a copy of today's fixtures), the board under two shapes
(UC-WRK-49/2), every door (UC-WRK-47/10), the offline replica with a four-level ladder.

### 10.5 The principles

| Principle | Held by |
|---|---|
| P-03 nothing is lost | L-8; switching the Wiki off keeps every page readable as a note; export works while a product is off |
| P-05 you do not see what you may not do | a level a ladder does not offer is not offered |
| P-06, P-07 one setting, the stricter wins | the ladder is the existing `levels` setting with its layers and locks |
| P-08 every door | UC-WRK-47 check 10 |
| P-10 the smallest first | D1 never reads *level*, *type*, *module*, *product* or *option* (§7.9; UC-DOC-19 check 4) |
| P-12 sentences for people | a refusal carries the level's key and the web app names the level by its own name |
| P-17 depth is switched on | §7: products and options on a base of lists and notes |
| P-18 one building block | one `Hierarchy`, one `Level`, read by every door |
| P-19 everything can be pointed at | a parent in another place is a reference with one answer for "out of reach"; progress counts only what the reader may read |

---

## 11. For the owner to decide

| # | Question | Recommendation |
|---|---|---|
| O-1 | Levels as named rows over three shapes, the enum untouched (§4.1)? | Yes — the only way that does not rewrite the largest table |
| O-2 | The bounds: eight levels, twelve deep? | Yes; the largest framework needs five, a deep breakdown structure six to eight |
| O-3 | A parent in another collection as a reference that does not take its parts along (§4.3)? | Yes |
| O-4 | One board level per collection (L-6)? | Yes; a second set of columns per collection is its own concept |
| O-5 | Notes in the base, the Wiki as their depth (§7.3)? | Yes |
| O-6 | The seed gains a note: the seed already opens as a list without columns (§1.4), and the concept adds one note to it (§7.9, UC-WRK-50 check 1)? | Yes |
| O-7 | The name: keep *Hubtask*? | Keep |
| O-8 | The sentence and the model line (§8), also in `docs/vision/vision.md`? | As proposed, or the owner's words |
| O-9 | The method elements beside the hierarchy (§6, last paragraph): in this build or a following one? | Following — they are six features of their own |
| O-10 | Notes writable offline? It changes the sync protocol. | A following concept; until then a note is read offline and written online, and says so |
| O-11 | A base of Lists and Notes, eleven products with options in a standard set, views free (§7.2–7.5), and P-17 reworded so (§7.10)? | Yes |
| O-12 | The catalogue of §7.5 — the products, their options, the standard set, and the three moves (approvals, Insight, Posts without the Wiki)? | As proposed; it is cheap to change before the build, expensive after |
| O-13 | *Allowed* per installation, plan, workspace; *in use* per hub, and per collection for the options marked so (§7.6)? | Yes |
| O-14 | A note's history in the base, not an option (§7.3)? | Yes — a note that loses its versions breaks P-03 |
| O-15 | API v1: `type` keeps meaning the shape, so an entry of type `TASK` may now have a parent and one of type `WORK_PACKAGE` may stand without one — a change to what an API client observes (§10.2, §7.10)? The structure setting stays compatible (C-3): its members keyed by the three shapes keep their meaning, filled from the system levels, and the full ladder is a new member `ladder[]`; a write with the old members is refused `structure.ladder_required` only once a place's ladder holds levels of the workspace's own. | Yes, named in the release notes with C-3 beside it; nothing is renamed or removed, and a create without a level keeps working (§4.2) |
| O-16 | The catalogue with base products, core and options as in §7.5 (feedback of 2026-11-25): Lists and Notes shown *Always on*; a core per product that is never an option; the base functions of every object, export working while a product is off; *Comments* an option of the Wiki and of Whiteboards, *Sessions* of Whiteboards; *Plan import and export* dissolved into Planning's core and the base; *Public roadmaps* a new option of Goals; existing hubs keep every option on, agents their policy (§10.1)? | As proposed; it answers the feedback point by point and changes no rule beyond §7.10 |

Progress needs no decision of its own: it is computed for the reader, as a goal's progress is
(§4.4).

## 12. Where it ends

* A level is not a place: it carries no access of its own.
* One parent per entry; anything else is a link.
* A collection has one set of columns and one level in them.
* A note and an entry point at each other; neither turns into the other.
* A parent in another *workspace* does not exist (P-01).
* Custom fields keep applying by shape; an entry type's form says which of them its level shows.
* No template claims compliance with a standard.

## 13. The build, on the owner's word

One branch, one pull request at the end, a local demo first, one worker at a time, a reviewer who
is not the builder comparing each screen with `mockups.html`.

**The preparation the owner asked for.** Before a line is built, the system is analysed wherever
this concept reaches it, to the level of the architecture documentation: the data with its DDL,
locks and backfills; the contract and every door; the domain and the application layer; security
and performance; the clients screen by screen. Nothing is left out: every statement about today's
code names its file and line, and what could not be read names the stage that reads it. The
result is [`specification/`](./specification/README.md), read at `8212b2061`. Its corrections to
this concept are written in here (its README §3); its traceability (its README §7) follows every
section of this concept, every check of §9, every changed use case and every decision of
2026-11-25 to the stage that delivers it and the test that proves it.

**The cut** is [`specification/build.md`](./specification/build.md): fifteen stages, each with its
scope, the concept sections it carries, its checks, tests and walks, its checkpoint and what it
depends on.

| Stage | What it builds |
|---|---|
| S0 | the inventory, the "before" pictures, the 84 wording places recounted, the use cases of §9 written in full, the design brief of §15, the open items it resolves |
| S1 | the server for levels and hierarchy — levels, ladders, the parent in another place, progress on an entry, the release gate — with the option gate first; its contract, migrations, domain, doors, sync and tests |
| S2 | the server for views and grouping — the query language, group heads, sums and dates, the writing drop, columns, the views rewrite — with progress and grouping measured on the largest board |
| S3 | the server for products and options — the catalogue, the option operations, the three moves, bundles, the options backfill |
| S4 | the server for the base — notes, working hours, the functions of every object, the import's path |
| S5 | the design-system foundation: the level chip, the parent chip, the group head with progress, the tree row at depth, the breadcrumb beyond five |
| S6 – S10 | the families: structure; views; parents across places; products and options; the base and the start |
| S11 | the templates as bundles |
| S12 | the words of §8, the subject documents, the one new ADR |
| S13 | a coherence pass over every screen |
| S14 | the presentation: a filled workspace per ladder and an empty one, run locally for the owner |

The server capabilities come before the design-system foundation, against the usual order of a
concept with screens, and they are cut by area, each with its own contract, migrations, doors,
sync and tests: the measurement of progress and grouping in S2 decides what a group head and a card
receive, so a component built first would be built against a shape the measurement may change
(`build.md` §2). The one new ADR records levels over three shapes, superseding ADR-0006's level
list, and products with options, extending ADR-0109; it is named to the owner, and its rules land in
`domain-model.md` §2 in the same pull request.

## 14. The cut checklist (`docs/backlog/README.md`)

| Item | State |
|---|---|
| 1 What it delivers | the use cases of §9, drafted; written in full with D1–D7 on the branch |
| 2 Principles | §10.5 |
| 3 The matrix | doors in UC-WRK-47 check 10; account kinds and states are unchanged by this concept; a guest of one collection or entry and a portal requester read a parent in another place as "not available" (UC-WRK-48 check 2) and do not read a hub's notes (§7.3, UC-DOC-19 check 7) |
| 4 The premise | §1, §7.1 and §10, every row read in the code at `3ad30f7a9`, and read again at `8212b2061` by the specification, whose corrections are written in (`specification/README.md` §3) |
| 5 Decisions | §11, sixteen for the owner, O-1 to O-16 |
| 6 The rules | `domain-model.md` §1, §2, §3.4, §3.5a, §3.8; `user-experience.md` §3; `configuration.md` §9; one new ADR, named to the owner |
| 7 Findings | Found here and fixed on the branch: the contradiction of §1.1; the page finder requiring Knowledge, which notes no longer need — it drops that requirement and keeps its reader check per hub, and its test proves the requirement gone; `classic_project` without the shared record type `raid_item` that `configuration.md:331` names (only `client_project` and `hybrid_project` carry it); the realtime door opening a whiteboard's live document without a module check; monitoring alerts reaching Assets without one; sprint, release and dashboard operations judged at the workspace instead of their place; `db/schema.sql` without `wi_due_open_idx`; the data catalogue without rows for `entry_type`, `link_type` and `level` (`specification/application.md` §6). Open `finding` issues on 2026-11-23: 38 in all. Near this area: #1811 *The tabs of a view bar cannot be dragged into order* — not this area, the bar's order is untouched; #1796 *A page opened while offline cannot be edited* — taken in as O-10, a following concept, and stays open; #1810 *A move of a page, a whiteboard or a collection made offline is refused rather than kept* — not this area; #1819 *A restore by another client leaves a page's live document stale* — not this area; #1897 *A device's copy keeps a hub's pages, boards and board comments after access to the hub is revoked* — not this area: the base's notes are the same pages and change nothing about the copy; #1910 *The board's template gallery is a choice drawn as TemplateCards* — not this area, the whiteboard's gallery; #1908 *The tour walk at 390x844 sees a step count repeat* — not this area, the tour is inventoried in stage S0 but its count is its own finding; #1812 *UC-WRK-06 checks 1-3 are cited by no test* — not this area; #1898 *The rail's peek opens under the pointer* — not this area; #1861 *The entry view crashes after a title confirmed with Enter and a switch to a collection* — not this area |
| 9 The standing rules | rules 1, 8, 10, 11, 12 are met by §10; rule 2 — the ladder and the option gate sit in the application layer's use-case registry, no adapter decides either; rule 3 — every write runs in the tenant's transaction wrapper and none crosses a hub: a parent in another place is one column of the child's row, filed for devices with the child's record, and progress writes nothing; rule 9 — `level:` and `ancestor.<level>` take a level key checked against the workspace's levels and bound as a parameter, never spliced (`api-guidelines.md` §3.1: "no byte that arrived in a request ever becomes SQL text"); rule 13 by the German ladder being a template's content, not an identifier |
| 10 A look before the build | `mockups.html` |

## 15. The design brief

The brief of `.agents/skills/design-brief/SKILL.md`: the Definition of Ready
(`engineering-guidelines.md` §2) answered for this concept. It goes into the draft pull request's
description in stage S0 (§13).

**1. What changes for a person.** The checks of §9 make true: UC-WRK-47 checks 1–16, UC-WRK-48
checks 1–6, UC-WRK-49 checks 1–8, UC-DOC-19 checks 1–7, UC-WRK-50 checks 1–18. They alter the
existing use cases of the table at the end of §9, each named there.

**2. The impact map** — the seventeen points of `engineering-guidelines.md` §2. Each point is
answered here in short; the specification holds the detail: the tables, migrations and row
security in `specification/data.md`, the operations, events, codes, compatibility and sync in
`specification/contract.md`, the use cases, permissions and audit in
`specification/application.md`, the threats and budgets in
`specification/security-performance.md`, the screens in `specification/clients.md`.

1. *Bounded context and aggregate* — touched: Work Management (`WorkItem`, the new entity `Level`,
   the ladder in the structure setting, the parent in another place `work_item.part_of_id`); the
   settings catalogue (options); the base functions of every object (exports, moves, copies);
   Knowledge (the base note's gate); Configuration (bundles as templates).
2. *Use cases and checks* — touched: the five use cases of §9 and the changed ones; operations
   from `domain-model.md` §5 plus the new `ChangeEntryLevel`, the level operations, which follow
   the entry types', `SetEntryPartOf`, `DropItemOnGroup` and the base functions' new operations.
3. *API impact* — touched: §10.2; nothing renamed or removed; the semantic widening of `type` is
   O-15, the structure setting stays compatible (C-3), and the new ADR records both.
4. *Domain events* — touched: the entry's events gain `level`, additive and compatible. A level is
   configuration: audited and recorded as an entry type is (`workflow/EntryTypes.go:43-45, 430`),
   with no event of its own; so is an option's switch, as a module's is today.
5. *Permissions* — touched: levels with `STRUCTURE` at the workspace or the hub, under *Own
   levels* (§4.1); options as modules today; notes with READ and WRITE_ITEMS on the hub (§7.3);
   a parent in another place with the right to change the child and to see the parent (§4.3);
   business calendars written with `STRUCTURE` (§7.3); a drop asks READ and leaves the write's
   right to the operation it hands to (§7.4).
6. *Message codes* — touched: the codes of §10.2, each in en and de (`specification/contract.md`
   §14); a refusal carries the level's key, and the web app shows its name — never prose in the
   backend (rule 8), never the name as a parameter (rule 10).
7. *`tenant_id` path and RLS* — touched: the table `level` carries `tenant_id` and the policy of
   `entry_type`; every other change is a column or a setting row under existing policies.
8. *Automation* — touched: `ChangeEntryLevel` is an action, `level` a condition of a trigger on an
   entry; a roll-up completion is a trigger counted from depth +1 (§4.4).
9. *Migration and expand/contract* — touched: §10.1, every step an expand step; the floor raised
   in the following release (§4.2).
10. *Testable acceptance criteria* — touched: every check of §9 names its refusal code or its
    bounded list of the screens it looks at.
11. *Security assessment* — touched: the level key in the query language is T-06's surface
    (`security.md`), held by binding it as a parameter (rule 9); a parent in another place and
    progress are the existence-leak surface, held by "not available" and by counting only what the
    reader may read (P-19); the option gate is one middleware (rule 2).
12. *Failure behaviour* — not touched: no new dependency; the only one is PostgreSQL, whose
    failure is the first row of `observability-reliability.md` §7. Progress computed at read adds
    reads to every list and board, not a dependency; its cost is the second unknown below.
13. *Data protection* — touched lightly: a level's name is a person's content, as a ladder's name
    is today (`StructureSettings.go:150-152`) — never logged, hashed in the audit trail (rule 10);
    no new personal data.
14. *Audit obligation* — touched: a level's create, change and removal, an option's switch, a
    standard set saved, a re-levelling, an export of objects, a copy and a move to another hub are
    audited, as entry types and module switches are.
15. *Sync impact* — touched: the new entity `level`, the entry's fields `level` and
    `part_of_id`, the options in the `setting` record (§10.1, *Sync*; ADR-0108); an additive change
    of the sync protocol; a note stays read-only offline (O-10); Insight has no offline-copy rule
    of its own.
16. *Client availability* — touched: the level editor and *Administration → Products* are
    administration screens, as entry types and modules are; no restriction beyond `arc42.md`
    §8.19.
17. *No other product's name* — touched only by the research files beside this concept, which
    name the products they studied as their sources; the concept, its codes, its screens and the
    build name none.

**3. The precedents.** The nearest code for each part:

| Part | Precedent |
|---|---|
| a nullable column and its reference, validated apart | migrations 0432/0433 |
| a system level without a row until it is changed | the system entry type, `EntryType.go:53` |
| an option on at a hub without converting what the hub has | `keepHubs`, `setting/Modules.go:373-405` |
| option switches reaching other devices | the `setting` change record, ADR-0108 |
| progress that reveals nothing | `goal/Progress.go:20-21, 26, 90` |
| a product that needs another | `module.Needs`, `Module.go:99-110` |
| a key in the query language bound as a parameter | `custom_fields.<key>`, `api-guidelines.md` §3 |
| a bundle's provenance | `config_hub_template_use`, `configuration.md` §8 |
| placing entries in columns when the board changes | `SwitchBoard.go:164-168`, `PlaceUnplaced`, `PlaceByStatus` |

**4. One alternative per big choice.**

| Choice | Alternative | Why not |
|---|---|---|
| levels over three shapes (§4.1) | extending the enum `item_type` | a rewrite of the largest table under an exclusive lock, and one set of levels for every workspace |
| named levels | a free tree without levels | no view can then address "epics", and no ladder can say what stands under what |
| a parent in another place (§4.3) | a tree parent across collections | breaks I-W3 and asks the right at one collection for an entry placed under another (`CreateWorkItem.go:793-795`) |
| the parent in another place as a column (§4.3) | a link of a seventh system type | the link's system type is a generated column over six keys; a seventh rewrites the table (§1.1) |
| progress computed at read (§4.4) | progress stored with the entry | one stored count cannot differ per reader, so it either counts what the reader may not see or is wrong for someone |
| products with options (§7.2) | about forty loose parts | rejected by the owner on 2026-11-23: every hub becomes a puzzle |
| products with options | the ten modules as they are | every hub takes parts it does not want (`research/personas-2026-11.md`) |
| no act that takes a bundle off (§7.8) | taking a bundle off as one act | it would have to tell what the bundle added from what the hub added later, which no record holds |

**5. What is unknown, and how each is resolved before it is built on.** One thing is left; the
merged settings were settled by keeping their kind (§7.5, *Keys*).

* *The cost of progress computed at read on a large board* (§4.4). Every group head and card
  counts readable children. Resolved in stage S2 by measuring a board of the largest collection the
  installation allows against SLO-2 (`observability-reliability.md:31`, P95 under 200 ms), before
  the views of stage S7 draw it; a count that does not fit
  is read in one batched query per page of the board, as `readableEntries` reads a goal's.

**6. The order of the build.** §13 and `specification/build.md`: the inventory; the server by area —
levels and hierarchy, views and grouping, products and options, the base; the design-system
foundation; structure; views; parents across
places; products and options; the base and the start; templates; words; the coherence pass; the
presentation.
