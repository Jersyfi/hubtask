# User experience — the direction

The binding direction for how Hubtask feels to use: where every product lives, how a newcomer
starts, the patterns every product shares, one main screen per product, the administration, and
motion. The owner walked the suite on 2026-10-31 and found it hard to use, hard to find things in
and hard to understand per product; the owner's bar is in
[`backlog/suite/accepted.md`](../backlog/suite/accepted.md), "The owner's word on the user
experience". The owner said the same day that this direction is not presented for approval but
built as planned, so the workers after it build against it and hold their screens to it.

**How it relates to the other documents.** [`design-system.md`](../design/design-system.md) keeps
the rules of the tokens, the components and the shell's mechanics; [`voice-and-tone.md`](../design/voice-and-tone.md)
the words. This document says what the product does with them. Where it changes a rule there,
it names the section, and that section is changed in the same pull request as the build step that
lands it (§11). Until then the rule there stays what is built, and this document is the target.
The concept's mockups (`docs/backlog/suite/configuration/ui.md` and the concept's prototype) stay
the binding look where this document does not draw a picture of its own.

**The mockups** are in [`user-experience/`](./user-experience/): [`shell.html`](./user-experience/shell.html)
(the column, a product home, a hub with its tab strip — superseded by the hub level of §2.4,
its hub scene redrawn by the navigation concept's step 5 — and the phone's bars),
[`first-start.html`](./user-experience/first-start.html) (the starter, Today for a newcomer, a
module switched on) and [`patterns.html`](./user-experience/patterns.html) (empty states, create
with a template, a plan in words, a refusal, a settings page, an import) and
[`administration.html`](./user-experience/administration.html) (the overview's first steps,
*Changes*, roles). The navigation's binding mockup is the concept's own,
[`backlog/navigation/mockup.html`](../backlog/navigation/mockup.html) (§2). These draw the generated token sheet
`packages/design-system/dist/tokens.css` and carry no colour, length or duration of their own
(rule 15), so they cannot drift from the tokens; open them from a checkout after `make tokens` or
`pnpm -r build`. They are pictures to build from, not screens: no data in them is real.

---

## 1. Principles

Each principle has a stable identifier a screen, a test or a review cites.

| # | Principle | What it means on a screen |
|---|---|---|
| UX-1 | **One home per product, one place in a hub** | Every product that is switched on has exactly one row under *Products* and one workspace-wide home showing it across the hubs; inside a hub it has one place on the hub's level of the sidebar — a tool, a collection's mark or the content tree — always in the same place, never a tab (§2.4, [ADR-0100](../adr/ADR-0100-a-hub-level-in-the-navigation-and-one-content-tree.md)). A product is never a page action, never in an overflow menu and never behind the avatar |
| UX-2 | **One anatomy** | A product home, a list, a detail, a create dialog, an empty state and a settings page look and behave the same in every product (§5). A person who learned one product has learned where things are in all of them |
| UX-3 | **Start from something that works** | The first start, a new hub and every product's first screen offer a template with sample content. Every hub has Lists and Notes, the base; a product is allowed per workspace and added per hub with the workspace's standard set of its options, and works from its shipped defaults (P-17). A blank form is never the only way in |
| UX-4 | **Disclose by need** | What is needed now is shown; advanced controls fold on the same page (A8 of `configuration/ui.md`), never on a second page. A newcomer meets few choices; nothing is taken away from the expert |
| UX-5 | **Always a next step** | Every empty state, refusal and failure says what happened in plain words and offers the one act that moves on, or names who can. No raw code, key, identifier or English fallback reaches a person |
| UX-6 | **Lively, calm, through tokens** | Things arrive, move and leave visibly — lists, panels, cards, figures — in the motion roles (§6). Figures are live where the reader looks. Motion stays short and honours reduced motion |
| UX-7 | **Never by colour alone** | Rule 3 of the design system, applied to every chart, bar and status (WCAG 1.4.1, 1.4.11) |
| UX-8 | **Freedom of use is kept** | Every default is a starting point the customer changes: templates are copied, never bound; a product's home is a door, not a cage; lists and notes stay whole for a household that adds no product (D1, P-03) |
| UX-9 | **One object, one shape** (WB-1) | Entry, ticket, inventory object, goal, release, agent and portfolio share one head (`ObjectHead`): key with the product's tile, type, title, and under it the action bar with the status, the next step, the person and the due date (§5.6) |
| UX-10 | **The product colour identifies, it means nothing** (WB-2) | A product has one colour, its sidebar row's (`product.<id>.surface`, `.ink` where it has an alias); it stands on its row and its card, in its home's head band, at the key, in its empty state and on widgets; never as a status, a button or a chart's series |
| UX-11 | **What matters first, the rest folded** (WB-3) | The main column is description, parts and conversation; everything else is in the property rail; an empty section is one line with ＋; at most two levels |
| UX-12 | **Lists are calm tables** (WB-4) | One region with hairlines, columns by the kind of collection, groups with counts and *+ Entry*, one act and ⋯ on hover; comfortable or compact, remembered on the device |
| UX-13 | **Figures on top, sentences instead of keys** (WB-5) | Every product home and head starts with its figures; trends are a chart in the fixed palette (`chart.categorical.1–7`) with a table beside it |
| UX-14 | **Never empty when there is something** (WB-6) | A product home does not open on an empty tab when the product has content; what is truly empty says so in a sentence, with a template as the main way and a side way |
| UX-15 | **Immediate and visible** (WB-7) | A change appears at once and arrives, moves and leaves in the motion roles (§6); an error stands in place, with undo where there is one |
| UX-16 | **Every device, the same functions** (WB-8) | Only the arrangement changes: a table becomes rows, a rail a sheet, columns strips, and the primary act floats above the bottom bar |

**The bar.** Hubtask is not a run-of-the-mill default interface. It is modern and lively (UX-6),
it is quickly understood, it uses the same patterns in every product so that a person recognises
them (UX-2), and its first start is easy: a newcomer is not asked to set everything up before a
product can be used (UX-3, UX-4). Every screen is judged by two walks on realistic demo data
(§3.6): a newcomer's and an administrator's.

---

## 2. The shell and navigation

The shell's mechanics — the app bar, `SideNav`, `NavDrawer`, `BottomBar`, the five widths — stay
[`design-system.md`](../design/design-system.md) §11. What changes is **what the list holds**.

### 2.1 Two levels between a fixed top and foot

The navigation concept *Kompass* ([`backlog/navigation/README.md`](../backlog/navigation/README.md),
mockup [`mockup.html`](../backlog/navigation/mockup.html), binding in its visual details) replaces
the five bands. `apps/webapp/src/lib/navigation.ts` stays the one list every width draws (§11.3
there); the sidebar has three regions:

