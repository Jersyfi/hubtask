# Whiteboard: server side, data model, contract, doors, administration, architecture (as of 2026-11-28)

Read-only inventory of the worktree `claude/whiteboard-product-improvement-32a0c3` (HEAD `4ef5b1b9a`).
Every statement carries a `path:line` or names the file it was read in. Paths are relative to the
repository root. **Inference** marks a conclusion drawn from the code that no test or document
states. **Not read / not determined** is said where it applies.

---

## 0. One-paragraph picture

A board (`whiteboard` row) sits in a hub, is judged at the hub (READ to read, WRITE_ITEMS to draw),
and stores its objects as one JSON array `scene` (≤ 5,000 elements). While people draw, the truth is
a Yjs document held by the realtime service as an opaque update log + snapshots (kind
`whiteboard`); the server never merges or reads it beyond Yjs v1 headers. A writer client saves the
whole scene beside the live document with `PATCH /whiteboards/{id}` (no `If-Match`), and the scene
is what references, history, change log/offline copy, export, archive and search read. History is
`whiteboard_version` (one per 10-minute session, folded). Pictures/files are media objects placed on
the board (`whiteboard_media`, ≤ 500). Comments are a separate table. 18 catalogue use cases reach
REST, MCP, hubctl and automation from one registry; the realtime door is hand-held (delegated).

---

## 1. Tables, columns, indexes, RLS (DDL as it stands)

### 1.1 `whiteboard` — `db/migrations/0240_whiteboard.sql:12-37`, plus 0378, 0390, 0289
| column | type / constraint | source |
|---|---|---|
| `id` | uuid PK | 0240:13 |
| `tenant_id` | uuid NOT NULL → tenant ON DELETE CASCADE | 0240:14 |
| `hub_id` | uuid NOT NULL; FK `(tenant_id, hub_id)` → `container(tenant_id,id)` ON DELETE CASCADE | 0240:15, 26-27 |
| `title` | text NOT NULL CHECK 1..200 chars | 0240:16 |
| `scene` | jsonb NOT NULL DEFAULT `[]` CHECK `jsonb_typeof='array' AND jsonb_array_length<=5000` | 0240:17 |
| `deleted_at` | timestamptz (trash) | 0240:18 |
| `created_by`, `created_at`, `updated_by`, `updated_at` | NOT NULL | 0240:19-22 |
| `version` | integer NOT NULL DEFAULT 1 (optimistic lock) | 0240:23 |
| `deleted_by_type`, `deleted_by_id` | text / uuid, nullable — who trashed it | `0378_page_whiteboard_trash_actor.sql:17-18` |
| `parent_page_id` | uuid, nullable, **no FK** (deliberate) | `0390_whiteboard_place.sql:15` (reason 0390:4-7) |
| `order_key` | text, nullable (NOT NULL is "the contract step of a later release") | 0390:16, 12-13 |

`UNIQUE (tenant_id, id)` (0240:24). Indexes: `whiteboard_hub_idx (tenant_id, hub_id, updated_at DESC)` (0240:29);
`whiteboard_trashed_idx (tenant_id, deleted_at) WHERE deleted_at IS NOT NULL` (`0289_document_retention_indexes.sql:19-20`).
RLS ENABLE + FORCE, policy `tenant_isolation` on `current_tenant_id()`, GRANT S/I/U/D to `hubtask_app` (0240:31-36).
Backfill of `order_key` from the hub's last top-level page key + base-62 rank + `V` (0390:18-41).

### 1.2 `whiteboard_reference` — 0240:38-56, trigger 0240:58-90
`(tenant_id, whiteboard_id, target_kind, target_id, anchor, strength)`, PK over the first five;
`target_kind IN (ENTRY,HUB,COLLECTION,VIEW,PAGE,WHITEBOARD,DASHBOARD,GOAL,SPRINT)`; `anchor ~ '^[A-Za-z0-9_-]{0,64}$'`;
`strength IN (MENTION,CARD,EMBED)`; FK to board ON DELETE CASCADE; index `whiteboard_reference_target_idx (tenant_id,target_kind,target_id)`;
RLS; GRANT S/I/D only. Kept by trigger `whiteboard_reference_of_scene()` AFTER INSERT and AFTER UPDATE OF `scene, deleted_at`:
deletes all rows of the board, and (if not trashed) inserts CARD targets from `kind='CARD'` elements plus `entry_references_of(e->>'text')`
for every element text containing `hubtask:`; self-links dropped; strongest strength wins (0240:58-84).
`entry_references_of` regex and `LIMIT 200` per text: `db/migrations/0220_entry_link.sql:116-131`.

### 1.3 `whiteboard_version` — `0241_whiteboard_version.sql:6-20`
PK `(tenant_id, whiteboard_id, seq)`, `seq > 0`, `title`, `scene` jsonb (same array/≤5000 check), `author_id` (FK account ON DELETE SET NULL),
`name` ≤ 120 chars DEFAULT '', `created_at`. FK to board CASCADE. RLS, GRANT S/I/U/D. Index
`whiteboard_version_author_id_ref_idx` (`0356_person_reference_indexes.sql:21-22`).

### 1.4 `whiteboard_media` — `0242_whiteboard_media.sql:10-19`
PK `(tenant_id, whiteboard_id, media_id)`; FK board CASCADE; FK `media_object` CASCADE; index `whiteboard_media_object_idx (tenant_id, media_id)`; RLS; GRANT S/I/D.
A trashed board keeps its rows; the media reconciliation counts them so a picture is never reclaimed while its board exists (0242:1-6).

### 1.5 `whiteboard_comment` — `0273_whiteboard_comment.sql:12-35`
`id` PK, `tenant_id`, `whiteboard_id`, `parent_id` (self FK, CASCADE, DEFERRABLE), `author_id` (SET NULL), `body` ≤ 65,536 bytes,
`element_id` `^[A-Za-z0-9_-]{0,64}$` DEFAULT '', `x`,`y` double |v| ≤ 1e6, `resolved_at`, `resolved_by`, `created_at`, `edited_at`,
`deleted_at`, `version`. Index `whiteboard_comment_board_idx (tenant_id, whiteboard_id, created_at)` (0273:36);
`whiteboard_comment_parent_idx` (`0342_purge_cascade_indexes.sql:26-27`); `whiteboard_comment_author_id_ref_idx` (0356:23-24). RLS.
`notification.whiteboard_id` column + FK + one-subject check widened (0273:44-52, validated in `0335_…:43-44, 87, 90`).

