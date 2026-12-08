# What each kind of user switches on — a study by use case, 2026-11-23

The question: which capabilities does every hub need from the first minute, which belong together
as a product somebody switches on because it does a job, and which details inside a product
somebody wants to leave out? Answered by walking twelve situations through Hubtask, from a private
person to a provider, as the person who uses the hub and as the person who administers it.

Sources: the inventories of today's products ([`inventory-work-2026-11.md`](./inventory-work-2026-11.md),
[`inventory-suite-2026-11.md`](./inventory-suite-2026-11.md)), the personas and deployments of
`docs/vision/`, what standards and law require ([`standards-baseline-2026-11.md`](./standards-baseline-2026-11.md)),
what the market buys as add-ons and complains about ([`marketplace-2026-11.md`](./marketplace-2026-11.md)),
and how other products compose a space ([`composition-2026-11.md`](./composition-2026-11.md)).
The situations are typical, not measured: each is built from a persona and a deployment of
`docs/vision/` and checked against the use cases that serve it. Where a need has no use case
today, the table says *new*.

## 1. The twelve situations

| # | Who (persona, deployment) | What they do in a hub | What they need | What they must not meet |
|---|---|---|---|---|
| S1 | A person alone (PE-person, D1) | shopping, to-dos, recipes, a trip, a renovation | lists with dates, reminders, repeats; notes with check lines and pictures; a board for the renovation; a calendar | types, statuses, schemes, any word of administration (D1 needs) |
| S2 | A household (PE-owner, PE-child, D2) | shared shopping, chores, holiday plan, the family's papers | the same; people on entries; private hubs; a child's partial access; a note pinned for everyone | anything the parent did not choose; AI acting on children's data |
| S3 | A club board (PE-member, D3) | events, minutes, decisions, expenses | lists and notes; announcements that members confirm they read; an approval for an expense; a page tree for the statutes | a service desk, sprints |
| S4 | A small agency (PE-planner, D3) | client projects, offers, invoicing hours | projects with phases; time on work with rates and budgets; a timeline; a client-facing request form | ITIL, an inventory |
| S5 | A software team (PE-member, D4) | backlog, sprints, releases, retrospectives, the team's docs | its own levels (epic, story, sub-task), types and a workflow, sprints and estimates, releases, a wiki, whiteboards, links to the code forge | a Gantt with baselines, timesheet approval |
| S6 | A project office (PE-planner, D4) | classic and hybrid projects, programmes | phases, schedule with critical path, baselines and tolerances, milestones, risks and changes as registers, document review, portfolio and roadmap, time and budget | sprints in a waterfall project |
| S7 | IT service (PE-handler, PE-requester, D4) | incidents, requests, problems, changes, the CMDB | a portal and queues, promises on business hours, approvals by a change board, ITIL practices, knowledge articles, the inventory with discovery | posts, sprints |
| S8 | HR, facilities, procurement (PE-handler, D4) | request portals with approvals | a portal with forms, approvals, promises; no ITIL vocabulary | problems, changes, an inventory |
| S9 | Quality and compliance (PE-auditor, D4) | policies, document control, CAPA, audits | pages with review and approval, read confirmations, registers, retention, an audit trail | — |
| S10 | Management (PE-owner, D4) | goals, portfolio, health of the work | goals and key results, portfolios, a roadmap, dashboards over saved queries | the entries' details |
| S11 | The company's administrator (PE-admin, D4) | decides what the company uses | allow and lock products and their parts; AI only with oversight; working time apart from project time; one way to switch for many hubs | a hub that bypasses a lock |
| S12 | A provider and an MSP (PE-platform, PE-operator, D5–D7) | offers plans, reproduces installations | offer products per plan; lock parts; ship bundles; the whole state as a file | per-customer code |

## 2. What every situation uses

Read across the table, these are needed in **all twelve** — the base:

* **Lists**: entries with done and undone, steps below an entry, dates, reminders, repeats,
  people, labels, own fields, comments, files, history, links between entries, a board with columns
  of one's own, views of every layout, capture and the inbox, routine templates, rules,
  notifications, search, import and export, offline.
* **Notes**: a page with a title and a body — headings, check lines, tables, pictures, files,
  links to entries —, its history, search and trash, a line made into an entry, one's own notes.

Two more that the market treats as base and that no situation can do without at some size: an
explanation of who can see what (complaint 3 of the marketplace study), and moving and copying
whole trees (gap 14).

## 3. What groups into a product

A product is worth switching on as a whole when it has its **own audience, its own things and its
own screens**, and when a standard or a method expects its parts together. Eleven pass:

