# The suite's products as they stand — inventory, 2026-11-23

Read in the code and the documents at `origin/main` `3ad30f7a9`. Covers Knowledge, Posts,
Whiteboards, Service desk, Assets, Time, Goals, Agents, the integrations, the parts of identity and
administration a product touches, the personas and the deployments. The base product, Workflows
and Planning are in [`inventory-work-2026-11.md`](./inventory-work-2026-11.md).
States: V verified, B built, P partial. Every use case serves D1–D7 unless named.

## Declared needs

`core/domain/model/module/Module.go:102-107`: Service desk needs Workflows, Posts needs Knowledge;
nothing else. Every module is off by default and is set at installation, plan, workspace or hub; a
hub only narrows what the workspace allows (`Module.go:75-93`). Goals is the only module whose
records leave a device's copy while it is off (`Module.go:97`).

## Per product

**Knowledge — UC-DOC-01 … 16 (11 V, 7 B with Posts).** Pages and search 01 V; co-editing 02 V;
a line into a task 03 V; backlinks 04 B; templates 05 B; versions 06 B; private notes, daily notes
and restricted pages 07 V; a read-only share with an outsider 08 V (D2–D7); export 09 V; a live
view embedded 10 B; comments 11 B; verification with owner and review date 12 B; portal articles,
deflection and language variants 13 V (D2–D7); files 14 V; drafts 15 B; cover 16 V. Labels are
part of 01. Import is UC-IMP-05.

**Posts — UC-DOC-17 V, 18 V.** Scheduled and pinned posts, discussion under a post, read
confirmations by a deadline (`service/knowledge/Posts.go:1124`).

**Whiteboards — UC-CNV-01 … 10 (6 V, 3 B, 1 P).** Live canvas 01; a sticky note into a task and
entry cards 02; export 03; arranging and seven templates (three retrospectives, Kanban,
brainstorm, flowchart, story map) 04; sessions with votes and a timer 05; history 06; backlinks
07; files 08; comments 09; boards in the page tree 10 P (`service/knowledge/Boards.go`).

**Service desk — UC-SVC-01 … 14 (12 V, 2 B).** Business calendars 01; promises (SLA/OLA) and the
impact × urgency matrix (02, check 14); queues 03; internal notes 04; portal and catalogue 05;
reply templates 06; satisfaction 07; approvals 08–10 (steps, decisions, delegation; levels count
wall hours, 08 *Where it ends*); requester organisations 11; mail replies 12 B; public forms 13;
department directory 14. A major incident is in no use case.

**Assets — UC-AST-01 … 13 (6 V, 7 B).** Objects and types 01; one reconciliation path for every
source 02; duplicates 03; file and SBOM import 04; impact and the inherited protection need 05;
health 06; connectors (GLPI, NetBox, Intune, Entra, Hetzner, OpenStack) 07; alerts (Alertmanager,
Zabbix, Checkmk) 08; objects on incidents and changes 09; owner attestation 10; filter groups and
service map 11; device and licence register to disposal 12; software folding 13.

**Time — UC-TIM-01 … 08 (all V).** Timer and records 01; weekly timesheet 02; approval 03; reports
04; export to accounting 05; capacity and workload 06; absences 07; rates and budgets 08.
UC-TIM-01 *Where it ends*: "No attendance clocking: working-time records under labour law are a
different purpose."

**Goals — UC-GOL-01 … 04 (all V).** Periods, goals and key results fed by views 01; check-ins and
confidence 02; portfolios with health and a read-only roadmap from the plans' schedules 03;
dashboards with cycle time, a mailed digest and CSV 04. Out of scope: check-in reminders and
stakeholder digests (02), OKR quality hints and KPIs (01).

**Agents — UC-AGT-01 … 07 (6 V, 1 B).** Registry with approval to go live, a HIGH risk class
refused 01 B; policy, budget and halt 02; models and consent 03; evaluation sets 04; provenance of
accepted AI values 05; a configuration agent scoped to sections 06; shipped agents for triage,
object suggestion, duplicate review and knowledge drafts 07.

**Integrations — UC-INT-01 … 20 (9 V, 10 B, 1 P).** Webhooks, recovery, secret rotation, polling
01–04; a rule calling HTTP 05; calendar feeds, CalDAV, calendar push 06, 07, 16; OAuth apps 08;
MCP 09; `hubctl` 10; automation platforms 11 P; chat notifications 12; code forges 13; file
stores 14, 17; reporting tools 15; chat capture 18, 19; dashboards in other suites 20. Media
UC-MED-01 … 06 (2 V, 4 B).

