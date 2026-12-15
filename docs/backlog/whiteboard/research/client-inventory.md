# Whiteboard client inventory (as coded, 2026-11-28)

Worktree: `claude/whiteboard-product-improvement-32a0c3` at `4ef5b1b9a`. Read-only research; nothing changed.
All references are `path:line` in the worktree. Abbreviations:

- `PKG` = `packages/whiteboard/src/`
- `WB` = `apps/webapp/src/lib/whiteboards/`
- `CANVAS` = `apps/webapp/src/lib/whiteboards/BoardCanvas.svelte` (2,684 lines, the whole editor)
- `DATA` = `apps/webapp/src/lib/data/whiteboards.ts`, `DATA.svelte` = `apps/webapp/src/lib/data/whiteboards.svelte.ts`

## 0. What I read, and what I did not

Read completely: every file in `packages/whiteboard/` (src: index, scene, geometry, draw, svg, pdf, clipboard,
guides, templates, facilitation; test: scene, geometry, tools, facilitation; package.json, tsconfig);
all 26 files of `apps/webapp/src/lib/whiteboards/`; `apps/webapp/src/views/WhiteboardsView.svelte`;
`apps/webapp/src/lib/data/whiteboards.ts`, `whiteboards.svelte.ts`; the test names and selected bodies of
`whiteboards.test.ts`; the five e2e walks' headers and test names, `whiteboardwork.test.mjs` lines 28–230 and
386–398 in full; `packages/editor/src/live.ts` lines 1–330 (of 357); `apps/webapp/AGENTS.md`;
`packages/design-system/AGENTS.md`; the `WhiteboardElement`/`WhiteboardExport` schemas in `api/openapi.yaml:46233-46380`.

Read in part (only the whiteboard-related lines): `views/ContentsView.svelte:175-300,370-397` (new board dialog and
import), `App.svelte:665-683`, `lib/routes.ts:222,275-290,406`, `views/ProductHomeView.svelte` (grep only),
`lib/pages/PageEditor.svelte:130-160`, `lib/pages/LiveEmbed.svelte` (grep only), `lib/data/media.svelte.ts:60-130`,
`lib/data/media.ts:95-98`, `lib/files/firstPage.ts:1-40`, `lib/data/unsentkeeper.ts`, `core/port/storage/Port.go:110-118`.

Not read: the server side (Go adapters, realtime hub, export endpoint), `docs/usecases/UC-CNV-*`,
`docs/design/user-experience.md` §7.2, the concept/mockup documents, `lib/files/viewer.svelte.ts`,
`lib/files/viewing.ts`, `lib/entries/EntryPicker.svelte`, `lib/people/PersonPicker.svelte`, the design-system
components' own sources (FloatingBar, Menu, Dialog, TemplateGallery…), `lib/announce.svelte.ts`,
`lib/data/unsentdocs.ts`, the remaining lines of `live.ts` (330–357). Statements about those are absent or
marked as not verified.

---

## 1. Element model

### 1.1 Kinds and fields

`PKG/scene.ts:16-49`. Ten kinds: `STICKY | SHAPE | TEXT | CONNECTOR | FRAME | CARD | STROKE | LINK | IMAGE | FILE`.

| Field | Type | Who uses it |
|---|---|---|
| `id` | string (contract `^[A-Za-z0-9_-]{1,64}$`, openapi:46242). Minted client-side by `elementId()` = UUID without dashes, first 20 chars (`PKG/scene.ts:389-391`) | all |
| `kind` | enum above | all |
| `x, y, width, height` | number, board units. Contract: x/y ±1,000,000, w/h ±100,000 (openapi:46244-46247). Negative w/h only meaningful for connectors (free-end vector) | all |
| `text?` | string, max 2000 chars (`PKG/clipboard.ts:16`, openapi `maxLength: 2000`, textarea `maxlength="2000"` `CANVAS:1873`). Sticky/shape words, text, connector label, frame name, image/file caption | STICKY, SHAPE, TEXT, CONNECTOR, FRAME, IMAGE, FILE |
| `color_token?` | one of 10 label token names or null (`DATA:17`: `amber, lime, green, teal, blue, violet, magenta, red, orange, slate`) | STICKY, SHAPE, STROKE (UI); FRAME/TEXT accept it in model but UI offers no colour for them (`CANVAS:1419`) |
| `shape?` | `RECTANGLE | ROUNDED | ELLIPSE | DIAMOND | PARALLELOGRAM | TRIANGLE` (`PKG/scene.ts:18,57`) | SHAPE |
| `from?, to?` | element id or null | CONNECTOR |
| `route?` | `STRAIGHT | ELBOW | CURVED` (`PKG/scene.ts:19,58`) | CONNECTOR |
| `start?, end?` | `NONE | ARROW` (`PKG/scene.ts:20`); contract defaults start NONE, end ARROW | CONNECTOR |
| `target?` | `{ kind: 'ENTRY', id: uuid }` | CARD |
| `locked?` | boolean | all |
| `points?` | flat `[x0,y0,x1,y1…]` relative to (x,y), ≤1000 points (`PKG/draw.ts:14`) | STROKE |
| `pen?` | `PEN | HIGHLIGHTER` | STROKE |
| `url?` | http(s), ≤2048 chars (`DATA:62-78`) | LINK |
| `group?` | group id or null | all but CONNECTOR (`PKG/scene.ts:231`) |
| `media_id?` | upload id (uuid) | IMAGE, FILE |

Live-document-only fields (never in the saved scene): `z` (drawing order number) and `by` (maker account id,
`PKG/scene.ts:81-86`). The contract `WhiteboardElement` has neither: order is array position (openapi:46316).

### 1.2 Defaults and limits

- Default sizes `PKG/scene.ts:61-72`: STICKY 160×160, SHAPE 160×100, TEXT 240×48, CONNECTOR 0×0, FRAME 800×560,
  CARD 260×112, STROKE 0×0, LINK 280×72, IMAGE 320×200, FILE 240×184.
- `MAX_ELEMENTS = 5000` per board (`PKG/scene.ts:52`), enforced in `add`/`addAll`/`replace`/`seed` (`:192,212,302,326`);
  exceeding shows toast `whiteboards.too_many_elements` (`CANVAS:371,381,591`).
- `MAX_SIZE = 100_000` (`PKG/scene.ts:55`).
- Defaults applied at put (`CANVAS:358-376`): STICKY gets `color_token: 'amber', text: ''`; SHAPE gets the current
  shape tool choice and `text: ''`; TEXT `text: ''`; FRAME text = `app.whiteboards.frame_name` with n = frames+1.
  Placement centred on the press point, snapped to 20 when grid on.
- Resize via pointer: min 24×24 (`CANVAS:527-529`); `keys.ts:50-53` `sizeOf` clamps a typed size 24…MAX_SIZE but is
  used only by its test (`keys.test.ts:34`) – there is no side panel that types a size today (dead code).