| Product | Situations | Its own things | The standard it answers |
|---|---|---|---|
| Workflows | S5–S9 | types, forms, statuses, approvals, own levels | Kanban's explicit policies; ITIL's request models |
| Planning | S4–S6 | schedule, baselines, sprints, estimates, releases | PMBOK schedule management, ISO 21502; Scrum's sprint |
| Wiki | S3, S5–S9 | page tree, templates, review, publishing, translations | ISO 9001 §7.5 document control; ISO 30401 |
| Posts | S2, S3, S9 | posts, replies, read confirmations | policy acknowledgement |
| Whiteboards | S1, S2, S5 | boards, sessions | — (none formal; accessibility WCAG 2.2 2.5.7) |
| Service desk | S4, S7, S8 | portal, queues, promises, satisfaction, forms | ITIL 4, ISO/IEC 20000-1 |
| Assets | S7, S9 | objects, relations, discovery, attestation | ISO/IEC 27001 A.5.9; ISO/IEC 19770 |
| Time | S4, S6, S11 | records, timesheets, capacity, rates, working time | CJEU C-55/18; German BAG 1 ABR 22/21; GoBD |
| Goals | S6, S10 | goals, key results, portfolios, roadmap | OKR; portfolio management |
| Insight | S5–S10 | dashboards, charts, digests, time in status | — (the market's reporting add-ons) |
| Agents | S5, S7, S11 | agents, their policy, their log | EU AI Act Art. 26, 50; ISO/IEC 42001 |

## 4. What somebody wants to leave out of a product

Inside a product, the situations differ in what they leave out. These are the options:

| Product | S wants it | S does not | Option |
|---|---|---|---|
| Workflows | S8 approvals, S5 none | S5 approvals | *Approvals* |
| Workflows | S5, S6 own levels | S7, S8 | *Own levels* |
| Planning | S5 sprints | S6 sprints | *Sprints and estimates* |
| Planning | S6 baselines | S4, S5 | *Baselines and tolerances* |
| Planning | S5 releases | S4, S6 | *Releases* |
| Wiki | S9 review | S3, S5 | *Review and approval* |
| Wiki | S5 public site | S9 | *Publishing* |
| Wiki | S7 articles for the portal | S3, S9 | *Help articles* (with the desk) |
| Service desk | S7 ITIL practices | S8 | *ITIL practices* |
| Service desk | S4 a public form | S7 | *Public forms* |
| Assets | S7 discovery | S9 | *Discovery* |
| Assets | S9 attestation | S7 small | *Attestation* |
| Time | S4 rates and budgets | S6 | *Rates and budgets* |
| Time | S11 working time | S4 | *Working time* (new) |
| Time | S6 timesheet approval | S4 | *Timesheets and approval* |
| Agents | S11 approval of every act | — | *Every act approved* (on by default) |

Two products are taken whole by everybody who takes them: **Posts** and **Whiteboards** need no
option beyond the product's own settings.

## 5. What the administrator needs (S11, S12)

* **Allow and lock per product and per option**, at the installation, a plan and the workspace —
  and a lock that holds on every way something can be made: a template, a bundle, an embed, an API
  call (the design-systems study names a gap in the market here).
* **Defaults for new hubs**, and the choice of existing hubs when allowing — UC-INS-21 check 13 as
  it stands.
* **One page that shows where each product is in use**, so an allowance is withdrawn knowingly.
* **AI with oversight**: agents off until allowed; every act approved by default; a log kept;
  nothing that scores people (the EU AI Act's Annex III 4(b), from 2 December 2027 for deployers).
* **Working time apart from project time**: a separate option, its own retention, the employee's
  own view.

## 6. What this concludes

1. The base is **Lists and Notes**, whole, in every hub, never switched off.
2. On top stand **eleven products**, each a job somebody recognises. A product switched on brings
   its **standard set** of options, chosen so the product works at once (P-17).
3. **Options** trim or extend a product per hub. Most hubs never open them; the templates set them.
4. **Views** are free and are not a product's.
5. **Allowed** (installation, plan, workspace) and **in use** (hub, and a collection where the
   option is a collection's) are two questions — the split ADR-0109 already made for modules,
   carried to options.
6. Three things move to where the situations put them: **approvals** from the desk to Workflows
   (S3, S8 need them without a desk); **dashboards** from Goals to a product of their own (S5, S9
   need them without goals); **posts** stop needing the wiki (S2, S3 post without one).
7. Four needs have no use case today and are named as following work, not built here: ITIL
   practices beyond the four types (major incident, change calendar), legal working time, test
   management, a public site of pages.
