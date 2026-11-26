# What the Atlassian ecosystem pays for and complains about (2026-11)

Research input for the base-versus-product decision: which capabilities belong in every space, and
which are switchable products. Read on 2026-11-23. Every number below was read on that day from the
source named next to it. Nothing here is a decision; the synthesis in §4 is a proposal.

## 0. Method and caveats

- **Install counts.** Read from the Atlassian Marketplace's public listing API
  (`https://marketplace.atlassian.com/rest/2/addons?application=<host>&filter=popular|top-grossing`,
  field `distribution.totalInstalls`), on 2026-11-23. The `popular` filter returns apps in descending
  install order; `top-grossing` is Atlassian's revenue ranking and shows **no** revenue figures. Each
  app links to its listing page (`https://marketplace.atlassian.com/apps/<id>/<slug>`).
  - The count is **per listing, across all hostings** (the same figure appears in the Cloud and the
    Data Center lists), so it mixes Cloud sites and self-managed instances. Atlassian does not say on
    the API whether trials or free installs count. Treat counts as relative popularity, not
    as customers.
  - For scale: Atlassian says it serves "300,000+ customers" (Q4 FY25 shareholder letter,
    https://www.atlassian.com/blog/company-news/shareholder-letter-q4fy25). A Jira app with 25,000
    installs is therefore on the order of 8% of customers, not "half". No single app outside the
    Git connector comes close to half. The signal that a whole **category** is a core gap comes from
    summing a category and from the tracker votes in §2, not from one app.
  - The `application=jira-service-desk` list mostly repeats Jira apps that are also compatible with
    JSM. JSM-specific apps were picked out from the first 250 entries of that list.
- **Votes.** Read from the public tracker's REST search
  (`https://jira.atlassian.com/rest/api/2/search`, JQL `project=<P> ORDER BY votes DESC`), on
  2026-11-23. Status is the tracker's own workflow status (for example "Gathering Interest" or
  "Future Consideration").
- **Community threads.** Comment and view counts were read from the page data of
  community.atlassian.com on 2026-11-23. The pages expose no like or kudos count, so none is given.
- **Reviews, Hacker News and Reddit** are anecdotal. They show what people say, not how many think it.

## 1. What the market buys: top Marketplace apps

### 1.1 Jira (Cloud and Data Center): top 50 by installs, plus top sellers

