# Use cases — what Hubtask does, for whom, and how we know

A use case says, in plain language, **what a person can do with Hubtask and what must be true when
they do it**. It is written from the person's side: no table names, no routes, no framework. The
technical operations that implement it — `CreateWorkItem`, `POST /auth/sessions` — are in the
[domain model's catalogue](../architecture/domain-model.md#5-use-case-catalogue-application-layer);
this folder is the layer above them.

The *why* behind every use case is in [`../vision/`](../vision/README.md): the principles it serves,
the personas who act in it, the deployments it must work in.

## Where a use case lives

Filed by **bounded context**, under the same name as the code that implements it in
`core/application/service/`. A session working on sign-in finds the requirements in
`usecases/identity/` and the code in `service/identity/`.

| Folder | Prefix | Context | Code |
|---|---|---|---|
| [`identity/`](./identity/) | `UC-ID` | Accounts, signing in, members, roles, groups, tokens, sign-in providers, sign-in rules | `service/identity`, `service/access` |
| [`admin/`](./admin/) | `UC-INS` | The installation: operators, provisioning workspaces, defaults and locks, limits, plans | `service/admin`, `service/quota` |
| [`work/`](./work/) | `UC-WRK` | Hubs, collections, tasks, work packages, activities; buckets, labels, fields; due dates, reminders, recurrence; templates; views and search | `service/work` |
| [`jumble/`](./jumble/) | `UC-JUM` | The inbox for unstructured arrivals | `service/jumble` |
| [`automation/`](./automation/) | `UC-AUT` | Rules: trigger, condition, action | `service/automation` |
| [`integration/`](./integration/) | `UC-INT` | Webhooks, calendar feeds and CalDAV, OAuth apps, MCP, the API for scripts | `service/integration` |
| [`notification/`](./notification/) | `UC-NOT` | Mail and other channels, preferences | `service/notification` |
| [`media/`](./media/) | `UC-MED` | Covers and attachments | `service/media` |
| [`lifecycle/`](./lifecycle/) | `UC-LIF` | Trash, archive, retention rules, legal holds | `service/lifecycle` |
| [`backup/`](./backup/) | `UC-BAK` | Backup targets, schedules, restore, export | `service/backup` |
| [`privacy/`](./privacy/) | `UC-PRV` | Data subject requests, consent, erasure | `service/privacy` |
| [`audit/`](./audit/) | `UC-AUD` | The trail: reading, verifying, anchoring, exporting | `service/audit` |
| [`suggestion/`](./suggestion/) | `UC-AI` | AI providers and suggestions | `service/suggestion` |
| [`sync/`](./sync/) | `UC-SYN` | Working offline and merging | `service/sync` |
| [`importer/`](./importer/) | `UC-IMP` | Bringing work in from elsewhere | `service/importer` |
| [`workflow/`](./workflow/) | `UC-FLW` | A workspace's own entry types and how its work moves | `service/workflow` |
| [`planning/`](./planning/) | `UC-PLN` | Dependencies between entries and the plan they make: schedule, critical path, baselines, milestones, sprints and estimates | `service/work` (links), `service/planning` |
| [`knowledge/`](./knowledge/) | `UC-DOC` | A hub's pages: writing together, finding, linking, versions, comments, export | `service/knowledge` |
| [`whiteboard/`](./whiteboard/) | `UC-CNV` | A hub's whiteboards: drawing together, notes made tasks, cards of entries, export, arranging, sessions with votes and a timer, history, comments | `service/whiteboard` |
| [`assets/`](./assets/) | `UC-AST` | The inventory, an object database: a hub's objects - hardware, software, services, contracts, locations, anything a process needs - related to each other, so that processes can be automated over connected information, not merely a list of what is owned; object types, relations, compliance fields, one reconciliation for every source, files, duplicates, impact, health | `service/cmdb` |
| [`servicedesk/`](./servicedesk/) | `UC-SVC` | The service desk: business calendars, SLA policies and the clocks they run on an entry, queues, internal notes, the requester portal, canned replies and macros, satisfaction, approvals | `service/servicedesk` |
| [`timekeeping/`](./timekeeping/) | `UC-TIM` | Time: records and the timer, a person's week handed in and approved, the locked period, reports, estimates against actuals, the export to accounting, capacity, absences and the workload, cost rates and budgets | `service/timekeeping` |
| [`goal/`](./goal/) | `UC-GOL` | Goals and insight: periods, goals with key results fed by check-ins, views and linked entries, check-ins and grades, portfolios with their health and updates, dashboards over the summaries | `service/goal` |
| [`agent/`](./agent/) | `UC-AGT` | Governed agents: the registry and lifecycle, the gate every act passes, held acts approved by a person, budgets and kill switches, the models agents may call, evaluation before going live, the provenance of accepted AI values, an agent configuring within its sections | `service/agent` |
| [`config/`](./config/) | `UC-CFG` | The configuration document of a workspace and of a hub: export, plan with its reach, apply, versions and rollback, the sandbox, the plan seen before it applies | `service/config` |

## What a use case looks like

One file per use case, named `UC-XX-nn-short-title.md`:

```markdown
---
id: UC-ID-04
title: Reset a forgotten password
context: identity
actors: [PE-person, PE-member]
deployments: [D1, D2, D3, D4, D5, D6]
serves: [P-02, P-11, P-13]
state: partial
tasks: [SI-04, SI-15]
checked_by: [apps/webapp/e2e/signin.test.mjs]
---

# Reset a forgotten password

## Goal
What must be true for the person — the outcome, not the route.

## Story
The same thing as a short walk-through in everyday language. Where deployments differ, one
sentence each.

## How to check
1. Numbered, observable facts. A reviewer confirms each one without interpreting it.
2. …

## Where it ends
What is deliberately not asked for — so nobody builds too little, and nobody builds too much.

## Today
Only while the state is `specified` or `partial`: one line per check that is not met —
"Check n: not met — what is missing, tracked in #issue". Nothing that holds, no history, no test
names (those are in `checked_by:`). At `built` and `verified` the section is gone.
```

**The front matter**, every field required:

| Field | Meaning | Checked by the gate |
|---|---|---|
| `id` | `UC-<prefix>-<nn>`; never reused, never renumbered | unique, prefix matches the folder, file name starts with it |
| `title` | What the person does, as they would say it | present |
| `context` | The folder name | equals the folder |
| `actors` | Who acts in it | every entry is a persona in [personas.md](../vision/personas.md) |
| `deployments` | Where it must work | every entry is `D1`–`D7` from [deployments.md](../vision/deployments.md) |
| `serves` | The principles it serves | every entry is a principle in [principles.md](../vision/principles.md) |
| `state` | See below | one of the five |
| `tasks` | Backlog tasks that built or will build it, may be empty | — |
| `checked_by` | The tests that prove the checks — unit, integration, or an engine walk (`apps/webapp/e2e/*.test.mjs`); an evidence file only for a run no pipeline can make ([`../evidence/`](../evidence/README.md)) | every path exists; required for `verified` |

**The five states:**

| State | Means |
|---|---|
| `specified` | Agreed; not built. *Today* says what is missing. |
| `partial` | Some checks hold, some do not. *Today* names the ones that do not, and where they are tracked. |
| `built` | Every check has code behind it; not every check has a test that proves it. |
| `verified` | Every check is proven — `checked_by` names the tests that assert it. |
| `retired` | No longer applies; a line says why. The ID is not reused. |

A `verified` use case's checks are each cited - `UC-XX-nn check n`, `UC-XX-nn/n` or, for several,
`UC-XX-nn checks n, m and k` or `UC-XX-nn checks n-k` - by a file its `checked_by` names; the gate
refuses a check of a verified use case that no such file cites. The uncited checks of `built` use
cases are counted too and held to a bound that only falls (`uncitedBuiltAtMost` in
`tools/checkdocs/usecases.go`): more fail, and fewer fail until the bound is lowered with the
change that cited them. The gate also refuses a `partial` or `specified` use case
without a *Today* section, a use case
without *Goal*, *How to check* or *Where it ends*, and a `UC-…` cited anywhere in the repository
that does not exist. An engine walk that proves a check follows the rules in
[`apps/webapp/e2e/AGENTS.md`](../../apps/webapp/e2e/AGENTS.md).

## How use cases are used

1. **Cutting a milestone:** every task names the use cases it serves in a
   `**Use cases:** UC-ID-04 (1, 3), UC-ID-05` line, with the check numbers it is meant to make true.
   A milestone file that uses the line anywhere must use it in every task. A concept built whole
   ([`../backlog/README.md`](../backlog/README.md#a-concept-built-whole)) has no task line; its pull
   request's *Use cases* section names the checks.
2. **Starting a task or a concept:** the worker reads those use cases completely, before the code
   ([`AGENTS.md`](../../AGENTS.md), the loop, step 1).
3. **Leaving draft:** the pull request body carries a *Use cases* section — each named check, met or
   not, and the test that proves it. A check that cannot be met is reported, not rewritten.
4. **Merging:** the same pull request moves `state:` and adds `checked_by:`.
5. **Reviewing:** the checklist below, for a pull request, a branch, a milestone or one use case.

## Checking work against its use cases

Read the work against the use cases — not against the task text or your own plan. That is the
point: work that reinterprets a goal passes its author's review and fails this one. Read this file
and [`../vision/principles.md`](../vision/principles.md) first.

1. **Find what the work promised.**

   | Scope | Where the promise is |
   |---|---|
   | a pull request | its *Use cases* section, and the `**Use cases:**` line of the task it closes |
   | a concept built whole | its pull request's *Use cases* section |
   | a branch | the `Task:` trailers of `git log main..<branch>` → each task's `**Use cases:**` line |
   | a milestone | the milestone's `Delivers:` line and every task's `**Use cases:**` line |
   | one use case | the use case itself, against the code on `main` |

   A task that names no use case is itself the finding: the work was built without a yardstick.
2. **Every check the work carries: met, not met, or not proven.** Read each use case completely.
   *Met* needs the test that asserts it, by name — a unit or integration test, or an engine walk
   (`apps/webapp/e2e/*.test.mjs`) that drives the screen as the persona in `actors:` would, at the
   widths and by the keyboard where the check says so. Showing the running app to the owner is how a
   change is looked at, not how a check is proven; "the code looks like it would" is *not proven*. *Not met* says what the person sees instead. A check that
   holds in one deployment and fails in another (`deployments:`) is not met (P-10).
3. **Work beyond the goal.** Compare the change with every *Where it ends* and with
   [`../vision/non-goals.md`](../vision/non-goals.md). Something built that a use case does not ask
   for, or a non-goal forbids, is a finding even when it works. So is a check rewritten in the same
   change (`git diff main -- docs/usecases`) without the owner's decision.
4. **Principles broken on the way.** For each principle the use cases serve, its "Broken when"
   line is the test. Most often broken: a control offered that the server refuses (P-05), a second
   place for the same rule (P-06), a raw key or identifier on a screen (P-12), a way in on less than
   the account's own proof (P-02), a task only SQL can do (P-08, P-09).
5. **Report** a table — use case, check, outcome (met, not met, not proven), evidence or what the
   person sees instead — then anything beyond the goal, principles broken, use cases whose
   `state:`, `checked_by:` or *Today* no longer match, and the outcome: ready or not, and what
   decides it.

Never edit a *Goal*, *How to check* or *Where it ends* so that an outcome comes out right. An
unattended run reports its findings as a `finding` issue and changes nothing.

## Index

The index lists every use case; the gate refuses one that is missing or one that has no file. A
use case's state is its file's `state:` and nowhere else.

| ID | Title | Context |
|---|---|---|
| [UC-ID-01](./identity/UC-ID-01-sign-in-with-a-password.md) | Sign in with my address and password | identity |
| [UC-ID-02](./identity/UC-ID-02-prove-it-is-me-with-a-second-factor.md) | Prove it is me with a second factor when I sign in | identity |
| [UC-ID-03](./identity/UC-ID-03-set-up-and-keep-my-second-factor.md) | Set up my second factor and keep my recovery codes | identity |
| [UC-ID-04](./identity/UC-ID-04-reset-a-forgotten-password.md) | Reset a forgotten password | identity |
| [UC-ID-05](./identity/UC-ID-05-change-my-password.md) | Change my password | identity |
| [UC-ID-06](./identity/UC-ID-06-see-and-end-my-sessions.md) | See where I am signed in and end a session | identity |
| [UC-ID-07](./identity/UC-ID-07-accept-an-invitation.md) | Accept an invitation and set up my account | identity |
| [UC-ID-08](./identity/UC-ID-08-sign-in-with-my-organisations-directory.md) | Sign in with my organisation's directory | identity |
| [UC-ID-09](./identity/UC-ID-09-sign-in-with-google-or-microsoft.md) | Sign in with my Google or Microsoft account | identity |
| [UC-ID-10](./identity/UC-ID-10-connect-a-provider-to-my-existing-account.md) | Connect a sign-in provider to the account I already have | identity |
| [UC-ID-11](./identity/UC-ID-11-set-up-a-sign-in-provider-for-the-workspace.md) | Set up a sign-in provider for our workspace | identity |
| [UC-ID-12](./identity/UC-ID-12-set-the-workspaces-sign-in-rules-in-one-place.md) | Set how people in our workspace sign in, in one place | identity |
| [UC-ID-13](./identity/UC-ID-13-require-a-new-password-from-everyone.md) | Require a new password from everyone after a breach | identity |
| [UC-ID-14](./identity/UC-ID-14-invite-people-with-a-role.md) | Invite people and give them a role | identity |
| [UC-ID-15](./identity/UC-ID-15-limit-a-person-to-part-of-the-workspace.md) | Let a person see only part of the workspace | identity |
| [UC-ID-16](./identity/UC-ID-16-keep-a-hub-private.md) | Keep a hub private, even from another administrator | identity |
| [UC-ID-17](./identity/UC-ID-17-give-a-machine-its-own-credential.md) | Give a script, an app or a platform its own credential | identity |
| [UC-ID-18](./identity/UC-ID-18-show-the-legal-information-before-sign-in.md) | Show the legal information people are owed before they sign in | identity |
| [UC-ID-19](./identity/UC-ID-19-agree-to-the-terms.md) | Agree to the terms, and again when they change | identity |
| [UC-ID-20](./identity/UC-ID-20-give-someone-an-account-without-an-address.md) | Give a family member an account without their own mail address | identity |
| [UC-ID-21](./identity/UC-ID-21-sign-in-with-a-passkey.md) | Sign in with a passkey | identity |
| [UC-ID-22](./identity/UC-ID-22-manage-my-passkeys.md) | Manage my passkeys and security keys | identity |
| [UC-ID-23](./identity/UC-ID-23-see-hubtask-in-my-own-script.md) | See Hubtask in my own script | identity |
| [UC-ID-24](./identity/UC-ID-24-run-the-workspace-from-one-overview.md) | Run the workspace from one overview | identity |
| [UC-ID-25](./identity/UC-ID-25-switch-between-my-workspaces.md) | Switch between my workspaces on this device | identity |
| [UC-ID-26](./identity/UC-ID-26-define-our-own-roles.md) | Define our own roles from the permissions Hubtask knows | identity |
| [UC-ID-27](./identity/UC-ID-27-hide-a-field-from-those-who-must-not-see-it.md) | Hide a field from those who must not see it | identity |
| [UC-ID-28](./identity/UC-ID-28-provision-people-from-our-directory.md) | Provision people and groups from our directory | identity |
| [UC-ID-29](./identity/UC-ID-29-look-at-the-app-as-a-person-sees-it.md) | Look at the app as a person of the workspace sees it | identity |
| [UC-ID-30](./identity/UC-ID-30-sign-in-through-our-saml-directory.md) | Sign in through our SAML directory | identity |
| [UC-ID-31](./identity/UC-ID-31-keep-people-from-our-ldap-directory.md) | Keep our people and groups from our LDAP directory | identity |
| [UC-INS-01](./admin/UC-INS-01-start-a-fresh-installation.md) | Start a fresh installation and create my workspace in the browser | admin |
| [UC-INS-02](./admin/UC-INS-02-bring-an-installation-up-from-a-file.md) | Bring an installation up from a file, operators included | admin |
| [UC-INS-03](./admin/UC-INS-03-get-back-into-a-locked-installation.md) | Get back into an installation nobody can run | admin |
| [UC-INS-04](./admin/UC-INS-04-work-on-the-installation-for-an-hour.md) | Work on the installation for an hour after proving it is me | admin |
| [UC-INS-05](./admin/UC-INS-05-appoint-and-remove-operators.md) | Appoint and remove the people who run the installation | admin |
| [UC-INS-06](./admin/UC-INS-06-let-a-platform-run-the-installation.md) | Let a purchase platform provision workspaces with its own credential | admin |
| [UC-INS-07](./admin/UC-INS-07-provision-a-workspace.md) | Create a workspace for a customer | admin |
| [UC-INS-08](./admin/UC-INS-08-suspend-resume-and-delete-a-workspace.md) | Suspend, resume and delete a workspace | admin |
| [UC-INS-09](./admin/UC-INS-09-set-defaults-and-locks-for-every-workspace.md) | Decide defaults and locks for every workspace | admin |
| [UC-INS-10](./admin/UC-INS-10-set-limits-for-workspaces.md) | Set limits for workspaces, and see them before they hurt | admin |
| [UC-INS-11](./admin/UC-INS-11-offer-sign-in-providers-to-every-workspace.md) | Offer sign-in providers to every workspace | admin |
| [UC-INS-12](./admin/UC-INS-12-see-the-installation-at-a-glance.md) | See the installation at a glance and read what happened | admin |
| [UC-INS-13](./admin/UC-INS-13-put-workspaces-on-plans.md) | Put workspaces on plans with their own limits, features and locks | admin |
| [UC-INS-14](./admin/UC-INS-14-tell-a-platform-what-happened.md) | Tell the purchase platform what happened, without it asking | admin |
| [UC-INS-15](./admin/UC-INS-15-give-a-workspace-its-own-domain.md) | Give a workspace its own domain | admin |
| [UC-INS-16](./admin/UC-INS-16-rotate-the-installations-keys.md) | Rotate the installation's keys and know every secret moved | admin |
| [UC-INS-17](./admin/UC-INS-17-run-hubtask-on-my-own-hardware.md) | Run Hubtask on the hardware I have | admin |
| [UC-INS-18](./admin/UC-INS-18-offer-presets-to-every-workspace.md) | Offer presets to every workspace | admin |
| [UC-INS-19](./admin/UC-INS-19-change-a-workspaces-address.md) | Change a workspace's address | admin |
| [UC-INS-20](./admin/UC-INS-20-give-a-workspace-a-host-of-my-choosing.md) | Give each workspace a host of my choosing | admin |
| [UC-INS-21](./admin/UC-INS-21-switch-a-module-on.md) | Switch a product on for the workspace, a hub, or a plan | admin |
| [UC-INS-22](./admin/UC-INS-22-show-the-workspace-under-its-own-name-and-logo.md) | Show the workspace under its own name and logo | admin |
| [UC-WRK-01](./work/UC-WRK-01-organise-my-work-into-hubs-and-collections.md) | Organise my work into hubs and collections | work |
| [UC-WRK-02](./work/UC-WRK-02-write-down-a-task.md) | Write down a task | work |
| [UC-WRK-03](./work/UC-WRK-03-break-a-task-down-into-smaller-steps.md) | Break a task down into smaller steps | work |
| [UC-WRK-04](./work/UC-WRK-04-tick-work-off-and-take-it-back.md) | Tick work off, and take it back | work |
| [UC-WRK-05](./work/UC-WRK-05-run-a-collection-as-a-board.md) | Run a collection as a board | work |
| [UC-WRK-06](./work/UC-WRK-06-put-work-in-order-and-move-it-where-it-belongs.md) | Put work in order and move it where it belongs | work |
| [UC-WRK-07](./work/UC-WRK-07-duplicate-a-task.md) | Duplicate a task | work |
| [UC-WRK-08](./work/UC-WRK-08-change-many-entries-at-once.md) | Change many entries at once | work |
| [UC-WRK-09](./work/UC-WRK-09-make-work-recognisable-at-a-glance.md) | Make work recognisable at a glance | work |
| [UC-WRK-10](./work/UC-WRK-10-hand-work-to-a-person.md) | Hand work to a person | work |
| [UC-WRK-11](./work/UC-WRK-11-let-a-collection-hand-out-new-work.md) | Let a collection hand out new work automatically | work |
| [UC-WRK-12](./work/UC-WRK-12-record-the-facts-a-team-tracks.md) | Record the facts a team tracks, with custom fields | work |
| [UC-WRK-13](./work/UC-WRK-13-give-work-a-due-date.md) | Give work a due date | work |
| [UC-WRK-14](./work/UC-WRK-14-be-reminded-before-something-is-due.md) | Be reminded before something is due | work |
| [UC-WRK-15](./work/UC-WRK-15-repeat-a-task.md) | Repeat a task | work |
| [UC-WRK-16](./work/UC-WRK-16-start-a-routine-from-a-template.md) | Start a routine from a template | work |
| [UC-WRK-17](./work/UC-WRK-17-filter-sort-and-save-a-view-of-my-work.md) | Filter, sort and save a view of my work | work |
| [UC-WRK-18](./work/UC-WRK-18-find-an-entry-again.md) | Find an entry again by searching | work |
| [UC-WRK-19](./work/UC-WRK-19-discuss-an-entry-and-see-what-happened-to-it.md) | Discuss an entry and see what happened to it | work |
| [UC-WRK-20](./work/UC-WRK-20-see-what-is-on-me-when-i-arrive.md) | See what is on me when I arrive | work |
| [UC-WRK-21](./work/UC-WRK-21-share-a-hub-a-collection-or-one-entry.md) | Share a hub, a collection or one entry with somebody | work |
| [UC-WRK-22](./work/UC-WRK-22-work-within-what-my-role-allows.md) | Work within what my role allows | work |
| [UC-WRK-23](./work/UC-WRK-23-choose-how-much-structure-a-collection-has.md) | Choose how much structure a collection has | work |
| [UC-WRK-24](./work/UC-WRK-24-change-a-collections-level-without-losing-anything.md) | Change a collection's level without losing anything | work |
| [UC-WRK-25](./work/UC-WRK-25-keep-a-simple-list.md) | Keep a simple list | work |
| [UC-WRK-26](./work/UC-WRK-26-capture-something-from-anywhere.md) | Capture something from anywhere in one step | work |
| [UC-WRK-27](./work/UC-WRK-27-find-and-do-anything-from-one-place.md) | Find and do anything from one place | work |
| [UC-WRK-28](./work/UC-WRK-28-act-on-an-entry-the-same-way-everywhere.md) | Act on an entry the same way everywhere | work |
| [UC-WRK-29](./work/UC-WRK-29-see-what-counts.md) | See what counts in a hub or collection | work |
| [UC-WRK-30](./work/UC-WRK-30-make-my-own-presets-and-use-the-workspaces.md) | Make my own presets and use the workspace's | work |
| [UC-WRK-31](./work/UC-WRK-31-run-a-collection-as-a-flow.md) | Run a collection as a flow | work |
| [UC-FLW-01](./workflow/UC-FLW-01-give-our-work-its-own-types.md) | Give our work its own types | workflow |
| [UC-FLW-02](./workflow/UC-FLW-02-describe-how-our-work-moves.md) | Describe how our work moves, and switch it on | workflow |
| [UC-FLW-03](./workflow/UC-FLW-03-move-an-entry-on.md) | Move an entry on, and be told what it still needs | workflow |
| [UC-FLW-04](./workflow/UC-FLW-04-ask-for-what-a-step-needs.md) | Ask for what a step needs, and act when it is taken | workflow |
| [UC-FLW-05](./workflow/UC-FLW-05-change-a-workflow-in-use.md) | Change a workflow that is already in use | workflow |
| [UC-FLW-06](./workflow/UC-FLW-06-see-where-an-entry-can-go-next.md) | See where an entry can go next and how its workflow looks | workflow |
| [UC-PLN-01](./planning/UC-PLN-01-say-that-one-piece-of-work-waits-for-another.md) | Say that one piece of work waits for another | planning |
| [UC-PLN-02](./planning/UC-PLN-02-see-the-plan-as-a-gantt-chart-and-move-it.md) | See the plan as a Gantt chart and move it by hand | planning |
| [UC-PLN-03](./planning/UC-PLN-03-know-which-chain-decides-the-end-date.md) | Know which chain decides the end date | planning |
| [UC-PLN-04](./planning/UC-PLN-04-keep-the-agreed-plan-and-compare-it-with-today.md) | Keep the agreed plan and compare it with today | planning |
| [UC-PLN-05](./planning/UC-PLN-05-mark-the-dates-that-matter-as-milestones.md) | Mark the dates that matter as milestones | planning |
| [UC-PLN-06](./planning/UC-PLN-06-plan-a-sprint-run-it-and-close-it.md) | Plan a sprint, run it and close it | planning |
| [UC-PLN-07](./planning/UC-PLN-07-estimate-work-and-see-how-much-a-team-gets-done.md) | Estimate work and see how much a team gets done | planning |
| [UC-PLN-08](./planning/UC-PLN-08-collect-work-into-a-release-and-tell-people-what-is-in-it.md) | Collect work into a release and tell people what is in it | planning |
| [UC-PLN-09](./planning/UC-PLN-09-bring-a-plan-in-from-a-project-file.md) | Bring a plan in from a project file | planning |
| [UC-DOC-01](./knowledge/UC-DOC-01-write-a-page-in-a-hub-and-find-it-again.md) | Write a page in a hub and find it again | knowledge |
| [UC-DOC-02](./knowledge/UC-DOC-02-write-a-page-together-at-the-same-time.md) | Write a page together at the same time | knowledge |
| [UC-DOC-03](./knowledge/UC-DOC-03-turn-a-line-of-a-page-into-a-task-and-keep-them-linked.md) | Turn a line of a page into a task and keep them linked | knowledge |
| [UC-DOC-04](./knowledge/UC-DOC-04-link-pages-and-entries-and-see-what-links-here.md) | Link pages and entries and see what links here | knowledge |
| [UC-DOC-05](./knowledge/UC-DOC-05-start-a-page-from-a-template.md) | Start a page from a template | knowledge |
| [UC-DOC-06](./knowledge/UC-DOC-06-see-how-a-page-changed-and-bring-an-older-version-back.md) | See how a page changed and bring an older version back | knowledge |
| [UC-DOC-07](./knowledge/UC-DOC-07-keep-notes-only-i-can-read.md) | Keep notes only I can read | knowledge |
| [UC-DOC-08](./knowledge/UC-DOC-08-share-a-page-with-someone-outside-read-only.md) | Share a page with someone outside, read-only | knowledge |
| [UC-DOC-09](./knowledge/UC-DOC-09-take-a-wiki-out-again.md) | Take a wiki out again | knowledge |
| [UC-DOC-10](./knowledge/UC-DOC-10-embed-a-live-view-of-work-in-a-page.md) | Embed a live view of work in a page | knowledge |
| [UC-DOC-11](./knowledge/UC-DOC-11-discuss-a-page-beside-its-words.md) | Discuss a page beside its words | knowledge |
| [UC-DOC-12](./knowledge/UC-DOC-12-keep-a-page-known-to-be-right.md) | Keep a page known to be right | knowledge |
| [UC-DOC-13](./knowledge/UC-DOC-13-answer-a-requester-from-the-knowledge-base.md) | Answer a requester from the knowledge base | knowledge |
| [UC-DOC-14](./knowledge/UC-DOC-14-put-pictures-and-files-on-a-page.md) | Put pictures and files on a page | knowledge |
| [UC-DOC-15](./knowledge/UC-DOC-15-prepare-changes-to-a-page-before-readers-see-them.md) | Prepare changes to a page before readers see them | knowledge |
| [UC-DOC-16](./knowledge/UC-DOC-16-give-a-page-a-cover.md) | Give a page a cover | knowledge |
| [UC-DOC-17](./knowledge/UC-DOC-17-announce-news-to-a-hub-as-a-post.md) | Announce news to a hub as a post | knowledge |
| [UC-DOC-18](./knowledge/UC-DOC-18-read-a-post-discuss-it-and-confirm-it.md) | Read a post, discuss it and confirm it | knowledge |
| [UC-DOC-19](./knowledge/UC-DOC-19-write-a-note-without-setting-anything-up.md) | Write a note without setting anything up | knowledge |
| [UC-CNV-01](./whiteboard/UC-CNV-01-draw-on-a-whiteboard-together.md) | Draw on a whiteboard together | whiteboard |
| [UC-CNV-02](./whiteboard/UC-CNV-02-turn-a-sticky-note-into-a-task-and-keep-it-on-the-board.md) | Turn a sticky note into a task and keep it on the board | whiteboard |
| [UC-CNV-03](./whiteboard/UC-CNV-03-take-a-whiteboard-out-again.md) | Take a whiteboard out again | whiteboard |
| [UC-CNV-04](./whiteboard/UC-CNV-04-arrange-a-whiteboard-quickly.md) | Arrange a whiteboard quickly | whiteboard |
| [UC-CNV-05](./whiteboard/UC-CNV-05-run-a-session-on-a-whiteboard.md) | Run a session on a whiteboard | whiteboard |
| [UC-CNV-06](./whiteboard/UC-CNV-06-go-back-to-an-earlier-state-of-a-whiteboard.md) | Go back to an earlier state of a whiteboard | whiteboard |
| [UC-CNV-07](./whiteboard/UC-CNV-07-see-what-points-at-a-whiteboard.md) | See what points at a whiteboard | whiteboard |
| [UC-CNV-08](./whiteboard/UC-CNV-08-put-pictures-and-files-on-a-whiteboard.md) | Put pictures and files on a whiteboard | whiteboard |
| [UC-CNV-09](./whiteboard/UC-CNV-09-discuss-a-whiteboard-where-it-is-drawn.md) | Discuss a whiteboard where it is drawn | whiteboard |
| [UC-CNV-10](./whiteboard/UC-CNV-10-keep-whiteboards-beside-the-pages.md) | Keep whiteboards beside the pages | whiteboard |
| [UC-CNV-11](./whiteboard/UC-CNV-11-bring-a-board-in-from-a-file.md) | Bring a board in from a file | whiteboard |
| [UC-CNV-12](./whiteboard/UC-CNV-12-keep-the-workspaces-templates.md) | Keep the workspace's templates | whiteboard |
| [UC-AST-01](./assets/UC-AST-01-keep-an-inventory-of-what-our-services-run-on.md) | Keep an inventory of what our services run on | assets |
| [UC-AST-02](./assets/UC-AST-02-let-every-source-write-through-one-reconciliation.md) | Let every source write through one reconciliation | assets |
| [UC-AST-03](./assets/UC-AST-03-merge-duplicate-configuration-items-without-losing-one.md) | Merge duplicate objects without losing one | assets |
| [UC-AST-04](./assets/UC-AST-04-bring-an-inventory-in-from-a-file.md) | Bring an inventory in from a file | assets |
| [UC-AST-05](./assets/UC-AST-05-see-what-a-failure-reaches.md) | See what a failure reaches | assets |
| [UC-AST-06](./assets/UC-AST-06-see-how-healthy-our-inventory-is.md) | See how healthy our inventory is | assets |
| [UC-AST-07](./assets/UC-AST-07-pull-our-inventory-from-the-tools-that-know-it.md) | Pull our inventory from the tools that already know it | assets |
| [UC-AST-08](./assets/UC-AST-08-turn-monitoring-alerts-into-entries-on-the-affected-ci.md) | Turn monitoring alerts into entries on the affected object | assets |
| [UC-AST-09](./assets/UC-AST-09-see-what-an-incident-or-a-change-touches.md) | See what an incident or a change touches | assets |
| [UC-AST-10](./assets/UC-AST-10-have-owners-attest-our-inventory.md) | Have owners attest our inventory | assets |
| [UC-AST-11](./assets/UC-AST-11-group-cis-by-a-filter-and-draw-the-service-map.md) | Group objects by a filter and draw the service map | assets |
| [UC-AST-12](./assets/UC-AST-12-keep-an-asset-register-to-its-disposal.md) | Keep the register record of a device or licence to its disposal | assets |
| [UC-AST-13](./assets/UC-AST-13-count-software-by-its-product.md) | Count software by its product | assets |
| [UC-SVC-01](./servicedesk/UC-SVC-01-keep-our-working-hours-and-holidays.md) | Keep our working hours and holidays | servicedesk |
| [UC-SVC-02](./servicedesk/UC-SVC-02-promise-response-times-and-see-which-is-about-to-break.md) | Promise response times and see which promise is about to break | servicedesk |
| [UC-SVC-03](./servicedesk/UC-SVC-03-work-the-queue-by-what-breaks-first.md) | Work the queue by what breaks first | servicedesk |
| [UC-SVC-04](./servicedesk/UC-SVC-04-keep-notes-for-the-team-beside-the-replies.md) | Keep notes for the team beside the replies | servicedesk |
| [UC-SVC-05](./servicedesk/UC-SVC-05-ask-the-service-desk-for-help.md) | Ask the service desk for help and follow my request | servicedesk |
| [UC-SVC-06](./servicedesk/UC-SVC-06-answer-the-usual-requests-the-usual-way.md) | Answer the usual requests the usual way | servicedesk |
| [UC-SVC-07](./servicedesk/UC-SVC-07-learn-whether-the-requester-was-satisfied.md) | Learn whether the requester was satisfied | servicedesk |
| [UC-SVC-08](./servicedesk/UC-SVC-08-make-a-step-wait-for-somebodys-yes.md) | Make a step wait for somebody's yes | servicedesk |
| [UC-SVC-09](./servicedesk/UC-SVC-09-approve-or-decline-with-a-reason.md) | Approve or decline, with a reason | servicedesk |
| [UC-SVC-10](./servicedesk/UC-SVC-10-hand-my-approvals-to-someone-while-i-am-away.md) | Hand my approvals to someone while I am away | servicedesk |
| [UC-SVC-11](./servicedesk/UC-SVC-11-see-the-requests-of-my-organisation.md) | See the requests of my organisation in the portal | servicedesk |
| [UC-SVC-12](./servicedesk/UC-SVC-12-answer-a-requester-by-mail.md) | Answer a requester by mail and get their reply on the request | servicedesk |
| [UC-SVC-13](./servicedesk/UC-SVC-13-take-a-request-from-somebody-without-an-account.md) | Take a request from somebody without an account through a public form | servicedesk |
| [UC-SVC-14](./servicedesk/UC-SVC-14-ask-any-department-without-a-link.md) | Ask any department without a link | servicedesk |
| [UC-TIM-01](./timekeeping/UC-TIM-01-track-my-time-on-what-i-work-on.md) | Track my time on what I work on | timekeeping |
| [UC-TIM-02](./timekeeping/UC-TIM-02-fill-in-and-hand-in-my-week.md) | Fill in and hand in my week | timekeeping |
| [UC-TIM-03](./timekeeping/UC-TIM-03-approve-a-teams-time.md) | Approve a team's time | timekeeping |
| [UC-TIM-04](./timekeeping/UC-TIM-04-see-where-the-time-went.md) | See where the time went | timekeeping |
| [UC-TIM-05](./timekeeping/UC-TIM-05-hand-time-to-accounting.md) | Hand time to accounting | timekeeping |
| [UC-TIM-06](./timekeeping/UC-TIM-06-see-who-has-room-before-handing-out-work.md) | See who has room before handing out work | timekeeping |
| [UC-TIM-07](./timekeeping/UC-TIM-07-record-absences-and-holidays-once-for-every-plan.md) | Record absences and holidays once for every plan | timekeeping |
| [UC-TIM-08](./timekeeping/UC-TIM-08-keep-a-project-within-its-budget.md) | Keep a project within its budget | timekeeping |
| [UC-GOL-01](./goal/UC-GOL-01-set-goals-for-a-period-and-connect-them-to-the-work.md) | Set goals for a period and connect them to the work | goal |
| [UC-GOL-02](./goal/UC-GOL-02-check-in-on-a-goal-and-say-how-confident-we-are.md) | Check in on a goal and say how confident we are | goal |
| [UC-GOL-03](./goal/UC-GOL-03-keep-a-portfolio-of-projects-and-its-health-in-one-place.md) | Keep a portfolio of projects and its health in one place | goal |
| [UC-GOL-04](./goal/UC-GOL-04-put-the-numbers-i-watch-on-a-dashboard.md) | Put the numbers I watch on a dashboard | goal |
| [UC-AGT-01](./agent/UC-AGT-01-register-an-agent-and-let-it-act-only-once-a-person-approved-it.md) | Register an agent and let it act only once a person approved it | agent |
| [UC-AGT-02](./agent/UC-AGT-02-hold-every-act-of-an-agent-to-its-policy-budget-and-person.md) | Hold every act of an agent to its policy, its budget and the person it acts for | agent |
| [UC-AGT-03](./agent/UC-AGT-03-register-the-models-agents-may-call.md) | Register the models agents may call, with the consent to send them material | agent |
| [UC-AGT-04](./agent/UC-AGT-04-evaluate-an-agent-before-it-goes-live.md) | Evaluate an agent before it goes live | agent |
| [UC-AGT-05](./agent/UC-AGT-05-see-where-an-ai-value-came-from.md) | See where a value that came from AI came from | agent |
| [UC-AGT-06](./agent/UC-AGT-06-let-an-agent-configure-only-the-sections-it-was-given.md) | Let an agent configure only the sections it was given | agent |
| [UC-AGT-07](./agent/UC-AGT-07-let-a-shipped-agent-propose-what-it-found.md) | Let a shipped agent propose what it found, for a person to apply | agent |
| [UC-CFG-01](./config/UC-CFG-01-change-our-configuration-as-one-document-seen-before-it-applies.md) | Change our configuration as one document, seen before it applies | config |
| [UC-WRK-32](./work/UC-WRK-32-understand-why-i-cannot-do-something.md) | Understand why I cannot do something | work |
| [UC-WRK-33](./work/UC-WRK-33-tell-hubs-and-collections-apart-at-a-glance.md) | Tell Hubtask, my hubs and my collections apart at a glance | work |
| [UC-WRK-34](./work/UC-WRK-34-see-my-day.md) | See my day | work |
| [UC-WRK-35](./work/UC-WRK-35-put-things-on-a-list-by-voice.md) | Put things on a list by voice | work |
| [UC-WRK-36](./work/UC-WRK-36-find-my-way-in-every-hub-and-every-product.md) | Find my way in every hub and every product | work |
| [UC-WRK-37](./work/UC-WRK-37-star-what-i-come-back-to.md) | Star what I come back to | work |
| [UC-WRK-38](./work/UC-WRK-38-order-and-move-places-and-contents-and-take-it-back.md) | Order and move places and contents in the sidebar, and take it back | work |
| [UC-WRK-39](./work/UC-WRK-39-bring-a-collection-to-another-hub-without-running-into-obstacles.md) | Bring a collection to another hub without running into obstacles | work |
| [UC-WRK-40](./work/UC-WRK-40-see-and-change-what-a-screen-sets.md) | See and change what a screen sets without scrolling past the rest | work |
| [UC-WRK-41](./work/UC-WRK-41-find-any-object-in-a-long-list.md) | Find any object in a long list and act on it | work |
| [UC-WRK-42](./work/UC-WRK-42-add-change-and-remove-the-same-way.md) | Add, change and remove the same way everywhere | work |
| [UC-WRK-43](./work/UC-WRK-43-ask-the-same-question-everywhere-with-one-query-language.md) | Ask the same question everywhere with one query language | work |
| [UC-WRK-44](./work/UC-WRK-44-read-and-move-an-object-the-same-way-in-every-product.md) | Read and move an object the same way in every product | work |
| [UC-WRK-45](./work/UC-WRK-45-overview-a-queue-and-a-list.md) | Overview a queue and a list | work |
| [UC-WRK-46](./work/UC-WRK-46-create-anything-from-one-button.md) | Create anything from one button | work |
| [UC-WRK-47](./work/UC-WRK-47-break-our-work-down-in-our-own-levels.md) | Break our work down in our own levels | work |
| [UC-WRK-48](./work/UC-WRK-48-give-an-entry-a-parent-in-another-place.md) | Give an entry a parent in another place | work |
| [UC-WRK-49](./work/UC-WRK-49-see-our-work-by-level-and-by-parent.md) | See our work by level and by parent | work |
| [UC-WRK-50](./work/UC-WRK-50-start-with-lists-and-notes-and-add-the-products-we-need.md) | Start with lists and notes, and add the products we need | work |
| [UC-JUM-01](./jumble/UC-JUM-01-jot-something-down-before-deciding-what-it-is.md) | Jot something down before deciding what it is | jumble |
| [UC-JUM-02](./jumble/UC-JUM-02-give-the-jumble-an-address-and-replace-it.md) | Give the jumble an address, and replace it when it leaks | jumble |
| [UC-JUM-03](./jumble/UC-JUM-03-forward-mail-into-the-jumble.md) | Forward mail into the jumble | jumble |
| [UC-JUM-04](./jumble/UC-JUM-04-let-another-system-post-into-the-jumble.md) | Let another system post into the jumble | jumble |
| [UC-JUM-05](./jumble/UC-JUM-05-turn-a-jumble-entry-into-work.md) | Turn a jumble entry into work | jumble |
| [UC-JUM-06](./jumble/UC-JUM-06-dismiss-what-does-not-need-doing.md) | Dismiss what does not need doing | jumble |
| [UC-JUM-07](./jumble/UC-JUM-07-ask-ai-what-an-entry-should-become.md) | Ask AI what a jumble entry should become | jumble |
| [UC-JUM-08](./jumble/UC-JUM-08-sort-arrivals-automatically-with-a-rule.md) | Sort arrivals automatically with a rule | jumble |
| [UC-JUM-09](./jumble/UC-JUM-09-mail-straight-into-a-collection-or-an-entry.md) | Mail straight into a collection or an entry | jumble |
| [UC-JUM-10](./jumble/UC-JUM-10-answer-a-notification-by-mail.md) | Answer a notification by mail | jumble |
| [UC-JUM-11](./jumble/UC-JUM-11-set-up-the-mail-intake.md) | Set up the mail intake | jumble |
| [UC-JUM-12](./jumble/UC-JUM-12-receive-mail-into-a-place.md) | Receive mail into a place | jumble |
| [UC-AUT-01](./automation/UC-AUT-01-write-a-rule-and-switch-it-on.md) | Write a rule and switch it on | automation |
| [UC-AUT-02](./automation/UC-AUT-02-try-a-rule-before-it-acts.md) | Try a rule before it acts | automation |
| [UC-AUT-03](./automation/UC-AUT-03-run-a-rule-on-demand.md) | Run a rule when I press a button | automation |
| [UC-AUT-04](./automation/UC-AUT-04-run-a-rule-on-a-schedule-or-before-a-date.md) | Run a rule on a schedule, or a set time before or after a date | automation |
| [UC-AUT-05](./automation/UC-AUT-05-start-a-rule-from-another-system.md) | Start a rule from another system | automation |
| [UC-AUT-06](./automation/UC-AUT-06-see-what-my-rules-did-and-replay-a-failed-run.md) | See what my rules did, and replay a run that failed | automation |
| [UC-AUT-07](./automation/UC-AUT-07-keep-rules-from-running-away.md) | Keep rules from running away | automation |
| [UC-AUT-08](./automation/UC-AUT-08-find-rules-that-need-attention-before-they-fail.md) | Find rules that need attention before they fail | automation |
| [UC-AUT-09](./automation/UC-AUT-09-have-a-rule-tell-people.md) | Have a rule tell people something | automation |
| [UC-AUT-10](./automation/UC-AUT-10-describe-a-rule-and-get-a-draft.md) | Describe a rule and get a draft | automation |
| [UC-INT-01](./integration/UC-INT-01-receive-workspace-events-on-my-server.md) | Receive the workspace's events on my own server | integration |
| [UC-INT-02](./integration/UC-INT-02-recover-deliveries-my-server-missed.md) | Recover the deliveries my server missed | integration |
| [UC-INT-03](./integration/UC-INT-03-replace-a-webhook-secret-without-dropping-deliveries.md) | Replace a webhook secret without dropping deliveries | integration |
| [UC-INT-04](./integration/UC-INT-04-poll-for-events-instead-of-receiving-them.md) | Poll for events instead of receiving them | integration |
| [UC-INT-05](./integration/UC-INT-05-call-an-outside-service-from-a-rule.md) | Call an outside service from a rule | integration |
| [UC-INT-06](./integration/UC-INT-06-see-my-tasks-in-my-calendar-app.md) | See my tasks in my calendar app | integration |
| [UC-INT-07](./integration/UC-INT-07-tick-off-and-reschedule-tasks-from-my-calendar-app.md) | Tick off and reschedule tasks from my calendar app | integration |
| [UC-INT-08](./integration/UC-INT-08-let-a-third-party-app-act-for-me.md) | Let a third-party app act for me, and take it back | integration |
| [UC-INT-09](./integration/UC-INT-09-let-an-ai-agent-work-in-my-workspace.md) | Let an AI agent work in my workspace | integration |
| [UC-INT-10](./integration/UC-INT-10-script-my-workspace-with-a-token.md) | Script my workspace with hubctl or the API | integration |
| [UC-INT-11](./integration/UC-INT-11-connect-hubtask-to-n8n-or-zapier.md) | Connect Hubtask to n8n or Zapier | integration |
| [UC-INT-12](./integration/UC-INT-12-tell-our-chat-room-what-happens.md) | Tell our team's chat room what happens | integration |
| [UC-INT-13](./integration/UC-INT-13-see-the-code-that-names-an-entry.md) | See the commits, branches and pull requests that name an entry | integration |
| [UC-INT-14](./integration/UC-INT-14-link-a-file-from-a-store-on-an-entry.md) | Link a file from Nextcloud, SharePoint, OneDrive or WebDAV on an entry | integration |
| [UC-INT-15](./integration/UC-INT-15-read-a-view-in-power-bi-or-excel.md) | Read a saved view in Power BI or Excel | integration |
| [UC-INT-16](./integration/UC-INT-16-write-my-calendar-feed-into-my-calendar.md) | Write my calendar feed into my Outlook or Google calendar | integration |
| [UC-INT-17](./integration/UC-INT-17-pick-a-file-from-my-own-file-store.md) | Pick a file from my own Nextcloud, OneDrive or SharePoint | integration |
| [UC-INT-18](./integration/UC-INT-18-answer-and-capture-from-a-matrix-room.md) | Answer links and capture tasks from a Matrix room | integration |
| [UC-INT-19](./integration/UC-INT-19-answer-and-capture-from-slack-teams-and-mattermost.md) | Answer links and capture tasks from Slack, Teams and Mattermost | integration |
| [UC-INT-20](./integration/UC-INT-20-see-my-entries-on-another-products-dashboard-and-search.md) | See my entries on another product's dashboard and in its search | integration |
| [UC-NOT-01](./notification/UC-NOT-01-hear-by-mail-when-work-lands-on-me.md) | Hear by mail when work lands on me | notification |
| [UC-NOT-02](./notification/UC-NOT-02-get-my-reminders-by-mail.md) | Get my reminders by mail | notification |
| [UC-NOT-03](./notification/UC-NOT-03-choose-which-mails-i-get.md) | Choose which mails I get | notification |
| [UC-NOT-04](./notification/UC-NOT-04-hear-when-something-i-set-up-stops-working.md) | Hear when something I set up stops working | notification |
| [UC-NOT-05](./notification/UC-NOT-05-connect-the-installation-to-a-mail-server.md) | Connect the installation to a mail server | notification |
| [UC-NOT-06](./notification/UC-NOT-06-be-told-somewhere-other-than-mail.md) | Be told somewhere other than my mailbox | notification |
| [UC-MED-01](./media/UC-MED-01-attach-a-file-to-an-entry.md) | Attach a file to an entry | media |
| [UC-MED-02](./media/UC-MED-02-give-an-entry-a-cover.md) | Give an entry a cover | media |
| [UC-MED-03](./media/UC-MED-03-remove-files-nobody-needs.md) | Remove files nobody needs any more | media |
| [UC-MED-04](./media/UC-MED-04-set-how-much-may-be-uploaded.md) | Set how much may be uploaded | media |
| [UC-MED-05](./media/UC-MED-05-see-a-file-without-downloading.md) | See a file without downloading it | media |
| [UC-MED-06](./media/UC-MED-06-edit-an-office-file-in-the-document-server.md) | Edit an office file in the document server | media |
| [UC-LIF-01](./lifecycle/UC-LIF-01-get-something-back-from-the-trash.md) | Get something I deleted back from the trash | lifecycle |
| [UC-LIF-02](./lifecycle/UC-LIF-02-remove-something-for-good.md) | Remove something for good | lifecycle |
| [UC-LIF-03](./lifecycle/UC-LIF-03-archive-finished-work.md) | Archive finished work and bring it back when needed | lifecycle |
| [UC-LIF-04](./lifecycle/UC-LIF-04-set-a-retention-rule.md) | Set a retention rule and see what it would do before it acts | lifecycle |
| [UC-LIF-05](./lifecycle/UC-LIF-05-be-warned-and-keep-my-work.md) | Be warned before a rule removes my work, and keep it | lifecycle |
| [UC-LIF-06](./lifecycle/UC-LIF-06-place-a-legal-hold.md) | Place a legal hold so that nothing is destroyed | lifecycle |
| [UC-BAK-01](./backup/UC-BAK-01-choose-where-backups-go.md) | Choose where the workspace's backups go | backup |
| [UC-BAK-02](./backup/UC-BAK-02-back-up-on-a-schedule.md) | Back up on a schedule and keep the right generations | backup |
| [UC-BAK-03](./backup/UC-BAK-03-back-up-now-and-check-it-opens.md) | Back up now and check that the backup opens | backup |
| [UC-BAK-04](./backup/UC-BAK-04-keep-backups-readable-only-by-us.md) | Keep backups unreadable to the target, and readable to us after a loss | backup |
| [UC-BAK-05](./backup/UC-BAK-05-reset-the-workspace-to-a-backup.md) | Reset the whole workspace to an earlier backup | backup |
| [UC-BAK-06](./backup/UC-BAK-06-get-one-thing-back-from-a-backup.md) | Get one lost collection or task back from a backup | backup |
| [UC-BAK-07](./backup/UC-BAK-07-take-the-workspace-to-another-installation.md) | Take the whole workspace to another installation | backup |
| [UC-BAK-08](./backup/UC-BAK-08-recover-the-whole-installation.md) | Recover the whole installation after losing the server | backup |
| [UC-PRV-01](./privacy/UC-PRV-01-answer-a-data-subject-request-in-time.md) | Record a data subject request and answer it in time | privacy |
| [UC-PRV-02](./privacy/UC-PRV-02-give-a-person-a-copy-of-their-data.md) | Give a person a copy of their data | privacy |
| [UC-PRV-03](./privacy/UC-PRV-03-erase-a-person-on-request.md) | Erase a person on request | privacy |
| [UC-PRV-04](./privacy/UC-PRV-04-restrict-the-processing-of-a-persons-data.md) | Restrict the processing of a person's data | privacy |
| [UC-PRV-05](./privacy/UC-PRV-05-withdraw-consent-to-optional-processing.md) | Object to an optional use of my data | privacy |
| [UC-PRV-06](./privacy/UC-PRV-06-answer-a-request-across-the-whole-installation.md) | Answer a request across every workspace of the installation | privacy |
| [UC-PRV-07](./privacy/UC-PRV-07-correct-what-we-hold-about-a-person.md) | Correct what the workspace holds about a person | privacy |
| [UC-PRV-08](./privacy/UC-PRV-08-know-what-the-installation-stores-about-people.md) | Know what the installation stores about people, and how each piece is deleted | privacy |
| [UC-AUD-01](./audit/UC-AUD-01-look-up-what-happened-in-the-workspace.md) | Look up what happened in the workspace | audit |
| [UC-AUD-02](./audit/UC-AUD-02-prove-the-trail-is-intact.md) | Prove the trail has not been changed | audit |
| [UC-AUD-03](./audit/UC-AUD-03-anchor-the-trail-outside-the-database.md) | Anchor the trail outside the database | audit |
| [UC-AUD-04](./audit/UC-AUD-04-hand-the-trail-to-an-auditor.md) | Hand a period of the trail to somebody outside | audit |
| [UC-AUD-05](./audit/UC-AUD-05-check-a-workspace-without-seeing-its-content.md) | Check a workspace without seeing its content | audit |
| [UC-AUD-06](./audit/UC-AUD-06-see-what-the-workspace-recorded-about-me.md) | See what the workspace recorded about me | audit |
| [UC-AUD-07](./audit/UC-AUD-07-keep-the-trail-for-its-period-and-no-longer.md) | Keep the trail for its period, and no longer | audit |
| [UC-AI-01](./suggestion/UC-AI-01-work-fully-without-ai.md) | Use all of Hubtask with AI switched off | suggestion |
| [UC-AI-02](./suggestion/UC-AI-02-connect-our-own-ai-provider.md) | Connect our workspace's own AI model | suggestion |
| [UC-AI-03](./suggestion/UC-AI-03-consent-to-ai-processing.md) | Decide whether our content may be sent to a model, and take it back | suggestion |
| [UC-AI-04](./suggestion/UC-AI-04-get-suggestions-and-decide.md) | Get suggestions and decide on each one | suggestion |
| [UC-AI-05](./suggestion/UC-AI-05-use-the-model-our-provider-offers.md) | Use the AI model our provider offers, without setting anything up | suggestion |
| [UC-AI-06](./suggestion/UC-AI-06-decide-which-ai-workspaces-may-use.md) | Decide as a provider which AI our workspaces may use | suggestion |
| [UC-AI-07](./suggestion/UC-AI-07-keep-ai-within-a-budget.md) | Keep AI use within a budget | suggestion |
| [UC-AI-08](./suggestion/UC-AI-08-ask-the-workspace-a-question.md) | Ask the workspace a question | suggestion |
| [UC-AI-09](./suggestion/UC-AI-09-turn-text-into-entries.md) | Turn a piece of text into entries | suggestion |
| [UC-SYN-01](./sync/UC-SYN-01-keep-working-when-the-connection-drops.md) | Keep working when the connection drops | sync |
| [UC-SYN-02](./sync/UC-SYN-02-edit-on-two-devices-without-losing-either-change.md) | Edit on two devices without losing either change | sync |
| [UC-SYN-03](./sync/UC-SYN-03-see-and-forget-my-devices.md) | See and forget my devices | sync |
| [UC-SYN-04](./sync/UC-SYN-04-lose-access-and-have-the-copy-follow.md) | Lose access, and have my device's copy follow | sync |
| [UC-SYN-05](./sync/UC-SYN-05-come-back-after-a-long-time-away.md) | Come back after a long time away, or after a restore | sync |
| [UC-SYN-06](./sync/UC-SYN-06-prove-my-own-client-follows-the-sync-contract.md) | Prove that my own client follows the sync contract | sync |
| [UC-SYN-07](./sync/UC-SYN-07-install-the-app-on-my-computer-or-phone.md) | Install the app on my computer or phone and keep it current | sync |
| [UC-IMP-01](./importer/UC-IMP-01-import-entries-from-a-spreadsheet.md) | Import entries from a spreadsheet | importer |
| [UC-IMP-02](./importer/UC-IMP-02-move-over-from-another-task-app.md) | Move over from Trello, Google Tasks or Microsoft To Do | importer |
| [UC-IMP-03](./importer/UC-IMP-03-see-what-an-import-did.md) | See what an import did | importer |
| [UC-IMP-04](./importer/UC-IMP-04-move-over-from-an-issue-tracker.md) | Move over from an issue tracker with its configuration, history and attachments | importer |
| [UC-IMP-05](./importer/UC-IMP-05-move-a-wiki-space-into-a-hub.md) | Move a wiki space into a hub's pages | importer |
| [UC-IMP-06](./importer/UC-IMP-06-move-a-wiki-space-with-its-history.md) | Move a wiki space with its history and comments | importer |
| [UC-IMP-07](./importer/UC-IMP-07-bring-a-trackers-transitions-sprints-and-boards.md) | Bring an issue tracker's transitions, sprints and boards along | importer |