| Region | Rows | Shown |
|---|---|---|
| Top, fixed: *For you* | *Today* (its count), *Inbox* (the jumble, its waiting count), *Waiting for your yes* (approvals, held agent acts and page reviews, with a count) | On both levels. *My notes* is no row here (UC-DOC-19 check 2). *Waiting for your yes* only where a module that produces approvals is on. *Search* is the palette's field (§11.4 there), not a row |
| Middle, scrolling: **the workspace level** | *Recent* (one row opening a flyout of the last 20 places, the device's), *Starred* (§2.9), *Products* (§2.2), *Hubs* (each with › to its level; ＋ creates one) | On *Today*, search, the inbox, a product home and a starred thing without a hub |
| Middle, scrolling: **the hub level** | the hub's head, *Overview* and its tools, *Collections*, *Contents* (§2.4) | On anything of a hub: the hub, a collection, a page, a board, a queue, a tool, and a detail screen the hub owns |
| Foot, fixed | *Administration* (only where the manifest's `workspace_permissions` carry `STRUCTURE` or `READ_CONFIGURATION`), *Archive*, *Trash* | On both levels, after a hairline |

**A detail screen stays in the level of the place that owns it.** An entry, a page, a whiteboard,
an object, a goal or a dashboard of a hub shows that hub's level, with the row it belongs to current (its
collection, itself in *Contents*, *Inventory*, *Goals*); a goal or a dashboard of the workspace (no
hub) shows the workspace level with its product current. The route names only the object, so the
screen names its place once it has read it (`page.locate`, `null` for the workspace); until then
the level it was opened from stays - it never falls back to the workspace in between, which would
tear the hub's level down and slide it in again on every step from one page or board to the next.

Only the middle changes between the levels; it slides in (`motion.reveal`, none under reduced
motion) and focus lands on *‹ All hubs*. *Hubs* shows the shared order by default (`order_key`),
or personally *Recently visited* or *A–Z*; 12 hubs, then *n more* with a filter. *Starred*,
*Products*, *Hubs*, *Collections* and *Contents* fold by the chevron on their head, remembered on
the device; a head that does not fold draws no chevron and no pointer. A test beside
`navigation.ts` asserts, for every module of `Module.Keys()` with a home: on draws exactly one
`products` row, and at a hub where it is on exactly one tool, collection mark or content part; off
draws none (UC-INS-21 check 11).

### 2.2 The products band

By default in `Module.Keys()` order, so the section never reorders itself when a module is switched; a person may reorder and hide rows for themselves (below):

| Module | Row | Home | What the home lists |
|---|---|---|---|
| WORKFLOWS | — | — | No home: workflows shape entries in every product. Their screens are the administration's *Types & workflows* (§8) and the entry's status |
| PLANNING | *Planning* | `/plans` | Every plan the reader may read — hub plans and collections with a plan, sprints running, releases due — with their state; *Roadmaps* as a tab |
| KNOWLEDGE | *Wiki* | `/pages` | The page spaces of the hubs the reader may read, recently changed pages, pages waiting for the reader's review; *My notes* as a tab, at `/notes`; this row stays current there |
| POSTS | *Posts* | `/posts` | What is new for the reader across hubs, the posts gone out newest first; every post and the hubs with posts on as *All* |
| WHITEBOARD | *Whiteboards* | `/whiteboards` | Every board the reader may read, as preview cards, recent first |
| SERVICE_DESK | *Service desk* | `/desk` | The handler's queues across every desk collection the reader works in: *Mine*, *Unassigned in my groups*, *About to breach*, *All open*, as saved views; the desks as a tab |
| ASSETS | *Assets* | `/assets` | The inventory across hubs and its objects, with a health summary at the top |
| TIME | *Time* | `/time` | The reader's week first (as today), the weeks they decide, the report |
| GOALS | *Goals* | `/goals` | Goals of the current period, portfolios as a tab |
| INSIGHT | *Insight* | `/insight` | The dashboards the reader may read, at the workspace and in hubs, with their digests |
| AGENTS | *Agents* | `/agents` | The agents working here that the reader may see, their held acts and their recent runs |

**Each home shows its product across every hub**; what belongs to the workspace or the person
lives there and never in a hub, with the shared vocabulary of tabs of §5.1 (*For you* first where
the product holds personal work, *Settings* last): Planning *For you · Sprints · Releases · Roadmaps*;
Wiki *For you · Spaces · My notes*; Posts *For you · All*; Whiteboards *For you · All · Templates*; Service desk *For you ·
Desks · Reports · Settings*; Assets *Inventory · Object types · Sources · Settings*; Time *My week · To
decide · Report · Absences · Settings*; Goals *Goals · Portfolios*; Insight none, its home is the
list of dashboards; Agents *Agents · Waiting · Runs · Settings*. The rows are ordered personally by drag or `Alt+↑/↓`, and a row's ⋯
(its long press on touch) hides it: hidden rows stand behind one *More* row below the shown ones,
folded at first, which opens them in place, each with its tile and ⋯ → *Show*. Hiding moves no
other row. A hub row's ⋯ hides a hub the same way. Both are kept on the account (§2.9); whether
*More* is open is the device's. A product whose module is off is neither shown nor behind *More*.

A row is drawn where its module is on **and** the reader may read something it would list; a
row whose home would be empty for every reader of this role is still drawn for a holder of
`STRUCTURE`, whose empty home offers its template (§5.5). Each home's address is a route of area
`end-user`, so the installed clients carry it.

**Dashboards are Insight's.** A dashboard, its digest and its figures belong to the product
Insight (`INSIGHT`), not to Goals: where Insight is off, no dashboard is read and no digest is
mailed; where Goals is off and Insight on, the dashboards stay and a goals widget alone says that
Goals is off. The row says *Insight*, its home `/insight` lists the dashboards without tabs, and a
hub's tool *Insight* does the same at `/hubs/<id>/insight`. Goals' former tab *Dashboards* leads
there.

### 2.3 The account menu

Only what is about the person: the name and e-mail as its head, *Your settings*, *Appearance*,
*Help*, *About Hubtask*, *Installation* (for an operator, as today), *Sign out* last. *Time*,
*Notes*, *Approvals* and *Goals* leave it for the bands above. This changes `design-system.md`
§11.3's paragraph on the account group.

### 2.4 Inside a hub: the hub level

A hub draws **no tab strip**. Opening anything of a hub shows its level in the sidebar, in this
order ([ADR-0100](../adr/ADR-0100-a-hub-level-in-the-navigation-and-one-content-tree.md); the
concept's §2.4 has the tables):

1. **The head**: *‹ All hubs*, the hub's mark and name with ▾ (the quick switch: search, starred and
   recently visited hubs, *All hubs*; the switch keeps the tool where the target hub has it), ☆, ⋯.
   The hub's settings are only in its ⋯ (`placeMenu.ts`).
2. ***Overview* and the hub tools**, one row each where its module is on at the hub, in a fixed
   order that no person changes: *Queues* (SERVICE_DESK and at least one desk; expands to the hub's
   queues with live counts, starred first; replaces the tab *Desk*), *Plan* (PLANNING; tabs
   *Schedule · Releases · Sprints*), *Inventory* (ASSETS; tabs *Stock · Map · Health · Alerts ·
   Upkeep*, the object-type tree inside *Stock*), *Time* (TIME; tabs *Actuals · Workload · Budget*),
   *Goals* (GOALS; tab *Goals*), *Insight* (INSIGHT; no tabs). A tool is switched off at the hub by a holder of
   `STRUCTURE`, never hidden by a person. Agents, portfolios, types and workflows, approvals, the
   person's own time and the portal are not on the hub level.
3. ***Collections***, in their manual order, each with its kind's mark (desk, runs sprints) and its
   figure (§2.5). A collection's views are never rows of the sidebar.
4. ***Contents***: one tree of the hub's pages and whiteboards where KNOWLEDGE or WHITEBOARD is on.
   Pages nest up to twelve levels; a whiteboard stands at the top or under a page and has no
   children; templates are offered in the create dialog, not in the tree. From 30 entries a filter
   (*All · Pages · Whiteboards*); modes *Tree*, *Recently changed*, *A–Z*, personal; *All contents*
   opens the table.
5. ***Posts*** at the foot (the work-surface concept's one exception to the navigation, B-2): the
   published posts newest first, an unread one with its dot, bounded as *Contents* is at every
   width - three, then *N more*; ⋯ beside the count holds *All posts* and ＋ writes one, on a phone
   *All* stands at the head and *N more* opens the posts. Shown where POSTS is on at the hub; with
   no published post, only to whoever may write one, as one quiet row (*Write the first post*)
   (§7.12).

A part appears only where its product is on at the hub; an empty part only for whoever may create
in it, as one quiet row (*Create the first page*). **One view bar per object**: a collection, a tool
and a product home draw one `ViewBar` under the `PageHeader` — a `nav` of links with
`aria-current`, the first fixed, the rest ordered for everyone by `STRUCTURE`, ＋ adding a view —
and never a second strip. A collection's *Plan* tab and its *Timeline* layout are one view,
*Timeline*. A collection's bar offers the board only where its structure offers the layout, and
holds the saved views of the collection, its hub and the workspace except one whose filter lets no
level of the collection's ladder through - a hub's phase views stand in no RAID log of the log
level alone. The place's menu holds only verbs on the place, as before; no product appears in it or
in the head. The former hub-tab addresses stay as moved addresses (`movedTo`).

### 2.5 The tree's figures and names

* A collection's row and a tool's row carry their figure at the end where they have one — open,
  progress, *1 SLA*, a sprint's days left, a plan's next milestone, *6 !*, *2 at risk* — the same
  figure its head shows (UC-WRK-29). An amount is quiet (mono, `text.subtle`); only what asks for
  action (SLA, overdue, at risk) stands on the danger surface, with its words. On hover ⋯ and ＋
  take the figure's cell.
* The current place has a 3 px brand bar at its start, the selection surface and semibold, with
  `aria-current`; its ancestors open and it scrolls to the middle.
* A name is one line with an ellipsis and the whole name as the tooltip and the accessible name;
  it never breaks inside a word (`overflow-wrap: anywhere` is not used in the tree).
* The member stack in a hub's head (`AvatarGroup`) never overlaps initials beyond its own
  overlap token.

### 2.6 By width

* **`compact`**: the bottom bar is *Today · Browse · ＋ (Capture) · Inbox · Search*, each tab with its
  own stack, a second tap returning to its root; hidden while the keyboard is up, on a whiteboard
  and in the page editor. *Browse* is the workspace level as a list (*Recent* as cards, *Starred*,
  *Products*, *Hubs*); a hub is a stack step with the same three parts, *Queues* a step of its own; a
  content row opens on its name and descends by a separate ›. A collection's view is a chip that
  opens a sheet of the same views. The top bar shows the avatar on a root (the account sheet with
  the workspace switch) and *‹ the level above*, ☆ and ⋯ deeper. One main action floats above the
  bottom bar. A long press opens the context sheet; ordering happens in reorder mode.
* **`medium`**: the sidebar is a drawer with both levels; no bottom bar.
* **≥ `expanded`**: the pinned sidebar, 200–400 px wide by drag (264 by default, the device's),
  foldable to the rail of its marks (56 px and the column's hairline) with a peek on hover.

### 2.7 The words of the navigation

Plain, conventional nouns, translated in every catalogue. The identifiers stay.

| Today | Becomes (en) | de |
|---|---|---|
| Jumble | Inbox | Eingang |
| The trail | Audit log | Protokoll |
| What the rules did | Rule runs | Regelläufe |
| People's requests | Privacy requests | Datenschutzanfragen |
| Automation (the rules row) | Rules | Regeln |

`SectionRow` and `Destination` get an optional `words` code (synonyms), which the palette's
`sectionOffers` and `placeOffers` pass to the ranker, so *audit*, *log* or *SLA* find their row. A
locales test fails when a navigation word is the same in `en` and `de` without being on a short
allowlist of brand words (*Hubtask*).

### 2.8 When a product is added or switched off

Lists and Notes are the base: every hub has them, no switch reaches them, and every products
screen shows them first with *Always on* ([UC-WRK-50](../usecases/work/UC-WRK-50-start-with-lists-and-notes-and-add-the-products-we-need.md)
check 18). The eleven products stand on two screens as one card each - its mark, its name, one
line, *Core: …* and its options: *Administration → Products* and a hub's *Settings → Products*.
A hub takes a product in its *Settings → Products*, from the palette's *Add … to <hub>* and from
the product's own page while it is off there; its sidebar offers no row to add one.

* **The product's card after it is added** answers in place, not with a toast alone: a note
  under its switch, *<Product> is on*, with *Find it here* (the product's row in the hub, or its home, which
  carries a quiet *new* mark until it is first visited), *Start with…* (the templates that use the
  product, one press each) and the one or two settings it still needs (the desk's intake address,
  its working hours). The same card for every product, after a switch in a hub's *Settings →
  Products*, on *Administration → Products* or in the starter.
* **Switched on in a hub's *Settings → Products***, by whoever may shape the hub: the products
  in use and those the levels above allow in the catalogue's one order, so a switch never moves a
  card; one not in use is tagged *Not in use here* and says what it also adds (*Also adds
  Workflows* on the Service desk) before its switch acts. The cards of a row stand equally tall. The hub gets the
  workspace's standard set of the product's options.
* **On *Administration → Products***, a product is allowed or not for the workspace, at once;
  *Options* unfolds each option's own *Allowed* switch and the block *Standard set for new hubs*,
  which saves on its own. What the installation or a plan locks says the level that decided it.
  A product switched on at the workspace where hubs exist first asks *Switch on in which existing
  hubs?* in a dialog: the hubs the person may shape, none chosen, *Switch on* as its one primary
  (UC-INS-21 check 13). The card follows the answer; without a hub to choose the switch asks
  nothing. The switch waits, drawn busy, until the hub list and the person's roles on its private
  hubs have answered, so that it never goes through unasked on a list still being read. The
  question offers the hubs of the hub list, which is one page: the first 200 hubs that are not
  archived. A hub beyond it, and an archived one, is switched on in its own settings. A product's
  page while it is off asks the same question from each of its ways to switch on, and a template
  taken for an existing hub asks none: its products go on in that hub, at the hub where the
  workspace has them on, else at the workspace naming the hub.
* **In a hub's *Settings → Products***, *On in this hub* is free while the workspace allows the
  product, and locked with its reason while it does not. Each option is a switch; one the
  workspace does not allow stays greyed with its reason, a need is said before the switch acts
  (*Sprints also adds Estimates*), and *Back to the standard set* hands the options back. *Reset*
  beside "Set here" hands the hub back to the workspace.
* **Switched off**, a product or an option hides what it held and deletes nothing; where people
  use it, *Hide <option>?* first names what it holds.
* **Off, reached by a link**: the module-off problem carries the place (hub or workspace) and
  whether the reader holds `STRUCTURE` there. The screen is a neutral `EmptyState` (kind
  `unused`), never a danger banner: it says what the product does in one line, and offers *Switch
  on <product>* to a holder (opening the switch with its card) or names a workspace administrator
  to everybody else. The reference stays behind *Details* (§5.9).

### 2.9 Stars and what is recent

*Starred* holds hubs, collections, queues, pages, whiteboards, dashboards and portfolios, one
personal list in one order, on the account (`/accounts/{accountId}/stars`), and appears from the
first star; ☆ in every place's head and `S` star. *Recent* is the device's (`lib/recents.svelte.ts`).
The order and hiding of *Products*, the hidden hubs, the order of *Hubs* and the mode of *Contents*
are the account's preferences, so they follow the person; the sidebar's width, the rail and which
sections are folded stay the device's.

### 2.10 Creating, ordering and moving in the sidebar

One grammar: ＋ on a section head creates at its top, ＋ on a row creates under it, ⋯ manages it.
Dragging orders inside one part of one hub — collections with collections, contents with contents;
an entry dragged from a list or board onto a collection moves it (UC-WRK-06 check 8). Hubs move in
the shared order; moved while the person reads them *Recently visited* or *A–Z*, they turn to the
shared order first and say so — a drag lands after the hub it was dropped under, `Alt+↑/↓` only
turns the order. *Change position* is offered where every hub is listed, never in a hub's own
head. Another hub is
reached only through *Move to…* with its pre-check, never by drag. The rules of the drag — the 4 px
threshold, the zones, the line at the target's indent, the 600 ms auto-expand, the 48 px
auto-scroll, `Esc`, the eight-second *Undo* with `Cmd/Ctrl+Z`, `Alt` with the arrows and `M`, the
long press and reorder mode on touch, the offline *waiting* mark — are `design-system.md` §11.9 and
the concept's §5 (UC-WRK-38, UC-WRK-39, UC-CNV-10).

---

## 3. The first start and the start page

### 3.1 One onboarding order

Nothing opens by itself before a newcomer's first entry (levels concept §7.8): Today's first steps
offer the starter (§3.2) and the base tour (§3.4), and the person starts either. The tour then walks
what the starter made, where it made something. A product's first-visit mark stands when a product
home is opened for the first time, while neither the starter nor the base tour is open, whether or
not the person ever took the base tour. One coordinator (`apps/webapp/src/lib/onboarding/`)
keeps the tour and the starter from opening together.

### 3.2 The starter: what do you want to run here?

The first person of a new workspace is offered it on Today's first steps, *Choose what you use
Hubtask for* — the existing question (UC-WRK-30 check 5), grown; it never opens by itself. The
dialog shows **the template catalogue's families** (`configuration.md` §9) as large
cards with a mark, a sentence and an example: *Just me*, *Household*, *A team's work* (Kanban,
Scrum, tasks), *Projects* (classic, hybrid, client), *Service and requests* (ITIL desk, internal
IT, facility, HR, customer support), *Knowledge and docs*, *Assets and registers*, *Goals and
portfolio*. Today's four purposes are the first two families and the plain team entry.

* Choosing a family shows its templates as a gallery (§5.2): each card with its name, one
  sentence, the standard it follows, **the products it switches on as chips**, and a small
  preview of what it creates (hubs, collections, pages, sample entries). Never a machine key such
  as `itil_service_desk@11`.
* Choosing a template runs **one** plan and apply, server-side, as a workspace starter
  (`configuration.md` §6): the workspace part, the hub and its collections, the hub and collection
  parts, its pages, the modules it needs switched on, its roles mapped to the starting person, and
  its **sample entries on by default**, marked and removable in one press (`RemoveSampleEntries`).
  The plan is shown in words (§5.4) before *Start*; an add-only plan needs no acknowledgement.
* The template's questions are asked in the same dialog with their defaults filled; a `GROUP`
  question takes an existing group or a new name typed in the same field (`CreatableSelect`);
  the new group is made with the press that starts, so a cancelled dialog makes none.
* Afterwards the app opens **the home of the template's main product** (the desk's queue for a
  service template, the space's first page for a docs template), with its first-visit mark.
* *Knowledge and docs* and *Assets and registers* each have a template the product is mainly for:
  *Team wiki* among the team templates and *Inventory objects* among the registers
  (`configuration.md` §9).
* *Skip* and dismissing close the question; Today's first steps still carry *Choose what you use
  Hubtask for* (§3.3), which opens the same dialog.
* A new workspace still starts with no module on (UC-INS-21 check 1): a module comes on only
  because the person chose a template that needs it, shown on its card before choosing.

This changes UC-WRK-30 check 5 (§9).

**As built.** `POST /tenant/starter:apply` takes `template`, `answers`, `samples` and
`acknowledge`; inside the starter's transaction the template's workspace part is planned and
applied as `ApplyConfig` applies it, then the hub is made (on the workspace's default unless
`hub_preset` is given) and takes the hub part, so a refused part leaves no hub and the question
open (`core/application/service/config/Starter.go`). The dialog's families are the gallery's
(`hubGallery.ts`), *Simple* first with the four purposes; the plan shown in words before *Set up* is
the workspace part's, since the hub part can only be planned once the hub exists. The coordinator
(`apps/webapp/src/lib/onboarding/`) holds a tour back while the starter's dialog is open.
`GET /tenant` answers `starter_offered` until the question is answered or skipped, and
`starter_skipped` after a skip while the workspace holds nothing somebody made; Today's first steps
carry *Choose what you use Hubtask for* in either case, which opens the dialog, and `starter:apply` takes the set once more under the tenant row's lock (dismissing it
again sends nothing). A *Simple* set's collections carry a few sample entries in the reader's
language (`StarterCollection.samples`), made and marked as the hub's samples in the same
transaction, so *Remove sample entries* takes them as a template's. In the template's form, what
it creates is drawn unfolded under *This sets up*, beside the workspace part's plan. The tab
remembers the hub the starter made, and the base tour looks for its collection there first.

### 3.3 Today, the place the app opens on

Today stays UC-WRK-34's page and becomes **where the products meet** for the reader. New bands,
each only where its module is on and fed by the product's own reads, each with its count on the
*Today* row:

| Band | What it lists | Module |
|---|---|---|
| *Needs your answer* | Desk entries the reader holds or their groups queue, with an SLA target running and the time left, the nearest first | SERVICE_DESK |
| *Waiting for your yes* | Approvals, held agent acts, pages waiting for the reader's review — accept and refuse at the row | WORKFLOWS (Approvals), AGENTS, KNOWLEDGE |
| *Time today* | The running timer and today's recorded time against the week | TIME |
| *Sprint* | The running sprint's burndown and days left, where the reader is in it | PLANNING |

Then today's bands (*On you*, *Lists*, *Projects*, *Inbox*, *Recently opened*).

A group's queue is no model of its own: the open desk entries nobody holds yet in the collections
whose auto-assign policy names a group the reader belongs to, read through the query field
`group_queue_of` with `@me` (api-guidelines.md §3); *Needs your answer* asks each hub for what the
reader holds or what waits in such a queue, in one query.

**First steps** for a workspace with nothing for the reader yet and no entry in any hub they can
see (one in use, where nothing is on the reader, shows *In use here* instead: its hubs and its
products, each leading there): *Choose what you use Hubtask for*
(where the starter is offered or was skipped), *Take a short tour* (for an account that has not
taken it), *Create a hub*, *Capture*, *Invite*, and **More in Hubtask**: a
strip of the switched-off products, each with a one-line value and *Try it*, which takes the
matching template through §3.2's dialog (*Wiki* takes the *Team wiki*, *Assets* the
*Inventory objects*) — for holders of `STRUCTURE` only; nobody else sees a
product they cannot switch on. The strip can be dismissed for good.

As built with the work surface (`TodayView.svelte`, `lib/today.ts`): the greeting by the time of the
person's day, then **one row of cards** - overdue, due today, and where their products are on *Needs
your reply*, *Time today* and *Waiting for your yes* -, each with one act leading to its entries; the
entries below in two columns by level; **tiles** for the collections shown as themselves, the inbox
and what was recently opened; *New for you*, the published posts the reader has not seen across the
hubs they read, where Posts is on. ***Sections*** hides and orders the cards and tiles; the
arrangement is the account's (`account.today_sections`, `today_sections_hidden`), so it follows the
person to another device, and a card their roles or modules do not give is neither shown nor offered
(UC-WRK-34 checks 7-9).

### 3.4 Tours

* **The base tour** (`apps/webapp/src/lib/tour.ts`) never starts by itself: Today's *Take a short
  tour* and *Help* start it (*Take the tour* until the account took it, *Take the tour again* after), after the starter on what it made, so its steps point at real
  collections; a tab loaded anew in its middle goes on where it was. It gains one step, *Your products live here*, pointing at
  the products band.
* **A product tour** of three steps per product (where to create, where to find, where to
  configure), started from the product's first empty state and from *Help*, through `Tour` and
  `CoachMark`. On a product home's first visit, one `CoachMark` points at its create action, once
  per person (kept beside `onboarding_completed_at`, as a list of products seen).

**As built.** `Account.products_seen` (migration 0383) holds the products whose mark was seen,
written as the whole list through `PATCH /accounts/{id}/preferences` (a null clears it). The first
visit of a product's home, while neither the starter nor the base tour is open, opens that
product's tour at its first step, the create act: the page head's primary, or the empty home's
where the head leaves it to the empty state. Its next steps are the product's row in the column
and its card on *Products*, which links the product's own settings. Ending it, walked or with
*Got it*, writes the product (`apps/webapp/src/lib/product/producttour*.ts`,
`ProductTourGuide.svelte`). *Help* offers *Show me around <product>* on a product's home, and so
does the product's first empty state above phone width (on a phone the head's pinned primary sits
over its footnote). A write that does not land shows the mark once more at the next visit.

