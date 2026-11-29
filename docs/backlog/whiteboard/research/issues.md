# 03 — The whiteboard's GitHub issues, analysed (2026-11-28)

Read-only research. Every statement cites what was read. Nothing was run except `gh` reads. No test was run.
Note on the tool: `gh issue view <n> --comments` printed nothing on this machine (exit 0); the issues were read with
`gh issue view <n> --json title,body,comments,...` instead.None of the eight open issues has a comment.

## 0. Overview

| # | Title (short) | Labels | Whiteboard-only? | Root cause | Confidence |
|---|---|---|---|---|---|
| 1919 | Text size does not follow the element's size | bug, area:webapp, finding | yes | The text's font size is a constant. Size S/M/L and the resize handle change only width/height | confirmed by reading |
| 1920 | Native export answers 500 | bug, area:api, finding | yes (the trap is general) | The audit entry is written outside a transaction → `postgres.no_transaction_in_context` | confirmed by reading (not run against PostgreSQL) |
| 1921 | Pictures missing in PDF/PNG/SVG | bug, area:webapp, finding | yes | The picture is inlined by a cross-origin read-back. A failure is swallowed silently and a placeholder is drawn. **Why** it fails in production is unknown | mechanism confirmed; trigger unknown |
| 1922 | Import a board from another tool | finding | yes | Feature: only `hubtask.whiteboard` v1 is read. UC-CNV-03 puts other tools' import out of scope ("the following release") | confirmed by reading |
| 1910 | Board templates are a choice drawn as TemplateCard | finding | design-system + whiteboard | A documented exception in design-system.md §4 | confirmed by reading |
| 1897 | Revoked access leaves pages, boards and board comments on the device | privacy, area:webapp, finding | **no — sync-engine/replica, all hub-filed entities** | The replica removes by `collection_id`/`container_id` only | confirmed by reading |
| 1810 | An offline move of a page, board or collection is refused | finding | **no — sync protocol (3 mutation kinds)** | `mutationFor` has no page, board or container move | confirmed by reading |
| 1905 | Erasing the uploader may delete a picture a board still shows | finding | **no — erasure/privacy (3 tables, 1 of them boards)** | `MediaUploadedBy` does not exclude `whiteboard_media`, `page_media` or `cmdb_ci_media` | confirmed by reading (erasure not run) |

