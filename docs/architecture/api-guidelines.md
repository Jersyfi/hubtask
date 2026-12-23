# API Guidelines (API First)

The contract is [`api/openapi.yaml`](../../api/openapi.yaml) (OpenAPI 3.1), written **before** the
code; server interfaces and client SDKs are generated from it (`oapi-codegen`), and CI fails when
they drift apart ([ADR-0004](../adr/ADR-0004-api-first-openapi.md)).

---

## 1. Ground rules

1. **Nothing exists only in the UI.** Every use case is reachable through the API (coverage test against `usecase.Registry`).
   **The doors are generated** (F-7): an operation marked `x-hubtask-rest: generated` is answered by
   the mapping `tools/doors` writes into `presentation/rest/Doors.gen.go` - the request body
   decoded into its generated type first, its members, the path's and the query's parameters
   handed to the use case by the contract's names (the operationId is the use case's), `If-Match`
   as `expected_version` (or as the text `x-hubtask-rest-if-match` names), `X-Hubtask-Step-Up` as
   `step_up_token`, the output passed through the generated answer type, its integer `version`
   (or the member `x-hubtask-rest-etag` names) as the ETag; `x-hubtask-rest-path` renames a path
   parameter's input, `x-hubtask-rest-body` hands the whole body on as one input (a form),
   `x-hubtask-rest-location` fills a created resource's `Location`; an explicit `null` member
   reaches the use case as present and null, as MCP's arguments carry it, or as the empty text
   where `x-hubtask-rest-null: empty` says the use case reads that as *clear*. A path parameter
   renamed to `""` only places the resource. `x-hubtask-rest-query` renames a query parameter's
   input (`size` read as `limit`); `x-hubtask-rest-use-case` sends a door to another use case than
   its operationId (creating and replacing an identity provider are one use case, told apart by an
   identifier); `x-hubtask-rest-shown-once` names the member that shows a secret once - an answer
   carrying it is marked `Cache-Control: no-store` and `X-Hubtask-Shown-Once` for the idempotency
   record (T-18); `x-hubtask-rest-list: data` draws a list under `data` without a page row by row;
   `x-hubtask-rest-request` names what the request itself carries that the use case reads (`host`,
   `tenant_header`, `user_agent`, `remote_addr` - a sign-in's workspace and a session's record;
   `client_build` - the build a first-party client names, empty for every other caller), and a
   successful answer the contract declares without content is written without a body;
   `x-hubtask-rest-alternate: { when, answer }` answers the contract's other successful status,
   drawn by the named mapper, when the output's boolean member `when` is true (a sign-in's
   session, or the second step it still owes); an operation that declares `204` beside its answer
   answers it for an empty output, and a `Location` may name a nested part's member
   (`{account.id}`). A body's read-only members are dropped - a client that saves what it read
   sends them back - and every other member must be an input the use case declares, a test holds
   it; `x-hubtask-rest-flatten: { member: { inner: input } }` hands a nested member's members on as
   the flat inputs MCP also reads.
   The use case's input therefore uses
   the contract's names; a test holds each mapping's query, version and proof to the descriptor's
   declared input. An answer drawn by one of the adapter's shared mappers (an entry, by
   `workItemResponse`) names it with `x-hubtask-rest-answer`; for a bare-array or paged answer
   the named mapper draws one row, and `x-hubtask-rest-list: whole` has it draw the whole answer
   instead (a page with members beside its rows, a list spelled otherwise). `x-hubtask-rest-null-as: { member: value }` passes an explicit
   null member as that value, or leaves it out where the value is null (a bucket's null limit is
   the number 0); `x-hubtask-rest-null-to: { member: input }` turns an explicit null member into
   the boolean input it names (a workspace's `default_preset: null` is `clear_default_preset`, an
   absent one leaves it). `x-hubtask-rest-words: [member]` hands a boolean on as its word (`true`, `false`) to a use case that
   reads a cleared third state; `x-hubtask-rest-utc: [name]` hands an instant on in UTC where the
   use case keeps the text it was sent; a shown-once member may be a list (recovery codes); an
   answer mapper may be the controller's own (`c.calendarFeedSecretResponse`), where it composes
   an address from the installation's base URL. `x-hubtask-rest-etag` may name a nested part's member (`item.version`, a moved or copied
   entry's), or an output's member the answer does not show where the contract declares the
   `ETag` header (a workspace structure's version). `x-hubtask-rest-expand: { word: input }` turns the
   `expand` parameter's words - or a body's `expand` member's, a query sent as a document - into
   the boolean inputs they name and refuses any other word by name (`items.expand_not_supported`).
   A flattened member may name a deeper one by its dotted path (`scope.container_id`), and a
   nested integer reaches the use case as an integer, as a top-level one does. An operation whose connection an adapter holds rather than one use case
   answers - the change stream, a live document, the sync protocol's pull, push and snapshot - is
   marked `x-hubtask-rest: delegated` with `x-hubtask-rest-to: <field>`: the generated door hands
   the request to the controller's field, or answers the pending 404 where it is not wired. So is
   a door no catalogue entry answers because it speaks a format or a credential of its own, each
   held by a door type with the generated interface's methods: SCIM's resources and errors
   (`ScimDoor`), SAML's posted form and metadata (`SAMLDoor`), a media object's bytes
   (`MediaDoor`), the documents a token alone opens - a calendar feed, a data feed's OData, a
   public page (`FeedDoor`) -, the self-description and the health report (`MetaDoor`), and the
   doors a sender outside holds the credential of - inbound runs, the jumble, the forges, the
   CMDB, the receiving domain, the voice assistant (`IntakeDoor`).
   `x-hubtask-rest-drop: [member]` accepts and drops a body member the contract
   declares and the use case does not, as its hand-written door did, until the owner decides it. `x-hubtask-rest-form: <method>` hands a form-encoded body the
   contract declares to the controller's own method before the JSON body is decoded (RFC 6749's
   token request, answered in that standard's shape), and `x-hubtask-rest-status` names the
   generated door's answer where the contract declares the form's beside it.
   `x-hubtask-rest-writer: { by: <method>, members: [member] }` writes the output as a file in
   the media type asked for - by `Accept`, or by the body's members it names (`format`,
   `time_zone`), which stay out of the input - and is chosen before the use case runs, so a
   format or a zone it cannot write is refused before anything is read or audited (the exports);
   a bulk's writer renders each refusal inside it with the request's own id.
   `x-hubtask-rest-drop` may name a nested member by its dotted path. `x-hubtask-rest-cache:
   no-store` marks an answer made of the caller's words - a read sent as a `POST` - not to be
   stored. `x-hubtask-cli` names
   the `hubctl` command the same tool writes into `cmd/hubctl/Doors.gen.go`
   (`x-hubtask-cli-columns` the columns of a list, `data` or a plain array; `x-hubtask-cli-rows`
   the member that holds a page's rows where it is not `data`, as the suggestions' `items`); a
   boolean parameter is a switch, a missing or malformed identifier and a word the command does not
   take are refused before the call, an answer of no body says what was done on standard error, a
   dry run says that nothing changed, and a page names its `--cursor`, a feed's last one too. A
   flag a generated command renamed to the contract's member name keeps its former name as an
   unadvertised alias (`cmd/hubctl/FlagAliases.go`, the list of them; one whose meaning changed,
   none); a use of it names today's flag on standard error and changes nothing else. A hand-written command
   of the same name is kept, and every hand-written command names why it does more than its
   operation - a prompt, a file, a followed job, a shown-once warning, a table a person reads
   better - in `cmd/hubctl/HandWritten_test.go`, whose test fails for one that does not.
2. **One major path:** `/api/v1`. Additive changes (new fields, new endpoints, new enum values in *responses*) are compatible and need no new version.
3. **Clients must be tolerant:** ignore unknown fields. This is documented in the contract.
4. **Self-describing:** `GET /api/v1/meta/capabilities` answers the vocabulary (item types, capability profiles, field types, enum values, limits, locales, query fields, automation, event types); frontends and agents configure themselves from it rather than hard-coding. An optional surface is announced under `features`; a client that does not find its flag renders what it had before and calls no route of that surface. The answer is the caller's and stays `no-store`; it carries a strong `ETag` over its whole body, and a client that holds a copy asks again with `If-None-Match` and keeps its copy on a `304` without a body. That saves the bytes on the wire, not the building of the answer, which the server does in full each time.
5. **No display text from the server** (see [i18n-l10n.md](./i18n-l10n.md)) — codes and parameters only.
6. **Consistent plural resource names**, `snake_case` for JSON fields, ISO-8601/RFC 3339 for instants, ISO-8601 durations for relative values, IANA names for time zones.

---

## 2. Resource overview

[`api/openapi.yaml`](../../api/openapi.yaml) lists every route and operation; paths are below
`/api/v1`. What the shape of a route decides:

* **Actions** use the suffix pattern `POST /items/{id}:complete` (Google AIP style) — clearer than
  status fields for operations with side effects, and easier for agents.
* `/tenant` is one workspace as its members see it (display name, the members' two defaults, the
  administrators' second-factor switch); `/admin/…` crosses workspaces and is the installation
  operator's.
* **Search is `POST /search` only**: what somebody looks for is their content, and a query string
  travels through access logs, proxies and browser history. `/items:query` is a `POST` for the same
  reason.
* A collection's buckets and labels are answered as a plain array, unpaged.
* An entry's labels, members and attachments are `PUT`/`DELETE` on
  `/items/{id}/{labels|members|attachments}/{id}`. A custom field value is `PUT` one key per call at
  `/items/{id}/custom-fields/{key}` (`null` clears), because the merge rule is per key. The due trio
  travels together at `/items/{id}/due`, and the same fields on create and update dispatch into the
  same writer. A reminder or recurrence a client can set it can also read back.
* `/items/{id}/activity` is the only reader of an entry's history.
* Deleting a backup target a schedule still names is a `409`; nothing at the target is ever touched.
* A data subject request's deadline moves only through `POST /privacy/requests/{id}:extend`, once;
  `PATCH /privacy/requests/{id}` writes no date. Its two days are calendar days (`format: date`) in
  the workspace's time zone, and a case answers `extendable_until` exactly while an extension can
  succeed ([data-protection.md](./data-protection.md) §4.1).
* What legal holds keep of an erasure is read, never written, by a client: `GET
  /privacy/requests/{id}/erasure-preview` before it starts, and a case's `kept` and
  `kept_legal_basis` after - present only where a hold kept something. A partly completed case is
  `COMPLETED` ([data-protection.md](./data-protection.md) §4.1).
* The intake doors (`/jumble/inbound/{token}`, `/jumble/mail/{token}`, `/automation/inbound/{token}`)
  authenticate a tenant or a rule, never a person, are capped, and answer every reason not to serve
  with the same `404`.
* The configuration document is `/config` (its export, the hash as `ETag`) with the actions
  `:validate`, `:plan`, `:propose` and `:apply`; an apply names the plan's `plan_hash` and is refused
  `409 config.version_conflict` when the configuration moved since, through any door; a plan that
  says `step_up` (it changes the sign-in rule) is applied with `X-Hubtask-Step-Up`. Every refusal
  of a plan is a message code with the key path (`types.incident.level`), never prose. The same use
  cases are MCP tools by the registry's names (`plan_config`, `apply_config`, …) and `hubctl config`.
  A hub's own document is the same doors with `hub_id` (a query parameter on the reads, a body
  field on the actions); the sandbox is `/config/sandbox` (`GET` with its promotion's plan, `POST`
  to change, `reset` or `discard` it), promoted by `:plan` and `:apply` with `from_sandbox`.
* `/mcp` (streamable HTTP, [ai-first.md](./ai-first.md)) and `/caldav/` (WebDAV, §7) are outside the
  OpenAPI document.

---

## 3. The query DSL (the basis of every view)

One endpoint serves list, board, and timeline: `POST /api/v1/items:query`.

```json
{
  "scope": { "container_id": "018f...", "include_descendants": true },
  "filter": {
    "op": "AND",
    "nodes": [
      { "field": "type", "op": "IN", "value": ["TASK"] },
      { "field": "is_completed", "op": "EQ", "value": false },
      { "field": "due_at", "op": "LTE", "value": "@end_of_month" },
      { "field": "labels", "op": "CONTAINS_ANY", "value": ["018f...", "018f..."] },
      { "op": "OR", "nodes": [
        { "field": "assignee_id", "op": "EQ", "value": "@me" },
        { "field": "members", "op": "CONTAINS", "value": "@me" }
      ]},
      { "field": "custom_fields.priority", "op": "EQ", "value": "high" }
    ]
  },
  "sort": [ { "field": "order_key", "dir": "ASC" }, { "field": "due_at", "dir": "ASC", "nulls": "LAST" } ],
  "group_by": { "field": "bucket_id", "limit_per_group": 50 },
  "expand": ["labels"],
  "page": { "cursor": null, "size": 100 },
  "count": "none",
  "include_archived": false,
  "include_trashed": false
}
```

| Element | Rules |
|---|---|
| Scope | Required: exactly one of `container_id` and `item_id` — an unanchored query would scan the tenant — and the permission is checked against it once for the whole result. `include_descendants: false` narrows a collection to its entries without a parent and an entry to its direct children. In a collection, a filter that chooses a level - a `level` comparison by `EQ` or `IN`, alone or directly under `AND` - lists that level's entries wherever they stand in the tree instead |
| Operators | `AND`, `OR`, `NOT` (exactly one node); `EQ`, `NEQ`, `IN`, `NOT_IN`, `LT`, `LTE`, `GT`, `GTE`, `BETWEEN`, `IS_NULL`, `CONTAINS`, `CONTAINS_ANY`, `CONTAINS_ALL`, `STARTS_WITH`, `MATCHES` (full text) |
| Placeholders | `@me`, `@now`, `@today`, `@end_of_day`, `@start_of_week`, `@end_of_week`, `@start_of_month`, `@end_of_month`, each but `@me` with an optional signed ISO 8601 offset (`@today+P3D`). Resolved server-side in the actor's time zone; an end is the last instant of its period; a month or year offset that lands past a shorter month's end is clamped to its last day (`@today+P1M` on 31 January is 28 February); the week starts at the actor's `week_start` (the account's, else the locale's; [i18n-l10n.md](./i18n-l10n.md) §4) |
| Nesting | Maximum depth 5, maximum 50 nodes |
| Cost | An estimate over the parsed tree, capped at 50: a plain comparison costs 1, a prefix 2, a text scan (`CONTAINS`/`MATCHES`) 5, a list 1 plus one per twenty values, a `NOT` doubles its subtree. Past the cap → `422 query.filter_too_expensive` naming the estimate and the ceiling, refused before it runs ([multi-tenancy.md](./multi-tenancy.md) §4) |
| Fields | Only the fields `/meta/capabilities` lists under `query_fields`. An unknown field, or one no use case writes yet, is refused by name as `422 query.field_unknown` |
| Custom fields | `custom_fields.<key>` is recognised by its shape, the key bound as a parameter, and not listed in `query_fields`; `/custom-fields` says which keys exist, and a client offers those defined for the collection on screen. A key nothing defines matches nothing. The equalities, `IN`, `CONTAINS`, `IS_NULL`, `CONTAINS_ANY` and `CONTAINS_ALL` (a field holding several values: any or every element) and `STARTS_WITH` (a field holding one text, case-insensitive) read the document; `LT`, `LTE`, `GT`, `GTE`, `BETWEEN`, a sort and a grouping read the typed value (numbers, amounts and durations as numbers, dates as days `YYYY-MM-DD`, text by its first 256 characters). The use case reads the kinds of the definitions under the key in the query's scope first: a range over people, references or formatted text, a sort by a set, a person, a reference or formatted text, a grouping by formatted text or by a set other than several choices, `CONTAINS_ANY` or `CONTAINS_ALL` over a field holding one value, `STARTS_WITH` over anything but one text, and any of these over a key whose kinds disagree in the scope are refused (`query.operator_unsupported`, `query.field_not_sortable`, `query.field_not_groupable`). A field of several choices (`MULTI_SELECT`) groups by its options: the use case reads the option lists of the definitions under the key in the scope, each option once, the widest definition first; an entry stands in the group of each option it holds, an option no kept entry holds is no group, and the entries holding none of the options - nothing, or only a value no option offers any more - stand last. A definition offers at most 200 options; definitions that offer more than 200 together are refused `query.field_not_groupable` |
| Level | `level` is the key of the level the entry stands on: a workspace's or a hub's own level, or its shape's system level (`task`, `work_package`, `activity`) where it stands on none; `EQ`, `NEQ`, `IN`, `NOT_IN` and a grouping, no sort. The use case reads the workspace's levels and binds each key as its shape and its stored key; a key no level has matches nothing and is not refused. A door that cannot read the levels refuses the field (`query.key_not_here`). Grouped by level, the groups are the levels the scope can hold - the workspace's and the scope's hub's own - in their rank order. `/levels` says which keys exist |
| Parent | `parent_id` is the tree parent; `EQ`, `NEQ`, `IN`, `NOT_IN`, `IS_NULL` and a grouping. `parent` is the tree parent, else the parent in another place (UC-WRK-48); `EQ`, `IN`, `IS_NULL` and a grouping, no sort. A parent in another place matches only where the reader may read it: the use case reads the parents the leaf names and binds those the reader reads, as a read of one entry asks it. `IS_NULL` keeps the entries with neither parent. A door that cannot ask the parents refuses the field (`query.key_not_here`) |
| Ancestor | `ancestor.<key>` is the entry's nearest ancestor on the level `<key>`, recognised by its shape (`[a-z][a-z0-9_]{0,49}`, anything else `query.field_unknown`) and the key bound, not listed in `query_fields`; `EQ` and `IN` with identifiers, `IS_NULL` for the entries with no ancestor on that level, and a grouping. The ancestor is the deepest entry on that level on the entry's path, itself excluded; a part with no tree parent follows its parent in another place one hop, the parent included, where that parent lies in a collection the reader reads. A part whose parent is out of the reader's reach neither matches nor stands without; grouped, it stands in `UNAVAILABLE`. A key no level has matches nothing |
| Due bucket | `due_bucket` is where the due date falls from the reader's today: `OVERDUE` (before today, completed or not), `TODAY`, `THIS_WEEK` (tomorrow up to the end of the week's last working day; empty once that day has come), `LATER` and `NONE` (no due date); `EQ`, `IN` and a grouping, no sort. The use case binds the reader's midnights in the reader's time zone and the week from the reader's `week_start`; the working days are the hub's own business calendar's under the key its SLA policy names, else the workspace's first calendar's, else Monday to Friday. Grouped, the buckets come in that order |
| Entry type | `entry_type` is the key of the entry's type, its level's system key (`task`, `work_package`, `activity`) when it has none of its own; `EQ`, `NEQ`, `IN`, `NOT_IN` and a grouping, no sort. `/entry-types` says which keys exist |
| Blocked | `blocked` is whether an open entry holds the entry up - over a link whose type waits - the source of a `blocks` link to it, the target of a `depends_on` link from it, or the other end of a workspace's own type as its `waits` says; `EQ` and `NEQ` with a boolean, no sort or grouping, cost 2 |
| Blocking | `blocking` is the other direction: whether the entry holds up an open one over a link whose type waits; `EQ` and `NEQ` with a boolean, no sort or grouping, cost 2 |
| Linked to | `linked_to` is whether a link of any type joins the entry to one of the given entries, from either end; `EQ` and `IN` with identifiers, no sort or grouping, cost 2 |
| SLA due | `sla_due` is the moment the entry's next running SLA goal runs out, absent when none runs (UC-SVC-03); `LT`, `LTE`, `GT`, `GTE`, `BETWEEN`, `IS_NULL` and a sort - a queue sorts by it ascending, nulls last, so the entry about to breach comes first; no grouping, cost 2 |
| SLA standing | `sla_standing` is the worst standing of the entry's SLA goals: `MET`, `PAUSED`, `RUNNING`, `AT_RISK` (running past its warning) or `BREACHED`, absent when no policy measures the entry; `EQ`, `NEQ`, `IN`, `NOT_IN`, `IS_NULL`, no sort or grouping, cost 2 |
| Satisfaction | `satisfaction` is the requester's score of the resolved entry from 1 to 5, absent while none was given (UC-SVC-07); `EQ`, `NEQ`, `IN`, `LT`, `LTE`, `GT`, `GTE`, `BETWEEN`, `IS_NULL`, no sort or grouping, cost 2. As an aggregation's measure, `AVG` over a queue's view is that queue's satisfaction |
| Group queue | `group_queue_of` is whether the entry's collection has an auto-assign policy naming, as a `GROUP` candidate, a group the account belongs to (user-experience.md §3.3); `EQ` with `@me` or the asker's own identifier - anybody else's is refused as `422 query.group_queue_not_yours`, since the answer would say whose groups they are -, no sort or grouping, cost 2 |
| Status | `status` is the key of the entry's status in the workflow its collection runs for its type, absent where none runs; `EQ`, `NEQ`, `IN`, `NOT_IN`, `IS_NULL` and a grouping, no sort - a workflow collection's board is grouped by it. `/workflows` says which keys exist |
| `group_by` | Groups, each with its own cursor, so board columns page independently; a group is continued by asking for it (its key as a filter, its cursor as the cursor). A cursor together with `group_by` is refused (`query.cursor_not_grouped`). With `count: exact` each group answers its `count`, except where an entry may stand in several groups or the group is no value of the entry's own row - grouped by `labels`, several choices, `parent` or `ancestor.<key>` -: there only `total` is answered |
| Groups in pages | Grouped by `parent_id`, `parent`, `ancestor.<key>` or `labels`, the groups are data without a bound and come in pages of at most 200 (`MaxGroups`); `groups_page.next_cursor` is sent back as `group_by.groups_cursor` for the next ones, and any other grouping ignores that cursor. A parent's or an ancestor's group comes in its head's position - its collection, then its manual order -, a label's in the labels' order - its collection, then its name. Each group by `parent_id`, `parent` or `ancestor.<key>` answers its `head`, the entry as the reader may see it with its `progress`. Grouped by `parent` or `ancestor.<key>`, the entries whose parent the reader may not read stand in one group `UNAVAILABLE` without a head. Grouped by `parent`, a parent shared with the reader by item heads its own group, holding its parts of that page. `UNAVAILABLE` and the group without a value - no parent, no ancestor on the level (*Without <level>*), no live label - come last, on the page whose `next_cursor` is null. No snapshot is promised between two pages. Grouped by `parent` or `ancestor.<key>`, the use case reads the collections the reader reads, at most 2000 (`query.workspace_too_large`) |
| `expand` | `labels` on a query and a list; `counts` on a query (what each entry holds, counted for the page in one query); `progress` and `part_of` on a query and a list, answered as a read of one entry answers them, for the reader, read for the whole page at once. Any other relation is refused as `items.expand_not_supported` |
| `with_ancestors` | Also answers every ancestor of a kept entry before it, marked `matched: false`, the kept entries `matched: true`: the tree ancestors within the scope, and a root's parent in another place one hop where it lies in the scope's collection or hub and the reader may read it, otherwise nothing of it. Archived and trashed ancestors follow `include_archived` and `include_trashed`. At most 200 ancestors a page (`MaxAncestors`), counted before they are read; more is `query.ancestors_too_many`, and a smaller page answers |
| `rollup` | At most four figures over the entries below each answered entry: `SUM`, `MIN` or `MAX` of a custom field holding a number, an amount or a duration, `MIN` or `MAX` of `start_at` or `due_at`. Anything else, and a key nothing in the scope defines, is `query.rollup_field_invalid`, checked before a row is read. Each entry answers `rollup` (`FUNCTION:field` to a decimal string, a moment, or null) and `rollup_truncated`. Only the entries below it that the reader may read count, neither archived nor trashed, at most 10 000 in the paths' order; more sets `rollup_truncated`. Only `items:query` takes it; an export ignores it |
| Timeline | `sort=[start_at]`, filter `BETWEEN` on `start_at`/`due_at` |
| Determinism | Sorting always ends implicitly on `id ASC`, so that cursors stay stable. Without a sort, the manual order (`order_key ASC`) |