### 1.3 Scene / file format

- Native document `hubtask.whiteboard` version 1: `{ format: 'hubtask.whiteboard', version: 1, title, exported_at, elements[] }`
  (openapi:46352-46380). Produced by the server (`POST /whiteboards/{id}:export`, optional `{frame}`;
  `DATA.svelte:75-77`), saved by the client as JSON pretty-printed, file name `boardFileName(title,'json')`
  (`CANVAS:1144-1151`, `DATA:34-37`).
- The same shape (without `title`/`exported_at`) is the clipboard format: `CLIPBOARD_FORMAT = 'hubtask.whiteboard'`,
  `{format, version: 1, elements}` (`PKG/clipboard.ts:31-37`). So an exported file's text pasted onto a board pastes.
- `readNative` (`DATA:40-48`) checks format, version === 1, array; it does *not* validate elements (the server does
  on create). `readCopied` (`PKG/clipboard.ts:59-75`) filters each element by id/kind/finite numbers and `keepable`
  (size, text length, points count, link URL) so one bad element does not block all later saves.

### 1.4 Z-order

`z` number per element, ties by id (`PKG/scene.ts:149-157`). `add` puts on top (`top()+1`); `front` = top+1, `back`
= min(0, lowest) − 1 (`:263-274`). `seed`/`replace` set z = array index. UI: "To front"/"To back" in the selection
bar's ⋯ menu, single selection only (`CANVAS:1480,1497-1498`). No "one step forward/backward", no layers panel.

### 1.5 Groups

`group` string field; `Board.group(ids, id|null)` (`PKG/scene.ts:227-236`, connectors skipped). `withGroups`
expands a choice to every member (`PKG/clipboard.ts:40-45`), used by `choose()` (`CANVAS:388-392`), so clicking one
member selects the group. Group/Ungroup in ⋯ menu (`CANVAS:1478`), Group only offered when >1 selected. Copy/paste
mints a new group id (`PKG/clipboard.ts:88-95`). No nested groups, no "enter group" to edit a member alone.

### 1.6 Locking

`locked: true`. `move()` skips locked (`PKG/scene.ts:243`); edit refused (`CANVAS:404`); handles hidden
(`CANVAS:1734`); colour skips locked (`CANVAS:1435`); eraser skips locked strokes (`CANVAS:431`); align/arrange skip
locked (`CANVAS:1456,1460`). Lock toggle in the selection bar (`CANVAS:1811`, `lockAll` `:1448-1452`).
**Not protected:** Delete/Backspace and Cut remove locked objects (`remove()` `CANVAS:759-766` and
`Board.remove` `PKG/scene.ts:251-261` do not check `locked`); `sizeTo` (S/M/L) and `update` do not check locked
(`CANVAS:1429-1433`); shape/route change from ⋯ do not check. No visual mark of a locked object: class `locked` is set
(`CANVAS:1697`) but no CSS rule `.locked` exists in the style block (`CANVAS:2331-2684`).

### 1.7 Connectors

- Creation: (a) connector tool (L): press on an object, drag, release on another object (`CANVAS:464-467,599-605`);
  (b) drag from one of the four edge-dot handles of a chosen object (`CANVAS:608-613,1744-1748`, `up` `:594-598`);
  (c) bar "Arrow from" picks the connector tool (`CANVAS:1438-1442`) – the next press-drag must start on an object
  again; (d) keyboard: ⋯ → "Connect to…" dialog with a Select of every object (`CANVAS:1476,1493,2307-2319`,
  `others()` `:753-757`). New connectors are always `route STRAIGHT, start NONE, end ARROW` (`CANVAS:602,748`).
- UI never creates a free end (release on empty space creates nothing, `CANVAS:601`); the model and contract support
  free ends (`PKG/geometry.ts:96-104`; openapi:46235-46238), templates/paste can produce them (`PKG/clipboard.ts:97-98`).
- Attachment: no anchors/ports. Each end sits where the ray from the object's centre toward the other end's centre
  leaves its outline – ellipse analytic, diamond/triangle/parallelogram polygon intersection, everything else the box
  (`PKG/geometry.ts:58-89`). The edge-dot handles are only drag starts, not anchor points.
- Routing (`PKG/geometry.ts:107-122`): STRAIGHT line; ELBOW = horizontal–vertical–horizontal through mid-x (no
  obstacle avoidance, no orientation choice); CURVED = cubic Bézier with horizontal tangents, bend = |dx|/2.
  Route changeable in ⋯ menu (`CANVAS:1474,1492`).
- Arrowheads: one marker `wb-arrow` with `orient="auto-start-reverse"` (`CANVAS:1568-1570`) for end and start
  (`:1585`). **No UI to change start/end heads** (grep: only `route:` items in `moreItems`, `CANVAS:1469-1482`). Only
  NONE/ARROW exist.
- Label: `text` drawn at midpoint 6 units above (`CANVAS:1586-1589`, `labelPoint` `PKG/geometry.ts:125-128`).
  **No UI to write or edit a label**: `edit()` returns for CONNECTOR (`CANVAS:404`); ⋯ "Edit words" excluded for
  connectors (`CANVAS:1470`). Labels appear only from the flowchart template ("Yes"/"No", `PKG/templates.ts:102-113`)
  or paste/import.
- Hit-testing a connector: within `CONNECTOR_REACH = 8` board units of its polyline (curves sampled at 17 points)
  (`PKG/geometry.ts:154-200`). Objects win over connectors; frames lose to connectors.
- Connectors cannot be dragged (`CANVAS:508-509`). Deleting an object deletes attached connectors
  (`PKG/scene.ts:250-261`); a connector whose end vanished concurrently is hidden by `#attached`
  (`PKG/scene.ts:176-183`).
- Connector style is fixed: stroke `--text-secondary`, width 2 (`CANVAS:2607`); no colour, width, dash.

### 1.8 Text — and the open bug "resizing text does not change text size"

- Font size is **one constant for all objects**: SVG text `class="words"` uses `font-size: var(--fs-100)`
  (`CANVAS:2615`) = 14px token (`tokens.json primitive.fontSize.100 = 14px`). Because the SVG uses a `viewBox`
  (`CANVAS:183,1555`), that is 14 *board units*; it scales with zoom but never with the object.
- Line wrapping is an estimate: `lines(text, width, size)` breaks by characters per line = `floor(width / (size·0.55))`
  (`PKG/svg.ts:77-92`), called with size 14 (`CANVAS:1706`, BoardView `:133`). Rows are 18 units apart starting at
  y+24, cut to what the box height holds: `floor((height − (maker ? 34 : 12)) / 18)` (`CANVAS:1706`). Overflowing
  words are silently cut; no ellipsis, no auto-grow.
- Shapes: `shapeWords(e, text, 14)` centres rows in the largest inner box of the outline (`PKG/svg.ts:107-138`),
  `text-anchor="middle"` (`CANVAS:1699-1703`).
