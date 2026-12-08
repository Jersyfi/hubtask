# Standards baseline: what each product must do to be credible

Researched 2026-11-23 from standards bodies, regulators, framework owners and vendor documentation, partly via
search-result extracts of the cited pages. Every claim carries a URL. "Unconfirmed" means I could not verify the claim
from a source in this run. "Not fetched" marks a canonical primary-source URL (EUR-Lex, W3C, scrumguides.org) cited from
its known location without retrieving it in this run; the claims there are textbook-level, but they have not been re-read.
Products are named only as references. The D-numbers (D4 = company of 20–500 people) follow the levels concept.

Reading guide: each product section gives (1) standards and law, with the concrete requirement each implies, (2) market
table stakes and what distinguishes the leaders, (3) minimum credible set for a company buyer and a personal/household
subset. The synthesis (§12) has the category table and the cross-cutting requirements.

---

## 0. Two legal facts that shape several products

**AI Act timeline, changed in 2026.** The Digital Omnibus on AI (Regulation (EU) 2026/1744, per one law firm) was
published in the Official Journal on 24 July 2026 and in force from 27 July 2026; Annex III high-risk obligations move
from 2 August 2026 to **2 December 2027**.
https://www.whitecase.com/insight-alert/eu-ai-omnibus-enters-force-amending-ai-act ·
https://www.lewissilkin.com/insights/2026/07/27/the-digital-omnibus-on-ai-enters-into-force-today ·
https://www.cuatrecasas.com/en/portugal/intellectual-property/art/digital-omnibus-ai-has-been-published
(the regulation number rests on one source: unconfirmed against the OJ). Article 4 (AI literacy) is kept in a recast,
"obligation of means" form; Article 50(2) marking of synthetic content gets a grace period to 2 December 2026 for systems
already on the market (secondary sources disagree; unconfirmed).
https://www.orrick.com/ja-JP/Insights/2026/07/EU-AI-Act-Update-Digital-Omnibus-Finalizes-8-Compliance-Changes

**Annex III point 4(b)** makes AI "intended to be used to … allocate tasks … or to monitor and evaluate the performance
and behaviour" of workers high-risk. https://artificialintelligenceact.eu/annex/3/ ·
https://ai-act-service-desk.ec.europa.eu/en/employment-0. Commission draft guidelines (2026) say performance/behaviour
monitoring is high-risk where its output systematically evaluates workers, and that pure attendance time-tracking is more
likely outside scope. https://knowledge.dlapiper.com/dlapiperknowledge/globalemploymentlatestdevelopments/2026/eu-commission-publishes-draft-guidelines-on-high-risk-ai-in-employment ·
https://www.mccannfitzgerald.com/knowledge/technology/employment-spotlight-eu-ai-act-draft-guidelines-on-high-risk-ai-classification
Consequence for the suite: an AI agent that assigns tasks to people, or a "productivity" analysis of individuals built
from time or task data, can turn a customer into a deployer of a high-risk system (§11).

---

## 1. Work management (lists, boards, workflows, entry types, forms)

### 1.1 Standards and frameworks
| Source | Concrete requirement it implies |
|---|---|
| GTD (David Allen): Capture, Clarify, Organize, Reflect, Engage https://gettingthingsdone.com/five-steps/ | A frictionless capture inbox; turning an item into a next action or a project; contexts/lists; a recurring review ("Reflect"); a "what next" view. |
| Kanban Method (Kanban University): Visualize, Limit WIP, Manage Flow, Make Policies Explicit, Feedback Loops, Improve/Evolve https://kanban.university/principles/ · glossary https://kanban.university/glossary/ | Boards with columns = states; per-column WIP limits; explicit policies per column (definition of done, pull criteria); classes of service with service-level expectations (e.g. Expedite); flow metrics (cycle time, throughput). |
| Agile Alliance on explicit policies https://www.agilealliance.org/?p=8027291 | Policies visible on the board and easy to change by the team. |
| WCAG 2.2 SC 2.5.7 Dragging Movements https://www.w3.org/TR/WCAG22/ (not fetched) | Every drag on a board (move card, reorder) needs a single-pointer, non-drag alternative. |

No formal standard governs task managers; GTD and Kanban are the reference methods.

### 1.2 Market table stakes (references: Asana, monday.com, ClickUp, Jira)
- Several views of the same items — list, board, calendar, timeline/Gantt, table — and custom fields of many types
  (dropdown, number, text, people, date). https://help.clickup.com/hc/en-us/articles/6303499162647 ·
  https://help.clickup.com/hc/en-us/articles/7257011414807
- Rule-based automation, trigger → action. https://support.monday.com/hc/en-us/articles/360001222900-monday-com-Automations ·
  https://help.asana.com/s/article/progress-status-and-connecting-work-to-goals (Asana rules are plan-gated; extract via
  search, unconfirmed against the rules article)
