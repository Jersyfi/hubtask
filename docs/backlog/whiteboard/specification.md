# The whiteboard, grown up — the server's specification

**For** the worker who builds the concept's server side in concept mode: the scene model, the
data, the contract, the use cases and their doors, the file conversion, security, privacy, audit,
retention and budgets, and the use-case texts. **Read before it:** the concept
[`README.md`](./README.md) (the product decision; this file does not change its scope) and, for
what the screen does with what is specified here, [`specification-client.md`](./specification-client.md).

Every statement about today's code was read at `4ef5b1b9a` and is cited `path:line`. The research
the concept rests on is in [`research/`](./research/): `server-inventory.md`, `client-inventory.md`,
`issues.md`, `import-formats.md`. Where this file decides something the concept left open, it says
so in §12 with the reason. This file is also the design brief the concept needs
(`.agents/skills/design-brief/SKILL.md`): what changes for a person is §9, the precedents are
named in §3–§6, the alternatives in §12.2, the unknowns in §12.3, the order in §2.10.

---

## 1. Premises

Every statement the concept (§2, §5–§11) makes about today's system that the server side builds
on, where it was checked, and whether it holds.

### 1.1 The findings the concept names

| # | Statement | Checked at | Verdict |
|---|---|---|---|
| S-4 | The native export writes its audit entry outside a transaction and fails every time (#1920) | `core/application/service/whiteboard/Boards.go:497-511` reads with `Studio.readable`, whose transaction (`Studio.go:168-188`, `WithinReadOnly`) has ended when `record` runs at `Boards.go:510`; `record` calls `Audit.Append` (`Studio.go:191-211`); the production sink takes the transaction from the context (`infrastructure/postgres/AuditSink.go:55-61`) and answers `postgres.no_transaction_in_context` without one (`infrastructure/postgres/Tenant.go:336-341`); the sink is wired at `cmd/server/main.go:475, 513` | **holds.** Every other `record` call runs inside a `Within` (`Boards.go:100, 347, 449`; `Files.go:104`). The service test passes because its unit of work runs any callback (`Boards_test.go:41-47`), the trap `docs/architecture/known-traps.md:16` names. Fix and test: §5.3, §10.1 |
| S-15 | Every JSON request is bounded at 1 MiB; a full board is larger | `presentation/rest/Request.go:80-96` (`limitFor`: only `PUT …:content`, the WOPI contents and the mail doors get another bound), `infrastructure/environment/EnvConfig.go:163` (`HUBTASK_MAX_BODY_BYTES`, default `1<<20`). `PATCH /whiteboards/{id}` (`api/openapi.yaml:25814-25838`) and `POST /hubs/{hubId}/whiteboards` fall to `MaxBodyBytes` | **holds**, measured below (§1.2) |
| S-16 | Every writing client saves the whole scene; each save writes it three times | Server side of one save: the board row (`Boards.go:336`), the version, folded or new (`Boards.go:341`, `Version.go:39-53`), the change record whose payload is the whole board with its scene (`Studio.go:97-106`), the audit entry (`Boards.go:347`); the reference trigger re-reads every element's text (`db/migrations/0240_whiteboard.sql:61-93`) | **holds.** The client side is the client writer's (`specification-client.md` §1.1). Cost with the new saver: §11.2 |
| S-17 | The live document's door does not ask the module switch | `core/application/service/realtime/Documents.go:93-130` (`Open`), `:132-152` (`Since`), `:294-306` (`locate`) ask the kind's `Locator` and the authoriser only; `core/application/service/whiteboard/Locator.go:21-27` answers a path and two permissions; the module gate wraps only catalogue descriptors that declare a module (`core/application/service/setting/Modules.go:881-905`) | **holds.** The page's live document has the same gap (`core/application/service/knowledge/Locator.go:44`); §5.6 closes both with one mechanism |
| S-18 | A scene may name a file that was never placed on the board | `core/domain/model/whiteboard/Scene.go:440-443` checks a non-zero id only; reading a board's file is granted through its placement (`core/application/service/media/ReadMedia.go:220-222`) | **holds.** Naming an id grants nothing, so it is a consistency gap, not a leak. §5.4 |
| S-22 | Search finds a board by its title, its files and its comments, not by its words | `db/queries/SearchKinds.sql:12-20` (title, `strpos`), `:176-188` (file names), `:190-200` (comment words); the `whiteboard` table has no search column (`0240_whiteboard.sql:13-28`) | **holds.** §3.3 |

### 1.2 S-15 measured: the encoded size of a full board

The size is that of the stored form, `EncodeScene` (`infrastructure/postgres/WhiteboardRepository.go:37-84`):
compact JSON, empty members left out, `x`, `y`, `width`, `height` always written. It was computed
with a script that writes the same shape (`json.dumps` with `separators=(',',':')`); a Go
benchmark in §10.4 asserts the same numbers from `EncodeScene` itself.

| One object | Bytes | × 5,000 + array |
|---|---|---|
| A note of today: 20-character id, coordinates with decimals, 56 characters of words, a colour | 183 | 0.87 MiB |
| The same note with a text size of version 2 | 198 | **0.94 MiB** |
| A note at the text bound, 2,000 ASCII characters | 2,127 | 10.1 MiB |
| A note at the text bound, 2,000 four-byte characters (emoji) | 8,127 | 38.8 MiB |
| A typical drawn stroke: 40 points at 0.1 precision (`packages/whiteboard/src/draw.ts:57`) | 551 | **2.63 MiB** |
| A stroke at the bound: 1,000 points in an 800 × 600 box | 11,830 | 56.4 MiB |
| A stroke at the bound with five-digit coordinates | 16,145 | 77.0 MiB |

The request is larger than the stored form: `ElementsOutput` writes `text`, `color_token` and
`locked` for every object (`core/application/service/whiteboard/Studio.go:240-242`), and the
client sends what its live document holds. **Conclusion:** a board of 5,000 typical notes stands
at the 1 MiB bound; a board of 5,000 typical strokes, or of fewer objects with long words, is
refused by the body bound (`request.body_too_large`, `presentation/rest/Problem.go:181-192`) before
the domain's 5,000 could speak. The bound applies to `PATCH /whiteboards/{id}`: nothing in
`limitFor` names it. Whether a test saves a full board was not determined beyond the inventory's
search (`research/server-inventory.md` §3: none found).

### 1.3 What an older client and an older server do with what this concept adds (A-10)

| Who | What it does | Where |
|---|---|---|
| A client of today, reading the live document | Projects each object from a fixed list of members (`packages/whiteboard/src/scene.ts:367-386`): any other member stays in the object's `Y.Map` but is **missing from the scene it saves**. An unknown kind passes as its string with only the common members (`scene.ts:370`). A card's target is **forced to `ENTRY`** (`scene.ts:380-381`), so a card of a page would be saved as a card of an entry with the page's id | read whole |
| — writing | `write` touches only the listed members (`scene.ts:75, 358-365`), so `update` leaves unknown members alone, but `seed` (`scene.ts:323-334`) and `replace` (`scene.ts:301-320`) build new maps from the listed members only: seeding an empty live document from a version-2 scene, or bringing back a version, drops the new members **in the live document** | read whole |
| — reading the native file | `readNative` accepts `version === 1` only (`apps/webapp/src/lib/data/whiteboards.ts:40-48`) | read |
| A server of today (a pod not yet updated) | Reads a save's elements from a fixed list (`Studio.go:313-382`) and ignores the rest; refuses an unknown kind (`Scene.go:341-343`), outline (`:378-380`), head (`:397-399`) and a card's target other than `ENTRY` (`:448-450`); stores and reads a fixed struct (`WhiteboardRepository.go:37-112`), dropping unknown members on both ways. Its registry refuses an input key it does not declare (`usecase.field_unknown`, `known-traps.md:30`) | read |
| The database | `whiteboard.scene` is checked only as an array of at most 5,000 (`0240_whiteboard.sql:18`); no member or kind is constrained there | read |

What protects the saved scene is §2.10. In short: a new client names `scene_version: 2` on its
save; a save without it is refused once the board's stored scene holds anything of version 2;
nothing in the live document is ever lost, and the client of today shows its existing save-failed
message.

### 1.4 Further statements of the concept about today

| Statement | Checked at | Verdict |
|---|---|---|
| §2.1 "At most 5,000 a board, 2,000 characters a text, 500 files" | `Scene.go:25, 27`; `0240_whiteboard.sql:18`; `core/application/service/whiteboard/Files.go:25-27` | holds |
| §2.1 "One version per ten-minute session" | `core/domain/model/whiteboard/Version.go:17, 39-53` | holds |
| §2.1 "The module switch … the `WHITEBOARD_HISTORY` retention rule. No other setting" | `docs/reference/settings-matrix.md:190-193` (per `research/server-inventory.md` §6), `core/domain/model/lifecycle/Catalogue.go:421` | holds |
| §5.2 "an emoji picker of the editor" | `packages/editor/src/index.ts:24` exports shortcodes only (`EMOJI_SHORTCODES`, `emojiOf`, `shortcodeAt`); the picker is the web app's `apps/webapp/src/lib/pages/EmojiPicker.svelte:11-15` | **false as worded**: the picker is the app's, not the editor package's. The client writer reuses it (`specification-client.md` §16) |
| §5.2 small in-place rich text | `packages/editor/src/index.ts:17, 23` (`createPageEditor`, the whole page editor, `editor.ts:415-438`), `:10` (`fromMarkdown`, `toMarkdown`, `parseInline`, `textOf`) | holds as a fact: no small field exists; the Markdown functions are reusable. The client writer decided (`specification-client.md` §16) |
| §5.8, A-11 "the reader the file viewer already uses" | `apps/webapp/package.json:38` (`pdfjs-dist` 4.10.38), used at `apps/webapp/src/lib/files/pdf.ts:12-18` | holds; in no package under `packages/` |
| §5.9 "the link between the two entries that the planning module keeps, where that module is on" | `LinkEntries` (`core/application/service/work/Links.go:438-466`) declares no module; the planning use cases set `module.Planning` (`core/application/service/planning/Planner.go:420-421`); the module key exists (`core/domain/model/module/Module.go:27`); the use case is `docs/usecases/planning/UC-PLN-01-say-that-one-piece-of-work-waits-for-another.md`. The link needs WRITE_ITEMS at the source's collection and READ at the target's (`Links.go:261, 272`; its summary, `Links.go:442-446`) | **false**: a link between entries is the base product's and needs no module. *Make it a dependency* is offered wherever both cards are entries, the end's card is available to the reader, and the person may write the start's entry. The concept says so (§5.9) |
| §5.9 a card of a page or a board | `references:resolve` answers ENTRY, HUB, COLLECTION, VIEW, PAGE, CI, WHITEBOARD, DASHBOARD, GOAL (`core/domain/model/reference/Reference.go:22-35`, `core/application/service/work/Links.go:956-1017`); SPRINT falls through to unavailable (`Links.go:1019`). A PAGE answers title, icon, hub and `due_for_review` (`Links.go:1197-1212`); a WHITEBOARD answers title, hub and `element_count` (`core/application/service/work/LinksWhiteboard.go:118-127`), the anchor echoed and **no frame looked up** (`Links.go:974-980`) | holds for both kinds; a frame's name is not answered (§12.3) |
| §4, W-14 "the board says how full it is" | Limits are announced in `/meta/capabilities` as an open map (`core/application/service/meta/GetCapabilities.go:569-588`; `api/openapi.yaml:43615-43617`) | holds as a place; nothing announces a board's limits today |
| A-8 "the pattern of the plan's import" | `importPlan` takes the file inline as a JSON string of at most 512 KiB (`api/openapi.yaml:168-207`), parses in the domain with the standard library (`core/domain/model/planning/ProjectFile.go:37-39, 74`), all or nothing, with a dry run (`core/application/service/planning/Import.go:67-92, 229`) | holds; a board's files can carry pictures and archives, so §6 takes both an upload and inline text |
| A-9 "places the caller's own" | Placing is its own use case today (`Files.go:36-108`): own upload, or one held by a board the caller may read, READY only | holds as precedent; §5.4 adds the save's part |
| A-11 "archives and XML use the standard library" | `archive/zip`, `encoding/xml` are used by the importers; `golang.org/x/net` is already a direct dependency and its `html` package is used by the HTML and wiki importers (`research/server-inventory.md` §9) | holds |
| §7.4 "read through the same door the board reads them" (#1921, L-1) | The only byte route on the API's origin is `GET /media/{mediaId}:content`, "the download target of a local-storage installation" (`api/openapi.yaml:23177-23230`; `presentation/rest/MediaController.go:87-118`). On object storage the target is a presigned address on the bucket's origin, readable by a page only where the bucket answers with its origin; Hubtask writes that rule (`infrastructure/storage/BucketCORS.go:190-196`), an operator's own bucket may not | **holds for local storage and for buckets with Hubtask's rule; no same-origin route exists for other buckets.** Not added here (§12.3, O-2) |
| L-3 "named after its template, an empty one after the day" | `WhiteboardCreate.required: [title]` (`api/openapi.yaml:46274-46276`); `CheckTitle` refuses an empty title (`core/domain/model/whiteboard/Board.go:154-170`) | holds: the server sets no title, and must not (rule 8). The client sends the name in the reader's language |
| L-9 "with the module off at a hub, *Contents* still offers the templates" | The client learns a hub's modules from `GET /containers/{containerId}/modules` (`listContainerModules`, `api/openapi.yaml:20233-20252`, READ at the hub) and the workspace's from `/meta/capabilities`; every board use case is refused `module.off` 403 by the gate (`core/domain/model/module/Module.go:181-191`, `Modules.go:881-905`) | holds; the client hides on `listContainerModules`, not on a refusal. The live document's door joins the refusal in §5.6 |
| L-10 "a page offers no way to embed a board" | A page draws a board live where its body holds an image of a link to `hubtask:whiteboard/<id>#<frame>` (`packages/editor/src/markdown.ts:9-11`; `apps/webapp/src/lib/pages/PageEditor.svelte:146-149`); the "/" list offers view, mention, page, emoji, file and blocks (`PageEditor.svelte:527-555`), the view embed inserts kind `view` only (`PageEditor.svelte:826-831`), and no paste rule turns an address into the block | **partly false**: the drawing is built (UC-CNV-03 check 6), the way in is missing. Nothing of it is the server's; the check's wording "an address on a line of its own" does not match the grammar (an image of the address) — a correction, §9.3 |
| L-1 #1921 did not reproduce locally | see §7.4 row above | holds; the test that reproduces the case is §10.2 |
| An awareness bound of 16 KiB | `MaxAwarenessBytes = 16 << 10` (`core/domain/model/realtime/Document.go:59`); `CheckAwareness` refuses an empty or larger message (`Document.go:149-155`); the door calls it for every awareness message through `Documents.Relayable` (`core/application/service/realtime/Documents.go:272`; `presentation/realtime/Handler.go:452-455`). The 16 MiB at `Handler.go:156` is the frame read limit, set for snapshots | **holds**; `specification-client.md` §1.3 cites it |
| §5.6 below: the module check runs inside `locate`'s read-only transaction | `Modules.On` opens its own `WithinReadOnly` (`core/application/service/setting/Modules.go:158-175`); the unit of work joins a transaction already running in the context instead of opening a second one (`infrastructure/postgres/Tenant.go:196-200`) | **holds**: called inside `locate`'s `WithinReadOnly` (`Documents.go:300-304`), the check reads in that same transaction |
| §2.1 "Seventeen use cases" | `cmd/server/main.go:2619-2635` registers seventeen whiteboard descriptors | **holds** |
| §9.1 "the same building block" for a workspace's templates (P-18) | Page templates are pages with a flag in a hub (`db/migrations/0238_knowledge_page.sql:29`; `core/application/service/knowledge/Pages.go:349-367`). The workspace's own templates of entry trees are rows of `template` with a scope `TENANT`/`HUB`/`COLLECTION` (`db/migrations/0001_init.sql:412-424`, `0030_template_writable.sql`), written with STRUCTURE at the scope (`core/application/service/work/Template.go:440`), removed at once or kept under a hold (`core/application/service/work/ChangeTemplate.go:73-93`; `docs/architecture/data-retention.md:118-121`) | holds as precedents; §7 follows the second, the one for a workspace |
| §13 / Rule 10 "no user content in the audit" | `record` writes a board's title as a fingerprint and its scene as a count (`Studio.go:191-211`) | holds; the conversion's entry follows it (§8.3) |
| Unattended restore | A restored or imported archive writes the scene without `CheckScene` (`db/queries/BackupImport.sql:2658-2690`, per `research/server-inventory.md` §6) | holds; nothing here converts through the archive |

---

## 2. The scene, version 2

The scene stays one array of objects in drawing order, the last on top. Nothing is renamed or
removed. Every member below is in the wire format (`api/openapi.yaml`, schema `WhiteboardElement`),
the domain (`core/domain/model/whiteboard/Scene.go`), the stored form (`EncodeScene`/`DecodeScene`)
and the door's reader (`elementOf`), all four together. A member a kind does not carry is cleared
by `CheckScene`, as today (`Scene.go:372`).

### 2.1 The members

"Absent" is what the server stores and answers when the member is not sent. The stored form leaves
a member out when it holds its absent value; the answer writes it (§2.8).

| Member | Type | Bound | Absent | Kinds | Problem code (422, path `/elements/<i>/<member>`) |
|---|---|---|---|---|---|
| `id` | string | `^[A-Za-z0-9_-]{1,64}$`, unique | required | all | `whiteboards.element_id_malformed`, `…_duplicate` (today) |
| `kind` | enum | §2.2 | required | — | `whiteboards.element_kind_unknown` (today) |
| `x`, `y` | number | not NaN, \|v\| ≤ 1,000,000 | 0 | all | `whiteboards.element_out_of_bounds` (today) |
| `width`, `height` | number | not NaN, \|v\| ≤ 100,000; negative only for CONNECTOR | 0 | all | `whiteboards.element_size_invalid` (today) |
| `text` | string | NFC, valid UTF-8, no NUL, ≤ 2,000 runes; Markdown subset §2.4, stored raw | `""` | STICKY, SHAPE, TEXT, CONNECTOR (label), FRAME (name), IMAGE, FILE (caption), LINK | `…_text_too_long`, `…_text_malformed` (today). TABLE, STROKE: cleared |
| `color_token` | label token or null | the ten tokens | null (the kind's own) | all; it is the object's one colour: STICKY's paper, SHAPE's fill, TEXT's words, CONNECTOR's line, STROKE's ink, FRAME's colour, TABLE's head row | `whiteboards.element_colour_unknown` (today) |
| `stroke_token` **new** | label token or null | the ten tokens | null (the ink) | SHAPE (its outline) | `whiteboards.element_colour_unknown` |
| `stroke_width` **new** | enum `THIN`, `MEDIUM`, `THICK` | — | SHAPE `THIN`, CONNECTOR `MEDIUM`, FRAME `THIN`, STROKE `MEDIUM` (the pen's own width) | SHAPE, CONNECTOR, STROKE, FRAME | `whiteboards.element_stroke_unknown` |
| `stroke_style` **new** | enum `SOLID`, `DASHED`, `DOTTED` | — | `SOLID` | SHAPE, CONNECTOR, STROKE, FRAME | `whiteboards.element_stroke_unknown` |
| `fill` **new** | enum `SOLID`, `NONE` | — | `SOLID` (the colour, or paper where `color_token` is null) | SHAPE | `whiteboards.element_fill_unknown` |
| `rotation` **new** | number, degrees | 0 ≤ r < 360, not NaN | 0 | STICKY, SHAPE, TEXT, IMAGE | `whiteboards.element_rotation_invalid` |
| `text_size` **new** | integer, board units; a fraction is refused | 12 ≤ s ≤ 144 | 14 (M, today's size) for every kind that carries it, a connector's label and a frame's name included | STICKY, SHAPE, TEXT, CONNECTOR, FRAME, TABLE | `whiteboards.element_text_size_invalid` (params `minimum`, `maximum`) |
| `text_align` **new** | enum `LEFT`, `CENTER`, `RIGHT` | — | STICKY `LEFT`, SHAPE `CENTER`, TEXT `LEFT`, TABLE `LEFT` (today's drawing: `packages/whiteboard/src/svg.ts:184-186, 228-233`) | STICKY, SHAPE, TEXT, TABLE | `whiteboards.element_align_unknown` |
| `shape` | enum §2.2 (twenty) | — | `RECTANGLE` | SHAPE | `whiteboards.element_shape_unknown` (today) |
| `from`, `to` | id or null | an object of the board, not a connector, not itself | null (a free end) | CONNECTOR | `whiteboards.connector_end_unknown` (today) |
| `route` | enum `STRAIGHT`, `ELBOW`, `CURVED` | — | `STRAIGHT` | CONNECTOR | `whiteboards.connector_route_unknown` (today) |
| `start`, `end` | enum §2.2 (six heads) | — | `start` `NONE`, `end` `ARROW` | CONNECTOR | `whiteboards.connector_head_unknown` (today) |
| `from_side`, `to_side` **new** | enum `TOP`, `RIGHT`, `BOTTOM`, `LEFT` | only with its end attached; cleared on a free end | absent (automatic) | CONNECTOR | `whiteboards.connector_side_unknown` |
| `target` | object `{kind, id, anchor?}` | §2.5 | required | CARD | `whiteboards.card_target_unsupported`, `…_malformed` (today), `whiteboards.card_anchor_malformed` |
| `locked` | boolean | — | false | all | — |
| `points` | number array, x and y after each other | 1–1,000 points, each within `[0,width]×[0,height]` | — | STROKE | `whiteboards.stroke_points_invalid` (today) |
| `pen` | enum `PEN`, `HIGHLIGHTER` | — | `PEN` | STROKE | `whiteboards.stroke_pen_unknown` (today) |
| `url` | string | http/https, host, ≤ 2,048, no whitespace | — | LINK | `whiteboards.link_url_invalid` (today) |
| `group` | id or absent | the id pattern | absent | all but CONNECTOR | `whiteboards.element_group_malformed` (today) |
| `media_id` | uuid | non-zero | — | IMAGE, FILE | `whiteboards.media_missing` (today) |
| `rows`, `cols` **new** | integer | 1 ≤ rows ≤ 100, 1 ≤ cols ≤ 20 | required | TABLE | `whiteboards.table_shape_invalid` (params `max_rows`, `max_cols`) |
| `cells` **new** | array of `rows` arrays of `cols` strings | each cell as `text`: NFC, valid UTF-8, no NUL, ≤ 2,000 runes, Markdown subset | required | TABLE | `whiteboards.table_shape_invalid`; `whiteboards.table_cell_too_long` (params `maximum`, `row`, `col`); `whiteboards.table_cell_malformed` |
| `col_widths` **new** | array of `cols` numbers | each 24 ≤ w ≤ 100,000 | every column `width / cols` | TABLE | `whiteboards.table_shape_invalid` |
| `head` **new** | boolean | — | true (the first row is a head row) | TABLE | — |
| `slide` **new** | integer | 1 ≤ n ≤ 5,000; equal numbers allowed | absent (reading order) | FRAME | `whiteboards.frame_slide_invalid` |

**As G built it.** One member more: `covered_by` (uuid, an account; absent where nothing is
covered; STICKY, SHAPE, TEXT, cleared on every other kind by `CheckScene`), private mode's cover as
the saved scene carries it - the maker of a note, shape or text covered while private mode is on.
The server stores and answers it and decides nothing with it (build-plan §10).

Why equal `slide` numbers are allowed: two people reordering the frames pane at once write numbers
in the live document that may meet; refusing them would refuse every later save of the board. The
order is: frames with a `slide`, by number, then by reading order (top to bottom, left to right by
the frame's top-left corner), then the frames without one in reading order.

A table's row heights are not stored: rows grow with their words, as notes do, and the client
keeps the table's `height` the sum it measured (`specification-client.md` §5.4).

### 2.2 The enumerations

| Enumeration | Values (exact wire spelling) |
|---|---|
| `kind` | `STICKY`, `SHAPE`, `TEXT`, `CONNECTOR`, `FRAME`, `CARD`, `STROKE`, `LINK`, `IMAGE`, `FILE`, **`TABLE`** |
| `shape`, basic group | `RECTANGLE`, `ROUNDED`, `ELLIPSE`, `TRIANGLE`, `DIAMOND`, **`PENTAGON`**, **`HEXAGON`**, **`OCTAGON`**, **`STAR`**, **`CROSS`**, **`ARROW_RIGHT`**, **`ARROW_LEFT`**, **`SPEECH_BUBBLE`**, **`CLOUD`** |
| `shape`, flowchart group | process `RECTANGLE`, start or end **`PILL`**, decision `DIAMOND`, data `PARALLELOGRAM`, **`DOCUMENT`**, store **`CYLINDER`**, manual step **`TRAPEZOID`**, **`SUBPROCESS`** |
| `shape`, all twenty | the fourteen basic, then `PILL`, `PARALLELOGRAM`, `DOCUMENT`, `CYLINDER`, `TRAPEZOID`, `SUBPROCESS` (`RECTANGLE` and `DIAMOND` stand in both groups; the groups are the client's) |
| `start`, `end` (heads) | `NONE`, `ARROW`, **`TRIANGLE`**, **`CIRCLE`**, **`DIAMOND`**, **`BAR`** |
| `from_side`, `to_side` | `TOP`, `RIGHT`, `BOTTOM`, `LEFT` |
| `stroke_width` | `THIN`, `MEDIUM`, `THICK` (the pixels are the client's, rule 15) |
| `stroke_style` | `SOLID`, `DASHED`, `DOTTED` |
| `fill` | `SOLID`, `NONE` |
| `text_align` | `LEFT`, `CENTER`, `RIGHT` |
| `target.kind` | `ENTRY`, **`PAGE`**, **`WHITEBOARD`** |

`text_size` takes any integer from 12 to 144. The client offers S 12, M 14, L 18, XL 24 and the
larger steps of `specification-client.md` §4.1; a corner drag stores the nearest integer, clamped
to 12–144 (`specification-client.md` §4.4). A file brought in may carry 16 or 20, which the server
keeps.

### 2.3 Where each kind stands

| Kind | Carries, beyond `id kind x y width height locked group` |
|---|---|
| STICKY | `text color_token rotation text_size text_align` |
| SHAPE | `text color_token stroke_token stroke_width stroke_style fill rotation text_size text_align shape` |
| TEXT | `text color_token rotation text_size text_align` |
| CONNECTOR | `text color_token stroke_width stroke_style text_size from to route start end from_side to_side` (no `group`) |
| FRAME | `text color_token stroke_width stroke_style text_size slide` |
| CARD | `color_token target` |
| STROKE | `color_token stroke_width stroke_style points pen` |
| LINK | `text color_token url` |
| IMAGE | `text color_token rotation media_id` |
| FILE | `text color_token media_id` |
| TABLE | `color_token text_size text_align rows cols cells col_widths head` |

`color_token` stays accepted on every kind, as today (`Scene.go:369-371` keeps it for all).

### 2.4 The Markdown of a text

A `text` and a table cell hold Markdown, stored raw; the server validates only length, UTF-8, NUL
and normal form, as today (`Scene.go:355-365`), and never renders it (`docs/architecture/security.md`
§7, Markdown stored raw and sanitised by the client). This table is the grammar of a board's
words; every other file that names it cites this section. The client reads a line's inline part
with the page's `parseInline` (`packages/editor/src/markdown.ts:498-502`) and keeps only these
constructs:

| Construct | Written | Notes |
|---|---|---|
| bold | `**words**` | |
| italic | `*words*` | `_words_` is no mark: `_` is drawn as itself |
| struck through | `~~words~~` | |
| link | `[label](https://…)`, `[label](http://…)` | any other scheme is drawn as literal text |
| reference | a link with an empty label to `hubtask:<kind>/<uuid>`, or to `hubtask:<kind>/<uuid>#<anchor>` | drawn as its chip; found by the reference trigger (`0220_entry_link.sql:116-131`) |
| mention | a link labelled `@Name` to `hubtask:person/<uuid>` | as a comment's (`Comment.go:129-153`) |
| bulleted line | a line starting `- ` | one level; no nesting |
| numbered line | a line starting `<n>. ` | one level; no nesting |
| line break | `\n` | CR LF is written as LF by the client |
| escape | `\` before `` * _ ~ ` [ ] ( ) \ - `` and a digit run followed by `.` at a line's start | before any other character `\` is itself: `C:\Users\me` is drawn as written. The client escapes only what would read as a mark |

No nested list, no code mark, and `_` is no mark at all: italic is written and read with `*` only,
so `snake_case_name`, `__init__.py` and `https://x.y/a_b_c` are drawn as written. The board's
reader never drops a character a person wrote that is not part of a mark this table names.
`parseInline` reads `_`, `__` and a backslash before any punctuation as the page's grammar does
(`markdown.ts:523, 576`); the board's reader hands it each `_` and each backslash that escapes
nothing here so that it keeps them, and a page's words are read as before. Where a text holds a
code span — a file brought in, a script's save — the client draws its words without that mark,
and the text is stored as it came. A numbered line keeps the number written (`10.` then `1.`,
`007.`); a link's address may hold `(` and `)`, written by the client as `%28` and `%29` and read
in that form, escaped or as a pair. Headings, quotes, tables,
pictures and HTML are drawn as their literal characters. A list pasted with deeper levels becomes
one level, every item in its order; only the indentation is lost, so nothing is reported. An emoji
is text.

**As J1 built it** (`decisions.md` D-06). A file's words that are not Markdown - every format but
a Markdown list, the native file and a `JSON_CANVAS` text node - are escaped by the escape row, so
they read as written (`PlainWords`, `core/domain/model/whiteboard/Conversion.go`); the marks a
reader writes from a file's structure (HTML, rich text) are kept, their words escaped. A reference
is found by the reference trigger with an escaped bracket neither starting nor ending one
(`db/migrations/0472_reference_any_escape.sql`, which rewrites 0471's; the same grammar as
`reference.Extract` and the web app's `referencesIn`); a label may hold an escaped `]`. In a label
a backslash escapes any one character, a line end included, written for each dialect (the
trigger's `(?s)`, Go's `(?s:.)`, JavaScript's `[^]`). A label holds at most 500 units, a character or a
backslash and the character after it: `reference.MaxLabelLength`, the web app's
`MAX_LABEL_LENGTH`, the trigger's `{0,250}` twice. No title is longer (an item's is at most 500);
a label past it makes no reference, and a shorter label inside it does. The bound keeps the web
app's search linear: 40,000 `[` took 1.3 s unbounded, about 40 ms bounded. Go applies it after an
unbounded match (`shortLabel`), since RE2 unrolls a bound into as many states (1 MiB of `[`:
13.9 s, against 70 ms).

### 2.5 Cards

| `target.kind` | `target.id` | `target.anchor` | Resolved by |
|---|---|---|---|
| `ENTRY` | the entry's uuid | not carried (cleared) | `references:resolve`, as today |
| `PAGE` | the page's uuid | not carried (cleared) | `references:resolve` (`pageTarget`) |
| `WHITEBOARD` | the board's uuid; the board itself is allowed (a card that jumps to one of its own frames) | optional, a frame's id, `^[A-Za-z0-9_-]{1,64}$` | `references:resolve` (`boardTarget`); the anchor is echoed |

`CheckScene` keeps the card when `reference.New(kind, id, anchor)` accepts it
(`core/domain/model/reference/Reference.go:72, 92-93`). A card names its target only; what it shows
is resolved per reader (P-19). The reference trigger takes the anchor (§3.4). `Scene.Cards()`
(`Scene.go:298-306`) keeps answering entries only, since it serves the entry's boards.

### 2.6 The scene's size and how full a board is

| Limit | Value | Measured on | Refusal |
|---|---|---|---|
| Objects | 5,000 (today) | `len(elements)` | `whiteboards.too_many_elements` 422, param `maximum` (today) |
| Saved scene | **4 MiB = 4,194,304 bytes** | the stored form, `len(EncodeScene(scene))`, after `CheckScene` | **`whiteboards.scene_too_large`** 422, params `maximum` (4194304), `size` |
| Files | 500 (today) | placements of the board | `whiteboards.media_full` 409 (today) |
| Request body of a save | **8 MiB** (twice the scene's limit) — the bound of the request, not a limit of the scene | the HTTP body | `request.body_too_large` 413 (today's answer) |

The saved scene's limit is 4 MiB. 8 MiB is only the bound of the save's request. Why 4 MiB: it
holds 5,000 typical notes four times over (0.94 MiB) and 5,000 typical strokes (2.63 MiB, §1.2);
one save then writes at most 12 MiB of scene (row, version, change record, §11.2); and the live
document's snapshot must fit its 16 MiB (`Document.go:58`) with room for the CRDT's overhead and
its tombstones. That overhead is measured in stage F1 (§10.4, `TestAFullSceneFitsTheLiveDocument`,
a test of `packages/whiteboard` that F1's worker runs): **if the measured state of a 4 MiB scene
exceeds 12 MiB, the limit is set to the largest whole number of MiB whose measured state stays
under 12 MiB**, and F1's worker changes this table, §9, the concept's A-3 and the client's
fullness thresholds with it. Why the body bound is twice the limit: the request carries members
the stored form leaves out (§2.8) and must never refuse a scene the limit accepts.

**Measured in F1.** A scene of 5,000 objects filled to just under 4 MiB stored (4,185,544 bytes
of strokes; 4,185,302 bytes of half notes, half strokes), seeded and moved 10,000 times, encodes
to 6,275,897 and 6,208,558 bytes (`packages/whiteboard/test/fullness.test.ts`): under 12 MiB, so
the limit stays 4 MiB. The live document has a second bound this rule does not name: one update
is at most 1 MiB (`MaxUpdateBytes`, `core/domain/model/realtime/Document.go:57`). The first writer
seeds an empty live document from the saved scene in parts (`packages/whiteboard/src/scene.ts`,
`seed`): each part holds objects in their order up to 256 KiB of their JSON and is one update. An
update is about 1.45 times its objects' JSON, so a part is near 0.4 MiB. An object is never split;
the largest one the rules allow (a stroke of 1,000 points, 2,000 runes of words, a 2,048-byte
address) is a few tens of KiB, so no part passes the bound. Measured on scenes of 5,000 objects
just under 4 MiB (`packages/whiteboard/test/fullness.test.ts`): notes with long words in 16
updates, the largest 287,150 bytes; strokes in 16, the largest 380,273 bytes; half and half in 17,
the largest 374,631 bytes. What remains of this bound is open in §12.3.

**How full.** Every answer that carries a board's scene (`readWhiteboard`, `updateWhiteboard`,
`createWhiteboard`) answers `scene_bytes` (the stored form's length) and `file_count` (its
placements) beside today's `element_count`. `/meta/capabilities` answers the limits under
`limits`: `max_board_elements` 5000, `max_board_scene_bytes` 4194304, `max_board_files` 500. Stage
F1 ships these members and limits with the size limit itself. The client says "nearly full" from
four fifths of each (W-14) — 4,000 objects, 3,355,443 bytes, 400 files. Between saves it knows its
scene's size from a sum of each object's compact JSON length, kept up to date as objects change
(`specification-client.md` §3.5), never from encoding the whole scene; the server's
`scene_bytes` after each save corrects the sum. The words are the client's (rule 8).

### 2.7 `CheckScene`, the rules added

In the form of today's rules (`research/server-inventory.md` §2.2). Order of evaluation: today's
rules first, then these, per element in array order; the first refusal answers.

| Rule | Code | Params |
|---|---|---|
| `rotation` not NaN and in [0, 360) | `whiteboards.element_rotation_invalid` | — |
| `text_size` an integer in [12, 144] | `whiteboards.element_text_size_invalid` | `minimum` 12, `maximum` 144 |
| `text_align` known | `whiteboards.element_align_unknown` | — |
| `stroke_width`, `stroke_style` known | `whiteboards.element_stroke_unknown` | — |
| `stroke_token` a label token | `whiteboards.element_colour_unknown` | — |
| `fill` known | `whiteboards.element_fill_unknown` | — |
| SHAPE: `shape` one of twenty (default `RECTANGLE`) | `whiteboards.element_shape_unknown` | — |
| CONNECTOR: `start`, `end` one of six | `whiteboards.connector_head_unknown` | — |
| CONNECTOR: `from_side`, `to_side` known; cleared where its end is free | `whiteboards.connector_side_unknown` | — |
| TABLE: 1 ≤ `rows` ≤ 100, 1 ≤ `cols` ≤ 20, `cells` exactly `rows` × `cols`, `col_widths` absent or exactly `cols` numbers in [24, 100,000]; the path names the member that is wrong, `rows`, `cols`, `cells` or `col_widths` | `whiteboards.table_shape_invalid` | `max_rows` 100, `max_cols` 20 |
| TABLE: each cell NFC, ≤ 2,000 runes | `whiteboards.table_cell_too_long` | `maximum` 2000, `row`, `col` (from 1) |
| TABLE: each cell valid UTF-8, no NUL | `whiteboards.table_cell_malformed` | `row`, `col` |
| FRAME: `slide` absent or an integer in [1, 5,000] | `whiteboards.frame_slide_invalid` | — |
| CARD: `target.kind` one of `ENTRY`, `PAGE`, `WHITEBOARD` | `whiteboards.card_target_unsupported` (today) | — |
| CARD: `target.anchor` only on `WHITEBOARD`, shaped as an id | `whiteboards.card_anchor_malformed` | — |
| The scene's stored form ≤ 4 MiB (in the application, §5.2) | `whiteboards.scene_too_large` | `maximum`, `size` |
| Members a kind does not carry (§2.3) are cleared | — | — |

The domain keeps the scene's **version** as a function of what the scene holds, never as a flag
that is stored and sticks. `Scene.Version()` answers 2 while at least one object holds one of:

* the kind `TABLE`;
* a `shape` other than today's six (`RECTANGLE`, `ROUNDED`, `ELLIPSE`, `DIAMOND`,
  `PARALLELOGRAM`, `TRIANGLE`, `Scene.go:82`);
* a head `start` or `end` other than `NONE` and `ARROW` (`Scene.go:105-106`);
* a card `target.kind` other than `ENTRY`, or a `target.anchor`;
* a member of §2.1 marked **new** (`stroke_token`, `stroke_width`, `stroke_style`, `fill`,
  `rotation`, `text_size`, `text_align`, `from_side`, `to_side`, `slide`) whose value differs from
  its kind's absent value.

Otherwise it answers 1. A board whose last version-2 object is removed, or whose last new member is
set back to its absent value, reads as version 1 again. It costs one pass over the objects.

### 2.8 One object per kind, as the contract carries it

The answer writes every member of the kind, absent ones with their absent value; the stored form
leaves out what is absent. A client sends what it holds; absent means the absent value.

```json
[
  {"id":"n1","kind":"STICKY","x":0,"y":0,"width":160,"height":160,"text":"Ship the **beta**","color_token":"amber","rotation":0,"text_size":14,"text_align":"LEFT","locked":false},
  {"id":"s1","kind":"SHAPE","x":200,"y":0,"width":160,"height":100,"text":"Decide","color_token":null,"stroke_token":"blue","stroke_width":"THIN","stroke_style":"SOLID","fill":"SOLID","shape":"DIAMOND","rotation":0,"text_size":14,"text_align":"CENTER","locked":false},
  {"id":"t1","kind":"TEXT","x":0,"y":200,"width":240,"height":48,"text":"Q3 plan","color_token":null,"rotation":15,"text_size":24,"text_align":"LEFT","locked":false},
  {"id":"c1","kind":"CONNECTOR","x":0,"y":0,"width":0,"height":0,"text":"yes","color_token":null,"stroke_width":"MEDIUM","stroke_style":"DASHED","text_size":14,"from":"n1","to":"s1","from_side":"RIGHT","to_side":"LEFT","route":"ELBOW","start":"NONE","end":"TRIANGLE","locked":false},
  {"id":"f1","kind":"FRAME","x":-40,"y":-80,"width":800,"height":560,"text":"Sprint","color_token":"teal","stroke_width":"THIN","stroke_style":"SOLID","text_size":14,"slide":1,"locked":false},
  {"id":"k1","kind":"CARD","x":400,"y":0,"width":260,"height":112,"color_token":null,"target":{"kind":"WHITEBOARD","id":"7c9e6679-7425-40de-944b-e07fc1f90ae7","anchor":"f1"},"locked":false},
  {"id":"p1","kind":"STROKE","x":10,"y":300,"width":80,"height":20,"color_token":"red","stroke_width":"MEDIUM","stroke_style":"SOLID","pen":"PEN","points":[0,0,40,20,80,5],"locked":false},
  {"id":"l1","kind":"LINK","x":0,"y":400,"width":280,"height":72,"text":"","color_token":null,"url":"https://example.org/brief","locked":false},
  {"id":"i1","kind":"IMAGE","x":300,"y":400,"width":320,"height":180,"text":"Last week","color_token":null,"rotation":0,"media_id":"0b9d2c1e-5d8f-4a51-9f0e-3a3b6c2f1e44","locked":false},
  {"id":"d1","kind":"FILE","x":700,"y":400,"width":240,"height":184,"text":"","color_token":null,"media_id":"5f1c0a77-2b3e-4c8d-a1f9-7e6d5c4b3a21","locked":false},
  {"id":"tb1","kind":"TABLE","x":0,"y":700,"width":480,"height":120,"color_token":"slate","text_size":14,"text_align":"LEFT","rows":2,"cols":2,"head":true,"col_widths":[160,320],"cells":[["Risk","Owner"],["Late API","**Ana**"]],"locked":false}
]
```

### 2.9 The native file, version 2, its package, and the SVG that carries the board

**The native document** (`ExportWhiteboard`'s answer, and the clipboard's `hubtask.whiteboard`):

```json
{"format":"hubtask.whiteboard","version":2,"title":"Retro","exported_at":"2026-11-28T10:00:00Z",
 "elements":[ … §2.8 … ],
 "files":[{"media_id":"0b9d…","name":"week.png","content_type":"image/png","byte_size":48213}]}
```

`files` lists the board's files the exported elements name, read from the board's placements
(§3.6, `ListBoardFiles`). Version 1 has no `files` and no version-2 member; it is read exactly as
before, every new member absent. The server's conversion reads both (§6.4).

**The package** carries the pictures, so a board moves to another workspace whole:

| Part | Value |
|---|---|
| File name | `<title>.whiteboard.zip`, the title as `boardFileName` makes it today (`apps/webapp/src/lib/data/whiteboards.ts:34-37`) |
| Container | a ZIP (PKWARE APPNOTE), written by the client with platform means (`specification-client.md` §8) and by `hubctl` with `archive/zip`; read by the server with `archive/zip` |
| `hubtask-board.json` | the native document, version 2, whose `files` entries carry `"path":"files/<sha256-hex>"` and `"sha256":"<hex>"` besides the members above; stored DEFLATE |
| `files/<sha256-hex>` | one entry per file, its bytes, stored without compression (pictures are compressed already) |
| Nothing else | any other entry is ignored and reported `package_entry_left_out` |
| Bounds when read | ≤ 501 entries; `hubtask-board.json` ≤ 16 MiB yielded; each file ≤ `HUBTASK_MAX_UPLOAD_BYTES` yielded; all entries ≤ 128 MiB yielded; a file whose bytes do not hash to its name is left out `file_damaged` |

**The SVG that carries the board.** The client's SVG export writes, as the first child of the root
`<svg>`:

```xml
<metadata><hubtask-board xmlns="urn:hubtask:whiteboard" version="2">BASE64</hubtask-board></metadata>
```

`BASE64` is the standard base64 of the native document, version 2, without `files`. Every IMAGE it
draws carries `data-hubtask-id="<element id>"` on its `<image>`, whose `href` is the picture's
`data:` address (§7.4 of the concept). The server recognises the board by an `svg` root holding
that element in that namespace (§6.2) and takes each picture from the `<image>` of its element id.
A URN names the namespace so that nothing suggests an address to fetch.

### 2.10 Compatibility over the update: what ships, in which order

The danger is real in every release: a tab of today stays open on a board through the update (the
web app reloads only at the next navigation, `docs/architecture/api-guidelines.md:470-479`), an
installed app comes back after days, and during the rollout a request may reach a pod of either
release. The live document holds everything any client wrote, always: the server stores and
orders its updates and never reads members (`Document.go:4-13`). What must be protected is the
**saved scene** — history, export, search, references and the device's copy read it.

**The rule** (the owner's decision D-10 of the concept; it is the rule that refuses least, and
§12.2 names the alternative): a save names the scene version its client knows, `scene_version`
(1 or 2, absent is 1). `UpdateWhiteboard` refuses a save that carries a scene and does not name
`scene_version: 2` only while the board's **stored** scene is of version 2 — `Scene.Version()`
(§2.7) of the scene as it stands in the row before the save, derived from what it holds. The
refusal is **`whiteboards.scene_version_old`** 409, params `version` "2"; nothing is stored. A
save that changes only the title, or a save over a scene of version 1, is accepted as today.
`CreateWhiteboard` takes the member and applies no such rule (there is nothing stored).

**What it means for a script written before this build:** it keeps working on every board whose
saved scene holds nothing of version 2. Once a person, a template or an import has stored
anything of version 2 on a board, the script's save of that board's objects is refused with
`whiteboards.scene_version_old` and stores nothing; it never strips the board silently. The
script then sends `scene_version: 2` with the members it read: `readWhiteboard` answers every
member of every object (§2.8), so a script that writes back what it read keeps everything. When
the board's version-2 content is gone again, the old save is accepted again.

Nothing is lost:

| Case | What happens |
|---|---|
| A client of today saves a board that holds only version-1 content | accepted, as today |
| A client of today saves a board whose stored scene holds version-2 content | refused 409; where the board holds a table, which that client saves stripped of its grid, the scene's check refuses it first, `whiteboards.table_shape_invalid` 422, before the board is read (§5.2). Either way nothing is stored; the client of today shows its save-failed message (`specification-client.md` §1.4); its drawing is in the live document, and the next save of a new client stores it with everything |
| A client of today saves a new TABLE it met as an unknown kind, before anything of version 2 was stored | the TABLE lacks `rows`, `cols`, `cells`: refused `whiteboards.table_shape_invalid` 422; nothing stored is touched |
| A client of today saves a card of a page, which it read as an entry | only possible once a page card exists, which is version-2 content stored by the new client's save: refused 409 |
| A new client saves to a pod of today | the pod's registry refuses `scene_version` (`usecase.field_unknown`, 400); the client keeps its unsaved state and saves again at its next tick (`specification-client.md` §3.5), when the answer carries another build (`X-Hubtask-Build`) it shows nothing |
| A new client reads a board from a pod of today | the pod answers the stored scene without the new members; the client seeds its live document from it only when the live document is empty (`scene.ts:323-325`). **Not built against:** a board written whole through the API with version-2 content, never opened, first opened by a new client through a pod of today in the minutes of a rollout |
| A client of today seeds an empty live document from a version-2 scene, or brings back a version | the new members are dropped in the live document (`scene.ts:301-334`). **Not built against:** opening a board is a navigation, which loads the new release first; a restore from a tab kept open through the update leaves the version before it in the history (UC-CNV-06 check 3), from which it is brought back |
| An API script of today saves elements to a board holding version-2 content | refused 409; it would have dropped members. It sends `scene_version: 2` and the members it means |
| A client of this release meets an object of a newer release's kind in the live document - during a rolling update, or for good after a rollback | its save is refused (`whiteboards.element_kind_unknown`, or `whiteboards.scene_version_old` from a newer server); it stops saving at once and says so in a quiet note, while its changes reach the others live; a writer of the newer release, announcing a higher `writes`, saves first and stores everything (`specification-client.md` §3.5, D-29) |

**The order of the build**, one branch, one release (rule 12 is about migrations; the release
order inside one rollout is what A-10 asks):

1. Stage F1 (`build-plan.md` §4): the size limit, the save's own request bound, `scene_bytes`,
   `file_count` and the capabilities' limits, the save's placement (§5.4), the realtime module
   check (§5.6), the export's transaction (§5.3).
2. Stage F2: the migrations of §3, all three (expand only; every new column has a default or is
   filled by a trigger, every new table is read by nothing older until stage I); the domain §2.1–§2.7
   with `Scene.Version()`; `EncodeScene`/`DecodeScene`, `elementOf` and `ElementsOutput` carry
   every member, with their round-trip test (§10.1); `scene_version` and its refusal; the native
   export of version 2. In the same stage, the client's half: it keeps what it does not know
   (unknown members and kinds survive `read`, `seed`, `replace` and paste), draws an unknown kind
   as its place, and sends `scene_version: 2` on every create and save
   (`specification-client.md` §3.4).
3. Later stages: the conversion (§6) in F-1 to F-3, the templates (§7) and the search (§3.3) in I.
4. The client writes version-2 members only from stage A.1 on, after F2. It reads version 1 and 2.

Because one release carries server and client, the server accepts before any new client writes:
a new client only runs from the bundle a new pod served (ADR-0028, `presentation/rest/Build.go:13-19`),
and a save reaching an old pod is refused, not misread.

---

## 3. Data

Migration numbers are the next free ones at build time, in this order; today the last is 0450.
Every file ends with the forward-only `Down` block every migration carries
(`db/migrations/0249_reply_template.sql`, last lines).

### 3.1 `0468_whiteboard_template.sql` — a workspace's own templates

Expand only: new tables nothing older reads. Shaped as `reply_template` (a workspace's own rows,
`0249_reply_template.sql`) and `whiteboard_media` (`0242_whiteboard_media.sql:10-27`).

```sql
-- A workspace's own whiteboard templates (UC-CNV-12): a board's or a frame's objects kept under a
-- name, offered to everyone who makes a board, written by whoever may shape the workspace. The
-- template's pictures and files are placed on it as a board's are, so a board made from it reads
-- them (whiteboard_template_media). Expand only: new tables nothing older reads (rule 12).
-- +goose Up
CREATE TABLE IF NOT EXISTS whiteboard_template (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenant(id) ON DELETE CASCADE,
  name        text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
  description text NOT NULL DEFAULT '' CHECK (char_length(description) <= 500),
  scene       jsonb NOT NULL CHECK (jsonb_typeof(scene) = 'array'
                                    AND jsonb_array_length(scene) BETWEEN 1 AND 5000),
  created_by  uuid NOT NULL,
  created_at  timestamptz NOT NULL,
  updated_by  uuid NOT NULL,
  updated_at  timestamptz NOT NULL,
  deleted_at  timestamptz,
  version     integer NOT NULL DEFAULT 1,
  UNIQUE (tenant_id, id)
);
-- A deleted template frees its name; the coalesce-free form suffices: there is one scope.
CREATE UNIQUE INDEX IF NOT EXISTS whiteboard_template_name_uq
  ON whiteboard_template (tenant_id, lower(name)) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS whiteboard_template_list_idx
  ON whiteboard_template (tenant_id, lower(name), id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS whiteboard_template_created_by_ref_idx
  ON whiteboard_template (tenant_id, created_by);
CREATE INDEX IF NOT EXISTS whiteboard_template_updated_by_ref_idx
  ON whiteboard_template (tenant_id, updated_by);

ALTER TABLE whiteboard_template ENABLE ROW LEVEL SECURITY;
ALTER TABLE whiteboard_template FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON whiteboard_template;
CREATE POLICY tenant_isolation ON whiteboard_template
  USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());
GRANT SELECT, INSERT, UPDATE, DELETE ON whiteboard_template TO hubtask_app;

CREATE TABLE IF NOT EXISTS whiteboard_template_media (
  tenant_id   uuid NOT NULL,
  template_id uuid NOT NULL,
  media_id    uuid NOT NULL,
  PRIMARY KEY (tenant_id, template_id, media_id),
  CONSTRAINT whiteboard_template_media_template_fkey FOREIGN KEY (tenant_id, template_id)
    REFERENCES whiteboard_template (tenant_id, id) ON DELETE CASCADE,
  CONSTRAINT whiteboard_template_media_object_fkey FOREIGN KEY (tenant_id, media_id)
    REFERENCES media_object (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS whiteboard_template_media_object_idx
  ON whiteboard_template_media (tenant_id, media_id);

ALTER TABLE whiteboard_template_media ENABLE ROW LEVEL SECURITY;
ALTER TABLE whiteboard_template_media FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON whiteboard_template_media;
CREATE POLICY tenant_isolation ON whiteboard_template_media
  USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());
GRANT SELECT, INSERT, DELETE ON whiteboard_template_media TO hubtask_app;
```

The indexes are built without `CONCURRENTLY`: the tables are new and nobody reads them yet
(`known-traps.md`, "CONCURRENTLY cannot run in a DO block", the precedent's comment). The primary
key of `whiteboard_template_media` leads with `(tenant_id, template_id)`, which serves the cascade
from the template; `whiteboard_template_media_object_idx` serves the cascade from `media_object`
(`TestEveryCascadingForeignKeyHasAnIndex`).

### 3.2 `0469_whiteboard_words.sql` — the words on a board, and the references of the new kinds

Changes an existing table (structural): two columns with defaults, a trigger, two functions
replaced. Safe for a rolling update: a pod of today writes neither column, and the trigger fills
both on its writes too; the replaced reference function reads members a pod of today never
writes.

```sql
-- The words on a board, for search (UC-CNV-01 check 25), and the references of the version-2
-- scene: a card's anchor and a table's cells. search_words is every text of the scene in drawing
-- order, a table's cells row by row, bounded so that its tsvector stays under PostgreSQL's limit;
-- search_document is the title (A) and the words (B) under 'simple', since a board has no
-- content language. Both are the trigger's; nothing writes them by hand but 0470's backfill of
-- the boards written before. Expand only (rule 12).
-- +goose Up
ALTER TABLE whiteboard ADD COLUMN IF NOT EXISTS search_words text NOT NULL DEFAULT '';
ALTER TABLE whiteboard ADD COLUMN IF NOT EXISTS search_document tsvector;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION whiteboard_words_of(scene jsonb) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
  SELECT left(coalesce(string_agg(words.w, E'\n' ORDER BY words.o, words.r, words.c), ''), 262144)
  FROM (
    SELECT e.o, 0::bigint AS r, 0::bigint AS c, e.v ->> 'text' AS w
      FROM jsonb_array_elements(scene) WITH ORDINALITY AS e(v, o)
     WHERE coalesce(e.v ->> 'text', '') <> ''
    UNION ALL
    SELECT e.o, rw.r, cl.c, cl.w
      FROM jsonb_array_elements(scene) WITH ORDINALITY AS e(v, o),
           jsonb_array_elements(CASE WHEN jsonb_typeof(e.v -> 'cells') = 'array'
                                     THEN e.v -> 'cells' ELSE '[]'::jsonb END) WITH ORDINALITY AS rw(cells, r),
           jsonb_array_elements_text(CASE WHEN jsonb_typeof(rw.cells) = 'array'
                                          THEN rw.cells ELSE '[]'::jsonb END) WITH ORDINALITY AS cl(w, c)
     WHERE e.v ->> 'kind' = 'TABLE' AND cl.w <> ''
  ) AS words
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION whiteboard_search_document() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
  words text := whiteboard_words_of(NEW.scene);
BEGIN
  -- A save that moved, coloured or resized objects changes no words: the stored words and their
  -- tsvector are kept as they are, and no to_tsvector runs.
  IF TG_OP = 'UPDATE' AND words = OLD.search_words AND NEW.title IS NOT DISTINCT FROM OLD.title THEN
    NEW.search_words := OLD.search_words;
    NEW.search_document := OLD.search_document;
    RETURN NEW;
  END IF;
  NEW.search_words := words;
  NEW.search_document := setweight(to_tsvector('simple', coalesce(NEW.title, '')), 'A')
                      || setweight(to_tsvector('simple', words), 'B');
  RETURN NEW;
END $$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS whiteboard_search_document ON whiteboard;
CREATE TRIGGER whiteboard_search_document BEFORE INSERT OR UPDATE OF title, scene ON whiteboard
  FOR EACH ROW EXECUTE FUNCTION whiteboard_search_document();

-- The prefix query of the search's lowered words, every one required; a word without a letter
-- or a digit is left out. Built from bound values, so no byte of them becomes SQL text (rule 9).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION hubtask_prefix_query(terms text[]) RETURNS tsquery
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
  SELECT to_tsquery('simple', coalesce(string_agg(
           '''' || replace(replace(t, '\', '\\'), '''', '''''') || ''':*', ' & '), ''))
    FROM unnest(terms) AS t
   WHERE t ~ '[[:alnum:]]'
$$;
-- +goose StatementEnd

-- The references of a scene (0240's function, replaced): a card's anchor is kept, and a table's
-- cells are read for their `hubtask:` links as an object's text is.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION whiteboard_reference_of_scene() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  DELETE FROM whiteboard_reference WHERE tenant_id = NEW.tenant_id AND whiteboard_id = NEW.id;
  IF NEW.deleted_at IS NULL THEN
    INSERT INTO whiteboard_reference (tenant_id, whiteboard_id, target_kind, target_id, anchor, strength)
    SELECT NEW.tenant_id, NEW.id, found.target_kind, found.target_id, found.anchor,
           (array_agg(found.strength ORDER BY found.rank DESC))[1]
    FROM (
      SELECT e #>> '{target,kind}' AS target_kind, (e #>> '{target,id}')::uuid AS target_id,
             coalesce(e #>> '{target,anchor}', '') AS anchor, 'CARD' AS strength, 1 AS rank
        FROM jsonb_array_elements(NEW.scene) AS e
       WHERE e ->> 'kind' = 'CARD' AND e #>> '{target,id}' IS NOT NULL
      UNION ALL
      SELECT r.target_kind, r.target_id, r.anchor, r.strength,
             CASE r.strength WHEN 'EMBED' THEN 2 WHEN 'CARD' THEN 1 ELSE 0 END
        FROM (SELECT e ->> 'text' AS t FROM jsonb_array_elements(NEW.scene) AS e
              UNION ALL
              SELECT cl.t FROM jsonb_array_elements(NEW.scene) AS e,
                     jsonb_array_elements(CASE WHEN jsonb_typeof(e -> 'cells') = 'array'
                                               THEN e -> 'cells' ELSE '[]'::jsonb END) AS rw(cells),
                     jsonb_array_elements_text(CASE WHEN jsonb_typeof(rw.cells) = 'array'
                                                    THEN rw.cells ELSE '[]'::jsonb END) AS cl(t)
               WHERE e ->> 'kind' = 'TABLE') AS texts,
             entry_references_of(texts.t) AS r
       WHERE position('hubtask:' IN coalesce(texts.t, '')) > 0
    ) AS found
    WHERE NOT (found.target_kind = 'WHITEBOARD' AND found.target_id = NEW.id AND found.anchor = '')
    GROUP BY found.target_kind, found.target_id, found.anchor;
  END IF;
  RETURN NULL;
END $$;
-- +goose StatementEnd
```

**As stage I built it** (`build-plan.md` §10): `whiteboard_words_of` leaves out a note, a shape or
a text whose `covered_by` is set (`0473_whiteboard_words_uncovered.sql`); no board is written anew,
since no released version stores a covered object. A covered object's
words are found by nobody until they are revealed; the search's passage would otherwise show them
to everyone who may read the hub (`specification-client.md` §10.2).

Why the self-reference rule changes: a card of one of the board's own frames is a card with an
anchor; a reference to the board itself without an anchor stays left out, as today
(`0240_whiteboard.sql:85`).

The boards written before the trigger get their words in 0470, not here: a transaction that alters
a released table must not also rewrite its rows, since the `ALTER`'s lock would hold every reader
and writer of `whiteboard` for the whole backfill
(`test/architecture/migrationlocks_test.go`, `TestNoMigrationBackfillsInsideTheTransactionThatAltersAReleasedTable`).
Measured in F2 (`TestTheWordsBackfillFillsTheBoardsWrittenBefore`, which runs 0470 itself over
boards whose words are empty and asserts the words and the cursor): its resumed run fills 201
boards of 1,000 notes and builds the index in 1.2 s, 6.0 ms a board, so the 2,000 boards of §10.4's
fixture take about 12 s, extrapolated, not measured.

### 3.3 `0470_whiteboard_search_index.sql` — the backfill and the index

Without a transaction: first the words of every board written before 0469's trigger, as a keyset
walk over the primary key in batches of 200 boards, one transaction each, resumable through
`migration_cursor`, with a policy of its own for a migrator without `BYPASSRLS` — the pattern of
`0219_entry_field_value_backfill.sql`; neither scene nor title is written, so no other trigger
fires and no version moves. Then the index:

```sql
CREATE INDEX CONCURRENTLY IF NOT EXISTS whiteboard_search_idx
  ON whiteboard USING gin (search_document) WHERE deleted_at IS NULL;
```

CONCURRENTLY, so the table is never locked against writes; an interrupted build leaves an invalid
index that `IF NOT EXISTS` would skip — drop it and run again.

**Search, how it stores and reads, and what a save costs.** Words are stored as on pages (a
`tsvector` a trigger fills, `0238_knowledge_page.sql:42, 56, 69-81`), with `'simple'` only. They
are read by prefix (`retro` finds *retrospective*), every word required, which keeps today's
substring behaviour of names closest. The bound is 262,144 characters of words, chosen so the
`tsvector` stays under PostgreSQL's 1 MB even for words that never repeat. A full board of typical
notes holds about 285,000 characters (57 × 5,000, §1.2's note with its line break), so the words of
its last few hundred objects in drawing order would not be found; no content is lost, the scene
keeps them. F2 measures `TestTheWordsOfAFullBoardFitTheIndex`: when 524,288 characters of distinct
words still give a `tsvector` under 1 MB, the bound is 524,288; otherwise it stays and check 25 is
met for the first 262,144 characters, which §9.1 then says. **Measured in F2:** 262,144 characters
of distinct words give a `tsvector` of 630,258 bytes, 524,288 characters one of 1,241,932 bytes,
over 1 MB; the bound stays 262,144.

**What a save costs the search.** Every save runs the trigger once: one pass over the scene's
objects to gather the words. Only when the words or the title changed does it run `to_tsvector`
over at most 256 KiB and write `search_words` and `search_document` anew; the trigger knows it by
comparing the gathered words with the stored `search_words`. Every save changes `updated_at`,
which `whiteboard_hub_idx` holds (`db/migrations/0240_whiteboard.sql:29`), so PostgreSQL writes a
new row version and every index of the table takes it, the search index its lexemes too (into its
pending list, PostgreSQL's default for a GIN index). §11.2 counts what that writes.

**How hits are found and ordered.** No ranking: a hit is a board whose words hold every word asked,
by prefix, through `whiteboard_search_idx`; hits are ordered by the board's last change, newest
first, then by id, as the board comments' search orders (`db/queries/SearchKinds.sql:199`). The
answer carries a passage of at most 24 words round the hit, made by `ts_headline` only for the
rows of the page, as the pages' search makes its excerpt (`db/queries/Page.sql:146-147`); never
the board's words whole.

### 3.4 The queries (sqlc)

New in `db/queries/SearchKinds.sql`:

```sql
-- name: SearchWhiteboardWords :many
-- The boards whose words hold every word asked, by prefix, through whiteboard_search_idx, the
-- last changed first; a passage round the hit is made for the page's rows only. Which of them
-- the reader may read is the use case's question (rule 2).
SELECT hit.id, hit.hub_id, hit.title, hit.updated_at,
       ts_headline('simple', hit.search_words, hubtask_prefix_query(sqlc.arg('terms')::text[]),
                   'MaxFragments=1, MaxWords=24, MinWords=8, StartSel=«, StopSel=»')::text AS excerpt
FROM (
  SELECT w.id, w.hub_id, w.title, w.updated_at, w.search_words
  FROM whiteboard w
  WHERE w.tenant_id = current_tenant_id() AND w.deleted_at IS NULL
    AND (sqlc.narg('hub_id')::uuid IS NULL OR w.hub_id = sqlc.narg('hub_id')::uuid)
    AND w.search_document @@ hubtask_prefix_query(sqlc.arg('terms')::text[])
  ORDER BY w.updated_at DESC, w.id
  LIMIT sqlc.arg('batch')
) AS hit
ORDER BY hit.updated_at DESC, hit.id;
```

**As stage I built it** (`build-plan.md` §10): `SearchWhiteboardWords` answers the candidates
without a passage, and `WhiteboardWordPassages` makes the passage for the hits the page shows,
after the reader's permission narrowed them (`search.Names.WhiteboardPassages`).

New in `db/queries/Whiteboard.sql`:

```sql
-- name: ListBoardFiles :many
-- The files placed on a board with what the native file names of each (§2.9); a file's type is
-- `media_object.mime_type`, answered as `content_type`.
SELECT m.id, m.file_name, m.mime_type, m.byte_size
FROM whiteboard_media b JOIN media_object m ON m.tenant_id = b.tenant_id AND m.id = b.media_id
WHERE b.tenant_id = current_tenant_id() AND b.whiteboard_id = sqlc.arg('whiteboard_id')::uuid
  AND m.deleted_at IS NULL
ORDER BY m.id;

-- name: PlacedBoardMedia :many
-- The media a board holds, for the save's placement (§5.4).
SELECT media_id FROM whiteboard_media
WHERE tenant_id = current_tenant_id() AND whiteboard_id = sqlc.arg('whiteboard_id')::uuid;
```

New in `db/queries/Media.sql`:

```sql
-- name: FindMediaObjects :many
-- Several objects at once, for the save's placement; at most a board's 500.
SELECT * FROM media_object
WHERE tenant_id = current_tenant_id() AND id = ANY(sqlc.arg('ids')::uuid[]);

-- name: MediaHeldByWhiteboardTemplate :one
-- Whether a template of the workspace holds an object: any member may then read and place it.
SELECT EXISTS (SELECT 1 FROM whiteboard_template_media t
                JOIN whiteboard_template w ON w.tenant_id = t.tenant_id AND w.id = t.template_id
               WHERE t.tenant_id = current_tenant_id() AND t.media_id = sqlc.arg('media_id')::uuid
                 AND w.deleted_at IS NULL);
```

`RecountMediaReferences` (`db/queries/Media.sql:65-114`) gains one line after the board's:

```sql
    -- A workspace template's pictures and files, deleted templates under a hold included.
    + (SELECT count(*) FROM whiteboard_template_media t WHERE t.media_id = o.id)
```

New file `db/queries/WhiteboardTemplate.sql`:

```sql
-- name: CountWhiteboardTemplates :one
-- The living templates, counted before an insert. Two creates at once may pass the count
-- together; a 201st template harms nothing, so no lock is taken.
SELECT count(*) FROM whiteboard_template WHERE tenant_id = current_tenant_id() AND deleted_at IS NULL;

-- name: InsertWhiteboardTemplate :exec
INSERT INTO whiteboard_template (id, tenant_id, name, description, scene, created_by, created_at, updated_by, updated_at)
VALUES (sqlc.arg('id'), current_tenant_id(), sqlc.arg('name'), sqlc.arg('description'), sqlc.arg('scene'),
        sqlc.arg('created_by'), sqlc.arg('created_at'), sqlc.arg('created_by'), sqlc.arg('created_at'));

-- name: FindWhiteboardTemplate :one
SELECT * FROM whiteboard_template
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NULL;

-- name: FindWhiteboardTemplateForUpdate :one
SELECT * FROM whiteboard_template
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NULL
FOR UPDATE;

-- name: ListWhiteboardTemplates :many
-- One page by name, then id; the cursor names the last row's (lower(name), id).
SELECT id, name, description, jsonb_array_length(scene) AS element_count,
       created_by, created_at, updated_by, updated_at, version
FROM whiteboard_template
WHERE tenant_id = current_tenant_id() AND deleted_at IS NULL
  AND (sqlc.narg('after_name')::text IS NULL
       OR (lower(name), id) > (sqlc.narg('after_name')::text, sqlc.narg('after_id')::uuid))
ORDER BY lower(name), id
LIMIT sqlc.arg('size');

-- name: UpdateWhiteboardTemplate :execrows
UPDATE whiteboard_template SET name = sqlc.arg('name'), description = sqlc.arg('description'),
  updated_by = sqlc.arg('updated_by'), updated_at = sqlc.arg('updated_at'), version = version + 1
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid
  AND version = sqlc.arg('expected_version') AND deleted_at IS NULL;

-- name: SetWhiteboardTemplateDeleted :execrows
UPDATE whiteboard_template SET deleted_at = sqlc.arg('deleted_at'), version = version + 1
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid
  AND version = sqlc.arg('expected_version') AND deleted_at IS NULL;

-- name: RemoveWhiteboardTemplate :execrows
DELETE FROM whiteboard_template
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid
  AND version = sqlc.arg('expected_version') AND deleted_at IS NULL;

-- name: DeletedWhiteboardTemplates :many
SELECT id FROM whiteboard_template
WHERE tenant_id = current_tenant_id() AND deleted_at IS NOT NULL AND id > sqlc.arg('after')::uuid
ORDER BY id LIMIT sqlc.arg('batch');

-- name: RemoveDeletedWhiteboardTemplates :many
DELETE FROM whiteboard_template
WHERE tenant_id = current_tenant_id() AND deleted_at IS NOT NULL AND id = ANY(sqlc.arg('ids')::uuid[])
RETURNING id;

-- name: AttachWhiteboardTemplateMedia :exec
INSERT INTO whiteboard_template_media (tenant_id, template_id, media_id)
VALUES (current_tenant_id(), sqlc.arg('template_id'), sqlc.arg('media_id'))
ON CONFLICT DO NOTHING;

-- name: WhiteboardTemplateMedia :many
SELECT media_id FROM whiteboard_template_media
WHERE tenant_id = current_tenant_id() AND template_id = sqlc.arg('template_id')::uuid;
```

The conflict target of `AttachWhiteboardTemplateMedia` is its primary key, which leads with
`tenant_id`, and it is `DO NOTHING` (`known-traps.md`, the upsert trap, does not apply). The
template's name conflict (`whiteboard_template_name_uq`) is caught as a unique violation and
answered `whiteboards.template_name_taken` (§4.4).

### 3.5 Archive and tenant export

| Entity (`core/application/archive/Record.go`) | Declared as | `tenant-export.md` |
|---|---|---|
| `whiteboard_templates` | `{Name: "whiteboard_templates", Table: "whiteboard_template", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"}}` — the flags of `whiteboards` (`Record.go:837`), which declares no reference for `created_by` and `updated_by` either: neither column has a foreign key | row 152, `whiteboard_templates`, `whiteboard_template`, `id` |
| `whiteboard_template_media` | `{Name: "whiteboard_template_media", Table: "whiteboard_template_media", Whole: true, Later: true, Keys: {"template_id","media_id"}, References: template_id → whiteboard_template, media_id → media_object}` — the flags of `whiteboard_media` (`Record.go:841`) | row 153 |

Files the two entities touch, as for every archived table (`research/server-inventory.md` §6 and the
archive's tests): `Record.go`; `infrastructure/postgres/BackupImportTables.go` (import, holds,
clear); `db/queries/BackupImport.sql`; `infrastructure/postgres/BackupExportTables.go` and
`db/queries/BackupExport.sql`; `docs/architecture/tenant-export.md`. The new columns of
`whiteboard` are derived: `search_words` and `search_document` are added to the list of columns
the trigger builds in `infrastructure/postgres/BackupImportColumns_test.go` (as
`page.search_document`, `:37`) and left out of the export. The tests that hold this:
`TestEveryTenantScopedTableIsEitherArchivedOrDeliberatelyNot`, `TestEveryRestoredEntityHasAnImportStatement`,
`TestARestoreWritesBackEveryColumnTheSchemaHolds`, `TestPG3EveryArchivedTableIsDecidedForTheExport`,
`TestEveryForeignKeyBetweenArchivedEntitiesIsDeclared`.

### 3.6 Sample data for `make demo`

`cmd/hubctl/DemoContent.go:1009-1053` makes three boards. They gain, through the same
`POST /hubs/{hub}/whiteboards` with `scene_version: 2`: in "Retro Sprint 23" a TABLE of two
columns (*Action*, *Who*) with three rows and the frames' `slide` 1–3; in the passkey flow the
outlines `PILL`, `DOCUMENT`, `CYLINDER`, connector heads `TRIANGLE` and a dashed connector with a
label; in "Brainstorming IT-Expo Köln" two notes at `text_size` 24 with bold words and a TEXT
rotated 15°. No workspace template is seeded: `sample_object.kind` names no template
(`db/migrations/0384_sample_object.sql:13`), so a seeded template could not be removed with the
sample content; adding a kind would change an existing CHECK for a demo alone.

---

## 4. The contract

Every change is additive but one: new members, new enum values, new operations — and a new
refusal of a save that does not name the scene's version over a board holding version-2 content
(§2.10), the changed semantic the owner decides as D-10. Nothing is renamed or removed. `make generate` after
`api/openapi.yaml`, then the doors are the generated ones (`x-hubtask-rest: generated`).

### 4.1 `WhiteboardElement`, replaced whole

```yaml
    WhiteboardElement:
      type: object
      description: >
        One object of a board. A connector's ends are the objects it is attached to (`from`, `to`)
        and follow them; an end attached to nothing is a point - the start at (x, y), the end at
        (x + width, y + height), so a connector's width and height may be negative. Members another
        kind does not draw are dropped. An answer writes every member of the object's kind; a
        member not sent takes the value the description names.
      required: [id, kind]
      properties:
        id: { type: string, pattern: "^[A-Za-z0-9_-]{1,64}$", description: "Unique on the board; a reference's anchor names a frame by it." }
        kind: { type: string, enum: [STICKY, SHAPE, TEXT, CONNECTOR, FRAME, CARD, STROKE, LINK, IMAGE, FILE, TABLE] }
        x: { type: number, minimum: -1000000, maximum: 1000000 }
        y: { type: number, minimum: -1000000, maximum: 1000000 }
        width: { type: number, minimum: -100000, maximum: 100000 }
        height: { type: number, minimum: -100000, maximum: 100000 }
        text: { type: string, maxLength: 2000, description: "A sticky note's, shape's or text's words, a connector's label, a frame's name, a picture's or file's caption, in the Markdown subset the whiteboard draws. `hubtask:` links are references." }
        color_token: { type: [string, "null"], description: "The object's colour: one of the ten label colour tokens, never a colour value; null for the kind's own. A shape's fill, a stroke's ink, a connector's line, a text's words, a table's head row." }
        stroke_token: { type: [string, "null"], description: "A shape's outline colour, a label colour token; null for the ink." }
        stroke_width: { type: string, enum: [THIN, MEDIUM, THICK], description: "The line of a shape, connector, stroke or frame. THIN for a shape and a frame, MEDIUM for a connector and a stroke when not sent." }
        stroke_style: { type: string, enum: [SOLID, DASHED, DOTTED], description: "SOLID when not sent." }
        fill: { type: string, enum: [SOLID, NONE], description: "A shape's fill: its colour (or paper), or none. SOLID when not sent." }
        rotation: { type: number, minimum: 0, exclusiveMaximum: 360, description: "Degrees clockwise about the object's centre, for a sticky note, shape, text or picture; 0 when not sent." }
        text_size: { type: integer, minimum: 12, maximum: 144, description: "The words' size in board units; 14 when not sent." }
        text_align: { type: string, enum: [LEFT, CENTER, RIGHT], description: "CENTER for a shape, LEFT otherwise, when not sent." }
        shape:
          type: string
          enum: [RECTANGLE, ROUNDED, ELLIPSE, TRIANGLE, DIAMOND, PENTAGON, HEXAGON, OCTAGON, STAR, CROSS, ARROW_RIGHT, ARROW_LEFT, SPEECH_BUBBLE, CLOUD, PILL, PARALLELOGRAM, DOCUMENT, CYLINDER, TRAPEZOID, SUBPROCESS]
          description: "A shape's outline; RECTANGLE when not sent."
        from: { type: [string, "null"], description: "A connector's start: the object it is attached to." }
        to: { type: [string, "null"], description: "A connector's end: the object it is attached to." }
        from_side: { type: string, enum: [TOP, RIGHT, BOTTOM, LEFT], description: "The side of its object an attached start keeps; chosen anew as the objects move when not sent." }
        to_side: { type: string, enum: [TOP, RIGHT, BOTTOM, LEFT], description: "The side of its object an attached end keeps; chosen anew when not sent." }
        route: { type: string, enum: [STRAIGHT, ELBOW, CURVED] }
        start: { type: string, enum: [NONE, ARROW, TRIANGLE, CIRCLE, DIAMOND, BAR], description: "A connector's start head; NONE when not sent." }
        end: { type: string, enum: [NONE, ARROW, TRIANGLE, CIRCLE, DIAMOND, BAR], description: "A connector's end head; ARROW when not sent." }
        target:
          type: object
          description: What a card draws - an entry, a page or a whiteboard (one frame of it with `anchor`), resolved for each reader.
          required: [kind, id]
          properties:
            kind: { type: string, enum: [ENTRY, PAGE, WHITEBOARD] }
            id: { type: string, format: uuid }
            anchor: { type: string, pattern: "^[A-Za-z0-9_-]{1,64}$", description: "A frame of the whiteboard; only with kind WHITEBOARD." }
        locked: { type: boolean, description: "Not moved, changed or deleted until unlocked." }
        pen: { type: string, enum: [PEN, HIGHLIGHTER], description: "What a stroke is drawn with; PEN when not sent." }
        points:
          type: array
          maxItems: 2000
          items: { type: number }
          description: A stroke's line, x and y after each other, relative to (x, y) and within its width and height; at most 1000 points.
        url: { type: string, maxLength: 2048, description: "A web link's address, http or https. The board draws its card and never loads the page." }
        group: { type: string, pattern: "^[A-Za-z0-9_-]{1,64}$", description: "The group the object belongs to: chosen, moved and copied together." }
        media_id: { type: string, format: uuid, description: "The uploaded file a picture or a file draws; a save places the caller's own (attachWhiteboardMedia places any other)." }
        rows: { type: integer, minimum: 1, maximum: 100, description: "A table's rows." }
        cols: { type: integer, minimum: 1, maximum: 20, description: "A table's columns." }
        cells:
          type: array
          maxItems: 100
          description: A table's words, row by row, each row `cols` cells in the Markdown subset, at most 2000 characters each.
          items: { type: array, maxItems: 20, items: { type: string, maxLength: 2000 } }
        col_widths:
          type: array
          maxItems: 20
          items: { type: number, minimum: 24, maximum: 100000 }
          description: A table's column widths; the width shared evenly when not sent.
        head: { type: boolean, description: "Whether a table's first row is its head; true when not sent." }
        slide: { type: integer, minimum: 1, maximum: 5000, description: "A frame's place among the slides of a presentation; frames without one follow in reading order." }
```

Compatible: new enum values in a request and in an answer, new optional members; a client of today
ignores unknown members (`api-guidelines.md` §1.2, item 3).

### 4.2 The board's own schemas

```yaml
    # WhiteboardCreate gains:
        scene_version: { type: integer, enum: [1, 2], description: "The version of the scene the client writes (the whiteboard's scene, version 2, adds tables, outlines, heads, lines, rotation and text sizes); 1 when not sent." }
        template_id: { type: string, format: uuid, description: "A workspace template to start from: its objects become the board's when elements is not sent, and its pictures and files are placed on the board." }
    # WhiteboardChange gains:
        scene_version: { type: integer, enum: [1, 2], description: "The version of the scene the client writes; 1 when not sent. A save of objects that does not name version 2 is refused with whiteboards.scene_version_old while the board's saved objects hold tables, the new outlines, heads, lines, rotation, text sizes or page and board cards, since it would drop what it does not know." }
    # WhiteboardRead gains, required: scene_version, scene_bytes, file_count; optional: unplaced_media
        scene_version: { type: integer, enum: [1, 2], description: "The version of the stored scene." }
        scene_bytes: { type: integer, description: "The stored objects' size in bytes. A save larger than max_board_scene_bytes (/meta/capabilities) is refused; a board stored before that limit existed may be larger." }
        file_count: { type: integer, description: "How many files are placed on the board; at most max_board_files." }
        unplaced_media: { type: array, items: { type: string, format: uuid }, description: "Only in the answer to a make or a save, and only when there are any: files the saved objects name that are not placed on the board and were not the caller's own to place; they draw as their place until placed." }
    # WhiteboardExport:
        version: { type: integer, enum: [1, 2] }        # answered 2 from this release
        files:
          type: array
          description: The files the exported objects name, as the board holds them.
          items:
            type: object
            required: [media_id, name, content_type, byte_size]
            properties:
              media_id: { type: string, format: uuid }
              name: { type: [string, "null"] }
              content_type: { type: string }
              byte_size: { type: integer }
```

Operation descriptions change in words only: `createWhiteboard` names `template_id`;
`updateWhiteboard` names `scene_version`, `whiteboards.scene_version_old` and
`whiteboards.scene_too_large`; `exportWhiteboard` says "version 2, with the files it names". The
use case descriptors in Go change their `Summary` and `Input` to match (the registry refuses an
undeclared key, `known-traps.md:30`). `elementsField`'s description names every kind
(`Studio.go:402-406`, which omits pictures and files today).

**Request bound.** `presentation/rest/Request.go` `limitFor` answers `max(MaxBodyBytes, 8 MiB)`
for `POST …/hubs/{hubId}/whiteboards`, `PATCH …/whiteboards/{id}` and `POST …/whiteboard-templates`,
recognised by method and shape as the media route is (`Request.go:80-96`). The 8 MiB is
`2 × domain.MaxSceneBytes`, imported from the domain so the two cannot drift. No setting is added.

**Problem codes added to existing operations:**

| Operation | Code | Status | Params |
|---|---|---|---|
| `createWhiteboard`, `updateWhiteboard`, `createWhiteboardTemplate` | every code of §2.7 | 422 | as §2.7 |
| `createWhiteboard`, `updateWhiteboard` | `whiteboards.scene_too_large` | 422 | `maximum`, `size` |
| `updateWhiteboard` | `whiteboards.scene_version_old` | 409 | `version` |
| `createWhiteboard` | `whiteboards.template_not_found` | 404 | — |

**Capabilities.** `/meta/capabilities` `limits` gains `max_board_elements` (5000),
`max_board_scene_bytes` (4194304), `max_board_files` (500), `max_board_templates` (200),
`max_board_convert_content_bytes` (524288) and `max_board_convert_files` (500), set in
`GetCapabilities.go:569-588` from the domain's constants.

### 4.3 The conversion

Decided: **synchronous, within bounds** (A-8), as `importPlan`, not the job of `POST /imports`.
Why: a conversion yields at most one board (5,000 objects), the bounds of §6.5 make its time and
memory finite, and every door then gets its answer in one call, which an agent and a script need
(P-08); the job pattern stores an intermediate result and makes every door poll, for work that
ends in seconds. Rule 7: the use case runs under its own deadline of 25 seconds inside the
request's 30 (`EnvConfig.go:168`). It is the "bounded, synchronous" kind of `api-guidelines.md` §5,
announced in `/meta/capabilities` as `/views/{id}:export` is.

```yaml
  /hubs/{hubId}/whiteboards:convert:
    parameters:
      - $ref: "#/components/parameters/HubId"
    post:
      tags: [whiteboards]
      operationId: convertWhiteboardFile
      x-hubtask-rest: generated
      x-hubtask-cli: "whiteboard convert"
      summary: Read a file as whiteboard objects
      description: >
        Reads a file - one uploaded (`media_id`, an upload of the caller's own, usage IMPORT) or a
        text given inline (`content`, a clipboard's) - and answers the objects it makes, the
        pictures it carried stored as the caller's uploads, and a report of what was brought in,
        approximated and left out. Nothing is put on a board: `createWhiteboard` makes a board of
        the objects, and an open board's client puts them. With `whiteboard_id` the pictures are
        placed on that board and its room is judged. The kind of file is recognised from its
        content. A file that makes more than a board holds is refused with the number, not cut.
        Nothing is fetched from elsewhere. Recorded in the audit trail. Needs WRITE_ITEMS on the
        hub.
      parameters:
        - $ref: "#/components/parameters/IdempotencyKey"
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: "#/components/schemas/WhiteboardConvertRequest"
      responses:
        "200":
          description: The objects and the report
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/WhiteboardConversion"
        "4XX":
          $ref: "#/components/responses/Problem"
        "503":
          $ref: "#/components/responses/Problem"

    WhiteboardConvertFormat:
      type: string
      description: The kinds of file a conversion reads; an import format carries its name.
      enum: [NATIVE, NATIVE_PACKAGE, NATIVE_SVG, EXCALIDRAW, EXCALIDRAW_CLIPBOARD, DRAWIO, TLDRAW,
             JSON_CANVAS, MARKDOWN, OPML, FREEMIND, XMIND, CSV, TSV, PLAIN_TEXT, PICTURE, PDF]

    WhiteboardConvertRequest:
      type: object
      additionalProperties: false
      properties:
        media_id: { type: string, format: uuid, description: "An upload of the caller's own, confirmed. Exactly one of media_id and content." }
        content: { type: string, maxLength: 524288, description: "The file's text, UTF-8 - a clipboard's. Exactly one of media_id and content." }
        format: { $ref: "#/components/schemas/WhiteboardConvertFormat" }
        values_as: { type: string, enum: [TABLE, NOTE_PER_ROW, NOTE_PER_CELL], description: "What values (CSV, TSV) become; TABLE when not sent." }
        head_row: { type: boolean, description: "Whether the values' first row is a head; true when not sent." }
        whiteboard_id: { type: string, format: uuid, description: "The board of this hub the objects are for: its pictures are placed there and its room is judged." }
        at: { type: object, required: [x, y], properties: { x: { type: number, minimum: -1000000, maximum: 1000000 }, y: { type: number, minimum: -1000000, maximum: 1000000 } }, description: "Where the objects' top left lands; (0, 0) when not sent." }
        dry_run: { type: boolean, description: "Answer the objects and the report and store nothing: pictures are counted, not stored, and their objects carry no media_id." }

    WhiteboardConversion:
      type: object
      required: [format, title, elements, files, counts, report, width, height]
      properties:
        format: { $ref: "#/components/schemas/WhiteboardConvertFormat" }
        title: { type: [string, "null"], description: "The file's own title where it holds one (a native file's, a page's of a drawing), one line; null otherwise." }
        elements:
          type: array
          maxItems: 5000
          items: { $ref: "#/components/schemas/WhiteboardElement" }
        files:
          type: array
          description: The pictures and files the objects draw, stored as the caller's uploads (or, for a native file, the ones already held that the caller may place).
          items:
            type: object
            required: [media_id, element_ids, state, placed]
            properties:
              media_id: { type: [string, "null"], format: uuid, description: "null in a dry run." }
              element_ids: { type: array, items: { type: string } }
              state: { type: string, enum: [READY, PENDING_SCAN], description: "PENDING_SCAN where the installation's scanner could not answer; such a file draws as its place until it is cleared." }
              placed: { type: boolean, description: "Whether it is placed on whiteboard_id." }
        counts:
          type: array
          description: How many objects of each kind were made.
          items: { type: object, required: [kind, count], properties: { kind: { type: string }, count: { type: integer } } }
        report: { $ref: "#/components/schemas/WhiteboardConversionReport" }
        width: { type: number, description: "The width of what was made." }
        height: { type: number, description: "The height of what was made." }

    WhiteboardConversionReport:
      type: object
      required: [approximated, left_out]
      description: What the file held that the board does not hold as it was. `counts` is what was brought in.
      properties:
        approximated: { type: array, items: { $ref: "#/components/schemas/WhiteboardReportRow" } }
        left_out: { type: array, items: { $ref: "#/components/schemas/WhiteboardReportRow" } }

    WhiteboardReportRow:
      type: object
      required: [code, count]
      properties:
        code:
          type: string
          description: A stable code the client says in words.
          enum: [outline_replaced, colour_nearest, font_dropped, hand_drawn_dropped, fill_style_solid,
                 opacity_dropped, stroke_width_nearest, text_size_clamped, text_shortened, rich_text_plain,
                 route_points_dropped, head_replaced, rotation_dropped, group_flattened, line_as_stroke,
                 stroke_split, pressure_dropped, crop_dropped, position_moved, size_clamped,
                 container_as_frame, page_as_frame, layer_flattened, layout_redone, depth_flattened,
                 picture_held_for_scan, file_not_carried, embed_left_out, remote_picture_left_out,
                 vault_file_left_out, picture_unreadable, picture_infected, file_damaged,
                 package_entry_left_out, link_on_object_left_out, icon_left_out, node_note_left_out,
                 unknown_element_left_out, data_left_out, pdf_pages_left_out]
        count: { type: integer, minimum: 1 }
        sources: { type: array, maxItems: 20, items: { type: string, maxLength: 64 }, description: "The source format's own names of what this row counts, such as `embeddable`." }
        element_ids: { type: array, maxItems: 100, items: { type: string }, description: "The objects this row concerns, where they were made." }
```

The `code` enum is §6.3's list; a code added later is an additive response value. The
descriptions hold no internal reference (text an API client reads, `AGENTS.md`, "Code comments").
Rows of `approximated` and `left_out` appear only with a count of at least one, in §6.3's order.

| Code | Status | Params | When |
|---|---|---|---|
| `whiteboards.convert_source_missing` | 422 | — | neither or both of `media_id` and `content` |
| `whiteboards.convert_file_not_found` | 404 | — | the upload is not the caller's own, not READY, or deleted (an object of another person is answered as not existing, T-04) |
| `whiteboards.convert_file_too_large` | 422 | `maximum` | the upload exceeds `HUBTASK_MAX_UPLOAD_BYTES` (read bounded, §6.5) |
| `whiteboards.convert_format_unknown` | 422 | — | the content is none of the formats |
| `whiteboards.convert_format_unsupported` | 422 | `format` | a recognised format this release does not read (XMind 8's `content.xml`, a ZIP that is neither a package nor XMind) |
| `whiteboards.convert_source_kind` | 422 | `format` | a PICTURE or PDF sent as `content` |
| `whiteboards.convert_file_malformed` | 422 | `format` | the file is of its kind but cannot be read |
| `whiteboards.convert_file_unsafe` | 422 | — | an XML file with a `DOCTYPE` or `ENTITY` declaration |
| `whiteboards.convert_too_large` | 422 | `maximum` | an archive or a compressed diagram yields more than its bound (§6.5) |
| `whiteboards.convert_too_deep` | 422 | `maximum` | nesting past 64 |
| `whiteboards.convert_too_many_elements` | 422 | `maximum`, `found`, `room` | more objects than 5,000, or than the target board has room for |
| `whiteboards.convert_too_many_files` | 422 | `maximum`, `found` | more than 500 pictures and files, or than the target has room for |
| `whiteboards.convert_table_too_large` | 422 | `max_rows`, `max_cols`, `rows`, `cols` | values as a TABLE past 100 × 20 |
| `whiteboards.scene_too_large` | 422 | `maximum`, `size` | the result's stored form exceeds 4 MiB |
| `whiteboards.convert_timeout` | 503 | `seconds` 25 | the deadline passed; nothing is answered, stored pictures are reclaimed (§6.7) |
| `whiteboards.convert_busy` | 503, `Retry-After: 5` | — | a conversion runs on this process and did not end within 5 seconds (§6.5) |
| `whiteboards.not_found` | 404 | — | `whiteboard_id` not a living board of this hub |
| `whiteboards.hub_not_found` | 404 | — | as today |
| `module.off` | 403 | `module` | the gate, at the hub |

Permission WRITE_ITEMS at the hub, token scope `items:write`, module WHITEBOARD. `Idempotency-Key`
as every POST (`api-guidelines.md` §5): a repeat answers the stored answer and stores no picture
twice. No pagination: the answer is bounded. Audit `whiteboard.converted` (§8.3).

### 4.4 The workspace's templates

```yaml
  /whiteboard-templates:
    get:
      tags: [whiteboards]
      operationId: listWhiteboardTemplates
      x-hubtask-rest: generated
      x-hubtask-cli: "whiteboard templates"
      summary: The workspace's whiteboard templates
      description: >
        The templates the workspace keeps for its boards, by name, without their objects. Any
        member of the workspace reads them. At most 200 exist.
      parameters:
        - $ref: "#/components/parameters/Cursor"
        - $ref: "#/components/parameters/PageSize"
      responses:
        "200":
          description: One page of the templates
          content: { application/json: { schema: { $ref: "#/components/schemas/WhiteboardTemplateList" } } }
        "4XX": { $ref: "#/components/responses/Problem" }
    post:
      tags: [whiteboards]
      operationId: createWhiteboardTemplate
      x-hubtask-rest: generated
      x-hubtask-rest-location: /whiteboard-templates/{id}
      x-hubtask-cli: "whiteboard template-add"
      summary: Keep a board or a frame as a template of the workspace
      description: >
        Keeps objects under a name for everyone who makes a board: a board's (`whiteboard_id`),
        one frame of it (`frame` too), or objects given (`elements`). Pictures and files the
        objects draw are kept with it. Needs the right to change the workspace's shape, and READ
        on the board's hub where a board is named.
      parameters:
        - $ref: "#/components/parameters/IdempotencyKey"
      requestBody:
        required: true
        content: { application/json: { schema: { $ref: "#/components/schemas/WhiteboardTemplateCreate" } } }
      responses:
        "201":
          description: Kept
          content: { application/json: { schema: { $ref: "#/components/schemas/WhiteboardTemplateRead" } } }
        "4XX": { $ref: "#/components/responses/Problem" }

  /whiteboard-templates/{whiteboardTemplateId}:
    parameters:
      - $ref: "#/components/parameters/WhiteboardTemplateId"
    get:
      tags: [whiteboards]
      operationId: readWhiteboardTemplate
      x-hubtask-rest: generated
      x-hubtask-cli: "whiteboard template"
      summary: Read a whiteboard template with its objects
      description: Any member of the workspace reads it.
      responses:
        "200":
          description: The template with its objects
          content: { application/json: { schema: { $ref: "#/components/schemas/WhiteboardTemplateRead" } } }
        "4XX": { $ref: "#/components/responses/Problem" }
    patch:
      tags: [whiteboards]
      operationId: changeWhiteboardTemplate
      x-hubtask-rest: generated
      x-hubtask-cli: "whiteboard template-set"
      summary: Rename or describe a whiteboard template
      description: Needs the right to change the workspace's shape.
      parameters:
        - $ref: "#/components/parameters/IfMatch"
      requestBody:
        required: true
        content: { application/merge-patch+json: { schema: { $ref: "#/components/schemas/WhiteboardTemplateChange" } } }
      responses:
        "200":
          description: Changed
          content: { application/json: { schema: { $ref: "#/components/schemas/WhiteboardTemplate" } } }
        "4XX": { $ref: "#/components/responses/Problem" }
    delete:
      tags: [whiteboards]
      operationId: removeWhiteboardTemplate
      x-hubtask-rest: generated
      x-hubtask-cli: "whiteboard template-rm"
      summary: Remove a whiteboard template
      description: >
        Deletes the template at once; there is no trash. The board it was made from and the boards
        made from it keep their objects and files. Under a legal hold on the workspace it is kept,
        unreadable, until the hold ends. Needs the right to change the workspace's shape.
      parameters:
        - $ref: "#/components/parameters/IfMatch"
      responses:
        "204": { description: Removed }
        "4XX": { $ref: "#/components/responses/Problem" }

    WhiteboardTemplateId:            # components/parameters
      name: whiteboardTemplateId
      in: path
      required: true
      schema: { type: string, format: uuid }

    WhiteboardTemplate:
      type: object
      required: [id, name, description, element_count, created_by, created_at, updated_by, updated_at, version]
      properties:
        id: { type: string, format: uuid }
        name: { type: string, minLength: 1, maxLength: 120 }
        description: { type: string, maxLength: 500 }
        element_count: { type: integer }
        created_by: { type: [string, "null"], format: uuid }
        created_at: { type: string, format: date-time }
        updated_by: { type: [string, "null"], format: uuid }
        updated_at: { type: string, format: date-time }
        version: { type: integer }
    WhiteboardTemplateRead:
      allOf:
        - $ref: "#/components/schemas/WhiteboardTemplate"
        - type: object
          required: [elements, scene_version]
          properties:
            elements: { type: array, maxItems: 5000, items: { $ref: "#/components/schemas/WhiteboardElement" } }
            scene_version: { type: integer, enum: [1, 2] }
    WhiteboardTemplateList:
      type: object
      required: [data, page]
      properties:
        data: { type: array, items: { $ref: "#/components/schemas/WhiteboardTemplate" } }
        page: { $ref: "#/components/schemas/PageInfo" }
    WhiteboardTemplateCreate:
      type: object
      additionalProperties: false
      required: [name]
      properties:
        name: { type: string, minLength: 1, maxLength: 120 }
        description: { type: string, maxLength: 500 }
        whiteboard_id: { type: string, format: uuid, description: "The board whose objects are kept. Exactly one of whiteboard_id and elements." }
        frame: { type: string, description: "With whiteboard_id: one frame's objects only." }
        elements: { type: array, minItems: 1, maxItems: 5000, items: { $ref: "#/components/schemas/WhiteboardElement" } }
        scene_version: { type: integer, enum: [1, 2] }
    WhiteboardTemplateChange:
      type: object
      properties:
        name: { type: string, minLength: 1, maxLength: 120 }
        description: { type: string, maxLength: 500 }
```

| Operation | Permission, where | Scope | Codes | Audit |
|---|---|---|---|---|
| `listWhiteboardTemplates` | any member of the workspace (`access.Request{AnyMember: true}`, the precedent `core/application/service/identity/ReadGroups.go:61`) | `items:read` | `module.off` | `whiteboard_template.read` when refused |
| `readWhiteboardTemplate` | any member | `items:read` | `whiteboards.template_not_found` 404 | `whiteboard_template.read` when refused |
| `createWhiteboardTemplate` | STRUCTURE at the workspace (`identity.TenantScope()`); with `whiteboard_id` also READ at the board's hub | `templates:write` (`core/application/service/work/Template.go:36`) | §2.7's; `whiteboards.template_source_missing` 422 (neither or both sources); `whiteboards.not_found`, `whiteboards.frame_not_found` 404; `whiteboards.templates_full` 409 `maximum` 200; `whiteboards.template_name_taken` 409; `whiteboards.template_name_malformed` 422 (empty, over 120, a line break, NUL); `whiteboards.template_description_too_long` 422 `maximum` 500; `whiteboards.media_not_found` 404 (an object named by `elements` that the caller may not place) | `whiteboard_template.created` every time |
| `changeWhiteboardTemplate` | STRUCTURE at the workspace | `templates:write` | `whiteboards.template_not_found`; `whiteboards.template_version_conflict` 409; name and description codes | `whiteboard_template.changed` every time |
| `removeWhiteboardTemplate` | STRUCTURE at the workspace | `templates:write` | `whiteboards.template_not_found`; `whiteboards.template_version_conflict` | `whiteboard_template.removed` every time |

Pagination as `api-guidelines.md` §4: `size` default 50, maximum 200, an opaque signed cursor
over `(lower(name), id)` through the cursor helper the other lists use, `page.total` answered
(a cheap count over the same statement). Module WHITEBOARD, judged at the workspace (no hub in
the input, `Modules.go:808-863`).

**As stage I built it** (`build-plan.md` §10). Two codes more, both 422:
`whiteboards.template_empty` for a board of no objects and `whiteboards.template_description_malformed`
for a NUL. The list answers `lower(name)` as the database lowers it for the cursor; one method,
`HeldByWhiteboardTemplate`, answers both media ports of §5.5. A change that changes nothing writes
nothing.

### 4.5 What is not added

No operation renames or removes a member; no route for media bytes on the API's origin
(§12.3, O-2); no setting (§7.3); no server-side SVG, PNG, PDF or CSV. Each of them is a rendering
of the native export, made on the screen (`Boards.go:491-493`): the pictures need the screen's
measured lines and drawing, and the notes as values hold only facts the native export answers —
each note's words, colour and frame. Every door reads those same facts from `exportWhiteboard`.

**As J1 built it** (`decisions.md` D-01). One read is added: `listWhiteboardMedia`,
`GET /whiteboards/{whiteboardId}/media`, the board's files as a page of `MediaObject` by the file's
id (`size` to 200, a signed cursor), each READY one with the `download` target `getMedia` mints,
a deleted one left out. It needs read access to the board and the `media:read` scope; MCP has it
through the catalogue and `hubctl` as `whiteboard files`.

---

## 5. Application layer and doors

### 5.1 The use cases

All in `core/application/service/whiteboard/`, each through `descriptor()` (module WHITEBOARD,
`Studio.go:408-415`), registered in `cmd/server/main.go` beside today's (`main.go:2619-2635`) and in
`core/application/catalogue/Catalogue.go`, so REST, MCP, `hubctl` and a rule's action get them.

| Use case | New or changed | Input | Permission and where it is asked (rule 2) | Transactions (rule 3) |
|---|---|---|---|---|
| `CreateWhiteboard` | changed | + `scene_version`, `template_id` | WRITE_ITEMS at the hub, before the transaction (`Boards.go:54`); a `template_id` is read under AnyMember in the same use case | one `Within`: template read, scene from it, insert, placement of the caller's own and the template's media (§5.4), version, change record, audit |
| `UpdateWhiteboard` | changed | + `scene_version` | as today (`Boards.go:312-318`) | one `Within` (`Boards.go:320-349`): version rule, size, placement, write, version, change record, audit |
| `ReadWhiteboard` | changed | — | as today | as today; `scene_bytes` from the encoder, `file_count` from `CountMedia` in the same read-only transaction |
| `ExportWhiteboard` | changed (#1920) | — | READ at the hub (`readable`) | the read as today; then **one `Within`** that reads `ListBoardFiles` and writes the audit entry (§5.3) |
| `AttachWhiteboardMedia` | changed | — | as today, and an object held by a living workspace template may be placed by anyone who may write the board | as today |
| `ConvertWhiteboardFile` | **new** | `hub_id`, `media_id` \| `content`, `format`, `values_as`, `head_row`, `whiteboard_id`, `at`, `dry_run` | WRITE_ITEMS at the hub; with `whiteboard_id` the board must be of that hub | §6.6 |
| `ListWhiteboardTemplates`, `ReadWhiteboardTemplate` | **new** | `cursor`, `size` / `whiteboard_template_id` | AnyMember | `WithinReadOnly` |
| `CreateWhiteboardTemplate` | **new** | `name`, `description`, `whiteboard_id`+`frame` \| `elements`, `scene_version` | STRUCTURE at the workspace before the transaction; READ at the board's hub when one is named | one `Within`: count, insert, media, audit |
| `ChangeWhiteboardTemplate`, `RemoveWhiteboardTemplate` | **new** | `whiteboard_template_id`, `name`, `description`, `expected_version` | STRUCTURE at the workspace | one `Within` each; the removal as entry templates are removed (`ChangeTemplate.go:73-93`; the owner's decision D-11): under a hold, marked deleted; else deleted at once with its journal entry and tombstone |

Names: `ConvertWhiteboardFileName = "ConvertWhiteboardFile"`, `ListWhiteboardTemplatesName`,
`ReadWhiteboardTemplateName`, `CreateWhiteboardTemplateName`, `ChangeWhiteboardTemplateName`,
`RemoveWhiteboardTemplateName`. Automation names follow the registry (`CONVERT_WHITEBOARD_FILE`,
`CREATE_WHITEBOARD_TEMPLATE`, …, `core/application/usecase/Registry.go:147-149, 252-254`).

### 5.2 The save, in order

Inside `UpdateWhiteboard`'s transaction, after `FindForUpdate` (`Boards.go:321`):

1. `expected_version` as today.
2. When the change carries a scene: if `scene_version` is not 2 and `current.Scene.Version()` —
   the stored scene as `FindForUpdate` read it — is 2, refuse `whiteboards.scene_version_old`.
3. `sceneOf` has already run `CheckScene` before the transaction (`Studio.go:284-311`); the size
   is measured there too, through the `SceneSizer` port (§5.5), and refused
   `whiteboards.scene_too_large` before any transaction opens.
4. Placement (§5.4).
5. `Changed`, write, version, change record, audit, as today.

`CreateWhiteboard` runs 3 and 4 in its transaction; it has no step 2.

### 5.3 #1920, the export's transaction

`ExportWhiteboard.Execute` becomes: `readable` (unchanged); frame selection (unchanged); then

```go
var files []repository.BoardFile
err = h.Studio.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
	var err error
	if files, err = h.Studio.Boards.Files(ctx, board.ID); err != nil {
		return err
	}
	return h.Studio.record(ctx, actor, BoardExportedAction, board, nil)
})
```

`Within`, not `WithinReadOnly`: the audit entry is a write. The answer is `version` 2 and `files`
filtered to the media the exported scene names (`Scene.Media()`, `Scene.go:287-295`). The
integration test is §10.1's `TestABoardIsExportedAgainstTheDatabase`.

### 5.4 The save places the caller's own files (A-9, S-18)

For every media id the incoming scene names (`Scene.Media()`) that `PlacedBoardMedia` does not
hold: read them at once (`FindMediaObjects`); an object that is the caller's own
(`created_by = actor`), READY, not deleted and staged as an attachment
(`media.Object.Attachable(media.UsageAttachment)`, as an item's attachments and an inventory
object's files require) is placed (`AttachMedia`), within the 500 (beyond:
`whiteboards.media_full` 409, the whole save refused, as attaching would be). With `template_id`
on create, the template's media (`WhiteboardTemplateMedia`) are placed as well. Every other id is
**not refused**: it is answered in `unplaced_media`. Why not refused: with one saver (A-4), the
person who put a picture is often not the one who saves; their client places it itself
(`attachWhiteboardMedia`), and a refusal would refuse every save of the board until then. An
upload staged for another use - an avatar, an import, a workspace's picture - is answered there
too; `attachWhiteboardMedia` refuses it `media.usage_mismatch`, as an item's attachments do. One
`whiteboard.media_placed` entry per save that placed anything, its change `placed` the count
(classification Open). The same transaction; at most two queries.

### 5.5 Ports added or changed (each a structural change, named for the brief)

| Port | Where | Change |
|---|---|---|
| `repository.Boards` | `core/application/repository/whiteboard` | + `Files(ctx, boardID) ([]BoardFile, error)` (`ListBoardFiles`); + `PlacedMedia(ctx, boardID) ([]shared.ID, error)` |
| `whiteboard.MediaObjects` | `core/application/service/whiteboard/Files.go:30-34` | + `FindMany(ctx, ids) ([]media.Object, error)`; + `HeldByTemplate(ctx, mediaID) (bool, error)` |
| `repository.Templates` | `core/application/repository/whiteboard` (new) | `Count`, `Insert`, `Find`, `FindForUpdate`, `List(after, size)`, `Update`, `SetDeleted`, `Remove`, `AttachMedia`, `Media` — §3.4's queries |
| `lifecycle.DeletedWhiteboardTemplates` | `core/application/repository/lifecycle/Port.go` (beside `DeletedTemplates`, `:389-406`) | `Deleted(ctx, after, batch)`, `Remove(ctx, ids)`; swept by `RunRetention` beside `sweepDeletedTemplates` (`core/application/service/lifecycle/RunRetention.go:1306-1347`), judged against a hold on the workspace |
| `whiteboard.SceneSizer` | `core/application/service/whiteboard` (new) | `Bytes(scene) (int, error)`, implemented by `infrastructure/postgres` as `len(EncodeScene(scene))`, so the limit is measured on exactly what is stored |
| `whiteboard.FileConverter` | `core/application/repository/whiteboard/Converter.go` (new), as `importer.Converter` (`core/application/repository/importer/Port.go:113-118`) | §6.1 |
| `search.Names` | `core/application/repository/search/Names.go:60-86` | + `WhiteboardWords(ctx, ask) ([]Row, error)` (`SearchWhiteboardWords`; `Row.Text` the passage round the hit, never the board's words whole) |
| `media` repository `Objects` | the media repository port | + `ReferencingWhiteboardTemplates(ctx, mediaID) (bool, error)` for `GetMedia` (`ReadMedia.go:220-222` gains: an object a living template holds is read by any member of the workspace) |
| `realtime.Place` | `core/application/service/realtime/Documents.go:45-61` | `Product module.Key`, `HubID shared.ID` — main's, which the whiteboard's `Locator.Locate` fills with `module.Whiteboard` |
| `realtime.ModulesInUse` | `core/application/service/realtime/Documents.go:63-66` (main's) | `RequireOption(ctx, actor, hubID, collectionID, ref) error` — `setting.Modules.RequireOption` implements it; `Documents.productOn` asks it |
| `media.IngestedFile` | `core/application/service/media/IngestMedia.go:81-87` (a service input, not a port) | + `ID shared.ID` (zero mints one), + `UploadedBy shared.ID` (zero records none, as today) |

### 5.6 The live document's door asks the module switch (A-9, S-17)

Main built the same check for its products (merged 2026-12-08), and this branch takes main's:
the whiteboard's `Locator.Locate` answers `Place{…, Product: module.Whiteboard, HubID: board.HubID}`;
a page's locator answers no product for a note, the base's, and `module.Posts` for a post.
`Documents.productOn` asks `Modules.RequireOption` at `place.HubID` in `Open`, in `Since` and before
every write, before the reader is asked. It answers `module.off` with param `module` when the product
is off; a nil `Modules` refuses every document of a product. So:

| When | The client is told |
|---|---|
| At the opening, module off | HTTP 403, problem `module.off` (`module`: `WHITEBOARD`), before the upgrade (`Handler.go:142-150` answers an error before the upgrade as a problem) |
| While connected, the module switched off | the next catch-up (every wake, at most every 5 s for a workspace change, `Handler.go:39-41`) closes **4403**, reason `module.off` (`Handler.go:563-564`) |

Cost: one settings read per opening, catch-up and write of a document of a product.

### 5.7 One saver (A-4) has no server part

The saver is chosen among the clients by their awareness (`specification-client.md` §3.5). The
server keeps accepting a save from any writer, as today; clients of today still save each, until
they reload. Nothing is added server-side.

### 5.8 Doors: the parity after the build

| Capability | Web app | REST | MCP | `hubctl` | Automation |
|---|---|---|---|---|---|
| Every member of §2 (rotation, lines, fill, outlines, heads, sides, text size and alignment, Markdown, tables, slide order, page and board cards) | yes | `createWhiteboard`, `updateWhiteboard` | the same tools | `whiteboard create`, `whiteboard set` | `CREATE_WHITEBOARD`, `UPDATE_WHITEBOARD` |
| How full a board is | yes | `readWhiteboard` `scene_bytes`, `file_count`; `/meta/capabilities` | yes | `whiteboard get` | the answer |
| Conversion of a file | yes (*Import…*) | `convertWhiteboardFile` | yes, with `content` (an MCP client cannot upload bytes; a file it holds as text it sends inline) | `whiteboard convert` (generated) and **`whiteboard import <file> --hub <id>`**, hand-written: uploads, converts, makes the board, prints the report (`cmd/hubctl/HandWritten_test.go` names why: a file) | `CONVERT_WHITEBOARD_FILE` with `media_id` |
| A PDF as its pages | yes (pdf.js); *Import…* with a PDF or pictures does not call the conversion, it hands them to the board's own placing (`specification-client.md` §9.1) | no: answered as one FILE card with `pdf_pages_left_out` | no | no | no |
| Several pictures by drop and paste | yes | one `attachWhiteboardMedia` each | yes | `whiteboard place-file` | yes |
| The workspace's templates | yes | the five operations | yes | `whiteboard templates`, `template`, `template-add`, `template-set`, `template-rm` | by name |
| A board from a workspace template | yes | `createWhiteboard` with `template_id` | yes | `whiteboard create --template-id` | yes |
| Search by the words on a board | yes | `POST /search:all` | as search is offered today | as today | as today |
| *Make it a dependency* | yes | `linkEntries` (type `blocks`, source the start card's entry, target the end card's; `core/domain/model/work/Link_test.go:119`: the target waits) | yes | `hubctl` as today | yes |
| Native file, version 2 | yes | `exportWhiteboard` | yes | `whiteboard export` | yes |
| Native package with pictures | yes (client writes the ZIP) | read: `convertWhiteboardFile`; written by clients from `exportWhiteboard` and the files' downloads | no (bytes) | `whiteboard export --package`, hand-written (a file) | no |
| SVG, PNG, PDF, notes as values (CSV), copy as picture | yes | the facts they are made of: `exportWhiteboard` | the same | `whiteboard export` | the same |
| Live drawing, votes, timer, private mode, presenting, *Bring everyone to me* | yes | the live document's socket | no | no | no |

The pictures and the notes as values are renderings of the native export, made on the screen
(§4.5). The notes as values hold each note's words, colour and frame, which the native export
answers to every door. They hold no author: the saved scene stores no author per object
(`packages/whiteboard/src/scene.ts:80-85`, the maker `by` lives in the live document only).

---

## 6. The conversion in detail

### 6.1 Where the code stands (rule 1)

| Part | Package | Holds |
|---|---|---|
| The model of a conversion | `core/domain/model/whiteboard/Conversion.go` | `Format` (the enum of §4.3), `Report`, `ReportRow`, the report codes of §6.3 as constants, the bounds of §6.5, `Tree` and `LayOutTree` (§6.4.9), `Clamp` of positions and sizes, `ShortenText` |
| The port | `core/application/repository/whiteboard/Converter.go` | `type FileConverter interface { Convert(ctx context.Context, source ConvertSource) (Converted, error) }`; `ConvertSource{Content []byte; Format domain.Format /* empty: detect */; ValuesAs; HeadRow bool; Text text.Normalizer}`; `Converted{Format; Title string; Scene domain.Scene; Pictures []Picture; Report domain.Report}`; `Picture{Ref string /* the element id(s) it is for */; Bytes []byte; ClaimedType string; Name string}`. An IMAGE or FILE element whose picture came with the file carries its `Picture.Ref` in `Media` until the application assigns the id |
| The converters | `infrastructure/boardfile/` (new; package comment: "reads foreign whiteboard and outline files into a scene, standard library and `golang.org/x/net/html` only, fetching nothing") | `Converter.go` (detection §6.2 and dispatch), `Bounded.go` (the safe readers of §6.5), `Native.go`, `Package.go`, `Svg.go`, `Excalidraw.go`, `Drawio.go`, `Tldraw.go`, `JsonCanvas.go`, `Markdown.go`, `Opml.go`, `Freemind.go`, `Xmind.go`, `Values.go`, `PlainText.go`, `Picture.go` (data addresses, sniffing), `Colour.go` and the generated `LabelHues.gen.go` (§6.4.0), `Html.go` (labels to Markdown with `golang.org/x/net/html`) |
| The use case | `core/application/service/whiteboard/Convert.go` | §6.6 |

The converters live in `infrastructure` because they shape JSON with struct tags and read the
formats' own structures, which a domain type must not know (`core/AGENTS.md`); this is the
importer's precedent (`infrastructure/importer/`).

### 6.2 Recognising the kind from the content

In order; the first that matches decides. A `format` in the request skips detection and fails as
`convert_file_malformed` if the content is not of it.

| Test on the bytes (after a UTF-8 BOM) | Format |
|---|---|
| ZIP local header `PK\x03\x04`, entry `hubtask-board.json` | `NATIVE_PACKAGE` |
| ZIP with `content.json` | `XMIND`; with `content.xml` only: `convert_format_unsupported` (`XMIND_8`) |
| Other ZIP | `convert_format_unsupported` (`ZIP`) |
| `%PDF-` | `PDF` |
| `http.DetectContentType` of the first 512 bytes is `image/png`, `image/jpeg`, `image/gif`, `image/webp` | `PICTURE` |
| First non-space byte `{`: a JSON object whose top level has `format` = `hubtask.whiteboard` | `NATIVE` |
| … `type` = `excalidraw` | `EXCALIDRAW` |
| … `type` = `excalidraw/clipboard` | `EXCALIDRAW_CLIPBOARD` |
| … `tldrawFileFormatVersion` | `TLDRAW` |
| … `nodes` and `edges` arrays (or `nodes` alone) and no `type` | `JSON_CANVAS` |
| First non-space byte `<`: any `<!DOCTYPE` or `<!ENTITY` (case-insensitive) anywhere | refused `convert_file_unsafe` |
| … root `mxfile` or `mxGraphModel` | `DRAWIO` |
| … root `opml` | `OPML` |
| … root `map` | `FREEMIND` |
| … root `svg` holding `metadata/hubtask-board` in `urn:hubtask:whiteboard` | `NATIVE_SVG` |
| … root `svg` otherwise | `PICTURE` (only from an upload) |
| Valid UTF-8 text: at least two lines, every non-empty line with the same number ≥ 1 of tabs | `TSV` |
| … at least two records of RFC 4180 (`encoding/csv`, `FieldsPerRecord` equal, ≥ 2 fields) | `CSV` |
| … a line starting `#`, `- `, `* `, `+ ` or `<n>. ` | `MARKDOWN` |
| … anything else | `PLAIN_TEXT` |
| Else | `convert_format_unknown` |

### 6.3 The report's codes

`counts` says what was brought in, per kind. The report lists only what was not brought in as it
was. Every code is stable; the client says it in words (rule 8).

| Code | List | Meaning |
|---|---|---|
| `outline_replaced` | approximated | an outline the board lacks became a RECTANGLE |
| `colour_nearest` | approximated | a colour became the nearest label colour (§6.4.0) |
| `font_dropped` | approximated | a font family (a hand-drawn one) is drawn in the board's font |
| `hand_drawn_dropped` | approximated | a sketchy look is drawn clean |
| `fill_style_solid` | approximated | a hatched or patterned fill is drawn solid |
| `opacity_dropped` | approximated | transparency is drawn opaque |
| `stroke_width_nearest` | approximated | a line width became THIN, MEDIUM or THICK |
| `text_size_clamped` | approximated | a text size outside 12–144 became the nearest bound |
| `text_shortened` | approximated | words over 2,000 characters were shortened; `element_ids` name them (W-8: the report is the word) |
| `rich_text_plain` | approximated | formatting beyond §2.4 was written as plain words |
| `route_points_dropped` | approximated | a connector's bends were dropped; it runs by its route |
| `head_replaced` | approximated | an arrowhead the board lacks became ARROW |
| `rotation_dropped` | approximated | a rotation on a kind that does not rotate |
| `group_flattened` | approximated | nested groups became their outermost |
| `line_as_stroke` | approximated | a line of several points became a freehand stroke |
| `stroke_split` | approximated | a stroke of more than 1,000 points became several |
| `pressure_dropped` | approximated | a pen's pressure is drawn at one width |
| `crop_dropped` | approximated | a picture's crop is dropped; the whole picture is drawn |
| `position_moved` | approximated | positions were moved to lie within the board's bounds |
| `size_clamped` | approximated | a size over 100,000 became 100,000 |
| `container_as_frame` | approximated | a container or swimlane became a frame |
| `page_as_frame` | approximated | each page of a multi-page file became a frame, side by side |
| `layer_flattened` | approximated | layers became one |
| `layout_redone` | approximated | an outline's own positions or sides were laid out anew to the right |
| `depth_flattened` | approximated | outline levels below 32 were attached at level 32 |
| `picture_held_for_scan` | approximated | a picture waits for the installation's scanner; it draws as its place until cleared |
| `file_not_carried` | approximated | a native file's picture is not one the caller may place here; it draws as its place |
| `embed_left_out` | left out | an embedded page, frame or video |
| `remote_picture_left_out` | left out | a picture the file names by an address; nothing is fetched |
| `vault_file_left_out` | left out | a file a JSON Canvas names in its vault, not in the upload |
| `picture_unreadable` | left out | an embedded picture that is not a PNG, JPEG, GIF, WebP or SVG by its bytes |
| `picture_infected` | left out | an embedded picture the scanner refused |
| `file_damaged` | left out | a package's file whose bytes do not match its name |
| `package_entry_left_out` | left out | an entry of a package that is not the board or one of its files |
| `link_on_object_left_out` | left out | a link set on a shape or note (the board's objects carry none) |
| `icon_left_out` | left out | an outline node's icons or markers |
| `node_note_left_out` | left out | an outline node's notes |
| `unknown_element_left_out` | left out | an object of a kind the converter does not know; `sources` names the kinds |
| `data_left_out` | left out | custom attributes and tags of a diagram's objects |
| `pdf_pages_left_out` | left out | a PDF converted by the server is its card; its pages are drawn by the screen |

### 6.4 The mappings

Units: every format here measures in screen pixels, taken 1:1 as board units. Coordinates are
absolute after each format's own nesting is resolved; the result is moved so its top left lies at
`at` (default 0, 0). Element ids: the source's id when it matches `^[A-Za-z0-9_-]{1,64}$` and is
unique, else `cv` and a counter. Group ids alike. Drawing order: the source's (array order; a
fractional `index` where Excalidraw writes one), frames as the client orders them
(`specification-client.md` §3.3).

**As J1 built it** (`decisions.md` D-06). Every reader below stores a file's words through §2.4's
escape row (`reading.plainWords`): Excalidraw's texts, labels and frame names; draw.io's labels
without `html=1` and its page names; tldraw's plain texts and frame names; JSON Canvas's group and
edge labels; OPML's, FreeMind's and XMind's node words and XMind's sheet titles; values and plain
text. The HTML of draw.io, OPML and FreeMind and tldraw's rich text escape each run of words before
writing their marks around it. Markdown lists, the native file and JSON Canvas text nodes keep
their marks. The escapes count toward a text's 2,000 characters.

#### 6.4.0 Colours to the ten label colours

Rule 15 keeps colour values out of Go source, and `LabelTokens.go` carries names only. The tokens
build (`make tokens`, `Makefile:283-291`) gains one generated, committed output:
`infrastructure/boardfile/LabelHues.gen.go`, each label token's hue in OKLCH degrees, taken from
`semantic.light.label.<name>.fg` of `packages/design-system/tokens/tokens.json`, and CI's
tokens-drift check covers it as it covers `LabelTokens.go`. The rule:

1. A named colour of the format (tldraw's, JSON Canvas's presets) maps by the table of its format.
2. A hex colour (`#rgb`, `#rrggbb`, `#rrggbbaa`) is converted to OKLCH. Chroma below 0.04 is a
   grey: for a fill or a note's paper `color_token` null (paper; white and near-white included),
   for a line, ink or words null (the ink); this is exact, not reported.
3. Otherwise the token whose hue is nearest by circular distance; a tie goes to the first in
   `LabelTokens` order (`core/domain/model/shared/LabelTokens.go`). Reported `colour_nearest`.
4. `transparent`, `none` or an alpha of 0 as a fill: `fill` NONE.

#### 6.4.1 The native file, version 1 and 2, and its package

| Source | Becomes |
|---|---|
| `elements` | the same objects, each member as it is; then `CheckScene` |
| version 1 | every version-2 member absent |
| an IMAGE or FILE `media_id` (plain file) | kept when the caller may place it on a board (own, held by a board the caller may read, held by a template); else kept and reported `file_not_carried` |
| a package's `files[]` with its entry | the bytes become a new upload of the caller's (§6.7); every element naming the old `media_id` names the new one |
| `title` | `title` of the answer |

#### 6.4.2 Hubtask's own SVG

The base64 of `hubtask-board` is read as the native document (6.4.1); each IMAGE takes its picture
from the `<image data-hubtask-id>` of its id, a `data:` address read by §6.5's rule. A picture
without one is `file_not_carried`.

#### 6.4.3 Excalidraw (`.excalidraw`, `excalidraw/clipboard`)

| Source | Becomes |
|---|---|
| `rectangle` (`roundness` null / set) | SHAPE `RECTANGLE` / `ROUNDED` |
| `ellipse`, `diamond` | SHAPE `ELLIPSE`, `DIAMOND` |
| `stickynote` | STICKY |
| `text` with `containerId` of a shape | that shape's `text`; `fontSize` → `text_size`; `textAlign` left/center/right → `text_align` |
| `text` with `containerId` of an arrow | that connector's `text` |
| `text` free | TEXT; `fontFamily` → `font_dropped` |
| `arrow` | CONNECTOR: `startBinding.elementId` / `endBinding.elementId` → `from` / `to` when it maps to a non-connector (older files' `focus`/`gap` bindings read the same `elementId`); an unbound end is free at `x + points[0]` / `x + points[last]`; `elbowed` → `ELBOW`, `roundness` set → `CURVED`, else `STRAIGHT`; more than two points → `route_points_dropped` |
| arrowheads `arrow`; `triangle`, `triangle_outline`; `circle`, `circle_outline`, `dot`; `diamond`, `diamond_outline`; `bar`; null | `ARROW`; `TRIANGLE`; `CIRCLE`; `DIAMOND`; `BAR`; `NONE`. Any other (`cardinality_*`, `crowfoot_*`) → `ARROW`, `head_replaced` |
| `line` of two points | CONNECTOR with two free ends, heads `NONE` |
| `line` of more points, or `polygon: true` | STROKE (`line_as_stroke`) |
| `freedraw` | STROKE, `pen` PEN, points made relative to their box; `pressures` → `pressure_dropped`; > 1,000 points → several strokes (`stroke_split`) |
| `image` with `fileId` | IMAGE; `files[fileId].dataURL` is the picture; missing → `picture_unreadable`; a `crop` is dropped and the whole picture drawn (`crop_dropped`) |
| `frame`, `magicframe` | FRAME, `name` → `text` |
| `embeddable`, `iframe` | LINK when `link` is http(s), else `embed_left_out` |
| `selection`, unknown types | `unknown_element_left_out` |
| `isDeleted: true` | skipped (it is not on the source board) |
| `angle` (radians) | `rotation` in degrees, normalised to [0, 360) for STICKY, SHAPE, TEXT, IMAGE; else `rotation_dropped` |
| `strokeColor` | SHAPE `stroke_token`; CONNECTOR, STROKE, TEXT `color_token` (§6.4.0) |
| `backgroundColor` | `color_token`; `transparent` → `fill` NONE |
| `fillStyle` other than `solid` | `fill_style_solid` |
| `strokeWidth` 1 / 2 / ≥ 4 | `THIN` / `MEDIUM` / `THICK`; any other → nearest, `stroke_width_nearest` |
| `strokeStyle` | `stroke_style` |
| `roughness` > 0 | `hand_drawn_dropped` |
| `opacity` < 100 | `opacity_dropped` |
| `groupIds` | the last (outermost) → `group`; more than one → `group_flattened` |
| `link` on another type | `link_on_object_left_out` |
| `locked` | `locked` |

#### 6.4.4 draw.io (`.drawio`, `.xml`, compressed or not)

Each `<diagram>` holds an `mxGraphModel` either as a child or as text: base64 → raw inflate
(`compress/flate`) → `url.PathUnescape` → XML. More than one diagram: each becomes a FRAME named by
`diagram@name`, side by side with a gap of 200 (`page_as_frame`). A cell's geometry is relative to
its parent cell when the parent is a vertex; it is made absolute. Cells whose parent is the root
(`0`) other than the first layer are layers: flattened (`layer_flattened`).

| Source (style `key=value;`, first bare token as the shape) | Becomes |
|---|---|
| vertex `text` or `shape=text` | TEXT |
| `swimlane`, `container=1` | FRAME, label → `text` (`container_as_frame`) |
| `group` | its children share a `group` |
| `ellipse`, `shape=ellipse` | SHAPE `ELLIPSE` |
| `rhombus` | `DIAMOND` |
| `triangle` | `TRIANGLE` |
| `shape=parallelogram` | `PARALLELOGRAM` |
| `shape=hexagon` | `HEXAGON` |
| `shape=cylinder`, `shape=cylinder3` | `CYLINDER` |
| `shape=document` | `DOCUMENT` |
| `shape=process` | `SUBPROCESS` |
| `shape=trapezoid` | `TRAPEZOID` |
| `shape=cloud` | `CLOUD` |
| `shape=singleArrow` | `ARROW_RIGHT` |
| `shape=callout` | `SPEECH_BUBBLE` |
| `shape=cross` | `CROSS` |
| `shape=mxgraph.basic.star` | `STAR` |
| `shape=mxgraph.flowchart.terminator`, or `rounded=1` with `arcSize=50` | `PILL` |
| `rounded=1` | `ROUNDED` |
| none of these, a plain vertex | `RECTANGLE` |
| any other `shape=` (stencils `mxgraph.*`) | `RECTANGLE`, `outline_replaced`, `sources` the stencil names |
| `shape=image` with `image=data:…` | IMAGE (the picture by §6.5) |
| `shape=image` with an address | `remote_picture_left_out` |
| edge with `source` / `target` vertices | CONNECTOR `from` / `to`; an end at an edge or nothing is free at `mxPoint as=sourcePoint` / `targetPoint` |
| `edgeStyle=orthogonalEdgeStyle`, `elbowEdgeStyle` (or any `edgeStyle` with `elbow`) | `ELBOW` |
| `curved=1` | `CURVED` |
| `<Array as="points">` | `route_points_dropped` |
| `startArrow` / `endArrow`: `none`; `classic`, `classicThin`, `open`, `openThin`; `block`, `blockThin`; `oval`; `diamond`, `diamondThin`; `dash`, `box`; absent end (draw.io's default `classic`), absent start | `NONE`; `ARROW`; `TRIANGLE`; `CIRCLE`; `DIAMOND`; `BAR`; `ARROW`, `NONE`. Any other → `ARROW`, `head_replaced` |
| edge `value`, or a child vertex whose style holds `edgeLabel` | connector `text` |
| `value` with `html=1` | Markdown by `Html.go`: `b`/`strong` → `**`, `i`/`em` → `*`, `s`/`strike` → `~~`, `a href` http(s) → link, `br`/`div`/`p` → line break, other tags dropped (`rich_text_plain` when any was); entities decoded |
| `rotation` | `rotation` (degrees) on rotating kinds, else `rotation_dropped` |
| `dashed=1` (`dashPattern` `1 1` or `1 2` → `DOTTED`) | `stroke_style` |
| `strokeWidth` | 1 → THIN, 2 → MEDIUM, ≥ 3 → THICK (`stroke_width_nearest` unless 1 or 2) |
| `fillColor`, `strokeColor`, `fontColor` | §6.4.0; `fillColor=none` → `fill` NONE |
| `fontSize` | `text_size`, clamped (`text_size_clamped`) |
| `align` | `text_align` |
| `opacity` < 100 | `opacity_dropped` |
| `<object>`, `<UserObject>` | the cell inside, its `label` the value; other attributes and `tags` → `data_left_out` |

#### 6.4.5 tldraw (`.tldr`)

Records with `typeName: "shape"`; a shape's `x`, `y` are relative to its `parentId` (a page, a
frame or a group) and are made absolute; `rotation` is radians. Records of `typeName: "page"`: more
than one page → one FRAME per page, side by side (`page_as_frame`). `tldrawFileFormatVersion` newer
than 1 is read as 1; a record that does not read is `unknown_element_left_out`.

| Source | Becomes |
|---|---|
| `geo` `rectangle`, `ellipse`, `triangle`, `diamond`, `pentagon`, `hexagon`, `octagon`, `star`, `cloud`, `trapezoid`, `arrow-right`, `arrow-left` | the outline of that name (`ARROW_RIGHT`, `ARROW_LEFT`) |
| `geo` `rhombus`, `rhombus-2` | `PARALLELOGRAM` |
| `geo` `oval` | `PILL` |
| `geo` `x-box`, `check-box`, `heart`, `arrow-up`, `arrow-down` | `RECTANGLE`, `outline_replaced` |
| `note` | STICKY |
| `text` | TEXT |
| `frame` | FRAME, `props.name` |
| `group` | its children share a `group` |
| `draw` / `highlight` | STROKE `PEN` / `HIGHLIGHTER`; segments' points joined; an encoding that does not read → `unknown_element_left_out` (`sources`: `draw`) |
| `line` | STROKE (`line_as_stroke`) |
| `image` | IMAGE; the asset's `src` a `data:` address (§6.5), an address → `remote_picture_left_out` |
| `bookmark`, `embed` with an http(s) `url` | LINK with the `url` |
| `embed` without one | `embed_left_out` |
| `video` | `embed_left_out` |
| `arrow` with its bindings (`typeName: "binding"`, `type: "arrow"`, `props.terminal` start/end) | CONNECTOR `from` / `to`; unbound ends free at `props.start` / `props.end`; `kind: "elbow"` → `ELBOW`, a `bend` ≠ 0 → `CURVED` |
| arrowheads `none`, `arrow`, `triangle`, `dot`, `diamond`, `bar`; `pipe`, `square`, `inverted` | `NONE`, `ARROW`, `TRIANGLE`, `CIRCLE`, `DIAMOND`, `BAR`; `BAR`, `BAR`, `ARROW` with `head_replaced` |
| `richText` (or an older `text` string) | Markdown: marks bold, italic, strike, link kept; paragraphs → lines; bullet and ordered lists → `- ` / `<n>. `, a deeper level as one level (§2.4: only the indentation is lost, not reported); anything else its text (`rich_text_plain`) |
| colour names `black`, `grey`, `light-violet`, `violet`, `blue`, `light-blue`, `yellow`, `orange`, `green`, `light-green`, `light-red`, `red`, `white` | null, `slate`, `violet`, `violet`, `blue`, `teal`, `amber`, `orange`, `green`, `lime`, `red`, `red`, null |
| `fill` `none` / `semi`, `solid`, `pattern` | `fill` NONE / SOLID (`pattern` → `fill_style_solid`) |
| `dash` `draw`, `solid`, `dashed`, `dotted` | `SOLID` (`draw` → `hand_drawn_dropped`), `SOLID`, `DASHED`, `DOTTED` |
| `size` `s`, `m`, `l`, `xl` | `text_size` 12, 14, 18, 24; `stroke_width` THIN, MEDIUM, THICK, THICK |
| `isLocked` | `locked` |

#### 6.4.6 JSON Canvas (`.canvas`)

| Source | Becomes |
|---|---|
| node `text` | STICKY, its Markdown as `text` |
| node `link` | LINK, `url` |
| node `group` | FRAME, `label` → `text`; a background picture → `remote_picture_left_out` |
| node `file` | `vault_file_left_out` |
| edge | CONNECTOR `from` / `to` = `fromNode` / `toNode`; `fromSide` / `toSide` → `from_side` / `to_side` (upper case); `fromEnd` (default `none`) / `toEnd` (default `arrow`) → `start` / `end`; `label` → `text` |
| `color` preset `1`–`6` | `red`, `orange`, `amber`, `green`, `teal`, `violet`; a hex by §6.4.0 |
| array order | drawing order |

#### 6.4.7 Outlines: Markdown, OPML, FreeMind, XMind

Each source is read into a `domain.Tree` (a node: words, children) and laid out by
`LayOutTree` (6.4.9). A node is a SHAPE `ROUNDED`; the root's `text_size` is 18, the rest 14; each
child is joined to its parent by a CONNECTOR `from` parent `to` child, `from_side` RIGHT, `to_side`
LEFT, `route` CURVED, `end` NONE. Several roots stand one below the other, 80 apart.

| Source | Nodes | Left out or approximated |
|---|---|---|
| Markdown | a heading `#`…`######` opens a level; list items (`- `, `* `, `+ `, `<n>. `) nest by indentation (2 spaces or one tab a level); text lines under an item join its words | — |
| OPML | `outline@text`, nested `outline`s; HTML in `text` → plain (`rich_text_plain`) | other attributes → `data_left_out` |
| FreeMind / Freeplane `.mm` | `node@TEXT`, or `richcontent TYPE="NODE"` as Markdown by `Html.go`; nested `node`s; `arrowlink@DESTINATION` → an extra CONNECTOR, `stroke_style` DASHED, `end` ARROW; `node@COLOR`/`BACKGROUND_COLOR` → §6.4.0 | `richcontent TYPE="NOTE"` → `node_note_left_out`; `icon` → `icon_left_out`; `POSITION=left` → `layout_redone` |
| XMind (`content.json`) | each sheet's `rootTopic`; `title`; `children.attached[]`; `children.detached[]` as roots of their own; more than one sheet → one FRAME per sheet named by its `title`, one below the other (`page_as_frame`); `relationships` → extra CONNECTORs as FreeMind's arrows | `notes` → `node_note_left_out`; `markers`, `labels` → `icon_left_out` |

#### 6.4.8 Values and text

| Source | `values_as` | Becomes |
|---|---|---|
| CSV (RFC 4180, `encoding/csv`, `LazyQuotes` off), TSV (tab-separated, no quoting), a spreadsheet's clipboard (TSV text) | `TABLE` (default) | one TABLE, `rows` × `cols` of the values, `head` = `head_row`, column width 160, `width` 160 × `cols`, `height` 40 × `rows`; past 100 × 20 refused `convert_table_too_large` |
| | `NOTE_PER_ROW` | one STICKY per row (the head row skipped where `head_row`), its non-empty cells as lines; a grid of 10 columns, 180 apart, rows 180 apart |
| | `NOTE_PER_CELL` | one STICKY per non-empty cell (head row skipped where `head_row`) at its row and column, 180 apart |
| Plain text | — | one STICKY per non-empty line, a grid of 10 columns, 180 apart |

A cell or line over 2,000 characters is shortened at the last space within the last 100 characters
before the bound, or at the bound (`text_shortened`).

#### 6.4.9 The tree is laid out on the server

So that a door without a screen gets a laid-out board (P-08). `LayOutTree`, in the domain, pure:

1. A node's box is 220 wide; its height is `56 + 20 × (⌈runes / 22⌉ − 1)`, at least 56, at most
   1,000 — an estimate the client corrects, since only the client measures words
   (`specification-client.md` §5.6 runs *Tidy as tree* after putting a tree in).
2. Depth d stands at `x = d × 300`.
3. Leaves are stacked in reading order: each leaf's top is the previous leaf's bottom plus 24.
4. A parent's centre is the middle of its first and last child's centres; a parent taller than its
   children's span pushes the next sibling down by the difference.
5. Depth beyond 32 is attached at 32 (`depth_flattened`).

Linear in the nodes; at most 2,500 nodes (5,000 objects with their connectors).

#### 6.4.10 Pictures and PDF

| Source | Becomes |
|---|---|
| A PNG, JPEG, GIF or WebP upload | one IMAGE of that upload (no copy); width and height from `image.DecodeConfig` (`image/png`, `image/jpeg`, `image/gif`), scaled to at most 800 on the longer side; WebP and SVG take 320 × 200 and the client keeps the picture's proportions when it draws (`specification-client.md` §8) |
| Another SVG upload | the same, as a picture (it is never made editable) |
| A PDF upload | one FILE of that upload, `pdf_pages_left_out` |

These rows serve the doors without a screen. The web app's import dialog does not call the
conversion for a picture or a PDF: it hands the files to the board's own placing, which puts
pictures in their proportions and draws a PDF's pages in the browser (`specification-client.md`
§8.2, §8.4, §9.1).

### 6.5 Bounds and hostile input

| Bound | Value | Answer |
|---|---|---|
| An uploaded file | `HUBTASK_MAX_UPLOAD_BYTES` (64 MiB default, `EnvConfig.go:164`); read through `io.LimitReader(…, limit + 1)` | `convert_file_too_large` |
| Inline `content` | 524,288 bytes (contract) | schema refusal |
| ZIP entries | ≤ 1,000 listed; only named entries opened; each opened through `io.LimitReader` — the declared size is never trusted (`docs/architecture/backup-restore.md` §9) | `convert_too_large` |
| ZIP yield | a package's `hubtask-board.json` ≤ 16 MiB, each file ≤ the upload limit, the whole ≤ 128 MiB; XMind's `content.json` ≤ 16 MiB | `convert_too_large` |
| draw.io inflate | each diagram ≤ 16 MiB yielded, all ≤ 32 MiB | `convert_too_large` |
| `data:` pictures | decoded through a bounded `base64` reader, each ≤ the upload limit, all ≤ 128 MiB; the type by sniffing the bytes, never by the address's claim; PNG, JPEG, GIF, WebP, or SVG (an XML whose root is `svg`), else `picture_unreadable` | per picture |
| JSON depth | ≤ 64, checked by a `json.Decoder` token walk before unmarshalling | `convert_too_deep` |
| XML | `DOCTYPE`/`ENTITY` refused before parsing; `xml.Decoder` with `Strict` and no `Entity` map; depth ≤ 64; ≤ 200,000 elements | `convert_file_unsafe`, `convert_too_deep`, `convert_too_large` |
| Objects | ≤ 5,000, and ≤ the target board's room (`5000 − element_count`) | `convert_too_many_elements` with `found` and `room` |
| Pictures and files | ≤ 500, and ≤ the target's room (`500 − file_count`) | `convert_too_many_files` |
| Outline nodes | ≤ 2,500 | `convert_too_many_elements` |
| Coordinates | moved by `at`; then each position clamped to ±1,000,000 (`position_moved`), each size to 100,000 (`size_clamped`); NaN and infinities taken as 0 | reported |
| Words | NUL removed; CR LF → LF; over 2,000 characters shortened and reported; NFC by `CheckScene` | reported |
| Time | the use case's `context.WithTimeout(ctx, 25 s)`; each converter checks `ctx.Err()` every 1,000 objects or tokens | `convert_timeout` |
| Conversions at once | 1 per process (a semaphore in the use case); a second waits up to 5 s | `convert_busy`, `Retry-After: 5` |
| Fetching | none: a converter receives no client and no address is followed (NG-phone-home, rule 6) | `remote_picture_left_out` |
| Memory | the source once, its yield once, the pictures once: at most about 3 × 128 MiB = 384 MiB in the worst package, held for at most 25 s, one at a time. The Compose file sets no memory limit; its commented example is `mem_limit: 1g` (`deploy/docker/compose.yaml:136-141`). Against that example two at once, 768 MiB, would leave the rest of the server too little, which is why one runs at a time | — |

The semaphore guards input from outside the process (T-17), which the style rule excepts from "no
defence against a problem nobody has shown" (`AGENTS.md`, Style).

### 6.6 The use case, in order

1. `RequireScope(items:write)`; authorise WRITE_ITEMS at `hub_id` (`authorizeWrite`).
2. Take a slot (§6.5); derive the 25-second context.
3. `WithinReadOnly`: the hub (`Studio.hub`); with `whiteboard_id`, the board (`find`, of this hub,
   else `whiteboards.not_found`), its `element_count` and `CountMedia`; with `media_id`, the media
   object: the caller's own, READY, not deleted, else `convert_file_not_found`.
4. Outside any transaction: read the bytes from the store (`storage.ObjectStore.Get`, bounded), or
   take `content`.
5. `FileConverter.Convert`. For `PICTURE` and `PDF` the element names the source upload itself.
6. Bounds of objects and files against the room; move by `at`; clamp.
7. Mint an id per picture (`IDs.NewID()`); write it into its elements; `CheckScene`; the
   `SceneSizer` bound. A failure here after a successful conversion is a converter's defect
   (`ErrInternal`), and its tests are the guard.
8. Unless `dry_run`: store the pictures through `IngestMedia.Execute` with `ID`, `UploadedBy` =
   the caller, `ClaimedType` the sniffed type, at most four at once (`concurrency.SafeGo`, rule 5).
   A picture that does not store is taken out of the result with its elements' `media_id` and
   reported (`picture_infected`, `picture_unreadable`); one held for the scanner stays,
   `picture_held_for_scan`.
9. One `Within`: with `whiteboard_id` (and not `dry_run`), lock the board (`FindForUpdate`),
   recount its files, place every stored READY picture (`AttachMedia`; beyond 500
   `whiteboards.media_full`); write the audit entry `whiteboard.converted` (§8.3). Both writes are
   in the transaction — the lesson of #1920.
10. Answer.

The source upload is not deleted: it is an unreferenced upload, and the reconciliation reclaims it
(§6.7); where the source *is* the picture (`PICTURE`, `PDF`), placing it keeps it.

### 6.7 What becomes of pictures nobody uses

A stored picture is an upload of the caller's own, READY, referenced by nothing until a save or a
placement places it. The media reconciliation (`core/application/service/media/ReconcileMedia.go:26-168`)
stamps it unreferenced at its next pass, marks it after `HUBTASK_MEDIA_UNREFERENCED_GRACE` (1 h)
and removes it after `OrphanGrace` (1 h) (`ReconcileMedia.go:244-267`); passes run every 6 h
(`HUBTASK_MEDIA_RECONCILE_INTERVAL`). A conversion whose result is never used therefore leaves
nothing after at most about eight hours. `IngestMedia` seeds the reconciliation for the tenant
(`IngestMedia.go:144-151`). The same holds for the source upload.

### 6.8 Tests per converter

In `infrastructure/boardfile/`, each converter with:

* a table test over hand-written fixtures in `infrastructure/boardfile/testdata/` (written for the
  tests from the formats' published descriptions, `research/import-formats.md`; no file copied
  from another product), asserting the objects' members and the report's rows;
* a fuzz test `Fuzz<Format>` whose seeds are the fixtures, asserting no panic, no allocation past
  the bounds (`testing.AllocsPerRun` is not used; a 256 MiB `debug.SetMemoryLimit` guard), and an
  answer or a refusal of its own codes; the seeds run in every `go test` (as the XLSX reader's,
  UC-IMP-01 check 10);
* the hostile cases: a `DOCTYPE` with an entity, a ZIP declaring a small size and yielding a large
  one, a nested ZIP, a deep JSON, a `data:` address claiming PNG holding HTML, an address to fetch.

The test names are in §10.3.

**As F-1 built it.** The readers are in `infrastructure/boardfile/` as §6.1 lists them, with
`Outline.go` (a tree's objects and the extra connectors of a mind map) beside them; `Html.go`
writes an OPML text's or a FreeMind node's HTML as §2.4's words and is the one F-2 extends. The
diagram formats are read since F-2 (below). A text format named in the request (`MARKDOWN`, `CSV`, `TSV`, `PLAIN_TEXT`) is refused
`convert_file_malformed` when its bytes are not UTF-8, which the fuzz tests found. A colour that is
no hex, `transparent` or `none` is the kind's own and counted `colour_nearest`. The departures from
this section are in `build-plan.md` §10.

**As F-1 built it, the second part.** A FreeMind arrow link starts at the node that holds it,
whether or not that node carries an `ID`. `hubctl whiteboard export --package` (§5.8) is written by
hand in `cmd/hubctl/WhiteboardPackage.go`: the native export, each file read through its record's
download address and kept once under its hash, `hubtask-board.json` stored DEFLATE; it refuses a
package past the capabilities' bounds before any file is read, and without `--package` it is the
generated command. The package's entries (`packageEntries`) and the board an SVG carries
(`carriedBoard`) are composed in `@hubtask/whiteboard`, by the export pane and by the round-trip
test that writes `testdata/client/`. The integration tests of §10.1 for UC-CNV-11 checks 3, 8 and 9
and UC-CNV-03 check 10, and §11.1's `TestAPackageOfFiveHundredPicturesConvertsInTime`, are in
`test/integration/whiteboard_convert_test.go`; REST leaves out an element's member that is null, and
the door test reads the two alike.

**As F-1 built it, the first fix round.** Every JSON reader reads its document value by value
(`infrastructure/boardfile/Json.go`): a member's name is matched exactly, in that one place; a
member the reader does not name, or names a second time, is scanned and never decoded; each list
is counted as it is read and refused the moment it passes its bound: a native document's
`elements` (5,000, counted on to the end for `found`), a stroke's `points` (2,000 numbers), a
table's `cells` (100 rows of 20) and `col_widths` (20), the `files` (500,
`convert_too_many_files`); XMind's sheets and all its topics (2,500) and relationships (5,000), its
markers and labels counted without being decoded. Nesting past 64 is refused as it is read.
Detection reads a JSON document's top level without decoding what it does not judge, matching the
same names, and a text line by line and values field by field, allocating nothing; values keep
only the cells a board can hold and count the rest. An archive's entries are counted where
`archive/zip` will read them before it reads them (the second fix round); a refused entry names the
bound that applies. Words are cleaned in one pass and shortened by byte index on a
character's boundary, and a chain below the deepest level is flattened in linear memory. The
colour rule and the media ceiling of step 8 depart from §6.4.0 and §6.6 (`build-plan.md` §10).
The result is judged (step 7) before anything is stored (step 8). A file a native file names that
the scanner still holds is answered `PENDING_SCAN` and `picture_held_for_scan`, and like a carried
picture held for the scanner it is not placed (step 9). `whiteboards.convert_defect` reads in both
languages. `hubctl` shows a control character in a table cell as an escape; the words are stored as
typed, since the board's save refuses only NUL. In the web app a board reads its pictures' records
four at a time, the ones it draws before the ones it only names and a record read again after
both, and waits a 429's `Retry-After` before asking again; its pictures load four at a time, and
one that fails loads again after a rest that doubles, up to six times, since a picture element
tells nothing of why it failed.

**As F-1 built it, the second fix round.** A JSON document is also held to totals derived from
what a stored scene holds (`MaxSceneBytes`): at most 2,097,152 numbers in its lists, each stored
as at least a digit and a separator, and 1,398,101 table cells, each at least `"",`; past either it
is refused `convert_too_large` while it is read. Values are read by a scanner of the converter's
own, the RFC 4180 `encoding/csv` reads with `LazyQuotes` off, field by field, so that no record is
built (`build-plan.md` §10). An archive's end record and zip64's are found as `archive/zip` finds
them, the directory's headers counted at both places that reader may read them (from the base the
end implies, and from the archive's start) and the larger taken; an end claiming more entries than
the bound is refused, since the reader reserves room for its claim. Every reader is held to a
peak heap of at most four times the bytes it reads and 128 MiB, and an allocation in all of at most
eight times and 256 MiB, ten for a JSON reader in the race build (below)
(`TestEveryReaderStaysWithinItsMemory`, `TestValuesStayWithinTheirMemory`):
at the largest upload, 64 MiB, at most 384 MiB at once, §6.5's figure. The scene left after an
infected or unreadable picture is taken out (§6.6 step 8) needs no second judgement: only IMAGE
and FILE objects go, a connector's end at one is freed, and `CheckScene` relates objects only by a
connector's ends. A picture converted from an upload staged as an import is stored again as an
attachment, and until the media reconciliation reclaims the import (§6.7) the workspace counts
both.
In the web app a board's pictures no longer give up after the first round's six tries, and a
board no longer reads every picture's record as it opens, as the first round's sentences above
say (`apps/webapp/src/lib/whiteboards/media/pictures.ts`). Four pictures load at a time, those
whose objects are in the view before those beside it, re-ordered as the view moves. A picture's
record is read when the picture is given its place, so the address it mints (valid five minutes)
is used while fresh and read once; a file card's record is still read as the board opens. A drawn
picture keeps the address it was drawn from, also when it leaves the stage and comes back, and
holds no place then. A picture element that
fails is read once more through `engine.receive`, in the same place, so its answer can be read:
bytes that arrive are drawn from themselves. A 429 is about the budget every download of the
address shares: no picture loads before the answer's `Retry-After` (1, 2, 4 … seconds to a
minute where it names none); then one picture at a time loads through `engine.receive`, one per
that time, and no picture element is sent; a picture element that fails within a minute of a
refusal is taken for one more, without a second request. Every tenth picture drawn so is followed
by one tried at once, and when that one is drawn too four load as picture elements again. A
picture that is gone (401, 403, 404, 410), bytes that are no picture, an infected or unscannable
file, or a server failing three times in a row draws its place with "Cannot be shown", the last
still tried after each rest; a picture whose record is not read yet draws its place without a
name; one not drawn that leaves the stage and comes back is tried at once. A record still on its way (`PENDING`, `PENDING_SCAN`) is
read again by itself after a pause that grows as a job's polls do (`pollDelay`, 0.5 s to 15 s); a
record refused 429 is asked six times at most, then rests a minute, and after one refusal record
reads go no faster than one per 300 ms until the board is left, so the bearer's budget, which the
app's own reads share, fills again; a record read is kept by its
key and only when it changed; leaving a board gives up its queued reads. What the client cannot
change is the server's budget for downloads: each is anonymous and counts against the address's
bucket (`build-plan.md` §11).

**As F-1 built it, the third fix round.** An XML document is counted before it is decoded, without
allocating, and refused `convert_too_large` past 200,000 elements, past 1,000,000 parts (elements,
attributes, comments, processing instructions and character data sections) or past 1,000
attributes on one element (`withinParts`, `build-plan.md` §10). A run of text stands between two
parts, so it is bounded too. Recognising an SVG and reading the board it carries walk the document
without a tree. OPML and FreeMind keep only the elements, attributes and text their readers read,
adjacent text joined, and an outline past 2,500 nodes is refused before its tree is built. Names
are taken as written: the SVG reader resolves the board's namespace itself, so no namespace map
grows with the document. A label's HTML, an OPML outline's `text` or a FreeMind node's rich
content, is read to its first MiB; past it, its words are reported `text_shortened` and keep no piece of a
tag or an escape cut at the MiB. Rich content
is read back as HTML with only `&` and `<` escaped. The second fix round's sentence on memory now
holds for the XML readers too: `TestEveryXMLReaderStaysWithinItsMemory` reads each hostile shape
whose parts grow with its size with the most parts the bounds let through, and just past the
bounds it is refused with less than 1 MiB allocated; a shape of one value of the whole size is
read at 1.75 and 7 MiB and its growth held to the same multiples, with one byte a byte for what a
measurement varies by. `TestEveryReaderStaysWithinItsMemory` and `TestValuesStayWithinTheirMemory`
read their shapes at 448 KiB and 1.75 MiB in the same way, so that a reader two bytes a byte past a
multiple fails; a shape just past a doubling, or one whose parts are too long for 448 KiB to reach
the count it is refused past, at four times those sizes. Each shape is measured in a test process of its own, with the collector running each time
the heap grows by a tenth, so that what is held is what the reader keeps. In the race build, which
`gate-unit` runs, a JSON reader is allowed 2 bytes a byte more in all and nothing more at once:
what its tokens take more there, measured. At
64 MiB the largest peaks measured are an OPML outline's `text` of HTML (270 MiB at once, 334 MiB in
all), an SVG element's name (256 and 320 MiB) and an SVG carrying a board's text of 64 MiB of
base64 (288 and 320 MiB), refused `convert_too_large` only after the decoder has built the text
as one token. `hubctl`
also escapes, in a table cell, a backslash, every format character (Cf, U+E0001 and the tags
included, written `\U` with eight digits past U+FFFF) and U+2028 and U+2029.
In the web app a picture drawn from bytes read keeps them until the board is left, and bytes of a
type other than PNG, JPEG, GIF, WebP or SVG are the picture that cannot be shown. Every board
drawn, on its stage or embedded in a page, holds the picture queue while it stands; when the last
is left, a record on its way is read no more and a refused read is asked no more.

**As F-2 built it.** The four diagram formats are read by `Excalidraw.go` (a file and its
clipboard), `Drawio.go`, `Tldraw.go` with `RichText.go` (a rich text document to §2.4's words) and
`JsonCanvas.go`; what they share (a line's width, a turn, a text size, strokes split at 1,000
points, frames first in drawing order, pages side by side 200 apart, a connector's end freed where
it names no object) is in `Diagram.go`. Each reads its document through `Json.go` or
`walkXML`, one element or record at a time into a scratch value, and keeps each kind it reads
within a bound of its own, counting on past it: Excalidraw's elements and draw.io's cells at most
twice a board's objects (an object and its label), draw.io's diagrams one for each object, since
each of several is a frame; tldraw's shapes twice a board's objects, its pages one for each, the
arrows its bindings name and its assets twice; JSON Canvas's nodes that make an object and its edges
a board's objects. A file past a bound is refused with the existing codes, so nothing is left out
unreported. A deleted element and a record a conversion does not read are never kept; an Excalidraw
element and a canvas node of a type that makes nothing are reported as they are read and not kept.
Each pair of a line's points costs two of the document's numbers before it is read, whatever it
holds. A draw.io style is read into the keys the reader uses; every other key is passed over. A
draw.io file's documents, the file and each diagram it inflates, take their elements and parts
from one budget. A rich text's nodes write their words into one text of at most 16,000 bytes, in
the order they are read; what stands between a node's children is put in when the node ends, since
its type may come after its content. A rich text's words are shortened to the 2,000 characters a
board keeps as they are read, since a shape is held until the whole file is read.
A picture is counted once, however many images draw it. Positions and sizes are left to `PlaceAt`
(§6.6 step 6); the converter's tests judge a result as the use case does, placed first. `Html.go`
keeps a link to an http or https address as a board's link (§2.4), in an OPML outline's text too:
`\`, `[` and `]` of its label escaped; its address written as the client's writer writes it, `(`
and `)` as `%28` and `%29`, and a last `\`, which would escape the closing `)`, as `%5C`; any other
`\` of it stays, as the client reads it as itself. A link inside a link is its words. Any other address is its words, counted
`rich_text_plain`. The tldraw reader writes a link the same way.

* Excalidraw: a label's font is counted `font_dropped` as a free text's is; a picture's `dataURL`
  that is no `data:` address is `remote_picture_left_out`; a file's `files` past 500 are refused
  `convert_too_many_files`; an arrow bound to an element that made no object, or to an arrow, is
  free at its point; a polygon is a closed stroke; every element is ordered by its `index` where
  each has one. An arrow's, a line's and a freedraw's angle turns their points about the middle of
  their box, as Excalidraw draws them, and is not counted (`build-plan.md` §10). A rounded line of
  more than two points turns about the middle of its points' box too, which can differ slightly
  from the centre Excalidraw turns its curve about.
* draw.io: a style writes a picture's data address without `;base64`, since `;` parts the style;
  its payload is read as base64. `default` and `inherit` as a colour are the kind's own. A file of
  one diagram takes the diagram's name as its title. A vertex inside an edge is that edge's label
  whatever its style. A compressed model is inflated by `compress/flate` and percent-decoded by
  the reader itself (`build-plan.md` §10). A `<diagram>` nested inside an inflated model becomes
  another frame; its compressed text is not inflated, so that frame is empty.
* tldraw: a shape's identifier is kept without its `shape:` prefix. `color` is a geo shape's
  outline and, where it is filled, its fill; `semi` is a fill of paper. A turn about the top left
  is made a turn about the middle; a drawing's and a line's points are turned with the shape, so
  they keep their turn. A text's height, which tldraw does not keep, is estimated as lines × size ×
  1.4, which the client corrects. A shape no page holds stands on the first page. An arrow's older
  `start.boundShapeId` is read as a binding. A member of another kind reads as absent
  (`build-plan.md` §10).
* JSON Canvas: a link whose address a board's link may not carry is `embed_left_out` (§10); an
  edge to a node left out (a file of the vault) is free at that node's middle, which a second reading
  of the nodes finds; presets map by the table and are not counted, a hex colour by §6.4.0. A
  member given twice is read the first time only, as in every JSON reader: a second `nodes` member
  is passed over, its nodes unread and unreported.

Every reader is in `TestEveryReaderStaysWithinItsMemory` or `TestEveryXMLReaderStaysWithinItsMemory`
with the shapes of its format that grew it or one like it: Excalidraw's empty point pairs, deleted
elements, labels and group names; draw.io's cells, styles of distinct keys, diagrams and edge
points; tldraw's shapes, pages, bindings, assets, empty points and rich texts of many, empty, deep
or marked nodes; JSON Canvas's nodes, files an edge names and edges. The compressed draw.io is in
`TestACompressedDrawioStaysWithinItsMemory`, `TestACompressedDrawioIsBoundedByWhatItInflatesTo` and
`TestDrawiosDiagramsShareTheXMLBounds`.
A picture's base64 is decoded into one buffer of the most it can yield. One string of the most a
carried document yields (a picture's data in Excalidraw or tldraw) is held to the bound at that
size alone: the JSON decoder's buffer grows by doubling while it reads one value, measured 86 MiB
at once for 15 MiB, about 5.6 times; at the largest upload, 64 MiB, that is about 360 MiB, within
§6.5's 384. `TestAFileOfFiveThousandObjectsConvertsInFiveSeconds` reads an Excalidraw drawing of
2,500 shapes with their labels and 2,500 arrows between them.

**As J1 built it** (`decisions.md` D-02 to D-06, D-17). `convert_too_large`'s `maximum` is always
bytes; a count past its bound - XML elements, attributes or parts, ZIP or package entries, a
`TLDRAW` file's records - is `convert_too_many_parts` with the count (`ConvertTooManyParts`). The
caller's own upload is answered by its state: held by the scanner `409 convert_file_held`,
infected `media.infected`, too large to scan `media.too_large_to_scan`, any other but READY
`convert_file_not_found`; another person's upload stays not found in any state
(`TestTheCallersOwnUploadIsAnsweredByItsState`). A JSON document that stops reading is judged by
the top-level members read before it stopped, so a cut drawing is refused `convert_file_malformed`
with its format and an honest text stays text (`TestADamagedDrawingIsRefusedAsItsFormat`, the
files of `testdata/damaged/`). An SVG whose root's first child is the `metadata` carrying a board
is decoded to that child's end, the XML bounds held to that part, and the rest only scanned for
`<image data-hubtask-id>` tags of the board's IMAGE ids, comments and sections skipped
(`boardFirst`, `pictureTags` in `Svg.go`; `TestAFullBoardsSvgComesBack`,
`TestAFullBoardsSvgStaysWithinItsMemory`); `DOCTYPE` and `ENTITY` stay refused anywhere in the
file. A LINK's address writes each control, format or separator character outside the host as
`%XX` and is refused with one in its host (`NormalWebAddress`). A colour is a grey only below the
muted label colour's paper chroma (§6.4.0 step 2, `labelOf`). A download with a valid signed link
counts per link, at the anonymous rate, and per workspace, apart from its API budget, not against
the address (refusal levels `capability` and `media`, `security.md` §9; D-01). A drawn board and a
page's embedded board read their files' addresses from the board's list (`listWhiteboardMedia`,
`BoardLists`), a page of 200 at a time, the list refused 429 asked again after its `Retry-After`
up to six times; a record asked while the list is read waits for it, and one the list does not
hold is read by itself; an address of a listed file that no longer opens reads the list again
once the list is a minute old. The import's preview keeps its record reads: its files are placed
on no board yet.

---

## 7. Templates and administration

### 7.1 A workspace's templates

| Rule | Value |
|---|---|
| Who keeps one | whoever holds STRUCTURE at the workspace (owner, administrator, `core/domain/service/Authorization.go:67-75`); nobody else is offered *Save as template* (P-05) |
| Who uses one | every member of the workspace, through any hub where whiteboards are on |
| Where it stands | the workspace; a hub has none of its own |
| How many | at most 200 a workspace (`whiteboards.templates_full`) |
| What it holds | 1–5,000 objects, ≤ 4 MiB, with their pictures and files (placed on it) |
| Name | 1–120 characters, one line, unique among the living templates (case-insensitive) |
| Description | up to 500 characters |
| Cards | kept; each resolves per reader as on any board (P-19) |
| From a board or a frame | `whiteboard_id` (+ `frame`): the board's scene, or `Scene.Within(frame)` (`Scene.go:211-238`), every object with every member, its words included — nothing is stripped; its files are placed on the template from the board's placements |
| From objects | `elements`: every media id must be placeable by the caller (own, on a board they may read, on a template) |
| Offered | first the workspace's, by name, then the shipped ones (client) |
| Making a board from it | `createWhiteboard` with `template_id`, the name sent by the client |
| Putting it on a drawn board | the client reads it and puts its objects under new ids; each file is placed with `attachWhiteboardMedia`, which now accepts an object a template holds |
| Removing | after a confirmation on the screen that names the template (P-04), it is deleted at once, as an entry template is (`ChangeTemplate.go:73-93`): no trash, a journal entry and a tombstone; the board it was made from and the boards made from it keep everything; under a workspace hold it is kept unreadable until the hold ends (`data-retention.md:118-121`). The owner's decision D-11 |

**As D-43 built it** (`decisions.md` D-43, `build-plan.md` §10). The rows "From a board or a
frame" and "From objects" keep every object with every member and its words, except what private
mode covers for the person who saves: another person's covered note, shape or text is left out
with the connectors tied to it (`Scene.Uncovered`), the saver's own go along with their words,
and no object keeps `covered_by`. *Save as template* says how many are left out and saves nothing
where only those would be kept; through the API such a template is refused
`whiteboards.template_empty`.

**As D-42 built it** (`decisions.md` D-42, `build-plan.md` §10). The rows "What it holds", "From
a board or a frame" and "Making a board from it" hold for pictures. Each office file is copied
instead (`CopyFiles`, `Scene.WithMedia`): the template keeps a copy of its own, an upload of the
person who keeps it, and every board made from it gets a copy of its own, an upload of the person
who makes it; the copies count against the workspace's storage. A file a living template holds is
edited by nobody (UC-MED-06 check 2). A file a template holds is read by a member of the
workspace (§8.1), asked as such, not by anyone whose token reads files. The row "Putting it on a
drawn board" holds for pictures too: each office file the template keeps is placed as that
board's own copy, which `attachWhiteboardMedia` answers in `placed_media_id` and the objects put
name.

### 7.2 The shipped templates

Shipped templates are drawn by the client (`packages/whiteboard/src/templates.ts:13-26`), words
through locale keys `app.whiteboards.word_<key>` and names `app.whiteboards.start_<id>` /
`…_hint` (`apps/webapp/src/lib/whiteboards/BoardTemplates.svelte:53-57`). Eight are added; with the
seven of today there are fifteen.

| Id | What it holds | Word keys |
|---|---|---|
| `MIND_MAP` | a central rounded shape (`text_size` 18) with four children joined by curved connectors | `central_topic`, `branch` |
| `SWOT` | four frames in a 2 × 2 grid, each with a note | `strengths`, `weaknesses`, `opportunities`, `threats` |
| `LEAN_CANVAS` | nine frames in the canvas's arrangement | `problem`, `solution`, `key_metrics`, `unique_value`, `unfair_advantage`, `channels`, `customer_segments`, `cost_structure`, `revenue_streams` |
| `IMPACT_EFFORT` | one frame with two axis texts and four quadrant texts | `impact`, `effort`, `quick_wins`, `major_projects`, `fill_ins`, `thankless_tasks` |
| `CUSTOMER_JOURNEY` | a TABLE of five stages × four rows (head row the stages) | `stage_aware`, `stage_consider`, `stage_buy`, `stage_use`, `stage_recommend`, `row_doing`, `row_thinking`, `row_feeling`, `row_chances` |
| `WEEKLY_PLAN` | seven frames, one per day, in a row | `monday` … `sunday` |
| `TEAM_AGREEMENT` | three frames with a note each | `we_value`, `we_agree`, `we_avoid` |
| `ICEBREAKER` | a title text and six empty notes in a ring | `icebreaker_question`, `answer` |

Locale keys `app.whiteboards.start_<id lowercased>`, `…_hint`, `app.whiteboards.template_<id
lowercased>` and the word keys in `locales/` for every supported locale (`make locales`).

### 7.3 The module's page in the administration

No new setting. Every row reads existing code:

| Row | Shows | From |
|---|---|---|
| The switch | on or off at this level, the level that decided, who locked it (P-07), in words; a link to *Administration › Products*, the one place the switch is changed (P-06) | `listModules` (`GET /tenant/modules`, `?hub_id`, `api/openapi.yaml:19820-19845`; `core/application/service/setting/Modules.go:660`, `ListModulesName`); the modules page changes it with `setModule` (`Modules.go:694`) |
| History | the `WHITEBOARD_HISTORY` rule in force, linked to the retention page, its one place (P-06); where the workspace wrote none, the default of 90 days | `listRetentionPolicies` (`api/openapi.yaml:10086-10131`), kind `WHITEBOARD_HISTORY` (`core/domain/model/lifecycle/Catalogue.go:421`), `WhiteboardVersionDays = 90` (`Catalogue.go:423-425`) |
| Templates | the workspace's templates: name, who made it, when; *Remove* for whoever holds STRUCTURE | `listWhiteboardTemplates`, `removeWhiteboardTemplate` (§4.4) |
| Limits | 5,000 objects, 4 MiB of saved objects, 500 files a board; the largest upload, which the operator sets (`HUBTASK_MAX_UPLOAD_BYTES`, 64 MiB by default, `infrastructure/environment/EnvConfig.go:164`) | `/meta/capabilities` `limits` (§4.2), `max_upload_bytes` (`GetCapabilities.go:571`) |

---

## 8. Security, privacy, audit, retention

### 8.1 Authorisation and tenant isolation (rule 2, P-01)

| Capability | Asked | Cross-tenant negative test |
|---|---|---|
| Conversion | WRITE_ITEMS at the hub in the use case; the source must be the caller's own upload, else not found | `TestAConversionReadsNoUploadOfAnotherWorkspace` (an upload id of workspace B named by A answers `convert_file_not_found`) |
| Pictures of a conversion | stored as the caller's own uploads of the caller's tenant (`IngestMedia` takes the tenant from the actor) | `TestAConvertedPictureBelongsToTheCallersWorkspace` |
| Save's placement | only the caller's own READY uploads; the read is RLS-scoped | `TestASaveDoesNotPlaceAnotherWorkspacesUpload` |
| Templates | AnyMember to read; STRUCTURE at the workspace to write | repository: `TestWhiteboardTemplatesStayInTheirWorkspace` (Insert, Find, FindForUpdate, List, Count, Update, SetDeleted, Remove, AttachMedia, Media, Deleted, RemoveDeleted — each from workspace B finds or changes nothing of A) |
| Template media read and placement | any member of *that* workspace | `TestATemplatesPictureIsNotReadFromTheWorkspaceNextDoor` |
| Board files list, placed media | as the board | `TestABoardsFilesListStaysInItsWorkspace` (`Files`, `PlacedMedia`, `FindMediaObjects`) |
| Search words | READ at each hit's hub, after the read (`readableHubs`, as `Found.go:23-45`) | `TestTheWordsOnABoardAreNotFoundFromTheWorkspaceNextDoor` |
| Live document module check | in the application (`Documents.productOn`) | — (no repository) |

### 8.2 Rule 10 and the logs

No converter logs. A failure logs the conversion's format, the counts and the error code, never a
file name, title or word. `IngestMedia` already logs without the file name (`IngestMedia.go:107-111`).

### 8.3 Audit

| Action | Use case | Target | Severity | When | Changes (classification) |
|---|---|---|---|---|---|
| `whiteboard.converted` | ConvertWhiteboardFile | `whiteboard` (the target board, else the hub's id with target type `hub`) | INFO | every time, not on a dry run | `format` (Open), `elements` count (Open), `pictures` count (Open), `approximated` and `left_out` totals (Open), `source` the media id (Open). No file name, no title, no word |
| `whiteboard.media_placed` | UpdateWhiteboard, CreateWhiteboard (§5.4), ConvertWhiteboardFile | `whiteboard` | INFO | every save that placed | `placed` count (Open) |
| `whiteboard_template.created` | CreateWhiteboardTemplate | `whiteboard_template` | INFO | every time | `name` (Sensitive, a fingerprint), `elements` count (Open) |
| `whiteboard_template.changed` | ChangeWhiteboardTemplate | `whiteboard_template` | INFO | every time | `name` (Sensitive), `description` (Sensitive) |
| `whiteboard_template.removed` | RemoveWhiteboardTemplate | `whiteboard_template` | INFO | every time | — |
| `whiteboard_template.read` | List/ReadWhiteboardTemplate | `whiteboard_template` | INFO | when refused | — |

The event matrix (`docs/audit/event-matrix.md:1355-1380`) is regenerated from the descriptors
(`tools/eventmatrix`).

### 8.4 Data catalogue (`docs/privacy/data-catalog.md`)

| Data | Tables | Class | Purpose | Kept | Ends by |
|---|---|---|---|---|---|
| A workspace's whiteboard templates and their files | `whiteboard_template`, `whiteboard_template_media` | `PERSONAL_CONTENT`; `created_by`, `updated_by` `PERSONAL_BASIC` | The whiteboard module (M4) | until removed; under a hold until the hold ends | removal (`DELETE`, journalled, tombstone); `CASCADE` with the workspace; `ANONYMIZE` of the authors on erasure |
| A file read for a conversion and pictures it carried | `media_object` usage `IMPORT` / `ATTACHMENT`, the caller as uploader | `PERSONAL_CONTENT` | bringing a board in | until placed; unplaced at most about 8 hours (§6.7) | the media reconciliation |
| The words on a board | `whiteboard.search_words`, `search_document` | `PERSONAL_CONTENT` (derived) | search | with the board | with the board |

A person's data copy (`core/application/service/privacy/SubjectSource.go:137-140, 222`) gains
`whiteboard_template.created_by/updated_by`; the erasure anonymises them as every actor reference.

### 8.5 Retention and erasure

* Templates: no trash; removed at once with a journal entry and a tombstone, or kept under a hold
  and swept (§5.5), as `template` (`ChangeTemplate.go:73-93`, `RunRetention.go:1306-1347`). It is
  an irrecoverable deletion of a person's work, so it is the owner's decision D-11.
* Uploaded import files and unused pictures: §6.7.
* **#1905 (decided D-6: fixed on this branch).** `MediaUploadedBy` (`db/queries/Privacy.sql:471-505`)
  spared attachments, covers, workspace pictures and a desk's logo, but not a board's, a page's,
  an inventory object's or a template's files, whose rows go with their file by cascade
  (`0242_whiteboard_media.sql:18`, `0272_page_media.sql:18-19`, `0434_cmdb_ci_media.sql:17-18`, and
  §3.1). Stage F1 spares a board's, a page's and an inventory object's files; the template line
  comes with §3.1's table. The query, once whole, makes an erasure remove less:

```sql
-- name: MediaUploadedBy :many
-- The media the person uploaded that nothing points at any more.
SELECT m.id, m.storage_key FROM media_object m
WHERE m.tenant_id = current_tenant_id() AND m.created_by = sqlc.arg('created_by')
  AND NOT EXISTS (SELECT 1 FROM item_attachment a WHERE a.tenant_id = m.tenant_id AND a.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM work_item w WHERE w.tenant_id = m.tenant_id AND w.cover_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM workspace_picture p WHERE p.tenant_id = m.tenant_id AND p.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM container c WHERE c.tenant_id = m.tenant_id AND c.logo_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_media b WHERE b.tenant_id = m.tenant_id AND b.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM page_media g WHERE g.tenant_id = m.tenant_id AND g.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM cmdb_ci_media i WHERE i.tenant_id = m.tenant_id AND i.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_template_media t WHERE t.tenant_id = m.tenant_id AND t.media_id = m.id);
```

  Test: `TestAnErasureKeepsTheFilesABoardAPageAndAnObjectShow` in `test/integration/` — erase a
  person whose picture stands on a board, a page, an inventory object and a template; the
  `media_object` and the four placement rows remain. Built in F1 for the board, the page and the
  inventory object; the template joins it with §3.1's table. A board places only uploads staged as
  attachments (§5.4), so an avatar a scene names is not spared
  (`TestAnErasureRemovesAnAvatarAWhiteboardSaveDidNotPlace`).

### 8.6 Hostile input

§6.5 is the rule set. Stored SVG pictures keep today's delivery: never inline, an attachment from
the sandboxed origin (`docs/architecture/security.md:87`, T-11; `core/domain/model/media/Delivery.go:15-100`).

---

## 9. Use cases

The owner's word on the concept decides these changes (concept §14, D-1). Check numbers continue
each use case's list. Each check names the screen and the persona where it is one.

### 9.1 UC-CNV-01 — Draw on a whiteboard together

Check 11, replaced (the concept: "gains the new keys"; the keys are the one table of
`specification-client.md` §11.4):

> 11. On the board the tools stand in a dock at its foot, grouped move · create · draw ·
> conversation · *Insert*, each showing its key (V, H, N, R, T, L, F, P, M, E, C) in its tooltip;
> a placing tool springs back to select after one object, a double click holds it, the pen stays
> after a stroke, and Esc leads back to select. Ctrl or ⌘ with + and − zoom and with 0 shows 100 %,
> Shift+1 fits the board and Shift+2 the chosen objects; Ctrl or ⌘ with F finds on the board, with
> G groups, with Shift+G ungroups and with Shift+L locks; `]` and `[` bring forward and send
> backward, with Shift to the front and to the back; Alt with the arrows resizes; while a vote
> runs, + and − give and take back a vote on the chosen object; and Shift+F10 opens the chosen
> object's menu; *Help and shortcuts* lists every one.

New checks:

15. Whoever may write the board rotates a note, a shape, a text or a picture, in steps of 15° with
    Shift held and by *Rotate by 90°*; reading the board back answers each `rotation` as drawn.
16. Whoever may write the board gives a shape, a connector, a pen's stroke and a frame a line
    width (thin, medium, thick) and style (solid, dashed, dotted), and a marker's stroke a line
    width, a marker being drawn solid; a shape an outline colour and a fill of a label colour,
    paper or none; and a connector, a stroke and a frame their one colour; reading the board back
    answers each as drawn.
17. The shape tool offers twenty outlines in two groups, basic and flowchart, drawn as outlines;
    a shape's outline is changed in the bar, and reading the board back answers each.
18. Whoever may write the board puts a table of up to 20 columns and 100 rows, writes in its cells,
    moves between them with Tab and the arrows, adds and removes rows and columns and switches the
    head row; a table of 21 columns is refused with `whiteboards.table_shape_invalid`.
19. A note, a shape, a text and a table have a text size, a whole number from 12 to 144, and an
    alignment; their words can be bold, italic, struck through and a link, and lines a bulleted or
    a numbered list of one level; reading the board back answers the size and the words as
    Markdown.
20. Words are never cut: a note, a shape and a text whose words outgrow them grow downwards, and
    every word typed is drawn and exported.
21. On the *Whiteboard* screen, dragging on the empty board draws a selection box that chooses
    every object wholly inside it, and with Ctrl or ⌘ held every object it touches; the board
    moves with the wheel, the held space bar, the middle button and the hand.
22. On a touch screen two fingers move and zoom the board, one finger on the empty board moves it,
    and a cancelled touch leaves no gesture open.
23. Find on the board (Ctrl or ⌘ + F, or its button in the bottom-right island) finds the objects
    whose words hold what is typed — a table's cells, a connector's label, a frame's name and a
    caption included, the comments not — counts them and moves the board to each in turn.
24. From four fifths of a board's limits — 4,000 objects, 3.2 MiB of objects, 400 files — the
    board says in words how full it is; a save past 4 MiB is refused with
    `whiteboards.scene_too_large` and the board says so; a board of 5,000 typical notes or 5,000
    typical strokes saves in one request.
25. Search finds a board by the words on its objects and in its tables' cells, for a reader of its
    hub, with the passage that holds them; a reader who may not read the hub finds nothing.
26. With the module off at a hub, its *Contents*, the *Create* menu and the whiteboards' home offer
    nothing of whiteboards, its boards are refused `module.off`, and their live documents are
    refused alike, at the opening and on the next update of an open one.
27. A save that does not name `scene_version` 2 is refused `whiteboards.scene_version_old` while
    the board's saved objects hold anything of version 2, and they keep every member as the last
    version-2 save wrote them; once nothing of version 2 is left, such a save is accepted again.

*Where it ends* gains: "* The limits are 5,000 objects, 4 MiB of objects and 500 files a board;
past them nothing is cut, the change is refused."

### 9.2 UC-CNV-02 — Turn a sticky note into a task and keep it on the board

New checks:

10. Whoever may write the board puts a page or another board — or one frame of it — as a card,
    and the card shows its title as the reader may see it, or that it is not available.
11. A Hubtask address of an entry, a page or a board pasted on the board becomes its card.
12. *Put entries* puts several chosen entries at once as cards in a grid.
13. Between two entry cards, the connector's menu offers *Make it a dependency* to whoever may
    write the start's entry and read the end's; it links the two entries (`blocks`, the end waiting for the start),
    says so with *Undo*, and the connector stays a line. Where either card is not an entry, or
    the link is refused, nothing is offered or the refusal is shown in words.

*Where it ends*, the third bullet becomes: "* A connector between two cards is a line on the
board; *Make it a dependency* links the entries, and the board draws no dependency of its own."

### 9.3 UC-CNV-03 — Take a whiteboard out again

Check 1, corrected to the version: "…as the native file (`hubtask.whiteboard`, version 2 — version
1 is read as before); making a board from that file gives a board of the same objects."

Check 6, **correction** (the grammar is an image of the address, `packages/editor/src/markdown.ts:9-11`):
"A page that embeds a board as a block (an image of a link to `hubtask:whiteboard/<id>`, on a line
of its own), or one frame of it (`#<frame>`), …" — the rest unchanged.

New checks:

7. The *Whiteboard* screen's SVG, PNG and PDF carry every picture of the board in its own
   encoding; a picture that cannot be read is named in a message, and nothing is replaced silently.
8. The export pane offers the whole board, the chosen frame, the chosen objects or every frame;
   scale 1, 2 or 4; a light, a dark or no background.
9. The *Whiteboard* screen saves a PDF with one page per frame, in the frames' order.
10. The native file with its pictures is saved as one package (`.whiteboard.zip`), and
    `convertWhiteboardFile` in another workspace makes the same board with its pictures from it.
11. An SVG saved by the *Whiteboard* screen is read back by `convertWhiteboardFile` as the board it
    was drawn from.
12. The *Whiteboard* screen saves the notes as values (CSV): each note's words, colour and frame,
    the facts `exportWhiteboard` answers through every door.
13. Every export through the API is recorded in the audit trail, and the native export answers
    whenever the reader may read the board (#1920).

Check 3 stays; check 13 adds what #1920 broke, provable against the database.

*Where it ends*, first bullet becomes: "* A PDF's pages are pictures, not selectable words." The
bullet's "no import of other tools' boards … and no CSV of notes - the following release" is gone
(UC-CNV-11).

### 9.4 UC-CNV-04 — Arrange a whiteboard quickly

New checks:

8. Several chosen objects are aligned (left, centre, right, top, middle, bottom) and distributed
   (across, down); moving one shows equal gaps between three objects.
9. A right click, a long press or Shift+F10 opens the chosen object's menu with every act of its
   bar and of ⋯, each with its key.
10. *Tidy as tree* lays out everything connected to the chosen object to the right, downwards or
    to both sides; on a chosen note or shape, Tab in its editing field puts a connected child and
    Ctrl or ⌘ Enter a connected sibling.
11. A frame dragged by its name or edge carries what lies wholly in it; a frame lies under what it
    holds and keeps the size it was dragged to.
12. A locked object is not moved, changed, cut or deleted, by key or menu, and shows its lock.
13. The templates "Mind map", "SWOT", "Lean canvas", "Impact and effort", "Customer journey",
    "Weekly plan", "Team agreement" and "Icebreaker" put their objects in the reader's language,
    besides the seven of check 5.
14. The template gallery shows the workspace's own templates (UC-CNV-12) before the shipped ones.

*Where it ends*: "tables, mind-map nodes with automatic layout" and "No template a workspace makes
and governs itself" are gone; the first bullet becomes "* No shape libraries, icon sets or diagram
types beyond the twenty outlines - the research's *Should* rows."

### 9.5 UC-CNV-05 — Run a session on a whiteboard

New checks:

6. A vote started with *show at the end* (on by default) shows each person only their own votes
   and how many people voted until it ends, and everyone's at the end.
7. Whoever may write the board switches private mode on: from then each person's new notes show
   their words to that person only and are covered for everyone else, until *Reveal*; the pane
   says the words are in the live board every participant holds.
8. *Present* shows the board without its chrome, frame by frame in the frames' order, stepped with
   the arrows and the space bar, with a counter; Esc ends it, and the pointer leaves a short
   trail everyone sees.
9. *Bring everyone to me* makes every participant's board follow the caller until they move it.
10. The timer plays a short sound when the time is up, which each person can mute.

*Where it ends*, first bullet becomes: "* No visitors by link, reactions or polls - the research's
*Should* and *Later* rows. Private mode is a courtesy of the screen, not a secret."

### 9.6 UC-CNV-06 — Go back to an earlier state

6. A reader of the hub looks at a version on the *Whiteboard* screen — the board drawn read-only as
   it stood, with *Bring this back* for whoever may write and *Back to now* — before anything is
   brought back.

### 9.7 UC-CNV-08 — Put pictures and files on a whiteboard

5. Whoever may draw on a board drops pictures and files on it, pastes them from the clipboard, or
   chooses several at once; each lands where it was dropped, or beside the one before.
6. A picture is placed in its own proportions and keeps them when resized.
7. A PDF is placed as its card or as its pages, each page a picture in a frame of its own, in a row.
8. A save of the board places the files of the saver's own that its objects name, and answers the
   others it names that are not placed (`unplaced_media`).

*Where it ends*, third bullet becomes: "* A picture whose bytes the page may not read back — a
storage of another origin that does not allow it — is named in the export's message."

### 9.8 UC-CNV-09 — Discuss a whiteboard where it is drawn

8. On the *Whiteboard* screen the author of a comment rewrites it in place.

### 9.9 UC-CNV-11 — Bring a board in from a file (new)

```markdown
---
id: UC-CNV-11
title: Bring a board in from a file
context: whiteboard
actors: [PE-member, PE-agent, PE-scripter]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-03, P-08, P-09, P-11, P-18]
state: specified
tasks: []
checked_by: []
---

# Bring a board in from a file

## Goal

A board made elsewhere arrives in Hubtask as objects that can be drawn on further, through every
door, and the person is told what arrived as it was, what was approximated and what was left out.

## Story

Lena's team kept its flowchart in draw.io and its retro notes in a spreadsheet. She chooses
*Import…*, drops the diagram, and sees it drawn small with "2 outlines became rectangles, 4
connectors lost their bends". She makes the board. The notes she pastes as one note per row. Her
colleague's script brings in the team's Excalidraw sketches overnight with `hubctl whiteboard import`.

## How to check

1. Whoever may write a hub chooses *Import…* on *New whiteboard*, on the whiteboards' home or in a
   board's *Insert*, drops or chooses a file, and sees the objects drawn small with their number
   by kind and the report — approximated and left out, each with a count and a sentence — before
   anything is made. Pictures and a PDF chosen there are put as UC-CNV-08 puts them.
2. `convertWhiteboardFile` reads, recognised from the content and not the file's name: the native
   file of version 1 and 2 and its package with pictures, an Excalidraw file and its clipboard, a
   draw.io file compressed or not, a tldraw file, a JSON Canvas, a Markdown list, OPML, FreeMind,
   XMind, CSV, TSV, a spreadsheet's clipboard, plain text, Hubtask's own SVG, a picture and a PDF;
   anything else is refused `whiteboards.convert_format_unknown`.
3. Making a board of the objects, or putting them on an open board as one step *Undo* takes back,
   gives the objects the answer named, with their connectors attached and their pictures drawn.
4. Values become a table, one note per row or one note per cell, as the person chooses; an
   outline becomes a tree of shapes joined by connectors, laid out to the right, through every
   door.
5. A file that makes more than 5,000 objects, or more than the open board has room for, is refused
   with `whiteboards.convert_too_many_elements` and the number it holds; nothing is cut.
6. Words over 2,000 characters are shortened and named in the report; an outline, colour, head or
   font the board lacks is named as approximated; a picture behind an address, an embed or a file
   outside the upload is named as left out; the report never claims what was not brought in.
7. Nothing is fetched from another service while a file is read; an XML file with a `DOCTYPE` is
   refused `whiteboards.convert_file_unsafe`, an archive is bounded by what it yields, and a
   picture is accepted by its bytes alone.
8. Pictures a file carried become uploads of the person who brought it in, placed on the board
   they make or open; pictures of a result that is never used are gone within a day.
9. A conversion through REST, MCP (as text), `hubctl` and a rule's action answers the same objects
   and report for the same file, and every conversion is recorded in the audit trail with its
   format and counts and no word of the file.
10. Somebody who may only read the hub is offered no *Import…* and is refused; another workspace's
    upload is answered as not existing.
11. A file of 5,000 objects is converted in under 5 seconds.

## Where it ends

* No import from another service's API, and no other vendor's closed backup file.
* A PDF arrives as pictures of its pages on the screen, as its card through every other door; its
  words are not made editable, and no board is rebuilt from another tool's PDF.
* Another SVG arrives as a picture; it is not made editable.
* No diagram from text (Mermaid and others); outlines are laid out as trees only.
* Comments, votes and authors of the source are not brought in.
```

### 9.10 UC-CNV-12 — Keep the workspace's templates (new)

```markdown
---
id: UC-CNV-12
title: Keep the workspace's templates
context: whiteboard
actors: [PE-admin, PE-member, PE-agent, PE-scripter]
deployments: [D1, D2, D3, D4, D5, D6, D7]
serves: [P-04, P-05, P-06, P-18]
state: specified
tasks: []
checked_by: []
---

# Keep the workspace's templates

## Goal

A workspace keeps the boards it starts from again and again as its own templates, and everyone
who makes a board finds them first.

## Story

Jonas runs the team's workspace. After a good planning session he saves its board as the template
"Sprint planning", with a line saying what it is for. Next week Mia makes a board from it in her
hub; its frames, notes and logo are there. When the team changes its ritual, Jonas renames it, and
later removes the old one.

## How to check

1. Whoever may change the workspace's shape saves a board or one of its frames as a template from
   the board's menu, with a name and a description; a template's objects and pictures are those of
   the board or frame as it stood.
2. Every member who makes a board finds the workspace's templates before the shipped ones, as
   pictures with their names; a board made from one holds its objects and draws its pictures, in
   any hub where whiteboards are on.
3. Somebody who may not change the workspace's shape is offered no *Save as template*, no rename
   and no *Remove*, and the API refuses them.
4. The module's page in the administration lists the templates with their name, who made it and
   when, and *Remove* for whoever may change the workspace's shape; removing asks first and names
   the template, and boards made from it keep everything.
5. A workspace holds at most 200 templates; the 201st is refused `whiteboards.templates_full`, and
   a second template of a living one's name `whiteboards.template_name_taken`.
6. Templates are listed, read, saved, renamed and removed through REST, MCP, `hubctl` and a rule's
   action alike, and each save, rename and removal is recorded in the audit trail.
7. Another workspace neither lists, reads nor uses a template or its pictures, and the templates
   travel in the workspace's archive and a person's copy of their data.
8. A template removed while a legal hold covers the workspace is no longer offered and is kept
   until the hold ends.

## Where it ends

* A template belongs to the workspace; a hub keeps none of its own, and no template is shared
  between workspaces.
* No approval of templates before they are offered.
* A template is changed by saving a new one; its objects are not edited in place.
```

### 9.11 The two new use cases walked through the deployments and the principles

| | UC-CNV-11 | UC-CNV-12 |
|---|---|---|
| D1 a private person | the owner switches whiteboards on and imports; no outside service, no setting | the owner is the one who may shape the workspace; every feature |
| D2 a family | a child limited to their own hub imports there if they may write it; nothing reaches another hub | children and members see templates, never *Save as template* (P-05); the technical parent keeps them |
| D3 a club | members import into their hubs | the administrators keep them |
| D4 a company | the auditor sees each conversion in the trail without a word of the file (rule 10) | the trail names saves, renames and removals with the name as a fingerprint |
| D5 a provider for consumers | a plan switches the module off: no import is offered (P-07); operators see no content | the same |
| D6 a provider for companies | within the provider's locks | the same |
| D7 an MSP | nothing to configure; no new setting | the same |
| P-03 *Broken when* an action removes data without a way back | a conversion stores, it removes nothing; nothing is cut | removal asks first; boards keep their objects |
| P-04 *Broken when* a destructive action has no confirmation | — | check 4 |
| P-05 *Broken when* a button leads to a refusal the screen could have known | check 10 | check 3 |
| P-06 *Broken when* one question has two screens | — | the module's page is the one place; the board's menu saves, it does not list |
| P-08 *Broken when* a task is only possible through the UI | check 9 (the PDF's pages are the screen's, said in *Where it ends*) | check 6 |
| P-09 *Broken when* a feature needs an outside service | check 7 | — |
| P-11 *Broken when* a limit is met without warning | checks 5, 6 | check 5 |
| P-18 *Broken when* two paths check different things | one conversion for every door; a board is made by `createWhiteboard` as any other | one template table and its use cases for every door |

---

## 10. Tests and gates

### 10.1 Server tests by check

| Check | Kind | Package | Test |
|---|---|---|---|
| UC-CNV-01/15–19 (members) | domain table | `core/domain/model/whiteboard` | `TestCheckSceneKeepsEveryVersionTwoMember`, `TestCheckSceneRefusesEachBadVersionTwoMember` (one row per code of §2.7), `TestCheckSceneClearsWhatAKindDoesNotCarry`, `TestASceneKnowsItsVersion` |
| UC-CNV-01/15–19 | round trip | `infrastructure/postgres` | `TestEveryMemberSurvivesEncodeAndDecode` (every kind of §2.8 through `EncodeScene`/`DecodeScene`) |
| UC-CNV-01/15–19 | integration | `test/integration` | `TestABoardOfEveryKindIsReadAsItWasWritten` |
| UC-CNV-01/18 | service | `core/application/service/whiteboard` | `TestATableOfTwentyOneColumnsIsRefused` through `registry.Invoke` |
| UC-CNV-01/24 | service + REST | `core/application/service/whiteboard`, `presentation/rest` | `TestASceneOverFourMebibytesIsRefused`; `TestAFullBoardSavesInOneRequest` (5,000 typical notes and 5,000 typical strokes through the router, under the 8 MiB bound); `TestTheCapabilitiesNameTheBoardsLimits` |
| UC-CNV-01/25 | integration | `test/integration` | `TestTheWordsOnABoardAreFound` (prefix, table cells, trashed not found), `TestTheWordsOnABoardAreNotFoundFromTheWorkspaceNextDoor` |
| UC-CNV-01/26 | service | `core/application/service/realtime` | `TestAWhiteboardsLiveDocumentIsRefusedWhereWhiteboardsIsOff`, `TestAnOpenBoardStopsOnceWhiteboardsGoesOff`; `presentation/realtime`: `TestAModuleSwitchedOffClosesWith4403` |
| UC-CNV-01/27 | service | `core/application/service/whiteboard` | `TestAVersionOneSaveIsRefusedOnAVersionTwoBoard`, `TestAVersionOneSaveIsAcceptedOnAVersionOneBoard` |
| UC-CNV-02/10 | domain + integration | whiteboard domain, `test/integration` | `TestACardOfAPageOrABoardIsKept`; `TestACardsFrameIsAReferenceWithItsAnchor` (the trigger of §3.2) |
| UC-CNV-02/13 | (client composes `linkEntries`) | `apps/webapp/e2e/whiteboardcards.test.mjs` | "a connector between two entry cards makes a dependency and undoes it" |
| UC-CNV-03/1, 13 (#1920) | **integration against the real audit sink** | `test/integration/whiteboard_export_test.go` | `TestABoardIsExportedAgainstTheDatabase`: the whole board and one frame through `ExportWhiteboard` with `postgres.AuditSink`, the answer version 2 with `files`, one `whiteboard.exported` row each; fails today with `postgres.no_transaction_in_context`. And `presentation/rest`: `TestTheNativeExportAnswersThroughTheRouter` |
| UC-CNV-03/10, 11 | converter + integration | `infrastructure/boardfile`, `test/integration` | `TestAPackageIsReadWithItsPictures`, `TestHubtasksOwnSvgIsReadAsItsBoard`; `TestAPackageMovesABoardToAnotherWorkspace` |
| UC-CNV-08/8 | service + integration | whiteboard service, `test/integration` | `TestASavePlacesTheSaversOwnFiles`, `TestASaveAnswersTheFilesItCouldNotPlace`, `TestASaveDoesNotPlaceAnotherWorkspacesUpload` |
| UC-CNV-11/2 | converter table | `infrastructure/boardfile` | §10.3 |
| UC-CNV-11/3 | integration | `test/integration/whiteboard_convert_test.go` | `TestAConvertedFileMakesABoard` (convert → create → read back equal; pictures placed) |
| UC-CNV-11/4 | domain + converter | whiteboard domain, `infrastructure/boardfile` | `TestATreeIsLaidOutToTheRight`, `TestValuesBecomeATableOrNotes` |
| UC-CNV-11/5 | service | whiteboard service | `TestAConversionPastTheBoardsRoomIsRefusedWithTheNumber` |
| UC-CNV-11/6 | converter | `infrastructure/boardfile` | `TestLongWordsAreShortenedAndReported`, the report rows of every table test |
| UC-CNV-11/7 | converter fuzz + table | `infrastructure/boardfile` | `TestADoctypeIsRefused`, `TestAZipIsBoundedByWhatItYields`, `TestAPictureIsJudgedByItsBytes`, `TestNothingIsFetched` (a converter is given a file naming addresses and no client exists to call) |
| UC-CNV-11/8 | integration | `test/integration` | `TestAConvertedPictureBelongsToTheCallersWorkspace`, `TestAnUnusedConvertedPictureIsReclaimed` (reconciliation with the graces at zero) |
| UC-CNV-11/9 | REST + catalogue | `presentation/rest`, `test/architecture` | `TestAConversionAnswersTheSameThroughEveryDoor`; the parity test (`test/architecture/parity_test.go`); `TestAConversionIsAuditedWithoutWords` against the real sink |
| UC-CNV-11/10 | service | whiteboard service | `TestAReaderMayNotConvert`, `TestAConversionReadsNoUploadOfAnotherWorkspace` |
| UC-CNV-11/11 | benchmark gate | `infrastructure/boardfile` | `TestAFileOfFiveThousandObjectsConvertsInFiveSeconds` (Excalidraw fixture generated in the test; measured up to three times on a shared runner, as `ci-cd.md` §7) |
| UC-CNV-12/1, 2 | service + integration | whiteboard service, `test/integration` | `TestABoardOrAFrameIsKeptAsATemplate`, `TestABoardMadeFromATemplateDrawsItsPictures` |
| UC-CNV-12/3 | service | whiteboard service | `TestOnlyWhoShapesTheWorkspaceKeepsTemplates` |
| UC-CNV-12/5 | integration | `test/integration` | `TestTheTwoHundredFirstTemplateIsRefused` (200 living templates, the next refused), `TestATemplatesNameIsUniqueAmongTheLiving` |
| UC-CNV-12/6 | REST + parity | `presentation/rest`, `test/architecture` | `TestTemplatesAnswerThroughTheRouter`; the parity test; `TestTemplateChangesAreAuditedAgainstTheDatabase` |
| UC-CNV-12/7 | integration | `test/integration` | `TestWhiteboardTemplatesStayInTheirWorkspace`, `TestATemplatesPictureIsNotReadFromTheWorkspaceNextDoor`; the archive tests of §3.5; `TestAPersonsCopyHoldsTheTemplatesTheyMade` |
| UC-CNV-12/8 | integration | `test/integration` | `TestATemplateRemovedUnderAHoldIsKeptUntilTheHoldEnds` |
| A-10 | service | whiteboard service | `TestASaveFromThePreviousReleaseLosesNothing` (a scene projected the way `scene.ts:367-386` projects, saved on a version-2 board, refused; the stored scene unchanged) |

Screen checks (UC-CNV-01/11, 20–23, UC-CNV-02/11, 12, UC-CNV-03/2, 5, 7–9, 12, UC-CNV-04/8–14, UC-CNV-05/6–10,
UC-CNV-06/6, UC-CNV-08/5–7, UC-CNV-09/8, UC-CNV-11/1, UC-CNV-12/2 and 4) are proven by the engine
walks `specification-client.md` §15 names.

### 10.2 #1921: the storage that does not let the page read back

`apps/webapp/e2e/whiteboardexport.test.mjs`, test "a picture the storage does not let the page read
back is named, not dropped": the walk puts a PNG on a board, then answers the picture's download
address through Playwright's `page.route` **without `Access-Control-Allow-Origin`** (the case of an
operator's bucket without Hubtask's rule, L-1), saves SVG, PNG and PDF, and asserts the export
pane names the picture as not included; a second test with the header asserts `<image
href="data:image/png` in the SVG. It reproduces today's silent loss without an object store in the
walk.

### 10.3 The converters' tests

`TestNativeVersionOneAndTwoAreRead`, `TestAPackageIsReadWithItsPictures`, `TestAPackagesDamagedFileIsLeftOut`,
`TestHubtasksOwnSvgIsReadAsItsBoard`, `TestExcalidrawIsRead` (one row per row of §6.4.3),
`TestExcalidrawsClipboardIsRead`, `TestDrawioIsRead` (§6.4.4), `TestACompressedDrawioIsRead`,
`TestDrawiosPagesBecomeFrames`, `TestTldrawIsRead` (§6.4.5), `TestJsonCanvasIsRead` (§6.4.6),
`TestMarkdownListsBecomeTrees`, `TestOpmlIsRead`, `TestFreemindIsRead`, `TestXmindIsRead`,
`TestXmindEightIsUnsupported`, `TestValuesBecomeATableOrNotes`, `TestPlainTextBecomesNotes`,
`TestAPictureBecomesItsImage`, `TestAPdfBecomesItsCard`, `TestTheKindIsRecognisedFromTheContent`
(one row per row of §6.2), `TestColoursBecomeTheNearestLabelColour`; fuzz `FuzzNative`,
`FuzzPackage`, `FuzzExcalidraw`, `FuzzDrawio`, `FuzzTldraw`, `FuzzJsonCanvas`, `FuzzMarkdown`,
`FuzzOpml`, `FuzzFreemind`, `FuzzXmind`, `FuzzValues`, `FuzzSvg`, `FuzzDetect`.

### 10.4 Measurements

| Test | Package | Asserts |
|---|---|---|
| `BenchmarkEncodeScene` + `TestTheStoredSizesOfAFullBoard` | `infrastructure/postgres` | §1.2's numbers from `EncodeScene` itself |
| `TestAFullSceneFitsTheLiveDocument` (stage F1) | `packages/whiteboard/test/` (Yjs) | a 4 MiB scene of §1.2's typical strokes and notes, written into a live document and moved 10,000 times, encodes (`Y.encodeStateAsUpdate`) to under 12 MiB; the rule of §2.6 applies when it does not, and F1's worker applies it |
| `TestTheWordsOfAFullBoardFitTheIndex` (stage F2) | `test/integration` | the rule of §3.3 for the words' bound |
| `TestAFullBoardSavesInTime` | `test/integration` | one `UpdateWhiteboard` of a 4 MiB scene under 500 ms at the 95th of 20, against PostgreSQL |
| `BenchmarkDecodeAFullSave` | `presentation/rest` | an 8 MiB save decoded into the registry's input; reports its allocations (`b.ReportAllocs`), no bound set until a measurement asks for one |
| `TestTheWordsSearchAnswersInTime` | `test/integration` | `SearchWhiteboardWords` over 2,000 boards of 1,000 notes each under 200 ms |

### 10.5 Gates touched

`make generate` (contract, sqlc), `make tokens` (the generated hue table, CI's tokens drift),
`make gate-architecture` (rule 1: `infrastructure/boardfile` imports only the standard library and
`golang.org/x/net/html`; rule 5: the ingest workers through `SafeGo`; package comments),
`make gate-docs` (the use cases, the `uncitedBuiltAtMost` bound in `tools/checkdocs/usecases.go`
must not rise: every new check of a `built` use case is cited by its test), `make gate-pr`.

---

## 11. Budgets

### 11.1 The server's budgets

| Budget | Value | How measured |
|---|---|---|
| A full board saves | one request; the body under 8 MiB; `UpdateWhiteboard` of a 4 MiB scene under 500 ms (95th of 20) | `TestAFullBoardSavesInOneRequest`, `TestAFullBoardSavesInTime` |
| `CheckScene` + `EncodeScene` of 5,000 objects | under 50 ms | `BenchmarkCheckScene`, `BenchmarkEncodeScene` with a budget assertion |
| The save's triggers (words, references) on a 4 MiB scene | under 50 ms of the save | `TestAFullBoardSavesInTime` with and without the triggers' work (the difference) |
| A file of 5,000 objects is converted | under 5 s on the CI runner, inside the 25 s deadline (rule 7) | `TestAFileOfFiveThousandObjectsConvertsInFiveSeconds` |
| A package of 500 pictures of 100 KiB | converted and stored under 20 s on local storage | `TestAPackageOfFiveHundredPicturesConvertsInTime` (`test/integration`) |
| An untrusted file | bounded by what it yields, never by what it declares; no entity expanded; nothing fetched | §6.5 and the fuzz tests |
| Search by words | under 200 ms over 2,000 boards | `TestTheWordsSearchAnswersInTime` |
| The live document's module check | one settings read per opening, catch-up and write (`productOn`) | code review against §5.6; `TestAWhiteboardsLiveDocumentIsRefusedWhereWhiteboardsIsOff` |
| Memory of one conversion | at most about 3 × 128 MiB at the worst package, one at a time per process | the bounds; `TestAZipIsBoundedByWhatItYields` |

"The CI runner" is the shared runner the frame walk measures on, three tries as `ci-cd.md` §7 and
decision #1805 set; no other reference machine is defined in the repository.

### 11.2 The write cost of saving, with one saver

**The cadence** (`specification-client.md` §3.5): the saver waits for a pause whose length grows
with the scene — 1.2 s up to 1 MiB, then evenly up to 10 s at 4 MiB (`1.2 s + 8.8 s × (size −
1 MiB) / 3 MiB`) — and saves at the latest 10 s after the first unsaved change, at every size. So
there is at most one save per pause length, and never a wait longer than 10 s.

**What one save writes.** The scene three times (the row, the version, the change record; §1.1
S-16). The row also holds `search_words` (at most 256 KiB) and `search_document` (under 1 MB,
§3.3): they are written anew only when the words or the title changed, and kept as stored
otherwise. Every save writes a new row version, so every index of the table takes it, the search
index its lexemes (§3.3).

| Board | Pause | One save, scene only | Worst, saves back to back | Per hour | Ten people today (each saving every 1.2 s) |
|---|---|---|---|---|---|
| 1 MiB (5,000 typical notes) | 1.2 s | 3 MiB | 2.5 MiB/s | about 8.8 GiB | 25 MiB/s |
| 2 MiB | about 4.1 s | 6 MiB | about 1.5 MiB/s | about 5.1 GiB | 50 MiB/s |
| 4 MiB (the limit) | 10 s | 12 MiB | 1.2 MiB/s | about 4.2 GiB | 100 MiB/s |

"Per hour" is a person drawing for an hour and pausing just long enough before every save; it
counts the scene's three copies, not the words where they changed, the indexes or the
write-ahead log's own overhead. The most a board writes is therefore at 1 MiB, about 8.8 GiB an
hour; at the 4 MiB limit it is about 4.2 GiB. The single saver divides today's cost by the number
of writers present. Clients of today, still open after the update, keep saving until they reload;
on a version-2 board their saves are refused before any write (§2.10), so they cost a read and no
write.

---

## 12. Open points

### 12.1 The concept, corrected

| # | The concept says | What is true | Correction |
|---|---|---|---|
| C-S1 | §5.9 "the link … that the planning module keeps, where that module is on" | `LinkEntries` is the base product's (§1.4) | drop "where that module is on"; *Make it a dependency* is offered where both cards are entries |
| C-S2 | §5.2 "the emoji picker of the editor" | the picker is the web app's (`apps/webapp/src/lib/pages/EmojiPicker.svelte`) | "the emoji picker pages use" |
| C-S3 | A-3 "a bound equal to the scene's size limit" | the request carries what the stored form leaves out | "twice the scene's size limit" (§2.6) |
| C-S4 | L-10 "a page offers no way to embed a board" | a page draws an embedded board; the way in is missing (§1.4) | as `specification-client.md` C-3 |
| C-S5 | §11.1 A-10 "A client that meets a kind it does not know keeps it" | the client of today does not (§1.3); A-10 holds from this release on, and the server protects the saved scene (§2.10) | add: "and a save from a client that does not know them is refused, never stored" |
| C-S6 | §2.1 "Seventeen use cases" / §10 | `cmd/server/main.go:2619-2635` registers seventeen whiteboard descriptors (§1.4); the inventory's 18 counted one more | the concept's number holds |

§2.1 is the authority for the wire names: `stroke_token` is a shape's outline colour only, and a
connector's, a stroke's and a frame's one colour is `color_token`. `specification-client.md` §3.1
follows it.

### 12.2 Decided here, where the concept left it open

| Decision | Chosen | Why, and the alternative not taken |
|---|---|---|
| Protecting the saved scene over the update (O-1) | `scene_version` on the save; a save that does not name version 2 is refused while the stored scene holds anything of version 2 (§2.10). The owner's decision D-10 | Alternative: the server carries members a save leaves out from the stored scene. It needs the member's absence to mean "unknown" only for new members, a per-element merge in the save, and a rule for a card's target kind; the refusal is one comparison and loses nothing, since the live document holds the drawing |
| The scene limit | 4 MiB, measured on the stored form, with a rule if F1's measurement fails | §2.6 |
| The conversion | synchronous with bounds; upload or inline text | §4.3. Alternative: the archive importer's job (`POST /imports`), which would make every door poll and bypass `CheckScene` |
| Where trees are laid out | on the server, a simple layered layout; the client tidies again | a door without a screen gets a usable board (P-08) |
| Colours | a generated hue table from `tokens.json`, nearest hue in OKLCH | rule 15 keeps values out of hand-written Go; alternative: hand the foreign colour to the client, which leaves other doors colourless |
| Long words in a file | shortened and reported | the concept forbids only silence (W-8) |
| The save and other people's files | placed when the saver's own; others answered, not refused | §5.4: with one saver a refusal would block the board |
| Templates' building block | the workspace-template governance of entry trees (`template`), in a table of its own | P-18: same permission, same removal and hold rules; one table for two shapes of content would mix two contracts |
| Template pictures | kept with the template (`whiteboard_template_media`) | a template without its pictures would drop them without a word (W-8) |
| Search | `tsvector` with prefix matching, `'simple'`, 256 KiB of words, no ranking (the last changed first), a passage per hit; words written anew only when they changed | pages' precedent; a substring scan over scenes would read every board's scene. Not taken: a table of its own for the words, written only when they change, so a save that changes no words touches no search index. It is built once `TestAFullBoardSavesInTime` shows the index's share of a save matters |
| How many templates | a count before the insert, no lock | two creates at once may both pass at 199; a 201st template harms nothing |
| The page's live document | gets the module check too | the same gap beside the work |
| XMind 8 (`content.xml`) | refused as unsupported | the research did not verify its structure (`research/import-formats.md` §A.17) |
| Demo data | no seeded template | `sample_object` names no template kind |
| PDF through doors without a screen | its card | no PDF renderer on the server (A-11) |

### 12.3 What is not known, and how it is resolved

| Unknown | Resolved by |
|---|---|
| The live document's size for a 4 MiB scene | measured in F1 (§2.6): 6.0 MiB, the limit holds |
| Seeding a live document from a saved scene over about 0.7 MiB | resolved in F1: the seed is written in parts, each one update under half the 1 MiB bound (§2.6) |
| Two messages a writer sends whole, past the 1 MiB update bound | **open, for the owner.** (1) The answer to the server's state vector is one sync step 2 of everything the server lacks (`packages/editor/src/live.ts`, `#answerStep1`, `writeSyncStep2`): a seed broken off by a lost connection, or more than 1 MiB drawn offline (`#onUpdate` merges unsent updates into one), comes back as one message the server refuses (`core/domain/model/realtime/Document.go`, `CheckUpdate`). (2) The server closes such a connection 1008 with `realtime.update_too_large` (`presentation/realtime/Handler.go`, `ending`), and the client retries every close but `CLOSE_ACCESS_ENDED` and `CLOSE_TOO_FAST` for ever (`live.ts`, `onclose`, `#retry`), sending the same message again. Meanwhile the REST save of two writers overwrites the other's. Not built in F1; resolving it changes the sync protocol (a step 2 in parts, or a refusal the client stops on) |
| Whether 512 KiB of a board's words fit one `tsvector` | resolved in F2: they do not (§3.3); the bound stays 256 KiB |
| How long the words' backfill takes | measured in F2: 5.5 ms a board of 1,000 notes (§3.2) |
| Ingest time on an operator's object store | the 25 s deadline answers `convert_timeout` honestly; the budget is measured on local storage |
| A frame's name on a card of a board's frame | `references:resolve` echoes the anchor and looks up no frame (`core/application/service/work/Links.go:974-980`; `LinksWhiteboard.go:118-127` answers title, hub and `element_count`); the card shows the board's glyph, title and count. Answering a frame's name would decode the scene per card; left out, named here, no contract change |
| tldraw's newer stroke encoding | read where it is a list of points; otherwise left out and reported (`unknown_element_left_out`, `sources: draw`) |

### 12.4 On the owner's list (`AGENTS.md`, "What you do not decide yourself")

| Item | Why it is the owner's | Proposal |
|---|---|---|
| D-6, #1905's fix (§8.5) | what an erasure deletes, and so a person's data | yes, as the concept proposes |
| The use-case changes of §9 (D-1) | a *How to check* and *Where it ends* | released with the concept |
| O-2, a route for media bytes on the API's origin | a new door through which the server carries a file's bytes for object storage (`arc42` §8.4 says the server does not carry a client's bytes) — a contract and architecture change the concept does not name | **not added.** The export names the pictures it could not read (concept §7.4, §10.2's test). Building the route is a decision for the owner |
| `whiteboards.scene_version_old` for API scripts — the concept's D-10 | a request that worked before is refused on a board once anybody has stored version-2 content on it — a changed semantic of an existing operation (`api-guidelines.md`, breaking changes). A script of today meets it on any board a person has touched with a new member | yes, as D-10 words it: a clear refusal instead of a silently stripped board. The alternative of §12.2 (carrying members forward) is named there with why it is not proposed |
| Removing a workspace template deletes it at once — the concept's D-11 | an irrecoverable deletion of a person's work (`AGENTS.md`, "What you do not decide yourself") | yes, as entry templates are removed (§7.1) |
| No new third-party dependency | — | none is needed: `golang.org/x/net/html` is already a direct dependency |

## 13. Feedback round 1: the board's background

The server's part of the concept round (`README.md` §18, D-51 to D-54). Pen and marker and Focus
have no server part. Every statement about today's code was read at `38aba5cb6`. The design brief
is `README.md` §18.6.

### 13.1 What holds today

* A board's own members are the columns of `whiteboard` (`0240_whiteboard.sql`); the title is
  `title text NOT NULL`, changed through `updateWhiteboard` (PATCH, merge) with
  `WhiteboardChange.title`, by the use case `UpdateWhiteboard`
  (`core/application/service/whiteboard/Boards.go:396-513`), which `authorizeWrite` guards
  (`Studio.go:224-226`).
* `Board.Changed` takes a `Change{Title, Scene}` and answers the fields it changed
  (`core/domain/model/whiteboard/Board.go:126-140`).
* The REST door refuses a member it does not know with `usecase.input_invalid` and the field code
  `usecase.field_unknown` (`presentation/rest/Door.go:115-150`).
* The highest migration on this branch is `0473_whiteboard_words_uncovered.sql`.
* What carries a board's own members: the native file carries the title and the objects
  (`core/application/service/whiteboard/Boards.go:692`); a copy the title and the objects
  (`core/application/service/whiteboard/Copy.go:59-65`); a version the title and the objects
  (`core/domain/model/whiteboard/Version.go:27-46`); a template the objects alone
  (`core/domain/model/whiteboard/Template.go:34-36`); the workspace's archive whole rows
  (`core/application/archive/Record.go:853`).

### 13.2 The member

| Member | Domain | Wire | Default | Who changes it |
|---|---|---|---|---|
| `background` | `whiteboard.Background`, a string type with `BackgroundDots`, `BackgroundLines`, `BackgroundNone` | `DOTS`, `LINES`, `NONE` | `DOTS` | whoever may write the board, as the title |

`ParseBackground(string) (Background, error)` answers `whiteboards.background_invalid` for any
other value (an `invalid` field error on `/background`, as `Scene.go:739` does for a link).
`Board` gains `Background`; `Change` gains `Background *Background`; `Changed` sets it and
answers the field `background` when it differs, nothing when it is the same.

### 13.3 `0474_whiteboard_background.sql`

```sql
-- A board's background (whiteboard concept §18, D-51): the same for everyone, dots by default.
-- Expand only: an older server's insert takes the default and its update leaves the column alone.
ALTER TABLE whiteboard ADD COLUMN background text NOT NULL DEFAULT 'DOTS';
```

A constant default adds the column without rewriting the table. The column carries no `CHECK`: a
new column on a released table carries none (`versioning-release.md`, the migration rules;
`test/architecture/migrationlocks_test.go` refuses one), and the value is held to the three by the
domain's `ParseBackground`, the one way a value reaches the column. The number is the next after the
branch's last; if `main` takes 0474 first, the migration takes the next free number before the
pull request leaves draft, and a database migrated on this branch is rebuilt.

### 13.4 The queries (`db/queries/Whiteboard.sql`)

* `FindWhiteboard`, `FindWhiteboardForUpdate` and every query that answers a row the repository
  turns into a `Board` select `background`.
* `InsertWhiteboard` takes `sqlc.arg('background')`; a board made new, from a template or from a
  file passes `DOTS`, a copy passes its source's.
* `UpdateWhiteboard` sets `background = sqlc.arg('background')` beside the title.
* `ImportWhiteboard` (`db/queries/BackupImport.sql`) writes `background` and sets it over a board
  that is there; an archive written before 0474 carries no key and restores `DOTS`.

`make generate` regenerates the code; no hand-written SQL.

### 13.5 The contract (`api/openapi.yaml`, rule 11)

* `Whiteboard` gains `background`, required in the answer, `enum: [DOTS, LINES, NONE]`,
  described "The board's background pattern, the same for everyone. Pictures never draw it."
  `WhiteboardRead` inherits it.
* `WhiteboardChange` gains `background`, optional, the same enum, described "Sets the board's
  background; only whoever may write the board."
* `updateWhiteboard` documents the refusal `whiteboards.background_invalid` (422) among its
  answers.
* No operation is added and no field renamed or removed. `hubctl` takes the field from the
  contract. The MCP door does not: its tool's schema is the use case's descriptor's `Input`
  (`UpdateWhiteboard.Descriptor`, `core/application/service/whiteboard/Boards.go`). The descriptor's
  `Input` gains `background` (a string, no `Enum`, so the domain's refusal speaks), its handler
  reads it into `Change.Background`, and `BoardOutput` emits it, which every door answers.

### 13.6 The use case and the copies

* `UpdateWhiteboard` passes `Change.Background` to `Changed`. A change of the background alone
  writes the board, bumps its version and records the change log's `whiteboard` upsert with the
  board's output, which carries `background`. Today every change that changes a field makes or
  folds a version (`snapshot`, `core/application/service/whiteboard/History.go:32`, called at
  `Boards.go:448`; `core/domain/model/whiteboard/Version.go:39-50`), a rename too; a change whose
  only field is `background` skips it, since a version holds the title and the objects alone.
* A background change bumps the board's version as any save does, so a rename elsewhere that holds
  an older version is answered `whiteboards.version_conflict`, as after a save of the objects
  today. Known and kept.
* `CopyWhiteboard` copies the stored background with the title and the objects; a background not
  yet saved from the live document is not copied, as objects not yet saved are not. During a
  rolling update a copy made by an older server instance takes `DOTS`.
* The native file, its package and the SVG that carries a board do not carry the background: a
  file is the board's objects (UC-CNV-03 check 1), and a board made from a file opens with dots.
  A version and a template do not carry it either; restoring a version leaves the background as
  it is.
* The workspace's archive carries it, as a column of a whole row.

### 13.7 Tests

| Test | Asserts |
|---|---|
| `TestParseBackground` (`core/domain/model/whiteboard/Board_test.go`, table) | the three values parse; `""`, `dots` and `GRID` are refused with `whiteboards.background_invalid` |
| `TestChangedSetsTheBackground` (same file, table) | a new value answers the field `background`; the same value answers no field; the title and the objects stay |
| `TestUpdateWhiteboardSetsTheBackground` (`Boards_test.go`) | a writer sets `LINES` and reads it back; a reader of the hub is refused as a reader's rename is, and the board is unchanged; the change log records the upsert |
| `TestCopyKeepsTheBackground` (`Copy_test.go`) | a copy of a `NONE` board is `NONE` |
| `TestABackgroundChangeMakesNoVersion` (`Boards_test.go`) | a change of the background alone adds no version and folds none; a change of the title and the background does as today |
| `test/integration/whiteboard_repository_test.go`, "background" | the column round-trips through `Update` and `Find`; a row inserted without the column, as an older server's insert, reads `DOTS`; another tenant's board is not found by `Find` and not changed by `Update` (cross-tenant negative) |
| `TestABoardsBackgroundTravelsThroughTheArchive` (same file) | the export carries `LINES`; a restore writes it into an empty workspace and over a board set to `NONE`; a row without the key restores `DOTS`. `TestARestoreWritesBackEveryColumnTheSchemaHolds` holds the column in the import |
| `presentation/rest/BoardBackgroundDoor_test.go` | a PATCH with `background: "LINES"` reaches `UpdateWhiteboard` and answers 200; `background: 7` is a malformed body, 400 `request.body_malformed`, before the use case; `background: "GRID"` reaches the use case, as the door checks no enumeration, and its refusal answers 422 `whiteboards.background_invalid` |
| `presentation/mcp/BackgroundTool_test.go` | the `update_whiteboard` tool's input schema holds `background`, as a string without an enumeration |
| `TestUpdateWhiteboardSetsTheBackground`, through the descriptor's handler | the input `background: LINES` reaches the change, and the output answers `background` |
| `make generate` | leaves no diff |

UC-CNV-01 check 32 is proven with the client's walk (`specification-client.md` §17.6); the server
tests above name the check in their titles.

## 14. Feedback round 2: the board's colour

The server's part of feedback round 2 (`README.md` §19, D-62 to D-82). The plate (D-76, D-77)
has no server part: it is read and drawn on the device, and nothing of it is stored. Every
statement about today's code was read at `84fa0e14f`. The design brief is `README.md` §19.6. The
colour follows the background of §13 member by member; where this section says "as §13", the text
there holds with `background_color` for `background`.

### 14.1 What holds today

* `Board` holds `Background` with `ParseBackground` and the field `background`
  (`core/domain/model/whiteboard/Board.go:121-175`); `Change` has `Title`, `Scene` and
  `Background`.
* Migration `0474_whiteboard_background.sql` adds `background text NOT NULL DEFAULT 'DOTS'`; it is
  the highest migration on this branch, and `main` ends at 0467. A database that ran 0474 (the
  demo's) keeps it (D-68).
* The queries that turn a row into a board select `background`: `db/queries/Whiteboard.sql` (seven
  places), `SnapshotWhiteboards` in `db/queries/Sync.sql`, and `ImportWhiteboard` in
  `db/queries/BackupImport.sql`, which writes it with `COALESCE(r.background, 'DOTS')` and sets it
  over a board that is there. `db/schema.sql` carries the column, so the archive's column-coverage
  test sees it.
* `UpdateWhiteboard` skips the version for a change whose only field is `background`
  (`core/application/service/whiteboard/Boards.go:448-449`); its descriptor's `Input` names
  `background` as a string without an enumeration (`Boards.go:483-484`), and its handler parses it
  (`Boards.go:503-513`). `BoardOutput` emits `background` (`Studio.go:325-327`).
* `CopyWhiteboard` copies the source's background (`Copy.go:108`); the native file, a version and a
  template carry no background (§13.6).
* `api/openapi.yaml`: `Whiteboard.background` is required, `enum: [DOTS, LINES, NONE]`;
  `WhiteboardChange.background` optional; `updateWhiteboard` documents
  `whiteboards.background_invalid`.

### 14.2 The member

| Member | Domain | Wire | Default | Who changes it |
|---|---|---|---|---|
| `background_color` | `whiteboard.BackgroundColor`, a string type with `BackgroundColorDefault`, `BackgroundColorAmber`, `BackgroundColorBlue`, `BackgroundColorGreen`, `BackgroundColorViolet` | `DEFAULT`, `AMBER`, `BLUE`, `GREEN`, `VIOLET` | `DEFAULT` | whoever may write the board, as the background |

`ParseBackgroundColor(string) (BackgroundColor, error)` answers
`whiteboards.background_color_invalid` for any other value, an `invalid` field error on
`/background_color`, as `ParseBackground` does. `Board` gains `BackgroundColor`; `NewBoard` sets
`BackgroundColorDefault`; `Change` gains `BackgroundColor *BackgroundColor`; `Changed` sets it and
answers the field `background_color` (`FieldBackgroundColor`) when it differs, nothing when it is
the same.

### 14.3 `0475_whiteboard_background_color.sql`

```sql
-- A board's colour (UC-CNV-01 check 36; whiteboard specification §14.3): DEFAULT, AMBER, BLUE,
-- GREEN or VIOLET, the same for everyone, each person seeing its light or dark tone.
--
-- Additive and safe for a rolling update (rule 12): a constant default is a catalogue change only.
-- An older process's insert takes the default and its update leaves the column alone. No inline
-- CHECK on a released table: every path that sets it takes the value from the domain's
-- ParseBackgroundColor or its constants.

-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE whiteboard ADD COLUMN IF NOT EXISTS background_color text NOT NULL DEFAULT 'DEFAULT';
RESET lock_timeout;
```

The forward-only `Down` of 0474 is copied. A new migration and not a change of 0474 (D-68). The
number is the next after the branch's last; if `main` takes 0475 first, the migration takes the next
free number before the pull request leaves draft, as §13.3 says for 0474. `db/schema.sql` gains the
column.

### 14.4 The queries

* Every query of `db/queries/Whiteboard.sql` that selects `background` selects `background_color`
  beside it; `InsertWhiteboard` takes `sqlc.arg('background_color')` (a board made new, from a
  template or from a file passes `DEFAULT`, a copy its source's); `UpdateWhiteboard` sets it beside
  the background.
* `SnapshotWhiteboards` (`db/queries/Sync.sql`) selects it.
* `ImportWhiteboard` (`db/queries/BackupImport.sql`) writes `COALESCE(r.background_color,
  'DEFAULT')` and sets it over a board that is there; an archive written before 0475 restores
  `DEFAULT`. The export of the archive reads whole rows and needs no change
  (`db/queries/BackupExport.sql`).

`make generate` regenerates the code and leaves no diff after it.

### 14.5 The contract (`api/openapi.yaml`, rule 11)

* `Whiteboard` gains `background_color`, required in the answer, `enum: [DEFAULT, AMBER, BLUE,
  GREEN, VIOLET]`, described "The board's colour, the same for everyone; each person sees its
  light or dark tone. DEFAULT is the canvas of the person's appearance."
* `WhiteboardChange` gains `background_color`, optional, the same enumeration, described "Sets the
  board's colour; only whoever may write the board. Another value is refused with
  whiteboards.background_color_invalid. On a board whose colour was once chosen in the app, the
  app's next save writes that choice back."
* `updateWhiteboard`'s description names the colour beside the background, and its answers the
  refusal `whiteboards.background_color_invalid` (422).
* No operation is added, no field renamed or removed. `hubctl` and `sdk/` take the field from the
  contract (`make generate`, `make api-client`). The MCP door takes it from the descriptor: its
  `Input` gains `background_color`, a string without an `Enum` ("The colour: DEFAULT, AMBER, BLUE,
  GREEN or VIOLET; a change of it alone makes no version. On a board whose colour was once chosen
  in the app, the app's next save writes that choice back."), its handler parses it into
  `Change.BackgroundColor`, and `BoardOutput` emits `background_color`.
* The message code `whiteboards.background_color_invalid` is translated in `locales/en.json` and
  `locales/de.json` (`specification-client.md` §18.3).

### 14.6 The use case and the copies

* `UpdateWhiteboard` passes `Change.BackgroundColor` to `Changed`. Authorisation stays where it
  is: `authorizeWrite` in the application layer (rule 2); a reader of the hub is refused as for
  the background. A change of the colour writes the board, bumps its version and records the
  change log's `whiteboard` upsert with the board's output.
* A change whose fields are only `background` and `background_color` makes no version and folds
  none: the test at `Boards.go:449` keeps every field but the two out of the version's reason.
* `CopyWhiteboard` copies the stored colour with the background (`Copy.go:108`). A colour not yet
  saved from the live document is not copied.
* The native file, its package, the SVG that carries a board, a version and a template do not carry
  the colour (D-74); a board made from a template or a file opens on `DEFAULT`; restoring a version
  leaves the colour as it is. The workspace's archive carries it.

### 14.7 Tests

| Test | Asserts |
|---|---|
| `TestParseBackgroundColor` (`core/domain/model/whiteboard/Board_test.go`, table) | the five values parse; `""`, `amber`, `RED` and `PAPER` are refused with `whiteboards.background_color_invalid` on `/background_color` |
| `TestChangedSetsTheBackgroundColor` (same file, table) | a new value answers the field `background_color`; the same value answers none; the title, the objects and the background stay |
| `TestUpdateWhiteboardSetsTheBackgroundColor` (`Boards_test.go`) | a writer sets `AMBER` and reads it back; a reader of the hub is refused by the write gate and the board is unchanged; the change log records the upsert with `background_color` (UC-CNV-01 check 36) |
| `TestABackgroundColorChangeMakesNoVersion` (`Boards_test.go`) | a change of the colour alone, and of the colour and the background, adds no version and folds none; a change of the title and the colour does as today |
| `TestCopyKeepsTheBackgroundColor` (`Copy_test.go`) | a copy of a `VIOLET` board is `VIOLET` |
| `TestABoardKeepsItsBackgroundColor` (`test/integration/whiteboard_repository_test.go`) | the column round-trips through `Update` and `Find`; a row inserted without the column reads `DEFAULT`; another tenant's board is not found by `Find` and not changed by `Update` (cross-tenant negative) |
| `TestABoardsBackgroundColorTravelsThroughTheArchive` (same file) | the export carries `GREEN`; a restore writes it into an empty workspace and over a board set to `BLUE`; a row without the key restores `DEFAULT`; `TestARestoreWritesBackEveryColumnTheSchemaHolds` holds the column |
| `presentation/rest/BoardBackgroundDoor_test.go` (extended) | a PATCH with `background_color: "AMBER"` reaches `UpdateWhiteboard` and answers 200; `background_color: 7` is 400 `request.body_malformed`; `background_color: "PAPER"` reaches the use case and answers 422 `whiteboards.background_color_invalid` |
| `presentation/mcp/BackgroundTool_test.go` (extended) | the `update_whiteboard` tool's input schema holds `background_color` as a string without an enumeration; the input `AMBER` reaches the change and the output answers `background_color` |
| `make generate` | leaves no diff |
| `make gate-upgrade` | an installation upgraded across 0475 reads its boards `DEFAULT` |

UC-CNV-01 check 36 is proven with the client's walk (`specification-client.md` §18.5); the server
tests above name the check in their titles' comments.
