# Levels — the wording places, recounted

The places outside the archive that carry the old claim - "a task manager", "five levels", the
fixed three levels of an entry, "the to-do application" - recounted on `main` at `2bd6184fd`
(2026-11-26) in stage S0, with file and line. The concept's §8 counted 84 from the study of
2026-11-21; this recount finds 96 in the same areas, and more beside them (the last section). The
words each place takes are concept §8; stage S12 changes them, except where a place says another
stage. For the worker of S12 and its reviewer.

Why the count differs from 84: the study's list was not kept, so the recount cannot say which
place it left out. Three areas grew on their own: the AI prompts are 18 files, not 17
(`suggest-fields.v1`-`v4`, `classify.v1`-`v3` and `configure-workspace.v1`, `v2` each say it);
the website's product page carries four places, not one; the contract's "three event descriptions"
match no event description - the four schema descriptions that name the three levels are listed
instead.

## The concept's areas

| # | Place | What stands there | Change (concept §8) |
|---|---|---|---|
| 1 | GitHub repository description | "task manager" | the sentence; a repository setting the owner changes |
| 2 | GitHub topic `task-management` | the topic | topics `work-management`, `project-management`; the owner changes them |
| 3 | `README.md:3` | "**A task manager that is genuinely yours**" | the sentence |
| 4 | `README.md:7-8` | "the same five levels — **Hub → Collection → Task → Work Package → Activity**" | the model line |
| 5 | `README.md:65-66` | "four specialised level entities … new levels and fields are configuration" | true from S1; reworded to levels over shapes |
| 6 | `AGENTS.md:8` | "A task manager with five levels (Hub → … → Activity)" | the sentence |
| 7 | `docs/vision/vision.md:10-13` | "live in the same five levels — Hub → … → Activity" | the model line, the owner's file (decision O-8) |
| 8 | `docs/architecture/arc42.md:37-38` | "a self-hostable task manager with five hierarchy levels" | the sentence |
| 9 | `docs/architecture/arc42.md:51` | F-01 "Hub → collection → task → work package → activity" | places and a ladder |
| 10 | `docs/architecture/arc42.md:78` | Q-03 "new levels … without a break" | true; reworded to levels |
| 11 | `docs/architecture/arc42.md:193` | "a new level is configuration, not schema" | true from S1; reworded |
| 12 | `docs/architecture/arc42.md:631-637` | glossary: Hub, Collection, Task, Work package, Activity | level, ladder, shape, product, option, bundle, note |
| 13 | `docs/architecture/domain-model.md:30-32` (§1) | "a new level is not" configuration | S1 |
| 14 | `docs/architecture/domain-model.md:85-89` (§2) | "the levels are a closed set of three that no workspace configures" | S1 |
| 15 | `docs/architecture/domain-model.md:345-349` (§2) | "a new level would need" a change | S1 |
| 16 | `docs/architecture/domain-model.md:703` (§3.4) | `type`: `TASK` \| `WORK_PACKAGE` \| `ACTIVITY`, `parentId`: `TASK` → `null` | S1: `level`, `part_of_id` |
| 17 | `docs/architecture/user-experience.md:47` | UX-8 "the plain task manager stays whole" | "lists and notes stay whole" |
| 18 | `docs/design/voice-and-tone.md:72` | "could be about any of five levels" | "any level" |
| 19 | `docs/design/design-system.md:402` | Breadcrumb "*(five levels, …)*" (the concept read line 337) | the breadcrumb's collapse rule beyond five (S5) |
| 20 | `docs/usecases/workflow/UC-FLW-01-give-our-work-its-own-types.md:31` | check 1 "(task, work package, activity)" | rewritten in S0 |
| 21 | `docs/usecases/workflow/UC-FLW-01-give-our-work-its-own-types.md:51` | "Types sit on the existing five levels" | rewritten in S0; after it, lines 30-33 and 53-54 |
| 22 | `docs/usecases/timekeeping/UC-TIM-01-track-my-time-on-what-i-work-on.md:18` | "beside the task manager" | rewritten in S0 |
| 23 | `docs/adr/ADR-0006-generalized-workitem.md:8-14, 29` | the four levels; "a new level is" configuration | stays as history; superseded in part by ADR-0117 |
| 24 | `docs/adr/ADR-0027-monorepo-structure.md:14, 74` | "the to-do application" | stays as history |
| 25 | `docs/adr/ADR-0028-embedded-web-ui.md:9` | "the to-do application" | stays as history |
| 26 | `docs/adr/ADR-0030-svelte-frontend-framework.md:92` | "The to-do app" | stays as history |
| 27 | `docs/adr/ADR-0015-security-baseline.md:12` | "an ordinary to-do application" | stays as history |
| 28 | `apps/website/src/routes/+page.svelte:11` | title "task management, built like infrastructure" | the sentence |
| 29 | `apps/website/src/routes/+page.svelte:14` | description "a self-hostable task manager with five levels" | the sentence |
| 30 | `apps/website/src/routes/+page.svelte:23` | hero "in the same five levels" | "a list and a note, then what you need" |
| 31 | `apps/website/src/routes/+page.svelte:29` | `<Levels />` under the hero | the three ladders |
| 32 | `apps/website/src/routes/+page.svelte:43-44` | the figure *5* "levels, from an area of life down to a single tick" | another figure or none |
| 33 | `apps/website/src/routes/+page.svelte:77-80` | "Five levels, one shape"; "Hubtask gives you five" | rewritten around ladders |
| 34 | `apps/website/src/routes/+page.svelte:86` | card *Hub* | places and a ladder |
| 35 | `apps/website/src/routes/+page.svelte:95-99` | card *Collection*, "the level a board is drawn at" | places and a ladder |
| 36 | `apps/website/src/routes/+page.svelte:104` | card *Task* | the ladder's levels |
| 37 | `apps/website/src/routes/+page.svelte:114` | card *Work package* | the ladder's levels |
| 38 | `apps/website/src/routes/+page.svelte:123` | card *Activity* | the ladder's levels |
| 39 | `apps/website/src/routes/+page.svelte:135-138` | "a sixth level would be" configuration | true from S1; reworded |
| 40 | `apps/website/src/routes/+layout.svelte:87` | footer "Task management in five levels" | the sentence |
| 41 | `apps/website/src/lib/Levels.svelte:4, 9-18` | the five chips, `aria-label` "The five levels" | the three ladders |
| 42 | `apps/website/src/routes/product/+page.svelte:14` | description "Five levels with capability profiles" | the sentence |
| 43 | `apps/website/src/routes/product/+page.svelte:28, 36-39` | `<Levels />`; "What each level carries"; "The five levels are not five entities" | levels over shapes |
| 44 | `apps/website/src/routes/product/+page.svelte:52-53` | table columns *Work package*, *Activity* | the shapes |
| 45 | `apps/website/src/routes/product/+page.svelte:79-80` | "a sixth level, that is a profile entry" | own levels |
| 46 | `apps/webapp/package.json:6` | "The Hubtask to-do application in the browser" | "the web app" |
| 47 | `apps/webapp/README.md:3` | "The to-do application in the browser" | "the web app" |
| 48 | `apps/webapp/AGENTS.md:1` | "# apps/webapp — the to-do application" | "the web app" |
| 49 | `apps/webapp/src/main.ts:5` | "The entry point of the to-do application" | "the web app" |
| 50 | `presentation/webui/Embed.go:4` | "serves the built to-do application" | "the web app" |
| 51 | `api/openapi.yaml:10` | summary "Task management with Hub / Collection / Task / Work Package / Activity" | the sentence |
| 52 | `api/openapi.yaml:20941` | "entries - tasks, work packages and activities" | entries on any level |
| 53 | `api/openapi.yaml:33573` | "an entry's or a ticket's level (TASK, WORK_PACKAGE, ACTIVITY)" | the shape, and the level by its key |
| 54 | `api/openapi.yaml:42641` | "TASK, WORK_PACKAGE or ACTIVITY for an entry" | the shape |
| 55 | `api/openapi.yaml:43953-43954` | "ENTRY a task, work package or activity" | an entry on any level |
| 56 | `k8s/Chart.yaml:3` | "Task management with five levels" | the sentence |
| 57 | `.github/ISSUE_TEMPLATE/01-implementation-task.yml:59` | "area:webapp — the to-do application in the browser" | "the web app" |
| 58 | `.github/ISSUE_TEMPLATE/02-bug.yml:52` | the same | "the web app" |
| 59 | `.github/ISSUE_TEMPLATE/03-architecture-decision.yml:44` | the same | "the web app" |
| 60 | `infrastructure/ai/prompts/answer-question.v1.md:1` | "a task manager" | a new version saying what Hubtask is |
| 61 | `infrastructure/ai/prompts/classify.v1.md:15` | "a task manager" | as 60, the newest version only |
| 62 | `infrastructure/ai/prompts/classify.v2.md:17` | "a task manager" | as 61 |
| 63 | `infrastructure/ai/prompts/classify.v3.md:19` | "a task manager" | as 60 |
| 64 | `infrastructure/ai/prompts/configure-workspace.v1.md:6` | "a task manager" | as 61 |
| 65 | `infrastructure/ai/prompts/configure-workspace.v2.md:6` | "a task manager" | as 60 |
| 66 | `infrastructure/ai/prompts/draft-rule.v1.md:1` | "a task manager" | as 60 |
| 67 | `infrastructure/ai/prompts/generate-template.v1.md:1` | "a task manager" | as 60 |
| 68 | `infrastructure/ai/prompts/make-entries.v1.md:1` | "a task manager" | as 60 |
| 69 | `infrastructure/ai/prompts/suggest-fields.v1.md:1` | "a task manager" | as 61 |
| 70 | `infrastructure/ai/prompts/suggest-fields.v2.md:1` | "a task manager" | as 61 |
| 71 | `infrastructure/ai/prompts/suggest-fields.v3.md:1` | "a task manager" | as 61 |
| 72 | `infrastructure/ai/prompts/suggest-fields.v4.md:1, 4` | "a task manager", twice | as 60 |
| 73 | `infrastructure/ai/prompts/suggest-item-fields.v1.md:1` | "a task manager" | as 60 |
| 74 | `infrastructure/ai/prompts/summarize-collection.v1.md:3` | "a task manager" | as 60 |
| 75 | `infrastructure/ai/prompts/summarize-thread.v1.md:3` | "a task manager" | as 60 |
| 76 | `infrastructure/ai/prompts/weekly-review.v1.md:9` | "a task manager" | as 60 |
| 77 | `infrastructure/ai/prompts/write-query.v1.md:1` | "a task manager" | as 60 |