- Forms feeding items, with conditional logic. https://support.monday.com/hc/en-us/p/work-forms
- Time estimates on items, rolled up, feeding a workload view. https://help.clickup.com/hc/en-us/articles/7253583724695-Time-Estimates-Rollup
- Leaders distinguish themselves by: per-assignee estimates and workload/capacity (ClickUp, Business plan)
  https://help.clickup.com/hc/en-us/articles/7255524972055-Set-Time-Estimates-per-assignee ; configurable work-type
  hierarchies (see `market-2026-11.md`); AI-built forms (monday) https://monday.com/w/workforms.

### 1.3 Minimum credible set
- **D4 company:** items with typed entry types and custom fields; list + board + calendar views; configurable workflow
  (states, transitions, who may move); WIP limits and explicit column policies; assignees, due dates, priorities,
  checklists/subitems, comments, attachments, mentions, watchers; forms that create items; rule automation; saved
  filters; bulk edit; templates; notifications; history per item; import (CSV) and export.
- **Personal/household:** a list with checkboxes, due date and reminder, recurring items, sharing a list with another
  person, a simple board, quick capture (incl. mobile/offline). No workflows, no forms, no WIP limits.

---

## 2. Planning (dependencies, Gantt, critical path, baselines, milestones, sprints, estimates, releases)

### 2.1 Standards and frameworks
| Source | Concrete requirement |
|---|---|
| PMBOK Guide 8th ed. (PMI, Nov 2025): principles + seven performance domains incl. planning/schedule https://www.pmi.org/standards/pmbok | Schedule model with activities, dependencies (FS/SS/FF/SF, lag/lead), durations, milestones; schedule baseline; variance tracking. The 8th edition's domain names: unconfirmed in this run. |
| Critical path method (as implemented in the reference tool): critical tasks need an unbroken chain of linked tasks https://support.microsoft.com/topic/ae6fc31e-3c9e-40f9-8fd9-16f59f3e4650 · https://mpug.com/microsoft-project-critical-path-101 | Forward/backward pass, total float, critical-path highlighting; warnings for unlinked tasks. |
| Baselines: up to 11 baselines per project in the reference tool https://support.microsoft.com/en-us/project/set-and-save-a-baseline | Save a baseline (whole plan or selected tasks), compare planned vs. current, more than one baseline. |
| Earned value basics (PV, EV, AC; SPI = EV/PV, CPI = EV/AC) — PMI standard for EVM https://www.pmi.org/standards (catalogue; specific EVM page unconfirmed) | Needs budget at completion per task, % complete, and actual cost (from time × rate, §7). |
| ISO 21502:2020 Project, programme and portfolio management — guidance on project management https://www.iso.org/standard/74947.html (not fetched) | Guidance, not certifiable: plans, baselines, change control, progress reporting, closure. |
| Scrum Guide 2020: three artefacts with commitments — Product Backlog (Product Goal), Sprint Backlog (Sprint Goal), Increment (Definition of Done); Sprint ≤ one month https://scrumguides.org/scrum-guide.html (not fetched) | Backlog ordering; sprints with goal, start/end; sprint backlog; Definition of Done; burndown is not mandated by the Guide. |
| Kanban Method (§1.1) | Flow planning without sprints; classes of service; service-level expectations. |

### 2.2 Market table stakes (references: Microsoft Project, Jira, Asana, monday.com, ClickUp)
- Gantt/timeline with dependencies and milestones; baselines; critical path
  https://support.microsoft.com/en-us/project/set-and-save-a-baseline ; Planner baselines
  https://techcommunity.microsoft.com/blog/plannerblog/announcing-updates-to-the-baseline-feature-in-microsoft-planner/4369465
- Sprints, backlog, versions/releases on scrum and kanban boards
  https://support.atlassian.com/jira-software-cloud/docs/what-is-a-version/ (from the Jira help index, extract only;
  unconfirmed page text)
- Estimates (time or story points) rolled up; workload. https://help.clickup.com/hc/en-us/articles/6304177391767-Intro-to-Time-Estimates
- Leaders: multi-level roll-up across projects (Jira Plans, see `market-2026-11.md`), resource levelling and EVM
  (Microsoft Project), multiple baselines.

### 2.3 Minimum credible set
- **D4 company:** start/due dates, durations, milestones; FS dependencies at least (SS/FF/SF and lag nice); Gantt with
  drag and non-drag editing; critical path; one saved baseline and variance; sprints (goal, dates, backlog, capacity,
  burndown); releases/versions; estimates in hours and points with roll-up; reschedule on dependency change.
- **Personal/household:** dates and a calendar view; "this before that" (simple dependency) for e.g. a move or
  renovation; milestones. No baselines, no sprints, no critical path.

---

## 3. Knowledge (pages/wiki, versions, templates, sharing)