### 1.6 Live document tables (shared with pages) — `0237_realtime_document.sql`
* `realtime_document (tenant_id, kind ~'^[a-z][a-z_]{1,31}$', document_id, head_seq, snapshot_seq ≤ head_seq, created_at, updated_at)`, PK `(tenant_id,kind,document_id)`, **no FK to the owner** (0237:20-29).
* `realtime_update (… seq, data bytea 1..1,048,576 bytes, author_id SET NULL, created_at, compacted_at)` (0237:31-45); index on `compacted_at`.
* `realtime_snapshot (… up_to_seq, state bytea 1..16,777,216 bytes, created_at, superseded_at)` (0237:50-60).
* RLS on all three; `realtime_update_notify` AFTER INSERT → `hubtask_notify_change()` (0237:87-90).
* Erased with the board: trigger `whiteboard_realtime_document_erased` AFTER DELETE ON whiteboard (`0267_realtime_document_erased_with_owner.sql:24-39`).

### 1.7 Other tables naming boards
`sample_object.kind` includes `WHITEBOARD` (`0384_sample_object.sql:13`); `page_reference`/`entry_reference` target kinds include `WHITEBOARD` (0238:143, 0220:90).
Grep found no migration after 0390 that alters whiteboard tables (only `0432_notification_attestation.sql:27` lists `whiteboard_id` in a notification check). Latest migration: 0450.

---

## 2. Domain model and invariants

Package `core/domain/model/whiteboard` (doc comment `Board.go:4-12`).

### 2.1 Board — `Board.go`
* `MaxTitleLength = 200`, `MaxBoardsPerHub = 1000` (`Board.go:27-29`); `DocumentKind = "whiteboard"` (`:33`).
* Fields incl. `ParentPageID`, `OrderKey`, `DeletedByKind`, `Version` (`:36-56`).
* `CheckTitle`: NFC, trimmed, non-empty, ≤ 200 runes, no CR/LF/NUL (`:154-170`) — codes `whiteboards.title_empty|title_too_long|title_malformed`.
* `CheckParent`: a board as parent → `whiteboards.no_children`; another hub's page → `whiteboards.parent_other_space` (`:106-117`).
* `Changed` writes only changed fields; a no-op change writes nothing (`:133-150`). Fields traced: `title`, `scene`, `parent_page_id` (`:121-125`).
* A board has no children; access stays the hub's (comments `:42-45`; ADR-0100 decision 3).

### 2.2 Scene and elements — `Scene.go`
Bounds (`Scene.go:21-37`): `MaxElements 5000`, `MaxTextLength 2000` runes, `MaxCoordinate 1,000,000`, `MaxSize 100,000`,
`MaxStrokePoints 1000`, `MaxURLLength 2048`. The comment on `MaxElements` says the scene "is saved whole in one request, which the installation's body limit bounds (security.md §9)" (`:22-24`).

Kinds (`:42-65`): `STICKY, SHAPE, TEXT, CONNECTOR, FRAME, CARD, STROKE, LINK, IMAGE, FILE`.
Shapes (`:73-82`): `RECTANGLE, ROUNDED, ELLIPSE, DIAMOND, PARALLELOGRAM, TRIANGLE`. Routes (`:90-96`): `STRAIGHT, ELBOW, CURVED`.
Heads (`:104-109`): `NONE, ARROW`. Pens (`:117-122`): `PEN, HIGHLIGHTER`.

`Element` struct (`:135-163`): `ID, Kind, X, Y, Width, Height, Text, Colour (label token), Shape, From, To, Route, Start, End, Target (reference), Locked, Points, Pen, URL, Group, Media`.
There is **no** rotation, z-index/layer field (order is array order), font, size-preset, stroke width, fill, opacity, alt text, or per-element metadata/extension field.

`CheckScene` (`:314-338`) + `checkElement` (`:340-460`), per rule:
| rule | code | line |
|---|---|---|
| > 5000 elements | `whiteboards.too_many_elements` (param maximum) | 315-317 |
| id `^[A-Za-z0-9_-]{1,64}$` | `whiteboards.element_id_malformed` | 308, 322-324 |
| id unique | `whiteboards.element_id_duplicate` | 325-327 |
| kind known | `whiteboards.element_kind_unknown` | 341-343 |
| x,y not NaN, ≤ 1e6 | `whiteboards.element_out_of_bounds` | 344-348 |
| w,h not NaN, ≤ 1e5; negative only for CONNECTOR | `whiteboards.element_size_invalid` | 349-354 |
| text NFC, ≤ 2000 runes | `whiteboards.element_text_too_long` | 355-361 |
| text valid UTF-8, no NUL | `whiteboards.element_text_malformed` | 362-364 |
| group matches id shape | `whiteboards.element_group_malformed` | 366-368 |
| colour is a label token | `whiteboards.element_colour_unknown` | 369-371 |
| SHAPE: default RECTANGLE, known | `whiteboards.element_shape_unknown` | 374-380 |
| CONNECTOR: route default STRAIGHT, start NONE, end ARROW | `connector_route_unknown`, `connector_head_unknown` | 384-399 |
| CONNECTOR ends: an existing, non-connector element, not itself | `whiteboards.connector_end_unknown` | 400-408 |
| STROKE: pen default PEN; 1..1000 points, each within [0,w]×[0,h]; text cleared | `stroke_pen_unknown`, `stroke_points_invalid` | 412-427 |
| LINK: http/https, host, ≤ 2048, no whitespace | `whiteboards.link_url_invalid` | 431-436 |
| IMAGE/FILE: media id non-zero | `whiteboards.media_missing` | 440-443 |
| CARD: target kind ENTRY only, well-formed | `card_target_unsupported`, `card_target_malformed` | 447-455 |
| Members a kind does not draw are cleared | — | 372, 381-383, 409-411, 428-430, 437-439, 444-446, 456-458 |

Note: `CheckScene` does **not** check that an IMAGE/FILE's media id is placed on the board (no repository call); only non-zero (`:440-443`). Placement is a separate use case (§3).

Helpers: `Frame`, `Within(frame)` (objects wholly inside + connectors with both ends inside, `:211-238`), `References` (cards + `hubtask:` links in texts, strongest wins, self dropped, `:257-284`), `Media()` (`:287-295`), `Cards()` (`:298-306`).