`SavedView` stores exactly this object plus `layout` and `visible_fields`, validated against the
query catalogue at the write. The server does not interpret `layout`, so a new view in a client
needs no backend change.

**A board's writes.** `POST /items/{itemId}:drop-on-group` writes the field a board groups by when
a card is dropped on another group: `field` names the grouping, `from` the group the card came from
and `to` the group it lands in. It asks READ on the entry and hands the write to the entry's own
operation - complete or reopen, assign or unassign, the pair of a label or an option of several
choices, a due date, a choice, a parent in the collection or in another place, an entry type -,
which asks its own permission and refuses with its own code; `If-Match` reaches every operation
that takes a version. A drop on the group it came from writes nothing. `OVERDUE`, `LATER`,
`UNAVAILABLE`, `THIS_WEEK` once the week's last working day is today or past, and a field no drop
writes - `level`, `ancestor.<key>`, `status` and `bucket_id` among them - are refused as
`board.drop_not_writable`. `POST /containers/{containerId}/columns:add` gives a collection without
columns an open and a done column and places the entries of the board's level by completion; above
`limits.max_relevel_sync` entries a job places them and the answer is `202` with the job.
`columns:remove` takes the columns off. Both ask STRUCTURE and are refused as `board.workflow_runs`
while a workflow runs for tasks there, and as `board.columns_exist` or `board.no_columns` where
there is nothing to do. `board:switch` is deprecated and does both.