### 3.1 Standards and frameworks
| Source | Concrete requirement |
|---|---|
| ISO 30401:2018 Knowledge management systems — Requirements (amended 2022, 2024; a revision ISO/DIS 30401 is in progress) https://www.iso.org/standard/68683.html · https://www.iso.org/standard/89436.html | A management system (policy, roles, lifecycle of knowledge). Software implication: ownership, lifecycle state, review, findability, measurement of use. |
| ISO 9001:2015 §7.5 documented information https://www.iso.org/standard/62085.html (not fetched) · explanations https://www.isms.online/iso-9001/clause-7-5-documented-information/ · https://www.isotracker.com/blog/document-control-in-iso-90012015-what-the-standard-requires/ | 7.5.2: identification (title, date, author, reference), review and approval before release. 7.5.3: availability where needed, protection (access, loss of integrity), distribution, retrieval, change control (version control), retention and disposition. The exact clause wording was not re-read: unconfirmed in detail. |
| KCS v6 (Consortium for Service Innovation): Solve Loop — Capture, Structure, Reuse, Improve; Evolve Loop — Content Health, Process Integration, Performance Assessment, Leadership & Communication https://library.serviceinnovation.org/KCS/KCS_v6/KCS_v6_Practices_Guide | Create articles in the flow of solving tickets; article states (draft/approved/published); "flag it or fix it"; link article ↔ ticket; reuse counts; content health metrics. The eighth practice's name: unconfirmed in this run. |

### 3.2 Market table stakes (references: Confluence, Notion, SharePoint)
- Full page history; restoring a version creates a new current copy; compare versions.
  https://confluence.atlassian.com/doc/page-history-and-page-comparison-views-139379.html
- Page-level restrictions and space permissions; deletion to trash with restore.
  https://confluence.atlassian.com/display/DOC/Delete+or+Restore+a+Page
- Templates (custom and shared). Leaders: page verification with expiry and owner reminders (Notion)
  https://www.notion.com/help/guides/verify-knowledge-your-teammates-can-trust-with-page-verification ; restriction
  history is a long-standing open request in Confluence Cloud https://jira.atlassian.com/browse/CONFCLOUD-26643.

### 3.3 Minimum credible set
- **D4 company:** hierarchical pages in spaces; rich editor (headings, tables, embeds, code, attachments); version
  history with diff and restore; templates; page permissions (view/edit) and sharing incl. external read-only links;
  full-text search; comments; page owner and "verified until" date with review reminder; linking pages ↔ work items;
  export (PDF/Markdown/HTML).
- **Document-control option** (ISO 9001 customers): approval workflow before publish, document ID and version label,
  read-only released version, review cycle, retention/archival. This is a switchable option, not the minimum.
- **Personal/household:** notes and simple pages (recipes, manuals, packing lists), sharing with family, search,
  version history. No approvals.

---

## 4. Posts / announcements

### 4.1 Standards and law
No standard defines internal communications software. Requirements come from compliance practice:
- **Policy acknowledgement:** ISO/IEC 27001:2022 control A.5.1 requires policies to be "communicated to and acknowledged
  by relevant personnel" (wording from memory, unconfirmed; standard page https://www.iso.org/standard/27001).
  Read-and-understood records are used for mandatory safety alerts in regulated sectors (community)
  https://techcommunity.microsoft.com/discussions/sharepoint_general/user-acknowledge-sharepoint-document/3189886
- **Works-council co-determination (DE):** a read-tracking feature can reveal individual behaviour and may need works
  council agreement under §87(1) No. 6 BetrVG (from general knowledge; unconfirmed in this run).
- **GDPR:** read receipts are personal data — purpose, retention, Art. 30 record (§12.2).

### 4.2 Market table stakes (references: Haiilo, Workvivo, Zoho Connect, SharePoint news)
- Targeted posts (by group/team), comments/reactions, scheduling, pinning; mandatory read with per-person
  confirmed/not-confirmed list, reminders and export of non-confirmers.
  https://support.haiilo.com/hc/en-us/articles/32567045875474 ·
  https://advocacy-knowledgebase.haiilo.com/hc/en-us/articles/16920188902930 ·
  https://support.workvivo.com/hc/en-gb/articles/4917998046877 ·
  https://help.zoho.com/portal/en/kb/connect/user-guide/posts-feeds/advanced-post-options/articles/mandatory-read
- SharePoint news has no built-in read confirmation; customers add it via flows or marketplace apps (community).
  https://techcommunity.microsoft.com/discussions/sharepointdev/sharepoint-online-news-read-confirmation/1388469

### 4.3 Minimum credible set
- **D4 company:** posts to an audience (all, group, space); rich text and attachments; scheduling and expiry; pin;
  comments/reactions switchable; notification; **acknowledgement required** with confirmed/not-confirmed list,
  reminders, and an exportable, tamper-evident acknowledgement record; versioning of a post after acknowledgement.
- **Personal/household:** a household notice board (e.g. "plumber comes Tuesday"). Acknowledgement off.

---

## 5. Whiteboards

### 5.1 Standards
**None formal.** No standard or framework defines whiteboard software. The applicable requirements are cross-cutting:
accessibility — WCAG 2.2 SC 2.5.7 Dragging Movements and 2.5.8 Target Size, and text alternatives for
non-text content (SC 1.1.1) https://www.w3.org/TR/WCAG22/ (not fetched) — plus permissions, export and retention.
Canvas tools are hard to make accessible; there is no market benchmark I could confirm for whiteboard accessibility
(unconfirmed).