### 3.5 A requester who signs in

A person who holds only `REQUEST` somewhere is sent to their portal (`/portal/:id`), or to *Your
service desks* where there are several; Today shows those portals as a band for anybody who also
holds `REQUEST` somewhere. The no-access sentence stays for a person who holds nothing. The
manifest (or one small read) answers the portals where the reader holds `REQUEST`. The portal is
drawn in a **portal shell**: no workspace column, no archive or trash, the workspace's name and
the person's requests.

### 3.6 The showcase workspace

`hubctl workspace demo --workspace <short>` (and `make demo`) fills a workspace through the public
API: one starter template of each family with its marked samples, plus pages with pictures, a
whiteboard, a goal period with key results, a portfolio and a dashboard with charts, assets and
objects, a desk with portal requests and running SLAs, time records over two weeks. It is idempotent,
marks everything as sample, and removes it in one act. It is how the owner sees what exists and
what the UI/UX run walks "with very much content"; the R3 walk of `test/load/PLAN.md` extends to
every product home.

Today: `hubctl workspace demo --workspace <short>` fills the credential's workspace (the short
name is a guard against filling another) with the showcase of `cmd/hubctl/DemoContent.go`, written
by the one signed-in person: the four templates with the desk's samples, the Scrum, Kanban, project
and desk hubs with their entries, sprints, releases, plan, risks, the desk's calls and objects, pages
with an image and versions, three whiteboards, two weeks of the person's own time, goals with key
results and check-ins, two portfolios and two dashboards. Every object it makes is marked under
a key (`POST /tenant/samples`, migration 0384); a second run makes only what no mark holds, and
what belongs to an object (its steps, comments, links) is written once, with it. A goal,
portfolio or dashboard is marked at the version its own check-ins and updates leave it at, and a
child goal is keyed under its parent so that it goes first. `--remove`
(`POST /tenant/samples:remove`) removes it all in one act: hubs, collections, entries, pages and
whiteboards into the trash (an entry gone with its hub counts as removed), goals, portfolios,
dashboards and time records deleted only at the version they were marked at; anything changed
since, and time in a week already handed in, is kept and named. People and the desk's groups are
used only where the workspace has seed-demo.sh's by name. The person it runs as is given work of
their own, each under its own mark so that an older showcase is completed by the next run: a story
due today in the running sprint, a card overdue, a plan phase coming up and a P1 incident on the
desk, so that their Today shows its bands; under `--voices` they record their own time on that
story too. `make demo DEMO_WORKSPACE=<short>` runs
it. `make demo` without it runs `scripts/seed-demo.sh`, which provisions a new workspace with its
people and requesters and runs the same showcase as its owner with `--voices`: what the others say
there - their comments, check-ins, own time and timesheets, a requester's request and reply -
comes back in order and is written as each of them, the CAB approves the change as itself, and two
agents are registered (not marked). Another person's time stays theirs when the showcase is removed
(T-04). Not marked: the goal period (a frame, found by name), objects, sprints and releases (they leave
with their hub), and the workspace's kinds of work, rates and absences.

---

## 4. Getting started in each product

The first visit of each product, in one shape: what it is in one sentence, the default that is
already there, the templates offered, the first act, and what stays folded until needed.

| Product | Already there on first use | Templates offered first | First act | Folded until needed |
|---|---|---|---|---|
| Pages | A space per hub with a home page; the template's guide pages | Handbook, How-to, Meeting notes, Decision log, Onboarding | *New page* in the space | Drafts and publishing, page review, public link, templates of pages |
| Workflows | — | — | *New workflow* | Approvals (the option *Approvals*), own levels |
| Whiteboards | — | Retrospective, Brainstorm, User story map, Kanban sketch, Blank — a sheet of previews on the new board | *New whiteboard*, which opens the board at once | Voting, timer, history, backlinks, export (side sheets) |
| Service desk | A desk collection with the ITIL or basic workflow, queues as saved views, a portal, a business calendar Mon–Fri 8–18, P1–P4 SLAs | ITIL service desk, Internal IT, Facility, HR, Customer support | *Open the portal* to see what requesters see; *New request* | Intake mail, organisations, canned replies, CMDB links |
| Plans | A plan over the hub's dated entries; today marked | Classic project, Hybrid project, Scrum team, Scaled agile | *Add a phase* / *Plan a sprint* | Tolerances, baselines, critical path, cost |
| Time | The reader's week; the workspace's kinds of work | — (the defaults are the template's) | *Start a timer* / *Record time* | Approval of weeks, rates, export |
| Inventory | An inventory with the shipped object types (laptop, server, licence, service) | IT inventory, Internal IT | *New object* / *Import* | Connectors, discovery runs, duplicates, campaigns, software register |
| Goals | **The current quarter as the default period**, created on first visit by a holder or offered in one press, editable | Quarterly OKRs, Portfolio | *New goal* | Check-in rhythm, weighting, public roadmap link |
| Insight | — | Delivery dashboard | *New dashboard* | Digests |
| Agents | — | The shipped agent roles (triage, summariser) | *Add an agent* | Budgets, registered-only, run traces |

A product's empty home is §5.5's empty state; its templates come from the catalogue, filtered by
the module (`modules` of each template), so a product never ships a second template mechanism.

**Template content in the reader's language.** Every name a shipped template writes — types,
fields, options, statuses, roles, sample entries, pages — becomes a message code resolved in the
applying person's locale (else the workspace default) at apply time and stored as plain text
afterwards, so it stays editable. The code is `templates.text.<hash of the English text>`, so one
word shared by two templates is one translation; the upgrade's base is read in the same words, so a
name kept in another language counts as the workspace's own edit. `locales/ShippedTemplateWord_test.go`
and `ShippedTemplateWords_test.go` hold the template's name, questions and every name, title and
body to each catalogue.

**The default containers in the owner's language.** Provisioning names the default hub, the
example collection, its columns and its labels in the workspace's language, because the owner's is
not known yet. The owner's redemption sends the language the invitation card was read in, and
whatever of that seed is still untouched — at its first version, under the name the workspace's
language gives it — is renamed into the account's own language, else into the one sent where a
catalogue serves it, with the events and change entries a rename owes (`admin.LocaliseSeed`).
Anybody else's redemption renames nothing. Every redemption, the owner's included, keeps the one
sent as the account's language where it has none ([i18n-l10n.md](./i18n-l10n.md) §2).

---

## 5. The shared patterns

Each pattern names where it lives. **A pattern used by more than one product is a design-system
component or composition**; the app holds only how a product fills it. **Every screen is one page
kind** (`design-system.md` §11.1, [ADR-0101](../adr/ADR-0101-one-page-system.md)), and a task opens
on the first rung of the dialog-or-page ladder that fits it (`design-system.md` §11.8).

| Pattern | Design system (`packages/design-system/src/`) | Web app | Status |
|---|---|---|---|
| Product home | `PageHeader` (primary with a split), `ViewBar` (§2.4), `Toolbar`, `EmptyState` | `lib/product/ProductHome.svelte` (new), one per product filling it | new |
| Create | `PageHeader` primary split, `Dialog`, `TemplateCard` and `TemplateGallery` (new, moved from `apps/webapp/src/lib/settings/TemplatesGallery.svelte`) | `lib/product/CreateDialog.svelte`, filled by each product | moved + new |
| Find | `SearchField`, `ListRow` | `lib/data/search.svelte.ts` fan-out, `lib/palette/sources.ts` one source per module | extended |
| List of objects | `ListPage` with `FilterBar`, `DataTable` or `ResourceGrid` and `ResourceCard`, `BulkBar`, `LoadMore` | `lib/page/` (`Continued`, `list.ts`, `DiscardGuard`), every administration list | built |
| One administered object | `RecordPage` with `RecordHead`, `DangerZone`, its lists as regions | a group, a role, a webhook, a token, a workspace, a template | built |
| Configure | `SettingsLayout` with `SectionNav`, `SettingsSection`, `SettingRow`, `SaveBar`; `SourceChip`, `Disclosure` (*Advanced*), `PlanSummary` | every settings screen, one section per address (§5.4) | built |
| Compose from blocks | `EditorPage` with `SectionNav`, `BlockList`, the draft bar | workflows, types and forms, views | built |
| What needs a look | `OverviewPage` with `SummaryCard`s in a `Grid` | the administration's and the installation's overviews | built |
| What happened | `LogPage` (a `ListPage` grouped by day) | audit, rule runs, journal, failed jobs, usage | built |
| Create something large | `CreatePage` | a new token, rule, workflow, workspace | built |
| Add or change a little | `Dialog` `s` · `m` · `l`, `Popover`, `Sheet` | the ladder (`design-system.md` §11.8) | built |
| Empty | `EmptyState` (gains `secondary` and `footnote` slots) | `lib/product/ProductEmpty.svelte` | extended |
| Detail | `DetailPane` | `ItemView` order by type (§5.6) | changed |
| Command search | the palette | `lib/palette/` | extended |
| Refusal and failure | `ErrorState` (gains kind `updated`), `Banner` | `lib/problem.ts` `readable()`, `LazyView` | extended |
| Destructive act | `Dialog`, `Toast` with *Undo* | `lib/confirm.ts` (new) | new |
| Forms | `Input` `error`, `DurationInput` (new), `ZonePicker` (new), `FrequencyPicker` (new), `UploadField` variant `button` | the forms | new + extended |
| Motion | `motion.ts` (new transitions), tokens §6 | lists, boards, cards | new |
| Narrow tables | `Table` `stacked` below `medium` | every table | extended |

### 5.1 A product home

Every product home and every hub tool has one anatomy (mockup: `shell.html`, *Product home*):

1. `PageHeader`: the trail (*Products › Service desk*, or *Hub › Queues*), the title, a one-line
   figure (*12 open · 1 over SLA*), **the primary create act** with *From a template…* as its
   split half, at most two secondary acts, the menu.
2. `ViewBar` for the home's views where it has several, in the shared vocabulary of §2.2: **For
   you is the first tab** wherever the product holds personal work (*For you · Desks · Reports ·
   Settings*), and **Settings is the last tab** wherever the product has settings and the reader
   may change or read them: the product's configuration lives at its home (§8.2). There is never a
   second strip; more views of one tab are a menu (*Manage ▾*).
3. `Toolbar`: filter, sort, *Views*, and *By hub* where the home spans hubs.
4. The content: a list of `ListRow`s, cards where the object is visual (boards, dashboards), a
   chart where the product is a chart (plans).
5. Empty: §5.5.

### 5.2 Create

* **The primary act of every list or product screen is `PageHeader`'s primary**, with *From a
  template…* as its split half where the product has templates. Secondary creates (CMDB's four
  kinds) go into the split's list, not into tabs or the body. On a phone the primary is the thumb
  button `PageHeader` already draws. A lint over `views/*.svelte` fails where a `Button` with
  `icon="plus"` outside a dialog, a form or a list's own add sits on a screen whose `PageHeader`
  has no primary (`apps/webapp/build/create.test.js`); a list's own add says so with
  `data-list-add`, and an empty state's first act counts as inside it. Adding an entry stays capture
  (design-system §11.8, *One add*).
* **One create dialog anatomy**, with one exception, the hub: the title field first, the template
  gallery (with *Blank* as one card) where templates exist, the place chips (*In:*), and the one
  primary. As built, it is one
  composition, `lib/product/CreateDialog.svelte` (the title field, the gallery, the product's own
  fields, the *In:* chip listing the hubs where the product is on and the reader may write, the
  one primary beside *Cancel*), filled by pages (Blank, the hub's own templates, Hubtask's pages
  and spaces as cards), whiteboards, objects and sprints; an entry's is capture's
  dialog with its place chip (design-system §11.8). A product home's act opens it at the place
  holding most of the product.
* **Creating a hub is a page, `/hubs/new`** (ADR-0111): a name, *Private*, a look and thirty
  templates in eight families do not fit a dialog without burying *Private* screens below the
  name. The hub's details stand in one column - its mark and name, *Private* right under the name,
  colour, symbol, description, and a summary of the chosen start that says what it sets up - beside
  the choice of how the hub starts: a search, the families as a single-choice filter with counts,
  and the starts as one radio group of tiles (`ChoiceCards`, a tick in the corner), *Empty hub*
  first, pinned, chosen when the page opens and never filtered away. The head with *Create hub*
  stays from `medium` up: from `expanded` each column scrolls on its own; from `medium` the details
  are a block of two columns above the starts, one scroll under the head, and the starts' tools
  stick. Below `medium` the details are the page and
*Create hub* stands across the foot, at the thumb; the starts are a second step, opened only from
the summary's *Choose a template*, a layer over the page that keeps its address - a tile chosen
there is chosen at once, and *Done*, ‹, Escape and back close it. Most hubs are made empty, so
nobody pays a press for the gallery. Every door to it - the navigation, the palette,
  the empty start view, a product's home, a product's page while it is off, *Administration →
  Products* - navigates there, carrying a template chosen before (`?template=`) and the product it
  was opened from (`?product=`, where a hub made without a template lands); *Cancel* goes back. A
  reader who may make only a private hub of their own gets no switch and no template, and the page
  says why. A collection keeps its dialog; its kinds are one choice of the same tiles, with its
  hub's kind - *Like its hub* - first and chosen when the dialog opens, and its colour and symbol
  one closed row.
* **Creating a hub shows the template gallery**, grouped by family, the four presets as its
  *Simple* family. Choosing runs the single server-side apply of §3.2 at the hub. Where the
  template needs a workspace part the reader may not take, the card says *Ask an administrator to
  add it* with their names, before choosing — never a `config.template_workspace_first` refusal
  afterwards.
* **A template card** (`TemplateCard`): mark, name, one sentence, the standard, the products it
  switches on as chips, *Preview* (what it creates, in words) — never its key or version as the
  subtitle. The catalogue (*Administration → Templates*) is the same gallery with the family
  filter of the concept (*All · Service · Agile · Projects · Processes · Personal*), *Save from a
  hub* and each template's origin.

### 5.3 Find

* **Search is one door for every object the reader may see** (P-19). `/search` fans out to the
  existing per-kind searches — entries, pages (`SearchPages`), boards, objects by title,
  goals, portfolios and dashboards by name, releases and sprints, and posts once published, for
  their audience alone and never as pages — and groups the results by kind
  with a kind filter (*All · Entries · Pages · Boards · Inventory · Goals …*), one `ListRow` anatomy
  for each. Module switches and READ per object are respected as each per-kind search already
  does. Searching inside attached files stays out (the owner's second answers, 11).
* **The palette** gets one source per module, registered beside its navigation row, with the top
  hits of the same fan-out, and *Go to <product>* and *Go to <hub> › <tab>* commands. The settings
  catalogue is a source too, each setting with its level and its synonyms, filtered by what the
  reader may reach (A7). A test asserts that every module that is on contributes a source.
* **As built with the work surface**: the header search and the search page draw from one read,
  `POST /search:all` - entries and tickets, pages, whiteboards, goals, dashboards, objects, people,
  file names, comments, portfolios, releases, sprints and posts -, grouped by kind with each kind's
  count on the left; the line travels whole in the request's body and is a Hubtask query
  (api-guidelines.md §3.1), so a key of one kind keeps the search to that kind. Where a list or
  a view filters, it is the same query line as chips with the count while typing (UC-WRK-43); a
  `word:` that names no field is searched as words and says so at its chip.

### 5.4 Configure

* **One settings shell**, the design system's `SettingsLayout`: sections at the start, the open one
  beside it at its own address (never links into one long page; on a phone and a tablet held
  upright the list is the page and a section opens on its own, PS-9), a save bar on change with A3's reach preview, a leave guard, a `SourceChip` per catalogue value (A1,
  A2), and *Advanced* folded (`Disclosure`, A8). Mail, Voice, Retention, the backup schedule and
  Webhooks move onto it; instant switches stay only for single on/off switches, as
  `ModuleSwitches` documents. A test over the administration routes asserts each uses the shell.
  The desk's, the time's and the assets' settings, each its home's last tab, stand on it too - one
  section at a time, never a second row of tabs - and the home's head keeps its create act there.
  The inventory's object type tree shows its families, each deeper branch folded until opened.
* **A workspace's own logo** (UC-INS-22, ADR-0112) is the group *Logo and app bar* inside *Workspace →
  Name and look*, not a page of its own: a preview of the app bar on a light and a dark surface,
  the choice of what it shows (saved with the section), then the logo for light, the logo for dark
  and the square symbol, each set by choosing a file. Where the installation or a plan switched it
  off, the group is one row with no control whose source chip names who did, once. Where the
  workspace itself switched it off, the row links to *Sign-in → Own logo and name*: the workspace's
  own level of `own_branding`, one switch acting at once and drawn as *Private hubs allowed* is,
  with the installation's and the plan's lock. Every member then meets the choice
  in the app bar's home link from `medium` up (`design-system.md` §11.2); on a phone the bar keeps
  the page's title and the workspace's row in the account sheet carries its symbol, as the current
  row of *Switch workspace* does - the other rows keep their letters, since the device's list holds
  only address and name. The sign-in card at the workspace's own address draws the same mark; the
  installation's own address draws the product's. The tab reads "{page} – {workspace}", the
  workspace alone where the page names none, and "Hubtask" in its place where no workspace is known.
  The about page keeps "{workspace} runs on hubtask · Version …" under every choice. Another device
  follows a change when the workspace's `setting` record arrives, by reading the workspace's look
  again - a read every member may make, a guest of one hub included (`GET /tenant/look`).
* **Pickers, never keys.** A setting that names a type, a status, a group, a priority or a field
  is a picker fed by the workspace's own values, validated before saving; a duration is a
  `DurationInput` in minutes, hours or business days, converted on the client; a recurrence is a
  `FrequencyPicker` (daily, weekly, monthly, the hour), the raw rule behind *Advanced*; a time
  zone is a `ZonePicker` defaulting to the browser's zone.
* **A plan in words** (`PlanSummary`), the one component on every screen that plans — drafts,
  templates, rollback, sandbox, proposals, role changes: each change a sentence (*Adds the type
  Incident with its form*, *Removes the role Auditor*, *Changes 2 fields of Incident*), each
  refusal rendered with its parameters beside the human name of the block it names, the reach
  (*4 collections, 37 open entries, 2 people lose Approve*). For a refused rollback it lists the
  reasons and offers *Roll back everything else*. The acknowledgement is asked only when the plan
  changes or removes something or changes what somebody may do.

### 5.5 Empty states

`EmptyState` stays the one empty pattern, with its three kinds (`voice-and-tone.md` §4). For a
product, `ProductEmpty` composes it (mockup: `patterns.html`, *Empty*):

* **First use** (`unused`): what this product is for in one sentence, the primary create act, *Start
  from a template* (the product's templates as two or three cards) where it has templates, and a
  link to the product's guide. For a reader who may not create: the same sentence, no act, and who
  can (*Ask Anna Keller or another administrator*), from the place's explain data.
  As built: the guide is the workspace's resolved `docs_url` itself, no path below it, since the
  documentation's layout is the workspace's (`lib/product/guide.ts`); no link where `docs_url` is
  empty; `GET /access/explain` about oneself names up to three
  administrators of the workspace, hub or collection, and `ProductEmpty` reads it from its `place`.
* **Filtered to nothing** (`filtered`): that the filter did it, and *Clear filters*.
* **Settled** (`settled`): the fact, nothing to press.

Every routed product view renders `ProductEmpty` for an empty answer, never a bare `<p>` or a
table's empty row with a `*_none` sentence. A test over the route table asserts it, and a lint
refuses a `*.empty` or `*_none` message code rendered outside `EmptyState` in `views/`.

### 5.6 Detail

* The entry panel and page keep design-system §11.8's order, with one change **by type**: where a
  type has a workflow, the head carries **the status pill with its allowed steps**, and for a desk
  entry the SLA chips and the triage fields (impact, urgency, priority) sit directly under the
  head, above the notes. The fields of the type's form are labelled by their names, never their
  keys.
* Chips that say nothing in a workflow collection (*No column*, the level *Task* beside the type)
  are not drawn.
* **One key format everywhere**: a short prefix the template or a person sets (*INC*, *ATL*),
  `PREFIX-n`, drawn identically in a list, a panel, a board card and a mail. A prefix derived from
  a name is at most five letters, transliterated, never the collection's whole name.
* **As built with the work surface** (UC-WRK-44): an entry, a ticket, an inventory object, a goal, a
  release, an agent and a portfolio start with one head (`ObjectHead`) over the full width - key or
  tile, type, title, the state as one button saying where it can go next (UC-FLW-06), the next step
  as the primary act -, then jump marks to the sections (with their counts), the content and the
  properties in a rail beside it (`PropertyRail`); on a phone the jump marks switch between
  sections and the properties open as a sheet. The conversation opens on *All*, the history as
  quiet rows between the comments. The steps the reader may not take stand under the allowed ones
  with their reason and are never taken (design-system.md, `StatusButton`).

### 5.7 A place's settings

Hub and collection settings draw from **one section list** (`configuration/ui.md` §1: General ·
Templates and presets · Types & forms · Workflow · Views · Rules · People), filtered by what the
level may configure, shared blocks read-only with *Make a copy here*. A hub's module switches and
its templates are separate sections (*Products*, *Templates and presets*). Both words stay
(`design-system.md`); the section and the administration's page that lists them read *Templates
and presets*, so a person looking for either word finds it. Entry templates are called *Entry templates*,
so a template of entries means one thing. A collection's policies - whether completion rolls up,
how new entries are handed out - are a section of their own after *Rules*, *Completion and
assignment*: a document saved on its own, so each section keeps one save model (page-system PS-10).
A collection's *From this hub's products* - the workflow it runs and the hub's options it may leave
out - stands after *Views*, as the levels concept's *Customise* orders them. A test pins the
section order per level.

### 5.8 Refusals and failures

* **A refusal says what and what next.** `lib/problem.ts` `readable()` maps a `permission`
  parameter through `app.permissions.name.<key>`, a `level` parameter through a small label set,
  and passes `retry_at` from `Retry-After` (*Try again in 2 minutes*); `access.not_permitted`
  names the place and who may grant it, or links the explain view. A reference (`Reference:
  <hex>`) is behind *Details*, with *Copy*, never in the sentence. A passing message cannot fold,
  so a toast says the reference only for a server fault, a refusal the audit keeps (403) or a code
  the build cannot word; *Help › Copy details* holds the last five.
* **One shape for a failure.** A refused act is `FailureNote` (a danger banner; what else the
  refusal holds, such as its field sentences, comes inside it); a screen or list that could not be
  read is `FailureState` (`ErrorState` with *Try again*). Both fold the reference and the code behind
  *Details for support* (`FailureDetails`). `apps/webapp/build/failure.test.js` refuses a bare
  `<ErrorState>`, a hand-written reference line, or a danger `Banner` that only says a kept
  sentence or a problem's message outside them. A screen that kept only the sentence passes it
  alone (`FailureNote problem={sentence}`), which folds nothing; the danger banners left are
  warnings about the domain (a restore that replaces, a failing retention run), not refusals.
* **Every user-facing code has a catalogue entry.** The catalogue gate (`make locales`,
  `gate-architecture`) is extended: every code used as a validation, conflict, forbidden or
  rate-limited detail, or as a `FieldError.Code`, must be in the source catalogue; internal codes
  stay exempt by a prefix list (`postgres.`, `queue.` …). The codes the review found missing are
  added first.
* **After a deploy, say so.** When a lazily loaded screen fails while `navigator.onLine` is true,
  `LazyView` fetches `/index.html` without cache; if it names a different entry chunk, the screen
  says *Hubtask was updated — reload to continue* with a primary *Reload*, and reloads once by
  itself, guarded by `sessionStorage`. The offline wording stays for the offline case. One pattern
  for every lazy screen (`ErrorState` kind `updated`).
* **A failed SAML sign-in returns to the app.** `ReceiveSamlResponse` is a browser route: on any
  refusal it redirects (303) to the web app's sign-in callback with `error=<detail code>` and
  the flow's `state`, like the success path, and the sign-in card shows the translated reason, *Try
  again*, and a detail for administrators (*the provider's certificate does not match*, *the
  clocks differ*). The refusal stays in the audit trail.
* **A missing workspace is said before the form is filled**: the sign-in card on an address no
  workspace answers says so on arrival.
* **Help leads to a person.** The *Help* dialog shows what this product is (its guide), who
  administers this workspace, the support contact and documentation address (a new installation
  setting and workspace setting, lockable from above), and *Copy details* (version, workspace
  short name, route, recent request identifiers, no content).

### 5.9 Destructive acts

* A one-click delete of something people rely on is not offered. Either the act is reversible —
  a soft delete into **the one trash** with *Undo* in the toast — or it asks in a `Dialog` that
  names the thing (*Delete the baseline "Agreed 1 Oct"?*) and what it costs. A plan baseline
  follows the first way.
* **One trash.** `/trash` lists every trashable kind — entries, collections, hubs, pages,
  whiteboards and every later kind — with the same `purge_after`, held and restore fields, and a
  kind filter; the per-hub lists become filters of it. A contract test asserts that every kind
  with a `:restore` operation appears in `/trash`.
* **Deleting a role goes through the plan** of every other role change: a REMOVE of
  `roles.<key>` shown with its reach (holders, groups, places, permissions lost), acknowledged,
  versioned, and restorable from the role list.
* **Erasure says what happens, from the eraser's own list**: one line per kind the eraser handles
  — what goes, what is anonymised, what stays (entries, time sums) — with the preview's counts
  (*12 comments, 3 page comments, 1 draft will be deleted*), the same words in the mode note and
  in the confirmation, and a test that every kind the eraser handles has a line.

Today: role deletion goes through the plan (`BlockRemoval`: the REMOVE's reach and refusals, the
acknowledgement, *Undo* planning the block back). The erasure's preview answers `lines` from
`PlanErasure` - counted for comments, writings, assignments, entries and held intake, uncounted for
what only the erasure counts - and the mode note and the confirmation list them through one
component (`ErasureLines`). `/trash` lists containers, entries, pages and whiteboards with the same
`purge_after` and `held` and a `kind` filter, which the trash screen offers; a page tree is listed
once at its root, keyed on that page, a restricted page only to whom it admits, and emptying the
trash takes pages and boards too. `TestEveryKindWithARestoreIsInTheOneTrash` holds every
`:restore` to a listed kind (a label's and a page version's restore take nothing out of a trash).
A hub's pages and whiteboards keep no trash list of their own: their *Trash* is a link to
`/trash?kind=PAGE` or `/trash?kind=WHITEBOARD`, the kind in the address and the filter alike; the
per-hub endpoints are deprecated for `/trash?kind=…` since 2026-11-05 and removed with the next
major. Who trashed a page or a board is recorded since migration 0378, so
its row names the person as an entry's does; one trashed before names nobody.

### 5.10 Forms and errors

* An error is drawn **where the field is**: `Input`'s `error` (which sets `aria-invalid` and
  `aria-describedby`), focus moved to the first invalid field (WCAG 3.3.1). A refusal while a
  dialog is open is a `Banner` inside the dialog above its actions, never on the page under it.
  A record keyed by the row's identifier carries per-row errors in a table (a plan's lag field).
