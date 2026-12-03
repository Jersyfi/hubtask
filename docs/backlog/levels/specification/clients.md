# Levels — the clients

Every web app screen, component and store the concept changes, mapped to the scene of
[`../mockups.html`](../mockups.html) that is its specification and to the use case checks it
proves; the design-system components and their stories; the translation keys; the sync engine's
replica; the walks; and the comparison the reviewer runs per screen. For the workers of stages S5
to S10 ([`build.md`](./build.md)). Read at `8212b2061` (2026-11-25). Before a file under
`apps/webapp/`, `apps/webapp/e2e/`, `packages/design-system/` or `packages/sync-engine/` changes,
that directory's `AGENTS.md` is read.

The mockups are the specification of every visual detail (the owner's standing word): the reviewer
puts the running screen beside its scene, at desktop width and at 390×844, with full and with empty
content, and names every difference as a finding.

## 1. Screens by scene

| Scene | Anchor | Screen and file | Change | Checks |
|---|---|---|---|---|
| 01 The model | `#s1` | website only (`apps/website/src/routes/+page.svelte`, `Levels.svelte`) | stage S12 | — |
| 02 Before and after | `#s2` | the inventory's captures on `main` | stage S0 | — |
| 03 The level editor | `#s3` | new `apps/webapp/src/views/LevelsView.svelte` at *Administration → How we work → Levels*, a row of the group *How we work* beside *Entry types* and *Workflows* (`lib/navigation.ts:280-297`); a hub's own levels in `PlaceSettingsView.svelte`; route `levels` in `lib/frame/moduleroute.ts` → `WORKFLOWS` + option `own_levels` | the rank list with shape markers, names, translations, icon, children, standalone, nests, board; insert above, between, below; a system level moves within its shape; the rank preview (`previewLevelChange`); not offered where *Own levels* is not in use. **Under the release gate** (an existing installation before the following release): a section message at the top of the page — title *Own levels arrive with the next update*, one line that the three levels Hubtask ships and the presets work now, no link that leads nowhere — and *Add level* disabled with the reason as visible text beside it, never a tooltip; the list of the system levels stays readable | WRK-47/2, 3, 9, 15, 16 |
| 04 A hub's ladder, *Take the level Story out* | `#s4` | `lib/workspace/StructurePanel.svelte`, `structureDraft.ts`, `NarrowingDialog.svelte` in `PlaceSettingsView.svelte` and a collection's *Customise* | the ladder from a preset, a template or the workspace's levels; a name per place; the preview dialog per removed level *Hide* / *Move to <level>* with counts, using `MoveCheck`; the board level change preview (leaving, entering), and while `board_placing` is true a message on the board that the new level's entries are being placed, the unplaced ones in *Without column*; the refusal `structure.ladder_required` shown as an inline message in the panel where an old write meets a ladder with levels of the workspace's own | WRK-47/5, 6, 9, 13 |
| 05 Board by epic | `#s5` | `lib/entries/Board.svelte`, `ViewPanel.svelte` | lanes by parent; the group head is the parent (type icon, title, status, progress) and opens it; *Without Epic* last; *Not available* before it; a drop writes (`dropItemOnGroup`; today it only ranks, `Board.svelte:720-731`) | WRK-49/2, 4; WRK-50/3 |
| 06 Backlog by epic, the tree | `#s6` | `lib/entries/EntryList.svelte` (`rootTypes` at 423-429), `listview.ts`, `listRows.ts` | a list of one level grouped by parent; the tree keeps ancestors (`with_ancestors`) and can be grouped at the same time | WRK-49/1, 2, 3 |
| 07 Sub-tasks by epic | `#s6c` | `EntryList.svelte`, `ViewPanel.svelte` | `ancestor.<level>` grouping | WRK-49/2 |
| 08 Sprint backlog by parent | `#s6d` | `views/BacklogView.svelte`, `lib/workspace/placeViews.ts` (`backlog`) | the board's level grouped by parent | WRK-49/6 |
| 09 Epics as a board | `#s6e` | `Board.svelte` | a board of a non-board level grouped by status, no columns of its own | WRK-49/1 |
| 10 An entry opened | `#s7` | `views/ItemView.svelte`, `lib/entries/DetailRow.svelte`, `MoveDialog.svelte`, `LinksSection.svelte` | the field *Parent* (tree parent or parent in another place, one field; `ParentChip` *Not available* where the reader may not read it — no link, no id); the level chip, *Change level* — offline disabled, its reason beside it as text in the words of the existing offline notices (`app.nav.move_offline`, `locales/en.json:2736`): "Changing a level needs a connection" —, the children as a checklist with a count, *Write a note about this entry* | WRK-47/11; WRK-48/1, 2, 4, 5; WRK-49/4; DOC-19/6 |
| 11 Portfolio | `#s8` | `views/PortfolioView.svelte`, a list of initiatives with progress | parts with their place; progress per reader | WRK-48/3 |
| 12 Classic project tree | `#s9` | `EntryList.svelte` tree with numbers; `TaskRow` to depth 12 | nesting levels; numbering | WRK-47/4, 8 |
| 13 The start | `#s10` | `views/ContainerView.svelte`, `lib/create/kinds.ts` (`page` behind `on('KNOWLEDGE')` at 46-58) | *Note* beside *Entry* without the Wiki; the seed's note | DOC-19/1; WRK-50/1 |
| 14 Base and products | `#s10b` | website and help | stage S12 | — |
| 15 A board beside the plain list | `#s10c` | `lib/workspace/placeViews.ts:89-115` (`collectionViews`), the view bar's ＋ (`ViewBar`) | every layout offered on every collection; *For me* (`PRIVATE`) or *For everyone* (`SCOPE`, needs the right to shape); a board without columns opens grouped by *Open / Done*; grouped by due date, *This week* ends on the week's last working day by the hub's own calendar where it has one, else by the workspace's working hours, and the group says which | WRK-50/2, 3, 11 |
| 16 Columns are the list's structure | `#s10d` | the board's panel and *Customise*; `BoardLevelDialog.svelte`, `boardlevel.ts` | *Give this list columns* (`addColumns`) and *Remove columns* (`removeColumns`); the list and every view stay | WRK-50/4 |
| 17 Posts without the Wiki; the ＋ Add sheet | `#s10e` | `views/PostsView.svelte`, `PostView.svelte`; `lib/navigation.ts` `posts` row; a sheet (`Sheet`, `ProductCard`, `SearchField`) opened from the last row of the hub's level in the sidebar | no Knowledge requirement; the sheet lists the products not yet in use, *Add* an explicit button, *Also adds Workflows* on the Service desk, Lists and Notes not listed; *Most used* is Hubtask's fixed order — Posts, Whiteboards, Planning, those not in use and allowed — written in the client, not measured; after adding, the product's card *Find it here*, *Start with…* | WRK-50/5, 6, 18 |
| 18 Settings → Products, *Hide Sprints?* | `#s10f` | `lib/workspace/ModuleSwitches.svelte` → *Started from: <template>* read from the hub's applied-template record (`config_hub_template_use`) and its changes since from the three-way comparison; products as cards with *On in this hub*, options as switches, lozenge *Standard set* or *n changes*, *Back to the standard set*; an option not allowed greyed with its reason beside it; Lists and Notes as cards without a switch, lozenge *Always on*, first; each product's line *Core: …* above its options, without a switch; the confirm *Hide <option>* says nothing is deleted | WRK-50/6, 8, 11, 18 |
| 19 The catalogue | `#s10g` | no screen of its own: the picture of concept §7.5 that scenes 17, 18 and 20 draw from — Lists and Notes *Always on*, the band *Every object can* (an entry, a note, a post, a board, an object, a goal, a dashboard, a sprint, a time record), per product its core line and options | the cards of scenes 17, 18 and 20 carry the same names, cores and options | WRK-50/6, 18 |
| 20 Administration → Products | `#s10h` | `views/ModulesView.svelte` becomes *Products* | a card per product with *Allowed*, the number of hubs using it (`ModuleState.hubs_using`), a lock lozenge with its reason as text; *Options* unfolds: each option with its own *Allowed* switch acting at once; under the heading *Standard set for new hubs* the allowed options as checkboxes (`CheckboxGroup`) with their own *Save* (`SaveBar`, `setModuleStandardSet`); Lists and Notes first, as cards with the lozenge *Always on* and no switch; each product's line *Core: …*; the beside-panel ＋ Add lists no base product | WRK-50/9, 10, 18 |
| 21 A bundle on an existing hub | `#s10i` | a bundle sheet from the template gallery | the list of what it adds, *Existing tasks become: Story*, add only what is missing; afterwards *Settings → Products* names the bundle per product | WRK-50/12 |
| 22 A collection's *Customise* | `#s10j` | new `lib/workspace/CustomisePanel.svelte`: *Fields*, *Levels*, *Columns*, *Views*, *From this hub's products* | the hub's collection-marked options as switches; a dependency is an inline message before the switch acts (*Sprints also adds Estimates*); the row *Workflow* names the scheme in force, and stopping it shows the way back to columns first; leaving out *Types and forms* says types stay, marked hidden | WRK-50/7, 16 |
| 23 A note grows | `#s12` | `views/NotesView.svelte`, `PagesView.svelte`, `lib/pages/PageEditor.svelte` (line to entry at 198-206) | *Make an entry from this note*; *Add a page below — adds the Wiki* only for a person who may shape the hub; versions in a hub without the Wiki; *Move to another hub* with its pre-check, *Copy* and *Export* among the note's actions without the Wiki; the Wiki's *Comments* | DOC-19/2, 3, 4, 5, 6; WRK-50/18 |
| 24 Templates | `#s13` | template gallery (`TemplateCard`), `views/TemplatesView.svelte` | the reworked templates with their ladders, views and products; before the release gate opens, each reworked template's previous version with *The new version arrives with the next update* beside its name (`update_waiting`) | WRK-49/8; WRK-50/14 |
| 25 What Hubtask says | `#s14` | website home | stage S12 | — |

Screens without a scene, mapped to a rule:

| Screen | Rule | Checks |
|---|---|---|
| *My notes* (`NotesView.svelte`) where private hubs are not allowed: not offered, nothing fails | concept §7.3 | DOC-19/2 |
| a note offline: read, not written, says so (`apps/webapp/src/lib/data/replica.ts:564-600`) | O-10 | DOC-19/7 |
| a refusal naming a level: the client resolves `level`, `parent_level`, `child_level` keys to names (contract F-1) | P-12 | WRK-47/4, 7 |
| the history line and the CSV export name the level | concept §5 | WRK-47/7 |
| a rolled-up column over more than 10 000 entries below says the figure counts the first 10 000 (`rollup_truncated`) | concept §4.4 | WRK-49/7 |
| a person who may not shape: no ＋ Add, no switch, no *For everyone*, no *Customise*, nothing greyed | P-05 | WRK-50/11 |
| approvals in a hub without the desk (`ApprovalsView.svelte`) | §7.5 move | WRK-50/15 |
| dashboards under Insight (`DashboardView.svelte`; route `hub-goals-dashboards`) | §7.5 move | WRK-50/15 |
| *More in Hubtask* on Today (`TodayView.svelte`), only to a person who may shape | concept §7.8 | — (rule) |
| the search answering "sprints" with *Add Planning with Sprints to …* | concept §7.8 | — (rule) |
| the tour (`lib/tour.ts:49-99`): the level step only where levels exist | concept §7.8 | — (inventory) |
| copy and move to another hub of a board (`WhiteboardsView.svelte`); copy of an object (`CiView.svelte`) and a goal (`GoalView.svelte`); export of objects (`CmdbView.svelte`) | base functions | — (rule) |

## 2. Stores, navigation and other files

| File | Change |
|---|---|
| `lib/navigation.ts` | the `pages` row (`module: 'KNOWLEDGE'`, line 188) becomes *Notes*, always; Wiki tools by option; an `INSIGHT` row (dashboards leave `goals`); the admin row `modules` becomes *Products*; `entry-types` stays `WORKFLOWS` (line 290 changes to the option `types_forms`); a row `levels` under *How we work* with `WORKFLOWS` + `own_levels` |
| `lib/frame/moduleroute.ts` (line 25) | `approvals: 'SERVICE_DESK'` → `WORKFLOWS` + option; `notes: 'KNOWLEDGE'` → none; `hub-goals-dashboards` → `INSIGHT`; `levels` → `WORKFLOWS` + option; `routeOff` learns options |
| `lib/create/kinds.ts` | `page` → `note`, always where the person may write in the hub; `dashboard` under `INSIGHT` |
| `lib/data/capability.ts`, `capability.svelte.ts` | `rootTypes()` → the ladder's standalone levels; `childTypes` → the ladder's `children` |
| `lib/data/levels.ts` (`app.level.*`, one decision point at 1-27) | names from `Level` rows and the ladder's per-place name; translations by the person's language; a key without a row falls back to the system word |
| `lib/data/entrytypes.ts` | type ↔ `level_key` |
| `lib/data/modules.ts`, `modules.svelte.ts`, `modulereads.svelte.ts` | the option states; `optionOn(module, option, collectionId?)` |
| `lib/data/items.svelte.ts:60-122` | loads a level instead of roots; `progress`, `part_of` by `expand` |
| `lib/entries/TemplatesSection.svelte`, `TemplateEditor.svelte`, `CaptureDialog.svelte` | the `rootTypes()` callers |
| `lib/workspace/ModuleOnQuestion.svelte`, `workflowsoff.ts` | the needs and the *Hide* question for options |
| the 58 files containing `'TASK'` (grep at `8212b2061`) | each reviewed in the S0 inventory and listed there with its change |

## 3. Design-system components (`packages/design-system/src`)

Reused as they are: `Switch`, `Card`, `ProductBand`, `ProductTile`, `MultiSelect`, `EmptyState`,
`Sheet`, `ProgressBar`, `MoveCheck`, `CheckboxGroup`, `SaveBar`, `ViewBar`, `BucketColumn`,
`SettingRow`, `InsertList`, `TemplateCard`, `SearchField`. `ProductTile` stays a product's mark
and nothing else; the card around it is the new `ProductCard`. Every value comes from
`packages/design-system/tokens/tokens.json` (rule 15). Each new or changed component has its
`.stories.ts` beside it with the states the table names, full and empty, light and dark, at 390 px.

| Component | New or changed | What it shows | Story states |
|---|---|---|---|
| `LevelChip` | new | the level's icon and name; a hidden mark | system level, own level, hidden, long name |
| `ParentChip` | new | the parent's title and place; *Not available* with neither link nor id; trashed; hidden | tree parent, parent in another place, not available, trashed |
| `GroupHead` | new | the parent as a group's head: type icon, title, status, `ProgressBar`, opens it; *Without <level>*; *Not available* | with progress, 0 of 0, without, not available |
| `OptionRow` | new | a switch, its name and one line, the reason beside it as text (never a tooltip), greyed with the reason where not allowed, the tag of the level that locked it; a need on the name's line and the column's word after the switch | on, off, locked on, locked off, not allowed, allowed in a table |
| `LadderEditor` | new | ordered rungs with shape markers; children, standalone, nests, board per rung; insert above, between, below | 1 rung, 4 rungs, 8 rungs, a refusal |
| `TaskRow` | changed | depth to 12 with an indent cap and numbering | 12 levels, numbered |
| `Breadcrumb` | changed | the collapse rule beyond five (`docs/design/design-system.md` §4 Wave 2, `Breadcrumb`) | 3, 6, 12 crumbs, with marks |
| `WorkItemCard` | changed | the parent chip, the children's count and bar | with parent, with children, both, neither |
| `ProductCard` | new | the product's `ProductTile`, its name and one line, *Add* as an explicit button, an *Also adds …* tag, a status tag; the feet of the settings pages; a product the plan locks | plain, with need, added, administration feet, back to the standard set, locked by the plan |
| `StateLozenge` | changed | the round form of a group's head and the tag of a setting's mark (§4 Wave 7) | round, tag |

`docs/design/design-system.md` gains each new component with its rule, in the stage that builds it
(S5).

## 4. Translation keys (`locales/en.json`, `locales/de.json`)

Both files hold 16 661 keys today; they are grouped, not sorted (`known-traps.md`, Clients): a key
is inserted by hand into its group. Counts use the plural form. Every key exists in both languages
in the same commit; `make locales` checks completeness and `make gate-architecture` the files.

| Group | Keys |
|---|---|
| Problem codes | the 58 new codes of [`contract.md`](./contract.md) §14 (53 refusals, 5 consequences of a move preview), with the texts given there; the eleven kept codes whose message changes, and `module.needed` |
| `app.level.*` (10 keys today, `lib/data/levels.ts`) | add `app.level.nests`, `app.level.standalone`, `app.level.shape_task`, `app.level.shape_work_package`, `app.level.shape_activity`, `app.level.parent_elsewhere`, `app.level.not_available`, `app.level.hidden`, `app.level.change`, `app.level.change_offline` |
| `app.levels.*` (the editor) | `title`, `intro`, `add`, `insert_above`, `insert_below`, `key`, `name`, `plural_name`, `translations`, `icon`, `shape`, `shape_task_about`, `shape_work_package_about`, `shape_activity_about`, `children`, `standalone`, `nests`, `board`, `rank`, `move_within_shape`, `archive`, `archived`, `delete`, `preview_parents_broken`, `preview_ladders_broken`, `system`, `own`, `hub_own`, `empty`, `not_offered`, `gate_title` ("Own levels arrive with the next update"), `gate_body`, `gate_add_reason` |
| `app.structure.ladder.*` | `title`, `from_preset`, `from_template`, `from_levels`, `name_here`, `children`, `standalone`, `nests`, `board`, `remove_title`, `remove_reach` (plural: entries and children), `hide`, `move_to`, `move_refused`, `put_back`, `board_change_title`, `board_leaving`, `board_entering`, `becomes` ("Existing {from} become: {to}") |
| `app.view.*`, `app.viewcfg.*` | `show_level` ("Show: {level}"), `show_tree`, `group_parent`, `group_ancestor`, `group_labels`, `group_due`, `due_overdue`, `due_today`, `due_this_week`, `due_later`, `due_none`, `no_label`, `without_level` ("Without {level}"), `not_available`, `open`, `done`, `for_me`, `for_everyone`, `drop_refused_overdue`, `drop_refused_later`, `drop_refused_unavailable`, `drop_refused_field`, `columns_give`, `columns_remove`, `rollup_sum`, `rollup_earliest`, `rollup_latest`, `rollup_truncated`, `without_column`, `board_placing`, `due_this_week_hub`, `due_this_week_workspace`, `progress` ("{done} of {total}") |
| `app.products.*` (rename of `app.modules.*`, 85 keys, which stay as aliases until the stage that removes their last reader removes them) | per product `app.products.<module>.name`, `.about`, `.adds_to_sidebar` for the eleven products and `lists`, `notes`; and `title`, `allowed`, `on_here`, `always_on`, `hubs_using` (plural), `locked_by`, `options`, `standard_set_heading`, `standard_set_save`, `standard_set`, `changes` (plural), `back_to_standard`, `hide_option` ("Hide {option}"), `hide_nothing_deleted`, `also_adds` ("Also adds {product}"), `add`, `add_sheet_title`, `add_search`, `find_it_here`, `start_with`, `bundle_from`, `not_allowed_reason`, `most_used`, `started_from`, `changes_since` |
| `app.options.*` | per option of [`application.md`](./application.md) §3.1: `app.options.<module>.<option>.name` and `.about` (29 options) |
| `app.notes.*` | `note`, `new_note`, `my_notes`, `make_entry`, `write_note_about`, `add_page_below` ("Add a page below — adds the Wiki"), `file_as_note`, `offline_read_only`, `seed_title`, `seed_body`, `move_to_hub`, `move_preview_title` |
| `app.bundles.*` | `title`, `adds`, `adds_nothing`, `kept`, `relevel`, `apply`, `from` |
| `app.templates.*` | `update_waiting` ("The new version arrives with the next update") |
| `app.copy.*`, `app.export.*` | `copy_board`, `copy_object`, `copy_goal`, `export_objects` |
| The selects over `TASK {…}` | rewritten to take `{level}`: `items.capability_not_supported`, `items.capability_hidden`, `items.level_hidden`, `items.parent_item_required`, `items.type_unsupported`, `items.parent_type_invalid`, `items.depth_exceeded`, `fields.applies_to_unsupported`, `fields.not_for_this_type`, `templates.node_not_permitted`, `templates.root_not_permitted`, `app.entry_types.level`, `app.entry_types.level_heading`, `app.entries.add_typed`, `app.entries.add_typed_inside`, `app.labels.unsupported`, `app.item.type_name`, `app.palette.new_in`, and `entry_types.level_unknown`; recounted in S0: 18 keys hold 20 selects over the three shapes per language (`items.parent_type_invalid` and `templates.node_not_permitted` hold two each), and `entry_types.level_unknown` names the three in prose — 19 keys; `items.type_unknown` names the shape keys `TASK, WORK_PACKAGE or ACTIVITY` of `type`, which stays the shape, and keeps its words |

## 5. The sync engine and the replica

Each step lands in the stage that draws it ([`build.md`](./build.md) §2): the types in S5, the
levels in S6, the parent and progress in S8, the options in S9, the notes in S10. The one line
`case 'level':` in `live.ts` lands in S1 with the server's walk kind.

| Place | Change |
|---|---|
| `packages/sync-engine/src/schema.ts` | `WorkItem.level?: string`, `WorkItem.part_of_id?: string` (present only where the account may read the parent; otherwise `part_of: {available: false}`); a `Level` record type with `rank_key`; `StructureSettings.ladder[]`; the `setting` record's `options` and `collection_id` |
| `packages/sync-engine/src/schema.ts:74` `VocabularyEntity` | `level` is **not** added: levels are written online only (decided) |
| `packages/sync-engine/src/replica.ts:50-110` `collectionOf` | `level` → `levels`; IndexedDB `VERSION` stays 1 (one generic store, `storage/IndexedDbStorage.ts:28, 74-79`) |
| `apps/webapp/src/lib/data/live.ts` | `case 'level':` (held by `test/architecture/syncvocabulary_test.go:20-37`; stage S1) |
| `apps/webapp/src/lib/data/replica.ts` | answers `GET /levels` from the copy; offers levels offline by the ladder's rules; progress offline from the rows the device holds (as goals' `child_count`, `replica.ts:1472`), with no claim of completeness; `ChangeEntryLevel` and `setEntryPartOf` disabled offline with the existing read-only notice; notes stay read-only offline (`replica.ts:564-600`), now without the Knowledge switch; dashboards no longer leave the copy when Goals is off |
| `lib/data/structure` reads | a collection's structure read online on open (the views rewrite reaches devices so, [`data.md`](./data.md) §6.3) |