### 5.2 Market table stakes (references: Miro, Confluence whiteboards, Microsoft Whiteboard)
- Sticky notes, shapes, connectors, frames, templates (custom templates shared to team/company)
  https://help.miro.com/hc/articles/360019018899-Custom-Templates
- Board-level permissions incl. who may copy/export; export to image, PDF, CSV.
  https://help.miro.com/hc/articles/360018350399
- Converting stickies into work items (Confluence whiteboards → Jira)
  https://support.atlassian.com/confluence-cloud/docs/integrate-whiteboards-into-your-atlassian-workflow/

### 5.3 Minimum credible set
- **D4 company:** real-time multi-user canvas; stickies, shapes, connectors, text, images, frames; templates
  (retrospective, brainstorm, flow); comments; sticky → work item; view/edit/comment permissions; export PNG/PDF;
  version history or at least undo per session.
- **Personal/household:** a free-form canvas for planning (garden, room layout) — usable on a tablet.

---

## 6. Service desk (portal, queues, SLAs, approvals, CSAT)

### 6.1 Standards and frameworks
| Source | Concrete requirement |
|---|---|
| ITIL 4: 34 practices in three groups (14 general, 17 service, 3 technical) https://itsm.tools/34-itil-4-management-practices/ · https://www.ibm.com/think/topics/it-infrastructure-library | Relevant service practices: **incident management** (log, categorise, prioritise by impact × urgency, assign, escalate, resolve, close), **major incident** procedure, **service request management** (catalogue items, fulfilment, approvals), **problem management** (problem records, known errors, workarounds, link to incidents), **change enablement** (change types standard/normal/emergency, change authority, approval, schedule), **knowledge management**, **service level management** (SLAs, measurement, reporting), **service desk**, **service configuration management** (§8), **relationship/feedback** (CSAT). |
| ISO/IEC 20000-1:2018 SMS requirements, confirmed 2023 https://www.iso.org/standard/70636.html | Clause 8 operational processes include service catalogue, SLM, incident, service request, problem, change, release & deployment, configuration, capacity, availability, continuity, customer satisfaction (clause list from general knowledge; unconfirmed in this run). Implies auditable records for each. |
| KCS (§3.1) | Knowledge captured in ticket flow; articles linked to tickets. |

### 6.2 Market table stakes (references: Jira Service Management, Freshservice, Zendesk, ServiceNow)
- Customer portal per service, help center with knowledge search for deflection.
  https://support.atlassian.com/jira-service-management-cloud/docs/get-to-know-the-main-jira-service-management-features/
- Agent queues for triage and assignment. https://support.atlassian.com/jira-service-management-cloud/docs/make-a-queue-for-your-team/
- SLAs with start/pause/stop conditions, goals per request type, business-hours calendars with holidays.
  https://support.atlassian.com/jira-service-management-cloud/docs/set-up-sla-calendars ·
  https://confluence.atlassian.com/servicemanagementserver112/create-and-edit-sla-calendars-1688901051.html
- Service catalogue and approvals (groups, chains, email approval).
  https://support.freshservice.com/support/solutions/articles/50000011144-how-to-create-and-assign-approvals-in-freshservice ·
  https://support.freshservice.com/support/solutions/articles/50000004955-service-request-and-change-approval-via-email
- CSAT survey after solve, per channel. https://support.zendesk.com/hc/en-us/articles/7689997846554-Sending-a-CSAT-survey-to-your-customers
- Leaders: problem/change modules linked to CMDB, AI triage (Freshservice) https://www.freshworks.com/freshservice/it-service-catalog-management/,
  omnichannel (email, chat, chat tools). ServiceNow documentation was not consulted in this run.

### 6.3 Minimum credible set
- **D4 company:** request types with forms; portal with login and email intake; queues; priority (impact × urgency);
  SLA timers with calendars, pause, breach warnings and reports; internal notes vs. public replies; canned responses;
  approvals (single and multi-step); knowledge-base deflection; CSAT; incident and service-request types; problem and
  change as an option (ITIL option); major-incident flag with communication; link to assets.
- **Personal/household:** not a use case. A club or small office uses a "requests" form + queue (e.g. a club's
  facilities requests) without SLAs.

---

## 7. Assets / CMDB

### 7.1 Standards and frameworks
| Source | Concrete requirement |
|---|---|
| ISO/IEC 27001:2022 Annex A 5.9 Inventory of information and other associated assets https://www.iso.org/standard/27001 (not fetched; control text from general knowledge, unconfirmed) | An inventory with an **owner** per asset, kept up to date; supports A.5.10 acceptable use and A.5.11 return of assets. |
| ISO/IEC 19770-1 IT asset management systems — Requirements (series ISO/IEC 19770) https://www.iso.org/standard/68531.html (not fetched; current edition and status unconfirmed) | Lifecycle (request → acquire → deploy → retire → dispose), software entitlements and licence compliance (19770-2 SWID tags, 19770-3 entitlement schema — unconfirmed). |
| ITIL 4 service configuration management and IT asset management practices https://itsm.tools/34-itil-4-management-practices/ | Configuration items with types, attributes and relationships; CI ↔ service ↔ incident/change links; verification/audit. |

