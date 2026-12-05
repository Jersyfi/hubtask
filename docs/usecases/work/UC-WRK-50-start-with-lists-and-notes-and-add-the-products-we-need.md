---
id: UC-WRK-50
title: Start with lists and notes, and add the products we need
context: work
actors: [PE-person, PE-member, PE-owner, PE-admin, PE-operator, PE-platform, PE-agent, PE-scripter]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-03, P-05, P-06, P-07, P-08, P-10, P-17, P-18]
state: partial
tasks: []
checked_by: [test/integration/module_options_backfill_test.go, core/domain/model/module/OptionRules_test.go, core/domain/model/module/Catalogue_test.go, core/application/service/setting/ModuleOptions_test.go, core/application/service/setting/StandardSet_test.go, core/application/service/setting/ModuleGate_test.go, core/application/service/setting/PreviewModuleOptionReach_test.go, core/application/service/config/CollectionOptions_test.go, core/application/service/config/Plan_test.go, core/application/service/knowledge/Posts_test.go, core/application/service/goal/Insight_test.go, core/application/service/work/TakeStep_test.go, core/application/service/work/EntryTypeHubGate_test.go, core/application/service/servicedesk/PortalOffer_test.go, test/integration/collection_options_test.go, test/integration/standard_set_test.go, test/integration/option_lock_doors_test.go, test/integration/option_off_keeps_data_test.go, test/integration/option_reach_test.go, core/application/service/admin/Provision_test.go, test/integration/provision_columns_test.go, core/application/service/importer/Options_test.go, core/application/service/knowledge/Notes_test.go, core/application/service/whiteboard/Boards_test.go, core/application/service/knowledge/MoveToHub_test.go, core/application/service/whiteboard/MoveToHub_test.go, test/integration/page_move_to_hub_test.go, test/integration/whiteboard_move_to_hub_test.go, core/application/service/whiteboard/Copy_test.go, core/application/service/goal/Copy_test.go, core/application/service/cmdb/CopyCi_test.go, core/application/service/cmdb/ExportCis_test.go, core/application/service/timekeeping/Keeper_test.go, core/application/service/audit/ObjectHistory_test.go, core/application/service/planning/History_test.go, core/application/service/goal/History_test.go, core/application/service/timekeeping/History_test.go, core/application/service/knowledge/PostHistory_test.go, test/integration/object_history_refusal_test.go, apps/webapp/src/lib/history/objecthistory.test.ts, apps/webapp/e2e/sprints.test.mjs, apps/webapp/e2e/timewalk.test.mjs, apps/webapp/e2e/freeviews.test.mjs, apps/webapp/e2e/posts.test.mjs, apps/webapp/e2e/basefunctions.test.mjs, apps/webapp/e2e/notesbase.test.mjs, apps/webapp/e2e/products.test.mjs, apps/webapp/e2e/admingates.test.mjs, apps/webapp/e2e/approvalsinbox.test.mjs, apps/webapp/src/lib/today.test.ts, apps/webapp/e2e/todaybands.test.mjs, apps/webapp/e2e/goalswalk.test.mjs, apps/webapp/e2e/bundleexisting.test.mjs, apps/webapp/src/lib/product/bundle.test.ts, apps/webapp/src/lib/product/catalogue.test.ts, apps/webapp/src/lib/product/hub.test.ts, apps/webapp/src/lib/product/addsheet.test.ts, apps/webapp/src/lib/product/collection.test.ts, apps/webapp/src/lib/data/replica.test.ts, test/integration/scheme_leaves_test.go, test/integration/shipped_templates_test.go, core/application/service/setting/Modules_test.go, core/application/service/config/HubTemplate_test.go, test/integration/hubs_using_test.go, core/application/service/setting/ModuleHubs_test.go, apps/webapp/e2e/boarddrops.test.mjs, apps/webapp/e2e/boardbyparent.test.mjs, test/integration/saved_view_acceptance_test.go, test/integration/structure_views_backfill_test.go, test/integration/levels_doors_test.go, test/integration/board_columns_test.go, test/integration/query_due_rest_test.go, presentation/rest/QueryController_test.go, test/architecture/optiongate_test.go, core/application/service/config/ShippedLint_test.go, apps/webapp/e2e/moduleswitch.test.mjs]
---

# Start with lists and notes, and add the products we need

## Goal

Every hub has lists and notes; a hub takes the products its work needs, each with the parts it
wants, in any order, and loses nothing by leaving one out.

## Story

Lena's new workspace holds one hub with a list and a note; she sees no product's vocabulary. She
adds a board beside her list for herself, grouped by due date, and drops a card on *Today*. Her
brother's consultancy switches Planning on in the "Clients" hub's settings and leaves out *Baselines*;
later it adds the Service desk, whose card said "Also adds Workflows". A year on it switches
*Sprints* off in one hub: the sprints are hidden, nothing is deleted, and switched on again they
are there.

## How to check

1. A new workspace holds one hub, one list without columns, four labels and one note, and no
   product is in use.
