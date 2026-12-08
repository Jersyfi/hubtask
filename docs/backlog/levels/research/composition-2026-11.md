# Composing what a space offers — how other products do it

Research, November 2026. Question: how do existing products let people combine capabilities
(views, tools, modules) in one space, so that a beginner starts with one list and one note and a
team can grow to a full suite — without a fixed growth path.

Method: vendor documentation first; community forums and review sites only where the vendor is
silent, and then named as such. Every factual claim carries its URL. Anything that could not be
confirmed from a source read for this study is marked **unconfirmed** and listed again in §10.

---

## 1. Views as lenses over one dataset

The dominant pattern: the list, the board, the calendar and the timeline are *views* of the same
items. Adding or removing a view never changes the items. The interesting detail is what the board
shows when the data has no status.

| Product | Board columns come from | When there is nothing to group by | What dragging does | Source |
|---|---|---|---|---|
| Todoist | The project's sections: "Each section is displayed as a column." | Tasks without a section sit in a default "No Section" column | Moves the task to another section | <https://www.todoist.com/help/articles/use-the-board-layout-in-todoist-AiAVsyEI> |
| Asana | Sections; list sections and board columns are one shared structure (community forum, staff statements) | A "No Section" section (forum) | Moves the task to another section | <https://forum.asana.com/t/switching-from-boards-to-list-view-and-vice-versa/979>, <https://forum.asana.com/t/no-section-in-board-list/62931> |
| Notion | A status property if one exists; otherwise a select, person, multi-select or relation property | "If none of these properties exist, a new status property will be created in your database for you." | Click, hold and drag between columns (the value change is implied, not stated) | <https://www.notion.com/help/boards> |
| GitHub Projects | Any single-select or iteration field chosen as the column field | Columns are "made up of the contents of your selected column field" | "the value of those items will adjust to match the column you drag them to" | <https://docs.github.com/en/issues/planning-and-tracking-with-projects/customizing-views-in-your-project/customizing-the-board-layout> |
| Microsoft Planner | Buckets by default; Group by Assigned to, Bucket, Labels, Start date, Due date, Finish date, Priority, Status or Goal | Buckets are the plan's own free columns | Grouped by due date, dragging "to another bucket" changes the due date | <https://support.microsoft.com/office/organize-your-team-s-tasks-in-microsoft-planner-c931a8a8-0cbb-4410-b66e-ae13233135fb> |
| Linear | Group by status, assignee, project, priority, cycle, label, or no grouping; list ↔ board is a toggle (Cmd/Ctrl+B) | Every issue has a status, so the case does not arise | — | <https://linear.app/docs/display-options>, <https://linear.app/docs/board-layout> |
| Coda | A board "leverages grouping"; on switching, Coda selects a column to group on, changeable afterwards | — | — | <https://help.coda.io/en/articles/987495-create-a-cards-view>, <https://help.coda.io/views/grouping-your-data> |
| Airtable | One field per kanban ("single-field stacking") | An automatic "Uncategorized" stack (community reports only) | — | <https://support.airtable.com/docs/getting-started-with-Airtable-kanban-views>, <https://community.airtable.com/base-design-9/change-kanban-uncategorized-card-47910> |
| Microsoft Lists | A choice column picked when the board view is created | A new choice column is created during view creation (university manual, not Microsoft) | — | <https://manual.umu.se/?p=23156> |
| TickTick | Own kanban columns | The list "will then become a Kanban board with two columns: To Do and Progress"; existing tasks land in To Do | — | <https://blog.ticktick.com/2020/07/03/kanban-manage-projects-on-the-go/> |
| monday.com | A status column (community threads ask for other column types) | — | — | <https://community.monday.com/t/kanban-view-for-other-columns-other-than-a-status-column/36390> |
| Trello | Board-first: lists are the columns; Table, Calendar, Timeline, Dashboard and Map are additional views on paid plans | — | — | <https://www.atlassian.com/blog/trello/new-views-switcher-and-table-view>, <https://trello.com/views> |