### 2.3 Version — `Version.go`
`SessionGap = 10 min` (`:17`), `MaxVersionName = 120` (`:20`). `Snapshot(last, board, author, now)`: new version if none, last named, or gap ≥ 10 min; else fold into last (author = last saver) (`:39-53`). `CheckVersionName` → `whiteboards.version_name_malformed` (`:56-63`).

### 2.4 Comment — `Comment.go`
`MaxCommentBytes = 64 KiB`, `MaxMentions = 20` (`:19-22`). Thread pinned at (x,y) and optionally element; replies one level (`whiteboards.comment_reply_nested`), a reply carries no pin (`comment_reply_pinned`) (`:63-96`). Body: non-blank, ≤ 64 KiB, no NUL, NFC (`:100-112`). Only a thread's first comment resolves (`comment_reply_resolved`, `:115-127`). Mentions (links labelled `@Name` to `hubtask:person/<uuid>`), unique, ≤ 20 (`:129-153`); `NewlyMentioned` (`:155-164`).

### 2.5 Live document domain — `core/domain/model/realtime/Document.go`
`MaxUpdateBytes 1 MiB`, `MaxSnapshotBytes 16 MiB`, `MaxAwarenessBytes 16 KiB` (`:57-59`); `CompactAfter 500` (`:62`); `MaxOpenUpdates 2000` (`:65`); `BacklogAlarm 2500` (`:69`); `MaxUncompacted 5000` (`:72`). Package comment: the server never merges; it reads only an update's coverage (`:4-13`).

### 2.6 Documented model — `docs/architecture/domain-model.md:1110-1143` (§3.9)
Restates the above; adds: voting session and timer live in the live document (`facilitation`, `votes`), never in the scene; anonymous vote keys minted per device (`:1131-1136`). Bounded context in arc42: `docs/architecture/arc42.md:270-271`.

---

## 3. Operations (contract `api/openapi.yaml:25720-26160`, schemas `:44685-44740, 44839-44882, 46224-46365`)

All use cases: `descriptor()` sets `Module = module.Whiteboard` and the activity exemption (`core/application/service/whiteboard/Studio.go:408-415`).
Token scopes are the entries' own: `items:read`, `items:write` (`Studio.go:37-40`). Permissions are at the board's hub (`Studio.go:108-125`).
Registered in `cmd/server/main.go:2619-2635` and `core/application/catalogue/Catalogue.go:184+`.

| Use case | Method + path | Permission / scope | Limits / problem codes (beyond schema validation) |
|---|---|---|---|
| CreateWhiteboard | `POST /hubs/{hubId}/whiteboards` (201, Location) | WRITE_ITEMS / items:write | client `id` optional; `elements` (≤5000, CheckScene); `parent_page_id`, `after_id`; `whiteboards.hub_full` 409 at 1000 (`Boards.go:158-168`), `hub_not_found`, `parent_not_found`, `no_children`, `parent_other_space`, `after_not_sibling`; a non-empty scene writes a first version (`Boards.go:92-96`) |
| ReadWhiteboard | `GET /whiteboards/{id}` | READ / items:read | trashed → `whiteboards.not_found`; answers `writable` (Permits, no record) |
| ListWhiteboards | `GET /hubs/{hubId}/whiteboards` | READ | `limit` ≤ 1000 default 1000; cursor = board id; `order=CHANGED|TREE`; `trashed` deprecated (since 2026-11-05, removed in v2, replaced by `listTrash`) (`openapi.yaml:25738-25747`) |
| UpdateWhiteboard | `PATCH /whiteboards/{id}` merge-patch | WRITE_ITEMS | title and/or whole `elements`; `If-Match` optional (→ `expected_version`); `whiteboards.version_conflict`; writes board, version (fold), change-log record, audit (`Boards.go:311-350`) |
| TrashWhiteboard | `DELETE /whiteboards/{id}` (200) | WRITE_ITEMS | soft delete; records `deleted_by_*` |
| RestoreWhiteboard | `POST /whiteboards/{id}:restore` | WRITE_ITEMS | hub must exist and have room (`hub_full`) (`Boards.go:426-434`) |
| MoveWhiteboard | `POST /whiteboards/{id}:move` | WRITE_ITEMS | `If-Match`; same parent/sibling codes (`Place.go:110-148`) |
| ExportWhiteboard | `POST /whiteboards/{id}:export` | READ (ReadOnly) | optional `frame` → `whiteboards.frame_not_found`; answers `{format:"hubtask.whiteboard", version:1, title, exported_at, elements}` (`Boards.go:28-32, 497-543`); audited every time |
| ListWhiteboardBacklinks | `GET /whiteboards/{id}/backlinks` | READ | ≤ 200 per source kind (`Backlinks.go:25`) |
| ListWhiteboardComments | `GET /whiteboards/{id}/comments` | READ | ≤ 1000, **no cursor** (`Comments.go:28, 273`) |
| AddWhiteboardComment | `POST /whiteboards/{id}/comments` | WRITE_ITEMS | body 1..65536, pin bounds; mentions → notifications |
| ChangeWhiteboardComment | `PATCH /whiteboard-comments/{commentId}` | WRITE_ITEMS | author only for body (`comment_not_own` 403); `comment_version_conflict` |
| DeleteWhiteboardComment | `DELETE /whiteboard-comments/{commentId}` (204) | WRITE_ITEMS, Destructive | author only; a repeat by the author answers done (`Comments.go:347-350`) |
| AttachWhiteboardMedia | `POST /whiteboards/{id}/media` | WRITE_ITEMS | media READY, not deleted; own upload or held by a board the caller may read, else `whiteboards.media_not_found`; ≤ 500 → `whiteboards.media_full` 409; idempotent (`Files.go:24-108`) |
| ListWhiteboardVersions | `GET /whiteboards/{id}/versions` | READ | `before`, `limit` ≤ 100 (`History.go:25`) |
| ReadWhiteboardVersion | `GET /whiteboards/{id}/versions/{seq}` | READ | — |
| NameWhiteboardVersion | `PATCH /whiteboards/{id}/versions/{seq}` | WRITE_ITEMS | name ≤ 120, empty clears |
| (realtime) | `GET /realtime/documents/whiteboard/{id}` WebSocket | READ to open; WRITE_ITEMS to write | §4 |

Not catalogue use cases but whiteboard code: `Locator` (realtime, `Locator.go`), `Finder` (title search, `Found.go`), `OnBoards` (file names, comment words, `FoundOnBoards.go`), `PageSide` (pages module sees boards, `Place.go:225-259`).

