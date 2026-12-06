# Levels — the contract and every door

Every new and changed operation of the concept [`../README.md`](../README.md), for the worker who
changes `api/openapi.yaml` first (rule 11), runs `make generate` and then the doors. Read at
`8212b2061` (2026-11-25). Statements about today cite the file and line. The use cases behind each
operation are in [`application.md`](./application.md); the queries in [`data.md`](./data.md); who
may call what and what must not leak in [`security-performance.md`](./security-performance.md).

Conventions: 422 `validation_failed`, 409 `conflict`, 403 `forbidden`, 404 `not_found` are the
standard problem types (`api-guidelines.md` §6); a code in the tables is the `detail_code`. **new**
marks a code not in `locales/en.json` today, **kept** one that is. Every new code has its message in
`locales/en.json` and `locales/de.json` under the code as key (§14).

## 1. What the contract must respect

| # | Fact | Read at | Consequence |
|---|---|---|---|
| F-1 | A level's name is a person's content: "never logged, never a problem parameter, and hashed in the audit trail". | `core/domain/model/work/StructureSettings.go:150-152` | A refusal carries the level **key** (`level`, `parent_level`, `child_level`); the client resolves the key to the name through `GET /levels` and the ladder in force and puts the name into the message. MCP and `hubctl` show the key. |
| F-2 | There is no permission `MANAGE_SETTINGS`. The catalogue is READ, WRITE_ITEMS, STRUCTURE, MANAGE_MEMBERS, AUTOMATION, DELETE_CONTAINER, READ_CONFIGURATION, AUDIT_READ, COMMENT, WRITE_ASSIGNED, REQUEST, APPROVE_TIME, MANAGE_COSTS. | `core/domain/service/Authorization.go:27-62`; `PermissionCatalogue.go:19-33`; `servicedesk/Desk.go:116-121` | Business calendars are written with STRUCTURE at the workspace or at the hub (§7.4). |
| F-3 | `level` already means the **shape** in `EntryType.level` (`openapi.yaml:34396`), `EntryTypeCreate.level` (`:34558`), `ReferenceTarget.level` (`:33875`) and the data feed's `Level` (`:39579`; `presentation/odata/OData.go:56`, filled from `item.Type` at `presentation/rest/DataFeedController.go:70`). `EntryHidden.level` is a boolean (`:40182`). | — | Where `level` is taken, the key travels as `level_key` (OData `LevelKey`); on `WorkItem`, events and the query language it is `level`. |
| F-4 | The structure setting is keyed by item type: `levels[].type` with "a level may not appear twice", `fields` and `entry_types` keyed by type, the preview likewise; `levels` allows `maxItems: 16`. | `openapi.yaml:37003-37023, 37048-37074, 37199-37218, 37011` | A new member `ladder[]` carries the full truth; the old members stay, filled from the system levels (§5, C-3). |
| F-5 | `dropItemOnColumn` is behind Workflows. | `core/application/service/work/DropItemOnColumn.go:151` | The writing drop is a new base operation (§7). |
| F-6 | `WorkItem.counts.parts / parts_done` exist and count direct tree children without a reader filter. | `openapi.yaml:40064-40075`; `db/queries/Structure.sql:352` | Progress is a new member `progress`; `counts` stays as it is. |
| F-7 | No CloudEvent exists for a module switch, a level or an entry type; they write an audit entry and a change record. | `core/domain/event/EventType.go:22-328`; `setting/Modules.go:430-451` | None is added (concept §15 item 4). |

## 2. Levels (`/levels`)

Precedent: `/entry-types` (`openapi.yaml:18326-18530`; `workflow/EntryTypes.go:49, 465-475`):
same permissions, token scopes (`items:read` to read, `workspace:manage` to write), audit, change
record, no event.

```yaml
paths:
  /levels:
    get:
      tags: [structure]
      operationId: listLevels
      x-hubtask-rest: generated
      x-hubtask-cli: "level ls"
      summary: The workspace's levels in rank order
      description: >
        Every level of the workspace in its rank order: the three system levels (`task`,
        `work_package`, `activity`) whether or not the workspace changed them, its own levels, and
        with `hub_id` that hub's own levels where the caller may read the hub. Any member reads it.
        With `include_archived` the archived levels follow, a page at a time.
      parameters:
        - { name: hub_id, in: query, schema: { type: string, format: uuid } }
        - { name: include_archived, in: query, schema: { type: boolean, default: false } }
        - { $ref: "#/components/parameters/Cursor" }
        - { $ref: "#/components/parameters/Limit" }
      responses:
        "200":
          headers: { ETag: { schema: { type: string } } }
          content: { application/json: { schema: { $ref: "#/components/schemas/LevelList" } } }
        "4XX": { $ref: "#/components/responses/Problem" }
    post:
      tags: [structure]
      operationId: createLevel
      x-hubtask-rest: generated
      x-hubtask-cli: "level create"
      summary: Add a level of the workspace's own, or of a hub's own
      parameters: [ { $ref: "#/components/parameters/IdempotencyKey" } ]
      requestBody: { required: true, content: { application/json: { schema: { $ref: "#/components/schemas/LevelCreate" } } } }
      responses:
        "201":
          headers: { ETag: { schema: { type: string } } }
          content: { application/json: { schema: { $ref: "#/components/schemas/Level" } } }
        "4XX": { $ref: "#/components/responses/Problem" }
  /levels/{key}:
    parameters:
      - { name: key, in: path, required: true, schema: { type: string, pattern: "^[a-z][a-z0-9_]{0,49}$" } }
    patch:
      tags: [structure]
      operationId: changeLevel
      x-hubtask-rest: generated
      x-hubtask-cli: "level set"
      parameters: [ { $ref: "#/components/parameters/IfMatch" } ]
      requestBody: { required: true, content: { application/merge-patch+json: { schema: { $ref: "#/components/schemas/LevelChange" } } } }
      responses:
        "200":
          headers: { ETag: { schema: { type: string } } }
          content: { application/json: { schema: { $ref: "#/components/schemas/Level" } } }
        "4XX": { $ref: "#/components/responses/Problem" }
    delete:
      tags: [structure]
      operationId: deleteLevel
      x-hubtask-rest: generated
      x-hubtask-cli: "level rm"
      responses:
        "204": { description: Deleted }
        "4XX": { $ref: "#/components/responses/Problem" }
  /levels/{key}:change-preview:
    parameters:
      - { name: key, in: path, required: true, schema: { type: string, pattern: "^[a-z][a-z0-9_]{0,49}$" } }
    post:
      tags: [structure]
      operationId: previewLevelChange
      x-hubtask-rest: generated
      x-hubtask-cli: "level preview"
      summary: What a change of rank would break, without writing
      requestBody: { required: true, content: { application/json: { schema: { $ref: "#/components/schemas/LevelChange" } } } }
      responses:
        "200": { content: { application/json: { schema: { $ref: "#/components/schemas/LevelChangePreview" } } } }
        "4XX": { $ref: "#/components/responses/Problem" }

components:
  schemas:
    Level:
      type: object
      required: [key, system, shape, name, icon, rank, children, standalone, nests, board, archived, version]
      properties:
        key: { type: string, pattern: "^[a-z][a-z0-9_]{0,49}$" }
        system: { type: boolean, description: "task, work_package or activity: never deleted, shape fixed." }
        shape: { $ref: "#/components/schemas/ItemType" }
        name: { type: [string, "null"], maxLength: 60, description: "Null on a system level nobody named; the client then shows its own word." }
        plural_name: { type: [string, "null"], maxLength: 60 }
        translations:
          type: object
          maxProperties: 20
          additionalProperties:
            type: object
            properties:
              name: { type: string, maxLength: 60 }
              plural_name: { type: string, maxLength: 60 }
        icon: { type: string, pattern: "^[a-z][a-z0-9-]{0,39}$" }
        rank: { type: integer, minimum: 0, description: "Position in the workspace's one rank order among the levels the caller may read, 0 highest; computed at read." }
        children: { type: array, maxItems: 30, items: { type: string }, description: "Level keys allowed directly under it - the workspace's answer; a ladder may decide differently for its place." }
        standalone: { type: boolean }
        nests: { type: integer, minimum: 0, maximum: 11, description: "How many times it may stand under its own level; 0 is not at all." }
        board: { type: boolean, description: "The workspace's answer whether its entries stand in columns; only a TASK level." }
        hub_id: { type: [string, "null"], format: uuid }
        archived: { type: boolean }
        version: { type: integer, description: "0 for a system level of a workspace that has no level of its own yet." }
    LevelCreate:
      type: object
      required: [key, shape, name, icon, position]
      properties:
        key: { type: string, pattern: "^[a-z][a-z0-9_]{0,49}$" }
        shape: { $ref: "#/components/schemas/ItemType" }
        name: { type: string, minLength: 1, maxLength: 60 }
        plural_name: { type: string, minLength: 1, maxLength: 60 }
        translations: { $ref: "#/components/schemas/Level/properties/translations" }
        icon: { type: string, pattern: "^[a-z][a-z0-9-]{0,39}$" }
        position: { type: integer, minimum: 0, description: "The rank to insert at: above, between or below (L-9)." }
        children: { type: array, maxItems: 30, items: { type: string } }
        standalone: { type: boolean, default: false }
        nests: { type: integer, minimum: 0, maximum: 11, default: 0 }
        board: { type: boolean, default: false }
        hub_id: { type: string, format: uuid }
    LevelChange:
      type: object
      description: JSON Merge Patch. `key`, `shape` and `hub_id` are fixed once made.
      properties:
        name: { type: [string, "null"], maxLength: 60 }
        plural_name: { type: [string, "null"], maxLength: 60 }
        translations: { $ref: "#/components/schemas/Level/properties/translations" }
        icon: { type: string, pattern: "^[a-z][a-z0-9-]{0,39}$" }
        position: { type: integer, minimum: 0 }
        children: { type: array, maxItems: 30, items: { type: string } }
        standalone: { type: boolean }
        nests: { type: integer, minimum: 0, maximum: 11 }
        board: { type: boolean }
        archived: { type: boolean }
    LevelChangePreview:
      type: object
      required: [parents_broken, ladders_broken]
      properties:
        parents_broken: { type: integer, minimum: 0, description: "Entries whose parent in another place would no longer rank higher." }
        ladders_broken: { type: integer, minimum: 0, description: "Ladders whose children would point upwards." }
    LevelList:
      type: object
      required: [data]
      properties:
        data: { type: array, maxItems: 100, items: { $ref: "#/components/schemas/Level" }, description: "At most 30 levels in use; archived ones follow when asked." }
        page: { $ref: "#/components/schemas/PageInfo" }
```