### 7.2 Market table stakes (references: Jira Service Management Assets, Freshservice, ServiceNow)
- Object schemas with object types, attributes, references between objects; role-based schema permissions.
  https://support.atlassian.com/jira-service-management-cloud/docs/building-an-object-schema-for-it-assets-management-itam/
- ITAM templates, imports (CSV, discovery), link assets to requests.
  https://www.atlassian.com/software/jira/service-management/product-guide/getting-started/asset-and-configuration-management
- Leaders: automated discovery, software licence management, dependency maps / service impact (unconfirmed in detail).

### 7.3 Minimum credible set
- **D4 company:** configurable asset types and attributes; owner and location; lifecycle status; relations
  (installed on, used by, depends on); link to tickets/work items; history per asset; CSV import/export; QR/barcode
  label (nice); warranty/contract dates with reminders.
- **Personal/household:** an inventory of household items for insurance (photo, receipt, purchase date, warranty end)
  and a club's equipment list with lend-out.

---

## 8. Time tracking (timer, timesheets, approvals, capacity, rates, budgets)

### 8.1 Law and standards
| Source | Concrete requirement |
|---|---|
| CJEU C-55/18 CCOO v Deutsche Bank, 14 May 2019 https://curia.europa.eu/jcms/upload/docs/application/pdf/2019-05/cp190061en.pdf | Member States must require employers to set up "an objective, reliable and accessible system enabling the duration of time worked each day by each worker to be measured" (para. 60, via https://fra.europa.eu/sv/caselaw-reference/cjeu-case-c-5518-judgment). |
| German Federal Labour Court (BAG), 13 Sept 2022, 1 ABR 22/21 — duty to record working time derived from §3(2) No. 1 ArbSchG; no works-council initiative right to introduce a system https://www.hensche.de/bag-gesetzliche-pflicht-des-arbeitgebers-zur-arbeitszeiterfassung-bag-beschluss-vom-13.09.2022-1-abr-22-21.html · https://nortonrosefulbright.com/de-de/wissen/publications/c5306eab/working-time-compliance-bag-ruling-on-systematic-recording-of-working-time (BAG's own press release not retrieved: unconfirmed) | Records of start, end and duration (incl. overtime) per employee per day; delegation to employees allowed, employer stays responsible. |
| German draft amendment of the ArbZG (BMAS Referentenentwurf, reported June 2026): electronic recording in principle, fines, transition periods https://www.haufe.de/personal/arbeitsrecht/arbeitszeitgesetz-bmas-legt-gesetzentwurf-zur-zeiterfassung-vor_76_592538.html · https://www.freshfields.com/de/unser-denken/briefings/2026/06/ruckschritt-bei-der-arbeitszeitreform | Not law yet (status unconfirmed). Design for: electronic same-day recording, start/end/duration, employee access to own records, export for authorities, retention of at least two years (current §16(2) ArbZG; from general knowledge, unconfirmed). |
| Directive 2003/88/EC https://eur-lex.europa.eu/eli/dir/2003/88/oj (not fetched) | 11 h daily rest (Art. 3), 24 h weekly rest (Art. 5), 48 h average weekly maximum (Art. 6), breaks (Art. 4), 4 weeks paid leave (Art. 7). Implies rest-period and maximum-hours checks on recorded times. |
| GDPR Art. 88 (employment context), Art. 5(1)(c),(e) minimisation and storage limitation https://eur-lex.europa.eu/eli/reg/2016/679/oj (not fetched); WP29 Opinion 2/2017 on data processing at work (summary) https://iapp.org/news/a/wp29-releases-extensive-employee-privacy-guidance | Legal basis = legal obligation for working time; no hidden monitoring; proportionality; purpose separation between legally required working-time records and project/billing time; access limited to those who need it. |
| AI Act Annex III 4(b) (§0) | Do not derive individual performance scores from time data with AI unless the customer accepts high-risk obligations. |

### 8.2 Market table stakes (references: Harvest, Clockify, Toggl Track, Tempo)
- Timer and manual entries, idle detection; billable flag; rates at workspace/project/user/task level with history;
  project estimates and fixed-fee budgets with alerts. https://toggl.com/track/features/ ·
  https://toggl.com/features/billable-hours
- Submit/approve timesheets, flexible approval per project, reminders, lock after approval, withdraw approval.
  https://support.getharvest.com/hc/en-us/articles/360048181832 ·
  https://clockify.me/help/track-time-and-expenses/approval
- Leaders: capacity/workload planning, overtime rules, kiosk/attendance mode (unconfirmed per vendor).

