# The base product, Workflows and Planning as they stand — inventory, 2026-11-23

Read in the code and the documents at `origin/main` `3ad30f7a9`. The other products are in
[`inventory-suite-2026-11.md`](./inventory-suite-2026-11.md).

## 1. The module switch today

* **Ten keys** (`Module.go:25-36`), each the setting `module.<key>`, a flag, **off by default**, at
  installation, plan, workspace and hub, lockable; writers `admin:instance` above the workspace,
  `STRUCTURE` at the workspace and the hub (`Module.go:75-91`). A plan that does not offer a module
  locks it off (`Decisions.go:12-21`).
* **On at the workspace means allowed, and the default for hubs made afterwards** (ADR-0109,
  UC-INS-21 check 3). A hub only narrows; its switch is locked with the reason where the workspace
  has the module off (`Module.go:85-89`; `user-experience.md:248-250`).
* **Switching on at the workspace changes no existing hub** except those ticked in *Switch on in
  which existing hubs?* — the hubs the person may shape among the first 200 not archived, none
  ticked (UC-INS-21 check 13; `MaxChosenHubs`, `Module.go:195`). On every flip of the workspace's
  value each hub's previous state is written as its own value, so off-then-on gives each hub back
  its state (`setting/Modules.go:373-405`).
* **Needs:** Service desk → Workflows, Posts → Knowledge (`Module.go:102-110`); switching on brings
  the needed one, switching it off is refused with `module.needed` (`Modules.go:540-560`).
* **Off** hides and deletes nothing; every door refuses with `module.off` through `ModuleGate`
  (`Module.go:181-191`, `Modules.go:773`). Workflows off where a workflow runs asks *convert to
  columns* or *only pause* first (UC-INS-21 check 14).
* **Not per collection:** `module.hub_only` (`Modules.go:116-131`). **Not partial:** UC-INS-21,
  *Where it ends*.
* **Sync:** one `setting` change record for the workspace, one per hub. Goals alone narrows the
  device copy (`Module.go:97`).
* **Templates:** `module_hub_ids` on the workspace's apply switches the module on in the named hubs
  too, at most 200 (`config/UseCases.go:494-524`).
* **Screens:** *Administration → Modules* (`/administration/modules`, `navigation.ts:289`); in a
  hub's settings the same switches as the section *Products* (`PlaceSettingsView.svelte:216`); the
  installation at `/instance/settings/module`. Hub creation is the page `/hubs/new` (ADR-0111).

## 2. The use cases — 112, of which 97 base, 6 Workflows, 9 Planning

| Cluster | Use cases | Count |
|---|---|---|
| Structure and presets | WRK-01, 23, 24, 30, 39 | 5 |
| Capture and inbox | WRK-02, 26, 35; JUM-01 … 12 (09 retired) | 15 |
| Entries, breakdown, completion | WRK-03, 04, 06, 07, 08, 25, 28 | 7 |
| Boards and flow | WRK-05, 31 | 2 |
| Fields, labels, figures | WRK-09, 12, 29, 33 | 4 |
| People, roles, sharing | WRK-10, 11, 19, 21, 22 | 5 |
| Dates, reminders, recurrence | WRK-13, 14, 15 | 3 |
| Routine templates | WRK-16 | 1 |
| Views, search, navigation, shell | WRK-17, 18, 20, 27, 32, 34, 36–38, 40–46 | 16 |
| Automation | AUT-01 … 10 | 10 |
| Notifications | NOT-01 … 06 | 6 |
| AI | AI-01 … 09 | 9 |
| Import | IMP-01 … 07 | 7 |
| Offline and install | SYN-01 … 07 | 7 |
| **Workflows** | types and forms FLW-01; workflows FLW-02, 05; steps FLW-03, 04, 06 | 6 |
| **Planning** | PLN-01 … 09 | 9 |

* **PLN-01, dependencies, is base in code:** the link operations sit in `service/work` without a
  gate (`navigation.ts:292`); its check 6 draws dependencies on the timeline with or without the
  module. PLN-02 check 7: without the module, a light timeline from the entries' own dates. Every
  other planning operation is gated through one `descriptor` (`planning/Planner.go:420-421`).