- TEXT kind: no background/outline path is drawn (`CANVAS:1698`), left-aligned at x+12.
- Resizing: the corner handle changes only `width`/`height` (`CANVAS:526-530`); the bar's size menu S/M/L sets
  width/height to `DEFAULT_SIZE × {0.75, 1, 1.5}` (`CANVAS:1421-1433`) – it also resets any custom aspect ratio to the
  default one. **No field stores a font size; no code derives a font size from the box.** This is the cause of the
  reported bug as far as the code shows: the text keeps 14 units whatever the object's size; a larger note only shows
  more rows/columns.
- No auto-size: a TEXT object does not grow with its words; its default 240×48 shows `floor((48−12)/18) = 2` rows.
- In-place editor: an HTML `textarea` positioned over the object in screen pixels (`CANVAS:1853-1875`), sized
  `width·zoom × height·zoom`, but its font is `font: inherit` (`CANVAS:2673`) – not scaled by zoom – so at zoom ≠ 1
  the editor shows the words at a different size and wrap than the canvas draws them. Esc commits; Tab on sticky/shape
  commits and makes the neighbour (`CANVAS:1864-1872`). Blur commits (`:1863`).
- Alignment: left for sticky/text/frame/card, centre for shapes and connector labels. No user control.
- No rich text (bold/italic/lists/links rendering) on the canvas; `text` is plain. The contract says `hubtask:` links in
  text are references (openapi:46248) – the canvas draws them as plain characters (no rendering found).
- Font family: whatever the page inherits (no `font-family` set in CANVAS style); the SVG export uses
  `font-family="sans-serif"` (`PKG/svg.ts:240`), i.e. not the product's font.

### 1.9 Sticky notes

Colour default amber (`CANVAS:364`); 10 label colours via bar swatches (`CANVAS:1792-1798`), fill
`tokens.label[c].bg` (`CANVAS:1285-1288`). Words ink is always `--text-primary` (`.words`), not the label `fg`
(`inkOf` is used for strokes only, `CANVAS:1597`). Sizes S/M/L = 120/160/240 square. Maker's first name drawn at the
foot (`CANVAS:1705-1709`, `makerName` `:337`), from live-document `by` (not in saved scene; seeded notes have none).
"+" button right of a chosen sticky/shape and Tab-while-editing put a neighbour of the same colour and size 20 units to
the right (`CANVAS:615-619,1738-1743`, `dock.ts:57-61`). No shadow, no "curl", no square-vs-rectangle choice beyond
resize.

### 1.10 Shapes

Six outlines (`PKG/svg.ts:16-42`); the tool's "fan" picks one before placing (`CANVAS:2078-2085`); changeable after via
⋯ (`CANVAS:1473,1491`). Fill `--bg-raised` or label colour; stroke `--text-primary` 1.5 (`CANVAS:2614`). Labels: the
diamond is called "Decision", parallelogram "Data" in English (`locales/en.json` `app.whiteboards.shape_*`). No stroke
colour/width/dash, no fill transparency.

### 1.11 Frames

Fill `--bg-canvas` at 0.6 opacity, stroke `--border-strong`; name above at y−8 (`CANVAS:1578-1582,2605-2606`).
Hit only where nothing else is (`PKG/geometry.ts:202-217`). Pressing a frame selects it and **pans** – a frame cannot be
dragged by pointer (`CANVAS:505-514`: the move gesture is only for non-FRAME targets). Arrow keys move the frame alone;
**moving a frame never moves what lies in it** (no containment logic in `move`). Frame can be resized (corner handle;
dot handles are hidden for frames, `CANVAS:1744`). Frames list sheet (`CANVAS:2241-2257`) fits the view to a frame; on
a phone frames are paged at the top (`CANVAS:1984-1991,1517-1523`). Address `/whiteboards/<id>#<frameId>` opens on a
frame (`CANVAS:256-259`). "Make entries" on a chosen frame turns every sticky with words wholly inside it
(`DATA:120-127`). Export of a frame uses `withinFrame` (`PKG/geometry.ts:232-240`). No frame colour, no frame
background presets, no "clip contents".

### 1.12 Pen / highlighter / eraser

`strokesOf` simplifies with Ramer–Douglas–Peucker tolerance 1.5 (`PKG/draw.ts:20-43`), splits into strokes of ≤1000
points (`:46-67`). Widths fixed: PEN 3, HIGHLIGHTER 16 (`:17`); highlighter drawn at opacity 0.4 (`CANVAS:2611`) and
created with colour amber (`CANVAS:590`); pen colour default `--text-primary`, recolourable via swatches afterwards.
Smoothing: quadratic curves through midpoints (`PKG/draw.ts:78-92`). Drafting line is an SVG polyline of raw points
(`CANVAS:1727-1729`). Eraser deletes whole strokes touched within 8/zoom + half pen width (`CANVAS:430-433`,
`PKG/draw.ts:95-105`); it erases nothing but strokes. No pressure, no width/colour choice before drawing, no shape
recognition.

### 1.13 Links (web)

Card 280×72: host line, URL first line, "↗" anchor `target=_blank rel=noopener noreferrer` (`CANVAS:1600-1608`). Put
via Insert → Web link → dialog (`CANVAS:2321-2329`); address edited via ⋯ → Link address (`CANVAS:1475,1506-1510`).
Validation `linkAddress` (`DATA:70-78`). The board never fetches the page (no preview/unfurl).

### 1.14 Images and files

- Put via Insert → "Picture or file" → the platform file chooser (`CANVAS:1369-1378`); upload `media.upload(file,
  'ATTACHMENT')`, then `whiteboards.placeMedia` (`POST /whiteboards/{id}/media`), then put IMAGE if content type ∈
  {png, jpeg, gif, webp, svg+xml} else FILE (`CANVAS:841-857`). One file per choose; no multiple selection.
- **No drag-and-drop of files onto the canvas and no pasting of an image from the OS clipboard**: no `ondrop` /
  `dragover` handler in any whiteboard file (grep `ondrop|dragover|ondragenter`: 0 hits); `pasted()` reads only
  `text/plain` (`CANVAS:797-805`). Yet the one-time hint is titled "Dropping a file" (`app.whiteboards.file_hint_title`,
  shown `CANVAS:897-904,2025-2030`).
- IMAGE drawn as SVG `<image href={media.coverUrl(...)}>` with `preserveAspectRatio="xMidYMid meet"` in the default
  320×200 box (`CANVAS:1609-1621`) – the box does not take the image's natural aspect ratio; letterboxing inside the
  box. Caption (`text`) below the image. Placeholder dashed box with file name while loading/unavailable.
- FILE card: first page of a PDF drawn via `firstPageOf` (pdfjs, `lib/files/firstPage.ts`, ≤15 MB) as a `blob:` image,
  a type mark, name, "pages · size" line, "↗" opens the file viewer (`CANVAS:1622-1648,878-895`). Enter or double-click
  opens the viewer with all the board's files as siblings (`CANVAS:860-872,676,1561-1565`).
