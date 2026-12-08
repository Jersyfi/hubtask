---
id: UC-WRK-24
title: Change a collection's level without losing anything
context: work
actors: [PE-person, PE-owner, PE-admin, PE-agent, PE-scripter]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-03, P-04, P-08, P-11]
state: verified
tasks: [UX-29, UX-11]
checked_by: [core/domain/model/work/StructureEntries_test.go, core/domain/model/work/StructureNarrowing_test.go, core/application/service/work/PreviewContainerStructure_test.go, core/application/service/work/SetContainerStructure_test.go, core/application/service/work/StructureFlatten_test.go, core/application/service/work/Hidden_test.go, core/application/service/work/EntryGate_test.go, core/application/service/work/EntryFieldWrites_test.go, core/application/service/work/EntrySetWrites_test.go, core/application/service/work/EntryCreate_test.go, core/application/service/work/EntryPlacement_test.go, core/application/service/work/EntryStamp_test.go, core/application/service/work/EntryCalendar_test.go, apps/webapp/src/lib/data/replica.test.ts, test/integration/hidden_entries_test.go, apps/webapp/e2e/structure.test.mjs]
---

# Change a collection's level without losing anything

## Goal

A hub or collection grows from a list into a project and shrinks back into a list, and whatever its entries held comes back exactly when it grows again.

## Story

The hub "Shopping" with "Wholesale" and "Supermarket" becomes the project "Summer party": the person switches the hub to *Project* and both collections follow; every item is now a task. After the party they switch back to *List*. A preview names what will no longer be shown — four work packages, eleven activities, dates on nine entries, the field "Budget" — and they confirm. A year later, back to *Project*: everything is where it was.

## How to check

1. Switching to a preset or setting that offers more - a ladder with more levels among it - takes effect at once; existing entries keep everything they hold and gain what is now offered.
2. Switching to one that offers less first shows a preview naming what will no longer be shown: the levels the new ladder leaves out with their counts, fields with values and on how many entries, views, and rules that would pause.
3. By default the preview's choice is *Hide*: after confirming, nothing is deleted; hidden levels and values are returned by every read with a mark saying they are hidden, and writing them is refused with `capability_not_supported`.
4. An entry holding hidden content shows that it does ("3 steps hidden"), so nobody believes it lost.
5. Switching back restores the earlier view exactly: the same entries in the same places with the same values.
6. *Flatten* is offered as the second choice: every leaf becomes an entry of the top level, the parent's title becomes a label, and each entry's history records where it came from; it cannot be undone by switching back, and the preview says so.
7. A switch on a hub applies to every collection that inherits from it; a collection with its own value keeps it and the preview says which.
8. Every switch writes the audit trail with who, when and from what to what.

## Where it ends

* Switching never deletes an entry, a value, a comment or an attachment; deleting stays the lifecycle's use cases.
* No automatic switching: Hubtask may say a collection uses more than its preset, never change it on its own.
* Taking one level off a ladder, with *Hide* or *Move to <level>* for its entries, is [UC-WRK-47](./UC-WRK-47-break-our-work-down-in-our-own-levels.md) check 6.