* A constraint the server checks and the client knows (a reserved short name, a slug's form) is
  said under the field as the person types.
* **Dates are the reader's**: `Intl.DateTimeFormat` in the reader's locale — month and year for a
  calendar's heading, `dateStyle: medium` for a window, a weekday with every day column's
  accessible name. No ISO string reaches a person. One time format per table (hours as `h:mm` or
  decimal, never both).
* A file control is `UploadField` with variant `button`: drawn as a button, focus ring visible on
  the control (WCAG 2.4.7).
* In-table links use the design system's link style, never the browser's default blue.

### 5.11 Offline, and a change refused later

* Manual time (`POST`, `PATCH`, `DELETE /time-records`) becomes a replica mutation, as the timer
  is, so time can be recorded offline. Built: `time_record` entity mutations, corrections included
  (offline-sync.md §4.4).
* **A refused change can be opened as a draft**: the sync panel offers *Open as draft* for every
  refused mutation, reopening the capture or entry form prefilled from the record with the
  server's field errors shown, and keeps the record until it is sent again or discarded. The
  rejected mutation stores its entity, so a timer's refusal links to `/time`, a vocabulary
  refusal to its screen; a catalogue test asserts every queueable entity has its *what* and *href*
  (`queueplaces.ts`). Built: the refusal keeps the mutation it was, the draft (`RefusedDraft`)
  offers its text fields and the server's reason, and *Send again* queues a new write
  (`SyncEngine.resendRejected`). The push's answer carries the refusal's `params` and
  `field_errors`; a field named by a one-segment pointer (`/title`) shows its reason beside it,
  any other reason stays above the fields (`fieldRefusals`).

### 5.12 Narrow screens

Below `medium` a table draws each row as a stacked card (`Table` `stacked`), as the collection's
list already does; nothing scrolls sideways inside a page.

---

## 6. Motion and liveliness

Rule 6 of the design system stands: motion only in `opacity` and `transform`, through
`motion.<role>` tokens, honouring `prefers-reduced-motion` and `[data-motion="reduced"]`.

**New tokens** (in `tokens.json`, rule 15; the motion build step adds them with their consumers):

| Token | Value | For |
|---|---|---|
| `primitive.duration.stagger` | 30ms | the step between items of a list arriving together, at most eight items staggered |
| `motion.reorder.duration` / `.easing` | `{primitive.duration.slow}` / `{primitive.easing.standard}` | a row or card moving to its new place (FLIP, `transform` only) |
| `motion.reveal.duration` / `.easing` | `{primitive.duration.base}` / `{primitive.easing.entrance}` | content arriving in a section that opened; the section's size changes at once (layout is not animated), its content fades and rises by `--sp-100` |

**Primitives** in `packages/design-system/src/motion.ts`: Svelte transitions `enter` (entrance:
opacity and a short rise), `leave` (exit: opacity and a short fall), `flip` (reorder) and
`reveal`, each reading the tokens' custom properties at run time and collapsing to none under
reduced motion. They are used by `Table`, `ListRow`, `TaskRow`, `BucketColumn`, the whiteboard's
frame list, Today's cards and every product home's list. **Where motion shows**: an entry captured
arrives in its list; a ticked entry leaves its band (after tier 1 of §7 there); a card moved on a
board travels; a period opened reveals its goals; a figure that changes counts to its new value in
the `emphasis` role; a panel opened arrives from its edge.

**Liveliness beyond motion**: live figures on hubs, collections and product rows (§2.5);
avatars of who is here on pages and boards; a timer that ticks; charts on dashboards rather than a
single number. A figure under steady writes is marked *as of <time>* (the owner's fifth answers,
3).

Motion is verified with Playwright, since the in-app browser pane does not tick
`requestAnimationFrame`.

---

## 7. One main screen per product

Each product's main screen in one picture of words; the shared anatomy (§5.1) is assumed.

### 7.1 Pages (wiki)

**Target (the navigation concept, §2.4):** the space's tree is the sidebar's *Contents*, shared with
the hub's whiteboards; the page draws no tree of its own and takes the content region with the page
and its comments sheet (UC-DOC-01 check 6). What follows describes today's screen until the
concept's step 5.

Opens on the space's **home page** (or its first page), never on *Open a page*. Three regions: the
tree with its search at the start (filters — *Changed*, *Only mine* — behind one filter control;
the drafts setting moves to the hub's settings), the page in the middle with a one-row toolbar
(the rest in its overflow), and comments as a side sheet toggled from the head. The title appears
once. *Move to the trash* is in the page's menu, not red in the head. Who is here is an avatar
stack in the head.

**The public link shows what the page shows**: page media are served through the link's token
(`/public/pages/{token}/media/{id}`, only media attached to that page, `img-src` opened to that
path alone); an internal reference renders as its target's title without a link, or as a link only
where the target is itself public. The *Publish* dialog shows a preview of the public page and
lists what will not appear publicly.

As built: an empty space offers the three space templates and a blank page as cards, one press
each; the space's address goes on to its first top page that is no template. The head's row is
the title, who else writes in the live document (readers open no live connection, so they are not
counted), *Comments*, *Share* and the page's menu (new subpage, copy, move, history, links here,
details, the trash last); the side sheet is closed until one of them opens it. On a narrow screen
an open page comes first and the tree folds above it. A link to another page shows that page's
title only, without a link, because a link's token is kept as a hash and cannot be written into
another page; the preview counts what the body names rather than drawing the public document.
A portal article leaves every internal address out of what a requester reads.

### 7.2 Whiteboards

**Target (the navigation concept, §2.4):** a hub's boards stand in its *Contents* beside the pages,
at the top or under a page (UC-CNV-10); the hub's former *Whiteboards* tab becomes *All contents*
filtered to whiteboards, and the gallery across hubs is the product home's.

A **full-bleed canvas** whose controls are islands in its corners and a grouped dock at its foot,
an edit bar above the selection, a session bar at the top centre and sheets closed by default. A
new board opens at once with its templates as a sheet.

As built: the board takes the
content region whole (`page.fill`) and has no head above it; its controls are islands in the four
corners and a dock at the foot, all of them the design system's (`CanvasIsland`, `Dock`,
`CanvasPane`). Top left: back to the boards, the title with its product tile and star, the
connection's state in a glyph and a word (a tick and *Saved* once everything is saved; a longer
state gives way before the title) and the board's menu (put a template, frames, *Pointing here*,
*Who can see this*, export, *Save as template* for whoever may shape the workspace, *Show as a
list* or *Show as a surface*, *Help and shortcuts*, rename, the trash last). Top right: who else is
here as faces, the presenter first (a press lists them, each with *Follow*; following draws a
coloured frame round the board and ends when the reader moves it), *Present*, *Moderate*,
*Comments* with the open threads' count and *History*. Bottom left undo and redo, their
keys in their tooltips; bottom right the frames, the zoom with its menu (in, out, 100 %, fit),
*Fit*, the map on request, which the arrow keys move once it has the focus, and *Help and
shortcuts*, which lists the board's keys. The dock is grouped — move · create · draw · conversation
· insert — one stop in the tab order with the arrows inside, each tool showing its key under its
glyph and in its tooltip (V, H, N, R, T, L, F, P, M, E, C), a reader's dock only select and hand,
the shapes in a fan at their tool; a placing tool springs back to select after one use, a double
click holds it, the hand, the pens and the eraser stay, the held space bar is the hand and Esc leads
back. *Insert* holds the tools used less: a table, a picture or file (the platform's chooser, no
control of its own), a web link, entries, a page's or a board's card, an emoji, a template (not on
a phone) and *Import…*. A selection carries a bar above it instead of a form, a row of its kind's
acts in a fixed order with comment, lock and ⋯ last (`bars.ts`); a right click, a long press or
Shift+F10 opens the same acts as a menu. A task card shows its key, the person it is on, its
status and a tick, live. A running timer, vote, private mode or presentation is one bar at the top
centre for everyone, level with the top islands where it clears them and just below them where it
would touch one; *Moderate* opens the pane that sets them up, *Bring everyone to me* included. One sheet is open at a time and lies over the canvas: comments as
thread cards with the composer at their foot, history as a log, frames as numbered rows at the
corner. On a phone the frames are paged at the top and the sheets wait under ⋯; a finger moves the
board and a pen draws on a tablet. A board opens showing everything it holds, never above its own
size.