### 8.3 Minimum credible set
- **D4 company:** timer and manual entry against work items/projects; daily start/end/breaks (working-time mode)
  separate from project-time allocation; weekly timesheet; submit → approve/reject → lock, with audit of later changes;
  billable flag, rates with effective dates, budgets (hours and money) with alerts; capacity per person; reports and
  export (CSV, API); employee self-view of own records; rest-period and maximum-hours warnings; retention setting.
- **Personal/household:** a timer for freelancers or hobby projects, a simple report. No approvals.

---

## 9. Goals / OKR / portfolios / dashboards

### 9.1 Frameworks
| Source | Concrete requirement |
|---|---|
| OKR as defined by its originators' circle (John Doerr, Andy Grove lineage): objective = "what is to be achieved", key results = measurable, time-bound, few per objective https://www.whatmatters.com/faqs/okr-meaning-definition-example · glossary https://www.whatmatters.com/resources/okr-glossary | Objective with 3–5 key results (count recommendation unconfirmed in this run); numeric KR with start/target/current; cycle (quarter); alignment up/down; regular check-ins; scoring/grading at cycle end; committed vs. aspirational. |
| Balanced Scorecard (Kaplan & Norton, 1992): four perspectives — financial, customer, internal process, learning and growth https://hbr.org/1992/01/the-balanced-scorecard-measures-that-drive-performance-2 (not fetched) | Group goals/measures by perspective; target vs. actual per measure. A tag/grouping, not a separate product. |
| Portfolio management: ISO 21502 family / PMI Standard for Portfolio Management https://www.pmi.org/standards (catalogue; unconfirmed) | Portfolio of projects with status, health, priority, resources. |

### 9.2 Market table stakes (references: Asana Goals/Portfolios, Jira/Atlassian Goals, Microsoft Viva Goals)
- Goals with sub-goals, automatic progress from sub-goals or projects (average for %, sum for numbers), status updates.
  https://help.asana.com/s/article/progress-status-and-connecting-work-to-goals
- Portfolios grouping projects with health, dashboards, status updates, workload; plan-gated.
  https://help.asana.com/s/article/organizational-strategic-planning (extract)
- Key results as quantifiable goals https://learn.microsoft.com/en-gb/viva/goals/get-to-know-okrs (Viva Goals was
  announced as retired; unconfirmed in this run).

### 9.3 Minimum credible set
- **D4 company:** objectives and key results with owner, cycle, start/target/current, confidence/status; alignment
  tree; progress roll-up from KRs and linked work; check-ins with history; portfolio list of projects with status,
  owner, dates, health; dashboards with configurable widgets (counts, charts, progress) over saved filters.
- **Personal/household:** personal goals (savings target, training plan) with a progress bar and linked tasks.

---

## 10. Agile methods inside work management and planning

Covered in §1 (Kanban) and §2 (Scrum). One extra requirement: the method is a configuration (board with WIP limits,
sprint cadence), not a separate product. Scrum Guide 2020 removed "Development Team" in favour of "Developers" and
added the Product Goal https://scrumguides.org/revisions.html (not fetched).

---

## 11. Governed AI agents

### 11.1 Law and standards
| Source | Concrete requirement for the suite (as provider) and its customers (as deployers) |
|---|---|
| AI Act Art. 4 AI literacy (recast by the Omnibus) https://artificialintelligenceact.eu/article/4/ (not fetched) | Customers must take measures for staff literacy; suite helps with in-product explanation of what agents do and their limits. |
| AI Act Art. 50 transparency https://artificialintelligenceact.eu/article/50/ (not fetched) | 50(1): people must be informed they interact with an AI system unless obvious → label agent messages and agent-made changes. 50(2): machine-readable marking of synthetic content (grace to 2 Dec 2026 for existing systems, §0). 50(4): deployers disclose AI-generated text published to inform the public → a "generated by AI" marker on posts. |
| AI Act Art. 26 deployer obligations for high-risk systems (from 2 Dec 2027 for Annex III) https://ai-act-service-desk.ec.europa.eu/en/ai-act/article-26 | If an agent allocates tasks or evaluates workers (Annex III 4(b)): use per instructions, human oversight by competent people, keep logs ≥ 6 months, inform workers and representatives before use, monitor and suspend. → The suite must provide logs, an oversight/approval mode, an off switch, and instructions for use. |
| AI Act Art. 12 / Art. 19 record-keeping (providers of high-risk systems) https://artificialintelligenceact.eu/article/12/ (not fetched) | Automatic event logs over the system's lifetime. |
| AI Act Art. 2(10): natural persons in a purely personal non-professional activity are outside deployer obligations https://artificialintelligenceact.eu/article/2/ (not fetched) | Household use carries no deployer duties. |
| ISO/IEC 42001:2023 AI management system https://www.iso.org/standard/42001 · https://www.iso.org/home/insights-news/resources/iso-42001-explained-what-it-is.html | Customers certifying under 42001 need: AI policy, risk assessment, impact assessment, data governance, documented roles, monitoring → product must expose an inventory of agents, their scopes, data sources, and change history. |
| GDPR Art. 22 (automated decisions) and Art. 35 DPIA https://eur-lex.europa.eu/eli/reg/2016/679/oj (not fetched) | No legally significant automated decision about a person without human involvement; DPIA support material. |