Two replica tests: one with a four-level ladder (concept §10.4) creates offline on each level,
syncs, and reads the same tree back (stage S6); one for UC-DOC-19 check 7 reads a hub's note
offline and is refused a write with the notice (stage S10).

## 6. The walks (`apps/webapp/e2e`)

New walks, each named after what it proves:

| Walk | What it walks | Checks |
|---|---|---|
| `levels.test.mjs` | the editor; rank; refusals naming the level; *Own levels* off hides the editor | WRK-47/2, 3, 15, 16 |
| `ladder.test.mjs` | a hub's and a collection's ladder; preview; *Hide* and *Move to*; put back; the board level change | WRK-47/5, 6, 13 |
| `levelviews.test.mjs` | a view of one level; grouped by parent and by an ancestor; the tree with ancestors | WRK-49/1, 2, 3 |
| `boardbyparent.test.mjs` | lanes by epic; a drop re-parents; *Without Epic*; a board of epics | WRK-49/2; WRK-50/3 |
| `boarddrops.test.mjs` | a drop per grouping; *Overdue* and *Later* refuse | WRK-50/3 |
| `parentacross.test.mjs` | a parent in another place; *Not available* for a second person; progress per reader | WRK-48/1-5 |
| `freeviews.test.mjs` | a board beside a plain list; *For me* and *For everyone*; columns added and removed | WRK-50/2, 4 |
| `products.test.mjs` | ＋ Add without Lists and Notes; *Settings → Products* with Lists and Notes *Always on*; options; *Hide Sprints*; the standard set | WRK-50/6, 8, 10, 11, 18 |
| `notesbase.test.mjs` | a note in a fresh workspace; versions; no Wiki word; *Make an entry*; *Write a note about* | DOC-19/1-6; WRK-50/1 |
| `bundleexisting.test.mjs` | a bundle on an existing hub | WRK-50/12 |
| `basefunctions.test.mjs` | move a note and a board to another hub with the pre-check; copy a board; export objects with Assets off | WRK-50/18 |
| `levels390.test.mjs` | the walks above at 390×844 | all scenes |