- Pasting objects carrying `media_id` from another board places those uploads on this board (`placeCarried`,
  `CANVAS:807-811`, `DATA:56-60`).

### 1.15 Entry cards

`CARD` with `target {ENTRY,id}`; resolved for the reader via `references:resolve` (`CANVAS:315-329`). Draws: accent top
bar, key (link to `/items/<id>`), title rows (14, 18 apart), assignee initials circle, status chip (name or category
words), checkbox tick (writable only) (`CANVAS:1649-1695`). Unavailable entry → "card_unavailable" words. Put from
Insert → "Put an entry" → `EntryPicker` dialog (`CANVAS:961-966,2276-2284`). Sticky/shape → entry: bar "Task from it"
with collection Select and entry-type radio (`CANVAS:1816-1850`), `items.create` then `Board.toCard` keeps the id so
connectors stay (`PKG/scene.ts:280-294`). Space ticks, Enter opens (`CANVAS:675,684`).

---

## 2. Rendering and interaction architecture

### 2.1 Rendering

- **SVG DOM**, one `<svg role="application">` whose `viewBox` is the viewport (`CANVAS:1545-1566`). Each element is
  a Svelte-keyed `{#each shown as e (e.id)}` block (`CANVAS:1577`). No canvas 2D, no WebGL, no virtual DOM layer beyond
  Svelte. Overlays (selection bar, editor, sheets, islands, dock) are HTML over the SVG.
- Culling: `shown = culled(elements, view, 200)` (`CANVAS:180`, `PKG/geometry.ts:143-152`) – box overlap with the view
  plus 200 board units; connectors by the box of their two ends.
- Grid: a `<pattern>` of 1-unit dots every 20 units over the visible rect, 0.6 opacity, 1.0 when the grid is on
  (`CANVAS:1571-1576,2601-2603`). Background `--bg-surface-sunken` (`:2341`).
- Zoom-independent marks are scaled by `1/view.zoom` transforms: plus button, pins, peer cursors, vote badges, handles
  (`CANVAS:1715-1716,1735,1739,1759,1771`).
- Hit-testing is a linear scan of **all** elements (not the culled list) on every press (`hit(elements, at)`,
  `CANVAS:455,595,600,1562`); connectors are checked by sampled polylines (`PKG/geometry.ts:187-200`).
- Performance measures present: culling; `sceneKey` dedupe of saves (`WB/scene.ts`); cursor broadcast throttled to
  50 ms (`CANVAS:105,299-306`); thumbnails only for boards ≤1500 objects and only when in view
  (`WB/BoardThumbnail.svelte:19,35-50`); e2e perf walk `e2e/whiteboardframes.test.mjs` (5,000 objects, ≥50 fps target,
  no stall >100 ms in slowest 5 %; run only by `test:performance`, not CI — `apps/webapp/package.json:21-22`, file
  header lines 4–13).
- Costs visible in code (not measured by me): every Yjs change calls `changed()` which rebuilds and sorts the whole
  element array and the makers map (`CANVAS:205-215`, `PKG/scene.ts:150-157`), so every pointermove of a drag
  re-sorts 5,000 objects; `byId`, `frames`, `culled` (which rebuilds its own `byId` and computes connector ends for every
  connector) are re-derived per change (`CANVAS:179-183`). `media.coverUrl(e.media_id, Date.now())` is called inside
  the template per render (`CANVAS:1610`). No `requestAnimationFrame` batching (grep 0 hits).

### 2.2 Viewport and zoom

`Viewport {x, y, zoom, width, height}` – top-left board point and scale (`PKG/geometry.ts:17`). `MIN_ZOOM 0.1`,
`MAX_ZOOM 4` (`:19-20`). Wheel: Ctrl/⌘ + wheel zooms ×1.1 around the pointer, plain wheel pans
(`CANVAS:627-634`); trackpad pinch arrives as ctrl-wheel in browsers (not verified here). Zoom bar: −/+ ×1.25 around
the centre, percentage readout, Fit (all), minimap toggle (`CANVAS:2102-2113`). Initial view: fit all, never above
100 %; on a phone the first frame (`CANVAS:185-200`). **No keyboard zoom** (no handling of `+`, `-`, `0`, Shift+1 in
`key()` `CANVAS:638-701`). **No pinch-zoom or two-finger pan on touch**: two simultaneous touches only set
`twoFinger` and drop the gesture (`CANVAS:450-453`); a still two-finger tap undoes (`:577-583`). No zoom animation.

### 2.3 State

All in Svelte 5 runes inside `BoardCanvas.svelte` (`$state`, `$derived`, `$effect`), ~60 state variables
(`CANVAS:108-178,283-285,838,879,899,970-977,1155-1169,1219,1231-1233,1298-1301,1418,1484-1485,1515-1517`). No store
module for the board; the Yjs `Doc` is the source of truth, mirrored into `elements` by `changed()`. Pure helpers live
in `WB/*.ts` and `PKG/*.ts`. Device-local state in `localStorage`: file hint seen (`hubtask.board.file-hint`,
`CANVAS:898`), anonymous voter key (`hubtask.board.voter.<session>`, `:992-997`), boards opened per account
(`hubtask.boards-opened.<account>`, `WB/opened.ts:15`, cap 24).

### 2.4 Live collaboration

- CRDT: **Yjs** (`yjs ^13.6.33`). Document maps: `elements` (Y.Map of Y.Map per object, `PKG/scene.ts:142`),
  `facilitation` (voting session, timer) and `votes` (`PKG/facilitation.ts:56-57`).
- Transport: `LiveDocument` from `@hubtask/editor` (`packages/editor/src/live.ts`), y-protocols sync + awareness over a
  WebSocket at `/realtime/documents/whiteboard/<id>` (`DATA:14`, socket from `engine.liveSocket`,
  `DATA.svelte:131-133`). Extra server messages 100/101 (writer snapshot on request, `live.ts:29-32,273-282`). Reconnect
  doubling 1 s → 30 s (`:34-35,244-249`), 10 s open deadline (`:40`), close 4403 → status `refused`, 4429 → wait
  (`:43-45,229-238`). A reader sends only awareness (`live.ts:13-15,211,324`).
- First writer seeds the live doc from the saved scene on first sync (`CANVAS:250-255`, `PKG/scene.ts:323-334`);
  a reader with an empty live doc sees the saved scene (`CANVAS:207`).
- Saves: after 1200 ms without change the full scene is PATCHed (`CANVAS:102,212-230`) without If-Match
  (`DATA.svelte:8-11,51-55`); skipped when `sceneKey` equals the last held (`CANVAS:217-223`); a save on leave
  (`CANVAS:267`). Failure → danger toast. Server keeps versions (history).