Example: `POST /levels {"key":"epic","shape":"TASK","name":"Epic","plural_name":"Epics","icon":"layers","position":0,"children":["task"],"standalone":true,"board":false}`.

| Operation | Descriptor | Permission | Gate | ETag / idempotency | Problem codes |
|---|---|---|---|---|---|
| `listLevels` | `ListLevels` | any member of the workspace (`access.Request.AnyMember`, T-33); a hub's levels with READ at that hub, else left out | none | strong ETag over the list | `auth.*`, `access.insufficient_scope` |
| `createLevel` | `CreateLevel` | STRUCTURE at the workspace, or at `hub_id` | `WORKFLOWS` + option `module.workflows.own_levels` in use at the hub named or allowed at the workspace | `Idempotency-Key`; answers the ETag `version` | `module.off`, `module.option_off`, `levels.key_malformed`, `levels.key_reserved`, `levels.key_taken`, `levels.name_empty`, `levels.name_too_long`, `levels.name_malformed`, `levels.icon_malformed`, `levels.hub_unknown`, `levels.unknown` (a `children` key), `levels.shape_order`, `levels.rank_order`, `levels.workspace_full`, `levels.hub_full`, `levels.bound`, `structure.board_level_invalid` (`board` on a non-TASK level), `levels.release_incomplete` |
| `changeLevel` | `ChangeLevel` | as create, at the level's place | own levels: as create. A system level's `name`, `plural_name`, `translations`, `icon` and `position`: no option (the presets name system levels in the base) | `If-Match` → 409 `version_conflict` | `levels.not_found`, `levels.update_empty`, `levels.fixed`, `levels.system_rank`, `levels.system_not_archivable`, `levels.shape_order`, `levels.rank_order`, `levels.rank_breaks_parents`, `levels.unknown`, `levels.in_ladder` (archiving while a ladder names it), `levels.workspace_full` (taking a level out of the archive), the name and icon codes of create, `levels.release_incomplete`, `module.option_off` |
| `deleteLevel` | `DeleteLevel` | as create | as create | none (a repeated DELETE answers 404) | `levels.not_found`, `levels.system_not_deletable`, `levels.in_use` (an entry — trashed included —, an entry type, a ladder or a saved view names it; it is archived instead, P-03), `module.option_off` |
| `previewLevelChange` | `PreviewLevelChange` | as `changeLevel` | as `changeLevel` | none, writes nothing | as `changeLevel` except `version_conflict` and `levels.rank_breaks_parents` |

Bounds (L-1): 30 levels in use per workspace, the three system levels and every hub's levels
included; an archived level does not count (`levels.workspace_full`, decided). A hub keeps at most
10 levels of its own (`levels.hub_full`, decided). Two catalogue settings of kind `COUNT` at
`INSTANCE` and `PLAN`, `may: TIGHTEN`: `structure.max_levels` (at most 30) and
`structure.max_ladder` (at most 8); a write above them is refused `levels.bound`. Keys are unique
across the workspace, its hubs and its entry types: `createLevel` refuses a key an entry type holds
(`levels.key_taken`) and `createEntryType` refuses a key a level holds (`entry_types.key_taken`,
kept) — even where the caller cannot read the hub that holds it, as entry types do today, an
accepted disclosure ([`security-performance.md`](./security-performance.md) §3). A workspace
without a level of its own reads its three system levels with `version: 0`; its first
`createLevel` writes their rows ([`data.md`](./data.md) §4.1).

**A collection moved to another hub** (`moveContainer`) is refused `levels.hub_bound` (new, 409)
where an entry of it or its ladder names a level of the old hub's own.

## 3. The entry

### 3.1 `WorkItem`, `WorkItemCreate`

```yaml
WorkItem:
  properties:
    level:
      type: string
      readOnly: true
      description: >
        The key of the entry's level (GET /levels); the system level of its shape (`task`,
        `work_package`, `activity`) where it was stored without one. Always present.
    part_of:
      oneOf: [ { $ref: "#/components/schemas/EntryParentRef" }, { type: "null" } ]
      readOnly: true
      description: >
        The parent in another place, as the reader may see it. Out of reach it carries
        `available: false` and nothing else - no id. Null where there is none. Always on
        GET /items/{id}; on a query with `expand: ["part_of"]`.
    rollup_truncated:
      type: boolean
      readOnly: true
      description: "True where the entry has more than 10 000 entries below it: `rollup` covers the first 10 000."
    progress:
      $ref: "#/components/schemas/EntryProgress"
EntryParentRef:
  type: object
  required: [available]
  properties:
    id: { type: string, format: uuid, description: "Only where available." }
    available: { type: boolean, description: "False for a parent that is not there or out of reach - the two read alike." }
    title: { type: string }
    collection_id: { type: string, format: uuid }
    hub_id: { type: string, format: uuid }
    type: { $ref: "#/components/schemas/ItemType" }
    level: { type: string }
    status: { type: [string, "null"] }
    is_completed: { type: boolean }
    trashed: { type: boolean }
    hidden: { type: boolean, description: "Its level is hidden where it stands." }
    progress: { $ref: "#/components/schemas/EntryProgress" }
EntryProgress:
  type: object
  readOnly: true
  required: [done, total]
  description: >
    How many of the entry's children in the tree and its parts in other places, one level down,
    neither archived nor trashed, are done - counting only those the reader may read. Computed at
    the read, never stored or synchronised. With `expand: ["progress"]`; on GET /items/{id} always.
  properties:
    done: { type: integer, minimum: 0 }
    total: { type: integer, minimum: 0 }
WorkItemCreate:
  properties:
    level:
      type: string
      pattern: "^[a-z][a-z0-9_]{0,49}$"
      description: >
        A level of the collection's ladder, of the shape `type` names. Omitted: under a parent the
        first level the ladder allows there for that shape; without one the ladder's first
        standalone level of that shape. An old client's `type: TASK` lands there.
    part_of_id:
      type: [string, "null"]
      format: uuid
      description: A parent in another place, set in the same transaction. Not together with `parent_id`.
```

`type` stays **required** (no generated-client change); a `level` of another shape is refused
`items.level_shape_differs`. `updateWorkItem` gains nothing: a change of level is §3.3.

**`createWorkItem` codes, complete:** `items.level_shape_differs`, `items.level_unknown`,
`items.level_not_offered` (the ladder in force does not offer it), `items.level_required`,
`items.parent_type_invalid` (kept), `items.parent_item_required` (kept), `items.nesting_too_deep`,
`items.depth_exceeded` (kept, `maximum` = 12), `items.parent_not_in_collection` (kept),
`items.parent_trashed`, `items.parent_archived` (kept, 409), `items.parent_has_part_of` (both
`parent_id` and `part_of_id` sent), every code of §3.4 for `part_of_id`, `entry_types.not_offered`
(kept), `capability_not_supported` (kept), `module.option_off` (an `entry_type` other than a
system type's key where Workflows' *Types and forms* is not in use at the collection, §7.3).

Placement refusals keep their parameters `item_type`, `parent_type`, `maximum` and gain `level`,
`parent_level` (keys). The messages in `locales/` change from a select over the three shapes to
`{level}` and `{parent_level}`, which the client fills with the level's name (F-1); the `item_type`
select stays the fallback where the client knows no name (§14).