* **Workflows** gates entry types, forms, workflows, steps, `DropItemOnColumn` and the
  `STEP_TAKEN` trigger (`DropItemOnColumn.go:151`, `Rule.go:129-133`); a board without a workflow
  moves through `PATCH bucket_id`, which is base. FLW-01 check 8: no type without the module;
  FLW-02 check 9: hub-own workflows, none per collection.
* WRK-34 check 8: product bands on Today only where on. WRK-36 check 17: a base hub shows
  *Overview* and *Collections* only.

## 3. Configuration

* **Structure:** nine settings — levels, fields, views, counts, completion, capture, celebration,
  automation, entry types (`StructureSettings.go:19-38`) — at installation, workspace, hub,
  collection, writer `STRUCTURE`.
* **Presets** (`Presets.go:117-178`): *List* (one level, few fields plus amount, list only),
  *Tasks* (task and activity, due figure), *Project* (three levels, every capability, roll-up,
  list, board, timeline), *Flow* (board first, flow figure, two automation behaviours). Saved
  presets with origins Hubtask, installation, workspace, own; at most 100 workspace and 50 own
  (`Presets.go:50-67`). Without a preset: every level, every capability but the opt-in ones,
  views list (collapsed and expanded), board, timeline (`StructureSettings.go:545-568`).
* **Value sets:** views LIST_COLLAPSED, LIST_EXPANDED, KANBAN, TIMELINE, CALENDAR; figures OPEN,
  FIELD_SUM, DUE, RHYTHM, PROGRESS, FLOW, NONE; capture LINES, AMOUNT, DATE, PERSON, LABEL;
  automation REQUIRED_BEYOND_FIRST_COLUMN, NEW_INTO_FIRST_COLUMN; completion MANUAL, ROLLUP.
* **Fifteen capabilities** (`CapabilityProfile.go:29-47`), AMOUNT the only opt-in one.
* **Scopes, all base:** custom fields workspace, hub, collection (21 kinds, `CustomField.go`);
  saved views workspace, hub, collection, person; rules workspace, hub, collection, person (seven
  triggers); automatic assignment collection, hub (five strategies); labels and columns collection;
  sprints collection; releases hub. Planning's one setting: `planning.time_tolerance_days`
  (workspace, hub, collection).
* **Shipped templates** (families from `hubGallery.ts:16-29`; W Workflows, P Planning):
  personal — household, shopping, habits, travel (W); teams — kanban_team, bug_tracking,
  content_calendar, event_planning (W), scrum_team (W, P, Knowledge, Posts), team_wiki (W,
  Knowledge, Posts), time_standard, time_consulting (Time); projects — classic_project,
  hybrid_project (W, P, Knowledge, Posts), client_project (W, P, Time); programmes — portfolio, okr
  (W, Goals), scaled_agile (W, P), three goals templates (Goals); service — itil_service_desk (W,
  Desk, Knowledge, Posts), internal_it, facility_requests, hr_requests, customer_support (W, Desk);
  processes — approvals, procurement (W, Desk), onboarding, capa, risk_controls,
  records_of_processing (W); registers — it_asset_register, risk_register, contact_register,
  vendor_contracts (W), configuration_items (W, Assets). 36 of 37 switch Workflows on.

## 4. The web app with no module on

* **Sidebar:** Today, Search, Capture, Inbox; *Approvals* only with the desk; the products band
  empty; the foot Administration, Archive, Trash.
* **Hub level:** *Overview* and *Collections*; no tools, no *Contents*, no posts
  (`placeViews.ts:138-146`).
* **Create:** entry and collection (`create/kinds.ts:47-58`).
* **A collection's view bar:** list; board where KANBAN is offered; timeline where TIMELINE is
  offered; saved views (`placeViews.ts:91-114`).
* **Entry panel:** description, parts, links, files, conversation; the rail's fields by capability;
  approvals, time, goals and affected objects only with their modules (`ItemView.svelte`).
* **Settings sections:** a hub's general, products, template, types, workflow, views, rules, code,
  chat, people (calendars with the desk); a collection's general, template, types, fields, labels,
  templates, workflow, views, rules, policies, people (`placeSections.ts:32-35`).
* **Today:** overdue and due today always; reply, time, approvals and the product bands with their
  modules (`today.ts:137-145, 280-300`).