- Offline: unsent Yjs updates kept in the account's device storage (`liveKeeper('whiteboard', id)`,
  `unsentkeeper.ts`) and restored before connecting (`live.ts:128-141`); count shown in status
  (`CANVAS:1275-1283`) and registered in `unsentDocuments` (`CANVAS:246-249`). Status words: connecting, live,
  reading, offline, unreachable, refused, unsent n.
- Awareness: local state `{ name, view: {x, y, zoom} (centre), cursor: {x, y} }` (`CANVAS:263,299-306`). Peers
  parsed by `peersOf` (`WB/peers.ts:18-26`); cursor arrows with names in a colour from `peerColour(clientId)` (label
  colours by clientID modulo 10, `DATA:115-117`) (`CANVAS:1769-1776`). Avatars top right (max 3), popover list with
  Follow (`CANVAS:1939-1966`); following centres on the leader's view at their zoom (`WB/peers.ts:39-46`), coloured
  ring around the stage + note "Following X" (`CANVAS:1537-1538,1980-1982,2343`); ends on any own pan/zoom/press
  (`CANVAS:449,629,1271`). No awareness of others' selections or of who is editing which object; no "bring everyone
  to me".

### 2.5 Undo / redo

`Y.UndoManager` on the elements map, capture timeout 500 ms, local changes only (`PKG/scene.ts:88-89,340-342`).
Ctrl/⌘+Z, Ctrl/⌘+Shift+Z, Ctrl/⌘+Y (`CANVAS:678-683`), buttons bottom-left (redo hidden on phone, in Insert menu
instead, `CANVAS:2031-2036,1382-1384`), two-finger tap, toast "Undo" after delete and after restore
(`CANVAS:765,1200`). `stopCapturing` around removal and restore (`CANVAS:760-762,1192-1194`). Voting/timer are not
undoable (separate maps, not tracked).

---

## 3. Tools, shortcuts, menus, panels, screens

### 3.1 Dock (bottom centre, `CANVAS:2038-2086`, `WB/dock.ts:18-29`)

Groups: move [select V, hand H] · create [sticky N, shape R, text T, connector L, frame F] · draw [pen P,
highlighter (labelled "Marker") M, eraser E] · conversation [comment C]; then "Insert" menu (writable only). Each tool
shows its key as a `kbd` (desktop). Single click picks for one use, double click holds (dot marker); placing tools
spring back to select, hand/pen/highlighter/eraser stay (`dock.ts:51-54`). Shape tool opens a "fan" of six shapes
above the dock. Readers see only select, hand, comment (`CANVAS:1360-1365`). Phone dock: select, sticky, text,
comment; the rest under the Insert "⋯" (`dock.ts:32`, `CANVAS:1366-1368`). Phone with selection: a "Properties"
button toggles the selection bar (`CANVAS:2074-2076`).

Insert menu (`CANVAS:1380-1398`): folded tools (phone), Redo (phone), Web link, Picture or file, Put an entry, Put a
template (not on phone).

### 3.2 Keyboard (canvas focused, `CANVAS:638-705`)

| Key | Action |
|---|---|
| Tab / Shift+Tab | next/previous non-connector object in drawing order; leaves the board past the ends (`keys.ts:16-22`); scrolls the view to it |
| Esc | tool → select, deselect, stop following; with nothing chosen focus the dock |
| Space (hold) | hand while held; on a chosen card (writable) Space ticks |
| Ctrl/⌘+A | choose all non-connectors |
| Enter | card: open entry; file: open viewer; else edit words |
| Ctrl/⌘+Z / +Shift+Z / +Y | undo / redo |
| Ctrl/⌘+D | duplicate (+24,+24) |
| Ctrl/⌘+C / X / V | copy / cut / paste via window clipboard events (`CANVAS:787-805,1532`) |
| Arrows / Shift+Arrows | move selection 10 / 50 |
| Delete / Backspace | remove selection (also locked ones) |
| V (voting open, object chosen) | vote — **conflicts** with V = select tool: `vote` check runs before `toolOfKey` (`CANVAS:697-699`), so during voting V on a chosen object votes instead of choosing the select tool |
| N | sticky at view centre, edit |
| tool letters | pick tool; from keyboard (detail 0 click on dock) a placing tool places at centre (`CANVAS:717-743`, `keys.ts:30-47`) |

Missing: zoom keys, select-tool shortcuts for align, "Ctrl+G" group, "Ctrl+]" order, "Shift+arrow resize", find.

### 3.3 Pointer

Press empty → deselect and pan (no rubber-band/lasso selection: `inside()` exists in `PKG/geometry.ts:220` but the
canvas never imports it); Shift+click toggles in selection (`CANVAS:506`); drag object moves the selection with
alignment guides (edges/centres within 6/zoom, frames and strokes excluded, `CANVAS:544-572`, `PKG/guides.ts:29-64`)
or grid snap 20; corner handle resizes (single selection only); edge dots draw arrows; "+" adds neighbour; double
click edits or opens a file (`CANVAS:1561-1565`); no `pointercancel` handler (grep 0) and no `lostpointercapture`.

### 3.4 Selection bar (FloatingBar above the selection, `CANVAS:1778-1852`)

Order: [n chosen] · colour swatches (sticky/shape/stroke only) · size S/M/L (single sticky/shape/text) · arrow from ·
comment here · lock · align top + arrange in grid (multi) · "Task from it"/"Make n entries" · ⋯. Below the selection
when the top is within 120 px of the screen top. Hidden on phone until Properties, while dragging/resizing/editing, and
for readers (`showsBar && writable`).
⋯ menu (`CANVAS:1469-1482`): Edit words, Open entry, Open file, shape ×6, route ×3, Link address, Connect to…, Add to
selection…, Group/Ungroup, Duplicate, To front, To back, Remove. "Add to selection…" is a Select dialog over all
objects (`CANVAS:1505`).

### 3.5 Islands and sheets

- Top-left island: back chevron (desktop), board name + star (from `WhiteboardsView`, `views/WhiteboardsView.svelte:125-136`),
  status, Surface/List mode switch (desktop), board menu ⋯ (`CANVAS:1919-1937`).
- Board menu (`CANVAS:1326-1353`): Put a template (writable), Frames, Backlinks, Export (not on phone), [phone: list
  mode, Moderate, History], Grid on/off, Rename, Trash (from WhiteboardsView, writable).
- Top-right island: peers, Moderate (timer icon), Comments (count of open threads), History (desktop) (`CANVAS:1939-1978`).
- Session bar top centre while a timer or vote runs: clock, pause/resume, +1 minute, stop; vote summary, "Show
  results"/"Clear" (`CANVAS:1993-2023`); level with or below the islands (`WB/islands.ts`).
- Bottom-left: undo/redo. Bottom-right corner: Frames button, zoom bar, minimap (224×128, click to centre,
  `CANVAS:2092-2114,1264-1273`, `PKG/guides.ts:77-103`).