Changed walks: `board.test.mjs`, `boardlevels.test.mjs` (the L0/L1/L2 words), `approvalsinbox.test.mjs`
(without the desk), `create.test.mjs`, `createhub.test.mjs`, `goalswalk.test.mjs` (dashboards under
Insight), `admingates.test.mjs`, `container.test.mjs`, `posts.test.mjs` (without the Wiki),
`producttour.test.mjs`, `tourstarter.test.mjs`.

## 7. The comparison the reviewer runs per screen

For each screen of §1, at the checkpoint of the family that builds it:

1. Open the scene in `../mockups.html` and the running screen side by side, at desktop width and
   at 390×844, in light and dark.
2. Compare layout, order, words, symbols, lozenges, the reason texts, the empty state and the full
   state (the demo content of stage S14).
3. Check what a person without the right to shape sees (P-05).
4. Name each difference as a finding with the scene's anchor; the builder fixes it or answers it
   with a reason before the family closes.
5. The screenshots are shown in the conversation or the pull request and are not committed.

## 8. The inventory

Every view, menu, dialog, deeper page and message of `apps/webapp/src` that names or assumes a
level, a module or the five-level claim, read at `2bd6184fd`, with the scene of
§1 or the rule it is held to. A scene
named `#sN` is a scene of [`mockups.html`](../mockups.html).

