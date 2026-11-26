# Work-breakdown hierarchies in methods, frameworks and standards

Research date: 2026-11-21. Purpose: input for a configurable work hierarchy with shipped presets.

**How to read this.** Every factual claim carries a source URL. Three markers are used:

- **[standard]** — stated by the method's own primary source, which was read for this study.
- **[practice]** — common tool or community practice, not defined by the standard.
- **[unconfirmed]** — could not be confirmed from a source read in this study (often because the primary text is paywalled or behind a login). Treat as a hypothesis to verify. A consolidated list is in section 14.

Several primary texts are paywalled (PRINCE2 7 manual, PMBOK Guide, PMI Practice Standard for WBS, ISO 21502/21511, ISO/IEC/IEEE 29148 and 15288, DIN 69901, ITIL 4 practice guides, DO-178C). For those, the study relies on official summaries, tables of contents, or secondary sources, and says so.

---

## 1. Scrum (Scrum Guide 2020) and common practice

### What the Scrum Guide defines [standard]

Source for this whole subsection: https://scrumguides.org/scrum-guide.html

| Element | Kind | Notes |
|---|---|---|
| Product Goal | Outcome (commitment of the Product Backlog) | "describes a future state of the product" |
| Product Backlog | Ordered list | "an emergent, ordered list of what is needed to improve the product" |
| Product Backlog item (PBI) | Work / requirement, untyped | Refinement is "breaking down and further defining Product Backlog items into smaller more precise items" |
| Sprint Goal | Outcome (commitment of the Sprint Backlog) | "the single objective for the Sprint" |
| Sprint Backlog | Plan | Sprint Goal + selected PBIs + "an actionable plan for delivering the Increment" |
| Smaller work items | Steps | Planning is "often done by decomposing Product Backlog items into smaller work items of one day or less" |
| Increment | Deliverable | "a concrete stepping stone toward the Product Goal"; bound by the Definition of Done |

- **The Scrum Guide does not use the words "epic", "user story", "task" or "story points".** It defines exactly one item type (PBI) and an unnamed, optional decomposition into "smaller work items". So Scrum itself has **one work level plus an optional second**.
- **Splitting, not nesting:** refinement replaces a large PBI by smaller PBIs; the guide does not say the large item survives as a parent.
- **Time-box:** the Sprint, "fixed length events of one month or less". It is a container of selected PBIs, not a parent.
- **Attributes:** PBIs get description, order and size through refinement; "The Developers who will be doing the work are responsible for the sizing". A PBI is ready when it "can be Done by the Scrum Team within one Sprint". Acceptance criteria are not named by the guide; the Definition of Done applies to the Increment.
- **Views/reports:** the guide prescribes none; it says "Various practices exist to forecast progress, like burn-downs, burn-ups, or cumulative flows".
- **Goals are commitments attached to artifacts** (Product Goal ↔ Product Backlog, Sprint Goal ↔ Sprint Backlog), not parents of items.

### Common practice [practice]

- Tools ship Epic → (Feature) → User Story / PBI → Task. Azure Boards documents four default processes: Basic (Epic → Issue → Task), Agile (Epic → Feature → User Story → Task), Scrum (Epic → Feature → Product Backlog Item → Task), CMMI (Epic → Feature → Requirement → Task), with Bugs alongside the story or task level; it adds: "If you need more than two or three backlog levels, add more". https://learn.microsoft.com/en-us/azure/devops/boards/work-items/guidance/choose-process
- Portfolio levels in that tool exist "to understand the scope of work across several teams and see how that work rolls up into broader initiatives" (same URL) — i.e. parents cross team boundaries.
- Theme → Initiative → Epic → Story → Sub-task as described by Atlassian, and Jira's default Epic → Story/Task/Bug → Sub-task with configurable levels above epic: **[unconfirmed]** — the Atlassian pages could not be read (https://www.atlassian.com/agile/project-management/epics-stories-themes returned navigation only).
- Typical views in practice: ordered backlog, sprint backlog, task board, burndown/burnup, velocity. Only burn-downs, burn-ups and cumulative flow are mentioned by the guide, as optional.

---

## 2. Kanban (Kanban Method), Flight Levels

Source unless noted: the official Kanban Guide of Kanban University, https://kanban.university/kanban-guide/ [standard]