Generic rules that apply (from `docs/architecture/api-guidelines.md`): doors generated from the contract (§1.1, `:11-89`); additive response enum values/fields are compatible (§1.2, `:90`); `Idempotency-Key` on POSTs, `If-Match` on PATCH, stale → `409 version_conflict` (§5, `:360-368`); cursor pagination "opaque, signed", size default 50 max 200 (§4, `:335-338`) — **ListWhiteboards deviates**: its cursor is the plain board id and its limit is 1000 (`Boards.go:227-294`); RFC 9457 problems with `code`, `detail_code`, `params`, `field_errors` (§6). Custom methods are `:verb` paths (`:move`, `:restore`, `:export`).

Problem code `module.off` (403) is answered by the registry's `ModuleGate` (`core/application/service/setting/Modules.go:773-905`), not by the whiteboard code.

Request body bound: every JSON request is capped by the global `HUBTASK_MAX_BODY_BYTES`, default **1 MiB** (`presentation/rest/Request.go:25-26, 82-112`; `infrastructure/environment/EnvConfig.go:163`; `security.md` §9 "Request sizes"). No whiteboard route has its own larger bound (`limitFor` lists only media content, WOPI and mail). **Not found:** any test that saves a 5,000-object scene through this bound. Inference: a full scene of 5,000 elements with words, or with strokes of up to 2,000 numbers each, can exceed 1 MiB, so a board can hold objects the save path cannot carry.

---

## 4. Realtime protocol and persistence

Sources: `presentation/realtime/{Protocol,Handler,Budget,Relay}.go`, `core/application/service/realtime/{Documents,Coverage}.go`, `docs/architecture/offline-sync.md:585-711` (§13), `api/openapi.yaml:23536-23585`.