- One side sheet at a time over the canvas (`CANVAS:1296-1324,2116-2272`): `session` (voting + timer), `comments`
  (BoardComments), `history`, `links` (backlinks), `frames`, `export`. Bottom sheet on phone (`CANVAS:2587-2593`).
  Esc closes, focus returns to opener.

### 3.6 Dialogs

New board sheet "begin" (templates as tiles, "Leave empty", `CANVAS:1898-1910`); Put template (gallery + "Put on
board", `:2297-2305`); Put an entry (EntryPicker, `:2276-2284`); Restore version confirm (`:2286-2295`); Connect to / Add
to selection / Link address (`:2307-2319`); Put web link (`:2321-2329`); Rename (`views/WhiteboardsView.svelte:141-149`).

### 3.7 Templates

Seven: Start/Stop/Continue, 4 Ls, Mad/Sad/Glad (frames 420×720 + one coloured sticky each), Kanban (three frames;
optional entry cards, unused by the UI – `entries` never passed), Brainstorm (ellipse topic, 6 amber notes on radius
360, curved connectors), Flowchart (6 shapes, elbow arrows with Yes/No labels), User story map (`PKG/templates.ts`).
Words from `app.whiteboards.word_*`. Gallery look and tile look with `BoardThumb` previews (`WB/BoardTemplates.svelte`).
Put centred on view and the view fits (`CANVAS:908-914`). New board from template: `makeBoard` (`WB/make.ts`) and
`ContentsView` dialog; home row of five templates (`WB/BoardsForYou.svelte:43,110-122`); `/whiteboards?tab=templates`
(`ProductHomeView.svelte:651-653`). No user-made templates, no "save as template".

### 3.8 Home and lists

- `/whiteboards` = product home (`routes.ts:222`, `ProductHomeView`): BoardsForYou – recently opened on this device
  (else last changed, 3 drawn, `ProductHomeView.svelte:131-133,367-372`), template row, open comments naming you.
- Board card: thumbnail (drawn from objects ≤1500), title, meta "hub · n objects · when", avatars of creator/last
  changer (`WB/BoardCard.svelte`, `WB/BoardThumbnail.svelte`, `WB/BoardThumb.svelte` – outlines/fills only, no words,
  no images).
- A hub's boards are listed in "All contents" (`/hubs/:id/contents?kind=whiteboards`, `routes.ts:406`,
  `ContentsView`) with the New whiteboard split button and Import.

### 3.9 Comments

Pins (speech-bubble path, count) at the object's top-right corner or a free place (`DATA:177-182`,
`CANVAS:1751-1768`); comment tool press on empty → place pin, on object → that object (`CANVAS:477-485`). Sheet:
threads with replies, resolved switch, reply, resolve/reopen (writable), delete own, @mention via PersonPicker that
inserts a link labelled `@Name` to `hubtask:person/<uuid>` (`WB/BoardComments.svelte`, `DATA:198-214`). Home lists open threads naming
the reader (`DATA:229-242`). Comments are REST (`/whiteboards/{id}/comments`, subscription), not in the live document.
No reactions, no comment edit UI (API `changeComment` supports `body` but UI only toggles resolved), no unread marks.

### 3.10 Voting and timer

Voting (`PKG/facilitation.ts`, `CANVAS:968-1035,2125-2158`): per person 1/2/3/5/10 (max 20), anonymous option (device
minted key), vote via V or sheet button on the chosen object, take back one, end ("Show results"), clear; badges on
objects; top-10 results list. Only writers vote/start (`CANVAS:677,2132`). Voters' votes are visible live while open
(badges show counts as votes arrive – `results` is computed whether open or not, `CANVAS:1713-1718`); there is no hidden
voting until reveal.
Timer: 1/3/5/10/15/30 min presets, pause/resume, +1 min, stop, "time up" announced; stored as end time so every device
counts on its own clock; max 4 h. No sound.

### 3.11 Version history

Sheet lists versions newest first (name or date, object count); writable+live: ⋯ Restore (confirm dialog) / Name
(≤120). Restore saves and names the current state first ("Before restoring <when>"), replaces the live doc in one
undoable step (`WB/restore.ts`, `CANVAS:1176-1205`, `PKG/scene.ts:301-320`). No visual diff/preview of a version.

### 3.12 Export (sheet `export`, desktop only, `CANVAS:2258-2268`)

Which part: chosen frame → frame; >1 chosen → selection; else board (`CANVAS:1039-1049`).

- SVG: `toSvg(part, {colours: light theme values, media, card})` (`PKG/svg.ts:157-244`, `DATA:22-31`) saved as
  `<title>.svg` (`CANVAS:1095-1097`). Uses `font-family="sans-serif"`, fixed font sizes (12/14/16), word wrap by the
  same estimate. Cards drawn with resolved title/key/✓; links as host+URL; files as name + caption (no first-page
  image); frames dashed outline. Strokes coloured by label **bg** (`colours.label` returns `.bg`, `DATA:29`) whereas the
  screen draws strokes in label **fg** (`inkOf`, `CANVAS:1289-1292,1597`) – a pen recoloured "blue" exports lighter
  than shown.
- PNG: the SVG string → Blob URL → `Image` → canvas at 2× → `toBlob('image/png')` (`CANVAS:1100-1130`).
- PDF: same canvas → JPEG 0.92 → `pdfOfJpeg` hand-written one-page PDF, page = picture size at 96 dpi
  (`CANVAS:1132-1142`, `PKG/pdf.ts`). Single page, raster only, no text layer.
- Native: server `:export`, JSON (`CANVAS:1144-1151`).
- **Images (open bug: missing from PDF/PNG/SVG).** All three go through `inlined()` (`CANVAS:1056-1080`): for each
  IMAGE it fetches a fresh `media.downloadUrl`, loads it into an `Image` with `crossOrigin = 'anonymous'`, draws to a
  canvas and takes `toDataURL('image/png')`; **any failure is swallowed** (`catch {}` at `:1075-1077`) and that image
  is then exported as a dashed placeholder with its file name (`PKG/svg.ts:208-217`). So whenever the download
  target cannot be read back by the page (no CORS answer for an anonymous request, a storage on another origin, the
  CSP `img-src 'self' data: blob:` of the web UI – `apps/webapp/e2e/pageblocks.test.mjs:20` shows that policy – or the
  download being served `Content-Disposition: attachment`, `core/port/storage/Port.go:103-106`), every image silently
  disappears from all three formats with no message. Which of these applies in the owner's setup I could not
  determine from the client code; the server comment `Port.go:110-118` says targets are minted on the page's own host
  "with no CORS" where possible. Also: `inlined` re-encodes every image as PNG at natural size (large exports, JPEGs
  inflated); FILE cards' first-page pictures are never exported; the on-screen IMAGE uses `coverUrl` (cached record)
  while export uses a fresh `downloadUrl`. No test covers images in a browser-made export (see §6).
- No export options (scale, background transparent, margin, dark theme), no copy-as-image, no print.