Further observations:

- **Notion** states the lens principle directly: "You can view the same database in multiple ways",
  views are added with "+" next to the existing views, and "Each database view has its own
  settings" (<https://notion.com/help/views-filters-and-sorts>).
- **Coda** calls a view a mirror of a table; "Adding a group to one view of a table will not change
  other views of the data" (<https://help.coda.io/views/grouping-your-data>,
  <https://help.coda.io/views/creating-a-view>).
- **monday.com** allows up to 100 views per board
  (<https://support.monday.com/hc/en-us/articles/360001267945-The-board-views>).
- **ClickUp**: List view is a required view by default; further required views can be set per
  Space, and one default view per Space
  (<https://help.clickup.com/hc/en-us/articles/6310293474199-Make-a-required-view>,
  <https://help.clickup.com/hc/en-us/articles/6310067436695-Default-View>). The help centre refused
  automated reading; this rests on search excerpts of those pages.
- **Linear** separates a personal lens from a shared default: display options "apply to your view
  only by default"; "Set as default" applies them to the workspace
  (<https://linear.app/docs/display-options>).
- **Todoist** does the opposite: the layout is one property of the project — "Layout changes sync
  for everyone who shares the project"
  (<https://www.todoist.com/help/articles/use-the-board-layout-in-todoist-AiAVsyEI>). That is a
  *mode*, not a view: list and board cannot stand side by side.
- **Things**: headings structure a project; a native board view is **unconfirmed** (a third-party
  app exists to add one: <https://apps.apple.com/us/app/kanbanview/id1507458952?mt=12&uo=4>).

**Answer to the key question.** Three answers exist for "a board over a list with no status":

1. *Reuse the structure the list already has* — sections become columns (Todoist, Asana). No new
   concept; dragging re-files the task.
2. *Group by any property the items have* — select, person, date bucket (Notion, GitHub Projects,
   Planner, Linear, Coda). A column for "no value" catches the rest.
3. *Create the missing property on the fly* — Notion creates a status, Microsoft Lists a choice
   column, TickTick two columns. This is the one case where adding a view adds structure; none of
   the sources describe it removing or converting anything.

---

## 2. Per-space feature toggles

| Product | Unit that is switched | Scope | What switching off does | Source |
|---|---|---|---|---|
| Basecamp | Tools: Message Board, To-dos, Docs & Files, Calendar, Chat, Card Table, Automatic Check-ins, Email Forwards, External Link; several instances of one tool possible; tools can be renamed per project | Project | Toggle off via "Customize project tools"; a tool can be *removed* only when empty ("you'll need to move or delete its contents first"). What a toggled-off tool does with its content: **unconfirmed** | <https://5.basecamp-help.com/article/1176-creating-and-setting-up-a-project> |
| OpenProject | Modules (Work packages, Wiki, News, Forums, Boards, Calendar, Documents, Meetings, Time and costs, Team planner, Backlogs, Budgets, Gantt, Roadmap …) | Project; availability set globally | "Setting a checkmark next to a module will activate it for the project"; a menu item appears. Data on deactivation: **unconfirmed** | <https://www.openproject.org/docs/user-guide/projects/project-settings/modules/>, <https://www.openproject.org/docs/user-guide/> |
| Redmine | Modules: Issue tracking, Time tracking, News, Documents, Files, Wiki, Repository, Boards, Calendar, Gantt | Project | "Disabling a module doesn't delete the associated data. It only prevents users from accessing it." | <https://www.redmine.org/projects/redmine/wiki/RedmineProjectSettings> |
| Plane | Features: Cycles, Modules, Views, Pages, Intake, Time tracking, Milestones, Releases, Project Updates | Project | "A new project starts with Views and Pages on and the rest off." | <https://docs.plane.so/core-concepts/projects/overview> |
| Taiga | Modules: Epics, Scrum, Kanban, Issues, Wiki, Meetup | Project | Data on deactivation: **unconfirmed** | <https://community.taiga.io/t/customisation-for-your-projects/127> |
| Tuleap | Services, enabled, disabled, ranked or created by the project admin | Project | A disabled service leaves the service bar | <https://tuleap-documentation.readthedocs.io/en/latest/user-guide/project-admin.html> |
| Jira (team-managed) | Features: Backlog, Sprints, Estimation, Releases, Reports, On-call schedules | Space/project | "switch on any features you need, and ignore the ones you don't"; "We recommend only enabling the features your team needs" | <https://support.atlassian.com/jira-software-cloud/docs/enable-agile-features-in-team-managed-projects/> |
| Confluence Cloud | Features: Blogs, Calendars, Analytics, Automation, Whiteboards, Databases, Smart Links, Folders, Live docs, Slides | Space | "turning a feature off won't delete or otherwise impact existing content" | <https://support.atlassian.com/confluence-cloud/docs/edit-features-for-a-space/> |
| GitHub | Issues, Pull requests, Projects, Actions, Discussions, Wikis | Repository | Issues: "any issues that were previously added will be available" on re-enabling; Wiki: "the content is hidden, but not erased" | <https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository>, <https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/disabling-issues>, <https://docs.github.com/en/communities/documenting-your-project-with-wikis/disabling-wikis> |
| GitLab | Work items, Merge requests, Repository, Analytics, CI/CD … | Project | Dependent features become unavailable (see §3) | <https://docs.gitlab.com/user/project/settings/> |
| ClickUp | ClickApps (Multiple Assignees, Time Tracking, Sprints, Sprint Points …) | Workspace, limitable to chosen Spaces; owners and admins only | — | <https://help.clickup.com/hc/en-us/articles/6304327753111-ClickApps-overview>, <https://help.clickup.com/hc/en-us/articles/6309029762583-Multiple-Assignees> |
| Linear | Cycles, Triage, Estimates | Team | "estimates are opted into on a team level" | <https://linear.app/docs/use-cycles>, <https://linear.app/docs/estimates>, <https://linear.app/docs/teams> |
| Microsoft Teams | Tabs: "Add a tab", pick an app | Channel or chat | Posts and Files cannot be removed | <https://support.microsoft.com/en-us/teams/chat-channels/use-a-tab-in-a-channel-or-chat-in-microsoft-teams> |
| Slack | Tabs for canvases, lists, workflows, folders via the "+" in the conversation header; show/hide with an eye icon | Channel or DM | Hidden, not deleted, unless the bin is used | <https://slack.com/help/articles/32562841868307> |
| Wrike | Tools in Spaces (dashboards, calendars, workload charts) managed by space admins | Space | — | <https://files.helpdocs.io/0oeniveegx/other/1611605642009/tools-in-spaces.pdf> |
| Odoo | Apps | Whole database | Uninstall deletes records (see §3, §7) | <https://www.odoo.com/documentation/18.0/applications/general/apps_modules.html> |
| Nextcloud | Apps | Whole instance, optionally limited to groups | — | <https://docs.nextcloud.com/server/stable/admin_manual/apps_management.html> |
| Zoho One | Apps assigned to users, groups or everyone | Organisation | — | <https://help.zoho.com/portal/en/kb/one/admin-guide/managing-apps/articles/zohoone-app-assignment-methods> |
| Fibery | Field types added per database: Workflow, People, Comments, Files, Documents, Avatar | Database | Deleting a field shows its usages first. That these are presented as togglable "extensions": **unconfirmed** | <https://the.fibery.io/@public/User_Guide/Guide/Fields-15> |

Not researched to a citable source, therefore **unconfirmed**: Notion teamspaces as a container
without modules, Coda packs, Height's model (the product is shutting down:
<https://shortcut.com/import/height>), Trello Power-Ups per board.

Two shapes stand out. Basecamp starts a new project with *no* tools and a "+" to add them, and
allows the same tool twice — a tool is an instance, not a flag. Plane starts with two features on
and the rest off — a small default, everything else one switch away.

---

## 3. Dependencies between features

| Product | Dependency | How it is presented | Source |
|---|---|---|---|
| Jira team-managed | Sprints need the backlog | Refuse: "Before you can enable sprints, you must enable a backlog" | <https://support.atlassian.com/jira-software-cloud/docs/enable-sprints/> |
| Jira team-managed | Switching sprints off | Degrade without loss: items of the active sprint "remain on the board, in their respective columns"; items in other sprints "are moved to the Backlog list" | same |
| GitLab | Work items off → Issue Boards and Service Desk unavailable; Repository off → Merge requests, CI/CD, LFS, Packages unavailable | Cascade, documented as a list | <https://docs.gitlab.com/user/project/settings/> |
| Odoo | Apps depend on apps | Auto-install ("may also install additional apps and modules"); cascading uninstall with a list of apps and of "database records to be deleted" | <https://www.odoo.com/documentation/18.0/applications/general/apps_modules.html> |
| Notion, Microsoft Lists, TickTick | A board needs something to group by | Auto-create the missing property | §1 |
| Calendar/timeline views | Need a date | Coda: "Calendar views require at least one date column"; Notion: items need start and end date to show on a timeline | <https://help.coda.io/views/creating-a-view>, <https://notion.com/help/views-filters-and-sorts> |
| Tuleap | Disabling the Summary service breaks the project home page | Undeclared dependency, reported as a defect | <https://tuleap.net/plugins/tracker/?aid=13238> |
| OpenProject | Dependencies between modules | **unconfirmed** — the modules page names none | <https://www.openproject.org/docs/user-guide/projects/project-settings/modules/> |

**Announcements independent of pages** — the owner's second example — is the norm, not the
exception:

- OpenProject and Redmine list News and Wiki as separate modules of a project
  (<https://www.openproject.org/docs/user-guide/>,
  <https://www.redmine.org/projects/redmine/wiki/RedmineProjectSettings>). OpenProject describes
  News as "a module that allows the publication and use of news entries"
  (<https://www.openproject.org/docs/user-guide/news/>). An explicit statement that News works
  without Wiki: **unconfirmed**.
- Basecamp: Message Board and Docs & Files are two tools of the same project
  (<https://5.basecamp-help.com/article/1176-creating-and-setting-up-a-project>).
- GitHub: Discussions and Wikis are separate repository features
  (<https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository>).
- Confluence: Blogs are one feature of a space among ten; pages are not on the list — they are the
  base (<https://support.atlassian.com/confluence-cloud/docs/edit-features-for-a-space/>).
- SharePoint is the counter-example: news posts are stored in the site's Pages library, and a page
  becomes news by promotion
  (<https://support.microsoft.com/en-us/sharepoint/pages-in-sharepoint/how-to-find-your-sharepoint-pages-and-news-posts>,
  <https://support.microsoft.com/en-US/SharePoint/sites-pages/change-a-sharepoint-modern-page-into-a-news-post-or-create-a-modern-page-from-a-news-post>).
  News here is a state of a page, so it cannot exist without pages.

---

## 4. Granularity

| Grain | Examples | What it buys | What it costs |
|---|---|---|---|
| Product / app | Odoo apps, Zoho One apps, Nextcloud apps | Clear to buy and to administer | Hard dependencies, destructive removal (Odoo), no per-space choice |
| Module / tool per space | Basecamp, OpenProject, Redmine, Plane, Taiga, Confluence, GitHub | One screen of switches, each naming something a user recognises | A module may be more than is wanted (a whole wiki for one note) |
| Small capability | ClickApps (Multiple Assignees, Sprint Points), Jira features (Estimation), Linear (Estimates, Triage), Fibery field types | Exact fit | Settings sprawl; spaces behave differently |
| View | Notion, Coda, GitHub Projects, Linear | No admin step at all | — |

Reported trade-offs: ClickUp reviewers on G2 and Capterra describe the breadth as overwhelming,
features as "not immediately visible or easy to discover", and setup as taking longer than the
work itself (<https://www.capterra.com/p/158833/ClickUp/reviews/>,
<https://www.g2.com/products/clickup/reviews?page=9>). These are user reviews, not studies.

How vendors keep beginners afloat:

- **Small default, rest off.** Plane: Views and Pages on, the rest off
  (<https://docs.plane.so/core-concepts/projects/overview>). Atlassian's own advice: "only enabling
  the features your team needs and disabling everything else"
  (<https://support.atlassian.com/jira-software-cloud/docs/enable-agile-features-in-team-managed-projects/>).
- **Scope a capability to the space that wants it.** ClickUp's example: Sprints on for the
  Engineering Space "without adding those features to other teams' Spaces"
  (<https://help.clickup.com/hc/en-us/articles/6304327753111-ClickApps-overview>).
- **Progressive disclosure.** Nielsen Norman Group: defer "advanced or rarely used features to a
  secondary screen"; it works only with "the right split between initial and secondary features"
  and when "it must be obvious how users progress" to the second level
  (<https://www.nngroup.com/articles/progressive-disclosure/>).
- **One entry point in place** — see §6.

---

## 5. Presets and templates over free building blocks

| Product | What a template carries | Afterwards | Re-apply / update | Source |
|---|---|---|---|---|
| Basecamp | "this project's current setup, including tools, to-do lists, and any content you want to reuse" | Tools stay switchable | **unconfirmed** | <https://5.basecamp-help.com/article/1176-creating-and-setting-up-a-project> |
| Jira team-managed | Scrum or Kanban template; per community answers the difference is the features initially selected | Features toggled freely | Not applicable; the template is a starting state (community, not vendor) | <https://community.atlassian.com/forums/Jira-questions/Difference-between-JIRA-templates-for-next-gen-Scrum-v-Kanban/qaq-p/1363550> |
| ClickUp | Space template: Folders, Lists, tasks, views, Automations, required views | Free | Applying to an existing Space is an open feature request; a Folder template applied to an existing Folder "will override its data" | <https://help.clickup.com/hc/en-us/articles/6309379377303-Space-Templates>, <https://feedback.clickup.com/feature-requests/p/apply-template-to-an-existing-list-folder-or-space>, <https://help.clickup.com/hc/en-us/articles/6308752167319-Folder-templates> |
| Asana | Bundles: sections, rules, fields, task templates — no tasks | Applied to many projects | Yes: editing a bundle and "Apply changes" updates every project using it | <https://help.asana.com/s/article/bundles>, <https://help.asana.com/s/article/applying-bundles-to-projects> |
| Notion | Database templates fill a new page | "you can make any changes you want" | Whether later template edits reach existing pages: **unconfirmed** | <https://www.notion.com/help/database-templates> |

The pattern worth copying is Asana's split: a *project template* carries content, a *bundle*
carries configuration and stays connected. ClickUp shows the failure of the alternative — a
template that can only create, or that overrides when applied later.

---

## 6. Adding a capability in place

| Pattern | Where | Why it works | Source |
|---|---|---|---|
| "+" next to the view tabs | Notion: "+ next to your database name or your existing database views" | The offer sits where the result will appear; the first view is not replaced | <https://notion.com/help/views-filters-and-sorts> |
| List ↔ board toggle and "Display options" | Linear: icons beside Display options, Cmd/Ctrl+B, Shift+V | Zero-cost trial of the other lens; personal unless "Set as default" | <https://linear.app/docs/display-options> |
| "+" on the project page to add a tool | Basecamp | A project starts empty and shows only what was chosen; tools can be renamed to the team's words | <https://5.basecamp-help.com/article/1176-creating-and-setting-up-a-project> |
| "Add a tab" | Teams; Slack's "+" in the header with "Edit tabs" (eye = hide, bin = delete) | Hide and delete are two different, visible actions | <https://support.microsoft.com/en-us/teams/chat-channels/use-a-tab-in-a-channel-or-chat-in-microsoft-teams>, <https://slack.com/help/articles/32562841868307> |
| One "Customize" panel | Asana: rules, custom fields, forms, apps, task templates, bundles, in the top-right corner of each project | Everything that shapes this project is one click from the project, not in a settings area | <https://help.asana.com/s/article/customize-menu-basics>, <https://help.asana.com/s/article/how-to-use-the-customize-menu> |
| Settings → Features with switches | Jira, Confluence, Plane | Complete and auditable, but out of the flow of work | §2 |
| Auto-create on first use | Notion's status property when a board is added | The dependency is resolved by the product, not by the user | <https://www.notion.com/help/boards> |

Slash commands and command palettes as an entry point were not researched to a vendor source:
**unconfirmed**.

---

## 7. Known failures

| Failure | Product | What happened | Source |
|---|---|---|---|
| Mode chosen at creation | Asana (2017–2019) | A project was a list or a board; staff: "At this time the list <> boards functionality is not possible." The thread ran for years; it was resolved by a new data model in which sections and columns are the same thing (staff statement reported in the forum) | <https://forum.asana.com/t/switching-from-boards-to-list-view-and-vice-versa/979> |
| Layout as a shared mode | Todoist | Switching the layout "will sync and change for everyone else" — exactly the owner's "no board beside my list" | <https://www.todoist.com/help/articles/use-the-board-layout-in-todoist-AiAVsyEI> |
| Two project kinds | Jira team-managed → company-managed | Moving loses custom field values unless exported and re-imported; Velocity and Burnup data "will be lost"; story points live in a different field | <https://support.atlassian.com/jira/kb/how-to-retain-field-data-such-as-fix-versions-repository-databitbucket-github-custom-fields-when-migrating-from-team-managed-project-to-company-managed-or-vice-versa/>, <https://community.atlassian.com/forums/Jira-questions/Why-can-t-Story-Points-be-mapped-when-migrating-from-a-Company/qaq-p/3206382> |
| Upgrade as conversion | Planner basic → premium | Downgrade "restores it to the point in time the basic plan was upgraded"; later edits are copied back by hand; recurring tasks existed only in basic plans. A 90-day limit is stated by a third party only: **unconfirmed** | <https://learn.microsoft.com/en-us/planner/plan-downgrade>, <https://learn.microsoft.com/en-us/planner/plan-conversion> |
| Removal destroys | Odoo | "Uninstalling apps also deletes their database records"; one uninstall may remove several apps | <https://www.odoo.com/documentation/18.0/applications/general/apps_modules.html> |
| Cascade | GitLab | Repository off takes Merge requests, CI/CD and Packages with it | <https://docs.gitlab.com/user/project/settings/> |
| Off is not off | Confluence | Disabling Blogs hides the section; people with the permission can still create posts by shortcut (community answer); "automations and apps can still access these features" (vendor) | <https://community.atlassian.com/forums/Confluence-questions/What-happens-to-blog-permissions-when-the-Blogs-feature-is/qaa-p/3221402>, <https://support.atlassian.com/confluence-cloud/docs/edit-features-for-a-space/> |
| Board bound to one field type | monday.com, Airtable | Kanban by status only (monday, community); one field per kanban and an "Uncategorized" stack that cannot be hidden (Airtable, community) | <https://community.monday.com/t/kanban-view-for-other-columns-other-than-a-status-column/36390>, <https://community.airtable.com/legacy-product-ideas-75/hide-uncategorised-column-in-kanban-view-if-no-uncategorised-records-41698> |
| Product-to-product move | Trello → Jira | Checklists become sub-tasks, archived cards import as Done; bug reports on lists not mapping to columns | <https://support.atlassian.com/jira-cloud-administration/docs/import-data-from-trello>, <https://jira.atlassian.com/browse/JRACLOUD-94153> |
| Template cannot come back | ClickUp | No apply-to-existing for Spaces; Folder template overrides | §5 |

---

## 8. Synthesis

### (a) Taxonomy

| Axis | Variants | Examples |
|---|---|---|
| How a second presentation arrives | **Mode** (one layout per container, shared) · **View** (many lenses, side by side) | Todoist, old Asana · Notion, Coda, GitHub Projects, Linear |
| What is switched | **Product/app** (instance-wide) · **Module/tool** (per space) · **Capability** (a field, a rule, estimates) | Odoo, Zoho · Basecamp, OpenProject, Plane · ClickApps, Linear, Fibery |
| How growth is offered | **Fixed path / project kind** · **Free combination** · **Presets over free combination** | Jira company- vs team-managed, Planner basic/premium · Basecamp, Redmine · Jira team-managed templates, Asana bundles |

The rejected draft sits in the first row's left column and the third row's left column at once.
The products people stay with moved to the right-hand columns — Asana by rebuilding its data model.

### (b) Design rules the well-regarded examples follow

1. **A view never changes the data's structure.** Grouping, filtering and layout belong to the
   view (Coda, Notion). The one tolerated exception adds a property and says so (Notion).
2. **A board takes its columns from what is already there** — sections first (Todoist, Asana),
   then any property (GitHub Projects, Planner) — with a column for "none".
3. **A toggle only adds or hides; it never converts or deletes** (Redmine, GitHub, Confluence).
4. **Off hides, remove deletes — two actions** (Slack's eye and bin; Basecamp removes only an empty
   tool).
5. **A dependency degrades gracefully** (Jira: sprints off → items to the backlog) or is satisfied
   automatically (Notion's status); it never forces a second module on the user as a precondition
   for something small.
6. **Announcements are their own tool**, not a state of a page (Basecamp, OpenProject, GitHub,
   Confluence — against SharePoint).
7. **A preset is a bundle, not a mode**: it sets initial switches (Jira templates) and may stay
   connected for updates (Asana bundles); it never locks.
8. **The offer is where the result appears**: "+" beside the tabs, "+" on the project page, one
   Customize panel.
9. **Start nearly empty** (Basecamp: no tools; Plane: two on).

### (c) Scopes

| Scope | Fits | Evidence |
|---|---|---|
| Person | Display options, own filters and ordering | Linear: personal unless set as default |
| View | Layout, grouping, visible fields, filter | Notion: "Each database view has its own settings" |
| List / database | Fields and structure: sections, status, assignees, files | Fibery field types; Asana sections |
| Space / project | Tools and modules; default and required views | Basecamp, Plane, OpenProject; ClickUp required views |
| Team | Process capabilities: cycles, estimates, triage | Linear |
| Workspace / instance | Availability, licensing, who may switch | OpenProject global module availability; ClickApps by owners and admins; Nextcloud groups |

Rule of thumb from the sources: the smaller the effect on other people, the lower the scope and the
fewer the rights needed. A lens is personal; a tool is the space's; availability is the
workspace's.

### (d) Requirements

1. A new space starts with one list and one note and nothing else switched on.
2. Every presentation of a list (board, calendar, timeline, table) is a view; any number can stand
   side by side; adding one changes no item.
3. A board over a plain list uses the list's sections as columns, with a column for items without
   one; dragging re-files the item.
4. A board can instead group by any suitable property (status, person, label, date bucket) once
   such a property exists; the choice belongs to the view.
5. If a view needs a property the list lacks (a date for the calendar), the product offers to add
   it in the same step and names what it adds.
6. Views have a personal state and a shared default; changing one's own lens never changes a
   colleague's.
7. Every tool of the suite can be switched on in a space on its own; no tool requires another
   *tool* to be visible.
8. Posts can be switched on in a space without pages, and pages without posts.
9. Where a capability truly needs another (sprints need an ordered backlog), the product enables
   the needed part itself, silently and minimally, or degrades — it never refuses with "enable X
   first".
10. Switching a tool or capability off hides it and keeps its data; switching it on again restores
    everything.
11. Deleting content is a separate, explicit action, never a side effect of a switch.
12. Switching off a capability others depend on states what will change before it happens and
    leaves items in a sensible place.
13. No switch converts a space or a list into another kind; there are no project kinds.
14. Capabilities are added where they will appear: "+" beside the views, "+" among the space's
    tools, one "Customize" panel per list or space.
15. A preset is a named bundle of switches, views and fields; after applying, everything it set can
    be changed individually.
16. A preset can be applied to an existing space; it only adds, never overrides or removes.
17. Small capabilities (estimates, WIP limits, multiple assignees) live at list or space scope and
    are off by default.
18. The workspace decides which tools are available at all and who may switch them; the space
    decides which are on.
19. A space shows only what is switched on: no empty menu entries, no disabled tabs.
20. Each space can show, in one place, what is on and where it differs from its preset.

### (e) Risks of full granularity, and countermeasures

| Risk | Evidence | Countermeasure |
|---|---|---|
| Overwhelm, poor discoverability | ClickUp reviews (§4) | Small default; one panel; progressive disclosure with an obvious second level (NN/g) |
| Settings sprawl | ClickApps at workspace and Space level, admins only | Few scopes with a fixed rule (§c); small capabilities offered in context, not in a settings tree |
| Inconsistent spaces | ClickUp's per-Space ClickApps; required views as the remedy | Presets that stay connected (Asana bundles); workspace-level required defaults; requirement 20 |
| Hidden dependencies | Tuleap's Summary service; GitLab cascades | Declare every dependency; resolve by auto-enable or degrade (Jira sprints) |
| "Off" that is not off | Confluence blogs | One meaning of off across UI, API and automation, or say where it differs |
| Destructive removal | Odoo | Requirements 10 and 11 |
| Templates that diverge or override | ClickUp folder templates | Additive, re-appliable presets |
| A view that quietly adds structure | Notion's auto-created status | Name the addition at the moment it happens (requirement 5) |

---

## 9. What the two rejected examples look like elsewhere

- "A board alongside my simple list": standard in Notion, Coda, GitHub Projects, Linear, Asana and
  Planner; impossible only where the layout is a property of the container (Todoist) or was a
  project kind (Asana before its data-model change).
- "Posts in a hub without pages": standard in Basecamp, OpenProject, Redmine, GitHub and
  Confluence; impossible only where news is a state of a page (SharePoint).

---

## 10. Unconfirmed

- Fibery presenting Workflow, Assignments, Comments, Files as togglable "extensions" (only field
  types per database were confirmed).
- Basecamp: what happens to a tool's content when it is toggled off; whether templates can be
  re-applied.
- OpenProject: dependencies between modules; data on deactivation; an explicit statement that News
  works without Wiki.
- Asana: the vendor help text that sections equal board columns (forum only; help pages returned no
  article body).
- ClickUp: the full ClickApp list, the scope of "Work in Progress Limits", details of required and
  default views (help centre refused automated reading).
- monday.com kanban limited to status columns; Airtable's "Uncategorized" stack (community only).
- Microsoft Lists creating a choice column for a board (third-party manual only).
- TickTick: whether sections become columns and whether kanban switches back to list.
- Things: absence of a native board view.
- Taiga: data on module deactivation.
- Jira: effect of disabling the backlog; templates differing only in initial features (community
  only).
- Planner: the 90-day downgrade window.
- Notion: whether template edits reach existing pages; teamspaces as module-free containers.
- monday.com templates; Coda packs; Height's model; Trello Power-Ups per board; GitLab's wiki
  switch.
- Slash commands and command palettes as an add-capability entry point.