* **CRDT: yes, Yjs, merged only by clients.** The server stores and orders updates and never merges (`Document.go:4-13`; offline-sync §13 `:587-596`). A Go CRDT library was refused by the owner ("A Go CRDT library: no — clients merge (Yjs); the server keeps the update log", `docs/backlog/suite/accepted.md:52-53`; decision D-04 `docs/backlog/suite/decisions.md:87-105`). No ADR covers the live document; ADR-0098 decision 3 accepts a Yjs-compatible CRDT on the client (`docs/adr/ADR-0098-…:39-43`).
* **Board's Yjs shape (client, documented):** each object a map of its own keyed by id, ordered by a number per object, naming the account that put it there (`by`, never in the saved scene) (`offline-sync.md:665-672`). Votes/timer in the same doc (`domain-model.md:1131-1136`).
* **Framing:** varuint type + payload; `0` sync (step1/step2/update), `1` awareness, `100` writer's snapshot (seq, state), `101` server asks for a snapshot (`Protocol.go:16-33`). Server sends snapshot as step2, the log after it, then an **empty** state vector to a writer (`Handler.go:355-380`; `Protocol.go:72-76`). Subprotocol `hubtask.v1`; bearer as `hubtask.bearer.<token>` (`Handler.go:25-28`).
* **Coverage reader:** the server parses Yjs update encoding v1 headers only (per-client clock ranges of structs and delete set), refusing unreadable updates (`realtime.update_unreadable`) and snapshots that do not cover the log (`realtime.snapshot_incomplete|snapshot_unreadable`) (`Coverage.go:16-60`; `Documents.go:167-260`). Depth bound 1000, clock bound 2^53-1 (`Coverage.go:44-48`).
* **Authorisation:** `Locator` for kind `whiteboard` answers the hub path, READ/WRITE_ITEMS; a trashed board is not found (`core/application/service/whiteboard/Locator.go:15-27`). Asked at open and before every catch-up (no record); access lost → close 4403; credential rechecked every 30 s → 4401 (`Handler.go:116-118, 270-292`; `offline-sync.md:620-636`). Reader-only connections are handed everything; their updates refused `realtime.read_only` (`Handler.go:427-430`).
* **Module switch on the realtime door: not found.** Neither `Documents.Open/Append`, `Locator.Locate`, `Handler.Serve` nor `presentation/rest/RealtimeController.go` consult the module switch (grep for `module` in those files found nothing). The `ModuleGate` wraps catalogue use cases only (`Modules.go:881-905`). Inference: a board's live document can be opened and written while the whiteboard module is off at its hub/workspace. Not verified by a test either way.
* **Persistence:** append under the head's row lock; each insert rings `hubtask_notify_change` (0237:87-90) and a per-document `hubtask_document` wake-up (`Handler.go:86-89`; `offline-sync.md:637-640`). Opening reads snapshot + ≤ 2000 updates, paging the rest (`Documents.go:93-130`; `Handler.go:493-512`).
* **Compaction:** server asks a writer at ≥ 500 updates past the snapshot; counts "overdue" at 2,500; refuses appends at 5,000 (`realtime.compaction_overdue`) until a snapshot arrives (`Document.go:60-72`; `Handler.go:427-451`). Only writers compact; the place asked for is what that connection holds (`Handler.go:382-392`). A snapshot not asked for is ignored (`Handler.go:466-469`).
* **Budgets (per process):** connection 2 MiB/min after a burst of 16 MiB + 1 MiB; workspace 16 MiB/min after 64 MiB (`Budget.go:20-27`); past either → close 4429 `realtime.too_fast:<s>` (`Handler.go:50-56, 199-212, 551-556`). Read limit per message 16 MiB + 64 (`Handler.go:156`).
* **Timeouts:** write 10 s, idle 90 s, ping 30 s, poll 2 s without wake-ups, access recheck ≤ every 5 s, refresh 30 s (`Handler.go:34-43`).
* **Connection caps:** shared with the change stream: `HUBTASK_STREAM_PER_CREDENTIAL 8`, `_PER_TENANT 512` (multi mode), `_PER_PROCESS 1024`; over cap 503 + Retry-After (`docs/architecture/deployment.md:434`; `openapi.yaml:23560-23565`).
* **Awareness:** never stored; ≤ 16 KiB a message; per-reader buffer of 16, dropped when full (`Relay.go:13-15, 76-89`); across processes via `hubtask_awareness`, every 100 ms, packed < 7,900 bytes, only while another relaying process announced itself (`offline-sync.md:644-655`).
* **Saved scene vs. live doc:** a writer seeds an empty live doc from the saved scene and saves the scene beside it "a moment after the drawing stops, without `If-Match`"; a reader draws the saved scene until the doc holds something (`offline-sync.md:665-672`). The server never compares the two. Every writer client saves the whole scene (last write wins); each save runs `UpdateWhiteboard` → UPDATE of the full jsonb (and the reference trigger re-parsing every element's text), a version insert or fold with the full scene, a change-log record carrying the **whole scene** as payload (`Studio.go:95-106`), and an audit entry (`Boards.go:336-347`).
* **Retention:** `DOCUMENT_HISTORY` removes compacted updates and superseded snapshots 30 days after the covering snapshot; the newest snapshot + later updates are never aged out (`offline-sync.md:697-705`).
* **Erasure:** board removed → document removed by trigger (0267).
* **Stated/measured budgets:** QS-32 — 5,000 objects, two people drawing, ≥ 50 fps pan/zoom, opens < 3 s, "60 fps measured" in Chromium via `apps/webapp/e2e/whiteboardframes.test.mjs` (`arc42.md:598`; UC-CNV-01 check 10). Support matrix: 5,000 objects measured; live document 1 MiB/update, 16 MiB/snapshot, "30 writers on one document for two minutes (S5)" ended equal (`docs/architecture/support-matrix.md:168-170`; `observability-reliability.md:408-409` — it does not say the document was a board). Research targets, **not measured** anywhere I found: collaboration latency < 150 ms P95, ≥ 50 editors / ≥ 300 viewers, ≥ 20,000 objects usable, hard limit 50,000, PDF export of 5,000 objects < 30 s as background job (`docs/backlog/suite/research/products-2026-10.md:377-382`).
* **Operator signals:** `hubtask_realtime_document_backlog_total{outcome=overdue|refused|incomplete}` (A-24), `hubtask_realtime_awareness_relayed_total{outcome}` (A-22), the public WebSocket probe `/api/v1/realtime/probe` every 5 min, `health.realtime_unreachable`, `live_editing` degraded, A-40 (`observability-reliability.md:201`; `offline-sync.md:617-618, 653-655, 710`).

What would limit bigger/richer boards (from the above; inference where marked):
1. `MaxElements 5000` in domain, DB CHECK (0240:17, 0241:12), contract `maxItems: 5000`.
2. The whole-scene save in one JSON body under the 1 MiB global limit (inference: binding before 5,000 rich objects).
3. Per-save write amplification: full scene × (board row, version row, change-log payload) + trigger reparse of all texts (inference from code).
4. Snapshot ≤ 16 MiB and per-connection budget 2 MiB/min (`Budget.go:24-27`) — a paste of many images is not bytes in the doc (images are media), but big text/strokes are.
5. Element shape is closed (no extension field); new kinds need contract enum + `CheckScene` + `EncodeScene/DecodeScene` + client. During a rolling update an older pod refuses an unknown kind (`element_kind_unknown`) and `DecodeScene` silently drops unknown JSON members (`infrastructure/postgres/WhiteboardRepository.go:37-112`) (inference).
6. Comments list ≤ 1000 without a cursor; backlinks ≤ 200 per kind.

---

## 5. Doors parity

| Capability | Web app | REST | MCP | hubctl | Automation |
|---|---|---|---|---|---|
| 17 catalogue use cases (§3) | yes (UC-CNV-*) | generated doors (`presentation/rest/Doors.gen.go`, 44 mentions) | generated from the registry, no per-tool code (`presentation/mcp/ToolRegistry.go` package comment) | generated `whiteboard ls/create/get/set/rm/move/restore/export/backlinks/comments/comment/comment-set/comment-rm/place-file/versions/version/version-name` (`cmd/hubctl/Doors.gen.go:3343-3470`; group help `:33`) | every registered use case is an action by name, e.g. `CREATE_WHITEBOARD` (`core/application/usecase/Registry.go:147-149, 252-254`; scope lookup `cmd/server/main.go:6516-6524`). Not traced whether `core/application/service/automation/Actions.go` narrows it |
| Live drawing (Yjs) | yes (`packages/editor` `LiveDocument`, `packages/whiteboard`) | WebSocket only (delegated, `x-hubtask-rest-to: Realtime`) | no | no | no |
| Votes, timer, cursors, follow | yes (in live doc / awareness) | no | no | no | no |
| SVG/PNG/PDF export | client only (`Boards.go:491-493`; UC-CNV-03 checks 2, 5) | native JSON only | native JSON | native JSON | native JSON |
| Native import | client parses the file (`apps/webapp/src/lib/data/whiteboards.ts:42-44`) and calls CreateWhiteboard with `elements` | via CreateWhiteboard | via CreateWhiteboard | `whiteboard create` | via action |
| Note → entry | client composes CreateWorkItem + UpdateWhiteboard (UC-CNV-02; no server use case for "convert") | — | — | — | — |
| Automation triggers on boards | — | — | — | — | **none found**: no `whiteboard` in `core/domain/model/automation` or `core/application/service/automation`; trigger kinds `Rule.go:106-150` |
| Search | title, file names, comment words (`db/queries/SearchKinds.sql:12-20, 176-200`); **object texts on the board are not searched** | `/search` | — | — | — |

Hubctl demo data seeds boards and a comment (`cmd/hubctl/DemoContent.go:1002-1035`). The parity test is named in `core/AGENTS.md` ("the parity test fails when the three disagree"); not read.

---

## 6. Module switch, settings, admin/operator surface, audit, retention, export, sync

* **Module key** `WHITEBOARD` (`core/domain/model/module/` — `Key` list incl. `Whiteboard`); off until a place switches it on; switching off hides, never deletes (module package comment). Settings entries `module.whiteboard` at INSTANCE/PLAN (`admin:instance`, operators) and WORKSPACE/HUB (`STRUCTURE`, OWNER/ADMIN) (`docs/reference/settings-matrix.md:190-193`). Rule: `domain-model.md:478-492`; UC-INS-21 (`docs/usecases/admin/UC-INS-21-switch-a-module-on.md`). The gate finds a board's hub through `whiteboard_id` (`cmd/server/main.go:6200-6222`; `Modules.go:780-858`). `hubctl` lists `whiteboard` among modules (`cmd/hubctl/Module.go:111`).
* **No other whiteboard setting exists.** Grep of the settings matrix finds only `module.whiteboard`; the retention kind is the only other knob. No per-workspace limits (max boards, max objects), no template governance, no guest/visitor setting, no export/import policy, no admin listing of boards across hubs (trash aside: `GET /trash?kind=WHITEBOARD`, `openapi.yaml:25738-25747`).
* **Quotas:** media storage "Unlimited unless a plan or the operator sets it" (`docs/architecture/multi-tenancy.md:396`); a `stored_bytes` quota (incl. whiteboard versions, realtime data) and an object-count quota (pages, boards, CIs) are **not built** (`docs/backlog/suite/final-runs-leftovers.md:259, 270`; grep for `stored_bytes` in code and contract finds nothing).
* **Audit** codes (`Studio.go:46-53`, `Files.go:23`, `History.go:28`, `Place.go:23`, `Comments.go:37-40`; matrix `docs/audit/event-matrix.md:1355-1380`): `whiteboard.created|changed|trashed|restored|exported|moved|media_placed|version_named` every time; `whiteboard.read` when refused; `whiteboard_comment.added|changed|deleted` every time. Title and comment body are `Sensitive` (fingerprint), scene recorded as element count (`Studio.go:190-211`). Realtime refusals: `realtime.document.read|write` (`Documents.go:29-32`).
* **Retention** `WHITEBOARD_HISTORY`: workspace-only rule, HARD_DELETE; without a rule unnamed versions older than 90 days are thinned to the newest of each UTC day, threads kept; a rule ages resolved threads with replies; holds respected (`docs/architecture/data-retention.md:94`; `core/domain/model/lifecycle/Catalogue.go:366-425`; `core/application/service/lifecycle/DocumentRetention.go:216-260`). `TRASH` (30 days, min 7) removes a board with versions, comments, media rows and live document (`data-retention.md:76`). `DOCUMENT_HISTORY` for the live doc.
* **Tenant export / archive:** tables 45 `realtime_documents`, 51 `whiteboards`, 52 `whiteboard_versions`, 53 `whiteboard_media`, 110 `whiteboard_comments` (`docs/architecture/tenant-export.md:176-184, 241`); archive entity declarations `core/application/archive/Record.go:833-872`; `whiteboard_reference` rebuilt by trigger (`Record.go:1660`). Import writers `infrastructure/postgres/BackupImportTables.go:780-801, 1088-1098, 1363-1370` and `db/queries/BackupImport.sql:2658-2690` insert the JSON payload directly — **no `CheckScene` runs on a restored or imported scene** (only the DB CHECK).
* **Privacy:** a person's data copy reads `whiteboard.created_by/updated_by`, `whiteboard_version.author_id`, `whiteboard_comment.author_id/resolved_by` (`core/application/service/privacy/SubjectSource.go:137-140, 222`); erasure blanks comments (`Erasure.go:473`).
* **Sync (offline copy):** entities `whiteboard` (board with scene) and `whiteboard_comment`, filed under the hub, walked by `InitialSync` (`core/application/service/sync/InitialSync.go:48-99, 866-875`; port `core/application/repository/sync/Port.go:214-219`); records written on create/update/trash/restore/move and on comment changes (`Studio.go:95-106`; `Comments.go` `announceComment`). Read-only offline; neither is an entity of the push (`offline-sync.md:317, 686-689`). ADR-0108 made `whiteboard_comment` a change record.
* **Notifications:** COMMENT mention → `notification.whiteboard_id`, email job `queue.KindWhiteboardMentionEmail` (`core/application/service/notification/RecordWhiteboardMention.go:13-74`; `cmd/server/main.go:5545-5546`).

---

## 7. What the research backlog lists for whiteboards (verbatim rows)

Source `docs/backlog/suite/research/products-2026-10.md:275-382` (product names appear in research docs; see §8.4). Rows with tier SHOULD / LATER, verbatim:

§4.1 Canvas and objects
* `| SHOULD | Tables and mind-map nodes with auto layout |`
* `| SHOULD | Shape libraries (custom and imported, e.g. \`.excalidrawlib\`), icon sets |`
* `| SHOULD | Tags on stickies, filter by tag/author |`
* `| SHOULD | Auto-layout for diagrams (flowchart, tree) |`
* `| LATER | Diagram-as-code (Mermaid/PlantUML → shapes and back) |`

§4.2 Facilitation
* `| SHOULD | AI clustering by theme and summary to a wiki page (Confluence, Miro) |`
* `| SHOULD | Presentation mode stepping through frames; "bring everyone to me" |`
* `| SHOULD | Private mode (hidden stickies until reveal) for retros |`
* `| SHOULD | Visitor/anonymous participants with link (admin-controllable) |`
* `| LATER | Breakout areas, music, reactions overlay |`
* `| LATER | Live polls and icebreaker widgets |`

§4.3 Templates
* `| SHOULD | User story map (backbone of activities → stories → releases) |`
* `| SHOULD | Mind map |`
* `| SHOULD | PI planning / program board with teams × iterations and dependency strings |`
* `| SHOULD | Lean canvas, SWOT, impact/effort matrix, RACI |`
* `| SHOULD | BPMN-lite (events, tasks, gateways, pools/lanes) |`
* `| SHOULD | Customer journey map, service blueprint |`
* `| LATER | Tenant template gallery with governance (approved templates) |`

§4.4 Diagram types
* `| SHOULD | ERD (entities, attributes, crow's-foot notation) |`
* `| SHOULD | UML: class, sequence, activity (subset) |`
* `| SHOULD | Network/infrastructure diagrams with IT icon set (servers, cloud, firewall); objects linkable to asset records (product 8) |`
* `| SHOULD | Org chart |`
* `| LATER | Full BPMN 2.0 with executable mapping to workflows (product 1) |`
* `| LATER | C4 / architecture diagrams with live links to records |`

§4.5 Connected work
* `| SHOULD | Bulk convert a frame of stickies to items; create from a column with status mapping |`
* `| SHOULD | Insert a live board/list view (query) |`
* `| SHOULD | Embed whiteboard (or a frame) in a wiki page, kept live |`
* `| LATER | Dependency strings on canvas create real dependencies (product 2) |`

§4.6 Import / export
* `| SHOULD | Import Excalidraw (\`.excalidraw\`), tldraw (\`.tldr\`) |`
* `| SHOULD | Import draw.io/diagrams.net XML; export draw.io (for wiki embedding) |`
* `| SHOULD | CSV → stickies (and back) |`
* `| LATER | Import Miro board (via REST API, OAuth) *(unverified how complete Miro's API export is)* |`
* `| LATER | Import/export Visio (VSDX) *(unverified effort; Lucid supports it)* |`

§4.7 Accessibility
* `| SHOULD | Outline/list view of the board (frames → objects) as accessible alternative |`
* `| SHOULD | Respect reduced motion; zoom without loss of focus |`

Cross-product matrix (`:738, :739`): "Wiki page → Whiteboard … 'Open as whiteboard' from a page outline (headings → frames)"; "Whiteboard → Tasks … dependency arrow → dependency"; "Whiteboard → Wiki … Cluster summary (AI) → page; retro board → retro page with action items".
Product line M4 (`docs/backlog/suite/products.md:16`): story map, PI board and mind map are SHOULD.

Already built from SHOULD rows (per use cases): bulk convert a frame (UC-CNV-02 check 7), embed board/frame in a page live (UC-CNV-03 check 6), outline/list view (UC-CNV-01 check 13), user story map template (UC-CNV-04 check 5).

Use cases that cite these rows as out of scope ("Where it ends"): UC-CNV-03 "no import of other tools' boards (Excalidraw, tldraw, draw.io) and no CSV of notes - the following release"; UC-CNV-04 "No shape libraries, icon sets, tables, mind-map nodes with automatic layout or diagram types beyond the flowchart's shapes - the research's *Should* rows. No template a workspace makes and governs itself."; UC-CNV-05 "No private mode …, presentation mode, visitors by link, reactions or polls - the research's *Should* and *Later* rows"; UC-CNV-06 "Two versions are not drawn side by side or as a difference." (files in `docs/usecases/whiteboard/`). UC-CNV-10 is `state: partial` (check 7, `UC-CNV-10…md` *Today*). UC-CNV-01..03 `built`, 04..09 `verified`.

Decisions/accepted items on boards: WHITEBOARD_HISTORY (`accepted.md:102-103`, `:122-123`); per-hub trash listings deprecated, who trashed recorded (`accepted.md:298, 380`); "A PDF renderer: not now" (`accepted.md:50-51`); platform module note "Last wave — valued in workshops, rarely decisive in procurement" (`docs/backlog/suite/modules/platform.md:48-52`). `decisions.md:208` asks whether P-19 is adopted for knowledge/whiteboard/goals (status not read further).

---

## 8. Existing importer pattern and rules for untrusted files

### 8.1 Three patterns exist today
1. **Job import through the archive (`POST /imports`)** — `docs/architecture/backup-restore.md` §9; contract `api/openapi.yaml:9860-9906, 42343-42380`. File uploaded as media `usage: IMPORT`, confirmed (scanned where ClamAV runs); `ImportEntries` (Permission STRUCTURE, **no `Module`**, `core/application/service/importer/ImportEntries.go:142, 170`) queues a job; `Runner` reads the bytes back (bounded by `MaxBytes` = upload limit, `Runner.go:56-58, 204-232`), a **server-side converter in `infrastructure/importer`** turns them into `archive.Record`s in memory (`core/application/repository/importer/Port.go:93-118`), and the restore's applier lands them in MERGE/skip; identities derived from the source so a re-import is a no-op; dry run; run report with refused rows; file deleted at the end. Converters wired in `cmd/server/main.go:889-900`: CSV, TRELLO, GOOGLE_TASKS, MICROSOFT_TODO, JIRA, CONFLUENCE, MARKDOWN, HTML, DOCX, XLSX (`core/domain/model/importer/Import.go` `Kind` consts). Pages-landing kinds take no collection (`LandsPages`). Archive entities for boards exist (`Record.go:833-872`), so a converter could emit `whiteboards` records — but then the scene bypasses `CheckScene` (§6).
2. **Synchronous in-use-case import** — `importPlan` `POST /collections/{id}/plan:import` (`openapi.yaml:168-205`): file text inline in JSON (`maxLength 524288`), parsed in the **domain** with the standard library (`core/domain/model/planning/ProjectFile.go`, `MaxFileBytes 512 KiB`, `MaxImportedEntries 500`, `MaxImportedLinks 2000`; called from `core/application/service/planning/Import.go:84`), applied through ordinary use cases, all or nothing, dry run.
3. **Client-side parse** — the native `hubtask.whiteboard` v1 file is parsed by the web app (`apps/webapp/src/lib/data/whiteboards.ts:42-44`) and sent as `elements` to `CreateWhiteboard`, where `CheckScene` judges it (UC-CNV-03 check 1).

### 8.2 Bounds and rules for parsing untrusted input (as written)
* "A ZIP is bounded by what it yields, not what it declares: 256 MiB a member and 1 GiB in all, beyond which it is `imports.archive_unreadable`" (`backup-restore.md` §9 rules); code `infrastructure/importer/IssueTracker.go:46-47, 268-275`. XLSX part ≤ 64 MiB, ≤ 100,000 rows, ≤ 1,000 columns (`core/shared/spreadsheet/Xlsx.go:25-29, 79-80`); the XLSX reader "is fuzzed to refuse rather than fail on any bytes" (UC-IMP-01 check 10).
* A file not of its kind → `imports.file_not_kind`; unserved kind → `imports.kind_unsupported` (UC-IMP-02 check 7); converters keep titles to one line and strip NUL (`backup-restore.md` §9).
* Upload: `HUBTASK_MAX_UPLOAD_BYTES` 64 MiB; with a scanner ≤ `HUBTASK_CLAMD_STREAM_MAX_BYTES` 25 MiB; ClamAV scan, `media.infected`, `PENDING_SCAN` never downloaded (`security.md` §7 `:155-183`; `deployment.md:417, 435`).
* MIME: the sniffed type wins; a claim contradicting the sniff on an inline type is refused; SVG sniffs as XML and is stored as claimed but **never served inline**: only PNG/JPEG/GIF/WebP (+ audio/video) are inline; everything else, SVG and PDF included, is an attachment from a sandboxed origin (`core/domain/model/media/Delivery.go:15-100`; `security.md` §9 media origin `sandbox`). UI CSP has no `unsafe-inline`/`unsafe-eval`; `img-src 'self' data: blob:` (`security.md:281`). Markdown is stored raw and sanitised by the client (`security.md:149-150`). Inbound mail "is hostile input … every bound is checked before allocation" (`security.md:151-154`).
* No third-party parsing library is used for importers: `archive/zip`, `encoding/xml`, `golang.org/x/net/html` (§9). Rule 1: no third-party import in `core/domain`/`core/port`; a new dependency is the owner's decision (`AGENTS.md`, "What you do not decide yourself").
* No outbound fetch of foreign resources by importers: "Attachments stored behind the other app's sign-in are not fetched" (UC-IMP-02); a wiki "picture from outside the export is left out" (UC-IMP-05 check 7); outbound HTTP only through `GuardedClient` (rule 6); NG-phone-home (UC-IMP-02 "Where it ends").

### 8.3 Where parsing runs
Server: `infrastructure/importer` (job) and `core/domain/model/planning` (sync). Client: the native whiteboard file. No board-related converter exists server-side.

### 8.4 Product names
Rule: "No other product's name in the implementation … an import format carries its name" (`docs/architecture/engineering-guidelines.md:49`, item 17; AGENTS.md working rule). Precedent: import kinds `TRELLO`, `JIRA`, `CONFLUENCE`, `MICROSOFT_TODO`, `GOOGLE_TASKS` (`Import.go`; `KindIssueTracker Kind = "JIRA"` with comment "the value is the format's name"), and `ImportKind` descriptions name them (`openapi.yaml:42343-42360`), while Go identifiers stay generic (`IssueTracker`, `Wiki`). Research docs name competitors freely (`products-2026-10.md:277-282`); use cases name them only in "Where it ends" (UC-CNV-03) and as import sources (UC-IMP-02, -05). `foundation.md:64` names candidate canvas engines.

---

## 9. Go dependencies relevant to parsing (direct requires in `go.mod`)
`github.com/beevik/etree v1.8.1` (XML DOM; used by `infrastructure/saml` only), `github.com/coder/websocket v1.8.15` (realtime), `golang.org/x/net v0.63.0` (`html` used by HTML/Wiki importers), `golang.org/x/text v0.44.0`, `gopkg.in/yaml.v3`, `cel.dev/cel-go`. Indirect: `github.com/klauspost/compress v1.20.4`. Standard library in use for importers: `archive/zip`, `encoding/xml`, `encoding/json`. **No** PDF library, image decoder library, SVG library, or Go CRDT/Yjs library (PDF renderer refused "not now", Go CRDT refused: `accepted.md:50-53`). `image/*` stdlib use found only outside importers (grep list).

---

## 10. Fragile spots, gaps, known traps

1. **Body limit vs. whole-scene save** — §3; no test found (inference that it binds before 5,000 rich objects).
2. **Realtime door ignores the module switch** — §4 (not found in code; untested).
3. **Imported/restored scenes skip `CheckScene`** — `BackupImport.sql:2658-2690`; only DB CHECKs hold. An importer emitting `whiteboards` archive records would need its own validation (inference).
4. **Scene may name media not placed on the board** — `CheckScene` checks only a non-zero id (`Scene.go:440-443`); readers then cannot read it (`ReadMedia.go:412-415` grants via placement). `AttachWhiteboardMedia` does not check the object's `Usage` (`Files.go:46-108`).
5. **Write amplification per save** — full scene in board row, version row, change-log payload (`Studio.go:95-106`), plus trigger reparse (0240:58-84). Every writer client saves; no server-side debounce (client debounce per `offline-sync.md:669-670`).
6. **Closed element schema; rolling updates** — unknown kinds refused by an older pod; unknown members dropped by `DecodeScene` (inference, `WhiteboardRepository.go:37-112`). `EncodeScene`/`DecodeScene` and `ElementsOutput`/`elementOf` are three hand-kept mappings of the same shape (`Studio.go:235-399`, `WhiteboardRepository.go:37-112`).
7. **Element description drift** — `elementsField` description lists objects up to "web links" and omits images and files (`Studio.go:402-406`).
8. **List cursor / limits** — boards cursor is a raw id, limit 1000 (not the 200/opaque-cursor rule); comments ≤ 1000 without cursor (`Comments.go:28`).
9. **Search does not read object texts** (`SearchKinds.sql:12-20`).
10. **No server-side PDF/SVG/PNG**; exports drawn by the client (`Boards.go:491-493`); research wanted PDF of 5,000 objects as a background job.
11. **Compaction only by writers**; a board nobody writes on with a long log is bounded by refusal at 5,000 (`Document.go:66-72`; SY-F `offline-sync.md:710`). Degraded single-writer editing "changes the sync protocol … needs a finding issue or its own concept" (`final-runs-leftovers.md:293`).
12. **Cascading reply FKs** — "the parent FKs of page and board comments still delete replies with their parent (ON DELETE CASCADE)" (`final-runs-leftovers.md:157`); `whiteboard_version` author FK among 73 unindexed cascades (`:204`).
13. **Closed earlier findings (checked in code):** 999/1001 create race — now an advisory lock `LockHubWhiteboards` (`db/queries/Whiteboard.sql:67-70`); comment DELETE retry answers done (`Comments.go:347-350`); per-hub trash listing deprecated (`openapi.yaml:25738-25747`); who trashed recorded (0378). Listed as found in `final-runs-leftovers.md:584-588` and closed per `docs/backlog/suite/README.md:249, 260`.
14. **UI gap noted in the build plan:** "a whiteboard connector cannot be chosen or deleted in the UI" (`docs/backlog/work-surface/build-plan.md:157`) — client, not verified here.
15. **`known-traps.md`** has no entry specific to boards, realtime, media or imports (grep of the 120-line file); general traps that apply: writes outside `UnitOfWork.Within`, read-then-write without a lock, `Handler.Invoke` skipping validation, the registry refusing undeclared input keys (`known-traps.md:14-36`).
16. No TODO/FIXME in whiteboard or realtime Go code (grep).

### Not read / not determined
* `packages/whiteboard` and `apps/webapp` whiteboard code beyond the native-file parser lines; the Yjs document layout is taken from `offline-sync.md`, not from code.
* `core/application/service/automation/Actions.go` (whether it narrows which use cases are actions); the parity test itself.
* `infrastructure/postgres/WhiteboardCommentRepository.go`, `DocumentRetention.go`, `SnapshotRepository.go` bodies; the realtime Postgres repository.
* Which roles hold WRITE_ITEMS vs READ (the permission catalogue was not read).
* ADR-0100 beyond decision 3; `docs/backlog/suite/drafts/`; `docs/backlog/navigation/*`.
* Whether S5 (30 writers) ran on a board or a page.