**The 23 source files containing `'TASK'`:**

| File | What | Scene or rule |
|---|---|---|
| `lib/entries/EntryList.svelte:284, 299` | the state mark only on `TASK` rows; `rootTypes` at 423-429 | `#s6`, `#s9`; the board's level, not `TASK` |
| `lib/entries/Board.svelte:1102` | the column chip only on `TASK` cards | `#s5`, `#s6e`; the board's level |
| `lib/entries/EntryStatus.svelte:93` | `isTask` decides the status control | `#s7`; the board's level |
| `lib/entries/BulkBar.svelte:183` | bulk create with `type: 'TASK'` | WRK-47/12: no level, the default level |
| `lib/entries/TemplatesSection.svelte:114, 126-127` | a template's root `'TASK'` or `rootTypes()[0]` | `#s13`; the ladder's standalone levels |
| `lib/entries/TemplatesDialog.svelte:82, 120, 158` | the same in the dialog | `#s13` |
| `lib/pages/PageEditor.svelte:203` | a line of a page becomes a `TASK` | `#s12`; WRK-47/12 |
| `lib/whiteboards/BoardCanvas.svelte:923` | a sticky note's types at `TASK` | WRK-47/12; rule: the default level |
| `lib/data/whiteboards.ts:142, 146` | a note made an entry with `type: 'TASK'` | WRK-47/12 |
| `lib/portal/portal.ts:164, 174` | the portal offers `TASK` types | rule: a portal channel's type, WRK-50/16 |
| `lib/workspace/PlaceViews.svelte:61` | `actsAsDesk` from `TASK` types | `#s10j`; *Types and forms* |
| `lib/frame/WorkspaceNav.svelte:262` | the same in the navigation | `#s10e`; *Types and forms* |
| `views/ContainerView.svelte:934` | the same on a collection | `#s10`; *Types and forms* |
| `views/PlaceSettingsView.svelte:90` | the same in settings | `#s4`, `#s10f` |
| `views/ItemView.svelte:401` | the same on an entry | `#s7` |
| `views/ServiceDeskView.svelte:265` | the desk's types are `level === 'TASK'` | rule: a type's `level_key`, contract §3.2 |
| `lib/automation/RuleEditor.svelte:584` | a new condition `item.type == 'TASK'` | rule: `level` as a condition (concept §15, 2.8) |
| `lib/automation/model.ts:708` | the default sentence "type is TASK" | as above |
| `lib/automation/SentenceRow.svelte:33` | a type sentence falls back to `TASK` | as above |
| `lib/data/figureOffer.ts:50, 52` | number fields of `TASK` for a figure | WRK-49/7; fields apply by shape (concept §12) |
| `lib/data/entrytypes.ts:101, 109-110, 176` | `TYPE_LEVELS`, the level below, the order of types | `#s3`; type ↔ `level_key` |
| `lib/data/replica.ts:855` | the three levels offline | `#s4`; the replica's levels (`clients.md` §5) |
| `lib/data/searchquery.ts:174-175` | `task:`, `work_package:` in the search grammar | rule: `level:` in the query language (S2) |