### 11.2 Market practice
I did not research vendor agent-governance documentation in this run; market table stakes for governed agents are
**unconfirmed** here (see `market-2026-11.md` and `methods-2026-11.md` for the vendor survey, if covered there).

### 11.3 Minimum credible set
- **D4 company:** agents act with a named identity and the permissions of a scoped role (never more than the invoking
  user); every action logged (who triggered, prompt/tool calls, data touched, result) and retained ≥ 6 months by
  default; human approval mode for writes; clear AI labelling of content and changes; per-tenant on/off and per-product
  scope; choice of model/provider including self-hosted; no training on customer data; agent inventory for 42001;
  no person scoring by default.
- **Personal/household:** an assistant that drafts lists or summarises pages, clearly labelled, off by default.

---

## 12. Synthesis

### 12.1 Product × credibility

| Product | Must for credibility (D4) | Nice to have | Out of scope for a work suite |
|---|---|---|---|
| Work management | Entry types, custom fields, list/board/calendar, workflows, WIP limits + column policies, forms, rule automation, templates, bulk edit, item history, CSV import/export | Flow metrics (cycle time, CFD), classes of service, AI-built forms | Full BPM engine (BPMN execution) |
| Planning | Dependencies (FS+), milestones, Gantt with non-drag editing, critical path, 1 baseline + variance, sprints with goal/backlog/burndown, releases, estimate roll-up | Multiple baselines, SS/FF/SF + lag, resource levelling, EVM (SPI/CPI), Monte Carlo forecasts | Full PPM financials, enterprise resource scheduling across organisations |
| Knowledge | Pages/spaces, rich editor, versions with diff/restore, templates, permissions + external read links, search, owner + review date, export | Document-control option (approval, document ID, released version, retention), KCS article states, read analytics | Records-management system of record, e-signature |
| Posts | Audience targeting, scheduling/expiry, pin, comments switchable, acknowledgement with list, reminders, exportable record | Multichannel (email, mobile push), surveys | Employee-app/intranet CMS, newsletter marketing |
| Whiteboards | Real-time canvas, stickies/shapes/connectors/frames, templates, comments, sticky → item, permissions, PNG/PDF export | Timers/voting, diagram libraries, presentation mode | Professional diagramming (UML/BPMN validation), CAD |
| Service desk | Portal + email intake, request types/forms, queues, impact×urgency priority, SLA with calendars/pause/breach, approvals, KB deflection, CSAT, incident + request | Problem, change enablement, major incident, omnichannel chat, AI triage | Telephony/contact centre, field-service dispatch |
| Assets | Configurable types/attributes, owner, status lifecycle, relations, link to tickets, history, import/export | Discovery agents, licence compliance (19770), QR labels, impact maps | Network monitoring, MDM/endpoint management, depreciation accounting |
| Time tracking | Timer + manual, working-time mode (start/end/breaks) separate from project time, timesheets with approval and lock, rates with dates, budgets + alerts, self-view, rest/max-hours warnings, export | Capacity planning, overtime accounts, kiosk/terminal clock-in, invoicing hand-off | Payroll, statutory leave administration, invoicing/accounting |
| Goals/portfolios | OKR with KRs (start/target/current), cycles, alignment, check-ins, roll-up from work, portfolio list, dashboards | Scoring/grading, BSC perspectives, strategy maps, what-if | Corporate performance management, compensation-linked reviews |
| AI agents | Scoped identity and permissions, full action log ≥ 6 months, human-approval mode, AI labels, tenant on/off, model choice incl. self-hosted, no training on data | Evaluation dashboards, cost budgets, agent marketplace | Autonomous people evaluation (Annex III 4(b)) as a default feature |

### 12.2 Cross-cutting requirements every product must meet

1. **Audit trail.** Who did what, when, to which object, before/after for fields; tamper-evident; exportable; no user
   content in operational logs. Needed for ISO 9001 §7.5.3 change control, ISO/IEC 20000-1 records, ISO/IEC 27001
   (logging control A.8.15 — unconfirmed) https://www.iso.org/standard/27001, AI Act Art. 26(6) logs
   https://ai-act-service-desk.ec.europa.eu/en/ai-act/article-26, and acknowledgement records (§4).
2. **Permissions.** Role-based per tenant, space and object; guest/external access; least privilege; agents never above
   the invoking user. ISO/IEC 27001 access-control controls https://www.iso.org/standard/27001 (not fetched).
3. **Export and portability.** Per-object (PDF/CSV/Markdown) and whole-tenant export in open formats; GDPR Art. 20
   portability https://eur-lex.europa.eu/eli/reg/2016/679/oj (not fetched); for hosting providers, the EU Data Act's
   switching obligations for data processing services (Regulation (EU) 2023/2854, applying from 12 Sept 2025)
   https://eur-lex.europa.eu/eli/reg/2023/2854/oj (not fetched; applicability date from general knowledge, unconfirmed).