- **No prescribed hierarchy.** The unit is the **work item**; a **work item type** is "A grouping of work items that behave similarly and follow the same workflow". Types are a classification, not levels.
- **Class of service:** "A specific level of service applied to the treatment of a work item established through a defined set of policies"; archetypes Expedite, Fixed Date, Intangible, Standard. An attribute, orthogonal to type and hierarchy.
- **Swimlanes:** "Some boards use horizontal swimlanes to further enhance the visualization of policies"; lanes may split by type or client. Swimlanes by *parent item* are tool practice [practice] (e.g. vendor "portfolio lanes" where parent cards advance as child cards finish, percent complete = completed children / total children: https://www.nimblework.com/blog/swiftkanban-feature-update-sept-2016/).
- **Commitment and delivery points:** "Every board shows at least one clear commitment point and delivery point". Before commitment, items are *options* managed **upstream** (discovery); after it, downstream delivery. Upstream/downstream are workflow segments, not hierarchy levels.
- **WIP limits** may apply per state, person, lane, work type or whole system.
- **Scale:** the guide speaks of boards "placed at different levels of granularity" that relate to each other, with WIP limited at different levels. It does not name a "portfolio kanban"; the Kanban Maturity Model does list the practice "Visualize project progress on a portfolio kanban board" (https://businessmap.io/wp-content/uploads/website-images/kanban-resources/Kanban_Maturity_Model_Practices.pdf).
- **Metrics/views:** board with WIP limits, lead time, throughput, cumulative flow diagram ("A chart showing the cumulative number of arrivals and departures of work items from each step in the workflow"). No time-boxes; cadences are meetings.
- **Attributes:** type, class of service, dates for lead time. Estimates are not required by the guide.

**Flight Levels** (https://www.flightlevels.io/): three levels of scope — Level 1 operational ("Work of individual teams or departments"), Level 2 coordination ("Establish workflows for your cross-functional topics"), Level 3 strategic ("Bridge the gap between strategy and execution"). They describe boards at different organisational altitudes whose items are linked across boards; the page does not define a fixed item-type ladder. Whether items on a higher level are formally parents of lower-level items: **[unconfirmed]** from the primary source.

**Implication:** Kanban needs 1 level minimum, free typing, classes of service as an attribute, and optional cross-board parent links of arbitrary depth.

---

## 3. SAFe 6.0

Primary site: https://framework.scaledagile.com/ — most article bodies are behind a login; only the public excerpts were readable. Claims below are limited to those.

### Item types [standard, from public excerpts]

- The requirements model expresses system behaviour through "Epics, Capabilities, Features, Stories, and Nonfunctional Requirements (NFRs)". https://framework.scaledagile.com/safe-requirements-model
- **Strategic Themes** — "portfolio-level business objectives that provide competitive differentiation and strategic advantage", "best stated in Objective and Key Result (OKR) format". Teams *reference* them when defining epics and features. They **influence and align; they do not contain epics**. https://framework.scaledagile.com/strategic-themes
- **Epic** — "a significant solution development initiative". Business epics deliver value directly; enabler epics extend the architectural runway. Each epic needs "an MVP, a Lean business case, and an estimate of costs", is approved by portfolio leadership, and flows through the Portfolio Kanban. The page has a section distinguishing portfolio epics from ART/Solution Train epics. https://framework.scaledagile.com/epic and https://framework.scaledagile.com/portfolio-kanban
- **Capability** — "represents large solution functionality" whose "implementation often spans multiple ARTs"; sized to fit a PI. https://framework.scaledagile.com/features-and-capabilities
- **Feature** — "represents solution functionality that delivers business value", "sized to be delivered by an Agile Release Train within a PI". Features "can come from an ART's local context or from splitting epics or capabilities"; teams "split features into stories". Prioritised by WSJF at PI boundaries. (same URL)
- **Story** — "short descriptions of a small piece of desired functionality written from the user's perspective"; user stories and enabler stories; small enough to finish within an iteration; some stories come from features, others from the team's local context. The page calls Epic, Capability, Feature, Story the four tiers. https://framework.scaledagile.com/story
- **Enablers** — "backlog items that extend the architectural runway"; types exploration, architecture, infrastructure, compliance; they exist "as epics, capabilities, features, or stories". An enabler is therefore a **variant at every level, not a level**. https://framework.scaledagile.com/enablers
- **Task** — below the story. Not confirmed from the official site (login wall). IBM's SAFe 6.0 process template has Task "planned for a sprint and estimated in hours", "typically linked to a story by using a parent or child link" — tool practice. https://www.ibm.com/docs/en/SSUC3U_7.1/com.ibm.jazz.platform.doc/topics/safe60.html

### Time-boxes (orthogonal) [standard]

- **Planning Interval (PI):** a timebox, typically 8–12 weeks, usually four or five development iterations plus one Innovation and Planning iteration. https://framework.scaledagile.com/planning-interval
- **Iteration:** the team time-box a story must fit (story page above).
- **PI Objectives** are goals, not items; the IBM template models "PI objective" as its own type at ART or team level (IBM URL above).

### Configurations

The site names four: Essential, Large Solution, Portfolio, Full. https://framework.scaledagile.com/safe-6-0-configurations — the page shows only images. Which item levels each configuration includes (commonly stated as: Essential = Feature/Story; Large Solution adds Capability; Portfolio adds Epic; Full has all): **[unconfirmed]** from the primary source.

### Resulting ladder

| Level | Item | Fits in | Spans |
|---|---|---|---|
| (alignment, not a parent) | Strategic Theme | — | portfolio |
| 1 | Epic (business / enabler; portfolio or ART) | multiple PIs **[unconfirmed]** | multiple ARTs for portfolio epics |
| 2 | Capability (optional) | one PI | multiple ARTs |
| 3 | Feature | one PI | one ART, several teams |
| 4 | Story | one iteration | one team |
| 5 | Task (optional) | within the iteration | one person [practice] |

- **Skipping is normal:** features may come from an epic directly (no capability) or from "local context" with no parent at all; stories likewise may have no feature.
- **Depth: 5 work levels** in the fullest form — more than four.
- **Attributes not confirmed from public text:** benefit hypothesis and acceptance criteria on features, story points on stories, the epic hypothesis statement, Portfolio Kanban state names — **[unconfirmed]**.
- **Views:** Portfolio Kanban for epics [standard, URL above]; ART/Solution/Team Kanban, PI planning board with dependencies, roadmap — **[unconfirmed]** from primary text.

---

## 4. LeSS, Scrum@Scale, Nexus, Disciplined Agile

| Framework | What it adds | Source |
|---|---|---|
| **LeSS** | One Product Backlog for all teams; deliberately *no* separate words for big and small items (it avoids "different words for small item (story?) or big item (epic?)"); "finer grained items at the top and coarser grained items further down". Splitting big items is a core refinement activity. | https://less.works/less/framework/product-backlog , https://less.works/less/framework/product-backlog-refinement |
| **LeSS Huge** | **Requirement Areas** ("customer-centric categories of PBIs"); an Area Backlog is "a view into the PB based on the requirement area"; "Each PBI belongs to one Area Backlog". An area is a **grouping/view attribute**, not a parent item. | https://less.works/less/less-huge/area-product-backlog |
| **Nexus** | "approximately three to nine Scrum Teams"; artifacts Product Backlog (Product Goal), Nexus Sprint Backlog (Nexus Sprint Goal), Integrated Increment (Definition of Done); makes cross-team dependencies transparent. No item hierarchy found in the part read. | https://www.scrum.org/resources/online-nexus-guide |
| **Scrum@Scale** | A hierarchy of **teams** (Scrum of Scrums, SoSoS, Executive Action Team, Executive MetaScrum), not of items. No epics/stories defined; only: "A Chief Product Owner's backlog contains items which are larger in scope than an individual team's backlog". | https://www.scrumatscale.com/scrum-at-scale-guide-online/ |
| **Disciplined Agile** | A toolkit of options; its historic default is the "work item list", an ordered stack extending Scrum's product backlog (per search summary of the PMI page). Any item hierarchy, "work item pool" or classes of service in DA: **[unconfirmed]** — https://www.pmi.org/disciplined-agile/agile/backlogmanagement returned HTTP 403. | — |

**Implication:** these add *cross-team scope* (one backlog, several teams; larger items owned above team level) and *area groupings*, not new mandatory levels. Retention of split "ancestor" items in LeSS: **[unconfirmed]**.

---

## 5. PRINCE2 (7th edition), MSP, MoP

The official manual is paywalled. Sources: a glossary that states it is based on the 7th edition (https://knowledgetrain.co.uk/project-management/prince2/prince2-glossary), Wikipedia (https://en.wikipedia.org/wiki/PRINCE2), https://en.wikipedia.org/wiki/Product-based_planning. All secondary.

### Structure

| Element | Kind | Definition (secondary source) |
|---|---|---|
| Project | Container | planned and controlled stage by stage |
| **Management stage** | **Time/control segment, not a parent of work** | "A segment of a project that the project manager oversees on behalf of the project board at any given time" |
| **Work package** | Work assignment | "The work assigned to a team manager encompassing the delivery of one or more products" |
| **Product** | Deliverable | "An input or output, whether tangible or intangible, that can be predefined, created, and tested" |
| Activity/task inside a team plan | Step | team plans are optional; PRINCE2 does not prescribe the breakdown below the work package **[unconfirmed]** |

- **Two structures, not one.** The **product breakdown structure (PBS)** is "a hierarchical division of all the products that a plan is set to produce" — a tree of *deliverables* of arbitrary depth ("a hierarchical family tree of all the products and sub-products"). Work is then derived from products; the WBS "comes after the product view". A work package *references* one or more products; it is not their parent in the PBS.
- **Management vs specialist products:** a management product is "required for managing the project and maintaining quality (e.g., highlight report, end stage report)"; a specialist product "is the focus of the plan". Management products by practice include business case, plans (project, stage, team, exception), product descriptions, work package description, registers, checkpoint/highlight/end-stage reports (Wikipedia URL).
- **Plan levels:** project plan, stage plan, optional team plan, exception plan (glossary; Wikipedia).
- **Tolerances per level:** business layer sets project tolerance; project board sets stage tolerance; project manager sets work package tolerance; the team manager has none and escalates issues. Seven aspects: scope, timescale, risk, quality, benefits, cost, sustainability (sustainability added in the 7th edition, 2023). (Wikipedia URL)
- **Required attributes:** per product a product description ("purpose, composition, derivation, and the criteria for its quality"); per work package a description containing product descriptions, techniques, tolerances and reporting requirements (search summary of https://www.knowledgetrain.co.uk/project-management/prince2-management-products).
- **Reports/views:** checkpoint report (team → project manager), highlight report (project manager → board), end stage report, product flow diagram ("essentially the same as a PERT chart"), PBS tree, stage/Gantt plan [practice].
- **Roll-ups:** forecast against tolerances per work package → stage → project; exceptions escalate upward.

### Above the project

- **Programme** (MSP): a temporary organisation "created to coordinate, oversee, and direct a set of related" projects (glossary, truncated). MSP 5th edition (2020) organises delivery in **tranches**, which may overlap (https://axelos.com/resource-hub/blog/why-you-should-take-the-fifth and search summary). Tranches are time groupings.
- **Portfolio** (MoP): "The totality of an organization's investment (or a segment thereof) in the changes required to achieve" its objectives (glossary, truncated). MoP's own text: **[unconfirmed]**.

**Ladder:** Portfolio → Programme → Project → Work package → (team-plan activity). Orthogonal: management stage, tranche, milestone. Separate tree: PBS.

---

## 6. PMI / PMBOK, Practice Standard for WBS, ISO 21500 family

Primary texts paywalled; sources: PMI pages and https://en.wikipedia.org/wiki/Work_breakdown_structure quoting PMI.

- **WBS definition:** "hierarchical decomposition of the total scope of work to be carried out by the project team". PMI's Practice Standard distinguishes **deliverable-oriented** and **phase-oriented** WBS. (Wikipedia URL)
- **100% rule:** "the sum of the work at the 'child' level must equal 100% of the work represented by the 'parent'"; no overlap between siblings. It also applies to activities within a work package (search summary of the Practice Standard excerpts).
- **Outcomes, not actions:** elements are organised "around the primary products of the project (or planned outcomes) instead of the work needed".
- **Work package:** "lowest level of the work breakdown structure for which cost and duration are estimated and managed". Below it, **activities** live in the schedule, not in the WBS.
- **Depth:** *arbitrary*; no fixed number. Heuristics: two to four levels for most projects; the 80-hour rule; the reporting-period rule. Branches may have different depths. (Wikipedia URL)
- **Coding:** outline numbering, e.g. "1.1.2 Propulsion" is a level-3 element.
- **WBS dictionary:** per element "detailed deliverable, activity, and scheduling information".
- **Control account / planning package:** control accounts and work packages sit where WBS elements meet organisational units. A planning package is "A work breakdown structure component below the control account with known work content but without detailed schedule activities" (secondary quote of the PMBOK Guide, https://project-management-knowledge.com/definitions/c/control-account-plan/ and search summary); work and planning packages must sum to the control account budget (https://web.aacei.org/docs/default-source/toc/toc_125r-22.pdf). Official PMBOK wording: **[unconfirmed]**.
- **Third edition** of the Practice Standard applies the WBS to agile, iterative, incremental and predictive life cycles (https://www.pmi.org/learning/library/practice-standard-work-breakdown-structures-8063 and search summary).
- **ISO 21511:2018** — guidance on WBS for project *and programme* management: hierarchical decomposition, parent–child relationships, progressive elaboration, WBS dictionary, relation to the organisational breakdown structure; applicable to any organisation and any project. https://committee.iso.org/sites/tc258/home/projects/published/iso-21511-ed1.html — a second edition is in preparation (https://www.iso.org/standard/87898.html).
- **ISO 21502:2020** content on WBS, work packages and phases: **[unconfirmed]** (not reached).
- **Portfolio → program → project** as PMI's levels above the project: standard PMI vocabulary, but not confirmed from a primary text in this study — **[unconfirmed]**.

**Ladder:** (Portfolio → Program →) Project → [Phase or Deliverable → sub-deliverable …, free depth] → Control account (a marker on a WBS node) → Work package / Planning package → Activity (schedule).
**Orthogonal:** phase (unless the WBS is phase-oriented, where the phase *is* level 2), milestone.
**Roll-ups:** cost, effort, duration/dates, earned value — bottom-up to every node; this is the point of the 100% rule.
**Views:** WBS tree, WBS dictionary, Gantt, network diagram/critical path, earned-value reports.

---

## 7. IPMA ICB, PM², HERMES, V-Modell XT, DIN 69901

### IPMA ICB4
A competence standard, not a process. Its *Scope* element covers "the definition of the project deliverables, the creation of a scope defining structure (work breakdown structure) and, derived from this, the definition of work packages"; knowledge items include WBS, PBS, work packages, WBS dictionary; planning knowledge includes phases, milestones, critical path, time boxing. Read via copies of the ICB4 text (https://www.pma-india.org/assets/frontend/img/pdf-files/IPMA-ICB4_18.12.2015.pdf , https://www.gpm-ipma.de/fileadmin/user_upload/ICB4_Projektmanagement.pdf). ICB4 has separate domains for project, programme and portfolio: **[unconfirmed]** in this study.

### DIN 69901 / Projektstrukturplan (Germany)
- The **Projektstrukturplan (PSP)** is "das Ergebnis einer Gliederung des Projekts in plan- und kontrollierbare Elemente". https://de.wikipedia.org/wiki/Projektstrukturplan
- Elements: **Projekt → Teilprojekt → Teilaufgabe (repeatable, free depth) → Arbeitspaket → Vorgang**. DIN 69901-5 (as translated in search results) defines project structure as all elements "(sub-projects, work packages, activities) of a project and the essential relationships between these elements". Teilaufgabe: part "der im Projektstrukturplan i.d.R. weiter aufgegliedert wird"; Arbeitspaket: "in sich geschlossene Arbeitsmenge mit einem klar definierten Ergebnis", not broken down further in the PSP (lecture material citing DIN 69901: https://www.biec-tools.iao.fraunhofer.de/wp-content/uploads/2020/05/B_1_4_Projektstrukturen_planen.pdf and search summary). Exact DIN wording, and DIN's definitions of *Vorgang* and *Meilenstein*: **[unconfirmed]** (paywalled).
- **Vorgänge** are grouped inside an Arbeitspaket and are the basis for Netzplan and Gantt (Wikipedia URL) — the same split as PMI's WBS vs schedule.
- **Gliederungsarten:** funktionsorientiert, objektorientiert, zeitorientiert (by phase), gemischt; one orientation per level is recommended (Wikipedia URL). So a **Phase** may be a real PSP level in a time-oriented PSP.
- **Meilenstein:** zero-duration marker — orthogonal.

### PM² (European Commission)
- Four sequential phases — **Initiating, Planning, Executing, Closing** — plus Monitor & Control throughout; phase gates **RfP, RfE, RfC**. https://www.openproject.org/docs/project-management-guide/3-overview-pm2/ ; guide v3.1: https://pm2.europa.eu/pm2-methodologies_en
- Artefacts: Project Initiation Request, Business Case, Project Charter, Project Handbook, **Project Work Plan** (which "includes a breakdown of the work to be carried out", effort and cost estimates, schedule), deliverables, Project-End Report.
- PM² prescribes no named level ladder beyond work breakdown → deliverables/tasks; "work packages" appear in the guidance for EU-funded projects (search summary of https://pm2.europa.eu/news/pm2-managing-eu-funded-projects-2025-04-28_en). Exact WBS vocabulary of the guide: **[unconfirmed]**.

### HERMES (Switzerland)
- **Phases:** traditional — Initiation, Concept, Implementation, Deployment, Closure; agile — Initiation, **Execution**, Closure. "milestones are at the beginning and end of each phase"; under the agile approach, optional interim **releases** create additional milestones. https://hermes.admin.ch/en/project-management/phases.html (edition of this page not stated; search summaries of the 2022 pages agree).
- **Method components:** scenarios, phases, modules, tasks, outcomes (Ergebnisse), roles. "HERMES is an outcome-oriented process method; the focus is on the outcomes"; modules group related outcomes; scenarios are tailored and deliver adapted structure plans and templates. https://hermes.admin.ch/en/pjm-2022/understanding/hermes-project-management-method-components.html
- **Read as hierarchy:** Project → [Phase: time] → Module (thematic grouping) → Task → Outcome. Outcome-first, like PRINCE2. The exact task↔outcome relation: **[unconfirmed]**.

### V-Modell XT (Germany)
- **Product-centred:** every result is a *Produkt*; "Wie ein Produkt zu erstellen ist, beschreibt im V-Modell XT eine Aktivität"; "Jedes Produkt wird von genau einer Aktivität erstellt"; one responsible role per product; "Jedes geplante Produkt führt zu genau einer Aktivität im Projektplan" (search summary of TUM papers, e.g. https://wwwbroy.in.tum.de/publ/papers/kt09a.pdf ; reference: https://www.itzbund.de/static/download/Produkte/VMXT/V-Modell-XT-Bund-2.3.pdf).
- **Vorgehensbausteine** bundle products, activities and roles; since 1.3 products and activities are grouped in **Disziplinen**.
- **Entscheidungspunkte** mark project progress stages and fix which products must be finished; the **Projektdurchführungsstrategie** orders them. Decision points are gates — orthogonal.
- Three hierarchy levels each for activities and products (lecture slide, https://www.inf.fu-berlin.de/inst/ag-se/teaching/V-SWT2-2023/02_vmodell.pdf); the names (commonly Disziplin → Produkt → Thema; Aktivität → Arbeitsschritt) and the use of *Arbeitspaket*: **[unconfirmed]**.

---

## 8. Waterfall / phase-gate, critical path, Gantt, MS Project

- **Microsoft Project** [tool practice, vendor source]: "an indented task becomes a subtask of the task above it"; "A summary task is made up of subtasks, and it shows their combined information". Indent/outdent create **free-depth outline levels**; outline numbers show the structure; the whole project can be shown as a project summary task; planning is top-down (phases first) or bottom-up. Cost and work of a summary task are the sums of the subtasks; summary dates run from earliest subtask start to latest subtask finish; resources should be assigned to subtasks; outline structure does not create dependencies. https://support.microsoft.com/office/create-and-work-with-subtasks-and-summary-tasks-in-project-desktop-b3ff64ce-b121-42cc-905b-cb9b8ce0255f
- Maximum outline depth in MS Project: **[unconfirmed]**.
- **Vocabulary:** project summary task → summary task (often a phase) → task → subtask; milestone = zero-duration task [practice]; dependencies and critical path are computed on leaf tasks.
- **Phase-gate/waterfall:** phases are sequential and end in a gate — PM²'s RfP/RfE/RfC, HERMES milestones, V-Modell XT Entscheidungspunkte (sources in section 7). In a Gantt, a phase is typically the top summary row, so in *this* family the **phase is a parent** (matching the phase-oriented WBS and the zeitorientierte PSP), unlike a sprint.
- **Roll-ups:** dates (min start / max finish), duration, work, cost, percent complete. **Views:** Gantt with summary bars, network diagram, baseline vs actual, milestone chart.

---

## 9. OKR and strategy frameworks

- **OKR:** "An Objective is simply what is to be achieved"; Key Results are "measurable and verifiable"; typically 3–5 KRs per objective; cycle "typically a quarter"; alignment top-down and bottom-up across organisational layers; grading 0.0–1.0 (Google) or yes/no. The definition page names only Objectives and Key Results — **"initiatives" are not part of that definition**. https://www.whatmatters.com/faqs/okr-meaning-definition-example
- Objective → Key Result → Initiative as a three-level chain is widespread practice [practice]; a primary-source statement on how initiatives attach: **[unconfirmed]**.
- **SAFe** states strategic themes in OKR format and has work *reference* them (section 3) — goals as alignment, not parents.
- **Hoshin Kanri:** the X-matrix maps long-term (breakthrough) objectives, annual objectives, top-level improvement priorities and metrics; *catchball* negotiates them across levels (search summary of https://asana.com/resources/hoshin-kanri and https://www.tability.io/odt/articles/hoshin-kanri — secondary).
- **Balanced Scorecard:** four perspectives (financial, customer, internal processes, learning and growth); per perspective objectives, measures, targets and initiatives. https://en.wikipedia.org/wiki/Balanced_scorecard (secondary)
- **North Star:** one metric as "the key measure of success for your company's product team", with three to five input metrics teams can influence; initiatives feed inputs. https://amplitude.com/blog/product-north-star-metric

**Pattern:** every framework has a **goal tree** (objective → measure/KR → sub-objective) with *measured* progress, and a **many-to-many link** from work to goals. A goal's progress comes from a metric, not from the share of closed children; one item can serve several KRs; goals follow a cadence (quarter/year) unrelated to the work's lifetime. Goals are linked, not parents.

---

## 10. Product management, Shape Up, GTD, personal productivity

- **Opportunity Solution Tree** (Teresa Torres): root "is your desired outcome" → opportunities (customer needs, nested parent/child to **any depth**) → solutions → assumption tests. A discovery artefact; a solution becomes delivery work only once chosen. https://www.producttalk.org/opportunity-solution-trees/
- **Theme → Initiative → Epic → Feature → Story:** tool/vendor convention [practice]; themes are usually labels, not parents — **[unconfirmed]** from a readable primary source.
- **Shape Up** (Basecamp): **no backlog** — "Backlogs are a big weight we don't need to carry". A **pitch** is "A document that presents a shaped project idea"; a **bet** is "The decision to commit a team to a project for one cycle"; **six-week cycles** plus a two-week **cool-down**. Inside a project: **scopes** — "Parts of a project that can be built, integrated, and finished independently" — containing **tasks** (to-dos), discovered as work proceeds. Status is the **hill chart** per scope ("from unknown to known to done"), explicitly not a count of closed tasks. https://basecamp.com/shapeup/2.1-chapter-07 , https://basecamp.com/shapeup/3.4-chapter-13
  - Ladder: Project (bet) → Scope → Task: 3 levels. Cycle = time-box. Pitch = document before work exists. Roll-up = hill position (manual), not percent done.
- **Getting Things Done:** a project is any outcome that needs more than one action step; lists: next actions (grouped by **context**), projects, waiting for, someday/maybe, calendar; six horizons of focus from Ground (current actions), Horizon 1 (current projects), Horizon 2 (areas of focus and accountability) up to Horizon 5. https://gettingthingsdone.com/what-is-gtd/ , https://en.wikipedia.org/wiki/Getting_Things_Done
  - Ladder: Area → Project → Next action: 3 levels, where *area* is an ongoing grouping with no completion; contexts are tags; higher horizons are goals.
- **Personal lists, subtasks, checklists, bullet-journal notes/tasks:** List → Task → Subtask/checklist item, 1–3 levels; checklist items carry no attributes of their own [practice; no standard exists]. Bullet Journal specifics: **[unconfirmed]** (not researched).

---

## 11. ITIL 4 / ITSM

ITIL 4 practice guides are paywalled; sources are secondary.

- **Record types, not a hierarchy:** incident ("unplanned interruption or quality reduction of an IT service"), problem ("the cause of one or more incidents"), change ("addition, modification, or removal of anything that would affect IT services"), service request, release. https://www.ibm.com/think/topics/it-infrastructure-library ; https://www.manageengine.com/products/service-desk/itsm/itil-4-glossary-terms.html
- **Major incident:** "an incident with significant business impact, requiring an immediate coordinated resolution" (AXELOS incident management guide as quoted in search results).
- **Change types:** standard (low-risk, pre-authorised), normal (assessed and authorised), emergency (expedited). https://www.atlassian.com/itsm/change-management/types ; https://docs.aws.amazon.com/wellarchitected/latest/change-enablement-in-the-cloud/change-enablement-in-itil4.html
- **Relations are mostly typed links:** incident —caused by→ problem; problem —fixed by→ change; change —deployed in→ release. Tools implement them as links ("a change caused the incident", "a change fixes a problem"). https://docs.servicenow.com/bundle/xanadu-platform-administration/page/administer/task-table/reference/r_UIActions.html [practice]
- **Parent/child is tool practice:** child incidents under a (major) parent incident; incident tasks, problem tasks, change tasks as children. In ServiceNow "there are two parents for incidents: Parent (pointing to the 'task' table) and Parent Incident"; teams link "all subsequent tickets for this major incident … as child incidents". https://www.servicenow.com/community/itsm-blog/incident-tasks-vs-parent-child-incidents-knowing-when-to-use/ba-p/3401195 , https://www.servicenow.com/community/incident-management-forum/itsm-major-incident-process-and-handling-child-incidents/m-p/2508863
- ITIL's own definition of "service request" and of release management's purpose: **[unconfirmed]**.

**Shape:** 2 levels (ticket → task), plus **same-type parent/child** (incident → incident) and many typed cross-links. Required attributes [practice]: priority from impact × urgency, SLA clock, assignment group, change risk and approvals. Views: queues, SLA reports, change calendar. Roll-up: closing a parent incident closes its children [practice].

---

## 12. Engineering, regulated and business domains

### Requirements and systems engineering
- **ISO/IEC/IEEE 29148:2018** defines information items BRS, **StRS** (stakeholder), OpsCon, **SyRS** (system), **SRS** (software) — a chain of specifications by level of detail (search summary of https://standards.iteh.ai/catalog/standards/iso/8cf2bc2b-8b5e-4907-a82a-d1c5676c9e85/iso-iec-ieee-29148-2018 and DIN tables of contents). NASA guidance: each SRS requirement traces back to a higher-level requirement, with IDs conveying hierarchy and lineage (https://swehb.nasa.gov/display/SWEHBVB/SWE-052+-+Bidirectional+Traceability+Between+Higher+Level+Requirements+and+Software+Requirements). Exact traceability clauses of 29148: **[unconfirmed]**.
- **Automotive SPICE 4.0:** V-model with SYS.1–SYS.3 and SWE.1–SWE.3 on the left, verification on the right; **bidirectional traceability and consistency** between stakeholder, system and software requirements, architecture, implementation and tests. https://www.ul.com/sites/default/files/2024-10/Automotive_Spice_Pocket_Guide.pdf ; https://www.itemis.com/en/glossary/automotive-spice/ (secondary; PAM wording **[unconfirmed]**)
- **DO-178C:** system requirements → high-level requirements → low-level requirements → source code, with test cases traced back; plus *derived* requirements that have no parent. https://en.wikipedia.org/wiki/DO-178C (secondary)
- **ISO/IEC/IEEE 15288:** technical processes include stakeholder needs and requirements definition, system requirements definition, architecture definition, verification, validation (https://en.wikipedia.org/wiki/ISO/IEC_15288). The recursive system-of-interest → system element breakdown: **[unconfirmed]**.

**Shape:** 3–5 levels of *requirements* (stakeholder → system → software/HLR → LLR) with **n:m "satisfies / verifies" trace links** (one system requirement allocated to several components; derived requirements without a parent). This is a traceability graph; a single-parent tree is insufficient. Azure's CMMI process shows the tool approximation Epic → Feature → Requirement → Task with Change Request, Risk and Review types (section 1 URL).

### Construction
- **HOAI § 34 (Germany), nine Leistungsphasen:** 1 Grundlagenermittlung (2 %), 2 Vorplanung (7 %), 3 Entwurfsplanung (15 %), 4 Genehmigungsplanung (3 %), 5 Ausführungsplanung (25 %), 6 Vorbereitung der Vergabe (10 %), 7 Mitwirkung bei der Vergabe (4 %), 8 Objektüberwachung – Bauüberwachung und Dokumentation (32 %), 9 Objektbetreuung (2 %). https://www.gesetze-im-internet.de/hoai_2013/__34.html
- **RIBA Plan of Work 2020 (UK), eight stages:** 0 Strategic Definition, 1 Preparation and Briefing, 2 Concept Design, 3 Spatial Coordination, 4 Technical Design, 5 Manufacturing and Construction, 6 Handover, 7 Use. https://www.riba.org/knowledge-and-resources/resources-landing-page/riba-plan-of-work ; https://www.designingbuildings.co.uk/wiki/RIBA_Plan_of_Work_2020
- **Shape** [practice, unsourced]: Project → Phase (LPH / stage) → Trade (Gewerk) or building part → Work package → Task: 4–5 levels. The HOAI percentages are **fixed phase weights** — a case for weighted progress roll-up rather than child counting.

### Other business domains — typical breakdowns
No standard defines these; they reflect common tool templates and are **[unconfirmed]** as to any authoritative source.

| Domain | Typical breakdown | Depth | Orthogonal |
|---|---|---|---|
| CRM / sales | Account → Opportunity (deal) → Activity | 2–3 | pipeline stage = workflow state |
| HR onboarding | Employee/case → Checklist section → Task | 2–3 | due dates relative to start date; templates |
| Marketing | Campaign → Deliverable/asset → Task | 3 | channel, launch date |
| Events | Event → Workstream (venue, catering, speakers) → Task | 3 | event date as anchor |
| Editorial | Publication/issue → Article → Step (draft, edit, publish) | 2–3 | calendar; steps often workflow states |
| Legal | Client → Matter → Phase/task → Sub-task | 3–4 | deadlines, billing codes |
| Agency | Client → Project → Phase → Task → Sub-task | 4–5 | retainer period, budget per phase |
| Research | Programme/grant → Work package → Task → Deliverable/Milestone | 3–4 | reporting periods (EU-funded projects use work packages, see PM², section 7) |
| Education | Course → Module/unit → Assignment → Step | 3–4 | term/semester |

---

## 13. Synthesis

### (a) Comparison

"Levels" counts parent–child levels of *work* below the project/product container. C = confirmed in this study, U = partly unconfirmed.

| Method | Levels | Level names (top → bottom) | Orthogonal groupings | Typical roll-ups | Conf. |
|---|---|---|---|---|---|
| Scrum Guide | 1 (+1) | PBI → (smaller work item) | Sprint; Product Goal, Sprint Goal | remaining work in sprint | C |
| Scrum in tools | 3–4 | Epic → (Feature) → Story/PBI → Task | Sprint, release, theme | story points, remaining hours, % done | C (Azure) |
| Kanban Method | 1 (+n via linked boards) | work item (typed) | class of service, swimlane, upstream/downstream | lead time, throughput, WIP, CFD | C |
| SAFe 6 | 4–5 | Epic → Capability → Feature → Story → Task | PI, iteration; strategic themes, PI objectives | points per feature/PI, epic progress, WSJF | U |
| LeSS / Nexus / S@S | 1 (+1) | PBI (split, unnamed) | Sprint; requirement area | as Scrum, across teams | C |
| PRINCE2 7 | 2–3 work + PBS tree | Project → Work package → (team-plan activity); PBS: product → sub-product | management stage, milestone, tranche | time, cost, scope, quality, risk, benefits, sustainability vs tolerance | U |
| PMI WBS / ISO 21511 | free (2–4 usual, more allowed) | Project → Phase/Deliverable → … → Work package → Activity | phase (if not a level), milestone, control account | cost, effort, dates, earned value (100 % rule) | U |
| DIN 69901 PSP | free | Projekt → Teilprojekt → Teilaufgabe* → Arbeitspaket → Vorgang | Phase (if not a level), Meilenstein | Kosten, Aufwand, Termine | U |
| PM² | free, shallow | Project → work breakdown → deliverable/task | four phases, RfP/RfE/RfC | effort, cost, schedule | U |
| HERMES | 2–3 | Project → Module → Task → Outcome | phase, milestone, release | outcome completion per phase | U |
| V-Modell XT | 2–3 | Disziplin → Produkt → (Thema); Aktivität | Entscheidungspunkt | product completion per decision point | U |
| MS Project / Gantt | free | Summary task* → Task → Subtask | milestone, baseline | dates, duration, work, cost, % complete | C |
| OKR | goal tree, 2 | Objective → Key Result (→ linked work) | quarter/year | KR score (measured) | C |
| Shape Up | 3 | Project (bet) → Scope → Task | six-week cycle, cool-down | hill position | C |
| GTD / personal | 2–3 | Area → Project → Next action / subtask | context, calendar | none | C |
| ITIL / ITSM | 2 | Ticket → Task; incident → child incident | SLA, change window, release | closure cascade, SLA | U |
| Requirements (29148, ASPICE, DO-178C) | 3–5 + trace links | Stakeholder → System → Software/HLR → LLR → Test | baseline, release | coverage, verification status | U |
| Construction | 4–5 | Project → Phase (LPH) → Trade → Work package → Task | — (phase is a level) | weighted % (HOAI weights), cost | C (phases) |

\* repeatable level.

### (b) Depth

- **Minimum: 1 level** — Scrum Guide PBIs, Kanban work items, a flat personal list. A tool must work with no hierarchy at all.
- **Common: 3–4 levels** — Epic/Feature/Story/Task, Project/Scope/Task, Campaign/Deliverable/Task.
- **More than 4 levels are needed by:**
  - SAFe in its fullest form: Epic → Capability → Feature → Story → Task = **5**, below a portfolio container.
  - WBS / PSP: **unbounded by definition**; Projekt → Teilprojekt → Teilaufgabe → Teilaufgabe → Arbeitspaket → Vorgang is 6 and legitimate. Practice rarely exceeds 6–8.
  - Portfolio → Programme → Project → Stage/phase → Work package → Task (PRINCE2/MSP, PMI) = 5–6 when containers count.
  - Requirements chains with tests: 5.
  - Construction and agency: 5.
- **Recommendation:** named ladders of **up to about 7 configurable levels**, plus a mode in which one level is **recursive** (Teilaufgabe, summary task, sub-deliverable) with a technical bound (e.g. 10–12) to keep roll-ups and tree queries cheap. A fixed five-level model covers SAFe only if portfolio/programme/project are containers outside the ladder, and it does not cover a deep WBS.

### (c) Strict ladder, free nesting, skipping

| Shape | Who needs it |
|---|---|
| **Strict ladder** (a type may only sit under the level directly above) | Tool-style Scrum; SAFe as taught; ITSM ticket → task |
| **Ladder with skipping / optional levels** | SAFe (capability optional; feature may hang under an epic or have no parent; stories from "local context"); Azure-style Epic → Feature → Story where Feature is unused; PRINCE2 (team plan optional) |
| **Orphans allowed at every level** | Scrum, Kanban, SAFe local-context items, DO-178C derived requirements, GTD single actions |
| **Free / recursive nesting of one type** | WBS, PSP (Teilaufgabe), MS Project summary tasks, PBS, Opportunity Solution Tree, personal subtasks |
| **Same-type parent/child** | ITSM incident → child incident; opportunity → sub-opportunity |
| **Unequal depth per branch** | WBS, PSP |

A hierarchy configuration therefore needs, per level: allowed item types; whether the level may be skipped; whether an item may be parentless; whether the level is recursive.

### (d) Cross-team / cross-project parents

- **SAFe:** capabilities "often span multiple ARTs"; features are delivered by several teams of one ART; portfolio epics sit above ARTs.
- **Scrum scaling:** one Product Backlog for many teams (LeSS, Nexus); Scrum@Scale's Chief Product Owner backlog holds items "larger in scope than an individual team's backlog".
- **Tool practice:** portfolio backlogs show "work across several teams".
- **Programme / portfolio** (MSP, MoP, PMI): parents of *projects*.
- **Kanban at scale / Flight Levels:** an item on a coordination board relates to items on several team boards.
- **ITSM:** a major incident's children may sit in different support groups; problems and changes link across services.
- **Requirements:** a system requirement is allocated to several components/teams (n:m).

So a parent must be able to live in a different team, project or workspace than its children; permissions, roll-ups and board filters must work across that boundary. Requirements allocation and ITSM causality need **typed links** beside the single-parent tree.

### (e) What must NOT be a hierarchy level

| Concept | Why not a parent | Model as |
|---|---|---|
| **Sprint / iteration / PI / cycle** | A time-box; items move between sprints (carry-over) without changing what they are part of; a feature spans several sprints while its stories are in different ones; Scrum defines the Sprint as a container of *selected* PBIs. | Time-box entity with dates and capacity; an item has at most one current time-box, plus history |
| **Release / version / tranche** | Cuts across the tree: one release holds stories of many epics; an epic ships over several releases. | Many-to-one or many-to-many "fix version" |
| **Management stage (PRINCE2), decision point (V-Modell XT), phase gate (PM²)** | Control segments with authorisation, tolerances and reports; a work package belongs to a stage through its plan, a product may be worked on across stages. | Stage entity on the project with gate status, tolerances, dates; items reference it |
| **Phase** | **Dual:** in a phase-oriented WBS, a zeitorientierte PSP, a Gantt or HOAI the phase *is* the top summary level; in PRINCE2, HERMES and PM² it is a gate-bounded period. | Offer both: a level preset "Phase" *and* a stage/time-box entity. Do not force one |
| **Milestone** | Zero-duration marker; many items contribute. | Dated marker with links; shown as a diamond |
| **Goals: Product Goal, Sprint Goal, PI Objective, Objective/KR, strategic theme, North Star** | Progress is *measured*, not derived from closed children; many-to-many with work; different cadence and owners; SAFe says work *references* themes. | Separate goal tree with "contributes to" links; never part of the parent chain |
| **Class of service, work item type, enabler/business** | Classifications; SAFe enablers exist "as epics, capabilities, features, or stories". | Attribute / type variant |
| **Requirement area, component, trade (as a tag), context, theme, swimlane** | Views or groupings; LeSS: "An Area Backlog is a view into the PB". | Field or label; board grouping |
| **Team, ART, value stream, organisational unit** | Organisational structure (the OBS in ISO 21511), which the WBS is *related to*, not merged with. | Organisational tree; ownership field |
| **Product (PBS)** | A tree of deliverables parallel to the work tree; a work package delivers one or more products. | Separate deliverable tree linked n:m to work, or deliverable-typed levels where one tree suffices |
| **Workflow state, pipeline stage, upstream/downstream** | Status of an item. | Workflow |
| **Control account** | A management marker on a WBS node where budget is controlled. | Flag plus budget fields on any node |

### (f) Consolidated requirements and presets

**Requirements for a configurable hierarchy**

1. **Named, ordered levels as configuration**, one to about seven; each with singular/plural name (translatable — German presets: Teilprojekt, Teilaufgabe, Arbeitspaket, Vorgang), icon, and the item types allowed on it.
2. **Several types per level** (Story, Bug, Enabler story; Incident, Service request, Change), with type-specific fields and workflows.
3. **Per-level rules:** may be skipped; items may be parentless; level is recursive; maximum depth of the recursion.
4. **Strict or permissive parent rules** per configuration (ladder only; ladder with skipping; free).
5. **Same-type parent/child** where configured (incident → child incident).
6. **Cross-team and cross-project parents**, with roll-ups and visibility defined across the boundary.
7. **Containers above the ladder:** portfolio → programme → project/product, each a grouping with its own goals, budget and status, not an item level.
8. **Orthogonal time dimension:** sprints/iterations nested in PIs/cycles; releases; stages with gates and tolerances; milestones; cadences. An item's membership is independent of its parent.
9. **Goal structure separate from work:** objectives with measured key results, many-to-many "contributes to" links; also Product Goal and Sprint Goal as attributes of backlog and sprint.
10. **Typed links beside the tree:** depends on / blocks (critical path), caused by / fixed by (ITSM), satisfies / verifies / derived from (requirements), delivers (work package → product).
11. **Optional second tree for deliverables** (PBS, V-Modell XT products, HERMES outcomes) with descriptions and quality criteria.
12. **Per-level attribute sets:** estimate unit per level (story points, hours, days, cost, none); owner/accountable role; acceptance or quality criteria; benefit hypothesis / business case at upper levels; tolerances at project, stage and work-package level; WBS code (outline number, generated); WBS-dictionary description; control-account flag; class of service; SLA.
13. **Configurable roll-ups per level and measure:** sum (effort, cost, points, remaining work), min/max (start, finish), count-based percent, **weighted** percent (fixed weights such as HOAI's), earned value, *manual* status (Shape Up's hill), and "no roll-up". Enforceable 100 % rule as an option, not a default.
14. **Fit-in-time-box rules as warnings:** a story fits an iteration, a feature a PI, a PBI a sprint.
15. **Views driven by the configuration:** ordered backlog per level; sprint/task board; kanban with WIP limits and swimlanes by parent, type or class of service; portfolio kanban for upper levels; tree/outline with WBS codes; Gantt with summary bars, dependencies, baselines and critical path; roadmap by release/PI; burndown/burnup, CFD, lead-time and throughput charts; PBS and product-flow view; goal view; stage/highlight reports; trace matrix.
16. **Splitting support:** replace one item by several siblings (Scrum, LeSS), distinct from adding children.
17. **Changing the configuration on live data:** inserting, renaming or removing a level and remapping items without data loss.
18. **Minimum viable flat mode:** no levels, no time-boxes — Kanban, personal lists.

**Presets to ship**

| Preset | Levels | Time/goal config |
|---|---|---|
| **Simple list** | Task → Subtask (checklist) | none |
| **GTD / personal** | Area (grouping) → Project → Action | contexts as tags |
| **Kanban** | Work item (typed), optional parent "Initiative" | classes of service, WIP limits, no time-box |
| **Scrum (by the guide)** | Product Backlog Item → Task (optional) | Sprint ≤ 1 month, Product Goal, Sprint Goal |
| **Scrum (common practice)** | Epic → Story → Task; optional Feature between | Sprint, release |
| **SAFe Essential** | Feature → Story → Task | PI, iteration, PI objectives |
| **SAFe Portfolio / Full** | Epic → Capability (skippable) → Feature → Story → Task; enabler variants | PI, iteration; strategic themes as goals; portfolio kanban |
| **Shape Up** | Project (bet) → Scope → Task | six-week cycle + cool-down; hill status; pitches as documents |
| **Classic project / WBS (PMI, ISO 21511)** | Phase or Deliverable (recursive) → Work package → Activity | milestones, baselines, control accounts, WBS codes |
| **DIN 69901 (de)** | Teilprojekt → Teilaufgabe (rekursiv) → Arbeitspaket → Vorgang | Phasen, Meilensteine |
| **PRINCE2** | Work package → Activity; separate product tree | management stages, tolerances, highlight/checkpoint reports |
| **PM² / HERMES / V-Modell XT** | Module or Disziplin → Task/Activity → Outcome/Product | fixed phase sets with gates (RfP/RfE/RfC; HERMES traditional or agile; Entscheidungspunkte) |
| **Phase-gate / waterfall** | Phase → Task → Subtask | gates as milestones |
| **OKR overlay** (combinable with any preset) | Objective → Key Result, linked to work | quarter/year cycles |
| **ITSM** | Incident / Request / Problem / Change → Task; child incidents | SLA, change calendar, typed links |
| **Requirements / regulated** | Stakeholder req → System req → Software req → Test; or Epic → Feature → Requirement → Task | baselines, trace links |
| **Construction (HOAI / RIBA)** | Phase (LPH 1–9 or stage 0–7) → Trade → Work package → Task | weighted phase progress |
| **Business templates** | Campaign → Deliverable → Task; Client → Project → Phase → Task; Matter → Task; Event → Workstream → Task | calendars, relative due dates |

Coverage of a standard can only be claimed where its vocabulary, its orthogonal elements (time-boxes, gates, goals) and its expected roll-ups are all present — the level names alone are not enough.

---

## 14. Items that could not be confirmed

1. **SAFe 6:** contents of the four configurations and which item levels each includes; tasks as an official level below stories; benefit hypothesis / acceptance criteria on features; story points; epic hypothesis statement; Portfolio Kanban state names; that epics span multiple PIs; ART/Solution/Team Kanban, PI planning board, roadmap as expected views. (Official articles are behind a login.)
2. **Atlassian/Jira conventions:** Theme → Initiative → Epic → Story → Sub-task definitions; Jira's default hierarchy and custom levels above epic.
3. **Disciplined Agile:** any work-item hierarchy, "work item pool", classes of service (PMI page returned 403).
4. **LeSS:** retention of split "ancestor" items.
5. **Flight Levels:** whether higher-level items are formal parents of lower-level items.
6. **PRINCE2 7:** official manual wording (all quotes are from a third-party glossary and Wikipedia); breakdown below the work package; the full definitions of programme and portfolio; **MoP** content; MSP beyond the tranche statement.
7. **PMBOK / PMI:** official wording for control account and planning package; portfolio → program → project definitions; current text of the Practice Standard for WBS (3rd ed.).
8. **ISO 21502:2020** provisions on WBS, work packages and phases; **ISO 21500**.
9. **IPMA ICB4:** read via third-party copies; programme and portfolio domains not verified.
10. **DIN 69901-5:** exact wording of all definitions; the definitions of *Vorgang* and *Meilenstein*; current edition status (2009 vs a 2025 revision).
11. **V-Modell XT:** the names of the three hierarchy levels of products and activities (Thema, Arbeitsschritt); any use of *Arbeitspaket*.
12. **HERMES:** edition of the phases page; the exact task ↔ outcome relation.
13. **PM²:** the guide's own WBS / work-package vocabulary.
14. **MS Project:** maximum outline depth; milestone definition from the vendor page.
15. **OKR:** a primary-source definition of "initiatives" and how they attach to key results. Hoshin Kanri and Balanced Scorecard are from secondary sources only.
16. **ITIL 4:** official definitions of service request and release management; all parent/child ticket structures are tool practice (ServiceNow community), not ITIL.
17. **ISO/IEC/IEEE 29148** traceability clauses; **Automotive SPICE** PAM wording; **DO-178C** (Wikipedia only); **ISO/IEC/IEEE 15288** system-of-interest / system-element recursion.
18. **Construction** breakdown below the phase (trades, work packages) — practice, unsourced.
19. **Section 12 business-domain breakdowns** (CRM, HR, marketing, events, editorial, legal, agency, research, education) — typical practice without an authoritative source.
20. **Bullet Journal** — not researched.