**Levels, the ladder and the five-level claim:**

| File | What | Scene or rule |
|---|---|---|
| `lib/data/levels.ts:10-94` | level names, `app.level.*`, refusals naming a level | P-12; refusals carry the level's key (contract F-1) |
| `lib/data/capability.ts`, `capability.svelte.ts:31, 94` | `rootTypes`, `childTypes`, level words | the ladder's standalone levels and `children` |
| `lib/data/offer.ts`, `templates.ts`, `buckets.svelte.ts` | what a collection offers per level | `#s4` |
| `lib/workspace/StructurePanel.svelte:36, 282-308, 640, 766-784` | the levels of a place, their names, fields per level | `#s4`, `#s10j` |
| `lib/workspace/structureDraft.ts` | the structure draft by the three levels | `#s4` |
| `lib/workspace/NarrowingDialog.svelte:43-50` | the preview naming levels and counts | `#s4`, *Hide* / *Move to* |
| `lib/workspace/UnusedColumnsHint.svelte` | columns where no board is offered | `#s10d`; WRK-05/13 |
| `lib/entries/BoardLevelDialog.svelte`, `boardlevel.ts` | the board's level change | `#s4`, `#s10d` |
| `lib/entrytypes/NewTypeDialog.svelte:14, 29, 85` | the level select over `TYPE_LEVELS` | `#s3`; a type on any level |
| `lib/entrytypes/TypeDialog.svelte:70-71, 157, 165` | a type's level name | `#s3` |
| `views/EntryTypesView.svelte:27, 50-55, 182` | types grouped by the three levels | `#s3` |
| `views/EntryTypeView.svelte:51-60` | a type's level | `#s3` |
| `lib/entries/TemplateEditor.svelte`, `capture/CaptureDialog.svelte` | `rootTypes()` callers | `#s13`; WRK-47/12 |
| `lib/palette/sources.ts:22, 156` | "New <level> in <place>" | P-12; the level's name |
| `views/InstanceTemplatesView.svelte`, `views/WorkspaceSettingsView.svelte` | levels in templates and the workspace's structure | `#s13`, `#s3` |
| `lib/tour.ts:49-99` | the step `levels` (73-81), "one level deeper" (`app.tour.hubs_browse.body`) | rule: the level step only where levels exist (concept §7.8) |
| `views/ItemView.svelte`, `lib/entries/DetailRow.svelte`, `MoveDialog.svelte`, `LinksSection.svelte` | an entry's children, parent, move | `#s7` |
| `views/BacklogView.svelte`, `lib/workspace/placeViews.ts` (`backlog`) | the sprint backlog over the top level | `#s6d` |
| `views/PortfolioView.svelte` | initiatives with progress | `#s8` |
| `views/CollectionTimeline.svelte` | bars of the top level | WRK-49/5 |
| `lib/data/items.svelte.ts:60-122` | loads roots, children per opened row | `#s6`; a level instead of roots |
| `locales/*.json`, 19 keys | the selects over three shapes ([`wording-places.md`](../wording-places.md) 78-96) | P-12; stage S12 |