**Identity and administration.** Private hubs UC-ID-16 V (D2–D6, `sign_in.private_hubs`); partial
access for guests and children ID-15 B; accounts without a mail address ID-20 V; own logo
UC-INS-22 P (`sign_in.own_branding`; check 5 open for the installed shells); module switch INS-21
V; plans INS-13 V.

## Configuration

* Settings (`docs/reference/settings-matrix.md`): `knowledge.public_links`, `knowledge.cover_images`
  (installation, plan, workspace); `knowledge.drafts` (hub); `servicedesk.public_forms`,
  `goals.public_roadmaps` (installation, plan, workspace); `time.locked_through`, `time.visibility`
  (workspace writer `APPROVE_TIME`); `agents.registered_only`, `config.agent_apply`, `ai.*`,
  `quotas.ai_*`; the person's notification switches `.post`, `.sla`, `.attestation`,
  `.request_reply`. Whiteboards and Assets have no setting beyond their module switch.
* Shipped templates by the modules they switch on: Service desk — `itil_service_desk` (also
  Knowledge, Posts; calendars, promises, reply templates, pages), `approvals`, `customer_support`,
  `facility_requests`, `hr_requests`, `internal_it`, `procurement`. Knowledge and Posts —
  `team_wiki`, `scrum_team`, `classic_project`, `hybrid_project`. Assets — `configuration_items`
  (two classes). Time — `time_standard`, `time_consulting`, `client_project`. Goals —
  `goals_period`, `goals_customer_okr`, `goals_team_health`, `okr`, `portfolio`. No template
  switches Whiteboards or Agents on; `it_asset_register` switches Workflows, not Assets.
* Where a product appears: the products band `navigation.ts:186-195`; hub tools `:726-730`; the
  approvals row behind the desk `:99`; the create menu `create/kinds.ts:52-56`; product homes and
  tabs `product/home.ts:25-97`; settings tabs of desk, time, agents, assets
  (`ServiceDeskView.svelte:84`, `TimeSettingsView.svelte:123`, `AgentsSettingsView.svelte:54`,
  `CmdbView.svelte:58`); the entry panel's approvals, time, goals (`ItemView.svelte:1473-1478`) and
  affected objects (`:1709`); Today's sections `today.ts:140-143`.

## Dependencies that are real but not declared

The desk imports work, workflow and calendar; it shows a requester's objects where Assets is on
(`EntryRequester.go:171`); portal deflection reads Knowledge's articles (DOC-13). Mail intake is
the base inbox (UC-JUM-09 … 12), not the desk. Assets turn alerts and impact into entries. Goals
read views for key results and the plans' schedules for the roadmap. A whiteboard's sticky note
becomes an entry, and the board tree lives in the knowledge package. Agents act on desk entries,
objects and pages. Time records sit on entries.

## Standards: met and promised

Research files in `docs/backlog/suite/research/`: competitors, capability map, products (MUST,
SHOULD, LATER per product), ITSM-CMDB-AI, foundation law and standards, administration.

* **ITIL 4 / ISO 20000** (`standards.md:35`). Met: incident, request, problem and change types,
  the priority matrix, promises on business hours, a change board role with approvals, knowledge
  review. Promised only: major incident (`products.md:17`, a following release). In no use case
  and no template: a change calendar, freeze windows, a continual-improvement register.
* **KCS:** not found.
* **ISO 27001 A.5.9, NIS2, BSI structure analysis** (`products.md:28`, UC-AST-01): met by AST-01,
  05, 10; service model AST-01, 11; CycloneDX and SPDX AST-04.
* **Working-time law** (CJEU C-55/18; `foundation-law-standards-2026-10.md:200`): promised in the
  research, excluded by UC-TIM-01.
* **GoBD:** locked periods (TIM-03, `time.locked_through`).
* **OKR and portfolio** (`standards.md:40`): GOL-01 … 03 met; OKR quality hints excluded.
* **EU AI Act:** the risk class of AGT-01 only; no use case marks AI output as such.

## Personas and deployments

Personas (`docs/vision/personas.md:14-44`): person, member, guest, child, planner, requester,
handler, owner, admin, auditor, self-hoster, operator, platform, integrator, agent, scripter.
Deployments (`deployments.md:13-83`): D1 a private person; D2 a family (private hubs, children,
no mail address needed); D3 a club or small office (second factor, a social sign-in); D4 a company
(directory, auditor); D5 a provider for consumers (platform, plans, provided AI); D6 a provider
for companies (customers configure inside locks); D7 a managed service provider (rebuilt from a
file).

## Surprises

* Approvals are behind the desk, though the suite research calls them generic.
* `standards.md` still uses the old module numbers (SLAs "M4", goals "M6").
* `it_asset_register` does not switch Assets on.
* No template switches Whiteboards or Agents on.
* The desk reads Knowledge and Assets, yet declares only Workflows.