The prompts: twelve prompts are in use at their newest version; a new version is written for each
of those (60, 63, 65-68, 72-77). The older versions (61, 62, 64, 69-71) stay as they are, as the
house rule for prompts keeps every version.

**The locales** (`locales/en.json`, `locales/de.json`, each key in both): 18 keys hold 20 selects
over `TASK {…} WORK_PACKAGE {…} ACTIVITY {…}` - `items.parent_type_invalid` and
`templates.node_not_permitted` two each -, and one key names the three in prose. Each takes the
level's own name (`specification/clients.md` §4).

| # | Key | en | de |
|---|---|---|---|
| 78 | `items.capability_not_supported` | 733 | 1533 |
| 79 | `items.capability_hidden` | 734 | 1534 |
| 80 | `items.level_hidden` | 737 | 1537 |
| 81 | `items.parent_item_required` | 757 | 1557 |
| 82 | `items.type_unsupported` | 758 | 1558 |
| 83 | `items.parent_type_invalid` | 759 | 1559 |
| 84 | `items.depth_exceeded` | 760 | 1560 |
| 85 | `fields.applies_to_unsupported` | 832 | 1632 |
| 86 | `fields.not_for_this_type` | 844 | 1644 |
| 87 | `templates.node_not_permitted` | 2213 | 1168 |
| 88 | `templates.root_not_permitted` | 2214 | 1169 |
| 89 | `app.entry_types.level` | 2915 | 2913 |
| 90 | `app.entry_types.level_heading` | 2916 | 2914 |
| 91 | `app.entries.add_typed` | 3594 | 3577 |
| 92 | `app.entries.add_typed_inside` | 3595 | 3578 |
| 93 | `app.labels.unsupported` | 3672 | 3655 |
| 94 | `app.item.type_name` | 9485 | 9485 |
| 95 | `app.palette.new_in` | 10575 | 10575 |
| 96 | `entry_types.level_unknown` (prose) | 953 | 1753 |