4. **Retention and deletion.** Configurable retention per object type (working-time records ≥ the national minimum;
   AI logs ≥ 6 months; acknowledgements as long as the policy applies); legal hold; trash with restore; GDPR Art. 5(1)(e)
   storage limitation and Art. 17 erasure https://eur-lex.europa.eu/eli/reg/2016/679/oj (not fetched).
5. **Records of processing.** GDPR Art. 30 requires controllers and processors to keep records of processing activities
   (purposes, categories of data and recipients, retention, security measures) https://eur-lex.europa.eu/eli/reg/2016/679/oj
   (not fetched). The suite should ship a per-product processing description (time data, read receipts, AI logs) that
   customers can copy into their Art. 30 record, plus a DPA (Art. 28) for hosting providers.
6. **Accessibility.** WCAG 2.2 AA for every product https://www.w3.org/TR/WCAG22/ (not fetched). The officially
   harmonised EN 301 549 is still v3.2.1 (WCAG 2.1) per the Commission
   https://digital-strategy.ec.europa.eu/en/policies/web-accessibility-directive-standards-and-harmonisation ; a vendor
   reports ETSI published v4.1.1 referencing WCAG 2.2 AA on 2 Sept 2026 (unconfirmed)
   https://www.deque.com/en-301-549-compliance/. The European Accessibility Act (Directive (EU) 2019/882) applies from
   28 June 2025 to listed consumer products and services https://www.levelaccess.com/topics/laws-and-standards/european-union/european-accessibility-act ;
   whether a work suite falls in its scope is unconfirmed, but public-sector buyers require EN 301 549 under the Web
   Accessibility Directive and public procurement. Specific traps: drag-only interactions on boards, Gantt and
   whiteboards (SC 2.5.7), small targets (SC 2.5.8), focus hidden under sticky headers (SC 2.4.11).
7. **API and integration.** A documented public API covering every object, webhooks, and import from the market leaders;
   identity via SSO (SAML/OIDC) and provisioning (SCIM) for D4 buyers (market expectation; vendor references not
   collected in this run — unconfirmed).
8. **Employee-data safeguards.** No hidden monitoring; individual analytics off by default; works-council-friendly
   configuration (aggregate-only reports); WP29 Opinion 2/2017 https://iapp.org/news/a/wp29-releases-extensive-employee-privacy-guidance ;
   Annex III 4(b) boundary for AI (§0).
9. **Offline and mobile** for capture-heavy products (lists, time tracking, posts reading) — market expectation for the
   personal tier (unconfirmed; no source collected).

### 12.3 Always-on minimum vs. switchable options (proposal derived from the above)

- **Always on (every tenant, incl. household):** items with lists and boards, comments, attachments, due dates and
  reminders, recurring items, sharing, search, pages with versions, notifications, audit trail, export, permissions,
  accessibility. These are what a private person uses and what every other product builds on.
- **Switchable options per product**, each a coherent standards-backed cut:
  workflows + WIP + forms (Kanban/process); dependencies + Gantt + baselines + critical path (PMBOK/ISO 21502);
  sprints + releases (Scrum); document control (ISO 9001 §7.5); acknowledgements (policy compliance);
  service desk core (ITIL request + incident + SLM) and an ITIL extension (problem, change, major incident);
  assets core and ITAM/licences (ISO/IEC 19770); project time vs. working time (C-55/18, BAG) and approvals;
  OKR and portfolios; AI agents (AI Act Art. 50 always; Art. 26 support when an agent allocates or evaluates work).

---

## 13. Unconfirmed in this run

- Regulation number (EU) 2026/1744 for the AI Omnibus; Article 50(2) grace date 2 Dec 2026; Article 4 recast wording.
- ISO/IEC 27001:2022 control wording for A.5.1 (acknowledgement), A.5.9, A.8.15; ISO/IEC 19770-1 current edition and
  page number; ISO/IEC 20000-1 clause 8 process list; ISO 9001 §7.5.2/7.5.3 exact wording.
- BAG press release text (relied on secondary sources); German ArbZG draft status; §16(2) ArbZG two-year retention.
- §87(1) No. 6 BetrVG applying to read-tracking.
- PMBOK 8th edition performance-domain names; PMI EVM standard page.
- KCS v6 eighth practice name; OKR "3–5 key results" recommendation; Viva Goals retirement.
- EN 301 549 v4.1.1 publication and harmonisation; EAA scope for work suites; Data Act applicability date.
- Whiteboard accessibility benchmarks; vendor agent-governance features; SSO/SCIM, offline as market table stakes.
- "Not fetched" canonical URLs: EUR-Lex (GDPR, Directive 2003/88/EC, Data Act), W3C WCAG 2.2, scrumguides.org,
  artificialintelligenceact.eu Articles 2, 4, 12, 50, ISO pages 62085, 74947, 68531, 27001, HBR 1992.