A **new board opens at once** (scene `wnew`): every *New whiteboard* — the Create menu, the home,
a hub's *Whiteboards* — makes a blank board and opens it with *How do you start?* as a sheet of the
workspace's templates and then the fifteen shipped ones, *Import…*, *Leave it empty* and the
first-use keys; a
template chosen names an untitled board after it. The contents dialog stays only for a board under
a page and for an import.

The **whiteboards' home** (scene `whome`) is a band (*n whiteboards · n changed today · n open
comments*) over *For you*: *Recently opened* — the boards opened on this device, per account, by
identifier alone and forgotten at sign-out; the last changed where none was — as drawings of their
objects with who made and last changed them (`BoardThumbnail`, also on search hits), a row of
templates, each opening the new board's sheet with it chosen, and the open comments naming the reader, each
opening its board at the thread. *All* lists every board as cards, the last changed first.

The hub's *Whiteboards* lists the boards as preview cards, recent first, each drawing its objects
once on the screen (up to 1,500 objects; a larger or empty board shows its mark); an empty hub
offers the gallery, one press each. The gallery is the workspace's own templates first, then
Blank and the fifteen shipped: three retrospectives (start-stop-continue, the four Ls,
mad-sad-glad), Kanban, Brainstorm, Flowchart, User story map, Mind map, SWOT, Lean canvas, Impact
and effort, Customer journey, Weekly plan, Team agreement and Icebreaker, each with a drawing of
what it puts; an exported board is a folded alternative to a template. On an open board a
template is chosen in the same gallery and put by the dialog's own button.

### 7.3 Inventory: objects and their relations