`items.type_unknown` (`en.json:738`) names the shape keys of
`type`, which stays the shape, and keeps its words.

## Found beside the concept's list

Places the concept's areas did not name, which carry the same claim:

| Place | What stands there | Stage |
|---|---|---|
| `docs/architecture/arc42.md:88` | quality scenario "A sixth level or a new field type" | S12 |
| `docs/architecture/arc42.md:567` | QS-01 "A sixth level "milestone" above task", which concept §4.5 says is not a level | S12 |
| `apps/website/src/site.css:16, 672` | comments "the five levels" | S12 |
| `packages/design-system/src/Breadcrumb.svelte:4` | "Where you are in the five levels" | S5 |
| `packages/design-system/src/Breadcrumb.stories.ts:15-17` | story "All five levels" | S5 |
| `packages/design-system/src/_BreadcrumbDemo.svelte:10` | "The five levels of domain-model.md §3.4" | S5 |
| `packages/design-system/src/MultiSelect.stories.ts:101` | "Five levels at `size="sm"`" | S5 |
| `packages/design-system/test/structure.test.js:21` | test "the five levels collapse to hub, parent and current" | S5 |
| `locales/en.json:7167` | `app.retention.kind.COMPLETED_ITEM` "Completed tasks, work packages and activities" | S12 |
| `docs/backlog/suite/configuration/model.md:33` | "a kind of entry on one of the five levels" | S12 |

Not counted: "five levels" of the query language's nesting (`api/openapi.yaml:26720`,
`QueryItems.go:401`, `SearchItems.go:471`, `ADR-0026:82`), of an event chain
(`Envelope.go:14`) and of an approval (`UC-SVC-08` check 1), which are other bounds; the research
files and the suite's decisions, which quote the old claim as history.