| # | App (listing) | Vendor | Installs | Gap it fills | Category |
|---|---|---|---|---|---|
| 1 | [GitHub for Atlassian](https://marketplace.atlassian.com/apps/1219592/github-for-atlassian) | Atlassian | 138,316 | Commits, branches, PRs on the work item | Git integration |
| 2 | [Figma for Jira](https://marketplace.atlassian.com/apps/1217865/figma-for-jira) | Figma | 47,720 | Design embeds | Design embeds |
| 3 | [ScriptRunner for Jira](https://marketplace.atlassian.com/apps/6820/scriptrunner-for-jira) | Adaptavist | 34,132 | Scripted fields, listeners, post-functions, behaviours, JQL functions | Scripting/automation |
| 4 | [GitLab for Jira Cloud](https://marketplace.atlassian.com/apps/1221011/gitlab-for-jira-cloud) | GitLab | 32,028 | Git link | Git integration |
| 5 | [Checklists for Jira (Free)](https://marketplace.atlassian.com/apps/1220209/checklists-for-jira-free-by-herocoders) | HeroCoders | 29,809 | Checklist inside a work item | Checklists |
| 6 | [Microsoft Teams for Jira DC](https://marketplace.atlassian.com/apps/1217836/microsoft-teams-for-jira-data-center) | Atlassian | 26,185 | Chat notifications | Chat/notifications |
| 7 | [Timesheets by Tempo](https://marketplace.atlassian.com/apps/6572/timesheets-by-tempo-jira-time-tracking) | Tempo | 25,942 | Timesheets, approvals, worklog reports | Time tracking |
| 8 | [Xray Test Management](https://marketplace.atlassian.com/apps/1211769/xray-test-management-for-jira) | Xblend | 25,168 | Test cases, runs, coverage | Test management |
| 9 | [Tempo Core – Project Tracking](https://marketplace.atlassian.com/apps/1214485/tempo-core-project-tracking-for-jira) | Tempo | 23,494 | Tempo platform base | Time tracking |
| 10 | [JMWE](https://marketplace.atlassian.com/apps/292/jira-misc-workflow-extensions-jmwe) | Appfire | 16,333 | Workflow conditions, validators, post-functions | Workflow extensions |
| 11 | [Sentry for Jira](https://marketplace.atlassian.com/apps/1219432/sentry-for-jira) | Sentry | 16,244 | Error → issue | Dev integration |
| 12 | [Zephyr](https://marketplace.atlassian.com/apps/1213259/zephyr-test-management-and-automation-for-jira) | SmartBear | 14,615 | Test management | Test management |
| 13 | [Zendesk Support for Jira](https://marketplace.atlassian.com/apps/1211941/zendesk-support-for-jira) | Zendesk | 12,790 | Ticket ↔ issue link | Helpdesk integration |
| 14 | [Structure by Tempo](https://marketplace.atlassian.com/apps/34717/structure-by-tempo-jira-portfolio-management-ppm) | Tempo | 12,539 | Arbitrary hierarchies, roll-ups, spreadsheet view | Hierarchy/portfolio |
| 15 | [Claude Agent for Jira](https://marketplace.atlassian.com/apps/1150553788/claude-agent-for-jira) | Atlassian | 12,477 | AI agent on work items | AI agents |
| 16 | [Timesheet Tracking for Jira](https://marketplace.atlassian.com/apps/1216988/timesheet-tracking-for-jira) | Cappsule | 12,417 | Timesheets | Time tracking |
| 17 | [Miro for Jira Cloud](https://marketplace.atlassian.com/apps/1215456/miro-for-jira-cloud) | Miro | 12,149 | Whiteboard embeds | Whiteboard |
| 18 | [JSU Automation Suite](https://marketplace.atlassian.com/apps/5048/jsu-automation-suite-for-jira-workflows) | Appfire | 11,924 | Workflow conditions/post-functions | Workflow extensions |
| 19 | [Easy Reports Free](https://marketplace.atlassian.com/apps/1226734/easy-reports-free-custom-charts-for-jira-dashboard) | Bloompeak | 11,603 | Custom charts | Reporting |
| 20 | [Deep Clone for Jira](https://marketplace.atlassian.com/apps/1218652/deep-clone-for-jira-copy-projects-bulk-templates-epics) | codefortynine | 11,295 | Bulk/deep clone, project templates | Clone/templates |
| 21 | [Google Chat for Jira Cloud](https://marketplace.atlassian.com/apps/1218638/google-chat-for-jira-cloud) | Google | 10,958 | Chat notifications | Chat/notifications |
| 22 | [eazyBI](https://marketplace.atlassian.com/apps/1211051/eazybi-for-jira-reports-charts-and-dashboards) | eazyBI | 10,678 | OLAP reports | Reporting/BI |
| 23 | [Status Time Reports Free](https://marketplace.atlassian.com/apps/1222051/status-time-reports-free-time-in-status) | Bloompeak | 10,520 | Time in status | Time in status/SLA |
| 24 | [BigPicture PPM](https://marketplace.atlassian.com/apps/1212259/bigpicture-ppm-strategic-portfolio-management-for-jira) | Appfire | 10,259 | Portfolio, Gantt, resources | Hierarchy/portfolio |
| 25 | [TestRail Integration](https://marketplace.atlassian.com/apps/1213701/testrail-test-management-integration-for-jira) | Gurock | 10,218 | Test management link | Test management |
| 26 | [Zephyr Essential](https://marketplace.atlassian.com/apps/1014681/zephyr-essential-test-management-for-jira) | SmartBear | 9,688 | Test management | Test management |
| 27 | [Rich Filters for Jira Dashboards](https://marketplace.atlassian.com/apps/1214789/rich-filters-for-jira-dashboards) | Appfire | 9,386 | Interactive dashboard filters | Reporting |
| 28 | [Time Tracker (Tempo)](https://marketplace.atlassian.com/apps/294/time-tracker-for-jira-cloud-dc) | Tempo | 9,371 | Timer/worklogs | Time tracking |
| 29 | [Capacity Planner (Tempo)](https://marketplace.atlassian.com/apps/1211881/capacity-planner-jira-team-resource-management-tempo) | Tempo | 9,175 | Resource/capacity planning | Planning/capacity |
| 30 | [Clockify](https://marketplace.atlassian.com/apps/1222624/clockify-time-tracking-timesheet) | CAKE.com | 8,488 | Time tracking | Time tracking |
| 31 | [draw.io for Jira](https://marketplace.atlassian.com/apps/1211413/draw-io-diagrams-for-jira) | Seibert | 8,401 | Diagrams | Diagrams |
| 32 | [Power BI Connector](https://marketplace.atlassian.com/apps/1221150/power-bi-connector-for-jira) | Tempo | 8,342 | Data export to BI | Reporting/BI |
| 33 | [Git Integration for Jira](https://marketplace.atlassian.com/apps/4984/git-integration-for-jira-github-gitlab-azure-devops) | GitKraken | 8,146 | Multi-host Git | Git integration |
| 34 | [Checklists for Jira (Pro)](https://marketplace.atlassian.com/apps/1213231/checklists-for-jira-pro-by-herocoders) | HeroCoders | 7,723 | Checklists | Checklists |
| 36 | [Custom Charts for Jira](https://marketplace.atlassian.com/apps/1220925/custom-charts-for-jira-reports-dashboard) | Tempo | 7,693 | Charts | Reporting |
| 42 | [Gantt Charts for Structure](https://marketplace.atlassian.com/apps/1217809/gantt-charts-for-structure-ppm-jira-roadmaps-tempo) | Tempo | 6,267 | Gantt | Gantt/roadmap |
| 43 | [Email This Issue](https://marketplace.atlassian.com/apps/4977/email-this-issue) | META-INF | 5,563 | Outbound email, templates | Email |
| 44 | [BigGantt](https://marketplace.atlassian.com/apps/1213016/biggantt-gantt-chart-for-jira) | Appfire | 5,461 | Gantt | Gantt/roadmap |
| 47 | [WBS Gantt-Chart](https://marketplace.atlassian.com/apps/1211768/wbs-gantt-chart-for-jira-enterprise-project-management) | Ricksoft | 5,295 | WBS + Gantt | Gantt/roadmap |
| 51 | [Time in Status](https://marketplace.atlassian.com/apps/1219732/time-in-status) | SaaSJet | 5,136 | Time in status | Time in status/SLA |
| 54 | [Jira Calendar Plugin](https://marketplace.atlassian.com/apps/293/jira-calendar-plugin) | Atlassian | 4,825 | Calendar view | Calendar |
| 57 | [JXL Sheets](https://marketplace.atlassian.com/apps/1224710/jxl-sheets-hierarchy-structure-sum-up-time-in-status-table) | Appfire | 4,660 | Spreadsheet view, sum-up | Spreadsheet/hierarchy |
| 62 | [Issue Templates for Jira](https://marketplace.atlassian.com/apps/1211044/issue-templates-for-jira) | Deviniti | 4,389 | Work item templates | Clone/templates |
| 64 | [Configuration Manager (CMJ)](https://marketplace.atlassian.com/apps/1211611/configuration-manager-for-jira-cmj) | Appfire | 4,284 | Move config between instances | Config/sandbox |
| 66–68 | [Better Excel](https://marketplace.atlassian.com/apps/1212652/better-excel-exporter-for-jira) / [Better PDF](https://marketplace.atlassian.com/apps/5167/better-pdf-exporter-for-jira) Exporter | Midori | 4,160 / 4,112 | Export | Export/publishing |
| 78 | [Planning Poker](https://marketplace.atlassian.com/apps/1212495/planning-poker) | Appfire | 3,505 | Estimation | Agile ceremonies |
| 83 | [Time to SLA](https://marketplace.atlassian.com/apps/1211843/time-to-sla) | Appfire | 3,358 | SLA on any project | Time in status/SLA |
| — | [OKR in Jira](https://marketplace.atlassian.com/apps/1219988/okr-in-jira) | Oboard | 2,704 | OKRs (top-grossing #33) | Goals/OKR |
| — | [Rewind Backups for Jira](https://marketplace.atlassian.com/apps/1226389/rewind-backups-for-jira) | Rewind | 1,283 | Backup/restore (top-grossing #39) | Backup |
| — | [SAML SSO for Jira](https://marketplace.atlassian.com/apps/1212130) | resolution | 1,240 | SSO, user sync (top-grossing #37) | Identity |

Top-grossing order (Jira, no figures shown): 1 Xray, 2 ScriptRunner, 3 Timesheets by Tempo, 4 Structure,
5 Zephyr, 6 JMWE, 7 Rich Filters, 8 Zephyr Essential, 9 BigPicture, 10 JSU, 11 eazyBI, 12 Power BI
Connector, 13 Capacity Planner, 14 Custom Charts, 15 Git Integration, 16 CMJ, 17 Elements Connect
(external data fields), 18 Xray Enterprise, 19 Extension for JSM, 20 Easy Agile TeamRhythm. Source: the
`top-grossing` filter of the API above.

### 1.2 Confluence: top by installs

| # | App | Vendor | Installs | Gap it fills | Category |
|---|---|---|---|---|---|
| 1 | [draw.io Diagrams](https://marketplace.atlassian.com/apps/1210933/draw-io-diagrams-uml-bpmn-aws-erd-flowcharts) | Seibert | 59,784 | Diagrams in pages | Diagrams |
| 2 | [Lucidchart Connector](https://marketplace.atlassian.com/apps/350288/lucidchart-diagrams-connector) | Lucid | 25,246 | Diagram embeds | Diagrams |
| 3 | [Miro Embed](https://marketplace.atlassian.com/apps/1217530/miro-embed-for-confluence) | Miro | 19,161 | Whiteboard embeds | Whiteboard |
| 4 | [Gliffy](https://marketplace.atlassian.com/apps/254/gliffy-diagrams-for-confluence) | Gliffy | 15,526 | Diagrams | Diagrams |
| 5 | [Table Filter, Charts & Spreadsheets](https://marketplace.atlassian.com/apps/27447/table-filter-charts-spreadsheets-for-confluence) | Stiltsoft | 14,843 | Filter/sort/pivot/chart page tables | Spreadsheets |
| 6 | [Scroll PDF Exporter](https://marketplace.atlassian.com/apps/7019/scroll-pdf-exporter-for-confluence) | K15t | 8,599 | Branded PDF export | Export/publishing |
| 7 | [Just Add+ (Markdown, code)](https://marketplace.atlassian.com/apps/1211438/just-add-embed-markdown-diagrams-code-in-confluence-git) | Modus Create | 7,881 | Markdown/code embeds | Markdown |
| 8 | [Mermaid diagrams viewer](https://marketplace.atlassian.com/apps/1232887/mermaid-diagrams-viewer) | Atlassian Labs | 7,879 | Diagrams as text | Diagrams |
| 10 | [Mermaid Diagrams](https://marketplace.atlassian.com/apps/1226567/mermaid-diagrams-for-confluence) | Stratus | 6,100 | Diagrams as text | Diagrams |
| 11 | [Comala Document Management](https://marketplace.atlassian.com/apps/142/comala-document-management) | Appfire | 5,904 | Page review/approval workflow, published versions | Document control |
| 12 | [PlantUML Diagrams](https://marketplace.atlassian.com/apps/1215115/plantuml-diagrams-for-confluence-i-uml-flowchart-git) | Stratus | 5,174 | Diagrams as text | Diagrams |
| 13 | [Numbered Headings](https://marketplace.atlassian.com/apps/16063/numbered-headings) | Appfire | 5,067 | Heading numbers | Page formatting |
| 15 | [ScriptRunner for Confluence](https://marketplace.atlassian.com/apps/1215215/scriptrunner-for-confluence) | Adaptavist | 4,762 | Scripting, bulk admin | Scripting |
| 16 | [Scroll Word Exporter](https://marketplace.atlassian.com/apps/24982/scroll-word-exporter-for-confluence) | K15t | 4,514 | Word export | Export/publishing |
| 17 | [Mosaic formatting macros](https://marketplace.atlassian.com/apps/247/mosaic-content-formatting-macros-tabs-latex-html-templates) | Kolekti | 4,291 | Tabs, layouts, templates | Page macros |
| 18 | [AURA formatting macros](https://marketplace.atlassian.com/apps/1221974/aura-content-formatting-macros-tabs-latex-html-in-confluence) | Seibert appanvil | 4,074 | Tabs, cards, layouts | Page macros |
| 22 | [Advanced Tables](https://marketplace.atlassian.com/apps/197/advanced-tables-for-confluence) | Appfire | 3,638 | Tables, CSV/Excel data | Spreadsheets |
| 23 | [MultiExcerpt](https://marketplace.atlassian.com/apps/169/multiexcerpt) | Appfire | 3,550 | Reuse content blocks across pages | Content reuse |
| 24 | [Questions for Confluence](https://marketplace.atlassian.com/apps/1211644/questions-for-confluence) | Atlassian | 3,549 | Q&A | Q&A |
| 28 | [Scroll Sites](https://marketplace.atlassian.com/apps/1211636/scroll-sites-for-confluence-help-centers-blogs-websites) | K15t | 3,112 | Public help centre/website | Publishing/KB portal |
| 38 | [Refined Sites](https://marketplace.atlassian.com/apps/1221322/refined-sites-for-confluence-intranets-documentation-kbs) | Refined | 2,337 | Intranet/KB sites | Publishing/KB portal |
| 42 | [Viewtracker](https://marketplace.atlassian.com/apps/28637/viewtracker-analytics-for-confluence) | Elevatic | 2,227 | Page analytics | Analytics |
| 45 | [Gantt Chart Planner](https://marketplace.atlassian.com/apps/1227063/gantt-chart-planner-for-confluence-roadmap-timeline) | Ricksoft | 2,121 | Gantt in pages | Gantt |
| 49 | [Copy Page Tree](https://marketplace.atlassian.com/apps/22929/copy-page-tree) | Appfire | 2,030 | Copy page hierarchies | Page tree ops |
| — | [ConfiForms](https://marketplace.atlassian.com/apps/1211860/confiforms-data-forms-workflows-for-confluence) | Vertuna | 1,824 | Forms + records in pages (top-grossing #15) | Forms/data |
| — | [Translations for Confluence](https://marketplace.atlassian.com/apps/28648/translations-for-confluence) | Elevatic | 1,136 | Multilingual pages | Translations |
| — | [Rewind Backups for Confluence](https://marketplace.atlassian.com/apps/1228099/rewind-backups-for-confluence) | Rewind | 992 | Backup (top-grossing #33) | Backup |

All listing paths were read from the API's `alternate` link. Confluence top-grossing order: draw.io,
Gliffy, Table Filter, Comala, ScriptRunner, Scroll PDF, Mosaic, MultiExcerpt, Navitabs, Scroll Word.

### 1.3 Jira Service Management: JSM-specific apps

| App | Vendor | Installs | Gap |
|---|---|---|---|
| [Extension for JSM](https://marketplace.atlassian.com/apps/1212161/extension-for-jira-service-management) | Deviniti | 5,268 | Dynamic portal forms, field visibility |
| [Statuspage for JSM](https://marketplace.atlassian.com/apps/1216079/statuspage-for-jira-service-management) | Atlassian | 3,924 | Status pages |
| [Time to SLA](https://marketplace.atlassian.com/apps/1211843/time-to-sla) | Appfire | 3,358 | SLA outside JSM, richer SLA rules |
| [Elements Connect](https://marketplace.atlassian.com/apps/23337/elements-connect-external-data-fields-for-jira) | Elements | 2,602 | Fields fed from external data |
| [Refined Sites for JSM](https://marketplace.atlassian.com/apps/1218481/refined-sites-for-jsm-theme-itsm-hr-help-service-desks) | Refined | 2,368 | Branded portal/help centre |
| [Enterprise Mail Handler (JEMH)](https://marketplace.atlassian.com/apps/4832/enterprise-email-handler-for-jira-cloud-jemhc-and-dc) | The Plugin People | 1,683 | Inbound/outbound mail rules |
| [JSM Assets – Entra ID integration](https://marketplace.atlassian.com/apps/1232506/jsm-assets-microsoft-entra-id-azure-ad-beta-integration) | Atlassian Labs | 1,534 | Directory → CMDB import |
| [IT Assets (DevSamurai)](https://marketplace.atlassian.com/apps/1228867/it-assets-license-asset-management-for-jira-jsm-itsm) | DevSamurai | 1,504 | Asset register without Premium |
| [My Requests Extension](https://marketplace.atlassian.com/apps/1219647/my-requests-extension-for-jira-service-management) | Deviniti | 1,500 | Portal request list for customers |
| [Advanced Portal Reports](https://marketplace.atlassian.com/apps/1219230/advanced-portal-reports-for-jira-service-management) | Nemetschek Bulgaria | 1,407 | Reports for customers |
| [Queues for Jira & JSM](https://marketplace.atlassian.com/apps/1216386/queues-for-jira-jsm) | Deviniti | 1,245 | Queues |
| [Chat for JSM](https://marketplace.atlassian.com/apps/1218891/chat-for-jira-service-management) | Appfire | 1,144 | Live chat |
| [Merge Agent for Jira](https://marketplace.atlassian.com/apps/1219514/merge-agent-for-jira-jsm-queue-backlog-issue-merger) | codefortynine | 772 | Merge duplicate tickets |

### 1.4 Category totals (sum of the apps listed in §1.1–1.3 that fall in each category)

| Gap category | Sum of installs (listed apps) | Strongest single app | Also top-grossing? |
|---|---|---|---|
| Git / dev-tool integration | ≈ 218,000 (GitHub, GitLab, Sentry, Git Integration, Jenkins, Azure DevOps, CircleCI, Snyk) | GitHub 138,316 | Git Integration #15 |
| Diagrams (incl. as-text) | ≈ 162,000 (Confluence draw.io, Lucid, Gliffy, Mermaid ×3, PlantUML ×2; Jira draw.io, Lucid) | draw.io 59,784 | draw.io #1, Gliffy #2 (Confluence) |
| Time tracking / timesheets | ≈ 99,600 (Tempo ×3, Cappsule, Clockify, Clockwork ×2, Worklogs, Activity Timeline) | Tempo Timesheets 25,942 | #3 |
| Design / whiteboard embeds | ≈ 88,000 (Figma, Miro ×2, Zeplin, Adobe XD) | Figma 47,720 | no |
| Reporting / dashboards / BI | ≈ 74,000 | Easy Reports Free 11,603 | Rich Filters #7, eazyBI #11 |
| Test management | ≈ 72,000 | Xray 25,168 | #1 |
| Scripting / workflow extensions | ≈ 75,000 (ScriptRunner ×2, JMWE, JSU, Workflow Toolbox, JMCF) | ScriptRunner 34,132 | #2, #6, #10 |
| Hierarchy / portfolio / Gantt / capacity | ≈ 67,000 | Structure 12,539 | #4, #9, #13 |
| Checklists | ≈ 51,700 | HeroCoders Free 29,809 | no (Pro #25) |
| Chat notifications / email | ≈ 52,000 | MS Teams DC 26,185 | Email This Issue #28 |
| Page formatting / macros / content reuse | ≈ 31,000 | Numbered Headings 5,067 | Mosaic #7, MultiExcerpt #8 |
| Time in status / SLA | ≈ 26,000 | Status Time Free 10,520 | Time to SLA #29 |
| Export / publishing / sites | ≈ 41,000 (Jira + Confluence exporters, Scroll Sites, Refined Sites) | Scroll PDF 8,599 | #6 (Confluence) |
| AI agents | ≈ 23,800 (Claude Agent, Cursor, Copilot, Notion AI) | Claude Agent 12,477 | no |
| Spreadsheets in pages | ≈ 18,500 | Table Filter 14,843 | #3 (Confluence) |
| Clone / templates / bulk | ≈ 18,000 | Deep Clone 11,295 | #33 |
| Document control / approvals | ≈ 9,000 (Comala, Scaffolding, ConfiForms) | Comala 5,904 | #4 (Confluence) |
| Config transfer / sandbox | ≈ 7,100 (CMJ, Integrity Check) | CMJ 4,284 | #16 |
| Goals / OKR | ≈ 4,800 (OKR in Jira, OKR for Jira by Appfire 1,068, BOJA 987) | OKR in Jira 2,704 | #33 |
| Asset management (outside JSM Assets) | ≈ 4,800 | IT Assets 1,504 | no |
| Backup | ≈ 4,900 (Rewind ×2, Revyz, GitProtect) | Rewind Jira 1,283 | #39, #43 |
| SSO / user management | ≈ 4,300 (SAML SSO Jira/Confluence, Manage Users, TechTime) | SAML SSO Jira 1,240 | #37 |
| Translations | ≈ 2,500 (Translations for Confluence, Lango, Deviniti, resolution) | 1,136 | no |

Sums are additions of the figures in the tables; an organisation that installs two apps of one
category is counted twice.

## 2. What the community asks for and complains about

### 2.1 Most-voted requests per tracker (read 2026-11-23)

| Issue | Product | Votes | Status |
|---|---|---|---|
| [JRACLOUD-63150](https://jira.atlassian.com/browse/JRACLOUD-63150) Dark theme | Jira | 8,084 | Closed, Fixed |
| [JRACLOUD-3821](https://jira.atlassian.com/browse/JRACLOUD-3821) Priorities per project | Jira | 5,631 | Closed, Fixed (opened 2004) |
| [JRACLOUD-91581](https://jira.atlassian.com/browse/JRACLOUD-91581) Date range for child issues on roadmap | Jira | 3,792 | Closed, Fixed |
| [JRACLOUD-4812](https://jira.atlassian.com/browse/JRACLOUD-4812) Default values of system fields | Jira | 2,800 | Future Consideration (since 2004) |
| [JRACLOUD-85694](https://jira.atlassian.com/browse/JRACLOUD-85694) Customise fields on cards (team-managed) | Jira | 2,459 | Future Consideration |
| [JRACLOUD-91595](https://jira.atlassian.com/browse/JRACLOUD-91595) Milestones for basic roadmaps | Jira | 2,423 | Under Consideration |
| [JRACLOUD-85680](https://jira.atlassian.com/browse/JRACLOUD-85680) Issues from other projects on a team-managed board | Jira | 1,895 | Future Consideration |
| [JRACLOUD-91572](https://jira.atlassian.com/browse/JRACLOUD-91572) Sub-task level in the timeline | Jira | 1,847 | In Progress |
| [JRACLOUD-96247](https://jira.atlassian.com/browse/JRACLOUD-96247) Let the status field be placed anywhere (2025 layout) | Jira | 1,810 | Not Being Considered |
| [JRACLOUD-72631](https://jira.atlassian.com/browse/JRACLOUD-72631) Plain-text markdown editor | Jira | 1,791 | Future Consideration |
| [JRACLOUD-3156](https://jira.atlassian.com/browse/JRACLOUD-3156) Project group administrator | Jira | 1,777 | In Progress (since 2004) |
| [JRACLOUD-37520](https://jira.atlassian.com/browse/JRACLOUD-37520) Bulk clone | Jira | 1,756 | Under Consideration |
| [JRACLOUD-92573](https://jira.atlassian.com/browse/JRACLOUD-92573) Sum estimates from sub-tasks | Jira | 1,735 | Closed, Answered |
| [JRACLOUD-6851](https://jira.atlassian.com/browse/JRACLOUD-6851) Several field contexts per project/type | Jira | 1,628 | Waiting for Release (since 2005) |
| [JRACLOUD-7266](https://jira.atlassian.com/browse/JRACLOUD-7266) Customise notification email templates | Jira | 1,597 | Gathering Interest |
| [JRACLOUD-1431](https://jira.atlassian.com/browse/JRACLOUD-1431) Separate "create project" permission | Jira | 1,039 | Gathering Interest |
| [JRACLOUD-34307](https://jira.atlassian.com/browse/JRACLOUD-34307) Single-project export/backup for re-import | Jira | 1,031 | Gathering Interest |
| [JRACLOUD-71967](https://jira.atlassian.com/browse/JRACLOUD-71967) List project permissions per group | Jira | 1,017 | Gathering Interest |
| [JRACLOUD-78044](https://jira.atlassian.com/browse/JRACLOUD-78044) Desktop app | Jira | 1,090 | Gathering Interest |
| [JSWCLOUD-17214](https://jira.atlassian.com/browse/JSWCLOUD-17214) Roadmap for company-managed projects | Jira Software | 2,132 | Closed, Fixed |
| [JSWCLOUD-18875](https://jira.atlassian.com/browse/JSWCLOUD-18875) Issue type between Epic and Story | Jira Software | 114 | Gathering Interest |
| [CONFCLOUD-2814](https://jira.atlassian.com/browse/CONFCLOUD-2814) Copy page hierarchy | Confluence | 1,781 | Closed, Fixed |
| [CONFCLOUD-46077](https://jira.atlassian.com/browse/CONFCLOUD-46077) Adjust font size | Confluence | 1,276 | Gathering Interest |
| [CONFCLOUD-78513](https://jira.atlassian.com/browse/CONFCLOUD-78513) Nest expand/bodied macros | Confluence | 1,224 | Under Consideration |
| [CONFCLOUD-5095](https://jira.atlassian.com/browse/CONFCLOUD-5095) Inherit edit permissions down the page tree | Confluence | 974 | Gathering Interest (since 2006) |
| [CONFCLOUD-71300](https://jira.atlassian.com/browse/CONFCLOUD-71300) Disable automatic personal spaces | Confluence | 944 | Gathering Interest |
| [CONFCLOUD-3191](https://jira.atlassian.com/browse/CONFCLOUD-3191) Copy an entire space | Confluence | 884 | Gathering Interest |
| [CONFCLOUD-67862](https://jira.atlassian.com/browse/CONFCLOUD-67862) Macros inside lists (lost in new editor) | Confluence | 833 | Under Consideration |
| [CONFCLOUD-23015](https://jira.atlassian.com/browse/CONFCLOUD-23015) Mention groups | Confluence | 801 | Gathering Interest |
| [CONFCLOUD-1732](https://jira.atlassian.com/browse/CONFCLOUD-1732) Numbered headings | Confluence | 677 | In Progress (since 2004) |
| [CONFCLOUD-4538](https://jira.atlassian.com/browse/CONFCLOUD-4538) Space templates | Confluence | 656 | Under Consideration |
| [CONFCLOUD-68272](https://jira.atlassian.com/browse/CONFCLOUD-68272) Edit in Markdown (new editor) | Confluence | 533 | Reviewing |
| [CONFCLOUD-1373](https://jira.atlassian.com/browse/CONFCLOUD-1373) RTL languages | Confluence | 488 | Gathering Interest |
| [JSDCLOUD-4328](https://jira.atlassian.com/browse/JSDCLOUD-4328) Read-only fields on the customer portal | JSM | 1,725 | Under Consideration |
| [JSDCLOUD-4698](https://jira.atlassian.com/browse/JSDCLOUD-4698) Outgoing email log | JSM | 1,521 | Gathering Interest |
| [JSDCLOUD-4642](https://jira.atlassian.com/browse/JSDCLOUD-4642) Custom field values in customer notifications | JSM | 1,298 | Under Consideration |
| [JSDCLOUD-4685](https://jira.atlassian.com/browse/JSDCLOUD-4685) Merge tickets | JSM | 1,237 | Future Consideration |
| [JSDCLOUD-12765](https://jira.atlassian.com/browse/JSDCLOUD-12765) Canned responses on transition screens | JSM | 1,170 | Under Consideration |
| [JSDCLOUD-1422](https://jira.atlassian.com/browse/JSDCLOUD-1422) Sub-tasks as request types | JSM | 1,143 | Under Consideration |
| [JSDCLOUD-93](https://jira.atlassian.com/browse/JSDCLOUD-93) Customers edit fields of their request | JSM | 1,002 | Reviewing |
| [JSDCLOUD-328](https://jira.atlassian.com/browse/JSDCLOUD-328) Show assignee on the portal | JSM | 893 | Reviewing |
| [JSDCLOUD-325](https://jira.atlassian.com/browse/JSDCLOUD-325) Show SLA on the portal | JSM | 660 | Under Consideration |
| [JSDCLOUD-106](https://jira.atlassian.com/browse/JSDCLOUD-106) Assign ticket to a group | JSM | 550 | Reviewing |
| [JSDCLOUD-9967](https://jira.atlassian.com/browse/JSDCLOUD-9967) Export Assets data from a schema | JSM Assets | 587 | Under Consideration |
| [JSDCLOUD-10000](https://jira.atlassian.com/browse/JSDCLOUD-10000) Move objects to another object type | JSM Assets | 580 | Future Consideration |
| [JSDCLOUD-10030](https://jira.atlassian.com/browse/JSDCLOUD-10030) Back up Assets data and configuration | JSM Assets | 843 | Closed, Fixed |

Several 2004–2006 requests are still open with 1,000+ votes; age plus votes is itself the evidence
that a gap persists.

### 2.2 Topics the brief named

**2024–2025 navigation change.** The new navigation drew the most-viewed threads of the period:
[“The new navigation: Coming to you in 2025”](https://community.atlassian.com/forums/Navigation-Refresh-articles/The-new-navigation-Coming-to-you-in-2025/bc-p/3001027)
(2024-09-30; 66 comments, 164,216 views), [“Atlassian's new navigation is here”](https://community.atlassian.com/forums/Announcement-articles/Atlassian-s-new-navigation-is-here/bc-p/3048013)
(2025-03-16; 80 comments, 98,599 views), [“Our feelings about the New Nav”](https://community.atlassian.com/forums/Navigation-Refresh-articles/Our-feelings-about-the-New-Nav/ba-p/3021131)
(2025-05-14; 17 comments, 8,428 views), [“Keep the old navigation: permanent opt-out”](https://community.atlassian.com/forums/Navigation-Refresh-articles/Keep-the-old-navigation-permanent-opt-out/ba-p/3003036)
(2025-04-22; 13 comments, 4,884 views), [“Move to Jira Server to dodge New Navigation?”](https://community.atlassian.com/forums/Navigation-Refresh-articles/Move-to-Jira-Server-to-dodge-New-Navigation/ba-p/3058032)
(2025-07-02; 14 comments), and in 2026 [“Feedback about degraded user experience and usability of Jira after 2025 Changes”](https://community.atlassian.com/forums/Navigation-Refresh-discussions/Feedback-about-degraded-user-experience-and-usability-of-Jira/td-p/3194776)
(2026-02-20; 28 comments, 6,166 views) and [“Jira 2025 Changes – How User Experience has degraded?”](https://community.atlassian.com/forums/Jira-Cloud-Admins-discussions/Jira-2025-Changes-How-User-Experience-has-degraded-Is-Atlassian/m-p/3194686)
(2026-02-19; 26 comments). The opt-out request [JRACLOUD-94450](https://jira.atlassian.com/browse/JRACLOUD-94450)
is Closed with 24 votes. In the tracker, the layout change shows as JRACLOUD-96247 (1,810 votes,
Not Being Considered), [JRACLOUD-93338](https://jira.atlassian.com/browse/JRACLOUD-93338) sprint
details lost in the new navigation (690), [JRACLOUD-96809](https://jira.atlassian.com/browse/JRACLOUD-96809)
disable global preview panels (231) and [CONFCLOUD-79010](https://jira.atlassian.com/browse/CONFCLOUD-79010)
deactivate Company Hub (150). Recurring themes in thread titles: no opt-out, more clicks, a cramped sidebar, the
rename of projects to "spaces". The tone comes from the thread titles and the search summary; post
bodies were not machine-readable.

**Issue hierarchy.** In Jira the levels above Epic ("Expandable Work Type Hierarchy") are a
Premium/Enterprise feature, read from the plan matrix of https://www.atlassian.com/software/jira/pricing.
Structure (12,539), BigPicture (10,259) and JXL (4,660) sell arbitrary hierarchies and roll-ups;
JRACLOUD-91572 (sub-tasks in the timeline, 1,847) and JRACLOUD-92573 (sum sub-task estimates, 1,735)
are the vote evidence. A level between Epic and Story has little direct support
(JSWCLOUD-18875, 114 votes).

**Permissions and admin overhead.** Open: "Create project" as its own permission (1,039),
permissions per group (1,017), a project group administrator (1,777), inherited edit permissions in
Confluence (974), a default permission scheme (316,
[JRACLOUD-59453](https://jira.atlassian.com/browse/JRACLOUD-59453)). On Jira Free, "User roles and
permissions" do not exist; they start at Standard (pricing matrix). G2's aggregated dislikes put the
learning curve and complex configuration first, at roughly 680 mentions according to a search summary
of https://www.g2.com/products/jira/reviews. That figure is **unconfirmed**: G2 returned 403 to a direct
fetch.

**Performance.** Older but loud: [CONFCLOUD-69740](https://jira.atlassian.com/browse/CONFCLOUD-69740)
"Confluence is very slow" (294, Closed Fixed), [JRACLOUD-87350](https://jira.atlassian.com/browse/JRACLOUD-87350)
large-backlog loading (73). Anecdotal: Hacker News comments call Jira slow, with weak search and
much clicking (https://news.ycombinator.com/item?id=49999593, read 2026-11-23).

**Pricing and user tiers.** Jira Free is capped at 10 users, 2 GB and 150 automation steps per month
for the whole subscription. Standard has 400 and Premium 750 steps per user per month. Plans,
approvals, sandbox, space archiving and admin insights are Premium-only
(https://www.atlassian.com/software/jira/pricing). Confluence Free allows 10 users, "up to 3 active
whiteboards per user" and 50 automation steps. "Advanced permissions" start at Standard
(https://www.atlassian.com/software/confluence/pricing). The service pricing page announces that
"usage-based billing starts December 3, 2026"
(https://www.atlassian.com/software/jira/service-management/pricing).

**Data Center end of life.** Atlassian: "End of life for impacted Data Center products will take
place on March 28, 2029". Subscriptions and Marketplace apps then expire and the products become
read-only. New sales end on March 30, 2026 and existing-customer purchases on March 30, 2028.
Bitbucket and Bamboo Data Center are excluded (https://www.atlassian.com/licensing/data-center-end-of-life).
Community reaction: [“Good Bye Data Center”](https://community.atlassian.com/forums/Data-Center-discussions/Good-Bye-Data-Center/m-p/3113065)
(2025-09-08; 60 comments, 51,678 views). For a self-hostable suite this is the largest single opening
in the market: every self-managed Jira, JSM and Confluence customer must move by 2029.

**Confluence editor.** The open requests are about control the new editor removed or never had:
font size (1,276), nested macros (1,224), macros in lists (833), editable placeholder text (640),
Markdown editing (533) and wiki markup (408,
[CONFCLOUD-65756](https://jira.atlassian.com/browse/CONFCLOUD-65756)). App demand mirrors them:
Markdown and code embeds come to ≈ 23,000 installs, and formatting macros to ≈ 31,000.

**JSM portal and customer limits.** The top open JSM requests are nearly all about what a customer
may see or do on the portal. Customers cannot see read-only fields (1,725), edit their request
(1,002), see the assignee (893), linked issues
([JSDCLOUD-4636](https://jira.atlassian.com/browse/JSDCLOUD-4636), 859) or the SLA (660). Agents want
merging (1,237), an outgoing email log (1,521) and group assignment (550).

**Assets (Insight) limits.** The included object allowance per organisation is 5,000 on Standard,
50,000 on Premium and 500,000 on Enterprise, and objects above it are billed
(https://www.atlassian.com/licensing/assets). Open requests: exporting a schema (587) and moving
objects between types (580). A backup of Assets was only added after 843 votes (JSDCLOUD-10030).

## 3. Base versus paid add-ons at other vendors (pricing pages, read 2026-11-23)

| Vendor | Free / entry tier includes | Paid tiers add (as the page states) |
|---|---|---|
| Jira ([pricing](https://www.atlassian.com/software/jira/pricing)) | 10 users; unlimited work items and forms; workflows; custom fields; backlog, list, board, timeline, calendar and summary views; 150 automation steps per month | Standard: user roles and permissions, anonymous access, guests, work-item-level security, audit logs. Premium: Plans, capacity, the expandable hierarchy, scenarios, approvals, sandbox, archiving, admin insights. Enterprise: Guard (SSO/SCIM), multiple IdPs |
| Confluence ([pricing](https://www.atlassian.com/software/confluence/pricing)) | 10 users; pages, spaces, databases; 3 active whiteboards per user; 50 automation steps | Standard: advanced permissions, guests. Premium: unlimited whiteboards, admin controls and insights, dynamic intranet. Enterprise: watermarks, Guard |
| JSM / Service Collection ([pricing](https://www.atlassian.com/software/jira/service-management/pricing)) | 3 agents; portal, email, chat; forms, queues; alerts and on-call; knowledge base | Standard ($21.50/agent): Assets (5,000 objects), branded help centre, audit logs. Premium ($55.28): advanced Assets, virtual agent, incident/problem, change management. Enterprise: status pages |
| monday.com ([pricing](https://monday.com/pricing)) | 2 seats, 3 boards, 3 docs | Standard: automations and integrations (250 actions/month), timeline and Gantt, calendar, guests. Pro: private boards and docs, time tracking, advanced columns (dependencies, formulas), 25,000 actions |
| ClickUp ([pricing](https://clickup.com/pricing)) | Unlimited tasks; docs; Kanban; calendar; sprints; **time tracking**; 1 form | Core: custom fields and task types, unlimited Gantt and forms, goals, guest permissions, 1K automations. Business: advanced dashboards, resource management, private views and docs, **timesheets, time in status**. Enterprise: custom roles, SSO/SCIM, audit logs |
| Notion ([pricing](https://www.notion.com/pricing)) | Databases with sub-tasks, dependencies and custom properties; basic forms and sites | Plus: custom forms, charts. Business: SAML SSO, granular database permissions, private teamspaces, verified pages. Enterprise: SCIM, audit log |
| Asana ([pricing](https://asana.com/pricing)) | 2 users; list, board and calendar | Starter: timeline/Gantt, dashboards, automations, forms, custom fields, guests. Advanced: portfolios, goals, resource management, approvals, native time tracking. Enterprise: SAML, SCIM, capacity planning |
| OpenProject ([pricing](https://www.openproject.org/pricing/)) | Community (free, open source): Gantt, boards, Scrum backlogs, meetings, time tracking, costs, budgets, wiki, LDAP, GitHub/GitLab and Nextcloud integrations | Basic: baseline to any date, custom action buttons, hierarchy custom fields, theme, form configuration, placeholder users, team planner. Professional: SSO, external sharing, internal comments, exact time tracking, MCP. Premium: portfolio management, resource management, LDAP group sync. Corporate: SCIM, antivirus, XWiki/openDesk |

Pattern: every vendor puts **work items, views, custom fields, basic automation and (except Jira and
Asana) time tracking** in the free or entry tier. They charge for **identity and governance**
(SSO/SCIM/audit), **portfolio, resource and capacity planning**, **approvals**, **private spaces and
granular permissions** and **automation volume**.

## 4. Synthesis

### 4.1 Top 15 gaps the market pays for

Ranked by summed installs, top-grossing rank and matching tracker votes.

| # | Gap | Evidence | What the core should offer |
|---|---|---|---|
| 1 | Git / CI / error-tracker linkage | ≈ 218k installs; GitHub 138,316 | Links from commits, branches and PRs to a work item by key; a generic inbound webhook adapter |
| 2 | Diagrams in pages and items | ≈ 162k; draw.io #1 by installs and revenue in Confluence | A native diagram block, plus Mermaid/PlantUML as text, stored as data rather than as an image |
| 3 | Time tracking and timesheets | ≈ 99.6k; Tempo #3 by revenue | Worklogs on every level, a timer, a weekly timesheet, approval, reports by person and project |
| 4 | Scripting / workflow logic | ≈ 75k; ScriptRunner #2, JMWE #6, JSU #10 | Conditions, validators and post-actions in the workflow; rule-based automation without a step quota; a sandboxed expression language |
| 5 | Reporting / dashboards | ≈ 74k; Rich Filters #7, eazyBI #11, Power BI #12 | Chart gadgets on any saved filter; interactive filters; an OData/BI feed |
| 6 | Test management | ≈ 72k; Xray #1 revenue | A test-case item type, test runs and a coverage link to requirements; a candidate *product* |
| 7 | Hierarchy, roll-ups, portfolio, Gantt | ≈ 67k; Structure #4, BigPicture #9; JRACLOUD-91572 1,847, -92573 1,735 | All five levels in every tier; roll-up of estimates, time and progress; Gantt with dependencies and milestones (JRACLOUD-91595, 2,423) |
| 8 | Checklists | ≈ 51.7k; the free checklist alone has 29,809 | Checklist items inside an Activity or Work Package, with templates |
| 9 | Notifications to chat and email, templates | ≈ 52k; JRACLOUD-7266 1,597; JSDCLOUD-4698 1,521, -4642 1,298 | Editable notification templates, a delivery log, chat connectors |
| 10 | Export and publishing | ≈ 41k; Scroll PDF #6 Confluence | PDF/Word/Markdown export of pages and item lists; publishing a space as a public site |
| 11 | Page formatting, reuse, Markdown | ≈ 31k + ≈ 23k; CONFCLOUD-1732, -78513, -68272 | Numbered headings, tabs, layouts, excerpts/transclusion, a Markdown mode |
| 12 | Time in status / SLA | ≈ 26k; Time to SLA #29; JSDCLOUD-325 660 | Status history and time-in-status on every item; SLA timers for any space |
| 13 | Spreadsheets/tables with data | Table Filter 14,843 (#3 Confluence revenue) | Sortable and filterable tables with formulas; database views on pages |
| 14 | Clone, templates, bulk | ≈ 18k; JRACLOUD-37520 1,756; CONFCLOUD-3191 884, -4538 656 | Deep copy of item trees and spaces; item, page and space templates; bulk edit |
| 15 | Document control / approvals | Comala #4 Confluence revenue; approvals Premium-only in Jira | Review/approve states for pages, a published-versus-draft version, approval steps in workflows |

Smaller but signal-bearing: config transfer and sandbox (CMJ #16), backup and restore (Rewind,
JRACLOUD-34307 1,031), SSO and user management, OKR (OKR in Jira #33) and translations.

### 4.2 Top 15 complaints and their design consequences

| # | Complaint | Evidence | Design consequence |
|---|---|---|---|
| 1 | Forced UI/navigation changes without opt-out | Threads with 164k/99k views; JRACLOUD-96247 1,810 Not Being Considered | Stable navigation; announced changes; per-user layout choices kept |
| 2 | Configuration complexity / learning curve | G2 dislikes (unconfirmed count); the HN thread | Opinionated defaults, few schemes, config visible where it applies |
| 3 | Permission model too coarse or opaque | JRACLOUD-1431, -71967, -3156; CONFCLOUD-5095 | Role-based, inherited, explainable ("why can X see this") permissions |
| 4 | Hierarchy limited or paywalled | Premium-only levels above Epic; JRACLOUD-91572 | Full hierarchy and roll-ups in the base |
| 5 | Missing field defaults/contexts | JRACLOUD-4812 2,800; -6851 1,628 | Defaults and per-type field configuration from the start |
| 6 | Board and card limits (cross-project boards, card fields) | JRACLOUD-85680 1,895; -85694 2,459; -85686 1,738 | Boards are saved queries over any scope, with configurable cards |
| 7 | Editor regressions, no Markdown | CONFCLOUD-46077, -78513, -67862, -68272; JRACLOUD-72631 1,791 | One editor with nested blocks and a Markdown round-trip |
| 8 | Customer portal shows too little | JSDCLOUD-4328, -93, -328, -4636, -325 | Per-field portal visibility (read/edit); show assignee, links and SLA |
| 9 | Notification opacity | JSDCLOUD-4698, -4642; JRACLOUD-7266 | Delivery log, templated messages, digests |
| 10 | Pricing tiers gate basics; usage billing | Pricing pages; JSM usage billing from 2026-12-03 | No step quotas on automation in the self-hosted base; no paywall on permissions |
| 11 | Data Center end of life | 2029-03-28; a thread with 51,678 views | Self-hosting and offline use stay first-class; importers from Jira/Confluence/JSM |
| 12 | No project/space export or backup | JRACLOUD-34307 1,031; CONFCLOUD-40457 461; Assets backup 843 | Per-space export and re-import; scheduled backup |
| 13 | Assets limits and rigidity | Object allowances; JSDCLOUD-9967, -10000 | CMDB without object quotas; schema export; retyping objects |
| 14 | Personal-space and admin sprawl | CONFCLOUD-71300 944; CONFCLOUD-79010 150 | Admin switches for every auto-created area |
| 15 | Performance on large data | CONFCLOUD-69740; JRACLOUD-87350; anecdotal reports on HN | Performance budgets for large backlogs and pages; virtualised lists |

### 4.3 Always-on base or switchable product

**Always-on base**, needed by every space or a structural property the other products build on:

- Five-level hierarchy with roll-ups, checklists, field defaults, per-type fields, templates, deep
  copy and bulk edit (gaps 7, 8, 14; complaints 4, 5). Charging for them is what drives Structure,
  BigPicture and the checklist apps.
- Permissions with inheritance and an explanation view; SSO/OIDC; per-space export and backup
  (complaints 3, 12). Gating identity behind tiers is the standard SaaS pattern, but a self-hosted
  suite is judged on it from day one.
- Workflow with conditions, validators and post-actions; rule automation without a quota (gap 4).
- Status history, time in status, saved queries, dashboards with charts, a BI/OData feed (gaps 5, 12).
- Time tracking: worklogs and a timer (gap 3). ClickUp and OpenProject Community put it in the base;
  timesheet *approval* can sit in a product.
- One editor with diagrams-as-text, tables, Markdown, numbered headings and excerpts (gaps 2, 11, 13).
- Notifications with templates and a delivery log; chat and Git connectors as adapters (gaps 1, 9).

**Switchable products per space**, a distinct audience, their own data or their own screens:

- Service desk (portal, SLA, queues, canned responses, merge) with per-field portal visibility
  (complaint 8). JSM is a separate product with agent licensing, and its complaints are its own.
- Asset/CMDB without object quotas (complaint 13).
- Test management (gap 6): Xray ranks #1 by revenue, but only teams that ship software use it.
- Portfolio and capacity planning across spaces, with scenarios: the base keeps Gantt and roll-ups,
  the product adds resources and what-if (Premium at Jira, Asana and OpenProject alike).
- Document control and approvals for pages (gap 15): a regulated-industry need.
- Goals/OKR, whiteboards, posts and announcements, public sites and knowledge-base publishing
  (gap 10).
- AI agents: switchable per space, because the threads show customers want to disable agent panels
  ([JRACLOUD-99342](https://jira.atlassian.com/browse/JRACLOUD-99342), 195 votes) and preview panels.
- Timesheet approvals and cost/budget tracking (Tempo Financial Manager 2,957).

## 5. Unconfirmed or not read

- G2's dislike counts (≈ 680 "learning curve") come from a search summary; G2 returned 403.
- Whether Marketplace `totalInstalls` counts trials, inactive or evaluation installs, and whether it
  equals the figure the web listing shows. The v2 API also says its `/applications` endpoint is
  deprecated.
- Community like/kudos counts were not exposed; only comments and views are given.
- Jira and Confluence per-user prices were not captured (the page renders them client-side).
- Confluence's feature-by-plan matrix could not be parsed; only the highlighted features per plan
  are cited.
- The SAML SSO for Jira listing is linked by id only (its slug was truncated in the read).
- Reddit was not searched; Hacker News evidence is one comment thread.
