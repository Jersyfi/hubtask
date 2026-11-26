---
id: UC-WRK-17
title: Filter, sort and save a view of my work
context: work
actors: [PE-person, PE-member, PE-admin, PE-scripter, PE-integrator, PE-agent]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-05, P-08, P-09, P-11, P-12, P-13]
state: partial
tasks: [B-12, D-07, D-08, F2-13, F3-15, F10-14]
checked_by: [core/domain/model/view/Line_test.go, core/application/service/work/QueryItems_test.go, test/integration/query_language_test.go, test/integration/typed_field_test.go, core/domain/model/view/CustomShape_test.go, infrastructure/postgres/query/CustomValue_test.go, test/integration/query_test.go, test/integration/saved_view_test.go, test/integration/saved_view_acceptance_test.go, test/integration/export_test.go, core/domain/model/view/Filter_test.go, core/domain/model/view/SavedView_test.go, apps/webapp/e2e/container.test.mjs, apps/webapp/e2e/timeline.test.mjs, apps/webapp/e2e/subtreeviews.test.mjs, apps/webapp/src/lib/data/query.test.ts, apps/webapp/src/lib/data/queryline.test.ts, apps/webapp/src/lib/data/customfields.test.ts, test/integration/query_aggregate_test.go, infrastructure/postgres/query/Aggregate_test.go, core/application/service/work/AggregateItems_test.go, core/application/service/work/AggregateView_test.go, apps/webapp/e2e/viewpanel.test.mjs]
---

# Filter, sort and save a view of my work

## Goal

A person narrows a collection to what matters now — mine, open, due this week, labelled "urgent"
— orders it, looks at it as a list, a board or a timeline, and keeps that as a named view for
themselves or for everybody in the collection; and can take the result away as a file.

## Story

In the "Orders" collection the person opens the filter, adds *assignee is me*, *completed is no*
and *priority is high*, sorts by due date and switches to the board. They save it as "My urgent
orders", visible only to them. The team lead saves "This week" for the whole collection on the
timeline. Anybody applying "This week" sees its filter in the filter panel and can adjust it
before saving a new one. At the end of the month the lead exports the view as CSV.

## How to check

1. The filter builds conditions from the fields the server publishes — including the collection's
   custom fields — with the operators each field allows; conditions combine, and the count of
   active conditions shows on the button that opens it.
2. The list is sorted by one chosen field and direction, or by the collection's own order when none
   is chosen; the board is grouped by column or by another field that allows grouping, and a card
   dropped in another group writes that field through the entry's own operation
   ([UC-WRK-50](./UC-WRK-50-start-with-lists-and-notes-and-add-the-products-we-need.md) check 3).
3. The layout switch offers the list (collapsed or expanded), the board, the timeline, the calendar
   and the tree on every collection, unless the workspace or the hub has taken that layout out; a
   layout added from the view bar's ＋ is a saved view, for the person or, with the right to
   shape, for everyone.
4. A view is saved with a name, its conditions, its order, its layout and its grouping — for the
   person alone, or for the collection, the hub or the workspace; anything wider than the person
   needs the right to change that scope's shape.
5. A view shared with its scope is listed for everyone who can see that scope; a private one only
   for its owner. A public link is refused.
6. Applying a saved view sets the list, the layout **and the filter panel** to the view's
   conditions, so that the person sees what the view asks and can change it.
7. A view saved for the hub from a collection's page is saved on that hub.
8. A view is exported as CSV, JSON or a calendar file (ICS) holding only what the person may read;
   an export cut off at the row limit (5 000) says so.
9. A condition that names an unknown field, an operator the field does not allow, or a value of
   the wrong kind is refused with a code naming the condition; no text of a request ever becomes
   query text ([ADR-0026](../../adr/ADR-0026-query-dsl-sql-construction.md)).
10. A custom field is compared before, after and between values, sorted and grouped by by its
    typed value — numbers, amounts and durations as numbers, dates as days, text by its first
    256 characters; a range over people, references or formatted text, a sort or a grouping by a
    field holding several values, and any of the three over a key whose kinds disagree in the
    view's scope are refused with a code naming the condition.
11. A script or an agent summarises what a query keeps, or what a saved view stores, instead of
    listing it (`POST /items:aggregate`, `POST /views/{viewId}:aggregate`): the count of entries,
    or the sum, average, least or greatest of a number field, per value of a groupable field and
    per day, week or month; it counts only what the same query would list to that reader, a
    summary over the whole workspace reads only the collections the reader may read, and a saved
    view that stores no summary is refused with `views.aggregate_missing`.
12. A query is also written as one line - `status = open AND custom_fields.priority >= 3 ORDER BY
    due_at DESC` - through `q` on `POST /items:query` and its export, the MCP tool and hubctl: it
    is read into the same conditions and order, held to the same fields, operators and bounds, a
    line that cannot be read is refused with `query.line_malformed` naming the character it stops
    at, and a line sent beside conditions or an order is refused with `query.line_with_filter`.
    In the web app, the *View* panel's query line (UC-WRK-43) reads a line into the conditions and
    the order and spells them back; a line the conditions cannot draw is kept whole, as a saved
    view's.
13. One panel *Ansicht* holds the layout, what is seen as the Hubtask query line (chips, the
    count while typing, the same query as text), the order, the fields - custom fields
    included -, the board's columns, lanes and limits, and saving with name, place and
    visibility; it replaces the separate filter, sort, fields and views menus, the same in every
    collection, and is a sheet on a phone. The tab whose view is changed and not saved carries a
    dot, and the panel's button says how many parts changed (E-21).
14. The calendar layout places the entries on the days of the date the view names (`due_at` by
    default, or `start_at`, `created_at`, …), saved with the view as `grouping.date_field`; a
    field that is no date is refused with `views.date_field_not_a_date`.

## Where it ends

* No page numbers — lists load on when the reader asks ([NG-page-numbers](../../vision/non-goals.md)).
* No public link to a view: `PUBLIC_LINK` is declared in the contract and refused by this version
  (`core/domain/model/view/SavedView.go`).
* No choosing which fields a list row shows in the web app; `visible_fields` is stored for clients
  that use it.
* No sort by more than four keys through the API.
* Subscribing to a view from a calendar is the integration context's.
* The layout a person switches to without saving a view is not remembered across visits.

## Today

* Check 2: not met — a drop on a group of a field only ranks the card; the writing drop is built by the levels concept, stages S2 and S7.
* Check 3: not met — a collection offers the layouts its structure allows; every layout on every collection is built by the levels concept, stages S2 and S7.
* Check 6: partly met — a saved filter of conditions joined by AND is spelled on the *View* panel's query line, where it is changed; a filter the line cannot spell (an OR, a NOT) is kept whole and counted as one condition, honoured but not shown condition by condition.