`POST /items:aggregate` takes the same scope and filter, with the same limits, cost estimate and
permission, and an `aggregate` instead of a sort, page or grouping: `function` (`COUNT`, `SUM`,
`AVG`, `MIN`, `MAX`, and the continuous percentiles `P50`, `P85`, `P95` - one constant fraction each
in the statement, never a parameter), `field` (a `custom_fields.<key>` holding a number, money or a duration, or a
built-in quantity in whole minutes - `lead_time`, `created_at` to `completed_at`, and
`scheduled_span`, `start_at` to `due_at`, none where a stamp is missing; and from the status history
migration 0257 writes, `cycle_time`, the first entry into a status of the `IN_PROGRESS` category to
`completed_at`, `wip_age`, that entry to now for an open entry, and `time_in_status`, the latest
entry into the current status to now for an open entry - the use case binds the started statuses of
the workspace's workflows and the moment from its clock, and an entry without history holds none;
or `slip_days`, in days, the due date after the latest baseline's as `plan.slip` reads it;
refused for `COUNT`,
`query.field_not_aggregatable` for anything else), `group_by` (a field a query may group by) and
`bucket` (`field`, a timestamp or a custom date, `period`: `day`, `week`, `month`, cut in the
actor's time zone, and for a week `week_start`: `monday`, the default, or `sunday`). Its scope may
instead be `workspace: true`: the use case asks a read of every live collection (archived ones too
with `include_archived`) at its own path, at most 2000 (`query.workspace_too_large`), and binds the
readable ones as one array, so the narrowing is inside the statement; an entry shared with the
actor alone in a collection they do not read is asked at its own path and bound as a second array,
at most 5000. `source: links` counts links instead of entries: a link whose two ends the scope and
filter both keep (the target is held to the same predicates inside the statement, so an end the
reader cannot see is never counted), `COUNT` only (`query.aggregate_links_count_only`), its
`group_by` and `bucket` reading the source end, and `group_by: link_type` its own grouping.
`source: time` sums the time records on the kept entries: the caller's own, and other people's on
the entries of a collection where the time module says the caller approves time (UC-TIM-04; the
collections are decided in the application layer and bound as an array); its one measure is
`minutes` (`query.aggregate_time_minutes_only`), it groups by `work_type`, `billable` or `person`
besides an entry field and buckets by the record's `day` besides an entry timestamp. Where the
workspace shows other people's time only as sums, `person` is `time.aggregated_only` and a group
of fewer than three people, the caller alone aside, is left out by a `HAVING` the statement
carries. Time on no entry is not in any scope. `source: pages` counts the pages of a hub's space,
or of every space the caller may read pages in for `scope_workspace` (the Knowledge context's
question, `PageReach`, bound as an array); a collection or an entry holds no space
(`query.aggregate_pages_hub_scope`) and the entries' filter is refused
(`query.aggregate_pages_unfiltered`); a `COUNT` only (`query.aggregate_pages_count_only`), grouped
by `owner`, `template` or `verification` and bucketed by `created_at` or `updated_at`; a page
behind a restriction is counted only for a caller it admits (`page_admits`, bound). Another
source is `query.aggregate_source_unknown` - records are entries. A saved view may store `aggregate` (and then `scope_workspace: true`
instead of an anchor); `POST /views/{viewId}:aggregate` runs it under the caller's authorisation,
and a view without one is refused (`views.aggregate_missing`); a workspace-scoped summary view has
no rows, and its `:export` is refused (`views.summary_not_exportable`). It answers at most 5000 rows of
`group`, `period`, `count` and `value` (a decimal string, so money keeps its digits), in the
group's order and then the period's, and `truncated`. The group's order is the ladder's rank for
`level`, the buckets' order for `due_bucket`, and for `parent` and `ancestor.<key>` the keyed rows
by identifier, then `UNAVAILABLE` - the parts whose parent the reader may not read -, then the row
without a key; a parent shared with the reader by item is a row of its own. Grouped by `labels` or
by several choices, an entry counts in the row of each live label or option it holds, and once in
the row without a key when it holds none. A field hidden from the reader is refused as
in a filter. The function and the period are closed vocabulary like the operators; the time zone
and the limit are parameters (§3.1).

`POST /search` takes the same filter grammar, limits and cost estimate; it has no `group_by`,
`expand` or `count`. Its `words` are optional when a filter is given; without words the order is
`due_at ASC NULLS LAST, id ASC`; neither words nor a filter is refused (`search.words_required`).
`/meta/capabilities` announces this as `features.search_filter: true`, so a client that also talks
to an older server tells rather than probes.

**The query as a line.** `POST /items:query` and `POST /items:export` (and the MCP tool and
`hubctl` beside them) take `q` instead of `filter` and `sort`: `status = open AND
custom_fields.priority >= 3 ORDER BY due_at DESC`. The comparisons are `=`, `!=`, `<`, `<=`, `>`,
`>=`, `~` (CONTAINS), `IN (…)`, `NOT IN (…)`, `IS EMPTY`, `IS NOT EMPTY`, `BETWEEN … AND …`,
`CONTAINS`, `CONTAINS ANY (…)`, `CONTAINS ALL (…)`, `STARTS WITH`, `MATCHES`; `NOT` binds tighter
than `AND`, `AND` than `OR`, brackets group; the keywords are case-insensitive and reserved. A text
is quoted with `'` or `"` and a backslash takes the next character; a bare word is read by the
field's kind (a number, `true`/`false`, else a text) and a placeholder (`@me`, `@today+P3D`) stays
one. The line is only another spelling: `core/domain/model/view.ParseLine` turns it into the filter
document and the sort list, which then go through the same field catalogue, operators, bounds and
price as the tree, so the line adds no rule and no SQL. It is at most 4000 bytes and ten brackets
deep; one that cannot be read is `query.line_malformed` with the character (`at`, from 1) where it
stops, and a line beside `filter` or `sort` is `query.line_with_filter`. `FormatLine` writes a tree
back as a line that reads to the same tree.

### 3.1 How a query becomes SQL

The filter, sort and grouping of `items:query` and `/search`, and the aggregation of
`items:aggregate`, are the one place where SQL text is
assembled at run time. The boundary is **no byte that arrived in a request ever becomes SQL text**
([ADR-0026](../adr/ADR-0026-query-dsl-sql-construction.md), security.md T-06):

1. **The vocabulary is closed.** Field names, operators, sort directions, null placement and the
   grouping field are parsed into Go types in `core/domain/model/view` before the compiler sees
   them. Anything not in the catalogue is refused with `422` and a message code; it never reaches
   the adapter. `/meta/capabilities` answers `query_fields` from the same catalogue.
2. **The compiler emits only literals from the binary.** Each fragment is a constant string chosen
   by a `switch` over typed constants. The compiler package may not import `fmt` (`depguard`).
3. **Every value is a parameter** (`$n`), including the identifiers inside `IN` and the search text
   of `MATCHES`. The count of placeholders and the length of the argument slice are asserted on
   every compilation.
4. **A fuzz gate proves it:** `FuzzCompile` asserts that compiled SQL is drawn from the closed
   vocabulary, that placeholders and arguments agree, and that no fragment of the input appears in
   the SQL text (`make gate-fuzz` nightly, seeded in `make gate-unit`).
5. **sqlc keeps everything else**, this endpoint's `COUNT` included; a second hand-built statement
   is a review finding. Search and saved views reuse the same AST and compiler.

The statement runs on the unit of work's transaction under row level security, and the pool's
interactive `statement_timeout` keeps an expensive but legal filter finite. A new filterable field
is a change in two tables: the domain's catalogue and the compiler's column mapping.

Some values only the use case can answer, and it answers them as the reader before the statement
is built (rule 2); the compiler binds each as a parameter. They are the levels a `level` or
`ancestor.<key>` leaf or a grouping by level names, each as its shape and its stored key; the
parents a `parent` leaf names that the reader may read; the collections the reader reads, for a
grouping by `parent` and for `ancestor.<key>`; the options of a grouping by several choices; and the
reader's midnights for `due_bucket`. The level is spelled as a `CASE` over the stored level, never a
`COALESCE`, because under row level security a function is no index condition
([known-traps.md](./known-traps.md)).

A grouping in pages is one statement. Its heads are numbered in their position and read after the
cursor's head, `MaxGroups + 1` of them, so that the repository knows whether another page follows
and drops the last group's rows. For parents and labels the heads are a semi-join over the kept
entries; for an ancestor they are the entries on the level in the scope's collections and the
nearest ancestors of the scope's parts, each kept where its group holds a row, and a group's rows
are the head's subtree read by its path range. Each group's first rows come by a lateral join.
`UNAVAILABLE` and the group without a value follow at the positions after the heads, read only
when at most `MaxGroups` heads remain. The heads' entries and their progress are read after the
statement, one batch a page. A `rollup` is no compiled statement: `DescendantFigures` is a sqlc
query, one a page for the dates and every custom key asked, over each entry's path range in the paths' byte order, at most
10 001 rows an entry, the reader's sight bound as the collections read whole and the entries
shared with the reader.

---

**The Hubtask query** ([ADR-0102](../adr/ADR-0102-one-query-language.md)) is a third way in and
adds no fourth way to SQL. Its two spellings - `field: value` and the `=`/`AND`/`ORDER BY` line -
are read by one parser in the domain (`core/domain/model/view`, `ParseQuery`) into the same filter
document and sort list a client could send, and from there the same `ParseFilter`, `ParseSort`,
bounds and price hold. The keys, the time words and the people words are a closed list in the
domain: `who` names `assignee_id`, `today` names `@today`, `-7d` names `@today-P7D`, `level` names
`level`, `parent` names `parent_id` and `parent.any` names `parent`, and the family
`ancestor.<key>:` names the field of that name, with `none` read as `IS_NULL`; a value is a
bound parameter as every value is. Free words are a `MATCHES` leaf, read by
`websearch_to_tsquery` as a parameter. `/meta/capabilities` serves the keys under `query_keys`, only
those the parser reads.

Three kinds of value only the use case can answer, each as the reader and before the statement is
built (rule 2): the group words `my-groups` and `members("…")` (placeholders `@my_groups` and
`@group:<identifier or name>`) become the group's people, read with the reader's right to read
groups and bound as one array; `time.logged` binds whose time counts - the reader's own and others'
only in the collections the time module shows them (UC-TIM-04), withheld below three people where
only sums are shown -; `plan.critical` binds the entries the scheduler puts on the critical path of
the hub or collection the query reaches, computed on asking. A door that cannot ask - a search of the
whole workspace, the system acting as nobody - refuses the key (`query.key_needs_place`,
`query.key_needs_reader`, `query.key_not_here`) rather than answering it as nobody. The browser's twin (`packages/query`) is held to the parser by
`test/querylanguage/lines.json`; the server reads every text again.

**Keys of one kind** (`asset.class`, `asset.stage`, `asset.owner`, `asset.location`, `asset.tag`,
`page.verified`, `page.owner`, `goal.state`) are read by the same parser but compiled by no entry
query: `POST /items:query` refuses them (`query.kind_not_here`). `POST /search:all` reads its `q` as
a Hubtask query over every kind - free words searched, keys narrowing, a key of one kind keeping the
search to that kind -, and `Query.KindFilter` turns such keys into the bound parameters of that
kind's own search query (`SearchKinds.sql`, `SearchPages`), never into text: a key once
(`query.key_twice`), values or'ed by a comma, no brackets across keys (`query.kind_filter_grouped`),
no mixing of kinds (`query.kinds_mixed`). Every kind's hits still pass that product's read rule in
the application layer (rule 2).

## 4. Pagination, sorting, partial responses

* **Cursor pagination** (an opaque, signed cursor with the sort key plus `id`). No offsets.
* Response shape: `{ "data": [...], "page": { "next_cursor": "…", "has_more": true }, "groups": [...] }`.
* `size` defaults to 50, maximum 200. A larger result is read page by page, or through a bounded
  export (§5).
* Where a read answers only what the caller may see (`/search` without a container), a page can
  be shorter than the size asked for. A client reads on until `has_more` is false.
* A total is given only with `count: "exact"`, as `total`, because it costs a second pass. That
  pass is bounded to two seconds: a count that takes longer is left out (`total` and each group's
  `count` null) and the rows are answered, so a collection too large to count in time degrades its
  numbers instead of failing its read. `count: "estimated"` is refused as `query.count_not_supported` rather than answered with a null
  total.
* A list whose filter is counted cheaply - one `COUNT` over the same tenant-scoped, filtered
  statement the walk reads, through sqlc, with no row the application drops afterwards - answers
  `page.total` on every page: how many items match across all pages, as of that read. It is
  optional and never replaces the cursor; a client shows *Showing 50 of 1 240* with it and
  *Showing 50* without it, and continues by the cursor either way (page-system decision D-1).
  Today `GET /groups`, `GET /memberships` and `GET /templates` answer it. A list that filters rows
  by the reader's rights after the read (`GET /automation/rules`), reads across workspaces through
  a narrow function (`/admin/tenants:query`), or grows without bound (the audit trail and the
  journals) leaves it out.

---

## 5. Write semantics

| Mechanism | Implementation |
|---|---|
| **Idempotency** | The `Idempotency-Key` header (a UUID; anything else is `422 idempotency.key_malformed`) on `POST`s; the answer is stored per tenant, key and route and replayed identically for at least 24 h — mandatory for automation and agents. The record names the account that reserved it; another account's repeat is refused `409 idempotency.key_reused` and never answered the stored answer (a record without an account, written by an older server or for an actor without one, is replayed as before). `PUT` and `DELETE` repeat harmlessly, and `PATCH` is guarded by `If-Match`. Not stored, the key released for the repeat: a `5xx` (no decision the server stands behind) and `403 auth.step_up_required` (not attempted; the retry with the proof is the same intent). Stored with its status and **no body**: an answer that carries a credential shown once - a session's tokens, a token, a secret, recovery codes, a start password, an invitation's link - so no record keeps it in clear; a repeat runs nothing twice and answers the status alone, and a client that lost the first answer asks for a new credential (`rest.ShownOnceRoutes`, held to this contract by a test). Provisioning a workspace keeps its body, the owner's redemption token with it where one is answered: its repeat answers the same workspace (`rest.ShownOnceKept`). A public route (`security: []`) called without a bearer accepts the key and keeps no record: there is no workspace to keep it in, and a record kept by the key alone would hand a stranger's answer to whoever learns the key - a repeat is the route's own to answer (a single-use token is spent once, an inbound delivery is a new arrival) |
| **Optimistic locking** | `ETag` on `GET`, `If-Match` on `PATCH`/`PUT`. A stale `If-Match` answers `409 version_conflict` with the current version — **not** `412`, and the same code answers a conflict found without a precondition, since the recovery is the same: re-read and reapply ([ADR-0025](../adr/ADR-0025-precondition-failures.md)). A `412` could only ever be added beside it |
| **Partial updates** | `PATCH` with JSON Merge Patch (RFC 7396); `null` deletes a field explicitly |
| **Bulk** | `POST /items:bulk` with at most 500 operations; a result per operation (`207`-like in the body, HTTP 200); `atomic: true` enforces all-or-nothing |
| **Bounded, synchronous** | `/views/{id}:export` and `/templates/{id}:instantiate` answer in the request, bounded by `max_export_rows` and `max_template_nodes` in `/meta/capabilities`; a capped export says so in `Export-Truncated`. `/hubs/{hubId}/whiteboards:convert` reads a file into a board in the request, bounded by `max_convert_content`, `max_package_entries` and `max_package_bytes` and by its own deadline; a file past a bound is refused, never cut, and `dry_run` stores nothing |
| **Long running** | Work that cannot be bounded to one request (a tenant's export or deletion, an audit export, a backup and its verification, a restore, an import, a re-seal, a re-index) answers `202 Accepted` with `/jobs/{id}`. Other `202`s say in the contract what they hand back |
| **Jobs** | Cancelling is cooperative: the pass stops at its next write boundary and leaves nothing in the database, though what it already put outside stays. A finished, failed or cancelled job answers `409`. A job that cannot measure progress answers `progress: null` |
| **Rate limits** | Per token and tenant; headers `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset`, and `Retry-After` on `429` |

---

## 6. Error format (RFC 9457)

`Content-Type: application/problem+json`.

```json
{
  "type": "https://docs.hubtask.dev/errors/capability_not_supported",
  "title": "capability_not_supported",
  "status": 422,
  "code": "capability_not_supported",
  "detail_code": "items.cover_not_supported_for_type",
  "params": { "item_type": "ACTIVITY", "capability": "COVER" },
  "field_errors": [ { "path": "/cover", "code": "not_allowed" } ],
  "request_id": "01J9…",
  "docs": "https://hubtask.eu/errors/capability_not_supported/"
}
```

* `type` is the problem type's identifier and stays as published; `docs` is the website's page for
  the code (`apps/website`, `/errors/<code>/`), one per wire code, held to them by
  `test/architecture/errorpages_test.go`.

* `code` is stable and machine-readable (part of the contract, SemVer-relevant).
* `detail_code` plus `params` let the client localise without server-side prose
  ([ADR-0011](../adr/ADR-0011-i18n-message-codes.md)); no free text clients would have to parse. A
  `field_errors[].path` is a JSON Pointer.
* A `500 internal` carries only the code and the `request_id`; every other status, `503` included,
  keeps `detail_code` and `params`.

The standard codes are `core/domain/model/shared/Errors.go`'s, their statuses the table in
`presentation/rest/Problem.go` (`400 malformed_request`, `409 conflict|version_conflict`,
`410 gone`, `422 validation_failed|capability_not_supported`, `503 dependency_unavailable`, …). A refused query names its
problem in `detail_code` (`query.*`). A capacity quota refuses as `422` with `capacity.<quota>`
naming the quota and ceiling — waiting does not help, unlike `429`. AI that is off or out of reach is
`503 dependency_unavailable` with `ai.unavailable`.

---

## 7. Authentication at the API

The API authenticates with a bearer token, never a cookie; CORS therefore never allows credentials.
Token shapes, lifetimes and storage are in [identity.md](./identity.md) §14 and §15.

| Method | Used for | Note |
|---|---|---|
| Session access token (`hbt_sat_`) | The first-party clients | Issued by `/auth/sessions` after any sign-in method; short-lived, renewed through `/auth/sessions:refresh` with a rotating refresh token (`hbt_srt_`). A provider's own token is never an API credential |
| Personal access token (`hbt_pat_`) | Scripts, n8n, Zapier, the CLI | Scoped, stored hashed, with an expiry date |
| Service account token | Automation, AI agents | Its own actor type in the audit |
| OAuth 2 authorization code + PKCE | Third-party apps (the Zapier marketplace) | PKCE is required; consent only to scopes the catalogue names |
| Signed feed token (`hbt_cal_`) | ICS calendar | Read-only on one view, revocable |
| The same feed token, of the data kind | An OData v4 feed (`/odata/{token}`) for Power BI and Excel (UC-INT-15) | Read-only on one view's rows, revocable; one token opens one kind. Its JSON follows OData v4 - `value`, `@odata.nextLink`, PascalCase properties - rather than §1.6, as the calendar follows RFC 5545 |
| Personal access token as an HTTP Basic password | CalDAV clients (`/caldav/`) | The one place Basic is taken, since a calendar client can send nothing else; the user name is discarded. Outside the OpenAPI document because WebDAV's methods are not the contract's. No `MKCALENDAR`: a calendar exists because a calendar feed does |

**Scopes.** `catalogue.Scopes()` is the source, derived from the use case descriptors, so a scope no
operation checks cannot exist; `GET /meta/capabilities` and the contract list them.

* A session carries every scope except `admin:*` and `agent:destructive` (`catalogue.SessionScopes`).
  The admin surface needs a deliberately minted credential — except that a registered operator's
  session raised by a step-up carries `admin:tenants` for an hour
  ([ADR-0070](../adr/ADR-0070-the-instance-layer.md) §4). A scope a signed-in person needs is
  therefore named otherwise (`ops:read`).
* `admin:provisioning` ([multi-tenancy.md](./multi-tenancy.md) §4.3) is the purchase platform's
  subset of `admin:tenants`, minted and checked against the operator register the same way:
  provisioning, reading, finding and listing workspaces, the platform's reference on one, moving
  them between plans, suspend, resume, a deletion request, a workspace's limit exception, the use,
  the events, and the installation's subscriptions — nothing else. An operation admits it by declaring it
  beside its own scope (`usecase.Descriptor.AlsoScope`); a refusal for want of either names
  `admin:provisioning`, the narrowest that would do.
* No OAuth consent grants an `admin:*` scope or `agent:destructive` (`access.token_scope_unknown`).
* Watching and acting are separate scopes where a watching token has no business acting:
  `jobs:read` / `jobs:cancel`, `audit:read` / `audit:export`.
* Without a matching scope → `403 forbidden` with `access.insufficient_scope`, naming the scope.

---

## 8. Versioning of the interfaces

| Artefact | Rule |
|---|---|
| REST path | `/api/v1` — a new major only on a breaking change; `v1` and `v2` run in parallel for at least 12 months |
| OpenAPI document | Its own `info.version` following SemVer, tied to the release |
| Events | `….v1` in the type name; extensible additively; deprecation declared in the capability manifest |
| MCP tools | The tool name = the stable use case name; parameters additive |
| Error codes | Stable; removing one is a breaking change |
| Deprecation | The `Deprecation` (RFC 9745) and `Sunset` (RFC 8594) headers plus an entry in `/meta/capabilities` and the changelog |

**How a request field, a query parameter or an operation is deprecated:** in `openapi.yaml`,
`deprecated: true` with `x-deprecated-since` (the day), `x-removed-in` (the major),
`x-replaced-by` (an `operationId` or header, not prose) and, once a day is set, `x-sunset`.
`make generate` reads them into the REST adapter's table (`tools/deprecations`); the manifest lists
`deprecations`, each with `in` (`body`, `query` or `operation`), and only a request that sends such
a field, names such a parameter or asks such an operation is answered with `Deprecation` (and
`Sunset` where a day is set). The generator fails on a mark missing its day, version or
replacement, and on a mark nothing can announce: only an operation, a query parameter written in
the operation itself and a top-level property of a schema a JSON request body references can be
deprecated.

**Two releases at once.** During a rolling update a client of one release can reach a server of
the other. Every answer names the server's build in `X-Hubtask-Build` - the bundle's entry script,
which the binary and the bundle share by construction (ADR-0028). A first-party client sends its
own as `X-Hubtask-Client-Build`; a route the server does not know, asked by a client of another
build, is answered `503` with `Retry-After: 1` and `route.build_mismatch` rather than `404`
(`rest.BuildMarked`). Nothing ran, so the sync engine's transport retries it for every method, a
bounded number of times. The webapp loads the newer release with one full page load at the next
navigation once the API has named one other build on several answers in a row, at most once per
build and tab. A client without the header, and a server of a release before this one, keep the
plain `404`.

A write that carries a document whole names the version of its shape it knows. A whiteboard's save
names `scene_version`; one that names an older version than the board's saved scene holds is
refused `409 whiteboards.scene_version_old` and stores nothing, so a client of an older release
never drops the members it does not know. The server accepts a new member one release
before any client writes it.

Breaking changes are: removing or renaming a field, changing a type, adding a required field,
removing an enum value from *requests*, changing semantics, changing a default, removing an error
code. See [versioning-release.md](./versioning-release.md).