The product is *Assets* (de *Assets*); its core is the *Inventory* (de *Inventar*), an object
database: it maps any structure as related objects - hardware, software, services, contracts,
locations, anything a process needs - so that processes can be automated over connected information,
not merely an inventory tool (the owner's decision of 2026-11-14). Its words on every screen:
*object* (de *Objekt*), *object type* (*Objekttyp*), *attribute* (*Attribut*), *relation*
(*Beziehung*) and *relation type* (*Beziehungstyp*); an object's cost, supplier and warranty are its
*register record* (*Bestand*, *Bestandsdatensatz*) under *Devices and licences* (*Geräte und
Lizenzen*). "Object" is said only in the help, as the ITIL word for objects in IT operations (*In
IT, objects are also called objects (ITIL)*, the empty inventory's hint); no display text calls an
object an "asset": *Assets* is the product's name.

*Stock* first, with a health summary above it (*12 objects · 2 need attention · 1 review overdue ·
Completeness 100 %*), work-surface §6.10. The operator's former sections - runs, duplicates,
connectors, rounds, the import - are gathered under the tab *Upkeep* (IN-4), drawn for whoever may
run them, the import for a writer only. A lifecycle state is a non-interactive lozenge, never a
bordered pill that reads as a button. An object's page has the entry's shape (IN-2, scene `ci`): one
head with the stage as a step bar and *Change stage*, jump marks, the main column - attributes with
the source of each, the relations as a picture *or* a list (the reader's choice, kept on the device;
a phone opens on the list), the impact both ways, *Work on it* with each entry's reason and *Report
an incident* (IN-3), the register record with the device's life - and the rail with responsibility,
protection need, origin and the saved groups holding it.

As built: the hub's *Inventory* has the tool's head with the trail, the figure from the health read,
*Import* as the secondary act and *New object* as the primary, whose list holds *New connector*,
*New group* and *Start a campaign*, each opening its tab's own dialog once; on a phone the head offers
neither, the stock is read there (UC-AST-01 check 10). The view bar is *Stock · Map · Health ·
Alerts n · Upkeep*, never a second strip; every former section keeps its address under
`/hubs/:id/inventory/` and lands on its tab (`inventoryPlace`): runs, duplicates, connectors,
campaigns and import on *Upkeep*, each drawn alone under *Back to upkeep* with its `#care-{part}`
anchor (a deeper page, so a part's own dialog never opens over another), groups on *Stock* with its saved groups, register and
software on *Stock*'s switch *All objects · Devices and licences n · Software n*, which a reader
reads too (UC-AST-12 check 5); an address the reader cannot reach shows *Stock*. *Stock* is the query
line with the `asset.` keys - narrowed on the device over the hub's loaded objects with the server's
reading of the keys (`data/inventoryquery.ts`), opening on `-asset.stage: disposed` -, the
object-type tree with counts and the saved groups beside it (a select on a phone), and a `DataTable`
of name, type, stage, owner, location, protection and open entries, *List* or *By object type*,
the columns kept on the device. An
empty inventory offers the create and the import, a reader is told how objects arrive. A connector is
a card: its program, its state as badges (*Last run failed*, *No credential yet*, *Switched
off*), when it last and next runs, *Pull now* as its one act and the dry run, the full pull,
*Change* and the credential in its menu; an alert intake shows its address with a line about its
secret. Alerts are a calm table - alert, object, entry, since, count, state - narrowed in a toolbar;
an empty list says how alerts arrive and offers *Set up an alert intake* to whoever may define one,
narrowed to firing it says *Nothing is firing*. An object's
head is a `PageHeader` (trail, object type, lifecycle, *Copy the reference*); its relations are drawn
as what points at it, the object and what it points at, six a side with the rest counted, beside the
list from the expanded width and above it on a phone, hidden from assistive technology because
the list carries every relation with its link.

*Map* (scene `invmap`) shows one service at a time, the worst-standing first by the health's
service scores: *Service: name ▾*, how far below it (*1 step · 2 · 3*), *Only problems* (the ways to
objects with an open entry, a firing alert or found wanting) and *As a list* (§8 of the concept: the
picture's table), the legend at the end. The service stands at the start, what it rests on in
columns by steps, measured curves between them; an object with an open incident is drawn on the
danger surface with the entry's key, a planned change's key beside it, a stage other than *in use*
as a lozenge, and the way from the service down to a struck object dashed - the dash, the key and a
hidden word say it, never the colour alone. Under it *Open on this service* (each entry *via* the
object it names, or *direct*) and *Planned changes*, each with its collisions as the entry's own read
answers them (`readEntryCis`: other entries planned in an overlapping window on an object it names or
reaches, across the hub), so the map and the entry's page never disagree. *All services* keeps the
hub's layered map. The map writes nothing; on a phone the picture scrolls in its own frame and the
cards stack.

*Upkeep* (scene `invcare`, IN-4) is one page of cards: six figures - complete, correct (with the
deviations a source's run held), stale, orphaned, duplicates, without responsibility -, each on the
warning surface when wanting and opening what it counts (*Health*, the runs, the duplicates, the stock
narrowed to `asset.owner: none`); *To do*, one row per problem with one act - *Assign* and *Check* open
the object, *Relate* its relations, *Compare* a deviation beside its run's decision in a Dialog L and
closes it, *Decide* a duplicate pair in today's comparison in a Dialog L -, five shown and *Show all n*;
the open attestation round with its score (no reminder: the server has no act for one) or *Start a
round*, the earlier rounds counted; the open duplicate pairs; and *Sources and runs*: each connector
that brings objects with its last run (*12 read · 1 changed*) and its next, each source a run named
without a connector, and *By hand* - the objects only a person ever spoke for -, a run's decisions in
a Dialog L behind its row, *Connect a source*, *Import*, *All runs*, *All connectors*. The deviations
are rows of *To do* and have no card of their own. On a phone *Upkeep* reads: no act that writes.

**The source definitions stay in the administration** (`/assets/sources`, beside the object types),
not in *Upkeep*: a source's trust order is the workspace's and decides reconciliation in every hub,
while *Upkeep* is one hub's - its connectors and its runs. *Manage sources* in *Sources and runs*
leads there for a STRUCTURE holder.

*Devices and licences* (scene `invreg`) is the register as a calm table - number in the monospace
face, device as *object type · name*, with whom, state, cost aligned to the end, warranty as month
and year on the warning surface once it ended or ends within six months on a device still kept -,
the value issued and the warranties ending beside *Stock*'s switch. A row opens the device beside the
table (its address `?asset=`), on a phone as a sheet that reads: number, name and holder, the
device's life (`AssetLife`, as the object's page draws it), its stock facts and the moves its state
allows as buttons for a writer online - *Back to stock*, *Retire*, *Issue* once a holder or a
stockroom is named, *Dispose of* with its method and certificate in a Dialog M. *Software* is one
table of versions grouped by product.

### 7.4 Service desk and portal

**Target (the navigation concept, §2.4):** a hub's queues are its tool *Queues* in the sidebar, with
live counts from one read of the hub (UC-SVC-03 check 10), and replace the hub's *Desk* tab; the desk
itself is a collection with the desk mark, its head linking *Open portal ↗*; the home's tabs are
*For you · Desks · Reports · Settings*.

**The handler's queue** (mockup: `shell.html`, *Desk*) is the desk collection's default view and
the products row's home: columns key, title, requester, status, priority, **SLA remaining**
(a bar with words and the breach mark, never colour alone), assignee; the queues *Mine*,
*Unassigned*, *About to breach*, *All open* as saved views in the toolbar. Opening a ticket opens
the panel with the status pill and steps, the SLA and triage at the top (§5.6), the requester's
thread with the reply composer, and the internal notes as a tab.

**Setting up a desk** happens at its home's *Settings* tab: calendars, SLA policies, canned
replies, organisations, intake. An empty section offers *Start from the ITIL defaults* (the shipped
template's calendars and policies). The SLA policy form opens from *Add policy* only, with pickers
for types, statuses and priorities, a per-priority table of `DurationInput`s, and keys validated
before saving (§5.4).

**The portal** is the portal shell (§3.5): request kinds as **tiles with a sentence each**, the
form below the chosen tile, the person's requests with translated statuses, and answers from the
knowledge base beside the form as they type.

As built: the desk's home (`/desk`) has a `PageHeader` with the trail, a figure from the queues'
counts (*3 open · 2 about to breach · 2 unassigned*, a count of nought left out) and *New request*
as the primary, which opens the first desk's list, where an entry is captured; each other desk is
in its split. Its tabs are *Queues · Desks · Settings* (`/desk`, `/desk/desks`, `/desk/settings`);
the approvals are *Waiting for your yes* in the places band and no longer a door here. The
queues are a stacked `Table` of key, request (with its desk), requester, status, priority, SLA and
assignee; the priority is the value of the field the policies name, else of `priority`; the SLA
is the requester's goal that breaks first (a team's OLA only where none measures the entry) as a
bar of the time used between arming and the due moment - an approximation, since the calendar's
pauses lie in that span - the words (*1 h 0 min left*, *Breached 18 min ago*, *Paused*, *Kept*)
and a mark, a breach and an at-risk goal on their status surface. Each row reads its goals once
(`/items/{id}/sla`, at most 25 a hub); the query answers none. A hub's *Desk* tab has the same
primary. The settings tab is the workspace's calendars, policies, canned replies, organisations
and report; every form opens in a dialog from *Add …* or a row's pencil, and a policy picks its
types, organisations, priority field and pausing statuses from the workspace's own values, its
targets per priority one `DurationInput` per option of that field, the warning and position
behind *Advanced*. An empty calendars, policies or replies section offers whoever holds
`STRUCTURE` *Start from the ITIL defaults*: the workspace's *Templates* open on the ITIL desk
template's plan (`/administration/templates?template=itil_service_desk`), in words before anything
changes - its whole workspace part, since its policies measure the types, priorities and statuses
that part brings and would measure nothing alone. A desk entry's SLA chips lead its main column, above the
notes; the triage fields stay in the fields beside it. The portal draws its kinds as
`TemplateCard`s with their mark and sentence and *Ask for this*; the form follows only once one is
chosen, focus moving to it, with the articles beside it from the expanded width. A request
shows its status by the name the desk's workflow gives it (`status_name`), else in the words of its
category, never by its key, with when the team last answered in public and the next moment the
desk promised (`last_reply_at`, `next_due_at`; UC-SVC-05).

With the work surface (scene `deskhome`, `deskentry`): the desk home carries one card ***My
deadlines kept*** - a short row per kind of deadline that ended in the window over the handler's own
tickets (first reply, next reply, resolution, each team's OLA by its group), its share and a bar,
worst first, at most three and then *+ n more* opening the whole table; a phone draws only the worst
(`GET /deadlines-kept`, any member, always the caller's own, so no report permission; UC-SVC-02
check 15). A ticket's rail starts with its deadlines, most urgent first, each by what is left or how
long it is overdue, its policy and group by name, its urgency in a word and a mark beside the colour;
*All deadlines as a table* opens the matrix on demand. The composer has two tabs, *Reply to …* and
*Internal note* (drawn apart, its button *Save note*), with the desk's snippets and macros, each
macro saying what it does; the conversation's tabs count the replies and the notes apart. The ITIL
desk template sets the priority from impact × urgency by an automation rule an administrator edits
or switches off (configuration.md, `itil_service_desk@17`), never by a computation of its own.

### 7.5 Plans, sprints and boards

* **The plan** (Gantt): the chart first and full width; the label column resizable, the window
  **fitting the plan's range** by default with *Fit plan*, *Today* and the scale; entries with
  only a due date placed as milestones, an entry with neither in a tray with *Give it dates*;
  dependencies drawn on the chart with an explanation on hover and focus; the tolerance setting in
  *Settings*. **A critical bar differs by more than colour**: a hatch or a thick edge mark checked
  at 3:1 against a normal bar, and *critical* in the row's accessible name. A baseline is
  deleted softly with *Undo* (§5.9). A lag error is drawn at its field (§5.10). The milestone
  sentence is past tense with what was added since (*All done on 2 Nov · 5 open since*), or not
  drawn while entries are open.
* **The sprint**: a board with columns by status category, estimates as inline chips (their label
  visually hidden, no per-row *Save*), dragging from the backlog, the burndown in the head; the
  backlog lists top-level entries.
* **The board**: a template sets where new entries land (the first column) and makes completion
  and the done column one (a ticked card moves to the done column; a card dropped there
  completes), as D-02 says for workflow collections; a column cut at the edge shows a scroll hint.
  As built with the work surface, the server keeps column and completion together at every level
  (domain-model.md §3.5a): an entry's state is one control of two parts, the step and the state -
  in a row and on a card the round mark followed by the column chip on a board without a workflow
  (L1) and by the status chip under one (L2), the mark alone in a list (L0); in the entry head the
  state's lozenge and the step as a labelled button - the same on the list row, the card and the
  entry head. One press of the mark completes (into the done column on a board), or under a
  workflow takes the next step towards done. A board under a workflow names each column's statuses
  and folds the unmapped ones into *Ohne Spalte*, a drop target; there a drop goes through `POST
  /items/{id}:drop`, a choice among several steps opens a picker and a refusal says its reason at
  the card. A board without a workflow writes the column through `PATCH /items/{id}`
  (`bucket_id`), which belongs to the base product and so works with Workflows switched off. *Show as board*, *Back to the list* and *Workflow from these columns* sit in the
  collection's ⋯ and preview the server's dry run first. A collection that keeps columns but offers
  no board says so in its settings under the views, with *Remove columns* - the same switch back to
  a list, whose confirmation says it cannot be undone: a board switched on later starts with two
  new columns, not these (UC-WRK-05 check 13).
* **The default view comes from the template** per collection kind: Kanban opens on the board, a
  classic project on its plan, a desk on its queue, Scrum on the sprint board.

As built: the plan's head says when it ends, how many entries are on the critical chain and how
many have no dates (*Ends 4 Jan 2027 · 10 on the critical chain · 2 without dates*), and
*Within tolerance* where a kept tolerance holds; *Keep as baseline* is its one act while it has
dated entries, and its menu holds *Plan settings* - the time tolerance and the baselines, each
deleted from there behind *Undo*, the deletion sent once the message leaves without it (the
dialog closes so the message is reachable; a closed tab keeps the baseline) - and the exports.
The proposals, conflicts and an exceeded tolerance are banners above the chart. The chart opens on
the whole plan at the finest scale that holds it, starting on that scale's line, with *Fit plan*
beside *Today* and the arrows; the title column has a grip with four token steps. A critical bar
is hatched in the surface's colour (held at 3:1 by the contrast test) and *critical* is in its
row's name; the row under the pointer or the focus draws and says its dependencies more strongly
and is described by them. A due date alone is a milestone that a drag moves without inventing a
start; the entries with no dates are in the tray with *Give it dates*, which opens the entry. A
plan with nothing in it says so and offers its place's list. A lag error stands at its field.
The schedule answers `undated` and `due_only` for this, additively. The sprint is a board of
*Backlog · To do · In progress · Done*, *In progress* holding an open entry the server answers
`started` for (its status of the `IN_PROGRESS` category in a workflow of the workspace, as the
flow metrics count it; a closed sprint keeps its open entries in *To do*). A card's estimate is a
chip with its label hidden, kept by Enter or by leaving it and refused at the chip; a card moves
by its arrow, or carried by a mouse onto the other lane; the head says the days left and how much
of the scope is done beside a small burndown, whose table is folded under the board. The backlog
lists the collection's top-level entries. Not built: a finger carrying a card (it scrolls; the
arrow is its way). A finished collection's or hub's head says *All done on … · n open since*,
counting the open entries created after the milestone (`open_since`); the milestone stays when
entries are added.

The releases follow the same anatomy: the head says how many are planned, the next one and its day
(or that it is late) and how many went out, with *Plan a release* its primary and *Release* and
*Change the release* its acts; the chosen release is a card with its state, its day, its
description and how much of it is done, then its entries and the entries to add, each empty list
saying so. *Delete* (the menu) puts a release in the trash and asks first in a dialog that names
it and how many entries leave it; a missing name or day is said at its field, a refusal inside its dialog. The
roadmap opens, as the plan does, on its whole reach at the finest scale that holds it (months at
the finest) with *Fit roadmap*; its head says the reach, how many projects and how many are at risk
or off track; its critical bars carry their name; a roadmap without projects says what fills it and
leads to the portfolio; its table stacks on a phone.

### 7.6 Time

*My week* first: the days as columns, the running timer in the head, *Record time* as the
primary. The record dialog shows its refusal inside the dialog and field messages under their
inputs (§5.10). **A timer that ran too long** offers *Record until…* with a time picker prefilled
with the start's day at the person's usual end of work, recording the bounded span on the start's
day; *Discard* stays the secondary choice. The absence calendar's heading and days are localised
(§5.10). *To decide* and *Report* are tabs.

As built: the head carries the trail, the week's total and state as its figure (*29:10 this week ·
Open*), *Record time* as the primary and the one timer beside it — *Start timer* while idle (on no
entry, the first kind of work), its ticking minutes with *Stop* and *Discard* while it runs, and,
once it has run past a day, *Timer running since …: more than a day* with *Record until…* in its
place. *Record until…* asks for a time on the start's day, prefilled with the start plus that
weekday's capacity (eight hours without one, never past the day's last minute), refuses a time
before the start at its field, and stops the timer at that moment; the server records the span,
bounded to a day by the stop itself. The tabs are a `ViewBar` (*My week · To decide ·
Report · Absences · My capacity*). Under the week's navigation the seven days are a strip of cards,
each with its total, today marked, a locked day marked in words; pressing a day records on it. The
grid of entries by day is drawn from `medium` up; the records are a table that stacks on a phone,
changed and removed by icon buttons. An empty week, an empty queue and an empty report are §5.5's
empty states; a refusal in the record, correction or send-back dialog is a `Banner` inside it. The
report draws a bar beside each group's total. The absence calendar names its month (*November
2026*) and every day column (*Mon 2*). The running timer names its entry in the head (*On
Checkout form*, the timer's `entry_title`, left out where the reader may no longer read it) and
opens it.

### 7.7 Goals and dashboards

Goals of the current period first, each with its key results as progress bars with their numbers,
the next check-in in the head. The current quarter is there as the default period (§4). The
*Portfolios* tab carries its own heading, never *Goals of …*; the dashboards are Insight's home,
headed *Insight* (§2.2).
**A dashboard from a template carries charts**, not a single number in a table; a widget's empty
state names its real cause (*No capacities or hour estimates yet*, with a link).

As built: the head names the tab it is on (*Goals*, *Portfolios*, or *… of <hub>*)
and, on the goals, the period's figure (*8 goals · 3 need a look · until Dec 31, 2026*); there is no
check-in rhythm to name a next check-in by, so the head says the period's end instead. Each goal is
a card under the goal it serves — its title, status, place, owner, confidence, the goals below, its
progress, and each key result as a bar with its numbers (*82 % of 90 %*, *3 tickets of 1*,
*Reached*). A workspace without a period offers *Start 2026 Q4* — the current calendar quarter,
created in one press by whoever holds `STRUCTURE` — with *Another period…* beside it; anybody else
is told who starts one. Dashboards are cards (name, place, who sees it, widgets). A dashboard
without widgets offers *Add widget*; a widget without rows says why by its source: no goal chosen,
none of its goals readable, or nothing matching its view or its question yet. A portfolio names its
projects' days in the reader's words, stacks its tables on a phone, has *Roadmap* beside *Write an
update* in its head, and offers its first project when empty. Not built: dashboards from a template
— the template catalogue carries no dashboards, so none arrive with charts; a widget's empty state
links nowhere yet.

### 7.8 Agents

The agents as cards with their role, their state, what they may do and their budget; each card's
*Held* count opens their held acts, which also appear in *Waiting for your yes* (§3.3) for the
person who decides. Runs are a tab, newest first, each with its plan in words (§5.4). Adding an
agent starts from its shipped roles.

As built: `/agents` is the agents' one screen, and the administration's and the reader's own
addresses draw the same one. The head names the figure (*2 live · 1 draft · 3 waiting for a
person*) and *Add an agent* as its primary, the split offering the shipped roles (ticket triage,
knowledge draft, duplicate review, object suggestion), each prefilled with its name, what it does and
the domain's default budget — a zero budget allows nothing, and a card whose budget holds a zero
says so. The tabs are *Agents · Waiting · Runs · Settings*, Settings for whoever
administers agents (the kill switch, MCP's registered-only, the models, the metering). A card
shows the role, the person it acts for, the model, what it may do in words, its budget and its
lifecycle presses; its *N waiting* opens the held acts narrowed to it, which is also where Today's
held acts lead. A run reads *Triage helper on an entry · 2 proposals · 1,840 tokens*. An empty
workspace offers the roles; a reader who may not add one is told that an administrator does. A
held act of a shipped role is said in words (`heldActWordsOf`): *Add an internal comment to an
entry* with the comment and *Open the entry*, *Create the page "…"* with its text, *Merge a
duplicate object into the one that stays*. Not built: an act no shipped role makes -
an external agent may call any use case its scopes allow - keeps the use case's name and the
input's keys, and the agent's ledger in its detail shows the names; words for them need a phrase
per use case, which none has today.

### 7.9 A hub's overview

The hub's *Overview* (a row of the hub level, §2.4; no tabs under its head): the collection cards **with their figures** (open, overdue, SLA
breaches, the sprint's or the plan's state), the hub's recent activity, and, where they are on,
one line per product (*3 pages changed this week*, *Sprint 42 · 6 days left*). The dashed card
creating a collection stays.

As built (`HubProductLines`): above the cards, a line for *Plan* (the running sprint ending
soonest and its days left, then the next release; *No sprint running, no release planned* where
neither is), *Pages* (the content pages changed since the reader's week began, in the reader's
zone) and *Inventory* (the inventory's total and what needs attention), each leading to its screen
and drawn only once its read answered; *Whiteboards* (the boards changed since the week began,
drawn only where the hub's list came whole), *Desk* (the desks' open requests and those about to
breach, as the desk's queues count them), *Time* (the reader's own time recorded here this week)
and *Goals* (the goals pursued, and how many of them are at risk or off track), and *Posts* (how
many of the hub's published posts the reader has not read, and the newest one's title, or *Nothing
posted yet*), leading to the hub's *Posts* where POSTS is on there. Below the cards,
*Recently changed* names the five entries of the hub's collections changed last, as the generic
query answers them for the reader.

### 7.10 Integrations

What Hubtask tells and lets in from outside — webhooks and chat rooms, mail, voice assistants, the
AI provider, machines and apps, and a person's own calendar feed and tokens — follows one anatomy:

* **The screen opens on what is connected**, each connection a card with its target in full, its
  state as a badge in words (*Active*, *Paused*, *Switched off after failures*) and, where it
  failed, the failure in words beside the act that fixes it. The head's figure counts them
  (*3 delivering · 1 switched off after failures*).
* **Adding is the head's primary** into a dialog that starts from the kind (a signed event for a
  server, a chat room by its service) and keeps a refusal inside it (§5.10). A secret is shown
  once, with the acknowledgement, and never kept by the screen.
* **Pickers in words, never keys** (§5.4): an event type is offered by what happens (*An entry is
  created*), grouped by what it is about (entries, comments, hubs and collections, columns and
  labels, rules, the inbox); a group is chosen whole by one box, its types one by one behind a
  fold (UX-4).
* **Empty** says what the connection is for and offers the add (§5.5).

* **The column counts only what broke**, on every screen of its section (SideNav's `meta`,
  heard with the row): a pause, a connection never set up or a single failed read is said on its
  card, not counted.

As built, each screen and what its column row counts:

| Screen | Cards and their states | The head | The column |
|---|---|---|---|
| Webhooks (`WebhooksView`) | *Active*, *Paused*, *Switched off after failures*, the failures beside *Switch it back on* | *3 delivering · 1 switched off after failures*; *Add a webhook* | *1 switched off* |
| E-mail (`MailView`, `MailboxSection`) | the mailboxes first: *Reading*, *Last read failed*, *Failing for an hour or longer*, *Off*, a failure beside *Check now*; the intake's settings below | *2 reading · 1 failing*; *Connect a mailbox* (a dialog with the provider's sign-in and the password form) | *1 failing* - the server's `failing`, an hour of failed reads |
| Calendars, in Your settings (`CalendarPushesView`) | *Writing*, *Stopped*, a stopped one's failure beside *Connect again* (the same feed and provider; it replaces the grant), a run that did not go through said while it still writes | *1 writing · 1 stopped*; no add - a push is connected from a view's calendar subscriptions, which the empty state names | *1 stopped* |
| Machines and apps (`MachinesView`) | a service account without a role carries *No role yet*; the apps as before | *2 service accounts · 1 without a role · 1 app*; *Add a service account* or *Register an app*, by the tab, each a dialog | nothing: neither fails on its own |
| AI (`AiSettingsView`) | the head's badge: *An offered model answers*, *Our own model answers*, *Own model set up, its use not yet allowed*, *No model set up*, *Nothing answers: the offered model was withdrawn*, *No AI is used here* | the badge | *Nothing answers* - only a withdrawn offered model |
| Voice assistants (`VoiceView`) | the head's badges, from what is saved: *Spoken entries on/off*, *Alexa connected / not connected yet* | the badges; connecting Alexa stays the console's steps on the page | nothing: a skill that stops answering is Alexa's to say |

Mockup: `patterns.html`, *Connections*. Not built: a person's own tokens (`MyTokensView`) keep
their screen; voice and AI keep their settings forms under the head rather than cards.

### 7.11 Imports

Every import — a spreadsheet, another task app, an issue tracker, a wiki space, a plan, an asset
inventory — is one anatomy of four steps in one dialog, reached from the place's menu (*Import…*,
§2.4), capture's *Import a file*, and the empty state of a product that imports (§5.5):