**Modules (products) in menus, navigation and views:**

| File | What | Scene or rule |
|---|---|---|
| `lib/navigation.ts:99, 186-195, 280-297, 503, 726-730` | product rows, `pages` behind `KNOWLEDGE`, `approvals` behind `SERVICE_DESK`, admin `modules`, `entry-types` | `#s10e`, `#s10h`; `clients.md` §2 |
| `lib/frame/moduleroute.ts:15-45` | route → module (`approvals`, `notes`, `hub-goals-dashboards`) | `clients.md` §2; options in `routeOff` |
| `lib/frame/ModuleOff.svelte` | "this product is off" page | WRK-50/8; options |
| `lib/frame/WorkspaceNav.svelte` | the sidebar's product rows | `#s10e` |
| `lib/create/kinds.ts:46-58`, `CreateMenu.svelte` | the create menu; `page` behind `KNOWLEDGE`, `dashboard` behind `GOALS` | `#s10`; DOC-19/1 |
| `lib/workspace/ModuleSwitches.svelte` | a hub's module switches | `#s10f` |
| `views/ModulesView.svelte` | *Administration → Modules* | `#s10h` |
| `lib/workspace/ModuleOnQuestion.svelte`, `workflowsoff.ts` | the needs and the switch-off question | `#s10f`, `#s10j` |
| `lib/workspace/HubProductLines.svelte`, `HubActivity.svelte` | a hub's products and activity | `#s10f`; P-05 |
| `lib/workspace/PlaceViews.svelte`, `placeViews.ts:89-115` | the layouts a collection offers, product views | `#s10c` |
| `lib/product/home.ts`, `guide.ts`, `switchedon.ts`, `templates.ts`, `frame.svelte.ts`; `views/ProductHomeView.svelte` | product homes, the guide, what a product switched on brings | `#s10e`; the product's card |
| `lib/today.ts`, `views/TodayView.svelte` | Today's sections by module; *More in Hubtask* | rule: concept §7.8 |
| `lib/search/everything.ts`, `HitRow.svelte`, `palette/Palette.svelte` | search sources by module | rule: the search's offer (concept §7.8) |
| `lib/data/modulereads.svelte.ts`, `modules.ts`, `modules.svelte.ts` | module states read | `clients.md` §2; option states |
| `views/NotesView.svelte`, `PagesView.svelte`, `lib/pages/PageEditor.svelte`, `data/reviews.svelte.ts`, `views/ContentsView.svelte`, `App.svelte` | notes and pages behind `KNOWLEDGE` | `#s12`; DOC-19 |
| `views/PostsView.svelte`, `PostView.svelte` | posts (Knowledge needed) | `#s10e` |
| `views/ApprovalsView.svelte`, `PortalApprovalsView.svelte`, `lib/servicedesk/DeskHome.svelte`, `views/ProfileView.svelte` | approvals and delegations under the desk | rule: approvals under Workflows, WRK-50/15 |
| `views/DashboardView.svelte`, `GoalsView.svelte`, `lib/goals/WidgetEditor.svelte`, `data/goals.ts` | dashboards under Goals | rule: Insight, WRK-50/15 |
| `views/GoalView.svelte`, `GoalResultsView.svelte` | a goal | rule: copy of a goal (base functions) |
| `views/WhiteboardsView.svelte`, `TrashView.svelte`, `lib/phone.ts`, `data/lifecycle.ts`, `data/links.ts`, `pages/LiveEmbed.svelte` | boards as objects | rule: copy and move of a board; *Sessions*, *Comments* |
| `views/CmdbView.svelte`, `AssetClassesView.svelte`, `AssetSourcesView.svelte`, `lib/assets/Inventory.svelte`, `CiDetail.svelte`, `entries/MentionDialog.svelte` | objects | rule: export and copy of an object |
| `views/SprintView.svelte`, `BacklogView.svelte` | sprints (Planning) | `#s6d`; *Sprints* option |
| `views/TimeView.svelte`, `TimeSettingsView.svelte` | time | rule: export of time records while off |
| `views/AgentsView.svelte`, `AgentsSettingsView.svelte` | agents | *Every act approved* (WRK-50/13) |
| `views/ChangesView.svelte`, `data/workflows.svelte.ts`, `entries/entrysteps.ts`, `data/entrytypes.svelte.ts` | workflows and types behind `WORKFLOWS` | `#s10j`; *Types and forms* |
| `views/AdministrationOverviewView.svelte`, `WorkspaceSettingsView.svelte` | the overview's module lines; working hours under the desk | `#s10h`; working hours base (concept §7.3) |
| `views/ServiceDeskView.svelte`, `PlaceSettingsView.svelte`, `ItemView.svelte` | desk parts of a hub and an entry | `#s10f`, `#s7` |