**`moveWorkItem`** (`POST /items/{id}:move`, `openapi.yaml:21590-21641`): the body gains
`target_level` (optional; the default rule above applies to the moved root). Each descendant keeps
its level and is checked against the target's ladder. Codes: the placement codes above,
`items.parent_is_self`, `items.parent_in_own_subtree` (kept), `items.parent_has_part_of` (moving
under a tree parent while `part_of` is set), `entry_types.not_offered` (kept),
`items.level_not_offered` (a descendant's level the target ladder lacks: refused, never hidden),
`links.part_of_level` (a changed level that no longer ranks below its parent in another place, or
above a part naming it).

**Bulk:** `BulkOperation.op` gains `CHANGE_LEVEL` and `SET_PART_OF` (additive request enum values),
each with the body of §3.3 and §3.4.

### 3.2 `EntryType.level_key`

```yaml
EntryType:       { properties: { level_key: { type: [string, "null"], description: "The level the type sits on; null for a type usable on every level of `level`'s shape." } } }
EntryTypeCreate: { properties: { level_key: { type: string, pattern: "^[a-z][a-z0-9_]{0,49}$" } } }
```

`level_key` is fixed after create, like `level` (config `types` section `fixed`,
`config/Sections.go:157`). Codes: `entry_types.level_key_shape` (new: the level's shape differs
from `level`), `levels.unknown`. `allowed_children` keeps its meaning — the types allowed directly
under it — and "directly under" now follows the ladder's `children`
(`workflow/EntryTypes.go:441-450`).

### 3.3 `changeEntryLevel`

```yaml
/items/{itemId}/level:
  parameters: [ { $ref: "#/components/parameters/ItemId" } ]
  put:
    tags: [items]
    operationId: changeEntryLevel
    x-hubtask-rest: generated
    x-hubtask-rest-answer: workItemResponse
    x-hubtask-cli: "item level"
    summary: Move an entry to another level of the same shape
    parameters: [ { $ref: "#/components/parameters/IfMatch" } ]
    requestBody:
      required: true
      content:
        application/json:
          schema: { type: object, required: [level], properties: { level: { type: string, pattern: "^[a-z][a-z0-9_]{0,49}$" } } }
    responses:
      "200":
        headers: { ETag: { schema: { type: string } } }
        content: { application/json: { schema: { $ref: "#/components/schemas/WorkItem" } } }
      "4XX": { $ref: "#/components/responses/Problem" }
```

PUT, so a repeat is harmless: the same level answers 200 with no write and no event. Permission
WRITE_ITEMS on the entry, scope `items:write`; no module gate (base). Online only (§16). Writes
`work_item.level` and nothing else. The entry keeps its type when the type's `level_key` is null
or equals the target; otherwise it is refused `entry_types.not_offered` naming the type, and the
caller changes the type first. Codes: `items.level_shape_differs`, `items.level_unknown`,
`items.level_not_offered`, `items.parent_type_invalid`, `items.parent_item_required`,
`items.nesting_too_deep`, `items.level_refuses_children` (a child's level is not in the target's
`children`), `links.part_of_level` (the target no longer ranks below the entry's parent in another
place, or no longer above a part naming the entry — checked both ways on every path that changes a
level), `entry_types.not_offered`, `items.level_hidden` (kept), `version_conflict`,
`items.not_found`, `levels.release_incomplete` (a target that is a level of the workspace's own
before the floor).

### 3.4 The parent in another place

The parent in another place is the column `work_item.part_of_id` ([`data.md`](./data.md) §4.3),
not a link: `entry_link.own_type` cannot hold a seventh system type without a table rewrite. The
codes keep the names the concept and UC-WRK-48 give them.

```yaml
/items/{itemId}/part-of:
  parameters: [ { $ref: "#/components/parameters/ItemId" } ]
  put:
    tags: [items]
    operationId: setEntryPartOf
    x-hubtask-rest: generated
    x-hubtask-rest-answer: workItemResponse
    x-hubtask-cli: "item part-of"
    summary: Give an entry a parent in another place
    parameters: [ { $ref: "#/components/parameters/IfMatch" } ]
    requestBody:
      required: true
      content:
        application/json:
          schema: { type: object, required: [parent_id], properties: { parent_id: { type: string, format: uuid } } }
    responses:
      "200": { headers: { ETag: { schema: { type: string } } }, content: { application/json: { schema: { $ref: "#/components/schemas/WorkItem" } } } }
      "4XX": { $ref: "#/components/responses/Problem" }
  delete:
    tags: [items]
    operationId: clearEntryPartOf
    x-hubtask-rest: generated
    x-hubtask-rest-answer: workItemResponse
    x-hubtask-cli: "item part-of-clear"
    parameters: [ { $ref: "#/components/parameters/IfMatch" } ]
    responses:
      "200": { headers: { ETag: { schema: { type: string } } }, content: { application/json: { schema: { $ref: "#/components/schemas/WorkItem" } } } }
      "4XX": { $ref: "#/components/responses/Problem" }
/items/{itemId}/parts:
  parameters: [ { $ref: "#/components/parameters/ItemId" } ]
  get:
    tags: [items]
    operationId: listEntryParts
    x-hubtask-rest: generated
    x-hubtask-cli: "item parts"
    summary: The parts of an entry in other places, as the reader may see them
    parameters: [ { $ref: "#/components/parameters/Cursor" }, { $ref: "#/components/parameters/Limit" } ]
    responses:
      "200": { content: { application/json: { schema: { $ref: "#/components/schemas/WorkItemPage" } } } }
      "4XX": { $ref: "#/components/responses/Problem" }
```

| Operation | Permission | Codes |
|---|---|---|
| `setEntryPartOf` | WRITE_ITEMS on the child's collection **and** READ on the parent, asked as one batch (`work/Links.go:259-280` pattern). An unreadable parent answers 404 `items.not_found` before any other check, so no rank or loop is learnt of an unseen entry | `items.not_found`, `links.cardinality` (kept, 409: the child already has another parent in another place — clear it first; the same parent again answers 200 without a write), `links.cycle` (kept, 409, names no entry; also a walk over tree parents and parents in other places that has not ended after 30 steps), `links.part_of_level` (the parent's level does not rank strictly higher), `links.part_of_has_parent` (the child has a tree parent), `links.part_of_same_collection` (parent and child in one collection: the tree parent is the parent there), `items.parent_trashed` (kept), `version_conflict`, `levels.release_incomplete` (before the floor: an older binary's move would break the row's CHECK) |
| `clearEntryPartOf` | WRITE_ITEMS on the child's collection | `items.not_found`, `version_conflict`; no parent set answers 200 without a write |
| `listEntryParts` | READ on the parent; each part answered only where the reader may read its collection | `items.not_found` |

A part's `part_of` reads the parent trashed (`trashed: true`) while the parent is in the trash, and
as before once restored; a hard delete clears it and writes a history line on the part.

## 4. The ladder in the structure setting

The decision on C-3: nothing a released client reads changes in a workspace that changed nothing.

```yaml
StructureSettings:
  properties:
    levels:        # kept: maxItems 16, `type` unique; filled from the system levels of the ladder
    fields:        # kept: keyed by TASK / WORK_PACKAGE / ACTIVITY, filled from the system levels
    entry_types:   # kept: keyed by the three shapes, filled from the system levels
    ladder:
      type: array
      minItems: 1
      maxItems: 8
      description: >
        The place's ladder in the workspace's rank order: every level it works with and what it
        says. The full truth; `levels`, `fields` and `entry_types` show its system levels only.
      items: { $ref: "#/components/schemas/LadderLevel" }
    board_placing:
      type: boolean
      readOnly: true
      description: >
        True while the entries of a new board level are being placed in the columns; until then
        the board shows them in Without column.
LadderLevel:
  type: object
  required: [key, shape]
  properties:
    key: { type: string, pattern: "^[a-z][a-z0-9_]{0,49}$" }
    shape: { $ref: "#/components/schemas/ItemType" }
    name: { type: [string, "null"], maxLength: 60, description: "The level's name for this place." }
    plural_name: { type: [string, "null"], maxLength: 60, description: "The plural of that name." }
    done_name: { type: [string, "null"], maxLength: 60 }
    children: { type: array, maxItems: 8, items: { type: string } }
    standalone: { type: boolean }
    nests: { type: integer, minimum: 0, maximum: 11 }
    board: { type: boolean, description: "Exactly one level of a ladder; of shape TASK." }
    fields: { $ref: "#/components/schemas/LevelFields" }
    entry_types: { type: array, items: { type: string } }
StructureChange:
  properties:
    removed_levels:
      type: object
      description: Per level removed from a ladder with entries, HIDE or the key of a level to move them to (L-8).
      additionalProperties: { type: string }
StructurePreview:
  properties:
    ladder: { type: array, items: { $ref: "#/components/schemas/LadderLevel" } }
    board:
      type: object
      required: [leaving, entering]
      properties: { leaving: { type: integer, minimum: 0 }, entering: { type: integer, minimum: 0 } }
    relevel:
      type: array
      description: Per removed level, what it reaches and what Move to does ("Existing tasks become - Story").
      items:
        type: object
        required: [from, to, entries, children]
        properties:
          from: { type: string }
          to: { type: [string, "null"], description: "Null for Hide." }
          entries: { type: integer }
          children: { type: integer }
```

**Reads.** `levels`, `fields` and `entry_types` list the ladder's system levels, keyed and shaped
exactly as today; `ladder` lists every level. A workspace that changed nothing reads exactly
today's answer plus `ladder`.

**Writes** (`setWorkspaceStructure`, `setContainerStructure` and both previews,
`openapi.yaml:18256-18324, 20328-20393`): a write with the old members is accepted while the place's
ladder holds only system levels and translated into `ladder`. Once the ladder holds a level of the
workspace's own, a write with the old members is refused `structure.ladder_required` (409). A
request carrying `ladder` and one of the old members together is refused the same way. The lock
keys `fields.<TYPE>.<CAP>` keep resolving as the system levels'; a level of the workspace's own
locks as `fields.<level>.<CAP>` (71 call sites, concept §10.3).