### 3.13 Import

Only the native JSON file, and only when **making a new board** in All contents (New whiteboard split menu → Import;
`UploadField accept="application/json,.json"`, `views/ContentsView.svelte:232-240,249,386-395,272-296`); uploads it
references are placed on the new board. Into an existing board: only by pasting the file's text (clipboard format).
No import of images in bulk, PDF pages, CSV, or other tools' formats.

### 3.14 Share / permissions

The client reads `board.writable` once (`CANVAS:108`) and draws read-only accordingly (dock subset, no bar, no insert,
no undo island, status "You can look at this whiteboard", comments read-only, no voting). No share dialog, no link
sharing, no guest/visitor access, no per-board permission UI in the whiteboard code (grep `share|guest|permission`:
only unrelated hits). The star is `StarToggle` (WhiteboardsView). Status `refused` when access ends while connected.

### 3.15 Page embed

A page can embed `hubtask:whiteboard/<id>#<frame>` → `LiveEmbed` → `WB/BoardView.svelte`: read-only live SVG of the
board or a frame, "Open board" button, and a `<details>` "board in words" (`DATA:91-112`). BoardView draws fewer kinds
correctly than the canvas: IMAGE and FILE fall into the generic branch and are drawn as a plain outline with text
(no picture) (`BoardView.svelte:131-136`); shape words left-aligned via `lines` not `shapeWords`; no start arrowheads
(`:122` only `marker-end`); no connector labels; cards show title only.

### 3.16 Touch / pen / tablet / phone

Pen pointer draws with select or hand tool chosen; finger selects/pans (`CANVAS:458-460`); one-time touch hint above
the dock (`CANVAS:2088-2090`); two-finger still tap = undo. `touch-action: none` on the canvas (`:2597`). No pinch
zoom, no palm rejection beyond pointerType, no long-press menu. Phone (`viewport.isCompact`, <600 px styles): reduced
dock, folded Insert, frames pager, selection bar on demand, bottom sheets, no export, no templates in Insert, status
hidden, undo island hidden, board fills `100dvh − appbar` (`CANVAS:2336-2340,2579-2594`). Tablet (between compact and
expanded): corner raised above dock, Moderate as icon (`CANVAS:144,1968-1970,2092,2464`).

### 3.17 Accessibility

`role="application"`, `aria-roledescription`, aria-label with title and count, hidden hint (`CANVAS:1550-1554,1876`);
announcer messages for choose/vote/undo/copy/etc.; Tab walk; List mode (`WB/BoardList.svelte`, reading order by frame,
`WB/list.ts`) with Show/tick; status `aria-live`; dock `role="toolbar"`, swatches as radiogroup; pins/ticks
`role=button/checkbox` but `tabindex="-1"` (reachable by keyboard only through list/sheet). Objects themselves are not
focusable DOM nodes; the chosen object is announced. Reduced motion: no motion used on the canvas.

### 3.18 i18n

Two locales: `locales/en.json`, `locales/de.json` (same key count, 16,661 each; 428 keys containing "whiteboard" in
each). Board-specific keys `app.whiteboards.*` and server codes `whiteboards.*`. Hint text mismatch: the empty board
says "Double click → Note at the spot" (`app.whiteboards.first_double_does`, drawn `CANVAS:1886-1888`) but a double
click on the empty canvas does nothing (`ondblclick` only edits/opens a hit object, `CANVAS:1561-1565`).

---

## 4. Visual design as coded

- Design-system components used in CANVAS (`CANVAS:25`): Avatar, AvatarGroup, Button, Checkbox, Dialog, FloatingBar,
  Icon, IconButton, Inline, Input, Kbd, Menu, Popover, ProductTile, Select, Stack, VisuallyHidden; elsewhere
  TemplateGallery, TemplateCard, Switch, Textarea, ListRow, Spinner, Banner, Disclosure, UploadField.
- Custom-styled inside the whiteboard (CANVAS `<style>`, all via tokens): the dock and shape fan (`:2349-2360,2423-2452`),
  mode switch, swatches, "make entry" pop-out, sheet, minimap, all SVG object styles. Every colour/space/radius is a
  `var(--…)`; script colours via `tokens.label[...]` custom-property references; exports use `values.light` (rule 15).
  Svelte `style:` directives set fill/stroke at runtime (`CANVAS:1538,1597-1598,1698,1771,1795,1858-1861`).
- Selection look: `.chosen path { stroke: accent; stroke-width: 3 }` (`:2631`) – the object's own outline turns
  accent; strokes turn accent (`:2612`). No bounding box around a multi-selection; TEXT has no path, so a chosen text
  shows no outline at all (only the handles if single). Handles: four white dots with accent ring r=5 screen px at edge
  midpoints, filled accent square bottom-right for resize, "+" circle right (`:2634-2645`). Alignment guides dashed accent.
- Palette for notes/shapes/strokes: the 10 label colours (`DATA:17`); no custom colour picker, no transparency.
- Fonts: inherited product font on screen, 14-unit words, frame names `--fs-100` semibold, maker 10.5, card key 12;
  export `sans-serif`.
- Dark mode: the canvas uses semantic custom properties, so it follows the theme (labels via `tokens.label.*` refs).
  Exports are always light (`DATA:4-8,22-31`). I did not view it running.
- Arrow marker fill `--text-secondary`; connector 2 units; frames hairline `--border-strong`.

---

## 5. Not there (confirmed by search)

Searches over `CANVAS`, `PKG/*.ts`, `WB/*.ts` (case-insensitive grep, counts after excluding unrelated hits):

| Feature | Search | Result |
|---|---|---|
| Tables | `\btable\b` | only PDF xref table comment |
| Mind maps | `mind` | 0 |
| Emoji / stickers / icons on board | `emoji`, `sticker` | 0 (no icon/emoji element kind) |
| Reactions | `reaction` | 0 |
| Presentation mode | `present` | 0 relevant |
| Private mode / hidden work | `private` | only a localStorage comment |
| Find on board | `search`, `find(` | none on the board (Array `.find` only) |
| Embeds (iframe/video) | `iframe` | 0 |
| AI features | `\bai\b|AI|assist` | 0 |
| Import from other tools | `miro|mural|excalidraw` | 0 |
| Guest/visitor link, share | `guest|share|permission` | 0 relevant |
| Layers panel | `layer` | icon name only |
| Distribute / align beyond "top" | `distribute` | 0; only `alignTop` and `arrangeGrid` (`CANVAS:1454-1468`) |
| Flip / crop / rotation | `flip|crop|rotat` | 0 relevant (no rotation field in model or contract) |
| Opacity / line styles (dash) per element | `opacity|dash` | only fixed CSS, no element field |
| Rich text (bold/italic/markdown) | `italic|markdown` | 0; `bold` only CSS weights |
| Per-element font / stroke / fill controls | model fields | none exist beyond `color_token` |
| Lasso / marquee selection | `lasso|marquee`, `inside(` use | 0 in canvas |
| Drag-and-drop | `ondrop|dragover|draggable` | 0 |
| Connector labels editing, anchors, obstacle-aware elbow | code §1.7 | absent |
| Multi-page boards | — | one board = one scene; frames only |
| PDF pages import onto board | — | only a PDF as one FILE card with first-page thumbnail |
| Element links to hub objects other than entries | `target.kind` enum | `ENTRY` only (openapi:46259) |
| Kanban widget | — | Kanban is only a template of frames |
| Keyboard zoom, pinch zoom | §2.2 | absent |
| `pointercancel` handling | `pointercancel` | 0 |
| Image aspect-ratio-aware placement | `naturalWidth` in put | absent (only in export) |
| Laser pointer, spotlight, "summon", timer sound, private voting reveal | — | not found |
| Comment edit, comment reactions | BoardComments | absent |