1. **Where from**: the sources as cards, each with one sentence on what file it takes and where the
   source exports it.
2. **The file**: `UploadField`, its size limit said before choosing.
3. **The check**: the mapping where the source has columns, prefilled from the header, and a dry
   run in words through `PlanSummary` (*Creates 3 collections and 248 entries; 12 rows are left as
   they are*), never a key or a path.
4. **The run and its report**: the job's progress, then what arrived with *Open what arrived*; a
   second import of the same file says *left as they are* in the report.

As built: `ImportDialog` - the sources as cards in four families (spreadsheets, task apps, issue
trackers, wikis and documents), the limit in the file's hint, the check a dry run of the same
upload (`POST /imports` with `dry_run`, backup-restore.md §9) said through `PlanSummary` and marked
stale when the mapping changes, the report in the same words. A door into capture's import may
name one source (opened on its file, *Back* offering every source) or a family (only its cards
until *Every source*): the pages space's empty state offers *Bring in a wiki* on the wikis and
documents, and a hub without collections offers the import under *Create collection*.
`PlanImport` (offered by an empty plan) and the asset `ImportFile` follow the same four steps:
the project file's two formats or the defined file sources as cards, the file with its limit,
the check - the plan's said with the format the file was read as, which wins over the card; the
assets' with the column mapping, checked at once where nothing is left to set and stale when it
changes -, and the report with *See the plan* or *Open the inventory*. Mockup: `patterns.html`,
*An import*.

---

### 7.12 Posts

A post is a page with a date (domain-model.md §3.8; UC-DOC-17, UC-DOC-18), written in the pages'
editor and read in the pages' reading layout, so it needs no editor or reader of its own. Posts are
a module of their own, POSTS, switched like every module (§2.8, UC-INS-21) and needing no other
product, the Wiki included: switched off, a hub's *Posts*, the column's section, its overview tile,
*Today*'s *New for you* and the posts' search kind are gone, and every post operation is refused
with `module.off`. A hub's
posts are its *Posts* (`/hubs/{id}/posts`): the featured ones first, then newest first, each with
its cover, excerpt, writer, date and reading time, narrowed by *All · Unread · By me · Scheduled*
(*Scheduled* only for its writers). Writing starts from *Blank* or a post template; *Publish* asks
when (now or a day and time ahead), for whom (the hub, or some of its groups), how long it stays on
top, whether it is discussed, whether followers are told and whether readers are asked to confirm
by a day. A reader asked to confirm sees a band with *Read and understood*; the writers alone see
who has seen it and who confirmed, and may remind the rest. The discussion is replies one level
deep with four fixed reactions. The hub column's foot lists the newest (§2.4) and *Today* the
unread ones (§3.3); a person follows a hub's posts from its *Posts*.

## 8. The administration and the installation

### 8.1 The overview is the front door