2. Every layout is added to any collection from the view bar, for the person or, with the right to
   shape, for everyone; a plain list gets a board beside it and keeps no columns. A collection that
   stored exactly the old *List* or *Tasks* views offers every layout after the upgrade and opens
   as before; any other stored value is unchanged.
3. A board groups by done, person, due date, label, type, a choice field or the parent. A drop
   completes or reopens, assigns, adds the target's label and removes the source group's, sets
   today, the week's last working day or no date, sets a choice, or re-parents - each through the
   entry's own operation; *Overdue*, *Later* and every group that cannot be written refuse a drop
   (`board.drop_not_writable`) and say why.
4. Columns are added to a collection and taken away again; the list and every other view stay.
5. A hub adds Posts and nothing else, and the posts are written, published, read, confirmed and
   answered.
6. A hub switches a product on in its *Settings → Products*, never from a row of its sidebar, and
   gets the workspace's standard set of its options; it adds or leaves out each option there; an
   option or product that needs another adds that one and says so first - the Service desk's card
   says "Also adds Workflows" -, and the needed one is not taken away while used
   (`module.needed`). (Owner's decision, feedback round 1, 2026-12-04.)
7. A collection leaves out an option marked *collection* that its hub uses, and never uses one its
   hub does not (`module.option_not_in_hub`).
8. Switching a product or option off hides what it held and deletes nothing, and asks first with
   *Hide <option>* where people use it; switched on again, all of it is there.
9. The installation, a plan and the workspace allow or lock each product and each option; what is
   not allowed is not offered in a hub and is refused through every door (`module.option_off`);
   the administration names the level that decided it, and the lock holds through every door, a
   template, a bundle, an embed and an import.
10. The workspace's administrator changes a product's standard set in the block *Standard set for
    new hubs* and saves it; the *Allowed* switches above it act at once. A hub switching the
    product on afterwards gets the changed set; no hub using it changes.
11. A person without the right to shape a place sees, for it, no switch in *Settings → Products*,
    no *For everyone* under the view bar's ＋ and no *Customise*, and no product or option greyed.
    (Owner's decision, feedback round 1, 2026-12-04: the sidebar's *＋ Add* is gone.)
12. A bundle added to an existing hub lists what it adds and the product options it switches on,
    adds only what is missing - an option its hub part switches on included - and overwrites nothing
    else; every shipped bundle adds to a hub that uses none of its options; afterwards *Settings →
    Products* names the bundle each product came from. (Owner's decision, feedback round 1,
    2026-12-04: a template switches on the product options it needs.)
13. A hub or a workspace that had a module on before this release works afterwards as before: every
    option of that product is on - *Help articles* only where the desk is on -, except that agents
    keep deciding by their policy, as *Every act approved* is available there and not on; the
    screens of the levels build's inventory
    ([`clients.md`](../../backlog/levels/specification/clients.md) §8) keep every control; a hub that used Goals also uses
    Insight.
14. No shipped bundle switches on a product or option it does not use.
15. Approvals work in a hub without the Service desk; dashboards in a hub without Goals.
16. A collection that stops running its workflow is shown the way back to columns first; one that
    leaves out *Types and forms* keeps every entry's type, marked hidden, and gives new entries the
    system type; where its types carry a portal channel and the desk is on, leaving out *Types and
    forms* is refused (`module.needed`).
17. *Sharing outside*, *Drafts*, *Public forms* and *Public roadmaps* are the settings
    `knowledge.public_links`, `knowledge.drafts`, `servicedesk.public_forms` and
    `goals.public_roadmaps`, and *Verification* is an option of its own; a value stored before this
    release is in force afterwards, and a hub that held *Drafts and verification* holds both.
18. *Administration → Products* and *Settings → Products* show Lists and Notes first, *Always on*,
    without a switch (owner's decision, feedback round 1, 2026-12-04: the ＋ Add sheet is gone). A
    note and a board are exported, copied and moved to another hub after a pre-check that names
    what would change; an object is exported and copied, a goal copied; an export of notes, boards, objects and time records works
    while their product is off, within the reader's rights.
19. A goal, a dashboard, a sprint, a release, a time record and a post show their history from
    their ⋯ - a post's settings beside its words' versions - to whoever may read them: who acted,
    when, and each field that moved with its values by their names, a name or a description only
    as changed.

## Where it ends

* No act takes a bundle off a hub: what a bundle added and what the hub added later are not told
  apart by any record.
* A product is allowed per workspace and in use per hub; an option marked *collection* may be left
  out by a collection. Nothing is switched per person: a role narrows what a person sees.
* Nothing converts what is there: switching off hides, switching on shows it again.
* No product is sold, priced or licensed by Hubtask (`NG-billing`, P-09); a plan only allows and
  locks.
* Notes themselves are [UC-DOC-19](../knowledge/UC-DOC-19-write-a-note-without-setting-anything-up.md).

## Today

* Check 13: not met — that every screen of the inventory keeps every control is walked for a product's *Reset* only; the other controls have no proving walk.