No other open issue concerns the whiteboard. The searches were `whiteboard`, `board`, `canvas`, `sticky`, label
`finding` (≈45 open) and label `decision` (3 open). The extra `board` hits (#1882 change log, #1878 flow report)
are not about whiteboards. `canvas` found nothing, and `sticky` found only #1920. The three open `decision`
issues (#1818, #1407, #1396) do not concern boards.

---

## 1. #1919 — Changing the size of a text element does not change its text size

**Report** (by the owner `Jersyfi`, 2026-11-26, Production, area:webapp): "Selecting a text element on a whiteboard and
changing its size (S / M / L, or dragging the resize handle) only changes the box. The text keeps the same size."
Expected: "The text size follows the size the user chose." Steps: add a text, select it, choose L, "The box
grows, the text stays the same size."

**Root cause (confirmed by reading):**
- `apps/webapp/src/lib/whiteboards/BoardCanvas.svelte:1420-1433` — `sizeable` includes TEXT. `SIZES = { S: 0.75, M: 1, L: 1.5 }`.
  `sizeTo()` calls only `model.update(id, { width, height })` against `DEFAULT_SIZE[kind]`. `sizeNow` is read back
  from `width / DEFAULT_SIZE.width`.
- `BoardCanvas.svelte:526-529` — the resize gesture also writes only `width`/`height`.
- `BoardCanvas.svelte:1704-1707` — TEXT (with STICKY and the non-shape kinds) is drawn as
  `lines(e.text, e.width - 24, 14)`, at a fixed baseline `e.y + 24 + i * 18`, with class `words`. 
  `BoardCanvas.svelte:2615` `.words { font-size: var(--fs-100) }` (14px per `packages/design-system/dist/tokens.css:147`).
  Nothing reads the height or a size, so the text is always 14px with an 18-unit line step. A bigger box only shows
  more lines (`Math.floor((e.height - 12) / 18)`).
- The export has the same constant, and a different one: `packages/whiteboard/src/svg.ts:184-186` draws TEXT at
  `font-size 16`. The screen uses 14. Sticky notes and shapes are fixed too (`svg.ts:229-233` 14;
  `BoardCanvas.svelte:1700` `shapeWords(e, text, 14)`).
- The editing `<textarea>` (`BoardCanvas.svelte:1854-1861`, CSS `:2666-2676`) uses `font: inherit`. It scales its box
  by `view.zoom` but not its font.
- The contract has no text-size member: `api/openapi.yaml:46233-46278` (`WhiteboardElement`), and
  `packages/whiteboard/src/scene.ts:23-49` and `FIELDS` at `:75`. The schema says "Members another kind does not draw
  are dropped", so a new member also needs the Go domain.

**Smallest correct fix, two options:**
- A (no contract change): derive a TEXT element's font size from its height, `size = 14 * height / DEFAULT_SIZE.TEXT.height (48)`,
  rounded and clamped. Use it on screen (inline `font-size` in board units, line step `size*1.3`), in `lines()` and
  in `svg.ts`. Pick one base so the screen and the export agree. S/M/L and the corner drag then scale the text.
  Drawback: a drag that only makes the box taller also enlarges the text. For a TEXT element a proportional
  resize would then be the right behaviour (keep the aspect ratio, or scale the font only from the height).
- B (additive contract change): a member `text_size` (enum S/M/L or a number), with S/M/L writing it rather than the box.
  This needs `api/openapi.yaml` first, `make generate`, the Go domain and `CheckScene`, the Y.Map `FIELDS`, `svg.ts`, the
  thumbnail and the embed (`BoardView.svelte`, `BoardThumb.svelte`). This is a contract change to an existing schema,
  so the design-brief rule applies.
- **Test that would prove it:** a unit test in `packages/whiteboard/test/` that `toSvg` draws a TEXT element of height 72 (L)
  with font-size 1.5× that of height 48. A component or e2e walk (`apps/webapp/e2e/whiteboardscreen.test.mjs`
  family): choose L on a text, then the `<text>`'s computed font size grows by 1.5×.

---

## 2. #1920 — Exporting a whiteboard in the native format returns 500

**Report** (owner, 2026-11-26, Production, area:api): `POST /api/v1/whiteboards/{id}:export` answers
`{"type":".../errors/internal","title":"internal","status":500,"code":"internal","request_id":"c820da23..."}`, while
`GET /api/v1/whiteboards/{id}` works. The board was made via the API with 697 elements (570 strokes, 66 texts,
55 images, 3 shapes, 2 connectors, 1 sticky) and media attached via `POST /whiteboards/{id}/media`.

**Root cause (confirmed by reading; not run against PostgreSQL):**
- `core/application/service/whiteboard/Boards.go:497-511` `ExportWhiteboard.Execute`: it reads with `Studio.readable`.
  That runs its own `WithinReadOnly` transaction (`Studio.go:168-176`), which has **ended** when it returns. Then
  `return board, scene, h.Studio.record(ctx, actor, BoardExportedAction, board, nil)` runs on the request's plain `ctx`.
- `Studio.go:191-211` `record` → `s.Audit.Append(ctx, …)`. In production this is `postgres.AuditSink`
  (`cmd/server/main.go:2115-2118`, `Audit: auditSink`). `infrastructure/postgres/AuditSink.go:55-61`: `Append` starts with
  `tx, err := FromContext(ctx)`, and `infrastructure/postgres/Tenant.go:336-341` answers
  `shared.ErrInternal.WithDetail("postgres.no_transaction_in_context")` when no transaction is in the context. That is the
  500 `internal`.
- It is the only `record` call outside a `Within` (all others: `Boards.go:100, 347, 449`, `Place.go:143, 217`, `Files.go:104`
  are inside one). Neither `Registry.Invoke` (`core/application/usecase/Registry.go:271-288`) nor the REST door
  (`presentation/rest/Door.go:121`, `ReadController.go:34-51`) opens a transaction around a use case.
- Why the tests are green: `Boards_test.go:345-375` `TestABoardIsExportedAndReadBack` runs with `passthrough{}` as the unit
  of work (`Boards_test.go:41-47`) and a fake trail. This is exactly `docs/architecture/known-traps.md:16`, "A write
  outside `UnitOfWork.Within` passes every service test … and answers 500 (`postgres.no_transaction_in_context`)". The
  use case's `checked_by` (`docs/usecases/whiteboard/UC-CNV-03-take-a-whiteboard-out-again.md:10`) lists no
  integration or REST test of the export.
- The size or content of the board plays no part: every export fails, not only the 697-object one. Not checked on a
  small board in production. It also hits the web app's *Save as Hubtask file* (`BoardCanvas.svelte:1144-1151`
  `saveNative` → `whiteboards.exportNative`), which shows the problem as a toast.
- Ruled out by reading: the answer mapping. `remarshal` into `openapi.WhiteboardExport` (`Door.go:382-391`) uses the same
  `ElementsOutput` (`Studio.go:236-264`) and the same `WhiteboardElement` type as `ReadWhiteboard`, which works.

**Smallest correct fix:** in `Execute`, write the entry in its own transaction:
`h.Studio.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error { return h.Studio.record(ctx, actor, BoardExportedAction, board, nil) })`.
Reading and recording in one `Within` would also do. The audit declaration is `Required: true` (`Boards.go:527`), so the entry must be written.
**Test:** an integration test in `test/integration/` (beside `whiteboard_repository_test.go` and `whiteboard_place_test.go`) that runs
`ExportWhiteboard` (the whole board and one frame) against PostgreSQL with the real `AuditSink`, and asserts a 200-equivalent
output and one `whiteboard.exported` row. It fails today with `postgres.no_transaction_in_context`. Optionally, a REST door
test of `POST /whiteboards/{id}:export`. Then add the integration test to UC-CNV-03's `checked_by`.

---

## 3. #1921 — Pictures are missing when a whiteboard is exported as PDF, PNG or SVG

**Report** (owner, 2026-11-26, Production, area:webapp): "Pictures placed on a whiteboard are not shown when the board
is exported as PDF, PNG or SVG. All other objects are exported." Expected: "the board as it looks on screen,
pictures included." Steps: a board whose pictures show correctly on screen, then export in all three formats, then the
pictures are missing in all three. It does not say whether a placeholder (dashed box plus file name) appears, or
whether the browser or an installed app was used.

**Mechanism (confirmed by reading):**
- `BoardCanvas.svelte:1051-1079` `inlined()`: for each IMAGE it calls `media.downloadUrl(id, Date.now())` (a freshly minted
  download target, `apps/webapp/src/lib/data/media.svelte.ts:112-123`), loads it into `new Image()` with
  `crossOrigin = 'anonymous'`, draws it on a canvas and calls `toDataURL('image/png')`. **Any** failure (no URL, a load
  error, a CORS refusal, a tainted canvas → `SecurityError`) is swallowed by `catch {}` at `:1075-1077`. The comment
  at `:1051-1054` says so: "A picture the browser may not read back - a storage of another origin that does not allow
  it - is left out and drawn as its place and name."
- `packages/whiteboard/src/svg.ts:208-217`: without an `href`, the IMAGE becomes a dashed outline and the file name.
- PNG and PDF are drawn from that same SVG (`BoardCanvas.svelte:1099-1142` `rendered` → `savePng`/`savePdf`). One failed
  inlining therefore removes the pictures from all three formats, which matches the report.
- On screen the picture is drawn by `<image href={media.coverUrl(...)}>` (`BoardCanvas.svelte:1609-1615`) **without** CORS.
  A storage that serves the bytes but answers no `Access-Control-Allow-Origin` therefore shows pictures on screen and
  fails the export.

**Trigger in production: unknown.** Candidates, none verified:
1. S3-compatible storage (`infrastructure/storage/S3Storage.go`) whose GET answer carries no ACAO for the app's origin.
   The CORS rule Hubtask writes allows PUT and GET (`infrastructure/storage/BucketCORS.go:190-196`), but an operator's bucket
   may not hold it, or may answer GET differently. The CSP adds the media origin to `img-src`
   (`presentation/webui/Handler.go:56-75`), so the picture shows on screen either way.
2. An installed app (origin ≠ API host), where `/media/{id}:content` (local storage, `presentation/rest/MediaController.go:92-118`,
   headers `:163-173`) is cross-origin. Whether the REST CORS middleware covers that route was not read.
3. A very large board (55 pictures re-encoded as PNG data URLs inside one SVG) may make the SVG image fail to load.
   That would show the `export_failed` toast, not a picture-less file. It does not match the report.
The production storage configuration is private (not in the repository) and was not looked at.

**Smallest next step / fix:**
- First, make the failure visible: `inlined` returns the ids it could not read, and the export says "N pictures could not be
  included" (as `app.whiteboards.carried_unplaced` already does for import, `locales/en.json:12396`). Reproduce on
  production with the browser console to name the trigger.
- A robust fix that does not depend on storage CORS: read the bytes through the sync engine. `fetch` is forbidden in the app
  (`apps/webapp/AGENTS.md`, "No `fetch`"), and `connect-src` already includes the media origin (`Handler.go:72-74`). Convert
  the Blob to a data URL with `FileReader` or `createImageBitmap`, with no `<img crossOrigin>` and no canvas readback. This
  needs an engine method that returns a download's bytes. Whether one exists was not checked. A GET of the presigned
  URL with `fetch` from the engine is itself a CORS request, so the S3 rule must still allow GET. The difference is that
  the failure is then explicit.
- **Test:** a unit test that `toSvg` with a `media` resolver containing a data URL emits `<image href="data:…">` (it
  probably exists in `packages/whiteboard/test/tools.test.ts`, not checked). An e2e walk in `apps/webapp/e2e/` that puts a
  picture on a board, saves SVG (Playwright `download`) and asserts `<image href="data:image/`. No e2e walk of picture
  export exists today (`grep` of `apps/webapp/e2e/*board*`/`*whiteboard*` for download/svg found none). A further walk would
  run against S3 (MinIO) storage with and without the CORS rule.

---

## 4. #1922 — Bring an existing whiteboard from another tool into Hubtask

**Report** (owner, 2026-11-26, label `finding` only; feature template):
- Who/what: "A person who has worked on whiteboards in another tool (here **Microsoft Whiteboard**) wants to keep working on
  them in Hubtask. When it works, the board opens in Hubtask with its **drawings, texts, pictures and layout**, and can be
  edited further."
- Today: "Hubtask only accepts its own `hubtask.whiteboard` format. … Microsoft Whiteboard exports only as **HTML plus a
  comments JSON**. The workaround was a custom conversion script plus the API (upload media, create the board, attach
  media), which is not possible without development skills."
- Related use case: UC-CNV-03. Where it matters: "Any deployment where people move from another whiteboard tool, from a
  single person up to a team."
- **Tools/formats named by the reporter: only Microsoft Whiteboard, exported as HTML + a comments JSON.** No other tool
  is named. The reporter expects drawings, texts, pictures and layout to arrive editable. The comments JSON
  implies the comments matter too, but the reporter does not say so.

**Today in the code (confirmed by reading):**
- Import reads only `format === 'hubtask.whiteboard' && version === 1` (`apps/webapp/src/lib/data/whiteboards.ts:40-48`
  `readNative`). The UI says "Start from an exported whiteboard (optional)" and "That file is not a Hubtask whiteboard."
  (`locales/en.json:12187-12189`).
- The native file holds `media_id`s, not bytes (`api/openapi.yaml:46352-46360`). On import into another place, the uploads are
  re-placed by `placeCarried` (`whiteboards.ts` `placeCarried`). Those that cannot be placed stay placeholders
  (`app.whiteboards.carried_unplaced`). So even Hubtask's own file is not self-contained for pictures across workspaces.
  This is part of why the reporter needed the three API steps.
- UC-CNV-03 "Where it ends" (`docs/usecases/whiteboard/UC-CNV-03-take-a-whiteboard-out-again.md`): "no import of other
  tools' boards (Excalidraw, tldraw, draw.io) and no CSV of notes - the following release". The research catalogue
  `docs/backlog/suite/research/products-2026-10.md:362-365` lists SHOULD: import `.excalidraw`, `.tldr`, draw.io XML, CSV →
  stickies; LATER: Miro via its API, Visio. Microsoft Whiteboard is in neither document.
- Consequence for the concept: an import of other tools changes what UC-CNV-03's *Where it ends* says. That is a use-case
  change, so it is an owner decision or concept-mode word (AGENTS.md "What you do not decide yourself"). Whether
  Microsoft Whiteboard's HTML export holds enough geometry to rebuild a board is **unknown**: no sample was found in the
  repository. Ask the owner for the file the script read.

---

## 5. #1910 — The board's template gallery is a choice drawn as TemplateCards

**Report** (owner, 2026-11-23, from the coherence review of #1901): `design-system.md` §4 says a gallery that is a choice is
`ChoiceCards`, and one whose card carries its own act is `TemplateCard`. The board templates are a choice but are drawn as
`TemplateCard` with `isChosen`. It was not fixed because "`ChoiceCards` has no place for a drawing. Moving them needs a
design-system change to `ChoiceCards` (a picture region on a tile, with its stories and layout walks) and rewritten
whiteboard walks."

**Confirmed by reading:**
- `docs/design/design-system.md:275-277` (the rule and its one exception) and `:491` (the `TemplateCard` row, "except a
  board's templates in a dialog, whose drawings a tile cannot hold: there the chosen card (`isChosen`) has a thicker brand
  edge …").
- `apps/webapp/src/lib/whiteboards/BoardTemplates.svelte:24-25` (comment naming the exception), `:29`, and `:74-95`: three
  looks. `tiles` (own buttons with `aria-pressed`, `:60-71`). With `onpick`: TemplateCard with its own *Use* act, which
  is correct per §4. Without `onpick` (the dialog): TemplateCard with `isChosen` and a *Choose* button, which is the
  exception.
- `packages/design-system/src/ChoiceCards.svelte:6-20`: `ChoiceCard` has `label, description, summary, chips, icon,
  isBlank, disabledReason`. No picture or snippet slot.

**Smallest correct fix:** give `ChoiceCards` an optional picture per option (a snippet or a `preview` region in the tile),
with stories in `ChoiceCards.stories.ts`. Move the dialog look of `BoardTemplates` to it, remove the exception at
`design-system.md:276-277` and `:491`, and rewrite the walk (`apps/webapp/e2e/whiteboardtemplate.test.mjs`). Whether the
`tiles` look should also become `ChoiceCards` is not said in the issue. **Test:** a design-system story or unit test that a
`ChoiceCards` tile renders its picture. The board walk asserts native radios (`role=radio`, one name) in the dialog
instead of pressed buttons.

---

## 6. #1897 — A device's copy keeps a hub's pages, boards and board comments after access is revoked

**Report** (owner, 2026-11-22, labels privacy, area:webapp, finding; "Read in code … Not run"): on revocation the replica
"removes a subtree by `collection_id` and `container_id` only (`packages/sync-engine/src/replica.ts`, `#deleteSubtree`), and
`#upsert` drops the change record's own `container_id`; pages and whiteboards are filed under their hub through `hub_id`,
which the removal does not read." Breaks `offline-sync.md` §9.3. Proposal: "Store the record's container from the change
record's envelope with every record in the replica and remove by it … That changes the stored format and needs a resync of
existing copies."

**Confirmed by reading:**
- `packages/sync-engine/src/replica.ts:224-227`: `ACCESS_REVOKED` → `#deleteSubtree(record.container_id ?? record.entity_id)`.
- `:306-336` `#deleteSubtree`: it walks `containers` by `parent_id`, then deletes any record whose **document** has
  `collection_id` or `container_id` in the set. Nothing reads `hub_id` or `whiteboard_id`.
- `:235-280` `#upsert`: stores `{ id, document, version, seenAt, sets, hlc }`. The record's `container_id` is not kept.
- Boards carry `hub_id` (server output `core/application/service/whiteboard/Studio.go:215-221` `BoardOutput`). Board
  comments are removed only via `#deleteBoardComments` on a board's own DELETE (`replica.ts:283-298`), never on a revocation.
- **Scope: cross-product.** It is the sync engine's replica (`packages/sync-engine`, which has its own `AGENTS.md`).
  It concerns pages, boards, board comments and possibly any other entity filed by `hub_id`. Whether further entities
  are affected was not enumerated. It changes the stored replica format and needs a resync. **This is not a whiteboard
  concept's work.** A whiteboard concept would at most name it as a dependency. The privacy label and §9.3 make it a
  sync and privacy step of its own.
- **Test:** a sync-engine unit test: hold a page, a board and a board comment under hub H, apply `ACCESS_REVOKED` for H,
  and assert that all three are gone.

---

## 7. #1810 — An offline move of a page, a whiteboard or a collection is refused rather than kept

**Report** (owner, 2026-11-08, found while building the navigation concept): §5.4 asks an offline move to apply at once with
*waiting*. `mutationFor` (`apps/webapp/src/lib/data/replica.ts`) queues only entries' writes and moves, "not
`POST /pages/{id}:move`, `/whiteboards/{id}:move` or `/containers/{id}:move|:reorder`. Offline such a move is refused with
`sync.needs_connection`". UC-WRK-38 check 8 stays `partial`, P-11. Proposal: three mutation kinds `PAGE_MOVE`,
`WHITEBOARD_MOVE`, `CONTAINER_MOVE` in the push frame, their apply in `core/application/service/sync` with the operations'
refusals (cycle, other space, twelve levels, `STRUCTURE`), a conflict rule when the target is gone, and the replica's
optimistic placement. "A change to the sync protocol (`sync-protocol.md`) - one step of its own, with the protocol's
version."

**Confirmed by reading:**
- `apps/webapp/src/lib/data/replica.ts:1099` `mutationFor`: matches `/items…` (incl. `:move|:reorder` → `moveOf`), item
  sub-resources, `/containers` POST, `/containers/{id}` and `/containers/{id}/(labels|buckets)`. No `/whiteboards/…:move`,
  `/pages/…:move` or `/containers/…:move` case (the whole function was scanned; the `whiteboard` matches at `:836-848` are
  read paths, not mutations).
- The board move is `engine.mutate('POST', '/whiteboards/{id}:move', …)` (`apps/webapp/src/lib/data/whiteboards.svelte.ts:59`).
  With no mutation mapping, the engine refuses it offline.
- **Scope: cross-product, sync protocol.** Three entity kinds, a protocol version bump, and server-side apply in the sync
  service. A structural change in AGENTS.md's sense (the sync protocol) needs a design brief. A whiteboard concept should
  not own it; the board move is one of three cases.

---

## 8. #1905 — An erasure of the uploader may remove a file a whiteboard, a page or an inventory object still shows

**Report** (owner, 2026-11-23, read by a worker of #1901, "no erasure was run for these three tables"): `MediaUploadedBy`
(`db/queries/Privacy.sql`) spares attachments, covers, workspace pictures and a desk's logo, "It does not name
`whiteboard_media`, `page_media` or `cmdb_ci_media`, whose rows are deleted with their file (`ON DELETE CASCADE` on
`media_object`)". It goes against `docs/privacy/data-catalog.md` ("removes the uploads nothing else points at"). Not
checked: "Whether another path already detaches these media before the erasure runs."

**Confirmed by reading:**
- `db/queries/Privacy.sql:471-494`: `NOT EXISTS` on `item_attachment`, `work_item.cover_media_id`, `workspace_picture`,
  `container.logo_media_id` only.
- `db/migrations/0242_whiteboard_media.sql:10-20`: `whiteboard_media_object_fkey … REFERENCES media_object … ON DELETE CASCADE`.
  The migrations `0272_page_media.sql` and `0434_cmdb_ci_media.sql` exist. Their cascade was not read but is stated by the issue.
- So a full erasure of the uploader deletes the `media_object`. The cascade removes the `whiteboard_media` row, and the
  board's IMAGE/FILE element keeps a `media_id` that no longer resolves (the board draws a placeholder; see `svg.ts:208-225`).
  The open question in the issue (another path detaching first) was not checked.
- **Scope: cross-product, erasure/privacy.** Three tables (boards, pages, CMDB). The fix is three `NOT EXISTS` clauses plus
  `make generate` plus tests. It makes an erasure delete **less**, in line with the data catalogue. It touches "what an
  erasure deletes", so it needs its own change, test first. A whiteboard concept may carry it only as a cross-product step,
  and since it is one query, the three tables belong together. **Test:** an integration test that erases a person whose
  picture stands on a board (and on a page and a CI), and asserts the `media_object` and the `whiteboard_media` row remain.

---

## 9. What was recently fixed or decided (closed, whiteboard-related)

- #1859 (closed 2026-11-23): the installed apps never connected to live documents. Fixed: the socket address comes from
  `platform.apiBase`, and the socket admits the REST origins. **Decided by the owner on 2026-11-22**: `whiteboard_comment` becomes a
  regular change-log entity ("no stream-only exception"), built after #1872. PR #1887 row 1 says board comments are now
  change records and appear live on every client.
- #1857 (2026-11-23): live updates missed new pages, product switches and text in an open entry. Fixed in #1872.
- #1860 (2026-11-23): default names were English in a German workspace.
- #1805 (decision, 2026-11-07): the 5,000-object board's frame walk (`apps/webapp/e2e/whiteboardframes.test.mjs`,
  UC-CNV-01 check 10) measures each gesture up to three times on a shared runner. The rule is in `ci-cd.md` §7, and the bounds are unchanged.
- #1862 (2026-11-23): this is a *kanban* board (collection columns), not the whiteboard. The same holds for #1225, #830, #874, #328, #362 (older).
- PR #1913 (merged 2026-11-23): deleting a whiteboard lands on the hub's *All contents*. *New whiteboard* is offered only where
  Whiteboards is on. Open from it: "the whiteboard view builds the *All contents* address itself instead of the new shared helper".
- PR #1820 (2026-11-19) "the work surfaces" and PR #1793 (2026-11-07) "the work suite": the concept builds that shaped the
  current board. Not analysed here.

## 10. For the orchestrator — what belongs in a whiteboard concept

- Clearly whiteboard: **#1919** (text sizing, contract choice A or B), **#1920** (a one-line transaction fix plus an integration test;
  could land at once as a bug fix), **#1921** (diagnose first, then inline the bytes without a CORS readback, and report what was left
  out), **#1910** (ChoiceCards picture slot, a design-system change), **#1922** (import of other formats; changes UC-CNV-03's
  *Where it ends*, so it needs the owner's word; the format sample is unknown).
- Cross-product, better as their own steps or concepts: **#1897** (sync-engine replica format plus a resync), **#1810** (sync
  protocol, three mutation kinds), **#1905** (erasure query, three tables). Each reaches pages and other products as much as boards.