The administration's first screen (UC-ID-24) opens with **Getting started**: a checklist of only
what this workspace still needs, each step one press to its screen, each ticked by the state it
checks — *Invite people*, *Choose your products* (the starter's dialog or *Products*), *Connect mail*,
*Set up sign-in*, *Back up every night*, *Add a support contact*. It disappears when done and can
be reopened from the overview's menu. Under it, what needs attention (UC-ID-24 check 1), each
degraded thing rendered as §8.4's banner and list.

### 8.2 The column, by need

The six groups of `configuration/ui.md` §1 stay. Inside them:

* **A product's settings live at its home** (§5.1, *Settings* tab): the service desk's, the CMDB's,
  time's and the agents' screens move from the administration column to their product home's
  last tab, their old addresses replaced by the tab (`movedTo`). *How we work* keeps *Templates*,
  *Products* (each product's card of §2.8 and *Settings* linking to the product's tab),
  *Types & workflows*, *Calendars & SLAs* where shared by several products, *Rules*. The level
  editor, *Levels*, stands after *Workflows* where Workflows' option *Own levels* is in use
  (UC-WRK-47); a hub's own levels are a section of the hub's settings.
* **Every row is drawn** in its group — link types, rule runs, presets, limits, machines and
  apps, voice and webhooks included; no row hides under a *More* (§8.9).

### 8.3 Specific screens

* **Backup**: the empty state is one guided act, *Back up this workspace every night*, creating the
  local target in the backups volume and a daily schedule with the trial restore and the default
  retention; then a clearly marked suggestion to add an off-machine target. The schedule form uses
  `FrequencyPicker` and `ZonePicker`, the raw rule behind *Advanced*.
* **Mail**: the words say who: *Mail from others is filed as written by <the intake owner's
  name>, with the real sender shown on the entry*, with the name rendered; the mailbox hint says
  *New mail arrives within seconds; Hubtask takes only mail that arrives after you connect and
  moves each filed message to the folder "Hubtask"*. English and German in step.
* **People**: the last mail to a person shows its delivery state on the row — queued, sent,
  failed with its message and time. *Renew* offers *Copy invitation link* where mail is configured
  too: it is a renewal that returns a link instead of queuing a mail, behind step-up, audited, and
  it cancels the queued delivery, so the earlier link dies and the mailed token never kills the
  handed-over one (identity.md §12, "Never both", holds). A self-hosting alert fires when
  `hubtask_notification_failures_total` rises above its threshold for a period.
  Today: each row shows the last mail's state, time and failure (`POST
  /accounts:invitation-deliveries`): the invitation by the queue's invitation job until it has
  recorded the mail, then by the invitation notification - sent, failed or suppressed with its
  reason, or withdrawn for a link -, or, where it is newer, the person's last notification of any
  other kind with its `category` and its delivery job's failure (*Last mail (a comment) sent …*).
  While the person is invited and has not accepted, no other mail takes the invitation's place,
  a newer failed one neither: the row shows the invitation job, else the newest invitation
  notification, also once the queue has cleared the job; only with no invitation mail on record
  (an installation that sends no mail, an invitation older than the records kept) the last other
  mail (UC-ID-14 check 8). *Copy invitation link* where
  mail is configured is `delivery: LINK` on the renewal, behind step-up and the role ceiling,
  audited as `LINK`; it cancels the waiting invitation job and delivery and sets the unsent record
  aside, and is refused (`accounts.invitation_mail_sending`) while a delivery is being sent, since
  a detached delivery cannot be stopped mid-send. Whoever holds `MANAGE_MEMBERS` also sees each
  person's address in its own column (*No address* for a managed account) and *Reset second
  factor* only on a row whose person holds an authenticator app (`POST /accounts:sign-in-details`;
  `AccountSummary`, which every member reads, carries neither).
* **Erasure**: §5.9.
* **Changes and drafts**: `PlanSummary` everywhere (§5.4).

### 8.4 The installation

* **Health in words**: each degraded feature is rendered through the catalogue — its name, the
  reason code's message, *since <relative time>*, and a link to the runbook or the settings page
  that fixes it. An *Upgrade* row shows the product version, the schema state (*up to date*,
  *waiting for migration*, *the database is newer than this version*) and whether instances
  disagree, from the report's `migration` object. The backlogs (`job_queue_depth`,
  `dead_letter_total`, `outbox_lag_seconds`, `webhook_retry_backlog`) are count tiles in a
  warning tone above their alert's threshold, each linking to the journal or the dead letters. The
  *What this level will hold / Later* section is removed. The same banner-and-list pattern on the
  workspace's overview. A component test covers the degraded and backlog states.
* **Workspaces with their use**: columns for people, entries and stored bytes, and a *near or at a
  limit* badge — counts, never content — sortable, with an *At a limit* filter. The limit dialog
  shows each quota's current use beside its field and warns where a value is below it (*refuses
  the next creation, removes nothing*), previewed like the plan move's dry run. *Usage* is a row
  over `/admin/usage` once metering is on, with an empty state saying how to switch metering on.
* **The same anatomy as the workspace's**: *Templates* (offer, withhold, lock a default per plan),
  *Modules* (the installation's switch and lock) and *Configuration file* (the instance file in
  force, read-only in enforce mode) as rows, reusing the workspace's components at this level.

### 8.5 Getting started, as built

Mockup: [`administration.html`](./user-experience/administration.html), *Getting started*. The
overview's checklist is one card above the others, drawn for a reader who may act on at least one
of its steps, and only with the steps that reader may act on — the permission the step's screen
writes with:

| Step | Shown to a holder of | Ticked when |
|---|---|---|
| *Invite people* | `MANAGE_MEMBERS` | the workspace holds more than one person |
| *Choose your products* | `STRUCTURE` | a module is switched on |
| *Connect a mailbox* | `AUTOMATION`, where the service desk is on | a mailbox is connected |
| *Set up sign-in* | `STRUCTURE` | a sign-in provider of the workspace's own is connected, or a second factor is required |
| *Back up on a schedule* | `DELETE_CONTAINER` | an enabled backup schedule exists |
| *Add a support contact* | `STRUCTURE` | the workspace names a support contact |

Each step is a sentence of what it gives, a tick or its one press, and a figure *n of m done*.
The card waits for every read it needs before it draws, so a step never flickers from open to
done; a read that is refused or fails leaves its step out rather than open. When every shown step
is done the card is gone. *Hide the first steps* puts it away for that reader in that browser, and
the overview's menu offers *Show the first steps* again — a convenience of one reader, so it is kept
in the browser, not on the server.

### 8.6 Changes and the configuration file

Mockup: `administration.html`, *Changes*. *Changes* answers two questions in this order: **what
waits for a person's word**, then **what was changed**. Everything else on it is for the expert
and folds (UX-4).

* **Waiting for your word** joins the changes an agent proposed and the drafts not yet published,
  each as its plan in words (§5.4) with its acts. Where nothing waits, one settled line.
* **Versions**: newest first, each with when, how it came (*proposed by an agent*,
  *from the template …*, *a rollback to version n*) and *Roll back to this* as a plan first.
* **Advanced**, folded under one `Disclosure`: comparing two versions, the sandbox, an agent's
  right to apply, and **the configuration file** in force (read-only, with *Copy*). The fold
  opens by itself where the sandbox exists, so nothing that is running is hidden.
* Every settings page keeps *View as file*, its own part of the same document (A10); the page
  names nothing the file cannot hold. *Products* shows the document's `modules` section.

As built: a proposal's preview, the sandbox's promotion and a rollback say their plan through
`PlanSummary` (`planLines`: each refusal, then each change, as the block's word and name), and a
plan's reach names the block (*workflow "service"*, a module by its product) instead of its key
path; a version or proposal names its template by name, not as `key@version`. Only the folded
comparison and the configuration file in force show the document's text.

### 8.7 Roles and view as

Mockup: `administration.html`, *Roles*. Roles are *People*'s third tab, *Who may do what* its
fourth, as built.

* **A role is said in what it lets somebody do**, never as a list of permission keys: the shipped
  roles first, each card with its permissions as words, then the workspace's own roles with
  *New role* as the tab's primary act. Deleting a role goes through its plan (§5.9).
* **Each role card says how many people hold it** at the workspace — counted from the
  workspace's memberships once they are read completely, so a count is never a first page's.
* **Who may do what** takes a person, a place and a permission and answers in words, with why.
  *View as* on a person opens their answer; *See their screens* starts a read-only view as them
  (UC-ID-29) under `ViewAsBanner`, which names them, says that nothing can be written, and offers
  *End the view* in one press.

### 8.8 Your settings

*Your settings* stays a section of its own with its four groups (*You*, *What you are told
about*, *How you get in*, *What may act for you*; ADR-0065 decision 3). Its pages follow §5.4: a
single on/off switch saves at once, any other change saves through the save bar. A value the
person leaves to the workspace names the workspace's value in the choice itself (*Use the
workspace's — English*), so leaving it says what it means.

### 8.9 The column, backup and the installation, as built

* **The column has no *More*** (§8.2): every row of the administration and of the installation
  is drawn, advanced or not, so a reader never looks for a screen behind a fold. The owner
  withdrew the folding of the advanced rows on 2026-11-20; the palette lists the same rows.
* **Backup's guided start** (§8.3): the empty screen's one act adds a target in the installation's
  backup volume (`LOCAL`, path `workspaces`, encrypted) and a schedule on it as
  `backup-restore.md` §4's example — incremental every night at 3:00 in the browser's zone, full on
  Sundays with the trial restore, the server's default retention, told of a failure and of the
  first success after one. The first run is full, since an incremental schedule promotes its first.
  Where every target lies on this machine, a marked suggestion asks for a second one elsewhere.
  The whole-workspace download moves under the schedules.
* **The installation's health** (§8.4): each degraded feature by its name (*Search by meaning*,
  *Files and images*, *Mail and notifications*, …), the reason code's message and *since*, with a
  way to the installation's screen where one changes it (the AI models); mail, storage, the bus and
  the database are set where the process runs and carry none. The *Upgrade* row shows the version
  and the schema state from `migration.status`; whether instances run different versions is not in
  the report and is not drawn. The backlogs are tiles; only two take the warning tone, because only
  two alerts can be read from one count: a failed job waiting (A-07) and the outbox past a minute
  (A-05). A-06 and A-09 fire on a trend over a window, so their tiles claim no threshold. The
  workspace's overview and the frame's notice name features the same way.
* **Workspaces with their use** (§8.4): a row near or at a limit carries *Near a limit* or *At a
  limit* from `/admin/quotas`, which names every workspace at 90% or more; the limits dialog shows
  *In use now* beside a quota the answer carries and warns, before saving, where a ceiling is typed
  below it. *Usage* (`/instance/usage`, an installation of many) lists each workspace's people,
  entries and stored bytes on the latest of the last thirty days; while metering is off it says the
  operator switches it on with `hubctl admin settings set metering on` or the instance file, since
  *Defaults* has no metering switch.

### 8.10 The settings shell and the products' settings, as built

* **The settings shell** (§5.4) is the design system's `SettingsLayout` (page-system §7.3): the
  section list at the start, one section at its own address with its save bar, the list alone and
  a section with *‹ back* below `expanded`. Each screen holds the leave guard (`frame/leave.ts`,
  `LeaveDialog`) over its unsaved values. The web app's first shell, `lib/settings/SettingsPage`,
  is gone; Mail, Voice, Retention, Backup, the workspace, Sign-in, AI, the place settings and the
  products' settings stand on the layout, held by `build/pagekinds.test.js`. One section per
  address everywhere (page-system D-2): the section list says each section's state, and from
  `expanded` down to `medium` the list and a section are two pages (D-4). An administered object
  is no longer edited in a side panel beside its list: it opens as its record page or a dialog by
  the ladder (D-3, `design-system.md` §11.8); the entry's panel beside a collection stays. *Advanced* is not
  folded on Mail, Voice, Retention, Backup and the workspace: none has a setting the direction names as advanced, and Mail's filing order and
  handles are what a newcomer reads to send mail in.
* **A product's settings at its home** (§8.2): the service desk's, the inventory's,
  time's and the agents' screens left the administration column. Each is its home's last tab, a
  settings page of its own whose section list replaces the home's tabs, without the home's create
  act and with the product in the trail (page-system §9.6, PS-2), each section at `?section=` -
  `/desk/settings`, `/assets/settings` (the assets home now *Inventory · Settings*, offered to
  whoever reaches the administration, as its door before), `/time?tab=settings` (to a holder of
  `STRUCTURE`, `APPROVE_TIME`, `MANAGE_COSTS` or `MANAGE_MEMBERS`), `/agents?tab=settings` - and
  the old administration addresses replace themselves with the tab. The module card's *Set up*,
  the settings search, the configuration drafts and the software register lead there. *Modules*
  carries *<Product> settings* beside a switch that is on, at the workspace, to a reader the home's
  *Settings* tab is offered to (`product/switchedon.ts` `settingsOf`).
* **Pickers in words** on the backup screen: a target's kind (*A folder on this server*, *A
  server over SFTP*, …) and an archive's mode (*Full*, *Changes since the last*) instead of the
  contract's keys.

### 8.11 A product's first visit and the installation's anatomy, as built

* **A product's first visit** (§4): while no hub uses the product, its empty home (`ProductEmpty`
  on the product home and the desk's home) offers beside *Create hub* the catalogue's templates
  that switch it on in their document (`modules.<product>.switch: ON`), with a hub part, Hubtask's
  first, three at most (`product/templates.ts`). One press opens *Create hub* on that template: the
  hub's name, the template's questions, its sample entries and what its workspace part sets up in
  words (where the workspace has not taken it); *Create hub* makes the hub with the template's
  parts in one transaction (`POST /containers:from-template`), so a refused part leaves no hub, and
  opens the template's main product in it. Workflows, which every shipped template switches on,
  offers none. The template chosen names the hub until the reader types a name (another choice
  renames it, a typed name stays). Not built here: a preview per template; the assets have no
  shipped template that switches them on, so their home offers none.
* **Creating a hub** (§5.2): the dialog draws the gallery - *Simple* (the workspace's default and
  the presets), then the catalogue's templates with a hub part by the families of
  `configuration.md` §9, placed by key on the client (`workspace/hubGallery.ts`, the contract
  carries no family), a published one under its origin. The catalogue is offered to whoever holds
  `STRUCTURE` on the workspace, which its read asks; a private hub's creator sees *Simple* alone. A
  template chosen is taken with the hub as above, one server-side apply: the questions, samples and
  plan are the starter's own fields (`workspace/TemplateTakeFields.svelte`). At an existing hub's
  (or collection's) *Templates*, where the workspace has not taken the template yet, the plan
  dialog shows the workspace's part first and, once applied, the place's own - two applies in one
  dialog; at a hub the workspace's apply names that hub (`module_hub_ids`), so the products it
  switches on are on there too. Each card says its sentence (`app.templates.summary.*`, one per shipped template) and
  folds its *Preview*. At a hub's or a collection's *Templates*, a template whose workspace part
  the workspace has not taken (the list's `workspace_first`) offers a reader who may not change
  the workspace no *Take*: its card says *Ask an administrator to add it* with the names of the
  workspace's holders of a role with `STRUCTURE`, read from the workspace's memberships (no names
  where the reader may not read them).
* **The installation's anatomy** (§8.4): *Templates* (`/instance/templates`, the installation's
  presets, on an installation of many workspaces), *Modules* (the settings' *Modules* area,
  `/instance/settings?tab=module`) and *Configuration file* (`/instance/configuration-file`, every
  value in force as the document with its source and lock, read-only, naming the file where it is
  enforced) are rows of the installation's column. The presets left the end of the settings screen.
* **The workspaces' *Limits* filter** (§8.4): *Near or at a limit* and *At a limit* narrow the rows
  read so far, since the list's read takes no such filter; where more remain, a line says how many
  of `/admin/quotas`' whole answer are read and *Show more* stays. The people, entries and bytes
  columns stay on *Usage*, which reads them per workspace and day only while metering is on.

---

## 9. What this changes elsewhere

Recorded as **decision (owner, 2026-10-31: build the UX direction)**. Each change lands in the
build step that implements it (§11), in the same pull request as its code and test, so no document
claims what the code does not do.

| Document | Change |
|---|---|
| UC-WRK-30 check 5 | The first person is asked once what they use Hubtask for, from the template catalogue's families; the chosen template is applied with its modules and marked samples; they can skip it, and everything made can be renamed, changed or removed |
| UC-WRK-34 | A new check: where a product is on, Today shows its band (*Needs your answer*, *Waiting for your yes*, *Time today*, *Sprint*) fed by the product's own reads, and none where it is off |
| UC-IMP-03 | A new check 7: the import dialog checks the file by a dry run and says its plan in words before the import; *Where it ends* no longer says there is no preview (§7.11) |
| UC-INS-21 | Unchanged: a new workspace still starts with no module on (check 1); a template switches a module on only by the person's choice |
| `design-system.md` §11.3 | Five bands (§2.1); the account group's rows (§2.3) |
| `design-system.md` §11.8 | A hub's and a collection's tab strip (§2.4); the head's secondary actions are the place's own; creating a hub from a template (§5.2) |
| `design-system.md` §8 | The onboarding order (§3.1) and product tours (§3.4) |
| `design-system.md` §4 | `PlaceTabs`, `TemplateCard`, `TemplateGallery`, `PlanSummary`, `Disclosure`, `DurationInput`, `ZonePicker`, `FrequencyPicker` join their waves; `EmptyState`, `ErrorState`, `UploadField`, `Table` gain what §5 names |
| `voice-and-tone.md` | The navigation words (§2.7); refusals name what next (§5.8) |
| UC-INS-21, UC-WRK-06, UC-SVC-03, UC-DOC-01, UC-WRK-01 | The navigation concept's approval (2026-11-07): check 11, check 8, check 10, check 6 reworded, *Where it ends* on dragging (`backlog/navigation/README.md` §12) |
| `design-system.md` §4, §11.3, §11.8, §11.9, §11.10 | The navigation concept: `ViewBar` for `PlaceTabs`, the two levels, the hub screen without a strip, the sidebar's drag, the preferences (ADR-0100) |

---

## 10. The findings and where they are answered

The role reviews and the walks of 2026-10-31 and 2026-11-01, by number.

| Findings | Answered in |
|---|---|
| 1, 10, 26, 31, 40, 45, 46, 63, 69, 84 — products in four kinds of places | §2.1–§2.4 |
| 2, 25, 39, 47, 61, 70, 85 — the first start offers no product | §3.2, §3.3 |
| 3 — the administration shows everything at once | §8.1, §8.2 |
| 4 — a screen after a deploy blames the connection | §5.8 |
| 5, 22 — health shows raw codes, hides migration and backlogs | §8.4 |
| 6 — a failed SAML sign-in ends on JSON | §5.8 |
| 7 — a public page shows no images | §7.1 |
| 8, 33 — refusal codes without catalogue entries | §5.8 |
| 9 — the erasure dialog contradicts itself | §5.9 |
| 11, 38, 43, 51, 66 — empty states differ and give no next step | §5.5, §4 |
| 12 — a timer left running loses its time | §7.6 |
| 13 — the whiteboard's file control has no focus | §5.10 |
| 14 — a baseline is deleted in one click | §5.9, §7.5 |
| 15 — critical bars by colour alone | §7.5 |
| 16 — raw ISO dates | §5.10 |
| 17, 74 — a new board starts empty, the canvas is squeezed | §7.2, §5.2 |
| 18, 29 — errors far from their field or behind a dialog | §5.10, §7.6 |
| 19 — mail wording | §8.3 |
| 20 — backup asks for an RRULE | §8.3, §5.4 |
| 21 — operators see no usage | §8.4 |
| 23 — plans show raw codes and paths | §5.4 |
| 24 — deleting a role skips the plan | §5.9 |
| 27, 53 — search finds only entries | §5.3 |
| 28 — a requester is told they have no access | §3.5 |
| 30 — a refused offline change cannot be recovered | §5.11 |
| 32, 89 — "switched off here" gives no way forward | §2.8 |
| 34 — no delivery state of invitations | §8.3 |
| 35 — refusals show raw identifiers | §5.8 |
| 36 — three trashes | §5.9 |
| 37 — no way to get help | §5.8 |
| 41 — Today covers only due tasks | §3.3 |
| 42 — the SLA form asks for keys and minutes | §7.4, §5.4 |
| 44, 48, 57, 68 — no showcase workspace, no written direction | §3.6; this document |
| 49, 60 — templates are applied afterwards, on three screens | §5.2, §3.2 |
| 50, 62 — switching a module on gives no next step | §2.8, §3.4 |
| 52 — create is in a different place on every screen | §5.2 |
| 54, 67 — invented navigation words | §2.7 |
| 55 — settings save in four ways | §5.4 |
| 56 — no motion | §6 |
| 58 — hub and collection settings differ | §5.7 |
| 59 — the installation lacks Templates, Modules, Configuration file | §8.4 |
| 64 — the tour and the starter open together | §3.1 |
| 65 — template content in English only | §4 |
| 71 — every collection opens as a list | §7.5 |
| 72, 86 — the desk is a to-do list | §7.4, §5.6 |
| 73, 92 — sprints are a form | §7.5 |
| 75, 91 — the plan is hard to read | §7.5 |
| 76 — the wiki opens empty | §7.1 |
| 77 — assets show eleven tabs | §7.3 |
| 78 — the hub page is inert | §7.9, §2.5 |
| 79 — Kanban columns and completion disagree | §7.5 |
| 80, 95 — hub names break mid-word | §2.5 |
| 81 — errors show raw references | §5.8 |
| 82 — dashboards are dull, numbers inconsistent | §7.7, §5.10 |
| 83 — entry keys differ in form | §5.6 |
| 87 — internal keys shown to requesters | §5.6, §5.2, §4 |
| 88 — the template catalogue is a wall of cards | §5.2, §5.4 |
| 90 — the form editor is a long modal | §5.4; the concept's two-pane form builder (`configuration/konzept.html`) is the binding look |
| 93 — default-blue links | §5.10 |
| 94 — the portal looks internal | §7.4, §3.5 |
| 96 — tables scroll sideways on phones | §5.12 |
| 97 — reserved short names said only after submit | §5.10 |

Nothing in the findings is left unanswered. Dashboards leave Goals for the product Insight
(§2.2).

---

## 11. Build list

In this order; each step is one concern, lands its use case changes (§9), its tests and the
section of the design system it changes, and is walked against the mockups before it is done.

**The shell**

1. Navigation: the five bands, the products band from `modules_on`, the account menu reduced,
   *Administration* in the column, the words of §2.7 with synonyms; the navigation test (§2.1).
2. Product homes' routes (`/plans`, `/pages`, `/whiteboards`, `/desk`, `/assets`, `/agents`) with
   `ProductHome`, `/notes` moving to *Pages › My notes*; `PlaceTabs` in the design system.
3. A hub's and a collection's tab strip; `moduleActions` out of the head and the place menu; the
   tree's mirrored rows, figures and one-line names (§2.4, §2.5).
4. Module switched on and off: the follow-up card, the *new* mark, the neutral module-off screen
   with its way forward (§2.8).

**The shared patterns**

5. Motion tokens and `motion.ts`, used by `Table`, `ListRow`, `TaskRow`, `BucketColumn` (§6).
6. `EmptyState` slots and `ProductEmpty`; the route-table test and the lint (§5.5).
7. Create: `PageHeader`'s split primary everywhere, `TemplateCard` and `TemplateGallery` in the
   design system, the lint (§5.2).
8. Refusals and failures: `readable()` parameters, references behind *Details*, the catalogue
   gate with the missing codes, `ErrorState` `updated` in `LazyView`, the SAML redirect, Help
   with its support contact (§5.8).
9. Forms: field errors and dialog banners, `Intl` dates, `DurationInput`, `ZonePicker`,
   `FrequencyPicker`, `UploadField` `button`, links in tables, `Table` `stacked` (§5.10, §5.12).
10. Configure: `SettingsPage`, `Disclosure`, `PlanSummary` on every planning screen; Mail, Voice,
    Retention, Backup schedule and Webhooks onto the shell (§5.4).
11. Find: the search fan-out with kind tabs, palette sources per module and the settings source
    (§5.3).
12. Destructive acts: the one trash, role deletion through the plan, soft baseline deletion,
    erasure lines from the eraser's list (§5.9).
13. Offline: manual time as a replica mutation, *Open as draft* (§5.11).

**The first start**

14. The onboarding coordinator, the template-led starter with one server-side apply, samples on;
    UC-WRK-30 check 5 (§3.1, §3.2).
15. Today's product bands and *More in Hubtask*; UC-WRK-34's new check (§3.3).
16. Tours: the base tour's new step, product tours, first-visit `CoachMark` (§3.4).
17. The requester's way to their portal and the portal shell (§3.5).
18. Template content as message codes (§4).
19. `hubctl workspace demo` and the R3 walk over every product home (§3.6).

**Each product**

20. Service desk: the queue, the ticket panel's order, the setup in *Settings* with pickers, the
    portal tiles (§7.4, §5.6).
21. Plans: the chart first, critical bars, baselines, sprints as a board, Kanban completion,
    default views by template (§7.5).
22. Pages: the home page first, the three regions, the public link's media (§7.1).
23. Whiteboards: the full-bleed canvas, side sheets, the create gallery (§7.2).
24. Assets and CMDB: *Stock* first, *Upkeep*, lozenges (§7.3).
25. Time: *My week*, the record dialog, *Record until…* (§7.6).
26. Goals and dashboards: the default quarter, charts in templates, headings (§7.7).
27. Agents: cards, held acts, runs (§7.8).
28. A hub's overview with its figures (§7.9).

**The administration**

29. The overview's *Getting started* and the column without a *More*; products' settings moved to their
    homes (§8.1, §8.2).
30. Backup's guided start, the mail wording, delivery state and *Copy invitation link* (§8.3).
31. The installation: health in words, the upgrade row, backlogs, usage, *Templates*, *Modules*,
    *Configuration file* (§8.4).

**The connections**

32. Integrations: cards with their state in words, the add as a dialog, event types in words
    (§7.10).
33. Imports: one four-step anatomy with the dry run in words (§7.11).

**The administration's first steps, changes and roles**

34. The overview's *Getting started* card with its steps by permission (§8.1, §8.5).
35. *Changes* in two questions, the expert's parts folded (§8.6).
36. Each role card's holders (§8.7).
37. Your settings name the workspace's value they leave a choice to (§8.8).

**The navigation concept** ([`backlog/navigation/README.md`](../backlog/navigation/README.md))

38. *Kompass*, built whole on one branch in its own eight steps: contracts, design-system pieces,
    the two levels, the screens, mobile, moving, proof (§2.1, §2.4, §2.6, §2.9, §2.10). It
    supersedes item 3's tab strip and mirrored rows.