**Codes, complete:** `levels.ladder_too_long`, `levels.shape_order`, `levels.rank_order`,
`levels.unknown`, `levels.move_refuses_children`, `links.part_of_level` (*Move to* a level that
breaks the rank of a moved entry's parent in another place or parts), `levels.release_incomplete`,
`structure.board_level_invalid` (none, two, or not TASK), `structure.ladder_required`,
`structure.levels_not_closed` (kept, for an old-member write), `structure.level_name_invalid`
(kept), `structure.setting_locked` (kept), `structure.widens` and `capability_not_supported`
(kept), `structure.figure_not_offered` (kept), `module.option_off` (a ladder naming a level of the
workspace's own where *Own levels* is not in use; system levels and presets stay ungated),
`version_conflict`.

**A change of the board level** commits the ladder first, with `board_placing: true`; the
placement — `ClearBoardColumns` on the old level, then `PlaceUnplaced` or `PlaceByStatus`
(`core/application/repository/work/Port.go:830-844`) on the new — runs as a job over a cursor in
batches of 500, each batch its own transaction, retried from the cursor on failure, and the last
batch sets `board_placing` back to false (decided; [`application.md`](./application.md) §2.2).
Until then the board shows the new level's unplaced entries in *Without column*. Under a workflow
the new level is placed by status. A change that reaches at most 2 500 entries runs the batches
inline and answers `200` with `board_placing: false`, within SLO-3 (measured in stage S1); a larger
one answers `202` with `/jobs/{id}`, as `narrowing: FLATTEN` does. *Move to* of L-8 takes the same
bound. `GET /meta/capabilities` names it in `limits.max_relevel_sync` (2500).

**Presets** (`/presets`, `openapi.yaml:19928-20000`): `Preset.key` unchanged. *List* and *Tasks*
offer every layout with `default: LIST_COLLAPSED` (concept §7.4); every preset names `key`,
`standalone` and `board` on its rungs. This changes a default (C-4).

## 5. Views and the query language

Additions to the catalogue (`core/domain/model/view/Field.go`), each listed in
`GET /meta/capabilities` `query_fields` except `ancestor.<key>`, which is a family like
`custom_fields.<key>`:

| Field | Kind | Operators | Sort | Group | Note |
|---|---|---|---|---|---|
| `level` | string | EQ, NEQ, IN, NOT_IN | no | yes | bound as a parameter; a key no level has matches nothing; groups in rank order |
| `parent` | id | EQ, IN, IS_NULL | no | yes | the tree parent, else the parent in another place |
| `ancestor.<key>` | id | EQ, IN, IS_NULL | no | yes | the nearest ancestor on that level, through the tree and one `part_of` hop |
| `parent_id` | kept | kept | | **now groupable** | |
| `labels` | kept | kept | | **now groupable**: an entry stands in every group of its labels | |
| `due_bucket` | enum `OVERDUE, TODAY, THIS_WEEK, LATER, NONE` | EQ, IN | no | yes | the reader's zone; the week ends on its last working day by the hub's own business calendar where the hub has one, else by the workspace's working hours (decided) |
| `custom_fields.<key>` of `SELECT`, `MULTI_SELECT` | kept | kept | | **now groupable**; `MULTI_SELECT` as labels | today refused `query.field_not_groupable` by `Spec.Shaped` |

Query keys: `level:` maps to `level`; `parent:` keeps meaning `parent_id`; `parent.any:` maps to
`parent` (`view/QueryCatalogue.go:40, 46`).

```yaml
ItemQuery:
  properties:
    group_by:
      properties:
        groups_cursor: { type: [string, "null"], description: "Continues the groups after the last one answered." }
    with_ancestors:
      type: boolean
      default: false
      description: >
        The tree: also answers every ancestor of a row the filter keeps, within the scope and the
        reader's sight, marked `matched: false`. At most 200 ancestors a page.
    rollup:
      type: array
      maxItems: 4
      items:
        type: object
        required: [function, field]
        properties:
          function: { type: string, enum: [SUM, MIN, MAX] }
          field: { type: string, description: "custom_fields.<key> of a number, money or duration; start_at; due_at." }
ItemQueryGroup:
  properties:
    head:
      oneOf: [ { $ref: "#/components/schemas/EntryParentRef" }, { type: "null" } ]
      description: >
        Grouped by `parent`, `parent_id` or `ancestor.<key>`: the parent as the reader may see it,
        with `progress`. A parent out of reach is not a group of its own: all such entries stand in
        one group with key `UNAVAILABLE` and no head, last before the group of entries without one.
ItemQueryResult:
  properties:
    groups_page: { $ref: "#/components/schemas/PageInfo" }
WorkItem:
  properties:
    matched: { type: boolean, description: "False for an ancestor answered by with_ancestors only." }
    rollup: { type: object, additionalProperties: { type: [string, "null"], description: "A decimal, a moment, or null." }, description: "Per `FUNCTION:field` asked; a sum is a decimal string, as aggregateItems answers it, so that money keeps its digits." }
```

Grouped by `parent`, `parent_id`, `ancestor.<key>` or `labels`, a response holds at most 200
groups (`MaxGroups`); `groups_page.next` continues them. The groups come in the order of their head
(its position in its collection) or of the labels; the cursor holds the last group answered;
*Not available* and *Without <level>* come once, after the last keyed group, on the page whose
`next` is null; no snapshot is promised between pages ([`data.md`](./data.md) §8.3).
*Without <level>* holds the entries with no ancestor on that level at all. The sums of `rollup`
count at most 10 000 entries below each; above, the entry answers `rollup_truncated: true`. `expand` gains `progress` and `part_of`.
Codes: `query.field_unknown`, `query.field_not_groupable`, `query.operator_unsupported`,
`query.filter_too_expensive` (kept; `parent` and `ancestor.*` cost 2), `query.rollup_field_invalid`
(new), `query.ancestors_too_many` (new: more than 200 ancestors on one page — a smaller page
answers). `aggregateItems` (`openapi.yaml:20825-20858`) takes the same new groupable fields.

**`SavedView`** (`openapi.yaml:37693-37760`): no new required member and no new refusal. The level
a view lists is the `level` leaf of its `query`; `grouping.field` and `lanes_by` may name the new
groupable fields. A saved view keeps any layout, as today; `structure.views.offered` governs only
what the view bar's ＋ offers (decided). The tree is `layout: LIST_EXPANDED` with
`query.with_ancestors: true`; no new layout value, and `StructureViews` stays five long.

## 6. A board beside a list

### 6.1 The writing drop

```yaml
/items/{itemId}:drop-on-group:
  parameters: [ { $ref: "#/components/parameters/ItemId" } ]
  post:
    tags: [items]
    operationId: dropItemOnGroup
    x-hubtask-rest: generated
    x-hubtask-rest-answer: workItemResponse
    x-hubtask-cli: "item drop-group"
    parameters: [ { $ref: "#/components/parameters/IfMatch" }, { $ref: "#/components/parameters/IdempotencyKey" } ]
    requestBody:
      required: true
      content:
        application/json:
          schema:
            type: object
            required: [field, to]
            properties:
              field: { type: string, description: "is_completed, assignee_id, labels, due_bucket, custom_fields.<key>, parent, entry_type." }
              from: { type: [string, "null"], description: "The group it came from; labels and MULTI_SELECT remove it." }
              to: { type: [string, "null"], description: "The group it lands in; null for the group without a value." }
    responses:
      "200": { headers: { ETag: { schema: { type: string } } }, content: { application/json: { schema: { $ref: "#/components/schemas/WorkItem" } } } }
      "4XX": { $ref: "#/components/responses/Problem" }
```

Base: no module. The operation asks READ on the entry and dispatches through the registry to the
entry's own operation, which asks its own permission, writes its own history and event and refuses
with its own code (concept §7.4): `is_completed` → complete or reopen; `assignee_id` → assign or
unassign; `labels` and `MULTI_SELECT` → add the target's value and remove the source's, in one
transaction; `due_bucket` `TODAY` → today in the reader's zone, `THIS_WEEK` → the week's last
working day by the hub's own business calendar where it has one, else by the workspace's working
hours (decided), `NONE` → clear; `custom_fields.<key>`
`SELECT` → set; `parent` → `moveWorkItem` inside the collection, `setEntryPartOf` for a parent in
another collection, clear (`moveWorkItem` to no parent, or `clearEntryPartOf`) for the group
without a parent; `entry_type` → `setItemEntryType`. Codes: `board.drop_not_writable` (new; params
`field`, `group`: `OVERDUE`, `LATER`, `UNAVAILABLE`, or a field the drop cannot write) and every
code of the dispatched operation unchanged. `dropItemOnColumn` stays Workflows'.

### 6.2 Columns as the list's structure

| Operation | Path | Permission | Codes |
|---|---|---|---|
| `addColumns` (new) | `POST /containers/{containerId}/columns:add` | STRUCTURE at the collection | `board.workflow_runs` (kept), `board.columns_exist` (new, 409) |
| `removeColumns` (new) | `POST /containers/{containerId}/columns:remove` | STRUCTURE at the collection | `board.workflow_runs` (kept), `board.no_columns` (new, 409) |
| `switchBoard` (kept, deprecated) | `POST /containers/{id}/board:switch` (`openapi.yaml:21122-21156`) | as today | as today; its L0↔L1 path now adds or removes columns and no longer sets a layout. The description says "Deprecated: use columns:add and columns:remove" |

Neither touches `structure.views` or a saved view. Both take `IdempotencyKey` and answer the
`Container`; `addColumns` above `limits.max_relevel_sync` entries answers `202` with the `JobRef` of
the board placement, as a structure write does (§4).

## 7. Products and options

### 7.1 Schemas

```yaml
Module:
  enum: [WORKFLOWS, PLANNING, KNOWLEDGE, POSTS, WHITEBOARD, SERVICE_DESK, ASSETS, TIME, GOALS, INSIGHT, AGENTS]
ModuleOptionValue:
  type: string
  description: >
    ON (allowed, in the standard set) and AVAILABLE (allowed, not in it) at the installation, a plan
    and the workspace; ON and OFF at a hub and a collection, which only narrow. OFF above a hub is
    not allowed.
  enum: ["ON", AVAILABLE, "OFF"]
ModuleOption:
  type: object
  required: [module, option, setting, kind, collection, standard, needs, value, "on", source]
  properties:
    module: { $ref: "#/components/schemas/Module" }
    option: { type: string, pattern: "^[a-z][a-z0-9_]{0,49}$", examples: [approvals] }
    setting: { type: string, description: "Its catalogue key: module.workflows.approvals, knowledge.public_links, ..." }
    kind: { type: string, enum: [CHOICE, FLAG], description: "FLAG for the four options whose key is an existing flag." }
    collection: { type: boolean, description: "A collection may leave it out." }
    standard: { type: boolean, description: "Hubtask's own default: in the standard set." }
    needs: { type: array, items: { type: string }, description: "What it needs, as `module.option` or `MODULE`." }
    value: { oneOf: [ { $ref: "#/components/schemas/ModuleOptionValue" }, { type: boolean } ] }
    "on": { type: boolean, description: "In use at the place asked." }
    source: { $ref: "#/components/schemas/SettingSource" }
    locked_by: { $ref: "#/components/schemas/SettingSource" }
    locked_by_person: { type: string, format: uuid }
    storable:
      type: array
      items: { $ref: "#/components/schemas/ModuleOptionValue" }
      description: >
        The values the place may store under what the levels above leave: none where one of them
        locked it, OFF alone where one switched it off. Absent for a flag.
ModuleOptionList:
  type: object
  required: [data]
  properties: { data: { type: array, items: { $ref: "#/components/schemas/ModuleOption" } } }
ModuleState:
  properties:
    options: { type: array, items: { $ref: "#/components/schemas/ModuleOption" } }
    bundle: { type: [string, "null"], description: "The template@version that switched it on here, where one did." }
    hubs_using: { type: integer, minimum: 0, readOnly: true, description: "At the workspace: how many of its hubs use the product." }
ModulesOn:
  properties:
    options_on: { type: array, items: { type: string }, description: "The options in use, as `module.option`." }
ModuleOptionSwitch:
  type: object
  required: [value]
  properties:
    value: { type: string, enum: ["ON", AVAILABLE, "OFF", INHERIT] }
    hub_id: { type: string, format: uuid }
    collection_id: { type: string, format: uuid }
    hub_ids: { type: array, maxItems: 200, items: { type: string, format: uuid } }
ModuleStandardSet:
  type: object
  required: [options]
  properties:
    options:
      type: object
      additionalProperties: { type: string, enum: ["ON", AVAILABLE] }
```

### 7.2 Operations

```yaml
/tenant/modules/{module}/options:
  get:  { operationId: listModuleOptions, x-hubtask-cli: "module options", parameters: [hub_id, collection_id (query)], 200: ModuleOptionList }
/tenant/modules/{module}/options/{option}:
  put:  { operationId: setModuleOption, x-hubtask-cli: "module option", parameters: [IdempotencyKey], requestBody: ModuleOptionSwitch, 200: ModuleOptionList }
/tenant/modules/{module}/options/{option}/reach:
  get:  { operationId: previewModuleOptionReach, x-hubtask-cli: "module option-reach", parameters: [hub_id, collection_id (query)], 200: ModuleReach }
/tenant/modules/{module}/standard-set:
  put:  { operationId: setModuleStandardSet, x-hubtask-cli: "module standard-set", parameters: [IfMatch], requestBody: ModuleStandardSet, 200: ModuleOptionList }
```

| Operation | Permission | Notes | Codes |
|---|---|---|---|
| `listModules` (changed, `openapi.yaml:20186-20211`) | as today | each row gains `options`, `bundle` and, at the workspace, `hubs_using` (`CountHubsUsingModules`, [`data.md`](./data.md) §8.2) | as today |
| `listContainerModules` (changed) | READ at the hub | answers `options_on` for the hub, or for a collection with `collection_id` | as today |
| `listModuleOptions` | STRUCTURE or READ_CONFIGURATION at the place (as `ListModules`, `setting/Modules.go:188`) | `collection_id` resolves its hub | `module.unknown` (kept), `module.option_unknown` (new, 404) |
| `setModuleOption` | STRUCTURE at the workspace, hub or collection; the installation and a plan are written through `PUT /admin/settings` and the plan settings with `admin:instance` | idempotent PUT; `hub_ids` as `ModuleSwitch`; a write at the workspace that changes ON ↔ AVAILABLE pins the old effective value on every hub using the product that stores nothing (§7.4) | `module.option_unknown`; `module.option_value_invalid` (new: AVAILABLE at a hub or collection, or a FLAG option given other than ON/OFF/INHERIT); `module.option_hub_only` (new: `collection_id` for an option not marked collection); `module.option_not_in_hub` (new); `module.off` (kept: the product is off there); `setting.not_allowed` (kept: ON at a hub where a level above holds OFF); `setting.locked` (kept, `origin`); `module.needed` (kept, 409: an option another option in use needs, *Estimates* while *Sprints* is on); `module.hubs_with_on_only`, `module.hubs_too_many` (kept); `levels.release_incomplete` (a FLAG option written at a level it gains, before the floor) |
| `setModuleStandardSet` | STRUCTURE at the workspace | one Save writes every option of the product ON or AVAILABLE; options not allowed (OFF) are refused; pins as above | `module.option_unknown`, `module.option_value_invalid`, `setting.locked`, `version_conflict` (the module area's `version`) |
| `previewModuleOptionReach` | as `listModuleOptions` | what *Hide <option>* hides: counts per object kind, the hubs and collections reached | `module.option_unknown` |
| `setModule` (changed) | as today | `INSIGHT` added; Posts no longer needs Knowledge (`Module.go:106-107` loses the case); switching a product on at a hub pins every option's effective value there and adds what it needs (`Needs`) | as today |

**The catalogue.** Each option has the key `module.<module>.<option>` (module key in lower case,
`service_desk`, `whiteboard`), kind `CHOICE` with `options: [ON, AVAILABLE, OFF]` (loosest to
strictest, as `SettingDefinition.options` orders), levels `INSTANCE`, `PLAN`, `WORKSPACE`, `HUB`,
and `COLLECTION` for the options marked *collection*; `may: TIGHTEN`, tightened from the hub;
writers `admin:instance` and STRUCTURE as `Module.Definition` (`Module.go:76-83`). The four flag
options keep kind `FLAG` and gain levels: `knowledge.public_links` the hub;
`knowledge.drafts` the installation, the plan, the workspace; `servicedesk.public_forms` the hub;
`goals.public_roadmaps` the hub. `InstanceSettings.module` takes option keys (its
`additionalProperties`, additive). The full list of options is in
[`application.md`](./application.md) §3.1.

### 7.3 The gate

`Descriptor.Option` beside `Descriptor.Module`. The middleware (`setting/Modules.go:1018-1049`)
refuses `403 module.option_off {module, option}` where the option is not in use at the place, and
`403 module.off {module}` as today. The place resolves to the **collection** for options marked
*collection* — `sprint_id` through the sprint's collection, `approval_id` through its entry's
(decided). Every option lookup that cannot resolve is refused, never judged at the workspace
(decided); a dashboard of the workspace is judged by the workspace's value of `INSIGHT`. A part of
one operation is gated by `usecase.Field.Option`: the middleware refuses a present input whose
option is out of use, `field_errors[].path` naming it — the page tree inputs of `createPage`
(`parent_id`, `template_id`, `subpages`), `movePage.parent_id`, `moveWhiteboard.parent_page_id`,
`updatePage.cover`, `createWorkItem.entry_type` (never a system type's key, decided),
`listMyRequests.scope=ORGANISATION`.

### 7.4 What changes for callers of existing operations

- **Notes are base.** The operations of [`application.md`](./application.md) §3.3, group *Base*,
  lose their `module.off`; `listPages`'s description "and the knowledge module switched on"
  (`openapi.yaml:23630`) is rewritten.
- **Approvals** (`decideApproval`, `listMyApprovals`, `readEntryApprovals`,
  `setApprovalDelegation`, `readApprovalDelegation`, `endApprovalDelegation`): `module.off
  {SERVICE_DESK}` becomes `module.option_off {module: WORKFLOWS, option: approvals}`.
  `takeStep` on a step that carries an approval is refused `module.option_off` where the option is
  out of use at the entry's collection.
- **Dashboards and digests** (ten operations): `module.off {GOALS}` becomes `module.off {INSIGHT}`.
- **Business calendars** (`listBusinessCalendars`, `defineBusinessCalendar`,
  `deleteBusinessCalendar`, `listHubCalendars`, `defineHubCalendar`, `deleteHubCalendar`): no
  module; writes with STRUCTURE at the workspace or the hub.
- **Exports** `exportPage`, `exportWhiteboard`, `exportTimeRecords` are no longer refused
  `module.off` (P-03); they keep their permissions.

## 8. Base functions of every object

| Operation | Path | Permission | Gate | Codes |
|---|---|---|---|---|
| `exportCis` (new) | `POST /hubs/{hubId}/cis:export`, body `{format: CSV\|JSON, class_key?, include_retired?}`, writer as `exportItems` (`x-hubtask-rest-writer`) | READ at the hub, as `listCis` | none (export, P-03) | `containers.not_found`; at most `max_export_rows`, `Export-Truncated` header as `exportItems` |
| `movePageToHub` (new) | `POST /pages/{pageId}:move-to-hub`, body `{target_hub_id, after_id?}`, `IdempotencyKey`, `IfMatch` | WRITE_ITEMS at the page's hub and at the target hub | none (base) | the obstacles of the preview |
| `previewPageMoveToHub` (new) | `POST /pages/{pageId}:move-to-hub-preview`, same body, answers `ContainerMovePreview` (`openapi.yaml:27298-27325`) | as above | none | obstacles: `access.not_permitted`, `pages.move_same_hub` (new), `pages.move_is_post` (new: a post moves with its hub's posts, never alone), `pages.space_full` (kept). Consequences: `pages.move_loses_access` (new, `account_ids`), `pages.move_takes_subpages` (new, `count`), `pages.move_drops_restriction` (new: a restriction naming people who are not members of the target) |
| `moveWhiteboardToHub` (new) | `POST /whiteboards/{whiteboardId}:move-to-hub`, body `{target_hub_id}` | WRITE_ITEMS at both hubs | `WHITEBOARD` at the board's hub | the obstacles of the preview |
| `previewWhiteboardMoveToHub` (new) | `POST /whiteboards/{whiteboardId}:move-to-hub-preview` | as above | as above | obstacles: `access.not_permitted`, `whiteboards.move_same_hub` (new), `module.off` (WHITEBOARD off at the target). Consequences: `whiteboards.move_loses_access` (new), `whiteboards.move_leaves_page` (new: a board under a page stands at the top of the target) |
| `copyWhiteboard` (new) | `POST /whiteboards/{whiteboardId}:copy`, body `{target_hub_id?, title?}`, `IdempotencyKey`, `x-hubtask-rest-location: /whiteboards/{id}` | READ at the source hub, WRITE_ITEMS at the target hub | `WHITEBOARD` | `whiteboards.not_found`, `module.off` at the target |
| `copyCi` (new) | `POST /cis/{ciId}:copy`, body `{name?}`, `IdempotencyKey` | as `createCi` | `ASSETS` | `cmdb.*` of `createCi` (kept); relations are not copied |
| `copyGoal` (new) | `POST /goals/{goalId}:copy`, body `{period_id?, title?, with_key_results: true}`, `IdempotencyKey` | as `createGoal` | `GOALS` | the codes of `createGoal` (kept); check-ins and linked entries are not copied |

A page moved to another hub keeps its id, history, comments and references; the pages under it go
with it. `movePage` stays as it is: inside one hub, reordering is base and re-parenting is the
Wiki's page tree (§7.3). ADR-0100 decision 5 requires the pre-check, which these previews are; its
consequence "pages and boards still cannot move to another hub" is superseded by the new ADR
([`build.md`](./build.md) §4).

## 9. A note and an entry

```yaml
/pages/{pageId}:make-entry:
  post:
    operationId: makeEntryFromNote
    x-hubtask-cli: "page make-entry"
    parameters: [IdempotencyKey]
    requestBody: { required: [collection_id], properties: { collection_id: uuid, parent_id: uuid|null, level: string, type: ItemType (default TASK) } }
    responses: { "201": WorkItem }
/items/{itemId}:write-note:
  post:
    operationId: writeNoteAboutEntry
    x-hubtask-cli: "item write-note"
    parameters: [IdempotencyKey]
    requestBody: { properties: { hub_id: uuid (default the entry's hub), title: string ≤ 500 } }
    responses: { "201": Page }
/jumble/entries/{entryId}:file-as-note:
  post:
    operationId: fileJumbleEntryAsNote
    x-hubtask-cli: "jumble note"
    parameters: [IdempotencyKey]
    requestBody: { required: [hub_id], properties: { hub_id: uuid, title: string ≤ 500 } }
    responses: { "200": JumbleEntry }   # JumbleEntry gains target_page_id
```

All base. `makeEntryFromNote`: READ on the note's hub, and the create's own check at the
collection. `writeNoteAboutEntry`: READ on the entry, WRITE_ITEMS on the hub. `fileJumbleEntryAsNote`:
the jumble's owner rule and WRITE_ITEMS on the hub. Each writes references both ways through
`Reference` (no new table). Codes: `pages.not_found`, `items.not_found`, the create codes of §3.1
and of `createPage`, `jumble.entry_already_settled`, `jumble.entry_not_found`,
`jumble.title_required` (all kept). `JumbleEntryConvert` (`openapi.yaml:39070-39072`) gains
`level` and `parent_id`; `type` keeps its default `TASK`.

## 10. A bundle on an existing hub

`ConfigTemplatePlanRequest` (`openapi.yaml:35762`) gains `add_only: boolean` (default
false): a change that would overwrite a value the hub has is dropped from the plan with
`state: KEPT` (a new value of a response enum) and nothing is removed. `ConfigTemplatePlan` gains
`relevel: [{from, to, entries}]` (the preview "Existing tasks become: Story"; each re-levelled
entry checks `links.part_of_level` both ways) and `adds: [{section, key}]`.

**A template version that waits for the release gate** (decided; [`data.md`](./data.md) §7).
`ConfigTemplate` (`openapi.yaml:35682`) gains two optional read-only members: `requires_floor`
(integer, the migration the version needs, 451 for the reworked templates) and `update_waiting`
(boolean: a newer version of this template ships with this release and waits for the next update).
`listConfigTemplates` answers per key the newest version the floor reaches, so before the gate
opens it answers the previous version with `update_waiting: true`, and the gallery says *The new
version arrives with the next update*. Applying a version above the floor by its key and version
is refused `levels.release_incomplete`. Apply is `POST /config:apply` as today (STRUCTURE at the hub,
`config.version_conflict`, `step_up`). Codes: `config.*` (kept), `module.option_off` and
`setting.locked` per block, the `levels.*` codes of the ladder. `ModuleState.bundle` names the
template that switched a product on.

## 11. The other places that name a shape

| Schema | Change |
|---|---|
| `DataFeedEntry`, OData `Entries` | unchanged `Level` (the shape); add `LevelKey` (Edm.String, not nullable), `PartOfId` (Edm.Guid, nullable); `$metadata` regenerated (`OData.go:51-66`) |
| `TemplateNode.type`, `Template.root_type` (`openapi.yaml:41204, 41229, 41267`) | unchanged; `level` optional per node |
| `CustomField.applies_to` | unchanged: fields apply by shape (concept §12) |
| `ReferenceTarget.level` | unchanged (shape); add `level_key`, `progress` |
| `SearchResult` (`openapi.yaml:33573, 42641`) | add `level_key` |
| `Capabilities.item_types[].allowed_child_types`, `max_depth` | values unchanged; the description says "the installation's bound, no longer the placement rule — see GET /levels and the ladder in force" (C-5) |
| `Capabilities.limits` | add `max_levels` (30), `max_ladder` (8), `max_entry_depth` (12), `max_relevel_sync` (2500), `max_groups` (200) |
| `Capabilities.features` | add `levels: true`, `module_options: true` |
| `ItemType` (`openapi.yaml:26791-26794`) | described as the shape |
| `api/openapi.yaml:10` summary, three event descriptions | the sentence of concept §8 (stage S12) |

## 12. Events

| Event | Change |
|---|---|
| `de.hubtask.work.item.created`, `.completed`, `.reopened`, `.moved`, `.archived`, `.unarchived`, `.trashed`, `.restored`, `.updated`, `.purged` (`api/events/*.json`, "Fields may be added") | `data.level` (string, always sent); `data.part_of_id` (nullable); `type` described as the shape |
| `item.updated` | `change_set.level {from, to}` from `changeEntryLevel`, from L-8 *Move to* and from a bundle's re-levelling, one event per entry; `change_set.part_of_id {from, to}` from `setEntryPartOf`, `clearEntryPartOf` and the purge's clearing; `change_set.bucket_id {from, to}` per entry that leaves or enters the columns when the board level changes |
| `item.moved` | `from_level`, `to_level` where a move changed the level |
| `de.hubtask.jumble.entry.filed.v1` (new file) | `{id, channel, target_page_id, hub_id}`; `entry.converted` requires `target_item_id` and cannot carry a page |
| level created, changed, deleted; option switched; standard set saved | no event (F-7): an audit entry and a change record |

The rule engine reads the payload as `item` in CEL; `item.level` becomes a subject
(`core/domain/model/automation/Sentence.go:175-176` gains `level`). A roll-up completion keeps
`item.completed`, caused by the first event with causation depth +1 (`causationdepth` is an
envelope attribute; no schema change).

## 13. Every door

| Door | What the build adds |
|---|---|
| REST | generated from the contract (`tools/doors`); `x-hubtask-rest-answer: workItemResponse` draws `level`, `part_of`, `progress` |
| MCP | tools by descriptor: `list_levels`, `create_level`, `change_level`, `delete_level` (`Destructive: true`), `preview_level_change`, `change_entry_level`, `set_entry_part_of`, `clear_entry_part_of`, `list_entry_parts`, `list_module_options`, `set_module_option`, `set_module_standard_set`, `preview_module_option_reach`, `drop_item_on_group`, `add_columns`, `remove_columns`, `make_entry_from_note`, `write_note_about_entry`, `file_jumble_entry_as_note`, `export_cis`, `move_page_to_hub`, `preview_page_move_to_hub`, `move_whiteboard_to_hub`, `preview_whiteboard_move_to_hub`, `copy_whiteboard`, `copy_ci`, `copy_goal`. A fixed resource `hubtask://levels` (`ListLevels`); `hubtask://items/{id}` answers `level`, `part_of`, `progress` (`presentation/mcp/Resources.go:28-110`). The gate refuses at call time; tools are not hidden |
| `hubctl` | generated: `level ls/create/set/rm/preview`, `item level`, `item part-of`, `item part-of-clear`, `item parts`, `item drop-group`, `container columns add/remove`, `page make-entry`, `page move-to-hub`, `item write-note`, `jumble note`, `module options`, `module option`, `module option-reach`, `module standard-set`, `ci export`, `ci copy`, `goal copy`, `whiteboard copy`, `whiteboard move-to-hub`. Hand-written: `item create` gains `--level <key>` and `--part-of <id>` and keeps `--type` required (`cmd/hubctl/Item.go:102-124`); `module ls` gains an options column (`cmd/hubctl/Module.go:127`); `HandWritten_test.go` names the reason |
| Configuration document | a section `levels` (workspace document; hub document for a hub's levels), attributes `shape, name, plural_name, translations, icon, position, children, standalone, nests, board`, `fixed: [shape, hub_id]`, ordered before `types` and `structure`; `types` gains `level_key` (fixed); `structure` takes `ladder`; `modules` widens from a string to `{switch, options: {<option>: ON\|AVAILABLE\|OFF\|INHERIT}}` (hub: `ON\|OFF\|INHERIT`) (`config/Schema.go:54-60, 91-93`; `config/Sections.go:110-129`); a collection section `collection_options` with `<handle>.<module>.<option>`. Refusal paths `modules.workflows.options.approvals`, `levels.epic.shape` |
| Templates | `document.levels`, `hub.levels`; `hub.modules.<m>.options`; the ladder in `hub.structure.ladder`; a template naming a level of its own adds `workflows.own_levels` and says so in its plan's `adds` |
| CalDAV | nothing: a `PUT` creates `type: TASK` without a parent and takes the default level (`presentation/calendar/CalDavWrite.go:280-281`); `RELATED-TO` stays ignored (`Parse.go:169`) |
| Mail intake, portal, public forms, voice, chat bot, alerts, samples | nothing in the contract: they send `type: TASK` without `level` (`servicedesk/Portal.go:548`; `PublicForms.go:661`) and land on the ladder's first standalone TASK level. A test per door proves it (UC-WRK-47 check 10). The alert door gains the Assets gate (`application.md` §6) |
| OData | §11 |
| Realtime, stream | carry change records; the realtime door gains the module check for whiteboard documents (`application.md` §6) |

## 14. Problem codes

Every new code, its status, and its message in English and German under the code as key in
`locales/en.json` and `locales/de.json`. `{level}`, `{parent_level}` and `{child_level}` are keys
the client replaces by the level's name before formatting (F-1); a door without names shows the key.
Messages follow `docs/design/voice-and-tone.md`.

| Code | Status | en | de |
|---|---|---|---|
| `levels.key_malformed` | 422 | A key starts with a small letter and holds only small letters, digits and underscores, at most 50. | Ein Schlüssel beginnt mit einem Kleinbuchstaben und enthält nur Kleinbuchstaben, Ziffern und Unterstriche, höchstens 50. |
| `levels.key_reserved` | 422 | That key belongs to one of the levels Hubtask ships. | Dieser Schlüssel gehört zu einer der Ebenen, die Hubtask mitbringt. |
| `levels.key_taken` | 409 | A level or a type with the key {key} already exists in this workspace. | Eine Ebene oder ein Typ mit dem Schlüssel {key} gibt es in diesem Arbeitsbereich schon. |
| `levels.name_empty` | 422 | A level needs a name. | Eine Ebene braucht einen Namen. |
| `levels.name_too_long` | 422 | The name may be at most {maximum} characters long. | Der Name darf höchstens {maximum} Zeichen lang sein. |
| `levels.name_malformed` | 422 | The name has to fit on one line. | Der Name muss in eine Zeile passen. |
| `levels.icon_malformed` | 422 | Choose one of the icons. | Wähle eines der Symbole. |
| `levels.not_found` | 404 | That level does not exist. | Diese Ebene gibt es nicht. |
| `levels.unknown` | 422 | There is no level with the key {key} in this workspace. | In diesem Arbeitsbereich gibt es keine Ebene mit dem Schlüssel {key}. |
| `levels.hub_unknown` | 422 | A level can belong only to one of the workspace's hubs. | Eine Ebene kann nur zu einem Hub dieses Arbeitsbereichs gehören. |
| `levels.update_empty` | 422 | Say what to change about that level. | Sag, was an dieser Ebene geändert werden soll. |
| `levels.fixed` | 422 | A level's key, shape and hub stay as they were made. | Schlüssel, Form und Hub einer Ebene bleiben, wie sie angelegt wurden. |
| `levels.system_rank` | 422 | {level} can move only among the levels of its own shape. | {level} lässt sich nur zwischen den Ebenen seiner eigenen Form verschieben. |
| `levels.system_not_archivable` | 422 | The levels Hubtask ships cannot be archived. | Die Ebenen, die Hubtask mitbringt, lassen sich nicht archivieren. |
| `levels.system_not_deletable` | 422 | The levels Hubtask ships cannot be deleted. | Die Ebenen, die Hubtask mitbringt, lassen sich nicht löschen. |
| `levels.ladder_too_long` | 422 | A place works with at most {maximum} levels. | Ein Ort arbeitet mit höchstens {maximum} Ebenen. |
| `levels.workspace_full` | 409 | This workspace already uses {maximum} levels. Archive one you no longer use: archived levels do not count. | Dieser Arbeitsbereich verwendet schon {maximum} Ebenen. Archiviere eine, die du nicht mehr brauchst: Archivierte Ebenen zählen nicht. |
| `levels.hub_full` | 409 | This hub already has {maximum} levels of its own. Archive one, or use the workspace's levels. | Dieser Hub hat schon {maximum} eigene Ebenen. Archiviere eine oder verwende die Ebenen des Arbeitsbereichs. |
| `levels.hub_bound` | 409 | This list works with levels of its own hub, which the other hub does not have. Move its entries to the workspace's levels first. | Diese Liste arbeitet mit eigenen Ebenen ihres Hubs, die der andere Hub nicht hat. Verschiebe ihre Einträge zuerst auf Ebenen des Arbeitsbereichs. |
| `levels.bound` | 422 | This installation allows at most {maximum} here. | Diese Installation erlaubt hier höchstens {maximum}. |
| `levels.shape_order` | 422 | {child_level} cannot stand under {level}: a level below carries no more than the one above, and nothing stands under a step. | {child_level} kann nicht unter {level} stehen: Eine Ebene darunter trägt nicht mehr als die darüber, und unter einem Schritt steht nichts. |
| `levels.rank_order` | 422 | {child_level} ranks above {level} in this workspace, so it cannot stand under it. | {child_level} steht in diesem Arbeitsbereich über {level} und kann deshalb nicht darunter stehen. |
| `levels.rank_breaks_parents` | 409 | This order would put {count, plural, one {# parent} other {# parents}} below what they hold. Change those first. | Diese Reihenfolge stellte {count, plural, one {# übergeordneten Eintrag} other {# übergeordnete Einträge}} unter das, was sie enthalten. Ändere diese zuerst. |
| `levels.release_incomplete` | 409 | This works once every server of this installation runs the new release. | Das geht, sobald jeder Server dieser Installation die neue Version ausführt. |
| `levels.move_refuses_children` | 422 | {level} does not allow the entries below them. Hide them instead, or choose another level. | {level} erlaubt die Einträge darunter nicht. Blende sie stattdessen aus oder wähle eine andere Ebene. |
| `levels.in_ladder` | 409 | A place still works with {level}. Take it out of that place first. | Ein Ort arbeitet noch mit {level}. Nimm sie dort zuerst heraus. |
| `levels.in_use` | 409 | Entries, types or views still use {level}. Archive it instead. | Einträge, Typen oder Ansichten verwenden {level} noch. Archiviere sie stattdessen. |
| `structure.board_level_invalid` | 422 | Exactly one level stands in the columns, and it has to carry everything an entry can carry. | Genau eine Ebene steht in den Spalten, und sie muss alles tragen können, was ein Eintrag trägt. |
| `structure.ladder_required` | 409 | This place works with levels of its own. Change its levels in the ladder. | Dieser Ort arbeitet mit eigenen Ebenen. Ändere seine Ebenen in der Leiter. |
| `items.nesting_too_deep` | 422 | An entry on {level} can stand under its own level at most {maximum, plural, one {# time} other {# times}}. | Ein Eintrag auf {level} kann höchstens {maximum, plural, one {# Mal} other {# Mal}} unter seiner eigenen Ebene stehen. |
| `items.level_shape_differs` | 422 | {level} is a level of another kind. An entry moves only between levels that carry the same. | {level} ist eine Ebene anderer Art. Ein Eintrag wechselt nur zwischen Ebenen, die dasselbe tragen. |
| `items.level_required` | 422 | No level here takes this entry. Choose a level. | Keine Ebene nimmt diesen Eintrag hier auf. Wähle eine Ebene. |
| `items.level_unknown` | 422 | There is no level {level} in this workspace. | In diesem Arbeitsbereich gibt es keine Ebene {level}. |
| `items.level_not_offered` | 422 | This place does not work with {level}. | Dieser Ort arbeitet nicht mit {level}. |
| `items.level_refuses_children` | 422 | {level} does not allow {child_level} below it, and this entry holds some. | {level} erlaubt darunter kein {child_level}, und dieser Eintrag enthält welche. |
| `items.parent_has_part_of` | 409 | This entry already has a parent in another place. Remove that one first. | Dieser Eintrag hat schon einen übergeordneten Eintrag an einem anderen Ort. Entferne diesen zuerst. |
| `links.part_of_level` | 422 | A parent in another place has to rank above {level}. | Ein übergeordneter Eintrag an einem anderen Ort muss über {level} stehen. |
| `links.part_of_has_parent` | 409 | This entry has a parent in its own list. An entry has one parent. | Dieser Eintrag hat schon einen übergeordneten Eintrag in seiner Liste. Ein Eintrag hat genau einen. |
| `links.part_of_same_collection` | 422 | Both are in the same list. Place the entry under it instead. | Beide liegen in derselben Liste. Ordne den Eintrag stattdessen darunter ein. |
| `entry_types.level_key_shape` | 422 | That type carries something else than {level}. Choose a level of the type's kind. | Dieser Typ trägt etwas anderes als {level}. Wähle eine Ebene derselben Art. |
| `module.option_off` | 403 | {option} is not switched on here. Whoever shapes this place can add it. | {option} ist hier nicht eingeschaltet. Wer diesen Ort gestaltet, kann es hinzufügen. |
| `module.option_not_in_hub` | 422 | The hub does not use {option}, so this list cannot use it either. | Der Hub verwendet {option} nicht, daher kann diese Liste es auch nicht. |
| `module.option_unknown` | 404 | That product has no such option. | Dieses Produkt hat keine solche Option. |
| `module.option_value_invalid` | 422 | Here an option is only on or off. | Hier ist eine Option nur ein- oder ausgeschaltet. |
| `module.option_hub_only` | 422 | {option} is chosen for the whole hub, not for one list. | {option} gilt für den ganzen Hub, nicht für eine Liste. |
| `board.drop_not_writable` | 422 | A card cannot be placed in {group, select, OVERDUE {Overdue} LATER {Later} UNAVAILABLE {Not available} other {this group}}. | Eine Karte lässt sich nicht in {group, select, OVERDUE {Überfällig} LATER {Später} UNAVAILABLE {Nicht verfügbar} other {diese Gruppe}} legen. |
| `board.columns_exist` | 409 | This list already has columns. | Diese Liste hat schon Spalten. |
| `board.no_columns` | 409 | This list has no columns to take away. | Diese Liste hat keine Spalten, die sich entfernen ließen. |
| `query.rollup_field_invalid` | 422 | Only a number, an amount, a duration or a date can be added up here. | Hier lassen sich nur Zahlen, Beträge, Dauern oder Daten zusammenfassen. |
| `query.ancestors_too_many` | 422 | Too many entries above these to show at once. Show fewer at a time. | Zu viele übergeordnete Einträge, um sie auf einmal zu zeigen. Zeige weniger auf einmal. |
| `pages.move_same_hub` | 422 | The note is already in that hub. | Die Notiz ist schon in diesem Hub. |
| `pages.move_is_post` | 422 | A post stays with its hub's posts. | Ein Beitrag bleibt bei den Beiträgen seines Hubs. |
| `pages.move_loses_access` | consequence | {count, plural, one {# person} other {# people}} would no longer read it. | {count, plural, one {# Person kann} other {# Personen können}} sie dann nicht mehr lesen. |
| `pages.move_takes_subpages` | consequence | {count, plural, one {# page} other {# pages}} below it move with it. | {count, plural, one {# Seite darunter wandert} other {# Seiten darunter wandern}} mit. |
| `pages.move_drops_restriction` | consequence | Its restriction names people outside that hub; they lose it. | Ihre Einschränkung nennt Personen außerhalb dieses Hubs; diese verlieren sie. |
| `whiteboards.move_same_hub` | 422 | The board is already in that hub. | Das Whiteboard ist schon in diesem Hub. |
| `whiteboards.move_loses_access` | consequence | {count, plural, one {# person} other {# people}} would no longer see it. | {count, plural, one {# Person sieht} other {# Personen sehen}} es dann nicht mehr. |
| `whiteboards.move_leaves_page` | consequence | It stands at the top of that hub, not under a page. | Es steht dann oben im Hub, nicht unter einer Seite. |

Kept codes whose message changes: `items.parent_item_required`, `items.parent_type_invalid`,
`items.depth_exceeded`, `items.capability_not_supported`, `items.capability_hidden`,
`items.level_hidden`, `items.type_unsupported`, `fields.applies_to_unsupported`,
`fields.not_for_this_type`, `templates.node_not_permitted`, `templates.root_not_permitted` take
`{level}` / `{parent_level}` where the client has a name and keep their `item_type` select as the
fallback (stage S0 recounts the selects; the application analysis counted 18, the concept 19).
`module.needed` changes from "A module" to "Something switched on here" so it covers options.

## 15. Compatibility (`api-guidelines.md` §1.2, §8)

| # | Change | Verdict | How it is held |
|---|---|---|---|
| C-1 | `TASK` may have a parent; `WORK_PACKAGE` may stand alone | semantic widening (O-15) | owner's decision O-15; release notes; ADR-0117 |
| C-2 | Posts without Knowledge; notes without `module.off`; approvals' refusal becomes `module.option_off {workflows.approvals}`; dashboards' becomes `module.off {INSIGHT}`; `createWorkItem.entry_type` naming a type that is not a system type is refused `module.option_off {workflows.types_forms}` where *Types and forms* is out of use — a system type's key never (decided; the backfill writes the option `ON` wherever a structure layer names entry types, [`data.md`](./data.md) §6.1) | refusal codes change for the same request | release notes and each operation's description (decided) |
| C-3 | the structure setting keyed by item type | **no break** (decided) | old members filled from the system levels; `ladder[]` added; old-member writes accepted while only system levels, then `structure.ladder_required`; named beside O-15 in the release notes |
| C-4 | *List* and *Tasks* offer every layout; stored values rewritten | a changed default | UC-WRK-23 check 4 change, decided by the owner's word (concept §7.10); release notes |
| C-5 | `item_types[].allowed_child_types`, `max_depth` stop governing placement | semantic change of a response | description rewritten; release notes (decided) |
| C-6 | a narrower `levels.maxItems` | does not arise | `levels` keeps `maxItems: 16`; the bound of eight sits on `ladder` |
| C-7 | `Module` gains `INSIGHT`; `BulkOperation.op` gains `CHANGE_LEVEL`, `SET_PART_OF`; `ConfigUpgradeChange.state` gains `KEPT` | additive enum values | — |
| C-8 | the parent in another place | additive column and operations | — |
| C-9 | everything else | additive: new paths, optional members, new codes | — |
| C-10 | `switchBoard` no longer sets a layout: its L0↔L1 path only adds or removes columns (`SwitchBoard.go:164-168`) | changed effect of a deprecated operation | its description says "Deprecated: use columns:add and columns:remove" and that it sets no layout; release notes (decided) |

No field is renamed or removed; no required request member is added.

## 16. Sync (additive; `offline-sync.md` §3.1, §4.2, §4.4)

- **Entity `level`.** A walk kind after `entry_type` (`service/sync/InitialSync.go:47`). Record
  `UPSERT {key, system, shape, name, plural_name, translations, icon, rank_key, children,
  standalone, nests, board, hub_id, archived, version}`, `DELETE` on removal; the device orders by
  `rank_key` as the server does. A workspace's level is vocabulary and reaches every member, as
  `entry_type` does; a hub's own level is filed under the hub and reaches only the hub's readers
  (decided). A move in the rank re-records only the level that moved (its new key); the first own
  level records the three system rows as well. Online only: `level` is not added to `VocabularyEntity`
  (`packages/sync-engine/src/schema.ts:74`); a push naming it is `sync.entity_unknown`.
- **`work_item.level`** is a member of the entry's `UPSERT`, settable on `ITEM_CREATE`; an
  `ITEM_PATCH` naming it is `sync.field_not_mergeable`. A pushed create without it takes the default
  rule.
- **`work_item.part_of_id`** is a member of the entry's `UPSERT`, the parent's id only, and travels
  only to readers of the parent (decided): the initial sync and the stream decide per device, as
  the REST read does, and send `part_of: {available: false}` without an id to a reader who may not
  read the parent's collection. It is never set by a push: an `ITEM_CREATE` or `ITEM_PATCH` naming
  it is `sync.field_not_mergeable`.
- **Progress, roll-ups, sums**: never recorded.
- **The `setting` record** gains options and a collection place:
  `{"hub_id": "<hub>|null", "collection_id": "<collection>|null", "modules": [{"module": "WORKFLOWS", "on": true, "options": [{"option": "approvals", "on": true}]}]}`.
  A collection's record is filed under the collection and carries only its collection-marked
  options. Clients re-read on any `setting` record (`offline-sync.md` §3.1, line 207).
- **Dashboards** leave the Goals case of `moduleOf` (`service/sync/StreamChanges.go:691-696`): they
  are Insight's, and Insight narrows no copy (decided: Insight is not replicated offline beyond what
  today walks; `NarrowsReplica` stays Goals only, `module/Module.go:97`).
- **The replica step** is in [`clients.md`](./clients.md) §5.