---

## 6. TODOs, limits, fragile spots, tests

No `TODO`/`FIXME`/`XXX`/`hack` markers in any whiteboard client file (grep 0).

Fragile or wrong as read:

1. Text size fixed at 14 units; size menu/resize change only the box (`CANVAS:1421-1433,526-530,2615`) — the reported bug.
2. Textarea editor font not scaled by zoom (`CANVAS:1858-1861,2673`).
3. Word wrap by character-count estimate (`PKG/svg.ts:77-92`), so canvas wrap ≠ real text width; overflow cut silently.
4. Export silently drops images on any load failure (`CANVAS:1075-1077`); see §3.12.
5. Stroke colour exported as label bg, drawn as label fg (`DATA:29` vs `CANVAS:1289-1292`).
6. Delete/cut ignore `locked`; no locked indicator (§1.6).
7. Frames cannot be dragged; moving a frame does not move its contents (§1.11).
8. V key conflict during voting (`CANVAS:697-699`).
9. "Double click → note at the spot" hint false (§3.18); "Dropping a file" hint without drop support (§1.14).
10. No `pointercancel`/`lostpointercapture`: a cancelled touch can leave a gesture state set until the next up.
11. Every Yjs update re-sorts the whole scene and rebuilds maps (`CANVAS:205-211`, `PKG/scene.ts:150-157`); hit-test
    scans all elements (`CANVAS:455`).
12. `others()` Selects list every object of the board (up to 5,000) in a native select (`CANVAS:753-757,2312`).
13. Full-scene PATCH every 1.2 s of quiet while drawing (`CANVAS:212-230`) — size grows with the board.
14. BoardView embed draws images/files as blank outlines (`BoardView.svelte:131-136`).
15. Dead helpers used only by tests: `sizeOf` (`keys.ts:50`), `coverOf` (`dock.ts:64`), `shortcutOf` (`dock.ts:42`, no
    importer found), `Board.scene()` is an alias of `elements()` (`PKG/scene.ts:186-188`). Kanban template's `entries`
    input is never passed by the UI (`PKG/templates.ts:36-37,70-75`).
16. `front()`/`back()` compute top/low by scanning the whole map (`PKG/scene.ts:263-274,351-355`), fine but O(n).
17. `IMAGE` box is fixed 320×200 regardless of picture proportions (`CANVAS:847`, `PKG/scene.ts:70`).
18. Status bar ✓ icon is the only live signal; peers' colours derive from Yjs clientID, so one person on two tabs has two
    colours (`DATA:115-117`).
19. `BoardCanvas.svelte` is one 2,684-line component holding all editor state; no component tests exist for it.

Test coverage shape:

- `packages/whiteboard/test/`: 40 node tests — scene (13: order, concurrent edits, remove with connectors, toCard,
  seed limit, undo local-only, restore, dangling connector, maker), geometry (10: connector ends, culling, hit order,
  frame contents, zoom/fit, SVG escaping, media in SVG, outline intersections, shape words), tools (12: strokes/eraser,
  guides, minimap, copy/paste, templates, voting, timer, PDF bytes, SVG link/stroke, restore, paste filtering),
  facilitation (5).
- `apps/webapp/src/lib/whiteboards/*.test.ts`: 20 tests on pure helpers (keys 4, dock 5, islands 1, list 1, restore 2,
  opened 3, scene 2, peers 2).
- `apps/webapp/src/lib/data/whiteboards.test.ts`: 16 tests (paths, picture colours, file names/readNative, cards,
  notesInFrame, voterKey, clockOf, entryOfNote, backlinks, pins, threads, mentions, board in words, placeCarried,
  linkAddress, openToYou).
- e2e (Chromium, realtime socket faked): `whiteboardwork` (13 incl. 2 widths for trash), `whiteboardscreen` (4),
  `whiteboardpeers` (1), `whiteboardtemplate` (1), `whiteboardframes` (1 perf, not in CI).
- Not covered by any test I found: text sizing, editor alignment with canvas text, export PNG/PDF in a browser,
  images in exports, BoardView embed rendering, resize, alignment guides in the browser, locked behaviour in UI,
  copy/paste in the browser, offline restore on the board.

---

## 7. Dependencies

- `packages/whiteboard/package.json:21-27`: dependency **`yjs ^13.6.33`** only; dev: `@types/node`, `typescript`.
  Re-exports `Doc` from yjs (`PKG/index.ts:10`). No build step (sources consumed directly).
- `packages/editor/package.json` (for `LiveDocument`): `yjs`, `y-protocols ^1.0.7`, `lib0 ^0.2.120` (plus TipTap,
  katex, lowlight, mermaid for the text editor).
- `apps/webapp/package.json` dependencies: workspace packages (`@hubtask/design-system`, `editor`, `expression`,
  `query`, `sync-engine`, `whiteboard`), `@tauri-apps/api 2.12.5`, `emojibase-data 18.0.0`, `pdfjs-dist 4.10.38`
  (used by the FILE card first page via `lib/files/pdf.ts`).
- No canvas/drawing library (no Konva, Fabric, tldraw, Excalidraw, rough.js, perfect-freehand) and no PDF library for
  export: PDF is hand-written (`PKG/pdf.ts`). Any such library would be a new third-party dependency, which needs the
  owner's decision (AGENTS.md "What you do not decide yourself"; `apps/webapp/AGENTS.md` "Any new dependency is a
  proposal").

Binding client rules (from `apps/webapp/AGENTS.md`, `packages/design-system/AGENTS.md`): no literal colour/space/
radius/duration (rule 15; `lint-no-literals.js` also runs on `packages/whiteboard`, `package.json:17`); no sentence in a
component (i18n codes in `locales/en.json` + de); no `fetch` (sync-engine only); no foreign-origin request; CSP without
unsafe-inline/eval; device preferences in `localStorage`, never the replica; controls the reader may never use are
absent; a new design-system component is its own task with a story; no `z-index` at a call site in design-system
components (the canvas sets `z-index: 1/2` in its own styles, `CANVAS:2494,2557`).
